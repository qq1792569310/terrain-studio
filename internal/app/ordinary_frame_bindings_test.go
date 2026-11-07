package app

import (
	"context"
	"slices"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func TestOrdinaryFrameBindingsReuseAndInvalidation(t *testing.T) {
	ctx := context.Background()
	p := r46HostPrepared(t, "plain_pre2")
	game, effectOnly := p.Scene.Objects[0], p.Scene.Objects[1]
	game.ID.Slot, effectOnly.ID.Slot = 4, 0
	legacy, texture := r13EffectAsset(t, false)
	effectOnly.Asset, effectOnly.ModelSourceKey = legacy.Key, legacy.SourceKey
	var scalarAsset render.ModelAsset
	for _, asset := range p.Scene.Models {
		if asset.Key == game.Asset && asset.SourceKey == game.ModelSourceKey {
			scalarAsset = asset
			break
		}
	}
	if scalarAsset.Definition == nil || scalarAsset.PRE2 == nil {
		t.Fatal("夹具缺可复用的真实Game定义")
	}
	// 沿R86as保原编译正文，只裁去节点和PRE2消费者，形成另一完整来源。
	scalarAsset.SourceKey[0] ^= 1
	scalarAsset.NodePose, scalarAsset.PRE2, scalarAsset.PRE2Textures = nil, nil, nil
	scalarOnly := game
	scalarOnly.ID.Slot, scalarOnly.ModelSourceKey = 8, scalarAsset.SourceKey
	p.Scene.Models = append(p.Scene.Models, legacy, scalarAsset)
	p.Scene.Textures = append(p.Scene.Textures, texture)
	p.Scene.Objects = []render.Object{game, effectOnly, scalarOnly}

	owner, tick := r36HostOwner(t)
	doc, clock, first := r36HostInstall(t, owner, tick, p)
	t.Cleanup(func() {
		if err := owner.retireEffects(ctx, doc); err != nil {
			t.Error(err)
		}
	})
	view, now := r13EffectView(t), time.Unix(400, 0)
	publish := func(ms int64, culled doodadCullSelection) render.ModelFrameInput {
		t.Helper()
		at := now.Add(time.Duration(ms) * time.Millisecond)
		if err := clock.advance(at, false); err != nil {
			t.Fatal(err)
		}
		input, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, at, true, culled)
		if err != nil || deferred {
			t.Fatal("真实普通发布未完成", ms, deferred, err)
		}
		return input
	}
	checkScalar := func(input render.ModelFrameInput, object render.Object, frame int32, global uint32) {
		t.Helper()
		result, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil || result.Info().Time.FrameMS != frame || result.Info().Time.GlobalElapsedMS != global {
			t.Fatal("无节点标量未沿有效锚取本帧时间", frame, global, err)
		}
	}
	apply := func(change render.ChangeSet) {
		t.Helper()
		change.DocID, change.BaseRevision, change.Revision = doc.docID, doc.revision, doc.revision+1
		if err := owner.maintainEffects(ctx, doc, change); err != nil {
			t.Fatal(err)
		}
		if err := clock.apply(change); err != nil {
			t.Fatal(err)
		}
	}

	// ordinary_frame_bindings.go按现有排序列对齐；同一Game对象的两个槽故意错开。
	initial := clock.ordinaryBindings
	if initial == nil || len(initial.byOrdinary) != 2 || initial.byOrdinary[0].effectSlot != 1 || initial.byOrdinary[1].effectSlot != -1 || !slices.Equal(initial.effectToOrdinary, []int{-1, 0}) {
		t.Fatal("双向槽或缺项布局不符", initial)
	}
	oldRows, oldReverse := slices.Clone(initial.byOrdinary), slices.Clone(initial.effectToOrdinary)
	oldNode := r46HostNode(t, doc, first, game, 0, 0)
	oldNodeInfo := oldNode.Info()
	checkScalar(first, scalarOnly, 0, 0)
	if first.PRE2ObjectInstances[effectOnly.ID] == 0 || first.PRE2ObjectInstances[scalarOnly.ID] != 0 {
		t.Fatal("单类对象未走各自真实消费者")
	}

	global := uint32(500)
	if !r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global}) {
		t.Fatal("全局控制未形成真实变更")
	}
	moved := game
	moved.World[12] += 32
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: game, After: moved, ChangeMask: render.ObjectChangePosition}}})
	game = moved
	warm := publish(40, nil)
	if clock.ordinaryBindings != initial || r46HostNode(t, doc, warm, game, 40, 40).Info().Time.GlobalElapsedMS != 540 {
		t.Fatal("同锚暖帧重建了关联，或错误保留旧世界/时钟")
	}
	checkScalar(warm, scalarOnly, 40, 540)
	view.Revision++
	hidden := publish(50, effectDoodadCullMap{game.ID: true})
	held, err := hidden.NodePoses.ResolveNodePoseResult(game.ID, game.Asset, game.ModelSourceKey)
	// shore_runtime.go的PRE2时基只在实际发布后更新。
	if err != nil || held.Info().Time.FrameMS != 40 || clock.ordinaryBindings != initial || doc.objects.get(game.ID).previousMS != 40 || doc.objects.get(effectOnly.ID).previousMS != 50 {
		t.Fatal("错位目录未沿正确PRE2槽延期，或影响了无节点路径", err)
	}

	frame := int32(64)
	control := ObjectPlaybackControl{Handle: editdoc.Handle{Slot: game.ID.Slot, Generation: game.ID.Generation}, Asset: game.Asset, FrameMS: &frame}
	if !r36HostControl(t, clock, PlaybackControl{Objects: []ObjectPlaybackControl{control}}) || clock.ordinaryBindings != nil {
		t.Fatal("真实seek未清除旧关联")
	}
	view.Revision++
	sought := publish(60, nil)
	soughtBindings := clock.ordinaryBindings
	if soughtBindings == nil || soughtBindings == initial || soughtBindings.byOrdinary[0].anchor.frame != 64 || r46HostNode(t, doc, sought, game, 74, 74).Info().PreF {
		t.Fatal("seek后仍借旧锚或旧节点历史")
	}
	bad := clock.clone()
	if bad.ordinaryBindings != nil {
		t.Fatal("clock clone继续借用原关联")
	}
	delete(bad.objects, game.ID)
	bundle, system, serial := doc.lastBundle, owner.system, owner.poseSerial
	if _, _, err := owner.publishEffects(ctx, doc, bad, view, now.Add(60*time.Millisecond)); err == nil || err.Error() != "普通节点目录与同代播放来源不符" || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != serial || clock.ordinaryBindings != soughtBindings {
		t.Fatal("clone缺锚未按原门拒绝或接纳了失败候选", err)
	}

	replaced := game
	replaced.ModelSourceKey = scalarAsset.SourceKey
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: game, After: replaced, ChangeMask: render.ObjectChangeDefinition}}})
	changed := publish(70, nil)
	replacedBindings := clock.ordinaryBindings
	if replacedBindings == nil || replacedBindings == soughtBindings || replacedBindings.ordinary == soughtBindings.ordinary || replacedBindings.effects == soughtBindings.effects || changed.PRE2ObjectInstances[game.ID] != 0 || changed.PRE2ObjectInstances[effectOnly.ID] == 0 {
		t.Fatal("同AssetKey换完整来源未切换消费者布局")
	}
	checkScalar(changed, replaced, 10, 570)
	apply(render.ChangeSet{Remove: []render.ObjectID{scalarOnly.ID}})
	removed := publish(80, nil)
	if clock.ordinaryBindings == nil || clock.ordinaryBindings == replacedBindings || len(clock.ordinaryBindings.byOrdinary) != 1 || !slices.Equal(clock.ordinaryBindings.effectToOrdinary, []int{-1}) {
		t.Fatal("移除普通成员未重建关联")
	}
	checkScalar(removed, replaced, 20, 580)
	if !slices.Equal(initial.byOrdinary, oldRows) || !slices.Equal(initial.effectToOrdinary, oldReverse) || oldNode.Info() != oldNodeInfo {
		t.Fatal("重建关联改写了旧行或冻结结果")
	}
}
