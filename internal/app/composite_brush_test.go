package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 真实Native、水、Master和路径规则冷绑定；renderer=nil只验证作者与宿主合同。
func r25CompositeController(t *testing.T, wrapper r24PolicyWrapper) (*Controller, *editdoc.Document, *sceneimport.Prepared) {
	t.Helper()
	p, d := r14WaterAppFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	c := &Controller{ctx: ctx, cancel: cancel, doc: d, prepared: p, generation: 1, mirrorRevision: d.State().Revision, lifecycle: HostActive, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}, renderWake: make(chan struct{}), terrainQueuedOrder: p.Cliffs.State.ScheduleInfo().Order, terrainAcceptedOrder: p.Cliffs.State.ScheduleInfo().Order}
	snapshot := r24Snapshot(t, d)
	b := &historyBudgetBinding{id: 1, generation: 1, docID: snapshot.DocID, ceiling: cliff.InstanceBudgetBytes, guaranteed: true, initial: snapshot}
	c.history.nextBinding, c.history.binding, c.history.observed = 1, b, snapshot
	if err := d.BindHistoryBudgetPolicy(b.docID, snapshot.Revision, b.ceiling, func(q editdoc.HistoryBudgetQuote) error {
		actual := func() error { return c.admitHistory(b, q) }
		if wrapper != nil {
			return wrapper(q, actual)
		}
		return actual()
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cancel)
	return c, d, p
}

func r25CompositeBegin(d *editdoc.Document, p *sceneimport.Prepared, id string, body *editdoc.CompositeBrush) Command {
	return Command{ID: id + "-begin", Action: "brush.begin", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushBegin: &editdoc.BrushBegin{StrokeID: id, Tool: editdoc.BrushComposite, RulesID: p.Rules.ID, Shape: editdoc.BrushSquare, Size: 2, Composite: body}}
}

// 接到真实worker的事件后才读尾；author_committed本身不保证后续queueRenderDelta已执行。
func r25CompositeEvent(t *testing.T, c *Controller, cmd Command) (Job, editdoc.ChangeSet) {
	t.Helper()
	j := r24Submit(t, c, cmd)
	if j.Status == "failed" {
		t.Fatal(j.Error)
	}
	select {
	case e := <-c.events:
		if e.job != j.ID || e.delta == nil || e.delta.Terrain == nil {
			t.Fatal("事件与真实作者作业不同体", j, e.job)
		}
		return j, *e.delta
	case <-time.After(5 * time.Second):
		t.Fatal("作者未发布完整外层尾", j)
	}
	return Job{}, editdoc.ChangeSet{}
}

func r25DirectComposite(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, id string, body *editdoc.CompositeBrush, at [2]float64) editdoc.ChangeSet {
	t.Helper()
	begin := r25CompositeBegin(d, p, id, body).BrushBegin
	if err := prepareWaterBegin(d, p, begin, d.State().Revision); err != nil {
		t.Fatal(err)
	}
	if err := prepareRampBegin(d, p, begin, d.State().Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := d.BeginBrush(editdoc.Meta{CommandID: id + "-begin", ExpectedRevision: d.State().Revision}, *begin); err != nil {
		t.Fatal(err)
	}
	r, err := d.StampBrush(editdoc.Meta{CommandID: id + "-stamp", ExpectedRevision: d.State().Revision}, editdoc.BrushStamp{StrokeID: id, Sequence: 1, World: at})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.EndBrush(editdoc.Meta{CommandID: id + "-end", ExpectedRevision: d.State().Revision}, editdoc.BrushEnd{StrokeID: id, LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	return r.Change
}

// 只模拟C接受后的发布；真实M operator另外由B CPU入口执行，不声称GPU或呈现。
func r25PublishComposite(t *testing.T, p *sceneimport.Prepared, d editdoc.ChangeSet) {
	t.Helper()
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	converted, err := bridgeDelta(d, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planTerrainDelta(surface, p, converted)
	if err != nil {
		t.Fatal(err)
	}
	if err = publishWaterMirror(p, nil, d.Terrain); err != nil {
		t.Fatal(err)
	}
	publishTerrainMirror(p, plan, d.Terrain.AfterSurface())
	p.Scene.Blight.State, p.Blight.State = d.Terrain.AfterBlight(), d.Terrain.AfterBlight()
	updatePreparedMirror(p, d)
	p.Scene.Revision = d.Revision
}

func TestR25ControllerCompositeCloneGrantAndAtomicHistory(t *testing.T) {
	t.Run("DTO深拷贝与旧arm互斥", func(t *testing.T) {
		cliffID, groundID, op, variation := [4]byte{'C', 'L', 'I', 'F'}, [4]byte{'L', 'd', 'r', 'o'}, editdoc.CliffRaiseOne, int32(7)
		body := &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeCliff, CliffID: &cliffID, Operation: &op}, Material: editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &groundID, Variation: &variation}, Height: &editdoc.CompositeHeight{Tool: editdoc.BrushRaise}}
		cmd := Command{Action: "brush.begin", BrushBegin: &editdoc.BrushBegin{Tool: editdoc.BrushComposite, Composite: body}}
		if err := cloneBrushCommand(&cmd); err != nil {
			t.Fatal(err)
		}
		cliffID[0], groundID[0], op, variation, body.Height.Tool = 'X', 'X', editdoc.CliffLowerOne, 99, editdoc.BrushLower
		got := cmd.BrushBegin.Composite
		if got == body || got.Structure.CliffID == body.Structure.CliffID || got.Structure.Operation == body.Structure.Operation || got.Material.GroundID == body.Material.GroundID || got.Material.Variation == body.Material.Variation || got.Height == body.Height || *got.Structure.CliffID != ([4]byte{'C', 'L', 'I', 'F'}) || *got.Material.GroundID != ([4]byte{'L', 'd', 'r', 'o'}) || *got.Structure.Operation != editdoc.CliffRaiseOne || *got.Material.Variation != 7 || got.Height.Tool != editdoc.BrushRaise {
			t.Fatal("调用者修改泄入排队正文", got)
		}
		for _, old := range []editdoc.BrushTool{editdoc.BrushRaise, editdoc.BrushRamp, editdoc.BrushTexture} {
			bad := Command{Action: "brush.begin", BrushBegin: &editdoc.BrushBegin{Tool: old, Composite: editdoc.CloneCompositeBrush(got)}}
			if err := cloneBrushCommand(&bad); !errors.Is(err, editdoc.ErrInvalidEdit) {
				t.Fatal("旧工具接受第四arm", old, err)
			}
		}
		bad := Command{Action: "brush.begin", BrushBegin: &editdoc.BrushBegin{Tool: editdoc.BrushComposite, Composite: got, Water: &editdoc.WaterBrush{}}}
		if err := cloneBrushCommand(&bad); !errors.Is(err, editdoc.ErrInvalidEdit) {
			t.Fatal("组合混入旧arm", err)
		}
	})

	t.Run("同FIFO五叶共同版与单Replay历史", func(t *testing.T) {
		var callbacks, planFinals atomic.Int32
		c, d, p := r25CompositeController(t, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
			callbacks.Add(1)
			err := actual()
			if err == nil && q.Phase == editdoc.HistoryBudgetFinal && q.HasTerrainPlan {
				planFinals.Add(1)
			}
			return err
		})
		cliffID, groundID, variation := p.Terrain.CliffIDs[0], [4]byte{'L', 'd', 'r', 'o'}, int32(7)
		body := &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeShallow, CliffID: &cliffID}, Material: editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &groundID, Variation: &variation}, Height: &editdoc.CompositeHeight{Tool: editdoc.BrushRaise}}
		begin := r25CompositeBegin(d, p, "r25-five", body)
		queued, err := c.Submit(begin)
		if err != nil {
			t.Fatal(err)
		}
		// 提交后的所有嵌套值仍属于调用者；worker尚未启动，故该断言没有竞态。
		cliffID[0], groundID[0], variation, body.Height.Tool = 'X', 'X', 99, editdoc.BrushLower
		r24StartHistoryWorker(t, c)
		if job := r24AwaitJob(t, c, queued.ID); job.Status != "completed" {
			t.Fatal(job)
		}
		stamp := Command{ID: "r25-five-stamp", Action: "brush.stamp", DocID: d.State().DocID, ExpectedRevision: 1, BrushStamp: &editdoc.BrushStamp{StrokeID: "r25-five", Sequence: 1, World: [2]float64{0, 0}}}
		_, delta := r25CompositeEvent(t, c, stamp)
		root := delta.Terrain
		i, ok := root.CompositeInfo()
		if !ok || delta.Noop || delta.Revision != 2 || root.StageCount() != 5 || i.ActualStageCount != 5 || i.Mode != editdoc.TerrainCompositeForward || !i.HasWaterBinding || i.BeforeCreated || !i.AfterCreated || i.EnsureCount == 0 || len(root.PaletteDelta().Grants) != 0 {
			t.Fatal("五叶、外层作者版或私有grant目录错误", delta.Noop, i)
		}
		if _, ok := root.WaterInfo(); ok {
			t.Fatal("混合root伪装DeepShallow旧水授权")
		}
		sources := []editdoc.TerrainCompositeSource{editdoc.TerrainCompositeWaterWrite, editdoc.TerrainCompositeWaterPlateau, editdoc.TerrainCompositeWaterCliffFlatten, editdoc.TerrainCompositeGround, editdoc.TerrainCompositeHeight}
		for n, source := range sources {
			s, e := root.CompositeStageInfo(n)
			if e != nil {
				t.Fatal(e)
			}
			leaf, e := root.Stage(n)
			if e != nil {
				t.Fatal(e)
			}
			if s.Source != source || s.Index != uint32(n) || s.ParentStagesKey != i.StagesKey || s.BaseRevision != 1 || s.Revision != 2 || s.AfterGroundStamp.Revision != 2 || s.BeforeOrder >= s.AfterOrder || s.BeforeNativeKey != leaf.NativeBefore().Info().Key || s.AfterNativeKey != leaf.NativeAfter().Info().Key {
				t.Fatal("实际叶的来源/共同GroundStamp/前缀断链", n, s)
			}
			if n == 0 && s.BeforeGroundStamp.Revision != 1 || n > 0 && s.BeforeGroundStamp.Revision != 2 {
				t.Fatal("中间叶重复增加作者版", n, s)
			}
		}
		converted, err := bridgeDelta(delta, p, 1)
		if err != nil || converted.TerrainPlan != root || converted.TerrainChanges&render.TerrainChangeWaterFlag == 0 {
			t.Fatal("真实逐叶授权没有通过桥", err)
		}
		bad := delta
		bad.Points = append([]editdoc.TerrainPointChange(nil), delta.Points...)
		bad.Points[0].After[3] ^= 0x80
		if _, err = bridgeDelta(bad, p, 1); err == nil {
			t.Fatal("非法净证借混合水来源扩大root写权")
		}
		clock, err := newPlaybackClock(p.Scene)
		if err != nil {
			t.Fatal(err)
		}
		clock.water, err = newPreparedWaterClock(p)
		if err != nil {
			t.Fatal(err)
		}
		if err = acceptWaterTransition(clock, p, root); err != nil || !clock.water.created {
			t.Fatal("混合ensure未接实际clock", err)
		}
		phase := clock.water.states[0]
		if err = acceptWaterTransition(clock, p, root); err != nil || !sameWaterPhase(phase, clock.water.states[0]) {
			t.Fatal("同Order重试改变水相位", err)
		}
		end := r24Submit(t, c, Command{ID: "r25-five-end", Action: "brush.end", DocID: d.State().DocID, ExpectedRevision: 2, BrushEnd: &editdoc.BrushEnd{StrokeID: "r25-five", LastSequence: 1}})
		if end.Status != "completed" || !d.State().CanUndo {
			t.Fatal("End未形成整笔历史", end)
		}
		beforeMemo, calls := r24Snapshot(t, d), callbacks.Load()
		memo := r24Submit(t, c, stamp)
		if memo.Status != "completed" || !memo.Replayed || memo.TerrainRuntime != nil || callbacks.Load() != calls || r24Snapshot(t, d) != beforeMemo {
			t.Fatal("合法旧CAS memo重复政策/计划/epoch", memo)
		}
		for n, action := range []string{"undo", "redo"} {
			_, replay := r25CompositeEvent(t, c, Command{ID: "r25-five-" + action, Action: action, DocID: d.State().DocID, ExpectedRevision: d.State().Revision})
			ri, ok := replay.Terrain.CompositeInfo()
			if !ok || replay.Terrain.StageCount() != 1 || ri.ReplayProofCount == 0 || ri.Mode != []editdoc.TerrainCompositeMode{editdoc.TerrainCompositeUndo, editdoc.TerrainCompositeRedo}[n] {
				t.Fatal("历史重跑forward叶或缺私有位证", ri)
			}
			s, e := replay.Terrain.CompositeStageInfo(0)
			if e != nil || s.Source != editdoc.TerrainCompositeHistoryReplay {
				t.Fatal(e, s)
			}
			authority, e := newCompositeTerrainAuthorization(replay.Terrain)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = compositeTerrainChangeKinds(replay.Points, &authority); e != nil {
				t.Fatal("历史精确target/source/bit没有通过授权", e)
			}
			authority.clear()
			if err = acceptWaterTransition(clock, p, replay.Terrain); err != nil || !clock.water.created || !sameWaterPhase(phase, clock.water.states[0]) {
				t.Fatal("历史重置暖水Created/phase", err)
			}
		}
		c.mu.RLock()
		tail, reserved, blocked := len(c.renderTail), c.renderReserved, c.renderBlocked
		c.mu.RUnlock()
		if tail != 3 || reserved != 0 || blocked || planFinals.Load() != 3 {
			t.Fatal("五叶被拆成多笔tail或Final", tail, reserved, blocked, planFinals.Load())
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("最终H拒绝整笔候选可原ID重试", func(t *testing.T) {
		var reject atomic.Bool
		reject.Store(true)
		c, d, p := r25CompositeController(t, func(q editdoc.HistoryBudgetQuote, actual func() error) error {
			if q.CommandID == "r25-final-stamp" && q.Phase == editdoc.HistoryBudgetFinal && reject.Load() {
				return editdoc.ErrHistoryBudget
			}
			return actual()
		})
		r24StartHistoryWorker(t, c)
		body := &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampNothing}, Height: &editdoc.CompositeHeight{Tool: editdoc.BrushRaise}}
		if j := r24Submit(t, c, r25CompositeBegin(d, p, "r25-final", body)); j.Status != "completed" {
			t.Fatal(j)
		}
		before, state := r24Snapshot(t, d), d.State()
		native, err := d.ReadNativePoints(state.DocID, state.Revision)
		if err != nil {
			t.Fatal(err)
		}
		cmd := Command{ID: "r25-final-stamp", Action: "brush.stamp", DocID: state.DocID, ExpectedRevision: state.Revision, BrushStamp: &editdoc.BrushStamp{StrokeID: "r25-final", Sequence: 1, World: [2]float64{0, 0}}}
		j := r24Submit(t, c, cmd)
		after, err := d.ReadNativePoints(state.DocID, state.Revision)
		if err != nil || j.Status != "failed" || !j.AuthorCommittedUTC.IsZero() || d.State() != state || r24Snapshot(t, d) != before || native.Info().Key != after.Info().Key {
			t.Fatal("H Final拒绝泄漏作者/Native/历史/序号", j, err)
		}
		c.mu.RLock()
		tail, reserved := len(c.renderTail), c.renderReserved
		c.mu.RUnlock()
		if tail != 0 || reserved != 0 {
			t.Fatal("失败占用外层render槽", tail, reserved)
		}
		reject.Store(false)
		_, delta := r25CompositeEvent(t, c, cmd)
		if delta.Replayed || delta.Terrain == nil || d.State().StrokeSequence != 1 {
			t.Fatal("失败ID被记成成功memo")
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("真实同值触及保运行Noop与空End", func(t *testing.T) {
		c, d, p := r25CompositeController(t, nil)
		r24StartHistoryWorker(t, c)
		ground, variation := p.Terrain.GroundIDs[0], int32(0)
		body := &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &ground, Variation: &variation}}
		if j := r24Submit(t, c, r25CompositeBegin(d, p, "r25-same", body)); j.Status != "completed" {
			t.Fatal(j)
		}
		_, change := r25CompositeEvent(t, c, Command{ID: "r25-same-stamp", Action: "brush.stamp", DocID: d.State().DocID, ExpectedRevision: 1, BrushStamp: &editdoc.BrushStamp{StrokeID: "r25-same", Sequence: 1, World: [2]float64{0, 0}}})
		i := change.Terrain.Info()
		s, err := change.Terrain.CompositeStageInfo(0)
		if err != nil || !change.Noop || change.Revision != 1 || i.AuthorChanged || !terrainNeedsRender(change) || s.Outcome != editdoc.TerrainCompositeSameValueTouched || s.AfterGroundStamp.Revision != 1 || len(change.Points) != 0 {
			t.Fatal("同值调用被删掉或从touch误增作者版", change.Noop, i, s, err)
		}
		end := r24Submit(t, c, Command{ID: "r25-same-end", Action: "brush.end", DocID: d.State().DocID, ExpectedRevision: 1, BrushEnd: &editdoc.BrushEnd{StrokeID: "r25-same", LastSequence: 1}})
		if end.Status != "completed" || d.State().CanUndo || d.State().ActiveStrokeID != "" || r24Snapshot(t, d).HistoryTransferLeaseBytes != 0 {
			t.Fatal("只有运行触及却造空历史或保留End lease", end)
		}
		r24CheckActualSettlement(t, c, d)
	})
}

func TestR25ControllerCompositeRecoveryOwnerWindowAndBudget(t *testing.T) {
	t.Run("36holder真实身份与独立正文目录", func(t *testing.T) {
		var directory terrainPlanAccountingWorkspace
		if terrainPlanHolderLimit != maxRenderTail*(len(terrainBudgetLedger{}.work)+1) {
			t.Fatal("holder上界不再覆盖八阶段各四条和现尾四条")
		}
		if terrainPlanHolderLimit != 36 {
			t.Fatal("holder固定目录上界必须为36")
		}
		wantSize := uint64(2*36)*uint64(unsafe.Sizeof(uintptr(0))) + 2*uint64(unsafe.Sizeof(int(0)))
		if uint64(unsafe.Sizeof(directory)) != wantSize || unsafe.Sizeof(uintptr(0)) == 8 && wantSize != 592 {
			t.Fatal("固定目录未按真实ABI计量", unsafe.Sizeof(directory), wantSize)
		}
		for n := 0; n < 36; n++ {
			if fresh, err := directory.addPlan(new(editdoc.TerrainPlan)); err != nil || !fresh {
				t.Fatal(n, err)
			}
			if fresh, err := directory.addDelta(new(editdoc.ChangeSet)); err != nil || !fresh {
				t.Fatal(n, err)
			}
		}
		if _, err := directory.addPlan(new(editdoc.TerrainPlan)); !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("第37个Plan没有拒绝", err)
		}
		if _, err := directory.addDelta(new(editdoc.ChangeSet)); !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("第37份正文没有拒绝", err)
		}
		directory.clear()
		if directory != (terrainPlanAccountingWorkspace{}) {
			t.Fatal("清理仍保有正文强引用")
		}
		p, d := r14WaterAppFixture(t)
		delta := r25DirectComposite(t, p, d, "r25-cost", &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampNothing}}, [2]float64{0, 0})
		c := &Controller{prepared: p, doc: d, jobs: map[string]Job{}}
		c.terrainBudget.baseRoot = terrainPreparedRoot(p)
		base, err := c.terrainInstanceBytesLocked(0, 0)
		if err != nil {
			t.Fatal(err)
		}
		c.renderTail = []renderTailEntry{{delta: &delta}}
		one, err := c.terrainInstanceBytesLocked(0, 0)
		if err != nil {
			t.Fatal(err)
		}
		body, err := terrainDeltaOwned(&delta)
		if err != nil || one-base != body+delta.Terrain.Info().RetainedBytes {
			t.Fatal("首Plan-R或其真实正文漏账", one, base, body, err)
		}
		for n := range c.terrainBudget.work {
			credit := &terrainWorkspaceCredit{retiredN: 4}
			for j := range credit.retired {
				credit.retired[j].delta = &delta
			}
			c.terrainBudget.work[n] = credit
		}
		c.renderTail = []renderTailEntry{{delta: &delta}, {delta: &delta}, {delta: &delta}, {delta: &delta}}
		shared, err := c.terrainInstanceBytesLocked(0, 0)
		if err != nil || shared != one {
			t.Fatal("同Plan与同正文跨retired/tail重复计费", shared, one, err)
		}
		copyDelta := delta
		copyDelta.Points = append([]editdoc.TerrainPointChange(nil), delta.Points...)
		c.terrainBudget.work[0].retired[0].delta = &copyDelta
		copyBytes, err := terrainDeltaOwned(&copyDelta)
		if err != nil {
			t.Fatal(err)
		}
		separate, err := c.terrainInstanceBytesLocked(0, 0)
		if err != nil || separate != one+copyBytes {
			t.Fatal("相同Plan下独立公开正文被错误去重", separate, one, copyBytes, err)
		}
		without, err := terrainPreparedResident(p)
		if err != nil {
			t.Fatal(err)
		}
		with, err := terrainPreparedResident(p, true)
		if err != nil || with-without != wantSize {
			t.Fatal("唯一Controller固定目录没有另计C账", with, without, wantSize, err)
		}
		for _, bad := range []struct {
			name     string
			reserved int
			mutate   func()
		}{
			{"负槽", -1, func() {}}, {"多槽", 5, func() {}}, {"retired越界", 0, func() { c.terrainBudget.work[0].retiredN = 5 }},
		} {
			t.Run(bad.name, func(t *testing.T) {
				bad.mutate()
				c.terrainBudget.accounting.plans[0] = delta.Terrain
				c.terrainBudget.accounting.planN = 1
				if _, err := c.terrainInstanceBytesLocked(bad.reserved, 0); err == nil {
					t.Fatal("非法边界通过")
				}
				if c.terrainBudget.accounting != (terrainPlanAccountingWorkspace{}) {
					t.Fatal("错误return延寿Plan/正文")
				}
			})
		}
		c.prepared = nil
		c.terrainBudget.accounting.deltas[0] = &delta
		c.terrainBudget.accounting.deltaN = 1
		if _, err := c.terrainInstanceBytesLocked(0, 0); err != nil || c.terrainBudget.accounting != (terrainPlanAccountingWorkspace{}) {
			t.Fatal("无prepared早退未清引用", err)
		}
	})

	t.Run("组合End等待owner退出再接H租约", func(t *testing.T) {
		c, d, p := r25CompositeController(t, nil)
		r24StartHistoryWorker(t, c)
		body := &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampNothing}}
		if j := r24Submit(t, c, r25CompositeBegin(d, p, "r25-owner", body)); j.Status != "completed" {
			t.Fatal(j)
		}
		r25CompositeEvent(t, c, Command{ID: "r25-owner-stamp", Action: "brush.stamp", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushStamp: &editdoc.BrushStamp{StrokeID: "r25-owner", Sequence: 1, World: [2]float64{0, 0}}})
		token, err := c.beginHistoryOwnerWindow(c.ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer c.endHistoryOwnerWindow(token)
		before := d.State()
		j, err := c.Submit(Command{ID: "r25-owner-end", Action: "brush.end", DocID: before.DocID, ExpectedRevision: before.Revision, BrushEnd: &editdoc.BrushEnd{StrokeID: "r25-owner", LastSequence: 1}})
		if err != nil {
			t.Fatal(err)
		}
		for until := time.Now().Add(time.Second); ; {
			c.mu.RLock()
			pending := c.history.pending != nil
			c.mu.RUnlock()
			if pending {
				break
			}
			if time.Now().After(until) {
				t.Fatal("End未在Process票外等待owner")
			}
			time.Sleep(time.Millisecond)
		}
		if d.State() != before {
			t.Fatal("owner活跃时End提前释放stroke")
		}
		c.endHistoryOwnerWindow(token)
		if done := r24AwaitJob(t, c, j.ID); done.Status != "completed" || d.State().ActiveStrokeID != "" {
			t.Fatal(done)
		}
		r24CheckActualSettlement(t, c, d)
	})

	t.Run("真实三CP四外层尾保M与逻辑P来源", func(t *testing.T) {
		p, d := r14WaterAppFixture(t)
		p.Scene.Shade.ShadowEnabled, p.Scene.Shade.BoundaryEnabled = true, true
		for row := range p.Scene.Shade.LUT {
			for n := range p.Scene.Shade.LUT[row] {
				p.Scene.Shade.LUT[row][n] = [4]byte{byte(row*41 + 1), byte(n), 77, 255}
			}
		}
		clock, model, shadow, err := prepareColdModelState(p)
		if err != nil {
			t.Fatal(err)
		}
		cp, baseSurface, err := prepareColdCliffState(p)
		if err != nil {
			t.Fatal(err)
		}
		oldRuntime := bytes.Clone(shadow.Runtime)
		oldNative := p.Scene.NativePoints
		oldP := p.Cliffs.State.NativeTileQueryInfo()
		fresh := r10Clone(p)
		var tail []renderTailEntry
		appendChange := func(change editdoc.ChangeSet) {
			t.Helper()
			if change.Terrain == nil {
				t.Fatal("恢复尾无真实Plan")
			}
			i := change.Terrain.Info()
			binding, e := render.BindTerrainPlan(change.Terrain, i.BeforeOrder, i.AfterOrder)
			if e != nil {
				t.Fatal(e)
			}
			copy := change
			tail = append(tail, renderTailEntry{job: change.CommandID, delta: &copy, binding: binding, beforeOrder: i.BeforeOrder, afterOrder: i.AfterOrder})
			r25PublishComposite(t, fresh, change)
		}
		first := r25DirectComposite(t, p, d, "r25-recover", &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampNothing}}, [2]float64{0, 0})
		if mi, ok := first.Terrain.MarkerTraceInfo(); !ok || mi.RefreshCount == 0 {
			t.Fatal("NOTH没有实际热trace")
		}
		appendChange(first)
		height, err := d.Apply(editdoc.Meta{CommandID: "r25-old-height", ExpectedRevision: d.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 4}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := height.Terrain.MarkerTraceInfo(); ok {
			t.Fatal("旧height为冷补M伪造refresh")
		}
		appendChange(height)
		for n := 0; n < 2; n++ {
			change, e := d.Undo(editdoc.Meta{CommandID: fmt.Sprintf("r25-recover-undo-%d", n), ExpectedRevision: d.State().Revision})
			if e != nil {
				t.Fatal(e)
			}
			if n == 1 {
				if ci, ok := change.Terrain.CompositeInfo(); !ok || ci.Mode != editdoc.TerrainCompositeUndo || change.Terrain.StageCount() != 1 {
					t.Fatal("组合历史不是单Replay", ci)
				}
			}
			appendChange(change)
		}
		last := tail[len(tail)-1].afterOrder
		fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cp
		if err = prepareRenderRecovery(p, fresh, p.Scene.Revision, shadow, tail, last); err != nil {
			t.Fatal(err)
		}
		if _, err = prepareModelRecovery(clock, model, fresh, p.Scene.Revision); err != nil {
			t.Fatal(err)
		}
		candidate, err := prepareCliffRecovery(p, fresh, p.Scene.Revision, cp, baseSurface, cp.Info().CatalogHash)
		if err != nil {
			t.Fatal(err)
		}
		defer candidate.abort()
		warm, err := render.NewFixedShadowState(fresh.Scene)
		if err != nil {
			t.Fatal("同CP实际warm字节不能逐tail恢复", err)
		}
		q := fresh.Cliffs.State.NativeTileQueryInfo()
		if len(fresh.Scene.PendingShadowChanges) != 4 || len(warm.Runtime) != len(oldRuntime) || q.Representation != cliff.NativeTileQueryKnownUniform00 || q.TargetRoleKey == q.QueryRoleKey || q.TargetValue != 0 || q.QueryValue != 0 || q.ValueBufferBytes != 0 || q.Order != last || p.Scene.NativePoints != oldNative || p.Cliffs.State.NativeTileQueryInfo() != oldP || !bytes.Equal(shadow.Runtime, oldRuntime) {
			t.Fatal("CP或逻辑P被最终冷态覆盖", q)
		}
		if err = prepareRenderRecovery(p, r10Clone(fresh), p.Scene.Revision, shadow, tail[:3], last); err == nil {
			t.Fatal("漏最后单Replay仍冒最终Order")
		}
		if _, err = terrainRecoveryTailWorkspace(p, append(append([]renderTailEntry(nil), tail...), tail[3])); !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("第五条外层tail不拒绝", err)
		}
		bad := r10Clone(fresh)
		bad.Scene.DocID = "other"
		if err = prepareRenderRecovery(p, bad, p.Scene.Revision, shadow, tail, last); err == nil {
			t.Fatal("跨Doc借暖CP")
		}
	})
}
