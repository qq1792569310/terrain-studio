package app

import (
	"bytes"
	"context"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
)

// 真实SLK/DOO/MDL准备及作者事务；内部key/anchor只观察既有FIFO实例和播放锚点，不冒GPU呈现。
func TestPlacementAttributeBridge(t *testing.T) {
	id := [4]byte{'R', '0', '9', '2'}
	prepared, doc := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		files[`doodads\doodads.slk`] = []byte("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"file\"\nC;X3;K\"numVar\"\nC;X4;K\"pathTex\"\nC;X5;K\"shadow\"\nC;X1;Y2;K\"R092\"\nC;X2;K\"r92-attributes\"\nC;X3;K2\nC;X4;K\"_\"\nC;X5;K0\n")
		files["r92-attributes0.mdl"] = r16AppSource(true, true, true)
		files["r92-attributes1.mdl"] = bytes.ReplaceAll(files["r92-attributes0.mdl"], []byte("static HeightAbove 1"), []byte("static HeightAbove 2"))
		files["native.tga"] = bytes.Clone(files["pixel.tga"])
		file, err := doo.Parse(files["war3map.doo"])
		if err != nil {
			t.Fatal(err)
		}
		file.Entries = []doo.Entry{
			{TypeID: id, X: 0, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 0xa2, Life: 255, ItemTable: -1, UniqueID: 1},
			{TypeID: id, Variation: 1, X: 256, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: 2},
		}
		files["war3map.doo"], err = file.Build()
		if err != nil {
			t.Fatal(err)
		}
	})
	ctx := context.Background()
	runtime := r16AppOwner(t, &r16AppTicks{})
	t.Cleanup(func() { _ = runtime.Close() })
	prepared, doc = r16BootstrapAuthorDocument(t, runtime, prepared, doc)
	profile0, ok0 := prepared.FindProfile(id, 0)
	profile1, ok1 := prepared.FindProfile(id, 1)
	if !ok0 || !ok1 || !profile0.Editable || !profile1.Editable || profile0.Asset == profile1.Asset || profile0.ModelSourceKey == profile1.ModelSourceKey || profile0.Flags != 2 || profile0.Life != 255 {
		t.Fatal("合法双变体及默认值夹具未到达目标", profile0, profile1)
	}
	fx, err := runtime.installEffects(ctx, prepared, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.retireEffects(ctx, fx) })
	clock := r13EffectClock(t, prepared)
	surface, err := newTerrainSurface(prepared)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(100, 0)
	if err := clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	if err := clock.advance(now.Add(350*time.Millisecond), false); err != nil {
		t.Fatal(err)
	}
	r16AppFrame(t, runtime, fx, clock, now)
	apply := func(change editdoc.ChangeSet) render.ChangeSet {
		t.Helper()
		delta, err := bridgeDelta(change, prepared, prepared.Scene.Revision)
		if err != nil {
			t.Fatal(err)
		}
		var plan terrainSurfacePlan
		if change.Terrain != nil {
			plan, err = planTerrainDelta(surface, prepared, delta)
			if err != nil {
				t.Fatal(err)
			}
		}
		if err = runtime.maintainEffects(ctx, fx, delta); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(delta); err != nil {
			t.Fatal(err)
		}
		if change.Terrain != nil {
			if err = publishWaterMirror(prepared, clock, change.Terrain); err != nil {
				t.Fatal(err)
			}
			publishTerrainMirror(prepared, plan, change.Terrain.AfterSurface())
			prepared.Scene.Blight.State = change.Terrain.AfterBlight()
			prepared.Blight.State = prepared.Scene.Blight.State
		}
		updatePreparedMirror(prepared, change)
		prepared.Scene.Revision = change.Revision
		return delta
	}
	defaults := editdoc.Edit{Add: []editdoc.PlacementSpec{{TypeID: id, Position: [3]float32{128, 128, 0}, Scale: [3]float32{1, 1, 1}, UseDefaultFlags: true, UseDefaultLife: true}}}
	if err = resolvePlacementAdds(&defaults, prepared); err != nil || defaults.Add[0].Flags != 2 || defaults.Add[0].Life != 255 || defaults.Add[0].UseDefaultFlags || defaults.Add[0].UseDefaultLife {
		t.Fatal("Add缺省意图未在指纹前消费", defaults, err)
	}
	meta := editdoc.Meta{CommandID: "r92-default-add", ExpectedRevision: doc.State().Revision}
	change, err := doc.Apply(meta, defaults)
	if err != nil {
		t.Fatal(err)
	}
	delta := apply(change)
	if len(delta.Upsert) != 1 || len(delta.ObjectEvents) != 1 || delta.ObjectEvents[0].Kind != render.ObjectEventAdd {
		t.Fatal("合法Add夹具未经过真实新增事件", delta)
	}
	replay, err := doc.Apply(meta, editdoc.Edit{Add: []editdoc.PlacementSpec{defaults.Add[0]}})
	if err != nil || !replay.Replayed {
		t.Fatal("缺省与同值显式Add没有共用作者指纹", replay, err)
	}
	explicitZero := editdoc.Edit{Add: []editdoc.PlacementSpec{{TypeID: id, Scale: [3]float32{1, 1, 1}, UseDefaultLife: true}}}
	if err = resolvePlacementAdds(&explicitZero, prepared); err != nil || explicitZero.Add[0].Flags != 0 || explicitZero.Add[0].Life != 255 {
		t.Fatal("Add显式Flags零被缺省覆盖", explicitZero, err)
	}
	for _, spec := range []editdoc.PlacementSpec{
		{TypeID: id, Flags: 8, Life: 255},
		{TypeID: id, Flags: 6, Life: 0},
		{TypeID: id, Variation: 2, Flags: 6, Life: 255},
	} {
		invalid := editdoc.Edit{Add: []editdoc.PlacementSpec{spec}}
		if err := resolvePlacementAdds(&invalid, prepared); err == nil {
			t.Fatal("越界Flags、原Life门或未准备变体被放开", spec)
		}
	}
	target := prepared.Placements[editdoc.Handle{Slot: 0, Generation: 1}]
	objectID := render.ObjectID{Slot: target.Handle.Slot, Generation: target.Handle.Generation}
	otherID := render.ObjectID{Slot: 1, Generation: 1}
	oldModel, oldOther, oldAnchor := fx.objects.get(objectID), fx.objects.get(otherID), clock.objects[objectID]
	timeline, simulation := clock.timelineUS, clock.revision
	variation, flags := int32(0), byte(5)
	command := Command{ID: "r92-flags", Action: "edit", DocID: doc.State().DocID, ExpectedRevision: doc.State().Revision, Edit: editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: target.Handle, Position: target.Position, Angle: target.Angle, Scale: target.Scale, Variation: &variation, Flags: &flags}}}}
	queue := &Controller{ctx: ctx, queue: make(chan work, 1), jobs: map[string]Job{}, goals: map[string]frameGoal{}}
	if _, err = queue.Submit(command); err != nil {
		t.Fatal(err)
	}
	variation, flags = 99, 7
	queued := <-queue.queue
	update := queued.command.Edit.Update[0]
	if *update.Variation != 0 || *update.Flags != 5 || update.Variation == &variation || update.Flags == &flags {
		t.Fatal("Submit借用调用方属性指针")
	}
	change, err = doc.Apply(editdoc.Meta{CommandID: queued.command.ID, ExpectedRevision: queued.command.ExpectedRevision}, queued.command.Edit)
	if err != nil {
		t.Fatal(err)
	}
	delta = apply(change)
	if len(change.Updated) != 1 || change.Updated[0].After.Flags != 0xa5 || len(delta.Updated) != 1 || delta.Updated[0].ChangeMask&render.ObjectChangeDefinition == 0 || delta.Updated[0].Before.Asset != delta.Updated[0].After.Asset || fx.objects.get(objectID).key != oldModel.key || fx.objects.get(objectID).ribbon != oldModel.ribbon || clock.objects[objectID] != oldAnchor || fx.objects.get(otherID).key != oldOther.key || clock.timelineUS != timeline || clock.revision != simulation {
		t.Fatal("同资产Flags更新重建实例或重置播放", change, delta)
	}
	target = prepared.Placements[target.Handle]
	variation = 1
	change, err = doc.Apply(editdoc.Meta{CommandID: "r92-variation", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: target.Handle, Position: target.Position, Angle: target.Angle, Scale: target.Scale, Variation: &variation}}})
	if err != nil {
		t.Fatal(err)
	}
	delta = apply(change)
	anchor := clock.objects[objectID]
	if len(delta.Updated) != 1 || len(delta.Upsert)+len(delta.Remove) != 0 || len(delta.ObjectEvents) != 1 || delta.ObjectEvents[0].Kind != render.ObjectEventUpdate || delta.Updated[0].After.Asset != profile1.Asset || delta.Updated[0].After.ModelSourceKey != profile1.ModelSourceKey || fx.objects.get(objectID).key == oldModel.key || anchor.asset != (playbackAsset{profile1.Asset, profile1.ModelSourceKey}) || anchor.timeline != 350 || anchor.frame != 0 || anchor.sequence != 0 || fx.objects.get(otherID).key != oldOther.key || clock.timelineUS != timeline || clock.revision != simulation {
		t.Fatal("真实变体未沿现换源路径或影响其它实例", delta, anchor)
	}
	change, err = doc.Undo(editdoc.Meta{CommandID: "r92-undo-variation", ExpectedRevision: doc.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	delta = apply(change)
	if len(delta.Updated) != 1 || delta.Updated[0].After.Asset != profile0.Asset || fx.objects.get(otherID).key != oldOther.key {
		t.Fatal("变体Undo未沿同一局部桥接", delta)
	}
}
