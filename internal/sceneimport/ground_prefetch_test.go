package sceneimport

import (
	"context"
	"crypto/sha256"
	"errors"
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/blp"
)

type groundPrefetchFiles map[string][]byte

func (f groundPrefetchFiles) ReadSource(name string) ([]byte, string, error) {
	if b, ok := f[name]; ok {
		return b, "war3.mpq", nil
	}
	return nil, "", errors.New("缺成员")
}

// 预解码与完整解码同Key、同原像素身份；经预解码replay的登记、预算与清单和完整解码相同。
// 正文不符、尾级坏、读不到或已取消都不命中，主线程照常完整解码。
func TestGroundPrefetchMatchesDecode(t *testing.T) {
	raw := fixtureR86pModelJPEG(t)
	run := func(memo *rebuildMemo) (cliffLoadedTexture, uint64, *cliffBuilder) {
		b, _, _ := r6CliffBuilder(t, resourceMap{"ground.blp": raw})
		b.importer.modelBank().memo = memo
		before := b.budget.remaining
		loaded, err := b.texture("ground", 0, true)
		if err != nil {
			t.Fatal(err)
		}
		return loaded, before - b.budget.remaining, b
	}
	coldMemo := (*rebuildMemo)(nil).clone()
	cold, coldUsed, coldB := run(coldMemo)
	profile := coldB.prepared.Scene.GroundProfile
	key := rebuildGroundKey{sha256.Sum256(raw), profile}
	want, ok := coldMemo.ground[key]
	if !ok {
		t.Fatal("完整解码未写入记录")
	}

	probe := (*rebuildMemo)(nil).clone()
	probe.prefetch = startGroundPrefetch(context.Background(), groundPrefetchFiles{"ground.blp": raw}, []string{"ground.blp"}, profile)
	if g := probe.lookupGround("ground.blp", raw, profile); g == nil || g.hit == nil || *g.hit != want || probe.ground[key] != want {
		t.Fatal("预解码结果与完整解码不同或未并入记录")
	}
	probe.stopPrefetch()

	memo := (*rebuildMemo)(nil).clone()
	memo.prefetch = startGroundPrefetch(context.Background(), groundPrefetchFiles{"ground.blp": raw}, []string{"ground.blp"}, profile)
	warm, warmUsed, warmB := run(memo)
	memo.stopPrefetch()
	a, b := coldB.importer.textures[cold.texture], warmB.importer.textures[warm.texture]
	if warm != cold || warmUsed != coldUsed || !reflect.DeepEqual(a, b) || !reflect.DeepEqual(coldB.manifest.Objects, warmB.manifest.Objects) || !reflect.DeepEqual(coldB.manifest.TextureRequests, warmB.manifest.TextureRequests) {
		t.Fatal("预解码replay与完整解码不同", warmUsed, coldUsed)
	}

	bad := append([]byte(nil), raw...)
	bad[len(bad)-3] ^= 0xff
	bad = bad[:len(bad)-2]
	if _, e := blp.DecodeNativeMip(bad, 0); e != nil {
		t.Fatal("夹具应只坏尾级", e)
	}
	if _, _, e := (&importer{ctx: context.Background()}).cliffBLPMips("ground.blp", bad, newCliffBudget(math.MaxUint64), false); e == nil {
		t.Fatal("夹具尾级未坏")
	}
	other := fixtureJPEGRepeatedOnePixelMips(t)
	g := startGroundPrefetch(context.Background(), groundPrefetchFiles{"bad.blp": bad, "ground.blp": other}, []string{"bad.blp", "ground.blp", "missing.blp"}, profile)
	defer g.stop()
	if _, ok := g.wait("bad.blp", rebuildGroundKey{sha256.Sum256(bad), profile}); ok {
		t.Fatal("尾级坏的正文被预解码当作成功")
	}
	if _, ok := g.wait("ground.blp", key); ok {
		t.Fatal("预解码正文与主线程正文不符仍命中")
	}
	if _, ok := g.wait("missing.blp", key); ok {
		t.Fatal("读不到的成员命中")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stopped := startGroundPrefetch(ctx, groundPrefetchFiles{"ground.blp": raw}, []string{"ground.blp"}, profile)
	defer stopped.stop()
	if _, ok := stopped.wait("ground.blp", key); ok {
		t.Fatal("已取消的预解码仍命中")
	}
}
