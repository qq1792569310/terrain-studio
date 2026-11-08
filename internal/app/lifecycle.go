package app

import (
	"errors"
	"time"

	"terrainstudiokaijuv3/internal/render"
)

func utcNow() time.Time { return time.Now().UTC() }

type frameGoal struct {
	Scene, AfterToken, Camera, Environment, Simulation, AfterSample uint64
	Order                                                           uint64
	ScheduleRequired                                                bool
	RequiredAuthorOrder                                             uint64
	AuthorKey, PaletteKey, ScopeKey                                 render.AssetKey
	ExpectedDerived                                                 render.AssetKey
}

func (c *Controller) markFrameGoal(id string, s render.Status) {
	c.mu.Lock()
	if c.goals == nil {
		c.goals = map[string]frameGoal{}
	}
	c.goals[id] = frameGoal{Scene: s.Scene, AfterToken: s.LastToken, Camera: c.camera.Revision, Environment: s.EnvironmentRevision}
	g := c.goals[id]
	g.Order = c.terrainAcceptedOrder
	if c.prepared != nil && c.prepared.Cliffs != nil && c.prepared.Cliffs.State != nil {
		g.ExpectedDerived = render.AssetKey(c.prepared.Cliffs.State.Info().DerivedKey)
		if c.prepared.RampReady() {
			surface := c.prepared.Cliffs.State
			g.ScheduleRequired = true
			g.AuthorKey = render.AssetKey(surface.AuthorKey())
			g.PaletteKey = render.AssetKey(surface.PaletteKey())
			g.RequiredAuthorOrder = surface.ScheduleInfo().RequiredAuthorOrder
			if s.View.Revision == g.Camera {
				g.ScopeKey = s.TerrainScope.DesiredScopeKey
			}
		}
	}
	c.goals[id] = g
	if c.playback != nil {
		g := c.goals[id]
		g.Simulation = c.playback.revision
		g.AfterSample = c.playback.lastSerial
		c.goals[id] = g
	}
	c.mu.Unlock()
}
func goalMatches(g frameGoal, j Job, r *render.Receipt, width, height int) bool {
	if g.ScheduleRequired {
		if r == nil {
			return false
		}
		id := r.Identity
		if g.ScopeKey == (render.AssetKey{}) || id.ScopeKey != g.ScopeKey || id.AuthorKey != g.AuthorKey || id.PaletteKey != g.PaletteKey || id.CoverageKey == (render.AssetKey{}) || id.ScheduleKey == (render.AssetKey{}) || id.DerivedKey == (render.AssetKey{}) || id.DerivedKey != r.TerrainDerivedHash || id.RequiredAuthorOrder != g.RequiredAuthorOrder || id.VisibleExecutedThroughOrder < g.RequiredAuthorOrder || id.Order < g.RequiredAuthorOrder || id.Order == 0 {
			return false
		}
	} else if r != nil && g.ExpectedDerived != (render.AssetKey{}) && r.TerrainDerivedHash != g.ExpectedDerived {
		return false
	}
	return r != nil && g.Simulation > 0 && r.Identity.SimulationRevision == g.Simulation && r.Identity.SampleSerial > g.AfterSample && r.Submission > 0 && r.DeviceEpoch > 0 && r.Identity.View > 0 && r.Identity.ViewEpoch > 0 && r.FlightCount > 0 && r.FlightSlot < r.FlightCount && r.Identity.DocID == j.DocID && r.Identity.Revision == j.Revision && r.Identity.Scene == g.Scene && r.Identity.Token > g.AfterToken && r.Identity.CameraRevision == g.Camera && r.Identity.EnvironmentRevision == g.Environment && int(r.Width) == width && int(r.Height) == height && !r.CompletedUTC.IsZero() && !r.PresentedUTC.IsZero()
}
func goalOrderSuperseded(g frameGoal, accepted uint64) bool {
	return !g.ScheduleRequired && g.Order != 0 && g.Order < accepted
}
func goalSuperseded(g frameGoal, j Job, r *render.Receipt) bool {
	if r == nil || r.Submission == 0 || r.DeviceEpoch == 0 || r.CompletedUTC.IsZero() || r.PresentedUTC.IsZero() {
		return false
	}
	id := r.Identity
	// 同作者正文的有效空事务也有独立 Required；后继事务的覆盖不能借给旧目标。
	scheduleSuperseded := g.ScheduleRequired && id.Revision == j.Revision && id.RequiredAuthorOrder > g.RequiredAuthorOrder
	return id.DocID == j.DocID && id.Scene == g.Scene && id.Token > g.AfterToken &&
		(id.Revision > j.Revision || scheduleSuperseded || (id.Revision == j.Revision && (id.CameraRevision > g.Camera || id.EnvironmentRevision > g.Environment || id.SimulationRevision > g.Simulation)))
}

// HostState由窗口owner报告。最小化和交互resize保持作者与等待job，不能假发present。
func (c *Controller) HostState(state HostLifecycle, width, height int) error {
	if state != HostActive && state != HostSuspended && state != HostResizing {
		return errors.New("未知宿主生命周期")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if width <= 0 || height <= 0 {
		state = HostSuspended
	}
	sizeChanged := width > 0 && height > 0 && (width != c.width || height != c.height)
	if sizeChanged && c.camera.Revision == ^uint64(0) {
		return errors.New("相机版本已用尽，视口尺寸未更新")
	}
	if c.lifecycle != state || sizeChanged {
		c.cameraPending = true
		c.cancelModelFrameWorkLocked()
	}
	c.lifecycle = state
	if sizeChanged {
		// 尺寸改变会改变投影；身份与尺寸必须同锁发布，不能复用旧相机版本。
		c.camera.Revision++
		c.width, c.height = width, height
	}
	return nil
}

// 只消费可交给renderer的最新意图；等待当前View真实呈现时保留累计相机及pending。
func (c *Controller) takeCameraForView(status render.Status) (Camera, int, int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	camera, w, h := c.camera, c.width, c.height
	if c.lifecycle != HostActive || !c.cameraPending {
		return camera, w, h, false
	}
	// 首个View、生命周期同View重送及尺寸变化沿原入口，不等待旧尺寸呈现。
	if status.View.Revision != 0 && camera.Revision > status.View.Revision && status.View.Width == uint32(w) && status.View.Height == uint32(h) {
		receipt := status.LastPresented
		if receipt == nil || receipt.Identity.DocID != status.DocID || receipt.Identity.Scene != status.Scene ||
			receipt.Identity.CameraRevision != status.View.Revision || receipt.Width != status.View.Width || receipt.Height != status.View.Height {
			return camera, w, h, false
		}
	}
	c.cameraPending = false
	return camera, w, h, true
}

func (c *Controller) tickViewAndJobs() error {
	c.mu.RLock()
	state, r := c.lifecycle, c.renderer
	w, h := c.width, c.height
	pending := c.cameraPending
	c.mu.RUnlock()
	if r == nil {
		return nil
	}
	if err := r.SetSuspended(state != HostActive); err != nil {
		return err
	}
	if state != HostActive {
		return c.pumpGesture()
	}
	if pending {
		camera, width, height, accepted := c.takeCameraForView(r.FrameStatus())
		w, h = width, height
		if accepted {
			view, err := camera.View(w, h)
			if err != nil {
				return err
			}
			if err = r.SetView(view); err != nil {
				c.mu.Lock()
				c.cameraPending = true
				c.mu.Unlock()
				return err
			}
		}
	}
	if err := c.freezeOwnerTerrainSchedule(r); err != nil {
		return err
	}
	pollFrame := time.Since(c.lastFramePoll) >= 20*time.Millisecond
	if !pollFrame {
		// 仅实际待帧目标逐owner轮消费回执；失败等旧goal仍保原空闲节拍。
		c.mu.RLock()
		for id := range c.goals {
			if job, ok := c.jobs[id]; ok && (job.Status == "author_committed" || job.Status == "state_accepted") {
				pollFrame = true
				break
			}
		}
		c.mu.RUnlock()
	}
	if pollFrame {
		c.lastFramePoll = time.Now()
		status := r.FrameStatus()
		receipt := status.LastPresented
		if receipt != nil {
			c.mu.Lock()
			c.finishPresentedJobsLocked(receipt, status, w, h)
			c.mu.Unlock()
		}
	}
	return c.pumpGesture()
}

// 调用者持有c.mu；只消费宿主已完成并呈现的真实回执，不改变旧作业终态规则。
func (c *Controller) finishPresentedJobsLocked(receipt *render.Receipt, status render.Status, w, h int) {
	for id, j := range c.jobs {
		if j.Status != "author_committed" && j.Status != "state_accepted" {
			continue
		}
		goal, ok := c.goals[id]
		if !ok {
			continue
		}
		if goalOrderSuperseded(goal, c.terrainAcceptedOrder) && receipt.Identity.DocID == j.DocID && receipt.Identity.Scene == goal.Scene && receipt.Identity.Token > goal.AfterToken && !receipt.CompletedUTC.IsZero() && !receipt.PresentedUTC.IsZero() {
			j.Status = "superseded"
			j.Error = "后继实际队列前缀已接纳，本状态未独立观察"
			c.jobs[id] = j
			delete(c.goals, id)
		} else if goalMatches(goal, j, receipt, w, h) && (id != c.bootstrapJob || c.bootstrapReceiptCurrentLocked(receipt, status)) {
			j.Status = "completed"
			copy := *receipt
			j.Receipt = &copy
			j.CompletedUTC = receipt.CompletedUTC
			j.PresentedUTC = receipt.PresentedUTC
			c.jobs[id] = j
			c.operationSucceededLocked(j)
			if id == c.bootstrapJob && j.generation == c.generation {
				c.loading = false
				c.bootstrapJob = ""
			}
			delete(c.goals, id)
		} else if goalSuperseded(goal, j, receipt) {
			j.Status = "superseded"
			j.Error = "后续作者或可见状态已呈现，本状态未独立观察"
			c.jobs[id] = j
			if id == c.bootstrapJob && j.generation == c.generation {
				c.loading = false
				c.bootstrapJob = ""
			}
			delete(c.goals, id)
		}
	}
}
