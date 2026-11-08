package app

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
)

// 实际作者与Native地表Plan驱动冷建、历史和暖恢复；CPU检查不调用GPU。
func TestOrdinaryTiltTerrainHistory(t *testing.T) {
	id := [4]byte{'T', 'I', 'L', 'T'}
	original, doc := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		table := func(rows ...[]string) []byte {
			var b strings.Builder
			b.WriteString("ID;PWXL;N;E\n")
			for y, row := range rows {
				for x, v := range row {
					fmt.Fprintf(&b, "C;X%d;Y%d;K%q\n", x+1, y+1, v)
				}
			}
			return []byte(b.String())
		}
		files[`doodads\doodads.slk`] = table(
			[]string{"ID", "file", "numVar", "pathTex", "shadow", "maxpitch", "maxroll", "visradius"},
			[]string{"TILT", "tilt", "1", "_", "0", ".9", ".9", "50"},
		)
		files["tilt.mdl"] = r16AppSource(true, true, true)
		files["native.tga"] = bytes.Clone(files["pixel.tga"])
		files[`terrainart\clifftypes.slk`] = table(
			[]string{"ID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"},
			[]string{"CLIF", "Cliffs", "CliffTrans", "Ldrt", "Ldrt", "replacement", "cliff"},
		)
		files[`replacement\cliff.tga`] = bytes.Clone(files[`ground\tile.tga`])
		file, err := doo.Parse(files["war3map.doo"])
		if err != nil {
			t.Fatal(err)
		}
		file.Entries = []doo.Entry{
			{TypeID: id, X: -448, Y: -448, Z: 19, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 1},
			{TypeID: id, X: 384, Y: 384, Z: 29, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 2},
		}
		if files["war3map.doo"], err = file.Build(); err != nil {
			t.Fatal(err)
		}
	})
	owner := r16AppOwner(t, &r16AppTicks{})
	t.Cleanup(func() { _ = owner.Close() })
	p, doc := r16BootstrapAuthorDocument(t, owner, original, doc)
	if profile, ok := p.FindProfile(id, 0); !ok || !profile.Editable || !p.RampReady() || p.Scene.NativePoints == nil {
		t.Fatal("真实可编辑DOO和Native夹具未就绪", profile)
	}
	near := editdoc.Handle{Slot: 0, Generation: 1}
	far := editdoc.Handle{Slot: 1, Generation: 1}
	cold, ok := p.OrdinaryTilt.Object(near)
	other, farOK := p.OrdinaryTilt.Object(far)
	if !ok || !farOK || cold != p.Scene.Objects[0] || other != p.Scene.Objects[1] || cold.World[13] != 19 {
		t.Fatal("冷建未登记倾斜对象或改写固定Z")
	}
	coldIndex := p.OrdinaryTilt.Clone()
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	cliffCheckpoint, baseSurface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	first := r11Maintain(t, p, doc, "倾斜初次维护", 1)
	meta := func(id string) editdoc.Meta {
		return editdoc.Meta{CommandID: id, ExpectedRevision: doc.State().Revision}
	}
	heightEdit := editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 64}}}
	height, err := doc.Apply(meta("坡度"), heightEdit)
	if err != nil || len(height.Updated) != 0 {
		t.Fatal("固定Z对象意外发生作者变更", err, height.Updated)
	}
	heightSurface := r11Maintain(t, p, doc, "发布坡度", 2)
	// 三域恢复沿真实冷基底消费首维护、作者与后续维护。
	changes := []editdoc.ChangeSet{first, height, heightSurface}
	tail := make([]renderTailEntry, len(changes))
	for n := range changes {
		delta := &changes[n]
		info := delta.Terrain.Info()
		binding, err := render.BindTerrainPlan(delta.Terrain, info.BeforeOrder, info.AfterOrder)
		if err != nil {
			t.Fatal(err)
		}
		tail[n] = renderTailEntry{delta: delta, binding: binding, beforeOrder: info.BeforeOrder, afterOrder: info.AfterOrder}
	}
	fresh, err := sceneimport.PrepareRecovery(context.Background(), doc, p)
	if err != nil {
		t.Fatal(err)
	}
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cliffCheckpoint
	order := heightSurface.Terrain.Info().AfterOrder
	if err = prepareRenderRecovery(p, fresh, p.Scene.Revision, shadow, tail, order+1); err == nil || !strings.Contains(err.Error(), "真实Q") {
		t.Fatal("故障夹具未到达完整暖尾后的拒绝门", err)
	}
	_, originalDependency := p.OrdinaryTilt.At(4*17 + 4)[near]
	_, movedDependency := p.OrdinaryTilt.At(2*17 + 2)[near]
	if !p.OrdinaryTilt.Equal(coldIndex) || !originalDependency || movedDependency || len(fresh.Scene.PendingShadowChanges) != 0 {
		t.Fatal("恢复失败改写已接纳倾斜或发布了部分暖尾")
	}
	if err = prepareRenderRecovery(p, fresh, p.Scene.Revision, shadow, tail, order); err != nil {
		t.Fatal(err)
	}
	pending := fresh.Scene.PendingShadowChanges
	if len(pending) != len(tail) {
		t.Fatal("恢复未消费完整三段尾")
	}
	noEvents := func(delta render.ChangeSet) {
		t.Helper()
		if len(delta.Updated)+len(delta.ObjectEvents) != 0 {
			t.Fatal("未发布新地表高度或仅改旧位置的阶段发出了对象事件", delta.Updated)
		}
	}
	checkRotation := func(delta render.ChangeSet) render.ObjectUpdate {
		t.Helper()
		if len(delta.Updated) != 1 || len(delta.ObjectEvents) != 1 || delta.ObjectEvents[0] != (render.ObjectEvent{Kind: render.ObjectEventUpdate, ID: cold.ID}) {
			t.Fatal("地形派生应只更新近处对象", delta.Updated, delta.ObjectEvents)
		}
		u := delta.Updated[0]
		if u.Before.ID != cold.ID || u.After.ID != cold.ID || u.ChangeMask != render.ObjectChangeRotation || u.Before.World[13] != 19 || u.After.World[13] != 19 {
			t.Fatal("派生事件未按纯旋转或改写了固定Z", u)
		}
		return u
	}
	noEvents(pending[0])
	noEvents(pending[1])
	raised := checkRotation(pending[2])
	if raised.Before != cold || raised.After == cold || !p.OrdinaryTilt.Equal(coldIndex) {
		t.Fatal("暖重放丢失坡度或改写原镜像")
	}
	if _, err = prepareModelRecovery(clock, model, fresh, p.Scene.Revision); err != nil {
		t.Fatal(err)
	}
	cliffCandidate, err := prepareCliffRecovery(p, fresh, p.Scene.Revision, cliffCheckpoint, baseSurface, cliffCheckpoint.Info().CatalogHash)
	if err != nil {
		t.Fatal(err)
	}
	_, err = render.NewFixedShadowState(fresh.Scene)
	cliffCandidate.abort()
	if err != nil {
		t.Fatal("渲染CPU恢复未接纳带倾斜的完整对象正文", err)
	}

	// 后续历史逐笔推进已接纳镜像；点(4,4)原高0，每次raw+64换算为16。
	accept := func(change editdoc.ChangeSet, want float32) render.ChangeSet {
		t.Helper()
		point, err := change.Terrain.AfterSurface().Point(4*17 + 4)
		if err != nil || point.Position[2] != want {
			t.Fatalf("%s的实际地表点高=%v，预期%v，错误=%v", change.CommandID, point.Position[2], want, err)
		}
		delta := r75PublishCPU(t, p, baseSurface, clock, change)
		publishOrdinaryTiltMirror(p, change, delta)
		return delta
	}
	noEvents(accept(first, 0))
	noEvents(accept(height, 0))
	if got := checkRotation(accept(heightSurface, 16)); got != raised {
		t.Fatal("接纳路径与暖重放的旋转正文不同", got)
	}
	undo, err := doc.Undo(meta("撤销坡度"))
	if err != nil {
		t.Fatal(err)
	}
	noEvents(accept(undo, 16))
	reverted := checkRotation(accept(r11Maintain(t, p, doc, "发布撤销坡度", 3), 0))
	redo, err := doc.Redo(meta("重做坡度"))
	if err != nil {
		t.Fatal(err)
	}
	noEvents(accept(redo, 0))
	raisedAgain := checkRotation(accept(r11Maintain(t, p, doc, "发布重做坡度", 4), 16))
	if reverted.Before != raised.After || reverted.After != cold || raisedAgain != raised {
		t.Fatal("撤销和重做未沿对应地表端点计算World")
	}
	move, err := doc.Apply(meta("迁移采样位置"), editdoc.Edit{Update: []editdoc.PlacementTransform{{
		Handle: near, Position: [3]float32{-704, -704, 19}, Scale: [3]float32{1, 1, 1},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	moved := accept(move, 16).Updated
	if len(moved) != 1 || moved[0].Before != raised.After || moved[0].ChangeMask != render.ObjectChangePosition|render.ObjectChangeRotation {
		t.Fatal("移动未采用原斜坡与新平地的姿态", moved)
	}
	oldSite, err := doc.Apply(meta("再改旧位置"), heightEdit)
	if err != nil {
		t.Fatal(err)
	}
	noEvents(accept(oldSite, 16))
	noEvents(accept(r11Maintain(t, p, doc, "发布旧位置坡度", 5), 32))
	newSite, ok := p.OrdinaryTilt.Object(near)
	newOther, farOK := p.OrdinaryTilt.Object(far)
	_, oldSiteIndexed := p.OrdinaryTilt.At(4*17 + 4)[near]
	_, newSiteIndexed := p.OrdinaryTilt.At(2*17 + 2)[near]
	if !ok || !farOK || newOther != other || newSite != moved[0].After || oldSiteIndexed || !newSiteIndexed {
		t.Fatal("搬移后角点索引、已接纳World或无关对象不一致")
	}
}
