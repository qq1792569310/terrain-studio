package mdx

import (
	"math"
	"math/bits"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type pre2Parameters struct {
	speed, variation, latitude, longitude, gravity, rate, life, width, length float32
}
type pre2Emitter struct {
	modelTrackCache  [8]int
	id               uint64
	definition       *PRE2Definition
	ordinal          uint32
	nodeDomain       ClassicNodeDomain
	visibilityDomain PRE2VisibilityDomain
	model            PRE2ModelKey
	prototype        PRE2PrototypeID
	flags            uint32
	random           pre2Random
	parameters       pre2Parameters
	accumulator      float32
	world            ClassicMatrix48
	sortCenter       [3]float32
	particles        []PRE2Particle
	live, free       []uint32
	poolShared       bool
}

// 原型头及其ID目录在完整构造后只读；释放只删除所属系统的map项。
type pre2Prototype struct {
	definition *PRE2Definition
	emitters   []uint64
}
type pre2Model struct {
	definition *PRE2Definition
	// ID目录在模型构造后只读，时钟、绑定和退休等可写头仍由候选独占。
	emitters              []uint64
	retired               bool
	time                  ClassicTime
	published             bool
	nodeDomain            ClassicNodeDomain
	nodeDomainBound       bool
	visibilityDomain      PRE2VisibilityDomain
	visibilityDomainBound bool
}

// PRE2System由宿主共同逻辑owner独占；三个目录及aux属于进程，而非某个文档或渲染器。
type PRE2System struct {
	options               PRE2SystemOptions
	configuredBudget      PRE2Budget
	stamp                 PRE2ClockStamp
	nextID                uint64
	baseBytes             uint64
	aux                   pre2Random
	prototypes            map[PRE2PrototypeID]*pre2Prototype
	models                map[PRE2ModelKey]*pre2Model
	emitters              map[uint64]*pre2Emitter
	held, active, retired []uint64
	sums                  pre2BudgetSums
}

// R86i：Cost()中按发射器/模型/原型逐项累加的部分随增删与池容量变化维护，
// checkBudget不再每次全表扫描（大图每帧上万次PublishParams各扫一遍）。
// sums字段自身不计入结构体头字节，RuntimeBytes保持原值。
type pre2BudgetSums struct {
	emitterBytes, allocated, directoryBytes uint64
}

func pre2EmitterBytes(e *pre2Emitter) uint64 {
	return 512 + uint64(cap(e.particles))*32 + uint64(cap(e.live)+cap(e.free))*4
}

func (s *PRE2System) addEmitterSums(e *pre2Emitter) {
	s.sums.emitterBytes += pre2EmitterBytes(e)
	s.sums.allocated += uint64(cap(e.particles))
}

func (s *PRE2System) removeEmitterSums(e *pre2Emitter) {
	s.sums.emitterBytes -= pre2EmitterBytes(e)
	s.sums.allocated -= uint64(cap(e.particles))
}

func NewPRE2System(options PRE2SystemOptions) (*PRE2System, error) {
	if !p2finite(options.Density) || options.Density < 0 {
		return nil, p2err("密度必须为有限非负值")
	}
	return &PRE2System{options: options, configuredBudget: options.Budget, aux: newPRE2Random(0), prototypes: map[PRE2PrototypeID]*pre2Prototype{}, models: map[PRE2ModelKey]*pre2Model{}, emitters: map[uint64]*pre2Emitter{}}, nil
}
func (s *PRE2System) BeginStep(stamp PRE2ClockStamp, budget ...PRE2Budget) (*PRE2System, error) {
	if s == nil || stamp.DocID == "" || len(stamp.DocID) > 128 {
		return nil, p2err("候选或文档身份无效")
	}
	if len(budget) > 1 {
		return nil, p2err("事件预算超过一项")
	}
	source := s
	if len(budget) == 1 {
		ceiling := s.configuredBudget
		effective := ceiling
		requested := budget[0]
		pairs := [][3]*uint64{{&requested.MaxEmitters, &ceiling.MaxEmitters, &effective.MaxEmitters}, {&requested.MaxParticles, &ceiling.MaxParticles, &effective.MaxParticles}, {&requested.MaxRuntimeBytes, &ceiling.MaxRuntimeBytes, &effective.MaxRuntimeBytes}, {&requested.MaxSnapshotBytes, &ceiling.MaxSnapshotBytes, &effective.MaxSnapshotBytes}}
		for _, p := range pairs {
			if *p[0] != 0 {
				if *p[1] != 0 && *p[0] > *p[1] {
					return nil, ErrPRE2Budget
				}
				*p[2] = *p[0]
			}
		}
		if effective.MaxRuntimeBytes == 0 || effective.MaxSnapshotBytes == 0 {
			return nil, ErrPRE2Budget
		}
		v := *s
		v.options.Budget = effective
		source = &v
	} else if s.options.Budget != s.configuredBudget {
		// 省略本事件预算恢复构造时天花板，前次候选的收窄不永久传播。
		v := *s
		v.options.Budget = s.configuredBudget
		source = &v
	}
	out, err := source.WarmClone()
	if err != nil {
		return nil, err
	}
	out.stamp = stamp
	return out, nil
}

// NarrowStepBudget只收窄同一未接纳独占候选；零保持当前额，快照额仅约束后续Snapshot。
func (s *PRE2System) NarrowStepBudget(stamp PRE2ClockStamp, upper PRE2Budget) error {
	if s == nil || stamp.DocID == "" || stamp != s.stamp {
		return p2err("预算收窄必须绑定当前完整逻辑候选")
	}
	probe := *s
	pairs := [][2]*uint64{{&upper.MaxEmitters, &probe.options.Budget.MaxEmitters}, {&upper.MaxParticles, &probe.options.Budget.MaxParticles}, {&upper.MaxRuntimeBytes, &probe.options.Budget.MaxRuntimeBytes}, {&upper.MaxSnapshotBytes, &probe.options.Budget.MaxSnapshotBytes}}
	for _, p := range pairs {
		if *p[0] != 0 && (*p[1] == 0 || *p[0] < *p[1]) {
			*p[1] = *p[0]
		}
	}
	if probe.options.Budget.MaxRuntimeBytes == 0 || probe.options.Budget.MaxSnapshotBytes == 0 {
		return ErrPRE2Budget
	}
	if err := probe.checkBudget(0, 0, 0); err != nil {
		return err
	}
	s.options.Budget = probe.options.Budget
	return nil
}

func (s *PRE2System) WarmClone() (*PRE2System, error) {
	if s == nil {
		return nil, p2err("系统未构造")
	}
	cost := s.Cost()
	if cost.RuntimeBytes > math.MaxUint64-cost.RuntimeBytes || (s.options.Budget.MaxRuntimeBytes != 0 && cost.RuntimeBytes*2 > s.options.Budget.MaxRuntimeBytes) {
		return nil, ErrPRE2Budget
	}
	out := *s
	out.baseBytes = cost.RuntimeBytes
	out.held = p2copyDirectory(s.held)
	out.active = p2copyDirectory(s.active)
	out.retired = p2copyDirectory(s.retired)
	out.prototypes = make(map[PRE2PrototypeID]*pre2Prototype, len(s.prototypes))
	for id, p := range s.prototypes {
		out.prototypes[id] = p
	}
	out.models = make(map[PRE2ModelKey]*pre2Model, len(s.models))
	for key, m := range s.models {
		v := *m
		out.models[key] = &v
	}
	out.emitters = make(map[uint64]*pre2Emitter, len(s.emitters))
	for id, e := range s.emitters {
		// 双方都标共享，使旧根后续写入和候选首写遵守同一分离门。
		e.poolShared = true
		v := *e
		out.emitters[id] = &v
	}
	return &out, nil
}

// 首次真正写池前兑现原WarmClone已准入的整份三数组，保留实际cap和旧槽。
func (e *pre2Emitter) detachPool() {
	if !e.poolShared {
		return
	}
	particles := make([]PRE2Particle, len(e.particles), cap(e.particles))
	copy(particles, e.particles)
	live := make([]uint32, len(e.live), cap(e.live))
	copy(live, e.live)
	free := make([]uint32, len(e.free), cap(e.free))
	copy(free, e.free)
	e.particles, e.live, e.free = particles, live, free
	e.poolShared = false
}

func p2copyDirectory(source []uint64) []uint64 {
	out := make([]uint64, len(source), cap(source))
	copy(out, source)
	return out
}
func (s *PRE2System) Cost() PRE2Cost {
	if s == nil {
		return PRE2Cost{}
	}
	c := PRE2Cost{PrototypeCount: uint64(len(s.prototypes)), ModelCount: uint64(len(s.models)), EmitterCount: uint64(len(s.emitters)), RuntimeBytes: s.fixedBytes()}
	for _, e := range s.emitters {
		c.AllocatedParticles += uint64(cap(e.particles))
		c.LiveParticles += uint64(len(e.live))
		c.RuntimeBytes += pre2EmitterBytes(e)
	}
	for _, m := range s.models {
		c.RuntimeBytes += pre2ModelBytes(m)
	}
	for _, p := range s.prototypes {
		c.RuntimeBytes += pre2PrototypeBytes(p)
	}
	return c
}
func (s *PRE2System) fixedBytes() uint64 {
	return max(uint64(256), uint64(unsafe.Sizeof(*s)-unsafe.Sizeof(s.sums))) + uint64(cap(s.held)+cap(s.active)+cap(s.retired))*8
}
func pre2ModelBytes(m *pre2Model) uint64 { return 128 + uint64(len(m.emitters))*8 }
func pre2PrototypeBytes(p *pre2Prototype) uint64 {
	return 64 + uint64(len(p.emitters))*8
}

// 与Cost()同值的预算三项（EmitterCount/AllocatedParticles/RuntimeBytes），O(1)。
func (s *PRE2System) budgetCost() PRE2Cost {
	return PRE2Cost{EmitterCount: uint64(len(s.emitters)), AllocatedParticles: s.sums.allocated, RuntimeBytes: s.fixedBytes() + s.sums.emitterBytes + s.sums.directoryBytes}
}
func (s *PRE2System) checkBudget(extraEmitters, extraParticles, extraBytes uint64) error {
	c := s.budgetCost()
	b := s.options.Budget
	within := func(now, extra, limit uint64) bool {
		return extra <= math.MaxUint64-now && (limit == 0 || now+extra <= limit)
	}
	if !within(c.EmitterCount, extraEmitters, b.MaxEmitters) || !within(c.AllocatedParticles, extraParticles, b.MaxParticles) || !within(c.RuntimeBytes, s.baseBytes, 0) || !within(c.RuntimeBytes+s.baseBytes, extraBytes, b.MaxRuntimeBytes) {
		return ErrPRE2Budget
	}
	return nil
}

// 目录只在预算通过后整块扩容；cap也计入Cost，退休的空槽不会隐形消失。
func (s *PRE2System) reserveDirectory(directory *[]uint64, extra int) error {
	if extra < 0 || extra > math.MaxInt-len(*directory) {
		return ErrPRE2Budget
	}
	size := len(*directory) + extra
	if size <= cap(*directory) {
		return nil
	}
	if uint64(size) > math.MaxUint64/8 {
		return ErrPRE2Budget
	}
	if err := s.checkBudget(0, 0, uint64(size)*8); err != nil {
		return err
	}
	buffer := make([]uint64, len(*directory), size)
	copy(buffer, *directory)
	*directory = buffer
	return nil
}
func (s *PRE2System) newEmitter(d *PRE2Definition, ordinal uint32, prototype PRE2PrototypeID, key PRE2ModelKey, random *kkwerand.Transaction) (*pre2Emitter, error) {
	a, err := random.Next15()
	if err != nil {
		return nil, err
	}
	b, err := random.Next15()
	if err != nil {
		return nil, err
	}
	s.nextID++
	if s.nextID == 0 {
		return nil, p2err("实例身份耗尽")
	}
	source := d.emitters[ordinal]
	p := source.properties
	parameters := pre2Parameters{speed: p.Speed, variation: p.Variation, latitude: p2latitude(p.Latitude), gravity: p.Gravity, rate: max(p.EmissionRate, 0), life: p.LifeSpan, width: p.Width, length: p.Length}
	if d.plan.nodes[d.plan.groups[ordinal][0]].flags&0x20000 == 0 {
		parameters.longitude = p2store(p2add(p2f(math.Float32frombits(0x40490fdb)), p2f(math.Float32frombits(0x40490fdb))))
	}
	e := &pre2Emitter{id: s.nextID, definition: d, ordinal: ordinal, model: key, prototype: prototype, flags: source.public.NativeFlags, random: newPRE2Random(a<<16 | b&0xffff), parameters: parameters, world: classicIdentity48()}
	// M18每节点cursor冷初始化未闭；显式sentinel保既有冷F1公开兼容边界。
	e.modelTrackCache[7] = -1
	s.emitters[e.id] = e
	s.addEmitterSums(e)
	s.held = append(s.held, e.id)
	return e, nil
}
func p2latitude(value float32) float32 {
	return float32(float32(value*math.Float32frombits(0x40490fdb)) / float32(180))
}

func (s *PRE2System) RegisterPrototype(id PRE2PrototypeID, d *PRE2Definition, random *kkwerand.Transaction) error {
	if s == nil || id == 0 || d == nil || len(d.emitters) == 0 || random == nil {
		return p2err("原型构造输入无效")
	}
	if existing, ok := s.prototypes[id]; ok {
		if existing.definition.info.Key == d.info.Key {
			return nil
		}
		return p2err("原型身份已绑定另一正文")
	}
	count := uint64(len(d.emitters))
	if err := s.checkBudget(count, 0, count*528+64); err != nil {
		return err
	}
	if s.nextID > math.MaxUint64-count {
		return p2err("实例身份耗尽")
	}
	if err := s.reserveDirectory(&s.held, int(count)); err != nil {
		return err
	}
	p := &pre2Prototype{definition: d, emitters: make([]uint64, 0, len(d.emitters))}
	for ordinal := range d.emitters {
		e, err := s.newEmitter(d, uint32(ordinal), id, PRE2ModelKey{}, random)
		if err != nil {
			return err
		}
		p.emitters = append(p.emitters, e.id)
	}
	s.prototypes[id] = p
	s.sums.directoryBytes += pre2PrototypeBytes(p)
	return nil
}
func (s *PRE2System) CloneInstance(key PRE2ModelKey, prototype PRE2PrototypeID, random *kkwerand.Transaction) error {
	if s == nil || key.DocID == "" || len(key.DocID) > 128 || key.ModelInstanceID == 0 || key.Generation == 0 || random == nil {
		return p2err("模型clone身份无效")
	}
	p, ok := s.prototypes[prototype]
	if !ok {
		return p2err("原型未实际构造")
	}
	if _, ok = s.models[key]; ok {
		return p2err("模型身份已存在")
	}
	count := uint64(len(p.emitters))
	if err := s.checkBudget(count, 0, count*528+128); err != nil {
		return err
	}
	if s.nextID > math.MaxUint64-count {
		return p2err("实例身份耗尽")
	}
	if err := s.reserveDirectory(&s.held, int(count)); err != nil {
		return err
	}
	m := &pre2Model{definition: p.definition, emitters: make([]uint64, 0, len(p.emitters))}
	for ordinal, sourceID := range p.emitters {
		e, err := s.newEmitter(p.definition, uint32(ordinal), 0, key, random)
		if err != nil {
			return err
		}
		// 709740/709BA0复制静态参数；新构造的局部流、池和accumulator不复制。
		source := s.emitters[sourceID]
		e.parameters = source.parameters
		e.flags = source.flags & 0x79f
		m.emitters = append(m.emitters, e.id)
	}
	s.models[key] = m
	s.sums.directoryBytes += pre2ModelBytes(m)
	return nil
}
func p2remove(directory []uint64, id uint64) []uint64 {
	for i, v := range directory {
		if v == id {
			directory[i] = directory[len(directory)-1]
			return directory[:len(directory)-1]
		}
	}
	return directory
}
func (s *PRE2System) retireEmitter(id uint64) {
	e := s.emitters[id]
	if e == nil {
		return
	}
	if e.flags&0x100 != 0 {
		return
	}
	e.flags |= 0x100
	if e.flags&0x800 != 0 {
		s.retired = append(s.retired, id)
		s.active = p2remove(s.active, id)
	} else {
		s.held = p2remove(s.held, id)
		s.removeEmitterSums(e)
		delete(s.emitters, id)
	}
}
func (s *PRE2System) RetireInstance(key PRE2ModelKey) error {
	if s == nil {
		return p2err("系统未构造")
	}
	m, ok := s.models[key]
	if !ok {
		return p2err("模型不存在")
	}
	if m.retired {
		return nil
	}
	active := 0
	for _, id := range m.emitters {
		if e := s.emitters[id]; e != nil && e.flags&0x800 != 0 {
			active++
		}
	}
	if err := s.reserveDirectory(&s.retired, active); err != nil {
		return err
	}
	for _, id := range m.emitters {
		s.retireEmitter(id)
	}
	m.retired = true
	s.dropReleasedModels()
	return nil
}
func (s *PRE2System) ReleasePrototype(id PRE2PrototypeID) error {
	if s == nil {
		return p2err("系统未构造")
	}
	p, ok := s.prototypes[id]
	if !ok {
		return p2err("原型不存在")
	}
	for _, eid := range p.emitters {
		s.retireEmitter(eid)
	}
	s.sums.directoryBytes -= pre2PrototypeBytes(p)
	delete(s.prototypes, id)
	return nil
}
func (s *PRE2System) ModelReferences(key PRE2ModelKey) uint64 {
	if s == nil {
		return 0
	}
	m := s.models[key]
	if m == nil {
		return 0
	}
	var count uint64
	for _, id := range m.emitters {
		if s.emitters[id] != nil {
			count++
		}
	}
	return count
}
func (s *PRE2System) dropReleasedModels() {
	for key, m := range s.models {
		if m.retired && s.ModelReferences(key) == 0 {
			s.sums.directoryBytes -= pre2ModelBytes(m)
			delete(s.models, key)
		}
	}
}

func (s *PRE2System) Step(seconds float32) error {
	if s == nil || !p2finite(seconds) {
		return p2err("全局时间不是有限f32")
	}
	for i := len(s.active) - 1; i >= 0; i-- {
		e := s.emitters[s.active[i]]
		if err := s.globalStepEmitter(e, seconds); err != nil {
			return err
		}
	}
	for i := len(s.retired) - 1; i >= 0; i-- {
		id := s.retired[i]
		e := s.emitters[id]
		if err := s.globalStepEmitter(e, seconds); err != nil {
			return err
		}
		if len(e.live) == 0 {
			s.retired = p2remove(s.retired, id)
			s.removeEmitterSums(e)
			delete(s.emitters, id)
		}
	}
	s.dropReleasedModels()
	return s.checkBudget(0, 0, 0)
}
func (s *PRE2System) globalStepEmitter(e *pre2Emitter, seconds float32) error {
	if e.flags&0x40 == 0 {
		if err := s.stepEmitter(e, seconds); err != nil {
			return err
		}
	}
	e.flags &^= 0xc0
	return nil
}
func (s *PRE2System) ensurePool(e *pre2Emitter) error {
	value := float32(e.parameters.rate * math.Float32frombits(0x3f933333))
	value = float32(value * e.parameters.life)
	desired := p2ftouiLow32(value)
	if int(desired) <= len(e.particles) {
		return nil
	}
	capacity := uint64(1) << bits.Len32(uint32(desired-1))
	if desired == 0 {
		capacity = 0
	}
	oldCap := uint64(cap(e.particles))
	if capacity < oldCap {
		capacity = oldCap
	}
	if capacity > uint64(math.MaxInt)/40 {
		return ErrPRE2Budget
	}
	extra := capacity - oldCap
	// 候选旧池仍被引用时分配新池，先扣整个新池而非仅最终增量。
	if err := s.checkBudget(0, extra, capacity*40); err != nil {
		return err
	}
	oldLen := len(e.particles)
	s.removeEmitterSums(e)
	defer s.addEmitterSums(e)
	pool := make([]PRE2Particle, int(desired), int(capacity))
	copy(pool, e.particles)
	e.particles = pool
	live := make([]uint32, len(e.live), int(capacity))
	copy(live, e.live)
	e.live = live
	free := make([]uint32, len(e.free), int(capacity))
	copy(free, e.free)
	e.free = free
	for i := oldLen; i < int(desired); i++ {
		e.free = append(e.free, uint32(i))
	}
	e.poolShared = false
	return nil
}
func (s *PRE2System) spawnCount(e *pre2Emitter, count uint32, seconds float32) (uint32, error) {
	var spawned uint32
	if len(e.free) > 0 && count != 0 {
		e.detachPool()
	}
	for len(e.free) > 0 && count != 0 {
		count--
		slot := e.free[len(e.free)-1]
		e.free = e.free[:len(e.free)-1]
		e.live = append(e.live, slot)
		p, err := e.spawn(seconds)
		if err != nil {
			return spawned, err
		}
		e.particles[slot] = p
		spawned++
	}
	return spawned, nil
}
func (s *PRE2System) stepEmitter(e *pre2Emitter, seconds float32) error {
	if e.definition.emitters[e.ordinal].disabled != "" {
		// 冷编译停用的坏参数发射器只保源序槽：不建池、不发射，因而也没有可画粒子。
		e.flags &^= 0x21
		return nil
	}
	dt := max(float32(0), min(float32(.5), seconds))
	if e.flags&3 == 3 || e.flags&0x20 != 0 {
		if err := s.ensurePool(e); err != nil {
			return err
		}
	}
	if e.flags&0x20 != 0 && e.flags&0x180 == 0 {
		var value float32
		if p2finite(e.parameters.rate) {
			value = p2store(p2mul(p2f(s.options.Density), p2f(e.parameters.rate)))
		} else {
			// big.Float不表示NaN；这里承接同一次乘法的IEEE结果，仍只在原fstp处落f32。
			value = float32(float64(s.options.Density) * float64(e.parameters.rate))
		}
		n := p2ftouiLow32(value)
		if _, err := s.spawnCount(e, n, 0); err != nil {
			return err
		}
		e.flags &^= 0x20
	}
	if e.flags&3 == 3 && e.flags&0x180 == 0 {
		rateDT := float32(e.parameters.rate * dt)
		if p2finite(rateDT) && p2finite(e.accumulator) {
			value := p2add(p2mul(p2f(s.options.Density), p2f(rateDT)), p2f(e.accumulator))
			e.accumulator = p2store(value)
		} else {
			// 非有限值沿原乘加继续，不把累计NaN归零或传给big.Float。
			e.accumulator = float32(float64(s.options.Density)*float64(rateDT) + float64(e.accumulator))
		}
		n := p2ftouiLow32(e.accumulator)
		spawned, err := s.spawnCount(e, n, dt)
		if err != nil {
			return err
		}
		e.accumulator = float32(e.accumulator - float32(spawned))
	}
	definition := e.definition.emitters[e.ordinal].public
	if len(e.live) > 0 {
		e.detachPool()
	}
	for i := 0; i < len(e.live); {
		slot := e.live[i]
		p := &e.particles[slot]
		age := float32(p.Age + dt)
		p.Age = age
		for p.Stage < 2 && age > math.Float32frombits(definition.Stages[p.Stage].Words[11]) {
			p.Stage++
		}
		if age >= e.parameters.life || p.Stage >= 2 {
			e.free = append(e.free, slot)
			e.live[i] = e.live[len(e.live)-1]
			e.live = e.live[:len(e.live)-1]
			continue
		}
		p.integrate(e.parameters.gravity, dt)
		i++
	}
	if len(e.live) == 0 && uint64(s.aux.next())*32>>32 == 0 {
		s.removeEmitterSums(e)
		e.particles = nil
		e.live = nil
		e.free = nil
		e.poolShared = false
		s.addEmitterSums(e)
	}
	e.flags &^= 1
	return nil
}
func (p *PRE2Particle) integrate(gravity, dt float32) {
	// 原19DDE0每步落f32；共同运动核不按节点域重排或延迟舍入。
	vz := p.Velocity[2]
	for i := 0; i < 2; i++ {
		move := float32(p.Velocity[i] * dt)
		p.Position[i] = float32(move + p.Position[i])
	}
	move := float32(vz * dt)
	gdt := float32(gravity * dt)
	gdt2 := float32(gdt * dt)
	half := float32(gdt2 * float32(.5))
	move = float32(move - half)
	p.Position[2] = float32(move + p.Position[2])
	p.Velocity[2] = float32(vz - gdt)
}
