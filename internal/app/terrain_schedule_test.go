package app

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 只执行真实A/桥接/BVH与C信用发布；不冒GPU Apply、quote或frame证明。
func r11AcceptCPUController(t *testing.T, c *Controller, surface *terrainSurface, e event) {
	t.Helper()
	bytes, err := terrainBridgeWorkspace(*e.delta, c.prepared)
	if err != nil {
		t.Fatal(err)
	}
	credit, err := c.acquireTerrainWorkspace(bytes, terrainPreparedRoot(c.prepared))
	if err != nil {
		t.Fatal(err)
	}
	defer credit.release()
	if err = c.retainTerrainPrefix(credit, c.renderTail[:1]); err != nil {
		t.Fatal(err)
	}
	before := c.terrainBudget.baseRoot
	r10PublishAccepted(t, c.prepared, surface, *e.delta)
	c.mu.Lock()
	c.mirrorRevision = e.delta.Revision
	c.renderAppliedLocked(*e.delta)
	if c.terrainBudget.baseRoot != before {
		c.mu.Unlock()
		t.Fatal("切片出队瞬间就退旧anchor/R")
	}
	if _, err = c.terrainInstanceBytesLocked(0, 0); err != nil {
		c.mu.Unlock()
		t.Fatal("handler仍活的完整前缀漏计或重复After+R", err)
	}
	c.mu.Unlock()
	c.commitTerrainCredit(credit, c.prepared, render.TerrainRecoveryQuote{})
}

func TestR86nPendingScheduleCoalescesBeforeOwnerQuote(t *testing.T) {
	p, d := r11Fixture(t)
	before, order := d.State(), p.Cliffs.State.ScheduleInfo().Order
	c := &Controller{doc: d, prepared: p, generation: 3, scheduleWake: make(chan struct{}, 1), jobs: map[string]Job{
		"open": {DocID: "doc"}, "same": {DocID: "doc"},
	}, goals: map[string]frameGoal{
		"open": {ScheduleRequired: true, Camera: 0}, "same": {ScheduleRequired: true, Camera: 1},
	}, bootstrapJob: "open", terrainQueuedOrder: order, terrainAcceptedOrder: order}
	one := r11Request(p.Cliffs.State, 7, 1)
	scope, err := cliff.ScheduleScopeKey(one.Camera, one.Policy)
	if err != nil {
		t.Fatal(err)
	}
	// 只核真实待办资格；false由正式owner继续Quote，不冒本测试已做GPU报价。
	if c.coalesceTerrainSchedule(one, scope, "doc", 3) {
		t.Fatal("首个机会跳过了完整owner报价")
	}
	c.offerTerrainSchedule(one, "doc", 3)
	two := one
	two.CycleSerial = 99
	if !c.coalesceTerrainSchedule(two, scope, "doc", 3) || c.schedulePending == nil || c.schedulePending.request.CycleSerial != 99 || len(c.scheduleWake) != 1 || d.State() != before || c.terrainQueuedOrder != order {
		t.Fatal("同pending未保最新Cycle或重复wake／预分配Order")
	}
	if _, exists := c.goals["open"]; exists || c.goals["same"].ScopeKey != render.AssetKey(scope) {
		t.Fatal("报价前没有按原wanted更新维护目标")
	}
	frozen := c.takeTerrainSchedule()
	three := two
	three.CycleSerial = 103
	if frozen == nil || frozen.request.CycleSerial != 99 || c.coalesceTerrainSchedule(three, scope, "doc", 3) {
		t.Fatal("worker取走后新机会仍跳过完整报价")
	}
	c.offerTerrainSchedule(three, "doc", 3)
	changed := three
	changed.CycleSerial = 104
	changed.Camera.CameraRevision++
	changedScope, err := cliff.ScheduleScopeKey(changed.Camera, changed.Policy)
	if err != nil {
		t.Fatal(err)
	}
	if c.coalesceTerrainSchedule(changed, changedScope, "doc", 3) || c.schedulePending.request.CycleSerial != 103 || frozen.request.CycleSerial != 99 {
		t.Fatal("新wanted跳过报价或覆盖了已开始维护")
	}
	policy := three
	policy.CycleSerial = 105
	policy.Policy.Key[0] ^= 1
	if c.coalesceTerrainSchedule(policy, scope, "doc", 3) || c.coalesceTerrainSchedule(three, scope, "doc", 4) || c.coalesceTerrainSchedule(three, scope, "other", 3) || c.schedulePending.request.CycleSerial != 103 {
		t.Fatal("policy／Doc／代次改变仍替换已排队机会")
	}
	c.offerTerrainSchedule(changed, "doc", 3)
	next := c.takeTerrainSchedule()
	if next == nil || next.request != changed || frozen.request != two || d.State() != before || c.terrainAcceptedOrder != order {
		t.Fatal("新wanted原入队路径丢失或改变了真实作者／维护前驱")
	}
}

func TestR11ControllerRampScheduleOwnerInputAndScopeQueue(t *testing.T) {
	for _, size := range []int{33, 65} {
		t.Run(fmt.Sprintf("真逻辑冷%d点及连续clean维护", size), func(t *testing.T) {
			p, d := r10AppFixtureSized(t, false, size, true)
			count := uint32((size - 1) / 4 * ((size - 1) / 4))
			if count != 64 && count != 256 || !p.Cliffs.State.LogicalCold() || p.Cliffs.State.ScheduleInfo().Tick != 0 {
				t.Fatal("独立64/256物理块或初根不符")
			}
			surface, err := newTerrainSurface(p)
			if err != nil {
				t.Fatal(err)
			}
			owner := &Controller{ctx: context.Background(), doc: d, prepared: p, generation: 1, events: make(chan event, 4), jobs: map[string]Job{}, renderWake: make(chan struct{}), surface: surface, mirrorRevision: 1}
			var cleanR uint64
			for step := uint32(1); step <= 4; step++ {
				// 同相机clean机会已是空操作（R87）；每步换相机版本，保持连续clean维护。
				request := r11Request(p.Cliffs.State, uint64(step)*7, uint64(step))
				request.Camera.Rect = [4]float32{-16384, -16384, 16384, 16384}
				for face := range request.Camera.Planes {
					request.Camera.Planes[face][3] = -16384
				}
				owner.runTerrainSchedule(&terrainScheduleWork{request: request, docID: "doc", generation: 1})
				select {
				case e := <-owner.events:
					if e.delta == nil || e.delta.Terrain == nil || owner.renderBlocked {
						t.Fatal("维护没有canonical完整Plan", owner.lastError)
					}
					i := e.delta.Terrain.Info()
					schedule := e.delta.Terrain.SchedulePatch()
					if i.BeforeOrder != uint64(step-1) || i.AfterOrder != uint64(step) || i.AfterSchedule.Tick != step || i.AfterSchedule.PhysicalCount != count || i.AfterSchedule.ResidentCount != count || i.RetainedBytes > terrainCandidateBytes {
						t.Fatal("较大维护Order/Tick/真实物理域或正式预算不符", i)
					}
					for _, chunk := range e.delta.Terrain.AfterSurface().ScheduleChunks() {
						if chunk.LastUse != step-1 || chunk.Flags&3 != 3 || !chunk.CachePresent {
							t.Fatal("clean未保原LastUse/驻留/cache", chunk)
						}
					}
					if step > 1 {
						if len(schedule.Rebuilt)+len(schedule.Destroyed)+len(schedule.CacheCreated)+len(schedule.CacheRetired) != 0 || e.delta.Terrain.BudgetExportCosts().SurfaceOwnedBytes != 0 {
							t.Fatal("clean伪造Build/导出")
						}
						if step > 2 && i.RetainedBytes != cleanR {
							t.Fatal("累计Copied再次混入最终R", cleanR, i.RetainedBytes)
						}
						cleanR = i.RetainedBytes
					}
					r11AcceptCPUController(t, owner, surface, e)
					if owner.terrainBudget.baseRoot.Surface != p.Cliffs.State || len(owner.renderTail) != 0 {
						t.Fatal("最后使用结束未换真实accepted基底")
					}
				default:
					t.Fatal(">27 active仍被固定收费/静默丢弃", owner.lastError)
				}
			}
		})
	}
	t.Run("已开始维护的预算拒绝有明确阶段", func(t *testing.T) {
		p, d := r11Fixture(t)
		before := d.State()
		order := p.Cliffs.State.ScheduleInfo().Order
		owner := &Controller{ctx: context.Background(), doc: d, prepared: p, generation: 1, terrainQueuedOrder: order, terrainAcceptedOrder: order, events: make(chan event, 1), jobs: map[string]Job{}, renderWake: make(chan struct{})}
		owner.terrainBudget.owner.TerrainOwnedBytes = cliff.InstanceBudgetBytes
		// fixture已按相机1维护；换相机才是需预扣的真实维护（R87起同相机空闲不发起）。
		owner.runTerrainSchedule(&terrainScheduleWork{request: r11Request(p.Cliffs.State, 7, 2), docID: "doc", generation: 1})
		if !owner.renderBlocked || !strings.Contains(owner.lastError, "维护候选预扣") || d.State() != before || owner.terrainQueuedOrder != order || len(owner.events) != 0 {
			t.Fatal("已开始维护被reserve失败静默吞掉或先改逻辑", owner.lastError)
		}
	})
	t.Run("同Doc断前缀不能被CAS分类静默吞掉", func(t *testing.T) {
		p, d := r11Fixture(t)
		order := p.Cliffs.State.ScheduleInfo().Order
		change := r11Brush(t, p, d, "uncovered-prefix", &editdoc.RampMaterial{Kind: editdoc.RampKeep}, false)
		owner := &Controller{ctx: context.Background(), doc: d, prepared: p, generation: 1, terrainQueuedOrder: order, terrainAcceptedOrder: order, events: make(chan event, 1), jobs: map[string]Job{}, renderWake: make(chan struct{})}
		before := d.State()
		owner.runTerrainSchedule(&terrainScheduleWork{request: r11Request(p.Cliffs.State, 7, 1), docID: "doc", generation: 1})
		if !owner.renderBlocked || !strings.Contains(owner.lastError, "维护候选预扣") || d.State() != before || change.Terrain == nil || owner.terrainQueuedOrder != order {
			t.Fatal("同Doc真实断前缀未报阶段或尝试补抽/提交", owner.lastError)
		}
		owner.renderBlocked = false
		owner.generation = 2
		owner.lastError = ""
		owner.runTerrainSchedule(&terrainScheduleWork{request: r11Request(p.Cliffs.State, 8, 1), docID: "doc", generation: 1})
		if owner.renderBlocked || owner.lastError != "" || d.State() != before {
			t.Fatal("已经更代的旧Doc机会反而污染新owner失败状态")
		}
	})
	t.Run("逻辑初根无发布且首维护才激活局部BVH", func(t *testing.T) {
		p, d := r10AppFixtureKind(t, false, true)
		state := p.Cliffs.State
		if !state.LogicalCold() || state.ScheduleInfo().Tick != 0 || state.Info().SlotCount != 0 || p.Blight.State.Cost().QuadCount != 0 {
			t.Fatal("初根先eager再伪装调度", state.Info(), state.ScheduleInfo())
		}
		surface, err := newTerrainSurface(p)
		if err != nil || surface == nil || surface.root < 0 || surface.nodes[surface.root].padding[0] != 0 {
			t.Fatal("未执行ground被提前纳入拾取", err)
		}
		maintenance := r11Maintain(t, p, d, "first-real-maintenance", 1)
		if maintenance.Terrain == nil || maintenance.Terrain.Info().BeforeSchedule.Tick != 0 || maintenance.Terrain.Info().AfterSchedule.Tick != 1 || len(maintenance.Terrain.SurfacePatch().ChangedSurfaceCells) == 0 {
			t.Fatal("首维护没有真实执行发布域")
		}
		r10PublishAccepted(t, p, surface, maintenance)
		if surface.state != maintenance.Terrain.AfterSurface() || surface.nodes[surface.root].padding[0] == 0 || p.Cliffs.State.ScheduleInfo().VisibleExecutedThroughOrder < maintenance.Terrain.Info().AfterSchedule.RequiredAuthorOrder {
			t.Fatal("接纳后没有按真实局部域激活／覆盖")
		}
	})
	p, d := r11Fixture(t)
	before := d.State()
	if err := terrainInstanceAllowance(p, nil, 0, cliff.InstanceBudgetBytes); err != editdoc.ErrHistoryBudget {
		t.Fatal("恢复比较容器未前置扣账", err)
	}
	order := p.Cliffs.State.ScheduleInfo().Order
	c := &Controller{ctx: context.Background(), doc: d, prepared: p, generation: 3, scheduleWake: make(chan struct{}, 1), events: make(chan event, 8), jobs: map[string]Job{}, renderWake: make(chan struct{}), terrainQueuedOrder: order, terrainAcceptedOrder: order}
	one := r11Request(p.Cliffs.State, 7, 1)
	two := r11Request(p.Cliffs.State, 99, 2)
	c.offerTerrainSchedule(one, "doc", 3)
	c.offerTerrainSchedule(two, "doc", 3)
	if len(c.scheduleWake) != 1 || c.terrainQueuedOrder != order || d.State() != before {
		t.Fatal("未投递机会分配Order/Tick或队列无界")
	}
	frozen := c.takeTerrainSchedule()
	if frozen == nil || frozen.request.CycleSerial != 99 {
		t.Fatal("未开始机会没有合并最新")
	}
	// worker开始后新view不取消它；先按真实根提交scope2，再排scope3。
	three := r11Request(p.Cliffs.State, 103, 3)
	c.offerTerrainSchedule(three, "doc", 3)
	c.runTerrainSchedule(frozen)
	first := <-c.events
	if !first.maintenance || first.delta == nil || len(c.renderTail) != 1 {
		t.Fatal("实际维护没有完整尾")
	}
	info := first.delta.Terrain.Info()
	scope, _ := cliff.ScheduleScopeKey(two.Camera, two.Policy)
	if info.EventKind != editdoc.TerrainEventMaintenance || info.BeforeOrder != order || info.AfterOrder != order+1 || info.CommittedScopeKey != scope || info.AfterSchedule.Tick != info.BeforeSchedule.Tick+1 {
		t.Fatal("旧scope合法历史前缀/旧Tick输入错误", info)
	}
	next := c.takeTerrainSchedule()
	if next == nil || next.request.CycleSerial != 103 {
		t.Fatal("worker期间丢掉最新机会")
	}
	c.runTerrainSchedule(next)
	second := <-c.events
	if second.delta.Terrain.Info().BeforeOrder != info.AfterOrder || second.delta.Terrain.Info().AfterOrder != info.AfterOrder+1 || len(c.renderTail) != 2 {
		t.Fatal("CycleSerial跳号冒Order或历史前驱断链")
	}
	for _, tail := range c.renderTail {
		if tail.binding == nil || tail.bindingError != nil {
			t.Fatal("维护重签/绑定错误", tail.bindingError)
		}
	}
	snapshot, err := d.TerrainRuntime("doc", d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scheduleWorkerInput(snapshot, three)
	if err != nil || input.Tick != snapshot.Schedule.Tick || input.BeforeOrder != snapshot.Schedule.Order || input.AfterOrder != input.BeforeOrder+1 {
		t.Fatal("owner预分配逻辑状态", err)
	}
	c.renderBlocked = true
	c.offerTerrainSchedule(one, "doc", 3)
	if c.schedulePending != nil {
		t.Fatal("失败后继续新写")
	}
	t.Run("Open首可用目标只在实际维护后冻结", func(t *testing.T) {
		p, d := r11Fixture(t)
		maintenance := r11Maintain(t, p, d, "open-ready", 2)
		r11Publish(t, p, maintenance)
		info := maintenance.Terrain.Info()
		scope := render.AssetKey(info.AfterSchedule.ScopeKey)
		status := render.Status{Scene: 1, LastToken: 7, EnvironmentRevision: 1, View: render.ViewState{Revision: 1, Width: 1280, Height: 780}, TerrainScope: render.TerrainScopeStatus{DesiredScopeKey: scope, AcceptedScopeKey: scope, AuthorKey: render.AssetKey(info.AfterAuthorKey), PaletteKey: render.AssetKey(info.AfterPaletteKey), Order: info.AfterOrder, CoverageKey: render.AssetKey(info.AfterSchedule.CoverageKey)}}
		owner := &Controller{doc: d, prepared: p, loading: true, generation: 4, bootstrapJob: "open", jobs: map[string]Job{"open": {ID: "open", Action: "open", DocID: "doc", Revision: 1, generation: 4}}, goals: map[string]frameGoal{}, camera: Camera{Revision: 1}, width: 1280, height: 780, playback: r3ClockFixture()}
		e := event{maintenance: true, delta: &maintenance, generation: 4}
		pending := status
		pending.TerrainScope.ScopePending = true
		owner.armBootstrapGoalStatus(e, status, pending)
		if len(owner.goals) != 0 {
			t.Fatal("API/旧scope接纳即冻结Open")
		}
		owner.armBootstrapGoalStatus(e, status, status)
		goal, ok := owner.goals["open"]
		if !ok || !owner.loading || owner.jobs["open"].Revision != maintenance.Revision || goal.AfterToken != 7 {
			t.Fatal("未绑定真实首维护结果")
		}
		later := status
		later.LastToken = 99
		owner.armBootstrapGoalStatus(e, later, later)
		if owner.goals["open"].AfterToken != 7 {
			t.Fatal("同作者后续维护反复抬Token门导致永久等待")
		}
	})
	// loading是首可用背压；公网作者不能越过首维护/新帧。
	c.renderBlocked = false
	c.loading = true
	c.queue = make(chan work, 64)
	if _, err = c.Submit(Command{ID: "too-early", DocID: "doc", ExpectedRevision: d.State().Revision, Action: "undo"}); err != editdoc.ErrBusy {
		t.Fatal("首维护未呈现即允许作者", err)
	}
}
