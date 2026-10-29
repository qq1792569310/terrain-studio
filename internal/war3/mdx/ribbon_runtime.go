package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"unsafe"
)

type ribbonController struct {
	sequence, frame              int32
	globals                      []uint32
	lastMS, flags, previewGlobal uint32
	speed, pre2Delta             float32
}
type RibbonModelState struct {
	definition                   *RibbonDefinition
	key                          RibbonModelKey
	stamp                        RibbonFrameStamp
	controller                   ribbonController
	rings                        []*ribbonRing
	publication                  *ModelPublication
	digest                       [32]byte
	budget                       RibbonBudget
	submitMask                   uint32
	nodeDomain                   ClassicNodeDomain
	nodeDomainBound              bool
	visibilityDomain             PRE2VisibilityDomain
	visibilityDomainBound        bool
	ribbonVisibilityDomain       RIBBVisibilityDomain
	ribbonVisibilityDomainBound  bool
	ribbonScalarDomain           RIBBScalarDomain
	ribbonScalarDomainBound      bool
	ribbonTextureSlotDomain      RIBBTextureSlotDomain
	ribbonTextureSlotDomainBound bool
	nodeHints                    *NodeHintState
}
type RibbonModelCandidate struct {
	before      *RibbonModelState
	next        RibbonModelState
	quote       RibbonUpdateQuote
	calls       uint32
	ended, busy bool
	failed      error
	ringsOwned  bool
}

func (c *RibbonModelCandidate) reject(err error) error {
	if c != nil && err != nil {
		c.failed = err
	}
	return err
}
func (c *RibbonModelCandidate) valid() error {
	if c == nil || c.ended || c.busy {
		return riberr("候选已终结或重入")
	}
	if c.failed != nil {
		return c.failed
	}
	return nil
}
func NewRibbonModel(d *RibbonDefinition, input RibbonModelCreateInput) (*RibbonModelState, error) {
	q, err := QuoteNewRibbonModel(d)
	if err != nil {
		return nil, err
	}
	if err = ribCheckBudget(input.Budget, q.RuntimePeakUpper, q.FrozenPeakUpper, q.WorkStepsUpper, uint64(len(d.emitters)), q.PointCapacity); err != nil {
		return nil, err
	}
	if input.Key.ModelInstanceID == 0 || input.Key.Generation == 0 || len(input.Key.DocID) > 128 {
		return nil, riberr("模型身份无效")
	}
	s := &RibbonModelState{definition: d, key: input.Key, budget: input.Budget, submitMask: 0x10, controller: ribbonController{sequence: d.info.DefaultSequence, speed: 1, globals: make([]uint32, len(d.globals))}, rings: make([]*ribbonRing, len(d.emitters))}
	s.nodeHints, err = d.nodePose.NewState()
	if err != nil {
		return nil, err
	}
	if d.info.FullControllerMode {
		s.controller.flags = 0x80
	}
	if s.controller.sequence >= 0 {
		s.controller.frame = d.sequences[s.controller.sequence].Start
	}
	for i, e := range d.emitters {
		s.rings[i] = newRibbonRing(e.public)
	}
	s.digest = s.hash()
	return s, nil
}
func (s *RibbonModelState) CloneNative(key RibbonModelKey, cachedMS uint32, budget RibbonBudget) (*RibbonModelState, error) {
	q, err := s.QuoteNativeClone()
	if err != nil {
		return nil, err
	}
	if key.ModelInstanceID == 0 || key.Generation == 0 || len(key.DocID) > 128 {
		return nil, riberr("clone身份无效")
	}
	if err = ribCheckBudget(budget, q.RuntimePeakUpper, q.FrozenPeakUpper, q.WorkStepsUpper, uint64(len(s.rings)), q.PointCapacity); err != nil {
		return nil, err
	}
	v := *s
	v.key = key
	v.budget = budget
	v.controller.globals = ribbonCopy(s.controller.globals)
	v.nodeHints = cloneNodeHintState(s.nodeHints)
	v.controller.flags &^= 0x41
	v.controller.lastMS = cachedMS
	v.rings = make([]*ribbonRing, len(s.rings))
	for i, r := range s.rings {
		v.rings[i] = r.clone()
		v.rings[i].trackCache = [6]int{}
	}
	v.publication = nil
	if s.publication != nil {
		p := s.publication.clone()
		p.info.Key = key
		if p.nodePose != nil {
			p.nodePose.info.Key = key
			p.nodePose.info.DocID = key.DocID
		}
		p.info.PosePublished = s.publication.info.PosePublished
		p.info.ClockDigest = v.clockHash()
		p.rehash()
		v.publication = p
	}
	v.digest = v.hash()
	return &v, nil
}
func (s *RibbonModelState) WarmClone() *RibbonModelState { return s }
func (s *RibbonModelState) Cost() RibbonRuntimeCost {
	if s == nil {
		return RibbonRuntimeCost{}
	}
	c := RibbonRuntimeCost{ModelCount: 1, EmitterCount: uint64(len(s.rings)), MetadataBytes: ribStateMetadata(s)}
	c.OwnedBytes = c.MetadataBytes
	for _, r := range s.rings {
		c.PointCapacity += uint64(r.capacity)
		c.LivePairs += uint64(r.distance())
		c.OwnedBytes += r.bytes()
	}
	if s.publication != nil {
		c.OwnedBytes += s.publication.bytes()
	}
	return c
}
func (s *RibbonModelState) BeginUpdate(stamp RibbonFrameStamp, q RibbonUpdateQuote, budget RibbonBudget) (*RibbonModelCandidate, error) {
	if s == nil || stamp.DocID == "" || stamp.DocID != s.key.DocID || len(stamp.DocID) > 128 {
		return nil, riberr("候选文档身份无效")
	}
	expected, err := s.QuoteUpdate(q.MaxPoseCalls)
	if err != nil {
		return nil, err
	}
	if q != expected {
		return nil, riberr("候选报价不符")
	}
	if err = ribCheckBudget(budget, q.RuntimePeakUpper, q.FrozenPeakUpper, q.WorkStepsUpper, uint64(len(s.rings)), s.Cost().PointCapacity); err != nil {
		return nil, err
	}
	c := &RibbonModelCandidate{before: s, next: *s, quote: q}
	c.next.budget = budget
	c.next.stamp = stamp
	c.next.controller.globals = ribbonCopy(s.controller.globals)
	c.next.rings = ribbonCopy(s.rings)
	return c, nil
}
func (c *RibbonModelCandidate) Abort() {
	if c != nil {
		c.ended = true
		c.next = RibbonModelState{}
		c.before = nil
	}
}
func (c *RibbonModelCandidate) Freeze() (*RibbonModelState, *ModelPublication, error) {
	if err := c.valid(); err != nil {
		return nil, nil, err
	}
	p := c.next.publication
	if p == nil {
		p = &ModelPublication{world: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}
	} else {
		v := *p
		p = &v
	}
	p.info.RibbonFrameStamp = c.next.stamp
	if p.nodePose != nil && p.nodePose.info.RibbonFrameStamp != c.next.stamp {
		var err error
		p.nodePose, err = p.nodePose.Reframe(c.next.stamp)
		if err != nil {
			return nil, nil, c.reject(err)
		}
	}
	p.info.Key = c.next.key
	p.info.RibbonDefinitionKey = c.next.definition.info.Key
	p.info.SourceSHA = c.next.definition.info.SourceSHA
	p.info.Format = c.next.definition.info.Format
	p.info.Target = c.next.definition.info.Target
	p.info.Sequence = c.next.controller.sequence
	p.info.FrameMS = c.next.controller.frame
	p.info.Speed = c.next.controller.speed
	p.info.Paused = c.next.controller.flags&8 != 0
	p.info.PreviewGlobalElapsedMS = c.next.controller.previewGlobal
	p.info.FullControllerMode = c.next.controller.flags&0x80 != 0
	p.info.ClockDigest = c.next.clockHash()
	p.rehash()
	c.next.publication = p
	c.next.digest = c.next.hash()
	v := c.next
	c.ended = true
	c.before = nil
	return &v, p, nil
}
func (s *RibbonModelState) clockHash() [32]byte {
	h := sha256.New()
	var b [4]byte
	for _, v := range []uint32{s.controller.lastMS, s.controller.flags, uint32(s.controller.sequence), uint32(s.controller.frame), math.Float32bits(s.controller.speed), s.controller.previewGlobal} {
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	for _, g := range s.controller.globals {
		binary.LittleEndian.PutUint32(b[:], g)
		h.Write(b[:])
	}
	for _, r := range s.rings {
		binary.LittleEndian.PutUint32(b[:], r.lastTick)
		h.Write(b[:])
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
func (s *RibbonModelState) hash() [32]byte {
	h := sha256.New()
	h.Write(s.definition.info.Key[:])
	var gate [4]byte
	binary.LittleEndian.PutUint32(gate[:], s.submitMask)
	h.Write(gate[:])
	h.Write([]byte{byte(s.nodeDomain)})
	if s.nodeDomainBound {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	if s.visibilityDomain == PRE2VisibilityGame {
		h.Write([]byte(pre2VisibilityTag))
		h.Write([]byte{byte(s.visibilityDomain)})
		if s.visibilityDomainBound {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	if s.ribbonVisibilityDomain == RIBBVisibilityGame {
		h.Write([]byte(ribbVisibilityTag))
		h.Write([]byte{byte(s.ribbonVisibilityDomain)})
		if s.ribbonVisibilityDomainBound {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	if s.ribbonScalarDomain == RIBBScalarGame {
		h.Write([]byte(ribbScalarTag))
		h.Write([]byte{byte(s.ribbonScalarDomain)})
		if s.ribbonScalarDomainBound {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	if s.ribbonTextureSlotDomain == RIBBTextureSlotGame {
		h.Write([]byte(ribbTextureSlotTag))
		h.Write([]byte{byte(s.ribbonTextureSlotDomain)})
		if s.ribbonTextureSlotDomainBound {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	h.Write([]byte(s.key.DocID))
	var b [8]byte
	for _, v := range []uint64{s.key.ModelInstanceID, s.key.Generation, s.stamp.Revision, s.stamp.TerrainOrder, s.stamp.SimulationRevision, s.stamp.SampleSerial, s.stamp.PosePublishSerial, s.stamp.CameraRevision} {
		binary.LittleEndian.PutUint64(b[:], v)
		h.Write(b[:])
	}
	ch := s.clockHash()
	h.Write(ch[:])
	if s.nodeHints != nil {
		h.Write(s.nodeHints.definition[:])
		for _, bank := range [][]nodeHint{s.nodeHints.type0, s.nodeHints.type3} {
			for _, hint := range bank {
				for _, left := range hint.left {
					binary.LittleEndian.PutUint64(b[:], uint64(left))
					h.Write(b[:])
				}
			}
		}
	}
	if s.publication != nil {
		h.Write(s.publication.info.Digest[:])
	}
	for _, r := range s.rings {
		d := r.hash()
		h.Write(d[:])
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
func ribStateMetadata(s *RibbonModelState) uint64 {
	bytes := uint64(unsafe.Sizeof(*s)) + uint64(len(s.key.DocID)+len(s.stamp.DocID)) + uint64(cap(s.rings))*uint64(unsafe.Sizeof((*ribbonRing)(nil))) + uint64(cap(s.controller.globals))*4
	if s.nodeHints != nil {
		bytes += uint64(unsafe.Sizeof(*s.nodeHints)) + uint64(cap(s.nodeHints.type0)+cap(s.nodeHints.type3))*uint64(unsafe.Sizeof(nodeHint{}))
	}
	return bytes
}
