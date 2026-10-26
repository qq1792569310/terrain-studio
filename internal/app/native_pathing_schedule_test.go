package app

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 宿主CPU合同走真实准备／能力安装、worker维护与typed恢复尾；不冒GPU执行。
func TestR21ControllerPathingMaintenanceAndWarmTail(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("真实Stage与暖尾Native%t", native), func(t *testing.T) {
			p, d := r10AppFixtureSizedNative(t, false, 17, native, true)
			surface, err := newTerrainSurface(p)
			if err != nil {
				t.Fatal(err)
			}
			checkpoint, err := render.NewCliffRecoveryState(p.Scene)
			if err != nil {
				t.Fatal(err)
			}
			clock, model, shadow, err := prepareColdModelState(p)
			if err != nil {
				t.Fatal(err)
			}
			cpInfo := checkpoint.Info()
			// 三checkpoint的基底与目标暖镜像分开；完整尾必须从原版本重放。
			base := r10Clone(p)
			baseSurface, err := newTerrainSurface(base)
			if err != nil {
				t.Fatal(err)
			}
			baseState, baseSchedule := base.Cliffs.State.Info(), base.Cliffs.State.ScheduleInfo()
			// 旧legacy CPU helper未发布Plan.NativeAfter；这里沿生产顺序发布完整候选。
			publishFull := func(change editdoc.ChangeSet) {
				t.Helper()
				converted, e := bridgeDelta(change, p, p.Scene.Revision)
				if e != nil {
					t.Fatal(e)
				}
				plan, e := planTerrainDelta(surface, p, converted)
				if e != nil {
					t.Fatal(e)
				}
				publishWaterMirror(p, nil, change.Terrain)
				publishTerrainMirror(p, plan, change.Terrain.AfterSurface())
				p.Scene.Blight.State = change.Terrain.AfterBlight()
				p.Blight.State = p.Scene.Blight.State
				updatePreparedMirror(p, change)
				p.Scene.Revision = change.Revision
				if after := change.Terrain.NativeAfter(); after != nil && (p.Scene.NativePoints == nil || p.Scene.NativePoints.Info().Key != after.Info().Key) {
					t.Fatal("同体Plan的Native没有随完整发布推进")
				}
			}
			var tail []renderTailEntry
			appendPlan := func(change editdoc.ChangeSet, publish bool) {
				t.Helper()
				if change.Terrain == nil {
					t.Fatal("缺真实完整计划")
				}
				i := change.Terrain.Info()
				if i.BeforeOrder != uint64(len(tail)) || i.AfterOrder != i.BeforeOrder+1 {
					t.Fatal("宿主尾前驱断链", i)
				}
				binding, e := render.BindTerrainPlan(change.Terrain, i.BeforeOrder, i.AfterOrder)
				if e != nil {
					t.Fatal(e)
				}
				copy := change
				tail = append(tail, renderTailEntry{job: change.CommandID, delta: &copy, binding: binding, beforeOrder: i.BeforeOrder, afterOrder: i.AfterOrder})
				if publish {
					publishFull(change)
				}
			}
			maintain := func(cycle uint64) editdoc.ChangeSet {
				t.Helper()
				order := p.Cliffs.State.ScheduleInfo().Order
				owner := &Controller{ctx: context.Background(), doc: d, prepared: p, generation: 1, events: make(chan event, 1), jobs: map[string]Job{}, renderWake: make(chan struct{}), surface: surface, mirrorRevision: p.Scene.Revision, terrainQueuedOrder: order, terrainAcceptedOrder: order}
				owner.runTerrainSchedule(&terrainScheduleWork{request: r11Request(p.Cliffs.State, cycle, 1), docID: d.State().DocID, generation: 1})
				select {
				case e := <-owner.events:
					if owner.renderBlocked || !e.maintenance || e.delta == nil || len(owner.renderTail) != 1 || owner.renderTail[0].delta.Terrain != e.delta.Terrain {
						t.Fatal("worker未发布同体维护尾", owner.lastError)
					}
					workspace, err := terrainBridgeWorkspace(*e.delta, p)
					if err != nil {
						t.Fatal(err)
					}
					credit, err := owner.acquireTerrainWorkspace(workspace, terrainPreparedRoot(p))
					if err != nil {
						t.Fatal(err)
					}
					defer credit.release()
					if err = owner.retainTerrainPrefix(credit, owner.renderTail[:1]); err != nil {
						t.Fatal(err)
					}
					beforeAnchor := owner.terrainBudget.baseRoot
					publishFull(*e.delta)
					owner.mu.Lock()
					owner.mirrorRevision = e.delta.Revision
					owner.renderAppliedLocked(*e.delta)
					if owner.terrainBudget.baseRoot != beforeAnchor {
						owner.mu.Unlock()
						t.Fatal("出队时提前退休仍被handler持有的基底")
					}
					_, err = owner.terrainInstanceBytesLocked(0, 0)
					owner.mu.Unlock()
					if err != nil {
						t.Fatal("完整Native发布后活并集计费失败", err)
					}
					owner.commitTerrainCredit(credit, p, render.TerrainRecoveryQuote{})
					if len(owner.renderTail) != 0 || owner.terrainAcceptedOrder != e.delta.Terrain.Info().AfterOrder {
						t.Fatal("真实发布未消费完整前缀与信用")
					}
					return *e.delta
				default:
					t.Fatal("真实维护没有完成事件", owner.lastError)
				}
				return editdoc.ChangeSet{}
			}
			readWPM := func() []byte {
				t.Helper()
				state := d.State()
				v, e := d.ReadPathing(state.Revision, [4]int{0, 0, 63, 63})
				if e != nil {
					t.Fatal(e)
				}
				return append([]byte(nil), v.Cells...)
			}
			initial := maintain(7)
			if len(initial.Terrain.SchedulePatch().PathingChunks) != 0 || d.State().PathingTouched {
				t.Fatal("冷前置Build全清不能伪造层消费")
			}
			appendPlan(initial, false)
			beforeWPM, beforeTouched := readWPM(), d.State().PathingTouched
			beforeKeys := make([]cliff.Key, 16)
			for _, c := range p.Cliffs.State.ScheduleChunks() {
				beforeKeys[c.ID] = c.ExecutedWPMKey
			}
			height, err := d.Apply(editdoc.Meta{CommandID: "r21-host-height", ExpectedRevision: d.State().Revision, TerrainOrder: p.Cliffs.State.ScheduleInfo().Order + 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 4}}})
			if err != nil || height.Noop || height.Terrain == nil || len(height.Pathing) != 0 || !bytes.Equal(readWPM(), beforeWPM) || d.State().PathingTouched != beforeTouched {
				t.Fatal("作者即时兼容边界改变", err)
			}
			frozen := terrainRuntimeSummary(height.Terrain)
			frozenValue := *frozen
			public := cloneDelta(height)
			if public.Terrain != nil || len(public.Points) != 1 || len(public.Pathing) != 0 || public.Replayed {
				t.Fatal("公开作者摘要未冻结真实返回边界")
			}
			pending100 := false
			for _, c := range height.Terrain.AfterSurface().ScheduleChunks() {
				pending100 = pending100 || c.Dirty&0x100 != 0
				if c.ExecutedWPMKey != beforeKeys[c.ID] {
					t.Fatal("作者提前伪装维护执行键")
				}
			}
			if !pending100 {
				t.Fatal("正向高度缺真实0100")
			}
			appendPlan(height, true)
			maintenance := maintain(11)
			info, patch := maintenance.Terrain.Info(), maintenance.Terrain.SchedulePatch()
			if info.EventKind != editdoc.TerrainEventMaintenance || info.BeforeOrder != frozen.AfterOrder || info.AfterSchedule.Tick <= frozen.AfterSchedule.Tick || len(patch.PathingChunks) == 0 || !d.State().PathingTouched {
				t.Fatal("worker未按真实后继M执行", info)
			}
			for _, id := range patch.PathingChunks {
				chunk := maintenance.Terrain.AfterSurface().ScheduleChunks()[id]
				if chunk.ExecutedWPMKey == (cliff.Key{}) || chunk.Dirty&0x100 != 0 {
					t.Fatal("实际消费未清位或未绑定实际执行键", chunk)
				}
			}
			if *frozen != frozenValue || len(public.Pathing) != 0 {
				t.Fatal("后继M回填了早先冻结的Job摘要")
			}
			appendPlan(maintenance, false)
			warm, warmWPM := d.State(), readWPM()
			fresh := r10Clone(p)
			fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, checkpoint
			if err = prepareRenderRecovery(base, fresh, base.Scene.Revision, shadow, tail, info.AfterOrder); err != nil {
				t.Fatal(err)
			}
			if len(fresh.Scene.PendingShadowChanges) != 3 || fresh.Scene.PendingShadowChanges[2].TerrainPlan != maintenance.Terrain || d.State() != warm || !bytes.Equal(readWPM(), warmWPM) || checkpoint.Info() != cpInfo {
				t.Fatal("恢复丢同体尾／重绑暖WPM／消耗旧CP")
			}
			if _, err = prepareModelRecovery(clock, model, fresh, base.Scene.Revision); err != nil {
				t.Fatal(err)
			}
			candidate, e := prepareCliffRecovery(base, fresh, base.Scene.Revision, checkpoint, baseSurface, cpInfo.CatalogHash)
			if e != nil {
				t.Fatal(e)
			}
			candidate.abort()
			if !reflect.DeepEqual(fresh.Scene.PendingCliffChanges[2].TerrainPlan.SchedulePatch().PathingChunks, patch.PathingChunks) || d.State() != warm {
				t.Fatal("恢复准备替换实际维护")
			}
			if base.Cliffs.State.Info() != baseState || base.Cliffs.State.ScheduleInfo() != baseSchedule || baseSurface.state != base.Cliffs.State {
				t.Fatal("恢复准备改写了原三checkpoint基底")
			}
			// 下面只模拟完成回执的小型值，检验原强门；不称实际present。
			goal := frameGoal{Scene: 1, AfterToken: 1, Camera: 1, Environment: 1, Simulation: 1, AfterSample: 1, ScheduleRequired: true, RequiredAuthorOrder: info.AfterSchedule.RequiredAuthorOrder, AuthorKey: render.AssetKey(info.AfterAuthorKey), PaletteKey: render.AssetKey(info.AfterPaletteKey), ScopeKey: render.AssetKey(info.AfterSchedule.ScopeKey)}
			receipt := render.Receipt{Identity: render.FrameIdentity{DocID: warm.DocID, Revision: warm.Revision, Scene: 1, Token: 2, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1, SampleSerial: 2, View: 1, ViewEpoch: 1, Order: info.AfterOrder, RequiredAuthorOrder: goal.RequiredAuthorOrder, VisibleExecutedThroughOrder: info.AfterSchedule.VisibleExecutedThroughOrder, AuthorKey: goal.AuthorKey, PaletteKey: goal.PaletteKey, ScopeKey: goal.ScopeKey, ScheduleKey: render.AssetKey(info.AfterSchedule.Key), CoverageKey: render.AssetKey(info.AfterSchedule.CoverageKey), DerivedKey: render.AssetKey(maintenance.Terrain.AfterSurface().Info().DerivedKey)}, Submission: 1, DeviceEpoch: 1, FlightCount: 1, Width: 1280, Height: 780, CompletedUTC: time.Unix(1, 0), PresentedUTC: time.Unix(1, 0)}
			receipt.TerrainDerivedHash = receipt.Identity.DerivedKey
			job := Job{DocID: warm.DocID, Revision: warm.Revision}
			if !goalMatches(goal, job, &receipt, 1280, 780) {
				t.Fatal("真实维护身份不能通过完成门")
			}
			bad := receipt
			bad.Identity.ScheduleKey = render.AssetKey{}
			if goalMatches(goal, job, &bad, 1280, 780) {
				t.Fatal("缺执行根仍冒完成")
			}
			bad = receipt
			bad.Identity.VisibleExecutedThroughOrder = 0
			if goalMatches(goal, job, &bad, 1280, 780) {
				t.Fatal("未覆盖作者仍冒完成")
			}
		})
	}
}
