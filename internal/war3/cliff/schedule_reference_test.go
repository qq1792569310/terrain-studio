package cliff

import (
	"math"
	"testing"
)

func r11ScheduleInput(s *State, rect [4]float32) ScheduleInput {
	q := s.ScheduleInfo()
	c := ScheduleCamera{ProfileKey: Key{1}, SourceKey: Key{2}, Width: 1280, Height: 780, Rect: rect}
	for i := range c.Planes {
		c.Planes[i][3] = -1
	}
	return ScheduleInput{DocID: s.stamp.DocumentID, AuthorRevision: s.stamp.Revision, BeforeOrder: q.Order, AfterOrder: q.Order + 1, Tick: q.Tick, BeforeSurfaceKey: s.key, BeforeScheduleKey: q.Key, CurrentPaletteKey: s.PaletteKey(), LayoutKey: s.layout.info.Key, Camera: c, Policy: SchedulePolicy{Key: Key{3}, BootstrapKey: q.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
}
func r11ScheduledFixture(t *testing.T) (*State, GroundSnapshot, *TopologyCatalog) {
	t.Helper()
	s, snap, cat := r10TopologyFixture(t, 17, 17, 14, false, 1, true)
	n, e := ColdSchedule(s, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	return n, snap, cat
}
func r11ScheduleMaintain(t *testing.T, s *State, snap GroundSnapshot, rect [4]float32) SchedulePatch {
	t.Helper()
	snap.Stamp = s.stamp
	snap.View.Patch = nil
	p, e := PrepareSchedule(s, r11ScheduleInput(s, rect), snap, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func r11ScheduleEdges(t *testing.T) {
	t.Helper()
	box := AABB{Min: Vec3{}, Max: Vec3{1, 1, 1}}
	camera := ScheduleCamera{}
	for i := range camera.Planes {
		camera.Planes[i][3] = -1
	}
	if !scheduleFrustum(box, camera) {
		t.Fatal("负面内点被拒")
	}
	camera.Planes[0][3] = 0
	if scheduleFrustum(box, camera) {
		t.Fatal("+0应拒绝")
	}
	camera.Planes[0] = [4]float32{math.Float32frombits(0x80000000), math.Float32frombits(0x80000000), math.Float32frombits(0x80000000), math.Float32frombits(0x80000000)}
	if !scheduleFrustum(box, camera) {
		t.Fatal("全负零存值sign应接受")
	}
}
