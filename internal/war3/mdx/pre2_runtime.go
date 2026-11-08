package mdx

import (
	"math"
	"slices"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type pre2Parameters struct {
	speed, variation, latitude, longitude, gravity, rate, life, width, length float32
}
type pre2Emitter struct {
	*pre2EmitterState
	*pre2EmitterIdentity
	nodeDomain       ClassicNodeDomain
	visibilityDomain PRE2VisibilityDomain
	flags            uint32
	headShared       bool
	stateShared      bool
	resident         bool
}

// 固定身份由newEmitter完整构造后只读，小头分离后仍借用该身份。
type pre2EmitterIdentity struct {
	id         uint64
	definition *PRE2Definition
	ordinal    uint32
	model      PRE2ModelKey
	prototype  PRE2PrototypeID
}

type pre2EmitterState struct {
	modelTrackCache [8]int
	random          pre2Random
	parameters      pre2Parameters
	accumulator     float32
	world           ClassicMatrix48
	sortCenter      [3]float32
	particles       []PRE2Particle
	// slots前缀为live，后缀依次保存free栈顶到栈底；live只借同一目录。
	live, slots      []uint32
	poolShared       bool
	residentCapacity uint32
	residentSerial   uint64
}

// 原型头及其ID目录在完整构造后只读；释放只删除所属系统的map项。
type pre2Prototype struct {
	definition *PRE2Definition
	emitters   []uint64
}
type pre2Model struct {
	definition *PRE2Definition
	// ID目录在模型构造后只读，小头分离后仍借用该目录。
	emitters              []uint64
	headShared            bool
	retired               bool
	resident              bool
	time                  ClassicTime
	published             bool
	nodeDomain            ClassicNodeDomain
	nodeDomainBound       bool
	visibilityDomain      PRE2VisibilityDomain
	visibilityDomainBound bool
}

// 身份索引只随真实插删分离；共享位也约束BeginStep临时浅拷贝所指的源根。
type pre2EmitterIndex struct {
	slots  map[uint64]int
	shared bool
}

// PRE2System由宿主共同逻辑owner独占；三个目录及aux属于进程，而非某个文档或渲染器。
type PRE2System struct {
	options               PRE2SystemOptions
	configuredBudget      PRE2Budget
	stamp                 PRE2ClockStamp
	nextID                uint64
	aux                   pre2Random
	prototypes            map[PRE2PrototypeID]*pre2Prototype
	models                []*pre2Model
	modelIndex            *pre2ModelIndex
	freeModelHeads        []pre2Model
	emitters              []*pre2Emitter
	emitterIndex          *pre2EmitterIndex
	freeEmitterHeads      []pre2Emitter
	freeEmitterStates     []pre2EmitterState
	held, active, retired []uint64
	sums                  pre2BudgetSums
	residentDocs          *pre2ResidentDocs
	residentUpdates       []PRE2ResidentUpdate
	residentUpdatesDirty  bool
	residentFrame         *PRE2ResidentFrame
}

// CPU池与GPU请求分别计数，共用既有粒子条数策略。
type pre2BudgetSums struct {
	allocated, resident uint64
}

func (s *PRE2System) addEmitterSums(e *pre2Emitter) {
	s.sums.allocated += uint64(cap(e.particles))
}

func (s *PRE2System) removeEmitterSums(e *pre2Emitter) {
	s.sums.allocated -= uint64(cap(e.particles))
}

func NewPRE2System(options PRE2SystemOptions) (*PRE2System, error) {
	if !p2finite(options.Density) || options.Density < 0 {
		return nil, p2err("密度必须为有限非负值")
	}
	return &PRE2System{options: options, configuredBudget: options.Budget, aux: newPRE2Random(0), prototypes: map[PRE2PrototypeID]*pre2Prototype{}, modelIndex: &pre2ModelIndex{slots: map[PRE2ModelKey]int{}}, emitterIndex: &pre2EmitterIndex{slots: map[uint64]int{}}}, nil
}

func (s *PRE2System) getEmitter(id uint64) *pre2Emitter {
	slot, exists := s.emitterIndex.slots[id]
	if !exists {
		return nil
	}
	return s.emitters[slot]
}

func (s *PRE2System) detachEmitterIndex() {
	if !s.emitterIndex.shared {
		return
	}
	index := &pre2EmitterIndex{slots: make(map[uint64]int, len(s.emitters))}
	for id, slot := range s.emitterIndex.slots {
		index.slots[id] = slot
	}
	s.emitterIndex = index
}

func (s *PRE2System) insertEmitter(e *pre2Emitter) {
	s.detachEmitterIndex()
	s.emitterIndex.slots[e.id] = len(s.emitters)
	s.emitters = append(s.emitters, e)
}

func (s *PRE2System) removeEmitter(id uint64) {
	slot, exists := s.emitterIndex.slots[id]
	if !exists {
		return
	}
	s.detachEmitterIndex()
	last := len(s.emitters) - 1
	if slot != last {
		moved := s.emitters[last]
		s.emitters[slot] = moved
		s.emitterIndex.slots[moved.id] = slot
	}
	s.emitters[last] = nil
	s.emitters = s.emitters[:last]
	delete(s.emitterIndex.slots, id)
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
		pairs := [][3]*uint64{{&requested.MaxEmitters, &ceiling.MaxEmitters, &effective.MaxEmitters}, {&requested.MaxParticles, &ceiling.MaxParticles, &effective.MaxParticles}}
		for _, p := range pairs {
			if *p[0] != 0 {
				if *p[1] != 0 && *p[0] > *p[1] {
					return nil, ErrPRE2Budget
				}
				*p[2] = *p[0]
			}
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
	out.residentUpdates = nil
	out.residentUpdatesDirty = false
	out.residentFrame = nil
	return out, nil
}

// NarrowStepBudget只收窄同一未接纳独占候选；零保持当前额，快照额仅约束后续Snapshot。
func (s *PRE2System) NarrowStepBudget(stamp PRE2ClockStamp, upper PRE2Budget) error {
	if s == nil || stamp.DocID == "" || stamp != s.stamp {
		return p2err("预算收窄必须绑定当前完整逻辑候选")
	}
	probe := *s
	pairs := [][2]*uint64{{&upper.MaxEmitters, &probe.options.Budget.MaxEmitters}, {&upper.MaxParticles, &probe.options.Budget.MaxParticles}}
	for _, p := range pairs {
		if *p[0] != 0 && (*p[1] == 0 || *p[0] < *p[1]) {
			*p[1] = *p[0]
		}
	}
	if err := probe.checkBudget(0, 0); err != nil {
		return err
	}
	s.options.Budget = probe.options.Budget
	return nil
}

func (s *PRE2System) WarmClone() (*PRE2System, error) {
	if s == nil {
		return nil, p2err("系统未构造")
	}
	out := *s
	// 已占用槽仍按首写分离；未用后缀只供源根分配。
	out.freeModelHeads = nil
	out.freeEmitterHeads = nil
	out.freeEmitterStates = nil
	if s.residentDocs != nil {
		s.residentDocs.shared = true
	}
	// 只共享旧命令前缀，兄弟候选各自追加。
	out.residentUpdates = slices.Clip(s.residentUpdates)
	out.held = p2copyDirectory(s.held)
	out.active = p2copyDirectory(s.active)
	out.retired = p2copyDirectory(s.retired)
	out.prototypes = make(map[PRE2PrototypeID]*pre2Prototype, len(s.prototypes))
	for id, p := range s.prototypes {
		out.prototypes[id] = p
	}
	s.modelIndex.shared = true
	out.models = make([]*pre2Model, len(s.models))
	copy(out.models, s.models)
	// 共享位落在指针列共同引用的小头上，临时预算浅拷贝也标记真实源根。
	for _, m := range out.models {
		if !m.headShared {
			m.headShared = true
		}
	}
	s.emitterIndex.shared = true
	out.emitters = make([]*pre2Emitter, len(s.emitters))
	copy(out.emitters, s.emitters)
	for _, e := range out.emitters {
		if !e.headShared {
			e.headShared = true
			e.stateShared = true
		}
	}
	return &out, nil
}

// 已独占小头的发射器首次参数写只分离状态；粒子和槽目录延迟到实际写入。
func (s *PRE2System) detachEmitterState(e *pre2Emitter) {
	if !e.stateShared {
		return
	}
	state := takePRE2WriteSlot(&s.freeEmitterStates, len(s.emitters))
	*state = *e.pre2EmitterState
	if state.particles != nil || state.slots != nil {
		state.poolShared = true
	}
	e.pre2EmitterState = state
	e.stateShared = false
}

// 首次写共享池时只复制粒子和槽目录，保留实际容量与live前缀。
func (s *PRE2System) detachPool(e *pre2Emitter) {
	s.detachEmitterState(e)
	if !e.poolShared {
		return
	}
	particles, slots := newPRE2Pool(len(e.particles), cap(e.particles))
	copy(particles, e.particles)
	copy(slots, e.slots)
	e.particles, e.slots, e.live = particles, slots, slots[:len(e.live)]
	e.poolShared = false
}

func p2copyDirectory(source []uint64) []uint64 {
	out := make([]uint64, len(source))
	copy(out, source)
	return out
}
func (s *PRE2System) Cost() PRE2Cost {
	if s == nil {
		return PRE2Cost{}
	}
	c := PRE2Cost{PrototypeCount: uint64(len(s.prototypes)), ModelCount: uint64(len(s.models)), EmitterCount: uint64(len(s.emitters))}
	c.ResidentCapacity = s.sums.resident
	for _, e := range s.emitters {
		if e.resident {
			c.ResidentEmitters++
			continue
		}
		c.AllocatedParticles += uint64(cap(e.particles))
		c.LiveParticles += uint64(len(e.live))
	}
	return c
}

func (s *PRE2System) checkBudget(extraEmitters, extraParticles uint64) error {
	b := s.options.Budget
	within := func(now, extra, limit uint64) bool {
		return extra <= math.MaxUint64-now && (limit == 0 || now+extra <= limit)
	}
	if !within(uint64(len(s.emitters)), extraEmitters, b.MaxEmitters) || !within(s.sums.allocated+s.sums.resident, extraParticles, b.MaxParticles) {
		return ErrPRE2Budget
	}
	return nil
}

// 目录沿标准摊还扩容复用后续append预留，保留索引表示范围约束。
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
	*directory = slices.Grow(*directory, extra)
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
	e := &pre2Emitter{pre2EmitterIdentity: &pre2EmitterIdentity{id: s.nextID, definition: d, ordinal: ordinal, model: key, prototype: prototype}, flags: source.public.NativeFlags, pre2EmitterState: &pre2EmitterState{random: newPRE2Random(a<<16 | b&0xffff), parameters: parameters, world: classicIdentity48()}}
	// M18每节点cursor冷初始化未闭；显式sentinel保既有冷F1公开兼容边界。
	e.modelTrackCache[7] = -1
	s.insertEmitter(e)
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
	if err := s.checkBudget(count, 0); err != nil {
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
	if s.getModel(key) != nil {
		return p2err("模型身份已存在")
	}
	count := uint64(len(p.emitters))
	if err := s.checkBudget(count, 0); err != nil {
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
		source := s.getEmitter(sourceID)
		e.parameters = source.parameters
		e.flags = source.flags & 0x79f
		m.emitters = append(m.emitters, e.id)
	}
	s.insertModel(key, m)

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
	e := s.getEmitter(id)
	if e == nil {
		return
	}
	if e.resident {
		s.retireResidentEmitter(e)
		return
	}
	if e.flags&0x100 != 0 {
		return
	}
	e = s.writableEmitter(id)
	e.flags |= 0x100
	if e.flags&0x800 != 0 {
		s.retired = append(s.retired, id)
		s.active = p2remove(s.active, id)
	} else {
		s.held = p2remove(s.held, id)
		s.removeEmitterSums(e)
		s.removeEmitter(id)
	}
}
func (s *PRE2System) RetireInstance(key PRE2ModelKey) error {
	if s == nil {
		return p2err("系统未构造")
	}
	m := s.getModel(key)
	if m == nil {
		return p2err("模型不存在")
	}
	if m.retired {
		return nil
	}
	active := 0
	for _, id := range m.emitters {
		if e := s.getEmitter(id); e != nil && !e.resident && e.flags&0x800 != 0 {
			active++
		}
	}
	if err := s.reserveDirectory(&s.retired, active); err != nil {
		return err
	}
	for _, id := range m.emitters {
		s.retireEmitter(id)
	}
	m = s.writableModel(key, m)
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

	delete(s.prototypes, id)
	return nil
}
func (s *PRE2System) ModelReferences(key PRE2ModelKey) uint64 {
	if s == nil {
		return 0
	}
	m := s.getModel(key)
	if m == nil {
		return 0
	}
	var count uint64
	for _, id := range m.emitters {
		if s.getEmitter(id) != nil {
			count++
		}
	}
	return count
}
func (s *PRE2System) dropReleasedModels() {
	for slot := 0; slot < len(s.models); {
		m := s.models[slot]
		if m.retired && s.ModelReferences(s.modelIndex.keys[slot]) == 0 {
			s.removeModel(slot)
			continue
		}
		slot++
	}
}

func (s *PRE2System) Step(seconds float32) error {
	if s == nil || !p2finite(seconds) {
		return p2err("全局时间不是有限f32")
	}
	for i := len(s.active) - 1; i >= 0; i-- {
		e := s.writableEmitter(s.active[i])
		if err := s.globalStepEmitter(e, seconds); err != nil {
			return err
		}
	}
	for i := len(s.retired) - 1; i >= 0; i-- {
		id := s.retired[i]
		e := s.writableEmitter(id)
		if err := s.globalStepEmitter(e, seconds); err != nil {
			return err
		}
		if len(e.live) == 0 {
			s.retired = p2remove(s.retired, id)
			s.removeEmitterSums(e)
			s.removeEmitter(id)
		}
	}
	s.dropReleasedModels()
	return s.checkBudget(0, 0)
}

// 调用方持当前分支的独占小头，才能清理本轮标记或推进粒子。
func (s *PRE2System) globalStepEmitter(e *pre2Emitter, seconds float32) error {
	if e.flags&0x40 == 0 {
		if err := s.stepEmitter(e, seconds); err != nil {
			return err
		}
	}
	e.flags &^= 0xc0
	return nil
}
func pre2PoolSlots(p pre2Parameters) uint32 {
	value := float32(p.rate * math.Float32frombits(0x3f933333))
	return p2ftouiLow32(float32(value * p.life))
}

func (s *PRE2System) ensurePool(e *pre2Emitter) error {
	desired := pre2PoolSlots(e.parameters)
	if int(desired) <= len(e.particles) {
		return nil
	}
	capacity := uint64(desired)
	oldCap := uint64(cap(e.particles))
	if capacity > uint64(math.MaxInt)/40 {
		return ErrPRE2Budget
	}
	extra := capacity - oldCap
	// 只分配实际槽数，继续按真实容量检查粒子条数。
	if err := s.checkBudget(0, extra); err != nil {
		return err
	}
	oldLen := len(e.particles)
	s.detachEmitterState(e)
	s.removeEmitterSums(e)
	defer s.addEmitterSums(e)
	pool, slots := newPRE2Pool(int(desired), int(capacity))
	copy(pool, e.particles)
	e.particles = pool
	liveCount := len(e.live)
	copy(slots, e.live)
	freeStart := liveCount
	for i := int(desired); i > oldLen; i-- {
		slots[freeStart] = uint32(i - 1)
		freeStart++
	}
	copy(slots[freeStart:], e.slots[liveCount:])
	e.slots, e.live = slots, slots[:liveCount]
	e.poolShared = false
	return nil
}
func (s *PRE2System) spawnCount(e *pre2Emitter, count uint32, seconds float32) (uint32, error) {
	var spawned uint32
	if len(e.live) < len(e.slots) && count != 0 {
		s.detachPool(e)
	}
	for len(e.live) < len(e.slots) && count != 0 {
		count--
		slot := e.slots[len(e.live)]
		e.live = e.slots[:len(e.live)+1]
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
		value := float32(float64(s.options.Density) * float64(e.parameters.rate))
		n := p2ftouiLow32(value)
		if _, err := s.spawnCount(e, n, 0); err != nil {
			return err
		}
		e.flags &^= 0x20
	}
	if e.flags&3 == 3 && e.flags&0x180 == 0 {
		s.detachEmitterState(e)
		rateDT := float32(e.parameters.rate * dt)
		// 密度乘加用binary64中间值，累计仍在原位置落f32，并保留非有限值传播。
		value := float64(float64(s.options.Density) * float64(rateDT))
		e.accumulator = float32(value + float64(e.accumulator))
		n := p2ftouiLow32(e.accumulator)
		spawned, err := s.spawnCount(e, n, dt)
		if err != nil {
			return err
		}
		e.accumulator = float32(e.accumulator - float32(spawned))
	}
	definition := e.definition.emitters[e.ordinal].public
	if len(e.live) > 0 {
		s.detachPool(e)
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
			last := len(e.live) - 1
			e.live[i] = e.live[last]
			e.slots[last] = slot
			e.live = e.slots[:last]
			continue
		}
		p.integrate(e.parameters.gravity, dt)
		i++
	}
	if len(e.live) == 0 && uint64(s.aux.next())*32>>32 == 0 {
		if e.particles != nil || e.slots != nil {
			s.detachEmitterState(e)
			s.removeEmitterSums(e)
			e.particles = nil
			e.live = nil
			e.slots = nil
			e.poolShared = false
			s.addEmitterSums(e)
		}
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
