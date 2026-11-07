package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"math"
	"sort"
)

// PRE2RenderSnapshot只拥有冻结的自有正文；getter不泄漏池或系统可写切片。
type PRE2RenderSnapshot struct {
	info     PRE2SnapshotInfo
	emitters []PRE2EmitterSnapshot
	resident bool
}

func pre2SnapshotInfo(stamp PRE2ClockStamp) PRE2SnapshotInfo {
	return PRE2SnapshotInfo{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: stamp.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
}

func (s *PRE2RenderSnapshot) Info() PRE2SnapshotInfo {
	if s == nil {
		return PRE2SnapshotInfo{}
	}
	return s.info
}
func (s *PRE2RenderSnapshot) EmitterCount() int {
	if s == nil {
		return 0
	}
	return len(s.emitters)
}
func (s *PRE2RenderSnapshot) Emitter(index int) (PRE2EmitterSnapshot, error) {
	e, err := s.BorrowEmitter(index)
	if err != nil {
		return PRE2EmitterSnapshot{}, err
	}
	e.Live = append([]PRE2LiveParticle(nil), e.Live...)
	return e, nil
}

// BorrowEmitter只读借用已冻结的Live正文；返回值及其别名禁止写入或append。
// Live的强slice引用独立保活冻结数组，不借用系统可写池。
func (s *PRE2RenderSnapshot) BorrowEmitter(index int) (PRE2EmitterSnapshot, error) {
	if s == nil || index < 0 || index >= len(s.emitters) {
		return PRE2EmitterSnapshot{}, p2err("只读发射器索引越界")
	}
	return s.emitters[index], nil
}

// 只合并底层写入，字段、原始键及文本仍按原字流顺序追加。
type p2hash struct {
	h      hash.Hash
	buffer [512]byte
	used   int
}

func (h *p2hash) flush() {
	if h.used != 0 {
		h.h.Write(h.buffer[:h.used])
		h.used = 0
	}
}
func (h *p2hash) u64(v uint64) {
	if len(h.buffer)-h.used < 8 {
		h.flush()
	}
	binary.LittleEndian.PutUint64(h.buffer[h.used:h.used+8], v)
	h.used += 8
}
func (h *p2hash) u32(v uint32) {
	if len(h.buffer)-h.used < 4 {
		h.flush()
	}
	binary.LittleEndian.PutUint32(h.buffer[h.used:h.used+4], v)
	h.used += 4
}
func (h *p2hash) f32(v float32) { h.u32(math.Float32bits(v)) }
func (h *p2hash) raw(v []byte) {
	for len(v) != 0 {
		n := copy(h.buffer[h.used:], v)
		h.used += n
		v = v[n:]
		if h.used == len(h.buffer) {
			h.flush()
		}
	}
}
func (h *p2hash) text(v string) {
	h.u64(uint64(len(v)))
	for len(v) != 0 {
		n := copy(h.buffer[h.used:], v)
		h.used += n
		v = v[n:]
		if h.used == len(h.buffer) {
			h.flush()
		}
	}
}
func (h *p2hash) sum() (out [32]byte) {
	h.flush()
	h.h.Sum(out[:0])
	return out
}
func (h *p2hash) model(k PRE2ModelKey) {
	h.text(k.DocID)
	h.u64(k.ModelInstanceID)
	h.u64(k.Generation)
}
func (h *p2hash) particle(p PRE2Particle) {
	for _, v := range p.Position {
		h.f32(v)
	}
	h.u32(p.Stage)
	for _, v := range p.Velocity {
		h.f32(v)
	}
	h.f32(p.Age)
}
func (h *p2hash) stamp(s PRE2ClockStamp) {
	h.text(s.DocID)
	for _, v := range []uint64{s.Revision, s.TerrainOrder, s.SimulationRevision, s.SampleSerial, s.StepSerial, s.PosePublishSerial, s.CameraRevision} {
		h.u64(v)
	}
}
func (s *PRE2System) digest(stamp PRE2ClockStamp, ids []uint64) [32]byte {
	h := p2hash{h: sha256.New()}
	s.writeLogicalDigest(&h, stamp, ids)
	return h.sum()
}

// 完整Snapshot与诊断入口共用原逻辑字流，不包含render专用域。
func (s *PRE2System) writeLogicalDigest(h *p2hash, stamp PRE2ClockStamp, ids []uint64) {
	hasResident := s.residentDocs != nil && len(s.residentDocs.docs) != 0
	if hasResident {
		h.text("V3-PRE2-LOGICAL-RESIDENT-1\x00")
	} else {
		h.text("KKWE-PRE2-LOGICAL-1")
	}
	h.stamp(stamp)
	h.stamp(s.stamp)
	h.u64(s.nextID)
	h.f32(s.options.Density)
	h.u32(s.aux.value)
	h.u32(s.aux.indices)
	for _, directory := range [][]uint64{s.held, s.active, s.retired} {
		h.u64(uint64(len(directory)))
		for _, id := range directory {
			h.u64(id)
		}
	}
	h.u64(uint64(len(ids)))
	for _, id := range ids {
		e := s.getEmitter(id)
		h.u64(e.id)
		h.raw(e.definition.info.Key[:])
		h.u32(e.ordinal)
		if hasResident {
			if e.resident {
				h.u32(1)
				h.u64(e.residentSerial)
				h.u32(e.residentCapacity)
			} else {
				h.u32(0)
			}
		}
		h.u32(uint32(e.nodeDomain))
		if m := s.getModel(e.model); m != nil && m.nodeDomainBound {
			h.u32(1)
			h.u32(uint32(m.nodeDomain))
		} else {
			h.u32(0)
		}
		if e.visibilityDomain == PRE2VisibilityGame {
			h.text(pre2VisibilityTag)
			h.u32(uint32(e.visibilityDomain))
			m := s.getModel(e.model)
			if m != nil && m.visibilityDomainBound {
				h.u32(1)
			} else {
				h.u32(0)
			}
			domain := PRE2VisibilityLegacy
			if m != nil {
				domain = m.visibilityDomain
			}
			h.u32(uint32(domain))
			h.u32(uint32(e.modelTrackCache[7]))
		}
		// 公共参数仅为已实际绑定且有编译轨的模型保32位续态，不把冷原型或无效hint入账。
		if m := s.getModel(e.model); m != nil && m.nodeDomainBound && m.visibilityDomainBound {
			if t := e.definition.emitters[e.ordinal].tracks[3]; t != nil && t.compiledCount > 0 {
				h.text("pre2-gravity-hint/1\x00")
				h.u32(uint32(e.modelTrackCache[3]))
			}
			if t := e.definition.emitters[e.ordinal].tracks[5]; t != nil && t.compiledCount > 0 {
				h.text("pre2-length-hint/1\x00")
				h.u32(uint32(e.modelTrackCache[5]))
			}
			if t := e.definition.emitters[e.ordinal].tracks[6]; t != nil && t.compiledCount > 0 {
				h.text("pre2-width-hint/1\x00")
				h.u32(uint32(e.modelTrackCache[6]))
			}
			if t := e.definition.emitters[e.ordinal].tracks[0]; t != nil && t.compiledCount > 0 {
				h.text("pre2-speed-hint/1\x00")
				h.u32(uint32(e.modelTrackCache[0]))
			}
			if t := e.definition.emitters[e.ordinal].tracks[1]; t != nil && t.compiledCount > 0 {
				h.text("pre2-variation-hint/1\x00")
				h.u32(uint32(e.modelTrackCache[1]))
			}
			if t := e.definition.emitters[e.ordinal].tracks[2]; t != nil && t.compiledCount > 0 {
				h.text("pre2-latitude-hint/1\x00")
				h.u32(uint32(e.modelTrackCache[2]))
			}
			if t := e.definition.emitters[e.ordinal].tracks[4]; t != nil && t.compiledCount > 0 {
				h.text("pre2-rate-hint/1\x00")
				h.u32(uint32(e.modelTrackCache[4]))
			}
		}
		h.model(e.model)
		h.u64(uint64(e.prototype))
		h.u32(e.flags)
		h.u32(e.random.value)
		h.u32(e.random.indices)
		p := e.parameters
		for _, v := range []float32{p.speed, p.variation, p.latitude, p.longitude, p.gravity, p.rate, p.life, p.width, p.length, e.accumulator} {
			h.f32(v)
		}
		for _, v := range e.world {
			h.f32(v)
		}
		for _, v := range e.sortCenter {
			h.f32(v)
		}
		h.u64(uint64(len(e.particles)))
		h.u64(uint64(cap(e.particles)))
		for _, p := range e.particles {
			h.particle(p)
		}
		h.u64(uint64(len(e.live)))
		for _, v := range e.live {
			h.u32(v)
		}
		h.u64(uint64(len(e.slots) - len(e.live)))
		// 私有后缀是栈顶到栈底，完整摘要仍输出原逻辑free的底到顶顺序。
		for i := len(e.slots) - 1; i >= len(e.live); i-- {
			h.u32(e.slots[i])
		}
	}
}
func (s *PRE2System) Snapshot(input PRE2SnapshotInput) (*PRE2RenderSnapshot, error) {
	return s.snapshot(input, false)
}

// SnapshotForRender只省当前Doc已知pristine冷项，以独立域摘要实际冻结正文。
func (s *PRE2System) SnapshotForRender(input PRE2SnapshotInput) (*PRE2RenderSnapshot, error) {
	return s.snapshot(input, true)
}

// SnapshotForRenderModels只冻结明确选择的可提交模型；空选择不回退到全Doc。
func (s *PRE2System) SnapshotForRenderModels(input PRE2SnapshotInput, models []PRE2ModelKey) (*PRE2RenderSnapshot, error) {
	if s == nil || input.Stamp.DocID == "" {
		return nil, p2err("只读样本文档身份无效")
	}
	if input.Stamp != s.stamp {
		return nil, p2err("只读样本必须绑定当前完整逻辑候选")
	}
	seen := make(map[PRE2ModelKey]struct{}, len(models))
	emitterCount := 0
	for _, key := range models {
		if key.DocID != input.Stamp.DocID {
			return nil, p2err("渲染选择包含其它文档模型")
		}
		if _, exists := seen[key]; exists {
			return nil, p2err("渲染选择包含重复模型")
		}
		seen[key] = struct{}{}
		m := s.getModel(key)
		if m == nil || m.retired {
			return nil, p2err("渲染选择模型不存在、代不符或已退休")
		}
		emitterCount += len(m.emitters)
	}
	ids := make([]uint64, 0, emitterCount)
	liveCount := 0
	for _, key := range models {
		for _, id := range s.getModel(key).emitters {
			e := s.getEmitter(id)
			if s.omitPristineRenderEmitter(e) {
				continue
			}
			ids = append(ids, id)
			liveCount += len(e.live)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := s.freezeSnapshot(input.Stamp, ids, len(ids), liveCount)
	out.info.Digest = out.renderDigest(input.Stamp)
	return out, nil
}

func (s *PRE2RenderSnapshot) renderDigest(stamp PRE2ClockStamp) [32]byte {
	h := p2hash{h: sha256.New()}
	if s.resident {
		h.text("V3-PRE2-RENDER-RESIDENT-1\x00")
	} else {
		h.text("V3-PRE2-RENDER-1\x00")
	}
	h.stamp(stamp)
	h.u64(uint64(len(s.emitters)))
	for i := range s.emitters {
		e := &s.emitters[i]
		h.raw(e.DefinitionKey[:])
		h.u64(e.ModelInstanceID)
		h.u64(e.EmitterInstanceID)
		h.u64(e.Generation)
		h.u32(e.SourceOrdinal)
		if s.resident {
			if e.Resident {
				h.u32(1)
			} else {
				h.u32(0)
			}
		}
		h.u32(uint32(e.NodeDomain))
		h.u32(uint32(e.VisibilityDomain))
		for _, v := range e.NodeWorld {
			h.f32(v)
		}
		for _, v := range e.SortCenter {
			h.f32(v)
		}
		h.u32(e.RuntimeFlags)
		if e.Retired {
			h.u32(1)
		} else {
			h.u32(0)
		}
		h.u64(uint64(len(e.Live)))
		for _, live := range e.Live {
			h.u32(live.PoolSlot)
			h.particle(live.Particle)
		}
	}
	return h.sum()
}

func (s *PRE2System) omitPristineRenderEmitter(e *pre2Emitter) bool {
	m := s.getModel(e.model)
	return m != nil && !m.published && !m.nodeDomainBound && !m.visibilityDomainBound && !m.retired &&
		e.flags&0x900 == 0 && len(e.live) == 0 && int(e.ordinal) < len(m.emitters) && m.emitters[e.ordinal] == e.id
}

func (s *PRE2System) snapshot(input PRE2SnapshotInput, renderOnly bool) (*PRE2RenderSnapshot, error) {
	if s == nil || input.Stamp.DocID == "" {
		return nil, p2err("只读样本文档身份无效")
	}
	if input.Stamp != s.stamp {
		return nil, p2err("只读样本必须绑定当前完整逻辑候选")
	}
	docEmitters, liveCount := 0, 0
	ids := make([]uint64, 0, len(s.emitters))
	for _, e := range s.emitters {
		if e.model.DocID == input.Stamp.DocID {
			if renderOnly && s.omitPristineRenderEmitter(e) {
				continue
			}
			docEmitters++
			liveCount += len(e.live)
		} else if renderOnly {
			continue
		}
		ids = append(ids, e.id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	stamp := input.Stamp
	out := s.freezeSnapshot(stamp, ids, docEmitters, liveCount)
	if renderOnly {
		out.info.Digest = out.renderDigest(stamp)
	} else {
		out.info.Digest = s.digest(stamp, ids)
	}
	return out, nil
}

func (s *PRE2System) freezeSnapshot(stamp PRE2ClockStamp, ids []uint64, emitterCount, liveCount int) *PRE2RenderSnapshot {
	out := &PRE2RenderSnapshot{info: pre2SnapshotInfo(stamp), emitters: make([]PRE2EmitterSnapshot, 0, emitterCount)}
	live := make([]PRE2LiveParticle, liveCount)
	liveOffset := 0
	for _, id := range ids {
		e := s.getEmitter(id)
		if e.model.DocID != stamp.DocID {
			continue
		}
		v := PRE2EmitterSnapshot{DefinitionKey: e.definition.info.Key, ModelInstanceID: e.model.ModelInstanceID, EmitterInstanceID: e.id, Generation: e.model.Generation, SourceOrdinal: e.ordinal, NodeDomain: e.nodeDomain, VisibilityDomain: e.visibilityDomain, NodeWorld: e.world, SortCenter: e.sortCenter, RuntimeFlags: e.flags, Retired: e.flags&0x100 != 0, Resident: e.resident}
		if e.resident {
			out.resident = true
			out.emitters = append(out.emitters, v)
			continue
		}
		liveEnd := liveOffset + len(e.live)
		v.Live = live[liveOffset:liveEnd:liveEnd]
		for i, slot := range e.live {
			v.Live[i] = PRE2LiveParticle{PoolSlot: slot, Particle: e.particles[slot]}
		}
		liveOffset = liveEnd
		out.emitters = append(out.emitters, v)
	}
	return out
}
