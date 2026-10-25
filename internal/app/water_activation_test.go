package app

import (
	"crypto/sha256"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 真Document/目录来自既有受控冷夹具，另开新Doc以按生产顺序绑定Native与水；不伪造opaque Plan。
func r14WaterAppFixture(t *testing.T) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	p, old := r10AppFixtureSized(t, false, 33, true)
	raw, err := old.ReadOriginalMember("war3map.w3e")
	if err != nil {
		t.Fatal(err)
	}
	native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(raw), Width: 33, Height: 33, GroundCount: uint32(len(p.Terrain.GroundIDs)), CenterX: p.Terrain.CenterX, CenterY: p.Terrain.CenterY, DiskPoints: p.Scene.Terrain.Points, Limits: water.NativePointLimits{MaxOwnedBytes: 64 << 20, MaxWorkSteps: 4096}})
	if err != nil {
		t.Fatal(err)
	}
	p.Scene.NativePoints = native
	p.Rules.EnforceWaterLimits = true
	r5AttachWater(t, p)
	p.Water.Source.GroundRules.MaxHeight = p.Rules.MaxHeight
	p.Water.Source.Definitions[0].DeepLevel = p.PathingRules.Water.DeepLevelPathing
	waterKey, err := render.WaterCatalogHash(p.Water.Source)
	if err != nil {
		t.Fatal(err)
	}
	p.Water.Source.Phase.CatalogHash = waterKey
	p.Scene.Water = nil
	p.WaterPreparation = sceneimport.PreparationFact{State: "complete"}
	binding, err := render.NewTerrainWaterBinding(p.Water.Source)
	if err != nil {
		t.Fatal(err)
	}
	p.Scene.WaterResources = binding
	p.Shore = &sceneimport.PreparedShore{Key: render.AssetKey{83}, GatesKnown: true, Ground: p.Cliffs.Ground, Rules: water.ShoreRules{Enabled: false}}
	doc, err := editdoc.Open(old.State().SourcePath, editdoc.OpenOptions{DocumentID: "doc", WorkDir: t.TempDir(), BrushRules: &p.Rules, Random: r8AppProcess(t), TerrainPolicy: func(editdoc.TerrainIntent) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	if err = bindPreparedNative(doc, p); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	if err = bindPreparedTerrain(doc, p); err != nil {
		t.Fatal(err)
	}
	return p, doc
}

func TestR14ControllerWaterStagesActivationHistoryAndRecovery(t *testing.T) {
	p, doc := r14WaterAppFixture(t)
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	if clock.water == nil || clock.water.created || clock.water.input() != nil || clock.water.snapshot().Present {
		t.Fatal("Dormant预冷冒活动类型")
	}
	start := time.Unix(3000, 0)
	if changed, e := clock.water.advance(start, false); e != nil || changed {
		t.Fatal(e)
	}
	if changed, e := clock.water.advance(start.Add(time.Second), false); e != nil || changed || clock.water.states[0].UpdateSerial != 0 {
		t.Fatal("Dormant偷偷积分", e)
	}
	cp, surface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	before := p.Scene.NativePoints
	begin := editdoc.BrushBegin{StrokeID: "water", Tool: editdoc.BrushShallow, Size: 2, Shape: editdoc.BrushSquare, RulesID: p.Rules.ID, Water: &editdoc.WaterBrush{CliffID: p.Terrain.CliffIDs[0]}}
	if err = prepareWaterBegin(doc, p, &begin, 1); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.BeginBrush(editdoc.Meta{CommandID: "begin", ExpectedRevision: 1}, begin); err != nil {
		t.Fatal(err)
	}
	stamp := editdoc.BrushStamp{StrokeID: "water", Sequence: 1, World: [2]float64{0, 0}}
	result, err := doc.StampBrush(editdoc.Meta{CommandID: "stamp", ExpectedRevision: 1}, stamp)
	if err != nil {
		t.Fatal(err)
	}
	delta := result.Change
	i := delta.Terrain.Info()
	w, ok := delta.Terrain.WaterInfo()
	if delta.Noop || delta.Revision != 2 || delta.Terrain.StageCount() < 2 || i.AfterOrder <= i.BeforeOrder || i.RandomDraws != 81 || !ok || w.BeforeCreated || !w.AfterCreated || w.Origin != editdoc.TerrainWaterOriginDeepShallow || delta.Terrain.NativeBefore() != before || delta.Terrain.NativeAfter() == before {
		t.Fatal("完整三段/一次作者版/81原抽/ensure/Native身份", i, w)
	}
	converted, err := bridgeDelta(delta, p, 1)
	if err != nil {
		t.Fatal(err)
	}
	if converted.TerrainPlan != delta.Terrain || converted.NativePoints != delta.Native || converted.TerrainChanges&render.TerrainChangeWaterFlag == 0 || converted.TerrainChanges&render.TerrainChangeTopology == 0 {
		t.Fatal("桥未传同体原阶段或真实water位")
	}
	for _, change := range delta.Points {
		if change.After[4]&0x40 != 0 {
			if change.After[6]&15 != 1 {
				t.Fatal("独立浅水目标层不是1")
			}
		}
		if change.Before[5]&31 != change.After[5]&31 {
			t.Fatal("类型/变体覆盖了独立低5位")
		}
	}
	if err = acceptWaterTransition(clock, p, delta.Terrain); err != nil {
		t.Fatal(err)
	}
	if err = clock.water.advance(start.Add(1100*time.Millisecond), false); err != nil {
		t.Fatal(err)
	}
	phase := clock.water.states[0]
	if err = acceptWaterTransition(clock, p, delta.Terrain); err != nil || !sameWaterPhase(phase, clock.water.states[0]) {
		t.Fatal("同Order重试重置phase", err)
	}
	fresh := r6ClonePrepared(p)
	topology := *p.Cliffs.Topology
	fresh.Cliffs.Topology = &topology
	publishWaterMirror(fresh, clock, delta.Terrain)
	fresh.Cliffs.State = delta.Terrain.AfterSurface()
	fresh.Scene.Cliffs.State = fresh.Cliffs.State
	fresh.Scene.Blight.State = delta.Terrain.AfterBlight()
	blightCopy := *fresh.Blight
	blightCopy.State = delta.Terrain.AfterBlight()
	fresh.Blight = &blightCopy
	updatePreparedMirror(fresh, delta)
	fresh.Scene.Revision = delta.Revision
	if err = prepareRenderRecovery(p, fresh, 1, shadow, []renderTailEntry{{delta: &delta}}); err != nil {
		t.Fatal(err)
	}
	if _, err = prepareModelRecovery(clock, model, fresh, 1); err != nil {
		t.Fatal(err)
	}
	candidate, err := prepareCliffRecovery(p, fresh, 1, cp, surface, cp.Info().CatalogHash)
	if err != nil {
		t.Fatal(err)
	}
	candidate.abort()
	if cp.Info().NativePointsKey != render.AssetKey(before.Info().Key) || fresh.Scene.NativePoints.Info().Key != delta.Terrain.NativeAfter().Info().Key {
		t.Fatal("旧CP被最新normal/作者根倒写")
	}
	if _, err = doc.EndBrush(editdoc.Meta{CommandID: "end", ExpectedRevision: 2}, editdoc.BrushEnd{StrokeID: "water", LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	replay, err := doc.StampBrush(editdoc.Meta{CommandID: "stamp", ExpectedRevision: 1}, stamp)
	if err != nil || !replay.Change.Replayed || replay.Change.Terrain != nil || replay.Change.Native != nil {
		t.Fatal("memo重复阶段/ensure", err)
	}
	undo, err := doc.Undo(editdoc.Meta{CommandID: "undo", ExpectedRevision: 2})
	if err != nil {
		t.Fatal(err)
	}
	u, ok := undo.Terrain.WaterInfo()
	if !ok || !u.BeforeCreated || !u.AfterCreated || undo.Terrain.Info().HistorySource != editdoc.TerrainHistoryWater || !undo.Terrain.Info().History {
		t.Fatal("水历史来源或暖Created丢失")
	}
	if err = acceptWaterTransition(clock, p, undo.Terrain); err != nil {
		t.Fatal(err)
	}
	if !clock.water.created || clock.water.input() == nil || !sameWaterPhase(phase, clock.water.states[0]) {
		t.Fatal("Undo全干重置类型/phase")
	}
	redo, err := doc.Redo(editdoc.Meta{CommandID: "redo", ExpectedRevision: 3})
	if err != nil {
		t.Fatal(err)
	}
	if err = acceptWaterTransition(clock, p, redo.Terrain); err != nil {
		t.Fatal(err)
	}
	clone := clock.water.clone()
	if err = prepareWaterRecovery(clone, fresh); err != nil || clone == clock.water || !sameWaterPhase(phase, clone.states[0]) {
		t.Fatal("暖GPU恢复重解水phase", err)
	}
	t.Run("有界真实维护小值不膨胀", func(t *testing.T) {
		var trace []ShoreMaintenanceEvent
		truncated := false
		for n := 0; n < 300; n++ {
			trace, truncated = appendShoreMaintenance(trace, truncated, ShoreMaintenanceEvent{Order: uint64(n + 1), Kind: cliff.ScheduleShore, ActionOrdinal: 1})
		}
		if !truncated || len(trace) != 256 || trace[0].Order != 45 || trace[255].Order != 300 {
			t.Fatal("维护证据未显式截断或次序改变")
		}
		frozen := append([]ShoreMaintenanceEvent(nil), trace...)
		trace[0].Order = 0
		if reflect.DeepEqual(trace, frozen) {
			t.Fatal("只读副本别名")
		}
	})
}
