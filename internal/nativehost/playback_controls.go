package nativehost

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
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
