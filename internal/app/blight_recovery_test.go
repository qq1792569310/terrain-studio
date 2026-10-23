package app

import (
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r7RecoveryBlight(t *testing.T, p *sceneimport.Prepared) {
	t.Helper()
	profile := render.DefaultBlightProfile(p.Scene.GroundProfile)
	binding := render.BlightTextureBinding{Texture: render.AssetKey{97}, SourceKey: render.LogicalSourceKey{98}, NativeSamplerFlags: 14}
	key, e := render.BlightResourceKey(binding, render.BlightOrdinary, false, profile)
	if e != nil {
		t.Fatal(e)
	}
	d, e := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: key, UVQualityCache: p.Scene.GroundProfile.UVQualityCache})
	if e != nil {
		t.Fatal(e)
	}
	layout := p.Cliffs.State.Layout().Info()
	s, e := blight.CompileCold(blight.ColdInput{Definition: d, Surface: p.Cliffs.State, Ground: cliff.GroundSnapshot{Stamp: p.Cliffs.State.Info().GroundStamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Deformation: water.GroundDeformationInactive}}, Limits: blight.Limits{MaxPoints: uint64(layout.Width) * uint64(layout.Height), MaxQuads: uint64(layout.CellWidth) * uint64(layout.CellHeight), MaxOwnedBytes: 1 << 24, MaxExportBytes: 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	p.Scene.Blight = &render.BlightSource{Definition: d, State: s, Texture: binding, Outcome: render.BlightOrdinary, Profile: profile}
	p.Scene.Environment = render.EnvironmentState{Revision: 7, ShowBlight: false}
	p.Blight = &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{99}, Definition: d, State: s, Manifest: sceneimport.BlightManifest{Binding: binding, Outcome: render.BlightOrdinary, Profile: profile}}
	p.Scene.Textures = append(p.Scene.Textures, render.TextureAsset{Key: binding.Texture, Sampling: render.SamplingNativeBlight, NativeSamplerFlags: 14, RepeatU: true, RepeatV: true, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}}}})
}
func TestR7BlightRecoveryCatalogAndFullTail(t *testing.T) {
	p := r6AppPrepared(t, 19, 19, [2]float32{})
	r7RecoveryBlight(t, p)
	cp, surface, e := prepareColdCliffState(p)
	if e != nil {
		t.Fatal(e)
	}
	clock, model, shadow, e := prepareColdModelState(p)
	if e != nil {
		t.Fatal(e)
	}
	fresh := r6ClonePrepared(p)
	fresh.Blight = new(sceneimport.PreparedBlight)
	*fresh.Blight = *p.Blight
	var tail []renderTailEntry
	for revision := uint64(2); revision <= 5; revision++ {
		d := editdoc.ChangeSet{DocID: "doc", BaseRevision: revision - 1, Revision: revision}
		for n := 0; n < 300; n++ {
			before := fresh.Scene.Terrain.Points[n]
			after := before
			after[0]++
			d.Points = append(d.Points, editdoc.TerrainPointChange{X: n % 19, Y: n / 19, Before: before, After: after})
			fresh.Scene.Terrain.Points[n] = after
			copy(fresh.GroundBytes[n*7:], after[:])
		}
		fresh.Scene.Revision = revision
		tail = append(tail, renderTailEntry{delta: &d})
	}
	if e = restoreTerrainView(p, fresh); e != nil {
		t.Fatal(e)
	}
	if e = prepareRenderRecovery(p, fresh, 1, shadow, tail); e != nil {
		t.Fatal(e)
	}
	if _, e = prepareModelRecovery(clock, model, fresh, 1); e != nil {
		t.Fatal(e)
	}
	plan, e := prepareCliffRecovery(p, fresh, 1, cp, surface, cp.Info().CatalogHash)
	if e != nil {
		t.Fatal(e)
	}
	defer plan.abort()
	if fresh.Scene.CliffRecovery != cp || len(fresh.Scene.PendingCliffChanges) != 4 || fresh.Scene.Environment.Revision != 7 || fresh.Scene.Environment.ShowBlight {
		t.Fatal("第四CP/冷默认覆盖或tail缺失")
	}
	for _, d := range fresh.Scene.PendingCliffChanges {
		if len(d.Terrain) != 300 {
			t.Fatal("沿Job小摘要截断tail")
		}
	}
	if p.Scene.Revision != 1 || p.Scene.Terrain.Points[0][0] != 0 {
		t.Fatal("恢复候选改变真实基底")
	}
	fresh.Blight.CatalogHash[0]++
	if restoreTerrainView(p, fresh) == nil {
		t.Fatal("漂移荒芜目录被接纳")
	}
}
