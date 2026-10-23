package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r6CapabilityState(t *testing.T, seed editdoc.SceneSeed) *PreparedCliffs {
	t.Helper()
	tr := seed.Terrain
	l, e := cliff.CompileLayout(cliff.GridInput{Width: uint32(tr.Width), Height: uint32(tr.Height), AuthorOrigin: cliff.Vec2{tr.CenterX, tr.CenterY}})
	if e != nil {
		t.Fatal(e)
	}
	g, e := water.CompileGround(water.GroundRules{MaxHeight: 1234})
	if e != nil {
		t.Fatal(e)
	}
	points := make([][7]byte, tr.Width*tr.Height)
	for n := range points {
		copy(points[n][:], tr.Points[n*7:n*7+7])
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: seed.DocID, Revision: seed.Revision, SourceSHA: sha256.Sum256(tr.Points)}, Ground: g, View: water.GroundView{Width: uint32(tr.Width), Height: uint32(tr.Height), Points: points, Deformation: water.GroundDeformationInactive}}
	ids := make([]cliff.FourCC, len(tr.GroundIDs))
	for n, id := range tr.GroundIDs {
		ids[n] = cliff.FourCC(id)
	}
	cs := make([]cliff.FourCC, len(tr.CliffIDs))
	for n, id := range tr.CliffIDs {
		cs[n] = cliff.FourCC(id)
	}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: l, Snapshot: snapshot, GroundIDs: ids, CliffIDs: cs, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	rows := make([]cliff.CliffTypeRow, 0)
	for _, r := range plan.RequiredCliffTypes() {
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, ModelStem: `Cliffs\Cliffs`, RampStem: `CliffTrans\CliffTrans`, GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}})
	}
	step, e := cliff.BeginSelection(plan, rows)
	for e == nil && step.Selection == nil {
		p := step.Probes[0]
		step, e = cliff.AdvanceSelection(step.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path}})
	}
	if e != nil {
		t.Fatal(e)
	}
	state, e := cliff.CompileCold(cliff.ColdInput{Layout: l, Snapshot: snapshot, Selection: step.Selection, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	return &PreparedCliffs{State: state, Ground: g}
}
func TestR6SceneImportCliffHeightPolicyKeepsMaterialAndUnsafeConsumersBlocked(t *testing.T) {
	seed := ordinarySeed()
	seed.Terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}
	seed.Terrain.CliffIDs = [][4]byte{{'C', 'L', 'I', 'F'}}
	seed.Terrain.Points[(12*25+12)*7+6] = 3
	i, _, _ := r6CliffImporter(nil)
	ready := r6CapabilityState(t, seed)
	m, e := i.newCapabilityManifest(seed, nil, capabilityPreparation{Cliffs: ready})
	if e != nil {
		t.Fatal(e)
	}
	index := 12*25 + 12
	var before [7]byte
	copy(before[:], seed.Terrain.Points[index*7:index*7+7])
	height := before
	height[0]++
	point := editdoc.TerrainPointChange{X: 12, Y: 12, Before: before, After: height}
	intent := editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}, DirtyChunks: []editdoc.DirtyChunk{{X: 3, Y: 3, Mask: editdoc.DirtyGeometry | editdoc.DirtyCliff | editdoc.DirtyPathing}}}
	if e = r8CheckTerrain(t, seed, m, intent); e != nil {
		t.Fatal("完整dry普通崖没有窄放行", e)
	}
	material := point
	material.After = before
	material.After[4] = 1
	intent.Points = []editdoc.TerrainPointChange{material}
	if e = r8CheckTerrain(t, seed, m, intent); e == nil || !strings.Contains(e.Error(), "悬崖层边界") {
		t.Fatal("新高度资格放开旧材质复杂halo")
	}
	// 公开作者目前没有同点height＋material写入口；此处只验真实height View的双域资格。
	dualDomain := editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}, DirtyChunks: []editdoc.DirtyChunk{{X: 3, Y: 3, Mask: editdoc.DirtyGeometry | editdoc.DirtyCliff | editdoc.DirtyPathing | editdoc.DirtyGroundMaterial}}}
	if e = r8CheckTerrain(t, seed, m, dualDomain); e == nil || !strings.Contains(e.Error(), "悬崖层边界") {
		t.Fatal("真实height候选加material dirty未查两域资格", e)
	}
	for _, change := range []func(*[7]byte){func(p *[7]byte) { p[1] ^= 0x40 }, func(p *[7]byte) { p[2]++ }, func(p *[7]byte) { p[3]++ }, func(p *[7]byte) { p[4] ^= 0x10 }, func(p *[7]byte) { p[5] ^= 0x20 }, func(p *[7]byte) { p[6]++ }} {
		v := point
		v.After = before
		change(&v.After)
		if e = r8CheckTerrain(t, seed, m, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{v}}, "尚未支持的作者位"); !errors.Is(e, editdoc.ErrUnsupported) || !strings.Contains(e.Error(), "尚未支持的作者位") {
			t.Fatal("新准入写入非low14作者位", v, e)
		}
	}
	// 0x20已是有条件作者域；用真实A候选核缺Blight资源，不能用texture Noop冒检查。
	if m.BlightReady() {
		t.Fatal("资源拒例必须保持Blight未准备前置")
	}
	resourceCalls := 0
	blightDoc := r8PolicyDoc(t, seed, r8PolicyRules(seed.Terrain.GroundIDs), func(v editdoc.TerrainIntent) error {
		if len(v.Points) != 0 {
			resourceCalls++
			hasBlight := false
			for _, p := range v.Points {
				before, after, err := v.View.Point(p.X, p.Y)
				if err != nil || before != p.Before || after != p.After {
					t.Fatal("荒芜资源负例没有真实完整View", err)
				}
				hasBlight = hasBlight || (p.Before[4]^p.After[4])&0x20 != 0
			}
			if !hasBlight {
				t.Fatal("荒芜资源负例成了非20位或Noop候选")
			}
		}
		return m.CheckTerrain(v)
	})
	// 完整after先由邻点资格读到中心20位，合法地先于中心本点资源门拒绝。
	if _, e = r8PolicyStamp(t, blightDoc, "missing-resource", false); resourceCalls != 1 || !errors.Is(e, editdoc.ErrUnsupported) || !strings.Contains(e.Error(), "荒芜作者消费者未闭或资源未准备") {
		t.Fatal("真实荒芜完整邻域未按未准备资源拒绝", resourceCalls, e)
	}
	if state := blightDoc.State(); state.Revision != 1 || state.HistoryBytes != 0 || state.StrokeSequence != 0 || state.PathingTouched {
		t.Fatal("资源拒例仍提交了作者或派生", state)
	}
	for _, flag := range []byte{0x20, 0x40} {
		unsafe := seed
		unsafe.Terrain.Points = bytes.Clone(seed.Terrain.Points)
		unsafe.Terrain.Points[(11*25+12)*7+4] |= flag
		other := r6CapabilityState(t, unsafe)
		blocked, e := i.newCapabilityManifest(unsafe, nil, capabilityPreparation{Cliffs: other})
		if e != nil {
			t.Fatal(e)
		}
		if e = r8CheckTerrain(t, unsafe, blocked, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}}); e == nil {
			t.Fatal("完整读闭包漏water/blight", flag)
		}
	}
	stats := m.Stats()
	if !stats.CliffsPrepared || stats.HeightSupportedCells <= stats.SupportedCells {
		t.Fatal("双表统计没有分层", stats)
	}
	stats.HeightRejected["mutation"] = 1
	if m.Stats().HeightRejected["mutation"] != 0 {
		t.Fatal("height统计可改内部表")
	}
	// 有实际special时保持旧干陆height，不能凭已知/None footprint放新cliff扩展。
	for _, knownNone := range []bool{false, true} {
		special := *ready
		special.Manifest.Special = []cliff.SpecialTerrain{{KnownNone: knownNone, FootprintWidth: 4, FootprintHeight: 4}}
		kept, e := i.newCapabilityManifest(seed, nil, capabilityPreparation{Cliffs: &special})
		if e != nil {
			t.Fatal(e)
		}
		if r8CheckTerrain(t, seed, kept, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}}) == nil {
			t.Fatal("special仅凭footprint扩新cliff height")
		}
		oldPoint := editdoc.TerrainPointChange{X: 2, Y: 2, Before: [7]byte{0, 0x20, 0, 0, 0, 0, 2}, After: [7]byte{1, 0x20, 0, 0, 0, 0, 2}}
		if e = r8CheckTerrain(t, seed, kept, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{oldPoint}}); e != nil {
			t.Fatal("special资料追溯收紧旧干陆height", e)
		}
	}

	legacy, e := i.newCapabilityManifest(seed, nil)
	if e != nil {
		t.Fatal(e)
	}
	if r8CheckTerrain(t, seed, legacy, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}}) == nil {
		t.Fatal("没有R6 prepared也放行崖坡")
	}
}
