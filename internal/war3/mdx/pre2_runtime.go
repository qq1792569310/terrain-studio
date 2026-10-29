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
}
type pre2Prototype struct {
	definition *PRE2Definition
	emitters   []uint64
}
type pre2Model struct {
	definition            *PRE2Definition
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
		v := *p
		v.emitters = append([]uint64(nil), p.emitters...)
		out.prototypes[id] = &v
	}
	out.models = make(map[PRE2ModelKey]*pre2Model, len(s.models))
	for key, m := range s.models {
		v := *m
		v.emitters = append([]uint64(nil), m.emitters...)
		out.models[key] = &v
	}
	out.emitters = make(map[uint64]*pre2Emitter, len(s.emitters))
	for id, e := range s.emitters {
		v := *e
		v.particles = make([]PRE2Particle, len(e.particles), cap(e.particles))
		copy(v.particles, e.particles)
		v.live = make([]uint32, len(e.live), cap(e.live))
		copy(v.live, e.live)
		v.free = make([]uint32, len(e.free), cap(e.free))
		copy(v.free, e.free)
		out.emitters[id] = &v
	}
	return &out, nil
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
	c := PRE2Cost{PrototypeCount: uint64(len(s.prototypes)), ModelCount: uint64(len(s.models)), EmitterCount: uint64(len(s.emitters)), RuntimeBytes: max(uint64(256), uint64(unsafe.Sizeof(*s))) + uint64(cap(s.held)+cap(s.active)+cap(s.retired))*8}
	for _, e := range s.emitters {
		c.AllocatedParticles += uint64(cap(e.particles))
		c.LiveParticles += uint64(len(e.live))
		c.RuntimeBytes += 512 + uint64(cap(e.particles))*32 + uint64(cap(e.live)+cap(e.free))*4
	}
	for _, m := range s.models {
		c.RuntimeBytes += 128 + uint64(len(m.emitters))*8
	}
	for _, p := range s.prototypes {
		c.RuntimeBytes += 64 + uint64(len(p.emitters))*8
	}
	return c
}
func (s *PRE2System) checkBudget(extraEmitters, extraParticles, extraBytes uint64) error {
	c := s.Cost()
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
	s.held = append(s.held, e.id)
	return e, nil
}
func p2latitude(value float32) float32 {
	return p2store(p2mul(p2mul(p2f(math.Float32frombits(0x40490fdb)), p2f(value)), p2f(math.Float32frombits(0x3bb60b61))))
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
	desired, err := p2trunc(p2mul(p2mul(p2f(e.parameters.life), p2f(e.parameters.rate)), p2f(math.Float32frombits(0x3f933333))))
	if err != nil {
		return err
	}
	if desired < 0 {
		return p2err("粒子池数量为负")
	}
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
	if err = s.checkBudget(0, extra, capacity*40); err != nil {
		return err
	}
	oldLen := len(e.particles)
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
	return nil
}
func (s *PRE2System) spawnCount(e *pre2Emitter, count int32, seconds float32) (int32, error) {
	var spawned int32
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
	dt := max(float32(0), min(float32(.5), seconds))
	if e.flags&3 == 3 || e.flags&0x20 != 0 {
		if err := s.ensurePool(e); err != nil {
			return err
		}
	}
	if e.flags&0x20 != 0 && e.flags&0x180 == 0 {
		n, err := p2trunc(p2mul(p2f(s.options.Density), p2f(e.parameters.rate)))
		if err != nil {
			return err
		}
		if _, err = s.spawnCount(e, n, 0); err != nil {
			return err
		}
	}
	e.flags &^= 0x20
	if e.flags&3 == 3 && e.flags&0x180 == 0 {
		value := p2add(p2mul(p2mul(p2f(s.options.Density), p2f(e.parameters.rate)), p2f(dt)), p2f(e.accumulator))
		e.accumulator = p2store(value)
		n, err := p2trunc(value)
		if err != nil {
			return err
		}
		spawned, err := s.spawnCount(e, n, dt)
		if err != nil {
			return err
		}
		e.accumulator = p2store(p2sub(p2f(e.accumulator), p2i(int64(spawned))))
	}
	definition := e.definition.emitters[e.ordinal].public
	for i := 0; i < len(e.live); {
		slot := e.live[i]
		p := &e.particles[slot]
		age := p2add(p2f(p.Age), p2f(dt))
		p.Age = p2store(age)
		for p.Stage < 2 && age.Cmp(p2f(math.Float32frombits(definition.Stages[p.Stage].Words[11]))) > 0 {
			p.Stage++
		}
		if age.Cmp(p2f(e.parameters.life)) >= 0 || p.Stage >= 2 {
			e.free = append(e.free, slot)
			e.live[i] = e.live[len(e.live)-1]
			e.live = e.live[:len(e.live)-1]
			continue
		}
		p.integrateForNodeDomain(e.parameters.gravity, dt, e.nodeDomain)
		i++
	}
	if len(e.live) == 0 && uint64(s.aux.next())*32>>32 == 0 {
		e.particles = nil
		e.live = nil
		e.free = nil
	}
	e.flags &^= 1
	return nil
}
func (p *PRE2Particle) integrate(gravity, dt float32) {
	p.integrateForNodeDomain(gravity, dt, ClassicNodeLegacy)
}
func (p *PRE2Particle) integrateForNodeDomain(gravity, dt float32, domain ClassicNodeDomain) {
	for i := 0; i < 2; i++ {
		if domain == ClassicNodeGameArithmetic && !nativeNodeFinite(p.Velocity[i], p.Position[i]) {
			p.Position[i] = float32(float64(dt)*float64(p.Velocity[i]) + float64(p.Position[i]))
		} else {
			p.Position[i] = p2store(p2add(p2mul(p2f(dt), p2f(p.Velocity[i])), p2f(p.Position[i])))
		}
	}
	gdt := p2mul(p2f(dt), p2f(gravity))
	if domain == ClassicNodeGameArithmetic && !nativeNodeFinite(p.Velocity[2], p.Position[2]) {
		gdt64, _ := gdt.Float64()
		p.Position[2] = float32((float64(p.Velocity[2])-gdt64*.5)*float64(dt) + float64(p.Position[2]))
		p.Velocity[2] = float32(float64(p.Velocity[2]) - gdt64)
	} else {
		p.Position[2] = p2store(p2add(p2mul(p2sub(p2f(p.Velocity[2]), p2mul(gdt, p2f(.5))), p2f(dt)), p2f(p.Position[2])))
		p.Velocity[2] = p2store(p2sub(p2f(p.Velocity[2]), gdt))
	}
}
