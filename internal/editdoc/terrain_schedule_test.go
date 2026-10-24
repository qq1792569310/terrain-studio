package editdoc

import (
	"bytes"
	"encoding/json"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"testing"
)

func TestR11TerrainScheduleColdScopeOrderAndPNStages(t *testing.T) {
	t.Run("Doc首次维护扩头保Redo", r11DocMaintenanceDisplayAppend)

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

// 直接走Doc历史与不透明Maintenance Plan；不以纯核或伪造Info替代。
func r11DocMaintenanceDisplayAppend(t *testing.T) {
	raw := make([]byte, 17*17*7)
	for y := 0; y < 17; y++ {
		for x := 0; x < 17; x++ {
			q := (y*17 + x) * 7
			raw[q] = byte((x*3 + y*5) % 17)
			raw[q+1] = 32
			raw[q+3] = 32
			raw[q+6] = 2
			if x >= 9 {
				raw[q+6] = 3
			}
		}
	}
	id := [4]byte{'L', 'd', 'r', 'o'}
	d := r11Open(t, raw, [][4]byte{{'L', 'd', 'r', 't'}}, false, id)
	if len(d.terrain.GroundIDs) != 1 || !d.terrainRuntime.surface.LogicalCold() || d.terrainRuntime.surface.Info().SlotCount != 0 || d.terrainRuntime.blight.Cost().QuadCount != 0 {
		t.Fatal("初根已经消费display/实例")
	}
	for q := uint32(0); q < 289; q++ {
		point, e := d.terrainRuntime.surface.Point(cliff.PointID(q))
		if e != nil || point.Normal != (cliff.Vec3{0, 0, 1}) {
			t.Fatal("初根不应全图求PN", q, e)
		}
	}
	for c := uint32(0); c < 256; c++ {
		cell, e := d.terrainRuntime.surface.GroundCell(cliff.CellID(c))
		if e != nil || cell.Visible || len(cell.Layers) != 0 {
			t.Fatal("未执行块提前发布ground", c, e)
		}
	}
	applyOK(t, d, "real-height", Edit{Height: []HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 1}}})
	if _, e := d.Undo(command(d, "real-history")); e != nil {
		t.Fatal(e)
	}
	if !d.State().CanRedo || d.State().CanUndo || !sameGroundIDs(d.terrain.GroundIDs, d.savedGroundIDs) || len(d.terrain.GroundIDs) != 1 || !bytes.Equal(raw, r8Points(t, d)) {
		t.Fatal("仅History dirty前驱错误")
	}
	beforeRevision := d.revision
	history, cursor := len(d.history), d.cursor
	oldSurface := d.terrainRuntime.surface
	beforeOrder := oldSurface.ScheduleInfo().Order
	m := r11Maintain(t, d)
	if m.Terrain == nil {
		t.Fatal("首M没有opaque Plan")
	}
	info := m.Terrain.Info()
	delta := m.Terrain.PaletteDelta()
	if info.EventKind != TerrainEventMaintenance || !info.AuthorChanged || info.BaseRevision != beforeRevision || info.Revision != beforeRevision+1 || m.Revision != info.Revision || info.BeforeOrder != beforeOrder || info.AfterOrder != beforeOrder+1 || info.AfterSchedule.RequiredAuthorOrder != info.AfterOrder || info.AfterSchedule.VisibleExecutedThroughOrder != info.AfterOrder || info.AfterSchedule.CoverageKey == (cliff.Key{}) {
		t.Fatal("维护扩头版本/自身覆盖错误", info)
	}
	if len(delta.Appended) != 1 || delta.Appended[0].Reason != PaletteAppendDisplay || delta.Appended[0].FullIndex != 1 || delta.Appended[0].GroundID != id || len(delta.AfterGroundIDs) != 2 || sameGroundIDs(d.terrain.GroundIDs, d.savedGroundIDs) || !d.State().Dirty || d.originalDiff != 0 || !bytes.Equal(raw, r8Points(t, d)) {
		t.Fatal("维护首append丢头dirty或夹带7B")
	}
	if len(d.history) != history || d.cursor != cursor || !d.State().CanRedo || d.State().CanUndo {
		t.Fatal("维护建空历史或截Redo")
	}
	saved, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	// 固定v11完整头49B；后接的289个7B必须逐字节等原输入。
	wantHeader := r11Hex(t, "573345210b0000004c01000000020000004c6472744c64726f01000000434c646911000000110000000000000000000000")
	body := saved.expected["war3map.w3e"]
	if len(body) != len(wantHeader)+len(raw) || !bytes.Equal(body[:len(wantHeader)], wantHeader) || !bytes.Equal(body[len(wantHeader):], raw) || saved.writes["war3map.w3e"] == nil {
		t.Fatal("维护首扩表未写完整保存头/点正文")
	}
	sp := m.Terrain.SchedulePatch()
	if sp.Next != m.Terrain.AfterSurface() || sp.Before != info.BeforeSchedule || sp.After != info.AfterSchedule || oldSurface.ScheduleInfo().Order != beforeOrder || oldSurface.RuntimeGroundCount() != 1 {
		t.Fatal("Plan非同体或写穿前驱")
	}
	if _, e := d.Redo(command(d, "redo-after-header")); e != nil || len(d.terrain.GroundIDs) != 2 || !d.State().CanUndo {
		t.Fatal("扩头后真实Redo失效或删sticky表", e)
	}
}
