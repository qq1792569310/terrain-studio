package app

import (
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 播放控制只修改预览运行态，不进入作者历史或保存成员。
type PlaybackControl struct {
	ExpectedSimulationRevision uint64
	Paused                     *bool
	Speed                      *float64
	GlobalElapsedMS            *uint32
	Objects                    []ObjectPlaybackControl
}

type ObjectPlaybackControl struct {
	Handle   editdoc.Handle
	Asset    render.AssetKey
	Sequence *int32
	FrameMS  *int32
}

// LastSampleSerial含失败尝试；ReadySampleSerial只在完整准备成功后更新。
type PlaybackSnapshot struct {
	DocID                               string
	SimulationRevision                  uint64
	LastSampleSerial, ReadySampleSerial uint64
	TimelineMS                          int64
	GlobalElapsedMS                     uint32
	Paused, Suspended, Pending          bool
	Speed                               float64
}

type PlaybackReceipt struct {
	SimulationRevision uint64
	TimelineMS         int64
	GlobalElapsedMS    uint32
	Replayed, Noop     bool
}

// 无Ribbon沿desired锚点；含Ribbon返回最近已接纳controller小值，均非已呈现sample证明。
type PlaybackObject struct {
	Handle     editdoc.Handle
	Asset      render.AssetKey
	SourceKey  render.LogicalSourceKey
	Sequence   int32
	FrameMS    int32
	NonLooping bool
	Scalar     *ScalarObservation
	UnitItem   *UnitItemPlaybackInfo `json:"UnitItem,omitempty"`
}

// 原ordinal到真实只读实例；World是已接纳作者版本的Y-up矩阵，不是新帧票据。
type UnitItemPlaybackInfo struct {
	Ordinal        uint32
	TypeID, Kind   string
	Owner          int32
	EffectiveColor uint8
	OriginalZ      float32
	World          [16]float32
}

// 只读已接纳结果；Frame是外层attempt，LogicalPoseSerial不会因重送而改变。
type ScalarObservation struct {
	Frame                       mdx.RibbonFrameStamp
	LogicalPoseSerial           uint64
	Result                      mdx.ClassicScalarResultInfo
	HasGeoset, HasLayer         bool
	GeosetRawBits, LayerRawBits uint32
	GeosetAlpha, LayerAlpha     uint8
}

type ShoreScalarObservation struct {
	ModelInstanceID, Generation uint64
	Asset                       render.AssetKey
	SourceKey                   render.LogicalSourceKey
	Scalar                      ScalarObservation
}

type PlaybackPage struct {
	State    PlaybackSnapshot
	Revision uint64
	Offset   int
	Total    int
	Objects  []PlaybackObject
}

type ModelSequencePage struct {
	DocID           string
	Asset           render.AssetKey
	SourceKey       render.LogicalSourceKey
	DefaultSequence int32
	Offset, Total   int
	Sequences       []mdx.ClassicSequenceInfo
}
