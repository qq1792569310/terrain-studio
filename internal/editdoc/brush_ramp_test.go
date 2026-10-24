package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

// 所有expected直接读取施工前冻结字面值；夹具只物化输入。
func r11Reference(t testing.TB) map[string]json.RawMessage {
	t.Helper()
	raw, e := os.ReadFile("testdata/r11_ramp_reference.json")
	if e != nil {
		t.Fatal(e)
	}
	var v map[string]json.RawMessage
	if e = json.Unmarshal(raw, &v); e != nil {
		t.Fatal(e)
	}
	return v
}
func r11Hex(t testing.TB, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func r11Universe(t testing.TB, d *Document) *MaterialUniverse {
	t.Helper()
	ids := append([][4]byte(nil), d.terrain.GroundIDs...)
	ids = append(ids, [4]byte{'L', 'd', 'r', 'o'}, [4]byte{'N', 'E', 'W', '1'}, [4]byte{'B', 'd', 'r', 't'}, [4]byte{'B', 'd', 'r', 'h'})
	seen := map[[4]byte]bool{}
	var rows []GroundMaterialRule
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		rows = append(rows, GroundMaterialRule{ID: id, Buildable: 1, Walkable: 1, Flyable: 1, BlightPriority: 2, SourceKey: [32]byte{1}, ObjectKey: [32]byte{2}, TextureKey: [32]byte{3}, ProfileKey: [32]byte{4}})
	}
	u, e := NewMaterialUniverse(MaterialUniverseInput{RulesID: d.brushRules.ID, SourceKey: [32]byte{9}, Rows: rows, MaxOwnedBytes: 16 << 20})
	if e != nil {
		t.Fatal(e)
	}
	return u
}
func r11Open(t testing.TB, raw []byte, palette [][4]byte, mixed bool, displayGround ...[4]byte) *Document {
	t.Helper()
	terrain, rules, path := r8Input(17, 17, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.Custom = 1
	terrain.GroundIDs = append([][4]byte(nil), palette...)
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	terrain.Points = bytes.Clone(raw)
	rules.TextureWeights = [18]int32{1, 2}
	rules.Blight.Ground = nil
	path.Ground = nil
	for _, id := range palette {
		rules.Blight.Ground = append(rules.Blight.Ground, BlightGroundRule{ID: id, Present: true, Priority: 2})
		path.Ground = append(path.Ground, GroundPathingRule{id, 1, 1, 1})
	}
	path.Water = WaterPathingRule{Present: true, Height: 0, DeepLevelPathing: 16}
	tail, e := doo.BuildSpecial(nil)
	if e != nil {
		t.Fatal(e)
	}
	if mixed {
		tail = append([]byte(""), []byte{0, 0, 0, 0, 1, 0, 0, 0, 'Y', 'C', 'x', '1', 0xef, 0xbe, 0xad, 0xde, 2, 0, 0, 0, 3, 0, 0, 0}...)
	}
	body, e := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if e != nil {
		t.Fatal(e)
	}
	d, e := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: "R11独立输入", BrushRules: rules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(64, 64, bytes.Repeat([]byte{0x40}, 4096))}}
	if mixed {
		height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{1}})
		if e != nil {
			t.Fatal(e)
		}
		points := make([][7]byte, 289)
		for i := range points {
			copy(points[i][:], raw[i*7:])
		}
		rgba := make([]byte, 8*8*4)
		for i := 0; i < len(rgba); i += 4 {
			rgba[i+2] = 255
		}
		definition, e := special.Compile(special.Input{Identity: special.Identity{DocumentID: d.id, W3ESHA: special.Key(sha256.Sum256(d.rawTerrain)), DOOTailSHA: special.Key(sha256.Sum256(d.dooSpecial)), Width: 17, Height: 17}, CapturedRevision: d.revision, Points: points, Height: height, Records: []special.RawRecord{{TypeID: special.FourCC{'Y', 'C', 'x', '1'}, DiskValue: 0xdeadbeef, X: 2, Y: 3}}, Footprints: []special.FootprintInput{{Kind: special.PathTexImage, FieldSourceKey: special.Key{2}, ImageSourceKey: special.Key{3}, EncodedSHA: special.Key{4}, Width: 8, Height: 8, RGBA: rgba}}, Limits: special.Limits{MaxRecords: 64, MaxImagePixels: 1 << 20, MaxValidationPoints: 1 << 20, MaxOwnedBytes: 32 << 20}})
		if e != nil {
			t.Fatal(e)
		}
		path.SpecialRuntime = definition
		records, e := doo.ParseSpecial(d.dooSpecial)
		if e != nil {
			t.Fatal(e)
		}
		// 身份行保原DOO顺序；footprint仍由SpecialRuntime消费，不混入legacy Image。
		for _, record := range records {
			path.TerrainDoodads = append(path.TerrainDoodads, TerrainDoodadPathingRule{TypeID: record.TypeID, Variation: record.Variation, X: record.X, Y: record.Y})
		}
	}
	path.DocID, path.Revision = d.id, d.revision
	r2Bind(t, d, path)
	r11BindDoc(t, d, 1, displayGround...)
	return d
}
func r11Begin(t testing.TB, d *Document, id string, b RampBrush) {
	t.Helper()
	request := BrushBegin{StrokeID: id, Tool: BrushRamp, RulesID: d.brushRules.ID, Ramp: &b}
	if b.Entry == RampComposite && b.Material.Kind == RampGround {
		g, e := d.terrainRuntime.materials.Grant(d.id, d.terrainRuntime.surface.PaletteKey(), *b.Material.GroundID)
		if e != nil {
			t.Fatal(e)
		}
		request.MaterialGrant = g
	}
	if _, e := d.BeginBrush(command(d, id+"-begin"), request); e != nil {
		t.Fatal(e)
	}
}
func r11Keep() RampBrush {
	return RampBrush{Entry: RampComposite, Material: &RampMaterial{Kind: RampKeep}}
}
func r11Ground(id [4]byte, v int32) RampBrush {
	return RampBrush{Entry: RampComposite, Material: &RampMaterial{Kind: RampGround, GroundID: &id, Variation: &v}}
}
func r11Stamp(t testing.TB, d *Document, id string, seq uint64, world [2]float64, shift bool) BrushReceipt {
	t.Helper()
	v, e := d.StampBrush(command(d, fmt.Sprintf("%s-%d", id, seq)), BrushStamp{StrokeID: id, Sequence: seq, World: world, Shift: shift})
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func r11AllCamera(d *Document) cliff.ScheduleCamera {
	c := cliff.ScheduleCamera{ProfileKey: cliff.Key{1}, SourceKey: cliff.Key{2}, Width: 1280, Height: 780, Rect: [4]float32{-4096, -4096, 8192, 8192}}
	for i := range c.Planes {
		c.Planes[i][3] = -1
	}
	return c
}
func r11Maintain(t testing.TB, d *Document) ChangeSet {
	t.Helper()
	s := d.terrainRuntime.surface
	summary := s.ScheduleInfo()
	in := cliff.ScheduleInput{DocID: d.id, AuthorRevision: d.revision, BeforeOrder: summary.Order, AfterOrder: summary.Order + 1, Tick: summary.Tick, BeforeSurfaceKey: s.Info().Key, BeforeScheduleKey: summary.Key, CurrentPaletteKey: s.PaletteKey(), LayoutKey: s.Layout().Info().Key, Camera: r11AllCamera(d), Policy: cliff.SchedulePolicy{Key: cliff.Key{3}, BootstrapKey: summary.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
	v, e := d.PlanMaintenance(command(d, "maintenance"), in)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func r11BindDoc(t testing.TB, d *Document, count int, displayGround ...[4]byte) {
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
	snap := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: d.id, SourceSHA: sha256.Sum256(d.rawTerrain), Revision: d.revision}, Ground: height.Ground(), View: water.GroundView{Width: w, Height: h, Points: points, Deformation: water.GroundDeformationInactive}}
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
	cp, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{Initial: input, InitialSelection: sel.Selection, Height: height, SourceKey: cliff.Key{0x10, 2}})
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
	cat, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{Resources: resources(step.Selection.ModelRequests()), GroundIDs: pool, SourceKey: cliff.Key{0x10, 3}, OwnedBytes: 8 << 20})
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
	if e = d.BindTerrainRuntime(TerrainRuntimeBinding{DocID: d.id, Revision: d.revision, Catalog: cat, Surface: initial, Blight: bs, CliffRules: CliffBrushRules{CatalogKey: cat.Info().Key, Height: height, SourceKey: [32]byte{0x10, 4}}, Limits: TerrainRuntimeLimits{512 << 20, 512 << 20, 1 << 24, 32 << 20}, Materials: materials, ScheduleEnabled: true}); e != nil {
		t.Fatal(e)
	}
}

func TestR11RampAdmissionRollbackAndSharedRandom(t *testing.T) {
	r11MaterialReferences(t)
	var refs struct {
		Failure struct {
			BeforeHex             string
			NativeValidationOrder struct{ DirtyPhysicalOrder []cliff.ChunkID }
		}
	}
	if e := json.Unmarshal(r11Reference(t)["author"], &refs); e != nil {
		t.Fatal(e)
	}
	d := r11Open(t, r11Hex(t, refs.Failure.BeforeHex), [][4]byte{{'L', 'd', 'r', 't'}}, false)
	r11Maintain(t, d)
	before := d.terrainRuntime.surface
	phase := r8PeekRandom(t, d.random)
	r11Begin(t, d, "failure", r11Ground([4]byte{'N', 'E', 'W', '1'}, 7))
	v := r11Stamp(t, d, "failure", 1, [2]float64{544, 544}, false)
	if !v.Change.Noop || len(v.Change.Points) != 0 || v.Change.Terrain == nil || !v.Change.Terrain.Info().NativeMaintenance || v.Change.Terrain.Info().RandomDraws != 0 || d.revision != 1 || r8PeekRandom(t, d.random) != phase || !bytes.Equal(r8Points(t, d), r11Hex(t, refs.Failure.BeforeHex)) {
		t.Fatal("真实暂写失败没有保净空、随机或原点")
	}
	if d.terrainRuntime.surface.Info().Key == before.Info().Key {
		t.Fatal("失败脏状态被净空丢弃")
	}
	for _, id := range refs.Failure.NativeValidationOrder.DirtyPhysicalOrder {
		if d.terrainRuntime.surface.ScheduleChunks()[id].Dirty&0x8000 == 0 {
			t.Fatal("ever-dirty漏块", id)
		}
	}
	endOK(t, d, "failure", 1, false)
	for _, raw := range [][4]byte{{71, 73, 76, 66}, {72, 84, 79, 78}, {82, 84, 79, 78}, {239, 190, 173, 222}} {
		rows := d.terrainRuntime.materials.Rows()
		rows = append(rows, GroundMaterialRule{ID: raw, Buildable: 1, Walkable: 1, Flyable: 1, SourceKey: [32]byte{1}, ObjectKey: [32]byte{2}, TextureKey: [32]byte{3}, ProfileKey: [32]byte{4}})
		u, e := NewMaterialUniverse(MaterialUniverseInput{RulesID: d.brushRules.ID, SourceKey: [32]byte{9}, Rows: rows, MaxOwnedBytes: 16 << 20})
		if e != nil {
			t.Fatal(e)
		}
		d.terrainRuntime.materials = u
		grant, e := u.Grant(d.id, d.terrainRuntime.surface.PaletteKey(), raw)
		if e != nil {
			t.Fatal(e)
		}
		b := r11Ground(raw, 7)
		if _, e := d.BeginBrush(command(d, fmt.Sprintf("reserved-%v", raw)), BrushBegin{StrokeID: "reserved", Tool: BrushRamp, RulesID: d.brushRules.ID, Ramp: &b, MaterialGrant: grant}); e == nil {
			t.Fatal("完整自定义SLK已有ID及真实Grant仍绕过typed哨兵门")
		}

		if ValidateRampBrush(func() *RampBrush { b := r11Ground(raw, 7); return &b }()) == nil {
			t.Fatal("typed普通材质伪装原哨兵", raw)
		}
	}
	if RampGroundReserved([4]byte{'B', 'L', 'I', 'G'}) {
		t.Fatal("ASCII BLIG被误当LE整数哨兵")
	}
	var main struct {
		States map[string]struct{ PointsHex string }
	}
	json.Unmarshal(r11Reference(t)["main"], &main)
	a := r11Open(t, r11Hex(t, main.States["before"].PointsHex), [][4]byte{{'L', 'd', 'r', 't'}}, true)
	r11Begin(t, a, "native", RampBrush{Entry: RampNative})
	meta := command(a, "native-stamp")
	req := BrushStamp{StrokeID: "native", Sequence: 1, World: [2]float64{544, 544}}
	first, e := a.StampBrush(meta, req)
	if e != nil || first.Change.Terrain.Info().RandomDraws != 3 {
		t.Fatal("native三selected抽数不符", e)
	}
	phase = r8PeekRandom(t, a.random)
	replay, e := a.StampBrush(meta, req)
	if e != nil || !replay.Change.Replayed || r8PeekRandom(t, a.random) != phase {
		t.Fatal("重放又抽随机", e)
	}
}
func r11MaterialReferences(t *testing.T) {
	var base struct{ Cases []struct{ BeforeHex string } }
	json.Unmarshal(r11Reference(t)["author"], &base)
	var materials struct {
		Modes []struct {
			ID, Kind, NativeMaterial, BeforeHex, AfterHex string
			Draws                                         uint64
			Net                                           []struct {
				Index int
				After string
			}
		}
		DegenerateWeights []struct {
			Weights [18]int32
			Draws   uint64
		}
	}
	if e := json.Unmarshal(r11Reference(t)["material"], &materials); e != nil {
		t.Fatal(e)
	}
	for i, mode := range materials.Modes {
		t.Run(fmt.Sprintf("材料%d-%s", i, mode.Kind), func(t *testing.T) {
			before := mode.BeforeHex
			if before == "" {
				before = base.Cases[0].BeforeHex
			}
			raw := r11Hex(t, before)
			ids := [][4]byte{{'G', '0', '0', '0'}}
			b := r11Keep()
			switch mode.Kind {
			case "native-zero":
				b = RampBrush{Entry: RampNative}
			case "ground-existing":
				ids = append(ids, [4]byte{'G', '0', '0', '1'})
				b = r11Ground(ids[1], 7)
			case "nothing":
				b.Material.Kind = RampNothing
			case "unnothing":
				b.Material.Kind = RampUnnothing
			case "blight":
				b.Material.Kind = RampBlight
			}
			d := r11Open(t, raw, ids, false)
			r11Begin(t, d, "material", b)
			r := r11Stamp(t, d, "material", 1, [2]float64{544, 544}, false)
			want := bytes.Clone(raw)
			if mode.AfterHex != "" {
				want = r11Hex(t, mode.AfterHex)
			} else {
				for _, net := range mode.Net {
					copy(want[net.Index*7:], r11Hex(t, net.After))
				}
			}
			if !bytes.Equal(r8Points(t, d), want) || r.Change.Terrain.Info().RandomDraws != mode.Draws {
				t.Fatal("六态材料完整7B或原Draws不符")
			}
			endOK(t, d, "material", 1, false)
		})
	}
	for i, tc := range materials.DegenerateWeights {
		t.Run(fmt.Sprintf("退化权重%d", i), func(t *testing.T) {
			d := r11Open(t, r11Hex(t, base.Cases[0].BeforeHex), [][4]byte{{'L', 'd', 'r', 't'}}, false)
			d.brushRules.TextureWeights = tc.Weights
			r11Begin(t, d, "zero", RampBrush{Entry: RampNative})
			phase := r8PeekRandom(t, d.random)
			r := r11Stamp(t, d, "zero", 1, [2]float64{544, 544}, false)
			if r.Change.Terrain.Info().RandomDraws != tc.Draws || r8PeekRandom(t, d.random) != phase {
				t.Fatal("sum<=1仍抽随机")
			}
			endOK(t, d, "zero", 1, false)
		})
	}
}

func TestR11RampMixedNeighborhoodAndMaintenance(t *testing.T) {
	type state struct {
		PointsHex string
		WPM       struct {
			WPMHex string
		}
	}
	var ref struct{ States map[string]state }
	if e := json.Unmarshal(r11Reference(t)["main"], &ref); e != nil {
		t.Fatal(e)
	}
	d := r11Open(t, r11Hex(t, ref.States["before"].PointsHex), [][4]byte{{'L', 'd', 'r', 't'}}, true)
	r11Maintain(t, d)
	var full struct {
		States map[string]struct{ WPM struct{ WPMHex string } }
	}
	json.Unmarshal(r11Reference(t)["main"], &full)
	if !bytes.Equal(d.pathing.serialize(), r11Hex(t, full.States["before"].WPM.WPMHex)) {
		t.Fatal("before全4096与独立WPM不符")
	}
	r11Begin(t, d, "mixed", r11Keep())
	v := r11Stamp(t, d, "mixed", 1, [2]float64{544, 544}, false)
	if v.Change.Terrain.Info().RandomDraws != 0 || !bytes.Equal(r8Points(t, d), r11Hex(t, ref.States["keep"].PointsHex)) {
		t.Fatal("water/blight/special被干陆门或作者尾改写")
	}
	if v.Change.Terrain.Info().AfterSchedule.VisibleExecutedThroughOrder >= v.Change.Terrain.Info().AfterOrder {
		t.Fatal("作者未维护已冒可见覆盖")
	}
	if !bytes.Equal(d.pathing.serialize(), r11Hex(t, full.States["keep"].WPM.WPMHex)) {
		t.Fatal("keep即时尾全WPM不符")
	}
	maint := r11Maintain(t, d)
	if maint.Revision != d.revision || maint.Terrain.Info().AfterSchedule.VisibleExecutedThroughOrder < v.Change.Terrain.Info().AfterOrder {
		t.Fatal("维护未覆盖同scope作者")
	}
	if !bytes.Equal(d.pathing.serialize(), r11Hex(t, full.States["keep"].WPM.WPMHex)) {
		t.Fatal("维护把对象/terrain贡献混丢")
	}
	endOK(t, d, "mixed", 1, false)
	var clear struct {
		Clear struct {
			AfterPointsHex string
			WPM            struct{ WPMHex string }
		}
	}
	json.Unmarshal(r11Reference(t)["clear"], &clear)
	r11Begin(t, d, "clear", r11Keep())
	r11Stamp(t, d, "clear", 1, [2]float64{544, 544}, true)
	endOK(t, d, "clear", 1, false)
	if !bytes.Equal(r8Points(t, d), r11Hex(t, clear.Clear.AfterPointsHex)) || !bytes.Equal(d.pathing.serialize(), r11Hex(t, clear.Clear.WPM.WPMHex)) {
		t.Fatal("clear完整289/4096不符")
	}
	if _, e := d.Undo(command(d, "undo-clear")); e != nil {
		t.Fatal(e)
	}
	r11Maintain(t, d)
	if !bytes.Equal(d.pathing.serialize(), r11Hex(t, full.States["keep"].WPM.WPMHex)) {
		t.Fatal("Undo未经physical bit8恢复keep")
	}
	if _, e := d.Redo(command(d, "redo-clear")); e != nil {
		t.Fatal(e)
	}
	r11Maintain(t, d)
	if !bytes.Equal(d.pathing.serialize(), r11Hex(t, clear.Clear.WPM.WPMHex)) {
		t.Fatal("Redo完整WPM不符")
	}
}
