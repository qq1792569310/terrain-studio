package cliff

import (
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 所有坐标、法线、范围均为WC3轴；B在上传边界只换轴一次。
type PointID uint32
type CellID uint32
type ChunkID uint32
type ModelID uint32
type TextureObjectKey [32]byte
type Key [32]byte
type FourCC [4]byte
type Vec2 [2]float32
type Vec3 [3]float32
type AABB struct{ Min, Max Vec3 }

type ErrorCode uint8

const (
	InvalidInput ErrorCode = iota + 1
	IdentityMismatch
	UnsupportedDomain
	MissingResource
	MalformedResource
	CapacityExceeded
	NoSurface
)

type Error struct {
	Code  ErrorCode
	Stage string
	Point PointID
	Chunk ChunkID
	Model ModelID
	Cause error
}

// 冷原始W3E正文身份与实际作者revision组成版本戳；它不是每次完整正文的新hash。
// SourceSHA不随编辑改变。真正无net change的Noop不推进Revision。
type GroundStamp struct {
	DocumentID string
	SourceSHA  [32]byte
	Revision   uint64
}
type GroundSnapshot struct {
	Stamp GroundStamp
	View  water.GroundView
	// 无ramp旧独立场景允许nil；实际走H7的ramp分支缺规则才UnsupportedDomain。
	Ground *water.GroundDefinition
}

type GridInput struct {
	Width, Height uint32
	AuthorOrigin  Vec2
}
type GridInfo struct {
	Key                                                           Key
	Width, Height, CellWidth, CellHeight, ChunkWidth, ChunkHeight uint32
	AuthorOrigin, NativeOrigin                                    Vec2
}

// 返回首word的XY高18位；低14位为零。消费XY时不从作者raw高度重造坐标。
type NativeCellSample struct {
	SelectedActualPoint PointID
	ReturnedID18        uint32
	AliasOriginPoint    PointID
	AliasOriginXY       Vec2
	// 这是原alias四角采样格，不是GUI作者逆映射。
	AliasColumn, AliasRow uint32
}

// 同步借用；调用返回后不保留Points/Patch，所有真实访问均先读overlay。
// Surface只含H7，不由water depth或flags4高度代替。
type SurfacePoint struct {
	ID       PointID
	Position Vec3
	Normal   Vec3
	Display  DisplayTile
}

type SurfaceHit struct {
	Cell        CellID
	Triangle    uint8
	Barycentric [3]float32
}
type SurfaceTriangle struct {
	Cell     CellID
	Triangle uint8
	Points   [3]PointID
	Position [3]Vec3
	Normal   [3]Vec3
}

// profile值由原静态初始化与本次V3预览裁决分别登记，不冒现场开关读回。
type OptionalBool struct{ Known, Value bool }
type Profile struct {
	ColdSeam bool
	// 原820000冷caller门；非零不进入合批，零才查询4D5CC0(5)。
	EditorTerrainMode uint32
	MergeFlag5        OptionalBool
	DebugNormals      bool
	// 5620B0专用receiver的821DEC/E8跨度输入；默认512/512为V3四tile预览选择，非BSS读回。
	CliffReceiverSpan Vec2
}

// 显式V3编辑预览：ColdSeam=true，EditorTerrainMode=1，MergeFlag5未绑定且不消费，Debug=false，receiver跨度512。
const CatalogBudgetBytes uint64 = 256 << 20

// R86：真实大图（如15308对象图冷三CP构造声明约1.39GB）须整图可开，实例/三CP逻辑账上限取2GiB。
const InstanceBudgetBytes uint64 = 2 << 30

// R86：每个作者/维护候选的统一预留（原32MiB），纯核候选取其3/4。冷首遍维护在一次候选内
// 建完全部可见块，坡崖密集小图实测真实并集约42KB/块（161×161图370块时已达15.5MB），原值整图拒开。
const CandidateBudgetBytes uint64 = 256 << 20

type Limits struct{ MaxOwnedBytes, MaxExportBytes uint64 }

// Special只适配已解析的DOO原尾记录，不重新解析或渲染特殊模型。
// Ordinal保原记录顺序；KnownNone与未知/缺坏footprint不能互换。
type SpecialTerrain struct {
	Ordinal                         uint32
	TypeID                          FourCC
	Variation                       uint32
	X, Y                            int32
	FootprintWidth, FootprintHeight uint32
	FootprintSHA                    [32]byte
	KnownNone                       bool
}

type SelectionInput struct {
	Layout              *GridLayout
	Snapshot            GroundSnapshot
	GroundIDs, CliffIDs []FourCC
	Special             []SpecialTerrain
	Profile             Profile
	Limits              Limits
	SpecialRuntime      *special.Definition
	SpecialModels       []special.ModelRule
}
type CliffFieldMask uint8

const (
	NeedModelStem CliffFieldMask = 1 << iota
	NeedRampStem
	NeedGroundTile
	NeedUpperTile
	NeedTexture
)

type CliffTypeRequirement struct {
	PaletteIndex uint32
	ID           FourCC
	Fields       CliffFieldMask
}

// 先仅用点/拓扑计算真正读取的类型；不要求物化所有未用CliffIDs尾项。
type CliffTileKind uint8

const (
	CliffTileID CliffTileKind = iota + 1
	CliffTileNothing
)

type CliffTileField struct {
	Kind CliffTileKind
	ID   FourCC
	Raw  string
}
type CliffTypeRow struct {
	PaletteIndex          uint32
	ID                    FourCC
	GroundTile, UpperTile CliffTileField
	// C已按4F7110/50A420物化，A只消费；不能再补一层目录。
	TexturePath, ModelStem, RampStem string
}
type ModelProbe struct {
	ID   uint32
	Path string
}
type ModelPresence struct {
	ProbeID uint32
	Path    string
	Present bool
}
type SelectionStep struct {
	Cursor    *SelectionCursor
	Probes    []ModelProbe
	Selection *Selection
}

// 每步最多一个有序probe，便于保证mdl后mdx及首孔停止，I/O错误由C直接中止。
// ModelID按(CliffTypeIndex,请求stem/path,替换域)区分；不能只按pathname合并。
// 同正文TerrainSourceDefinition可共享，(ModelID,TextureID)的实例纹理绑定不可误并。
type ModelRequest struct {
	ID             ModelID
	RequestedPath  string
	CliffTypeIndex uint32
	Ramp           bool
	Variation      uint8
}
type RuntimeGround struct {
	Index uint32
	ID    FourCC
}
type DisplayKind uint8

const (
	DisplayInvalid DisplayKind = iota + 1
	DisplayNothing
	DisplayRuntimeGround
)

type DisplayTile struct {
	Point             PointID
	AuthorGroundIndex uint8
	// Code为5804E0最终高nibble0..15，保byte(index<<4)截位；它不直接决定面是否存在。
	Code uint8
	Kind DisplayKind
	// 62D900仅E回退AuthorGroundIndex，其它含F直接作为索引；越界绑定stock0。
	RuntimeGroundIndex uint32
	GroundID           FourCC
	UsesStock0         bool
	// 分配值/请求ID仅保来源诊断；绝不借此绕过Code截位去绑定纹理。
	HasAllocation               bool
	AllocatedRuntimeGroundIndex uint32
	RequestedGroundID           FourCC
}
type GroundSkipReason uint8

const (
	GroundPublished GroundSkipReason = iota
	GroundSpecialCovered
	GroundRampCovered
	GroundCliffCovered
)

type GroundLayer struct {
	Ordinal            uint8
	RuntimeGroundIndex uint32
	GroundID           FourCC
	UsesStock0         bool
	// 原62D6D0层记录：首层按起点variation低位给0/F，后层按四角mask。
	CornerMask, Variation uint8
	// 原材质排序tag：表内直接保index，stock0为FF；角mask独立，F0仅为原空组标记。
	PackedMaterialByte uint8
}
type GroundCellPublication struct {
	Cell    CellID
	Visible bool
	Reason  GroundSkipReason
	// 顺序BL,BR,TL,TR，已执行62D900；Layers按原index排序去重并保Ordinal。
	CornerIndices [4]uint8
	Layers        []GroundLayer
}

type ModelResource struct {
	ID     ModelID
	Source *mdx.TerrainSourceDefinition
}
type TextureBinding struct {
	Model     ModelID
	TextureID uint32
	Object    TextureObjectKey
}
type Resources struct {
	Models []ModelResource
	// 完整源TEXS需求；replaceable11已经由C映射为实际对象，未命中项保源对象。
	Textures []TextureBinding
	// DebugNormals开启时必备的stock12逻辑对象；不冒源TEXS项。
	NormalLineTexture TextureObjectKey
}
type ColdInput struct {
	Layout    *GridLayout
	Snapshot  GroundSnapshot
	Selection *Selection
	Resources Resources
	Limits    Limits
}
type SurfaceInput struct {
	Layout    *GridLayout
	Snapshot  GroundSnapshot
	GroundIDs []FourCC
	Limits    Limits
}

// OwnedBytes为完整候选A实例/派生/读plan逻辑总量；ExportBytes为本次自有CPU导出副本。
// SourceDefinition计256MiB目录账本；B先合计A两项+108*(Layer+Receiver+NormalLine顶点)+4*(对应indices)。
// GPU计数是完整候选R6几何总量，热时用缓存总数加减Touched，不扫描整图；ExportBytes热仅Touched。
// debug线/专用receiver各自给数，不得遗漏或重复计费，不能各给512MiB漏联合容量检查。
type Cost struct {
	OwnedBytes, ExportBytes                     uint64
	LayerVertexCount, IndexCount                uint64
	ReceiverVertexCount, ReceiverIndexCount     uint64
	NormalLineVertexCount, NormalLineIndexCount uint64
}

// 仅供旧无CliffSource/R1/R5独立场景；不造cliff源或默认GroundRules。

type StateInfo struct {
	Key, LayoutKey, SelectionKey, ResourceKey, DerivedKey    Key
	GroundStamp                                              GroundStamp
	Profile                                                  Profile
	OwnedBytes, ChunkCount, SlotCount, NodeCount, LayerCount uint64
}

// 先执行与B ground完全相同的57E210发布门；跳过格返回NoSurface。
// E/F并非NoSurface门。只含实际发布地面，不虚构专用cliff墙/坡模型的作者拾取。

type PointChange struct {
	Index         PointID
	Before, After [7]byte
}
type HeightClosure struct {
	NativeVisits, ReverseVisits, Execution []ChunkID
	PointNormalWrites                      []PointID
	SurfaceCells                           []CellID
	QualificationPoints                    []PointID
	QualificationCells                     []CellID
	QualificationChunks                    []ChunkID
}
type UpdateInput struct {
	batch       *authorBatchPermit
	nativeWater bool
	// Stamp为旧State的真实作者版本；View.Points是该版本完整base，Patch仅本次完整候选overlay。
	Before  GroundSnapshot
	Next    GroundStamp
	Changes []PointChange
	Limits  Limits
}
type PointNormalChange struct {
	Point         PointID
	Before, After Vec3
}
type HeightPatch struct {
	Next                                 *State
	NativeVisits, ReverseVisits, Touched []ChunkID
	PointNormals                         []PointNormalChange
	ChangedSurfaceCells                  []CellID
	DisplayDelta                         []DisplayTile
	OwnedBytes                           uint64 // 完整候选逻辑总量，同Next.Info；不是热复制字节
	CopiedBytes                          uint64 // 本次实际新建/COW私有页，供局部成本证据
}

// 完整净证先验：允许raw low14；既存renderer GroundMaterial兼容byte4的0x2F、byte5的0x1F。
// 0x20仅旧私有blight clear/Undo兼容，不授权C作者policy放开blight；其余字段不许变。
// 纯material/空地形变化只做实际revision对齐和必要display低nibble，不触height数学。

type PrimitiveGeometry struct {
	SourcePrimitive uint32
	SourceType      uint32
	NativeTopology  uint32
	Indices         []uint16
}
type MaterialGeometry struct {
	SourceMaterial, SourceLayer uint32
	TextureID, CoordID          uint32
	TextureObject               TextureObjectKey
	UV                          []Vec2
	Primitives                  []PrimitiveGeometry
}
type NodeGeometry struct {
	NodeID           uint32
	SourceModel      ModelID
	SourceGEOS       uint32
	Position, Normal []Vec3
	// node级原primitive独立于材质；0-layer node也不能从Materials[0]取代。
	Primitives  []PrimitiveGeometry
	ShadeUV     []Vec2
	Materials   []MaterialGeometry
	NormalLines *NormalGeometry
}

// 5808B0先按原归一/存储序生成辅助线端点，实体normal不改；gate=false时整个指针为nil。
type NormalGeometry struct {
	Position       []Vec3
	Indices        []uint16
	Normal         Vec3
	UV             Vec2
	NativeTopology uint32
	TextureObject  TextureObjectKey
}
type SlotGeometry struct {
	SlotID uint32
	// 原slot前四word严格为row0,col0,row1,col1。
	Range        [4]uint32
	Ramp, Merged bool
	Nodes        []NodeGeometry
}
type ChunkGeometry struct {
	Chunk      ChunkID
	Key        Key // 本chunk最终几何/normal/UV/primitive/材质身份的缓存摘要
	NativeBase Vec2
	// 原连续full4tile footprint与几何tight bounds分域。
	GeometryBounds         AABB
	GroundZMin, GroundZMax float32
	Slots                  []SlotGeometry
}

// nil仅冷/恢复低频全量导出；非nil严格按给定id原序，重复/越界拒绝。
// 每次返回完整选中chunk的自有深复制，热路仅传Touched，不隐式复制整图。
