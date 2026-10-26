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
