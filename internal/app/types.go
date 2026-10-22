// Package app 连接权威作者状态与独立GPU渲染，不引入V2服务链。
package app

import (
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

const Version = "0.1.0"

type Options struct {
	ProjectDir string
	WorkDir    string
	MapPath    string
	GameDir    string
	Logf       func(string, ...any)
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
	Action           string // open/edit/undo/redo/save/recover；GUI与观察共用。
	Edit             editdoc.Edit
	Path             string
	GameDir          string
}

type Job struct {
	ID, CommandID, Action, Status, Error                        string
	DocID                                                       string
	Revision                                                    uint64
	Replayed, Noop                                              bool
	DeltaTruncated                                              bool
	QueuedUTC, StartedUTC, AuthorCommittedUTC, ApplyAcceptedUTC time.Time
	CompletedUTC, PresentedUTC                                  time.Time
	Delta                                                       *editdoc.ChangeSet
	Save                                                        *editdoc.SaveReceipt
	Receipt                                                     *render.Receipt
}

type Snapshot struct {
	Version          string
	Loading          bool
	LoadGeneration   uint64
	Stage, LastError string
	Document         editdoc.State
	Render           render.Status
	Camera           Camera
	Tool             string
	SelectedProfile  int
	LastJobID        string
	Profiles         int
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
	SetCamera(Camera) error
	RequestCapture(render.CaptureRequest) error
	CaptureResult(string) (render.CaptureResult, bool)
	ReleaseCapture(string)
}
