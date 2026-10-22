package mdx

// TrackWindow 是原编译后某个local SEQS区间在源keys数组中的连续切片。
type TrackWindow struct {
	First int `json:"first"`
	Count int `json:"count"`
}

// BuildTrackWindows 对齐78A090的一次源扫描，不为窗口补边界或重复已消费的keys。
// Global轨道不建立local窗口；无SEQS时local完整keys作为唯一窗口。
func BuildTrackWindows(track *Track, sequences []Sequence) []TrackWindow {
	if track == nil || track.GlobalSequence != -1 {
		return nil
	}
	if len(sequences) == 0 {
		return []TrackWindow{{First: 0, Count: len(track.Keys)}}
	}
	windows := make([]TrackWindow, 0, len(sequences))
	index := 0
	for _, sequence := range sequences {
		// 原帧比较使用signed条件跳转，负源帧会先于合法sequence开始被跳过。
		for index < len(track.Keys) {
			frame := track.Keys[index].Frame
			if frame > int32(sequence.End) || frame >= int32(sequence.Start) {
				break
			}
			index++
		}
		window := TrackWindow{First: index}
		for index < len(track.Keys) && track.Keys[index].Frame <= int32(sequence.End) {
			window.Count++
			index++
		}
		windows = append(windows, window)
	}
	return windows
}
