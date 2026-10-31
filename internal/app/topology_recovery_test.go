package app

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func r10Clone(p *sceneimport.Prepared) *sceneimport.Prepared {
	q := r6ClonePrepared(p)
	if p.Scene.Blight != nil {
		source := *p.Scene.Blight
		q.Scene.Blight = &source
		b := *p.Blight
		q.Blight = &b
	}
	return q
}

// 已准备合法热前态，低14正反两笔都不抽RNG，保证V05从真实H3分支开始。
func r10MaintenanceBase(t *testing.T) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	p, d := r10AppFixtureKind(t, true)
	surface, e := newTerrainSurface(p)
	if e != nil {
		t.Fatal(e)
	}
	for n, delta := range []int32{1, -1} {
		change, e := d.Apply(editdoc.Meta{CommandID: string(rune('a' + n)), ExpectedRevision: d.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: delta}}})
		if e != nil {
			t.Fatal(e)
		}
		r10PublishAccepted(t, p, surface, change)
	}
	return p, d
}
func r10Maintenance(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document) editdoc.ChangeSet {
	t.Helper()
	_, e := d.BeginBrush(editdoc.Meta{CommandID: "maintenance-begin", ExpectedRevision: d.State().Revision}, editdoc.BrushBegin{StrokeID: "maintenance", Tool: editdoc.BrushCliff, RulesID: p.Rules.ID, Size: 2, Shape: editdoc.BrushSquare, Cliff: &editdoc.CliffBrush{CliffID: p.Terrain.CliffIDs[16], Operation: editdoc.CliffFlatten}})
	if e != nil {
		t.Fatal(e)
	}
	r, e := d.StampBrush(editdoc.Meta{CommandID: "maintenance-stamp", ExpectedRevision: d.State().Revision}, editdoc.BrushStamp{StrokeID: "maintenance", Sequence: 1, World: [2]float64{-640, -640}})
	if e != nil {
		t.Fatal(e)
	}
	r10End(t, d, "maintenance", 1)
	return r.Change
}

func r10Tail(t *testing.T, base *sceneimport.Prepared, doc *editdoc.Document, count int) (*sceneimport.Prepared, []renderTailEntry) {
	t.Helper()
	fresh := r10Clone(base)
	surface, e := newTerrainSurface(fresh)
	if e != nil {
		t.Fatal(e)
	}
	var tail []renderTailEntry
	beforeOrder := uint64(0)
	for n, order := range []uint64{101, 107, 129, 144} {
		if n >= count {
			break
		}
		var d editdoc.ChangeSet
		switch n {
		case 0:
			d = r10Maintenance(t, fresh, doc)
		case 1:
			d, e = doc.Apply(editdoc.Meta{CommandID: "tail-height", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{10, 10, 10, 10}, DeltaRaw: 1}}})
		case 2:
			d, e = doc.Undo(editdoc.Meta{CommandID: "tail-undo", ExpectedRevision: doc.State().Revision})
		case 3:
			d, e = doc.Redo(editdoc.Meta{CommandID: "tail-redo", ExpectedRevision: doc.State().Revision})
		}
		if e != nil {
			t.Fatal(e)
		}
		binding, e := render.BindTerrainPlan(d.Terrain, beforeOrder, order)
		if e != nil {
			t.Fatal(e)
		}
		tail = append(tail, renderTailEntry{job: d.CommandID, delta: &d, binding: binding, beforeOrder: beforeOrder, afterOrder: order})
		r10PublishAccepted(t, fresh, surface, d)
		beforeOrder = order
	}
	return fresh, tail
}

func TestR10ControllerTopologyRecoveryKeepsMixedSameRevisionTail(t *testing.T) {
	p, doc := r10MaintenanceBase(t)
	surface, e := newTerrainSurface(p)
	if e != nil {
		t.Fatal(e)
	}
	cp, e := render.NewCliffRecoveryState(p.Scene)
	if e != nil {
		t.Fatal(e)
	}
	clock, model, shadow, e := prepareColdModelState(p)
	if e != nil {
		t.Fatal(e)
	}
	order, e := render.TerrainCheckpointOrder(shadow, model, cp)
	if e != nil || order != 0 || cp.Info().Revision != 3 {
		t.Fatal("真实CPU基底边界", order, e)
	}
	fresh, tail := r10Tail(t, p, doc, 4)
	// 冷准备者恢复完整typed尾时不得重新绑定作者规则或回滚暖寻路资格。
	warmState := doc.State()
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cp
	before := bytes.Clone(p.GroundBytes)
	state := surface.state
	if e = prepareRenderRecovery(p, fresh, 3, shadow, tail, 144); e != nil {
		t.Fatal(e)
	}
	if len(fresh.Scene.PendingShadowChanges) != 4 || fresh.Scene.PendingShadowChanges[0].Revision != 3 || fresh.Scene.PendingShadowChanges[0].TerrainPlan != tail[0].delta.Terrain {
		t.Fatal("同rev维护或同体尾被截")
	}
	if _, e = prepareModelRecovery(clock, model, fresh, 3); e != nil {
		t.Fatal(e)
	}
	plan, e := prepareCliffRecovery(p, fresh, 3, cp, surface, cp.Info().CatalogHash)
	if e != nil {
		t.Fatal(e)
	}
	defer plan.abort()
	if fresh.Scene.CliffRecovery != cp || len(fresh.Scene.PendingCliffChanges) != 4 || surface.state != state || !bytes.Equal(p.GroundBytes, before) {
		t.Fatal("恢复提前发布/换冷态/污染基底")
	}
	if got := doc.State(); got != warmState {
		t.Fatal("恢复准备重绑或改变真实作者与暖寻路状态", warmState, got)
	}
	if fresh.Scene.PendingCliffChanges[1].TerrainPlan != tail[1].delta.Terrain || fresh.Scene.PendingCliffChanges[2].TerrainPlan != tail[2].delta.Terrain || fresh.Scene.PendingCliffChanges[3].TerrainPlan != tail[3].delta.Terrain {
		t.Fatal("高度与完整历史回放尾被合并或替换")
	}
	if tail[0].delta.Terrain.Info().RandomDraws != 81 || fresh.Scene.PendingCliffChanges[0].TerrainPlan != tail[0].delta.Terrain {
		t.Fatal("恢复重抽或替换原计划")
	}
	// 实际队首只出一笔，不能因后两笔同rev而批删。
	c := &Controller{renderTail: append([]renderTailEntry(nil), tail...), terrainQueuedOrder: 144}
	c.renderAppliedLocked(*tail[0].delta)
	if len(c.renderTail) != 3 || c.terrainAcceptedOrder != 101 || c.terrainQueuedOrder != 144 {
		t.Fatal("按revision批弹了真实前缀")
	}
}

func TestR10ControllerTopologyRecoveryRejectsCatalogOrPlanBoundaryDrift(t *testing.T) {
	t.Run("完整报价身份拒绝漂移且信用归还", func(t *testing.T) {
		p, d := r10AppFixtureKind(t, false, true)
		q, err := render.QuoteColdTerrainRecovery(p.Scene)
		if err != nil {
			t.Fatal(err)
		}
		c := &Controller{doc: d, prepared: p, mirrorRevision: p.Scene.Revision, renderWake: make(chan struct{})}
		if err = c.cacheTerrainOwnerQuote(nil, q); err != nil {
			t.Fatal("真实冷小摘要不能作为同边界只读成本", err)
		}
		// 受控小摘要只模拟报价消费者边界，不冒该冷图实际需要如此大的恢复工作区。
		future := q
		future.RecoveryPeakBytes = cliff.InstanceBudgetBytes + 1
		if err = c.cacheTerrainOwnerQuote(nil, future); err != nil {
			t.Fatal("未来恢复报价的高Peak阻断当前已接纳成本读取", err)
		}
		current, err := c.acquireTerrainWorkspace(4096)
		if err != nil {
			t.Fatal("未来恢复不可用却拒绝当前小型桥接", err)
		}
		current.release()
		if _, err = c.acquireTerrainWorkspace(future.RecoveryPeakBytes); !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("真正恢复申请没有执行完整预算门", err)
		}
		if err = c.cacheTerrainOwnerQuote(nil, q); err != nil {
			t.Fatal(err)
		}
		for _, mutate := range []func(*render.TerrainRecoveryQuote){
			func(v *render.TerrainRecoveryQuote) { v.Identity.DocID = "foreign" },
			func(v *render.TerrainRecoveryQuote) { v.Identity.Scene++ },
			func(v *render.TerrainRecoveryQuote) { v.Identity.Order++ },
			func(v *render.TerrainRecoveryQuote) { v.Identity.SurfaceKey[0] ^= 1 },
			func(v *render.TerrainRecoveryQuote) { v.Identity.BlightKey[0] ^= 1 },
			func(v *render.TerrainRecoveryQuote) { v.Identity.PaletteKey[0] ^= 1 },
			func(v *render.TerrainRecoveryQuote) { v.Identity.ScopeKey[0] ^= 1 },
			func(v *render.TerrainRecoveryQuote) { v.Identity.WaterCatalog[0] ^= 1 },
		} {
			bad := q
			mutate(&bad)
			if err = c.cacheTerrainOwnerQuote(nil, bad); !errors.Is(err, editdoc.ErrRevisionConflict) || c.terrainBudget.owner != q {
				t.Fatal("旧/foreign报价污染原owner成本", err)
			}
		}
		credit, err := c.acquireTerrainWorkspace(4096, terrainPreparedRoot(p))
		if err != nil {
			t.Fatal(err)
		}
		credit.release()
		credit.release()
		for _, held := range c.terrainBudget.work {
			if held != nil {
				t.Fatal("失败/重复清理未归还临时信用")
			}
		}
		// Clone保原页但有自己的小头；不能只凭同Key走单published对的快捷相加。
		cloneRoot := editdoc.TerrainBudgetRoot{Surface: p.Cliffs.State.Clone(), Blight: p.Scene.Blight.State}
		c.mu.Lock()
		c.terrainBudget.baseRoot = cloneRoot
		c.terrainBudget.rootCacheN = 0
		settled, err := c.terrainInstanceBytesLocked(0, 0)
		got := c.terrainBudget.rootOwned
		c.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		want, err := editdoc.TerrainRootsOwnedBytes([]editdoc.TerrainBudgetRoot{cloneRoot})
		if err != nil || got != want || got <= p.Cliffs.State.Cost().OwnedBytes+p.Scene.Blight.State.Cost().OwnedBytes {
			t.Fatal("clone小头/Blight仍借原根被按同Key漏算", got, want, err)
		}
		var workspace uint64
		quoteOnly := errors.New("并集分配前报价停点")
		_, err = editdoc.TerrainRootsOwnedBytesWithWorkspace([]editdoc.TerrainBudgetRoot{cloneRoot}, func(n uint64) error {
			workspace = n
			return quoteOnly
		})
		if !errors.Is(err, quoteOnly) || workspace == 0 {
			t.Fatal("真实并集没有在量测前交付工作区报价", workspace, err)
		}
		// 最终正文虽恰能放下，重建并集仍须先付完整上界和瞬时目录，失败不发布缓存。
		c.mu.Lock()
		c.terrainBudget.rootCacheN = 0
		peak, err := c.terrainInstanceBytesLocked(0, cliff.InstanceBudgetBytes-settled)
		refusedCache := c.terrainBudget.rootCacheN == 0 && c.terrainBudget.rootOwned == want && c.terrainBudget.rootUpper == want
		c.mu.Unlock()
		if !errors.Is(err, editdoc.ErrHistoryBudget) || peak <= cliff.InstanceBudgetBytes || !refusedCache {
			t.Fatal("并集先分配后扣账或失败污染真实owned缓存", peak, workspace, err)
		}
		c.mu.Lock()
		after, err := c.terrainInstanceBytesLocked(0, 0)
		ownedOnly := c.terrainBudget.rootCacheN != 0 && c.terrainBudget.rootOwned == want && c.terrainBudget.rootUpper == want
		c.mu.Unlock()
		if err != nil || after != settled || !ownedOnly {
			t.Fatal("成功量测把瞬时工作区写入owned或缓存", settled, after, workspace, err)
		}
	})
	p, doc := r10MaintenanceBase(t)
	cp, e := render.NewCliffRecoveryState(p.Scene)
	if e != nil {
		t.Fatal(e)
	}
	_, model, shadow, e := prepareColdModelState(p)
	if e != nil {
		t.Fatal(e)
	}
	fresh, tail := r10Tail(t, p, doc, 1)
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cp
	if tail[0].delta.Revision != 3 || !tail[0].delta.Noop {
		t.Fatal("未覆盖same-rev")
	}
	if e = prepareRenderRecovery(p, fresh, 3, shadow, nil, 101); e == nil {
		t.Fatal("同rev/key旧CP漏尾冒Q101")
	}
	bad := append([]renderTailEntry(nil), tail...)
	bad[0].beforeOrder = 77
	if e = prepareRenderRecovery(p, fresh, 3, shadow, bad, 101); e == nil {
		t.Fatal("错前驱接纳")
	}
	bad = append([]renderTailEntry(nil), tail...)
	bad[0].binding = nil
	if e = prepareRenderRecovery(p, fresh, 3, shadow, bad, 101); e == nil {
		t.Fatal("恢复重签替代缺失capsule")
	}
	bad = append([]renderTailEntry(nil), tail...)
	bad = append(bad, bad[0])
	if e = prepareRenderRecovery(p, fresh, 3, shadow, bad, 101); e == nil {
		t.Fatal("重复维护尾接纳")
	}
	if e = prepareRenderRecovery(p, fresh, 3, shadow, tail, 102); e == nil {
		t.Fatal("最终Q不等仍接纳")
	}
	if e = prepareRenderRecovery(p, fresh, 3, shadow, tail, 101); e != nil {
		t.Fatal("原完整尾不可重试", e)
	}
	c := &Controller{doc: doc, loading: true, generation: 4, terrainQueuedOrder: 101, jobs: map[string]Job{"recover": {Action: "recover", generation: 4, order: 200}}}
	capture := event{job: "recover", generation: 4, doc: doc, recoveryCapture: true, recoveryOrder: 101}
	if !c.recoveryCaptureValidLocked(capture) {
		t.Fatal("原loading/FIFO/Q切片无效")
	}
	c.terrainQueuedOrder = 102
	if c.recoveryCaptureValidLocked(capture) {
		t.Fatal("same-rev Q漂移未拒")
	}
	c.terrainQueuedOrder = 101
	c.generation++
	if c.recoveryCaptureValidLocked(capture) {
		t.Fatal("新Open更代未拒")
	}
}

func TestR11ControllerRampRecoveryKeepsCompleteTailAndCapability(t *testing.T) {
	t.Run("首次Open未绑定Doc先扣真实D与seed再导出", func(t *testing.T) {
		p, bound := r10AppFixtureKind(t, false, true, true)
		d, err := editdoc.Open(bound.State().SourcePath, editdoc.OpenOptions{DocumentID: "initial-seed", WorkDir: t.TempDir(), BrushRules: &p.Rules, Random: r8AppProcess(t)})
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		before := d.State()
		if _, err = d.TerrainRuntime(before.DocID, before.Revision); !errors.Is(err, editdoc.ErrUnsupported) {
			t.Fatal("本例必须是真正未绑定Runtime的首次Doc", err)
		}
		credit, err := quoteInitialTerrainSeed(d)
		if err != nil || credit == nil || !credit.held || credit.documentOwned == 0 || credit.exported == 0 || credit.peak != credit.documentOwned+credit.exported || d.State() != before {
			t.Fatal("首次getter前没有完整同CAS小量信用", err)
		}
		defer credit.release()
		drift := *credit
		drift.revision++
		if err = drift.finish(d); !errors.Is(err, editdoc.ErrRevisionConflict) || !credit.held {
			t.Fatal("首seed同CAS身份漂移被提前退款", err)
		}
		seed, err := d.InitialScene()
		if err != nil || len(seed.Terrain.GroundIDs) != 16 || seed.Terrain.GroundIDs[0] != p.Terrain.GroundIDs[0] || len(seed.Terrain.CliffIDs) != len(p.Terrain.CliffIDs) || len(seed.Terrain.Points) != 17*17*7 || d.State() != before {
			t.Fatal("首seed原N/CliffIDs/正文或导出不变性错误", err)
		}
		if err = credit.finish(d); err != nil || credit.held {
			t.Fatal("Prepare对应阶段结束没有退seed暂存", err)
		}
		if err = credit.finish(d); !errors.Is(err, editdoc.ErrRevisionConflict) {
			t.Fatal("已结束信用被重复当活票据使用", err)
		}
		if _, err = quoteInitialTerrainSeed(bound); !errors.Is(err, editdoc.ErrRevisionConflict) {
			t.Fatal("已绑定/暖运行体借首次seed门", err)
		}
		if _, err = terrainInitialSeedBytes(cliff.InstanceBudgetBytes, 1); !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("初次导出前完整D与W漏相加", err)
		}
		if _, err = terrainInitialSeedBytes(^uint64(0), 1); !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("初次导出前乘加溢出漏拒", err)
		}
	})
	t.Run("冷三CP先报价并在最后使用后降到保留量", func(t *testing.T) {
		p, d := r10AppFixtureKind(t, false, true)
		quoted, err := quoteColdTerrainBudget(d, p)
		if err != nil || quoted == nil || quoted.quote.RecoveryPeakBytes < quoted.quote.RecoveryRetainedBytes {
			t.Fatal("冷构造没有完整分配前报价", err)
		}
		c := &Controller{doc: d, prepared: p, renderWake: make(chan struct{})}
		c.mu.Lock()
		err = c.refreshTerrainDocumentLocked()
		before, budgetErr := c.terrainInstanceBytesLocked(0, 0)
		c.mu.Unlock()
		if err != nil || budgetErr != nil {
			t.Fatal(err, budgetErr)
		}
		credit, err := c.acquireTerrainWorkspace(quoted.quote.RecoveryPeakBytes, terrainPreparedRoot(p))
		if err != nil {
			t.Fatal(err)
		}
		defer credit.release()
		cp, err := render.NewCliffRecoveryState(p.Scene)
		if err != nil {
			t.Fatal(err)
		}
		_, model, shadow, err := prepareColdModelState(p)
		if err != nil {
			t.Fatal(err)
		}
		c.cliffRecovery, c.modelRecovery, c.recovery = cp, model, shadow
		c.checkpointTerrainCredit(credit, terrainPreparedRoot(p), quoted.quote.RecoveryRetainedBytes)
		c.mu.Lock()
		during, budgetErr := c.terrainInstanceBytesLocked(0, 0)
		retained := c.terrainBudget.cpRetained
		c.mu.Unlock()
		if budgetErr != nil || during != before+quoted.quote.RecoveryPeakBytes || retained != 0 {
			t.Fatal("Peak期间又额外加Retained或提前退款", before, during, retained, budgetErr)
		}
		credit.release()
		c.mu.Lock()
		after, budgetErr := c.terrainInstanceBytesLocked(0, 0)
		retained = c.terrainBudget.cpRetained
		c.mu.Unlock()
		if budgetErr != nil || after != before+quoted.quote.RecoveryRetainedBytes || retained != quoted.quote.RecoveryRetainedBytes || c.terrainBudget.cpRoot != terrainPreparedRoot(p) {
			t.Fatal("Export阶段结束没有保留实际三CP/借用根", before, after, retained, budgetErr)
		}
	})
	// 冷构造只接未执行初根；首个真实维护也必须保在完整恢复尾中。
	p, d := r10AppFixtureKind(t, false, true)
	cold := p.Cliffs.State.ScheduleInfo()
	if !p.Cliffs.State.LogicalCold() || cold.Order != 0 || cold.Tick != 0 || cold.ResidentCount != 0 || p.Cliffs.State.Info().SlotCount != 0 || p.Blight.State.Cost().QuadCount != 0 {
		t.Fatal("冷checkpoint种子已执行维护", cold)
	}
	cp, err := render.NewCliffRecoveryState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	baseOrder, err := render.TerrainCheckpointOrder(shadow, model, cp)
	if err != nil || baseOrder != 0 || baseOrder != cold.Order {
		t.Fatal("三CP缺同一真实前驱", err)
	}
	fresh := r10Clone(p)
	var tail []renderTailEntry
	add := func(change editdoc.ChangeSet) {
		t.Helper()
		if change.Terrain == nil {
			t.Fatal("完整恢复尾缺同体Plan")
		}
		info := change.Terrain.Info()
		if info.BeforeOrder != baseOrder+uint64(len(tail)) || info.AfterOrder != info.BeforeOrder+1 {
			t.Fatal("完整恢复尾真实前驱断链", info)
		}
		binding, err := render.BindTerrainPlan(change.Terrain, info.BeforeOrder, info.AfterOrder)
		if err != nil {
			t.Fatal(err)
		}
		copy := change
		tail = append(tail, renderTailEntry{job: change.CommandID, delta: &copy, binding: binding, beforeOrder: info.BeforeOrder, afterOrder: info.AfterOrder})
		r11Publish(t, fresh, change)
	}
	first := r11Maintain(t, fresh, d, "scope1", 7)
	if first.Terrain == nil || first.Terrain.Info().EventKind != editdoc.TerrainEventMaintenance || first.Terrain.Info().BeforeSchedule.Tick != 0 || first.Terrain.Info().AfterSchedule.Tick != 1 || len(first.Terrain.SurfacePatch().ChangedSurfaceCells) == 0 {
		t.Fatal("恢复尾未保真实首维护")
	}
	add(first)
	if _, err = render.NewCliffRecoveryState(fresh.Scene); !errors.Is(err, render.ErrConflict) {
		t.Fatal("首维护后的暖态仍可冒冷checkpoint", err)
	}
	id := [4]byte{'L', 'd', 'r', 'o'}
	variation := int32(7)
	add(r11Brush(t, fresh, d, "ramp", &editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &id, Variation: &variation}, false))
	undo, err := d.Undo(editdoc.Meta{CommandID: "undo", ExpectedRevision: d.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	add(undo)
	snapshot, err := d.TerrainRuntime("doc", d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scheduleWorkerInput(snapshot, r11Request(snapshot.Surface, 99, 2))
	if err != nil {
		t.Fatal(err)
	}
	last, err := d.PlanMaintenance(editdoc.Meta{CommandID: "scope2", ExpectedRevision: d.State().Revision, TerrainOrder: input.AfterOrder}, input)
	if err != nil {
		t.Fatal(err)
	}
	add(last)
	if len(tail) != 4 || tail[0].delta.Terrain != first.Terrain || tail[1].delta.Terrain.Info().EventKind != editdoc.TerrainEventAuthor || tail[2].delta.Terrain != undo.Terrain || tail[3].delta.Terrain != last.Terrain || last.Terrain.Info().AfterOrder != baseOrder+4 {
		t.Fatal("冷三CP后的四条真实完整尾错误")
	}
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cp
	before := bytes.Clone(p.GroundBytes)
	state := p.Cliffs.State
	key := p.Scene.TerrainMaterials.PaletteKey
	if err = prepareRenderRecovery(p, fresh, p.Scene.Revision, shadow, tail, last.Terrain.Info().AfterOrder); err != nil {
		t.Fatal(err)
	}
	if len(fresh.Scene.PendingShadowChanges) != 4 || fresh.Scene.PendingShadowChanges[1].TerrainPlan != tail[1].delta.Terrain || fresh.Ramp.Universe != p.Ramp.Universe || len(fresh.Scene.TerrainMaterials.GroundIDs) != 2 {
		t.Fatal("维护/撤销/完整sticky尾被截")
	}
	if _, err = prepareModelRecovery(clock, model, fresh, p.Scene.Revision); err != nil {
		t.Fatal(err)
	}
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := prepareCliffRecovery(p, fresh, p.Scene.Revision, cp, surface, cp.Info().CatalogHash)
	if err != nil {
		t.Fatal(err)
	}
	candidate.abort()
	if p.Cliffs.State != state || p.Scene.TerrainMaterials.PaletteKey != key || !bytes.Equal(before, p.GroundBytes) {
		t.Fatal("恢复准备污染原owner")
	}
	bad := r10Clone(fresh)
	materials := *bad.Scene.TerrainMaterials
	materials.GroundIDs = append([][4]byte(nil), materials.GroundIDs...)
	materials.GroundIDs[1] = [4]byte{'B', 'A', 'D', '!'}
	bad.Scene.TerrainMaterials = &materials
	if err = prepareRenderRecovery(p, bad, p.Scene.Revision, shadow, tail, last.Terrain.Info().AfterOrder); err == nil {
		t.Fatal("7B同值但保存表漂移未拒")
	}
	if err = prepareRenderRecovery(p, fresh, p.Scene.Revision, shadow, tail[:3], last.Terrain.Info().AfterOrder); err == nil {
		t.Fatal("漏最后scope维护仍冒Q")
	}
	t.Run("Q到安装回执占有worker但不等待首帧", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		q := last.Terrain.Info().AfterOrder
		c := &Controller{ctx: ctx, doc: d, prepared: p, mirrorRevision: p.Scene.Revision, loading: true, generation: 7, terrainQueuedOrder: q, renderTail: append([]renderTailEntry(nil), tail...), events: make(chan event, 1), renderWake: make(chan struct{}), jobs: map[string]Job{"recover": {Action: "recover", generation: 7, order: 200}}}
		seed, err := terrainSeedWorkspace(d, p)
		if err != nil {
			t.Fatal(err)
		}
		credit, err := c.acquireTerrainWorkspace(seed)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer credit.release()
			c.sendInstallation(event{job: "recover", generation: 7, doc: d, prepared: fresh, recoveryCapture: true, recoveryOrder: q, terrainCredit: credit})
		}()
		var install event
		select {
		case install = <-c.events:
		case <-time.After(5 * time.Second):
			t.Fatal("安装事件没有进入owner")
		}
		c.mu.Lock()
		valid := c.recoveryCaptureValidLocked(install)
		c.mu.Unlock()
		if !valid || install.reply == nil {
			t.Fatal("没有冻结实际Q/同generation安装回执")
		}
		select {
		case <-done:
			t.Fatal("只投递事件便释放唯一worker/seed")
		case <-time.After(20 * time.Millisecond):
		}
		// 这里只模拟owner失败清理回执，不伪称运行过GPU安装或present。
		c.finishInstallationEvent(&install, errors.New("受控安装拒绝"))
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("安装清理后还在等待首present，阻塞下一真实维护")
		}
		if install.doc != nil || install.prepared != nil || install.terrainCredit != nil || len(c.renderTail) != 4 || c.terrainQueuedOrder != q {
			t.Fatal("失败清理漏正文/截尾/推进Q")
		}
		for _, held := range c.terrainBudget.work {
			if held != nil {
				t.Fatal("producer与owner最后使用后seed信用仍挂住")
			}
		}
	})
}
