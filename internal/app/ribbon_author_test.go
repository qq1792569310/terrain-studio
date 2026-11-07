package app

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"path/filepath"
	"reflect"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"testing"
	"time"
)

func r16BootstrapAuthorDocument(t *testing.T, owner *ProcessRuntime, original *sceneimport.Prepared, previous *editdoc.Document) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	// r9共享夹具只安装地形策略，服务其原特殊尾只读合同；普通作者另走产品双策略冷安装。
	source, game, profile := previous.State().SourcePath, original.GameDir, original.EditorProfile
	paths := append([]string(nil), original.GamePaths...)
	if e := previous.Close(); e != nil {
		t.Fatal(e)
	}
	ctx, work := context.Background(), t.TempDir()
	rules, e := sceneimport.ReadOpenRulesWithProfile(ctx, source, game, work, profile)
	if e != nil {
		t.Fatal(e)
	}
	policy := new(sceneimport.PolicyHolder)
	controller := &Controller{opts: Options{Random: owner.random, Runtime: owner}}
	doc, e := editdoc.Open(source, controller.authorOpenOptions(work, paths, &rules, policy))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = doc.Close() })
	prepared, e := sceneimport.PrepareWithProfile(ctx, doc, game, profile, nil)
	if e != nil {
		t.Fatal("普通作者真实冷资源准备", e)
	}
	if prepared.Rules.ID != rules.ID {
		t.Fatal("普通作者冷安装期间规则来源变化")
	}
	if e = bindPreparedNative(doc, prepared); e != nil {
		t.Fatal(e)
	}
	if e = doc.BindPathingRules(prepared.PathingRules); e != nil {
		t.Fatal(e)
	}
	if e = bindPreparedTerrain(doc, prepared); e != nil {
		t.Fatal(e)
	}
	if e = policy.Publish(prepared.Manifest); e != nil {
		t.Fatal(e)
	}
	return prepared, doc
}

func TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary(t *testing.T) {
	var originalTail []byte
	p, doc := r9AppPrepared(t, 1, false, func(f, g map[string][]byte) {
		f["ribbon.mdl"] = r16AppSource(true, true, true)
		f["native.tga"] = bytes.Clone(f["pixel.tga"])
		// 特殊尾公共夹具不需普通投影列；本普通doodad显式声明shadow布尔0。
		table := bytes.Replace(f["doodads\\doodads.slk"], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
		f["doodads\\doodads.slk"] = append(table, []byte("C;X1;Y3;K\"R016\"\nC;X2;K\"ribbon\"\nC;X3;K1\nC;X4;K\"\"\nC;X5;K0\n")...)
		d, e := doo.Parse(f["war3map.doo"])
		if e != nil {
			t.Fatal(e)
		}
		originalTail = bytes.Clone(d.Special)
		d.Entries = []doo.Entry{{TypeID: [4]byte{'R', '0', '1', '6'}, X: 0, Y: 0, Z: 0, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 100, ItemTable: -1, UniqueID: 1}}
		f["war3map.doo"], e = d.Build()
		if e != nil {
			t.Fatal(e)
		}
	})
	ctx := context.Background()
	ticks := &r16AppTicks{}
	owner := r16AppOwner(t, ticks)
	t.Cleanup(func() {
		if e := owner.Close(); e != nil {
			t.Error(e)
		}
	})
	p, doc = r16BootstrapAuthorDocument(t, owner, p, doc)
	fx, e := owner.installEffects(ctx, p, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := owner.retireEffects(ctx, fx); e != nil {
			t.Error(e)
		}
	})
	clock := r13EffectClock(t, p)
	// 第十三批effect_objects.go的实例集随冻结索引共享，热帧不重建普通成员。
	coldObjects := fx.objects
	coldModels := maps.Clone(coldObjects.index.models)
	r16AppFrame(t, owner, fx, clock, time.Unix(100, 0))
	if fx.objects.index != coldObjects.index || !maps.Equal(fx.objects.index.models, coldModels) {
		t.Fatal("首帧重建或改写普通实例集")
	}
	apply := func(change editdoc.ChangeSet) {
		t.Helper()
		delta, e := bridgeDelta(change, p, p.Scene.Revision)
		if e != nil {
			t.Fatal(e)
		}
		if e = owner.maintainEffects(ctx, fx, delta); e != nil {
			t.Fatal(e)
		}
		if e = clock.apply(delta); e != nil {
			t.Fatal(e)
		}
		updatePreparedMirror(p, change)
		p.Scene.Revision = change.Revision
	}
	profile, ok := p.FindProfile([4]byte{'R', '0', '1', '6'}, 0)
	if !ok || !profile.Ready || !profile.Editable {
		t.Fatal("真实Profile未取得Ribbon消费者", profile)
	}
	spec := editdoc.PlacementSpec{TypeID: profile.TypeID, Variation: 0, Position: [3]float32{128, 0, 0}, Scale: [3]float32{1, 1, 1}, Flags: profile.Flags, Life: profile.Life}
	meta := editdoc.Meta{CommandID: "r16-add", ExpectedRevision: doc.State().Revision}
	change, e := doc.Apply(meta, editdoc.Edit{Add: []editdoc.PlacementSpec{spec}})
	if e != nil {
		t.Fatal(e)
	}
	// 第十一批按effect_objects.go观察作者目录；保存旧表以核增删与值更新的冻结所有权。
	originalObjects := fx.objects
	originalValues := append([]effectModel(nil), originalObjects.values...)
	originalModels := maps.Clone(originalObjects.index.models)
	apply(change)
	if fx.objects.index == originalObjects.index || !reflect.DeepEqual(originalObjects.values, originalValues) {
		t.Fatal("Add未重建身份索引或覆盖旧表")
	}
	if len(fx.objects.values) != 2 {
		t.Fatal("普通Add未建完整模型实例")
	}
	calls := ticks.calls
	replay, e := doc.Apply(meta, editdoc.Edit{Add: []editdoc.PlacementSpec{spec}})
	if e != nil || !replay.Replayed || ticks.calls != calls {
		t.Fatal("memo重复推进运行态", e)
	}
	if _, e = doc.Apply(editdoc.Meta{CommandID: "stale", ExpectedRevision: 1}, editdoc.Edit{Add: []editdoc.PlacementSpec{spec}}); !errors.Is(e, editdoc.ErrRevisionConflict) {
		t.Fatal("CAS未拒", e)
	}
	var added editdoc.Placement
	for _, v := range doc.QueryPlacements([4]float32{-4096, -4096, 4096, 4096}) {
		if v.Position[0] == 128 {
			added = v
		}
	}
	id := render.ObjectID{Slot: added.Handle.Slot, Generation: added.Handle.Generation}
	addedObjects := fx.objects
	addedModel := addedObjects.get(id)
	old := addedModel.key
	addedModels := maps.Clone(addedObjects.index.models)
	if len(addedModels) != 2 || !addedObjects.hasModel(old.ModelInstanceID) || originalObjects.hasModel(old.ModelInstanceID) || !maps.Equal(originalObjects.index.models, originalModels) {
		t.Fatal("Add未增加冻结实例成员或改写旧集合")
	}
	transform := editdoc.PlacementTransform{Handle: added.Handle, Position: [3]float32{256, 128, 16}, Angle: 0.75, Scale: [3]float32{1.5, 0.75, 2}, SetAngle: true}
	change, e = doc.Apply(editdoc.Meta{CommandID: "move", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{transform}})
	if e != nil {
		t.Fatal(e)
	}
	apply(change)
	if fx.objects.index != addedObjects.index || &fx.objects.values[0] == &addedObjects.values[0] || !reflect.DeepEqual(addedObjects.get(id), addedModel) || fx.objects.get(id).world == addedModel.world {
		t.Fatal("Transform未复用索引、隔离值列或改写旧变换")
	}
	if !fx.objects.hasModel(old.ModelInstanceID) || !maps.Equal(fx.objects.index.models, addedModels) {
		t.Fatal("纯Transform改变了冻结实例集")
	}
	if fx.objects.get(id).key != old {
		t.Fatal("Transform错误销毁同代环")
	}
	movedObjects := fx.objects
	movedModel := movedObjects.get(id)
	change, e = doc.Apply(editdoc.Meta{CommandID: "remove", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Remove: []editdoc.Handle{added.Handle}})
	if e != nil {
		t.Fatal(e)
	}
	apply(change)
	if _, ok := fx.objects.lookup(id); ok || fx.objects.index == movedObjects.index || !reflect.DeepEqual(movedObjects.get(id), movedModel) {
		t.Fatal("Remove未更新身份索引或覆盖旧表")
	}
	if fx.objects.hasModel(old.ModelInstanceID) || !movedObjects.hasModel(old.ModelInstanceID) || !maps.Equal(movedObjects.index.models, addedModels) {
		t.Fatal("Remove未移除实例成员或改写旧集合")
	}
	if len(fx.objects.values) != 1 {
		t.Fatal("Remove保留可写Ribbon")
	}
	removedObjects := fx.objects
	removedIDs := append([]render.ObjectID(nil), removedObjects.index.ids...)
	removedSlots := maps.Clone(removedObjects.index.objects)
	removedModels := maps.Clone(removedObjects.index.models)
	removedValues := append([]effectModel(nil), removedObjects.values...)
	change, e = doc.Undo(editdoc.Meta{CommandID: "undo-remove", ExpectedRevision: doc.State().Revision})
	if e != nil {
		t.Fatal(e)
	}
	apply(change)
	if len(fx.objects.values) != 2 {
		t.Fatal("Undo未恢复新clone")
	}
	var restored effectModel
	restoredCount := 0
	for restoredID, at := range fx.objects.index.objects {
		if _, exists := removedObjects.index.objects[restoredID]; !exists {
			restored = fx.objects.values[at]
			restoredCount++
		}
	}
	if restoredCount != 1 || restored.key.ModelInstanceID == 0 || restored.key == old {
		t.Fatal("Undo未唯一恢复真实新实例", restoredCount, restored.key)
	}
	if fx.objects.index == removedObjects.index || !reflect.DeepEqual(removedObjects.index.ids, removedIDs) || !reflect.DeepEqual(removedObjects.index.objects, removedSlots) || !reflect.DeepEqual(removedObjects.values, removedValues) {
		t.Fatal("Undo未重建索引或改写删除后旧表")
	}
	if !fx.objects.hasModel(restored.key.ModelInstanceID) || fx.objects.hasModel(old.ModelInstanceID) || removedObjects.hasModel(restored.key.ModelInstanceID) || !maps.Equal(removedObjects.index.models, removedModels) {
		t.Fatal("Undo未登记真实新实例、保留旧实例或覆盖旧集合")
	}
	undoObjects := fx.objects
	change, e = doc.Redo(editdoc.Meta{CommandID: "redo-remove", ExpectedRevision: doc.State().Revision})
	if e != nil {
		t.Fatal(e)
	}
	apply(change)
	if fx.objects.index == undoObjects.index || fx.objects.hasModel(restored.key.ModelInstanceID) || !undoObjects.hasModel(restored.key.ModelInstanceID) {
		t.Fatal("Redo未移除恢复实例或改写Undo旧集合")
	}
	// 持久作者只剩原记录；Save既不重置运行root，也不把ring/control写进DOO。
	input, _ := r16AppFrame(t, owner, fx, clock, time.Unix(101, 0))
	digest := input.Ribbon.Info().Digest
	saved := filepath.Join(t.TempDir(), "r16-save.w3x")
	if _, e = doc.SaveAs(saved); e != nil {
		t.Fatal(e)
	}
	if fx.lastRibbonSnapshot.Info().Digest != digest {
		t.Fatal("保存推进或清空运行环")
	}
	a, e := mpq.Open(saved)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	raw, e := a.Read("war3map.doo")
	if e != nil {
		t.Fatal(e)
	}
	disk, e := doo.Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	if len(disk.Entries) != 1 || disk.Entries[0].TypeID != spec.TypeID || disk.Entries[0].X != 0 || disk.Entries[0].ScaleX != 1 || !bytes.Equal(disk.Special, originalTail) {
		t.Fatal("普通保存破坏完整原记录/特殊尾", disk)
	}
	// 公开DTO仍深拷贝；修改外部命令不能改变已入队控制。
	sequence := int32(0)
	cmd := Command{Action: "playback", Playback: &PlaybackControl{Objects: []ObjectPlaybackControl{{Sequence: &sequence}}}}
	if e = clonePlaybackCommand(&cmd); e != nil {
		t.Fatal(e)
	}
	sequence = 99
	if *cmd.Playback.Objects[0].Sequence != 0 {
		t.Fatal("控制正文借调用者指针")
	}
}
