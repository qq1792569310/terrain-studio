package mdx

import "errors"

const PRE2CompilerABI uint32 = 1

var (
	ErrPRE2Input       = errors.New("PRE2输入无效")
	ErrPRE2Unsupported = errors.New("PRE2实际消费者尚未支持")
	ErrPRE2Budget      = errors.New("PRE2候选超过粒子或发射器条数策略")
)

// PRE2Stage按原0x54B保存整数域和浮点位型，不借用可写源记录。
type PRE2Stage struct{ Words [21]uint32 }
type PRE2StageSample struct {
	PackedARGB         uint32
	HeadCell, TailCell uint32
	Scale              float32
}
type PRE2Material struct{ DisableFlags, GXBlendMode uint32 }
type PRE2TextureRequirement struct {
	TextureID       uint32
	ReplaceableID   uint32
	Source          Texture
	RawSamplerFlags uint32
	ReferencedBy    []uint32
}
type PRE2EmitterDefinition struct {
	SourceOrdinal, NodeIndex uint32
	Stages                   [2]PRE2Stage
	Material                 PRE2Material
	TextureID                int32
	ReplaceableID            uint32
	PriorityPlane            int32
	Rows, Columns            uint32
	Head, Tail               bool
	TailLength               float32
	NativeFlags              uint32
	SourcePivot              [3]float32
}
type PRE2DefinitionInfo struct {
	Key, SourceSHA                                   ClassicDefinitionKey
	CompilerABI                                      uint32
	Format                                           ClassicFormat
	Target                                           ClassicTarget
	SourceVersion                                    uint32
	EmitterCount                                     uint32
	SequenceCount, CompiledSequenceCount             uint32
	GlobalSequenceCount, CompiledGlobalSequenceCount uint32
	DefaultSequence                                  int32
	HasAnimationHandle, CameraDependent              bool
	Dependencies                                     ClassicDependencies
}

type PRE2PrototypeID uint64
type PRE2ModelKey struct {
	DocID                       string
	ModelInstanceID, Generation uint64
}
type PRE2ClockStamp struct {
	DocID                                         string
	Revision, TerrainOrder                        uint64
	SimulationRevision, SampleSerial              uint64
	StepSerial, PosePublishSerial, CameraRevision uint64
}
type PRE2Budget struct {
	MaxEmitters, MaxParticles uint64
}
type PRE2SystemOptions struct {
	Density float32
	Budget  PRE2Budget
}
type PRE2Cost struct {
	PrototypeCount, ModelCount, EmitterCount uint64
	// CPU实际持有的容量与存活数。
	AllocatedParticles, LiveParticles uint64
	// 驻留发射器数量与已请求的槽数，实际GPU统计由完成回执提供。
	ResidentEmitters, ResidentCapacity uint64
}
type PRE2EmitterDelta struct {
	SourceOrdinal uint32
	Seconds       float32
}
type PRE2PublishInput struct {
	VisibilityDomain PRE2VisibilityDomain
	VisibilityPreF   bool
	NodeDomain       ClassicNodeDomain
	Time             ClassicTime
	ModelWorld       [16]float32
	Camera           ClassicCamera
	Deltas           []PRE2EmitterDelta
	NodePose         *NodePoseResult
}

// PRE2Particle的字段顺序对应原32B；slot目录独立于记录正文。
type PRE2Particle struct {
	Position [3]float32
	Stage    uint32
	Velocity [3]float32
	Age      float32
}
type PRE2LiveParticle struct {
	PoolSlot uint32
	Particle PRE2Particle
}
type PRE2EmitterSnapshot struct {
	DefinitionKey                                  ClassicDefinitionKey
	ModelInstanceID, EmitterInstanceID, Generation uint64
	SourceOrdinal                                  uint32
	NodeWorld                                      ClassicMatrix48
	SortCenter                                     [3]float32
	RuntimeFlags                                   uint32
	Retired                                        bool
	Resident                                       bool
	NodeDomain                                     ClassicNodeDomain
	VisibilityDomain                               PRE2VisibilityDomain
	Live                                           []PRE2LiveParticle
}
type PRE2SnapshotInput struct{ Stamp PRE2ClockStamp }
type PRE2SnapshotInfo struct {
	DocID                                         string
	Revision, TerrainOrder                        uint64
	SimulationRevision, SampleSerial              uint64
	StepSerial, PosePublishSerial, CameraRevision uint64
	Digest                                        [32]byte
}
