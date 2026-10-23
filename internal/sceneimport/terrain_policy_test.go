package sceneimport

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r8PolicyRules(ids [][4]byte) editdoc.BrushRules {
	r := editdoc.BrushRules{ID: "r8-policy", MinHeight: -2048, MaxHeight: 8191, MaxSlope: 512, Blight: &editdoc.BlightBrushRules{DCT: editdoc.BuildBlightDCT(100, 100, 100, 100, 100)}}
	for n, id := range ids {
		r.Blight.Ground = append(r.Blight.Ground, editdoc.BlightGroundRule{ID: id, Present: true, Priority: int32(2 - n)})
	}
	for n := range r.TextureWeights {
		r.TextureWeights[n] = 1
	}
	return r
}
func r8PolicySeed(size int) editdoc.SceneSeed {
	return editdoc.SceneSeed{DocID: "doc", Revision: 1, Terrain: editdoc.TerrainSeed{Version: 11, MainTileset: 'L', Width: size, Height: size, GroundIDs: [][4]byte{{'L', 'd', 'r', 't'}, {'L', 'd', 'r', 'o'}}, Points: bytes.Repeat([]byte{0, 32, 0, 0, 0, 0, 2}, size*size)}}
}
func r8Preparation(t *testing.T, seed editdoc.SceneSeed) capabilityPreparation {
	t.Helper()
	c := capabilityPreparation{Rules: r8PolicyRules(seed.Terrain.GroundIDs), Cliffs: r6CapabilityState(t, seed)}
	profile := render.DefaultBlightProfile(render.DefaultGroundProfile())
	binding := render.BlightTextureBinding{Texture: render.AssetKey{61}, SourceKey: render.LogicalSourceKey{62}, NativeSamplerFlags: 1}
	key, err := render.BlightResourceKey(binding, render.BlightNativeNullFallback, false, profile)
	if err != nil {
		t.Fatal(err)
	}
	d, err := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: key, UVQualityCache: profile.Ground.UVQualityCache})
	if err != nil {
		t.Fatal(err)
	}
	points := make([][7]byte, seed.Terrain.Width*seed.Terrain.Height)
	for n := range points {
		copy(points[n][:], seed.Terrain.Points[n*7:n*7+7])
	}
	state, err := blight.CompileCold(blight.ColdInput{Definition: d, Surface: c.Cliffs.State, Ground: cliff.GroundSnapshot{Stamp: c.Cliffs.State.Info().GroundStamp, Ground: c.Cliffs.Ground, View: water.GroundView{Width: uint32(seed.Terrain.Width), Height: uint32(seed.Terrain.Height), Points: points, Deformation: water.GroundDeformationInactive}}, Limits: blight.Limits{MaxPoints: uint64(len(points)), MaxQuads: uint64((seed.Terrain.Width - 1) * (seed.Terrain.Height - 1)), MaxOwnedBytes: 1 << 26, MaxExportBytes: 1 << 26}})
	if err != nil {
		t.Fatal(err)
	}
	c.Blight = &PreparedBlight{Definition: d, State: state, CatalogHash: render.AssetKey{63}, Manifest: BlightManifest{Binding: binding, Outcome: render.BlightNativeNullFallback, Profile: profile}}
	return c
}
func r8PolicyDoc(t *testing.T, seed editdoc.SceneSeed, rules editdoc.BrushRules, policy editdoc.TerrainPolicy) *editdoc.Document {
	t.Helper()
	tr := seed.Terrain
	if len(tr.GroundIDs) == 0 {
		tr.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}}
	}
	if rules.ID == "" {
		rules = r8PolicyRules(tr.GroundIDs)
	}
	terrain := (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: int32(tr.Width), Height: int32(tr.Height), CenterX: tr.CenterX, CenterY: tr.CenterY, GroundIDs: tr.GroundIDs, CliffIDs: tr.CliffIDs, Points: tr.Points}).Build()
	doo := make([]byte, 24)
	copy(doo, "W3do")
	doo[4], doo[8] = 8, 11
	path := filepath.Join(t.TempDir(), "policy.w3x")
	r8Archive(t, path, resourceMap{"war3map.w3e": terrain, "war3map.doo": doo})
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	doc, err := editdoc.Open(path, editdoc.OpenOptions{DocumentID: seed.DocID, WorkDir: t.TempDir(), BrushRules: &rules, TerrainPolicy: policy, Random: random})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	x0, y0, x1, y1 := tr.CenterX, tr.CenterY, tr.CenterX+float32(tr.Width-1)*128, tr.CenterY+float32(tr.Height-1)*128
	pathing := editdoc.PathingRules{ID: "r8-policy-pathing", DocID: seed.DocID, Revision: 1, Bounds: [4][2]float32{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}}
	seen := map[[4]byte]bool{}
	for _, id := range tr.GroundIDs {
		if !seen[id] {
			pathing.Ground = append(pathing.Ground, editdoc.GroundPathingRule{ID: id, Buildable: 1, Walkable: 1, Flyable: 1})
			seen[id] = true
		}
	}
	if err = doc.BindPathingRules(pathing); err != nil {
		t.Fatal(err)
	}
	return doc
}

// 旧合同通过真实A候选回调借View，绝不在C构造租约或以nil先挡负例。
func r8CheckTerrain(t *testing.T, seed editdoc.SceneSeed, m *CapabilityManifest, want editdoc.TerrainIntent) error {
	return r8CheckTerrainWith(t, seed, want, m.CheckTerrain)
}
func r8CheckTerrainWith(t *testing.T, seed editdoc.SceneSeed, want editdoc.TerrainIntent, check editdoc.TerrainPolicy) error {
	t.Helper()
	called := false
	var result error
	policy := func(actual editdoc.TerrainIntent) error {
		if len(actual.Points) == 0 && len(actual.DirtyChunks) == 0 {
			return nil
		}
		called = true
		candidate := want
		candidate.View = actual.View
		candidate.Points = append([]editdoc.TerrainPointChange(nil), want.Points...)
		for n, p := range candidate.Points {
			if p.Before == ([7]byte{}) && p.After == ([7]byte{}) {
				for _, net := range actual.Points {
					if net.X == p.X && net.Y == p.Y {
						candidate.Points[n] = net
					}
				}
			}
		}
		result = check(candidate)
		return result
	}
	rules := r8PolicyRules(seed.Terrain.GroundIDs)
	if len(seed.Terrain.GroundIDs) == 0 {
		rules = r8PolicyRules([][4]byte{{'L', 'd', 'r', 't'}})
	}
	doc := r8PolicyDoc(t, seed, rules, policy)
	p := editdoc.TerrainPointChange{X: 2, Y: 2}
	if len(want.Points) > 0 {
		p = want.Points[0]
	}
	beforeRaw := int32(p.Before[0]) | int32(p.Before[1]&63)<<8
	afterRaw := int32(p.After[0]) | int32(p.After[1]&63)<<8
	material := (p.Before[4]^p.After[4])&0x2f != 0 || (p.Before[5]^p.After[5])&31 != 0
	if material && beforeRaw == afterRaw && len(seed.Terrain.GroundIDs) > int(p.After[4]&15) {
		_, err := doc.BeginBrush(editdoc.Meta{CommandID: "begin", ExpectedRevision: 1}, editdoc.BrushBegin{StrokeID: "carrier", Tool: editdoc.BrushTexture, Size: 1, Shape: editdoc.BrushSquare, RulesID: rules.ID, Texture: &editdoc.TextureBrush{GroundID: seed.Terrain.GroundIDs[p.After[4]&15], Variation: int32(p.After[5] & 31)}})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = doc.StampBrush(editdoc.Meta{CommandID: "stamp", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "carrier", Sequence: 1, World: [2]float64{float64(seed.Terrain.CenterX) + float64(p.X)*128, float64(seed.Terrain.CenterY) + float64(p.Y)*128}})
	} else {
		delta := afterRaw - beforeRaw
		if delta == 0 {
			delta = 1
		}
		_, _ = doc.Apply(editdoc.Meta{CommandID: "carrier", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{p.X, p.Y, p.X, p.Y}, DeltaRaw: delta}}})
	}
	if !called {
		t.Fatal("旧合同未进入真实作者policy候选")
	}
	return result
}

func r8PolicyStamp(t *testing.T, doc *editdoc.Document, stroke string, shift bool) (editdoc.BrushReceipt, error) {
	t.Helper()
	revision := doc.State().Revision
	_, err := doc.BeginBrush(editdoc.Meta{CommandID: stroke + "-begin", ExpectedRevision: revision}, editdoc.BrushBegin{StrokeID: stroke, Tool: editdoc.BrushBlight, Size: 1, Shape: editdoc.BrushSquare, RulesID: "r8-policy"})
	if err != nil {
		return editdoc.BrushReceipt{}, err
	}
	receipt, err := doc.StampBrush(editdoc.Meta{CommandID: stroke + "-stamp", ExpectedRevision: revision}, editdoc.BrushStamp{StrokeID: stroke, Sequence: 1, World: [2]float64{8 * 128, 8 * 128}, Shift: shift})
	_, endErr := doc.EndBrush(editdoc.Meta{CommandID: stroke + "-end", ExpectedRevision: doc.State().Revision}, editdoc.BrushEnd{StrokeID: stroke, LastSequence: doc.State().StrokeSequence})
	if err == nil {
		err = endErr
	}
	return receipt, err
}
func TestR8SceneImportDynamicBlightPolicyWithRealViews(t *testing.T) {
	seed := r8PolicySeed(25)
	prep := r8Preparation(t, seed)
	i, _ := ruleImporter()
	m, err := i.newCapabilityManifest(seed, nil, prep)
	if err != nil {
		t.Fatal(err)
	}
	doc := r8PolicyDoc(t, seed, prep.Rules, m.CheckTerrain)
	set, err := r8PolicyStamp(t, doc, "set", false)
	if err != nil || len(set.Change.Points) != 25 {
		t.Fatal("实际set未过完整动态门", err, len(set.Change.Points))
	}
	_, err = doc.Apply(editdoc.Meta{CommandID: "height-block", ExpectedRevision: 2}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 256}}})
	if !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "荒芜") {
		t.Fatal("新置后仍按冷表允许高度", err)
	}
	if _, err = r8PolicyStamp(t, doc, "clear", true); err != nil {
		t.Fatal("clear被冷blight烙印阻止", err)
	}
	if _, err = doc.Apply(editdoc.Meta{CommandID: "height", ExpectedRevision: 3}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 256}}}); err != nil {
		t.Fatal("清后没有恢复高度资格", err)
	}
	for n := 0; n < 3; n++ {
		if _, err = doc.Undo(editdoc.Meta{CommandID: fmt.Sprintf("undo%d", n), ExpectedRevision: doc.State().Revision}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = doc.Redo(editdoc.Meta{CommandID: "redo-set", ExpectedRevision: doc.State().Revision}); err != nil {
		t.Fatal(err)
	}
	cold := r8PolicySeed(25)
	cold.Terrain.Points[(8*25+8)*7+4] = 0x20
	coldPrep := r8Preparation(t, cold)
	coldM, err := i.newCapabilityManifest(cold, nil, coldPrep)
	if err != nil {
		t.Fatal(err)
	}
	coldDoc := r8PolicyDoc(t, cold, coldPrep.Rules, coldM.CheckTerrain)
	if _, err = r8PolicyStamp(t, coldDoc, "cold-clear", true); err != nil {
		t.Fatal(err)
	}
	if _, err = coldDoc.Apply(editdoc.Meta{CommandID: "cold-height", ExpectedRevision: 2}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}}); err != nil {
		t.Fatal("原冷荒芜清除后永久禁用", err)
	}
}

func TestR8SceneImportHeightFullHaloAndResourceReadiness(t *testing.T) {
	seed := r8PolicySeed(17)
	seed.Terrain.Points[(2*17+2)*7+4] = 0x20
	i, _ := ruleImporter()
	prep := r8Preparation(t, seed)
	m, err := i.newCapabilityManifest(seed, nil, prep)
	if err != nil || !m.BlightReady() {
		t.Fatal("合法native NULL不算准备", err)
	}
	for _, xy := range [][2]int{{13, 13}, {14, 14}} {
		doc := r8PolicyDoc(t, seed, prep.Rules, m.CheckTerrain)
		_, err = doc.Apply(editdoc.Meta{CommandID: "height", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{xy[0], xy[1], xy[0], xy[1]}, DeltaRaw: 1}}})
		if xy[0] == 13 && (!errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "荒芜")) {
			t.Fatal("完整NativeVisit/ValueReverse远端资格未读", err)
		}
		if xy[0] == 14 && err != nil {
			t.Fatal("合法远点被全图门拒", err)
		}
	}
	plain := r8PolicySeed(25)
	missing := r8Preparation(t, plain)
	missing.Blight = nil
	blocked, err := i.newCapabilityManifest(plain, nil, missing)
	if err != nil || blocked.BlightReady() {
		t.Fatal("nil冒实际NULL准备", err)
	}
	doc := r8PolicyDoc(t, plain, missing.Rules, blocked.CheckTerrain)
	if _, err = r8PolicyStamp(t, doc, "blocked", false); !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "资源未完整准备") {
		t.Fatal("仅规则对象开放20位", err)
	}
	waterSeed := r8PolicySeed(25)
	waterSeed.Terrain.Points[(8*25+8)*7+4] = 0x60
	waterPrep := r8Preparation(t, waterSeed)
	waterM, err := i.newCapabilityManifest(waterSeed, nil, waterPrep)
	if err != nil {
		t.Fatal(err)
	}
	point := editdoc.TerrainPointChange{X: 8, Y: 8, Before: [7]byte{0, 32, 0, 0, 0x60, 0, 2}, After: [7]byte{1, 32, 0, 0, 0x60, 0, 2}}
	if err = r8CheckTerrain(t, waterSeed, waterM, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}}); err == nil || !strings.Contains(err.Error(), "岸线") {
		t.Fatal("去blight掩盖其它静态原因", err)
	}
}

func TestR8SceneImportViewIdentityAndSemanticFailures(t *testing.T) {
	seed := r8PolicySeed(25)
	prep := r8Preparation(t, seed)
	i, _ := ruleImporter()
	m, err := i.newCapabilityManifest(seed, nil, prep)
	if err != nil {
		t.Fatal(err)
	}
	var borrowed *editdoc.TerrainPolicyView
	calls := 0
	policy := func(v editdoc.TerrainIntent) error {
		if len(v.Points) == 0 {
			return nil
		}
		calls++
		borrowed = v.View
		bad := v
		bad.View = nil
		if !errors.Is(m.CheckTerrain(bad), editdoc.ErrPolicyView) {
			t.Fatal("缺View未分层")
		}
		for _, foreign := range []CapabilityManifest{func() CapabilityManifest { x := *m; x.docID = "foreign"; return x }(), func() CapabilityManifest { x := *m; x.width++; return x }()} {
			if foreign.CheckTerrain(v) == nil {
				t.Fatal("错Doc/尺寸View被接纳")
			}
		}
		bad = v
		bad.Points = append([]editdoc.TerrainPointChange(nil), v.Points...)
		bad.Points[0].Before[0] ^= 1
		if err := m.CheckTerrain(bad); err == nil || !strings.Contains(err.Error(), "净证") {
			t.Fatal("View与完整净证不符未拒", err)
		}
		if _, _, err := v.View.Point(-1, 0); !errors.Is(err, editdoc.ErrInvalidEdit) {
			t.Fatal("借用越界被夹边", err)
		}
		return m.CheckTerrain(v)
	}
	doc := r8PolicyDoc(t, seed, prep.Rules, policy)
	for n := 0; n < 2; n++ {
		if _, err = doc.Apply(editdoc.Meta{CommandID: fmt.Sprint(n), ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 1}}}); err != nil {
			t.Fatal("BaseRevision被强等冷代", err)
		}
	}
	if calls != 2 {
		t.Fatal("没有真实调用期View")
	}
	if _, err = borrowed.Info(); !errors.Is(err, editdoc.ErrPolicyView) {
		t.Fatal("返回后仍可读租约", err)
	}
}
