package blight

import (
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
)

func r10BlightTopologyFixture(t *testing.T, logical ...bool) (*State, cliff.GroundSnapshot, *cliff.TopologyCatalog) {
	t.Helper()
	l, snap := r7Snapshot(t, 17, 17, cliff.Vec2{})
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{1}})
	if e != nil {
		t.Fatal(e)
	}
	snap.Ground = height.Ground()
	row := cliff.CliffTypeRow{ID: cliff.FourCC{'C', 'L', 'd', 'i'}, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: cliff.FourCC{'L', 'd', 'r', 't'}}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}}
	in := cliff.SelectionInput{Layout: l, Snapshot: snap, GroundIDs: []cliff.FourCC{{'L', 'd', 'r', 't'}}, CliffIDs: []cliff.FourCC{row.ID}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: r7CliffLimits()}
	planSelection := cliff.PlanSelection
	if len(logical) > 0 && logical[0] {
		planSelection = cliff.PlanLogicalSelection
	}
	p, e := planSelection(in)
	if e != nil {
		t.Fatal(e)
	}
	initial, e := cliff.BeginSelection(p, []cliff.CliffTypeRow{row})
	if e != nil || initial.Selection == nil {
		t.Fatal("初平地应无模型", e)
	}
	surface, e := cliff.CompileCold(cliff.ColdInput{Layout: l, Snapshot: snap, Selection: initial.Selection, Resources: cliff.Resources{}, Limits: r7CliffLimits()})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{Initial: in, InitialSelection: initial.Selection, Height: height, SourceKey: cliff.Key{1}})
	if e != nil {
		t.Fatal(e)
	}
	step, e := cliff.BeginTopologyCatalog(plan, []cliff.CliffTypeRow{row})
	if e != nil {
		t.Fatal(e)
	}
	for step.Selection == nil {
		q := step.Probes[0]
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: q.ID, Path: q.Path, Present: false})
		if e != nil {
			t.Fatal(e)
		}
	}
	// 首孔count0是原合法无槽，不影响层差的地面隐藏或R7独立四邻mask。
	cat, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{GroundIDs: in.GroundIDs, SourceKey: cliff.Key{2}, OwnedBytes: 1 << 20})
	if e != nil {
		t.Fatal(e)
	}
	layers, e := special.CompileLayerState(special.LayerInput{Width: 17, Height: 17, Point: func(q uint32) ([7]byte, error) { return snap.View.Points[q], nil }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	surface, e = cliff.BindTopology(surface, cliff.TopologyBindInput{Catalog: cat, Layers: layers, Snapshot: snap, Limits: r7CliffLimits()})
	if e != nil {
		t.Fatal(e)
	}
	if len(logical) > 0 && logical[0] {
		definition, e := CompileDefinition(DefinitionInput{ResourceKey: Key{0x71, 0x19}, Extended: true, UVQualityCache: 1})
		if e != nil {
			t.Fatal(e)
		}
		state, e := CompileLogicalCold(ColdInput{Definition: definition, Ground: snap, Surface: surface, Limits: r7Limits()})
		if e != nil {
			t.Fatal(e)
		}
		return state, snap, cat
	}
	return r7Compile(t, snap, surface, true, 1), snap, cat
}
func r10BlightTopology(t *testing.T, s *State, snap cliff.GroundSnapshot, cat *cliff.TopologyCatalog, changes []cliff.PointChange) TopologyUpdateInput {
	t.Helper()
	snap.Stamp = s.Info().GroundStamp
	snap.View.Patch = map[uint32][7]byte{}
	for _, c := range changes {
		snap.View.Patch[uint32(c.Index)] = c.After
	}
	next := snap.Stamp
	if len(changes) > 0 {
		next.Revision++
	}
	p, e := cliff.PrepareTopology(s.surface, cliff.TopologyInput{UpdateInput: cliff.UpdateInput{Before: snap, Next: next, Changes: changes, Limits: r7CliffLimits()}, Catalog: cat, Layers: s.surface.LayerState(), Work: cliff.TopologyWork{PrimaryDisplayChunks: []cliff.ChunkID{5, 9, 6, 10}, DirtyRebuildChunks: []cliff.ChunkID{5, 6, 9, 10}, QualificationPoints: []cliff.PointID{144}, TraceKey: cliff.Key{3}}})
	if e != nil {
		t.Fatal(e)
	}
	return TopologyUpdateInput{Before: snap, Changes: changes, Surface: p, Limits: r7Limits()}
}
func TestR10BlightTopologyEmptyAndSparseReference(t *testing.T) {
	old, snap, cat := r10BlightTopologyFixture(t)
	before := snap.View.Points[144]
	after := before
	after[6] = 3
	in := r10BlightTopology(t, old, snap, cat, []cliff.PointChange{{Index: 144, Before: before, After: after}})
	empty, e := PrepareTopology(old, in)
	if e != nil || empty.Next.Cost().QuadCount != 0 || empty.Next.Info().SurfaceKey != in.Surface.After().Info().Key {
		t.Fatal("空R7态拒绝真实拓扑或无同版更新", e)
	}
	current := snap
	current.Stamp = empty.Next.Info().GroundStamp
	current.View.Points = append([][7]byte(nil), snap.View.Points...)
	current.View.Points[144] = after
	set := after
	set[4] |= 32
	input := r10BlightTopology(t, empty.Next, current, cat, []cliff.PointChange{{Index: 144, Before: after, After: set}})
	p, e := PrepareTopology(empty.Next, input)
	if e != nil || p.Cost.QuadCount != 4 || p.Cost.VertexCount != 16 || !reflect.DeepEqual(p.ChangedChunks, []cliff.ChunkID{5, 6, 9, 10}) {
		t.Fatal("稀疏四邻拓扑更新不符", e, p.Cost)
	}
	g, e := p.Next.ExportChunks([]cliff.ChunkID{5, 6, 9, 10})
	if e != nil {
		t.Fatal(e)
	}
	wantCells := []cliff.CellID{119, 120, 135, 136}
	wantMasks := []uint8{4, 8, 1, 2}
	for i, c := range g {
		if len(c.Records) != 1 || c.Records[0].Cell != wantCells[i] || c.Records[0].RawMask != wantMasks[i] {
			t.Fatal("隐藏地面被错误筛除R7原mask", c.Records)
		}
	}
	r7CheckSurfaceCopies(t, p.Next, input.Surface.After(), []cliff.ChunkID{5, 6, 9, 10})
	if old.Cost().QuadCount != 0 {
		t.Fatal("旧空R7体被改")
	}
}
func TestR10BlightTopologyIdentityCOWAndFailure(t *testing.T) {
	old, snap, cat := r10BlightTopologyFixture(t)
	before := snap.View.Points[144]
	after := before
	after[4] |= 32
	in := r10BlightTopology(t, old, snap, cat, []cliff.PointChange{{Index: 144, Before: before, After: after}})
	p, e := PrepareTopology(old, in)
	if e != nil {
		t.Fatal(e)
	}
	oldKey := old.Info().Key
	held, e := p.Next.ExportChunks([]cliff.ChunkID{5})
	if e != nil {
		t.Fatal(e)
	}
	held[0].Position[0][0] = 999
	check, _ := p.Next.ExportChunks([]cliff.ChunkID{5})
	if check[0].Position[0][0] == 999 {
		t.Fatal("导出污染持有页")
	}
	bad := in
	bad.Limits.MaxExportBytes = 1
	if _, e = PrepareTopology(old, bad); e == nil || old.Info().Key != oldKey {
		t.Fatal("失败污染旧态或放宽预算")
	}
	bad = in
	bad.Changes = append([]cliff.PointChange(nil), in.Changes...)
	bad.Changes[0].After[5]++
	if _, e = PrepareTopology(old, bad); e == nil {
		t.Fatal("异笔Surface/net被接纳")
	}
	current := snap
	current.Stamp = p.Next.Info().GroundStamp
	current.View.Points = append([][7]byte(nil), snap.View.Points...)
	current.View.Points[144] = after
	next := after
	next[5] ^= 0x20
	same := r10BlightTopology(t, p.Next, current, cat, []cliff.PointChange{{Index: 144, Before: after, After: next}})
	d, e := PrepareTopology(p.Next, same)
	if e != nil {
		t.Fatal(e)
	}
	a, _ := p.Next.ExportChunks([]cliff.ChunkID{5, 6, 9, 10})
	b, _ := d.Next.ExportChunks([]cliff.ChunkID{5, 6, 9, 10})
	for i := range a {
		if a[i].Key != b[i].Key {
			t.Fatal("仅高3variation改变却误换R7 draw身份")
		}
	}
	if p.Next.Info().Key == d.Next.Info().Key {
		t.Fatal("Surface完整同版身份未推进")
	}
}
