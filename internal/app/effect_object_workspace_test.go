package app

import (
	"context"
	"slices"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
)

func TestEffectObjectFrameWorkspace(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(400, 0)
	p := r46HostPrepared(t, "mixed")
	// 作者维护沿非调度7B夹具，两个普通实例仍用真实Game共同节点与PRE2。
	p.Scene.NativePoints = nil
	object, other := p.Scene.Objects[0], p.Scene.Objects[1]
	ticks := &r16AppTicks{values: []uint32{0}}
	owner := r16AppOwner(t, ticks)
	t.Cleanup(func() {
		if err := owner.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := owner.beginHostRound(ctx, now); err != nil {
		t.Fatal(err)
	}
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.retireEffects(ctx, doc); err != nil {
			t.Error(err)
		}
	})
	clock, view := r33AppClock(t, p), r13EffectView(t)
	attempt := func(ms int32) (render.ModelFrameInput, error) {
		t.Helper()
		at := now.Add(time.Duration(ms) * time.Millisecond)
		// 一次宿主轮读和两个R46实例各一次真实RIBB回调。
		value := uint32(ms)
		ticks.values = append(ticks.values[:ticks.calls], value, value, value)
		if err := owner.beginHostRound(ctx, at); err != nil {
			t.Fatal(err)
		}
		if err := clock.advance(at, false); err != nil {
			t.Fatal(err)
		}
		input, _, err := owner.publishEffects(ctx, doc, clock, view, at)
		return input, err
	}
	publish := func(ms int32) render.ModelFrameInput {
		t.Helper()
		input, err := attempt(ms)
		if err != nil {
			t.Fatal("实际帧准备失败", ms, err)
		}
		return input
	}

	first := publish(0)
	firstNode := r46HostNode(t, doc, first, object, 0, 0)
	firstPub := doc.objects.get(object.ID).publication
	firstScalar, err := first.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil {
		t.Fatal(err)
	}
	firstNodeInfo, firstPubInfo, firstScalarInfo := firstNode.Info(), firstPub.Info(), firstScalar.Info()
	firstPRE2Info, firstRibbonInfo := first.PRE2.Info(), first.Ribbon.Info()
	// 对象值列的地址只用来证明候选确实复用了底层缓冲。
	firstStorage := &doc.objects.values[0]
	second := publish(40)
	r46HostNode(t, doc, second, object, 40, 40)
	secondStorage := &doc.objects.values[0]
	third := publish(80)
	r46HostNode(t, doc, third, object, 80, 80)
	if firstStorage == secondStorage || &doc.objects.values[0] != firstStorage || third.PosePublishSerial != first.PosePublishSerial+2 {
		t.Fatal("连续实际姿态未交替复用对象缓冲")
	}

	live := slices.Clone(doc.objects.values)
	bundle, system := doc.lastBundle, owner.system
	word, reads := r8AppPeek(t, owner.random), ticks.calls
	// 第一对象已写入候选，第二对象的原生tick错误使整帧停止接纳。
	ticks.failAt = reads + 3
	if _, err := attempt(96); err == nil || err.Error() != "受控DWORD失败" || ticks.calls != reads+3 {
		t.Fatal("夹具未到第二个实际条带回调", err, ticks.calls-reads)
	}
	ticks.failAt = 0
	if doc.lastBundle != bundle || owner.system != system || owner.poseSerial != third.PosePublishSerial || clock.lastSerial != third.SampleSerial ||
		!slices.Equal(doc.objects.values, live) || &doc.objects.values[0] != firstStorage || len(doc.objectSpare) != 2 || &doc.objectSpare[0] != secondStorage ||
		r8AppPeek(t, owner.random) != word {
		t.Fatal("失败改写了活对象或已接纳帧，或没有归还候选")
	}

	accepted := publish(96)
	r46HostNode(t, doc, accepted, object, 96, 96)
	r46HostNode(t, doc, accepted, other, 96, 96)
	if &doc.objects.values[0] != secondStorage || accepted.PosePublishSerial != third.PosePublishSerial+1 {
		t.Fatal("下一真实帧未复用归还的失败候选")
	}
	actual := doc.objects.get(object.ID).publication.Info()
	if err := owner.modelFrameResult(ctx, doc, accepted, render.ErrConflict); err != nil {
		t.Fatal(err)
	}
	reads = ticks.calls
	retry, _, err := owner.publishEffects(ctx, doc, clock, view, now.Add(96*time.Millisecond))
	if err != nil || ticks.calls != reads || retry.SampleSerial <= accepted.SampleSerial || retry.PosePublishSerial != accepted.PosePublishSerial ||
		&doc.objects.values[0] != firstStorage || r8AppPeek(t, owner.random) != word {
		t.Fatal("重送未复用候选缓冲或推进了模型", err)
	}
	r46HostNode(t, doc, retry, object, 96, 96)
	reframed := doc.objects.get(object.ID).publication.Info()
	if reframed.LastPoseStamp != actual.LastPoseStamp || reframed.VisualKey != actual.VisualKey || reframed.PreviewGlobalElapsedMS != 96 {
		t.Fatal("重送改变了实际共同正文或时钟", reframed)
	}
	if err := owner.modelFrameResult(ctx, doc, retry, nil); err != nil {
		t.Fatal(err)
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
	oldTable := doc.objects
	moved := object
	moved.World[12] += 32
	moved.Appearance.Opacity = 127
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: object, After: moved}}})
	if &doc.objects.values[0] == firstStorage || oldTable.get(object.ID).world != war3ModelWorld(object.World) ||
		doc.objects.get(object.ID).world != war3ModelWorld(moved.World) || doc.objects.get(object.ID).appearance.Opacity != 127 {
		t.Fatal("作者同源改值未保持独占值列")
	}
	apply(render.ChangeSet{Remove: []render.ObjectID{other.ID}})
	if len(doc.objects.values) != 1 || doc.objects.index == oldTable.index || len(doc.objectSpare) != 2 || &doc.objectSpare[0] != secondStorage {
		t.Fatal("成员退休未重建目录，或作者维护借用了帧备用列")
	}
	final := publish(120)
	r46HostNode(t, doc, final, moved, 120, 120)
	scalar, err := final.ScalarResults.ResolveClassicScalarResult(moved.ID, moved.Asset, moved.ModelSourceKey)
	if err != nil || scalar.Info().Opacity != 127 || final.Ribbon.ModelCount() != 1 || len(final.PRE2ObjectInstances) != 1 ||
		&doc.objects.values[0] != secondStorage || cap(doc.objects.values) < 2 || doc.objects.values[:2][1] != (effectModel{}) {
		t.Fatal("缩小后实际发布漏作者变化，或缓冲尾槽仍保留旧实例", err)
	}

	keptPub, err := first.ModelPublications.ResolveModelPublication(object.ID, object.Asset)
	if err != nil || keptPub != firstPub || keptPub.Info() != firstPubInfo {
		t.Fatal("缓冲多次复用改写了首帧共同发布", err)
	}
	keptNode, err := first.NodePoses.ResolveNodePoseResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || keptNode != firstNode || keptNode.Info() != firstNodeInfo {
		t.Fatal("缓冲多次复用改写了首帧节点结果", err)
	}
	keptScalar, err := first.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || keptScalar != firstScalar || keptScalar.Info() != firstScalarInfo || first.PRE2.Info() != firstPRE2Info || first.Ribbon.Info() != firstRibbonInfo {
		t.Fatal("缓冲多次复用改写了首帧标量或效果快照", err)
	}
	particle, err := first.PRE2.Emitter(0)
	if err != nil || particle.ModelInstanceID != first.PRE2ObjectInstances[object.ID] || particle.NodeWorld[9] != object.World[12] || first.Ribbon.ModelCount() != 2 {
		t.Fatal("旧快照正文丢失原矩阵或成员", err)
	}
}
