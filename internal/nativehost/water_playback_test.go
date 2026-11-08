package nativehost

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/app"
)

func TestR5NativeWaterMenuScopeAndModelOnlySpeed(t *testing.T) {
	state := app.PlaybackSnapshot{Paused: false, Speed: 1}
	pause, ok := playbackControlForMenu(menuPlaybackPause, state)
	if !ok || pause.Paused == nil || !*pause.Paused || pause.Speed != nil || pause.GlobalElapsedMS != nil || len(pause.Objects) != 0 {
		t.Fatal("暂停没有唯一场景控制正文", pause)
	}
	state.Paused = true
	resume, ok := playbackControlForMenu(menuPlaybackPause, state)
	if !ok || resume.Paused == nil || *resume.Paused || resume.Speed != nil {
		t.Fatal("继续场景作用域错误", resume)
	}
	for n, speed := range playbackSpeeds {
		command, ok := playbackControlForMenu(menuPlaybackSpeedBase+n, state)
		if !ok || command.Speed == nil || *command.Speed != speed || command.Paused != nil || command.GlobalElapsedMS != nil || len(command.Objects) != 0 {
			t.Fatal("模型倍率夹带暂停/seek或其它域", n, command)
		}
	}
	for _, id := range []int{-1, menuPlaybackSequence, menuPlaybackSeek, menuPlaybackSpeedBase - 1, menuPlaybackSpeedBase + len(playbackSpeeds)} {
		if _, ok := playbackControlForMenu(id, state); ok {
			t.Fatal("其它命令伪装成场景控制", id)
		}
	}
	labels := map[int]string{}
	for _, item := range playbackMenuItems() {
		labels[item.id] = item.text
	}
	if !strings.Contains(labels[menuPlaybackPause], "场景动画") || !strings.Contains(labels[menuPlaybackSequence], "模型动作") || !strings.Contains(labels[menuPlaybackSeek], "并暂停场景") {
		t.Fatal("真实菜单未表达暂停和动作范围", labels)
	}
	for n := range playbackSpeeds {
		if !strings.Contains(labels[menuPlaybackSpeedBase+n], "模型速度") {
			t.Fatal("倍率误称水同速", labels)
		}
	}
}

func TestR5NativeWaterTitleKeepsPausedAndAwaitingPresentationDistinct(t *testing.T) {
	state := app.Snapshot{Playback: app.PlaybackSnapshot{DocID: "doc", Paused: true, Speed: 2}, Water: app.WaterSnapshot{Present: true, ReadySampleSerial: 9}}
	title := windowTitle(state, &app.Job{Status: "state_accepted"}, "", "")
	if !strings.Contains(title, "场景暂停") || !strings.Contains(title, "模型速度 ×2") || !strings.Contains(title, "等待画面更新") {
		t.Fatal("相位存在被误作新画面完成", title)
	}
	state.Playback.Paused = false
	state.Playback.Suspended = true
	if title = windowTitle(state, nil, "", ""); !strings.Contains(title, "场景暂停") {
		t.Fatal("最小化还显示场景播放", title)
	}
	state.Playback.Suspended = false
	if title = windowTitle(state, nil, "", ""); !strings.Contains(title, "场景播放") || !strings.Contains(title, "模型速度 ×2") {
		t.Fatal("恢复后标题范围错误", title)
	}
	// 没有水仍是同一套场景控件，不伪造额外水开关或时间代。
	state.Water = app.WaterSnapshot{}
	if title = windowTitle(state, nil, "", ""); !strings.Contains(title, "场景播放") {
		t.Fatal(title)
	}
}
