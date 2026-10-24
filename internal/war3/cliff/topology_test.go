package cliff

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
)

const r10WallSource = `Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "wall.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Geoset { Vertices 4 { {0,0,0},{-128,0,128},{0,128,0},{-128,128,128}, }
Normals 4 { {0,0,1},{0,0,1},{0,0,1},{0,0,1}, }
TVertices 4 { {0,0},{1,0},{0,1},{1,1}, } VertexGroup { 0,0,0,0, }
Faces 1 6 { Triangles { {0,2,1},{1,2,3}, } } Groups 1 1 { Matrices { 0 }, } MaterialID 0, }`

func r10TopologyFixture(t *testing.T, w, h uint32, maxLayer int32, extra bool, count int, logical ...bool) (*State, GroundSnapshot, *TopologyCatalog) {
	t.Helper()
	l, s := rsnapshot(t, w, h, Vec2{-1024, -1024})
	height, e := special.CompileHeight(special.HeightInput{Value: float32(maxLayer*128 - 256), SourceKey: special.Key{0x10}})
	if e != nil {
		t.Fatal(e)
	}
	s.Ground = height.Ground()
	for i := range s.View.Points {
		s.View.Points[i][5] = 11
		s.View.Points[i][6] = 0xf0 | byte(min(maxLayer, 2))
	}
	ground := []FourCC{{'L', 'd', 'r', 't'}}
	tile := ground[0]
	if extra {
		tile = FourCC{'L', 'g', 'r', 's'}
	}
	row := CliffTypeRow{PaletteIndex: 0, ID: FourCC{'C', 'L', 'd', 'i'}, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: CliffTileField{Kind: CliffTileID, ID: tile}, UpperTile: CliffTileField{Kind: CliffTileNothing, Raw: "_"}}
	input := SelectionInput{Layout: l, Snapshot: s, GroundIDs: ground, CliffIDs: []FourCC{row.ID}, Profile: KKWEEditorPreviewProfile(), Limits: rlimits()}
	planSelection := PlanSelection
	if len(logical) > 0 && logical[0] {
		planSelection = PlanLogicalSelection
	}
	p, e := planSelection(input)
	if e != nil {
		t.Fatal(e)
	}
	step, e := BeginSelection(p, []CliffTypeRow{row})
	if e != nil || step.Selection == nil {
		t.Fatal("平地前态应无普通模型请求", e)
	}
	old, e := CompileCold(ColdInput{Layout: l, Snapshot: s, Selection: step.Selection, Resources: Resources{NormalLineTexture: TextureObjectKey{12}}, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	cp, e := PlanTopologyCatalog(TopologyCatalogInput{Initial: input, InitialSelection: step.Selection, Height: height, SourceKey: Key{0x10, 1}})
	if e != nil {
		t.Fatal(e)
	}
	cs, e := BeginTopologyCatalog(cp, []CliffTypeRow{row})
	if e != nil {
		t.Fatal(e)
	}
	for cs.Selection == nil {
		q := cs.Probes[0]
		n, _ := strconv.Atoi(q.Path[len(q.Path)-5 : len(q.Path)-4])
		cs, e = AdvanceTopologyCatalog(cs.Cursor, ModelPresence{ProbeID: q.ID, Path: q.Path, Present: strings.HasSuffix(q.Path, ".mdl") && n < count})
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := mdx.CompileTerrainSource([]byte(r10WallSource), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	resources := Resources{NormalLineTexture: TextureObjectKey{12}}
	for _, r := range cs.Selection.ModelRequests() {
		resources.Models = append(resources.Models, ModelResource{r.ID, src})
		resources.Textures = append(resources.Textures, TextureBinding{r.ID, 0, TextureObjectKey{1}})
	}
	ids := append([]FourCC(nil), ground...)
	if extra {
		ids = append(ids, tile)
	}
	cat, e := CompileTopologyCatalog(cs.Selection, TopologyCatalogResources{Resources: resources, GroundIDs: ids, SourceKey: Key{0x10, 2}, OwnedBytes: 4 << 20})
	if e != nil {
		t.Fatal(e)
	}
	layer, e := special.CompileLayerState(special.LayerInput{Width: w, Height: h, Point: func(q uint32) ([7]byte, error) { return s.View.Points[q], nil }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 32 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	old, e = BindTopology(old, TopologyBindInput{Catalog: cat, Layers: layer, Snapshot: s, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	return old, s, cat
}
func r10WallInput(s *State, snap GroundSnapshot, cat *TopologyCatalog) TopologyInput {
	u := UpdateInput{Before: snap, Next: s.stamp, Limits: rlimits()}
	u.Next.Revision++
	u.Before.Stamp = s.stamp
	u.Before.View.Patch = map[uint32][7]byte{}
	for _, r := range []struct {
		x, y      int
		variation byte
	}{{8, 8, 2}, {7, 7, 2}, {7, 8, 1}, {7, 9, 1}, {8, 7, 2}, {8, 9, 1}, {9, 7, 0}, {9, 8, 0}, {9, 9, 1}} {
		id := PointID(r.y*17 + r.x)
		b := snap.View.Points[id]
		a := b
		a[5] = 11 | r.variation<<5
		a[6] = 2
		if r.x == 8 && r.y == 8 {
			a[6] = 3
		}
		u.Changes = append(u.Changes, PointChange{id, b, a})
		u.Before.View.Patch[uint32(id)] = a
	}
	// 完整net按作者规范行序；Primary按原X/Y四探针顺序保留，dirty是物理数组行序。
	sortPointChanges(u.Changes)
	return TopologyInput{UpdateInput: u, Catalog: cat, Layers: s.layerState, Work: TopologyWork{PrimaryDisplayChunks: []ChunkID{5, 9, 6, 10}, DirtyRebuildChunks: []ChunkID{5, 6, 9, 10}, QualificationPoints: []PointID{144}, TraceKey: Key{0x10, 3}}}
}
func sortPointChanges(v []PointChange) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j].Index < v[j-1].Index; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}
func TestR10TopologyCatalogDomainAndNativePresence(t *testing.T) {
	for _, c := range []struct {
		max  int32
		keys int
	}{{0, 0}, {1, 14}, {14, 64}} {
		s, _, cat := r10TopologyFixture(t, 17, 17, c.max, false, 3)
		if len(topologyKeys(c.max)) != c.keys || cat.Info().ModelCount != uint64(c.keys*3+func() int {
			if c.max > 0 {
				return 16
			}
			return 0
		}()) || s.Info().SlotCount != 0 {
			t.Fatal("有限域/完整目录与当前槽混淆", cat.Info())
		}
		if cat.Info().Key == (Key{}) || s.TopologyCatalogKey() != cat.Info().Key || cat.Info().ResourceKey == s.Info().SelectionKey {
			t.Fatal("稳定目录与动态选择未分层")
		}
	}
	// 每组首孔停止、mdl到mdx的真实次序由opaque cursor严格验证。
	s, snap, cat := r10TopologyFixture(t, 17, 17, 14, false, 1)
	rows := []CliffTypeRow{cat.rows[0]}
	p, e := PlanSelection(SelectionInput{Layout: s.layout, Snapshot: snap, GroundIDs: cat.ground, CliffIDs: cat.cliff, Profile: s.profile, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	sel, e := BeginSelection(p, rows)
	if e != nil {
		t.Fatal(e)
	}
	cp, e := PlanTopologyCatalog(TopologyCatalogInput{Initial: SelectionInput{Layout: s.layout, Snapshot: snap, GroundIDs: cat.ground, CliffIDs: cat.cliff, Profile: s.profile, Limits: rlimits()}, InitialSelection: sel.Selection, Height: cat.height, SourceKey: Key{7}})
	if e != nil {
		t.Fatal(e)
	}
	step, e := BeginTopologyCatalog(cp, rows)
	if e != nil {
		t.Fatal(e)
	}
	first := step.Probes[0]
	if _, e = AdvanceTopologyCatalog(step.Cursor, ModelPresence{ProbeID: first.ID + 1, Path: first.Path}); e == nil {
		t.Fatal("错探针被接纳")
	}
	next, e := AdvanceTopologyCatalog(step.Cursor, ModelPresence{ProbeID: first.ID, Path: first.Path})
	if e != nil || next.Probes[0].Path != strings.TrimSuffix(first.Path, ".mdl")+".mdx" {
		t.Fatal("没有保原mdl/mdx顺序", e)
	}
	old, _ := s.Point(144)
	rows[0].GroundTile.ID = FourCC{'X'}
	if now, _ := s.Point(144); now != old {
		t.Fatal("输入行别名污染不可变目录")
	}
}
func TestR10TopologyCOWDependenciesRuntimeGroundAndLimits(t *testing.T) {
	old, snap, cat := r10TopologyFixture(t, 17, 17, 14, true, 3)
	key := old.Info().Key
	in := r10WallInput(old, snap, cat)
	p, e := PrepareTopology(old, in)
	if e != nil {
		t.Fatal(e)
	}
	after := p.After()
	if old.Info().Key != key || old.RuntimeGroundCount() != 1 || after.RuntimeGroundCount() != 2 {
		t.Fatal("旧态变异或没有沿实际显示追加")
	}
	r, _ := after.RuntimeGround(1)
	if r.ID != (FourCC{'L', 'g', 'r', 's'}) {
		t.Fatal("运行表按资源池重排")
	}
	if p.Info().Cost.OwnedBytes != after.Cost().OwnedBytes || p.Info().Cost.ExportBytes >= after.Cost().ExportBytes || p.Info().CopiedBytes == 0 {
		t.Fatal("完整Owned/窄Export/COW账不符")
	}
	if pageGet(old.chunks, 0) != pageGet(after.chunks, 0) {
		t.Fatal("远chunk未保共享")
	}
	q, e := after.HeightDependencies().Query([]PointID{252})
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []ChunkID{5, 6, 9, 10} {
		if containsChunk(q.ReverseVisits, c) {
			t.Fatal("新墙错误依赖远点14,14")
		}
	}
	bad := in
	bad.Limits.MaxOwnedBytes = 1
	if _, e = PrepareTopology(old, bad); e == nil || old.Info().Key != key {
		t.Fatal("容量失败污染旧体")
	}
	bad = in
	bad.Changes = append([]PointChange(nil), in.Changes...)
	bad.Changes[0].After[4] ^= 0x40
	bad.Before.View.Patch = map[uint32][7]byte{}
	for _, v := range bad.Changes {
		bad.Before.View.Patch[uint32(v.Index)] = v.After
	}
	if _, e = PrepareTopology(old, bad); e == nil {
		t.Fatal("拓扑入口放开水位作者")
	}
	export, e := after.ExportChunks([]ChunkID{5})
	if e != nil || len(export[0].Slots) == 0 {
		t.Fatal("新slot没有导出", e)
	}
	export[0].Slots[0].Nodes[0].Position[0][0] = 999
	again, e := after.ExportChunks([]ChunkID{5})
	if e != nil || again[0].Slots[0].Nodes[0].Position[0][0] == 999 {
		t.Fatal("热导出与缓存共享可写正文")
	}
}
func TestR10TopologyStateChainNoopAndCheckpoint(t *testing.T) {
	old, snap, cat := r10TopologyFixture(t, 17, 17, 14, false, 3)
	in := r10WallInput(old, snap, cat)
	p, e := PrepareTopology(old, in)
	if e != nil {
		t.Fatal(e)
	}
	if e = p.Validate(old, in.UpdateInput, cat.Info().Key); e != nil {
		t.Fatal(e)
	}
	if e = p.Validate(p.After(), in.UpdateInput, cat.Info().Key); e == nil {
		t.Fatal("错前驱被接纳")
	}
	copyPatch := p.Patch()
	copyPatch.NativeVisits[0] = 0
	if reflect.DeepEqual(copyPatch.NativeVisits, p.Patch().NativeVisits) {
		t.Fatal("Patch列表没有独占")
	}
	current := in.Before
	current.Stamp = p.After().stamp
	current.View.Points = append([][7]byte(nil), snap.View.Points...)
	current.View.Patch = nil
	for _, c := range in.Changes {
		current.View.Points[c.Index] = c.After
	}
	noop := TopologyInput{UpdateInput: UpdateInput{Before: current, Next: current.Stamp, Limits: rlimits()}, Catalog: cat, Layers: p.After().layerState, Work: TopologyWork{PrimaryDisplayChunks: []ChunkID{5, 9, 6, 10}, DirtyRebuildChunks: []ChunkID{5, 6, 9, 10}, TraceKey: Key{9}}}
	n, e := PrepareTopology(p.After(), noop)
	if e != nil || !n.Info().NativeMaintenance || n.Info().Next.Revision != 2 {
		t.Fatal("同rev维护被丢失或伪升版本", e)
	}
	if e = n.Validate(p.After().Clone(), noop.UpdateInput, cat.Info().Key); e != nil {
		t.Fatal("等价checkpoint恢复体被按指针拒绝", e)
	}
	// 预先 held 的原体仍能导出原槽，后继不修改它。
	a, _ := p.After().ExportChunks([]ChunkID{5})
	b, _ := p.After().Clone().ExportChunks([]ChunkID{5})
	if !reflect.DeepEqual(a, b) {
		t.Fatal("held checkpoint变异")
	}
	var typed *Error
	bad := noop
	bad.Work.DirtyRebuildChunks = []ChunkID{10, 5}
	_, e = PrepareTopology(p.After(), bad)
	if !errors.As(e, &typed) || typed.Code != InvalidInput {
		t.Fatal("非原dirty数组序未typed拒绝", e)
	}
}
