package app

import (
	"context"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// CPU桥接与镜像发布；实际HTTP新帧、保存与冷开由根在真实地图上集中验收。
func TestUnitEditHostBridge(t *testing.T) {
	p, doc, _ := r75AppFixture(t)
	clock, _, _, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	_, surface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, p, surface, clock, r11Maintain(t, p, doc, "unit-initial-M", 1))
	publish := func(change editdoc.ChangeSet) render.ChangeSet {
		t.Helper()
		delta := r75PublishCPU(t, p, surface, clock, change)
		publishUnitItemEdits(p, change, delta)
		return delta
	}
	page, err := doc.ReadUnits(doc.State().DocID, doc.State().Revision, 0, 16)
	if err != nil || len(page.Items) != 4 {
		t.Fatal("夹具单位未进作者表", err, page)
	}
	hero, item := page.Items[0], page.Items[2]
	unready := editdoc.UnitEdit{Add: []editdoc.UnitSpec{{TypeID: [4]byte{'h', 'f', 'o', 'o'}, Owner: 5}}}
	if err := resolveUnitEdit(unready, doc, p); !errors.Is(err, editdoc.ErrUnsupported) {
		t.Fatal("未准备队色的新增未在作者前拒绝", err)
	}
	moved := [2]float32{-256, -384}
	edit := editdoc.UnitEdit{Add: []editdoc.UnitSpec{{TypeID: [4]byte{'h', 'f', 'o', 'o'}, Owner: 1, Position: [2]float32{256, -256}, Facing: 1}}, Update: []editdoc.UnitUpdate{{Handle: item.Handle, Position: &moved}}, Remove: []editdoc.Handle{hero.Handle}}
	if err := resolveUnitEdit(edit, doc, p); err != nil {
		t.Fatal(err)
	}
	change, err := doc.ApplyUnits(editdoc.Meta{CommandID: "unit-edit", ExpectedRevision: doc.State().Revision}, edit)
	if err != nil {
		t.Fatal(err)
	}
	oldItem := p.UnitItemObjects[item.Handle.Slot]
	delta := publish(change)
	added := change.Units[2].Handle
	addedID, heroID := sceneimport.UnitRenderID(added), sceneimport.UnitRenderID(hero.Handle)
	if len(delta.Upsert) != 1 || delta.Upsert[0].ID != addedID || len(delta.Remove) != 1 || delta.Remove[0] != heroID || len(delta.Updated) != 1 || delta.Updated[0].ChangeMask&render.ObjectChangePosition == 0 || len(delta.ObjectEvents) != 3 || len(delta.GroundImageOwners) != 3 {
		t.Fatal("单位作者未桥接为局部增删改与影子owner替换", delta)
	}
	if addedID.Slot < sceneimport.UnitSlotBase || delta.Upsert[0].DeathAppearance || delta.Upsert[0].Asset == (render.AssetKey{}) {
		t.Fatal("新增单位身份落入DOO槽或外观错误", delta.Upsert[0])
	}
	if _, ok := clock.objects[addedID]; !ok {
		t.Fatal("新增单位缺少实例时钟")
	}
	if _, ok := clock.objects[heroID]; ok {
		t.Fatal("删除单位时钟残留")
	}
	if int(added.Slot) >= len(p.UnitItemObjects) || p.UnitItemObjects[added.Slot] != delta.Upsert[0] || !p.UnitItems.Entries[added.Slot].Ready || p.UnitItems.Handles[hero.Handle.Slot] != (editdoc.Handle{}) || p.UnitItemObjects[item.Handle.Slot] == oldItem || p.UnitItemObjects[item.Handle.Slot].World[12] != -256 {
		t.Fatal("Apply后单位镜像未发布", p.UnitItems.Handles)
	}
	c := &Controller{doc: doc, prepared: p}
	view, err := c.ReadUnits(doc.State().DocID, doc.State().Revision, 0, 16)
	if err != nil || len(view.Items) != 4 || view.Items[2].Kind != "startloc" || view.Items[3].Kind != "unit" || !view.Items[3].Ready || view.Items[3].Position[2] != p.UnitItemObjects[added.Slot].World[13] || view.Items[1].Kind != "item" {
		t.Fatal("单位读页类别／就绪／显示Z错误", err, view)
	}
	undo, err := doc.Undo(editdoc.Meta{CommandID: "unit-undo", ExpectedRevision: doc.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	delta = publish(undo)
	if len(delta.Upsert) != 1 || delta.Upsert[0].ID != heroID || len(delta.Remove) != 1 || delta.Remove[0] != addedID || p.UnitItems.Handles[added.Slot] != (editdoc.Handle{}) || p.UnitItemObjects[item.Handle.Slot] != oldItem {
		t.Fatal("撤销未逆向局部增删改", delta)
	}
	redo, err := doc.Redo(editdoc.Meta{CommandID: "unit-redo", ExpectedRevision: doc.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	publish(redo)
	// 同Doc暖恢复按当前作者表重组镜像，须与热发布的World逐项相同。
	fresh, err := sceneimport.PrepareRecovery(context.Background(), doc, p)
	if err != nil {
		t.Fatal(err)
	}
	if !sceneimport.SameResources(p, fresh) || len(fresh.UnitItemObjects) != len(p.UnitItemObjects) {
		t.Fatal("暖恢复单位目录长度或类型缓存改变", len(fresh.UnitItemObjects), len(p.UnitItemObjects))
	}
	for n, object := range p.UnitItemObjects {
		if fresh.UnitItemObjects[n] != object {
			t.Fatalf("暖恢复槽%d与热镜像不同", n)
		}
	}
	// 按需准备未用队色：候选只带类型缓存，rebase后作者门放行，逐槽镜像沿当前owner正文。
	owner := int32(5)
	candidate, err := sceneimport.PrepareProfileOwner(context.Background(), doc, p, [4]byte{'h', 'f', 'o', 'o'}, 0, &owner)
	if err != nil || candidate == p || candidate.UnitItems.File != nil {
		t.Fatal("单位类型按需准备失败或携带作者镜像", err)
	}
	next := rebaseProfileCandidate(candidate, p, doc.State().Revision)
	if err := resolveUnitEdit(unready, doc, next); err != nil || next.UnitItems.File != p.UnitItems.File || len(next.Scene.Models) <= len(p.Scene.Models) {
		t.Fatal("准备后未放行新队色或未沿当前镜像", err)
	}
	if again, err := sceneimport.PrepareProfileOwner(context.Background(), doc, next, [4]byte{'h', 'f', 'o', 'o'}, 0, &owner); err != nil || again != next {
		t.Fatal("已准备队色重复准备未返回原体", err)
	}
}
