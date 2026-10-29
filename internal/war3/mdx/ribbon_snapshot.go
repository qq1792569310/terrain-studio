package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"unsafe"
)

type RibbonRenderSnapshot struct {
	info   RibbonSnapshotInfo
	models []*RibbonModelState
}

func QuoteRibbonSnapshot(input RibbonSnapshotInput, models []*RibbonModelState) (RibbonSnapshotQuote, error) {
	q := RibbonSnapshotQuote{ModelCount: uint64(len(models))}
	if input.Stamp.DocID == "" {
		return q, riberr("snapshot无文档")
	}
	for _, s := range models {
		if s == nil || s.key.DocID != input.Stamp.DocID || s.stamp != input.Stamp || s.publication == nil {
			return q, riberr("snapshot模型未接纳同事件头")
		}
		q.EmitterCount += uint64(len(s.rings))
	}
	q.MetadataOwnedUpper = uint64(unsafe.Sizeof(RibbonRenderSnapshot{})) + uint64(len(input.Stamp.DocID)) + uint64(len(models))*uint64(unsafe.Sizeof((*RibbonModelState)(nil)))
	q.WorkspacePeakUpper = (2+uint64(len(models))*16+q.EmitterCount*6)*128 + 4096
	q.AdditionalPeakUpper = q.MetadataOwnedUpper + q.WorkspacePeakUpper
	q.RuntimePeakUpper = 0
	q.FrozenPeakUpper = q.AdditionalPeakUpper
	for _, s := range models {
		q.RuntimePeakUpper += s.Cost().OwnedBytes - s.publication.bytes()
		q.FrozenPeakUpper += s.publication.bytes()
	}
	return q, nil
}
func SnapshotRibbon(input RibbonSnapshotInput, models []*RibbonModelState, q RibbonSnapshotQuote, budget RibbonBudget) (*RibbonRenderSnapshot, error) {
	expected, err := QuoteRibbonSnapshot(input, models)
	if err != nil {
		return nil, err
	}
	if expected != q {
		return nil, riberr("snapshot报价不符")
	}
	points := uint64(0)
	for _, s := range models {
		points += s.Cost().PointCapacity
	}
	if err = ribCheckBudget(budget, q.RuntimePeakUpper, q.FrozenPeakUpper, q.EmitterCount+uint64(len(models))*4+1, q.EmitterCount, points); err != nil {
		return nil, err
	}
	if budget.MaxModels != 0 && q.ModelCount > budget.MaxModels {
		return nil, ErrRibbonBudget
	}
	seen := make(map[RibbonModelKey]struct{}, len(models))
	for _, m := range models {
		if _, ok := seen[m.key]; ok {
			return nil, riberr("snapshot模型重复")
		}
		seen[m.key] = struct{}{}
	}
	s := &RibbonRenderSnapshot{info: RibbonSnapshotInfo{RibbonFrameStamp: input.Stamp}, models: ribbonCopy(models)}
	h, ch := sha256.New(), sha256.New()
	h.Write([]byte(input.Stamp.DocID))
	var header [8]byte
	for _, v := range []uint64{input.Stamp.Revision, input.Stamp.TerrainOrder, input.Stamp.SimulationRevision, input.Stamp.SampleSerial, input.Stamp.PosePublishSerial, input.Stamp.CameraRevision} {
		binary.LittleEndian.PutUint64(header[:], v)
		h.Write(header[:])
	}
	for _, m := range models {
		h.Write(m.digest[:])
		d := m.clockHash()
		ch.Write(d[:])
	}
	copy(s.info.Digest[:], h.Sum(nil))
	copy(s.info.ClockDigest[:], ch.Sum(nil))
	s.info.RetainedBytes = q.MetadataOwnedUpper
	for _, m := range models {
		s.info.RetainedBytes += m.Cost().OwnedBytes
	}
	return s, nil
}
func (s *RibbonRenderSnapshot) Info() RibbonSnapshotInfo {
	if s == nil {
		return RibbonSnapshotInfo{}
	}
	return s.info
}
func (s *RibbonRenderSnapshot) ModelCount() int {
	if s == nil {
		return 0
	}
	return len(s.models)
}
func (s *RibbonRenderSnapshot) Model(i int) (RibbonModelSnapshot, error) {
	if s == nil || i < 0 || i >= len(s.models) {
		return RibbonModelSnapshot{}, riberr("snapshot模型序越界")
	}
	m := s.models[i]
	first := uint32(0)
	for j := 0; j < i; j++ {
		first += uint32(len(s.models[j].rings))
	}
	return RibbonModelSnapshot{Key: m.key, DefinitionKey: m.definition.info.Key, SubmitEnabled: m.submitMask&0x10 != 0, NodeDomain: m.nodeDomain, VisibilityDomain: m.visibilityDomain, RibbonVisibilityDomain: m.ribbonVisibilityDomain, RibbonScalarDomain: m.ribbonScalarDomain, RibbonTextureSlotDomain: m.ribbonTextureSlotDomain, EmitterFirst: first, EmitterCount: uint32(len(m.rings)), ModelWorld: classicMatrix48(nativeNodeMatrix(m.publication.world)), PublicationDigest: m.publication.info.Digest}, nil
}
func (s *RibbonRenderSnapshot) EmitterCount() int {
	if s == nil {
		return 0
	}
	n := 0
	for _, m := range s.models {
		n += len(m.rings)
	}
	return n
}
func (s *RibbonRenderSnapshot) find(index int) (*RibbonModelState, int, error) {
	if s == nil || index < 0 {
		return nil, 0, riberr("snapshot发射器序越界")
	}
	for _, m := range s.models {
		if index < len(m.rings) {
			return m, index, nil
		}
		index -= len(m.rings)
	}
	return nil, 0, riberr("snapshot发射器序越界")
}
func (s *RibbonRenderSnapshot) Emitter(index int) (RibbonEmitterSnapshot, error) {
	m, i, err := s.find(index)
	if err != nil {
		return RibbonEmitterSnapshot{}, err
	}
	r := m.rings[i]
	n := uint32(0)
	if r.tail != r.head {
		n = r.distance()*2 + 2
	}
	return RibbonEmitterSnapshot{DefinitionKey: m.definition.info.Key, ModelInstanceID: m.key.ModelInstanceID, Generation: m.key.Generation, SourceOrdinal: uint32(i), NodeIndex: m.definition.emitters[i].public.NodeIndex, PivotWorld: r.pivotWorld, PackedARGB: r.argb, RuntimeFlags: r.flags, Capacity: r.capacity, Head: r.head, Tail: r.tail, VertexCount: r.capacity * 2, IndexCount: n, PublishSerial: r.serial}, nil
}
func (s *RibbonRenderSnapshot) Vertex(emitter int, slot uint32) (RibbonVertex, error) {
	m, i, err := s.find(emitter)
	if err != nil {
		return RibbonVertex{}, err
	}
	r := m.rings[i]
	if uint64(slot) >= uint64(len(r.vertices)) {
		return RibbonVertex{}, riberr("物理vertex槽越界")
	}
	return r.vertices[slot], nil
}
func (s *RibbonRenderSnapshot) Index(emitter int, ordinal uint32) (uint16, error) {
	m, i, err := s.find(emitter)
	if err != nil {
		return 0, err
	}
	r := m.rings[i]
	count := uint32(0)
	if r.head != r.tail {
		count = r.distance()*2 + 2
	}
	if ordinal >= count {
		return 0, riberr("原WORD片段越界")
	}
	return r.words[r.tail*2+ordinal], nil
}
