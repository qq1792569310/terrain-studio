package mdx

// Classic格式和执行域显式绑定，不能从当前姿态推断解析或采样规则。
type ClassicFormat uint8

const (
	ClassicBinaryMDX ClassicFormat = iota + 1
	ClassicTextMDL
)

type ClassicTarget uint8

const ClassicKKWEEditorD3D8 ClassicTarget = 1
const ClassicCompilerABI uint32 = 1

// ClassicMaterialDomain显式限定普通GEOS材质、TXAN与数值排序消费，不改变共同节点和效果采样域。
type ClassicMaterialDomain uint8

const (
	ClassicMaterialLegacy ClassicMaterialDomain = iota
	ClassicMaterialGameD3D9
)

// ClassicScalarDomain只限定普通GEOS的GEOA-alpha和KMTA，不改变共同节点或效果轨道。
type ClassicScalarDomain uint8

const (
	ClassicScalarLegacy ClassicScalarDomain = iota
	ClassicScalarGame
)

// ClassicNodeDomain限定节点轨算术、已证Game公告板/轴锁/直接DNI归一及旋转实际写门；不替代源准入、材质或其它轨道域。
type ClassicNodeDomain uint8

const (
	ClassicNodeLegacy ClassicNodeDomain = iota
	ClassicNodeGameArithmetic
)

type ClassicCompileOptions struct {
	Format ClassicFormat
	Target ClassicTarget
}

type ClassicDefinitionKey [32]byte

type ClassicDefinitionInfo struct {
	Key, SharedKey, SourceSHA                        ClassicDefinitionKey
	CompilerABI                                      uint32
	Format                                           ClassicFormat
	Target                                           ClassicTarget
	MaterialDomain                                   ClassicMaterialDomain
	ScalarDomain                                     ClassicScalarDomain
	NodeDomain                                       ClassicNodeDomain
	SourceNormalsRepaired                            bool // 源NRMS缺失或含非有限值，已由三角形重建（V3政策，待原生证）；占原填充字节。
	SourcePivotsRepaired                             bool // 限定的静态Game二进制GEOS已有非有限PIVT分量在冷边界置0。
	SourceVersion                                    uint32
	GeosetCount, MaterialCount, LayerCount           uint32
	SourceNodeCount, VisualNodeCount, BoneCount      uint32
	SequenceCount, CompiledSequenceCount             uint32
	GlobalSequenceCount, CompiledGlobalSequenceCount uint32
	DefaultSequence                                  int32
	HasAnimationHandle, CameraDependent              bool
	Dependencies                                     ClassicDependencies
	RetainedBytes                                    uint64
	DefaultUVBytes                                   uint64
}

type ClassicDependencies struct {
	PRE2, PREM, RIBB, Attachments, LocalLights, Events, Sounds bool
	CameraAnchored, Billboard, DontInherit                     bool
}

type ClassicSequenceInfo struct {
	Index      uint32
	Name       string
	Start, End int32
	Flags      uint32
	Rarity     float32
	Compiled   bool
	HasExtent  bool
	Extent     ModelExtent
}

type ClassicTextureRequirement struct {
	TextureID    uint32
	OutsideTEXS  bool // 层TextureID超出TEXS：原6F13CA00不校验即按索引取句柄；Source为空，由资源层绑定替代纹理。
	Source       Texture
	ReferencedBy []uint32
}

type ClassicNodeIdentity struct {
	SourceOrdinal                      uint32
	FileObjectID                       int32
	Kind                               string
	VisualID, BoneSlot, ParentVisualID int32
}

// ClassicMatrix48依次为三个xyz基列和xyz平移；结果已经包含实例World。
type ClassicMatrix48 [12]float32

type ClassicAABB struct {
	Min, Max [3]float32
	Valid    bool
}

type ClassicSkinMode uint8

const (
	ClassicNoAnimationTree ClassicSkinMode = iota + 1
	ClassicRigidWorld
	ClassicVertexGroups
)

// ClassicGeometry的正文所有权由出口决定：导出是自有副本，借用与冻结定义共享且只读。
type ClassicGeometry struct {
	Identities           []ClassicNodeIdentity
	BoneSlotToVisualNode []uint32
	Geosets              []ClassicGeoset
	Materials            []ClassicMaterial
	Textures             []Texture
	HasRootExtent        bool
	RootExtent           ModelExtent
}

type ClassicGeoset struct {
	ID, MaterialID    uint32
	Vertices, Normals []float32
	UVSets            [][]float32
	Draws             []PrimitiveDraw
	GNDX              []byte
	MTGC, MATS        []uint32
	SkinMode          ClassicSkinMode
	GroupBindBounds   []ClassicAABB
	HasSortCenter     bool
	SortCenter        [3]float32
}

type ClassicMaterial struct {
	ID            uint32
	PriorityPlane int32
	RenderMode    uint32
	Layers        []ClassicLayer
}

type ClassicLayer struct {
	ID, MaterialID, SourceLayer   uint32
	FilterMode, Shading, CoordID  uint32
	TextureID, TextureAnimationID int32
	StaticAlpha                   float32
}

// FrameMS为已解析循环/非循环的原signed绝对帧；global独立且按u32回绕。
type ClassicTime struct {
	Sequence        int32
	FrameMS         int32
	GlobalElapsedMS uint32
}

type ClassicCamera struct {
	Present                bool
	Eye, Target, Direction [3]float32
}

type ClassicSampleInput struct {
	Time          ClassicTime
	InstanceWorld [16]float32
	Camera        ClassicCamera
	Opacity       uint8
	Publication   *ModelPublication
	Scalar        *ClassicScalarResult
	NodePose      *NodePoseResult
}

// ClassicSample正文仅借用到下一次Sample尝试或Reset，失败也终结上次借用。
type ClassicSample struct {
	Definition      ClassicDefinitionKey
	Time            ClassicTime
	Groups          []ClassicMatrix48
	Geosets         []ClassicGeosetSample
	Layers          []ClassicLayerSample
	TextureMatrices []ClassicTextureMatrixSample
}

type ClassicGeosetSample struct {
	GeosetID               uint32
	SkinMode               ClassicSkinMode
	FirstGroup, GroupCount uint32
	PackedBGRA             uint32
	RawAlpha               float32
	Visible                bool
}

type ClassicLayerSample struct {
	LayerID            uint32
	TextureID          int32
	RawAlpha           float32
	Visibility         uint8
	TextureAnimationID int32
}

type ClassicTextureMatrixSample struct {
	TextureAnimationID uint32
	Matrix             ClassicMatrix48
}
