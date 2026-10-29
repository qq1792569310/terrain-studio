package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"unsafe"
)

// 正文不回指模型／环；视觉时间和当前controller小值分开保存。
type ModelPublication struct {
	info           ModelPublicationInfo
	world          [16]float32
	camera         ClassicCamera
	globals        []uint32
	stacks, worlds []nativeNodeMatrix
	scalarPreF     bool
	nodePose       *NodePoseResult
}
type ModelNodePublication struct {
	info             ModelNodePublicationInfo
	candidate        *RibbonModelCandidate
	definition       *RibbonDefinition
	globals          []uint32
	sequence, frame  int32
	flags            uint32
	delta            float32
	world            ClassicMatrix48
	sortCenter       [3]float32
	active, consumed bool
}

func (p *ModelNodePublication) Info() ModelNodePublicationInfo {
	if p == nil {
		return ModelNodePublicationInfo{}
	}
	return p.info
}
func (p *ModelPublication) Info() ModelPublicationInfo {
	if p == nil {
		return ModelPublicationInfo{}
	}
	return p.info
}
func (p *ModelPublication) MatchesSource(source ClassicDefinitionKey, format ClassicFormat, target ClassicTarget) bool {
	return p != nil && p.info.SourceSHA == source && p.info.Format == format && p.info.Target == target && p.info.RibbonDefinitionKey != (ClassicDefinitionKey{})
}
func (p *ModelPublication) ClassicInput(opacity uint8) ClassicSampleInput {
	if p == nil {
		return ClassicSampleInput{Opacity: opacity}
	}
	input := ClassicSampleInput{Time: ClassicTime{Sequence: p.info.VisualSequence, FrameMS: p.info.VisualFrameMS}, InstanceWorld: p.world, Camera: p.camera, Opacity: opacity, Publication: p, NodePose: p.nodePose}
	if p.nodePose != nil {
		input.Time = p.nodePose.info.Time
	}
	return input
}
func (p *ModelPublication) NodePose() *NodePoseResult {
	if p == nil {
		return nil
	}
	return p.nodePose
}
func (p *ModelPublication) GlobalFrame(index uint32) (uint32, error) {
	if p == nil || uint64(index) >= uint64(len(p.globals)) {
		return 0, riberr("visual GLBS槽越界")
	}
	return p.globals[index], nil
}
func (p *ModelPublication) NodeWorld(node uint32) (ClassicMatrix48, error) {
	if p == nil || !p.info.PosePublished || uint64(node) >= uint64(len(p.worlds)) {
		return ClassicMatrix48{}, riberr("visual节点未发布或越界")
	}
	return classicMatrix48(p.worlds[node]), nil
}
func (p *ModelPublication) clone() *ModelPublication {
	v := *p
	v.globals = ribbonCopy(p.globals)
	v.stacks = ribbonCopy(p.stacks)
	v.worlds = ribbonCopy(p.worlds)
	if p.nodePose != nil {
		n := *p.nodePose
		n.body = &nodePoseBody{globals: v.globals, stacks: v.stacks, worlds: v.worlds}
		v.nodePose = &n
	}
	return &v
}
func (p *ModelPublication) bytes() uint64 {
	if p == nil {
		return 0
	}
	bytes := uint64(unsafe.Sizeof(*p)) + uint64(cap(p.globals))*4 + uint64(cap(p.stacks)+cap(p.worlds))*64 + uint64(len(p.info.DocID)+len(p.info.Key.DocID)+len(p.info.LastPoseStamp.DocID))
	if p.nodePose != nil {
		bytes += uint64(unsafe.Sizeof(*p.nodePose)) + uint64(unsafe.Sizeof(nodePoseBody{}))
	}
	return bytes
}
func (p *ModelPublication) rehash() {
	p.info.RetainedBytes = p.bytes()
	h := sha256.New()
	var b [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(b[:], v); h.Write(b[:]) }
	put(uint64(p.info.NodeDomain))
	if p.nodePose != nil {
		h.Write(p.nodePose.info.DefinitionKey[:])
	}
	if p.info.VisibilityDomain == PRE2VisibilityGame {
		h.Write([]byte(pre2VisibilityTag))
		put(uint64(p.info.VisibilityDomain))
	}
	if p.info.RibbonVisibilityDomain == RIBBVisibilityGame {
		h.Write([]byte(ribbVisibilityTag))
		put(uint64(p.info.RibbonVisibilityDomain))
	}
	if p.info.RibbonScalarDomain == RIBBScalarGame {
		h.Write([]byte(ribbScalarTag))
		put(uint64(p.info.RibbonScalarDomain))
	}
	if p.info.RibbonTextureSlotDomain == RIBBTextureSlotGame {
		h.Write([]byte(ribbTextureSlotTag))
		put(uint64(p.info.RibbonTextureSlotDomain))
	}
	put(uint64(uint32(p.info.VisualSequence)))
	put(uint64(uint32(p.info.VisualFrameMS)))
	for _, g := range p.globals {
		put(uint64(g))
	}
	for _, v := range p.world {
		put(uint64(math.Float32bits(v)))
	}
	for _, w := range p.worlds {
		for _, v := range w {
			put(uint64(math.Float32bits(v)))
		}
	}
	for _, w := range p.stacks {
		for _, v := range w {
			put(uint64(math.Float32bits(v)))
		}
	}
	copy(p.info.VisualKey[:], h.Sum(nil))
	h.Reset()
	h.Write(p.info.SourceSHA[:])
	h.Write(p.info.RibbonDefinitionKey[:])
	h.Write(p.info.VisualKey[:])
	h.Write(p.info.ClockDigest[:])
	h.Write([]byte(p.info.DocID))
	put(p.info.Key.ModelInstanceID)
	put(p.info.Key.Generation)
	for _, v := range []uint64{p.info.Revision, p.info.TerrainOrder, p.info.SimulationRevision, p.info.SampleSerial, p.info.PosePublishSerial, p.info.CameraRevision, p.info.LastPoseStamp.SampleSerial, p.info.LastPoseStamp.CameraRevision} {
		put(v)
	}
	copy(p.info.Digest[:], h.Sum(nil))
}
