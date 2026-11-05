package editdoc

import (
	"errors"
	"math"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
	"unsafe"
)

func TestR24HistoryStorageIndependentCapAliasAndOverflowReference(t *testing.T) {
	// amd64：三指针24B（metadata、composite、special）、native切片24B、waterOrigin及对齐8B、五切片120B、cost8B、uint8来源及对齐8B、palette指针8B、shadow切片24B，共224B。
	if unsafe.Sizeof(uintptr(0)) == 8 && (unsafe.Sizeof(historyEntry{}) != 224 || unsafe.Sizeof(Handle{}) != 8 || unsafe.Sizeof(PlacementEvent{}) != 12) {
		t.Fatal("64位独立DOO清单的字段对齐合同改变")
	}
	points := make([]TerrainPointChange, 2, 9)
	writes := make([]water.NativePointWrite, 1, 7)
	otherWrites := make([]water.NativePointWrite, 1, 3)
	handles := make([]Handle, 2, 5)
	events := make([]PlacementEvent, 0, 4)
	updates := make([]PlacementChange, 1, 2)
	child := &specialHistoryGroup{actions: make([]specialHistoryAction, 1, 3)}
	child.actions[0].writes = writes
	root := &specialHistoryGroup{actions: make([]specialHistoryAction, 2, 5)}
	root.actions[0].child, root.actions[1].child = child, child
	history := make([]historyEntry, 2, 6)
	history[0] = historyEntry{points: points[:1], native: writes, added: handles[:1], events: events, special: root, updated: updates}
	history[1] = historyEntry{points: points[1:2], native: otherWrites, removed: handles[1:2], special: root}
	// 金值来自声明的独立分配清单：两个重叠视图及重复树只各拥有一次。
	want := uint64(6)*uint64(unsafe.Sizeof(historyEntry{})) + 9*uint64(unsafe.Sizeof(TerrainPointChange{})) + 10*uint64(unsafe.Sizeof(water.NativePointWrite{})) + 5*uint64(unsafe.Sizeof(Handle{})) + 4*uint64(unsafe.Sizeof(PlacementEvent{})) + 2*uint64(unsafe.Sizeof(PlacementChange{})) + 2*uint64(unsafe.Sizeof(specialHistoryGroup{})) + 8*uint64(unsafe.Sizeof(specialHistoryAction{}))
	got, e := historyStorageBytes(historyStorageView{entries: history, directory: history}, nil)
	if e != nil || got != want {
		t.Fatalf("独立cap/共享清单got=%d want=%d err=%v", got, want, e)
	}
	stroke := &brushSession{points: map[int]TerrainPointChange{}, nativeRecords: map[uint32]water.NativePointWrite{}, historyPointSlots: 8, historyNativeSlots: 4, special: root, specialBuffered: root}
	got, e = historyStorageBytes(historyStorageView{entries: history, directory: history, stroke: stroke, lease: 101}, nil)
	active := uint64(unsafe.Sizeof(brushSession{})) + 8*64 + 4*(uint64(unsafe.Sizeof(water.NativePointWrite{}))+48) + 101
	if e != nil || got != want+active {
		t.Fatal("活动map高水位/树别名/lease未按独立清单收费", got, want+active, e)
	}
	distinct := make([]TerrainPointChange, 2, 9)
	copy(distinct, points)
	history[1].points = distinct
	got, e = historyStorageBytes(historyStorageView{entries: history, directory: history}, nil)
	if e != nil || got != want+9*uint64(unsafe.Sizeof(TerrainPointChange{})) {
		t.Fatal("同内容不同分配被去重", got, e)
	}
	clear(history[1:])
	history = history[:1]
	got, e = historyStorageBytes(historyStorageView{entries: history, directory: history}, nil)
	if e != nil || got != want-3*uint64(unsafe.Sizeof(water.NativePointWrite{})) {
		t.Fatal("clear后遗留正文或目录cap丢费", got, e)
	}
	cycle := &specialHistoryGroup{}
	cycle.actions = []specialHistoryAction{{child: cycle}}
	if _, e = historyStorageBytes(historyStorageView{extra: &historyEntry{special: cycle}}, nil); !errors.Is(e, ErrInvalidEdit) {
		t.Fatal("非法环没有失败关闭", e)
	}
	if _, e = historyMul(math.MaxUint64, 2); !errors.Is(e, ErrHistoryBudget) {
		t.Fatal("乘法溢出漏过", e)
	}
	if _, e = historyAdd(math.MaxUint64, 1); !errors.Is(e, ErrHistoryBudget) {
		t.Fatal("加法溢出漏过", e)
	}
	if _, e = historyQuotaCost(int(^uint(0)>>1), 0, 0, 0, 0); !errors.Is(e, ErrHistoryBudget) {
		t.Fatal("逻辑quota乘加溢出漏过", e)
	}
	var inventory historyInventory
	if e = inventory.region(unsafe.Pointer(unsafe.SliceData(points)), math.MaxUint64, 8, 1); !errors.Is(e, ErrHistoryBudget) {
		t.Fatal("cap字节溢出被当零", e)
	}
	if e = inventory.region(nil, 1, 1, 1); !errors.Is(e, ErrHistoryBudget) {
		t.Fatal("非零cap空指针未拒绝", e)
	}
}

func TestR25CompositeHistoryCapAliasAndTransferReference(t *testing.T) {
	proof := make([]TerrainCompositeReplayPoint, 1, 7)
	seal := &compositeHistorySeal{points: proof}
	history := make([]historyEntry, 2, 3)
	history[0].composite = seal
	history[1].composite = seal
	got, e := historyStorageBytes(historyStorageView{entries: history, directory: history}, nil)
	want := uint64(3)*uint64(unsafe.Sizeof(historyEntry{})) + uint64(unsafe.Sizeof(compositeHistorySeal{})) + 7*uint64(unsafe.Sizeof(TerrainCompositeReplayPoint{}))
	if e != nil || got != want {
		t.Fatal("来源seal/cap或共享身份计量错误", got, want, e)
	}
	distinct := &compositeHistorySeal{points: append([]TerrainCompositeReplayPoint(nil), proof...)}
	history[1].composite = distinct
	next, e := historyStorageBytes(historyStorageView{entries: history, directory: history}, nil)
	extra := uint64(unsafe.Sizeof(compositeHistorySeal{})) + uint64(cap(distinct.points))*uint64(unsafe.Sizeof(TerrainCompositeReplayPoint{}))
	if e != nil || next != want+extra {
		t.Fatal("同内容不同真实分配漏账", next, want+extra, e)
	}
	d := waterDoc(t)
	r25Begin(t, d, "transfer", r25Nothing(RampNothing), 1)
	r25Stamp(t, d, "transfer", 1, r25World(d, 8, 8), false)
	active := d.stroke.compositeProof
	lease := d.stroke.endHistoryCredit
	endOK(t, d, "transfer", 1, false)
	if lease == 0 || len(d.history) != 1 || unsafe.SliceData(active) != unsafe.SliceData(d.history[0].composite.points) {
		t.Fatal("End没有真实转移来源正文所有权")
	}
}
