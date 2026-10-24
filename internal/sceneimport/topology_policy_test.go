package sceneimport

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
)

func r10BoundSceneDoc(t *testing.T, files resourceMap, p *Prepared, policy editdoc.TerrainPolicy) *editdoc.Document {
	t.Helper()
	doc := r9OpenColdDocument(t, files, p, policy)
	if e := doc.BindPathingRules(p.PathingRules); e != nil {
		t.Fatal(e)
	}
	topo := p.Cliffs.Topology
	if e := doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: 1, Catalog: topo.Catalog, Surface: p.Cliffs.State, Blight: p.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topo.Catalog.Info().Key, Height: topo.Height, SourceKey: [32]byte(topo.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}); e != nil {
		t.Fatal(e)
	}
	return doc
}
func r10SceneStamp(t *testing.T, doc *editdoc.Document, p *Prepared, id string, op editdoc.CliffOperation, world [2]float64) editdoc.ChangeSet {
	t.Helper()
	_, e := doc.BeginBrush(editdoc.Meta{CommandID: id + "-begin", ExpectedRevision: doc.State().Revision}, editdoc.BrushBegin{StrokeID: id, Tool: editdoc.BrushCliff, Size: 1, Shape: editdoc.BrushSquare, RulesID: p.Rules.ID, Cliff: &editdoc.CliffBrush{CliffID: p.Terrain.CliffIDs[0], Operation: op}})
	if e != nil {
		t.Fatal(e)
	}
	r, e := doc.StampBrush(editdoc.Meta{CommandID: id + "-stamp", ExpectedRevision: doc.State().Revision}, editdoc.BrushStamp{StrokeID: id, Sequence: 1, World: world})
	if e != nil {
		t.Fatal(e)
	}
	_, e = doc.EndBrush(editdoc.Meta{CommandID: id + "-end", ExpectedRevision: doc.State().Revision}, editdoc.BrushEnd{StrokeID: id, LastSequence: 1})
	if e != nil {
		t.Fatal(e)
	}
	return r.Change
}

func TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan(t *testing.T) {
	p, _, _, files := r10ColdFixture(t, nil)
	if !p.TopologyReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
	calls, points, cells, chunks := 0, 0, 0, 0
	policy := func(in editdoc.TerrainIntent) error {
		if in.Terrain == nil {
			return p.Manifest.CheckTerrain(in)
		}
		calls++
		if e := in.Terrain.QualificationPoints(func(id cliff.PointID) error { points++; _, _, e := in.View.Point(int(id)%17, int(id)/17); return e }); e != nil {
			return e
		}
		if e := in.Terrain.QualificationCells(func(cliff.CellID) error { cells++; return nil }); e != nil {
			return e
		}
		if e := in.Terrain.QualificationChunks(func(cliff.ChunkID) error { chunks++; return nil }); e != nil {
			return e
		}
		return p.Manifest.CheckTerrain(in)
	}
	doc := r10BoundSceneDoc(t, files, p, policy)
	d := r10SceneStamp(t, doc, p, "whole", editdoc.CliffRaiseOne, [2]float64{32, 32})
	if calls != 1 || d.Terrain == nil || points <= 9 || cells == 0 || chunks == 0 {
		t.Fatal("政策只看净点或固定halo", calls, points, cells, chunks)
	}
	before := doc.State()
	_, e := doc.Undo(editdoc.Meta{CommandID: "undo-whole", ExpectedRevision: before.Revision})
	if e != nil {
		t.Fatal("Undo没有走同体完整资格", e)
	}
}

func TestR10SceneImportTopologySpecialRuntimePreservationIsNative(t *testing.T) {
	files, p := r9ColdFiles(t, []doo.SpecialDoodad{{TypeID: r9Type, Variation: 123, X: 2, Y: 2}, {TypeID: [4]byte{'N', 'O', 'N', 'E'}, Variation: 77, X: 4, Y: 4}})
	p.Terrain.CliffIDs = p.Terrain.CliffIDs[:1]
	files["war3map.w3e"] = r10TerrainBody(p)
	i, _ := r9CompleteCold(t, files, p, nil)
	if !p.TopologyReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
	r10AssertGroundSources(t, p, i)
	if p.Special.Definition.Info().RuntimeCount != 1 || len(p.Cliffs.Manifest.Models) == 0 || p.Cliffs.Manifest.Models[0].ID != 0 || p.Cliffs.Manifest.Models[0].Requested != `models\floor.mdl` || p.Cliffs.Manifest.Models[0].Selected != `models\floor.mdx` || len(p.Special.modelTextures[0]) == 0 || len(p.Cliffs.Topology.Manifest.Resources.Models) == 0 || p.Cliffs.Topology.Manifest.Resources.Models[0].ID != 0 {
		t.Fatal("初始special实际ModelID前缀/替换纹理被完整未来目录重编号")
	}
	doc := r10BoundSceneDoc(t, files, p, p.Manifest.CheckTerrain)
	definition := p.Special.Definition
	raw := bytes.Clone(files["war3map.doo"])
	d := r10SceneStamp(t, doc, p, "far", editdoc.CliffRaiseOne, [2]float64{32, 32})
	if d.Terrain.AfterSurface().SpecialRuntime() != definition || !bytes.Equal(raw, files["war3map.doo"]) {
		t.Fatal("保留计划改raw或重激活")
	}
	if d.Terrain.AfterSurface().LayerState().Info().RuntimeCount != 1 {
		t.Fatal("KnownNone被误激活")
	}
	// 真正跨足迹层差候选必须由A删除门拒；作者与随机不能半提交。
	state := doc.State()
	points, e := doc.ReadTerrain(state.Revision, [4]int{0, 0, 16, 16})
	if e != nil {
		t.Fatal(e)
	}
	_, e = doc.BeginBrush(editdoc.Meta{CommandID: "delete-begin", ExpectedRevision: state.Revision}, editdoc.BrushBegin{StrokeID: "delete", Tool: editdoc.BrushCliff, Size: 1, Shape: editdoc.BrushSquare, RulesID: p.Rules.ID, Cliff: &editdoc.CliffBrush{CliffID: p.Terrain.CliffIDs[0], Operation: editdoc.CliffRaiseOne}})
	if e != nil {
		t.Fatal(e)
	}
	_, e = doc.StampBrush(editdoc.Meta{CommandID: "delete-stamp", ExpectedRevision: state.Revision}, editdoc.BrushStamp{StrokeID: "delete", Sequence: 1, World: [2]float64{-736, -736}})
	var deletion *special.LayerDeletionError
	if !errors.As(e, &deletion) || deletion.FailedRawOrdinal != 0 || deletion.DeletedRawOrdinal != 0 {
		t.Fatal("真实删除候选未由实际typed原序门拒绝", e)
	}
	after, e := doc.ReadTerrain(state.Revision, [4]int{0, 0, 16, 16})
	if e != nil || !bytes.Equal(flattenR10(points.Points), flattenR10(after.Points)) {
		t.Fatal("拒绝后作者变动", e)
	}
}
func flattenR10(points [][7]byte) []byte {
	b := make([]byte, 0, len(points)*7)
	for _, p := range points {
		b = append(b, p[:]...)
	}
	return b
}

func TestR10SceneImportTopologyColdBindingAndHeatHaveNoResourceIO(t *testing.T) {
	p, i, _, files := r10ColdFixture(t, nil)
	if !p.TopologyReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
	doc := r10BoundSceneDoc(t, files, p, p.Manifest.CheckTerrain)
	count := len(i.sourceList())
	catalog := p.Cliffs.Topology.Catalog
	r10SceneStamp(t, doc, p, "cold-bind", editdoc.CliffRaiseOne, [2]float64{32, 32})
	for n := 0; n < 2; n++ {
		meta := editdoc.Meta{CommandID: string(rune('u' + n)), ExpectedRevision: doc.State().Revision}
		var e error
		if n == 0 {
			_, e = doc.Undo(meta)
		} else {
			_, e = doc.Redo(meta)
		}
		if e != nil {
			t.Fatal(e)
		}
	}
	if len(i.sourceList()) != count || p.Cliffs.Topology.Catalog != catalog {
		t.Fatal("热路径补读资源或换目录")
	}
	runtime, e := doc.TerrainRuntime(doc.State().DocID, doc.State().Revision)
	if e != nil || runtime.Catalog != catalog {
		t.Fatal("实际Doc运行捕获失败", e)
	}
	if _, e = doc.TerrainRuntime("wrong", doc.State().Revision); !errors.Is(e, editdoc.ErrRevisionConflict) {
		t.Fatal("错Doc读成功", e)
	}
}
