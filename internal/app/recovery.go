package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 槽位在作者提交前预留，完整delta最多四笔；后台worker等Apply，不等独立present。
// 首次失败后保留全部已提交尾部，新写入背压；End/Save/Recover仍可结束手势或保全作者。
const maxRenderTail = 4

type renderTailEntry struct {
	job                     string
	generation              uint64
	delta                   *editdoc.ChangeSet
	binding                 *render.TerrainPlanBinding
	bindingError            error
	beforeOrder, afterOrder uint64
}

func renderWritingAction(action string) bool {
	return action == "edit" || action == "undo" || action == "redo" || action == "brush.stamp"
}

func (c *Controller) wakeRenderLocked() {
	if c.renderWake != nil {
		close(c.renderWake)
	}
	c.renderWake = make(chan struct{})
}

func (c *Controller) renderWriteAllowedLocked(docID string, generation uint64) error {
	if c.closed {
		return editdoc.ErrClosed
	}
	if generation != c.generation {
		return editdoc.ErrRevisionConflict
	}
	if c.prepared == nil || c.prepared.Scene.DocID != docID {
		return editdoc.ErrRevisionConflict
	}
	if c.renderBlocked {
		return errors.New("作者修改已保留，需先恢复画面后才能继续编辑")
	}
	return nil
}

func (c *Controller) renderWriteAllowed(docID string, generation uint64) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.renderWriteAllowedLocked(docID, generation)
}

func (c *Controller) reserveRenderSlot(ctx context.Context, docID string, generation uint64) error {
	for {
		c.mu.Lock()
		if err := c.renderWriteAllowedLocked(docID, generation); err != nil {
			c.mu.Unlock()
			return err
		}
		if len(c.renderTail)+c.renderReserved < maxRenderTail {
			if err := terrainInstanceAllowance(c.prepared, c.renderTail, c.renderReserved+1, 0); err != nil {
				c.mu.Unlock()
				return err
			}
			c.renderReserved++
			c.mu.Unlock()
			return nil
		}
		if c.renderWake == nil {
			c.renderWake = make(chan struct{})
		}
		wake := c.renderWake
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-wake:
		}
	}
}

func (c *Controller) releaseRenderReservation() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.renderReserved > 0 {
		c.renderReserved--
	}
	c.wakeRenderLocked()
}

func (c *Controller) queueRenderDelta(job string, generation uint64, delta *editdoc.ChangeSet, reserved bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if reserved && c.renderReserved > 0 {
		c.renderReserved--
	}
	// A的Begin/End必须Noop；若内部合同违约仍保完整已提交正文，不截丢或伪回滚。
	if !reserved {
		c.renderBlocked = true
	}
	entry := renderTailEntry{job: job, generation: generation, delta: delta}
	if delta.Terrain != nil {
		info := delta.Terrain.Info()
		entry.beforeOrder, entry.afterOrder = info.BeforeOrder, info.AfterOrder
		if info.MaterialUniverseKey == ([32]byte{}) {
			entry.beforeOrder, entry.afterOrder = c.terrainQueuedOrder, c.jobs[job].order
		}
		if entry.beforeOrder != c.terrainQueuedOrder {
			entry.bindingError = editdoc.ErrRevisionConflict
		}
		if entry.bindingError == nil {
			entry.binding, entry.bindingError = render.BindTerrainPlan(delta.Terrain, entry.beforeOrder, entry.afterOrder)
		}
		if entry.bindingError == nil {
			c.terrainQueuedOrder = entry.afterOrder
		}
	}
	c.renderTail = append(c.renderTail, entry)
	c.wakeRenderLocked()
}

func (c *Controller) renderApplyOrder(e event) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.renderBlocked {
		return errors.New("已有未呈现作者尾部，保留本次修改等待恢复")
	}
	if len(c.renderTail) == 0 || c.renderTail[0].job != e.job || c.renderTail[0].delta != e.delta {
		return errors.New("渲染Apply未对应完整作者队列首项")
	}
	return nil
}

func (c *Controller) blockRender() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.renderBlocked = true
	if c.gesture != nil {
		c.gesture.Ending, c.gesture.Cancelled = true, true
	}
	c.wakeRenderLocked()
}

func (c *Controller) renderAppliedLocked(d editdoc.ChangeSet) {
	if len(c.renderTail) > 0 {
		head := c.renderTail[0]
		if head.delta.DocID != d.DocID || head.delta.CommandID != d.CommandID || head.delta.Revision != d.Revision {
			return
		}
		if head.binding != nil {
			c.terrainAcceptedOrder = head.afterOrder
		}
		c.renderTail[0] = renderTailEntry{}
		c.renderTail = c.renderTail[1:]
	}
	// 旧冷基线不能代表已经发生热操作的状态；只有显式Export才签发新的恢复checkpoint。
	c.recovery = nil
	c.modelRecovery = nil
	c.cliffRecovery = nil
	c.wakeRenderLocked()
}

func updatePreparedMirror(p *sceneimport.Prepared, d editdoc.ChangeSet) {
	for _, v := range d.Points {
		index := v.Y*p.Terrain.Width + v.X
		copy(p.GroundBytes[index*7:], v.After[:])
		if index < len(p.Scene.Terrain.Points) {
			p.Scene.Terrain.Points[index] = v.After
		}
	}
	for _, v := range d.Removed {
		delete(p.Placements, v.Handle)
	}
	for _, v := range d.Added {
		p.Placements[v.Handle] = v
	}
	for _, v := range d.Updated {
		p.Placements[v.After.Handle] = v.After
	}
}

func samePlacementBits(a, b editdoc.Placement) bool {
	if a.Handle != b.Handle || a.TypeID != b.TypeID || a.Variation != b.Variation || a.Flags != b.Flags || a.Life != b.Life || math.Float32bits(a.Angle) != math.Float32bits(b.Angle) || math.Float32bits(a.RuntimeAngle) != math.Float32bits(b.RuntimeAngle) {
		return false
	}
	for n := 0; n < 3; n++ {
		if math.Float32bits(a.Position[n]) != math.Float32bits(b.Position[n]) || math.Float32bits(a.Scale[n]) != math.Float32bits(b.Scale[n]) {
			return false
		}
	}
	return true
}

// 恢复只复制当前已Apply镜像并顺序转换未Apply尾部；不重放作者命令、不改Document暖计数。
func prepareRenderRecovery(previous, fresh *sceneimport.Prepared, revision uint64, checkpoint *render.FixedShadowState, tail []renderTailEntry, expectedOrder ...uint64) error {
	if previous == nil || fresh == nil || checkpoint == nil || checkpoint.DocID != previous.Scene.DocID || checkpoint.Revision != revision || fresh.Scene.DocID != checkpoint.DocID {
		return errors.New("同文档恢复缺少与已Apply基底一致的checkpoint")
	}
	workspace, err := terrainRecoveryWorkspace(previous, fresh, len(tail))
	if err != nil {
		return err
	}
	if err = terrainInstanceAllowance(previous, tail, 0, workspace); err != nil {
		return err
	}
	mirror := *previous
	mirror.GroundBytes = bytes.Clone(previous.GroundBytes)
	mirror.Scene.Terrain.Points = append([][7]byte(nil), previous.Scene.Terrain.Points...)
	if previous.Cliffs != nil {
		v := *previous.Cliffs
		mirror.Cliffs = &v
		source := *previous.Scene.Cliffs
		mirror.Scene.Cliffs = &source
	}
	if previous.Scene.Blight != nil {
		source := *previous.Scene.Blight
		mirror.Scene.Blight = &source
	}
	mirror.Placements = make(map[editdoc.Handle]editdoc.Placement, len(previous.Placements))
	for id, v := range previous.Placements {
		mirror.Placements[id] = v
	}
	pending := make([]render.ChangeSet, 0, len(tail))
	baseRevision := revision
	var order uint64
	if previous.TopologyReady() {
		var err error
		order, err = render.TerrainCheckpointOrder(checkpoint, fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery)
		if err != nil {
			return err
		}
	}
	for _, entry := range tail {
		if entry.delta == nil {
			return errors.New("恢复尾部缺少完整作者delta")
		}
		d := *entry.delta
		if d.DocID != checkpoint.DocID {
			return errors.New("恢复尾部包含其他文档")
		}
		if previous.TopologyReady() && (entry.binding == nil || entry.bindingError != nil || entry.beforeOrder != order || entry.afterOrder <= order) {
			return errors.New("恢复尾部原capsule/实际前驱不连续")
		}
		if !previous.TopologyReady() && d.Revision <= baseRevision {
			continue
		}
		converted, err := bridgeDelta(d, &mirror, revision)
		if err != nil {
			return fmt.Errorf("恢复尾部版本%d：%w", d.Revision, err)
		}
		converted, err = attachQueuedPlan(converted, entry.binding)
		if err != nil {
			return err
		}
		pending = append(pending, converted)
		updatePreparedMirror(&mirror, d)
		if d.Terrain != nil {
			mirror.Cliffs.State = d.Terrain.AfterSurface()
			mirror.Scene.Cliffs.State = mirror.Cliffs.State
			mirror.Scene.Blight.State = d.Terrain.AfterBlight()
			if mirror.RampReady() {
				publishPreparedPalette(&mirror, d.Terrain.PaletteDelta().AfterGroundIDs)
			}
			order = entry.afterOrder
		}
		revision = d.Revision
	}
	if previous.TopologyReady() && (len(expectedOrder) != 1 || order != expectedOrder[0]) {
		return errors.New("三checkpoint和完整尾没有到达worker捕获的真实Q")
	}
	if revision != fresh.Scene.Revision || !bytes.Equal(mirror.GroundBytes, fresh.GroundBytes) || len(mirror.Placements) != len(fresh.Placements) {
		return errors.New("完整恢复尾部没有到达当前作者版本/地形/对象目录")
	}
	for id, old := range mirror.Placements {
		if value, ok := fresh.Placements[id]; !ok || !samePlacementBits(old, value) {
			return errors.New("恢复尾部与当前作者对象floatbits不一致")
		}
	}
	if previous.RampReady() {
		if !fresh.RampReady() || mirror.Ramp.Universe != fresh.Ramp.Universe || mirror.Scene.TerrainMaterials.PaletteKey != fresh.Scene.TerrainMaterials.PaletteKey || !samePalette(mirror.Scene.TerrainMaterials.GroundIDs, fresh.Scene.TerrainMaterials.GroundIDs) || mirror.Cliffs.State.Info().Key != fresh.Cliffs.State.Info().Key || mirror.Cliffs.State.ScheduleInfo() != fresh.Cliffs.State.ScheduleInfo() {
			return errors.New("恢复尾部没有到达完整Universe/作者表/执行调度根")
		}
	}
	fresh.Scene.FixedShadowState = checkpoint
	fresh.Scene.PendingShadowChanges = pending
	return nil
}

// 首次GPU登记失败仍可保全真实冷基线。已有文档时保持其作者，不用失败候选替换它。
func (c *Controller) preserveInitialRenderBase(e event, checkpoint *render.FixedShadowState, camera Camera) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.doc != nil || e.doc == nil || e.prepared == nil || e.modelClock == nil || e.modelRecovery == nil || e.modelRecovery.Info().Revision != e.prepared.Scene.Revision || checkpoint == nil || checkpoint.DocID != e.prepared.Scene.DocID || checkpoint.Revision != e.prepared.Scene.Revision {
		return false
	}
	if e.prepared.Cliffs != nil && !coldCliffBaseMatches(e) {
		return false
	}
	c.doc, c.prepared = e.doc, e.prepared
	c.camera, c.cameraPending = camera, false
	c.mirrorRevision = e.prepared.Scene.Revision
	c.terrainAcceptedOrder, c.terrainQueuedOrder = 0, 0
	c.recovery = checkpoint
	c.modelRecovery = e.modelRecovery
	c.cliffRecovery, c.surfaceBase = e.cliffRecovery, e.surface
	c.cliffCatalog = render.AssetKey{}
	if e.cliffRecovery != nil {
		c.cliffCatalog = e.cliffRecovery.Info().CatalogHash
	}
	// 初始GPU失败只保私有冷基底；尚无成功接纳的可拾取地表。
	c.surface = nil
	c.playback = e.modelClock
	c.renderBlocked = true
	c.loading = false
	c.opts.GameDir = e.prepared.GameDir
	c.selected = -1
	for n, p := range e.prepared.Profiles {
		if p.Editable {
			c.selected = n
			break
		}
	}
	c.brush.GroundID = [4]byte{}
	c.brush.TextureVariation = -1
	for _, choice := range e.prepared.GroundChoices() {
		if choice.Editable {
			c.brush.GroundID = choice.ID
			break
		}
	}
	c.wakeRenderLocked()
	return true
}

// 模型与影子checkpoint必须对应同一已Apply作者基底；时钟沿原锚点重放完整tail。
func prepareModelRecovery(clock *playbackClock, checkpoint *render.ModelRecoveryState, fresh *sceneimport.Prepared, revision uint64) (*playbackClock, error) {
	if clock == nil || checkpoint == nil || fresh == nil {
		return nil, errors.New("同文档恢复缺少模型时钟/checkpoint")
	}
	info := checkpoint.Info()
	if info.DocID != clock.docID || info.DocID != fresh.Scene.DocID || info.Revision != revision || info.SimulationRevision != clock.revision {
		return nil, errors.New("模型checkpoint与作者/控制代不一致")
	}
	next := clock.clone()
	for _, delta := range fresh.Scene.PendingShadowChanges {
		if err := next.apply(delta); err != nil {
			return nil, fmt.Errorf("恢复模型tail版本%d：%w", delta.Revision, err)
		}
	}
	expected := 0
	for _, o := range fresh.Scene.Objects {
		if o.ShadowOnly {
			continue
		}
		expected++
		a, ok := next.objects[o.ID]
		if !ok || a.asset != (playbackAsset{o.Asset, o.ModelSourceKey}) {
			return nil, errors.New("模型恢复tail没有到达完整最终运行体目录")
		}
	}
	if len(next.objects) != expected {
		return nil, errors.New("模型恢复遗留已删除运行体")
	}
	if info.LastSampleSerial > next.lastSerial {
		next.lastSerial = info.LastSampleSerial
	}
	if err := prepareWaterRecovery(next.water, fresh); err != nil {
		return nil, err
	}
	next.dirty = true
	next.readyRevision = 0
	next.readySerial = 0
	fresh.Scene.ModelState = render.ModelState{DocID: clock.docID, SimulationRevision: clock.revision}
	fresh.Scene.ModelRecovery = checkpoint
	return next, nil
}

// 本函数不接触GPU/宿主；load worker在冷资源闭包完成后一次构造真实基线。
func prepareColdModelState(prepared *sceneimport.Prepared) (*playbackClock, *render.ModelRecoveryState, *render.FixedShadowState, error) {
	if prepared == nil {
		return nil, nil, nil, errors.New("冷模型基线缺少资源")
	}
	clock, err := newPlaybackClock(prepared.Scene)
	if err != nil {
		return nil, nil, nil, err
	}
	clock.water, err = newWaterClock(prepared.Scene.Water)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("准备真实冷水基线：%w", err)
	}
	prepared.Scene.ModelState = render.ModelState{DocID: prepared.Scene.DocID, SimulationRevision: clock.revision}
	model, err := render.NewModelRecoveryState(prepared.Scene)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("准备真实冷模型基线：%w", err)
	}
	shadow, err := render.NewFixedShadowState(prepared.Scene)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("准备真实冷影子基线：%w", err)
	}
	return clock, model, &shadow, nil
}

func samePalette(a, b [][4]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for j, id := range a {
		if id != b[j] {
			return false
		}
	}
	return true
}

// A的RetainedBytes含增量COW及自有表；不把每个AfterState完整根重复相加。
// 32MiB是本绑定Plan上界，属于前置保守声明，不是Go heap实测。
func terrainInstanceAllowance(p *sceneimport.Prepared, tail []renderTailEntry, reserved int, extra uint64) error {
	if p == nil || !p.RampReady() {
		return nil
	}
	limit := uint64(cliff.InstanceBudgetBytes)
	owned := p.Cliffs.State.Cost().OwnedBytes
	add := func(n uint64) bool {
		if n > limit || owned > limit-n {
			return false
		}
		owned += n
		return true
	}
	if p.Blight == nil || p.Blight.State == nil || !add(p.Blight.State.Info().Cost.OwnedBytes) {
		return editdoc.ErrHistoryBudget
	}
	for _, entry := range tail {
		if entry.delta == nil || entry.delta.Terrain == nil || !add(entry.delta.Terrain.Info().RetainedBytes) {
			return editdoc.ErrHistoryBudget
		}
	}
	if reserved < 0 || uint64(reserved) > limit/(32<<20) || !add(uint64(reserved)*(32<<20)) || !add(extra) {
		return editdoc.ErrHistoryBudget
	}
	return nil
}

func terrainRecoveryWorkspace(previous, fresh *sceneimport.Prepared, tails int) (uint64, error) {
	if previous == nil || fresh == nil || !previous.RampReady() {
		return 0, nil
	}
	if tails < 0 || tails > maxRenderTail {
		return 0, editdoc.ErrHistoryBudget
	}
	var n uint64
	add := func(count, stride uint64) bool {
		if count != 0 && stride > math.MaxUint64/count {
			return false
		}
		v := count * stride
		if n > math.MaxUint64-v {
			return false
		}
		n += v
		return true
	}
	palette := max(len(previous.Terrain.GroundIDs), len(fresh.Terrain.GroundIDs))
	if !add(uint64(len(previous.GroundBytes)), 1) || !add(uint64(len(previous.Scene.Terrain.Points)), 7) || !add(uint64(len(previous.Placements)), 2*(uint64(unsafe.Sizeof(editdoc.Handle{}))+uint64(unsafe.Sizeof(editdoc.Placement{}))+64)) || !add(uint64(palette), uint64(tails)*12) || !add(uint64(tails), uint64(unsafe.Sizeof(render.ChangeSet{}))+uint64(unsafe.Sizeof(renderTailEntry{}))) {
		return 0, editdoc.ErrHistoryBudget
	}
	return n, nil
}
