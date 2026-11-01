package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R86i：带地形调度的open作业首次维护前不在goals；效果发布预算或模型完整准备失败同样让它失败，
// 结束loading、清bootstrapJob；零View身份与ScopePending仍保pending与loading，都不伪造完成回执。
func TestR86iBootstrapOpenFailsBeforeFirstMaintenance(t *testing.T) {
	budget := fmt.Errorf("效果新发布工作量：%w", mdx.ErrPRE2Budget)
	peak := fmt.Errorf("%w：PRE2候选与旧flight同时峰值", render.ErrUnsupported)
	for _, test := range []struct {
		name  string
		armed bool
		fail  bool
		run   func(*Controller) error
	}{
		{"未绑PRE2预算", false, true, func(c *Controller) error { return c.publishEffectsFailed(budget) }},
		{"已绑PRE2预算", true, true, func(c *Controller) error { return c.publishEffectsFailed(budget) }},
		{"未绑模型准备", false, true, func(c *Controller) error { return c.finishModelFrame(nil, render.ModelFrameInput{}, peak) }},
		{"零View身份", false, false, func(c *Controller) error {
			return c.publishEffectsFailed(errors.New("效果发布Doc/相机身份无效"))
		}},
		{"ScopePending", false, false, func(c *Controller) error {
			return c.finishModelFrame(nil, render.ModelFrameInput{}, render.ErrTerrainScopePending)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := &Controller{renderWake: make(chan struct{}), loading: true, bootstrapJob: "open", jobs: map[string]Job{
				"open":  {ID: "open", Action: "open", Status: "author_committed"},
				"done":  {ID: "done", Status: "completed"},
				"plain": {ID: "plain", Status: "state_accepted"},
			}, goals: map[string]frameGoal{"done": {}}}
			if test.armed {
				c.goals["open"] = frameGoal{}
			}
			err := test.run(c)
			j := c.jobs["open"]
			if j.Receipt != nil || !j.CompletedUTC.IsZero() {
				t.Fatal("失败伪造了完成回执")
			}
			if test.fail {
				if err == nil || j.Status != "failed" || !strings.Contains(j.Error, "状态已保留") || c.loading || c.bootstrapJob != "" {
					t.Fatal("首维护前失败未让open失败或未结束loading", err, j.Status, j.Error, c.loading, c.bootstrapJob)
				}
			} else if j.Status != "author_committed" || !c.loading || c.bootstrapJob != "open" {
				t.Fatal("零View身份或ScopePending改了open或loading", j.Status, c.loading, c.bootstrapJob)
			}
			if c.jobs["done"].Status != "completed" || c.jobs["plain"].Status != "state_accepted" {
				t.Fatal("已完成或不等帧的作业被改")
			}
		})
	}
}

func TestR86nScopePendingDefersFrozenFrame(t *testing.T) {
	ctx := context.Background()
	owner, tick := r36HostOwner(t)
	p := r46HostPrepared(t, "plain_pre2")
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	clock, view := r33AppClock(t, p), r13EffectView(t)
	now := time.Unix(400, 0)
	if err = clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	stamp := func() mdx.PRE2ClockStamp {
		return mdx.PRE2ClockStamp{DocID: doc.docID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial, CameraRevision: view.Revision}
	}
	if err = owner.globalStep(ctx, now, false, stamp()); err != nil {
		t.Fatal(err)
	}
	// 与Controller同样由实际renderer的scope资格进入窄入口；首发不能借等待吞掉错误。
	badView := view
	badView.Revision = 0
	word := r8AppPeek(t, owner.random)
	if _, _, deferred, e := owner.publishEffectsForScope(ctx, doc, clock, badView, now, false); e == nil || deferred || doc.lastBundle != nil || r8AppPeek(t, owner.random) != word {
		t.Fatal("scope等待吞掉首发身份错误或改了未接纳根", e)
	}
	first, firstStatus, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, now, false)
	if err != nil || deferred || !firstStatus.Present || first.SampleSerial == 0 || first.PRE2 == nil || doc.lastBundle == nil {
		t.Fatal("scope未Ready时跳过了第一次真实完整发布", err)
	}
	// 沿R13的40/80周期：首正delta带门迁Active，global500清门后再次发布才按rate8出生2粒。
	now = now.Add(250 * time.Millisecond)
	if err = owner.globalStep(ctx, now, false, stamp()); err != nil {
		t.Fatal(err)
	}
	first = r36HostStep(t, owner, tick, doc, clock, 250)
	active, err := first.PRE2.Emitter(0)
	if err != nil || active.RuntimeFlags&0x800 == 0 {
		t.Fatal("等待期前置未通过真实正delta发布激活PRE2", err)
	}
	now = now.Add(250 * time.Millisecond)
	if err = owner.globalStep(ctx, now, false, stamp()); err != nil {
		t.Fatal(err)
	}
	first = r36HostStep(t, owner, tick, doc, clock, 500)
	active, err = first.PRE2.Emitter(0)
	if err != nil || active.RuntimeFlags&0x800 == 0 || active.RuntimeFlags&0x80 != 0 || len(active.Live) != 2 {
		t.Fatal("等待期前置未沿原40/80周期由rate8真实出生2粒", err)
	}
	if err = owner.modelFrameResult(ctx, doc, first, render.ErrTerrainScopePending); err != nil {
		t.Fatal(err)
	}
	object := p.Scene.Objects[0]
	bundle, snapshot, state := doc.lastBundle, doc.lastSnapshot, doc.scalarObjects[object.ID]
	pose, acceptedClock := owner.poseSerial, *clock
	for _, ms := range []int64{750, 1000, 1250} {
		now = time.Unix(400, 0).Add(time.Duration(ms) * time.Millisecond)
		*tick = uint32(ms)
		if err = owner.beginHostRound(ctx, now); err != nil {
			t.Fatal(err)
		}
		step := owner.stepSerial
		if err = owner.globalStep(ctx, now, false, stamp()); err != nil {
			t.Fatal(err)
		}
		if _, err = owner.weatherHostRound(ctx, doc, stamp(), true); err != nil {
			t.Fatal(err)
		}
		system, word := owner.system, r8AppPeek(t, owner.random)
		candidate := *clock
		candidate.water = clock.water.clone()
		if err = candidate.advance(now, false); err != nil {
			t.Fatal(err)
		}
		input, status, deferred, e := owner.publishEffectsForScope(ctx, doc, &candidate, view, now, false)
		if e != nil || !deferred || input.SampleSerial != 0 || status.Present || doc.lastBundle != bundle || doc.lastSnapshot != snapshot || owner.system != system || owner.poseSerial != pose || doc.scalarObjects[object.ID] != state || r8AppPeek(t, owner.random) != word {
			t.Fatal("等待scope仍创建冻结attempt、改根或重做pose／RNG", e)
		}
		if owner.stepSerial != step+1 || clock.lastSerial != acceptedClock.lastSerial || clock.timelineUS != acceptedClock.timelineUS || clock.lastNow != acceptedClock.lastNow {
			t.Fatal("延期停止了原globalStep或接纳了候选clock")
		}
	}
	if owner.system.Cost().LiveParticles == 0 {
		t.Fatal("原globalStep没有推进真实已发布PRE2")
	}
	candidate := *clock
	candidate.water = clock.water.clone()
	if err = candidate.advance(now, false); err != nil {
		t.Fatal(err)
	}
	ready, readyStatus, deferred, err := owner.publishEffectsForScope(ctx, doc, &candidate, view, now, true)
	if err != nil || deferred || ready.SampleSerial <= first.SampleSerial || ready.PosePublishSerial != first.PosePublishSerial || ready.PRE2.Info().StepSerial != owner.stepSerial || readyStatus.Runtime.LiveParticles != owner.system.Cost().LiveParticles || doc.scalarObjects[object.ID] != state {
		t.Fatal("scope就绪没有冻结当前真实system或重做节点历史", err)
	}
	clock = &candidate
	if err = owner.modelFrameResult(ctx, doc, ready, nil); err != nil {
		t.Fatal(err)
	}
	warm, err := owner.installEffects(ctx, p, doc, nil)
	if err != nil || warm != doc || !doc.reframe {
		t.Fatal("真实同Doc暖恢复没有保留已接纳bundle", err)
	}
	bundle = doc.lastBundle
	if _, _, deferred, e := owner.publishEffectsForScope(ctx, doc, clock, view, now, false); e != nil || !deferred || doc.lastBundle != bundle || owner.poseSerial != pose {
		t.Fatal("暖bundle等待scope仍被重封或重做pose", e)
	}
	paused := true
	if !r36HostControl(t, clock, PlaybackControl{Paused: &paused}) {
		t.Fatal("实际模拟控制没有换代")
	}
	changed, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, now, false)
	if err != nil || deferred || changed.SimulationRevision != clock.revision || changed.PosePublishSerial <= ready.PosePublishSerial {
		t.Fatal("scope等待跳过了身份已改变的真实完整发布", err)
	}
	t.Run("bootstrap加载冻结与Ready重基", func(t *testing.T) {
		loadingOwner, loadingTick := r36HostOwner(t)
		wet := *p
		wet.Scene.Water = r5AppWaterSource(t)
		loadingDoc, e := loadingOwner.installEffects(ctx, &wet, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		loadingClock := r33AppClock(t, &wet)
		start := time.Unix(400, 0)
		if e = loadingClock.advance(start, false); e != nil {
			t.Fatal(e)
		}
		phase := loadingClock.water.states[0]
		loadingStamp := func() mdx.PRE2ClockStamp {
			return mdx.PRE2ClockStamp{DocID: loadingDoc.docID, Revision: loadingDoc.revision, TerrainOrder: loadingDoc.terrainOrder, SimulationRevision: loadingClock.revision, SampleSerial: loadingClock.lastSerial, CameraRevision: view.Revision}
		}
		loadingClock.installed(start)
		if e = loadingOwner.globalStep(ctx, start, true, loadingStamp()); e != nil {
			t.Fatal(e)
		}
		initial, initialStatus, deferred, e := loadingOwner.publishEffectsForScope(ctx, loadingDoc, loadingClock, view, start, false)
		if e != nil || deferred || !initialStatus.Present || initial.PRE2 == nil || initial.Water == nil {
			t.Fatal("bootstrap冻结吞掉首次完整发布", e)
		}
		if e = loadingOwner.modelFrameResult(ctx, loadingDoc, initial, render.ErrTerrainScopePending); e != nil {
			t.Fatal(e)
		}
		keptBundle, keptSystem := loadingDoc.lastBundle, loadingOwner.system
		keptPose, keptStep, keptWord := loadingOwner.poseSerial, loadingOwner.stepSerial, r8AppPeek(t, loadingOwner.random)
		waiting := start
		for _, seconds := range []int64{1, 15, 60} {
			waiting = start.Add(time.Duration(seconds) * time.Second)
			*loadingTick = uint32(seconds * 1000)
			if e = loadingOwner.beginHostRound(ctx, waiting); e != nil {
				t.Fatal(e)
			}
			// 与Controller窄资格一致，先重基实际clock及owner bundle，再走原frozen全局入口。
			loadingClock.installed(waiting)
			if e = loadingOwner.rebaseBootstrapClock(ctx, loadingDoc, waiting); e != nil {
				t.Fatal(e)
			}
			if e = loadingOwner.globalStep(ctx, waiting, true, loadingStamp()); e != nil {
				t.Fatal(e)
			}
			if _, e = loadingOwner.weatherHostRound(ctx, loadingDoc, loadingStamp(), false); e != nil {
				t.Fatal(e)
			}
			candidate := *loadingClock
			candidate.water = loadingClock.water.clone()
			if e = candidate.advance(waiting, true); e != nil {
				t.Fatal(e)
			}
			input, status, deferred, e := loadingOwner.publishEffectsForScope(ctx, loadingDoc, &candidate, view, waiting, false)
			if e != nil || !deferred || input.SampleSerial != 0 || status.Present || loadingDoc.lastBundle != keptBundle || loadingOwner.system != keptSystem || loadingOwner.poseSerial != keptPose || loadingOwner.stepSerial != keptStep || r8AppPeek(t, loadingOwner.random) != keptWord {
				t.Fatal("bootstrap等待仍clone／步进／重封或消费RNG", e)
			}
			if loadingClock.timelineUS != 0 || loadingClock.lastNow != waiting || !loadingClock.suspended || keptBundle.clock.lastNow != waiting || !keptBundle.clock.suspended || !loadingDoc.poseSuspended || loadingOwner.lastNow != waiting {
				t.Fatal("bootstrap实际或bundle时钟未只重基wall")
			}
			r5WaterEqual(t, loadingClock.water.states[0], phase)
			r5WaterEqual(t, keptBundle.clock.water.states[0], phase)
			r5WaterEqual(t, initial.Water.Types[0], phase)
		}
		readyAt := waiting.Add(250 * time.Millisecond)
		*loadingTick = 60250
		if e = loadingOwner.beginHostRound(ctx, readyAt); e != nil {
			t.Fatal(e)
		}
		if e = loadingOwner.globalStep(ctx, readyAt, false, loadingStamp()); e != nil {
			t.Fatal(e)
		}
		candidate := *loadingClock
		candidate.water = loadingClock.water.clone()
		if e = candidate.advance(readyAt, false); e != nil {
			t.Fatal(e)
		}
		resumed, _, deferred, e := loadingOwner.publishEffectsForScope(ctx, loadingDoc, &candidate, view, readyAt, true)
		if e != nil || deferred || resumed.SampleSerial <= initial.SampleSerial || resumed.PosePublishSerial != initial.PosePublishSerial || resumed.TimelineMS != 0 || candidate.timelineUS != 0 || loadingOwner.stepSerial != keptStep+1 || loadingOwner.lastNow != readyAt {
			t.Fatal("bootstrap Ready未恢复原步进或补跑了加载时长", e)
		}
		r5WaterEqual(t, candidate.water.states[0], phase)
		if e = loadingOwner.modelFrameResult(ctx, loadingDoc, resumed, nil); e != nil {
			t.Fatal(e)
		}
		// 旧bundle重送后沿既有suspended分支解除暂停，再以真实250ms更新模型与水。
		if e = candidate.advance(readyAt.Add(250*time.Millisecond), false); e != nil {
			t.Fatal(e)
		}
		if e = candidate.advance(readyAt.Add(500*time.Millisecond), false); e != nil {
			t.Fatal(e)
		}
		if candidate.timelineUS != 250000 || candidate.water.lastDeltaMS != 250 || candidate.water.states[0].TextureTime != .25 {
			t.Fatal("bootstrap恢复未沿原模型／水基点继续真实250ms")
		}
	})
	t.Run("资源安装前旧场景冻结与失败恢复", func(t *testing.T) {
		oldOwner, oldTick := r36HostOwner(t)
		wet := *p
		wet.Scene.Water = r5AppWaterSource(t)
		oldDoc, e := oldOwner.installEffects(ctx, &wet, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		oldClock := r33AppClock(t, &wet)
		start := time.Unix(400, 0)
		oldStamp := func() mdx.PRE2ClockStamp {
			return mdx.PRE2ClockStamp{DocID: oldDoc.docID, Revision: oldDoc.revision, TerrainOrder: oldDoc.terrainOrder, SimulationRevision: oldClock.revision, SampleSerial: oldClock.lastSerial, CameraRevision: view.Revision}
		}
		var accepted render.ModelFrameInput
		var acceptedStatus EffectSnapshot
		for _, ms := range []int64{0, 250, 500} {
			at := start.Add(time.Duration(ms) * time.Millisecond)
			*oldTick = uint32(ms)
			if e = oldOwner.beginHostRound(ctx, at); e != nil {
				t.Fatal(e)
			}
			if e = oldOwner.globalStep(ctx, at, false, oldStamp()); e != nil {
				t.Fatal(e)
			}
			if e = oldClock.advance(at, false); e != nil {
				t.Fatal(e)
			}
			accepted, acceptedStatus, e = oldOwner.publishEffects(ctx, oldDoc, oldClock, view, at)
			if e != nil {
				t.Fatal(e)
			}
		}
		live, e := accepted.PRE2.Emitter(0)
		if e != nil || len(live.Live) != 2 || oldClock.timelineUS != 500000 {
			t.Fatal("旧场景未沿真实40/80周期形成2粒前置", e)
		}
		// 零renderer保持原未Open错误门；这里只证Controller早退，不假称有GPU或Draw成功。
		oldRenderer := &render.Renderer{}
		controller := &Controller{ctx: ctx, lifecycle: HostActive, renderer: oldRenderer, runtime: oldOwner, fx: oldDoc, playback: oldClock, prepared: &wet, effects: acceptedStatus, loading: true, generation: 7, camera: Camera{Revision: view.Revision}, renderWake: make(chan struct{}), jobs: map[string]Job{"reopen": {ID: "reopen", Action: "open", Status: "running", generation: 7, order: 1}}, goals: map[string]frameGoal{}}
		keptBundle, keptSystem := oldDoc.lastBundle, oldOwner.system
		keptPose, keptStep, keptSample, keptWord := oldOwner.poseSerial, oldOwner.stepSerial, oldClock.lastSerial, r8AppPeek(t, oldOwner.random)
		phase := oldClock.water.states[0]
		waiting := start.Add(500 * time.Millisecond)
		for _, seconds := range []int64{1, 15, 60} {
			waiting = start.Add(500*time.Millisecond + time.Duration(seconds)*time.Second)
			*oldTick = uint32(500 + seconds*1000)
			controller.ownerNow = waiting
			if e = oldOwner.beginHostRound(ctx, waiting); e != nil {
				t.Fatal(e)
			}
			if e = controller.advanceModels(waiting); e != nil {
				t.Fatal(e)
			}
			if e = controller.prepareModelFrame(); e != nil {
				t.Fatal("安装前未在旧场景真实View拒绝门前早退", e)
			}
			if oldOwner.system != keptSystem || oldOwner.stepSerial != keptStep || oldOwner.poseSerial != keptPose || oldDoc.lastBundle != keptBundle || oldClock.lastSerial != keptSample || r8AppPeek(t, oldOwner.random) != keptWord {
				t.Fatal("安装前等待仍clone／Step／pose／sample或消费RNG")
			}
			if oldClock.timelineUS != 500000 || oldClock.lastNow != waiting || !oldClock.suspended || keptBundle.clock.lastNow != waiting || !keptBundle.clock.suspended || oldOwner.lastNow != waiting || !oldDoc.poseSuspended {
				t.Fatal("安装前等待没有只重基实际及bundle时钟")
			}
			r5WaterEqual(t, oldClock.water.states[0], phase)
			r5WaterEqual(t, keptBundle.clock.water.states[0], phase)
			r5WaterEqual(t, accepted.Water.Types[0], phase)
			job := controller.jobs["reopen"]
			if controller.playback != oldClock || controller.fx != oldDoc || controller.prepared != &wet || controller.renderer != oldRenderer || controller.renderBlocked || !controller.loading || controller.bootstrapJob != "" || job.Status != "running" || job.Receipt != nil || !job.CompletedUTC.IsZero() || len(controller.goals) != 0 {
				t.Fatal("安装前等待更换旧资源／job或伪造完成")
			}
		}
		controller.finishLoadError(work{job: "reopen", generation: 7}, errors.New("新图资源准备失败"))
		failed := controller.jobs["reopen"]
		if controller.loading || failed.Status != "failed" || failed.Receipt != nil || !failed.CompletedUTC.IsZero() || controller.fx != oldDoc || controller.renderer != oldRenderer || controller.playback != oldClock {
			t.Fatal("资源失败没有保旧场景或假完成了open")
		}
		for _, ms := range []int64{250, 500} {
			at := waiting.Add(time.Duration(ms) * time.Millisecond)
			*oldTick = uint32(60500 + ms)
			controller.ownerNow = at
			if e = oldOwner.beginHostRound(ctx, at); e != nil {
				t.Fatal(e)
			}
			if e = controller.advanceModels(at); e != nil {
				t.Fatal(e)
			}
			if e = oldClock.advance(at, false); e != nil {
				t.Fatal(e)
			}
			if _, _, e = oldOwner.publishEffects(ctx, oldDoc, oldClock, view, at); e != nil {
				t.Fatal("失败回旧图未恢复真实发布", e)
			}
		}
		if oldOwner.stepSerial != keptStep+2 || oldOwner.poseSerial != keptPose+2 || oldOwner.system.Cost().LiveParticles == 0 || oldClock.timelineUS != 750000 || oldClock.water.lastDeltaMS != 250 || oldClock.water.states[0].TextureTime != .75 {
			t.Fatal("资源失败后未续真实小dt或补跑加载时长")
		}
		if e = controller.prepareModelFrame(); e == nil || !strings.Contains(e.Error(), "效果发布Doc/相机身份无效") || !controller.renderBlocked {
			t.Fatal("退出loading仍吞原未Open View错误", e)
		}
	})
}
