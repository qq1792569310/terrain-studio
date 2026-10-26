// Package observe 提供独立 V3 会话的有界本地观察接口。
package observe

import (
	"time"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/render"
)

type Options struct {
	ProjectDir    string
	ConnectionDir string
	Logf          func(string, ...any)
}

// Limits 为固定上限，不允许请求临时扩大服务预算。
type Limits struct {
	RequestBytes, JSONBytes                         int
	ConcurrentRequests, Connections                 int
	PageSize, CaptureRequests, CaptureIDs           int
	CaptureBytes, CaptureMemory, PNGBytes           int
	ConcurrentPNG, Add, Remove, Update, HeightEdits int
	HeightPoints                                    int
	PathingCells                                    int
	PlaybackObjects, PlaybackPage                   int
}

var limits = Limits{RequestBytes: 1 << 20, JSONBytes: 2 << 20, ConcurrentRequests: 8, Connections: 32,
	PageSize: 256, CaptureRequests: 8, CaptureIDs: 4096, CaptureBytes: 32 << 20, CaptureMemory: 128 << 20,
	PNGBytes: 40 << 20, ConcurrentPNG: 2, Add: 128, Remove: 128, Update: 128, HeightEdits: 64, HeightPoints: 4096, PathingCells: 4096, PlaybackObjects: 256, PlaybackPage: 128}

// 连接文件是唯一包含 Bearer 的公开产物，不用于日志或 HTTP 返回。
type connection struct {
	Protocol               string    `json:"protocol"`
	Version                string    `json:"version"`
	PID                    int       `json:"pid"`
	ProcessCreatedFileTime string    `json:"processCreatedFileTime"`
	ProcessCreatedUTC      time.Time `json:"processCreatedUTC"`
	SessionID              string    `json:"sessionId"`
	URL                    string    `json:"url"`
	Token                  string    `json:"token"`
}

type versionResponse struct {
	Protocol               string    `json:"protocol"`
	Version                string    `json:"version"`
	PID                    int       `json:"pid"`
	ProcessCreatedFileTime string    `json:"processCreatedFileTime"`
	ProcessCreatedUTC      time.Time `json:"processCreatedUTC"`
	SessionID              string    `json:"sessionId"`
	Limits                 Limits    `json:"limits"`
	Capabilities           []string  `json:"capabilities"`
}

type stateResponse struct {
	State                      app.Snapshot `json:"state"`
	UnsupportedTotal           int          `json:"unsupportedTotal"`
	RenderUnsupportedTotal     int          `json:"renderUnsupportedTotal"`
	UnsupportedTruncated       bool         `json:"unsupportedTruncated"`
	RenderUnsupportedTruncated bool         `json:"renderUnsupportedTruncated"`
}

type captureResponse struct {
	Request render.CaptureRequest `json:"request"`
	ID      string                `json:"id"`
	State   render.CaptureState   `json:"state"`
	Receipt *render.Receipt       `json:"receipt,omitempty"`
	Width   uint32                `json:"width"`
	Height  uint32                `json:"height"`
	Error   *render.FrameError    `json:"error,omitempty"`
	PNG     *PNGReceipt           `json:"png,omitempty"`
}

type PNGReceipt struct {
	CaptureID          string `json:"captureId"`
	DocID              string `json:"docId"`
	Revision           uint64 `json:"revision"`
	Camera             uint64 `json:"cameraRevision"`
	Environment        uint64 `json:"environmentRevision"`
	SimulationRevision uint64 `json:"simulationRevision"`
	SampleSerial       uint64 `json:"sampleSerial"`
	WaterSampleHash    string `json:"waterSampleHash"`
	CliffSampleHash    string `json:"cliffSampleHash"`
	BlightSampleHash   string `json:"blightSampleHash"`
	PRE2SampleHash     string `json:"pre2SampleHash"`
	RibbonSampleHash   string `json:"ribbonSampleHash"`
	TerrainDerivedHash string `json:"terrainDerivedHash"`
	Path               string `json:"path,omitempty"`
	SHA256             string `json:"sha256"`
	Bytes              int    `json:"bytes"`
	Width              uint32 `json:"width"`
	Height             uint32 `json:"height"`
}
