package nativehost

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 显示源动作的实际区间和flag；不把Stand强制解释为循环。
func playbackSequenceLabel(s mdx.ClassicSequenceInfo) string {
	mode := "循环"
	if s.Flags&1 != 0 {
		mode = "非循环"
	}
	return fmt.Sprintf("%d  %s  %d..%d ms  %s", s.Index, s.Name, s.Start, s.End, mode)
}
func playbackSeekValue(text string, s mdx.ClassicSequenceInfo) (int32, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 32)
	if err != nil || !s.Compiled || v < int64(s.Start) || v > int64(s.End) {
		return 0, errors.New("请输入当前动作真实区间内的整数毫秒")
	}
	return int32(v), nil
}

// 暂停范围是场景动画；倍率仅控制模型，避免将水原raw dt误读成同倍速。
func previewAnimationTitle(s app.PlaybackSnapshot) string {
	mode := "场景播放"
	if s.Paused || s.Suspended {
		mode = "场景暂停"
	}
	return fmt.Sprintf("%s | 模型速度 ×%g", mode, s.Speed)
}

// 菜单只产生既有typed控制；暂停是场景域，倍率只写模型Speed。
func playbackControlForMenu(id int, state app.PlaybackSnapshot) (app.PlaybackControl, bool) {
	if id == menuPlaybackPause {
		value := !state.Paused
		return app.PlaybackControl{Paused: &value}, true
	}
	if id >= menuPlaybackSpeedBase && id < menuPlaybackSpeedBase+len(playbackSpeeds) {
		value := playbackSpeeds[id-menuPlaybackSpeedBase]
		return app.PlaybackControl{Speed: &value}, true
	}
	return app.PlaybackControl{}, false
}
