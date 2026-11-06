package editdoc

import (
	"crypto/sha256"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

var (
	tcCLdi = [4]byte{'C', 'L', 'd', 'i'}
	tcCLgr = [4]byte{'C', 'L', 'g', 'r'}
	tcCLsq = [4]byte{'C', 'L', 's', 'q'}
)

// tcDoc：17×17调度文档，崖表[CLdi,CLgr]；右上象限点崖型为1，其余为0，层级均为2。
func tcDoc(t *testing.T) *Document {
	return tcDocWith(t, func(x, y int, v []byte) {
		if x > 8 && y < 8 {
			v[6] = 0x12
		}
	})
}

// tcDocWith：同tcDoc的文档与绑定，point按坐标改写初始7B（基值层级2、崖型0）。
func tcDocWith(t *testing.T, point func(x, y int, v []byte)) *Document {
	t.Helper()
	terrain, rules, path := r8Input(17, 17, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.CenterX, terrain.CenterY = -1024, -1024
	terrain.CliffIDs = [][4]byte{tcCLdi, tcCLgr}
	for y := 0; y < 17; y++ {
		for x := 0; x < 17; x++ {
			v := []byte{0, 32, 0, 32, 0, 7, 2}
			point(x, y, v)
			copy(terrain.Points[(y*17+x)*7:], v)
		}
	}
	rules.MaxSlope = 85
	path.Water = WaterPathingRule{Present: true, Height: -0.1, DeepLevelPathing: 64}
	path.Bounds = [4][2]float32{{-1024, -1024}, {1024, -1024}, {-1024, 1024}, {1024, 1024}}
	d := r8OpenInput(t, terrain, rules, path, r8Process(t, 1), 0x40, "R90崖表独立输入")
	points := make([][7]byte, 289)
	for i := range points {
		copy(points[i][:], terrain.Points[i*7:])
	}
	native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(d.rawTerrain), Width: 17, Height: 17, GroundCount: uint32(len(terrain.GroundIDs)), CenterX: -1024, CenterY: -1024, DiskPoints: points, Limits: water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.BindNativePoints(d.id, d.revision, native); e != nil {
		t.Fatal(e)
	}
	r14BindWaterDoc(t, d, 3)
	return d
}

// tcTransition在测试universe内为新头编出目录过渡：新增走前缀追加，替换/删除走整表改写。
// tile非空时新目录各行GroundTile改为tile[0]（表外地面，用于display追加）。
func tcTransition(t *testing.T, d *Document, after [][4]byte, add bool, tile ...[4]byte) *cliff.CliffPrefixTransition {
	t.Helper()
	before := d.terrainRuntime.catalog
	ids := cliffFourCCs(after)
	in, e := before.RewriteInput(ids)
	if add {
		in, e = before.PrefixInput(ids)
	}
	if e != nil {
		t.Fatal(e)
	}
	plan, e := cliff.PlanTopologyCatalog(in)
	if e != nil {
		t.Fatal(e)
	}
	tileID := cliff.FourCC(in.Initial.GroundIDs[0])
	if len(tile) > 0 {
		tileID = cliff.FourCC(tile[0])
	}
	var rows []cliff.CliffTypeRow
	for _, q := range plan.RequiredCliffTypes() {
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: q.PaletteIndex, ID: q.ID, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: tileID}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}})
	}
	step, e := cliff.BeginTopologyCatalog(plan, rows)
	for e == nil && step.Selection == nil {
		p := step.Probes[0]
		n, _ := strconv.Atoi(p.Path[len(p.Path)-5 : len(p.Path)-4])
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: strings.HasSuffix(p.Path, ".mdl") && n < 3})
	}
	if e != nil {
		t.Fatal(e)
	}
	src, e := mdx.CompileTerrainSource([]byte(r10SourceText), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	r := cliff.Resources{NormalLineTexture: cliff.TextureObjectKey{0x11}}
	for _, m := range step.Selection.ModelRequests() {
		r.Models = append(r.Models, cliff.ModelResource{ID: m.ID, Source: src})
		r.Textures = append(r.Textures, cliff.TextureBinding{Model: m.ID, TextureID: 0, Object: cliff.TextureObjectKey{1}})
	}
	var ground []cliff.FourCC
	for _, q := range d.terrainRuntime.materials.rows {
		ground = append(ground, cliff.FourCC(q.ID))
	}
	compiled, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: before.Info().UniverseKey, Resources: r, GroundIDs: ground, SourceKey: cliff.Key{0x10, 3}, OwnedBytes: 8 << 20})
	if e != nil {
		t.Fatal(e)
	}
	compile := cliff.CompileCliffRewrite
	if add {
		compile = cliff.CompileCliffPrefix
	}
	p, e := compile(cliff.CliffPrefixInput{UniverseKey: before.Info().UniverseKey, Before: before, After: compiled, BeforeIDs: before.CliffIDs(), AfterIDs: ids, MaxOwnedBytes: 32 << 20, MaxExportBytes: 32 << 20})
	if e != nil {
		t.Fatal(e)
	}
	return p
}

func tcApply(t *testing.T, d *Document, id string, op TerrainPaletteOp, tr *cliff.CliffPrefixTransition) ChangeSet {
	t.Helper()
	v, e := d.ApplyTerrainPalette(command(d, id), TerrainPaletteEdit{Cliff: &op, CliffTransition: tr})
	if e != nil {
		t.Fatal(id, e)
	}
	return v
}

func tcType(d *Document, x, y int) byte { return d.pointValue(y*17 + x)[6] >> 4 }

// 崖表替换／删除／新增与崖型重映射、Undo/Redo、维护重建与保存冷开读回。
func TestTerrainPaletteCliffOpsRemapHistoryAndSave(t *testing.T) {
	d := tcDoc(t)
	r11Maintain(t, d)
	if tcType(d, 12, 3) != 1 || tcType(d, 3, 12) != 0 {
		t.Fatal("夹具崖型错误")
	}
	sq, gr := tcCLsq, tcCLgr
	if _, e := d.ApplyTerrainPalette(command(d, "c-none"), TerrainPaletteEdit{Cliff: &TerrainPaletteOp{Op: "replace", Index: tpInt(1), CliffID: &sq}}); !errors.Is(e, ErrUnsupported) {
		t.Fatal("缺目录过渡的崖表操作未拒绝", e)
	}
	beforeSurface, beforeBlight := d.terrainRuntime.surface, d.terrainRuntime.blight
	beforeInfo, beforeBlightInfo := beforeSurface.Info(), beforeBlight.Info()
	v := tcApply(t, d, "c-replace", TerrainPaletteOp{Op: "replace", Index: tpInt(1), CliffID: &sq}, tcTransition(t, d, [][4]byte{tcCLdi, tcCLsq}, false))
	if beforeSurface.Info() != beforeInfo || beforeBlight.Info() != beforeBlightInfo || v.Terrain.Info().BeforeSurfaceKey != beforeInfo.Key || v.Terrain.AfterBlight().Info().SurfaceKey != v.Terrain.AfterSurface().Info().Key {
		t.Fatal("整表改写污染旧根或丢失实际终点绑定")
	}
	if !slices.Equal(d.terrain.CliffIDs, [][4]byte{tcCLdi, tcCLsq}) || len(v.Points) != 0 || !v.Terrain.CliffPaletteDelta().Transition.Rewrite() || d.terrainRuntime.catalog.CliffIDs()[1] != cliff.FourCC(tcCLsq) {
		t.Fatal("崖表替换未改头/目录或误改点", d.terrain.CliffIDs, len(v.Points))
	}
	r11Maintain(t, d)
	// 0x8000重建沿原destroy→pathing→build次序重派生寻路（touched），但崖型不改WPM内容。
	if d.pathing.diff != 0 || d.pathing.headerDiff {
		t.Fatal("崖表替换（点字节未变）改变了寻路内容")
	}
	v = tcApply(t, d, "c-remove", TerrainPaletteOp{Op: "remove", Index: tpInt(1), Replacement: tpInt(0)}, tcTransition(t, d, [][4]byte{tcCLdi}, false))
	if !slices.Equal(d.terrain.CliffIDs, [][4]byte{tcCLdi}) || len(v.Points) != 64 || len(v.Pathing) != 0 || tcType(d, 12, 3) != 0 || d.pointValue(3*17 + 12)[6]&15 != 2 {
		t.Fatal("崖表删除未重映射崖型高4位或误改层级/寻路", d.terrain.CliffIDs, len(v.Points), len(v.Pathing))
	}
	r11Maintain(t, d)
	if _, e := d.ApplyTerrainPalette(command(d, "c-last"), TerrainPaletteEdit{Cliff: &TerrainPaletteOp{Op: "remove", Index: tpInt(0), Replacement: tpInt(0)}}); !errors.Is(e, ErrInvalidEdit) {
		t.Fatal("唯一崖表行可被删除", e)
	}
	v = tcApply(t, d, "c-add", TerrainPaletteOp{Op: "add", CliffID: &gr}, tcTransition(t, d, [][4]byte{tcCLdi, tcCLgr}, true))
	if !slices.Equal(d.terrain.CliffIDs, [][4]byte{tcCLdi, tcCLgr}) || len(v.Points) != 0 || v.Terrain.CliffPaletteDelta().Transition.Rewrite() || len(v.Terrain.CliffPaletteDelta().Appended) != 1 {
		t.Fatal("崖表新增未走前缀追加", d.terrain.CliffIDs)
	}
	undo := []struct {
		ids [][4]byte
		typ byte
	}{{[][4]byte{tcCLdi}, 0}, {[][4]byte{tcCLdi, tcCLsq}, 1}, {[][4]byte{tcCLdi, tcCLgr}, 1}}
	for i, s := range undo {
		if _, e := d.Undo(command(d, "c-undo"+strconv.Itoa(i))); e != nil {
			t.Fatal(i, e)
		}
		if !slices.Equal(d.terrain.CliffIDs, s.ids) || tcType(d, 12, 3) != s.typ || !slices.Equal(cliffIDBytes(d.terrainRuntime.catalog.CliffIDs()), s.ids) {
			t.Fatal("Undo未恢复崖表/目录/崖型", i, d.terrain.CliffIDs, tcType(d, 12, 3))
		}
	}
	redo := []struct {
		ids [][4]byte
		typ byte
	}{{[][4]byte{tcCLdi, tcCLsq}, 1}, {[][4]byte{tcCLdi}, 0}, {[][4]byte{tcCLdi, tcCLgr}, 0}}
	for i, s := range redo {
		if _, e := d.Redo(command(d, "c-redo"+strconv.Itoa(i))); e != nil {
			t.Fatal(i, e)
		}
		if !slices.Equal(d.terrain.CliffIDs, s.ids) || tcType(d, 12, 3) != s.typ || !slices.Equal(cliffIDBytes(d.terrainRuntime.catalog.CliffIDs()), s.ids) {
			t.Fatal("Redo未恢复崖表/目录/崖型", i, d.terrain.CliffIDs, tcType(d, 12, 3))
		}
	}
	r11Maintain(t, d)
	if d.pathing.diff != 0 || d.pathing.headerDiff {
		t.Fatal("崖表操作改变了寻路内容")
	}
	data, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	for name := range data.writes {
		// 0x8000重建沿现有规则重派生寻路，WPM随写但内容不变（上方diff==0）。
		if name != "war3map.w3e" && name != "war3map.wpm" {
			t.Fatal("崖表操作写集超出W3E/WPM", name)
		}
	}
	parsed, e := w3e.Parse(data.writes["war3map.w3e"])
	if e != nil || !slices.Equal(parsed.CliffIDs, [][4]byte{tcCLdi, tcCLgr}) || parsed.Points[(3*17+12)*7+6] != 0x02 || parsed.Points[(12*17+3)*7+6] != 0x02 {
		t.Fatal("W3E崖表头/点错误", parsed.CliffIDs, e)
	}
	cold, e := newFromMembers(data.writes["war3map.w3e"], data.expected[doo.FileName], true, OpenOptions{DocumentID: "R90崖表冷开"})
	if e != nil {
		t.Fatal(e)
	}
	defer cold.Close()
	if !slices.Equal(cold.terrain.CliffIDs, [][4]byte{tcCLdi, tcCLgr}) || tcType(cold, 12, 3) != 0 {
		t.Fatal("冷开读回崖表/崖型错误", cold.terrain.CliffIDs)
	}
}

// 崖头超过15项时删除可寻址行：前移只到第14行，崖型15哨兵不动。
func TestTerrainPaletteCliffRemoveKeepsSentinel(t *testing.T) {
	table := make([][4]byte, 17)
	for i := range table {
		table[i] = [4]byte{'C', 'X', byte('a' + i/10), byte('0' + i%10)}
	}
	after, remap, err := paletteRewrite(table, &TerrainPaletteOp{Op: "remove", Index: tpInt(3), Replacement: tpInt(0)}, [4]byte{}, cliffPaletteLimit)
	if err != nil || len(after) != 16 {
		t.Fatal(err, len(after))
	}
	if remap(2) != 2 || remap(3) != 0 || remap(4) != 3 || remap(14) != 13 || remap(15) != 15 {
		t.Fatal("崖型重映射错误", remap(3), remap(4), remap(14), remap(15))
	}
}

// 崖表替换为GroundTile在表外的崖型：display地面行在同一作者revision、同一历史内追加，
// 维护不再另起追加；Undo把地面表与崖表一并恢复，Redo再现。
func TestTerrainPaletteCliffReplaceMergesDisplayGround(t *testing.T) {
	// 右半层级3：x=8|9处是CLdi崖边，崖下点的display取崖型GroundTile。
	d := tcDocWith(t, func(x, y int, v []byte) {
		if x >= 9 {
			v[6] = 3
		}
	})
	r11Maintain(t, d)
	base := append([][4]byte(nil), d.terrain.GroundIDs...)
	tile := [4]byte{'N', 'E', 'W', '1'}
	grown := append(append([][4]byte(nil), base...), tile)
	rev, cursor := d.revision, d.cursor
	sq := tcCLsq
	v := tcApply(t, d, "c-display", TerrainPaletteOp{Op: "replace", Index: tpInt(0), CliffID: &sq}, tcTransition(t, d, [][4]byte{tcCLsq, tcCLgr}, false, tile))
	delta := v.Terrain.PaletteDelta()
	if d.revision != rev+1 || d.cursor != cursor+1 || !sameGroundIDs(d.terrain.GroundIDs, grown) || len(delta.Appended) != 1 || delta.Appended[0].GroundID != tile || delta.Appended[0].Reason != PaletteAppendDisplay {
		t.Fatal("崖表替换未把display地面行并入同一作者", d.revision-rev, d.terrain.GroundIDs, delta.Appended)
	}
	r11Maintain(t, d)
	if d.revision != rev+1 || !sameGroundIDs(d.terrain.GroundIDs, grown) {
		t.Fatal("维护又另起地面追加或推进revision", d.revision-rev, d.terrain.GroundIDs)
	}
	if _, e := d.Undo(command(d, "c-display-undo")); e != nil || !sameGroundIDs(d.terrain.GroundIDs, base) || !slices.Equal(d.terrain.CliffIDs, [][4]byte{tcCLdi, tcCLgr}) {
		t.Fatal("Undo未恢复地面表与崖表", e, d.terrain.GroundIDs, d.terrain.CliffIDs)
	}
	undone := d.revision
	r11Maintain(t, d)
	if d.revision != undone || !sameGroundIDs(d.terrain.GroundIDs, base) {
		t.Fatal("Undo后维护追加了地面行", d.terrain.GroundIDs)
	}
	if _, e := d.Redo(command(d, "c-display-redo")); e != nil || !sameGroundIDs(d.terrain.GroundIDs, grown) || !slices.Equal(d.terrain.CliffIDs, [][4]byte{tcCLsq, tcCLgr}) {
		t.Fatal("Redo未再现地面表与崖表", e, d.terrain.GroundIDs, d.terrain.CliffIDs)
	}
}
