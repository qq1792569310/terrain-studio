package mdx

import (
	"math"
	"testing"
)

// 数字want来自R73原77BA30/77BE00指令，不由产品采样结果回填；内部叶不新增外部raw API。
func TestR73DNCClock(t *testing.T) {
	for _, tc := range []struct {
		name         string
		flags        uint32
		state        uint32
		speed        float32
		value, frame int32
		wantState    uint32
	}{
		{"循环正端", 0, 0x3f800000, 1, 10, 100, 0x3f800000},
		{"循环负整周期", 0, 0x3f800000, 1, -10, 110, 0x3f800000},
		{"循环负余数", 0, 0x3f800000, 1, -3, 107, 0x3f800000},
		{"非循环正端", 1, 0x3f800000, 1, 15, 110, 0xbf800000},
		{"非循环负端", 1, 0xbf800000, 1, -5, 100, 0x3f800000},
		{"零speed用正向判据", 1, 0x3f800000, 0, 15, 110, 0xbf800000},
		{"负speed判负端", 1, 0x3f800000, -1, -1, 100, 0xbf800000},
		{"正零状态不写", 0, 0, 1, 4, 103, 0},
		{"负零状态不写", 0, 0x80000000, 1, 4, 103, 0x80000000},
	} {
		slot := dncClockSlot{frame: 103, state: tc.state}
		if !dncSetClock(&slot, ClassicSequenceInfo{Start: 100, End: 110, Flags: tc.flags}, tc.speed, tc.value, nil, nil) || slot.frame != tc.frame || slot.state != tc.wantState {
			t.Fatalf("%s：got frame=%d state=%08x", tc.name, slot.frame, slot.state)
		}
	}
	for _, tc := range []struct {
		bits uint32
		want int32
	}{
		{0x3ff33333, 1}, {0xbff33333, -1}, {0x4effffff, 2147483520}, {0x4f000000, math.MinInt32}, {0x7f800000, math.MinInt32}, {0x7fc00000, math.MinInt32}, {0x80000000, 0},
	} {
		if got := dncTruncateMS(math.Float32frombits(tc.bits)); got != tc.want {
			t.Fatalf("CVTTSS2SI %08x got%d want%d", tc.bits, got, tc.want)
		}
	}
	config := DNCCompileConfig{ScaledAnimTime: 2, DayHours: 24}
	if dncPhaseMS(0, config) != 0 || dncPhaseMS(12, config) != 1000 {
		t.Fatal("原相位软件运算或相等捷径未接毫秒转换")
	}
	if got := dncClockWrap(-10, 0); got != 0 {
		t.Fatal("零span未返回0", got)
	}
	slot := dncClockSlot{state: 0x3f800000}
	first, second := 0, 0
	ok := dncSetClock(&slot, ClassicSequenceInfo{Start: 100, End: 110, Flags: 1}, 1, 15, func() bool { first++; return false }, func() bool { second++; return true })
	if ok || slot.frame != 110 || first != 1 || second != 0 {
		t.Fatal("原先写frame后通知的false语义被当成回滚", ok, slot, first, second)
	}
	if !dncSetClock(&slot, ClassicSequenceInfo{Start: 100, End: 110, Flags: 1}, 1, 15, func() bool { first++; return true }, nil) || first != 1 {
		t.Fatal("OR完成位被改成XOR或重复通知", slot, first)
	}
	if !dncSetClock(&slot, ClassicSequenceInfo{Start: 100, End: 110, Flags: 1}, 1, 5, nil, nil) || slot.state != 0x3f800000 || slot.frame != 105 {
		t.Fatal("区间内未清sign状态", slot)
	}
}
