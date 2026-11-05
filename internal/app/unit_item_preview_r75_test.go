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
		// 沿R68合法五键雾源与R8/R70最小DNC布局补本轮输入，不改旧共享夹具。
		f[`ui\miscdata.txt`] = append(f[`ui\miscdata.txt`], []byte("[TerrainZFog]\nStyle=0\nStart=3000\nEnd=5000\nDensity=0.5\nColor=255,0,0,0\n")...)
		light := append([]byte(nil), f["light.mdx"][:16]...)
		light = append(light, []byte("MODL")...)
		light = binary.LittleEndian.AppendUint32(light, 372)
		light = append(light, make([]byte, 372)...)
		f["light.mdx"] = append(light, f["light.mdx"][16:]...)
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
		// 沿R15完整CLIF声明与R71实际贴图源建立真实Topo，不借手制Prepared补资格。
		f[`terrainart\clifftypes.slk`] = table([]string{"ID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"}, []string{"CLIF", "Cliffs", "CliffTrans", "Ldrt", "Ldrt", "replacement", "cliff"})
		f[`replacement\cliff.tga`] = bytes.Clone(f[`ground\tile.tga`])
		f[`units\unitdata.slk`] = table([]string{"unitID", "movetp"}, []string{"hfoo", "foot"})
		f[`units\unitui.slk`] = table([]string{"unitUIID", "file"}, []string{"hfoo", "r75-unit.mdl"})
		f[`units\itemdata.slk`] = table([]string{"itemID", "file"}, []string{"ratf", "r75-item.mdl"})
	})
	total, ready, mirrors := 0, 0, 0
	if p.UnitItems != nil {
		total, mirrors = len(p.UnitItems.File.Placements), len(p.UnitItemObjects)
		for _, entry := range p.UnitItems.Entries {
			if entry.Ready {
				ready++
			}
		}
	}
	if total != 4 || ready != 3 || mirrors != 4 || len(p.Scene.Objects) != 3 || !p.RampReady() {
		t.Fatalf("真实前置不完整：原条目=%d Ready=%d 镜像=%d 对象=%d Topology=%+v", total, ready, mirrors, len(p.Scene.Objects), p.Cliffs.TopologyPreparation)
	}
	runtime, err := doc.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
	if err != nil {
		t.Fatal("真实冷地形运行根未绑定", err)
	}
	if !doc.State().PathingReady || runtime.NativePoints == nil || runtime.NativePoints != p.Scene.NativePoints || runtime.Surface != p.Cliffs.State || runtime.Surface.NativePoints() != runtime.NativePoints || runtime.Blight != p.Scene.Blight.State || runtime.Materials != p.Ramp.Universe || !runtime.Surface.LogicalCold() || !runtime.Surface.Scheduled() || runtime.Schedule.Order != 0 || runtime.Schedule.Tick != 0 || runtime.Schedule.ResidentCount != 0 {
		t.Fatalf("真实冷根不一致：Pathing=%t Native=%t Surface=%t Blight=%t Materials=%t Order=%d Tick=%d Resident=%d", doc.State().PathingReady, runtime.NativePoints == p.Scene.NativePoints, runtime.Surface == p.Cliffs.State, runtime.Blight == p.Scene.Blight.State, runtime.Materials == p.Ramp.Universe, runtime.Schedule.Order, runtime.Schedule.Tick, runtime.Schedule.ResidentCount)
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
	// 真逻辑冷根尚无发布面；首维护沿现入口激活，之后才比较地形上的World。
	r75PublishCPU(t, p, surface, clock, r11Maintain(t, p, doc, "r75-initial-M", 1))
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
	if len(delta.Updated) != 0 {
		t.Fatal("高度作者尚未维护即提前改变单位World")
	}
	r75PublishCPU(t, p, surface, clock, change)
	maintenance := r11Maintain(t, p, doc, "r75-height-M", 2)
	delta, err = bridgeDelta(maintenance, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if len(delta.Updated) == 0 {
		t.Fatal("真实高度维护没有单位World派生")
	}
	if p.UnitItemObjects[0] != before[0] || p.UnitItemObjects[1] != before[1] {
		t.Fatal("维护规划阶段提前改写单位镜像")
	}
	for _, update := range delta.Updated {
		if update.After.ID == before[1].ID {
			t.Fatal("局部地形更新触及远单位")
		}
		if update.ChangeMask != render.ObjectChangePosition || update.After.Asset != update.Before.Asset || update.After.ModelSourceKey != update.Before.ModelSourceKey {
			t.Fatal("只读派生冒定义替换")
		}
	}
	r75PublishCPU(t, p, surface, clock, maintenance)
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
	r75PublishCPU(t, p, surface, clock, r11Maintain(t, p, doc, "r75-undo-M", 3))
	if p.UnitItemObjects[0].World != before[0].World {
		t.Fatal("Undo未恢复只读对象地高")
	}
	redo, err := doc.Redo(editdoc.Meta{CommandID: "r75-redo", ExpectedRevision: doc.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, p, surface, clock, redo)
	r75PublishCPU(t, p, surface, clock, r11Maintain(t, p, doc, "r75-redo-M", 4))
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
	initial := r11Maintain(t, p, doc, "r75-tail-initial-M", 1)
	change, err := doc.Apply(editdoc.Meta{CommandID: "r75-tail", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 64}}})
	if err != nil {
		t.Fatal(err)
	}
	maintained := r11Maintain(t, p, doc, "r75-tail-height-M", 2)
	fresh, err := sceneimport.PrepareRecovery(context.Background(), doc, p)
	if err != nil {
		t.Fatal(err)
	}
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cliffCheckpoint
	// 作者镜像按当前单位表重组，冻结类型缓存与来源必须共享不重解。
	if fmt.Sprintf("%p", fresh.UnitItems.Types) != fmt.Sprintf("%p", p.UnitItems.Types) || !sceneimport.SameResources(p, fresh) {
		t.Fatal("暖恢复重解单位目录")
	}
	// 同冷三CP保存真实首M、作者H、后继M完整尾，不把未发布PN当维护结果。
	changes := []editdoc.ChangeSet{initial, change, maintained}
	tail := make([]renderTailEntry, len(changes))
	for n := range changes {
		delta := &changes[n]
		beforeOrder, afterOrder := delta.Terrain.Info().BeforeOrder, delta.Terrain.Info().AfterOrder
		binding, err := render.BindTerrainPlan(delta.Terrain, beforeOrder, afterOrder)
		if err != nil {
			t.Fatal(err)
		}
		tail[n] = renderTailEntry{delta: delta, binding: binding, beforeOrder: beforeOrder, afterOrder: afterOrder}
	}
	afterOrder := maintained.Terrain.Info().AfterOrder
	if err = prepareRenderRecovery(p, fresh, p.Scene.Revision, shadow, tail, afterOrder); err != nil {
		t.Fatal(err)
	}
	next, err := prepareModelRecovery(clock, model, fresh, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if next.timelineUS != clock.timelineUS || len(fresh.Scene.PendingShadowChanges) != len(changes) || len(fresh.Scene.PendingShadowChanges[len(changes)-1].Updated) == 0 {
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
	// 暖目录进入真实安装收据门；Prepare与尾重放成功不能代替scene冷叶接纳。
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.Close(); err != nil {
			t.Error("暖冷信用owner未释放", err)
		}
	})
	credit, err := owner.newModelColdCredit(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { credit.release(); credit.release() })
	if err = credit.Set(fresh.ModelPreparationCost); err != nil {
		t.Fatal("暖目录真实冷成本未接纳", err)
	}
	if err = credit.keep(fresh); err != nil {
		t.Fatal("暖目录真实安装收据未接纳", err)
	}
	if !credit.held || len(owner.sceneCold[credit]) == 0 || owner.coldCredits[credit] {
		t.Fatal("暖目录冷叶未转入scene持有")
	}
	credit.release()
	if len(owner.sceneCold[credit]) == 0 || credit.released {
		t.Fatal("安装返回过早释放scene冷叶")
	}
	credit.release()
	if len(owner.sceneCold) != 0 || len(owner.coldCredits) != 0 || !credit.released {
		t.Fatal("scene关闭未释放暖目录冷叶")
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
	rules, err := sceneimport.ReadOpenRules(context.Background(), savePath, p.GameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	holder := new(sceneimport.PolicyHolder)
	coldDoc, err := editdoc.Open(savePath, editdoc.OpenOptions{DocumentID: "r75-cold", WorkDir: t.TempDir(), BrushRules: &rules, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement, Random: r8AppProcess(t)})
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
	if !cold.RampReady() {
		t.Fatalf("冷目录缺完整Topo：%+v", cold.Cliffs.TopologyPreparation)
	}
	if err = bindPreparedNative(coldDoc, cold); err != nil {
		t.Fatal(err)
	}
	if err = coldDoc.BindPathingRules(cold.PathingRules); err != nil {
		t.Fatal(err)
	}
	if err = bindPreparedTerrain(coldDoc, cold); err != nil {
		t.Fatal(err)
	}
	if err = holder.Publish(cold.Manifest); err != nil {
		t.Fatal(err)
	}
	coldClock, _, _, err := prepareColdModelState(cold)
	if err != nil {
		t.Fatal(err)
	}
	_, coldSurface, err := prepareColdCliffState(cold)
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, cold, coldSurface, coldClock, r11Maintain(t, cold, coldDoc, "r75-cold-initial-M", 1))
	for n, entry := range fresh.UnitItems.Entries {
		if cold.UnitItems.Entries[n].Kind != entry.Kind || cold.UnitItems.Entries[n].Ready != entry.Ready || cold.UnitItems.Entries[n].TeamColor != entry.TeamColor || cold.UnitItemObjects[n].World != fresh.UnitItemObjects[n].World {
			t.Fatal("冷建与暖最终目录／地高不符", n)
		}
	}
}
