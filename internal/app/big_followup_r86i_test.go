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
	if err = owner.modelFrameResult(ctx, doc, first, render.ErrTerrainScopePending); err != nil {
		t.Fatal(err)
	}
	object := p.Scene.Objects[0]
	bundle, snapshot, state := doc.lastBundle, doc.lastSnapshot, doc.scalarObjects[object.ID]
	pose, acceptedClock := owner.poseSerial, *clock
	for _, ms := range []int64{250, 500, 750} {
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
}
