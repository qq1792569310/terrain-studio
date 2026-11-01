package app

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

// 暂停静置：owner每tick都投递维护机会；无作者变化且无待办时worker必须空操作，
// 不预扣、不推进Order/Tick、不发delta（因而不重发布FX），作者编辑与相机变化仍正常维护。
func TestR87ControllerIdleMaintenanceIsNoop(t *testing.T) {
	p, d := r10AppFixtureKind(t, false, true)
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	owner := &Controller{ctx: context.Background(), doc: d, prepared: p, generation: 1, events: make(chan event, 4), jobs: map[string]Job{}, renderWake: make(chan struct{}), surface: surface, mirrorRevision: p.Scene.Revision}
	cycle := uint64(0)
	run := func(revision uint64) bool {
		t.Helper()
		cycle++
		owner.runTerrainSchedule(&terrainScheduleWork{request: r11Request(p.Cliffs.State, cycle, revision), docID: "doc", generation: 1})
		if owner.renderBlocked || owner.lastError != "" {
			t.Fatal("维护失败", owner.lastError)
		}
		select {
		case e := <-owner.events:
			r11AcceptCPUController(t, owner, surface, e)
			return true
		default:
			return false
		}
	}
	// 真实待办（冷构造、相机或作者变化）收敛后才进入空闲；收敛有界。
	settle := func(revision uint64) {
		t.Helper()
		for n := 0; run(revision); n++ {
			if n == 4 {
				t.Fatal("同相机维护不收敛")
			}
		}
	}
	idle := func(revision uint64) {
		t.Helper()
		state, order := d.State(), owner.terrainQueuedOrder
		for n := 0; n < 5000; n++ {
			if run(revision) {
				t.Fatal("空维护仍发布delta", n)
			}
		}
		if d.State() != state || owner.terrainQueuedOrder != order || owner.renderReserved != 0 || len(owner.renderTail) != 0 {
			t.Fatal("空维护推进了Order/Doc或遗留预扣", d.State(), state)
		}
	}
	settle(1)
	idle(1)

	// 相机变化仍是一笔真实维护，Order只进一。
	order := d.State().TerrainOrder
	if !run(2) || d.State().TerrainOrder != order+1 {
		t.Fatal("相机变化未维护", d.State().TerrainOrder, order)
	}
	settle(2)
	idle(2)

	// 作者编辑之后的后继维护照常推进，再回到空闲。
	if err = owner.reserveRenderSlot(context.Background(), "doc", 1); err != nil {
		t.Fatal(err)
	}
	height, err := d.Apply(editdoc.Meta{CommandID: "r87-height", ExpectedRevision: d.State().Revision, TerrainOrder: p.Cliffs.State.ScheduleInfo().Order + 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 4}}})
	if err != nil || height.Terrain == nil {
		t.Fatal("作者高度编辑失败", err)
	}
	owner.queueRenderDelta("r87-height", 1, &height, true)
	r11AcceptCPUController(t, owner, surface, event{job: "r87-height", generation: 1, delta: &height})
	author := height.Terrain.Info().AfterOrder
	if !run(2) || d.State().TerrainOrder != author+1 {
		t.Fatal("作者编辑后的后继维护未执行", d.State().TerrainOrder, author)
	}
	settle(2)
	idle(2)

	// 首可用Open/恢复尚未绑定首维护目标时仍要维护；同相机恢复否则永远等不到首维护。
	owner.bootstrapJob = "recover"
	if !run(2) {
		t.Fatal("首可用恢复的首维护被当作空闲跳过")
	}
	owner.goals = map[string]frameGoal{"recover": {}}
	if run(2) {
		t.Fatal("首维护目标已绑定后仍发起空维护")
	}
}
