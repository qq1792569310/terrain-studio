package app

import (
	"bytes"
	"context"
	"math"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func r12NoiseController(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document) (*Controller, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	order := p.Cliffs.State.ScheduleInfo().Order
	c := &Controller{ctx: ctx, cancel: cancel, doc: d, prepared: p, generation: 1, mirrorRevision: p.Scene.Revision, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}, renderWake: make(chan struct{}), terrainQueuedOrder: order, terrainAcceptedOrder: order}
	started := false
	t.Cleanup(func() {
		cancel()
		if started {
			<-c.done
		}
	})
	return c, func() {
		if started {
			t.Fatal("Noise测试worker不得重复启动")
		}
		started = true
		go c.worker()
	}
}

func r12NoiseJob(t *testing.T, c *Controller, id string) Job {
	t.Helper()
	j := r8WaitJob(t, c, id, func(j Job) bool { return j.Status != "queued" && j.Status != "running" })
	if j.Status == "failed" {
		t.Fatal("Noise作业失败", j.Error)
	}
	return j
}

func r12NoiseEvent(t *testing.T, c *Controller) event {
	t.Helper()
	select {
	case e := <-c.events:
		if e.delta == nil || e.delta.Terrain == nil {
			t.Fatal("Noise缺完整同体地形尾")
		}
		return e
	case <-time.After(5 * time.Second):
		t.Fatal("Noise作者提交后未交接完整尾")
		return event{}
	}
}

// 本合同执行真实作者、队列和CPU发布；不把模拟B接纳写成GPU或present证据。
func TestR12ControllerNoiseQueueOwnsPayloadAndPublishesPlan(t *testing.T) {
	p, d := r11Fixture(t)
	before := p.Cliffs.State
	initial := bytes.Clone(p.GroundBytes)
	c, start := r12NoiseController(t, p, d)
	body := &editdoc.BrushBegin{StrokeID: "noise", Tool: editdoc.BrushNoise, RulesID: p.Rules.ID, Size: 2, Shape: editdoc.BrushSquare}
	begin, err := c.Submit(Command{ID: "noise-b", DocID: "doc", ExpectedRevision: 1, Action: "brush.begin", BrushBegin: body})
	if err != nil {
		t.Fatal(err)
	}
	// worker尚未启动，确保这里检验真实Submit的自有副本，而非时序碰巧未见改动。
	body.Tool, body.Size, body.RulesID = editdoc.BrushRaise, 8, "已改调用者正文"
	start()
	r12NoiseJob(t, c, begin.ID)
	stampBody := editdoc.BrushStamp{StrokeID: "noise", Sequence: 1, World: [2]float64{-512, -512}, Shift: true}
	original := stampBody
	stampCommand := Command{ID: "noise-s", DocID: "doc", ExpectedRevision: 1, Action: "brush.stamp", BrushStamp: &stampBody}
	stamp, err := c.Submit(stampCommand)
	if err != nil {
		t.Fatal(err)
	}
	stampBody.World = [2]float64{math.NaN(), math.Inf(1)}
	job := r12NoiseJob(t, c, stamp.ID)
	e := r12NoiseEvent(t, c)
	if job.Status != "author_committed" || job.Receipt != nil || !job.PresentedUTC.IsZero() || job.TerrainRuntime == nil || job.TerrainRuntime.Ramp {
		t.Fatal("Noise接纳被冒作已呈现或被误分成坡道", job)
	}
	info := e.delta.Terrain.Info()
	if e.delta.Noop || len(e.delta.Points) == 0 || info.RandomDraws != 9 || info.BaseRevision != 1 || info.Revision != 2 || p.Cliffs.State != before || !bytes.Equal(initial, p.GroundBytes) {
		t.Fatal("Noise实际九次抽样、作者版本或发布前隔离错误", info)
	}
	converted, err := bridgeDelta(*e.delta, p, 1)
	if err != nil || converted.TerrainChanges != render.TerrainChangeHeightLow14 || converted.TerrainPlan != e.delta.Terrain {
		t.Fatal("Noise未走既有low14同体桥接", err)
	}
	for _, point := range e.delta.Points {
		if (point.Before[1]^point.After[1])&0xc0 != 0 || !bytes.Equal(point.Before[2:], point.After[2:]) {
			t.Fatal("Noise桥接扩大作者位", point)
		}
	}
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	r11AcceptCPUController(t, c, surface, e)
	if p.Cliffs.State != e.delta.Terrain.AfterSurface() || p.Scene.Revision != 2 || bytes.Equal(initial, p.GroundBytes) || len(c.renderTail) != 0 {
		t.Fatal("CPU成功接纳未发布同版作者/表面或未释放完整尾")
	}
	end, err := c.Submit(Command{ID: "noise-e", DocID: "doc", ExpectedRevision: 2, Action: "brush.end", BrushEnd: &editdoc.BrushEnd{StrokeID: "noise", LastSequence: 1}})
	if err != nil {
		t.Fatal(err)
	}
	r12NoiseJob(t, c, end.ID)
	state := d.State()
	stampCommand.BrushStamp = &original
	replay, err := c.Submit(stampCommand)
	if err != nil {
		t.Fatal(err)
	}
	replayed := r12NoiseJob(t, c, replay.ID)
	if !replayed.Replayed || replayed.Status != "completed" || replayed.Receipt != nil || d.State() != state || len(c.renderTail) != 0 {
		t.Fatal("Noise幂等重放重写作者或重排渲染", replayed)
	}
	select {
	case <-c.events:
		t.Fatal("Noise幂等重放重新发布delta")
	default:
	}
}

// 真实槽位背压先于A事务；无GPU的失败与恢复准备只证明CPU边界和完整有序尾。
func TestR12ControllerNoiseBackpressureAndRecoveryKeepAuthorState(t *testing.T) {
	p, d := r10AppFixtureKind(t, false, true)
	cold := r10Clone(p)
	cp, err := render.NewCliffRecoveryState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	first := r11Maintain(t, p, d, "noise-initial", 1)
	r11Publish(t, p, first)
	c, start := r12NoiseController(t, p, d)
	start()
	// 历史预算政策须在任何笔画前绑定（同产品Open）；笔画经唯一队列开始，不在Doc上直接Begin。
	begin, err := c.Submit(Command{ID: "noise-b", DocID: "doc", ExpectedRevision: 1, Action: "brush.begin", BrushBegin: &editdoc.BrushBegin{StrokeID: "noise", Tool: editdoc.BrushNoise, RulesID: p.Rules.ID, Size: 2, Shape: editdoc.BrushSquare}})
	if err != nil {
		t.Fatal(err)
	}
	r12NoiseJob(t, c, begin.ID)
	for n := 0; n < maxRenderTail; n++ {
		if err = c.reserveRenderSlot(c.ctx, "doc", 1); err != nil {
			t.Fatal(err)
		}
	}
	before := d.State()
	stamp, err := c.Submit(Command{ID: "noise-s", DocID: "doc", ExpectedRevision: 1, Action: "brush.stamp", BrushStamp: &editdoc.BrushStamp{StrokeID: "noise", Sequence: 1, World: [2]float64{-512, -512}}})
	if err != nil {
		t.Fatal(err)
	}
	r8WaitJob(t, c, stamp.ID, func(j Job) bool { return j.Status == "running" })
	select {
	case <-c.events:
		t.Fatal("四槽占用时已发布Noise")
	case <-time.After(20 * time.Millisecond):
	}
	if d.State() != before {
		t.Fatal("Noise在取得渲染槽前已改作者或手势")
	}
	for n := 0; n < maxRenderTail; n++ {
		c.releaseRenderReservation()
	}
	r12NoiseJob(t, c, stamp.ID)
	e := r12NoiseEvent(t, c)
	state := d.State()
	if e.delta.Terrain.Info().RandomDraws != 9 || state.Revision != 2 || len(c.renderTail) != 1 {
		t.Fatal("背压解除后Noise没有一次完整提交")
	}
	if err = c.apply(e); err == nil || !c.renderBlocked || d.State() != state || len(c.renderTail) != 1 || c.renderTail[0].delta != e.delta {
		t.Fatal("Apply失败丢作者或完整Noise尾", err)
	}
	if err = c.reserveRenderSlot(c.ctx, "doc", 1); err == nil {
		t.Fatal("画面失败后仍放行新作者写")
	}
	end, err := c.Submit(Command{ID: "noise-e", DocID: "doc", ExpectedRevision: 2, Action: "brush.end", BrushEnd: &editdoc.BrushEnd{StrokeID: "noise", LastSequence: 1}})
	if err != nil {
		t.Fatal(err)
	}
	r12NoiseJob(t, c, end.ID)
	fresh := r10Clone(p)
	r11Publish(t, fresh, *e.delta)
	firstInfo := first.Terrain.Info()
	binding, err := render.BindTerrainPlan(first.Terrain, firstInfo.BeforeOrder, firstInfo.AfterOrder)
	if err != nil {
		t.Fatal(err)
	}
	tail := []renderTailEntry{{job: first.CommandID, delta: &first, binding: binding, beforeOrder: firstInfo.BeforeOrder, afterOrder: firstInfo.AfterOrder}, c.renderTail[0]}
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cp
	order := e.delta.Terrain.Info().AfterOrder
	if err = prepareRenderRecovery(cold, fresh, cold.Scene.Revision, shadow, tail, order); err != nil {
		t.Fatal(err)
	}
	if len(fresh.Scene.PendingShadowChanges) != 2 || fresh.Scene.PendingShadowChanges[1].TerrainPlan != e.delta.Terrain || fresh.Cliffs.State != e.delta.Terrain.AfterSurface() {
		t.Fatal("恢复截掉Noise/首维护或改了暖表面")
	}
	if _, err = prepareModelRecovery(clock, model, fresh, cold.Scene.Revision); err != nil {
		t.Fatal(err)
	}
	surface, err := newTerrainSurface(cold)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := prepareCliffRecovery(cold, fresh, cold.Scene.Revision, cp, surface, cp.Info().CatalogHash)
	if err != nil {
		t.Fatal(err)
	}
	candidate.abort()
	bad := r10Clone(fresh)
	if err = prepareRenderRecovery(cold, bad, cold.Scene.Revision, shadow, tail[:1], order); err == nil {
		t.Fatal("缺Noise尾仍宣称恢复到当前目标")
	}
	if d.State().Revision != 2 || len(c.renderTail) != 1 || p.Cliffs.State != first.Terrain.AfterSurface() || !bytes.Equal(p.GroundBytes, cold.GroundBytes) {
		t.Fatal("恢复准备反改当前作者/旧owner/规范尾")
	}
}
