package app

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"kaijuengine.com/engine"
	"terrainstudiokaijuv3/internal/render"
)

// 只替代GPU边界的状态/Prepare；CPU发布、候选FIFO、Controller接纳和Tick均走生产核。
// 初始回执是明确的边界输入，不作为真实GPU或Present证据。
func newModelOverlapController(t *testing.T) (*Controller, modelFrameOwner, *render.Status, *uint32) {
	t.Helper()
	runtime, tick := r36HostOwner(t)
	p := r46HostPrepared(t, "plain_pre2")
	p.Scene.NativePoints = nil
	fx, err := runtime.installEffects(context.Background(), p, nil, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	clock, view := r33AppClock(t, p), r13EffectView(t)
	now := time.Unix(400, 0)
	if err := clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	input, effects, err := runtime.publishEffects(context.Background(), fx, clock, view, now)
	if err != nil {
		t.Fatal(err)
	}
	dnc, err := newDNCRuntime(p)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	close(done)
	c := &Controller{ctx: ctx, cancel: cancel, runtime: runtime, fx: fx, prepared: p, playback: clock, effects: effects, dnc: dnc,
		host: &engine.Host{}, scene: 48, generation: 1, lifecycle: HostActive, mirrorRevision: fx.revision,
		terrainAcceptedOrder: fx.terrainOrder, terrainQueuedOrder: fx.terrainOrder, width: 320, height: 240,
		camera: defaultCamera([3]float64{}), events: make(chan event, 64), queue: make(chan work, 64), done: done,
		jobs: map[string]Job{}, goals: map[string]frameGoal{}}
	if err := c.finishModelFrame(clock, input, nil); err != nil {
		t.Fatal(err)
	}
	status := &render.Status{DocID: fx.docID, Scene: c.scene, AppliedRevision: fx.revision, View: view,
		EnvironmentRevision: p.Scene.Environment.Revision, DesiredSimulationRevision: clock.revision,
		ReadySimulationRevision: clock.revision, ReadySampleSerial: input.SampleSerial,
		LastPresented: &render.Receipt{Identity: render.FrameIdentity{DocID: fx.docID, Scene: c.scene, Revision: fx.revision,
			CameraRevision: view.Revision, EnvironmentRevision: p.Scene.Environment.Revision, SimulationRevision: clock.revision}, CompletedUTC: now, PresentedUTC: now}}
	boundary := modelFrameOwner{status: func() render.Status { return *status }, scope: func() bool { return true },
		culled: func() doodadCullSelection { return nil }, prepare: func(input render.ModelFrameInput) error {
			status.ReadySimulationRevision, status.ReadySampleSerial = input.SimulationRevision, input.SampleSerial
			return nil
		}}
	t.Cleanup(func() {
		c.host = nil
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})
	return c, boundary, status, tick
}

func startControllerCandidate(t *testing.T, c *Controller, boundary modelFrameOwner, tick *uint32, ms uint32) *modelFrameWork {
	t.Helper()
	*tick = ms
	if err := c.startModelFrameWork(time.Unix(400, 0).Add(time.Duration(ms)*time.Millisecond), boundary); err != nil {
		t.Fatal(err)
	}
	w := c.modelWork
	if w == nil {
		t.Fatal("合法已呈现前态没有进入Controller候选路径")
	}
	waitEffectsCandidate(t, &w.frame)
	return w
}

func TestControllerModelFrameOverlapLifecycle(t *testing.T) {
	t.Run("连续真实pose与Tick不重步进", func(t *testing.T) {
		c, boundary, _, tick := newModelOverlapController(t)
		prepared := 0
		gpu := boundary.prepare
		boundary.prepare = func(input render.ModelFrameInput) error {
			prepared++
			if c.runtime.poseSerial+1 != input.PosePublishSerial || c.fx.lastBundle.input.SampleSerial >= input.SampleSerial {
				t.Error("GPU准备前CPU候选已经接纳")
			}
			return gpu(input)
		}
		firstClock := c.playback
		firstPose := c.effects.PosePublishSerial
		for i, ms := range []uint32{20, 40, 60} {
			w := startControllerCandidate(t, c, boundary, tick, ms)
			if !w.frame.offered {
				t.Fatal("有效Controller候选准备失败", w.frame.err)
			}
			if err := c.startModelFrameWork(time.Unix(400, 0).Add(time.Second), boundary); err != nil || c.modelWork != w {
				t.Fatal("单候选限制失效", err)
			}
			if err := c.FinishModelFrameWork(true); err != nil {
				t.Fatal(err)
			}
			pose, step := c.runtime.poseSerial, c.runtime.stepSerial
			if c.modelWork != nil || c.modelPrepared != w || c.playback.readySerial != w.frame.input.SampleSerial ||
				c.effects.PosePublishSerial != firstPose+uint64(i+1) || c.playback.timelineMS() != int64(ms) {
				t.Fatal("实际新pose、时钟或完成标记不符")
			}
			if err := c.Tick(); err != nil || c.runtime.poseSerial != pose || c.runtime.stepSerial != step || c.modelPrepared != nil {
				t.Fatal("已准备空闲Tick再次globalStep或发布pose", err)
			}
		}
		if prepared != 3 || firstClock.lastSerial != 1 || firstClock.timelineMS() != 0 {
			t.Fatal("未形成三个独立GPU准备输入或写穿旧clock", prepared)
		}
	})

	t.Run("相机作者打开恢复暂停与尺寸优先", func(t *testing.T) {
		cases := []struct {
			name   string
			change func(*testing.T, *Controller)
		}{
			{"相机", func(t *testing.T, c *Controller) {
				if err := c.Navigate(8, 3, 0, false); err != nil {
					t.Fatal(err)
				}
			}},
			{"最小化", func(t *testing.T, c *Controller) {
				if err := c.HostState(HostSuspended, 0, 0); err != nil {
					t.Fatal(err)
				}
			}},
			{"尺寸", func(t *testing.T, c *Controller) {
				if err := c.HostState(HostActive, 640, 480); err != nil {
					t.Fatal(err)
				}
			}},
			{"作者", func(t *testing.T, c *Controller) {
				if _, err := c.Submit(Command{Action: "edit", DocID: c.fx.docID, ExpectedRevision: c.mirrorRevision}); err != nil {
					t.Fatal(err)
				}
			}},
			{"打开", func(t *testing.T, c *Controller) {
				if _, err := c.Submit(Command{Action: "open", Path: "候选生命周期输入.w3x"}); err != nil {
					t.Fatal(err)
				}
			}},
			{"恢复", func(t *testing.T, c *Controller) {
				if _, err := c.Submit(Command{Action: "recover", DocID: c.fx.docID, ExpectedRevision: c.mirrorRevision}); err != nil {
					t.Fatal(err)
				}
			}},
			{"暂停控制", func(t *testing.T, c *Controller) {
				paused := true
				r36HostControl(t, c.playback, PlaybackControl{Paused: &paused})
			}},
			{"环境", func(t *testing.T, c *Controller) { c.prepared.Scene.Environment.Revision++ }},
			{"已到事件", func(t *testing.T, c *Controller) { c.events <- event{generation: c.generation} }},
			{"指针手势", func(t *testing.T, c *Controller) { c.gesture = &pointerGesture{} }},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				c, boundary, _, tick := newModelOverlapController(t)
				calls := 0
				boundary.prepare = func(render.ModelFrameInput) error { calls++; return nil }
				w := startControllerCandidate(t, c, boundary, tick, 20)
				pose, serial, bundle := c.runtime.poseSerial, c.playback.lastSerial, c.fx.lastBundle
				tc.change(t, c)
				if err := c.FinishModelFrameWork(true); err != nil || calls != 0 || c.runtime.poseSerial != pose ||
					c.playback.lastSerial != serial || c.fx.lastBundle != bundle || c.modelWork != nil || !errors.Is(w.frame.err, errEffectsCandidateAborted) {
					t.Fatal("过期候选进入GPU或接纳了模型/驻留状态", err)
				}
			})
		}
	})

	t.Run("暖恢复与实际暂停后继续", func(t *testing.T) {
		c, boundary, status, tick := newModelOverlapController(t)
		startControllerCandidate(t, c, boundary, tick, 20)
		if err := c.HostState(HostSuspended, 320, 240); err != nil {
			t.Fatal(err)
		}
		if err := c.FinishModelFrameWork(true); err != nil {
			t.Fatal(err)
		}
		if err := c.HostState(HostActive, 320, 240); err != nil {
			t.Fatal(err)
		}
		// 同Doc恢复仍用真实installEffects，重送正文不重新推进pose。
		fx, err := c.runtime.installEffects(c.ctx, c.prepared, c.fx, nil, false)
		if err != nil || fx != c.fx || !fx.reframe {
			t.Fatal("暖恢复丢失原运行态", err)
		}
		c.cameraPending = false
		beforePose, beforeSerial := c.runtime.poseSerial, c.playback.lastSerial
		input, effects, err := c.runtime.publishEffects(c.ctx, fx, c.playback, status.View, time.Unix(400, 0).Add(40*time.Millisecond))
		if err != nil || input.PosePublishSerial != beforePose || input.SampleSerial <= beforeSerial {
			t.Fatal("暖恢复未重送原pose", err)
		}
		c.effects = effects
		if err := c.runtime.modelFrameResult(c.ctx, fx, input, nil); err != nil {
			t.Fatal(err)
		}
		if err := c.finishModelFrame(c.playback, input, nil); err != nil {
			t.Fatal(err)
		}
		paused := true
		r36HostControl(t, c.playback, PlaybackControl{Paused: &paused})
		status.DesiredSimulationRevision = c.playback.revision
		status.LastPresented.Identity.SimulationRevision = c.playback.revision
		input, effects, err = c.runtime.publishEffects(c.ctx, fx, c.playback, status.View, time.Unix(400, 0).Add(40*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		c.effects = effects
		if err := c.finishModelFrame(c.playback, input, nil); err != nil {
			t.Fatal(err)
		}
		beforeMS := c.playback.timelineMS()
		startControllerCandidate(t, c, boundary, tick, 60)
		if err := c.FinishModelFrameWork(true); err != nil || c.playback.timelineMS() != beforeMS || !c.playback.paused {
			t.Fatal("暂停候选改变逻辑时间", err)
		}
		if err := c.Tick(); err != nil {
			t.Fatal(err)
		}
		paused = false
		r36HostControl(t, c.playback, PlaybackControl{Paused: &paused})
		status.DesiredSimulationRevision = c.playback.revision
		status.LastPresented.Identity.SimulationRevision = c.playback.revision
		input, effects, err = c.runtime.publishEffects(c.ctx, fx, c.playback, status.View, time.Unix(400, 0).Add(60*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		c.effects = effects
		if err := c.finishModelFrame(c.playback, input, nil); err != nil {
			t.Fatal(err)
		}
		startControllerCandidate(t, c, boundary, tick, 80)
		if err := c.FinishModelFrameWork(true); err != nil || c.playback.timelineMS() != beforeMS+20 {
			t.Fatal("恢复后未按活前态继续实际时间", err)
		}
	})

	t.Run("ready后取消不能撤回已尝试GPU输入", func(t *testing.T) {
		c, boundary, status, tick := newModelOverlapController(t)
		pose := c.runtime.poseSerial
		boundary.prepare = func(input render.ModelFrameInput) error {
			c.cancel()
			return render.ErrConflict
		}
		w := startControllerCandidate(t, c, boundary, tick, 20)
		update, err := w.frame.input.PRE2Resident.BorrowUpdate(0)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.FinishModelFrameWork(true); !errors.Is(err, render.ErrConflict) || c.runtime.poseSerial != pose+1 ||
			c.modelWork != nil || !c.fx.lastBundle.pending || c.fx.lastBundle.input.PRE2Resident != w.frame.input.PRE2Resident {
			t.Fatal("取消撤回GPU已尝试的CPU增量或漏真实错误", err)
		}
		retry, _, err := c.runtime.publishEffects(context.Background(), c.fx, c.playback, status.View, time.Unix(400, 0).Add(40*time.Millisecond))
		retried, re := retry.PRE2Resident.BorrowUpdate(0)
		if err != nil || re != nil || !reflect.DeepEqual(update, retried) || retry.PosePublishSerial != pose+1 {
			t.Fatal("取消后的真实重送丢失或重复参数更新", err, re)
		}
	})

	t.Run("过期错误与关闭解除候选", func(t *testing.T) {
		c, boundary, _, tick := newModelOverlapController(t)
		read := c.runtime.ticks.read
		c.runtime.ticks.read = func() (uint32, error) { return 0, errors.New("旧来源受控时钟错误") }
		w := startControllerCandidate(t, c, boundary, tick, 20)
		if w.frame.offered {
			t.Fatal("准备错误仍等待确认")
		}
		if _, err := c.Submit(Command{Action: "open", Path: "新来源生命周期输入.w3x"}); err != nil {
			t.Fatal(err)
		}
		if err := c.FinishModelFrameWork(true); err != nil || c.renderBlocked || c.lastError != "" {
			t.Fatal("旧来源准备错误污染新代", err)
		}
		c.runtime.ticks.read = read
		<-c.queue
		c.loading = false
		c.jobs = map[string]Job{}
		w = startControllerCandidate(t, c, boundary, tick, 40)
		pose := c.runtime.poseSerial
		c.host = nil
		if err := c.Close(); err != nil || c.modelWork != nil || c.fx != nil || c.runtime.poseSerial != pose {
			t.Fatal("关闭未先放弃候选再退休FX", err)
		}
		select {
		case <-w.frame.done:
		default:
			t.Fatal("关闭遗留持FIFO的候选")
		}
	})
}
