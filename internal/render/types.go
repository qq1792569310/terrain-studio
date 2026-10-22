// Package render 实现首期普通地表和固定姿态模型的常驻 GPU 渲染。
package render

import (
	"errors"
	"time"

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
	TileID  uint32
	Texture AssetKey
	Columns uint32
}

// Key 必须同时标识像素、mip 和采样方式，不能只标识路径。
type TextureAsset struct {
	Key              AssetKey
	Levels           []rendering.TextureMipRGBA
	RepeatU, RepeatV bool
}

type BlendMode uint8

const (
	BlendOpaque BlendMode = iota
	BlendCutout
	BlendAlpha
	BlendAdditive
)

type ModelPart struct {
	FirstIndex, IndexCount uint32
	VertexOffset           int32
	Texture                AssetKey
	Blend                  BlendMode
	Alpha, AlphaCutoff     float32
	TwoSided, Unlit        bool
}

type UnsupportedFeature struct {
	Asset           AssetKey
	Feature, Detail string
}

// 模型顶点已经由资源层烘焙固定 Stand 姿态并选择各 part 的 UV 集。
// 坐标统一为 Kaiju (War3 X, War3 Z, War3 Y)，Y向上；反射换轴后的索引由资源层翻绕序。
type ModelAsset struct {
	Key         AssetKey
	Vertices    []rendering.Vertex
	Indices     []uint32
	Parts       []ModelPart
	Unsupported []UnsupportedFeature
}

type Object struct {
	ID    ObjectID
	Asset AssetKey
	// World 为上述 Y向上坐标中的 P*WorldWar3*P，不能再在渲染器二次换轴。
	World [16]float32
	Tint  [4]float32
}

// Open 成功后接管这些独占切片；调用方不得再修改其正文。
type InitialScene struct {
	DocID       string
	Revision    uint64
	Terrain     TerrainSource
	Ground      []GroundTexture
	Textures    []TextureAsset
	Models      []ModelAsset
	Objects     []Object
	Unsupported []UnsupportedFeature
}

type HeightPoint struct {
	Index         uint32
	Before, After [7]byte
}

// 高度只允许改变 ground word 低十四位，其余原始位必须保持。
type ChangeSet struct {
	DocID                  string
	BaseRevision, Revision uint64
	Height                 []HeightPoint
	Upsert                 []Object
	Remove                 []ObjectID
}

// 矩阵列主序，GLSL 使用 projection*view*world；尺寸是 drawable 像素。
// 相机与射线同为 Y向上；Projection已由宿主做Vulkan Y翻转和Z[0,1]，渲染器不二次修正。
// View还须与宿主约定一致：标准RH look-at后翻right基补偿XZY反射，故基础正面为CW。
// 任意未经此补偿的RH View不属于本接口约定；World负det另由渲染器反转正面。
type ViewState struct {
	Revision         uint64
	Width, Height    uint32
	View, Projection [16]float32
	Clear            [4]float32
}

type FrameIdentity struct {
	DocID                                                   string
	Scene, Token, Revision, View, ViewEpoch, CameraRevision uint64
}

// Receipt 只在同包真实 fence 完成且宿主报告成功呈现后发布。
type Receipt struct {
	Identity                   FrameIdentity
	Submission, DeviceEpoch    uint64
	FlightSlot, FlightCount    uint32
	Width, Height              uint32
	CompletedUTC, PresentedUTC time.Time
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
type ResourceStats struct {
	TerrainChunks, Objects, ModelAssets, TextureAssets         uint64
	GeometryCreated, GeometryRetired, ChangedChunks            uint64
	VisibleChunks, CulledChunks, VisibleObjects, CulledObjects uint64
}

type Status struct {
	DocID                             string
	Scene, AppliedRevision, LastToken uint64
	View                              ViewState
	LastPresented                     *Receipt
	LastError                         *FrameError
	Unsupported                       []UnsupportedFeature
	Stats                             ResourceStats
	Closed                            bool
}

type CaptureRequest struct {
	DocID                    string
	ID                       string
	Revision, CameraRevision uint64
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
