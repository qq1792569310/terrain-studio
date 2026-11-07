package app

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func TestEffectMaintenanceStableLifecycle(t *testing.T) {
	ctx := context.Background()
	p := r46HostPrepared(t, "plain_pre2")
	// 沿R13的非调度7B维护夹具，保留R46真实Game模型和普通效果实例。
	p.Scene.NativePoints = nil
	object := p.Scene.Objects[0]
	var replacementSource render.ModelAsset
	for _, asset := range p.Scene.Models {
		if asset.Key == object.Asset && asset.SourceKey == object.ModelSourceKey {
			replacementSource = asset
			break
		}
	}
	if replacementSource.PRE2 == nil {
		t.Fatal("夹具缺真实PRE2模型")
	}
	replacementSource.SourceKey[0] ^= 1
	p.Scene.Models = append(p.Scene.Models, replacementSource)
	owner, tick := r36HostOwner(t)
	doc, clock, first := r36HostInstall(t, owner, tick, p)
	t.Cleanup(func() {
		if err := owner.retireEffects(ctx, doc); err != nil {
			t.Error(err)
		}
	})
	changeFor := func(change render.ChangeSet) render.ChangeSet {
		change.DocID, change.BaseRevision, change.Revision = doc.docID, doc.revision, doc.revision+1
		return change
	}
	apply := func(change render.ChangeSet) {
		t.Helper()
		change = changeFor(change)
		if err := owner.maintainEffects(ctx, doc, change); err != nil {
			t.Fatal(err)
		}
		if err := clock.apply(change); err != nil {
			t.Fatal(err)
		}
	}
	// shore_runtime.go的对象表和PRE2系统是维护提交根，旧帧只持独立冻结结果。
	oldObjects, oldScalars := doc.objects, doc.scalarObjects
	oldModel := oldObjects.get(object.ID)
	system, bundle, word := owner.system, doc.lastBundle, r8AppPeek(t, owner.random)
	oldNode := r46HostNode(t, doc, first, object, 0, 0)
	oldInfo, oldPose := first.PRE2.Info(), oldNode.Info()
	before, after := doc.points[0], doc.points[0]
	after[0] ^= 1
	apply(render.ChangeSet{Terrain: []render.TerrainPointChange{{Index: 0, Before: before, After: after}}, Dirty: []render.DirtyChunk{{Mask: render.DirtyShoreline}}})
	if doc.revision != first.PRE2.Info().Revision+1 || doc.points[0] != after || len(doc.shoreMaintenance) != 1 || doc.shoreMaintenance[0] != (ShoreMaintenanceEvent{Order: doc.terrainOrder, Chunk: 0}) || &doc.objects.values[0] != &oldObjects.values[0] || &doc.scalarObjects.states[0] != &oldScalars.states[0] || owner.system != system {
		t.Fatal("空岸浪地形维护漏接纳或重建了效果根")
	}

	moved := object
	moved.World[12] += 64
	moved.Appearance.Opacity = 127
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: object, After: moved, ChangeMask: render.ObjectChangePosition}}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventUpdate, ID: object.ID}}})
	movedObjects := doc.objects
	movedModel := movedObjects.get(object.ID)
	if movedObjects.index != oldObjects.index || &movedObjects.values[0] == &oldObjects.values[0] || movedModel.key != oldModel.key || movedModel.world[12] != moved.World[12] || movedModel.appearance.Opacity != 127 || doc.scalarObjects.get(object.ID).opacity != 127 {
		t.Fatal("同源变换未只更新独占作者值")
	}
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: moved, After: moved}}})
	if &doc.objects.values[0] != &movedObjects.values[0] || owner.system != system || doc.lastBundle != bundle || r8AppPeek(t, owner.random) != word || oldObjects.get(object.ID).world != oldModel.world || first.PRE2.Info() != oldInfo || oldNode.Info() != oldPose {
		t.Fatal("稳定维护重建效果系统、重写旧值或推进随机")
	}

	// 同身份缺冷定义应沿原错误拒绝，已暂写的7B点随失败回滚。
	bad := moved
	bad.ID.Slot = 77
	bad.ModelSourceKey[0] ^= 2
	badPoint := after
	badPoint[0] ^= 2
	badChange := changeFor(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: bad, After: bad}}, Terrain: []render.TerrainPointChange{{Index: 0, Before: after, After: badPoint}}})
	if err := owner.maintainEffects(ctx, doc, badChange); err == nil || err.Error() != "FX引用不属于当前冷模型目录" || doc.points[0] != after || doc.revision != badChange.BaseRevision || owner.system != system || doc.lastBundle != bundle || &doc.objects.values[0] != &movedObjects.values[0] || r8AppPeek(t, owner.random) != word {
		t.Fatal("未知冷来源未沿原错误回滚完整候选", err)
	}

	next := r36HostStep(t, owner, tick, doc, clock, 64)
	r46HostNode(t, doc, next, moved, 64, 64)
	if next.PRE2.Info().Revision != doc.revision || next.PRE2ObjectInstances[moved.ID] != oldModel.key.ModelInstanceID || owner.system == system {
		t.Fatal("随后真实发布未生成新版stamp或替换了原实例")
	}
	p.Scene.Revision, p.Scene.Objects[0], p.Scene.Terrain.Points[0] = doc.revision, moved, after
	warm, err := owner.installEffects(ctx, p, doc, nil)
	if err != nil || warm != doc {
		t.Fatal("同Doc暖恢复未保留维护后的实例", err)
	}
	retry := r36HostStep(t, owner, tick, doc, clock, 64)
	r46HostNode(t, doc, retry, moved, 64, 64)
	if retry.PosePublishSerial != next.PosePublishSerial || retry.PRE2ObjectInstances[moved.ID] != oldModel.key.ModelInstanceID {
		t.Fatal("暖恢复重建实例或推进了逻辑pose")
	}

	replaced := moved
	replaced.ModelSourceKey = replacementSource.SourceKey
	beforeReplace := owner.system
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: moved, After: replaced, ChangeMask: render.ObjectChangeDefinition}}})
	newModel := doc.objects.get(replaced.ID)
	if owner.system == beforeReplace || doc.objects.index == movedObjects.index || newModel.key == oldModel.key || newModel.asset.source != replaced.ModelSourceKey {
		t.Fatal("真实来源替换未走完整构造和退休")
	}
	changed := r36HostStep(t, owner, tick, doc, clock, 80)
	r46HostNode(t, doc, changed, replaced, 16, 16)
	if changed.PRE2ObjectInstances[replaced.ID] != newModel.key.ModelInstanceID || first.PRE2.Info() != oldInfo {
		t.Fatal("新来源未到可画快照或旧冻结快照被改写")
	}
}
