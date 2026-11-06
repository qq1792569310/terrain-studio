package sceneimport

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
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
		var firstCells []cliff.CellID
		if e := in.Terrain.QualificationCells(func(id cliff.CellID) error {
			cells++
			if len(firstCells) < 2 && (len(firstCells) == 0 || firstCells[0] != id) {
				firstCells = append(firstCells, id)
			}
			return nil
		}); e != nil {
			return e
		}
		if e := in.Terrain.QualificationChunks(func(cliff.ChunkID) error { chunks++; return nil }); e != nil {
			return e
		}
		if len(firstCells) != 2 {
			t.Fatal("真实计划没有覆盖两个独立资格格")
		}
		// 沿真实Plan顺序关闭静态消费者，核首错顺序及同一Plan再次调用时不借旧结果。
		probe := *p.Manifest
		probe.heightAllowed = append([]bool(nil), p.Manifest.heightAllowed...)
		probe.heightReasons = append([]string(nil), p.Manifest.heightReasons...)
		if e := probe.CheckTerrain(in); e != nil {
			return e
		}
		for n, id := range firstCells {
			probe.heightAllowed[id] = false
			probe.heightReasons[id] = fmt.Sprintf("定向未准备消费者%d", n)
		}
		for n, id := range firstCells {
			if e := probe.CheckTerrain(in); !errors.Is(e, editdoc.ErrUnsupported) || !strings.Contains(e.Error(), fmt.Sprintf("定向未准备消费者%d", n)) {
				t.Fatal("重复资格缓存跨调用或改变首次失败顺序", n, e)
			}
			probe.heightAllowed[id] = true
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
	if _, e = doc.Redo(editdoc.Meta{CommandID: "redo-whole", ExpectedRevision: doc.State().Revision}); e != nil || calls != 3 {
		t.Fatal("Redo或新revision没有重新核完整资格", e, calls)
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

func TestR11SceneImportRampPolicyKeepsNativeMixedContext(t *testing.T) {
	files, p := r9ColdFiles(t, []doo.SpecialDoodad{{TypeID: r9Type, Variation: 0, X: 2, Y: 3}})
	p.Terrain.CliffIDs = p.Terrain.CliffIDs[:1]
	for n := range p.Scene.Terrain.Points {
		v := [7]byte{0, 32, 0, 0, 0, 0, 2}
		if n%17 >= 5 {
			v[6] = 3
		}
		if n == 4*17+4 {
			v[2], v[3], v[4] = 128, 32, 0x60
		}
		p.Scene.Terrain.Points[n] = v
		copy(p.GroundBytes[n*7:], v[:])
	}
	p.Terrain.Points = bytes.Clone(p.GroundBytes)
	files["war3map.w3e"] = r10TerrainBody(p)
	for k, v := range r5WaterFiles() {
		if strings.HasPrefix(k, `water\`) {
			files[k] = v
		}
	}
	row := r5WaterRow()
	row["height"] = "0"
	body := strings.TrimSuffix(string(r5WaterSLK(map[string]map[string]string{"LSha": row}, "")), "E\n")
	column := len(row) + 2
	files[`terrainart\water.slk`] = []byte(body + fmt.Sprintf("C;X%d;Y1;K\"impassable\"\nC;X%d;Y2;K\"0\"\nE\n", column, column))
	files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=10\nMaxDepth=74\nDeepLevel=42\n")...)
	i, b, ground, doodads := r9ColdSetup(t, files, p)
	i.logicalCold = true
	if err := i.prepareSpecial(p, r9Seed(p), doodads, nil, b, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareWaterAndShore(p, nil); err != nil {
		t.Fatal(err)
	}
	// 原混合夹具的W3I两岸门都关闭；仍以真实冷准备证明此域不需要岸浪模型。
	if p.Water == nil || p.Shore == nil || !p.Shore.GatesKnown || p.Shore.Rules.CliffShore || p.Shore.Rules.RollingShore || !p.Shore.RuntimeReady() {
		t.Fatal("原混合域缺少真实普通水或原图岸浪门身份")
	}
	if err := i.prepareR2Resources(p, r9Seed(p), ground, doodads, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareTerrainCold(p, ground, b, nil); err != nil {
		t.Fatal(err)
	}
	var err error
	if p.Special == nil || p.Cliffs.Manifest.SpecialRuntime != &p.Special.Manifest || p.Cliffs.State.SpecialRuntime() != p.Special.Definition || p.Special.Manifest.Identity.DocumentID != p.Scene.DocID || p.Special.Definition.Info().CapturedRevision != p.Scene.Revision || p.Special.Manifest.DefinitionKey != p.Special.Definition.Info().Key || p.Special.Manifest.Identity != p.Special.Definition.Info().Identity {
		t.Fatal("Cliff资源分叉没有接回当前完整Special指针与同版来源")
	}
	p.Manifest, err = i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special, Water: p.Water, Shore: p.Shore})
	if err != nil || !p.RampReady() {
		t.Fatal(err, p.Cliffs.TopologyPreparation)
	}
	holder := &PolicyHolder{}
	if err = holder.Publish(p.Manifest); err != nil {
		t.Fatal(err)
	}
	d := r9OpenColdDocument(t, files, p, holder.Terrain)
	if err = d.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	topo := p.Cliffs.Topology
	if err = d.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: 1, Catalog: topo.Catalog, Surface: p.Cliffs.State, Blight: p.Blight.State, Materials: p.Ramp.Universe, ScheduleEnabled: true, CliffRules: editdoc.CliffBrushRules{CatalogKey: topo.Catalog.Info().Key, Height: topo.Height, SourceKey: [32]byte(topo.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20}}); err != nil {
		t.Fatal(err)
	}
	before := d.State()
	rawDOO := bytes.Clone(files["war3map.doo"])
	definition := p.Special.Definition
	_, err = d.BeginBrush(editdoc.Meta{CommandID: "mixed-b", ExpectedRevision: 1}, editdoc.BrushBegin{StrokeID: "mixed", Tool: editdoc.BrushRamp, RulesID: p.Rules.ID, Ramp: &editdoc.RampBrush{Entry: editdoc.RampComposite, Material: &editdoc.RampMaterial{Kind: editdoc.RampKeep}}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := d.StampBrush(editdoc.Meta{CommandID: "mixed-s", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "mixed", Sequence: 1, World: [2]float64{-480, -480}})
	if err != nil || result.Change.Terrain == nil || !result.Change.Terrain.Info().Ramp {
		t.Fatal("原混合域被沿旧水门总拒", err)
	}
	if result.Change.Terrain.AfterSurface().SpecialRuntime() != definition || !bytes.Equal(files["war3map.doo"], rawDOO) {
		t.Fatal("Ramp尾删除/重高了DOO作者")
	}
	for _, point := range result.Change.Points {
		if point.Before[2] != point.After[2] || point.Before[3] != point.After[3] || (point.Before[4]^point.After[4])&0x40 != 0 {
			t.Fatal("普通水作者正文被改", point)
		}
	}
	if _, err = d.EndBrush(editdoc.Meta{CommandID: "mixed-e", ExpectedRevision: d.State().Revision}, editdoc.BrushEnd{StrokeID: "mixed", LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	current := d.State()
	err = holder.WithLegacyHeight(func() error {
		_, applyErr := d.Apply(editdoc.Meta{CommandID: "old-height", ExpectedRevision: current.Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 1}}})
		return applyErr
	})
	if !errors.Is(err, editdoc.ErrUnsupported) || d.State() != current || before.Revision != 1 {
		t.Fatal("Ramp开放误放普通水高度旧命令", err)
	}
}
