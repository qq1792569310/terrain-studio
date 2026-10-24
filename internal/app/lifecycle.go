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
	if r != nil && g.ExpectedDerived != (render.AssetKey{}) && r.TerrainDerivedHash != g.ExpectedDerived {
		return false
	}
	return r != nil && g.Simulation > 0 && r.Identity.SimulationRevision == g.Simulation && r.Identity.SampleSerial > g.AfterSample && r.Submission > 0 && r.DeviceEpoch > 0 && r.Identity.View > 0 && r.Identity.ViewEpoch > 0 && r.FlightCount > 0 && r.FlightSlot < r.FlightCount && r.Identity.DocID == j.DocID && r.Identity.Revision == j.Revision && r.Identity.Scene == g.Scene && r.Identity.Token > g.AfterToken && r.Identity.CameraRevision == g.Camera && r.Identity.EnvironmentRevision == g.Environment && int(r.Width) == width && int(r.Height) == height && !r.CompletedUTC.IsZero() && !r.PresentedUTC.IsZero()
}
func goalOrderSuperseded(g frameGoal, accepted uint64) bool {
	return g.Order != 0 && g.Order < accepted
}
func goalSuperseded(g frameGoal, j Job, r *render.Receipt) bool {
	if r == nil || r.Submission == 0 || r.DeviceEpoch == 0 || r.CompletedUTC.IsZero() || r.PresentedUTC.IsZero() {
		return false
	}
	id := r.Identity
	return id.DocID == j.DocID && id.Scene == g.Scene && id.Token > g.AfterToken &&
		(id.Revision > j.Revision || (id.Revision == j.Revision && (id.CameraRevision > g.Camera || id.EnvironmentRevision > g.Environment || id.SimulationRevision > g.Simulation)))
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
	}
	c.lifecycle = state
	if sizeChanged {
		// 尺寸改变会改变投影；身份与尺寸必须同锁发布，不能复用旧相机版本。
		c.camera.Revision++
		c.width, c.height = width, height
	}
	return nil
}
func (c *Controller) tickViewAndJobs() error {
	c.mu.Lock()
	state, r := c.lifecycle, c.renderer
	camera := c.camera
	w, h := c.width, c.height
	pending := c.cameraPending
	if state == HostActive {
		c.cameraPending = false
	}
	c.mu.Unlock()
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
	if time.Since(c.lastFramePoll) >= 20*time.Millisecond {
		c.lastFramePoll = time.Now()
		status := r.Status()
		receipt := status.LastPresented
		if receipt != nil {
			c.mu.Lock()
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
				} else if goalMatches(goal, j, receipt, w, h) {
					j.Status = "completed"
					copy := *receipt
					j.Receipt = &copy
					j.CompletedUTC = receipt.CompletedUTC
					j.PresentedUTC = receipt.PresentedUTC
					c.jobs[id] = j
					c.operationSucceededLocked(j)
					delete(c.goals, id)
				} else if goalSuperseded(goal, j, receipt) {
					j.Status = "superseded"
					j.Error = "后续作者或可见状态已呈现，本状态未独立观察"
					c.jobs[id] = j
					delete(c.goals, id)
				}
			}
			c.mu.Unlock()
		}
	}
	return c.pumpGesture()
}
