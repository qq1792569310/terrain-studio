// Package app 连接权威作者状态与独立GPU渲染，不引入V2服务链。
package app

import (
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

const Version = "0.17.66"

type Options struct {
	ProjectDir string
	WorkDir    string
	MapPath    string
	GameDir    string
	Logf       func(string, ...any)
	Random     *kkwerand.Process
	Runtime    *ProcessRuntime
}

// Camera的公开坐标为War3 XYZ/Z-up；内部唯一转换至Kaiju XZY/Y-up。
type Camera struct {
	Revision       uint64
	Eye, Target    [3]float64
	FOV, Near, Far float64
}

type Command struct {
	ID               string
	DocID            string
	ExpectedRevision uint64
	Action           string // 作者、连续笔刷、历史与保存均进入同一队列。
	Edit             editdoc.Edit
	Special          *editdoc.SpecialEdit        `json:"Special,omitempty"`
	Region           *editdoc.RegionEdit         `json:"Region,omitempty"`
	MapCamera        *editdoc.MapCameraEdit      `json:"MapCamera,omitempty"`
	Unit             *editdoc.UnitEdit           `json:"Unit,omitempty"`
	TerrainPalette   *editdoc.TerrainPaletteEdit `json:"TerrainPalette,omitempty"`
	MapResize        *editdoc.MapResize          `json:"MapResize,omitempty"`
	MapBounds        *editdoc.MapEdges           `json:"MapBounds,omitempty"`
	BrushBegin       *editdoc.BrushBegin
	BrushStamp       *editdoc.BrushStamp
	BrushEnd         *editdoc.BrushEnd
	BrushStroke      *editdoc.BrushStroke `json:",omitempty"`
	Playback         *PlaybackControl
	TerrainView      *TerrainViewControl
	Weather          *WeatherControl                 `json:",omitempty"`
	ProfilePrepare   *ProfilePrepareControl          `json:",omitempty"`
	ModelImport      *sceneimport.ModelImportRequest `json:",omitempty"`
	Path             string
	GameDir          string
	EditorProfileID  string                     `json:"EditorProfileID,omitempty"`
	TerrainGlobal    *editdoc.TerrainGlobalEdit `json:"TerrainGlobal,omitempty"`
	gui              bool
	cameraRevision   uint64
	pointerInput     uint64
}

type ProfilePrepareControl struct {
	TypeID    [4]byte
	Variation int32
	// 单位类型按玩家决定队色模型；省略时准备中立色12。DOO类型不接受。
	Owner *int32 `json:"Owner,omitempty"`
}

type Job struct {
	ID, CommandID, Action, Status, Error                        string
	DocID                                                       string
	Revision                                                    uint64
	Replayed, Noop                                              bool
	DeltaTruncated                                              bool
	QueuedUTC, StartedUTC, AuthorCommittedUTC, ApplyAcceptedUTC time.Time
	CompletedUTC, PresentedUTC                                  time.Time
	StateAcceptedUTC                                            time.Time
	Delta                                                       *editdoc.ChangeSet
	Save                                                        *editdoc.SaveReceipt
	Receipt                                                     *render.Receipt
	Brush                                                       *editdoc.BrushReceipt
	TerrainGlobal                                               *editdoc.TerrainGlobalReceipt `json:",omitempty"`
	ShadowBake                                                  *editdoc.ShadowBakeReceipt    `json:",omitempty"`
	Playback                                                    *PlaybackReceipt
	Weather                                                     *WeatherReceipt
	TerrainRuntime                                              *TerrainRuntimeSnapshot
	Resize                                                      *editdoc.ResizeReceipt         `json:",omitempty"`
	ModelImport                                                 *sceneimport.ModelImportResult `json:",omitempty"`
	order, generation                                           uint64
}

type BrushSettings struct {
	Size             uint8
	Shape            editdoc.BrushShape
	GroundID         [4]byte
	TextureVariation int32
}

// PointerSample绑定输入时看到的文档、作者与相机，不把旧指针事件转投新图。
type PointerSample struct {
	InputID                                   uint64 // 仅宿主手势身份，不接受外部协议授权。
	DocID                                     string
	Revision, CameraRevision                  uint64
	X, Y                                      float64
	Pressed, Held, Released, Shift, Cancelled bool
	world                                     [3]float64
	authorWorld                               [2]float64
	hit                                       bool
	tool                                      string
}

type HostLifecycle string

const (
	HostActive    HostLifecycle = "active"
	HostSuspended HostLifecycle = "suspended"
	HostResizing  HostLifecycle = "resizing"
)

type Snapshot struct {
	Version          string
	Loading          bool
	LoadGeneration   uint64
	Stage, LastError string
	Document         editdoc.State
	Render           render.Status
	Camera           Camera
	Playback         PlaybackSnapshot
	Water            WaterSnapshot
	Effects          EffectSnapshot
	Weather          WeatherSnapshot
	EditorProfile    *sceneimport.EditorProfileInfo
	TerrainView      TerrainViewSnapshot
	Blight           *BlightResourceSnapshot
	Special          *SpecialResourceSnapshot
	CliffCatalog     *CliffCatalogSnapshot
	BrushRulesID     string
	Tool             string
	SelectedProfile  int
	SelectedObject   *editdoc.Handle
	Brush            BrushSettings
	HostLifecycle    HostLifecycle
	LastJobID        string
	Profiles         int
	Grounds          []sceneimport.GroundChoice
	Capabilities     sceneimport.CapabilityStats
	Unsupported      []sceneimport.Unsupported
	Closed           bool
}

// Observation是有界本地接口唯一需要的桥；其实现不负责HTTP/令牌或PNG。
// 作者操作异步返回Job；大像素只由显式截图接口取得并主动释放。
type Observation interface {
	State() Snapshot
	Submit(Command) (Job, error)
	Job(string) (Job, bool)
	Profiles() []sceneimport.Profile
	Placements([4]float32) []editdoc.Placement
	ReadTerrain(docID string, expectedRevision uint64, rect [4]int) (editdoc.TerrainView, error)
	ReadPathing(docID string, expectedRevision uint64, rect [4]int) (editdoc.PathingView, error)
	ReadPlayback(docID string, expectedRevision, expectedSimulationRevision uint64, offset, limit int) (PlaybackPage, error)
	ReadModelSequences(docID string, asset render.AssetKey, source render.LogicalSourceKey, offset, limit int) (ModelSequencePage, error)
	SetCamera(Camera) error
	RequestCapture(render.CaptureRequest) error
	CaptureResult(string) (render.CaptureResult, bool)
	ReleaseCapture(string)
}
