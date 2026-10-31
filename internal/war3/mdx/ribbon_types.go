package mdx

import (
	"errors"
	"fmt"
)

const RibbonCompilerABI uint32 = 1

var (
	ErrRibbonInput          = errors.New("RIBB输入无效")
	ErrRibbonUnsupported    = errors.New("RIBB实际消费者尚未支持")
	ErrRibbonBudget         = errors.New("RIBB完整候选超过预算")
	ErrNativeBinaryRejected = errors.New("原Game二进制读取器明确拒绝")
)

// 只由Game岸浪专用报价在已证guard处包装，旧错误正文和原因链保持。
type nativeBinaryRejectedError struct{ cause error }

func (e nativeBinaryRejectedError) Error() string        { return e.cause.Error() }
func (e nativeBinaryRejectedError) Unwrap() error        { return e.cause }
func (e nativeBinaryRejectedError) Is(target error) bool { return target == ErrNativeBinaryRejected }

func riberr(s string) error { return fmt.Errorf("%w：%s", ErrRibbonInput, s) }
func ribbonCopy[T any](source []T) []T {
	if source == nil {
		return nil
	}
	out := make([]T, len(source))
	copy(out, source)
	return out
}

type RibbonDefinitionInfo struct {
	Key, SourceSHA                                                                         ClassicDefinitionKey
	CompilerABI                                                                            uint32
	Format                                                                                 ClassicFormat
	Target                                                                                 ClassicTarget
	SourceVersion                                                                          uint32
	EmitterCount, MaterialCount, LayerCount, SourceNodeCount, VisualNodeCount              uint32
	SequenceCount, CompiledSequenceCount, GlobalSequenceCount, CompiledGlobalSequenceCount uint32
	DefaultSequence                                                                        int32
	HasAnimationHandle, FullControllerMode, CameraDependent                                bool
	Dependencies                                                                           ClassicDependencies
	RetainedBytes                                                                          uint64
}
type RibbonEmitterDefinition struct {
	SourceOrdinal, NodeIndex                                         uint32
	MaterialID                                                       int32
	SourcePivot                                                      [3]float32
	HeightAbove, HeightBelow, LifeSpan, Alpha, Gravity, EmissionRate float32
	Color                                                            [3]float32
	Rows, Columns, TextureSlot, Capacity                             uint32
}
type RibbonLayerDefinition struct {
	SourceLayer                    uint32
	Layer                          ClassicLayer
	ReplaceableID, RawSamplerFlags uint32
}
type RibbonTextureRequirement struct {
	SourceOrdinal, SourceLayer     uint32
	TextureID                      int32
	ReplaceableID, RawSamplerFlags uint32
	Source                         Texture
}
type RibbonCompileBudget struct{ MaxWorkspaceBytes, MaxRetainedBytes, MaxWorkSteps uint64 }
type RibbonCompileQuote struct {
	SourceSHA                                                               ClassicDefinitionKey
	SourceBytes, ParseWorkspaceUpper, TypedDefinitionsUpper                 uint64
	WorkspacePeakUpper, RetainedUpper, WorkStepsUpper                       uint64
	SourceNodeUpper, EmitterUpper, TrackKeyUpper, LayerUpper, CapacityUpper uint64
	GameVersionAdmissible                                                   bool // 仅源声明/首LITE顺序门，不代表语法、结构或实际消费者已合格。
	NativeKRTX8Layout                                                       bool // 仅成功预扫的原生RIBB属性区含mode2/3的KRTX时为真。
}
type RibbonModelKey struct {
	DocID                       string
	ModelInstanceID, Generation uint64
}
type RibbonFrameStamp struct {
	DocID                                                                                       string
	Revision, TerrainOrder, SimulationRevision, SampleSerial, PosePublishSerial, CameraRevision uint64
}
type RibbonBudget struct {
	MaxModels, MaxEmitters, MaxPointCapacity, MaxWorkSteps, MaxRuntimeBytes, MaxSnapshotBytes uint64
}
type RibbonRuntimeCost struct{ ModelCount, EmitterCount, PointCapacity, LivePairs, MetadataBytes, OwnedBytes uint64 }
type RibbonModelCreateInput struct {
	Key    RibbonModelKey
	Budget RibbonBudget
}
type RibbonUpdateQuote struct {
	BeforeDigest                                                                                              [32]byte
	MaxPoseCalls                                                                                              uint32
	RetainedUpper, WorkspacePeakUpper, AdditionalPeakUpper, WorkStepsUpper, RuntimePeakUpper, FrozenPeakUpper uint64
}
type RibbonModelQuote struct {
	DefinitionKey                                                                                                            ClassicDefinitionKey
	BeforeDigest                                                                                                             [32]byte
	PointCapacity, RetainedUpper, WorkspacePeakUpper, AdditionalPeakUpper, WorkStepsUpper, RuntimePeakUpper, FrozenPeakUpper uint64
}

// Hold为V3锁帧政策：置位后AdvanceAnimation不推进本序列局部帧（不回绕），GLBS与PRE2增量照常。
type ModelPlaybackInput struct {
	Sequence, FrameMS *int32
	GlobalElapsedMS   *uint32
	Speed             *float32
	Paused            *bool
	Hold              *bool
}
type ModelAnimationInput struct {
	AnimationCurrentMS *uint32
	IncrementMS        *int32
}
type ModelPoseInput struct {
	VisibilityDomain        PRE2VisibilityDomain
	RibbonVisibilityDomain  RIBBVisibilityDomain
	NodeDomain              ClassicNodeDomain
	RibbonScalarDomain      RIBBScalarDomain
	InstanceWorld           [16]float32
	Camera                  ClassicCamera
	RibbonTextureSlotDomain RIBBTextureSlotDomain
}
type RibbonTickReader func() (uint32, error)
type ModelPublishHooks struct {
	ReadRibbonTick  RibbonTickReader
	PublishPRE2Node func(*ModelNodePublication) error
}
type ModelNodePublicationInfo struct {
	RibbonFrameStamp
	Key                            RibbonModelKey
	SourceSHA, RibbonDefinitionKey ClassicDefinitionKey
	SourceNode, SourceOrdinal      uint32
	NativeKind                     uint8
	NodeDomain                     ClassicNodeDomain
	VisibilityDomain               PRE2VisibilityDomain
	CallOrdinal                    uint32
	PublishSerial                  uint64
}
type ModelPublicationInfo struct {
	RibbonFrameStamp
	Key                                              RibbonModelKey
	RibbonDefinitionKey, SourceSHA                   ClassicDefinitionKey
	Format                                           ClassicFormat
	Target                                           ClassicTarget
	NodeDomain                                       ClassicNodeDomain
	VisibilityDomain                                 PRE2VisibilityDomain
	RibbonVisibilityDomain                           RIBBVisibilityDomain
	RibbonScalarDomain                               RIBBScalarDomain
	RibbonTextureSlotDomain                          RIBBTextureSlotDomain
	Sequence, FrameMS, VisualSequence, VisualFrameMS int32
	LastPoseStamp                                    RibbonFrameStamp
	Speed                                            float32
	Paused                                           bool
	PreviewGlobalElapsedMS                           uint32
	FullControllerMode, PosePublished                bool
	Digest, VisualKey, ClockDigest                   [32]byte
	RetainedBytes                                    uint64
}
type RibbonVertex struct {
	Position [3]float32
	UV       [2]float32
}
type RibbonModelSnapshot struct {
	Key                        RibbonModelKey
	DefinitionKey              ClassicDefinitionKey
	SubmitEnabled              bool
	NodeDomain                 ClassicNodeDomain
	VisibilityDomain           PRE2VisibilityDomain
	RibbonVisibilityDomain     RIBBVisibilityDomain
	EmitterFirst, EmitterCount uint32
	ModelWorld                 ClassicMatrix48
	PublicationDigest          [32]byte
	RibbonScalarDomain         RIBBScalarDomain
	RibbonTextureSlotDomain    RIBBTextureSlotDomain
}
type RibbonEmitterSnapshot struct {
	DefinitionKey                                                           ClassicDefinitionKey
	ModelInstanceID, Generation                                             uint64
	SourceOrdinal, NodeIndex                                                uint32
	PivotWorld                                                              [3]float32
	PackedARGB, RuntimeFlags, Capacity, Head, Tail, VertexCount, IndexCount uint32
	PublishSerial                                                           uint64
}
type RibbonSnapshotInfo struct {
	RibbonFrameStamp
	Digest, ClockDigest [32]byte
	RetainedBytes       uint64
}
type RibbonSnapshotInput struct{ Stamp RibbonFrameStamp }
type RibbonSnapshotQuote struct {
	ModelCount, EmitterCount                                                                       uint64
	MetadataOwnedUpper, WorkspacePeakUpper, AdditionalPeakUpper, RuntimePeakUpper, FrozenPeakUpper uint64
}
type RibbonBudgetRoot struct {
	Model       *RibbonModelState
	Publication *ModelPublication
	Snapshot    *RibbonRenderSnapshot
}
type RibbonOwnedCost struct{ ModelBytes, PublicationBytes, SnapshotBytes, TotalBytes uint64 }
