package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
)

func TestKKWEPlacementTransformAndPolicy(t *testing.T) {
	d := fixtureDocument(t, 9, 9, 3, OpenOptions{})
	seed, _ := d.InitialScene()
	old := seed.Placements[1]
	entry := d.slots[old.Handle.Slot].entry.Clone()
	var intents []PlacementIntent
	d.placementPolicy = func(p PlacementIntent) error { intents = append(intents, p); return nil }
	next := PlacementTransform{Handle: old.Handle, Position: [3]float32{5000, -2000, 128}, Angle: 1.25, Scale: [3]float32{2, 0.5, -1}}
	change := applyOK(t, d, "transform", Edit{Update: []PlacementTransform{next}})
	if len(change.Updated) != 1 || change.Updated[0].Before.Handle != old.Handle || len(intents) != 1 || !intents[0].BeforePresent || !intents[0].AfterPresent {
		t.Fatal("变换意图或身份错误")
	}
	if got, _ := d.Placement(old.Handle); got.Position != next.Position || got.Angle != next.Angle || got.Scale != next.Scale {
		t.Fatal("变换未写入作者")
	}
	current := d.slots[old.Handle.Slot].entry
	if current.UniqueID != entry.UniqueID || current.ItemTable != entry.ItemTable || current.TypeID != entry.TypeID || current.Flags != entry.Flags || current.Life != entry.Life || len(current.ItemSets) != len(entry.ItemSets) {
		t.Fatal("变换重建了原创建或掉落字段")
	}
	if len(d.QueryPlacements([4]float32{4900, -2100, 5100, -1900})) != 1 {
		t.Fatal("变换未重挂新空间桶")
	}
	change.Updated[0].After.Position[0] = 0
	d.placementPolicy = func(PlacementIntent) error { return ErrUnsupported }
	before := d.State()
	if _, err := d.Undo(command(d, "deny-undo")); !errors.Is(err, ErrUnsupported) || d.State() != before {
		t.Fatal("历史在政策前已经提交")
	}
	d.placementPolicy = func(PlacementIntent) error { return nil }
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.Placement(old.Handle); !samePlacement(got, old) {
		t.Fatal("变换Undo未恢复原位元")
	}
	if _, err := d.Redo(command(d, "redo")); err != nil {
		t.Fatal(err)
	}
	removed := applyOK(t, d, "remove", Edit{Remove: []Handle{old.Handle}})
	if len(removed.Removed) != 1 {
		t.Fatal("删除失败")
	}
	if _, err := d.Undo(command(d, "undo-remove")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Apply(command(d, "mixed"), Edit{Remove: []Handle{old.Handle}, Update: []PlacementTransform{next}}); !errors.Is(err, ErrInvalidEdit) {
		t.Fatal("同handle交叉修改被接纳")
	}
}

func TestKKWEPoliciesFailClosedAndHistoryAtomic(t *testing.T) {
	terrain, doodads := fixtureMembers(t, 9, 9, 1)
	d, err := newFromMembers(terrain, doodads, true, OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, edit := range []Edit{{Height: []HeightEdit{{[4]int{4, 4, 4, 4}, 1}}}, {Add: []PlacementSpec{simplePlacement(0, 0)}}, {Remove: []Handle{{0, 1}}}, {Update: []PlacementTransform{{Handle: Handle{0, 1}, Position: [3]float32{1, 2, 3}, Angle: 1, Scale: [3]float32{1, 1, 1}}}}} {
		if _, err := d.Apply(command(d, "deny"), edit); !errors.Is(err, ErrUnsupported) || d.State().Revision != 1 {
			t.Fatalf("缺失policy未拒绝：%v", err)
		}
	}
	d.terrainPolicy = func(TerrainIntent) error { return nil }
	d.placementPolicy = func(PlacementIntent) error { return nil }
	applyOK(t, d, "both", Edit{Height: []HeightEdit{{[4]int{4, 4, 4, 4}, 16}}, Remove: []Handle{{0, 1}}})
	d.terrainPolicy = nil
	before := d.State()
	if _, err := d.Undo(command(d, "undo-denied")); !errors.Is(err, ErrUnsupported) || d.State() != before {
		t.Fatal("Undo地形policy失败仍改桶/历史")
	}
	if _, ok := d.Placement(Handle{0, 1}); ok {
		t.Fatal("失败Undo重加对象")
	}
	d.terrainPolicy = func(TerrainIntent) error { return nil }
	if _, err := d.Undo(command(d, "undo-ok")); err != nil {
		t.Fatal(err)
	}
	d.placementPolicy = nil
	before = d.State()
	if _, err := d.Redo(command(d, "redo-denied")); !errors.Is(err, ErrUnsupported) || d.State() != before {
		t.Fatal("Redo对象policy失败仍修改地形")
	}
}

func TestKKWESaveCheckpointAndReopen(t *testing.T) {
	d, output := fakeSaveDocument(t)
	seed, _ := d.InitialScene()
	p := seed.Placements[0]
	applyOK(t, d, "transform", Edit{Update: []PlacementTransform{{Handle: p.Handle, Position: [3]float32{100, 200, -32}, Angle: 0.75, Scale: [3]float32{1, 2, 3}}}})
	var savedDOO []byte
	d.saver = func(_, _ string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		savedDOO = bytes.Clone(writes[doo.FileName])
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256(savedDOO))
		return nil
	}
	receipt, err := d.SaveAs(output)
	if err != nil || len(receipt.WrittenMembers) != 1 || receipt.WrittenMembers[0] != doo.FileName || d.State().Dirty {
		t.Fatalf("变换存盘checkpoint错误：%v", err)
	}
	f, err := doo.Parse(savedDOO)
	if err != nil || f.Entries[0].UniqueID != d.slots[p.Handle.Slot].entry.UniqueID || f.Entries[0].X != 100 || f.Entries[0].Z != -32 {
		t.Fatal("变换写出被旧缓存遮蔽")
	}
	if _, err := d.Undo(command(d, "undo-saved")); err != nil || !d.State().Dirty {
		t.Fatal("Undo离开完整变换checkpoint未dirty")
	}
	if _, err := d.Redo(command(d, "redo-saved")); err != nil || d.State().Dirty {
		t.Fatal("Redo返回完整变换checkpoint未清dirty")
	}
	data, err := d.serialize()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := newFromMembers(data.expected["war3map.w3e"], savedDOO, true, testOptions(OpenOptions{}))
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	values, _ := reopened.InitialScene()
	if values.Placements[0].Position != ([3]float32{100, 200, -32}) || !bytes.Equal(f.Entries[1].OriginalBytes(), d.slots[1].entry.OriginalBytes()) {
		t.Fatal("重开变换或未改原行失真")
	}
}

func TestKKWEReadTerrainBounds(t *testing.T) {
	d := fixtureDocument(t, 66, 66, 0, OpenOptions{})
	if v, err := d.ReadTerrain(1, [4]int{0, 0, 63, 63}); err != nil || len(v.Points) != 4096 {
		t.Fatal("4096点边界读取失败")
	}
	for _, r := range [][4]int{{0, 0, 64, 63}, {0, 0, 66, 1}, {-1, 0, 1, 1}, {2, 1, 1, 2}} {
		if _, err := d.ReadTerrain(1, r); !errors.Is(err, ErrInvalidEdit) {
			t.Fatal("非法矩形被接纳")
		}
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ReadTerrain(1, [4]int{0, 0, 0, 0}); !errors.Is(err, ErrClosed) {
		t.Fatal("关闭后仍读正文")
	}
}
