package nativehost

import (
	"strings"
	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
)

func TestR3NativeUIPlaybackLabelsAndSeekUseActualSequence(t *testing.T) {
	s := mdx.ClassicSequenceInfo{Index: 3, Name: "Birth", Start: 6667, End: 66667, Flags: 1, Compiled: true}
	label := playbackSequenceLabel(s)
	if !strings.Contains(label, "6667..66667") || !strings.Contains(label, "非循环") {
		t.Fatal(label)
	}
	for _, text := range []string{"6667", " 66667 ", "12345"} {
		if _, err := playbackSeekValue(text, s); err != nil {
			t.Fatal(text, err)
		}
	}
	for _, text := range []string{"6666", "66668", "1.5", "NaN", "2147483648"} {
		if _, err := playbackSeekValue(text, s); err == nil {
			t.Fatal("非法seek被GUI放行", text)
		}
	}
	s.Compiled = false
	if _, err := playbackSeekValue("6667", s); err == nil {
		t.Fatal("未编译动作被定位")
	}
}
func TestR3NativeUIPlaybackMenuAndTitleReflectPreviewState(t *testing.T) {
	items := playbackMenuItems()
	if len(items) != 9 {
		t.Fatal("动作、定位、暂停和6个真实倍率缺项", items)
	}
	seen := map[int]bool{}
	for _, item := range items {
		if seen[item.id] || item.text == "" {
			t.Fatal("菜单冲突")
		}
		seen[item.id] = true
	}
	s := app.Snapshot{Playback: app.PlaybackSnapshot{DocID: "doc", Paused: true, Speed: .5}}
	title := windowTitle(s, nil, "", "")
	if !strings.Contains(title, "场景暂停") || !strings.Contains(title, "模型速度 ×0.5") {
		t.Fatal("标题未显示真实播放状态", title)
	}
	s.Playback.Paused = false
	s.Playback.Speed = 2
	title = windowTitle(s, &app.Job{Status: "state_accepted"}, "", "")
	if !strings.Contains(title, "场景播放") || !strings.Contains(title, "模型速度 ×2") || !strings.Contains(title, "等待画面更新") {
		t.Fatal("接纳状态被冒充已呈现", title)
	}
}
