package app

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

// 阻塞的是prepareOrdinaryNodes的实际剔除查询，不改变模型、节点或GPU边界语义。
type modelFramePriorityCull struct {
	entered, release chan struct{}
	once             sync.Once
}

func (s *modelFramePriorityCull) Contains(render.ObjectID) bool {
	s.once.Do(func() { close(s.entered); <-s.release })
	return false
}
func (s *modelFramePriorityCull) Count() int { return 0 }

func modelFramePriorityCommand(c *Controller) Command {
	return Command{Action: "edit", DocID: c.fx.docID, ExpectedRevision: c.mirrorRevision,
		Edit: editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{1, 1, 1, 1}, DeltaRaw: 1}}}}
}

func TestModelFrameWorkPriorityCancellation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		notify func(*Controller) error
		direct bool
		allow  bool
	}{
		{"合法作者入队", func(c *Controller) error { _, err := c.Submit(modelFramePriorityCommand(c)); return err }, true, true},
		{"实际相机变化", func(c *Controller) error { camera := c.camera; camera.Eye[0] += 16; return c.SetCamera(camera) }, true, true},
		{"实际窗口尺寸", func(c *Controller) error { return c.HostState(HostActive, 640, 480) }, true, true},
		{"实际窗口挂起", func(c *Controller) error { return c.HostState(HostSuspended, 320, 240) }, true, true},
		{"Finish拒绝尚未ready", func(*Controller) error { return nil }, false, false},
		{"Finish发现已到事件", func(c *Controller) error { c.events <- event{generation: c.generation}; return nil }, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, boundary, _, tick := newModelOverlapController(t)
			// 先真实接受第二帧，形成effect_objects/scalar_runtime的两条可复用备用列。
			startControllerCandidate(t, c, boundary, tick, 20)
			if err := c.FinishModelFrameWork(true); err != nil {
				t.Fatal(err)
			}
			if err := c.Tick(); err != nil {
				t.Fatal(err)
			}
			objects, scalars := slices.Clone(c.fx.objects.values), slices.Clone(c.fx.scalarObjects.states)
			objectSpare, scalarSpare := &c.fx.objectSpare[0], &c.fx.scalarSpare[0]
			bundle, pose, serial, clock := c.fx.lastBundle, c.runtime.poseSerial, c.playback.lastSerial, c.playback
			update, err := bundle.input.PRE2Resident.BorrowUpdate(0)
			if err != nil {
				t.Fatal(err)
			}
			gate := &modelFramePriorityCull{entered: make(chan struct{}), release: make(chan struct{})}
			release := sync.OnceFunc(func() { close(gate.release) })
			t.Cleanup(release)
			boundary.culled = func() doodadCullSelection { return gate }
			gpuCalls := 0
			boundary.prepare = func(render.ModelFrameInput) error { gpuCalls++; return nil }
			*tick = 40
			if err := c.startModelFrameWork(time.Unix(400, 0).Add(40*time.Millisecond), boundary); err != nil {
				t.Fatal(err)
			}
			w := c.modelWork
			if w == nil {
				t.Fatal("有效前态没有启动候选")
			}
			select {
			case <-gate.entered:
			case <-w.frame.ready:
				t.Fatal("候选未进入实际节点剔除查询")
			case <-time.After(5 * time.Second):
				t.Fatal("实际节点准备未到阻塞点")
			}
			// entered证明此前globalStep已经完成；取消只能放弃后面的pose准备。
			system, step, wall := c.runtime.system, c.runtime.stepSerial, c.runtime.lastNow
			if err := c.HostState(c.lifecycle, c.width, c.height); err != nil {
				t.Fatal(err)
			}
			if err := c.SetCamera(c.camera); err != nil {
				t.Fatal(err)
			}
			if _, err := c.Submit(Command{Action: "无效操作"}); err == nil {
				t.Fatal("失败请求夹具未被拒绝")
			}
			if w.ctx.Err() != nil {
				t.Fatal("相同宿主状态、相机或失败请求抢占了候选")
			}
			if err := tc.notify(c); err != nil {
				t.Fatal(err)
			}
			if tc.direct && !errors.Is(w.ctx.Err(), context.Canceled) {
				t.Fatal("实际变化未通知准备中的候选")
			}
			finished := make(chan error, 1)
			go func() { finished <- c.FinishModelFrameWork(tc.allow) }()
			select {
			case <-w.ctx.Done():
			case <-time.After(5 * time.Second):
				release()
				<-finished
				t.Fatal("Finish仍等完整ready才通知已知过期候选")
			}
			// Finish等待时不持c.mu，也没有把私有取消传回Controller或作者上下文。
			if err := c.SetCamera(c.camera); err != nil {
				t.Error(err)
			}
			if c.ctx.Err() != nil {
				t.Error("候选取消传回了Controller上下文")
			}
			release()
			if err := <-finished; err != nil {
				t.Fatal(err)
			}
			if w.frame.offered || !errors.Is(w.frame.err, context.Canceled) || gpuCalls != 0 || c.modelWork != nil || c.renderBlocked || c.lastError != "" {
				t.Fatal("取消没有在offer前退出，或污染作者/GPU路径", w.frame.err, gpuCalls)
			}
			if c.fx.lastBundle != bundle || c.runtime.poseSerial != pose || c.playback != clock || c.playback.lastSerial != serial ||
				!slices.Equal(c.fx.objects.values, objects) || !slices.Equal(c.fx.scalarObjects.states, scalars) ||
				&c.fx.objectSpare[0] != objectSpare || &c.fx.scalarSpare[0] != scalarSpare {
				t.Fatal("准备中取消接纳了模型/时钟或丢失两备用列")
			}
			if c.runtime.system != system || c.runtime.stepSerial != step || c.runtime.lastNow != wall {
				t.Fatal("取消撤回了已完成的全局真实时间步")
			}
			if held, err := bundle.input.PRE2Resident.BorrowUpdate(0); err != nil || !reflect.DeepEqual(held, update) {
				t.Fatal("取消改写旧驻留参数或其序号", err)
			}
			continued := false
			if err := c.runtime.run(context.Background(), func() error { continued = true; return nil }); err != nil || !continued {
				t.Fatal("后继实际FIFO事件无法继续", err)
			}
		})
	}

	t.Run("GPU尝试中新作者仍接纳驻留输入", func(t *testing.T) {
		c, boundary, status, tick := newModelOverlapController(t)
		pose, serial := c.runtime.poseSerial, c.playback.lastSerial
		var job Job
		boundary.prepare = func(input render.ModelFrameInput) error {
			var err error
			job, err = c.Submit(modelFramePriorityCommand(c))
			if err != nil {
				t.Error(err)
			}
			if c.modelWork.ctx.Err() == nil {
				t.Error("GPU准备中的新请求未发取消通知")
			}
			return render.ErrConflict
		}
		w := startControllerCandidate(t, c, boundary, tick, 20)
		update, err := w.frame.input.PRE2Resident.BorrowUpdate(0)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.FinishModelFrameWork(true); err != nil {
			t.Fatal("旧准备错误污染新作者请求", err)
		}
		if c.runtime.poseSerial != pose+1 || c.playback.lastSerial != serial+1 || c.modelWork != nil || c.modelPrepared != nil ||
			!c.fx.lastBundle.pending || c.fx.lastBundle.input.PRE2Resident != w.frame.input.PRE2Resident || c.renderBlocked {
			t.Fatal("GPU已尝试的输入被取消撤回或漏失败重送")
		}
		queued := c.jobs[job.ID]
		if queued.Status != "queued" || queued.Receipt != nil || !queued.CompletedUTC.IsZero() {
			t.Fatal("旧帧完成了新作者请求")
		}
		retry, _, err := c.runtime.publishEffects(c.ctx, c.fx, c.playback, status.View, time.Unix(400, 0).Add(40*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		retried, err := retry.PRE2Resident.BorrowUpdate(0)
		if err != nil || retry.PosePublishSerial != pose+1 || !reflect.DeepEqual(retried, update) {
			t.Fatal("取消后的重送漏失或重放驻留增量", err)
		}
	})
}
