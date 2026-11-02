package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type playbackMemo struct {
	fingerprint [32]byte
	receipt     PlaybackReceipt
}
type playbackPatch struct {
	global  *uint32
	paused  bool
	speed   float64
	offset  uint32
	anchors map[render.ObjectID]playbackAnchor
	changed bool
}

func clonePlaybackCommand(cmd *Command) error {
	if cmd.Action != "playback" {
		if cmd.Playback != nil {
			return errors.New("非播放操作携带播放正文")
		}
		return nil
	}
	if cmd.Playback == nil || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil {
		return errors.New("播放操作需要唯一typed正文")
	}
	p := *cmd.Playback
	if len(p.Objects) > 256 {
		return errors.New("播放控制一次最多256对象")
	}
	if p.Paused != nil {
		v := *p.Paused
		p.Paused = &v
	}
	if p.Speed != nil {
		v := *p.Speed
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > 8 {
			return errors.New("播放速度必须为有限(0,8]")
		}
		p.Speed = &v
	}
	if p.GlobalElapsedMS != nil {
		v := *p.GlobalElapsedMS
		p.GlobalElapsedMS = &v
	}
	p.Objects = append([]ObjectPlaybackControl(nil), p.Objects...)
	for n := range p.Objects {
		o := &p.Objects[n]
		if o.Sequence != nil {
			v := *o.Sequence
			o.Sequence = &v
		}
		if o.FrameMS != nil {
			v := *o.FrameMS
			o.FrameMS = &v
		}
		if o.Sequence == nil && o.FrameMS == nil {
			return errors.New("对象播放控制没有动作或时间")
		}
	}
	cmd.Playback = &p
	return nil
}

func playbackFingerprint(cmd Command) ([32]byte, error) {
	data, err := json.Marshal(struct {
		Doc      string
		Revision uint64
		Control  *PlaybackControl
	}{cmd.DocID, cmd.ExpectedRevision, cmd.Playback})
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(data), nil
}

func planPlayback(c *playbackClock, p PlaybackControl) (playbackPatch, error) {
	if c == nil {
		return playbackPatch{}, errors.New("模型时钟尚未安装")
	}
	if p.ExpectedSimulationRevision != c.revision {
		return playbackPatch{}, fmt.Errorf("%w：播放控制版本", editdoc.ErrRevisionConflict)
	}
	patch := playbackPatch{paused: c.paused, speed: c.speed, offset: c.globalOffset, anchors: map[render.ObjectID]playbackAnchor{}}
	if p.Paused != nil {
		patch.paused = *p.Paused
		patch.changed = patch.changed || patch.paused != c.paused
	}
	if p.Speed != nil {
		if math.IsNaN(*p.Speed) || math.IsInf(*p.Speed, 0) || *p.Speed <= 0 || *p.Speed > 8 {
			return patch, errors.New("播放速度必须为有限(0,8]")
		}
		patch.speed = *p.Speed
		patch.changed = patch.changed || patch.speed != c.speed
	}
	if p.GlobalElapsedMS != nil {
		value := *p.GlobalElapsedMS
		patch.global = &value
		patch.offset = *p.GlobalElapsedMS - uint32(c.timelineMS())
		patch.changed = patch.changed || patch.offset != c.globalOffset || len(c.ribbonPublished) != 0
	}
	if len(p.Objects) > 256 {
		return patch, errors.New("播放对象预算超过256")
	}
	seen := map[render.ObjectID]bool{}
	for _, o := range p.Objects {
		id := render.ObjectID{Slot: o.Handle.Slot, Generation: o.Handle.Generation}
		if seen[id] {
			return patch, errors.New("播放对象重复")
		}
		seen[id] = true
		a, ok := c.objects[id]
		if !ok || a.asset.key != o.Asset {
			return patch, errors.New("播放对象/generation/definition已过期")
		}
		if o.Sequence == nil && o.FrameMS == nil {
			return patch, errors.New("对象播放控制为空")
		}
		if a.hold {
			return patch, errors.New("预置死亡外观对象锁在Death序列末帧，不接受逐对象动作或seek")
		}
		d := c.assets[a.asset]
		current, err := resolveAnchor(a, d, c.timelineMS(), c.globalMS())
		if err != nil {
			return patch, err
		}
		if published, ok := c.ribbonPublished[id]; ok && published.SimulationRevision == c.revision {
			current.Sequence, current.FrameMS = published.Sequence, published.FrameMS
		}
		sequence := a.sequence
		if o.Sequence != nil {
			sequence = *o.Sequence
		}
		s, err := sequenceByID(d, sequence)
		if err != nil {
			return patch, err
		}
		frame := current.FrameMS
		if sequence != a.sequence {
			frame = s.Start
		}
		if o.FrameMS != nil {
			frame = *o.FrameMS
		}
		if frame < s.Start || frame > s.End {
			return patch, fmt.Errorf("动作%d seek %d不在%d..%d", sequence, frame, s.Start, s.End)
		}
		if sequence != a.sequence || frame != current.FrameMS {
			patch.anchors[id] = playbackAnchor{asset: a.asset, sequence: sequence, frame: frame, timeline: c.timelineMS()}
			patch.changed = true
		}
	}
	if patch.changed && c.revision == math.MaxUint64 {
		return patch, errors.New("播放控制版本已用尽")
	}
	return patch, nil
}

// 只有暂停切换重置水wall基点；模型倍率、动作和seek不触碰水phase或其创建锚点。
func applyPlaybackClockPatch(clock *playbackClock, patch playbackPatch, revision uint64) {
	if !patch.changed {
		return
	}
	if patch.paused != clock.paused {
		clock.water.rebase(clock.lastNow, patch.paused || clock.suspended)
	}
	clock.paused, clock.speed, clock.globalOffset, clock.revision = patch.paused, patch.speed, patch.offset, revision
	clock.dirty = true
	if patch.global != nil {
		clock.ribbonGlobalRevision = revision
		clock.ribbonGlobalValue = *patch.global
	}
	if len(patch.anchors) > 0 {
		objects := make(map[render.ObjectID]playbackAnchor, len(clock.objects))
		for id, anchor := range clock.objects {
			objects[id] = anchor
		}
		clock.objects = objects
	}
	for id, anchor := range patch.anchors {
		clock.objects[id] = anchor
	}
}

// worker等待owner接纳，不在HTTP/worker上做采样或GPU工作。
func (c *Controller) queuePlayback(item work) {
	reply := make(chan error, 1)
	c.send(event{job: item.job, generation: item.generation, playback: &item, reply: reply})
	select {
	case <-reply:
	case <-item.ctx.Done():
		c.fail(item.job, item.ctx.Err())
	}
}

func (c *Controller) acceptPlayback(e event) error {
	cmd := e.playback.command
	c.mu.Lock()
	doc, clock, r := c.doc, c.playback, c.renderer
	if c.closed || doc == nil || clock == nil || r == nil {
		c.mu.Unlock()
		return errors.New("播放所需文档/renderer尚未安装")
	}
	if cmd.gui {
		cmd.ExpectedRevision = doc.State().Revision
		p := *cmd.Playback
		p.ExpectedSimulationRevision = clock.revision
		cmd.Playback = &p
	}
	fingerprint, err := playbackFingerprint(cmd)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	if memo, ok := c.playbackMemos[cmd.ID]; ok {
		c.mu.Unlock()
		if memo.fingerprint != fingerprint {
			return editdoc.ErrCommandConflict
		}
		v := memo.receipt
		v.Replayed = true
		c.updateJob(e.job, func(j *Job) {
			j.DocID = cmd.DocID
			j.Revision = cmd.ExpectedRevision
			j.Playback = &v
			j.Replayed = true
			j.Noop = v.Noop
			j.Status = "completed"
			j.CompletedUTC = utcNow()
		})
		return nil
	}
	state := doc.State()
	if cmd.DocID != clock.docID || state.DocID != cmd.DocID || state.Revision != cmd.ExpectedRevision {
		c.mu.Unlock()
		return editdoc.ErrRevisionConflict
	}
	if c.renderBlocked {
		c.mu.Unlock()
		return errors.New("画面恢复前不能改变模型播放状态")
	}
	patch, err := planPlayback(clock, *cmd.Playback)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	next := clock.revision
	if patch.changed {
		next++
	}
	c.mu.Unlock()
	if patch.changed {
		if err = r.SetModelState(render.ModelState{DocID: cmd.DocID, SimulationRevision: next}); err != nil {
			return err
		}
	}
	c.mu.Lock()
	// 单worker等待本ack，owner期间不消费下一控制；GPU调用不持C锁。
	if c.playback != clock || c.doc != doc {
		c.mu.Unlock()
		return editdoc.ErrRevisionConflict
	}
	applyPlaybackClockPatch(clock, patch, next)
	receipt := PlaybackReceipt{SimulationRevision: clock.revision, TimelineMS: clock.timelineMS(), GlobalElapsedMS: clock.globalMS(), Noop: !patch.changed}
	if c.playbackMemos == nil {
		c.playbackMemos = map[string]playbackMemo{}
	}
	for len(c.playbackMemoOrder) >= 1024 {
		delete(c.playbackMemos, c.playbackMemoOrder[0])
		c.playbackMemoOrder = c.playbackMemoOrder[1:]
	}
	c.playbackMemos[cmd.ID] = playbackMemo{fingerprint, receipt}
	c.playbackMemoOrder = append(c.playbackMemoOrder, cmd.ID)
	c.mu.Unlock()
	c.updateJob(e.job, func(j *Job) {
		j.DocID = cmd.DocID
		j.Revision = state.Revision
		j.Playback = &receipt
		j.Noop = receipt.Noop
		j.StateAcceptedUTC = utcNow()
		j.Status = "state_accepted"
		if receipt.Noop {
			j.Status = "completed"
			j.CompletedUTC = utcNow()
		}
	})
	if patch.changed {
		c.markFrameGoal(e.job, r.Status())
	}
	return nil
}

// 调用者持有c.mu；只有当前代已安装的bootstrap才有继续首维护的资格。
func (c *Controller) loadingBeforeInstallLocked() bool {
	return c.loading && (c.bootstrapJob == "" || c.jobs[c.bootstrapJob].generation != c.generation)
}

func (c *Controller) advanceModels(now time.Time) error {
	c.mu.RLock()
	r := c.renderer
	c.mu.RUnlock()
	fatal, pending, scopeReady := false, false, true
	if r != nil {
		s := r.FrameStatus()
		fatal = s.LastError != nil && s.LastError.RecoverRequired
		pending = s.PresentationPending
		scopeReady = r.TerrainScopeReady()
	}
	c.mu.Lock()
	loadingWaiting := c.loadingBeforeInstallLocked() || (c.loading && !scopeReady)
	frozen := c.lifecycle != HostActive || c.renderBlocked || r == nil || fatal || pending || loadingWaiting
	if loadingWaiting && c.playback != nil {
		// 资源安装前或初始地形等待只换wall基点；模型和水均不补加载时长。
		c.playback.installed(now)
	}
	var err error
	if c.runtime != nil && c.fx != nil && c.playback != nil {
		stamp := mdx.PRE2ClockStamp{DocID: c.fx.docID, Revision: c.fx.revision, TerrainOrder: c.fx.terrainOrder, SimulationRevision: c.playback.revision, SampleSerial: c.playback.lastSerial, CameraRevision: c.camera.Revision}
		paused := frozen || c.playback.paused
		fx := c.fx
		c.mu.Unlock()
		if loadingWaiting {
			err = c.runtime.rebaseBootstrapClock(c.ctx, fx, now)
		}
		if err == nil {
			err = c.runtime.globalStep(c.ctx, now, paused, stamp)
		}
		if err != nil {
			err = fmt.Errorf("效果全局步进 globalStep 阶段：%w", err)
		}
		if err == nil {
			var summary WeatherSnapshot
			summary, err = c.runtime.weatherHostRound(c.ctx, fx, stamp, !frozen)
			if err == nil {
				c.mu.Lock()
				c.weather = summary
				c.mu.Unlock()
			}
		}
	} else {
		err = c.playback.advance(now, frozen)
		c.mu.Unlock()
	}
	if err != nil {
		c.blockRender()
	}
	return err
}
func (c *Controller) prepareModelFrame() error {
	c.mu.Lock()
	r, clock := c.renderer, c.playback
	if r == nil || clock == nil || c.lifecycle != HostActive || c.renderBlocked {
		c.mu.Unlock()
		return nil
	}
	if c.loadingBeforeInstallLocked() {
		// 新资源尚未安装时保旧已接纳帧，不为旧图复制候选或准备DNC／模型。
		c.mu.Unlock()
		return nil
	}
	if c.runtime != nil && c.fx != nil {
		// 普通tick只复制小型标量与水phase；对象锚点采用局部事件COW，不复制整个对象表。
		candidate := *clock
		candidate.water = clock.water.clone()
		now := c.ownerNow
		fx := c.fx
		bootstrapLoading := c.loading && c.bootstrapJob != ""
		var dncEnvironment render.EnvironmentState
		if c.prepared != nil {
			dncEnvironment = c.prepared.Scene.Environment
		}
		dncWork, dncWorkErr := c.dnc.frameWork(dncEnvironment)
		c.mu.Unlock()
		if dncWorkErr != nil {
			return dncWorkErr
		}
		status := r.FrameStatus()
		scopeReady := r.TerrainScopeReady()
		frozen := status.PresentationPending || status.LastError != nil && status.LastError.RecoverRequired || bootstrapLoading && !scopeReady
		if err := candidate.advance(now, frozen); err != nil {
			return err
		}
		// 本attempt只用renderer已接纳的View；并发期望相机留待下一tick的SetView。
		input, effects, deferred, err := c.runtime.publishEffectsForScope(c.ctx, fx, &candidate, status.View, now, scopeReady, dncWork)
		if err != nil {
			return c.publishEffectsFailed(err)
		}
		if deferred {
			return nil
		}
		c.mu.Lock()
		c.playback = &candidate
		c.effects = effects
		c.weather = effects.Weather
		c.mu.Unlock()
		input, dncCredit, dncErr := c.prepareDNCFrame(input, status.View)
		if dncErr != nil {
			_ = c.runtime.modelFrameResult(c.ctx, fx, input, dncErr)
			c.blockRender()
			return dncErr
		}
		defer dncCredit.release()
		prepareErr := r.PrepareModelFrame(input)
		if err = c.runtime.modelFrameResult(c.ctx, fx, input, prepareErr); err != nil {
			return err
		}
		return c.finishModelFrame(&candidate, input, prepareErr)
	}
	if clock.lastSerial == math.MaxUint64 {
		c.mu.Unlock()
		return errors.New("模型采样序号已用尽")
	}
	clock.lastSerial++
	input := render.ModelFrameInput{DocID: clock.docID, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial, TimelineMS: clock.timelineMS(), GlobalElapsedMS: clock.globalMS(), Times: frozenModelTimes{clock, clock.timelineMS(), clock.globalMS()}, Water: clock.water.input()}
	c.mu.Unlock()
	var dncCredit *terrainWorkspaceCredit
	var dncErr error
	input, dncCredit, dncErr = c.prepareDNCFrame(input, r.FrameStatus().View)
	if dncErr != nil {
		c.blockRender()
		return dncErr
	}
	defer dncCredit.release()
	return c.finishModelFrame(clock, input, r.PrepareModelFrame(input))
}

// R86f：效果发布失败后renderBlocked不再重试，预算超限这类确定性错误同finishModelFrame
// 让等帧作业失败，不再停在author_committed直到驱动超时；Doc/相机等身份错误仍保pending。
func (c *Controller) publishEffectsFailed(err error) error {
	c.blockRender()
	if errors.Is(err, mdx.ErrPRE2Budget) || errors.Is(err, mdx.ErrRibbonBudget) {
		c.failFrameGoals(fmt.Errorf("效果发布失败，状态已保留：%w", err))
	}
	return fmt.Errorf("效果发布 publishEffects 阶段：%w", err)
}

// 只让仍等新帧的作业失败；作者状态不回滚，也不伪造完成回执。
// R86i：带地形调度的open/recover作业要到首次维护后才进goals，此前的失败同样让它失败，
// 并同scheduleFailure结束loading、清bootstrapJob。
func (c *Controller) failFrameGoals(err error) {
	c.mu.Lock()
	ids := []string{}
	for id := range c.goals {
		j := c.jobs[id]
		if j.Status == "author_committed" || j.Status == "state_accepted" {
			ids = append(ids, id)
		}
	}
	if id := c.bootstrapJob; id != "" {
		if j := c.jobs[id]; j.Status == "author_committed" || j.Status == "state_accepted" {
			if _, armed := c.goals[id]; !armed {
				ids = append(ids, id)
			}
			if j.generation == c.generation {
				c.bootstrapJob, c.loading = "", false
			}
		}
	}
	c.mu.Unlock()
	for _, id := range ids {
		c.fail(id, err)
	}
}

func (c *Controller) finishModelFrame(clock *playbackClock, input render.ModelFrameInput, err error) error {
	if err != nil {
		if errors.Is(err, render.ErrTerrainScopePending) {
			return nil
		}
		c.blockRender()
		c.failFrameGoals(fmt.Errorf("模型/普通水完整准备失败，状态已保留：%w", err))
		return err
	}
	c.mu.Lock()
	if c.playback == clock {
		clock.readySerial = input.SampleSerial
		clock.readyRevision = input.SimulationRevision
		clock.water.markPrepared(input.SampleSerial)
		clock.dirty = false
		c.recordModelPreparedLocked(input)
	}
	c.mu.Unlock()
	return nil
}

func (c *Controller) MenuPlayback(control PlaybackControl) (Job, error) {
	if err := c.EndPointer(false); err != nil {
		return Job{}, err
	}
	s := c.State()
	control.ExpectedSimulationRevision = s.Playback.SimulationRevision
	return c.Submit(Command{ID: NewID(), DocID: s.Document.DocID, ExpectedRevision: s.Document.Revision, Action: "playback", Playback: &control, gui: true})
}

// 只在B完整Prepare成功后记准备端点；不把它当completion或present。
func (c *Controller) recordModelPreparedLocked(input render.ModelFrameInput) {
	now := utcNow()
	for id, g := range c.goals {
		j, ok := c.jobs[id]
		if ok && j.Status == "state_accepted" && j.DocID == input.DocID && j.Revision == c.mirrorRevision && g.Simulation == input.SimulationRevision && input.SampleSerial > g.AfterSample && j.ApplyAcceptedUTC.IsZero() {
			j.ApplyAcceptedUTC = now
			c.jobs[id] = j
		}
	}
}

// 宿主只取无包、失败或安装前等待标量，复用既有空闲等待，避免FW无包早退忙转。
func (c *Controller) OwnerFramePending() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.closed || c.renderer == nil || c.renderBlocked || c.loadingBeforeInstallLocked()
}

// 仅供GPU owner在本轮Tick之后查询；真实scope与事件队列、广播通道在同一边界核对。
func (c *Controller) BootstrapIdleWake() (<-chan struct{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loading || c.renderer == nil || !c.bootstrapIdlePendingLocked(c.renderer.TerrainScopeReady()) {
		return nil, false
	}
	if c.renderWake == nil {
		c.renderWake = make(chan struct{})
	}
	return c.renderWake, true
}

func (c *Controller) bootstrapIdlePendingLocked(scopeReady bool) bool {
	if c.closed || c.renderBlocked || !c.loading || scopeReady || len(c.events) != 0 || c.bootstrapJob == "" {
		return false
	}
	job, ok := c.jobs[c.bootstrapJob]
	return ok && job.generation == c.generation && (job.Action == "open" || job.Action == "recover")
}
