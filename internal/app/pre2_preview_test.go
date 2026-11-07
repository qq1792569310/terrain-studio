package app

import (
	"context"
	"math"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestPRE2OffscreenCadenceAndVisibleCatchup(t *testing.T) {
	ctx := context.Background()
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.Close(); err != nil {
			t.Error(err)
		}
	})
	p := r13EffectPrepared(t, "PRE2屏外错峰与入镜", false, false)
	compiled := r79AppCompile(t, r13EffectMDL)
	p.Scene.Models[0].PRE2, p.Scene.Models[0].NodePose = compiled.PRE2, compiled.NodePose
	p.Scene.Models[0].NodeDomain, p.Scene.Models[0].VisibilityDomain = mdx.ClassicNodeGameArithmetic, mdx.PRE2VisibilityGame
	first := p.Scene.Objects[0]
	second := first
	second.ID.Slot = 8
	p.Scene.Objects = append(p.Scene.Objects, second)
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.retireEffects(ctx, doc); err != nil {
			t.Error(err)
		}
	})
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(100, 0)
	allHidden := effectDoodadCullMap{first.ID: true, second.ID: true}
	checkClocks := func(ms int32, previous [2]int32) {
		t.Helper()
		// shore_runtime.go的effectModel分别保本帧时基和上次实际发布时基。
		for i, id := range [2]render.ObjectID{first.ID, second.ID} {
			model := doc.objects.get(id)
			if model.currentMS != ms || model.previousMS != previous[i] || model.first || !model.pre2VisibilityF || !model.ribbonAnchored || model.ribbonAnchor != clock.objects[id] || model.ribbonGlobalRevision != clock.ribbonGlobalRevision {
				t.Fatalf("%dms对象%d时基或发布状态有误，实得当前%d上次%d，预期上次%d", ms, id.Slot, model.currentMS, model.previousMS, previous[i])
			}
		}
	}
	publish := func(ms int32, culled doodadCullSelection, previous [2]int32) (render.ModelFrameInput, EffectSnapshot) {
		t.Helper()
		at := now.Add(time.Duration(ms) * time.Millisecond)
		if err := owner.globalStep(ctx, at, clock.paused, mdx.PRE2ClockStamp{DocID: doc.docID}); err != nil {
			t.Fatal(err)
		}
		if err := clock.advance(at, false); err != nil {
			t.Fatal(err)
		}
		input, status, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, at, true, culled)
		if err != nil || deferred || input.PRE2 == nil {
			t.Fatalf("%dms未到达真实发布，延期%t，错误%v", ms, deferred, err)
		}
		checkClocks(ms, previous)
		return input, status
	}
	readFirst := func(input render.ModelFrameInput) mdx.PRE2EmitterSnapshot {
		t.Helper()
		emitter, err := input.PRE2.Emitter(0)
		if err != nil || emitter.ModelInstanceID != input.PRE2ObjectInstances[first.ID] || len(emitter.Live) != 2 {
			t.Fatal("可画正文未包含首对象的两粒子", err, emitter)
		}
		return emitter
	}

	publish(0, allHidden, [2]int32{0, 0})
	publish(125, allHidden, [2]int32{0, 125})
	publish(250, allHidden, [2]int32{250, 125})
	_, staggered := publish(375, allHidden, [2]int32{250, 375})
	if staggered.Runtime.LiveParticles != 2 || staggered.Runtime.ModelCount != 2 {
		t.Fatal("错峰到期未在完整运行态产生两粒子", staggered.Runtime)
	}
	view.Revision++
	visible, active := publish(500, nil, [2]int32{500, 500})
	if visible.PRE2.EmitterCount() != 2 || active.Runtime.LiveParticles != 5 {
		t.Fatal("无剔除选择时两实例未实际发布", active.Runtime)
	}
	old := readFirst(visible)
	oldInfo := visible.PRE2.Info()

	view.Revision++
	publish(540, allHidden, [2]int32{500, 500})
	hidden, hiddenStatus := publish(580, allHidden, [2]int32{500, 500})
	if hidden.PRE2.EmitterCount() != 0 || len(hidden.PRE2DrawModels) != 0 || hiddenStatus.Runtime != active.Runtime {
		t.Fatal("短间隔屏外延期改变了绘制投影或运行态计数", hiddenStatus.Runtime)
	}
	word := r8AppPeek(t, owner.random)
	if err := owner.modelFrameResult(ctx, doc, hidden, render.ErrConflict); err != nil {
		t.Fatal(err)
	}
	retry, retryStatus, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, now.Add(580*time.Millisecond), true, allHidden)
	if err != nil || deferred || retry.SampleSerial <= hidden.SampleSerial || retry.PosePublishSerial != hidden.PosePublishSerial || owner.poseSerial != hidden.PosePublishSerial || retry.PRE2.EmitterCount() != 0 || len(retry.PRE2DrawModels) != 0 || retryStatus.Runtime != hiddenStatus.Runtime || r8AppPeek(t, owner.random) != word {
		t.Fatal("屏外重送改变了投影或重复推进逻辑", err, deferred, retryStatus.Runtime)
	}
	checkClocks(580, [2]int32{500, 500})
	if err := owner.modelFrameResult(ctx, doc, retry, nil); err != nil {
		t.Fatal(err)
	}

	view.Revision++
	returned, returnedStatus := publish(600, effectDoodadCullMap{second.ID: true}, [2]int32{600, 500})
	if returned.PRE2.EmitterCount() != 1 || len(returned.PRE2DrawModels) != 1 || returnedStatus.Runtime.LiveParticles != 5 {
		t.Fatal("提前入镜没有仅提交已补算的首对象", returnedStatus.Runtime)
	}
	current := readFirst(returned)
	if current.EmitterInstanceID != old.EmitterInstanceID || current.ModelInstanceID != old.ModelInstanceID {
		t.Fatal("提前入镜替换了原实例", current)
	}
	for i, previous := range old.Live {
		particle := current.Live[i]
		if particle.PoolSlot != previous.PoolSlot || math.Abs(float64(particle.Particle.Age)-float64(previous.Particle.Age)-0.100) > 1e-6 {
			t.Fatal("入镜前未按上次实际发布累计100ms或发生了额外步进", previous, particle)
		}
	}

	paused := true
	if !r36HostControl(t, clock, PlaybackControl{Paused: &paused}) {
		t.Fatal("暂停控制未生效")
	}
	word = r8AppPeek(t, owner.random)
	view.Revision++
	_, frozen := publish(610, allHidden, [2]int32{610, 610})
	if frozen.Runtime != returnedStatus.Runtime || r8AppPeek(t, owner.random) != word {
		t.Fatal("暂停强制发布推进了粒子或随机流", frozen.Runtime)
	}
	paused = false
	frame := int32(1000)
	seek := ObjectPlaybackControl{Handle: editdoc.Handle{Slot: first.ID.Slot, Generation: first.ID.Generation}, Asset: first.Asset, FrameMS: &frame}
	if !r36HostControl(t, clock, PlaybackControl{Paused: &paused, Objects: []ObjectPlaybackControl{seek}}) {
		t.Fatal("对象播放锚未变化")
	}
	publish(615, allHidden, [2]int32{615, 610})
	global := uint32(3000)
	if !r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global}) {
		t.Fatal("全局播放来源未变化")
	}
	publish(620, allHidden, [2]int32{620, 620})
	if kept := readFirst(visible); !reflect.DeepEqual(kept, old) || visible.PRE2.Info() != oldInfo {
		t.Fatal("延期、重送或补算改写了旧冻结快照")
	}
}
