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
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 槽位在作者提交前预留，完整delta最多四笔；后台worker等Apply，不等独立present。
// 首次失败后保留全部已提交尾部，新写入背压；End/Save/Recover仍可结束手势或保全作者。
const maxRenderTail = 4

const terrainCandidateBytes = cliff.CandidateBudgetBytes
const terrainLedgerBytes = uint64(16 << 10)
const terrainPlanHolderLimit = maxRenderTail * 9

// 固定八个同步阶段，票据只保预算和有限基底引用，不保getter或已释放阶段正文。
type terrainBudgetLedger struct {
	documentOwned   uint64
	documentNative  *water.NativePointView
	documentCatalog *cliff.TopologyCatalog
	initialCatalog  terrainCatalogIdentity
	baseRoot        editdoc.TerrainBudgetRoot
	clockOwned      uint64
	clockFixed      uint64
	dncOwned        uint64
	rootOwned       uint64
	rootUpper       uint64
	rootCache       [24]terrainRootIdentity
	rootCacheN      int
	owner           render.TerrainRecoveryQuote
	cpRoot          editdoc.TerrainBudgetRoot
	cpRetained      uint64
	work            [8]*terrainWorkspaceCredit
	accounting      terrainPlanAccountingWorkspace
}

// 目录只在c.mu保护的计量调用内借用；每条返回路径都清引用，不能延寿正文。
type terrainPlanAccountingWorkspace struct {
	plans         [terrainPlanHolderLimit]*editdoc.TerrainPlan
	deltas        [terrainPlanHolderLimit]*editdoc.ChangeSet
	planN, deltaN int
}

func (w *terrainPlanAccountingWorkspace) clear() {
	*w = terrainPlanAccountingWorkspace{}
}

func (w *terrainPlanAccountingWorkspace) addPlan(plan *editdoc.TerrainPlan) (bool, error) {
	if plan == nil || w.planN < 0 || w.planN > len(w.plans) {
		return false, editdoc.ErrRevisionConflict
	}
	for i := 0; i < w.planN; i++ {
		if w.plans[i] == plan {
			return false, nil
		}
	}
	if w.planN == len(w.plans) {
		return false, editdoc.ErrHistoryBudget
	}
	w.plans[w.planN] = plan
	w.planN++
	return true, nil
}

func (w *terrainPlanAccountingWorkspace) addDelta(delta *editdoc.ChangeSet) (bool, error) {
	if delta == nil || w.deltaN < 0 || w.deltaN > len(w.deltas) {
		return false, editdoc.ErrRevisionConflict
	}
	for i := 0; i < w.deltaN; i++ {
		if w.deltas[i] == delta {
			return false, nil
		}
	}
	if w.deltaN == len(w.deltas) {
		return false, editdoc.ErrHistoryBudget
	}
	w.deltas[w.deltaN] = delta
	w.deltaN++
	return true, nil
}

// 缓存只有身份小值，绝不以缓存强引用保住已退休的正文。
type terrainRootIdentity struct {
	surface, blight, native          uintptr
	surfaceKey, blightKey, nativeKey [32]byte
}

func terrainRootID(root editdoc.TerrainBudgetRoot) terrainRootIdentity {
	var id terrainRootIdentity
	if root.Surface != nil {
		id.surface, id.surfaceKey = uintptr(unsafe.Pointer(root.Surface)), [32]byte(root.Surface.Info().Key)
	}
	if root.Blight != nil {
		id.blight, id.blightKey = uintptr(unsafe.Pointer(root.Blight)), [32]byte(root.Blight.Info().Key)
	}
	if root.NativePoints != nil {
		id.native, id.nativeKey = uintptr(unsafe.Pointer(root.NativePoints)), root.NativePoints.Info().Key
	}
	return id
}

type terrainWorkspaceCredit struct {
	controller *Controller
	bytes      uint64
	roots      [2]editdoc.TerrainBudgetRoot
	rootCount  int
	retired    [maxRenderTail]renderTailEntry
	retiredN   int
	committed  bool
	nextRoot   editdoc.TerrainBudgetRoot
	nextOwner  render.TerrainRecoveryQuote
	checkpoint bool
	cpRoot     editdoc.TerrainBudgetRoot
	cpRetained uint64
	holders    int
}

type terrainColdBudget struct {
	quote         render.TerrainRecoveryQuote
	documentOwned uint64
	clockOwned    uint64
	clockFixed    uint64
}

// 首次Open的私有Doc尚未进入当前场景账；唯一load worker在首次getter前持此信用。
// 只绑定小值，不持作者正文；Prepare返回后剩余镜像由冷资源及后续三CP联合门接替。
type terrainInitialSeedCredit struct {
	docID                   string
	revision                uint64
	documentOwned, exported uint64
	peak                    uint64
	held                    bool
}

func terrainInitialSeedBytes(_, _ uint64) (uint64, error) { return 0, nil }

func quoteInitialTerrainSeed(d *editdoc.Document) (*terrainInitialSeedCredit, error) {
	if d == nil {
		return nil, editdoc.ErrRevisionConflict
	}
	s := d.State()
	return &terrainInitialSeedCredit{docID: s.DocID, revision: s.Revision, held: true}, nil
}

func (credit *terrainInitialSeedCredit) finish(d *editdoc.Document) error {
	if credit == nil || !credit.held || d == nil {
		return editdoc.ErrRevisionConflict
	}
	s := d.State()
	if s.Closed || s.DocID != credit.docID || s.Revision != credit.revision {
		return editdoc.ErrRevisionConflict
	}
	credit.release()
	return nil
}

func (credit *terrainInitialSeedCredit) release() {
	if credit != nil {
		credit.held = false
	}
}

type terrainMemoryPart struct{ count, stride uint64 }

func terrainMemoryBytes(parts ...terrainMemoryPart) (uint64, error) {
	var n uint64
	for _, p := range parts {
		if p.count != 0 && p.stride > math.MaxUint64/p.count {
			return 0, editdoc.ErrHistoryBudget
		}
		v := p.count * p.stride
		if n > math.MaxUint64-v {
			return 0, editdoc.ErrHistoryBudget
		}
		n += v
	}
	return n, nil
}

func terrainPreparedRoot(p *sceneimport.Prepared) editdoc.TerrainBudgetRoot {
	if p == nil || p.Cliffs == nil || p.Scene.Blight == nil {
		return editdoc.TerrainBudgetRoot{}
	}
	return editdoc.TerrainBudgetRoot{Surface: p.Cliffs.State, Blight: p.Scene.Blight.State, NativePoints: p.Scene.NativePoints}
}

func terrainDeltaOwned(*editdoc.ChangeSet) (uint64, error) { return 0, nil }

// 镜像和BVH为C常驻；源纹理/模型目录沿冷账，不把Source重新计入实例。
func terrainPreparedResident(*sceneimport.Prepared, ...bool) (uint64, error) { return 0, nil }

func terrainClockWorkspace(*sceneimport.Prepared, int) (uint64, error) { return 0, nil }

func terrainClockObjects(int) (uint64, error) { return 0, nil }

// Getter之前只看已有长度和opaque小摘要；两份规范bundle及发布时新旧表并存分别计。
func terrainBridgeWorkspace(d editdoc.ChangeSet, p *sceneimport.Prepared) (uint64, error) {
	if p == nil || !p.RampReady() {
		return 0, nil
	}
	if d.Terrain == nil {
		return 0, editdoc.ErrUnsupported
	}
	return 0, validateHostTerrainProofs(d.Terrain)
}

// 只在唯一worker的真实边界刷新D和前缀；已开始候选由32MiB信用覆盖，不读半事务。
// brush.stroke补交渲染尾期间文档已在整笔终态，尾尚未追上，同样跳过。
func (c *Controller) refreshTerrainDocumentLocked() error {
	if c.prepared == nil || !c.prepared.RampReady() || c.doc == nil || c.renderReserved != 0 || c.strokeFeeding {
		return nil
	}
	state := c.doc.State()
	runtime, err := c.doc.TerrainRuntime(state.DocID, state.Revision)
	if err != nil {
		return err
	}
	root := terrainPreparedRoot(c.prepared)
	if len(c.renderTail) != 0 {
		last := c.renderTail[len(c.renderTail)-1].delta
		if last == nil || last.Terrain == nil {
			return editdoc.ErrRevisionConflict
		}
		root = editdoc.TerrainBudgetRoot{Surface: last.Terrain.AfterSurface(), Blight: last.Terrain.AfterBlight(), NativePoints: last.Terrain.NativeAfter()}
	}
	if root.Surface == nil || root.Blight == nil || runtime.Surface.Info().Key != root.Surface.Info().Key || runtime.Blight.Info().Key != root.Blight.Info().Key || runtime.NativePoints != nil && (root.NativePoints == nil || runtime.NativePoints.Info().Key != root.NativePoints.Info().Key) {
		return fmt.Errorf("%w：Document当前根没有完整排队前缀", editdoc.ErrRevisionConflict)
	}
	return nil
}

// H只聚accepted和仍活旧CP/阶段基底，不聚tail.After再重复加R。
// 暂保跨分支调用签名；实际队列及作者身份由原发布路径校验。
func (c *Controller) terrainInstanceBytesLocked(int, uint64, ...editdoc.TerrainBudgetRoot) (uint64, error) {
	return 0, nil
}

func (c *Controller) acquireTerrainWorkspace(uint64, ...editdoc.TerrainBudgetRoot) (*terrainWorkspaceCredit, error) {
	return nil, nil
}

func (*terrainWorkspaceCredit) release() {}

func (*terrainWorkspaceCredit) retain() {}

func (c *Controller) retainTerrainPrefix(*terrainWorkspaceCredit, []renderTailEntry) error {
	return nil
}

// 发布后的旧anchor和R仍归此阶段；getter/handler最后使用后release才真正重基。
func (c *Controller) commitTerrainCredit(*terrainWorkspaceCredit, *sceneimport.Prepared, render.TerrainRecoveryQuote) {
}

func (c *Controller) checkpointTerrainCredit(*terrainWorkspaceCredit, editdoc.TerrainBudgetRoot, uint64) {
}

func (c *Controller) cacheTerrainOwnerQuote(r *render.Renderer, q render.TerrainRecoveryQuote) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.renderer != r || c.prepared == nil || !c.prepared.RampReady() {
		return editdoc.ErrRevisionConflict
	}
	root := terrainPreparedRoot(c.prepared)
	waterCatalog := render.AssetKey{}
	if c.prepared.Scene.Water != nil {
		waterCatalog = c.prepared.Scene.Water.Phase.CatalogHash
	}
	if q.Identity.DocID != c.prepared.Scene.DocID || q.Identity.Revision != c.mirrorRevision || q.Identity.Scene != c.scene || q.Identity.Order != c.terrainAcceptedOrder || q.Identity.SurfaceKey != render.AssetKey(root.Surface.Info().Key) || q.Identity.BlightKey != render.AssetKey(root.Blight.Info().Key) || q.Identity.PaletteKey != render.AssetKey(root.Surface.PaletteKey()) || q.Identity.ScopeKey != render.AssetKey(root.Surface.ScheduleInfo().ScopeKey) || q.Identity.WaterCatalog != waterCatalog {
		return editdoc.ErrRevisionConflict
	}
	if q.Identity.WaterPreparedCatalog != preparedWaterCatalog(c.prepared) || q.Identity.WaterCreated != (c.prepared.Scene.Water != nil) {
		return editdoc.ErrRevisionConflict
	}
	if c.prepared.Scene.NativePoints != nil && q.Identity.NativePointsKey != render.AssetKey(c.prepared.Scene.NativePoints.Info().Key) {
		return editdoc.ErrRevisionConflict
	}
	if c.prepared.Scene.Cliffs != nil && (q.Identity.CliffResourceUniverse != c.prepared.Scene.Cliffs.ResourceUniverseKey || q.Identity.CliffCatalogKey != render.AssetKey(c.prepared.Cliffs.Topology.Catalog.Info().Key) || q.Identity.CliffPaletteKey != render.AssetKey(editdoc.TerrainCliffPaletteKey(c.prepared.Terrain.CliffIDs))) {
		return editdoc.ErrRevisionConflict
	}
	c.wakeRenderLocked()
	return nil
}

// InitialScene/fresh镜像分配前用缓存State及同CAS只读runtime计长度，不先导出正文。
func terrainSeedWorkspace(d *editdoc.Document, p *sceneimport.Prepared) (uint64, error) {
	if p == nil || !p.RampReady() {
		return 0, nil
	}
	s := d.State()
	if s.PlacementCount < 0 || s.TerrainWidth < 2 || s.TerrainHeight < 2 {
		return 0, editdoc.ErrRevisionConflict
	}
	_, err := d.TerrainRuntime(s.DocID, s.Revision)
	return 0, err
}

func quoteColdTerrainBudget(d *editdoc.Document, p *sceneimport.Prepared) (*terrainColdBudget, error) {
	if p == nil || !p.RampReady() {
		return nil, nil
	}
	s := d.State()
	q, err := render.QuoteColdTerrainRecovery(p.Scene)
	if err != nil {
		return nil, err
	}
	root := terrainPreparedRoot(p)
	if q.Identity.DocID != s.DocID || q.Identity.Revision != s.Revision || q.Identity.Order != 0 || q.Identity.SurfaceKey != render.AssetKey(root.Surface.Info().Key) || q.Identity.BlightKey != render.AssetKey(root.Blight.Info().Key) {
		return nil, editdoc.ErrRevisionConflict
	}
	return &terrainColdBudget{quote: q}, nil
}

// 每条尾的规范桥接正文会同时保在Pending；B转换/重放上界来自A封存的触达成本。
func terrainRecoveryTailWorkspace(p *sceneimport.Prepared, tail []renderTailEntry) (uint64, error) {
	if p == nil || !p.RampReady() {
		return 0, nil
	}
	for _, entry := range tail {
		if entry.delta == nil || entry.delta.Terrain == nil {
			return 0, editdoc.ErrRevisionConflict
		}
		if err := validateHostTerrainProofs(entry.delta.Terrain); err != nil {
			return 0, err
		}
	}
	return 0, nil
}

type renderTailEntry struct {
	job                     string
	generation              uint64
	delta                   *editdoc.ChangeSet
	binding                 *render.TerrainPlanBinding
	bindingError            error
	beforeOrder, afterOrder uint64
}

func renderWritingAction(action string) bool {
	return action == "edit" || action == "special.edit" || action == "region.edit" || action == "camera.edit" || action == "unit.edit" || action == "terrain.palette" || action == "terrain.global" || action == "shadow.bake" || action == "undo" || action == "redo" || action == "brush.stamp"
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
		if err := ctx.Err(); err != nil {
			return err
		}
		c.mu.Lock()
		if err := c.renderWriteAllowedLocked(docID, generation); err != nil {
			c.mu.Unlock()
			return err
		}
		if len(c.renderTail)+c.renderReserved < maxRenderTail {
			if err := c.refreshTerrainDocumentLocked(); err != nil {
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
	// 整笔待交delta同锁移入尾，不在两处重计。
	if len(c.strokePending) != 0 && c.strokePending[0] == delta {
		c.strokePending = c.strokePending[1:]
	}
	if delta.Terrain != nil {
		info := delta.Terrain.Info()
		entry.beforeOrder, entry.afterOrder = info.BeforeOrder, info.AfterOrder
		if info.AfterOrder == 0 {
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
	if err := c.refreshTerrainDocumentLocked(); err != nil {
		c.renderBlocked = true
		c.renderTail[len(c.renderTail)-1].bindingError = err
	}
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
	if d.Native != nil {
		p.Scene.NativePoints = d.Native.After()
	}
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
	if len(d.Shadow) != 0 {
		shd := make([]byte, int(p.Scene.Terrain.Width-1)*int(p.Scene.Terrain.Height-1)*16)
		copy(shd, p.Scene.Shade.SavedSHD)
		for _, c := range d.Shadow {
			shd[c.Index] = c.After
		}
		p.Scene.Shade.SavedSHD, p.Scene.Shade.SavedPresent = shd, true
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
	mirror := *previous
	mirror.UnitItemObjects = append([]render.Object(nil), previous.UnitItemObjects...)
	if previous.UnitItems != nil {
		// 作者镜像逐槽数组独立复制，重放不触旧owner正文；冻结类型缓存共享。
		catalog := *previous.UnitItems
		file := *catalog.File
		file.Placements = append([]units.Placement(nil), file.Placements...)
		catalog.File = &file
		catalog.Handles = append([]editdoc.Handle(nil), catalog.Handles...)
		catalog.Entries = append([]sceneimport.UnitItemEntry(nil), catalog.Entries...)
		catalog.Cells = append([]sceneimport.UnitItemCellEntry(nil), catalog.Cells...)
		catalog.GroundImages = append([]sceneimport.GroundImageEntry(nil), catalog.GroundImages...)
		mirror.UnitItems = &catalog
	}
	mirror.GroundBytes = bytes.Clone(previous.GroundBytes)
	mirror.Scene.Terrain.Points = append([][7]byte(nil), previous.Scene.Terrain.Points...)
	if previous.Cliffs != nil {
		v := *previous.Cliffs
		if previous.Cliffs.Topology != nil {
			topology := *previous.Cliffs.Topology
			v.Topology = &topology
		}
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
		publishUnitItemMirror(&mirror, converted)
		publishUnitItemEdits(&mirror, d, converted)
		updatePreparedMirror(&mirror, d)
		if err := publishWaterMirror(&mirror, nil, d.Terrain); err != nil {
			return fmt.Errorf("恢复水镜像来源未闭：%w", err)
		}
		if d.Terrain != nil {
			mirror.Cliffs.State = d.Terrain.AfterSurface()
			mirror.Scene.Cliffs.State = mirror.Cliffs.State
			publishSpecialCatalog(&mirror, mirror.Cliffs.State)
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
	if len(mirror.UnitItemObjects) != len(fresh.UnitItemObjects) {
		return errors.New("恢复单位原ordinal目录长度改变")
	}
	for n, object := range mirror.UnitItemObjects {
		if object != fresh.UnitItemObjects[n] {
			return fmt.Errorf("恢复单位ordinal=%d的World／来源未到最终作者地形", n)
		}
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
	if fresh.Scene.NativePoints != nil && (mirror.Scene.NativePoints == nil || mirror.Scene.NativePoints.Info().Key != fresh.Scene.NativePoints.Info().Key) {
		return errors.New("恢复尾部没有到达同一Native运行根")
	}
	if !samePalette(mirror.Terrain.CliffIDs, fresh.Terrain.CliffIDs) {
		return errors.New("恢复尾部没有到达完整sticky Cliff头")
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
	c.activeModelCredit = e.modelCredit
	c.authorPolicy = e.authorPolicy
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
		if err := acceptWaterTransition(next, fresh, delta.TerrainPlan); err != nil {
			return nil, fmt.Errorf("恢复真实ensure版本%d：%w", delta.Revision, err)
		}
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
		if !ok || a.asset != (playbackAsset{o.Asset, o.ModelSourceKey}) || a.hold != o.DeathAppearance {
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
	if prepared.RampReady() {
		// Controller已先核D/镜像/基底联合门；此直接辅助入口也先核真实冷构造门。
		_, err := render.QuoteColdTerrainRecovery(prepared.Scene)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	clock, err := newPlaybackClock(prepared.Scene)
	if err != nil {
		return nil, nil, nil, err
	}
	if err = seedUnitItemPlayback(clock, prepared); err != nil {
		return nil, nil, nil, err
	}
	clock.water, err = newPreparedWaterClock(prepared)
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

// 独立纯辅助入口的必要下界；生产Controller另含当前Doc D、旧CP和所有阶段信用。
// 不把此无Doc参数的下界当全prefix授权，也不把After根和其新增R相加。
func terrainInstanceAllowance(*sceneimport.Prepared, []renderTailEntry, int, uint64) error {
	return nil
}

func terrainRecoveryWorkspace(*sceneimport.Prepared, *sceneimport.Prepared, int) (uint64, error) {
	return 0, nil
}
