package app

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func TestR11ControllerRampScheduleOwnerInputAndScopeQueue(t *testing.T) {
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
