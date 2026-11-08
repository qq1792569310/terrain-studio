package app

import (
	"context"
	"slices"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestOrdinaryScalarFrameWorkspace(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(400, 0)
	p := r46HostPrepared(t, "plain")
	p.Scene.NativePoints = nil
	object, other := p.Scene.Objects[0], p.Scene.Objects[1]
	// 普通节点和标量用R46真实Game源，另加R16纯条带触发节点阶段之后的回调失败。
	ribbon := r16AppPrepared(t, p.Scene.DocID, false, false, true, false)
	strip := ribbon.Scene.Objects[0]
	strip.ID.Slot = max(object.ID.Slot, other.ID.Slot) + 1
	p.Scene.Objects = append(p.Scene.Objects, strip)
	p.Scene.Models = append(p.Scene.Models, ribbon.Scene.Models...)
	p.Scene.Textures = append(p.Scene.Textures, ribbon.Scene.Textures...)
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
		// 一次宿主轮读及R16实例的三次实际条带回调。
		value := uint32(ms)
		ticks.values = append(ticks.values[:ticks.calls], value, value, value, value)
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
			t.Fatal("真实普通节点与标量未发布", ms, err)
		}
		return input
	}
	check := func(input render.ModelFrameInput, object render.Object, ms int32) (*mdx.NodePoseResult, *mdx.ClassicScalarResult) {
		t.Helper()
		node := r46HostNode(t, doc, input, object, ms, float32(ms))
		scalar, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil || scalar.Info().Time.FrameMS != ms || scalar.Info().Opacity != object.Appearance.Opacity {
			t.Fatal("实际标量时刻或作者属性不符", ms, err)
		}
		return node, scalar
	}

	first := publish(0)
	firstNode, firstScalar := check(first, object, 0)
	_, otherScalar := check(first, other, 0)
	firstNodeInfo, firstScalarInfo := firstNode.Info(), firstScalar.Info()
	// 私有状态列地址只辅助证明旧缓冲实际复用，首帧读者仍持独立冻结结果。
	firstStorage := &doc.scalarObjects.states[0]
	check(publish(40), object, 40)
	secondStorage := &doc.scalarObjects.states[0]
	third := publish(80)
	check(third, object, 80)
	if secondStorage == firstStorage || &doc.scalarObjects.states[0] != firstStorage {
		t.Fatal("真实三帧未交替复用两条状态列")
	}

	live, bundle := slices.Clone(doc.scalarObjects.states), doc.lastBundle
	reads := ticks.calls
	ticks.failAt = reads + 2
	if _, err := attempt(96); err == nil || err.Error() != "受控DWORD失败" || ticks.calls != reads+2 {
		t.Fatal("夹具未到普通节点准备后的实际条带回调", err, ticks.calls-reads)
	}
	ticks.failAt = 0
	if doc.lastBundle != bundle || owner.poseSerial != third.PosePublishSerial || clock.lastSerial != third.SampleSerial ||
		!slices.Equal(doc.scalarObjects.states, live) || &doc.scalarObjects.states[0] != firstStorage ||
		len(doc.scalarSpare) != 2 || &doc.scalarSpare[0] != secondStorage {
		t.Fatal("准备后失败改写了活状态或旧帧，或没有归还候选")
	}
	accepted := publish(96)
	actualNode, actualScalar := check(accepted, object, 96)
	check(accepted, other, 96)
	if &doc.scalarObjects.states[0] != secondStorage || accepted.PosePublishSerial != third.PosePublishSerial+1 {
		t.Fatal("后继真实发布未复用失败候选")
	}

	if err := owner.modelFrameResult(ctx, doc, accepted, render.ErrConflict); err != nil {
		t.Fatal(err)
	}
	reads = ticks.calls
	retry, _, err := owner.publishEffects(ctx, doc, clock, view, now.Add(96*time.Millisecond))
	if err != nil || ticks.calls != reads || retry.SampleSerial <= accepted.SampleSerial || retry.PosePublishSerial != accepted.PosePublishSerial ||
		&doc.scalarObjects.states[0] != secondStorage || &doc.scalarSpare[0] != firstStorage {
		t.Fatal("重送交换了状态列或重复推进模型", err)
	}
	retryNode, retryScalar := check(retry, object, 96)
	if retryNode.Info().LastPoseStamp != actualNode.Info().LastPoseStamp || retryScalar != actualScalar {
		t.Fatal("重送重新取样了节点或标量正文")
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
	oldTable := doc.scalarObjects
	moved := object
	moved.World[12] += 32
	moved.Appearance.Opacity = 127
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: object, After: moved}}})
	if &doc.scalarObjects.states[0] == secondStorage || oldTable.get(object.ID).world != war3ModelWorld(object.World) ||
		doc.scalarObjects.get(object.ID).world != war3ModelWorld(moved.World) || doc.scalarObjects.get(object.ID).opacity != 127 {
		t.Fatal("作者属性更新未保留独占的状态列")
	}
	apply(render.ChangeSet{Remove: []render.ObjectID{other.ID}})
	if len(doc.scalarObjects.states) != 1 || doc.scalarObjects.index == oldTable.index || len(doc.scalarSpare) != 2 || &doc.scalarSpare[0] != firstStorage {
		t.Fatal("成员移除未冻结新目录，或作者借用了帧备用列")
	}
	final := publish(120)
	check(final, moved, 120)
	states := doc.scalarObjects.states
	if len(states) != 1 || &states[0] != firstStorage || cap(states) < 2 || states[:2][1] != (scalarObjectState{}) {
		t.Fatal("缩小后未复用状态列或清除旧尾部引用")
	}
	if _, err := final.ScalarResults.ResolveClassicScalarResult(other.ID, other.Asset, other.ModelSourceKey); err == nil {
		t.Fatal("新帧仍解析已移除实例")
	}

	keptNode, err := first.NodePoses.ResolveNodePoseResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || keptNode != firstNode || keptNode.Info() != firstNodeInfo {
		t.Fatal("后继发布改写了首帧冻结节点", err)
	}
	world, err := keptNode.NodeWorld(0)
	if err != nil || world[9] != object.World[12] {
		t.Fatal("旧节点正文丢失原矩阵", world, err)
	}
	keptScalar, err := first.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || keptScalar != firstScalar || keptScalar.Info() != firstScalarInfo {
		t.Fatal("后继发布改写了首帧冻结标量", err)
	}
	if kept, err := first.ScalarResults.ResolveClassicScalarResult(other.ID, other.Asset, other.ModelSourceKey); err != nil || kept != otherScalar {
		t.Fatal("成员移除改写了旧冻结目录", err)
	}
}
