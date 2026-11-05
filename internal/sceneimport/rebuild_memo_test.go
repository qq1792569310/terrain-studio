package sceneimport

import (
	"testing"

	"terrainstudiokaijuv3/internal/war3/blp"
)

// 记录与原验证同结果；命中按内容SHA而不是正文地址，失败不入表，克隆互不写穿。
func TestRebuildMemoJPEGMatchesValidation(t *testing.T) {
	raw := fixtureJPEGRepeatedOnePixelMips(t)
	memo := (*rebuildMemo)(nil).clone()
	for round := 0; round < 2; round++ {
		data := append([]byte(nil), raw...)
		var sum [32]byte
		summed := false
		for level := 0; level < 3; level++ {
			w0, h0, e0 := blp.ValidateNativeJPEGMip(raw, level)
			w, h, e := memo.validateJPEGMip(data, level, &sum, &summed)
			if e0 != nil || e != nil || w != w0 || h != h0 {
				t.Fatal("记录验证与原验证不同", round, level, w, h, e, e0)
			}
		}
		if len(memo.jpeg) != 3 {
			t.Fatal("同内容第二次未命中或重复入表", len(memo.jpeg))
		}
	}
	bad := append([]byte(nil), raw...)
	bad[len(bad)-3] ^= 0xff
	bad = bad[:len(bad)-2]
	var sum [32]byte
	summed := false
	_, _, e0 := blp.ValidateNativeJPEGMip(bad, 4)
	if _, _, e := memo.validateJPEGMip(bad, 4, &sum, &summed); (e == nil) != (e0 == nil) || len(memo.jpeg) != 3+boolInt(e == nil) {
		t.Fatal("坏正文结果或入表与原验证不同", e, e0, len(memo.jpeg))
	}
	next := memo.clone()
	next.jpeg[rebuildJPEGKey{level: 99}] = [2]int{1, 1}
	if _, ok := memo.jpeg[rebuildJPEGKey{level: 99}]; ok {
		t.Fatal("克隆写穿上一Prepared")
	}
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
