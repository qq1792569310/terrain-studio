package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
)

func TestR9SpecialArchiveSaveAndReopen(t *testing.T) {
	raw, rawDOO := r9DocMembers(t, 9, 9)
	wantWPM := r9PathingExpected(9, 9)
	// 原WPM刻意全0，和native冷基线不一致；本例明确核首次完整物化写集。
	members := map[string][]byte{"war3map.w3e": raw, "war3map.doo": rawDOO, "war3map.wpm": r2WPM(32, 32, make([]byte, 1024)), "war3map.shd": bytes.Repeat([]byte{0x49}, 1024), "war3mapMisc.txt": []byte("[Terrain]\nMaxHeight=1536\n"), "opaque/r9.bin": {0, 0xff, 0x99, 0x41}}
	dir := testDirectory(t)
	bodyPath := filepath.Join(dir, "input.mpq")
	archive, e := mpq.Create(bodyPath, 64)
	if e != nil {
		t.Fatal(e)
	}
	for name, body := range members {
		if e = archive.Upsert(strings.ReplaceAll(name, "/", "\\"), body); e != nil {
			archive.Close()
			t.Fatal(e)
		}
	}
	if e = archive.Flush(); e != nil {
		archive.Close()
		t.Fatal(e)
	}
	if e = archive.Close(); e != nil {
		t.Fatal(e)
	}
	body, e := os.ReadFile(bodyPath)
	if e != nil {
		t.Fatal(e)
	}
	prefix := bytes.Repeat([]byte{0x69}, 512)
	original := append(bytes.Clone(prefix), body...)
	source := filepath.Join(dir, "source.w3x")
	if e = os.WriteFile(source, original, 0600); e != nil {
		t.Fatal(e)
	}
	options := testOptions(OpenOptions{DocumentID: "R9原包作者", WorkDir: filepath.Join(dir, "work"), BrushRules: r9BrushRules()})
	d, e := Open(source, options)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	// 一切Bind/编辑之前公开读回全部成员，防止创建路径错误被误记成保存回归。
	for name, want := range members {
		got, e := d.ReadOriginalMember(name)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("原夹具完整members前置失败", name, e)
		}
	}
	rules, _ := r9DocRules(t, d)
	r2Bind(t, d, rules)
	if rules.SpecialRuntime.Info().RawCount != 4 || rules.SpecialRuntime.Info().RuntimeCount != 2 {
		t.Fatal("原raw/runtime分类前置错误")
	}
	randomBefore := r8PeekRandom(t, options.Random)
	applyOK(t, d, "height1", Edit{Height: []HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: 256}}})
	if _, e = d.Undo(command(d, "undo1")); e != nil {
		t.Fatal(e)
	}
	if _, e = d.Redo(command(d, "redo1")); e != nil {
		t.Fatal(e)
	}
	applyOK(t, d, "height2", Edit{Height: []HeightEdit{{Rect: [4]int{2, 6, 2, 6}, DeltaRaw: 128}}})
	wantTerrain := bytes.Clone(raw)
	for _, p := range []struct {
		id  int
		raw uint16
	}{{6*9 + 6, 8448}, {6*9 + 2, 8320}} {
		at := d.pointOffset + p.id*7
		binary.LittleEndian.PutUint16(wantTerrain[at:], 0xc000|p.raw)
	}
	seed, e := d.InitialScene()
	if e != nil {
		t.Fatal(e)
	}
	wantPoints := bytes.Clone(raw[d.pointOffset : d.pointOffset+81*7])
	for _, p := range []struct {
		id  int
		raw uint16
	}{{60, 8448}, {56, 8320}} {
		binary.LittleEndian.PutUint16(wantPoints[p.id*7:], 0xc000|p.raw)
	}
	if !bytes.Equal(seed.Terrain.Points, wantPoints) || len(seed.Terrain.GroundIDs) != 17 || len(seed.Terrain.CliffIDs) != 17 {
		t.Fatal("完整7B/fullN被作者改坏")
	}
	savedState := d.State()
	savedFunction := d.saver
	failure := errors.New("R9独立保存失败")
	d.saver = func(_, _ string, _ map[string][]byte, _ mpq.SaveChecks, _ mpq.Logf) error { return failure }
	if _, e = d.SaveAs(filepath.Join(dir, "failed.w3x")); !errors.Is(e, failure) || d.State() != savedState {
		t.Fatal("保存失败丢作者/建checkpoint", e)
	}
	d.saver = savedFunction
	output := filepath.Join(dir, "saved.w3x")
	receipt, e := d.SaveAs(output)
	if e != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e", "war3map.wpm"}) || d.State().Dirty || d.State().DerivedDirty || r8PeekRandom(t, options.Random) != randomBefore {
		t.Fatalf("特殊高度写集/checkpoint/RNG不符：%+v %v", receipt, e)
	}
	saved, e := os.ReadFile(output)
	if e != nil || !bytes.Equal(saved[:512], prefix) {
		t.Fatal("归档前缀不保", e)
	}
	again, e := os.ReadFile(source)
	if e != nil || !bytes.Equal(again, original) {
		t.Fatal("原图被改", e)
	}
	freshOptions := testOptions(OpenOptions{DocumentID: "R9新冷文档", WorkDir: filepath.Join(dir, "reopen-work"), BrushRules: r9BrushRules()})
	fresh, e := Open(output, freshOptions)
	if e != nil {
		t.Fatal(e)
	}
	defer fresh.Close()
	for name, want := range members {
		if name == "war3map.w3e" {
			want = wantTerrain
		}
		if name == "war3map.wpm" {
			want = wantWPM
		}
		got, e := fresh.ReadOriginalMember(name)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("完整保存成员不符", name, e)
		}
	}
	freshRules, _ := r9DocRules(t, fresh)
	r2Bind(t, fresh, freshRules)
	grid, e := fresh.ReadPathing(1, [4]int{0, 0, 31, 31})
	newSeed, se := fresh.InitialScene()
	if e != nil || se != nil || !bytes.Equal(grid.Cells, wantWPM[16:]) || !bytes.Equal(newSeed.Terrain.Points, wantPoints) || !reflect.DeepEqual(seed.Terrain.GroundIDs, newSeed.Terrain.GroundIDs) || !reflect.DeepEqual(seed.Terrain.CliffIDs, newSeed.Terrain.CliffIDs) || fresh.State().CanUndo || fresh.State().CanRedo || fresh.State().HistoryBytes != 0 || fresh.State().Dirty || fresh.State().PathingTouched || fresh.pathing.diff != 0 {
		t.Fatal("新Doc完整冷态/全原表/路径不符", e, se)
	}
	if freshRules.SpecialRuntime.Info().Key == rules.SpecialRuntime.Info().Key {
		t.Fatal("跨Doc被误当同一冷身份")
	}
	for i := uint32(0); i < 4; i++ {
		a, _ := rules.SpecialRuntime.Raw(i)
		b, _ := freshRules.SpecialRuntime.Raw(i)
		if a.Record != b.Record || a.State != b.State || a.DiagnosticCount != b.DiagnosticCount {
			t.Fatal("新Doc改变原盘第二uint/原序/准入", i)
		}
	}
	oldSpecial, e := doo.ParseSpecial(d.dooSpecial)
	newSpecial, se := doo.ParseSpecial(fresh.dooSpecial)
	if e != nil || se != nil || !reflect.DeepEqual(oldSpecial, newSpecial) || !bytes.Equal(d.dooSpecial, fresh.dooSpecial) {
		t.Fatal("完整DOO特殊尾不保", e, se)
	}
}
