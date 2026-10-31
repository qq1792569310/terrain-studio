package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/units"
)

func r75AppFixture(t *testing.T) (*sceneimport.Prepared, *editdoc.Document, []byte) {
	t.Helper()
	wire := make([]byte, 16)
	copy(wire, "W3do")
	binary.LittleEndian.PutUint32(wire[4:], 8)
	binary.LittleEndian.PutUint32(wire[8:], 11)
	binary.LittleEndian.PutUint32(wire[12:], 4)
	for n, xy := range [][2]float32{{-512, -512}, {512, 512}, {-384, -512}, {0, 0}} {
		row := make([]byte, 107)
		id := "hfoo"
		if n == 0 {
			id = "H075"
		}
		if n == 2 {
			id = "ratf"
		}
		if n == 3 {
			id = "sloc"
		}
		copy(row, id)
		for k, value := range []float32{xy[0], xy[1], 17, 0, 1, 1, 1} {
			binary.LittleEndian.PutUint32(row[8+k*4:], math.Float32bits(value))
		}
		row[36] = 2
		hp := int32(-1)
		if n == 1 {
			hp = 0
		}
		for offset, value := range map[int]int32{37: int32(n), 43: hp, 47: -1, 51: -1, 59: 12500, 67: 1, 91: -1, 95: -1, 99: -1, 103: -5} {
			binary.LittleEndian.PutUint32(row[offset:], uint32(value))
		}
		wire = append(wire, row...)
	}
	p, doc := r9AppPrepared(t, 0, false, func(f, g map[string][]byte) {
		f[strings.ToLower(units.FileName)] = wire
		f["native.tga"] = bytes.Clone(f["pixel.tga"])
		f["r75-unit.mdl"] = []byte(strings.Replace(string(r16AppSource(true, true, true)), `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, `Sequences 3 { Anim "Stand" { Interval {0,2000}, } Anim "Stand Alternate" { Interval {3000,4000}, } Anim "Death" { Interval {5000,6000}, NonLooping, } }`, 1))
		f["r75-item.mdl"] = r16AppSource(false, true, true)
		mods := &obj.Table{Version: 2, Entries: []obj.Entry{{OldID: [4]byte{'h', 'f', 'o', 'o'}, NewID: [4]byte{'H', '0', '7', '5'}, Block: obj.CustomBlock, Mods: []obj.Modification{{FieldID: [4]byte{'u', 'a', 'n', 'i'}, Type: obj.ValueString, String: "alternate"}}}}}
		var err error
		f["war3map.w3u"], err = mods.Build()
		if err != nil {
			t.Fatal(err)
		}
		table := func(columns []string, rows ...[]string) []byte {
			var b strings.Builder
			b.WriteString("ID;PWXL;N;E\n")
			for y, row := range append([][]string{columns}, rows...) {
				for x, value := range row {
					fmt.Fprintf(&b, "C;X%d;Y%d;K%q\n", x+1, y+1, value)
				}
			}
			return []byte(b.String())
		}
		f[`units\unitdata.slk`] = table([]string{"unitID", "movetp"}, []string{"hfoo", "foot"})
		f[`units\unitui.slk`] = table([]string{"unitUIID", "file"}, []string{"hfoo", "r75-unit.mdl"})
		f[`units\itemdata.slk`] = table([]string{"itemID", "file"}, []string{"ratf", "r75-item.mdl"})
	})
	if p.UnitItems == nil || len(p.UnitItems.File.Placements) != 4 || len(p.Scene.Objects) != 3 || !p.TopologyReady() {
		t.Fatal("真实只读单位／物品前置不完整", p.UnitItems, p.Cliffs.TopologyPreparation)
	}
	return p, doc, wire
}

func r75PublishCPU(t *testing.T, p *sceneimport.Prepared, s *terrainSurface, clock *playbackClock, change editdoc.ChangeSet) render.ChangeSet {
	t.Helper()
	delta, err := bridgeDelta(change, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planTerrainDelta(s, p, delta)
	if err != nil {
		t.Fatal(err)
	}
	if err = clock.apply(delta); err != nil {
		t.Fatal(err)
	}
	publishUnitItemMirror(p, delta)
	if err = publishWaterMirror(p, clock, change.Terrain); err != nil {
		t.Fatal(err)
	}
	publishTerrainMirror(p, plan, change.Terrain.AfterSurface())
	p.Scene.Blight.State = change.Terrain.AfterBlight()
	p.Blight.State = p.Scene.Blight.State
	updatePreparedMirror(p, change)
	p.Scene.Revision = change.Revision
	return delta
}

// CPU接纳辅助不冒GPU呈现；实际HTTP新帧由根集中验证。
func TestR75UnitItemGroundedLifecycle(t *testing.T) {
	p, doc, _ := r75AppFixture(t)
	clock, _, _, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	_, surface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	before := append([]render.Object(nil), p.UnitItemObjects...)
	anchors := map[render.ObjectID]playbackAnchor{}
	for id, a := range clock.objects {
		anchors[id] = a
	}
	change, err := doc.Apply(editdoc.Meta{CommandID: "r75-height", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 64}}})
	if err != nil {
		t.Fatal(err)
	}
	delta, err := bridgeDelta(change, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if p.UnitItemObjects[0] != before[0] || p.UnitItemObjects[1] != before[1] {
		t.Fatal("规划阶段提前改写单位镜像")
	}
	if len(delta.Updated) == 0 {
		t.Fatal("真实高度事务没有单位World派生")
	}
	for _, update := range delta.Updated {
		if update.After.ID == before[1].ID {
			t.Fatal("局部地形更新触及远单位")
		}
		if update.ChangeMask != render.ObjectChangePosition || update.After.Asset != update.Before.Asset || update.After.ModelSourceKey != update.Before.ModelSourceKey {
			t.Fatal("只读派生冒定义替换")
		}
	}
	r75PublishCPU(t, p, surface, clock, change)
	if p.UnitItemObjects[0].World[13] == before[0].World[13] || p.UnitItemObjects[1] != before[1] {
		t.Fatal("局部地高／远单位镜像错误")
	}
	for id, a := range anchors {
		if clock.objects[id] != a {
			t.Fatal("World更新重置了主动作锚")
		}
	}
	c := &Controller{doc: doc, prepared: p, playback: clock, mirrorRevision: p.Scene.Revision}
	page, err := c.ReadPlayback(doc.State().DocID, doc.State().Revision, clock.revision, 0, 128)
	if err != nil || page.Total != 3 {
		t.Fatal(page, err)
	}
	for _, object := range page.Objects {
		info := object.UnitItem
		if info == nil || info.Ordinal >= 3 || info.OriginalZ != 17 || info.World != p.UnitItemObjects[info.Ordinal].World || info.TypeID != string(p.UnitItems.File.Placements[info.Ordinal].TypeID[:]) || info.EffectiveColor != p.UnitItems.Entries[info.Ordinal].TeamColor {
			t.Fatal("分页未绑定原ordinal和当前World", object)
		}
		info.World[13] = 999
	}
	if p.UnitItemObjects[0].World[13] == 999 {
		t.Fatal("分页正文借出可变镜像")
	}
	if _, err = c.ReadPlayback(doc.State().DocID, doc.State().Revision, clock.revision+1, 0, 128); err == nil {
		t.Fatal("分页Simulation门丢失")
	}
	plain, _ := json.Marshal(PlaybackObject{})
	if bytes.Contains(plain, []byte("UnitItem")) || unitItemPlayback(p, render.ObjectID{Slot: 999, Generation: 1}) != nil {
		t.Fatal("DOO空UnitItem没有omitempty")
	}
	undo, err := doc.Undo(editdoc.Meta{CommandID: "r75-undo", ExpectedRevision: doc.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, p, surface, clock, undo)
	if p.UnitItemObjects[0].World != before[0].World {
		t.Fatal("Undo未恢复只读对象地高")
	}
	redo, err := doc.Redo(editdoc.Meta{CommandID: "r75-redo", ExpectedRevision: doc.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, p, surface, clock, redo)
	if p.UnitItemObjects[0].World[13] == before[0].World[13] {
		t.Fatal("Redo未恢复只读对象地高")
	}
	for n, want := range []string{"Stand Alternate", "Death"} {
		anchor := clock.objects[before[n].ID]
		sequence, err := sequenceByID(clock.assets[anchor.asset], anchor.sequence)
		if err != nil || sequence.Name != want {
			t.Fatal("真实物编／HP未选择已编译主动作", want, sequence, err)
		}
	}
}

func TestR75UnitItemWarmRecoveryAndSave(t *testing.T) {
	p, doc, wire := r75AppFixture(t)
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	cliffCheckpoint, err := render.NewCliffRecoveryState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	clock.timelineUS = 123000
	oldObjects := append([]render.Object(nil), p.UnitItemObjects...)
	change, err := doc.Apply(editdoc.Meta{CommandID: "r75-tail", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 64}}})
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := sceneimport.PrepareRecovery(context.Background(), doc, p)
	if err != nil {
		t.Fatal(err)
	}
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cliffCheckpoint
	if fresh.UnitItems != p.UnitItems {
		t.Fatal("暖恢复重解单位目录")
	}
	beforeOrder, afterOrder := change.Terrain.Info().BeforeOrder, change.Terrain.Info().AfterOrder
	binding, err := render.BindTerrainPlan(change.Terrain, beforeOrder, afterOrder)
	if err != nil {
		t.Fatal(err)
	}
	tail := []renderTailEntry{{delta: &change, binding: binding, beforeOrder: beforeOrder, afterOrder: afterOrder}}
	if err = prepareRenderRecovery(p, fresh, p.Scene.Revision, shadow, tail, afterOrder); err != nil {
		t.Fatal(err)
	}
	next, err := prepareModelRecovery(clock, model, fresh, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if next.timelineUS != clock.timelineUS || len(fresh.Scene.PendingShadowChanges) != 1 || len(fresh.Scene.PendingShadowChanges[0].Updated) == 0 {
		t.Fatal("暖完整尾／时钟缺失")
	}
	for n, object := range oldObjects {
		if p.UnitItemObjects[n] != object {
			t.Fatal("暖重放修改原镜像")
		}
	}
	for id, anchor := range clock.objects {
		if next.objects[id] != anchor {
			t.Fatal("暖恢复重置单位动作")
		}
	}
	savePath := filepath.Join(t.TempDir(), "r75-saved.w3x")
	receipt, err := doc.SaveAs(savePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range receipt.WrittenMembers {
		if strings.EqualFold(member, units.FileName) {
			t.Fatal("只读预览进入单位写集")
		}
	}
	archive, err := mpq.Open(savePath)
	if err != nil {
		t.Fatal(err)
	}
	got, err := archive.Read(units.FileName)
	_ = archive.Close()
	if err != nil || !bytes.Equal(got, wire) {
		t.Fatal("Save破坏单位原成员", err)
	}
	holder := new(sceneimport.PolicyHolder)
	coldDoc, err := editdoc.Open(savePath, editdoc.OpenOptions{DocumentID: "r75-cold", WorkDir: t.TempDir(), BrushRules: &p.Rules, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement, Random: r8AppProcess(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer coldDoc.Close()
	cold, err := sceneimport.Prepare(context.Background(), coldDoc, p.GameDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cold.Scene.DocID == fresh.Scene.DocID || len(cold.UnitItems.File.Placements) != 4 || len(cold.Scene.Objects) != 3 {
		t.Fatal("冷目录丢原分母或误借旧Doc")
	}
	for n, entry := range fresh.UnitItems.Entries {
		if cold.UnitItems.Entries[n].Kind != entry.Kind || cold.UnitItems.Entries[n].Ready != entry.Ready || cold.UnitItems.Entries[n].TeamColor != entry.TeamColor || cold.UnitItemObjects[n].World != fresh.UnitItemObjects[n].World {
			t.Fatal("冷建与暖最终目录／地高不符", n)
		}
	}
}
