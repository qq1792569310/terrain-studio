package cliff

import (
	"errors"
	"reflect"
	"runtime"
	"testing"
	"unsafe"
)

// R87c前的两个动态map遍历，作为字节并集的对照。
func r87cUnionOracle(states, exclude []*State) uint64 {
	seen := map[memoryAllocation]bool{}
	visited := map[*memoryReceipt]bool{}
	var total uint64
	var walk func(*memoryReceipt, bool)
	walk = func(r *memoryReceipt, count bool) {
		if r == nil || visited[r] {
			return
		}
		visited[r] = true
		for _, a := range r.allocations {
			if !seen[a] {
				seen[a] = true
				if count {
					total += a.bytes
				}
			}
		}
		for _, c := range r.children {
			walk(c, count)
		}
	}
	for _, s := range exclude {
		if s != nil && s.memory != nil {
			seen[allocationOf(s)] = true
			walk(s.memory.receipt, false)
		}
	}
	for _, s := range states {
		if s == nil {
			continue
		}
		a := allocationOf(s)
		if !seen[a] {
			seen[a] = true
			total += a.bytes
		}
		if s.memory != nil {
			walk(s.memory.receipt, true)
		} else {
			total += s.cost.OwnedBytes - uint64(unsafe.Sizeof(*s))
		}
	}
	return total
}

// R87c：位图＋定长身份集的字节遍历与原两个map逐字节相同；覆盖根内共享票据、跨票据同一分配身份、exclude、无票据State、重复State与超32768张票据。
func TestR87cMemoryUnionMatchesMapWalk(t *testing.T) {
	const leaves = 40000
	shared := new([16]byte)
	bodies := make([]*[8]byte, leaves)
	receipts := make([]*memoryReceipt, leaves)
	for i := range receipts {
		bodies[i] = new([8]byte)
		r := &memoryReceipt{}
		r.add(allocationOf(bodies[i]))
		if i%7 == 0 {
			r.add(allocationOf(shared))
		}
		if i%11 == 0 {
			// 同一真实backing首地址的不同申报长度仍是两个分配身份。
			a := allocationOf(shared)
			a.bytes /= 2
			r.add(a)
		}
		r.finish()
		receipts[i] = r
	}
	mid := &memoryReceipt{children: append([]*memoryReceipt(nil), receipts[:100]...)}
	mid.add(allocationOf(shared))
	mid.finish()
	root := func(children ...[]*memoryReceipt) *State {
		r := &memoryReceipt{}
		for _, c := range children {
			r.children = append(r.children, c...)
		}
		m := &stateMemory{receipt: r}
		r.add(allocationOf(m))
		r.finish()
		return &State{memory: m}
	}
	a := root([]*memoryReceipt{mid}, receipts[:30000])
	b := root(receipts[10000:])
	small := root(receipts[:50])
	cold := &State{cost: Cost{OwnedBytes: uint64(unsafe.Sizeof(State{})) + 1234}}
	for i, c := range []struct{ states, exclude []*State }{
		{[]*State{a, b}, nil},
		{[]*State{b}, []*State{a}},
		{[]*State{a, b, a, cold, nil}, []*State{nil}},
		{[]*State{cold, small}, []*State{a, b}},
		{[]*State{small}, nil},
		{[]*State{a}, []*State{a}},
		{nil, nil},
	} {
		want := r87cUnionOracle(c.states, c.exclude)
		grant := memoryUnionWorkspace(c.states, c.exclude)
		if got := memoryUnionWithWorkspace(c.states, c.exclude, grant); got != want {
			t.Fatal("字节并集与原map遍历不同", i, got, want)
		}
		if got := memoryUnionWithWorkspace(c.states, c.exclude, grant-1); got != ^uint64(0) {
			t.Fatal("少付一字节仍量测", i, got)
		}
		// 同次census可直接报价并反复量测，visited只能属于各次字节遍历。
		census, entries := memoryUnionReceipts(c.states, c.exclude)
		count, slots := census.count, len(census.slots)
		if quote := memoryUnionQuote(entries, uint64(slots)); quote != grant {
			t.Fatal("同次census改变原workspace报价", i, quote, grant)
		}
		for pass := 0; pass < 2; pass++ {
			if got := memoryUnionWithReceipts(c.states, c.exclude, census, entries, grant); got != want || census.count != count || len(census.slots) != slots {
				t.Fatal("复用census量测不符或写入冻结目录", i, pass, got, want)
			}
		}
		if got := memoryUnionWithReceipts(c.states, c.exclude, census, entries, grant-1); got != ^uint64(0) {
			t.Fatal("复用census绕过少付拒绝", i, got)
		}
	}
	runtime.KeepAlive(bodies)
	runtime.KeepAlive(shared)
}

func TestScheduleWithoutCandidateBudgetPreservesSnapshots(t *testing.T) {
	// 来源：schedule_reference_test.go既有17×17真实冷调度夹具及独立map封口断言。
	before, snapshot, _ := r11ScheduledFixture(t)
	in := r11ScheduleInput(before, [4]float32{-4096, -4096, 8192, 8192})
	in.CandidateBytes = 1
	oldInfo, oldMemory := before.Info(), before.memory
	oldChunks := before.ScheduleChunks()
	assertBefore := func() {
		t.Helper()
		if before.Info() != oldInfo || before.memory != oldMemory || !reflect.DeepEqual(before.ScheduleChunks(), oldChunks) {
			t.Fatal("终态计量或拒绝路径改写冻结前驱")
		}
	}
	var pinned *State
	var pinnedInfo StateInfo
	var pinnedChunks []ChunkSchedule
	var stageInfos []StateInfo
	var stageSchedules []ScheduleSummary
	streaming, e := PrepareScheduleConsumed(before, in, snapshot, rlimits(), func(step ScheduleExecution) error {
		if pinned != nil && (pinned.Info() != pinnedInfo || !reflect.DeepEqual(pinned.ScheduleChunks(), pinnedChunks)) {
			t.Fatal("终态流式路径写穿上一冻结Stage")
		}
		pinned = step.Surface
		pinnedInfo, pinnedChunks = pinned.Info(), pinned.ScheduleChunks()
		stageInfos = append(stageInfos, pinnedInfo)
		stageSchedules = append(stageSchedules, pinned.ScheduleInfo())
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if pinned == nil || len(stageInfos) != 16 || len(streaming.Executions) != 0 || pinned.Info() != pinnedInfo || !reflect.DeepEqual(pinned.ScheduleChunks(), pinnedChunks) {
		t.Fatal("流式终态丢Stage、保Execution或改写最后pin")
	}
	assertBefore()
	collector, e := PrepareSchedule(before, in, snapshot, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	if len(collector.Executions) != len(stageInfos) || collector.After != streaming.After || collector.Next.Info().Key != streaming.Next.Info().Key {
		t.Fatal("collect与streaming的终态身份或实际保留域不同")
	}
	for i, step := range collector.Executions {
		if step.Surface.Info() != stageInfos[i] || step.Surface.ScheduleInfo() != stageSchedules[i] {
			t.Fatal("collect与streaming的实际Stage身份不同", i)
		}
	}
	assertBefore()
	stop := errors.New("受控终态同步消费失败")
	calls := 0
	failed, e := PrepareScheduleConsumed(before, in, snapshot, rlimits(), func(ScheduleExecution) error {
		calls++
		if calls == 2 {
			return stop
		}
		return nil
	})
	if !errors.Is(e, stop) || failed.Next != nil || calls != 2 {
		t.Fatal("同步消费失败仍返回半笔终态", e, calls)
	}
	assertBefore()
	runtime.KeepAlive(pinned)
}
