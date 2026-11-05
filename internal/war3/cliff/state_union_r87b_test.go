package cliff

import (
	"runtime"
	"testing"
	"unsafe"
)

// R87b：并集超过原固定32768槽后仍按不同票据去重计数；报价随去重集终槽数计入，足付可量测、少一字节拒绝。
func TestR87bMemoryUnionBeyond32768Receipts(t *testing.T) {
	const leaves, shared = 40000, 20000
	bodies := make([]*[8]byte, leaves)
	receipts := make([]*memoryReceipt, leaves)
	for i := range receipts {
		bodies[i] = new([8]byte)
		r := &memoryReceipt{}
		r.add(allocationOf(bodies[i]))
		r.finish()
		receipts[i] = r
	}
	root := func(children []*memoryReceipt) *State {
		r := &memoryReceipt{children: append([]*memoryReceipt(nil), children...)}
		m := &stateMemory{receipt: r}
		r.add(allocationOf(m))
		r.finish()
		return &State{memory: m}
	}
	// a、b各持30000张叶票据，其中20000张共享；并集40000张叶加2张根，超过原表容量。
	half := (leaves + shared) / 2
	a, b := root(receipts[:half]), root(receipts[leaves-half:])
	want := uint64(2)
	wantBytes := 2 * uint64(unsafe.Sizeof(State{}))
	for _, r := range append([]*memoryReceipt{a.memory.receipt, b.memory.receipt}, receipts...) {
		want += uint64(len(r.allocations)) + 1
		for _, x := range r.allocations {
			wantBytes += x.bytes
		}
	}
	if got := memoryUnionEntries([]*State{a, b}, nil); got != want {
		t.Fatal("超过32768张票据的并集计数错误", got, want)
	}
	if got := memoryUnionEntries([]*State{a}, []*State{b}); got != want {
		t.Fatal("states与exclude之间未按票据去重", got, want)
	}
	if got := memoryUnionEntries([]*State{a, b, a}, nil); got != want+1 {
		t.Fatal("重复State应只多计一项而不重计票据", got, want+1)
	}
	// 40002张票据使去重集翻倍到65536槽；报价按终槽数计入，不另设上限。
	quote := uint64(1<<19 + 16*(65536-32768) + 64*want)
	if got, e := OwnedUnionWorkspace([]*State{a, b}); e != nil || got != quote {
		t.Fatal("报价未随去重集终槽数计入", got, quote, e)
	}
	if got, e := OwnedUnionBytesWithWorkspace([]*State{a, b}, quote); e != nil || got != wantBytes {
		t.Fatal("足付并集未按真实不同分配量测", got, wantBytes, e)
	}
	if _, e := OwnedUnionBytesWithWorkspace([]*State{a, b}, quote-1); e == nil {
		t.Fatal("少付一字节仍量测")
	}
	// 报价与字节遍历共用一次census：与分开调用同值同错。
	census, e := NewOwnedUnionCensus([]*State{a, b})
	if e != nil || census.Workspace() != quote {
		t.Fatal("census报价与OwnedUnionWorkspace不同", e)
	}
	if got, e := census.UnionBytes(quote); e != nil || got != wantBytes {
		t.Fatal("census足付并集与OwnedUnionBytesWithWorkspace不同", got, wantBytes, e)
	}
	if _, e := census.UnionBytes(quote - 1); e == nil {
		t.Fatal("census少付一字节仍量测")
	}
	if _, e := NewOwnedUnionCensus([]*State{a, nil}); e == nil {
		t.Fatal("census未按OwnedUnionWorkspace校验缺票据根")
	}
	delta := NewOwnedDeltaCensus(b, a)
	if w := delta.Workspace(); w != NewOwnedWorkspaceBytes(b, a) || delta.DeltaBytes(w) != NewOwnedBytesWithWorkspace(b, a, w) || delta.DeltaBytes(OwnedUnionWorkspaceBytes) != NewOwnedBytes(b, a) || delta.DeltaBytes(w-1) != ^uint64(0) {
		t.Fatal("差量census与NewOwned*不同")
	}
	if none := NewOwnedDeltaCensus(b, nil); none != nil || none.Workspace() != 0 || none.DeltaBytes(0) != 0 {
		t.Fatal("after为nil的差量census应等同0")
	}
	// 不超过初始表7/8装载的小并集保持原固定表报价。
	small := root(receipts[:100])
	if got := memoryUnionWorkspace([]*State{small}, nil); got != 1<<19+64*memoryUnionEntries([]*State{small}, nil) {
		t.Fatal("小并集报价偏离原固定表", got)
	}
	runtime.KeepAlive(bodies)
}
