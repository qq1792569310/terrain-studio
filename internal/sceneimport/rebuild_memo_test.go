package sceneimport

import (
	"reflect"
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

// 同正文地表第二次准备只replay预算不解码：Key、原像素身份、描述符、预算消耗与清单均与完整解码相同。
func TestRebuildMemoGroundReplayMatchesDecode(t *testing.T) {
	raw := fixtureR86pModelJPEG(t)
	memo := (*rebuildMemo)(nil).clone()
	run := func() (cliffLoadedTexture, uint64, *cliffBuilder) {
		b, _, _ := r6CliffBuilder(t, resourceMap{"ground.blp": raw})
		b.importer.modelBank().memo = memo
		before := b.budget.remaining
		loaded, err := b.texture("ground", 0, true)
		if err != nil {
			t.Fatal(err)
		}
		return loaded, before - b.budget.remaining, b
	}
	cold, coldUsed, coldB := run()
	if g := memo.lookupGround("ground.blp", raw, coldB.prepared.Scene.GroundProfile); g == nil || g.hit == nil || g.hit.key != cold.texture {
		t.Fatal("完整解码登记后未写入记录")
	}
	warm, warmUsed, warmB := run()
	a, b := coldB.importer.textures[cold.texture], warmB.importer.textures[warm.texture]
	baseA, okA := a.GroundJPEGBase()
	baseB, okB := b.GroundJPEGBase()
	if warm != cold || warmUsed != coldUsed || !okA || !okB || baseA != baseB || !reflect.DeepEqual(a, b) {
		t.Fatal("replay登记与完整解码不同", warmUsed, coldUsed, okA, okB)
	}
	if !reflect.DeepEqual(coldB.manifest.Objects, warmB.manifest.Objects) || !reflect.DeepEqual(coldB.manifest.TextureRequests, warmB.manifest.TextureRequests) {
		t.Fatal("replay清单与完整解码不同")
	}
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
