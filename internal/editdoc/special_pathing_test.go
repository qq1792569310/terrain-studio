package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 完整金值只写事前声明的40/08矩形，不调用生产准入/寻路来反造。
func r9PathingExpected(w, h int) []byte {
	grid := bytes.Repeat([]byte{0x40}, (w-1)*(h-1)*16)
	stride := (w - 1) * 4
	for y := 8; y < 16; y++ {
		for x := 12; x < 20; x++ {
			grid[y*stride+x] = 8
		}
	}
	return r2WPM(stride, (h-1)*4, grid)
}
func r9DocMembers(t testing.TB, w, h int) ([]byte, []byte) {
	t.Helper()
	terrain := w3e.Terrain{Version: 11, MainTileset: 'L', Width: int32(w), Height: int32(h), Points: make([]byte, w*h*7)}
	for i := 0; i < 17; i++ {
		var id [4]byte
		copy(id[:], fmt.Sprintf("T%03d", i))
		terrain.GroundIDs = append(terrain.GroundIDs, id)
		copy(id[:], fmt.Sprintf("C%03d", i))
		terrain.CliffIDs = append(terrain.CliffIDs, id)
	}
	for i := 0; i < w*h; i++ {
		p := terrain.Points[i*7:]
		binary.LittleEndian.PutUint16(p, 0xe000)
		binary.LittleEndian.PutUint16(p[2:], 8192)
		p[4], p[5], p[6] = byte(i%16), byte(i%32), 0xf2
	}
	records := []doo.SpecialDoodad{{TypeID: [4]byte{'B', 'A', 'D', '0'}, Variation: 0xffffffff, X: int32(w - 2), Y: 2}, {TypeID: [4]byte{'S', 'P', '0', '1'}, Variation: 42, X: 3, Y: 2}, {TypeID: [4]byte{'S', 'P', '0', '2'}, Variation: 17, X: 3, Y: 2}, {TypeID: [4]byte{'N', 'O', 'N', 'E'}, Variation: 99, X: -1, Y: 100}}
	tail, e := doo.BuildSpecial(records)
	if e != nil {
		t.Fatal(e)
	}
	f := doo.File{Version: 8, SubVersion: 11, Special: tail}
	raw, e := f.Build()
	if e != nil {
		t.Fatal(e)
	}
	return append(terrain.Build(), 0xa9, 0, 0xff), raw
}
func r9BrushRules() *BrushRules {
	return &BrushRules{ID: "R9受信高度夹具", MinHeight: -128, MaxHeight: 1536, MaxSlope: 85, SmoothNormal: [2]float32{.8, .2}, SmoothReverse: [2]float32{1, .05}}
}
func r9DocRules(t testing.TB, d *Document) (PathingRules, *special.HeightDefinition) {
	t.Helper()
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{7}})
	if e != nil {
		t.Fatal(e)
	}
	records, e := doo.ParseSpecial(d.dooSpecial)
	if e != nil {
		t.Fatal(e)
	}
	in := special.Input{Identity: special.Identity{DocumentID: d.id, W3ESHA: special.Key(sha256.Sum256(d.rawTerrain)), DOOTailSHA: special.Key(sha256.Sum256(d.dooSpecial)), Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height)}, CapturedRevision: 1, Height: height, Limits: special.Limits{MaxRecords: 64, MaxImagePixels: 1024, MaxValidationPoints: 1024, MaxOwnedBytes: 1 << 20}}
	for i := 0; i < int(d.terrain.Width*d.terrain.Height); i++ {
		in.Points = append(in.Points, d.pointValue(i))
	}
	rules := PathingRules{DocID: d.id, Revision: 1, ID: "R9同事实独立路径", Bounds: [4][2]float32{{0, 0}, {float32(d.terrain.Width-1) * 128, 0}, {0, float32(d.terrain.Height-1) * 128}, {float32(d.terrain.Width-1) * 128, float32(d.terrain.Height-1) * 128}}}
	for _, id := range d.terrain.GroundIDs {
		rules.Ground = append(rules.Ground, GroundPathingRule{id, 1, 1, 1})
	}
	for ordinal, r := range records {
		in.Records = append(in.Records, special.RawRecord{TypeID: special.FourCC(r.TypeID), DiskValue: r.Variation, X: r.X, Y: r.Y})
		rules.TerrainDoodads = append(rules.TerrainDoodads, TerrainDoodadPathingRule{TypeID: r.TypeID, Variation: r.Variation, X: r.X, Y: r.Y})
		f := special.FootprintInput{Kind: special.PathTexNone, FieldSourceKey: special.Key{byte(10 + ordinal)}}
		if ordinal != 3 {
			f.Kind = special.PathTexImage
			f.Width, f.Height = 8, 8
			f.RGBA = make([]byte, 256)
			for i := 0; i < 256; i += 4 {
				f.RGBA[i+2] = 255
			}
			if ordinal == 2 {
				for i := 0; i < 256; i += 4 {
					f.RGBA[i], f.RGBA[i+2] = 255, 0
				}
			}
			f.ImageSourceKey = special.Key{byte(20 + ordinal)}
			f.EncodedSHA = special.Key(sha256.Sum256(f.RGBA))
		}
		in.Footprints = append(in.Footprints, f)
	}
	df, e := special.Compile(in)
	if e != nil {
		t.Fatal(e)
	}
	rules.SpecialRuntime = df
	return rules, height
}
func r9CPUAuthor(t *testing.T, w, h int, consistent bool) (*Document, PathingRules, *special.HeightDefinition) {
	t.Helper()
	raw, dooRaw := r9DocMembers(t, w, h)
	d, e := newFromMembers(raw, dooRaw, true, testOptions(OpenOptions{DocumentID: "R9路径作者", BrushRules: r9BrushRules()}))
	if e != nil {
		t.Fatal(e)
	}
	wpm := r9PathingExpected(w, h)
	if !consistent {
		wpm = r2WPM((w-1)*4, (h-1)*4, make([]byte, (w-1)*(h-1)*16))
	}
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": wpm}}
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	rules, height := r9DocRules(t, d)
	return d, rules, height
}

// 公开读取仍受每次4096格限制；逐完整行分段，再按原行序组装全部字节。
func r9ReadAllPathing(t testing.TB, d *Document, revision uint64, width, height int) []byte {
	t.Helper()
	if width <= 0 || width > 4096 || height <= 0 {
		t.Fatalf("路径夹具尺寸无效：%d×%d", width, height)
	}
	rows := 4096 / width
	full := make([]byte, 0, width*height)
	for y := 0; y < height; y += rows {
		rect := [4]int{0, y, width - 1, min(y+rows, height) - 1}
		view, err := d.ReadPathing(revision, rect)
		if err != nil || view.DocID != d.id || view.Revision != revision || view.Width != width || view.Height != height || view.Rect != rect || len(view.Cells) != width*(rect[3]-rect[1]+1) {
			t.Fatalf("分段路径读取不符：rect=%v，revision=%d，返回身份/尺寸=%s/%d/%d×%d，cells=%d，错误=%v", rect, revision, view.DocID, view.Revision, view.Width, view.Height, len(view.Cells), err)
		}
		full = append(full, view.Cells...)
	}
	if len(full) != width*height {
		t.Fatalf("完整路径读取不齐：got=%d want=%d", len(full), width*height)
	}
	return full
}

func TestR9SpecialSharedRuntimePathingAndHistory(t *testing.T) {
	t.Run("实际共享与原序像素", func(t *testing.T) {
		d, rules, height := r9CPUAuthor(t, 33, 33, true)
		r2Bind(t, d, rules)
		if d.pathing.rules.SpecialRuntime != rules.SpecialRuntime || len(d.pathing.special) != 0 || rules.SpecialRuntime.Info().RuntimeCount != 2 {
			t.Fatal("仍铺全部raw或复制另一套准入")
		}
		want := r9PathingExpected(33, 33)
		beforeRead := d.State()
		if _, err := d.ReadPathing(1, [4]int{0, 0, 127, 127}); !errors.Is(err, ErrInvalidEdit) || d.State() != beforeRead {
			t.Fatal("公开4096格门没有拒绝整图超量读取或只读改变状态", err)
		}
		grid := r9ReadAllPathing(t, d, 1, 128, 128)
		if !bytes.Equal(grid, want[16:]) || d.pathing.diff != 0 {
			t.Fatal("完整16384格路径不是独立40/08矩形")
		}
		for i, r := range rules.TerrainDoodads {
			if r.Image.Width != 0 || len(r.Image.RGBA) != 0 || d.pathing.rules.TerrainDoodads[i].Variation != r.Variation {
				t.Fatal("R9 raw身份/空Image不符")
			}
		}
		seed, e := d.InitialScene()
		if e != nil {
			t.Fatal(e)
		}
		points := make([][7]byte, 33*33)
		for i := range points {
			copy(points[i][:], seed.Terrain.Points[i*7:])
		}
		layout, e := cliff.CompileLayout(cliff.GridInput{Width: 33, Height: 33})
		if e != nil {
			t.Fatal(e)
		}
		var models []special.ModelRule
		for _, id := range rules.SpecialRuntime.ActiveTypes() {
			models = append(models, special.ModelRule{TypeID: id, File: "Floor", NumVar: 1, FileSourceKey: special.Key{1}, NumVarSourceKey: special.Key{2}})
		}
		plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: layout, Snapshot: cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: d.id, SourceSHA: sha256.Sum256(d.rawTerrain), Revision: 1}, View: water.GroundView{Width: 33, Height: 33, Points: points, Deformation: water.GroundDeformationInactive}, Ground: height.Ground()}, GroundIDs: []cliff.FourCC{{'T', '0', '0', '0'}}, CliffIDs: []cliff.FourCC{{'C', '0', '0', '0'}}, SpecialRuntime: rules.SpecialRuntime, SpecialModels: models, Profile: cliff.KKWEEditorPreviewProfile(), Limits: cliff.Limits{MaxOwnedBytes: 32 << 20, MaxExportBytes: 32 << 20}})
		if e != nil {
			t.Fatal(e)
		}
		step, e := cliff.BeginSelection(plan, []cliff.CliffTypeRow{{PaletteIndex: 0, ID: cliff.FourCC{'C', '0', '0', '0'}}})
		if e != nil || step.Selection == nil || step.Selection.SpecialRuntime() != d.pathing.rules.SpecialRuntime {
			t.Fatalf("cliff与Doc没有同一事实：%v", e)
		}
		far := d.pathing.pages[len(d.pathing.pages)-1]
		old := d.State()
		applyOK(t, d, "height", Edit{Height: []HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: 256}}})
		// 本夹具未绑定TerrainRuntime；raw Height只改作者，真实M的WPM刷新另域。
		if d.State().PathingTouched || d.State().DerivedDirty || &far[0] != &d.pathing.pages[len(d.pathing.pages)-1][0] || old.Revision == d.State().Revision {
			t.Fatal("真实low14/远页/一致基线分域不符")
		}
		if _, e = d.Undo(command(d, "undo")); e != nil {
			t.Fatal(e)
		}
		if d.State().Dirty {
			t.Fatal("一致基线净Undo不应保持脏")
		}
		if _, e = d.Redo(command(d, "redo")); e != nil {
			t.Fatal(e)
		}
		now := r9ReadAllPathing(t, d, d.revision, 128, 128)
		if !bytes.Equal(now, want[16:]) {
			t.Fatal("低14历史误改真实特殊RGB派生的完整16384格")
		}
		before := d.State()
		d.terrainPolicy = func(TerrainIntent) error { return ErrUnsupported }
		if _, e = d.Apply(command(d, "reject"), Edit{Height: []HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: 32}}}); !errors.Is(e, ErrUnsupported) || d.State() != before {
			t.Fatal("作者资格失败发布部分状态", e)
		}
	})
	t.Run("首次物化与失败绑定", func(t *testing.T) {
		d, rules, _ := r9CPUAuthor(t, 9, 9, false)
		bad := rules
		bad.TerrainDoodads = append([]TerrainDoodadPathingRule(nil), rules.TerrainDoodads...)
		bad.TerrainDoodads[0].Variation++
		if e := d.BindPathingRules(bad); e == nil || d.pathing != nil {
			t.Fatal("错raw绑定发布半表")
		}
		bad = rules
		bad.TerrainDoodads = append([]TerrainDoodadPathingRule(nil), rules.TerrainDoodads...)
		bad.TerrainDoodads[1].Image = *r2Solid(4, 4, 0, 0, 1)
		if e := d.BindPathingRules(bad); e == nil || d.pathing != nil {
			t.Fatal("新旧图像事实混用未拒绝")
		}
		r2Bind(t, d, rules)
		applyOK(t, d, "first", Edit{Height: []HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: 256}}})
		if _, e := d.Undo(command(d, "undo")); e != nil {
			t.Fatal(e)
		}
		if !d.State().DerivedDirty || !d.State().Dirty || d.State().CanUndo || d.heightDiff != 0 {
			t.Fatal("净作者Undo误清首次WPM物化义务")
		}
		grid, _ := d.ReadPathing(d.revision, [4]int{0, 0, 31, 31})
		if !bytes.Equal(grid.Cells, r9PathingExpected(9, 9)[16:]) {
			t.Fatal("首次完整特殊路径不符")
		}
	})
	t.Run("legacy仅保旧合同", func(t *testing.T) {
		d, rules := r2Document(t, 9, 9, nil)
		r2Bind(t, d, rules)
		if d.pathing.rules.SpecialRuntime != nil {
			t.Fatal("旧空图被伪造R9准备")
		}
		grid, err := d.ReadPathing(1, [4]int{0, 0, 31, 31})
		if err != nil || !bytes.Equal(grid.Cells, bytes.Repeat([]byte{0x40}, 1024)) {
			t.Fatal("legacy完整干陆原基线不符", err)
		}
	})
}
