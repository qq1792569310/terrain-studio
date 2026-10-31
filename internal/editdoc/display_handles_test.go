package editdoc

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/doo"
)

func TestReserveDisplayHandlesStayOutsideAuthorState(t *testing.T) {
	d := fixtureDocument(t, 9, 9, 2, OpenOptions{DocumentID: "r75-display"})
	before := d.State()
	seed, err := d.InitialScene()
	if err != nil {
		t.Fatal(err)
	}
	savedBefore, err := d.serialize()
	if err != nil {
		t.Fatal(err)
	}
	costBefore := d.terrainBudgetCosts().DocumentOwnedBytes
	creation, stable, order := d.nextCreation, d.nextStableID, d.nextOrder
	quote, err := d.DisplayHandlesReserveBytes(2)
	// 大小来自本包拥有的实际槽结构；两条原作者＋两条预留的新backing会与旧槽并存。
	expectedPeak := 4*uint64(unsafe.Sizeof(placementSlot{})) + 2*uint64(unsafe.Sizeof(Handle{}))
	if err != nil || quote != expectedPeak {
		t.Fatalf("首次精确分配报价异常：%d，期望%d，%v", quote, expectedPeak, err)
	}
	handles, err := d.ReserveDisplayHandles(2)
	expectedHandles := []Handle{{Slot: 2, Generation: 1}, {Slot: 3, Generation: 1}}
	if err != nil || !reflect.DeepEqual(handles, expectedHandles) {
		t.Fatalf("原ordinal显示身份异常：%+v %v", handles, err)
	}
	if quote, err = d.DisplayHandlesReserveBytes(2); err != nil || quote != 0 {
		t.Fatalf("已有memo仍需分配：%d %v", quote, err)
	}
	retry, err := d.ReserveDisplayHandles(2)
	if err != nil || &retry[0] != &handles[0] || len(d.slots) != 4 || len(d.free) != 0 {
		t.Fatalf("重试改变预留或进入free：%+v %v", retry, err)
	}
	if _, err = d.DisplayHandlesReserveBytes(1); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("报价接受不同count：%v", err)
	}
	if _, err = d.ReserveDisplayHandles(1); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("预留接受不同count：%v", err)
	}
	fixedOwned := 2*uint64(unsafe.Sizeof(placementSlot{})) + 2*uint64(unsafe.Sizeof(Handle{}))
	if got := d.terrainBudgetCosts().DocumentOwnedBytes; got != costBefore+fixedOwned {
		t.Fatalf("固定预留成本异常：%d，期望%d", got, costBefore+fixedOwned)
	}
	afterSeed, err := d.InitialScene()
	if err != nil || !reflect.DeepEqual(afterSeed, seed) || d.State() != before || d.nextCreation != creation || d.nextStableID != stable || d.nextOrder != order {
		t.Fatalf("纯显示预留改变作者正文／状态：%v", err)
	}
	savedAfter, err := d.serialize()
	if err != nil || !reflect.DeepEqual(savedAfter, savedBefore) {
		t.Fatalf("纯显示预留改变保存正文：%v", err)
	}
	for _, handle := range handles {
		if _, ok := d.Placement(handle); ok {
			t.Fatal("显示句柄成为作者Placement")
		}
		if _, err = d.Apply(command(d, "display-remove"), Edit{Remove: []Handle{handle}}); !errors.Is(err, ErrInvalidEdit) || d.State() != before {
			t.Fatalf("显示句柄进入作者移除：%v", err)
		}
	}
	added := applyOK(t, d, "author-add", Edit{Add: []PlacementSpec{simplePlacement(0, 0)}})
	if added.Added[0].Handle != (Handle{Slot: 4, Generation: 1}) {
		t.Fatalf("新DOO抢预留槽：%+v", added.Added)
	}
	removed := applyOK(t, d, "author-remove", Edit{Remove: []Handle{added.Added[0].Handle}})
	restored, err := d.Undo(command(d, "undo-remove"))
	if err != nil || !reflect.DeepEqual(restored.Added, removed.Removed) {
		t.Fatalf("Undo未还原真实作者身份：%+v %v", restored, err)
	}
	if _, err = d.Redo(command(d, "redo-remove")); err != nil {
		t.Fatal(err)
	}
	if _, err = d.Undo(command(d, "branch-remove")); err != nil {
		t.Fatal(err)
	}
	if _, err = d.Undo(command(d, "branch-add")); err != nil {
		t.Fatal(err)
	}
	applyOK(t, d, "drop-redo", Edit{Height: []HeightEdit{{Rect: [4]int{1, 1, 1, 1}, DeltaRaw: 1}}})
	reused := applyOK(t, d, "reuse-author-free", Edit{Add: []PlacementSpec{simplePlacement(1, 0)}})
	if reused.Added[0].Handle != (Handle{Slot: 4, Generation: 2}) {
		t.Fatalf("真实作者free复用异常：%+v", reused.Added)
	}
	for _, handle := range handles {
		if _, ok := d.Placement(handle); ok || d.slots[handle.Slot].alive || d.slots[handle.Slot].placement.Handle != (Handle{}) {
			t.Fatal("作者历史或分支回收了显示预留")
		}
	}
	// 本桥固定叶不随作者slots／free扩容变化；去掉本次H后与原非H基线核对。
	snapshot, err := d.ReadHistoryBudgetSnapshot(d.id)
	if err != nil || snapshot.Costs.DocumentOwnedBytes-snapshot.HistoryManagedBytes != costBefore+fixedOwned {
		t.Fatalf("作者增删改变固定显示成本：%+v %v", snapshot, err)
	}
	saved, err := d.serialize()
	if err != nil {
		t.Fatal(err)
	}
	file, err := doo.Parse(saved.writes[doo.FileName])
	if err != nil || len(file.Entries) != 3 || len(saved.savedAlive) != 3 || len(saved.savedValues) != 3 || bytes.Equal(saved.writes[doo.FileName], d.rawDoodads) {
		t.Fatalf("保存未仅包含真实作者对象：%+v %v", file, err)
	}
	if err = d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = d.DisplayHandlesReserveBytes(2); !errors.Is(err, ErrClosed) {
		t.Fatalf("关闭后仍可报价：%v", err)
	}
	if _, err = d.ReserveDisplayHandles(2); !errors.Is(err, ErrClosed) {
		t.Fatalf("关闭后仍可预留：%v", err)
	}
	empty := fixtureDocument(t, 3, 3, 0, OpenOptions{DocumentID: "r75-empty-display"})
	zero, err := empty.ReserveDisplayHandles(0)
	if err != nil || zero != nil || len(empty.slots) != 0 {
		t.Fatalf("空目录分配了显示槽：%+v %v", zero, err)
	}
	if _, err = empty.ReserveDisplayHandles(1); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("空目录没有固定首次count：%v", err)
	}
}
