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

type p2hash struct {
	h       hash.Hash
	scratch [8]byte
}

func (h *p2hash) u64(v uint64) {
	binary.LittleEndian.PutUint64(h.scratch[:], v)
	h.h.Write(h.scratch[:])
}
func (h *p2hash) u32(v uint32) {
	binary.LittleEndian.PutUint32(h.scratch[:4], v)
	h.h.Write(h.scratch[:4])
}
func (h *p2hash) f32(v float32) { h.u32(math.Float32bits(v)) }
func (h *p2hash) text(v string) { h.u64(uint64(len(v))); h.h.Write([]byte(v)) }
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
	var out [32]byte
	h.h.Sum(out[:0])
	return out
}

// 原完整逻辑字流就近复用；render条件包装复用同一hasher，不另建System摘要。
func (s *PRE2System) writeLogicalDigest(h *p2hash, stamp PRE2ClockStamp, ids []uint64) {
	h.text("KKWE-PRE2-LOGICAL-1")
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
		e := s.emitters[id]
		h.u64(e.id)
		h.h.Write(e.definition.info.Key[:])
		h.u32(e.ordinal)
		h.u32(uint32(e.nodeDomain))
		if m := s.models[e.model]; m != nil && m.nodeDomainBound {
			h.u32(1)
			h.u32(uint32(m.nodeDomain))
		} else {
			h.u32(0)
		}
		if e.visibilityDomain == PRE2VisibilityGame {
			h.text(pre2VisibilityTag)
			h.u32(uint32(e.visibilityDomain))
			m := s.models[e.model]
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
		if m := s.models[e.model]; m != nil && m.nodeDomainBound && m.visibilityDomainBound {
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
		for _, d := range [][]uint32{e.live, e.free} {
			h.u64(uint64(len(d)))
			for _, v := range d {
				h.u32(v)
			}
		}
	}
}
func (s *PRE2System) Snapshot(input PRE2SnapshotInput) (*PRE2RenderSnapshot, error) {
	return s.snapshot(input, false)
}

// SnapshotForRender只省当前Doc已知pristine冷项，默认Snapshot仍保完整正文。
func (s *PRE2System) SnapshotForRender(input PRE2SnapshotInput) (*PRE2RenderSnapshot, error) {
	return s.snapshot(input, true)
}

func (s *PRE2System) omitPristineRenderEmitter(e *pre2Emitter) bool {
	m := s.models[e.model]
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
	bytes := uint64(256) + uint64(len(s.emitters))*8
	docEmitters := 0
	for _, e := range s.emitters {
		if e.model.DocID == input.Stamp.DocID {
			docEmitters++
			extra := uint64(192) + uint64(len(e.live))*36
			if extra > math.MaxUint64-bytes {
				return nil, ErrPRE2Budget
			}
			bytes += extra
		}
	}
	if limit := s.options.Budget.MaxSnapshotBytes; limit != 0 && bytes > limit {
		return nil, ErrPRE2Budget
	}
	if err := s.checkBudget(0, 0, bytes); err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(s.emitters))
	for id := range s.emitters {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	stamp := input.Stamp
	h := p2hash{h: sha256.New()}
	s.writeLogicalDigest(&h, stamp, ids)
	var full [32]byte
	h.h.Sum(full[:0])
	out := &PRE2RenderSnapshot{info: PRE2SnapshotInfo{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: stamp.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision, Digest: full}, emitters: make([]PRE2EmitterSnapshot, 0, docEmitters)}
	omitted := false
	for _, id := range ids {
		e := s.emitters[id]
		if e.model.DocID != stamp.DocID {
			continue
		}
		if renderOnly && s.omitPristineRenderEmitter(e) {
			omitted = true
			continue
		}
		v := PRE2EmitterSnapshot{DefinitionKey: e.definition.info.Key, ModelInstanceID: e.model.ModelInstanceID, EmitterInstanceID: e.id, Generation: e.model.Generation, SourceOrdinal: e.ordinal, NodeDomain: e.nodeDomain, VisibilityDomain: e.visibilityDomain, NodeWorld: e.world, SortCenter: e.sortCenter, RuntimeFlags: e.flags, Retired: e.flags&0x100 != 0}
		v.Live = make([]PRE2LiveParticle, 0, len(e.live))
		for _, slot := range e.live {
			v.Live = append(v.Live, PRE2LiveParticle{PoolSlot: slot, Particle: e.particles[slot]})
		}
		out.emitters = append(out.emitters, v)
	}
	if omitted {
		h.h.Reset()
		h.h.Write(full[:])
		h.text("KKWE-PRE2-RENDER-COLD-1\x00")
		h.u64(uint64(len(out.emitters)))
		for _, e := range out.emitters {
			h.u64(e.EmitterInstanceID)
		}
		h.h.Sum(out.info.Digest[:0])
	}
	return out, nil
}
