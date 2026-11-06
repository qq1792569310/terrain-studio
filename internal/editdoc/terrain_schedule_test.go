package editdoc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
	"testing"
)

func TestTerrainMaintenanceIgnoresMemoryCredit(t *testing.T) {
	d := r11ScaleDocument(t, 33)
	before := d.terrainRuntime.surface
	beforeInfo := before.Info()
	d.terrainRuntime.limits.MaxTraceBytes = 1
	change := r11Maintain(t, d)
	p := change.Terrain
	if p == nil || p.AfterSurface() != d.terrainRuntime.surface || p.Info().BeforeSurfaceKey != beforeInfo.Key || p.Info().AfterOrder <= p.Info().BeforeOrder {
		t.Fatal("维护未发布同体真实终点")
	}
	if before.Info() != beforeInfo || p.AfterBlight().Info().SurfaceKey != p.AfterSurface().Info().Key || p.AfterSurface().PathingPending() {
		t.Fatal("旧信用改变前驱、荒芜绑定或留下寻路尾")
	}
	if p.AfterSurface().ScheduleInfo().ResidentCount != 64 || len(p.SchedulePatch().Rebuilt) != 64 {
		t.Fatal("低信用导致全域维护被分笔或省略")
	}
}

func TestR11TerrainScheduleColdScopeOrderAndPNStages(t *testing.T) {
	t.Run("首次Seed保完整作者正文", r11DocUnboundSeed)
	t.Run("33和65全域维护与旧根保全", r11DocScheduleScale)
	t.Run("Doc首次维护扩头保Redo", r11DocMaintenanceDisplayAppend)
	t.Run("作者后置寻路绑定与身份重封", func(t *testing.T) {
		d := r11ScaleDocument(t, 33)
		r11Maintain(t, d)
		before := d.State()
		surface := d.terrainRuntime.surface
		surfaceInfo := surface.Info()
		raw, err := d.pointKnown(2*33 + 2)
		if err != nil {
			t.Fatal(err)
		}
		after := raw
		after[0]++
		p, err := d.planTerrain(command(d, "作者身份首封"), []TerrainPointChange{{X: 2, Y: 2, Before: raw, After: after}}, true, nil, 0)
		if err != nil || p == nil || p.Info().EventKind != TerrainEventAuthor || d.State() != before {
			t.Fatal("作者候选未保未发布边界", err)
		}
		if err = d.bindTerrainPathing(p, nil, nil); err != nil {
			t.Fatal(err)
		}
		sealed := p.Info()
		if err = d.sealTerrainPlan(p); err != nil || p.Info() != sealed || d.State() != before || d.terrainRuntime.surface != surface || surface.Info() != surfaceInfo {
			t.Fatal("身份重封改变候选或安装旧根", err)
		}
		if p.SchedulePatch().Next != p.AfterSurface() || p.AfterBlight().Info().SurfaceKey != p.AfterSurface().Info().Key {
			t.Fatal("后置绑定未保持同体根")
		}
	})
	t.Run("维护前后根与寻路绑定保持身份", func(t *testing.T) {
		d := r11ScaleDocument(t, 33)
		before, beforeBlight := d.terrainRuntime.surface, d.terrainRuntime.blight
		beforeInfo, beforeBlightInfo := before.Info(), beforeBlight.Info()
		p := r11Maintain(t, d).Terrain
		if p == nil || p.Info().EventKind != TerrainEventMaintenance || p.Info().BeforeSurfaceKey != beforeInfo.Key || p.AfterSurface() != d.terrainRuntime.surface {
			t.Fatal("维护未保持真实前后根")
		}
		if before.Info() != beforeInfo || beforeBlight.Info() != beforeBlightInfo || p.AfterBlight().Info().SurfaceKey != p.AfterSurface().Info().Key || p.Info().BeforeOrder != before.ScheduleInfo().Order || p.Info().AfterOrder != d.State().TerrainOrder {
			t.Fatal("维护改写前驱或绑定到错误终点")
		}
		original := p.SchedulePatch()
		originalInfo := original.Next.Info()
		chunk := original.Next.ScheduleChunks()[0]
		// 非空绑定沿用本次实际执行键，旧根必须仍保持原身份。
		for _, keys := range []map[cliff.ChunkID]cliff.Key{nil, {chunk.ID: chunk.ExecutedWPMKey}} {
			bound := cliff.BindSchedulePathing(original, keys)
			if bound.Next == nil || bound.Surface.Next != bound.Next || bound.After != bound.Next.ScheduleInfo() || bound.After.Order != original.After.Order || bound.After.Tick != original.After.Tick || original.Next.Info() != originalInfo {
				t.Fatal("寻路绑定改变顺序、旧根或同体关系")
			}
			if bound.Next.ScheduleChunks()[0].ExecutedWPMKey != chunk.ExecutedWPMKey {
				t.Fatal("寻路绑定丢失实际执行键")
			}
		}
	})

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
	r11LayerOwnershipContract(t, d)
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

func r11DocUnboundSeed(t *testing.T) {
	raw, doodads := fixtureMembers(t, 33, 33, 3)
	terrain, _, e := parseTerrainEnvelope(raw)
	if e != nil {
		t.Fatal(e)
	}
	terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}, {'L', 'd', 'r', 'o'}, {'L', 'g', 'r', 's'}}
	d, e := newFromMembers(terrain.Build(), doodads, true, testOptions(OpenOptions{DocumentID: "R11未绑定Seed"}))
	if e != nil {
		t.Fatal(e)
	}
	// 本子例的原N有三行；只在局部提供真实完整规则，不扩大公共单材质夹具。
	d.brushRules = &BrushRules{ID: "fixture-rules", MinHeight: -128, MaxHeight: 1536, MaxSlope: 85, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}}
	x0, y0 := d.terrain.CenterX, d.terrain.CenterY
	x1, y1 := x0+float32(d.terrain.Width-1)*128, y0+float32(d.terrain.Height-1)*128
	rules := PathingRules{DocID: d.id, Revision: d.revision, ID: "fixture-pathing", Bounds: [4][2]float32{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}, Ground: []GroundPathingRule{
		{ID: [4]byte{'L', 'd', 'r', 't'}, Buildable: 1, Walkable: 1, Flyable: 1},
		{ID: [4]byte{'L', 'd', 'r', 'o'}, Buildable: 1, Walkable: 1, Flyable: 1},
		{ID: [4]byte{'L', 'g', 'r', 's'}, Buildable: 1, Walkable: 1, Flyable: 1},
	}, Placements: []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}}
	p, e := d.buildPathingState(rules)
	if e != nil {
		t.Fatal(e)
	}
	p.saved = append([]byte(nil), p.serialize()[16:]...)
	p.base, p.original = p.saved, p.saved
	d.pathing = p
	d.publishState()
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	before := d.State()
	seed, e := d.InitialScene()
	if e != nil || d.terrainRuntime != nil || len(seed.Terrain.GroundIDs) != 3 || len(seed.Placements) != 3 || len(seed.Terrain.Points) != 33*33*7 || d.State() != before {
		t.Fatal("首次seed丢完整原表、对象或改动作者", e)
	}

}

func r11ScaleDocument(t *testing.T, edge int) *Document {
	t.Helper()
	terrain, rules, path := r8Input(edge, edge, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.Custom = 1
	terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}}
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for q := 0; q < edge*edge; q++ {
		copy(terrain.Points[q*7:], []byte{0, 32, 0, 32, 0, 0, 2})
	}
	rules.Blight.Ground = []BlightGroundRule{{ID: terrain.GroundIDs[0], Present: true, Priority: 2}}
	path.Ground = []GroundPathingRule{{ID: terrain.GroundIDs[0], Buildable: 1, Walkable: 1, Flyable: 1}}
	tail, e := doo.BuildSpecial(nil)
	if e != nil {
		t.Fatal(e)
	}
	body, e := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if e != nil {
		t.Fatal(e)
	}
	d, e := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: fmt.Sprintf("R11规模%d", edge), BrushRules: rules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	w := (edge - 1) * 4
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(w, w, bytes.Repeat([]byte{0x40}, w*w))}}
	path.DocID, path.Revision = d.id, d.revision
	r2Bind(t, d, path)
	r11BindDoc(t, d, 1)
	return d
}
func r11DocScheduleScale(t *testing.T) {
	for _, tc := range []struct{ edge, count int }{{33, 64}, {65, 256}} {
		t.Run(fmt.Sprintf("%d点", tc.edge), func(t *testing.T) {
			d := r11ScaleDocument(t, tc.edge)
			cold := d.terrainRuntime.surface
			old := cold.Info()
			first := r11Maintain(t, d)
			p := first.Terrain
			if p == nil || len(p.SchedulePatch().Executions) != 0 || len(p.SchedulePatch().Rebuilt) != tc.count || p.Info().AuthorChanged || d.State().CanUndo {
				t.Fatal("冷维护改变作者或未重建完整范围")
			}
			initial := d.terrainRuntime.surface
			initialInfo := initial.Info()
			initialBP := d.terrainRuntime.blight
			for i := 0; i < 3; i++ {
				m := r11Maintain(t, d)
				q := m.Terrain
				if q == nil || q.Info().AfterOrder != uint64(i+2) || q.Info().AfterSchedule.Tick != uint32(i+2) || q.Info().Revision != 1 || len(q.SchedulePatch().Actions) != 0 {
					t.Fatal("空维护改变作者版本、顺序或重建正文", q.Info())
				}
			}
			if cold.Info() != old || initial.Info() != initialInfo || initialBP.Info().SurfaceKey != initialInfo.Key {
				t.Fatal("新M写穿旧CP/BP pin")
			}
			local := r11DocMaintainRect(t, d, [4]float32{-1, -1, 512, 512})
			if len(local.Terrain.SchedulePatch().CacheRetired) == 0 {
				t.Fatal("退出scope没有退休cache")
			}
			resume := r11Maintain(t, d).Terrain
			sp := resume.SchedulePatch()
			if len(sp.CacheCreated) == 0 || len(sp.Rebuilt) != 0 || len(sp.Surface.Touched) != 0 {
				t.Fatal("仅缓存重入未恢复缓存或重建了正文")
			}
			if initial.Info() != initialInfo || initialBP.Info().SurfaceKey != initialInfo.Key {
				t.Fatal("缓存重入改写旧根")
			}

		})
	}
}

func r11DocMaintainRect(t *testing.T, d *Document, rect [4]float32) ChangeSet {
	t.Helper()
	s := d.terrainRuntime.surface
	q := s.ScheduleInfo()
	camera := r11AllCamera(d)
	camera.Rect = rect
	in := cliff.ScheduleInput{DocID: d.id, AuthorRevision: d.revision, BeforeOrder: q.Order, AfterOrder: q.Order + 1, Tick: q.Tick, BeforeSurfaceKey: s.Info().Key, BeforeScheduleKey: q.Key, CurrentPaletteKey: s.PaletteKey(), LayoutKey: s.Layout().Info().Key, Camera: camera, Policy: cliff.SchedulePolicy{Key: cliff.Key{3}, BootstrapKey: q.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
	v, e := d.PlanMaintenance(command(d, "局部scope维护"), in)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func r11LayerOwnershipContract(t *testing.T, d *Document) {
	t.Helper()
	before := d.terrainRuntime.surface.LayerState()
	points := append([][7]byte(nil), d.terrainRuntime.author...)
	changes := make([]special.LayerChange, len(points))
	for i, b := range points {
		a := b
		a[6] = a[6]&0xf0 | ((a[6] + 1) & 15)
		points[i] = a
		changes[i] = special.LayerChange{Index: uint32(i), Before: b, After: a}
	}
	p, e := special.PreserveLayers(before, special.LayerUpdate{Changes: changes, Point: func(q uint32) ([7]byte, error) { return points[q], nil }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 32 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	a, b := before.OwnershipIdentity(), p.Next.OwnershipIdentity()
	if a[0] == b[0] || a[1] == b[1] || a[2] != b[2] || a[3] != b[3] {
		t.Fatal("层COW未保真实共享索引/私有页身份")
	}
	parts := func(s *special.LayerState, mask uint8) map[uintptr]uint64 {
		out := map[uintptr]uint64{}
		if e := s.VisitOwnedAllocations(mask, func(v special.LayerAllocation) error { out[v.Identity] = v.Bytes; return nil }); e != nil {
			t.Fatal(e)
		}
		return out
	}
	oldIndex, newIndex := parts(before, special.LayerOwnedIndex), parts(p.Next, special.LayerOwnedIndex)
	if len(oldIndex) == 0 || len(oldIndex) != len(newIndex) {
		t.Fatal("有效special索引票据缺失")
	}
	for id, n := range oldIndex {
		if newIndex[id] != n {
			t.Fatal("索引按内容键重造或复制")
		}
	}
	allOld, allNew := parts(before, 7), parts(p.Next, 7)
	var sum, union uint64
	seen := map[uintptr]bool{}
	for _, set := range []map[uintptr]uint64{allOld, allNew} {
		for id, n := range set {
			sum += n
			if !seen[id] {
				seen[id] = true
				union += n
			}
		}
	}
	if union >= sum {
		t.Fatal("真实共享索引没有进入唯一并集")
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
