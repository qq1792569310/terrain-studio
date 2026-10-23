package app

import (
	"bytes"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func r6ClonePrepared(p *sceneimport.Prepared) *sceneimport.Prepared {
	q := *p
	q.GroundBytes = bytes.Clone(p.GroundBytes)
	q.Scene.Terrain.Points = append([][7]byte(nil), p.Scene.Terrain.Points...)
	q.Cliffs = new(sceneimport.PreparedCliffs)
	*q.Cliffs = *p.Cliffs
	q.Scene.Cliffs = new(render.CliffSource)
	*q.Scene.Cliffs = *p.Scene.Cliffs
	q.Placements = map[editdoc.Handle]editdoc.Placement{}
	for k, v := range p.Placements {
		q.Placements[k] = v
	}
	return &q
}
func TestR6ControllerCliffRecoveryPreservesHotStateAndWholeTail(t *testing.T) {
	p := r6AppPrepared(t, 19, 19, [2]float32{-1024, -1024})
	_, surface, e := prepareColdCliffState(p)
	if e != nil {
		t.Fatal(e)
	}
	r6SurfaceUpdate(t, p, surface, 20, 64)
	hotKey := surface.state.Info().Key
	cp, e := render.NewCliffRecoveryState(p.Scene)
	if e != nil {
		t.Fatal(e)
	}
	clock, model, shadow, e := prepareColdModelState(p)
	if e != nil {
		t.Fatal(e)
	}
	fresh := r6ClonePrepared(p)
	var tail []renderTailEntry
	for r := uint64(3); r <= 6; r++ {
		d := editdoc.ChangeSet{DocID: "doc", BaseRevision: r - 1, Revision: r}
		for n := 0; n < 300; n++ {
			before := fresh.Scene.Terrain.Points[n]
			after := before
			after[0]++
			d.Points = append(d.Points, editdoc.TerrainPointChange{X: n % 19, Y: n / 19, Before: before, After: after})
			fresh.Scene.Terrain.Points[n] = after
			copy(fresh.GroundBytes[n*7:], after[:])
		}
		tail = append(tail, renderTailEntry{delta: &d})
		fresh.Scene.Revision = r
	}
	if e = prepareRenderRecovery(p, fresh, 2, shadow, tail); e != nil {
		t.Fatal(e)
	}
	if _, e = prepareModelRecovery(clock, model, fresh, 2); e != nil {
		t.Fatal(e)
	}
	plan, e := prepareCliffRecovery(p, fresh, 2, cp, surface, cp.Info().CatalogHash)
	if e != nil {
		t.Fatal(e)
	}
	defer plan.abort()
	if surface.state.Info().Key != hotKey || len(fresh.Scene.PendingCliffChanges) != 4 || fresh.Scene.CliffRecovery != cp || fresh.Scene.CliffRecovery.Info().StateKey != render.AssetKey(hotKey) {
		t.Fatal("恢复把hot几何冷重建/提前发布")
	}
	for _, d := range fresh.Scene.PendingCliffChanges {
		if len(d.Terrain) != 300 {
			t.Fatal("恢复沿Job摘要截断", len(d.Terrain))
		}
	}
	if p.Scene.Revision != 2 || p.Scene.Terrain.Points[0][0] != 0 {
		t.Fatal("tail改变已接纳base")
	}
}
func TestR6ControllerCliffRecoveryRejectsCatalogOrCheckpointDrift(t *testing.T) {
	p := r6AppPrepared(t, 5, 5, [2]float32{})
	cp, surface, e := prepareColdCliffState(p)
	if e != nil {
		t.Fatal(e)
	}
	clock, model, shadow, e := prepareColdModelState(p)
	if e != nil {
		t.Fatal(e)
	}
	fresh := r6ClonePrepared(p)
	if e = prepareRenderRecovery(p, fresh, 1, shadow, nil); e != nil {
		t.Fatal(e)
	}
	if _, e = prepareModelRecovery(clock, model, fresh, 1); e != nil {
		t.Fatal(e)
	}
	if plan, e := prepareCliffRecovery(p, fresh, 1, cp, surface, cp.Info().CatalogHash); e != nil {
		t.Fatal(e)
	} else {
		plan.abort()
	}
	for _, tc := range []struct {
		name   string
		change func(*sceneimport.Prepared)
	}{{"catalog", func(p *sceneimport.Prepared) { p.Cliffs.CatalogHash[0]++ }}, {"ledger", func(p *sceneimport.Prepared) { p.Cliffs.CatalogBytes++ }}, {"source", func(p *sceneimport.Prepared) { p.Scene.DocID = "other" }}, {"modelbase", func(p *sceneimport.Prepared) { p.Scene.ModelRecovery = nil }}} {
		t.Run(tc.name, func(t *testing.T) {
			bad := r6ClonePrepared(fresh)
			tc.change(bad)
			if _, e := prepareCliffRecovery(p, bad, 1, cp, surface, cp.Info().CatalogHash); e == nil {
				t.Fatal("恢复漂移未拒")
			}
			if surface.checkStamp("doc", 1) != nil {
				t.Fatal("失败改变原surface")
			}
		})
	}
	wrong := cp.Info().CatalogHash
	wrong[0]++
	if _, e = prepareCliffRecovery(p, fresh, 1, cp, surface, wrong); e == nil {
		t.Fatal("另一个完整catalog checkpoint被接纳")
	}
}
func TestR6ControllerCliffInitialGPUFailureKeepsRealColdBase(t *testing.T) {
	p := r6AppPrepared(t, 5, 5, [2]float32{})
	cliffCP, surface, e := prepareColdCliffState(p)
	if e != nil {
		t.Fatal(e)
	}
	clock, model, shadow, e := prepareColdModelState(p)
	if e != nil {
		t.Fatal(e)
	}
	doc := &editdoc.Document{}
	candidate := event{doc: doc, prepared: p, modelClock: clock, modelRecovery: model, cliffRecovery: cliffCP, surface: surface}
	c := &Controller{}
	if !c.preserveInitialRenderBase(candidate, shadow, Camera{Revision: 9}) || c.doc != doc || c.surface != nil || c.surfaceBase != surface || c.cliffRecovery != cliffCP || c.cliffCatalog != cliffCP.Info().CatalogHash || !c.renderBlocked || c.mirrorRevision != 1 {
		t.Fatal("GPU失败冒已接纳画面或丢真冷基底")
	}
	if c.preserveInitialRenderBase(candidate, shadow, Camera{}) {
		t.Fatal("失败候选覆盖现有作者")
	}
	bad := candidate
	bad.surface = nil
	other := &Controller{}
	if other.preserveInitialRenderBase(bad, shadow, Camera{}) || other.doc != nil {
		t.Fatal("缺surface也签发初始基底")
	}
	if c.renderWriteAllowed("doc", 0) == nil {
		t.Fatal("初次GPU失败后仍可继续作者写入")
	}
}
