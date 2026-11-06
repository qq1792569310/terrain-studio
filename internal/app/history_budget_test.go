package app

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 只声明独立ABI库存，不调用产品history计量函数反填金值。
// 与editdoc.historyEntry同布局：R25 composite、R93 metadata、terrain.palette palette三个指针与shadow.bake的shadow切片即使普通DOO为nil也计入，64位固定头224B。
type r24HistoryEntryReference struct {
	metadata       unsafe.Pointer
	composite      unsafe.Pointer
	special        unsafe.Pointer
	native         []byte
	waterOrigin    uint8
	added, removed []editdoc.Handle
	points         []editdoc.TerrainPointChange
	updated        []editdoc.PlacementChange
	events         []editdoc.PlacementEvent
	cost           int64
	source         uint8
	palette        unsafe.Pointer
	shadow         []byte
}

func r24SingleAddHistoryReference(t *testing.T) uint64 {
	t.Helper()
	n := uint64(unsafe.Sizeof(r24HistoryEntryReference{})) + uint64(unsafe.Sizeof(editdoc.Handle{})) + uint64(unsafe.Sizeof(editdoc.PlacementEvent{}))
	if unsafe.Sizeof(uintptr(0)) == 8 && n != 244 {
		t.Fatal("64位独立目录224+Handle8+event12的声明发生变化", n)
	}
	return n
}

type r24PolicyWrapper func(editdoc.HistoryBudgetQuote, func() error) error

func r24HistoryController(t *testing.T, full bool, wrapper r24PolicyWrapper, ordinary ...bool) (*Controller, *editdoc.Document, *sceneimport.Prepared, context.CancelFunc) {
	t.Helper()
	var p *sceneimport.Prepared
	var d *editdoc.Document
	if full {
		p, d = r10AppFixtureKind(t, false, true)
	} else {
		p, d = r10AppFixture(t)
	}
	if p.RampReady() != full {
		t.Fatal("夹具保证域不符合明示选择", full)
	}
	if len(ordinary) != 0 && ordinary[0] {
		// 旧夹具已完成一次冷绑定；新Doc必须在首次Bind前给齐R240明确none资格。
		original := d
		profile := r24OrdinaryProfile(p)
		var err error
		d, err = editdoc.Open(original.State().SourcePath, editdoc.OpenOptions{DocumentID: p.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &p.Rules, Random: r8AppProcess(t), TerrainPolicy: func(editdoc.TerrainIntent) error { return nil }, PlacementPolicy: r24OrdinaryPlacementPolicy(profile)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = d.Close() })
		rules := p.PathingRules
		rules.ID = "r24-history-doo-pathing"
		rules.Placements = append([]editdoc.PlacementPathingRule(nil), rules.Placements...)
		rules.Placements = append(rules.Placements, editdoc.PlacementPathingRule{TypeID: [4]byte{'R', '2', '4', '0'}, Variation: 0, Kind: "doodad", Alive: nil})
		if err = d.BindPathingRules(rules); err != nil {
			t.Fatal("R240完整寻路资格未通过真实冷绑定", err)
		}
		p.PathingRules = rules
		if full {
			if err = bindPreparedTerrain(d, p); err != nil {
				t.Fatal(err)
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &Controller{ctx: ctx, cancel: cancel, doc: d, prepared: p, generation: 1, mirrorRevision: d.State().Revision, lifecycle: HostActive, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}, renderWake: make(chan struct{})}
	if p.Cliffs != nil && p.Cliffs.State != nil {
		c.terrainQueuedOrder = p.Cliffs.State.ScheduleInfo().Order
		c.terrainAcceptedOrder = c.terrainQueuedOrder
	}
	snapshot, err := d.ReadHistoryBudgetSnapshot(d.State().DocID)
	if err != nil {
		t.Fatal(err)
	}
	b := &historyBudgetBinding{id: 1, generation: 1, docID: snapshot.DocID, ceiling: ^uint64(0) - 1, guaranteed: full, initial: snapshot}
	if full {
		b.ceiling = cliff.InstanceBudgetBytes
	}
	c.history.nextBinding, c.history.binding, c.history.observed = 1, b, snapshot
	if err = d.BindHistoryBudgetPolicy(b.docID, snapshot.Revision, b.ceiling, func(q editdoc.HistoryBudgetQuote) error {
		actual := func() error { return c.admitHistory(b, q) }
		if wrapper != nil {
			return wrapper(q, actual)
		}
		return actual()
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cancel)
	return c, d, p, cancel
}

func r24StartHistoryWorker(t *testing.T, c *Controller) {
	t.Helper()
	go c.worker()
	t.Cleanup(func() {
		c.cancel()
		select {
		case <-c.done:
		case <-time.After(5 * time.Second):
			t.Error("真实worker没有在取消后退出")
		}
	})
}

func r24AwaitJob(t *testing.T, c *Controller, id string) Job {
	t.Helper()
	// 准入忙时宿主最多等historyAdmissionWait再报失败。
	deadline := time.Now().Add(historyAdmissionWait + 5*time.Second)
	for time.Now().Before(deadline) {
		job, ok := c.Job(id)
		if ok && job.Status != "queued" && job.Status != "running" {
			return job
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("真实worker没有完成预声明的作者阶段", id)
	return Job{}
}

func r24Submit(t *testing.T, c *Controller, cmd Command) Job {
	t.Helper()
	job, err := c.Submit(cmd)
	if err != nil {
		t.Fatal(err)
	}
	return r24AwaitJob(t, c, job.ID)
}

// 受信测试直接给真实FIFO一条独立ctx，不向产品添加取消或故障钩子。
func r24EnqueueContext(c *Controller, cmd Command, ctx context.Context) Job {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextJob++
	j := Job{ID: NewID(), CommandID: cmd.ID, Action: cmd.Action, Status: "queued", order: c.nextJob, generation: c.generation}
	c.jobs[j.ID] = j
	c.jobOrder = append(c.jobOrder, j.ID)
	c.queue <- work{job: j.ID, command: cmd, generation: c.generation, ctx: ctx}
	return j
}

func r24Snapshot(t *testing.T, d *editdoc.Document) editdoc.HistoryBudgetSnapshot {
	t.Helper()
	s, err := d.ReadHistoryBudgetSnapshot(d.State().DocID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func r24CheckActualSettlement(t *testing.T, c *Controller, d *editdoc.Document) {
	t.Helper()
	s := r24Snapshot(t, d)
	c.mu.RLock()
	active, credit, lease, observed, owned := c.history.scope.active, c.history.scope.credit, c.history.lease, c.history.observed, c.terrainBudget.documentOwned
	c.mu.RUnlock()
	if active || credit != 0 || lease != nil || observed != s || owned != s.Costs.DocumentOwnedBytes {
		t.Fatal("Doc实际D/H没有在发布Job前原子接棒", active, credit, lease != nil, observed, s, owned)
	}
}

func r24DOOAdd(d *editdoc.Document, id string) Command {
	return Command{ID: id, Action: "edit", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, Edit: editdoc.Edit{Add: []editdoc.PlacementSpec{{TypeID: [4]byte{'R', '2', '4', '0'}, Scale: [3]float32{1, 1, 1}, Flags: 2, Life: 100}}}}
}

func r24OrdinaryProfile(p *sceneimport.Prepared) sceneimport.Profile {
	// 受信CPU作者资格；不声称此夹具已做模型GPU准备。
	profile := sceneimport.Profile{TypeID: [4]byte{'R', '2', '4', '0'}, Kind: "doodad", Ready: true, Editable: true, Flags: 2, Life: 100, PathingKnown: true, PathingPrepared: true, ShadowKnown: true, ShadowPrepared: true, WalkableKnown: true}
	p.Profiles = append(p.Profiles, profile)
	return profile
}

func r24OrdinaryPlacementPolicy(profile sceneimport.Profile) editdoc.PlacementPolicy {
	// 冻结明确none的CPU能力；沿真实CheckPlacement的前后态、键、Editable和Life规则裁决。
	return func(intent editdoc.PlacementIntent) error {
		if !profile.Ready || !profile.Editable || !profile.PathingKnown || !profile.ShadowKnown || profile.Pathing != "" || profile.Shadow != "" || profile.ConsumerReason != "" || !intent.BeforePresent && !intent.AfterPresent {
			return fmt.Errorf("%w：R240受信CPU资格或对象意图无效", editdoc.ErrUnsupported)
		}
		for _, candidate := range []struct {
			present bool
			value   editdoc.Placement
		}{{intent.BeforePresent, intent.Before}, {intent.AfterPresent, intent.After}} {
			if candidate.present && (candidate.value.TypeID != profile.TypeID || candidate.value.Variation != profile.Variation || candidate.value.Life == 0) {
				return fmt.Errorf("%w：R240能力策略拒绝未知键或死亡对象", editdoc.ErrUnsupported)
			}
		}
		return nil
	}
}

func r24HeightBegin(d *editdoc.Document, p *sceneimport.Prepared, id, stroke string) Command {
	return Command{ID: id, Action: "brush.begin", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushBegin: &editdoc.BrushBegin{StrokeID: stroke, RulesID: p.Rules.ID, Tool: "raise", Shape: editdoc.BrushCircle, Size: 1}}
}

func TestR24ControllerHistoryStorageLedgerAndCreditBoundary(t *testing.T) {
	t.Run("legacy真实DOO无Plan及旧CAS重放", func(t *testing.T) {
		var callbacks, plans atomic.Int32
		c, d, _, _ := r24HistoryController(t, false, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
			callbacks.Add(1)
			if q.HasTerrainPlan {
				plans.Add(1)
			}
			return actual()
		}, true)
		before := r24Snapshot(t, d)
		if before.HistoryManagedBytes != 0 || c.history.binding.ceiling != ^uint64(0)-1 {
			t.Fatal("新legacy夹具必须无历史且只用自然checked计量域")
		}
		r24StartHistoryWorker(t, c)
		cmd := r24DOOAdd(d, "r24-doo-add")
		added := r24Submit(t, c, cmd)
		if added.Status == "failed" || added.Delta == nil || len(added.Delta.Added) != 1 || added.TerrainRuntime != nil || plans.Load() != 0 || callbacks.Load() == 0 {
			t.Fatal("普通DOO未走真实无Plan history hook", added, callbacks.Load(), plans.Load())
		}
		expected := r24SingleAddHistoryReference(t)
		stored := r24Snapshot(t, d)
		if stored.HistoryManagedBytes != expected || stored.HistoryTransferLeaseBytes != 0 || stored.HistoryEpoch != before.HistoryEpoch+1 {
			t.Fatal("独立244B库存或无lease/epoch合同错误", stored, expected)
		}
		if stored.Costs.DocumentOwnedBytes < before.Costs.DocumentOwnedBytes || stored.Costs.DocumentOwnedBytes-before.Costs.DocumentOwnedBytes != expected {
			t.Fatal("纯DOO的D增量不等独立244B库存，可能未入账或重复收费", before.Costs.DocumentOwnedBytes, stored.Costs.DocumentOwnedBytes, expected)
		}
		r24CheckActualSettlement(t, c, d)
		quota := d.State().HistoryBytes
		for _, action := range []string{"undo", "redo"} {
			j := r24Submit(t, c, Command{ID: "r24-doo-" + action, Action: action, DocID: cmd.DocID, ExpectedRevision: d.State().Revision})
			after := r24Snapshot(t, d)
			if j.Status == "failed" || after.HistoryManagedBytes != expected || after.Costs.DocumentOwnedBytes != stored.Costs.DocumentOwnedBytes || d.State().HistoryBytes != quota {
				t.Fatal("cursor移动被当存储/旧quota退款", action, j)
			}
		}
		beforeReplay, beforeCallbacks := r24Snapshot(t, d), callbacks.Load()
		replayed := r24Submit(t, c, cmd)
		if replayed.Status == "failed" || !replayed.Replayed || callbacks.Load() != beforeCallbacks || r24Snapshot(t, d) != beforeReplay {
			t.Fatal("H wrapper提前按旧CAS拒绝memo或重抽/重装", replayed, callbacks.Load(), beforeCallbacks)
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("合格域小H在作者前拒绝而不真配512MiB", func(t *testing.T) {
		var calls atomic.Int32
		c, d, _, _ := r24HistoryController(t, true, func(q editdoc.HistoryBudgetQuote, actual func() error) error { calls.Add(1); return actual() }, true)
		cmd := r24DOOAdd(d, "r24-doo-budget-denied")
		queued, err := c.Submit(cmd)
		if err != nil {
			t.Fatal(err)
		}
		c.mu.Lock()
		err = c.refreshTerrainDocumentLocked()
		base, budgetErr := c.terrainInstanceBytesLocked(0, 0)
		c.mu.Unlock()
		if err != nil || budgetErr != nil {
			t.Fatal(err, budgetErr)
		}
		knownH := r24SingleAddHistoryReference(t)
		if base+terrainCandidateBytes+knownH >= cliff.InstanceBudgetBytes {
			t.Fatal("小夹具没有独立阈值空间")
		}
		credit, err := c.acquireTerrainWorkspace(cliff.InstanceBudgetBytes - base - terrainCandidateBytes - (knownH - 1))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(credit.release)
		before, beforeState := r24Snapshot(t, d), d.State()
		r24StartHistoryWorker(t, c)
		failed := r24AwaitJob(t, c, queued.ID)
		if failed.Status != "failed" || !strings.Contains(failed.Error, editdoc.ErrHistoryBudget.Error()) || calls.Load() != 1 || d.State() != beforeState || r24Snapshot(t, d) != before || !failed.AuthorCommittedUTC.IsZero() {
			t.Fatal("漏H阈值没有在作者/成功memo之前拒绝", failed, calls.Load())
		}
		c.mu.RLock()
		reserved, tail := c.renderReserved, len(c.renderTail)
		c.mu.RUnlock()
		if reserved != 0 || tail != 0 {
			t.Fatal("拒绝attempt重复占槽或排了已提交尾", reserved, tail)
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("BeginEnd真实D移交不撤其它Peak", func(t *testing.T) {
		c, d, p, _ := r24HistoryController(t, true, nil)
		quote, err := render.QuoteColdTerrainRecovery(p.Scene)
		if err != nil {
			t.Fatal(err)
		}
		other, err := c.acquireTerrainWorkspace(quote.RecoveryPeakBytes, terrainPreparedRoot(p))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(other.release)
		c.checkpointTerrainCredit(other, terrainPreparedRoot(p), quote.RecoveryRetainedBytes)
		r24StartHistoryWorker(t, c)
		begin := r24Submit(t, c, r24HeightBegin(d, p, "r24-empty-begin", "r24-empty"))
		if begin.Status == "failed" {
			t.Fatal(begin)
		}
		active := r24Snapshot(t, d)
		if active.HistoryManagedBytes == 0 {
			t.Fatal("真实活动stroke未计H")
		}
		end := r24Submit(t, c, Command{ID: "r24-empty-end", Action: "brush.end", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushEnd: &editdoc.BrushEnd{StrokeID: "r24-empty"}})
		if end.Status == "failed" || d.State().ActiveStrokeID != "" {
			t.Fatal(end)
		}
		r24CheckActualSettlement(t, c, d)
		c.mu.RLock()
		held, cp, reserved := false, c.terrainBudget.cpRetained, c.renderReserved
		for _, v := range c.terrainBudget.work {
			held = held || v == other
		}
		bytes := other.bytes
		c.mu.RUnlock()
		if !held || bytes != quote.RecoveryPeakBytes || cp != 0 || reserved != 0 {
			t.Fatal("H finally提前退CP/work Peak或BeginEnd新增槽", held, bytes, cp, reserved)
		}
	})
}

// 竞争方持c.mu等真实Doc读；回调必须TryLock返回，Doc解锁后两方才能继续。
func r24BusyWithDocReader(c *Controller, d *editdoc.Document, docID string, actual func() error, readers chan<- struct{}) error {
	held := make(chan struct{})
	go func() {
		c.mu.Lock()
		close(held)
		_, _ = d.ReadHistoryBudgetSnapshot(docID)
		c.mu.Unlock()
		readers <- struct{}{}
	}()
	<-held
	return actual()
}

func TestR24ControllerHistoryAdmissionBusyRetryAndEndRecovery(t *testing.T) {
	t.Run("真实锁反转一次Busy后仅一次发布", func(t *testing.T) {
		var c *Controller
		var d *editdoc.Document
		var attempts atomic.Int32
		readers := make(chan struct{}, 3)
		c, d, p, _ := r24HistoryController(t, false, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
			if q.Ordinal == 1 && attempts.Add(1) == 1 {
				return r24BusyWithDocReader(c, d, q.DocID, actual, readers)
			}
			return actual()
		})
		r24StartHistoryWorker(t, c)
		job := r24Submit(t, c, r24HeightBegin(d, p, "r24-one-busy", "r24-one"))
		if job.Status != "completed" || attempts.Load() != 2 || d.State().ActiveStrokeID != "r24-one" || job.Replayed {
			t.Fatal("有界Busy重试/无成功memo/单次发布错误", job, attempts.Load())
		}
		select {
		case <-readers:
		case <-time.After(time.Second):
			t.Fatal("持c.mu的真实Doc读没有在TryLock abort后完成")
		}
		if len(c.events) != 0 || c.renderReserved != 0 {
			t.Fatal("Begin重试排了中间尾或占槽")
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("End等满准入时限仍忙则失败，保已提交stroke且同ID可重试", func(t *testing.T) {
		var c *Controller
		var d *editdoc.Document
		var ends, stamps, badSlots atomic.Int32
		var persist atomic.Bool
		persist.Store(true)
		readers := make(chan struct{}, 4)
		c, d, p, _ := r24HistoryController(t, false, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
			if q.CommandID == "r24-stroke-stamp" && q.Ordinal == 1 {
				c.mu.RLock()
				reserved := c.renderReserved
				c.mu.RUnlock()
				if reserved != 1 {
					badSlots.Add(1)
				}
				if stamps.Add(1) == 1 {
					return r24BusyWithDocReader(c, d, q.DocID, actual, readers)
				}
			}
			if q.CommandID == "r24-end-retry" && q.Ordinal == 1 {
				// 前三次走真实锁反转，之后持续忙到宿主时限用尽。
				if ends.Add(1) <= 3 {
					return r24BusyWithDocReader(c, d, q.DocID, actual, readers)
				}
				if persist.Load() {
					return editdoc.ErrHistoryAdmissionBusy
				}
			}
			return actual()
		})
		r24StartHistoryWorker(t, c)
		if j := r24Submit(t, c, r24HeightBegin(d, p, "r24-stroke-begin", "r24-stroke")); j.Status == "failed" {
			t.Fatal(j)
		}
		stamp := r24Submit(t, c, Command{ID: "r24-stroke-stamp", Action: "brush.stamp", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushStamp: &editdoc.BrushStamp{StrokeID: "r24-stroke", Sequence: 1, World: [2]float64{32, 32}}})
		if stamp.Status == "failed" || d.State().StrokeSequence != 1 || stamps.Load() != 2 || badSlots.Load() != 0 {
			t.Fatal(stamp)
		}
		before, beforeState := r24Snapshot(t, d), d.State()
		c.mu.RLock()
		beforeTail := len(c.renderTail)
		c.mu.RUnlock()
		cmd := Command{ID: "r24-end-retry", Action: "brush.end", DocID: before.DocID, ExpectedRevision: before.Revision, BrushEnd: &editdoc.BrushEnd{StrokeID: "r24-stroke", LastSequence: 1}}
		started := time.Now()
		failed := r24Submit(t, c, cmd)
		waited := time.Since(started)
		if failed.Status != "failed" || ends.Load() <= 3 || waited < historyAdmissionWait || d.State() != beforeState || r24Snapshot(t, d) != before || !failed.AuthorCommittedUTC.IsZero() {
			t.Fatal("End等满准入时限后损坏已发表笔画/lease/memo", failed, ends.Load(), waited)
		}
		failedEnds := ends.Load()
		persist.Store(false)
		for i := 0; i < 4; i++ {
			select {
			case <-readers:
			case <-time.After(time.Second):
				t.Fatal("End竞争读未完成")
			}
		}
		completed := r24Submit(t, c, cmd)
		if completed.Status == "failed" || completed.Replayed || d.State().ActiveStrokeID != "" || ends.Load() != failedEnds+1 || r24Snapshot(t, d).HistoryTransferLeaseBytes != 0 {
			t.Fatal("原失败ID不能合法结束原stroke或重复记历史", completed, ends.Load())
		}
		c.mu.RLock()
		tail, reserved := len(c.renderTail), c.renderReserved
		c.mu.RUnlock()
		if tail != beforeTail || reserved != 0 {
			t.Fatal("End重试产生了额外render槽/尾", tail, beforeTail, reserved)
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("End单job取消保笔画并可原ID继续", func(t *testing.T) {
		var c *Controller
		var d *editdoc.Document
		var cancelJob context.CancelFunc
		var attempts atomic.Int32
		readers := make(chan struct{}, 1)
		c, d, p, _ := r24HistoryController(t, false, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
			if q.CommandID == "r24-cancel-end" && q.Ordinal == 1 && attempts.Add(1) == 1 {
				err := r24BusyWithDocReader(c, d, q.DocID, actual, readers)
				cancelJob()
				return err
			}
			return actual()
		})
		r24StartHistoryWorker(t, c)
		if j := r24Submit(t, c, r24HeightBegin(d, p, "r24-cancel-end-begin", "r24-cancel-end-stroke")); j.Status == "failed" {
			t.Fatal(j)
		}
		if j := r24Submit(t, c, Command{ID: "r24-cancel-end-stamp", Action: "brush.stamp", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushStamp: &editdoc.BrushStamp{StrokeID: "r24-cancel-end-stroke", Sequence: 1, World: [2]float64{32, 32}}}); j.Status == "failed" {
			t.Fatal(j)
		}
		before, beforeState := r24Snapshot(t, d), d.State()
		cmd := Command{ID: "r24-cancel-end", Action: "brush.end", DocID: before.DocID, ExpectedRevision: before.Revision, BrushEnd: &editdoc.BrushEnd{StrokeID: "r24-cancel-end-stroke", LastSequence: 1}}
		var jobCtx context.Context
		jobCtx, cancelJob = context.WithCancel(c.ctx)
		defer cancelJob()
		queued := r24EnqueueContext(c, cmd, jobCtx)
		failed := r24AwaitJob(t, c, queued.ID)
		if failed.Status != "failed" || !strings.Contains(failed.Error, context.Canceled.Error()) || attempts.Load() != 1 || d.State() != beforeState || r24Snapshot(t, d) != before {
			t.Fatal("取消结束命令损坏已提交笔画", failed, attempts.Load())
		}
		continued := r24Submit(t, c, cmd)
		if continued.Status == "failed" || continued.Replayed || d.State().ActiveStrokeID != "" || attempts.Load() != 2 {
			t.Fatal("取消后原ID不能合法继续End", continued, attempts.Load())
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("取消中止退避且非Busy不重试", func(t *testing.T) {
		for _, cancelled := range []bool{false, true} {
			t.Run(map[bool]string{false: "业务预算拒绝一次", true: "退避取消一次"}[cancelled], func(t *testing.T) {
				var c *Controller
				var d *editdoc.Document
				var cancel context.CancelFunc
				var calls atomic.Int32
				readers := make(chan struct{}, 1)
				c, d, p, cancel := r24HistoryController(t, false, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
					calls.Add(1)
					if !cancelled {
						return editdoc.ErrHistoryBudget
					}
					err := r24BusyWithDocReader(c, d, q.DocID, actual, readers)
					cancel()
					return err
				})
				before, beforeState := r24Snapshot(t, d), d.State()
				r24StartHistoryWorker(t, c)
				job := r24Submit(t, c, r24HeightBegin(d, p, "r24-cancel-or-error", "r24-cancel"))
				if job.Status != "failed" || calls.Load() != 1 || d.State() != beforeState || r24Snapshot(t, d) != before {
					t.Fatal("非Busy重试或取消有持久副作用", job, calls.Load())
				}
				r24CheckActualSettlement(t, c, d)
			})
		}
	})

	t.Run("非H基账改变只能Busy重备自身H不失效", func(t *testing.T) {
		var c *Controller
		var attempts, finals atomic.Int32
		c, d, p, _ := r24HistoryController(t, true, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
			if q.Ordinal == 1 && attempts.Add(1) == 1 {
				c.mu.Lock()
				// 只模拟C拥有量发布的一个字节，不冒真实clock资源分配测量。
				c.terrainBudget.clockOwned++
				c.mu.Unlock()
			}
			err := actual()
			if err == nil && q.Phase == editdoc.HistoryBudgetFinal {
				finals.Add(1)
			}
			return err
		})
		r24StartHistoryWorker(t, c)
		job := r24Submit(t, c, r24HeightBegin(d, p, "r24-vector", "r24-vector"))
		if job.Status != "completed" || attempts.Load() != 2 || finals.Load() != 1 {
			t.Fatal("过期非H基账被接受或H自身增量使后续Final过期", job, attempts.Load(), finals.Load())
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("owner按需handoff与Runtime无互等", func(t *testing.T) {
		c, d, _, _ := r24HistoryController(t, true, nil)
		logical, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = logical.Close() })
		c.runtime = logical
		c.jobs["manual"] = Job{ID: "manual", CommandID: "r24-owner-empty-undo", generation: 1, order: 1}
		item := work{job: "manual", generation: 1, ctx: c.ctx, command: Command{ID: "r24-owner-empty-undo", Action: "undo", DocID: d.State().DocID, ExpectedRevision: d.State().Revision}}
		owner, err := c.beginHistoryOwnerWindow(c.ctx)
		if err != nil {
			t.Fatal(err)
		}
		scopes := make(chan *historyAdmissionScope, 1)
		prepareErrors := make(chan error, 1)
		go func() { s, err := c.beginHistoryAttempt(item, d, c.prepared); scopes <- s; prepareErrors <- err }()
		deadline := time.Now().Add(time.Second)
		for {
			c.mu.RLock()
			pending := c.history.pending != nil
			c.mu.RUnlock()
			if pending {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("准备请求未在Runtime票外等待owner")
			}
			time.Sleep(time.Millisecond)
		}
		c.endHistoryOwnerWindow(owner)
		var scope *historyAdmissionScope
		select {
		case scope = <-scopes:
		case <-time.After(time.Second):
			t.Fatal("owner出口未交接准备lease")
		}
		if err = <-prepareErrors; err != nil {
			t.Fatal(err)
		}
		if err = c.sealHistoryAttempt(scope); err != nil {
			t.Fatal(err)
		}
		resumed := make(chan error, 1)
		go func() {
			token, e := c.beginHistoryOwnerWindow(c.ctx)
			if e == nil {
				e = c.runtime.run(c.ctx, func() error { return nil })
				c.endHistoryOwnerWindow(token)
			}
			resumed <- e
		}()
		select {
		case err = <-resumed:
			t.Fatal("owner越过活跃H lease，可能空present", err)
		case <-time.After(10 * time.Millisecond):
		}
		err = c.runtime.run(c.ctx, func() error {
			_, e := d.Undo(editdoc.Meta{CommandID: item.command.ID, ExpectedRevision: item.command.ExpectedRevision})
			return e
		})
		if err != nil {
			t.Fatal("owner等H时占有Process票造成互等", err)
		}
		if err = c.finishHistoryAttempt(scope, d); err != nil {
			t.Fatal(err)
		}
		select {
		case err = <-resumed:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(time.Second):
			t.Fatal("actual归账后owner没有恢复")
		}
		c.mu.RLock()
		quoteEpoch, ownerEpoch, valid := c.history.quoteEpoch, c.history.ownerEpoch, c.history.quoteValid
		c.mu.RUnlock()
		if quoteEpoch != owner || ownerEpoch <= quoteEpoch || valid {
			t.Fatal("无pending请求的新owner窗口也无条件刷新了报价", quoteEpoch, ownerEpoch, valid)
		}
		r24CheckActualSettlement(t, c, d)
	})
}
