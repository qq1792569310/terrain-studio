package editdoc

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

// 9×9角点夹具（SHD 32×32，原包无SHD即全零）：格(2,2)四角抬高1024成台，台东北为地形影子；
// 第二个ZPfw摆到平地，竖直三角（高512）沿光向投到东北。直接改夹具槽位置只为布景，不经作者链。
func TestShadowBakeHistoryAndSave(t *testing.T) {
	d, output := fakeSaveDocument(t)
	for _, i := range []int{2*9 + 2, 2*9 + 3, 3*9 + 2, 3*9 + 3} {
		w3e.SetGroundHeight(d.point(i), w3e.ZeroHeight+4096)
	}
	rebaseFixturePoints(d)
	d.slots[1].placement.Position = [3]float32{d.terrain.CenterX + 24.5*32, d.terrain.CenterY + 6.5*32, 0}
	caster := &ShadowCaster{Vertices: []float32{-32, 0, 0, 32, 0, 0, 0, 0, 512}, Triangles: []uint32{0, 1, 2}, DefinitionScale: 1}
	lookup := func(id [4]byte, variation int32) (*ShadowCaster, bool) {
		return caster, id == [4]byte{'Z', 'P', 'f', 'w'} && variation == 3
	}
	meta := command(d, "bake")
	change, receipt, err := d.ApplyShadowBake(meta, lookup)
	if err != nil {
		t.Fatal(err)
	}
	baked, ok := d.BakedShadow()
	if !ok || len(baked) != 32*32 {
		t.Fatal("烘焙后没有当前SHD")
	}
	at := func(x, y int) byte { return baked[y*32+x] }
	if at(16, 16) != 0xff || at(4, 4) != 0 || at(10, 10) != 0 || at(28, 10) != 0xff || at(24, 12) != 0 {
		t.Fatal("台东北、平地、台顶、装饰物影子或亮处像素不符")
	}
	if receipt.Casters != 2 || receipt.Skipped != 0 || receipt.Terrain == 0 || receipt.Doodad == 0 || receipt.Shadowed != receipt.Terrain+receipt.Doodad || receipt.Changed != receipt.Shadowed || len(change.Shadow) != receipt.Changed {
		t.Fatal("回执计数不符", receipt)
	}
	if change.Noop || change.Revision != 2 || len(d.history) != 1 || !d.State().Dirty {
		t.Fatal("未形成一条历史与一次作者版本")
	}
	if replay, _, err := d.ApplyShadowBake(meta, lookup); err != nil || !replay.Replayed || d.State().Revision != 2 {
		t.Fatal("同命令重试重复烘焙", err)
	}
	if again, _, err := d.ApplyShadowBake(command(d, "bake-again"), lookup); err != nil || !again.Noop || d.State().Revision != 2 {
		t.Fatal("未变场景重烘焙应为Noop", err)
	}
	if _, r, _ := d.bakeShadow(func([4]byte, int32) (*ShadowCaster, bool) { return nil, true }); r.Skipped != 2 || r.Casters != 0 || r.Doodad != 0 {
		t.Fatal("模型未就绪的投影者应跳过", r)
	}
	undo, err := d.Undo(command(d, "undo"))
	if current, _ := d.BakedShadow(); err != nil || !bytes.Equal(current, make([]byte, 32*32)) || d.State().Dirty || len(undo.Shadow) != receipt.Changed || undo.Shadow[0].After != 0 {
		t.Fatal("Undo未回到原SHD", err)
	}
	if _, err = d.Redo(command(d, "redo")); err != nil {
		t.Fatal(err)
	}
	if current, _ := d.BakedShadow(); !bytes.Equal(current, baked) || !d.State().Dirty {
		t.Fatal("Redo未回到烘焙结果")
	}
	var written map[string][]byte
	d.saver = func(_, _ string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		written = writes
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("影子保存替身")))
		return nil
	}
	saved, err := d.SaveAs(output)
	if err != nil || !slices.Equal(saved.WrittenMembers, []string{"war3map.shd"}) || !bytes.Equal(written["war3map.shd"], baked) || d.State().Dirty {
		t.Fatal("保存写集应只有war3map.shd且为烘焙正文", err, saved.WrittenMembers)
	}
	if _, err = d.Undo(command(d, "undo-after-save")); err != nil || !d.State().Dirty {
		t.Fatal("保存后Undo应重新Dirty", err)
	}
}
