package app

import (
	"context"
	"fmt"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 私有边界只在宿主线程调用；后台只借提前捕获的View和冻结剔除选择。
type modelFrameOwner struct {
	renderer *render.Renderer
	status   func() render.Status
	scope    func() bool
	culled   func() doodadCullSelection
	prepare  func(render.ModelFrameInput) error
}

type modelFrameWork struct {
	frame                  effectsFrameCandidate
	ctx                    context.Context
	cancel                 context.CancelFunc
	owner                  modelFrameOwner
	runtime                *ProcessRuntime
	doc                    *editdoc.Document
	prepared               *sceneimport.Prepared
	fx                     *effectDocument
	before                 *playbackClock
	clock                  playbackClock
	docID                  string
	simulation             uint64
	generation, nextJob    uint64
	scene, revision, order uint64
	environment            uint64
	view                   render.ViewState
	weather                WeatherSnapshot
	advanced               bool
}

// StartModelFrameWork在当前Tick和窗口输入结束后调用，最多保留一个候选。
func (c *Controller) StartModelFrameWork() error {
	c.mu.RLock()
	r := c.renderer
	c.mu.RUnlock()
	if r == nil {
		return nil
	}
	return c.startModelFrameWork(time.Now(), modelFrameOwner{
		renderer: r, status: r.FrameStatus, scope: r.TerrainScopeReady,
		culled: func() doodadCullSelection { return r.CulledDoodadObjects() }, prepare: r.PrepareModelFrame,
	})
}

// 调用者持有c.mu；沿现有有界job表判断，不另建工作历史或帧队列。
func (c *Controller) modelFrameIdleLocked() bool {
	if c.closed || c.lifecycle != HostActive || c.loading || c.renderBlocked || c.lastError != "" ||
		c.runtime == nil || c.fx == nil || c.playback == nil || c.prepared == nil || c.cameraPending || c.gesture != nil ||
		len(c.queue) != 0 || len(c.events) != 0 || c.renderReserved != 0 || c.strokeFeeding ||
		len(c.strokePending) != 0 || c.terrainQueuedOrder != c.terrainAcceptedOrder {
		return false
	}
	for _, job := range c.jobs {
		switch job.Status {
		case "queued", "running", "author_committed", "state_accepted":
			return false
		}
	}
	return true
}

func (c *Controller) modelFrameSourceLocked(w *modelFrameWork) bool {
	return c.runtime == w.runtime && c.renderer == w.owner.renderer && c.doc == w.doc && c.prepared == w.prepared &&
		c.fx == w.fx && c.playback == w.before && c.generation == w.generation && c.nextJob == w.nextJob &&
		c.playback.revision == w.simulation &&
		c.scene == w.scene && c.mirrorRevision == w.revision && c.terrainAcceptedOrder == w.order && c.camera.Revision == w.view.Revision &&
		c.width == int(w.view.Width) && c.height == int(w.view.Height) &&
		(c.prepared == nil || c.prepared.Scene.Environment.Revision == w.environment)
}

func modelFrameStatusCurrent(w *modelFrameWork, status render.Status) bool {
	return !status.Closed && !status.Suspended && !status.PresentationPending && status.LastError == nil &&
		status.DocID == w.docID && status.Scene == w.scene &&
		status.AppliedRevision == w.revision && status.View == w.view && status.EnvironmentRevision == w.environment &&
		status.DesiredSimulationRevision == w.simulation
}

// 调用方持c.mu；只通知当前候选退出，不取消作者请求，也不替owner决定ready后的接纳。
func (c *Controller) cancelModelFrameWorkLocked() {
	if w := c.modelWork; w != nil {
		w.cancel()
	}
}

func (c *Controller) startModelFrameWork(now time.Time, owner modelFrameOwner) error {
	c.mu.Lock()
	if c.modelWork != nil || c.modelPrepared != nil || c.renderer != owner.renderer || !c.modelFrameIdleLocked() {
		c.mu.Unlock()
		return nil
	}
	status := owner.status()
	// 首次真实完整呈现之后才重叠；加载、失效目标和失败重送仍走同步路径。
	receipt := status.LastPresented
	if receipt == nil || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() || !owner.scope() ||
		c.playback.dirty || c.playback.readySerial != c.playback.lastSerial || c.fx.reframe ||
		c.fx.lastBundle == nil || c.fx.lastBundle.pending {
		c.mu.Unlock()
		return nil
	}
	w := &modelFrameWork{frame: newEffectsFrameCandidate(), owner: owner, runtime: c.runtime, doc: c.doc, prepared: c.prepared,
		fx: c.fx, before: c.playback, clock: *c.playback, generation: c.generation, nextJob: c.nextJob,
		docID: c.playback.docID, simulation: c.playback.revision,
		scene: c.scene, revision: c.mirrorRevision, order: c.terrainAcceptedOrder, environment: status.EnvironmentRevision, view: status.View}
	if !c.modelFrameSourceLocked(w) || !modelFrameStatusCurrent(w, status) ||
		receipt.Identity.DocID != w.clock.docID || receipt.Identity.Scene != status.Scene || receipt.Identity.Revision != w.revision ||
		receipt.Identity.CameraRevision != w.view.Revision || receipt.Identity.EnvironmentRevision != w.environment ||
		receipt.Identity.SimulationRevision != w.clock.revision {
		c.mu.Unlock()
		return nil
	}
	var environment render.EnvironmentState
	if c.prepared != nil {
		environment = c.prepared.Scene.Environment
	}
	dnc, err := c.dnc.frameWork(environment)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	w.clock.water = w.clock.water.clone()
	culled := owner.culled()
	w.ctx, w.cancel = context.WithCancel(c.ctx)
	c.modelWork = w
	ctx := w.ctx
	c.mu.Unlock()
	go func() {
		defer w.frame.finish()
		defer w.cancel()
		if w.frame.err = w.runtime.beginHostRound(ctx, now); w.frame.err != nil {
			return
		}
		stamp := mdx.PRE2ClockStamp{DocID: w.clock.docID, Revision: w.revision, TerrainOrder: w.order,
			SimulationRevision: w.clock.revision, SampleSerial: w.clock.lastSerial, CameraRevision: w.view.Revision}
		if err := w.runtime.globalStep(ctx, now, w.clock.paused, stamp); err != nil {
			w.frame.err = fmt.Errorf("效果全局步进 globalStep 阶段：%w", err)
			return
		}
		w.weather, w.frame.err = w.runtime.weatherHostRound(ctx, w.fx, stamp, true)
		if w.frame.err != nil {
			return
		}
		w.advanced = true
		if w.frame.err = w.clock.advance(now, false); w.frame.err != nil {
			return
		}
		w.frame.prepare(ctx, w.runtime, w.fx, &w.clock, w.view, now, culled, dnc)
	}()
	return nil
}

// FinishModelFrameWork必须先于UI阻塞、目标重建和退出。allow=false用于已到达的窗口输入或关闭。
func (c *Controller) FinishModelFrameWork(allow bool) error {
	c.mu.RLock()
	w := c.modelWork
	obsolete := w != nil && (!allow || !c.modelFrameSourceLocked(w) || !c.modelFrameIdleLocked())
	c.mu.RUnlock()
	if w == nil {
		return nil
	}
	// 尚未ready时只读捕获身份，不碰后台正在积分的clock；已知过期先通知粗阶段退出。
	if obsolete {
		w.cancel()
	}
	<-w.frame.ready
	c.mu.RLock()
	current := c.modelFrameSourceLocked(w) && c.modelFrameIdleLocked()
	c.mu.RUnlock()
	valid := allow && current && (c.ctx == nil || c.ctx.Err() == nil) && w.owner.scope() && modelFrameStatusCurrent(w, w.owner.status())
	if !w.frame.offered || !valid {
		w.frame.resolve(false)
		c.mu.Lock()
		c.modelWork = nil
		if c.fx == w.fx && w.advanced {
			c.weather = w.weather
		}
		c.mu.Unlock()
		if valid && w.frame.err != nil {
			return c.publishEffectsFailed(w.frame.err)
		}
		return nil
	}
	// 从此已尝试GPU owner准备，取消和新请求只能使结果过期，不能撤回CPU驻留增量。
	input, prepareErr := c.prepareDNCFrame(w.frame.input, w.view)
	if prepareErr == nil {
		prepareErr = w.owner.prepare(input)
	}
	w.frame.resolve(true)
	// done之后lastBundle才重新归宿主独占；即使ctx刚取消也必须登记真实准备结果。
	ackErr := w.runtime.modelFrameResult(context.Background(), w.fx, input, prepareErr)
	c.mu.Lock()
	c.modelWork = nil
	current = c.modelFrameSourceLocked(w) && !c.closed
	if c.fx == w.fx && c.playback == w.before && c.renderer == w.owner.renderer && c.doc == w.doc {
		c.playback = &w.clock
		c.effects, c.weather = w.frame.status, w.frame.status.Weather
		w.before = &w.clock
	}
	c.mu.Unlock()
	if !current {
		return nil
	}
	if ackErr != nil {
		return ackErr
	}
	if err := c.finishModelFrame(&w.clock, input, prepareErr); err != nil {
		return err
	}
	if prepareErr == nil {
		c.mu.Lock()
		c.modelPrepared = w
		c.mu.Unlock()
	}
	return nil
}

// 只消费本轮入口已有的完成标记；之后到达的作者事件仍留给下一正常owner边界。
func (c *Controller) takePreparedModelFrame() *modelFrameWork {
	c.mu.Lock()
	w := c.modelPrepared
	c.modelPrepared = nil
	valid := w != nil && c.modelFrameSourceLocked(w) && c.modelFrameIdleLocked()
	c.mu.Unlock()
	if valid && w.owner.scope() && modelFrameStatusCurrent(w, w.owner.status()) {
		return w
	}
	return nil
}
