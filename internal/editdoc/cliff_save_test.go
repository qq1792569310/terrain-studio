package editdoc

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

func TestR10CliffWholeArchivePathingSaveAndReopen(t *testing.T) {
	template := r10Fixture(t, 17, 17, 8192, true, r10Decode(t, r10ReferenceCases[0].before))
	rawTerrain := append(bytes.Clone(template.rawTerrain), 0xd0, 0x10, 0, 0xff)
	members := map[string][]byte{"war3map.w3e": rawTerrain, "war3map.doo": template.rawDoodads, "war3map.wpm": r2WPM(64, 64, bytes.Repeat([]byte{0x40}, 4096)), "war3map.shd": bytes.Repeat([]byte{0x49}, 4096), "war3mapMisc.txt": []byte("[Terrain]\nMaxHeight=1536\nMinHeight=-128\nMaxSlope=50\n"), "opaque/r10.bin": {0, 0xff, 0x10, 0x52}}
	dir := testDirectory(t)
	bodyPath := filepath.Join(dir, "input.mpq")
	a, e := mpq.Create(bodyPath, 64)
	if e != nil {
		t.Fatal(e)
	}
	for name, body := range members {
		if e = a.Upsert(strings.ReplaceAll(name, "/", "\\"), body); e != nil {
			a.Close()
			t.Fatal(e)
		}
	}
	if e = a.Flush(); e != nil {
		a.Close()
		t.Fatal(e)
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	body, e := os.ReadFile(bodyPath)
	if e != nil {
		t.Fatal(e)
	}
	prefix := bytes.Repeat([]byte{0x71}, 512)
	original := append(bytes.Clone(prefix), body...)
	source := filepath.Join(dir, "source.w3x")
	if e = os.WriteFile(source, original, 0600); e != nil {
		t.Fatal(e)
	}
	process := r8Process(t, 1)
	options := OpenOptions{DocumentID: "R10归档作者", WorkDir: filepath.Join(dir, "work"), Random: process, BrushRules: template.brushRules, TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }}
	// Open前只用原规则；完整目录和Cliff权限必须重新冷准备，不搬别Doc指针。
	rules := *options.BrushRules
	rules.Cliff = nil
	options.BrushRules = &rules
	d, e := Open(source, options)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	for name, want := range members {
		got, e := d.ReadOriginalMember(name)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("Bind/编辑前完整成员不可读", name, e)
		}
	}
	pathing := template.pathing.rules
	pathing.DocID, pathing.Revision = d.id, 1
	r2Bind(t, d, pathing)
	r10BindDoc(t, d, 1)
	r10Begin(t, d, "save", CliffRaiseOne, 1)
	r := r10Stamp(t, d, "save", 1, 8, 8)
	endOK(t, d, "save", 1, false)
	if len(r.Change.Points) != 9 || len(d.terrain.CliffIDs) != 17 {
		t.Fatal("完整N或作者净点错误")
	}
	wantTerrain := bytes.Clone(rawTerrain)
	wantPoints := r10Decode(t, r10ReferenceCases[0].after)
	copy(wantTerrain[d.pointOffset:], wantPoints)
	// 原fullN索引16实际写高nibble0；与原index0向量7B相同，随机和尾保持完整。
	if !bytes.Equal(r8Points(t, d), wantPoints) {
		t.Fatal("fullN16完整7B不符")
	}
	wantCells := bytes.Repeat([]byte{0x40}, 4096)
	for y := 28; y <= 35; y++ {
		for x := 28; x <= 35; x++ {
			wantCells[y*64+x] = 0xca
		}
	}
	wantWPM := r2WPM(64, 64, wantCells)
	target := filepath.Join(dir, "saved.w3x")
	receipt, e := d.SaveAs(target)
	if e != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e", "war3map.wpm"}) || d.State().Dirty || r8PeekRandom(t, process) != 24464 {
		t.Fatal("真实保存写集/checkpoint/随机不符", receipt, e)
	}
	saved, e := os.ReadFile(target)
	if e != nil || len(saved) < 512 || !bytes.Equal(saved[:512], prefix) {
		t.Fatal("512B前缀不保", e)
	}
	if got, e := os.ReadFile(source); e != nil || !bytes.Equal(got, original) {
		t.Fatal("原图被改", e)
	}
	options.DocumentID, options.WorkDir, options.Random = "R10新Doc", filepath.Join(dir, "reopen"), r8Process(t, 0)
	reopened, e := Open(target, options)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	for name, want := range members {
		if name == "war3map.w3e" {
			want = wantTerrain
		}
		if name == "war3map.wpm" {
			want = wantWPM
		}
		got, e := reopened.ReadOriginalMember(name)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("完整保存成员/原尾不符", name, e)
		}
	}
	if len(reopened.terrain.CliffIDs) != 17 || !reflect.DeepEqual(reopened.terrain.CliffIDs, template.terrain.CliffIDs) {
		t.Fatal("fullN原序/重复ID被压缩")
	}
	pathing.DocID, pathing.Revision = reopened.id, 1
	r2Bind(t, reopened, pathing)
	r10BindDoc(t, reopened, 1)
	if !bytes.Equal(r8Points(t, reopened), wantPoints) || reopened.State().Dirty || reopened.State().CanUndo || r8PeekRandom(t, options.Random) != 38 {
		t.Fatal("新Doc冷重开误继承历史/随机或作者不同")
	}
	for y := 0; y < 64; y++ {
		v, e := reopened.ReadPathing(1, [4]int{0, y, 63, y})
		if e != nil || !bytes.Equal(v.Cells, wantCells[y*64:(y+1)*64]) {
			t.Fatal("新Doc完整WPM不符", y, e)
		}
	}
}
