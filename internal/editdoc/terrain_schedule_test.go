package editdoc

import (
	"encoding/json"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"testing"
)

func TestR11TerrainScheduleColdScopeOrderAndPNStages(t *testing.T) {
	var ref struct {
		States map[string]struct{ PointsHex string }
	}
	json.Unmarshal(r11Reference(t)["main"], &ref)
	d := r11Open(t, r11Hex(t, ref.States["before"].PointsHex), [][4]byte{{'L', 'd', 'r', 't'}}, true)
	cold := d.terrainRuntime.surface
	sum := cold.ScheduleInfo()
	if sum.Tick != 0 || sum.Order != 0 || sum.ResidentCount != 0 || cold.Info().SlotCount != 0 {
		t.Fatal("冷预装冒built/resident")
	}
	for _, c := range cold.ScheduleChunks() {
		if c.Flags != 0 || c.Dirty != 0x8000 || c.CachePresent {
			t.Fatal("冷flags/dirty/cache错误")
		}
	}
	r11Begin(t, d, "interleave", r11Keep())
	m0 := r11Maintain(t, d)
	if d.stroke == nil || m0.Revision != 1 || m0.Terrain.Info().AfterSchedule.Tick != 1 {
		t.Fatal("维护拒活动stroke或推进作者")
	}
	v := r11Stamp(t, d, "interleave", 1, [2]float64{544, 544}, false)
	old := v.Change.Terrain.AfterSurface()
	if v.Change.Terrain.SchedulePatch().Next != old {
		t.Fatal("作者Plan缺同体SchedulePatch")
	}
	m1 := r11Maintain(t, d)
	if m1.Terrain.Info().BeforeOrder != v.Change.Terrain.Info().AfterOrder || m1.Terrain.Info().AfterOrder <= v.Change.Terrain.Info().AfterOrder || m1.Terrain.Info().AfterSchedule.VisibleExecutedThroughOrder < v.Change.Terrain.Info().AfterOrder {
		t.Fatal("因果维护Order未覆盖作者")
	}
	noop := r11Stamp(t, d, "interleave", 2, [2]float64{544, 544}, false)
	if !noop.Change.Noop || noop.Change.Terrain == nil || !noop.Change.Terrain.Info().NativeMaintenance || noop.Change.Terrain.Info().AfterOrder <= m1.Terrain.Info().AfterOrder {
		t.Fatal("合法same-rev空Work被丢Order前缀")
	}
	r11Maintain(t, d)
	endOK(t, d, "interleave", 2, false)
	if old.ScheduleInfo().Tick != 1 || cold.ScheduleInfo() != sum {
		t.Fatal("新维护污染旧根")
	}
	s := d.terrainRuntime.surface
	summary := s.ScheduleInfo()
	input := cliff.ScheduleInput{DocID: d.id, AuthorRevision: d.revision, BeforeOrder: summary.Order, Tick: summary.Tick + 1}
	before := d.State()
	if _, e := d.PlanMaintenance(command(d, "bad-tick"), input); e == nil || d.State() != before || s != d.terrainRuntime.surface {
		t.Fatal("错tick/键前驱被接纳")
	}
}
