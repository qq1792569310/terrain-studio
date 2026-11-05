package editdoc

import (
	"bytes"
	"maps"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
)

// tpLargeDoc：w×w调度文档，按nibble给每点地面下标，崖型GroundTile取cliffTile；运行限额同宿主（MaxTraceBytes=CandidateBudgetBytes）。
func tpLargeDoc(t *testing.T, w int, palette [][4]byte, nibble func(i int) byte, cliffTile [4]byte) *Document {
	t.Helper()
	terrain, rules, path := r8Input(w, w, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.Custom = 1
	terrain.GroundIDs = append([][4]byte(nil), palette...)
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for i := 0; i < w*w; i++ {
		copy(terrain.Points[i*7:], []byte{0, 32, 0, 32, nibble(i), 0, 2})
	}
	rules.TextureWeights = [18]int32{1, 2}
	rules.Blight.Ground, path.Ground = nil, nil
	for _, id := range palette {
		rules.Blight.Ground = append(rules.Blight.Ground, BlightGroundRule{ID: id, Present: true, Priority: 2})
		path.Ground = append(path.Ground, GroundPathingRule{id, 1, 1, 1})
	}
	path.Water = WaterPathingRule{Present: true, Height: 0, DeepLevelPathing: 16}
	tail, e := doo.BuildSpecial(nil)
	if e != nil {
		t.Fatal(e)
	}
	body, e := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if e != nil {
		t.Fatal(e)
	}
	d, e := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: "R90大图表操作", BrushRules: rules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close() })
	c := (w - 1) * 4
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(c, c, bytes.Repeat([]byte{0x40}, c*c))}}
	path.DocID, path.Revision = d.id, d.revision
	r2Bind(t, d, path)
	r11BindDoc(t, d, 1, cliffTile)
	d.terrainRuntime.limits.MaxTraceBytes = cliff.CandidateBudgetBytes
	return d
}

// tpMaintainAll：整图相机维护一次，使全部块驻留并建成（大图作者工作区按此真实状态报价）。
func tpMaintainAll(t *testing.T, d *Document) {
	t.Helper()
	s := d.terrainRuntime.surface
	summary := s.ScheduleInfo()
	side := float32(d.terrain.Width) * 128
	camera := cliff.ScheduleCamera{ProfileKey: cliff.Key{1}, SourceKey: cliff.Key{2}, Width: 1280, Height: 780, Rect: [4]float32{d.terrain.CenterX - 1024, d.terrain.CenterY - 1024, d.terrain.CenterX + side + 1024, d.terrain.CenterY + side + 1024}}
	for i := range camera.Planes {
		camera.Planes[i][3] = -1
	}
	in := cliff.ScheduleInput{DocID: d.id, AuthorRevision: d.revision, BeforeOrder: summary.Order, AfterOrder: summary.Order + 1, Tick: summary.Tick, BeforeSurfaceKey: s.Info().Key, BeforeScheduleKey: summary.Key, CurrentPaletteKey: s.PaletteKey(), LayoutKey: s.Layout().Info().Key, Camera: camera, Policy: cliff.SchedulePolicy{Key: cliff.Key{3}, BootstrapKey: summary.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
	if _, e := d.PlanMaintenance(command(d, "maintenance-all"), in); e != nil {
		t.Fatal(e)
	}
}

func tpHistogram(d *Document) map[byte]int {
	out := map[byte]int{}
	for i := 0; i < int(d.terrain.Width)*int(d.terrain.Height); i++ {
		out[d.pointValue(i)[4]&15]++
	}
	return out
}

// 161×161（LostTemple同尺寸与下标分布）整图驻留后删除高引用行之下的行：全图点改下标，作者期上界须按纯下标改动计。
func TestTerrainPaletteLargeRemoveBelowHotIndex(t *testing.T) {
	ids := [][4]byte{tpLdrt, tpLdro, {'L', 'd', 'r', 'g'}, {'Y', 's', 'q', 'd'}, {'Y', 'r', 't', 'l'}, {'L', 'g', 'r', 's'}, {'Y', 'h', 'd', 'g'}}
	counts := []int{3654, 212, 543, 776, 182, 20241, 313}
	var nib []byte
	for n, c := range counts {
		nib = append(nib, bytes.Repeat([]byte{byte(n)}, c)...)
	}
	// 7919与161²互素：下标散布全图，各块都含被前移的点。
	d := tpLargeDoc(t, 161, ids, func(i int) byte { return nib[(i*7919)%len(nib)] }, ids[6])
	tpMaintainAll(t, d)
	before := tpHistogram(d)
	// 删除最低行0（3654点改指高引用行5），下标1..6全部前移：整图25921点都变。
	v := tpApply(t, d, "large-remove", TerrainPaletteOp{Op: "remove", Index: tpInt(0), Replacement: tpInt(5)})
	want := map[byte]int{0: 212, 1: 543, 2: 776, 3: 182, 4: 20241 + 3654, 5: 313}
	if len(v.Points) != 161*161 || len(d.terrain.GroundIDs) != 6 || !maps.Equal(tpHistogram(d), want) {
		t.Fatal("大图删除未完成整表重映射", len(v.Points), len(d.terrain.GroundIDs), tpHistogram(d))
	}
	if _, e := d.Undo(command(d, "large-undo")); e != nil || !maps.Equal(tpHistogram(d), before) || len(d.terrain.GroundIDs) != 7 {
		t.Fatal("大图删除Undo未恢复", e)
	}
	if _, e := d.Redo(command(d, "large-redo")); e != nil || !maps.Equal(tpHistogram(d), want) || len(d.terrain.GroundIDs) != 6 {
		t.Fatal("大图删除Redo未恢复", e)
	}
}
