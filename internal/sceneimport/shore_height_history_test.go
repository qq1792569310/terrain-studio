package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

func r13ShoreHeightHistory(t *testing.T) {
	files, p := r9ColdFiles(t, nil)
	p.Terrain.CliffIDs = p.Terrain.CliffIDs[:1]
	for index := range p.Scene.Terrain.Points {
		x, y := index%17, index/17
		point := [7]byte{128, 31, 0, 32, 0, 7, 2}
		if x >= 4 && x <= 12 && y >= 4 && y <= 12 {
			point[4] = 0x40
		}
		p.Scene.Terrain.Points[index] = point
		copy(p.GroundBytes[index*7:], point[:])
	}
	p.Terrain.Points = bytes.Clone(p.GroundBytes)
	files["war3map.w3e"] = r10TerrainBody(p)
	before := bytes.Clone(p.GroundBytes)
	row := r13ShoreRow()
	row["height"], row["shoredir"] = "0", "shore"
	for _, key := range []string{"shoresvar", "shoreocvar", "shoreicvar"} {
		row[key] = "1"
	}
	for _, key := range []string{"shoresfile", "shoreocfile", "shoreicfile"} {
		row[key] = "wave"
	}
	files[`terrainart\water.slk`] = bytes.ReplaceAll(r13ShoreTable(row, ""), []byte("YSha"), []byte("LSha"))
	for path, body := range r5WaterFiles() {
		if strings.HasPrefix(path, `water\`) {
			files[path] = body
		}
	}
	files[`shore\wave\wave0.mdl`], files["a.blp"] = []byte(r13ResourceFX), fixtureMips()
	files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=10\nMaxDepth=74\nDeepLevel=42\nWavesDepth=16\n")...)
	info := files["war3map.w3i"]
	binary.LittleEndian.PutUint32(info[72:], binary.LittleEndian.Uint32(info[72:])|1<<11|1<<12)
	i, builder, ground, doodads := r9ColdSetup(t, files, p)
	i.logicalCold = true
	profile, err := ResolveEditorProfile(EditorProfileWaterLimitsOn)
	if err != nil {
		t.Fatal(err)
	}
	i.editorProfile, p.EditorProfile = profile, profile
	p.Rules.EnforceWaterLimits = profile.Info().EnforceWaterLimits
	p.Rules.ID = i.brushRulesIdentity(p.Rules)
	if err = i.prepareSpecial(p, r9Seed(p), doodads, nil, builder, nil); err != nil {
		t.Fatal(err)
	}
	if err = i.prepareWaterAndShoreWithMode(p, nil, shoreRequestLegacy); err != nil {
		t.Fatal(err)
	}
	if err = i.prepareR2Resources(p, r9Seed(p), ground, doodads, nil); err != nil {
		t.Fatal(err)
	}
	if err = i.prepareTerrainCold(p, ground, builder, nil); err != nil {
		t.Fatal(err)
	}
	if p.Water == nil || p.Scene.Water == nil || p.Shore == nil || !p.Shore.Complete() || !p.Shore.Rules.CliffShore || !p.Shore.Rules.RollingShore || !p.RampReady() {
		t.Fatal("真实普通水、三族岸浪与完整层级冷准备未闭", p.Shore)
	}
	for _, family := range p.Shore.Families {
		if len(family.Slots) != 1 || family.Slots[0].State != ShoreSlotReady || family.Slots[0].Asset.PRE2 == nil || len(family.Slots[0].Asset.PRE2Textures) != 2 {
			t.Fatal("岸浪目录未真正准备MDL/PRE2及逐发射器纹理")
		}
	}
	p.Manifest, err = i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special, Water: p.Water, Shore: p.Shore})
	if err != nil {
		t.Fatal(err)
	}
	holder := &PolicyHolder{}
	if err = holder.Publish(p.Manifest); err != nil {
		t.Fatal(err)
	}
	shoreChecks := 0
	doc := r9OpenColdDocument(t, files, p, func(in editdoc.TerrainIntent) error {
		if err := holder.Terrain(in); err != nil {
			return err
		}
		if in.Terrain != nil {
			// 同体真实水岸计划先通过，再撤去族资源，不能借前次成功省略所需族检查。
			probe, shore := *p.Manifest, *p.Manifest.shore
			for n := range shore.Families {
				shore.Families[n].Fact.State = "unavailable"
			}
			probe.shore = &shore
			if err := probe.CheckTerrain(in); !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "实际岸浪所需族") {
				t.Fatal("真实Plan资格去重省略岸浪所需族或借用前次结果", err)
			}
			shoreChecks++
		}
		return nil
	})
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	topology := p.Cliffs.Topology
	if err = doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: 1, Catalog: topology.Catalog, Surface: p.Cliffs.State, Blight: p.Blight.State, Materials: p.Ramp.Universe, ScheduleEnabled: true, CliffRules: editdoc.CliffBrushRules{CatalogKey: topology.Catalog.Info().Key, Height: topology.Height, SourceKey: [32]byte(topology.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20}}); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.BeginBrush(editdoc.Meta{CommandID: "wet-height-begin", ExpectedRevision: 1}, editdoc.BrushBegin{StrokeID: "wet-height", Tool: editdoc.BrushLower, RulesID: p.Rules.ID, Size: 1, Shape: editdoc.BrushSquare}); err != nil {
		t.Fatal(err)
	}
	stroke, err := doc.StampBrush(editdoc.Meta{CommandID: "wet-height-stamp", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "wet-height", Sequence: 1, World: [2]float64{0, 0}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = doc.EndBrush(editdoc.Meta{CommandID: "wet-height-end", ExpectedRevision: doc.State().Revision}, editdoc.BrushEnd{StrokeID: "wet-height", LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	// 原固定6.4的单点lower：trunc((-32-6.400000095367432+2048)*4)=8038。
	want := bytes.Clone(before)
	want[144*7], want[144*7+1] = 102, 31
	assertBody := func(expected []byte) {
		t.Helper()
		body, readErr := doc.ReadTerrain(doc.State().Revision, [4]int{0, 0, 16, 16})
		if readErr != nil || !bytes.Equal(flattenR10(body.Points), expected) {
			t.Fatal("完整289点不符独立高度历史预期", readErr)
		}
	}
	assertBody(want)
	if stroke.Change.Terrain == nil || stroke.Change.Terrain.Info().History || len(stroke.Change.Points) != 1 {
		t.Fatal("真实高度作者计划或单点净变化不符")
	}
	for _, redo := range []bool{false, true} {
		meta := editdoc.Meta{CommandID: fmt.Sprintf("wet-height-history-%v", redo), ExpectedRevision: doc.State().Revision}
		var change editdoc.ChangeSet
		if redo {
			change, err = doc.Redo(meta)
		} else {
			change, err = doc.Undo(meta)
		}
		if err != nil || change.Terrain == nil || !change.Terrain.Info().History || change.Terrain.Info().HistorySource != editdoc.TerrainHistoryHeightMaterial || change.Terrain.Info().Kind != editdoc.TerrainPlanTopology || change.Terrain.Info().RandomDraws != 0 || len(change.Points) != 1 {
			t.Fatal("scheduled高度历史误入cliff门或重跑作者", redo, err)
		}
		if redo {
			assertBody(want)
		} else {
			assertBody(before)
		}
	}
	if shoreChecks != 3 {
		t.Fatal("高度、Undo、Redo没有各自重新检查真实岸浪族", shoreChecks)
	}
	state := doc.State()
	err = holder.WithLegacyHeight(func() error {
		_, applyErr := doc.Apply(editdoc.Meta{CommandID: "wet-history-raw", ExpectedRevision: state.Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: -1}}})
		return applyErr
	})
	if !errors.Is(err, editdoc.ErrUnsupported) || doc.State() != state {
		t.Fatal("历史修复误放raw水域高度", err)
	}
	if _, err = doc.BeginBrush(editdoc.Meta{CommandID: "wet-cliff-begin", ExpectedRevision: state.Revision}, editdoc.BrushBegin{StrokeID: "wet-cliff", Tool: editdoc.BrushCliff, RulesID: p.Rules.ID, Size: 1, Shape: editdoc.BrushSquare, Cliff: &editdoc.CliffBrush{CliffID: p.Terrain.CliffIDs[0], Operation: editdoc.CliffRaiseOne}}); err != nil {
		t.Fatal(err)
	}
	state = doc.State()
	_, err = doc.StampBrush(editdoc.Meta{CommandID: "wet-cliff-stamp", ExpectedRevision: state.Revision}, editdoc.BrushStamp{StrokeID: "wet-cliff", Sequence: 1, World: [2]float64{0, 0}})
	if !errors.Is(err, editdoc.ErrUnsupported) || doc.State() != state {
		t.Fatal("高度历史修复误放未闭cliff水尾", err)
	}
	assertBody(want)
}
