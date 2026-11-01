package cliff

import "testing"

// ScheduleIdle为真时，真实维护除tick/Order/LastUse记账外不得有任何变化；否则判定漏了分支。
func r87IdleMatches(t *testing.T, before *State, snap GroundSnapshot, rect [4]float32) SchedulePatch {
	t.Helper()
	in := r11ScheduleInput(before, rect)
	if !before.ScheduleIdle(in.Camera, in.Policy) {
		t.Fatal("应判空闲却未判", rect)
	}
	p := r11ScheduleMaintain(t, before, snap, rect)
	if len(p.Actions)+len(p.Executions)+len(p.Rebuilt)+len(p.Destroyed)+len(p.CacheCreated)+len(p.CacheRetired)+len(p.PathingChunks) != 0 {
		t.Fatal("判空闲的维护仍有实际动作", p.Actions)
	}
	a, b := before.ScheduleInfo(), p.Next.ScheduleInfo()
	if a.ScopeKey != b.ScopeKey || a.DerivedKey != b.DerivedKey || a.ResidentCount != b.ResidentCount || a.PendingCount != b.PendingCount || a.RequiredAuthorOrder != b.RequiredAuthorOrder || a.VisibleExecutedThroughOrder != b.VisibleExecutedThroughOrder {
		t.Fatal("判空闲的维护改了scope/派生/驻留/待办", a, b)
	}
	old, next := before.ScheduleChunks(), p.Next.ScheduleChunks()
	for i := range old {
		x, y := old[i], next[i]
		x.LastUse, y.LastUse = 0, 0
		if x != y {
			t.Fatal("判空闲的维护改了块目录", old[i], next[i])
		}
	}
	return p
}

func TestR87ScheduleIdleMatchesMaintenance(t *testing.T) {
	s, snap, _ := r10TopologyFixture(t, 33, 33, 14, false, 1, true)
	cold, e := ColdSchedule(s, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	full := [4]float32{-20000, -20000, 20000, 20000}
	away := [4]float32{16000, 16000, 17000, 17000}
	in := r11ScheduleInput(cold, full)
	if cold.ScheduleIdle(in.Camera, in.Policy) {
		t.Fatal("冷根未构造仍判空闲")
	}
	first := r11ScheduleMaintain(t, cold, snap, full)
	if len(first.Rebuilt) != 64 {
		t.Fatal("首维护未构造全部块", len(first.Rebuilt))
	}
	clean := r87IdleMatches(t, first.Next, snap, full)

	// 相机离开：驻留/cache变化必须维护；退cache后在200帧内再判空闲。
	in = r11ScheduleInput(clean.Next, away)
	if clean.Next.ScheduleIdle(in.Camera, in.Policy) {
		t.Fatal("相机离开仍判空闲")
	}
	left := r11ScheduleMaintain(t, clean.Next, snap, away)
	if len(left.CacheRetired) != 64 || len(left.Destroyed) != 0 {
		t.Fatal("离开维护未退cache或提前销毁", len(left.CacheRetired), len(left.Destroyed))
	}
	r87IdleMatches(t, left.Next, snap, away)

	// 原200/201淘汰阈值：越过阈值的那一笔维护不能被空闲吞掉。
	lastUse := pageGet(left.Next.schedule.chunks, 0).LastUse
	for _, gap := range []uint32{200, 201} {
		n := left.Next.Clone()
		r := *n.schedule
		r.tick = lastUse + gap
		n.schedule = &r
		r.seal(n.layout)
		n.seal()
		in = r11ScheduleInput(n, away)
		if n.ScheduleIdle(in.Camera, in.Policy) != (gap == 200) {
			t.Fatal("200/201淘汰阈值判定错误", gap)
		}
		if gap == 201 {
			out := r11ScheduleMaintain(t, n, snap, away)
			if len(out.Destroyed) != 64 {
				t.Fatal("越阈值维护未销毁", len(out.Destroyed))
			}
			r87IdleMatches(t, out.Next, snap, away)
		}
	}

	// 驻留块有待处理脏位时必须维护。
	n := clean.Next.Clone()
	r := *n.schedule
	n.schedule = &r
	v := pageGet(r.chunks, 0)
	v.Dirty |= 4
	scheduleSet(&r, v)
	r.seal(n.layout)
	n.seal()
	in = r11ScheduleInput(n, full)
	if n.ScheduleIdle(in.Camera, in.Policy) {
		t.Fatal("驻留块待处理material仍判空闲")
	}
}
