package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
	"unsafe"
)

const AttachmentCompilerABI uint32 = 1

type AttachmentDefinitionInfo struct {
	Key, SourceSHA                                                                         ClassicDefinitionKey
	CompilerABI                                                                            uint32
	Format                                                                                 ClassicFormat
	Target                                                                                 ClassicTarget
	SourceVersion, SlotCount                                                               uint32
	SequenceCount, CompiledSequenceCount, GlobalSequenceCount, CompiledGlobalSequenceCount uint32
	DefaultSequence                                                                        int32
	CameraDependent                                                                        bool
	Dependencies                                                                           ClassicDependencies
	RetainedBytes                                                                          uint64
}

type AttachmentSlot struct {
	Ordinal, NodeIndex, AttachmentID uint32
	Path                             string
}

// World为挂点节点未减pivot的pivot锚定栈矩阵：原6F77DB20 case2→77DAA0把栈顶S直拷进附件槽，
// 平移即挂点所在世界点（=顶点矩阵·pivot），3×3与顶点矩阵相同；已含实例World。
type AttachmentSample struct {
	Ordinal    uint32
	World      ClassicMatrix48
	Visibility float32
}

type attachmentSlotDefinition struct {
	public     AttachmentSlot
	visibility *classicTrack
}

// AttachmentDefinition只持不可变源槽、KATV和共同根，不持子实例或时钟。
type AttachmentDefinition struct {
	info                   AttachmentDefinitionInfo
	slots                  []attachmentSlotDefinition
	sequences              []ClassicSequenceInfo
	globals, sourceGlobals []uint32
	nodePose               *NodePoseDefinition
	sampleResultBytes      uint64
	sampleWorkSteps        uint64
}

func (d *AttachmentDefinition) Info() AttachmentDefinitionInfo {
	if d == nil {
		return AttachmentDefinitionInfo{}
	}
	return d.info
}

func (d *AttachmentDefinition) Slots() []AttachmentSlot {
	if d == nil {
		return nil
	}
	out := make([]AttachmentSlot, len(d.slots))
	for i, slot := range d.slots {
		out[i] = slot.public
	}
	return out
}

func (d *AttachmentDefinition) Sequences() []ClassicSequenceInfo {
	if d == nil {
		return nil
	}
	return append([]ClassicSequenceInfo(nil), d.sequences...)
}

func (d *AttachmentDefinition) GlobalSequences() []uint32 {
	if d == nil {
		return nil
	}
	return append([]uint32(nil), d.sourceGlobals...)
}

func (d *AttachmentDefinition) NodePoseDefinition() *NodePoseDefinition {
	if d == nil {
		return nil
	}
	return d.nodePose
}

func compileAttachmentModel(m *Model, source ClassicDefinitionKey, sourceBytes uint64, options ClassicCompileOptions, shared *gameModelCompileShared) (*AttachmentDefinition, error) {
	rig, err := m.BuildLegacyEffectRig("ATCH")
	if err != nil {
		return nil, err
	}
	d := &AttachmentDefinition{sequences: shared.sequences, globals: shared.globals, sourceGlobals: shared.sourceGlobals, nodePose: shared.nodePose}
	d.info = AttachmentDefinitionInfo{SourceSHA: source, CompilerABI: AttachmentCompilerABI, Format: options.Format, Target: options.Target, SourceVersion: m.SourceVersion, SlotCount: uint32(len(m.Attachments)), SequenceCount: uint32(len(m.Sequences)), CompiledSequenceCount: uint32(len(m.Sequences) & 255), GlobalSequenceCount: uint32(len(m.GlobalSequences)), CompiledGlobalSequenceCount: uint32(len(m.GlobalSequences) & 255), DefaultSequence: shared.defaultSequence, CameraDependent: rig.CameraDependent}
	d.info.Dependencies = ClassicDependencies{Attachments: true, PRE2: len(m.ParticleEmitters2) != 0, PREM: len(m.ParticleEmitters) != 0, RIBB: len(m.RibbonEmitters) != 0, LocalLights: m.HasSceneLights(), Events: m.HasEventObjects(), Sounds: len(m.SoundEmitters) != 0 || len(m.Sounds) != 0}
	for _, index := range d.nodePose.order {
		flags := d.nodePose.nodes[index].flags
		d.info.Dependencies.CameraAnchored = d.info.Dependencies.CameraAnchored || flags&0x80 != 0
		d.info.Dependencies.Billboard = d.info.Dependencies.Billboard || flags&0x78 != 0
		d.info.Dependencies.DontInherit = d.info.Dependencies.DontInherit || flags&7 != 0
	}
	h := sha256.New()
	h.Write([]byte("game-attachment-definition-v1"))
	h.Write(source[:])
	var keyBits [12]byte
	binary.LittleEndian.PutUint32(keyBits[:4], AttachmentCompilerABI)
	binary.LittleEndian.PutUint32(keyBits[4:8], uint32(options.Format))
	binary.LittleEndian.PutUint32(keyBits[8:], uint32(options.Target))
	h.Write(keyBits[:])
	h.Write(d.nodePose.info.Key[:])
	copy(d.info.Key[:], h.Sum(nil))
	for ordinal, sourceSlot := range m.Attachments {
		track, err := compileClassicTrack(sourceSlot.VisibilityTrack, m.Sequences[:d.info.CompiledSequenceCount], d.globals, 1, false)
		if err != nil {
			return nil, fmt.Errorf("ATCH槽%d KATV：%w", ordinal, err)
		}
		d.slots = append(d.slots, attachmentSlotDefinition{public: AttachmentSlot{Ordinal: uint32(ordinal), NodeIndex: uint32(sourceSlot.NodeIndex), AttachmentID: sourceSlot.AttachmentID, Path: sourceSlot.Path}, visibility: track})
	}
	var ok bool
	d.sampleResultBytes, ok = ribMul(uint64(len(d.slots)), uint64(unsafe.Sizeof(AttachmentSample{})))
	if !ok {
		return nil, ErrRibbonBudget
	}
	// 每槽覆盖选键、world复制及scalar四权重值叶，键搜索另按实际compiled数计。
	d.sampleWorkSteps, ok = ribMul(uint64(len(d.slots)), 128)
	if !ok {
		return nil, ErrRibbonBudget
	}
	for _, slot := range d.slots {
		if slot.visibility == nil {
			continue
		}
		work, good := ribMul(uint64(slot.visibility.compiledCount), 8)
		if !good {
			return nil, ErrRibbonBudget
		}
		d.sampleWorkSteps, good = ribAdd(d.sampleWorkSteps, work)
		if !good {
			return nil, ErrRibbonBudget
		}
	}
	d.info.RetainedBytes, ok = ribAdd(sourceBytes, uint64(sourceAssetRetainedBytes(reflect.ValueOf(d), make(map[sourceAssetVisit]bool))))
	if !ok {
		return nil, ErrRibbonBudget
	}
	return d, nil
}

func (d *AttachmentDefinition) SampleQuote() (resultBytes, workspaceBytes, workSteps uint64, err error) {
	if d == nil {
		return 0, 0, 0, fmt.Errorf("ATCH定义为空")
	}
	// 全局轨借一槽局部视图复用选键；这些定长临时值不持有堆正文。
	workspace := uint64(unsafe.Sizeof(classicTrack{})) + uint64(unsafe.Sizeof(TrackWindow{})) + uint64(unsafe.Sizeof(ClassicSequenceInfo{})) + uint64(unsafe.Sizeof(ClassicMatrix48{})) + uint64(unsafe.Sizeof([4][4]float32{})) + uint64(unsafe.Sizeof([4]float32{}))
	return d.sampleResultBytes, workspace, d.sampleWorkSteps, nil
}

func (d *AttachmentDefinition) Sample(pose *NodePoseResult) ([]AttachmentSample, error) {
	if d == nil || pose == nil || pose.definition == nil {
		return nil, fmt.Errorf("ATCH缺已发布共同pose")
	}
	if err := validateNodePose(pose, d.nodePose, ClassicNodeGameArithmetic, pose.info.Time, pose.info.InstanceWorld, pose.info.Camera); err != nil {
		return nil, fmt.Errorf("ATCH共同pose：%w", err)
	}
	if pose.definition.info.Key != d.nodePose.info.Key || len(pose.body.globals) != len(d.globals) {
		return nil, fmt.Errorf("ATCH共同pose根或GLBS正文不符")
	}
	out := make([]AttachmentSample, len(d.slots))
	for i, slot := range d.slots {
		// 子模型World取栈顶S而非顶点矩阵S·T(−pivot)；后者平移不含pivot，挂点非零pivot时子模型会落回父原点侧。
		world, err := pose.NodeStack(slot.public.NodeIndex)
		if err != nil {
			return nil, fmt.Errorf("ATCH槽%d：%w", i, err)
		}
		out[i] = AttachmentSample{Ordinal: slot.public.Ordinal, World: world, Visibility: d.sampleVisibility(slot.visibility, pose)}
	}
	return out, nil
}

func (d *AttachmentDefinition) sampleVisibility(track *classicTrack, pose *NodePoseResult) float32 {
	if track == nil || track.compiledCount == 0 {
		return 1
	}
	time := pose.info.Time
	sequences := d.sequences
	if track.global >= 0 {
		// 取已接纳GLBS槽的实际帧，不从elapsed重建或重新取模。
		view := *track
		view.global = -1
		windows := [1]TrackWindow{{Count: len(track.keys)}}
		seqs := [1]ClassicSequenceInfo{{End: int32(d.globals[track.global])}}
		view.windows = windows[:]
		time = ClassicTime{Sequence: 0, FrameMS: int32(pose.body.globals[track.global])}
		return attachmentTrackValue(&view, time, seqs[:], d.globals)
	}
	return attachmentTrackValue(track, time, sequences, d.globals)
}

func attachmentTrackValue(track *classicTrack, time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32) float32 {
	a, b, delta, period, count := track.selectedPair(time, sequences, globals)
	if count == 0 {
		return 1
	}
	if count == 1 {
		return a.Value[0]
	}
	den := b.Frame - a.Frame
	if den < 0 {
		den += period
	}
	step := den == 0
	var ratio float32
	if !step {
		ratio = float32(float32(delta) / float32(den))
	}
	return classicGameScalarValue(track.interpolation, a, b, ratio, step)
}
