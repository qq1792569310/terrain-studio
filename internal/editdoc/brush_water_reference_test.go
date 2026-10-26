package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

// 所有非随机输入事前固定：flat layer2、rawG/rawW8192、B5低5=7、原WaterHeight=-0.1。
func waterDoc(t testing.TB, minHeight ...float32) *Document {
	t.Helper()
	terrain, rules, path := r8Input(17, 17, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.CenterX, terrain.CenterY = -1024, -1024
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for i := 0; i < 17*17; i++ {
		copy(terrain.Points[i*7:], []byte{0, 32, 0, 32, 0, 7, 2})
	}
	rules.MaxSlope = 85
	rules.EnforceWaterLimits = true
	if len(minHeight) > 0 {
		rules.MinHeight = minHeight[0]
	}
	path.Water = WaterPathingRule{Present: true, Height: -0.1, DeepLevelPathing: 64}
	path.Bounds = [4][2]float32{{-1024, -1024}, {1024, -1024}, {-1024, 1024}, {1024, 1024}}
	d := r8OpenInput(t, terrain, rules, path, r8Process(t, 1), 0x40, "R14水作者独立输入")
	points := make([][7]byte, 289)
	for i := range points {
		copy(points[i][:], terrain.Points[i*7:])
	}
	native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(d.rawTerrain), Width: 17, Height: 17, GroundCount: uint32(len(terrain.GroundIDs)), CenterX: -1024, CenterY: -1024, DiskPoints: points, Limits: water.NativePointLimits{512 << 20, 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.BindNativePoints(d.id, d.revision, native); e != nil {
		t.Fatal(e)
	}
	r14BindWaterDoc(t, d, 3)
	return d
}
func waterBegin(t testing.TB, d *Document, id string, tool BrushTool) {
	t.Helper()
	_, e := d.BeginBrush(command(d, id+"-begin"), BrushBegin{StrokeID: id, Tool: tool, Size: 2, Shape: BrushSquare, RulesID: d.brushRules.ID, Water: &WaterBrush{CliffID: [4]byte{'C', 'L', 'd', 'i'}}})
	if e != nil {
		t.Fatal(e)
	}
}
func r14BindWaterDoc(t testing.TB, d *Document, count int, displayGround ...[4]byte) {
	t.Helper()
	w, h := uint32(d.terrain.Width), uint32(d.terrain.Height)
	points := make([][7]byte, w*h)
	for i := range points {
		points[i] = d.pointValue(i)
	}
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{0x10, 1}})
	if e != nil {
		t.Fatal(e)
	}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: w, Height: h, AuthorOrigin: cliff.Vec2{d.terrain.CenterX, d.terrain.CenterY}})
	if e != nil {
		t.Fatal(e)
	}
	snap := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: d.id, SourceSHA: sha256.Sum256(d.rawTerrain), Revision: d.revision}, Ground: height.Ground(), View: water.GroundView{Width: w, Height: h, Points: points, Native: d.nativePoints, Deformation: water.GroundDeformationInactive}}
	var ground, types []cliff.FourCC
	for _, id := range d.terrain.GroundIDs {
		ground = append(ground, id)
	}
	for _, id := range d.terrain.CliffIDs {
		types = append(types, id)
	}
	input := cliff.SelectionInput{Layout: layout, Snapshot: snap, GroundIDs: ground, CliffIDs: types, Profile: cliff.KKWEEditorPreviewProfile(), Limits: cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}, SpecialRuntime: d.pathing.rules.SpecialRuntime}
	if input.SpecialRuntime != nil {
		for _, id := range input.SpecialRuntime.ActiveTypes() {
			input.SpecialModels = append(input.SpecialModels, special.ModelRule{TypeID: id, File: "fixture", NumVar: 1, FileSourceKey: special.Key{1}, NumVarSourceKey: special.Key{2}})
		}
	}
	plan, e := cliff.PlanLogicalSelection(input)
	if e != nil {
		t.Fatal(e)
	}
	rows := make([]cliff.CliffTypeRow, len(types))
	for i, id := range types {
		rows[i] = cliff.CliffTypeRow{PaletteIndex: uint32(i), ID: id, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: ground[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}}
	}
	if len(displayGround) > 0 {
		for i := range rows {
			rows[i].GroundTile = cliff.CliffTileField{Kind: cliff.CliffTileID, ID: cliff.FourCC(displayGround[0])}
		}
	}
	present := func(path string) bool {
		at := len(path) - 5
		n, e := strconv.Atoi(path[at : at+1])
		return e == nil && n < count && strings.HasSuffix(path, ".mdl")
	}
	sel, e := cliff.BeginSelection(plan, rows)
	if e != nil {
		t.Fatal(e)
	}
	for sel.Selection == nil {
		p := sel.Probes[0]
		sel, e = cliff.AdvanceSelection(sel.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: present(p.Path)}})
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := mdx.CompileTerrainSource([]byte(r10SourceText), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	resources := func(requests []cliff.ModelRequest) cliff.Resources {
		r := cliff.Resources{NormalLineTexture: cliff.TextureObjectKey{0x11}}
		for _, m := range requests {
			r.Models = append(r.Models, cliff.ModelResource{ID: m.ID, Source: source})
			r.Textures = append(r.Textures, cliff.TextureBinding{Model: m.ID, TextureID: 0, Object: cliff.TextureObjectKey{1}})
		}
		return r
	}
	initial, e := cliff.CompileCold(cliff.ColdInput{Layout: layout, Snapshot: snap, Selection: sel.Selection, Resources: resources(sel.Selection.ModelRequests()), Limits: input.Limits})
	if e != nil {
		t.Fatal(e)
	}
	cp, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{UniverseKey: cliff.Key{0x14, 1}, Initial: input, InitialSelection: sel.Selection, Height: height, SourceKey: cliff.Key{0x10, 2}})
	if e != nil {
		t.Fatal(e)
	}
	step, e := cliff.BeginTopologyCatalog(cp, rows)
	if e != nil {
		t.Fatal(e)
	}
	for step.Selection == nil {
		p := step.Probes[0]
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: present(p.Path)})
		if e != nil {
			t.Fatal(e)
		}
	}
	materials := r11Universe(t, d)
	pool := make([]cliff.FourCC, 0, len(materials.rows))
	for _, row := range materials.rows {
		pool = append(pool, cliff.FourCC(row.ID))
	}
	cat, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: cliff.Key{0x14, 1}, Resources: resources(step.Selection.ModelRequests()), GroundIDs: pool, SourceKey: cliff.Key{0x10, 3}, OwnedBytes: 8 << 20})
	if e != nil {
		t.Fatal(e)
	}
	layers, e := special.CompileLayerState(special.LayerInput{Definition: input.SpecialRuntime, Width: w, Height: h, Point: func(q uint32) ([7]byte, error) { return points[q], nil }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 64 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	initial, e = cliff.BindTopology(initial, cliff.TopologyBindInput{Catalog: cat, Layers: layers, Snapshot: snap, Limits: input.Limits})
	if e != nil {
		t.Fatal(e)
	}
	bd, e := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: blight.Key{7}, Extended: true})
	if e != nil {
		t.Fatal(e)
	}
	bs, e := blight.CompileLogicalCold(blight.ColdInput{Definition: bd, Ground: snap, Surface: initial, Limits: blight.Limits{MaxPoints: uint64(w) * uint64(h), MaxQuads: uint64(w-1) * uint64(h-1), MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.BindTerrainRuntime(TerrainRuntimeBinding{DocID: d.id, Revision: d.revision, Catalog: cat, Surface: initial, Blight: bs, CliffRules: CliffBrushRules{CatalogKey: cat.Info().Key, Height: height, SourceKey: [32]byte{0x10, 4}}, Limits: TerrainRuntimeLimits{512 << 20, 512 << 20, 1 << 24, 32 << 20}, Materials: materials, ScheduleEnabled: true, Water: &TerrainWaterBinding{CatalogKey: [32]byte{0x14, 2}, DefinitionKey: [32]byte{0x14, 3}, SourceKey: [32]byte{0x14, 4}, HeightOffset: -0.1, DeepLevel: 64, InitiallyCreated: false, NativePoints: d.nativePoints}}); e != nil {
		t.Fatal(e)
	}
}

func TestR14WaterThreeCachesStagesAndNativeReference(t *testing.T) {
	for _, tool := range []BrushTool{BrushShallow, BrushDeep} {
		t.Run(string(tool), func(t *testing.T) {
			d := waterDoc(t)
			old := d.nativePoints
			before, _ := d.InitialScene()
			waterBegin(t, d, "water", tool)
			meta := command(d, "water-stamp")
			req := BrushStamp{StrokeID: "water", Sequence: 1, World: pointWorld(d, 8, 8)}
			r, e := d.StampBrush(meta, req)
			if e != nil {
				t.Fatal(e)
			}
			p := r.Change.Terrain
			if p == nil || p.StageCount() != 3 || p.Info().Kind != TerrainPlanWater || r.Change.Revision != 2 || p.Info().AfterOrder-p.Info().BeforeOrder != 3 || p.Info().RandomDraws != 81 {
				t.Fatalf("三段/单rev/81次随机正文不符：%+v", p.Info())
			}
			wi, ok := p.WaterInfo()
			if !ok || wi.BeforeCreated || !wi.AfterCreated || wi.Origin != TerrainWaterOriginDeepShallow {
				t.Fatal("真实ensure事件丢失", wi)
			}
			first, _ := p.Stage(0)
			for i := 0; i < 289; i++ {
				q, e := first.NativeAfter().AuthorPoint(uint32(i))
				if e != nil {
					t.Fatal(e)
				}
				want := [7]byte{0, 32, 0, 32, 0, 7, 2}
				x, y := i%17, i/17
				if x >= 7 && x <= 9 && y >= 7 && y <= 9 {
					want[4] = 0x40
				}
				if q != want {
					t.Fatalf("独立水正文slot%d %v want%v", i, q, want)
				}
			}
			for i := 0; i < 289; i++ {
				q, e := p.NativeAfter().AuthorPoint(uint32(i))
				if e != nil {
					t.Fatal(e)
				}
				x, y := i%17, i/17
				want := [7]byte{0, 32, 0, 32, 0, 7, 2}
				if x >= 7 && x <= 9 && y >= 7 && y <= 9 {
					want[4] = 0x40
					want[6] = 1
					if tool == BrushDeep {
						want[6] = 0
					}
				}
				if x >= 6 && x <= 10 && y >= 6 && y <= 10 {
					if q[5]>>5 > 2 {
						t.Fatal("原rand合法域错误")
					}
					want[5] = q[5]
				}
				if q != want {
					t.Fatalf("独立完整非随机7B slot%d %v want%v", i, q, want)
				}
			}
			replay, e := d.StampBrush(meta, req)
			if e != nil || !replay.Change.Replayed || replay.Change.Terrain != nil || replay.Change.Native != nil || replay.NextSequence != 2 {
				t.Fatal("memo重放重复派生")
			}
			if p.NativeBefore() != old || !bytes.Equal(before.Terrain.Points, d.rawTerrain[d.pointOffset:d.pointOffset+289*7]) {
				t.Fatal("旧根/原字节污染")
			}
		})
	}
}
func TestR14WaterHistoryAtomicCreatedAndSave(t *testing.T) {
	d := waterDoc(t)
	waterBegin(t, d, "water", BrushShallow)
	r := stampOK(t, d, "water", 1, 8, 8)
	after := d.nativePoints
	endOK(t, d, "water", 1, false)
	entry := d.history[d.cursor-1]
	if len(entry.native) == 0 {
		t.Fatal("水历史未封存物理记录")
	}
	records := make(map[uint32]water.NativePointWrite, len(entry.native))
	for _, w := range entry.native {
		got, e := after.Record(w.TargetSlot)
		if e != nil || got != w.After {
			t.Fatal("历史未封存真实28B后态", w.TargetSlot, e)
		}
		records[w.TargetSlot] = w
	}
	r11Maintain(t, d)
	maintained := d.nativePoints
	if maintained.AuthorKey() != after.AuthorKey() || maintained.Info().Key == after.Info().Key {
		t.Fatal("维护未分开作者键与normal运行键")
	}
	outsideNormals := 0
	for slot := uint32(0); slot < 289; slot++ {
		before, e := after.Record(slot)
		if e != nil {
			t.Fatal(e)
		}
		current, e := maintained.Record(slot)
		if e != nil {
			t.Fatal(e)
		}
		if before != current {
			// 原571F70只在此维护生产+10/+14/+18；不能把其余28B差异冒normal。
			projected := before
			for word := 4; word <= 6; word++ {
				projected.Words[word], projected.KnownMask[word] = current.Words[word], current.KnownMask[word]
			}
			if projected != current {
				t.Fatal("维护改动了normal以外的物理记录", slot)
			}
			if _, ok := records[slot]; !ok {
				outsideNormals++
			}
		}
	}
	flat, e := maintained.Record(0)
	if e != nil || flat.Words[4] != 0 || flat.Words[5] != 0 || flat.Words[6] != 0x3f800000 || outsideNormals == 0 {
		t.Fatal("夹具未实际生产历史集外的平地normal", flat, outsideNormals, e)
	}
	checkRecords := func(redo bool) {
		t.Helper()
		for slot := uint32(0); slot < 289; slot++ {
			want, e := maintained.Record(slot)
			if e != nil {
				t.Fatal(e)
			}
			if w, ok := records[slot]; ok {
				want = w.Before
				if redo {
					want = w.After
				}
			}
			got, e := d.nativePoints.Record(slot)
			if e != nil || got != want {
				t.Fatalf("28B历史回放slot%d redo=%v got%+v want%+v err%v", slot, redo, got, want, e)
			}
		}
	}
	u, e := d.Undo(command(d, "undo-water"))
	if e != nil {
		t.Fatal(e)
	}
	wi, ok := u.Terrain.WaterInfo()
	if !ok || !wi.AfterCreated || !u.Terrain.Info().History || u.Terrain.Info().HistorySource != TerrainHistoryWater || u.Native == nil {
		t.Fatal("历史身份/暖Created丢失")
	}
	for _, p := range r.Change.Points {
		got, e := d.pointKnown(p.Y*17 + p.X)
		if e != nil || got != p.Before {
			t.Fatal("28B撤销错误", e)
		}
	}
	checkRecords(false)
	undone := d.nativePoints
	if u.Native.Before() != maintained || u.Native.After() != undone || u.Terrain.NativeAfter() != undone || u.Terrain.Info().RandomDraws != 0 {
		t.Fatal("撤销未携同真实Native前后根或重新抽词")
	}
	redone, e := d.Redo(command(d, "redo-water"))
	if e != nil {
		t.Fatal(e)
	}
	checkRecords(true)
	if redone.Native == nil || redone.Native.Before() != undone || redone.Native.After() != d.nativePoints || redone.Terrain.NativeAfter() != d.nativePoints || redone.Terrain.Info().RandomDraws != 0 || d.nativePoints.AuthorKey() != after.AuthorKey() || d.nativePoints.Info().Key == after.Info().Key {
		t.Fatal("重做未恢复作者/真实记录集，或错误倒写历史集外normal")
	}
	if still, e := maintained.Record(0); e != nil || still != flat {
		t.Fatal("回放写穿维护旧根", e)
	}
	saved, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	w := saved.writes["war3map.w3e"]
	parsed, _, e := parseTerrainEnvelope(w)
	if e != nil || parsed.Points[7*(8*17+8)+4]&0x40 == 0 {
		t.Fatal("水旗未真实序列化", e)
	}
	d2 := waterDoc(t)
	waterBegin(t, d2, "reject", BrushDeep)
	before := d2.nativePoints
	state := d2.State()
	d2.terrainPolicy = func(TerrainIntent) error { return ErrUnsupported }
	if _, e = d2.StampBrush(command(d2, "reject-stamp"), BrushStamp{StrokeID: "reject", Sequence: 1, World: pointWorld(d2, 8, 8)}); !errors.Is(e, ErrUnsupported) || d2.nativePoints != before || d2.State() != state {
		t.Fatal("资格拒绝发布半段", e)
	}
}

func TestR14NativeNormalMaintenancePreservesAuthorAndOldRoots(t *testing.T) {
	d := waterDoc(t)
	old := d.nativePoints
	oldSurface := d.terrainRuntime.surface
	oldBlight := d.terrainRuntime.blight
	rev := d.revision
	beforeAuthor := oldSurface.AuthorKey()
	m := r11Maintain(t, d)
	p := m.Terrain
	if p == nil || d.revision != rev || p.Info().AuthorChanged || p.Info().BeforeAuthorKey != beforeAuthor || p.Info().AfterAuthorKey != beforeAuthor || p.NativeBefore() != old || p.NativeAfter() == old || d.nativePoints != p.NativeAfter() {
		t.Fatal("normal维护丢根或伪造作者版本")
	}
	r, e := d.nativePoints.Record(8*17 + 8)
	if e != nil || r.Words[6] != 0x3f800000 {
		t.Fatal("实际571F70未更新物理normal", r, e)
	}
	for slot := uint32(0); slot < 289; slot++ {
		current, e := d.nativePoints.Record(slot)
		if e != nil || current.Words[4] != 0 || current.Words[5] != 0 || current.Words[6] != 0x3f800000 {
			t.Fatal("多块维护未保此前平地normal", slot, current, e)
		}
		before, e := old.Record(slot)
		if e != nil || before.Words[4] != 0 || before.Words[5] != 0 || before.Words[6] != 0 {
			t.Fatal("连续维护写穿旧Native根", slot, before, e)
		}
	}
	r, e = old.Record(8*17 + 8)
	if e != nil || r.Words[6] != 0 || oldSurface.NativePoints() != old {
		t.Fatal("旧CP/作者根被normal生产写穿")
	}
	view := water.GroundView{Width: 17, Height: 17, Native: p.NativeAfter(), Deformation: water.GroundDeformationInactive}
	if e = p.Validate(oldSurface, oldBlight, cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: oldSurface.Info().GroundStamp, Ground: d.brushRules.Cliff.Height.Ground(), View: view}, Next: p.AfterSurface().Info().GroundStamp, Limits: cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}}, oldSurface.TopologyCatalogKey()); e != nil {
		t.Fatal("normal-only实际Plan不获完整前驱验证", e)
	}
}

func TestR14WaterHistoryThenDeferredHeightNativeMaintenance(t *testing.T) {
	// 事前放开浅层绝对下界，原135仍开启；不能把默认MinHeight=-128夹具的raw0底限当Lower。
	d := waterDoc(t, -1024)
	r11Maintain(t, d)
	for _, s := range []struct {
		id   string
		tool BrushTool
		x    int
	}{{"shallow-root", BrushShallow, 4}, {"deep-root", BrushDeep, 12}} {
		waterBegin(t, d, s.id, s.tool)
		stampOK(t, d, s.id, 1, s.x, 8)
		endOK(t, d, s.id, 1, false)
		r11Maintain(t, d)
	}
	for _, step := range []struct {
		id   string
		redo bool
	}{{"undo-deep-root", false}, {"undo-shallow-root", false}, {"redo-shallow-root", true}, {"redo-deep-root", true}} {
		var e error
		if step.redo {
			_, e = d.Redo(command(d, step.id))
		} else {
			_, e = d.Undo(command(d, step.id))
		}
		if e != nil {
			t.Fatal(e)
		}
		r11Maintain(t, d)
	}
	beforeSurface, beforeBlight, beforeNative := d.terrainRuntime.surface, d.terrainRuntime.blight, d.nativePoints
	beforePoint, e := beforeSurface.Point(8*17 + 4)
	if e != nil {
		t.Fatal(e)
	}
	beforeKey := beforeSurface.Info().Key
	beginOK(t, d, "lower-root", BrushLower, 1)
	lower := stampOK(t, d, "lower-root", 1, 4, 8)
	p := lower.Change.Terrain
	if lower.Change.Noop || len(lower.Change.Points) != 1 || lower.Change.Points[0].After[0] != 230 || lower.Change.Points[0].After[1] != 31 || p == nil || p.NativeBefore() != beforeNative || p.NativeAfter() != d.nativePoints || p.AfterSurface().NativePoints() != p.NativeAfter() || len(p.SurfacePatch().PointNormals) != 0 || len(p.SurfacePatch().Touched) != 0 {
		t.Fatal("原size1 Lower或递延作者/Native终点不符")
	}
	authorNative := d.nativePoints
	for slot := uint32(0); slot < 289; slot++ {
		old, e := beforeNative.Record(slot)
		if e != nil {
			t.Fatal(e)
		}
		next, e := authorNative.Record(slot)
		if e != nil {
			t.Fatal(e)
		}
		for word := 4; word <= 6; word++ {
			if old.Words[word] != next.Words[word] || old.KnownMask[word] != next.KnownMask[word] {
				t.Fatal("递延作者提前生产normal", slot, word)
			}
		}
	}
	authorPoint, e := p.AfterSurface().Point(8*17 + 4)
	if e != nil || authorPoint.Position != beforePoint.Position {
		t.Fatal("递延作者提前改写已发布地表", e)
	}
	validate := func(plan *TerrainPlan, before *cliff.State, blightBefore *blight.State) error {
		t.Helper()
		view := water.GroundView{Width: 17, Height: 17, Native: plan.NativeAfter(), Deformation: water.GroundDeformationInactive}
		return plan.Validate(before, blightBefore, cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: before.Info().GroundStamp, Ground: d.brushRules.Cliff.Height.Ground(), View: view}, Next: plan.AfterSurface().Info().GroundStamp, Changes: plan.PointChanges(), Limits: cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}}, before.TopologyCatalogKey())
	}
	if e := validate(p, beforeSurface, beforeBlight); e != nil {
		t.Fatal("真实Lower同体计划被拒", e)
	}
	for _, wrong := range []*water.NativePointView{beforeNative, nil} {
		bad := *p
		bad.nativeAfter = wrong
		if e := validate(&bad, beforeSurface, beforeBlight); !errors.Is(e, ErrInvalidEdit) {
			t.Fatal("消费者未拒错配Native终点", e)
		}
		if e := d.sealTerrainBudget(&bad); !errors.Is(e, ErrInvalidEdit) {
			t.Fatal("候选封存未拒错配Native终点", e)
		}
	}
	authorSurface, authorBlight, rev := d.terrainRuntime.surface, d.terrainRuntime.blight, d.revision
	maintained := r11Maintain(t, d)
	m := maintained.Terrain
	if m == nil || d.revision != rev || m.Info().AuthorChanged || m.NativeBefore() != authorNative || m.NativeAfter() != d.nativePoints || m.AfterSurface().NativePoints() != m.NativeAfter() || m.NativeAfter().AuthorKey() != authorNative.AuthorKey() || m.NativeAfter().Info().Key == authorNative.Info().Key {
		t.Fatal("后继实际PN未以同版同根发布")
	}
	if e := validate(m, authorSurface, authorBlight); e != nil {
		t.Fatal("真实后继维护重现Native首尾拒绝", e)
	}
	if beforeSurface.Info().Key != beforeKey || beforeSurface.NativePoints() != beforeNative || authorSurface.NativePoints() != authorNative {
		t.Fatal("维护写穿旧CP或作者根")
	}
	if held, e := beforeSurface.Point(8*17 + 4); e != nil || held != beforePoint {
		t.Fatal("维护写穿旧发布点", e)
	}
	endOK(t, d, "lower-root", 1, false)
}

func TestR14NativeSaveUnknownAndKnownLocalEdit(t *testing.T) {
	d := waterDoc(t)
	old := d.nativePoints
	r, e := old.Record(8*17 + 8)
	if e != nil {
		t.Fatal(e)
	}
	after := r
	after.KnownMask[3] &^= 0xffff
	p, e := old.Apply([]water.NativePointWrite{{SourceSlot: r.Slot, TargetSlot: r.Slot, Before: r, After: after}}, d.nativeLimits())
	if e != nil {
		t.Fatal(e)
	}
	d.nativePoints = p.Next
	d.nativeOriginalAuthorKey = p.Next.AuthorKey()
	d.nativeSavedAuthorKey = d.nativeOriginalAuthorKey
	if _, e = d.serialize(); e != nil {
		t.Fatal("无W3E重写应保原成员", e)
	}
	r0, e := d.nativePoints.Record(0)
	if e != nil {
		t.Fatal(e)
	}
	next0 := r0
	next0.Words[0]++
	candidate, e := d.nativePoints.Apply([]water.NativePointWrite{{SourceSlot: 0, TargetSlot: 0, Before: r0, After: next0}}, d.nativeLimits())
	if e != nil {
		t.Fatal(e)
	}
	d.nativePoints = candidate.Next
	if _, e = d.serialize(); !errors.Is(e, water.ErrNativePointUnknown) {
		t.Fatal("保存缺required字段未拒绝", e)
	}
	d.originalDiff = 0
	d.nativePoints = old
	d.nativeOriginalAuthorKey = old.AuthorKey()
	d.nativeSavedAuthorKey = d.nativeOriginalAuthorKey
}

// 5F0990/57E6F0独立标量边界，直接核原完整cliff尾使用的同一个核。
func TestR14CliffWaterRepairWetMinimumAnd135(t *testing.T) {
	d := waterDoc(t)
	a := d.newCliffAuthor(nil, -1, d.nativePoints)
	a.waterCreated = true
	set := func(x, y int, layer byte, raw uint16, flag bool) {
		q := a.point(x, y)
		q[6] = layer
		q[2], q[3] = byte(raw), byte(raw>>8)
		q[4] &^= 0x40
		if flag {
			q[4] |= 0x40
		}
		if e := a.p.setValue(y*17+x, q); e != nil {
			t.Fatal(e)
		}
	}
	set(8, 8, 2, 8192, true)
	a.repairWater(8, 8)
	if a.point(8, 8)[4]&0x40 != 0 {
		t.Fatal("created水Z<Ground未清旗")
	}
	set(8, 8, 2, 8448, true)
	a.repairWater(9, 8)
	q := a.point(9, 8)
	if q[4]&0x40 != 0 || q[2] != 0 || q[3]&63 != 33 || q[6]&15 != 3 || a.stamps[8*17+9] != 1 {
		t.Fatal("首邻复制不得置旗、严格水高+1/stamp不符", q)
	}
	set(8, 8, 5, 9216, true)
	if got := a.wetMinimum(8, 8); got != 2 {
		t.Fatal("原FST水高/ftol+2湿层下限", got)
	}
	d.brushRules.EnforceWaterLimits = false
	before := a.point(9, 8)
	a.repairWater(9, 8)
	if a.point(9, 8) != before || a.wetMinimum(8, 8) != 0 {
		t.Fatal("135 off仍执行修水或湿层约束")
	}
	d.brushRules.EnforceWaterLimits = true
	a.waterCreated = false
	set(2, 2, 2, 8192, true)
	a.repairWater(2, 2)
	if a.point(2, 2)[4]&0x40 == 0 {
		t.Fatal("count0不得执行首类型height清旗")
	}
	if a.err != nil || a.p.err != nil {
		t.Fatal(a.err, a.p.err)
	}
}

func TestR14WaterShiftIgnoredStickyAnchorAndEdge(t *testing.T) {
	a, b := waterDoc(t), waterDoc(t)
	waterBegin(t, a, "a", BrushShallow)
	waterBegin(t, b, "b", BrushShallow)
	ra, e := a.StampBrush(command(a, "a1"), BrushStamp{StrokeID: "a", Sequence: 1, World: pointWorld(a, 8, 8)})
	if e != nil {
		t.Fatal(e)
	}
	rb, e := b.StampBrush(command(b, "b1"), BrushStamp{StrokeID: "b", Sequence: 1, World: pointWorld(b, 8, 8), Shift: true})
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 289; i++ {
		qa, _ := ra.Change.Terrain.NativeAfter().AuthorPoint(uint32(i))
		qb, _ := rb.Change.Terrain.NativeAfter().AuthorPoint(uint32(i))
		if qa != qb {
			t.Fatal("深浅水Shift产生自造语义", i)
		}
	}
	anchor := a.stroke.waterAnchor
	stampOK(t, a, "a", 2, 12, 8)
	if a.stroke.waterAnchor != anchor {
		t.Fatal("后续stamp重采三缓存")
	}
	edge := waterDoc(t)
	waterBegin(t, edge, "edge", BrushDeep)
	r := stampOK(t, edge, "edge", 1, 0, 0)
	if r.Change.Terrain.Info().RandomDraws != 25 {
		t.Fatal("边沿NULL不得耗随机", r.Change.Terrain.Info().RandomDraws)
	}
}
