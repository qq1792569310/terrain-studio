package app

import (
	"context"
	"maps"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestOrdinaryPublishReuse(t *testing.T) {
	ctx := context.Background()
	t.Run("同帧时钟与无节点路径", func(t *testing.T) {
		p := r46HostPrepared(t, "plain_pre2")
		legacy, texture := r13EffectAsset(t, false)
		p.Scene.Models = append(p.Scene.Models, legacy)
		p.Scene.Textures = append(p.Scene.Textures, texture)
		p.Scene.Objects[1].Asset, p.Scene.Objects[1].ModelSourceKey = legacy.Key, legacy.SourceKey
		game, fallback := p.Scene.Objects[0], p.Scene.Objects[1]
		owner, tick := r36HostOwner(t)
		doc, clock, initial := r36HostInstall(t, owner, tick, p)
		t.Cleanup(func() {
			if err := owner.retireEffects(ctx, doc); err != nil {
				t.Error(err)
			}
		})
		legacyKey := playbackAsset{legacy.Key, legacy.SourceKey}
		if _, found := doc.scalarObjects.slot(fallback.ID); found || initial.PRE2ObjectInstances[fallback.ID] == 0 {
			t.Fatal("旧域PRE2夹具没有形成真实无节点路径")
		}
		view, now := r13EffectView(t), time.Unix(400, 0)
		publish := func(ms int64, culled doodadCullSelection) render.ModelFrameInput {
			t.Helper()
			at := now.Add(time.Duration(ms) * time.Millisecond)
			if err := owner.globalStep(ctx, at, false, mdx.PRE2ClockStamp{DocID: doc.docID}); err != nil {
				t.Fatal(err)
			}
			if err := clock.advance(at, false); err != nil {
				t.Fatal(err)
			}
			input, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, at, true, culled)
			if err != nil || deferred {
				t.Fatal("普通效果合法帧未发布", ms, deferred, err)
			}
			return input
		}
		frame, global := int32(64), uint32(300)
		seek := ObjectPlaybackControl{Handle: editdoc.Handle{Slot: game.ID.Slot, Generation: game.ID.Generation}, Asset: game.Asset, FrameMS: &frame}
		if !r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global, Objects: []ObjectPlaybackControl{seek}}) {
			t.Fatal("夹具未产生播放锚及全局控制变化")
		}
		sought := publish(16, nil)
		posed := r46HostNode(t, doc, sought, game, 80, 80)
		poseInfo := posed.Info()
		wantAnchor := playbackAnchor{asset: playbackAsset{game.Asset, game.ModelSourceKey}, sequence: 0, frame: 64, timeline: 0}
		// shore_runtime.go的效果实例锚与上次实际发布毫秒可验证完整来源和接纳时机。
		model := doc.objects.get(game.ID)
		if poseInfo.Time.GlobalElapsedMS != 316 || model.ribbonAnchor != wantAnchor || model.ribbonGlobalRevision != clock.revision || model.previousMS != 16 || !model.ribbonAnchored || !model.pre2VisibilityF || model.first {
			t.Fatal("PRE2未接纳本帧节点的实际播放来源", poseInfo.Time, model.ribbonAnchor)
		}
		view.Revision++
		held := publish(24, effectDoodadCullMap{game.ID: true})
		heldNode, err := held.NodePoses.ResolveNodePoseResult(game.ID, game.Asset, game.ModelSourceKey)
		if err != nil || heldNode.Info().Time != poseInfo.Time || heldNode.Info().LastPoseStamp != poseInfo.LastPoseStamp || doc.objects.get(game.ID).previousMS != 16 || doc.objects.get(fallback.ID).previousMS != 24 || held.PRE2.EmitterCount() != 1 {
			t.Fatal("延期使用了旧Time发布PRE2或影响了无节点对象", err)
		}
		view.Revision++
		returned := publish(32, nil)
		visible := r46HostNode(t, doc, returned, game, 96, 96)
		if visible.Info().Time.GlobalElapsedMS != 332 || doc.objects.get(game.ID).previousMS != 32 || posed.Info() != poseInfo {
			t.Fatal("入镜没有实际更新或改写了旧节点")
		}

		// 模拟无节点路径缺失冷时钟定义，失败发生在已成功准备Game节点之后。
		assets := clock.assets
		clock.assets = maps.Clone(assets)
		delete(clock.assets, legacyKey)
		bundle, system, serial := doc.lastBundle, owner.system, owner.poseSerial
		_, _, _, err = owner.publishEffectsForScope(ctx, doc, clock, view, now.Add(40*time.Millisecond), true, nil)
		clock.assets = assets
		if err == nil || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != serial || doc.objects.get(game.ID).previousMS != 32 {
			t.Fatal("无节点时钟校验未失败或接纳了半帧", err)
		}
	})
	t.Run("附件根完整来源替换", func(t *testing.T) {
		p, bound, _, _ := r92eAppPrepared(t, false, false, false)
		unbound := bound
		unbound.SourceKey[0] ^= 1
		unbound.AttachmentModels = nil
		p.Scene.Models = append(p.Scene.Models, unbound)
		root := p.Scene.Objects[0]
		root.Asset, root.ModelSourceKey = bound.Key, bound.SourceKey
		p.Scene.Objects = nil
		for _, slot := range []uint32{8, 4, 2} {
			object := root
			object.ID.Slot = slot
			object.World[12] = float32(slot * 100)
			if slot == 4 {
				object.ModelSourceKey = unbound.SourceKey
			}
			p.Scene.Objects = append(p.Scene.Objects, object)
		}
		owner, tick := r36HostOwner(t)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		t.Cleanup(func() {
			if err := owner.retireEffects(ctx, doc); err != nil {
				t.Error(err)
			}
		})
		check := func(index *effectObjectIndex, status EffectSnapshot, slots [2]uint32) {
			t.Helper()
			// effect_objects.go的冻结槽保持Slot顺序，观测中的子树仍按DFS接在各根后。
			if len(index.attachmentRoots) != 2 || status.AttachmentSampleCount != 4 || status.DrawnAttachmentInstances != 4 {
				t.Fatal("真实绑定根目录或附件输出数量不符", index.attachmentRoots, status.AttachmentSamples)
			}
			for i, slot := range slots {
				id := index.ids[index.attachmentRoots[i]]
				child, grand := status.AttachmentSamples[i*2], status.AttachmentSamples[i*2+1]
				if id.Slot != slot || child.ParentKind != "ordinary" || child.ParentHandle.Slot != slot || child.World[12] != float32(slot*100+30) || grand.ParentModelInstanceID != child.ModelInstanceID {
					t.Fatal("普通根槽或原附件采样顺序不符", id, child, grand)
				}
			}
		}
		oldIndex, oldStatus := doc.objects.index, doc.lastBundle.status
		check(oldIndex, oldStatus, [2]uint32{2, 8})
		before4, before2 := p.Scene.Objects[1], p.Scene.Objects[2]
		after4, after2 := before4, before2
		after4.ModelSourceKey, after2.ModelSourceKey = bound.SourceKey, unbound.SourceKey
		change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: before4, After: after4}, {Before: before2, After: after2}}}
		if err := owner.maintainEffects(ctx, doc, change); err != nil {
			t.Fatal(err)
		}
		if err := clock.apply(change); err != nil {
			t.Fatal(err)
		}
		r36HostStep(t, owner, tick, doc, clock, 1)
		if doc.objects.index == oldIndex {
			t.Fatal("同AssetKey换逻辑来源未重建附件根索引")
		}
		check(doc.objects.index, doc.lastBundle.status, [2]uint32{4, 8})
		check(oldIndex, oldStatus, [2]uint32{2, 8})
	})
}
