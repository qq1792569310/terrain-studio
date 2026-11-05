package render

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

// SHD净变化只翻SavedSHD位：与固定bshd计数、边界位共存时强度按原式重算，前态不符拒绝。
func TestShadowPatchPlanSavedKeepsFixedAndBoundary(t *testing.T) {
	runtime := make([]byte, 16*16)
	runtime[0] = fixedShadowValue(0, true)                            // 一层固定影子
	runtime[1] = 0x61                                                 // 冷建SavedSHD
	runtime[2] = 16                                                   // 仅边界位
	runtime[3] = fixedShadowValue(fixedShadowValue(0x61, true), true) // SavedSHD+两层固定
	s := &shadeData{source: ShadeSource{ShadowEnabled: true}, width: 16, height: 16, runtime: runtime, combined: append([]byte(nil), runtime...)}
	p := &shadowPatch{runtime: map[int]byte{}, combined: map[int]byte{}}
	cells := []editdoc.ShadowCell{{Index: 0, Before: 0, After: 0xff}, {Index: 1, Before: 0xff, After: 0}, {Index: 2, Before: 0, After: 0xff}, {Index: 3, Before: 0xff, After: 0}}
	if err := p.planSaved(s, cells, 1); err != nil {
		t.Fatal(err)
	}
	want := map[int]byte{0: fixedShadowValue(1, true), 1: 0, 2: 16 | 0x61, 3: fixedShadowValue(fixedShadowValue(0, true), true)}
	for at, v := range want {
		if p.runtime[at] != v {
			t.Fatalf("像素%d：%#x，预期%#x", at, p.runtime[at], v)
		}
	}
	if len(p.chunks) != 1 || p.chunks[0] != 0 {
		t.Fatal("未标记受影响chunk", p.chunks)
	}
	stale := &shadowPatch{runtime: map[int]byte{}, combined: map[int]byte{}}
	if err := stale.planSaved(s, []editdoc.ShadowCell{{Index: 1, Before: 0, After: 0xff}}, 1); !errors.Is(err, ErrConflict) {
		t.Fatal("前态不符未拒绝", err)
	}
}
