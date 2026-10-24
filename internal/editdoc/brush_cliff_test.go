package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

const r10SourceText = `Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "fixture.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Geoset { Vertices 4 { {0,0,0},{-128,0,128},{0,128,0},{-128,128,128}, }
Normals 4 { {0,0,1},{0,0,1},{0,0,1},{0,0,1}, }
TVertices 4 { {0,0},{1,0},{0,1},{1,1}, } VertexGroup { 0,0,0,0, }
Faces 1 6 { Triangles { {0,2,1},{1,2,3}, } } Groups 1 1 { Matrices { 0 }, } MaterialID 0, }`

// 真实公开Compile/Bind链；期望另用已冻结7B/整数表，不用这个夹具制造expected。
func r10BindDoc(t testing.TB, d *Document, count int) {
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
	plan, e := cliff.PlanSelection(input)
	if e != nil {
		t.Fatal(e)
	}
	rows := make([]cliff.CliffTypeRow, len(types))
	for i, id := range types {
		rows[i] = cliff.CliffTypeRow{PaletteIndex: uint32(i), ID: id, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: ground[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}}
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
	cat, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{Resources: resources(step.Selection.ModelRequests()), GroundIDs: ground, SourceKey: cliff.Key{0x10, 3}, OwnedBytes: 8 << 20})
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
	bs, e := blight.CompileCold(blight.ColdInput{Definition: bd, Ground: snap, Surface: initial, Limits: blight.Limits{MaxPoints: uint64(w) * uint64(h), MaxQuads: uint64(w-1) * uint64(h-1), MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.BindTerrainRuntime(TerrainRuntimeBinding{DocID: d.id, Revision: d.revision, Catalog: cat, Surface: initial, Blight: bs, CliffRules: CliffBrushRules{CatalogKey: cat.Info().Key, Height: height, SourceKey: [32]byte{0x10, 4}}, Limits: TerrainRuntimeLimits{512 << 20, 512 << 20, 1 << 24, 32 << 20}}); e != nil {
		t.Fatal(e)
	}
}
func r10Fixture(t testing.TB, w, h int, raw uint16, fullN bool, initial ...[]byte) *Document {
	t.Helper()
	terrain, rules, path := r8Input(w, h, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.CenterX, terrain.CenterY = -1024, -1024
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	if fullN {
		terrain.CliffIDs = nil
		for i := 0; i < 16; i++ {
			terrain.CliffIDs = append(terrain.CliffIDs, [4]byte{'C', '0', '0', '0'})
		}
		terrain.CliffIDs = append(terrain.CliffIDs, [4]byte{'C', 'L', 'd', 'i'})
	}
	for i := 0; i < w*h; i++ {
		copy(terrain.Points[i*7:], []byte{byte(raw), byte(raw >> 8), 0, 0, 0, 11, 0xf2})
		if fullN {
			terrain.Points[i*7+6] = 2
		}
	}
	if len(initial) > 0 {
		copy(terrain.Points, initial[0])
	}
	path.Placements = []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}
	rules.MaxSlope = 50
	path.Bounds = [4][2]float32{{-1024, -1024}, {-1024 + float32(w-1)*128, -1024}, {-1024, -1024 + float32(h-1)*128}, {-1024 + float32(w-1)*128, -1024 + float32(h-1)*128}}
	d := r8OpenInput(t, terrain, rules, path, r8Process(t, 1), 0x40, "R10独立作者")
	count := 3
	if fullN {
		count = 1
	}
	r10BindDoc(t, d, count)
	return d
}
func r10Begin(t testing.TB, d *Document, id string, op CliffOperation, size uint8) {
	t.Helper()
	_, e := d.BeginBrush(command(d, id+"-begin"), BrushBegin{StrokeID: id, Tool: BrushCliff, Size: size, Shape: BrushSquare, RulesID: d.brushRules.ID, Cliff: &CliffBrush{CliffID: [4]byte{'C', 'L', 'd', 'i'}, Operation: op}})
	if e != nil {
		t.Fatal(e)
	}
}
func r10Stamp(t testing.TB, d *Document, id string, seq uint64, x, y int) BrushReceipt {
	t.Helper()
	r, e := d.StampBrush(command(d, fmt.Sprintf("%s-%d", id, seq)), BrushStamp{StrokeID: id, Sequence: seq, World: pointWorld(d, x, y)})
	if e != nil {
		t.Fatal(e)
	}
	return r
}

func TestR10CliffFiveOperationsAndSharedRandom(t *testing.T) {
	for op := CliffLowerTwo; op <= CliffRaiseTwo; op++ {
		t.Run(fmt.Sprint(op), func(t *testing.T) {
			d := r10Fixture(t, 17, 17, 8192, false)
			r10Begin(t, d, "op", op, 1)
			r := r10Stamp(t, d, "op", 1, 8, 8)
			if d.pointValue(144)[6]&15 != byte(int(op)) || r.Change.Terrain == nil || r.Change.Terrain.Info().RandomDraws != 9 || r8PeekRandom(t, d.random) != 24464 {
				t.Fatalf("五算子目标/顺序/共享流错误 op%d %+v", op, r.Change)
			}
			held := r10Stamp(t, d, "op", 2, 8, 8)
			if !held.Change.Noop || held.Change.Terrain.Info().RandomDraws != 0 || r8PeekRandom(t, d.random) != 24464 {
				t.Fatal("held未锁首target或重复抽样")
			}
			endOK(t, d, "op", 2, false)
			phase := r8PeekRandom(t, d.random)
			if _, e := d.Undo(command(d, "undo")); e != nil {
				t.Fatal(e)
			}
			if _, e := d.Redo(command(d, "redo")); e != nil {
				t.Fatal(e)
			}
			if r8PeekRandom(t, d.random) != phase {
				t.Fatal("历史重抽随机")
			}
		})
	}
	d := r10Fixture(t, 17, 17, 8192, false)
	r10Begin(t, d, "cliff", CliffRaiseOne, 1)
	r10Stamp(t, d, "cliff", 1, 8, 8)
	endOK(t, d, "cliff", 1, false)
	r8BeginAuto(t, d, "texture")
	texture := r10Stamp(t, d, "texture", 1, 14, 14)
	if texture.Change.Terrain.Info().RandomDraws != 1 {
		t.Fatal("旧texture诊断没有实数真实事务")
	}
	endOK(t, d, "texture", 1, false)
	if r8PeekRandom(t, d.random) != 5705 {
		t.Fatal("纹理没有接同一进程第10抽")
	}
	r8Begin(t, d, "old-blight", 1, BrushSquare)
	paint := r8Stamp(t, d, "old-blight", 1, 14, 14, false)
	endOK(t, d, "old-blight", 1, false)
	if paint.Change.Terrain == nil || paint.Change.Terrain.Info().RandomDraws != 24 {
		t.Fatal("旧荒芜没有发布实际随机计数")
	}

}
func TestR10CliffStrokeAtomicLimitsAndHistory(t *testing.T) {
	for _, stage := range []string{"policy", "steps", "trace", "history", "coordinates", "sequence"} {
		t.Run(stage, func(t *testing.T) {
			d := r10Fixture(t, 17, 17, 8192, false)
			r10Begin(t, d, "atomic", CliffRaiseOne, 1)
			before := d.State()
			raw := r8Points(t, d)
			runtime := d.terrainRuntime.surface
			request := BrushStamp{StrokeID: "atomic", Sequence: 1, World: pointWorld(d, 8, 8)}
			limits := d.terrainRuntime.limits
			policy := d.terrainPolicy
			budget := d.historyLimit
			switch stage {
			case "policy":
				d.terrainPolicy = func(v TerrainIntent) error {
					if v.Terrain != nil {
						return ErrUnsupported
					}
					return nil
				}
			case "steps":
				d.terrainRuntime.limits.MaxWorkSteps = 1
			case "trace":
				d.terrainRuntime.limits.MaxTraceBytes = 1
			case "history":
				d.historyLimit = 31
			case "coordinates":
				request.World[0] = 1e30
			case "sequence":
				request.Sequence = 2
			}
			if _, e := d.StampBrush(command(d, "failed"), request); e == nil {
				t.Fatal("失败夹具没有拒绝")
			}
			if d.State() != before || !bytes.Equal(raw, r8Points(t, d)) || d.terrainRuntime.surface != runtime || r8PeekRandom(t, d.random) != 41 || d.stroke.hasAnchor {
				t.Fatal("失败污染作者/首锚/运行分支/随机")
			}
			d.terrainRuntime.limits, d.terrainPolicy, d.historyLimit = limits, policy, budget
			r10Stamp(t, d, "atomic", 1, 8, 8)
			endOK(t, d, "atomic", 1, false)
			if len(d.history) != 1 {
				t.Fatal("完整手势历史分裂")
			}
		})
	}
	d := r10Fixture(t, 17, 17, 8192, false)
	r10Begin(t, d, "memo", CliffRaiseOne, 1)
	m := command(d, "exact")
	q := BrushStamp{StrokeID: "memo", Sequence: 1, World: pointWorld(d, 8, 8)}
	first, e := d.StampBrush(m, q)
	if e != nil {
		t.Fatal(e)
	}
	again, e := d.StampBrush(m, q)
	if e != nil || !again.Change.Replayed || again.Change.Terrain != nil || len(again.Change.Points) != 0 || first.Change.Terrain == nil || r8PeekRandom(t, d.random) != 24464 {
		t.Fatal("memo持大Plan或重放消费")
	}
}
func TestR10CliffSupportDomainAndNativeTail(t *testing.T) {
	for _, flag := range []byte{0x10, 0x40} {
		d := r10Fixture(t, 17, 17, 8192, false)
		d.pointPages[0][(6*17+6)*7+4] |= flag
		d.terrainRuntime.author[6*17+6][4] |= flag
		r10Begin(t, d, "gate", CliffRaiseOne, 1)
		before := d.State()
		if _, e := d.StampBrush(command(d, "gate-stamp"), BrushStamp{StrokeID: "gate", Sequence: 1, World: pointWorld(d, 8, 8)}); !errors.Is(e, ErrUnsupported) || d.State() != before || r8PeekRandom(t, d.random) != 41 {
			t.Fatal("原完整尾水/坡读取门未原子拒绝", flag, e)
		}
	}
	d := r10Fixture(t, 17, 17, 8192, false)
	r10Begin(t, d, "tail", CliffRaiseOne, 1)
	r := r10Stamp(t, d, "tail", 1, 8, 8)
	if !reflect.DeepEqual(r.Change.Terrain.Topology().Patch().NativeVisits, []cliff.ChunkID{5, 6, 9, 10}) {
		t.Fatal("dirty错误使用Primary顺序")
	}
	if !d.State().PathingTouched {
		t.Fatal("十三尾未物化pathing")
	}
	// 所有四墙像素为CA；其余平地40，独立于产品重建核。
	for y := 0; y < 64; y++ {
		v, e := d.ReadPathing(d.revision, [4]int{0, y, 63, y})
		if e != nil {
			t.Fatal(e)
		}
		for x, b := range v.Cells {
			want := byte(0x40)
			if x >= 28 && x <= 35 && y >= 28 && y <= 35 {
				want = 0xca
			}
			if b != want {
				t.Fatalf("WPM(%d,%d) got%02x want%02x", x, y, b, want)
			}
		}
	}
}
