package render

import (
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

type CliffTarget uint8

const CliffKKWEEditorD3D8 CliffTarget = 1

type CliffLightingScope uint8

const CliffLightingDNCPreview CliffLightingScope = 1

// 专用崖坡消费独立静态源；此配置不冒原进程的现场全局值。
type CliffProfile struct {
	Target       CliffTarget
	BaseFlags    uint32
	MaterialARGB uint32
	Lighting     CliffLightingScope
}

func DefaultCliffProfile() CliffProfile {
	return CliffProfile{Target: CliffKKWEEditorD3D8, BaseFlags: 0x7f, MaterialARGB: 0xffffffff, Lighting: CliffLightingDNCPreview}
}

type CliffTextureBinding struct {
	ObjectKey          cliff.TextureObjectKey
	Texture            AssetKey
	NativeSamplerFlags uint32
	SourceKey          LogicalSourceKey
}

// State与对象目录来自同次冷准备；公开切片仅在Open同步借用并完整自有复制。
type CliffSource struct {
	Key   AssetKey
	State *cliff.State
	// 实际预冷模型/纹理的固定资源域，逻辑CliffIDs追加不改变已有资源含义。
	ResourceUniverseKey AssetKey
	// 与冷State相同的真实不可变规则；dry场景也不能从水或默认值猜测。
	Ground *water.GroundDefinition
	// C完整冷目录/BVH声明；不是Go heap、GPU峰值或renderer推测值。
	ColdCatalogBytes     uint64
	Textures             []CliffTextureBinding
	Profile              CliffProfile
	RuntimeGround        []GroundTexture
	RuntimeGroundObjects []cliff.TextureObjectKey
	GroundFallback       *CliffTextureBinding
	TopologyGroundPool   []TopologyGroundBinding
}

// 完整冷池按真实ID绑定源，不预分配作者运行索引。
type TopologyGroundBinding struct {
	Ground     GroundTexture
	ObjectKey  cliff.TextureObjectKey
	SourceKey  LogicalSourceKey
	ProfileKey LogicalSourceKey
}

type TerrainChangeMask uint8

const (
	TerrainChangeHeightLow14 TerrainChangeMask = 1 << iota
	TerrainChangeGroundMaterial
	TerrainChangeTopology
	TerrainChangeRamp
	TerrainChangeWaterRaw
	TerrainChangeWaterFlag
)

type CliffRecoveryInfo struct {
	DocID                                       string
	Revision                                    uint64
	CatalogHash, LayoutKey, StateKey, Integrity AssetKey
	WaterPreparedCatalog, WaterCatalog          AssetKey
	WaterCreated                                bool
	NativePointsKey                             AssetKey
	CliffPaletteKey, CliffCatalogKey            AssetKey
	CliffResourceUniverse                       AssetKey
	SpecialRuntimeKey, SpecialAuthorKey         AssetKey
}

// 统计只代表成功Prepare的逻辑消费，不能当GPU执行数、显存或FPS。
type CliffFrameStats struct {
	ActiveChunks, Slots, Nodes, Layers                   uint64
	PrimitiveRuns, NormalRuns, ShadeRuns, TextureObjects uint64
	ColdCatalogBytes, InstanceBytes                      uint64
	LocalPoolUnbound, AnchorGlobalsUnbound               bool
}

type CliffUpdateStats struct {
	NativeVisits, ReverseVisits, TouchedChunks       uint64
	CopiedBytes                                      uint64
	GeometryCreated, GeometryReused, GeometryRetired uint64
	RestoreRevision, ReplayCount                     uint64
}
