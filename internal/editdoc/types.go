// Package editdoc 管理常驻作者数据、局部编辑事务、历史和原包保护保存。
package editdoc

import "errors"

var (
	ErrMemberNotFound   = errors.New("editdoc: 原包没有该成员")
	ErrClosed           = errors.New("editdoc: 文档已关闭")
	ErrBusy             = errors.New("editdoc: 文档正在执行其他写操作")
	ErrRevisionConflict = errors.New("editdoc: 文档版本冲突")
	ErrCommandConflict  = errors.New("editdoc: 命令标识与原请求冲突")
	ErrInvalidEdit      = errors.New("editdoc: 编辑参数无效")
	ErrHistoryBudget    = errors.New("editdoc: 历史容量不足")
	ErrUnsupported      = errors.New("editdoc: 首期尚未支持该操作或格式")
)

// OpenOptions 中的零预算采用默认值，负数无效。工作目录由宿主提供，
// 必须是本项目 tmp 内的私有绝对路径；保护路径包括当前游戏归档。
type OpenOptions struct {
	DocumentID     string
	WorkDir        string
	ProtectedPaths []string
	HistoryBytes   int64
	ReadCacheBytes int64
	Logf           func(string, ...any)
}

// Handle 只在所属文档内有效，不等于 DOO 创建编号或磁盘记录序号。
type Handle struct {
	Slot       uint32
	Generation uint32
}

type Meta struct {
	CommandID        string
	ExpectedRevision uint64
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
}

type HeightEdit struct {
	Rect     [4]int
	DeltaRaw int32
}

// Edit 的所有分项先统一预检；同点的多个高度操作按输入顺序累积。
type Edit struct {
	Add    []PlacementSpec
	Remove []Handle
	Height []HeightEdit
}

type HeightChange struct {
	X      int
	Y      int
	Before uint16
	After  uint16
}

// ChangeSet 的切片由调用方独占，可跨帧保留或修改，不引用文档正文。
// 重试结果只返回原命令的身份和版本元数据，不重复发送原变更。
type ChangeSet struct {
	DocID        string
	CommandID    string
	BaseRevision uint64
	Revision     uint64
	Replayed     bool
	Noop         bool
	Added        []Placement
	Removed      []Placement
	Heights      []HeightChange
	DirtyChunks  [][2]int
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
}

type SaveReceipt struct {
	DocID          string
	Revision       uint64
	Path           string
	BaseSHA256     string
	OutputSHA256   string
	WrittenMembers []string
}
