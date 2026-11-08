// Package editdoc 管理常驻作者数据、局部编辑事务、历史和原包保护保存。
package editdoc

import (
	"errors"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/special"
)

var (
	ErrMemberNotFound   = errors.New("editdoc: 原包没有该成员")
	ErrClosed           = errors.New("editdoc: 文档已关闭")
	ErrBusy             = errors.New("editdoc: 文档正在执行其他写操作")
	ErrRevisionConflict = errors.New("editdoc: 文档版本冲突")
	ErrCommandConflict  = errors.New("editdoc: 命令标识与原请求冲突")
	ErrInvalidEdit      = errors.New("editdoc: 编辑参数无效")
	ErrHistoryBudget    = errors.New("editdoc: 历史容量不足")
	ErrUnsupported      = errors.New("editdoc: 首期尚未支持该操作或格式")
	ErrStrokeActive     = errors.New("editdoc: 连续手势尚未结束")
	ErrStrokeSequence   = errors.New("editdoc: 连续手势身份或序号冲突")
)

// OpenOptions的ReadCacheBytes为零时采用默认缓存大小，负数无效。工作目录由宿主提供，
// 必须是本项目 tmp 内的私有绝对路径；保护路径包括当前游戏归档。
type OpenOptions struct {
	DocumentID      string
	WorkDir         string
	ProtectedPaths  []string
	ReadCacheBytes  int64
	Logf            func(string, ...any)
	BrushRules      *BrushRules
	TerrainPolicy   TerrainPolicy
	PlacementPolicy PlacementPolicy
	Random          *kkwerand.Process
}

// Handle 只在所属文档内有效，不等于 DOO 创建编号或磁盘记录序号。
type Handle struct {
	Slot       uint32
	Generation uint32
}

type Meta struct {
	CommandID        string
	ExpectedRevision uint64
	// 只由唯一worker提供；零值由Doc真实已提交前驱分配，公网不可上传。
	TerrainOrder uint64 `json:"-"`
}

type Placement struct {
	Handle    Handle
	TypeID    [4]byte
	Variation int32
	Position  [3]float32
	Angle     float32
	Scale     [3]float32
	Flags     byte
	Life      byte
	// RuntimeAngle由文档持有，只读；冷DOO兼容与作者原Angle分开，不能由客户端上传。
	RuntimeAngle float32
}

// PlacementSpec 由宿主预先核实资源资格，本文档不在编辑热路加载模型。
// 新记录采用 ItemTable=-1 和空掉落组；首期不修改这些作者字段。
type PlacementSpec struct {
	TypeID    [4]byte
	Variation int32
	Position  [3]float32
	Angle     float32
	Scale     [3]float32
	Flags     byte
	Life      byte
	// 仅由传输省略字段置位，宿主在提交作者事务前取已准备profile的默认值。
	UseDefaultFlags bool `json:"-"`
	UseDefaultLife  bool `json:"-"`
	// 传输Position只给两元[x,y]时置位；Z按flags&4由地面派生或保持，见addZ。
	OmitZ bool `json:"-"`
}

type HeightEdit struct {
	Rect     [4]int
	DeltaRaw int32
}

// Edit 的所有分项先统一预检；同点的多个高度操作按输入顺序累积。
type Edit struct {
	Add     []PlacementSpec
	Remove  []Handle
	Height  []HeightEdit
	Update  []PlacementTransform
	Regions *RegionEdit    `json:"-"`
	Cameras *MapCameraEdit `json:"-"`
	Units   *UnitEdit      `json:"-"`
}

// TerrainPointChange保留完整磁盘点。作者写域为高度低14位、普通地表低4位、
// variation低5位、荒芜0x20及原纹理完整清位尾链，其他字节原样保留。
type TerrainPointChange struct {
	X, Y          int
	Before, After [7]byte
}

type DirtyMask uint32

const (
	DirtyGeometry DirtyMask = 1 << iota // 包括法线的跨块读取与重建。
	DirtyGroundMaterial
	DirtyCliff
	DirtyWater
	DirtyShoreline
	DirtyBounds
	DirtyGroundedObjects
	DirtyPathing
)

type DirtyChunk struct {
	X, Y int
	// Mask表示潜在派生查询域，实际支持由冷清单判断；含Shoreline不代表本批写了岸线。
	Mask DirtyMask
}
type PlacementTransform struct {
	Handle   Handle
	Position [3]float32
	Angle    float32
	Scale    [3]float32
	// SetAngle允许显式将与作者raw相同的值作为热弧度重新赋给运行姿态。
	SetAngle bool
	// 省略属性时保原值；Flags只替换原字节的低三位。
	Variation *int32 `json:"Variation,omitempty"`
	Flags     *byte  `json:"Flags,omitempty"`
	// 传输Position只给两元[x,y]时置位；Z按flags&4由地面派生或保持当前值，见updateZ。
	OmitZ bool `json:"-"`
}
type PlacementChange struct{ Before, After Placement }

// PlacementEvents 给出作者事务的实际对象顺序；正文仍由分组切片独占。
// 更新事件内部先卸旧贡献再挂新贡献，不能把所有对象先卸完再一起挂载。
type PlacementEventKind uint8

const (
	PlacementEventAdd    PlacementEventKind = 1
	PlacementEventRemove PlacementEventKind = 2
	PlacementEventUpdate PlacementEventKind = 3
)

type PlacementEvent struct {
	Kind   PlacementEventKind
	Handle Handle
}
type PlacementIntent struct {
	Before, After               Placement
	BeforePresent, AfterPresent bool
}
type PlacementPolicy func(PlacementIntent) error

// TerrainIntent及其完整before/after视图仅在政策调用期间只读借用；
// 不得修改、保留、执行I/O或重入文档，未改halo仍能通过View读取。
// 两项政策都由宿主的不可变能力清单提供，缺失时写操作失败关闭。
type TerrainIntent struct {
	Points      []TerrainPointChange
	DirtyChunks []DirtyChunk
	View        *TerrainPolicyView
	Terrain     *TerrainPlan `json:"-"`
}
type TerrainPolicy func(TerrainIntent) error

type BrushTool string

const (
	BrushRaise     BrushTool = "raise"
	BrushLower     BrushTool = "lower"
	BrushPlateau   BrushTool = "plateau"
	BrushNoise     BrushTool = "noise"
	BrushSmooth    BrushTool = "smooth"
	BrushTexture   BrushTool = "texture"
	BrushBlight    BrushTool = "blight"
	BrushCliff     BrushTool = "cliff"
	BrushRamp      BrushTool = "ramp"
	BrushDeep      BrushTool = "deep"
	BrushShallow   BrushTool = "shallow"
	BrushComposite BrushTool = "composite"
)

type BrushShape string

const (
	BrushCircle BrushShape = "circle"
	BrushSquare BrushShape = "square"
)

type BrushRules struct {
	ID                          string
	MinHeight, MaxHeight        float32
	MaxSlope                    float32
	EnforceWaterLimits          bool
	SmoothNormal, SmoothReverse [2]float32
	TextureWeights              [18]int32
	Blight                      *BlightBrushRules
	Cliff                       *CliffBrushRules
}
type TextureBrush struct {
	GroundID  [4]byte
	Variation int32
}
type BrushBegin struct {
	Composite   *CompositeBrush              `json:"Composite,omitempty"`
	Water       *WaterBrush                  `json:"Water,omitempty"`
	CliffPrefix *cliff.CliffPrefixTransition `json:"-"`
	StrokeID    string
	Tool        BrushTool
	Size        uint8      `json:"Size,omitempty"`
	Shape       BrushShape `json:"Shape,omitempty"`
	RulesID     string
	Texture     *TextureBrush `json:"Texture,omitempty"`
	Cliff       *CliffBrush   `json:"Cliff,omitempty"`
	Ramp        *RampBrush    `json:"Ramp,omitempty"`
	// Grant来自已准备Universe，指针正文不可变，不参与公网指纹。
	MaterialGrant *TerrainMaterialGrant `json:"-"`
}
type WaterBrush struct{ CliffID [4]byte }

type RampEntry string

const (
	RampNative    RampEntry = "native"
	RampComposite RampEntry = "composite"
)

type RampMaterialKind string

const (
	RampKeep      RampMaterialKind = "keep"
	RampGround    RampMaterialKind = "ground"
	RampBlight    RampMaterialKind = "blight"
	RampNothing   RampMaterialKind = "nothing"
	RampUnnothing RampMaterialKind = "unnothing"
)

type RampBrush struct {
	Entry    RampEntry
	Material *RampMaterial `json:"Material,omitempty"`
}

type RampMaterial struct {
	Kind      RampMaterialKind
	GroundID  *[4]byte `json:"GroundID,omitempty"`
	Variation *int32   `json:"Variation,omitempty"`
}
type BrushStamp struct {
	StrokeID string
	Sequence uint64
	World    [2]float64
	Shift    bool
}
type BrushEnd struct {
	StrokeID     string
	LastSequence uint64
	Cancelled    bool
}
type BrushReceipt struct {
	Change           ChangeSet
	StrokeID         string
	NextSequence     uint64
	Ended, Cancelled bool
}
type TerrainView struct {
	DocID            string
	Revision         uint64
	Width, Height    int
	CenterX, CenterY float32
	Rect             [4]int
	Points           [][7]byte
}

// PathingRules 只由宿主冷准备提供；Bind 时复制图像，不接受客户端规则上传。
// Bounds 为原规则最终扩边矩形，依次左下、右下、左上、右上。
// Water.Height 是 Water.slk 的 height 乘128后的世界偏移。
type PathingRules struct {
	DocID          string
	Revision       uint64
	ID             string
	Bounds         [4][2]float32
	Ground         []GroundPathingRule
	Water          WaterPathingRule
	Placements     []PlacementPathingRule
	TerrainDoodads []TerrainDoodadPathingRule
	// R9只读冷准入事实由pathing与cliff共用；非nil时TerrainDoodads.Image必须为空。
	SpecialRuntime *special.Definition
}
type GroundPathingRule struct {
	ID                           [4]byte
	Buildable, Walkable, Flyable int32
}
type WaterPathingRule struct {
	Present                  bool
	Height, DeepLevelPathing float32
	Special                  int32
}
type FootprintImage struct {
	Width, Height int
	RGBA          []byte
	SourceSHA256  string
}
type PlacementPathingRule struct {
	TypeID      [4]byte
	Variation   int32
	Kind        string
	Walkable    bool
	Alive, Dead *FootprintImage
}

// TerrainDoodads 是原特殊地形装饰物表的全量冷输入，不是普通 DOO 行的筛选子集。
// X/Y 为地形格起点；Image 为对应未经对象缩放的寻路贴图。
// 零尺寸图仅表示宿主已证原pathTex为none；未知或加载失败不得冒用此值。
type TerrainDoodadPathingRule struct {
	TypeID    [4]byte
	Variation uint32
	X, Y      int32
	Image     FootprintImage
}
type PathingChange struct {
	X, Y          int
	Before, After byte
}

// Cells 为闭矩形中行主序的 selector3 磁盘编码，不暴露内部计数和单位层查询。
type PathingView struct {
	DocID         string
	Revision      uint64
	Width, Height int
	Rect          [4]int
	Cells         []byte
}

// ChangeSet 的切片由调用方独占，可跨帧保留或修改，不引用文档正文。
// 重试结果只返回原命令的身份和版本元数据，不重复发送原变更。
type ChangeSet struct {
	MetadataChanges  MetadataMask
	ResourcesChanged bool
	ResourceMembers  []string          `json:",omitempty"`
	Native           *NativePointDelta `json:"-"`
	DocID            string
	CommandID        string
	BaseRevision     uint64
	Revision         uint64
	Replayed         bool
	Noop             bool
	Added            []Placement
	Removed          []Placement
	Points           []TerrainPointChange
	DirtyChunks      []DirtyChunk
	Updated          []PlacementChange
	PlacementEvents  []PlacementEvent
	Units            []UnitChange
	Pathing          []PathingChange
	Terrain          *TerrainPlan `json:"-"`
	// 显式影子烘焙及其Undo/Redo的SHD像素净变化（R100）。
	Shadow []ShadowCell `json:",omitempty"`
}

type TerrainSeed struct {
	Version     int32
	MainTileset byte
	Width       int
	Height      int
	CenterX     float32
	CenterY     float32
	GroundIDs   [][4]byte
	CliffIDs    [][4]byte
	Points      []byte
}

// SceneSeed 是打开或显式冷恢复时的一次完整自有副本，不用于编辑热路。
// Points 为行主序、每点七字节，格点世界间距固定为 128。
type SceneSeed struct {
	DocID      string
	Revision   uint64
	Terrain    TerrainSeed
	Placements []Placement
}

// State 为无切片的缓存值。读取它不获取保存操作锁或等待归档 I/O。
type State struct {
	TerrainOrder   uint64
	DocID          string
	Revision       uint64
	SavedRevision  uint64
	SourcePath     string
	BaseSHA256     string
	Dirty          bool
	CanUndo        bool
	CanRedo        bool
	Closed         bool
	Saving         bool
	PlacementCount int
	TerrainWidth   int
	TerrainHeight  int
	HistoryBytes   int64
	ActiveStrokeID string
	StrokeSequence uint64
	PathingReady   bool
	// PathingTouched为本Doc单调物化资格，保存成功也不清除；DerivedDirty才比较最近checkpoint。
	PathingTouched bool
	DerivedDirty   bool
	// 地图尺寸、中心、四边不可玩宽度与镜头四点。
	Map MapInfo
}

type SaveReceipt struct {
	DocID          string
	Revision       uint64
	Path           string
	BaseSHA256     string
	OutputSHA256   string
	WrittenMembers []string
}
