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
	for i, c := range []struct {
		states []*State
		before *State
	}{
		{[]*State{a, b, a}, b},
		{[]*State{small, b, small}, a},
		{[]*State{small, small}, small},
	} {
		exclude := []*State{c.before}
		census, entries := memoryUnionReceipts(c.states, exclude)
		count, slots := census.count, len(census.slots)
		grant := scheduleMemoryUnionQuote(entries, uint64(slots), len(c.states))
		owned, live := scheduleMemoryUnionWithReceipts(c.states, c.before, census, entries, grant)
		wantOwned := r87cUnionOracle(c.states[:1], nil)
		wantLive := r87cUnionOracle(c.states, exclude)
		if owned != wantOwned || live != wantLive || census.count != count || len(census.slots) != slots {
			t.Fatal("联合量测与独立单根/排除并集不同", i, owned, wantOwned, live, wantLive)
		}
		if owned, live := scheduleMemoryUnionWithReceipts(c.states, c.before, census, entries, grant-1); owned != ^uint64(0) || live != ^uint64(0) {
			t.Fatal("联合量测少付一字节仍通过", i, owned, live)
		}
	}
	r86pCheckScheduleMemoryTally(t, a, b, small)
	runtime.KeepAlive(bodies)
	runtime.KeepAlive(shared)
}

func r86pCheckScheduleMemoryTally(t *testing.T, before, next, borrowed *State) {
	t.Helper()
	oldBefore, oldNext, oldBorrowed := before.memory, next.memory, borrowed.memory
	stop := errors.New("受控增量目录信用不足")
	var peak uint64
	run := func(limit uint64, verify bool) (scheduleMemoryTally, error) {
		var meter scheduleMemoryTally
		var current *State
		var held []*State
		check := func(workspace uint64) error {
			peak = max(peak, workspace)
			if workspace > limit {
				return stop
			}
			return nil
		}
		assert := func() {
			if !verify {
				return
			}
			t.Helper()
			states := append([]*State{current}, held...)
			wantOwned := r87cUnionOracle([]*State{current}, nil)
			wantLive := r87cUnionOracle(states, []*State{before})
			if meter.owned != wantOwned || meter.live != wantLive {
				t.Fatal("增减票据的单根或排除旧根并集不同", meter.owned, wantOwned, meter.live, wantLive)
			}
			seen := map[*memoryReceipt]bool{}
			var entries, roots uint64
			var walk func(*memoryReceipt)
			walk = func(r *memoryReceipt) {
				if r == nil || seen[r] {
					return
				}
				seen[r] = true
				entries += uint64(len(r.allocations)) + 1
				for _, c := range r.children {
					walk(c)
				}
			}
			for _, s := range append(states, before) {
				if s != nil {
					roots++
					walk(s.memory.receipt)
				}
			}
			if meter.entries != entries || meter.roots != roots || meter.receiptCount != len(seen) {
				t.Fatal("活票据目录包含退役根或丢重复根引用", meter.entries, entries, meter.roots, roots, meter.receiptCount, len(seen))
			}
			for _, slot := range meter.receipts {
				if slot.receipt != nil && !seen[slot.receipt] {
					t.Fatal("目录仍钉住已归还的票据")
				}
			}
			if quote := memoryUnionWorkspace(states, []*State{before}); meter.finalWorkspace() < quote {
				t.Fatal("最终独立并集报价上界不足", meter.finalWorkspace(), quote)
			}
			for _, includeHeld := range []bool{false, true} {
				returned := []*State{current}
				if includeHeld {
					returned = append(returned, held...)
				}
				var rootEntries uint64
				for _, s := range append(returned, before) {
					if s != nil && s.memory != nil {
						rootEntries++
					}
				}
				wantRetained := r87cUnionOracle(returned, []*State{before})
				wantWorkspace := memoryUnionWorkspace(returned, []*State{before})
				oldCounts := [6]uint64{meter.owned, meter.live, meter.entries, meter.roots, uint64(meter.receiptCount), uint64(meter.allocationCount)}
				oldCapacity := [2]int{cap(meter.receipts), cap(meter.allocations)}
				for pass := 0; pass < 2; pass++ {
					retained, workspace := meter.returnedMemory(includeHeld, rootEntries)
					if retained != wantRetained || workspace != wantWorkspace {
						t.Fatal("终态槽表与原返回域差集或实际报价不同", includeHeld, pass, retained, wantRetained, workspace, wantWorkspace)
					}
					if counts := [6]uint64{meter.owned, meter.live, meter.entries, meter.roots, uint64(meter.receiptCount), uint64(meter.allocationCount)}; counts != oldCounts || [2]int{cap(meter.receipts), cap(meter.allocations)} != oldCapacity {
						t.Fatal("终态只读计量改变活根账或目录容量")
					}
				}
			}
		}
		r := scheduleMemoryRootOf(before)
		if e := meter.retainRoot(r, scheduleMemoryBefore, check); e != nil {
			return meter, e
		}
		meter.before = r
		setCurrent := func(s *State) error {
			if e := meter.setCurrent(s, check); e != nil {
				return e
			}
			current = s
			assert()
			return nil
		}
		if e := setCurrent(next); e != nil {
			return meter, e
		}
		// 同一个冻结根重复检查不申请目录，也不重走共享分支。
		if e := meter.setCurrent(next, func(uint64) error { return stop }); e != nil {
			t.Fatal("相同当前根仍重新分配工作区", e)
		}
		for _, s := range []*State{next, next, borrowed, nil} {
			if e := meter.retainRoot(scheduleMemoryRootOf(s), scheduleMemoryHeld, check); e != nil {
				return meter, e
			}
			held = append(held, s)
			assert()
		}
		if e := setCurrent(before); e != nil {
			return meter, e
		}
		meter.releaseRoot(scheduleMemoryRootOf(held[0]), scheduleMemoryHeld)
		held = held[1:]
		assert()
		meter.releaseRoot(scheduleMemoryRootOf(borrowed), scheduleMemoryHeld)
		held = []*State{next, nil}
		assert()
		if e := setCurrent(borrowed); e != nil {
			return meter, e
		}
		meter.releaseRoot(scheduleMemoryRootOf(next), scheduleMemoryHeld)
		held = nil
		assert()
		// 当前State可原址换memory；退旧根必须用先前保存的真实receipt。
		mutable := borrowed.Clone()
		if e := setCurrent(mutable); e != nil {
			return meter, e
		}
		mutable.memory = next.memory
		if e := setCurrent(mutable); e != nil {
			return meter, e
		}
		if e := setCurrent(next); e != nil {
			return meter, e
		}
		if e := setCurrent(nil); e != nil {
			return meter, e
		}
		meter.releaseRoot(meter.before, scheduleMemoryBefore)
		meter.before = scheduleMemoryRoot{}
		if verify {
			for _, includeHeld := range []bool{false, true} {
				if retained, workspace := meter.returnedMemory(includeHeld, 0); retained != 0 || workspace != memoryUnionWorkspace(nil, nil) {
					t.Fatal("空终态槽表仍收费或改变空并集报价", includeHeld, retained, workspace)
				}
			}
			if meter.roots != 0 || meter.entries != 0 || meter.owned != 0 || meter.live != 0 || meter.receiptCount != 0 || meter.allocationCount != 0 {
				t.Fatal("最后一个根退出后仍保活或收费", meter.roots, meter.entries, meter.owned, meter.live, meter.receiptCount, meter.allocationCount)
			}
			for _, slot := range meter.receipts {
				if slot != (scheduleReceiptSlot{}) {
					t.Fatal("退役票据指针未清空")
				}
			}
			for _, slot := range meter.allocations {
				if slot != (scheduleAllocationSlot{}) {
					t.Fatal("退役分配身份未清空")
				}
			}
		}
		return meter, nil
	}
	if _, e := run(^uint64(0), true); e != nil {
		t.Fatal(e)
	}
	limit := peak - 1
	if meter, e := run(limit, false); !errors.Is(e, stop) || meter.workspace() > limit {
		t.Fatal("少付一字节仍创建增长目录", e, meter.workspace(), limit)
	}
	var empty scheduleMemoryTally
	if e := empty.setCurrent(next, func(uint64) error { return stop }); !errors.Is(e, stop) || len(empty.receipts) != 0 || len(empty.allocations) != 0 || empty.roots != 0 {
		t.Fatal("首次分配前拒绝没有保空目录", e)
	}
	if before.memory != oldBefore || next.memory != oldNext || borrowed.memory != oldBorrowed {
		t.Fatal("目录拒绝或切根改写冻结源")
	}
}

func TestR114ScheduleReturnedMemory(t *testing.T) {
	// 来源：schedule_reference_test.go既有17×17真实冷调度夹具及独立map封口断言。
	before, snapshot, _ := r11ScheduledFixture(t)
	in := r11ScheduleInput(before, [4]float32{-4096, -4096, 8192, 8192})
	in.CandidateBytes = 24 << 20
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
	r86kScheduleSealAndRetained(t, before, streaming)
	returned := r87cUnionOracle([]*State{streaming.Next}, []*State{before})
	withPin := r87cUnionOracle([]*State{streaming.Next, pinned}, []*State{before})
	if withPin <= returned {
		t.Fatal("夹具未形成只属峰值的Held独占体", withPin, returned)
	}
	assertBefore()
	collector, e := PrepareSchedule(before, in, snapshot, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	if len(collector.Executions) != len(stageInfos) || collector.After != streaming.After || collector.Next.Info().Key != streaming.Next.Info().Key || collector.RetainedBytes <= streaming.RetainedBytes {
		t.Fatal("collect与streaming的终态身份或实际保留域不同")
	}
	for i, step := range collector.Executions {
		if step.Surface.Info() != stageInfos[i] || step.Surface.ScheduleInfo() != stageSchedules[i] {
			t.Fatal("collect与streaming的实际Stage身份不同", i)
		}
	}
	r86kScheduleSealAndRetained(t, before, collector)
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
	for _, tc := range []struct {
		name string
		cap  uint64
	}{{"峰值少一字节", streaming.PeakBytes - 1}, {"首次分配不足", 1024}} {
		t.Run(tc.name, func(t *testing.T) {
			limited := in
			limited.CandidateBytes = tc.cap
			if failed, e := PrepareScheduleConsumed(before, limited, snapshot, rlimits(), func(ScheduleExecution) error { return nil }); e == nil || failed.Next != nil {
				t.Fatal("低预算仍接纳终态候选", tc.cap, e)
			}
			assertBefore()
		})
	}
	runtime.KeepAlive(pinned)
}
