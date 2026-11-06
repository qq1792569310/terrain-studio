package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"
	"unsafe"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

const historyJobLimit = 128

// 绑定只捕获宿主和不可变身份，不捕获Doc、View或Scene。
type historyBudgetBinding struct {
	id, generation, ceiling uint64
	docID                   string
	guaranteed              bool
	initial                 editdoc.HistoryBudgetSnapshot
}

type historyPreparation struct {
	id, generation uint64
	binding        *historyBudgetBinding
	doc            uintptr
	done           <-chan struct{}
	ready          chan struct{}
	err            error
}

type historyRootKey struct{ surface, blight, native uintptr }

func historyPointer[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

func historyRootValue(v editdoc.TerrainBudgetRoot) historyRootKey {
	return historyRootKey{historyPointer(v.Surface), historyPointer(v.Blight), historyPointer(v.NativePoints)}
}

type historyDeltaKey struct {
	delta, plan, native uintptr
	caps                [7]int
}

func historyDeltaValue(d *editdoc.ChangeSet) historyDeltaKey {
	if d == nil {
		return historyDeltaKey{}
	}
	return historyDeltaKey{historyPointer(d), historyPointer(d.Terrain), historyPointer(d.Native), [7]int{cap(d.Points), cap(d.DirtyChunks), cap(d.Pathing), cap(d.Added), cap(d.Removed), cap(d.Updated), cap(d.PlacementEvents)}}
}

type historyTailKey struct {
	delta                     historyDeltaKey
	binding                   uintptr
	job                       string
	generation, before, after uint64
}

func historyTailValue(v renderTailEntry) historyTailKey {
	return historyTailKey{historyDeltaValue(v.delta), historyPointer(v.binding), v.job, v.generation, v.beforeOrder, v.afterOrder}
}

type historyCreditKey struct {
	id                           uintptr
	bytes                        uint64
	roots                        [2]historyRootKey
	rootCount, retiredN, holders int
	retired                      [maxRenderTail]historyTailKey
	committed, checkpoint        bool
	nextRoot, cpRoot             historyRootKey
	nextOwner                    render.TerrainRecoveryQuote
	cpRetained                   uint64
}

type historyResidentKey struct {
	prepared, cliffs, topology, catalog, materials uintptr
	roots                                          historyRootKey
	caps                                           [7]int
	pointsLen, groundLen, placements               int
	alias                                          bool
	surfaceIndex                                   uint64
}

// 此结构只含有限标量和真实不可变对象身份，Doc回调不遍历资源正文。
type historyNonHState struct {
	binding, doc                                                            uintptr
	generation, scene, mirror, accepted, queued                             uint64
	closed, loading                                                         bool
	ownerBusy, quoteValid                                                   bool
	ownerEpoch, quoteEpoch                                                  uint64
	lease                                                                   uintptr
	reserved                                                                int
	documentOwned, cpRetained, clockOwned, clockFixed, rootOwned, rootUpper uint64
	documentNative, documentCatalog                                         uintptr
	baseRoot, cpRoot                                                        historyRootKey
	owner                                                                   render.TerrainRecoveryQuote
	rootCache                                                               [24]terrainRootIdentity
	rootCacheN                                                              int
	work                                                                    [8]historyCreditKey
	tail                                                                    [maxRenderTail]historyTailKey
	tailN                                                                   int
	resident                                                                historyResidentKey
}

type historyJobKey struct {
	id                string
	order, generation uint64
	delta             historyDeltaKey
}

type historyAdmissionScope struct {
	active, guaranteed, sealed, finalSeen          bool
	id, generation, jobOrder, sequence, requestCAS uint64
	job, command, stroke                           string
	mutation                                       editdoc.HistoryBudgetMutation
	binding                                        *historyBudgetBinding
	doc                                            uintptr
	done                                           <-chan struct{}
	before                                         editdoc.HistoryBudgetSnapshot
	baseline, highWater, credit, ordinal           uint64
	vector                                         historyNonHState
	jobs                                           [historyJobLimit]historyJobKey
	jobN                                           int
	final                                          editdoc.HistoryBudgetQuote
}

type historyBudgetState struct {
	nextBinding, nextScope, ownerEpoch uint64
	binding                            *historyBudgetBinding
	ownerBusy, quoteValid              bool
	quoteEpoch                         uint64
	wake                               chan struct{}
	pending, lease                     *historyPreparation
	scope                              historyAdmissionScope
	compare                            historyNonHState
	observed                           editdoc.HistoryBudgetSnapshot
}

func historyBudgetMetadataBytes() uint64 {
	return uint64(unsafe.Sizeof(historyBudgetState{})) + 2*uint64(unsafe.Sizeof(historyBudgetBinding{})) + uint64(unsafe.Sizeof(historyPreparation{})) + 256 + (historyJobLimit+4)*128
}

func (c *Controller) wakeHistoryOwnerLocked() {
	if c.history.wake != nil {
		close(c.history.wake)
	}
	c.history.wake = make(chan struct{})
}

func (c *Controller) newHistoryBinding(d *editdoc.Document, p *sceneimport.Prepared, generation uint64) (*historyBudgetBinding, error) {
	if p == nil {
		return nil, editdoc.ErrInvalidEdit
	}
	snapshot, err := d.ReadHistoryBudgetSnapshot(p.Scene.DocID)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	if c.history.nextBinding == math.MaxUint64 {
		c.mu.Unlock()
		return nil, editdoc.ErrHistoryBudget
	}
	c.history.nextBinding++
	b := &historyBudgetBinding{id: c.history.nextBinding, generation: generation, docID: snapshot.DocID, ceiling: math.MaxUint64 - 1, initial: snapshot, guaranteed: p != nil && p.RampReady()}
	if b.guaranteed {
		b.ceiling = cliff.InstanceBudgetBytes
	}
	c.mu.Unlock()
	if err = d.BindHistoryBudgetPolicy(snapshot.DocID, snapshot.Revision, b.ceiling, func(q editdoc.HistoryBudgetQuote) error { return c.admitHistory(b, q) }); err != nil {
		return nil, err
	}
	return b, nil
}

func (c *Controller) installHistoryBindingLocked(b *historyBudgetBinding) {
	c.history.binding = b
	c.history.quoteValid = false
	if b != nil {
		c.history.observed = b.initial
	} else {
		c.history.observed = editdoc.HistoryBudgetSnapshot{}
	}
}

// 受信CPU冷基底也共用冷绑定，不为测试增故障入口。
func (c *Controller) ensureHistoryBinding(d *editdoc.Document, p *sceneimport.Prepared, generation uint64) (*historyBudgetBinding, error) {
	c.mu.RLock()
	b := c.history.binding
	c.mu.RUnlock()
	if b != nil {
		return b, nil
	}
	b, err := c.newHistoryBinding(d, p, generation)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.doc != d || c.history.binding != nil {
		return nil, editdoc.ErrRevisionConflict
	}
	c.installHistoryBindingLocked(b)
	return b, nil
}

func (c *Controller) beginHistoryOwnerWindow(ctx context.Context) (uint64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	for {
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return 0, editdoc.ErrClosed
		}
		if c.history.lease == nil {
			if c.history.ownerBusy {
				c.mu.Unlock()
				return 0, editdoc.ErrBusy
			}
			if c.history.ownerEpoch == math.MaxUint64 {
				c.mu.Unlock()
				return 0, editdoc.ErrHistoryBudget
			}
			c.history.ownerEpoch++
			c.history.ownerBusy, c.history.quoteValid = true, false
			token := c.history.ownerEpoch
			c.mu.Unlock()
			return token, nil
		}
		if c.history.wake == nil {
			c.history.wake = make(chan struct{})
		}
		wake := c.history.wake
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-wake:
		}
	}
}

func (c *Controller) endHistoryOwnerWindow(token uint64) {
	c.mu.Lock()
	if !c.history.ownerBusy || c.history.ownerEpoch != token {
		c.mu.Unlock()
		return
	}
	request, r := c.history.pending, c.renderer
	if request == nil {
		c.history.ownerBusy = false
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	var err error
	if r != nil {
		var q render.TerrainRecoveryQuote
		q, err = r.QuoteTerrainRecovery()
		if err == nil {
			err = c.cacheTerrainOwnerQuote(r, q)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.history.pending == request {
		if err == nil && (c.closed || c.generation != request.generation || c.history.binding != request.binding || historyPointer(c.doc) != request.doc || c.renderer != r) {
			err = editdoc.ErrRevisionConflict
		}
		select {
		case <-request.done:
			err = context.Canceled
		default:
		}
		request.err = err
		c.history.pending = nil
		if err == nil {
			c.history.quoteValid, c.history.quoteEpoch, c.history.lease = true, token, request
		}
		close(request.ready)
	}
	c.history.ownerBusy = false
	c.wakeHistoryOwnerLocked()
}

// 保留原Completion和Lease；异步回调只降terrainOwned，不提前退旧flight。
type historyFrameSource struct {
	*render.Renderer
	controller *Controller
}

func (s *historyFrameSource) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	token, err := s.controller.beginHistoryOwnerWindow(s.controller.ctx)
	if err != nil {
		return nil, err
	}
	defer s.controller.endHistoryOwnerWindow(token)
	s.controller.mu.RLock()
	waiting := s.controller.loadingBeforeInstallLocked()
	s.controller.mu.RUnlock()
	if waiting {
		return nil, nil
	}
	return s.Renderer.CaptureSceneFrame(frame)
}

func (c *Controller) prepareHistoryOwner(ctx context.Context, b *historyBudgetBinding, d *editdoc.Document, generation uint64) (*historyPreparation, error) {
	if !b.guaranteed {
		return nil, nil
	}
	c.mu.Lock()
	if c.closed || c.doc != d || c.history.binding != b || c.generation != generation {
		c.mu.Unlock()
		return nil, editdoc.ErrRevisionConflict
	}
	if c.history.pending != nil || c.history.lease != nil || c.history.scope.active || c.history.nextScope == math.MaxUint64 {
		c.mu.Unlock()
		return nil, editdoc.ErrHistoryAdmissionBusy
	}
	c.history.nextScope++
	request := &historyPreparation{id: c.history.nextScope, generation: generation, binding: b, doc: historyPointer(d), done: ctx.Done(), ready: make(chan struct{})}
	if !c.history.ownerBusy && (c.renderer == nil || c.history.quoteValid && c.history.quoteEpoch == c.history.ownerEpoch) {
		c.history.lease = request
		close(request.ready)
	} else {
		c.history.pending = request
	}
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		c.mu.Lock()
		if c.history.pending == request {
			c.history.pending = nil
		}
		if c.history.lease == request {
			c.history.lease = nil
			c.wakeHistoryOwnerLocked()
		}
		c.mu.Unlock()
		return nil, ctx.Err()
	case <-request.ready:
		return request, request.err
	}
}

func historyRequestIdentity(cmd Command) (editdoc.HistoryBudgetMutation, string, uint64) {
	switch cmd.Action {
	case "edit", "region.edit", "camera.edit", "unit.edit", "terrain.palette", "terrain.global", "shadow.bake":
		return editdoc.HistoryBudgetApply, "", 0
	case "special.edit":
		return editdoc.HistoryBudgetSpecial, "", 0
	case "undo":
		return editdoc.HistoryBudgetUndo, "", 0
	case "redo":
		return editdoc.HistoryBudgetRedo, "", 0
	case "brush.begin":
		return editdoc.HistoryBudgetBegin, cmd.BrushBegin.StrokeID, 0
	case "brush.stamp":
		return editdoc.HistoryBudgetStamp, cmd.BrushStamp.StrokeID, cmd.BrushStamp.Sequence
	case "brush.end":
		return editdoc.HistoryBudgetEnd, cmd.BrushEnd.StrokeID, cmd.BrushEnd.LastSequence
	}
	return 0, "", 0
}

func (c *Controller) beginHistoryAttempt(item work, d *editdoc.Document, p *sceneimport.Prepared) (*historyAdmissionScope, error) {
	if err := item.ctx.Err(); err != nil {
		return nil, err
	}
	b, err := c.ensureHistoryBinding(d, p, item.generation)
	if err != nil {
		return nil, err
	}
	lease, err := c.prepareHistoryOwner(item.ctx, b, d, item.generation)
	if err != nil {
		return nil, err
	}
	snapshot, err := d.ReadHistoryBudgetSnapshot(b.docID)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil || c.closed || c.doc != d || c.history.binding != b || c.history.scope.active {
		if c.history.lease == lease && lease != nil {
			c.history.lease = nil
			c.wakeHistoryOwnerLocked()
		}
		if err == nil {
			err = editdoc.ErrRevisionConflict
		}
		return nil, err
	}
	mutation, stroke, sequence := historyRequestIdentity(item.command)
	job := c.jobs[item.job]
	if !b.guaranteed {
		if c.history.nextScope == math.MaxUint64 {
			return nil, editdoc.ErrHistoryBudget
		}
		c.history.nextScope++
	}
	c.history.scope = historyAdmissionScope{active: true, guaranteed: b.guaranteed, id: c.history.nextScope, generation: item.generation, jobOrder: job.order, job: item.job, command: item.command.ID, stroke: stroke, sequence: sequence, requestCAS: item.command.ExpectedRevision, mutation: mutation, binding: b, doc: historyPointer(d), done: item.ctx.Done(), before: snapshot, highWater: snapshot.HistoryManagedBytes}
	c.terrainBudget.documentOwned, c.history.observed = snapshot.Costs.DocumentOwnedBytes, snapshot
	return &c.history.scope, nil
}

func (c *Controller) captureHistoryStateLocked(out *historyNonHState) error {
	if len(c.renderTail) > maxRenderTail {
		return editdoc.ErrHistoryBudget
	}
	b := &c.terrainBudget
	*out = historyNonHState{binding: historyPointer(c.history.binding), doc: historyPointer(c.doc), generation: c.generation, scene: c.scene, mirror: c.mirrorRevision, accepted: c.terrainAcceptedOrder, queued: c.terrainQueuedOrder, closed: c.closed, loading: c.loading, ownerBusy: c.history.ownerBusy, quoteValid: c.history.quoteValid, ownerEpoch: c.history.ownerEpoch, quoteEpoch: c.history.quoteEpoch, lease: historyPointer(c.history.lease), reserved: c.renderReserved, documentOwned: b.documentOwned, documentNative: historyPointer(b.documentNative), documentCatalog: historyPointer(b.documentCatalog), baseRoot: historyRootValue(b.baseRoot), cpRoot: historyRootValue(b.cpRoot), cpRetained: b.cpRetained, owner: b.owner, clockOwned: b.clockOwned, clockFixed: b.clockFixed, rootOwned: b.rootOwned, rootUpper: b.rootUpper, rootCache: b.rootCache, rootCacheN: b.rootCacheN, tailN: len(c.renderTail)}
	for i, credit := range b.work {
		if credit == nil {
			continue
		}
		v := &out.work[i]
		v.id, v.bytes, v.rootCount, v.retiredN, v.holders = historyPointer(credit), credit.bytes, credit.rootCount, credit.retiredN, credit.holders
		v.committed, v.checkpoint, v.nextRoot, v.nextOwner, v.cpRoot, v.cpRetained = credit.committed, credit.checkpoint, historyRootValue(credit.nextRoot), credit.nextOwner, historyRootValue(credit.cpRoot), credit.cpRetained
		for j := range credit.roots {
			v.roots[j] = historyRootValue(credit.roots[j])
		}
		for j := range credit.retired {
			v.retired[j] = historyTailValue(credit.retired[j])
		}
	}
	for i, tail := range c.renderTail {
		out.tail[i] = historyTailValue(tail)
	}
	p := c.prepared
	if p != nil {
		v := &out.resident
		v.prepared, v.cliffs, v.materials = historyPointer(p), historyPointer(p.Cliffs), historyPointer(p.Scene.TerrainMaterials)
		v.caps = [7]int{cap(p.GroundBytes), cap(p.Scene.Terrain.Points), cap(p.Terrain.GroundIDs), cap(p.Scene.Terrain.GroundTiles), cap(p.Scene.Objects), cap(p.Terrain.Points), 0}
		v.pointsLen, v.groundLen, v.placements = len(p.Terrain.Points), len(p.GroundBytes), len(p.Placements)
		v.alias = len(p.Terrain.Points) == 0 || len(p.GroundBytes) != 0 && unsafe.SliceData(p.Terrain.Points) == unsafe.SliceData(p.GroundBytes)
		if p.Scene.TerrainMaterials != nil {
			v.caps[6] = cap(p.Scene.TerrainMaterials.GroundIDs)
		}
		if p.Cliffs != nil {
			v.surfaceIndex, v.topology = p.Cliffs.SurfaceIndexBytes, historyPointer(p.Cliffs.Topology)
			if p.Cliffs.Topology != nil {
				v.catalog = historyPointer(p.Cliffs.Topology.Catalog)
			}
		}
		v.roots = historyRootValue(terrainPreparedRoot(p))
	}
	return nil
}

// Begin的私有前缀准备完成后再冻结，原prefix信用保持到actual归账之后。
func (c *Controller) sealHistoryAttempt(scope *historyAdmissionScope) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if scope == nil || !scope.active || scope != &c.history.scope || c.history.binding != scope.binding {
		return editdoc.ErrRevisionConflict
	}
	if len(c.jobs) > historyJobLimit {
		return editdoc.ErrHistoryBudget
	}
	if scope.guaranteed {
		var err error
		scope.baseline, err = c.terrainInstanceBytesLocked(c.renderReserved, 0)
		if err != nil {
			return err
		}
		if err = c.captureHistoryStateLocked(&scope.vector); err != nil {
			return err
		}
	}
	scope.jobN = 0
	for id, job := range c.jobs {
		scope.jobs[scope.jobN] = historyJobKey{id, job.order, job.generation, historyDeltaValue(job.Delta)}
		scope.jobN++
	}
	scope.sealed = true
	return nil
}

func (c *Controller) historyVectorMatchesLocked(scope *historyAdmissionScope) bool {
	if !scope.guaranteed {
		return true
	}
	if c.captureHistoryStateLocked(&c.history.compare) != nil || c.history.compare != scope.vector || len(c.jobs) != scope.jobN {
		return false
	}
	for i := 0; i < scope.jobN; i++ {
		v := scope.jobs[i]
		job, ok := c.jobs[v.id]
		if !ok || job.order != v.order || job.generation != v.generation || historyDeltaValue(job.Delta) != v.delta {
			return false
		}
	}
	return true
}

// admissionSpinLimit：admit在Doc锁内等c.mu的上限。owner在owner窗口外持c.mu都不取Doc锁，
// 梦之神域实测这类持锁均不足1ms；超限仍报准入忙，由外层按historyAdmissionWait整笔重试。
const admissionSpinLimit = 5 * time.Millisecond

// tryLockForAdmission只用TryLock，不阻塞等c.mu：持c.mu者若在等Doc锁（HTTP读），超限后放弃，
// 由调用方退出Doc锁解开，不形成死锁。
func (c *Controller) tryLockForAdmission() bool {
	if c.mu.TryLock() {
		return true
	}
	started := time.Now()
	for time.Since(started) < admissionSpinLimit {
		runtime.Gosched()
		if c.mu.TryLock() {
			return true
		}
	}
	return false
}

func (c *Controller) admitHistory(binding *historyBudgetBinding, q editdoc.HistoryBudgetQuote) error {
	if !c.tryLockForAdmission() {
		return editdoc.ErrHistoryAdmissionBusy
	}
	defer c.mu.Unlock()
	s := &c.history.scope
	if c.closed {
		return editdoc.ErrClosed
	}
	if !s.active || !s.sealed || s.binding != binding || c.history.binding != binding || c.generation != s.generation || historyPointer(c.doc) != s.doc || q.DocID != binding.docID || q.CommandID != s.command || q.StrokeID != s.stroke || q.Sequence != s.sequence || q.Mutation != s.mutation {
		return editdoc.ErrRevisionConflict
	}
	if s.guaranteed && (c.history.lease == nil || c.history.lease.binding != binding || c.history.lease.doc != s.doc || c.history.ownerBusy) {
		return editdoc.ErrHistoryAdmissionBusy
	}
	select {
	case <-s.done:
		return context.Canceled
	default:
	}
	if !c.historyVectorMatchesLocked(s) {
		return editdoc.ErrHistoryAdmissionBusy
	}
	job, exists := c.jobs[s.job]
	if !exists || job.order != s.jobOrder || job.generation != s.generation || q.BaseRevision != s.before.Revision || q.BaseRevision != s.requestCAS {
		return editdoc.ErrRevisionConflict
	}
	if q.BeforeHistoryEpoch != s.before.HistoryEpoch || q.Before != s.before.Costs || q.HBefore != s.before.HistoryManagedBytes || q.EndLeaseBefore != s.before.HistoryTransferLeaseBytes || q.WorkspaceCeilingBytes != binding.ceiling {
		return editdoc.ErrRevisionConflict
	}
	if q.Ordinal == 0 || q.Ordinal <= s.ordinal || q.Ordinal > binding.ceiling+1 || q.HPeakAbsolute < s.highWater || q.HPeakAbsolute > binding.ceiling || q.HBefore > q.Before.DocumentOwnedBytes || q.HAfter > q.After.DocumentOwnedBytes || q.EndLeaseBefore > q.HBefore || q.EndLeaseAfter > q.HAfter || s.finalSeen {
		return editdoc.ErrHistoryBudget
	}
	if q.Phase == editdoc.HistoryBudgetGrowth {
		if q.HPeakAbsolute == s.highWater {
			return editdoc.ErrHistoryBudget
		}
	} else if q.Phase != editdoc.HistoryBudgetFinal {
		return editdoc.ErrInvalidEdit
	}
	if q.Phase == editdoc.HistoryBudgetFinal && (s.before.HistoryEpoch == math.MaxUint64 || q.AfterHistoryEpoch != s.before.HistoryEpoch+1) {
		return editdoc.ErrHistoryBudget
	}
	credit := q.HPeakAbsolute - q.HBefore
	if s.guaranteed {
		if credit > cliff.InstanceBudgetBytes || s.baseline > cliff.InstanceBudgetBytes-credit {
			return editdoc.ErrHistoryBudget
		}
		if q.Phase == editdoc.HistoryBudgetFinal {
			before := q.Before.DocumentOwnedBytes - q.HBefore
			after := q.After.DocumentOwnedBytes - q.HAfter
			if after > before {
				growth := after - before
				// 原kernel局部门与本job候选信用持续持有；不能挪CP或B Peak补H。
				if c.renderReserved == 0 || growth > terrainCandidateBytes || growth > cliff.InstanceBudgetBytes-s.baseline-credit {
					return editdoc.ErrHistoryBudget
				}
			}
		}
	}
	s.credit, s.highWater, s.ordinal = credit, q.HPeakAbsolute, q.Ordinal
	if q.Phase == editdoc.HistoryBudgetFinal {
		s.finalSeen, s.final = true, q
	}
	return nil
}

func (c *Controller) finishHistoryAttempt(scope *historyAdmissionScope, d *editdoc.Document) error {
	if scope == nil {
		return nil
	}
	actual, err := d.ReadHistoryBudgetSnapshot(scope.binding.docID)
	c.mu.Lock()
	defer c.mu.Unlock()
	if scope != &c.history.scope || !scope.active || c.history.binding != scope.binding || historyPointer(c.doc) != scope.doc {
		return editdoc.ErrRevisionConflict
	}
	if err == nil {
		c.terrainBudget.documentOwned, c.history.observed = actual.Costs.DocumentOwnedBytes, actual
	} else {
		// 合规作者路径不会触发；保住已持上界和作者，不把未知实际量记成零。
		upper, e := terrainMemoryBytes(terrainMemoryPart{1, scope.before.Costs.DocumentOwnedBytes}, terrainMemoryPart{1, scope.credit})
		if e != nil {
			upper = math.MaxUint64
		}
		c.terrainBudget.documentOwned = upper
		c.renderBlocked = true
	}
	scope.credit, scope.active = 0, false
	if lease := c.history.lease; lease != nil && lease.binding == scope.binding && lease.doc == scope.doc {
		c.history.lease = nil
	}
	c.wakeHistoryOwnerLocked()
	return err
}

// historyAdmissionWait：准入忙时宿主整笔重试的总时限，兜底admissionSpinLimit内仍等不到c.mu或
// 向量已变的情形；每次整笔重试比不撞多等约一个owner窗口（梦之神域实测中位0.2–0.3s）。
const historyAdmissionWait = 5 * time.Second

func waitHistoryRetry(ctx context.Context, attempt int) error {
	delay := time.Millisecond
	if attempt == 1 {
		delay = 4 * time.Millisecond
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func historyAttemptError(author, cleanup error) error {
	if cleanup != nil {
		return fmt.Errorf("历史实际归账失败：%w", errors.Join(author, cleanup))
	}
	return author
}
