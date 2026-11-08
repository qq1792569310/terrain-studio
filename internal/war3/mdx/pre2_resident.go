package mdx

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math"
	"sort"
)

type PRE2ResidentEmitter struct {
	DefinitionKey                                  ClassicDefinitionKey
	ModelInstanceID, EmitterInstanceID, Generation uint64
	SourceOrdinal, InitialSeed                     uint32
}

type PRE2ResidentUpdate struct {
	EmitterInstanceID, Serial                      uint64
	NodeWorld                                      ClassicMatrix48
	SortCenter                                     [3]float32
	RuntimeFlags, Capacity                         uint32
	Seconds, Speed, Variation, Latitude, Longitude float32
	Gravity, Rate, Life, Width, Length, Density    float32
}

// PRE2ResidentCatalog只持同文档存续发射器的冷身份。
type PRE2ResidentCatalog struct {
	emitters []PRE2ResidentEmitter
	digest   [32]byte
}

func (c *PRE2ResidentCatalog) EmitterCount() int {
	if c == nil {
		return 0
	}
	return len(c.emitters)
}

func (c *PRE2ResidentCatalog) BorrowEmitter(i int) (PRE2ResidentEmitter, error) {
	if c == nil || i < 0 || i >= len(c.emitters) {
		return PRE2ResidentEmitter{}, p2err("驻留发射器索引越界")
	}
	return c.emitters[i], nil
}

// PRE2ResidentFrame冻结冷目录和本次实际参数命令，摘要不包含GPU粒子正文。
type PRE2ResidentFrame struct {
	stamp        PRE2ClockStamp
	catalog      *PRE2ResidentCatalog
	updates      []PRE2ResidentUpdate
	updateDigest [32]byte
	digest       [32]byte
}

func (f *PRE2ResidentFrame) Info() PRE2SnapshotInfo {
	if f == nil {
		return PRE2SnapshotInfo{}
	}
	info := pre2SnapshotInfo(f.stamp)
	info.Digest = f.digest
	return info
}

func (f *PRE2ResidentFrame) Catalog() *PRE2ResidentCatalog {
	if f == nil {
		return nil
	}
	return f.catalog
}

func (f *PRE2ResidentFrame) EmitterCount() int { return f.Catalog().EmitterCount() }

func (f *PRE2ResidentFrame) BorrowEmitter(i int) (PRE2ResidentEmitter, error) {
	return f.Catalog().BorrowEmitter(i)
}

func (f *PRE2ResidentFrame) UpdateCount() int {
	if f == nil {
		return 0
	}
	return len(f.updates)
}

func (f *PRE2ResidentFrame) BorrowUpdate(i int) (PRE2ResidentUpdate, error) {
	if f == nil || i < 0 || i >= len(f.updates) {
		return PRE2ResidentUpdate{}, p2err("驻留参数命令索引越界")
	}
	return f.updates[i], nil
}

// Reframe只重封同一真实姿态的帧头，保留原参数命令及其推进序号。
func (f *PRE2ResidentFrame) Reframe(stamp PRE2ClockStamp) (*PRE2ResidentFrame, error) {
	if f == nil || f.catalog == nil {
		return nil, p2err("驻留帧未冻结")
	}
	old := f.stamp
	if stamp == old {
		return f, nil
	}
	if stamp.DocID != old.DocID || stamp.Revision != old.Revision || stamp.TerrainOrder != old.TerrainOrder ||
		stamp.SimulationRevision != old.SimulationRevision || stamp.PosePublishSerial != old.PosePublishSerial ||
		stamp.SampleSerial <= old.SampleSerial || stamp.StepSerial < old.StepSerial {
		return nil, p2err("驻留帧重封身份不符")
	}
	out := *f
	out.stamp = stamp
	out.digest = out.frameDigest()
	return &out, nil
}

func (f *PRE2ResidentFrame) frameDigest() [32]byte {
	h := p2hash{h: sha256.New()}
	h.text("V3-PRE2-RESIDENT-FRAME-1\x00")
	h.stamp(f.stamp)
	h.raw(f.catalog.digest[:])
	h.raw(f.updateDigest[:])
	return h.sum()
}

// ResidentSupported按编译后的发射器与阶段决定整实例资格。
func (d *PRE2Definition) ResidentSupported() bool {
	if d == nil || len(d.emitters) == 0 {
		return false
	}
	for _, e := range d.emitters {
		if e.disabled != "" || e.properties.LifeSpan <= 0 {
			return false
		}
		for _, stage := range e.public.Stages {
			start, end := math.Float32frombits(stage.Words[10]), math.Float32frombits(stage.Words[11])
			reciprocal, scaleDelta := math.Float32frombits(stage.Words[9]), math.Float32frombits(stage.Words[8])
			if !p2finite(start) || !p2finite(end) || start >= end || !p2finite(reciprocal) || !p2finite(scaleDelta) {
				return false
			}
		}
	}
	return true
}

type pre2ResidentDoc struct {
	count   int
	catalog *PRE2ResidentCatalog
}

type pre2ResidentDocs struct {
	docs   map[string]pre2ResidentDoc
	shared bool
}

func (s *PRE2System) detachResidentDocs() {
	if s.residentDocs == nil {
		s.residentDocs = &pre2ResidentDocs{docs: make(map[string]pre2ResidentDoc)}
	} else if s.residentDocs.shared {
		s.residentDocs = &pre2ResidentDocs{docs: maps.Clone(s.residentDocs.docs)}
	}
}

func (s *PRE2System) changeResidentMembership(doc string, delta int) {
	s.detachResidentDocs()
	count := s.residentDocs.docs[doc].count + delta
	if count == 0 {
		delete(s.residentDocs.docs, doc)
	} else {
		s.residentDocs.docs[doc] = pre2ResidentDoc{count: count}
	}
	if doc == s.stamp.DocID {
		s.residentFrame = nil
	}
}

func (s *PRE2System) EnableResidentInstance(key PRE2ModelKey) error {
	if s == nil {
		return p2err("系统未构造")
	}
	m := s.getModel(key)
	if m == nil || m.retired || m.published || m.nodeDomainBound || m.visibilityDomainBound {
		return p2err("驻留模式只接受尚未发布的存续实例")
	}
	if m.resident {
		return nil
	}
	if !m.definition.ResidentSupported() {
		return fmt.Errorf("%w：定义含停用或退化发射器", ErrPRE2Unsupported)
	}
	for _, id := range m.emitters {
		e := s.getEmitter(id)
		if e == nil || e.particles != nil || e.slots != nil {
			return p2err("驻留模式要求冷发射器且无CPU池")
		}
	}
	for _, id := range m.emitters {
		s.writableEmitter(id).resident = true
	}
	m = s.writableModel(key, m)
	m.resident = true
	s.changeResidentMembership(key.DocID, len(m.emitters))
	return nil
}

func (s *PRE2System) retireResidentEmitter(e *pre2Emitter) {
	// 驻留始终不进CPU步进目录；真实删除由GPU完成边界负责释放。
	s.held = p2remove(s.held, e.id)
	s.sums.resident -= uint64(e.residentCapacity)
	s.removeEmitter(e.id)
	s.changeResidentMembership(e.model.DocID, -1)
	if len(s.residentUpdates) != 0 && e.model.DocID == s.stamp.DocID && e.residentSerial == s.stamp.PosePublishSerial {
		s.residentUpdatesDirty = true
	}
}

func (s *PRE2System) checkResidentPublication(e *pre2Emitter) error {
	if s.stamp.DocID != e.model.DocID || s.stamp.PosePublishSerial <= e.residentSerial {
		return p2err("驻留参数发布不属于同文档的新姿态")
	}
	return nil
}

func (s *PRE2System) publishResidentUpdate(e *pre2Emitter, delta float32) error {
	p := e.parameters
	flags := e.flags &^ (0x40 | 0x80)
	seconds := float32(0)
	if math.Abs(float64(delta)) < math.Ldexp(1, -22) {
		// 参数更新不消费暂停前已经触发的爆发。
		flags |= 0x80
		e.flags = flags
	} else {
		if flags&3 == 3 || flags&0x20 != 0 {
			if desired := pre2PoolSlots(p); desired > e.residentCapacity {
				extra := uint64(desired - e.residentCapacity)
				if uint64(desired) > uint64(math.MaxInt)/40 {
					return ErrPRE2Budget
				}
				if err := s.checkBudget(0, extra); err != nil {
					return err
				}
				s.sums.resident += extra
				e.residentCapacity = desired
			}
		}
		flags |= 0x40 | 0x800
		seconds = max(float32(0), min(float32(.5), delta))
		e.flags = flags &^ (1 | 0x20 | 0x40)
	}
	e.residentSerial = s.stamp.PosePublishSerial
	s.residentUpdates = append(s.residentUpdates, PRE2ResidentUpdate{
		EmitterInstanceID: e.id, Serial: e.residentSerial, NodeWorld: e.world, SortCenter: e.sortCenter,
		RuntimeFlags: flags, Capacity: e.residentCapacity, Seconds: seconds, Density: s.options.Density,
		Speed: p.speed, Variation: p.variation, Latitude: p.latitude, Longitude: p.longitude,
		Gravity: p.gravity, Rate: p.rate, Life: p.life, Width: p.width, Length: p.length,
	})
	s.residentFrame = nil
	return nil
}

func (s *PRE2System) residentCatalog(doc string) *PRE2ResidentCatalog {
	if s.residentDocs == nil {
		return nil
	}
	entry, ok := s.residentDocs.docs[doc]
	if !ok || entry.catalog != nil {
		return entry.catalog
	}
	catalog := &PRE2ResidentCatalog{emitters: make([]PRE2ResidentEmitter, 0, entry.count)}
	for _, e := range s.emitters {
		if !e.resident || e.model.DocID != doc {
			continue
		}
		// GPU种子独立派生，保留构造已经消费的两词及CPU局部流。
		seed := e.random.value ^ uint32(e.id*0x9e3779b9) ^ uint32(e.id>>32)
		if seed == 0 {
			seed = 1
		}
		catalog.emitters = append(catalog.emitters, PRE2ResidentEmitter{
			DefinitionKey: e.definition.info.Key, ModelInstanceID: e.model.ModelInstanceID,
			EmitterInstanceID: e.id, Generation: e.model.Generation, SourceOrdinal: e.ordinal, InitialSeed: seed,
		})
	}
	sort.Slice(catalog.emitters, func(i, j int) bool {
		return catalog.emitters[i].EmitterInstanceID < catalog.emitters[j].EmitterInstanceID
	})
	h := p2hash{h: sha256.New()}
	h.text("V3-PRE2-RESIDENT-CATALOG-1\x00")
	h.text(doc)
	h.u64(uint64(len(catalog.emitters)))
	for _, e := range catalog.emitters {
		h.raw(e.DefinitionKey[:])
		h.u64(e.ModelInstanceID)
		h.u64(e.EmitterInstanceID)
		h.u64(e.Generation)
		h.u32(e.SourceOrdinal)
		h.u32(e.InitialSeed)
	}
	catalog.digest = h.sum()
	s.detachResidentDocs()
	entry.catalog = catalog
	s.residentDocs.docs[doc] = entry
	return catalog
}

func (s *PRE2System) SnapshotResident(input PRE2SnapshotInput) (*PRE2ResidentFrame, error) {
	if s == nil || input.Stamp.DocID == "" || input.Stamp != s.stamp {
		return nil, p2err("驻留帧必须绑定当前完整逻辑候选")
	}
	if s.residentFrame != nil {
		return s.residentFrame, nil
	}
	catalog := s.residentCatalog(input.Stamp.DocID)
	if catalog == nil {
		return nil, nil
	}
	if s.residentUpdatesDirty {
		// 同一候选发布后又移除实例时保留旧帧，只重建当前仍有效的命令。
		updates := make([]PRE2ResidentUpdate, 0, len(s.residentUpdates))
		for _, u := range s.residentUpdates {
			if s.getEmitter(u.EmitterInstanceID) != nil {
				updates = append(updates, u)
			}
		}
		s.residentUpdates, s.residentUpdatesDirty = updates, false
	}
	f := &PRE2ResidentFrame{stamp: input.Stamp, catalog: catalog, updates: s.residentUpdates}
	h := p2hash{h: sha256.New()}
	h.text("V3-PRE2-RESIDENT-UPDATES-1\x00")
	h.u64(uint64(len(f.updates)))
	for _, u := range f.updates {
		h.u64(u.EmitterInstanceID)
		h.u64(u.Serial)
		for _, v := range u.NodeWorld {
			h.f32(v)
		}
		for _, v := range u.SortCenter {
			h.f32(v)
		}
		h.u32(u.RuntimeFlags)
		h.u32(u.Capacity)
		for _, v := range [...]float32{u.Seconds, u.Speed, u.Variation, u.Latitude, u.Longitude, u.Gravity, u.Rate, u.Life, u.Width, u.Length, u.Density} {
			h.f32(v)
		}
	}
	f.updateDigest = h.sum()
	f.digest = f.frameDigest()
	s.residentFrame = f
	return f, nil
}
