package app

import (
	"context"
	"errors"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type terrainScheduleWork struct {
	request    cliff.ScheduleRequest
	generation uint64
	docID      string
}

// 只有尚未进入worker的机会可以合并；没有Order或Tick。已开始者持有自有相机小值。
func (c *Controller) offerTerrainSchedule(request cliff.ScheduleRequest, doc string, generation uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.renderBlocked || c.generation != generation || c.doc == nil || c.prepared == nil || !c.prepared.RampReady() || c.prepared.Scene.DocID != doc {
		return
	}
	c.schedulePending = &terrainScheduleWork{request: request, generation: generation, docID: doc}
	if c.scheduleWake == nil {
		c.scheduleWake = make(chan struct{}, 1)
	}
	select {
	case c.scheduleWake <- struct{}{}:
	default:
	}
}

func (c *Controller) takeTerrainSchedule() *terrainScheduleWork {
	c.mu.Lock()
	defer c.mu.Unlock()
	w := c.schedulePending
	c.schedulePending = nil
	if w == nil || c.closed || c.renderBlocked || w.generation != c.generation || c.prepared == nil || c.prepared.Scene.DocID != w.docID {
		return nil
	}
	// 取走即唯一线性化点；随后的SetView/resize不取消它。
	return w
}

func scheduleWorkerInput(snapshot editdoc.TerrainRuntimeSnapshot, request cliff.ScheduleRequest) (cliff.ScheduleInput, error) {
	if snapshot.Surface == nil || !snapshot.Surface.Scheduled() || snapshot.Materials == nil {
		return cliff.ScheduleInput{}, editdoc.ErrUnsupported
	}
	before := snapshot.Surface.ScheduleInfo()
	if before.Order == math.MaxUint64 {
		return cliff.ScheduleInput{}, editdoc.ErrInvalidEdit
	}
	return cliff.ScheduleInput{DocID: snapshot.DocID, AuthorRevision: snapshot.Revision, BeforeOrder: before.Order, AfterOrder: before.Order + 1, CycleSerial: request.CycleSerial, Tick: before.Tick, BeforeSurfaceKey: snapshot.Surface.Info().Key, BeforeScheduleKey: before.Key, CurrentPaletteKey: snapshot.Surface.PaletteKey(), LayoutKey: snapshot.Surface.Layout().Info().Key, Camera: request.Camera, Policy: request.Policy}, nil
}

func (c *Controller) runTerrainSchedule(w *terrainScheduleWork) {
	ctx := c.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if err := c.maintainTerrain(ctx, w); err != nil {
		c.scheduleWorkFailure(w, err)
	}
}

// maintainTerrain执行一笔真实维护；预扣等待随ctx结束，错误由调用方决定是否阻断渲染。
func (c *Controller) maintainTerrain(ctx context.Context, w *terrainScheduleWork) error {
	if w == nil {
		return nil
	}
	c.mu.RLock()
	d := c.doc
	c.mu.RUnlock()
	if d == nil || c.scheduleIdle(d, w) {
		return nil
	}
	if err := c.reserveRenderSlot(ctx, w.docID, w.generation); err != nil {
		return fmt.Errorf("维护候选预扣阶段：%w", err)
	}
	state := d.State()
	snapshot, err := d.TerrainRuntime(w.docID, state.Revision)
	if err != nil {
		c.releaseRenderReservation()
		return err
	}
	input, err := scheduleWorkerInput(snapshot, w.request)
	if err != nil {
		c.releaseRenderReservation()
		return err
	}
	id := "maintenance-" + NewID()
	delta, err := d.PlanMaintenance(editdoc.Meta{CommandID: id, ExpectedRevision: state.Revision, TerrainOrder: input.AfterOrder}, input)
	if err != nil {
		c.releaseRenderReservation()
		return err
	}
	if !terrainNeedsRender(delta) {
		c.releaseRenderReservation()
		return nil
	}
	c.queueRenderDelta(id, w.generation, &delta, true)
	c.send(event{job: id, generation: w.generation, delta: &delta, maintenance: true})
	return nil
}

// 无作者变化、无待办维护且相机/政策未变时，维护是真正的空操作：不预扣、不推进Order/Tick、
// 不发delta，因而也不重发布FX。首可用Open/恢复尚未绑定首维护目标前照常维护。
// 读当前根失败时交原路径重读并报告。
func (c *Controller) scheduleIdle(d *editdoc.Document, w *terrainScheduleWork) bool {
	c.mu.RLock()
	_, armed := c.goals[c.bootstrapJob]
	booting := c.bootstrapJob != "" && !armed
	c.mu.RUnlock()
	if booting {
		return false
	}
	snapshot, err := d.TerrainRuntime(w.docID, d.State().Revision)
	return err == nil && snapshot.Surface.ScheduleIdle(w.request.Camera, w.request.Policy)
}

func (c *Controller) scheduleWorkFailure(w *terrainScheduleWork, err error) {
	if errors.Is(err, editdoc.ErrRevisionConflict) {
		c.mu.RLock()
		superseded := w == nil || w.generation != c.generation || c.prepared == nil || c.prepared.Scene.DocID != w.docID
		c.mu.RUnlock()
		if superseded {
			return
		}
	}
	c.scheduleFailure(err)
}

func (c *Controller) scheduleFailure(err error) {
	if errors.Is(err, editdoc.ErrClosed) {
		return
	}
	c.blockRender()
	c.mu.Lock()
	bootstrap := c.bootstrapJob
	if bootstrap != "" && c.jobs[bootstrap].generation == c.generation {
		c.bootstrapJob = ""
		c.loading = false
	}
	c.lastError = fmt.Sprintf("地形维护未完成，作者及完整前缀保持：%v", err)
	c.mu.Unlock()
	if bootstrap != "" {
		c.fail(bootstrap, err)
	}
	c.log("地形维护失败：%v", err)
}

func (c *Controller) freezeOwnerTerrainSchedule(r *render.Renderer) error {
	c.mu.RLock()
	p, gen := c.prepared, c.generation
	blocked := c.renderBlocked
	c.mu.RUnlock()
	if p == nil || !p.RampReady() || blocked {
		return nil
	}
	request, err := r.FreezeTerrainSchedule()
	if err != nil {
		return err
	}
	scope, err := cliff.ScheduleScopeKey(request.Camera, request.Policy)
	if err != nil {
		return err
	}
	if c.coalesceTerrainSchedule(request, scope, p.Scene.DocID, gen) {
		return nil
	}
	quote, err := r.TerrainIdentity()
	if err != nil {
		return err
	}
	if err = c.validateTerrainOwnerIdentity(r, quote); err != nil {
		return err
	}
	c.offerTerrainSchedule(request, p.Scene.DocID, gen)
	return nil
}

// 只替换尚未被worker取走的同一wanted；首个或已开始的机会仍须真实owner报价。
func (c *Controller) coalesceTerrainSchedule(request cliff.ScheduleRequest, scope cliff.Key, doc string, generation uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.renderBlocked || c.generation != generation || c.doc == nil || c.prepared == nil || !c.prepared.RampReady() || c.prepared.Scene.DocID != doc {
		return false
	}
	for id, g := range c.goals {
		if id == c.bootstrapJob && g.Camera != request.Camera.CameraRevision {
			delete(c.goals, id)
			continue
		}
		if g.ScheduleRequired && g.Camera == request.Camera.CameraRevision && c.jobs[id].DocID == doc {
			g.ScopeKey = render.AssetKey(scope)
			c.goals[id] = g
		}
	}
	w := c.schedulePending
	if w == nil || w.docID != doc || w.generation != generation || w.request.Camera != request.Camera || w.request.Policy != request.Policy {
		return false
	}
	w.request = request
	return true
}

// 首次可用Open在loading期间保有自己首维护的头扩表；普通作者目标不重绑。
func (c *Controller) armBootstrapGoal(e event, before render.Status) {
	if !e.maintenance || e.delta == nil {
		return
	}
	c.mu.RLock()
	r := c.renderer
	c.mu.RUnlock()
	if r == nil {
		return
	}
	c.armBootstrapGoalStatus(e, before, r.Status())
}

func (c *Controller) armBootstrapGoalStatus(e event, before, status render.Status) {
	if !e.maintenance || e.delta == nil || e.delta.Terrain == nil || e.delta.Terrain.Info().EventKind != editdoc.TerrainEventMaintenance {
		return
	}
	q := status.TerrainScope
	info := e.delta.Terrain.Info()
	if q.ScopePending || q.CoverageKey == (render.AssetKey{}) || q.Order == 0 || q.Order != info.AfterOrder || q.AuthorKey != render.AssetKey(info.AfterAuthorKey) || q.PaletteKey != render.AssetKey(info.AfterPaletteKey) || q.CoverageKey != render.AssetKey(info.AfterSchedule.CoverageKey) {
		return
	}
	c.mu.Lock()
	id := c.bootstrapJob
	j, ok := c.jobs[id]
	if !ok || !c.loading || j.generation != c.generation || e.generation != c.generation || !bootstrapAction(j.Action) || status.View.Revision != c.camera.Revision || status.View.Width != uint32(c.width) || status.View.Height != uint32(c.height) {
		c.mu.Unlock()
		return
	}
	if old, exists := c.goals[id]; exists && old.AuthorKey == q.AuthorKey && old.PaletteKey == q.PaletteKey && old.ScopeKey == q.DesiredScopeKey && old.Camera == c.camera.Revision {
		c.mu.Unlock()
		return
	}
	j.DocID = e.delta.DocID
	j.Revision = e.delta.Revision
	j.TerrainRuntime = terrainRuntimeSummary(e.delta.Terrain)
	j.ApplyAcceptedUTC = utcNow()
	c.jobs[id] = j
	c.mu.Unlock()
	c.markFrameGoal(id, before)
}

func (c *Controller) bootstrapReceiptCurrentLocked(receipt *render.Receipt, status render.Status) bool {
	if receipt == nil || c.doc == nil {
		return false
	}
	id, q := receipt.Identity, status.TerrainScope
	return !q.ScopePending && id.Revision == c.doc.State().Revision && id.ScopeKey == q.DesiredScopeKey && id.AuthorKey == q.AuthorKey && id.PaletteKey == q.PaletteKey && id.RequiredAuthorOrder == q.RequiredAuthorOrder && id.VisibleExecutedThroughOrder >= q.RequiredAuthorOrder
}
