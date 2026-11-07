// Package render 实现地表、经典动态主网格及局部编辑的常驻GPU渲染。
package render

import (
	"errors"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
	"terrainstudiokaijuv3/internal/war3/weather"

	"kaijuengine.com/rendering"
)

var (
	ErrClosed       = errors.New("渲染器已关闭")
	ErrNotOpen      = errors.New("渲染器尚未打开场景")
	ErrConflict     = errors.New("渲染器文档或版本冲突")
	ErrInvalidInput = errors.New("渲染输入无效")
	ErrUnsupported  = errors.New("首期渲染器不支持该输入")
	ErrCaptureLimit = errors.New("截图请求或结果达到保留上限")
)

type AssetKey [32]byte
type ObjectID struct{ Slot, Generation uint32 }

// TerrainSource 是独立拥有的原 W3E 点；Width/Height 为格点数。
// GroundTiles保留完整原表；当前7B点只用byte4低四位寻址，高位不冒作扩展索引。
type TerrainSource struct {
	Width, Height uint32
	Center        [2]float32
	Points        [][7]byte
	GroundTiles   []uint32
}

// GroundTexture 的整张原生图有四行，Columns 只能为四或八。
type GroundTexture struct {
	TileID    uint32
	Texture   AssetKey
	Columns   uint32
	SourceMip uint32
}

type GroundTarget uint8

const GroundKKWEEditorD3D8 GroundTarget = 1

// GroundProfile 是显式兼容配置，不冒充当前原生进程的设备或质量现场。
type GroundProfile struct {
	Target             GroundTarget
	TextureQuality     uint8
	LegacyMaxDimension uint32
	UVQualityCache     uint8
}

func DefaultGroundProfile() GroundProfile {
	return GroundProfile{Target: GroundKKWEEditorD3D8, TextureQuality: 2, LegacyMaxDimension: 512}
}

type TextureSampling uint8

const (
	SamplingExistingModel TextureSampling = iota
	SamplingNativeGroundSingleLevel
	SamplingNativeShade
	SamplingNativeWater
	SamplingNativeCliff
	SamplingNativeBlight
)

// 普通槽与原NULL构造槽保独立来源；不能用定义的0x0E覆盖fallback的flags1。
type WaterSlotProfile uint8

const (
	WaterSlotOrdinary       WaterSlotProfile = 1
	WaterSlotNullFallbackV2 WaterSlotProfile = 2
)

type WaterTextureSlot struct {
	Texture AssetKey
	Profile WaterSlotProfile
}
type WaterMotion struct {
	Min, Max, Rate [3]float32
	ReverseUV      [2]bool
}
type WaterDefinition struct {
	Key                           AssetKey
	TypeIndex                     uint32
	RowID                         string
	Frames                        []WaterTextureSlot
	HeightOffset                  float32
	Cells                         uint32
	TextureRate                   float32
	TextureOffset                 int32
	Motion                        WaterMotion
	MinDepth, MaxDepth, DeepLevel float32
	DepthRGBA                     [4][4]byte
	GlobalRGBA                    [4]byte
	Lighting                      bool
	FilterMode                    uint32
	NativeSamplerFlags            uint32
}
type WaterPhaseState struct {
	Definition   AssetKey
	UpdateSerial uint64
	Offset       [3]float32
	Direction    [3]int32
	TextureTime  float32
	TextureIndex int32
}
type WaterFrameInput struct {
	CatalogHash AssetKey
	Types       []WaterPhaseState
}
type WaterDeformationMode uint8

const (
	WaterDeformationNoneInPreview     WaterDeformationMode = 1
	WaterDeformationUnsupportedActive WaterDeformationMode = 2
)

// 冷输入自有完整槽；相位只在同步Prepare期间借用，不能由renderer推进。
type WaterSource struct {
	Definitions []WaterDefinition
	GroundRules water.GroundRules
	Deformation WaterDeformationMode
	Phase       WaterFrameInput
}

// Key 必须覆盖纹理内容、mip 和采样方式，不能只标识路径。
// 经济模型 JPEG 使用编码与解码语义版本域；调色板和地表保原像素域。
type TextureAsset struct {
	Key              AssetKey
	Levels           []rendering.TextureMipRGBA
	RepeatU, RepeatV bool
	Sampling         TextureSampling
	// 经典模型显式消费最终Gx标志；地表和shade仍走各自原profile。
	ModelSampler       bool
	NativeSamplerFlags uint32
	modelBLP1          *modelBLP1Source
}

type modelBLP1Source struct {
	encoded         []byte
	decodeWorkspace uint64
	sourceMip       uint32
	groundBase      AssetKey
	groundWidth     uint32
	groundHeight    uint32
	ground          bool
}

// TakeModelBLP1Texture 接收已完成所需原级验证并计算 Key 的 BLP1 纹理。
// 经济模型 JPEG 可经完整熵验证使用编码与解码语义版本域；调色板和地表保原像素域。
// 调用后 encoded 的所有别名均只读；新描述符不修改原 Levels 或像素。
func TakeModelBLP1Texture(asset TextureAsset, encoded []byte, decodeWorkspace uint64) TextureAsset {
	levels := make([]rendering.TextureMipRGBA, len(asset.Levels))
	for i, level := range asset.Levels {
		levels[i] = rendering.TextureMipRGBA{Width: level.Width, Height: level.Height}
	}
	asset.Levels = levels
	asset.modelBLP1 = &modelBLP1Source{encoded: encoded, decodeWorkspace: decodeWorkspace}
	return asset
}

// TakeGroundJPEGTexture 接收已完整验证并计算原Key的单级地表BLP1 JPEG。
// 移交后编码正文的所有别名只读；来源原级及原像素身份随新描述符冻结。
func TakeGroundJPEGTexture(asset TextureAsset, encoded []byte, sourceMip uint32, decodeWorkspace uint64) TextureAsset {
	base := groundTextureBaseDigest(asset)
	level := asset.Levels[0]
	asset = TakeModelBLP1Texture(asset, encoded, decodeWorkspace)
	asset.modelBLP1.sourceMip = sourceMip
	asset.modelBLP1.groundBase = base
	asset.modelBLP1.groundWidth, asset.modelBLP1.groundHeight = level.Width, level.Height
	asset.modelBLP1.ground = true
	return asset
}

// ModelBLP1Allocation 返回编码源的身份和实际持有字节，不暴露可写正文。
func (asset TextureAsset) ModelBLP1Allocation() (identity any, bytes uint64) {
	if asset.modelBLP1 == nil {
		return nil, 0
	}
	return asset.modelBLP1, uint64(unsafe.Sizeof(modelBLP1Source{})) + uint64(cap(asset.modelBLP1.encoded))
}

// ModelBLP1DecodeWorkspace 返回该源预留的解码工作区字节。
func (asset TextureAsset) ModelBLP1DecodeWorkspace() uint64 {
	if asset.modelBLP1 == nil {
		return 0
	}
	return asset.modelBLP1.decodeWorkspace
}

// WeatherTextureBinding 是同一次资源准备所拥有的原级纹理；质量与出生倍率分开。
type WeatherTextureBinding struct {
	ProfileID       uint64
	Profile         *weather.Profile
	Texture         TextureAsset
	Source          LogicalSourceKey
	SourceMip       uint32
	RelativeQuality uint32
	IsBLP, HasMips  bool
}

// ShadeSource描述SavedSHD基础接收子链；固定bshd通过独立不可变mask和对象目录贡献。
// LUT行0/1是Terrain，行2/3是Object；每个元素均为未预乘RGBA8。
type ShadeSource struct {
	SavedSHD                       []byte
	SavedPresent                   bool
	LUT                            [4][256][4]byte
	ShadowEnabled, BoundaryEnabled bool
}

// FixedShadowMask已按原未预乘像素完成marker/alpha解码，正文保持源图顶部首行。
// Key包含来源、尺寸、anchor和mask身份；资格由资源层按原destructible getter核定。
type FixedShadowMask struct {
	Key              AssetKey
	Width, Height    uint32
	AnchorX, AnchorY int32
	Mask             []byte
}

// FixedShadowState只在冷准备/恢复时深拷贝，不在热Apply导出全图。
// 输入checkpoint及有序tail均只读借用，Open失败不消耗它们，可完整重试。
type FixedShadowState struct {
	DocID           string
	Revision        uint64
	Width, Height   uint32
	Center          [2]float32
	DefinitionHash  AssetKey
	LayoutKey       AssetKey
	Runtime         []byte
	Objects         []Object
	Integrity       AssetKey
	terrainBoundary terrainBoundary
	markerBasis     terrainMarkerBasis
}

// Direction是Kaiju XZY世界坐标中光线传播方向，光照取dot(normal,-Direction)。
type DirectionalLight struct{ Direction, Diffuse [3]float32 }
type LightingState struct {
	Ambient     [3]float32
	Directional []DirectionalLight
}
type FogMode uint8

const (
	FogNone FogMode = iota
	FogLinear
	FogExp
	FogExp2
)

// FogEvaluation选择已冻结环境的顶点雾或片元表雾；零值保留既有顶点路径。
type FogEvaluation uint8

const (
	FogEvaluationVertex FogEvaluation = iota
	FogEvaluationTable
)

type EnvironmentFog struct {
	Mode                FogMode
	Evaluation          FogEvaluation
	Color               [3]float32
	Start, End, Density float32
}

// EnvironmentState是已接纳的环境控制快照；渲染/capture不推进模型或昼夜时钟。
// LIGHT颜色及强度由资源层按原静态RGB/动画BGR和量化规则准备。
type EnvironmentState struct {
	Revision        uint64
	TimeOfDayHours  float32
	Terrain, Unit   LightingState
	Fog             EnvironmentFog
	LightingEnabled bool
	ShowBlight      bool
	// R85c：显示项开关；零值＝显示地图自身天空，所以未经terrain.view的环境照旧画天空。
	HideSky bool
}

// DNCBinding绑定实际编译定义和源正文；同一来源可在两个槽中独立使用。
type DNCBinding struct {
	DefinitionKey, SourceSHA mdx.ClassicDefinitionKey
}

type BlendMode uint8

const (
	BlendOpaque BlendMode = iota
	BlendCutout
	BlendAlpha
	BlendAdditive
)

// 逻辑来源不等于GPU内容身份；相同像素可复用Ref，但不能合并不同来源的排序token。
type LogicalSourceKey [32]byte

type ModelTextureBinding struct {
	TextureID          uint32
	Texture            AssetKey
	NativeSamplerFlags uint32
	SourceKey          LogicalSourceKey
}

type ModelAppearance struct {
	DefinitionRGB  [3]byte
	Opacity        uint8
	EffectiveScale [3]float32
}

type ModelState struct {
	DocID              string
	SimulationRevision uint64
}

// 仅在同步PrepareModelFrame内借用；不得I/O、重入或修改时基/锚点。
type ModelTimeSource interface {
	ResolveClassicTime(ObjectID, AssetKey) (mdx.ClassicTime, error)
}

// 宿主只读冻结结果；解析不推进时钟、F或实例carry。
type ClassicScalarResultSource interface {
	ResolveClassicScalarResult(ObjectID, AssetKey, LogicalSourceKey) (*mdx.ClassicScalarResult, error)
}

// 宿主只读借用已接纳的节点姿态；解析不推进实例历史。
type NodePoseResultSource interface {
	ResolveNodePoseResult(ObjectID, AssetKey, LogicalSourceKey) (*mdx.NodePoseResult, error)
}

type ModelFrameInput struct {
	DocID                            string
	SimulationRevision, SampleSerial uint64
	PosePublishSerial                uint64
	TimelineMS                       int64
	GlobalElapsedMS                  uint32
	DNC                              [2]*mdx.DNCSnapshot
	Times                            ModelTimeSource
	Water                            *WaterFrameInput
	Weather                          *weather.RenderSnapshot
	PRE2                             *mdx.PRE2RenderSnapshot
	PRE2Resident                     *mdx.PRE2ResidentFrame
	PRE2Bindings                     PRE2BindingSource
	PRE2ObjectInstances              map[ObjectID]uint64
	PRE2DrawModels                   []PRE2ModelIdentity
	DerivedModels                    []DerivedModelFrame
	Ribbon                           *mdx.RibbonRenderSnapshot
	RibbonBindings                   RibbonBindingSource
	RibbonObjectInstances            map[ObjectID]uint64
	RibbonDrawModels                 []RibbonModelIdentity
	ModelPublications                ModelPublicationSource
	ScalarResults                    ClassicScalarResultSource
	NodePoses                        NodePoseResultSource
	// 同事件逻辑实例按共同pose采样的模型LITE；只读纯值，不推进任何时钟。
	LocalLights []LocalLight
	// R84：模型EVTS派生的动态贴地splat；按绘制序，已是本事件冻结的颜色与图集格。
	GroundSplats []GroundSplat
}

type GroundSplatLayer uint8

const (
	// UBR：画在静态建筑ubersplat之后。
	GroundSplatUber GroundSplatLayer = 1
	// SPL/FPT：画在UBR之后、shade之前。
	GroundSplatSplat GroundSplatLayer = 2
)

// GroundSplat为War3世界XY中心、半边长与朝向轴（单位向量）；Atlas为(u0,v0,du,dv)纹理子矩形。
type GroundSplat struct {
	Layer    GroundSplatLayer
	Texture  AssetKey
	Center   [2]float32
	Axis     [2]float32
	Half     float32
	Atlas    [4]float32
	Color    [4]float32
	Additive bool
	// R89：原7646D0水上分支（水皮高于事件Z）。Z为War3世界水皮高，平面方块画在Z+2，
	// 只用于SPL/FPT；绘制改到模型之后（V3政策，待原生证）。
	Water bool
	Z     float32
}

// LocalLight为Kaiju XZY世界值；Point时Vector为位置，否则为光线传播方向。
// Diffuse/Ambient已是原记录字节色×强度/255；两强度只供原选灯键。
type LocalLight struct {
	Point                       bool
	Vector                      [3]float32
	Diffuse, Ambient            [3]float32
	Intensity, AmbientIntensity float32
}

type RibbonModelIdentity struct{ ModelInstanceID, Generation uint64 }

// 解析器仅同步借用同事件已冻结目录，不得I/O、重入或推进模拟。
type RibbonBindingSource interface {
	ResolveRibbonBinding(modelInstanceID uint64) (AssetKey, LogicalSourceKey, error)
}
type ModelPublicationSource interface {
	ResolveModelPublication(ObjectID, AssetKey) (*mdx.ModelPublication, error)
}

type PRE2ModelIdentity struct{ ModelInstanceID, Generation uint64 }

// 派生模型与作者DOO分域；World沿Object的Kaiju坐标，时基已由逻辑owner冻结。
type DerivedModelFrame struct {
	ModelInstanceID, Generation uint64
	Asset                       AssetKey
	SourceKey                   LogicalSourceKey
	World                       [16]float32
	Appearance                  ModelAppearance
	Time                        mdx.ClassicTime
	DrawOrdinal                 uint32
	Publication                 *mdx.ModelPublication
	ScalarResult                *mdx.ClassicScalarResult
	NodePose                    *mdx.NodePoseResult
}

// 只在同步Prepare内借用；解析器不得I/O、重入或推进逻辑状态。
type PRE2BindingSource interface {
	ResolvePRE2Binding(modelInstanceID uint64) (AssetKey, LogicalSourceKey, error)
}

type ModelRecoveryInfo struct {
	DocID                                          string
	Revision, SimulationRevision, LastSampleSerial uint64
	CatalogHash, Integrity                         AssetKey
}

type UnsupportedFeature struct {
	Asset           AssetKey
	Feature, Detail string
}

// Definition成功后只读；渲染器只在冷登记时导出bind几何，帧中不重编模型。
type ModelAsset struct {
	Key              AssetKey
	SourceKey        LogicalSourceKey
	RuntimeSourceKey LogicalSourceKey
	// 普通DOO声明资格保留原MODL两角，不以实际GEOS或排序后的盒替代。
	HasRootExtent bool
	RootExtent    mdx.ModelExtent
	// 发射可见性属于逻辑视图，不拆同源物理FX定义或原型。
	VisibilityDomain mdx.PRE2VisibilityDomain
	// 带状发射可见性独立于节点和PRE2，仅属于本逻辑视图。
	RibbonVisibilityDomain mdx.RIBBVisibilityDomain
	// 三标量执行域属于逻辑视图，不改变同源带状物理资源。
	RibbonScalarDomain mdx.RIBBScalarDomain
	// 节点算术属于逻辑来源视图；物理FX定义与原型不按此域拆分。
	NodeDomain mdx.ClassicNodeDomain
	// 图集槽执行域只属于逻辑视图，物理定义和原型继续同源共享。
	RibbonTextureSlotDomain mdx.RIBBTextureSlotDomain
	Definition              *mdx.ClassicDefinition
	NodePose                *mdx.NodePoseDefinition
	PRE2                    *mdx.PRE2Definition
	PRE2Textures            []PRE2TextureBinding
	Ribbon                  *mdx.RibbonDefinition
	RibbonTextures          []RibbonTextureBinding
	Attachments             *mdx.AttachmentDefinition
	AttachmentModels        []AttachmentModelBinding
	Lights                  *mdx.LocalLightDefinition
	PREM                    *mdx.PREMDefinition
	PREMModels              []PREMModelBinding
	// R84：EVTS源与按源序解析成功的可视事件冷资源；越键与实例归逻辑owner。
	Events         *mdx.EventDefinition
	EventResources []EventResourceBinding
	Textures       []ModelTextureBinding
	Unsupported    []UnsupportedFeature
}

// 仅为成功载入的非空附件路径保存原槽序和子模型逻辑来源。
type AttachmentModelBinding struct {
	SourceOrdinal uint32
	Asset         AssetKey
	SourceKey     LogicalSourceKey
}

// 一代粒子按PREM源序绑定每粒子子模型；只为成功载入的模型路径保存。
type PREMModelBinding struct {
	SourceOrdinal uint32
	Asset         AssetKey
	SourceKey     LogicalSourceKey
}

// EventResourceBinding只为解析成功的可视事件保存；SPN指子模型来源，SPL/FPT/UBR指贴图与表行参数。
type EventResourceBinding struct {
	SourceOrdinal uint32
	Kind          mdx.EventKind
	Asset         AssetKey
	SourceKey     LogicalSourceKey
	Texture       AssetKey
	Splat         EventSplatParams
	Uber          EventUberParams
	// R89：SPL/FPT本行Water列别名行（原7646D0水上分支）；无别名或别名行不可画时HasWaterSplat为假，水上不画。
	WaterSplat    EventSplatParams
	HasWaterSplat bool
}

// EventSplatParams取SplatData行与INIT行图集（原762EF0两段key）；颜色为RGBA字节。
type EventSplatParams struct {
	Rows, Columns                  uint32
	Scale, Lifespan, Decay         float32
	UVLifespanStart, UVLifespanEnd uint32
	UVDecayStart, UVDecayEnd       uint32
	LifespanRepeat, DecayRepeat    uint32
	Start, Middle, End             [4]uint8
	Additive                       bool
}

// EventUberParams取UberSplatData行（原763420）：出生Start→Middle、停留Middle、衰减Middle→End。
type EventUberParams struct {
	Scale, Birth, Pause, Decay float32
	Start, Middle, End         [4]uint8
	Additive                   bool
}

// emitter自身ReplaceableID可覆盖同一TEXS，不能并入主网格TextureID目录。
type PRE2TextureBinding struct {
	SourceOrdinal uint32
	Binding       ModelTextureBinding
}

// LayerOrdinal是该emitter选中MTLS内部的源层序，不能按TEXS或像素合并。
type RibbonTextureBinding struct {
	SourceOrdinal, LayerOrdinal, ReplaceableID uint32
	Binding                                    ModelTextureBinding
}

type Object struct {
	ID             ObjectID
	Asset          AssetKey
	ModelSourceKey LogicalSourceKey
	// 普通doodad／destructible来源；单位、岸浪与生成实例不借同源资产继承此门。
	DoodadVisibility bool
	// 主mesh不支持时仍可保留原固定影子贡献，不借alpha零伪装为可绘对象。
	ShadowOnly bool
	// 预置Life0且模型有Death类序列：C时钟锁在该序列末帧，渲染端不另判；作者Life字节不改写。
	DeathAppearance bool
	ShadowMask      AssetKey
	// World 为上述 Y向上坐标中的 P*WorldWar3*P，不能再在渲染器二次换轴。
	World      [16]float32
	Appearance ModelAppearance
}

// Open成功后接管常规场景正文；checkpoint/tail是只读借用，成功或失败均不消耗它们。
type InitialScene struct {
	modelTexturesTaken bool
	DocID              string
	Revision           uint64
	Terrain            TerrainSource
	GroundProfile      GroundProfile
	Ground             []GroundTexture
	Shade              ShadeSource
	ShadowMasks        []FixedShadowMask
	// 同文档恢复必须继承历史计数并重放未接纳tail；显式新图Open才不带checkpoint。
	FixedShadowState     *FixedShadowState
	PendingShadowChanges []ChangeSet
	ModelState           ModelState
	ModelRecovery        *ModelRecoveryState
	Environment          EnvironmentState
	DNCBindings          [2]DNCBinding
	Textures             []TextureAsset
	Models               []ModelAsset
	Objects              []Object
	Water                *WaterSource
	// 潜在首类型资源与实际Created分开；Native是唯一受信运行点根，Points保旧dense来源。
	WaterResources      *TerrainWaterBinding
	NativePoints        *water.NativePointView
	Cliffs              *CliffSource
	Blight              *BlightSource
	CliffRecovery       *CliffRecoveryState
	PendingCliffChanges []ChangeSet
	TerrainMaterials    *TerrainMaterialState
	Unsupported         []UnsupportedFeature
	// 静态贴地影子／ubersplat目录；网格由当前地形派生，不入影子checkpoint或保存。
	GroundImages []GroundImage
	// R85b：地图脚本SetSkyModel选定的天空；nil表示原生同样不画天空。
	Sky *SkySource
}

// TakeSceneModelTextures 移交纹理目录、各级描述符和像素或 JPEG 编码正文的只读所有权。
// 调用后，调用方及其所有别名均不得修改这些目录、描述符或正文；它们仍可用于只读恢复。
// 未调用此函数的场景保持 Open 时复制纹理正文的原有隔离语义。
func TakeSceneModelTextures(scene InitialScene) InitialScene {
	scene.modelTexturesTaken = true
	return scene
}

type TerrainPointChange struct {
	Index         uint32
	Before, After [7]byte
}

type DirtyMask uint32

const (
	DirtyGeometry DirtyMask = 1 << iota
	DirtyGroundMaterial
	DirtyCliff
	DirtyWater
	DirtyShoreline
	DirtyBounds
	DirtyGroundedObjects
	DirtyNormals
	DirtyShadeReceiver
)

type DirtyChunk struct {
	X, Y uint32
	Mask DirtyMask
}
type ObjectChangeMask uint8

const (
	ObjectChangePosition   ObjectChangeMask = 1
	ObjectChangeRotation   ObjectChangeMask = 2
	ObjectChangeScale      ObjectChangeMask = 4
	ObjectChangeDefinition ObjectChangeMask = 8
)

type ObjectUpdate struct {
	Before, After Object
	// 来自作者字段差异，含Z的位置变化也触固定位图拆挂；不能由投影XY猜事件。
	ChangeMask ObjectChangeMask
}

type ObjectEventKind uint8

const (
	ObjectEventAdd    ObjectEventKind = 1
	ObjectEventRemove ObjectEventKind = 2
	ObjectEventUpdate ObjectEventKind = 3
)

// ObjectEvents引用下面三种正文，完整保留V3事务序；不是对KKWE多选外层次序的声明。
type ObjectEvent struct {
	Kind ObjectEventKind
	ID   ObjectID
}

// 高度低十四位、已载原palette的地表/变体和荒芜置清由完整7B前后值校验。
type ChangeSet struct {
	DocID                  string
	BaseRevision, Revision uint64
	Terrain                []TerrainPointChange
	TerrainChanges         TerrainChangeMask
	Dirty                  []DirtyChunk
	Upsert                 []Object
	Updated                []ObjectUpdate
	Remove                 []ObjectID
	ObjectEvents           []ObjectEvent
	// 单位作者增删改：GroundImageOwners列出的owner旧贴地图整组退休，GroundImages为其新记录。
	GroundImageOwners []ObjectID
	GroundImages      []GroundImage
	TerrainPlan       *editdoc.TerrainPlan      `json:"-"`
	NativePoints      *editdoc.NativePointDelta `json:"-"`
	terrainBinding    *TerrainPlanBinding
	TerrainMaterials  *editdoc.TerrainPaletteDelta `json:"-"`
	// 显式影子烘焙及其Undo/Redo对SavedSHD的像素净变化（R100）。
	SavedShadow []editdoc.ShadowCell `json:"-"`
}

// 矩阵列主序，GLSL 使用 projection*view*world；尺寸是 drawable 像素。
// 相机与射线同为 Y向上；Projection已由宿主做Vulkan Y翻转和Z[0,1]，渲染器不二次修正。
// View还须与宿主约定一致：标准RH look-at后翻right基补偿XZY反射，故基础正面为CW。
// 任意未经此补偿的RH View不属于本接口约定；作者负scale不另翻原cull状态。
type ViewState struct {
	Revision         uint64
	Width, Height    uint32
	View, Projection [16]float32
	Clear            [4]float32
	NativeCamera     mdx.ClassicCamera
}

type FrameIdentity struct {
	DocID                                                   string
	Scene, Token, Revision, View, ViewEpoch, CameraRevision uint64
	EnvironmentRevision                                     uint64
	SimulationRevision, SampleSerial                        uint64
	Order, RequiredAuthorOrder, VisibleExecutedThroughOrder uint64
	AuthorKey, PaletteKey, MaterialUniverseKey              AssetKey
	DerivedKey, ScheduleKey, ScopeKey, CoverageKey          AssetKey
}

// Receipt 只在同包真实 fence 完成且宿主报告成功呈现后发布。
type Receipt struct {
	Identity                   FrameIdentity
	Submission, DeviceEpoch    uint64
	FlightSlot, FlightCount    uint32
	Width, Height              uint32
	CompletedUTC, PresentedUTC time.Time
	TimelineMS                 int64
	GlobalElapsedMS            uint32
	ModelSampleHash            AssetKey
	PRE2SampleHash             AssetKey
	RibbonSampleHash           AssetKey
	WaterSampleHash            AssetKey
	CliffSampleHash            AssetKey
	BlightSampleHash           AssetKey
	WeatherSampleHash          AssetKey
	TerrainDerivedHash         AssetKey
}

// 仅为本次成功准备的逻辑消费，不能当GPU驻留字节或真实draw数量。
type WaterFrameStats struct {
	Types, ActiveChunks, Quads, QueueCollected, QueueAccepted uint64
	ChangedChunks, GeometryCreated, GeometryRetired           uint64
}

type FrameError struct {
	Stage           string
	Identity        FrameIdentity
	Submission      uint64
	Message         string
	RecoverRequired bool
}

// 统计只用于核对目录登记与实际消费，不是显存或帧率估算。
// GeometryCreated/TextureAssets不代表GPU已热：FW在首次实际引用时才准备GPU后备。
// Visible/Culled是CPU捕获计划的视锥/范围分类，不冒GPU实际执行的对象数。
// Objects含ShadowOnly贡献目录；Visible/Culled只统计可画主mesh，不要求三者相加相等。
type ResourceStats struct {
	TerrainChunks, Objects, ModelAssets, TextureAssets         uint64
	GeometryCreated, GeometryRetired, ChangedChunks            uint64
	VisibleChunks, CulledChunks, VisibleObjects, CulledObjects uint64
}

// 只记录上次成功Apply的实际局部工作，不是累计、显存或普通帧性能计数。
type ShadowUpdateStats struct {
	Events, MaskPixels, TouchedCells, CombinedCells uint64
	TouchedChunks, TextureCreated, TextureReused    uint64
	TextureRetired                                  uint64
}

// 本帧逻辑消费统计，不是GPU物理内存或帧率。
type ModelFrameStats struct {
	SampledInstances, VisibleGeosets, PaletteBytes      uint64
	Queue20Collected, Queue20Accepted, Queue20Truncated uint64
	Queue24Collected, Queue24Accepted, Queue24Truncated uint64
	NormalFallbackMatrices                              uint64
	// 逻辑SampledInstances/PaletteBytes不变；以下分别计真实probe、完整Sample和正文复用。
	SnapshotProbeCount, SamplerCalls, ReusedSnapshots uint64
	// 只计从Sample复制的group字节，不能当GPU上传或所有Go分配。
	PaletteCopiedBytes uint64
	// 当前缓存逻辑owned计账，不是堆/RSS/显存；旧frame与原在途编码页另属其寿命域。
	SnapshotCacheEntries, SnapshotCacheBytes, SnapshotBudgetBypasses uint64
	// R84动态贴地splat：本帧记录数、复用与新建的CPU贴地网格数。
	GroundSplats, GroundSplatMeshesReused, GroundSplatMeshesBuilt uint64
}

type PRE2FrameStats struct {
	Emitters, RetiredEmitters, LiveParticles uint64
	Collected, Accepted, Truncated, Draws    uint64
	Vertices, Indices, OwnedBytes            uint64
}

// 准备数量来自CPU命令；其余数量只来自CompletedToken的64B真实GPU完成摘要。
type PRE2ResidentStats struct {
	PreparedEmitters, PreparedUpdates, RequestedCapacity uint64
	CompletedToken, CompletedSubmission, DeviceEpoch     uint64
	Emitters, LiveParticles, Capacity, VisibleParticles  uint64
	Draws, Vertices, Indices                             uint64
	// 本完成帧引用的持续布局和排序/间接输出申请字节；不含其他在途页，不是驱动物理显存。
	StorageBytes uint64
}

// 这是成功准备的逻辑消费，不冒GPU实际执行、显存或物理并发测量。
type RibbonFrameStats struct {
	Models, Emitters                  uint64
	Collected, Accepted, Truncated    uint64
	NonEmptyStrips, LayerRuns         uint64
	Vertices, WordIndices, OwnedBytes uint64
}

// 采样正文与实际packet分别标身份，不能把准备数量冒作真实GPU执行。
type WeatherFrameStats struct {
	SampleSerial, PacketToken             uint64
	Emitters, LiveParticles, Heads, Tails uint64
	Vertices, Indices, Runs               uint64
}

type Status struct {
	DocID                                                                 string
	Scene, AppliedRevision, LastToken                                     uint64
	View                                                                  ViewState
	EnvironmentRevision                                                   uint64
	DesiredSimulationRevision, ReadySimulationRevision, ReadySampleSerial uint64
	Models                                                                ModelFrameStats
	PRE2                                                                  PRE2FrameStats
	PRE2GPU                                                               PRE2ResidentStats
	Ribbon                                                                RibbonFrameStats
	Weather                                                               WeatherFrameStats
	Water                                                                 WaterFrameStats
	Cliffs                                                                CliffFrameStats
	CliffUpdate                                                           CliffUpdateStats
	Blight                                                                BlightFrameStats
	BlightUpdate                                                          BlightUpdateStats
	TerrainScope                                                          TerrainScopeStatus
	LastPresented                                                         *Receipt
	// 成功宿主Present的累计与约一秒采样；不按packet、pose或GPU完成次数计帧。
	RenderFPS                                float64
	PresentedFrames                          uint64
	LastError                                *FrameError
	Unsupported                              []UnsupportedFeature
	Stats                                    ResourceStats
	ShadowUpdate                             ShadowUpdateStats
	GroundImages                             GroundImageStats
	Sky                                      SkyStats
	ShadowRestoreRevision, ShadowReplayCount uint64
	Closed                                   bool
	Suspended                                bool
	// 与显式暂停分开：逻辑设备仍有效，但尚不能捕获具有真实drawable/交换链的帧。
	PresentationPending bool
}

type CaptureRequest struct {
	DocID                    string
	ID                       string
	Revision, CameraRevision uint64
	EnvironmentRevision      uint64
	SimulationRevision       uint64
}
type CaptureState string

const (
	CapturePending   CaptureState = "pending"
	CaptureCompleted CaptureState = "completed"
	CaptureFailed    CaptureState = "failed"
)

// RGBA 是顶部首行的紧密 RGBA8 自有副本；PNG 编码由宿主完成。
type CaptureResult struct {
	ID            string
	State         CaptureState
	Receipt       *Receipt
	Width, Height uint32
	RGBA          []byte
	Error         *FrameError
}
