package cliff

import "testing"

func TestR14ScheduleWaterShoreSelectorsKeepNativeCallDomains(t *testing.T) {
	s, snap, _ := r11ScheduledFixture(t)
	built := r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
	n := built.Clone()
	root := *built.schedule
	v := pageGet(root.chunks, 0)
	v.Dirty = 0x20 | 2 | 0x40 | 0x80
	scheduleSet(&root, v)
	n.schedule = &root
	n.seal()
	p, e := PrepareSchedule(n, r11ScheduleInput(n, [4]float32{-4096, -4096, 8192, 8192}), snap, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	var kinds []ScheduleActionKind
	for _, a := range p.Actions {
		if a.Chunk == 0 && (a.Kind == ScheduleDiagnostic || a.Kind == ScheduleWater || a.Kind == ScheduleShore || a.Kind == ScheduleHeight) {
			kinds = append(kinds, a.Kind)
		}
	}
	want := []ScheduleActionKind{ScheduleDiagnostic, ScheduleWater, ScheduleShore, ScheduleDiagnostic}
	if len(kinds) != len(want) {
		t.Fatal("原20/2/40/80未各自分型", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatal("water/shore混作Height或Diagnostic", kinds)
		}
	}
	if pageGet(built.schedule.chunks, 0).Dirty != 0 || pageGet(n.schedule.chunks, 0).Dirty != 0xe2 {
		t.Fatal("调度订正写穿旧根")
	}
}
