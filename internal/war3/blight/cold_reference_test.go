package blight

import (
	"math"
	"reflect"
	"sort"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 参考端先row-major枚举，再独立按x/y排序；角位按TL/TR/BR/BL读取。
func r7ReferenceRecords(snap cliff.GroundSnapshot, chunk cliff.ChunkID, extended bool) []CellRecord {
	w, h := snap.View.Width, snap.View.Height
	cw := (w + 2) / 4
	x0, y0 := (uint32(chunk)%cw)*4, (uint32(chunk)/cw)*4
	sx, sy := min(uint32(4), w-1-x0), min(uint32(4), h-1-y0)
	var records []CellRecord
	for row := y0; row < y0+sy; row++ {
		for col := x0; col < x0+sx; col++ {
			base := row*w + col
			var mask uint8
			for _, corner := range []struct {
				index uint32
				bit   uint8
			}{{base + w, 8}, {base + w + 1, 4}, {base + 1, 1}, {base, 2}} {
				if snap.View.Points[corner.index][4]&32 != 0 {
					mask |= corner.bit
				}
			}
			if mask == 0 {
				continue
			}
			v := snap.View.Points[base][5] & 31
			records = append(records, CellRecord{Cell: cliff.CellID(row*(w-1) + col), LocalTileIndex: (row-y0)*sx + col - x0, RawMask: mask, Variation: v, PackedUV: r7ReferencePacked(mask, v, extended)})
		}
	}
	sort.Slice(records, func(i, j int) bool {
		a, b := uint32(records[i].Cell), uint32(records[j].Cell)
		if a%(w-1) != b%(w-1) {
			return a%(w-1) < b%(w-1)
		}
		return a/(w-1) < b/(w-1)
	})
	return records
}
func r7XY(w uint32, origin cliff.Vec2, id cliff.PointID) cliff.Vec2 {
	x, y := uint32(id)%w, uint32(id)/w
	ix := uint32(int64(math.Trunc((float64(x)*128 + float64(origin[0]) + 32768) / 128)))
	iy := uint32(int64(math.Trunc((float64(y)*128 + float64(origin[1]) + 32768) / 128)))
	packed := (iy | ix<<9) << 14
	return cliff.Vec2{float32((packed>>23)&511)*128 - 32768, float32((packed>>14)&511)*128 - 32768}
}
func r7CheckSurfaceCopies(t testing.TB, s *State, surface *cliff.State, ids []cliff.ChunkID) {
	t.Helper()
	chunks, e := s.ExportChunks(ids)
	if e != nil {
		t.Fatal(e)
	}
	width := surface.Layout().Info().Width
	for _, g := range chunks {
		for i, r := range g.Records {
			x, y := uint32(r.Cell)%(width-1), uint32(r.Cell)/(width-1)
			base := y*width + x
			for j, q := range []uint32{base, base + 1, base + width, base + width + 1} {
				input, e := surface.Point(cliff.PointID(q))
				if e != nil {
					t.Fatal(e)
				}
				for axis := 0; axis < 3; axis++ {
					if math.Float32bits(g.Position[i*4+j][axis]) != math.Float32bits(input.Position[axis]) || math.Float32bits(g.Normal[i*4+j][axis]) != math.Float32bits(input.Normal[axis]) {
						t.Fatalf("未按R6输入位复制 cell%d corner%d axis%d", r.Cell, j, axis)
					}
				}
			}
		}
	}
}
func TestR7BlightIndependentCellPublicationReference(t *testing.T) {
	for mask := uint8(0); mask < 16; mask++ {
		for _, extended := range []bool{false, true} {
			for _, quality := range []uint8{0, 1} {
				l, snap := r7Snapshot(t, 2, 2, cliff.Vec2{})
				for i, bit := range []uint8{2, 1, 8, 4} {
					if mask&bit != 0 {
						snap.View.Points[i][4] |= 32
					}
				}
				surface := r7Surface(t, l, snap)
				s := r7Compile(t, snap, surface, extended, quality)
				chunks, e := s.ExportChunks(nil)
				if e != nil {
					t.Fatal(e)
				}
				g := chunks[0]
				if mask == 0 {
					if g.HasGeometry || g.NativeClass != 0xf0 || s.Cost().QuadCount != 0 {
						t.Fatal("原mask0被发布")
					}
					continue
				}
				if !g.HasGeometry || g.NativeClass != 0xfe || len(g.Records) != 1 || g.Records[0].RawMask != mask || g.Records[0].PackedUV != r7ReferencePacked(mask, 0, extended) || len(g.Position) != 4 || len(g.Indices) != 6 {
					t.Fatal("collector资格由packed/普通group代替", mask, g)
				}
				if !reflect.DeepEqual(g.Indices, []uint16{0, 1, 2, 2, 1, 3}) {
					t.Fatal("原六索引次序")
				}
				want := []cliff.Vec3{{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0}}
				if !reflect.DeepEqual(g.Position, want) || g.Bounds != (Bounds{Min: cliff.Vec3{0, 0, 0}, Max: cliff.Vec3{128, 128, 0}}) {
					t.Fatal("平面四角/独立bounds", g.Position, g.Bounds)
				}
				uv := r7ReferenceUV(r7ReferencePacked(mask, 0, extended), quality)
				for i := range uv {
					for a := range uv[i] {
						if math.Float32bits(g.UV[i][a]) != math.Float32bits(uv[i][a]) {
							t.Fatal("collector未消费原UV", mask)
						}
					}
				}
				r7CheckSurfaceCopies(t, s, surface, nil)
			}
		}
	}
	// 层差隐藏普通格，荒芜仍覆盖原四邻；不以普通triangle作collector门。
	l, snap := r7Snapshot(t, 5, 5, cliff.Vec2{})
	snap.View.Points[12][4] |= 32
	snap.View.Points[12][6] = 3
	surface := r7Surface(t, l, snap)
	publication, e := surface.GroundCell(5)
	if e != nil || publication.Visible {
		t.Fatal("夹具没有普通隐藏格", publication, e)
	}
	s := r7Compile(t, snap, surface, false, 0)
	if s.Cost().QuadCount != 4 {
		t.Fatal("隐藏格漏收", s.Cost())
	}
	r7CheckSurfaceCopies(t, s, surface, nil)
	if _, e = surface.SurfaceTriangle(5, 0); e == nil {
		t.Fatal("普通隐藏门负例失效")
	}
	// 手写ramp点使RHAA支路覆盖；R7不需要实例化ramp模型。
	l, ramp := r7Snapshot(t, 6, 5, cliff.Vec2{})
	r7AllBlight(&ramp)
	for x := 1; x <= 3; x++ {
		ramp.View.Points[2*6+x][4] |= 16
	}
	ramp.View.Points[2*6+3][6] = 3
	rampSurface := r7Surface(t, l, ramp)
	hiddenRamp := false
	for cell := cliff.CellID(0); cell < 20; cell++ {
		p, e := rampSurface.GroundCell(cell)
		if e != nil {
			t.Fatal(e)
		}
		hiddenRamp = hiddenRamp || p.Reason == cliff.GroundRampCovered
	}
	if !hiddenRamp {
		t.Fatal("手写ramp夹具没有隐藏格")
	}
	rampState := r7Compile(t, ramp, rampSurface, true, 0)
	if rampState.Cost().QuadCount != 20 {
		t.Fatal("ramp普通门误用于荒芜")
	}
	r7CheckSurfaceCopies(t, rampState, rampSurface, nil)
	// special真实选择态不含普通槽，仍有完整Point；不修改special/作者许可。
	l, special := r7Snapshot(t, 5, 5, cliff.Vec2{})
	r7AllBlight(&special)
	plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: l, Snapshot: special, GroundIDs: []cliff.FourCC{{'L', 'd', 'r', 't'}}, Special: []cliff.SpecialTerrain{{X: 1, Y: 1, FootprintWidth: 4, FootprintHeight: 4, FootprintSHA: [32]byte{1}}}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: r7CliffLimits()})
	if e != nil {
		t.Fatal(e)
	}
	selection, e := cliff.BeginSelection(plan, nil)
	if e != nil || selection.Selection == nil {
		t.Fatal("flat special选择需要无关模型", e)
	}
	specialSurface, e := cliff.CompileCold(cliff.ColdInput{Layout: l, Snapshot: special, Selection: selection.Selection, Limits: r7CliffLimits()})
	if e != nil {
		t.Fatal(e)
	}
	p, e := specialSurface.GroundCell(5)
	if e != nil || p.Visible || p.Reason != cliff.GroundSpecialCovered {
		t.Fatal("special夹具未覆盖", p, e)
	}
	specialState := r7Compile(t, special, specialSurface, false, 0)
	if specialState.Cost().QuadCount != 16 {
		t.Fatal("special普通门误用于荒芜")
	}
	r7CheckSurfaceCopies(t, specialState, specialSurface, nil)
}

func TestR7BlightChunkOrderAndGeometryReference(t *testing.T) {
	l, snap := r7Snapshot(t, 5, 5, cliff.Vec2{})
	for _, q := range []int{12, 13, 17, 18} {
		snap.View.Points[q][4] |= 32
	}
	surface := r7Surface(t, l, snap)
	s := r7Compile(t, snap, surface, false, 0)
	chunks, e := s.ExportChunks(nil)
	if e != nil {
		t.Fatal(e)
	}
	var cells []cliff.CellID
	var masks []uint8
	var tiles []uint32
	for _, r := range chunks[0].Records {
		cells = append(cells, r.Cell)
		masks = append(masks, r.RawMask)
		tiles = append(tiles, r.LocalTileIndex)
	}
	if !reflect.DeepEqual(cells, []cliff.CellID{5, 9, 13, 6, 10, 14, 7, 11, 15}) || !reflect.DeepEqual(masks, []uint8{4, 5, 1, 12, 15, 3, 8, 10, 2}) || !reflect.DeepEqual(tiles, []uint32{5, 9, 13, 6, 10, 14, 7, 11, 15}) {
		t.Fatal("x-major收集/row-major主图混用", cells, masks, tiles)
	}
	if chunks[0].Records[4].PackedUV != 0 || s.Cost().QuadCount != 9 {
		t.Fatal("中心p0记录被丢弃")
	}
	if !reflect.DeepEqual(chunks[0].Records, r7ReferenceRecords(snap, 0, false)) {
		t.Fatal("独立枚举参考不同")
	}
	// 末partial为1×2，而其它chunk有4×4；主图索引必须用实际spanX。
	l, partial := r7Snapshot(t, 10, 7, cliff.Vec2{})
	r7AllBlight(&partial)
	ps := r7Surface(t, l, partial)
	state := r7Compile(t, partial, ps, true, 1)
	all, e := state.ExportChunks(nil)
	if e != nil || len(all) != 6 || state.Cost().QuadCount != 54 {
		t.Fatal("partial完整数量", e, state.Cost())
	}
	for id, g := range all {
		if g.Chunk != cliff.ChunkID(id) || !reflect.DeepEqual(g.Records, r7ReferenceRecords(partial, cliff.ChunkID(id), true)) {
			t.Fatal("chunk或记录次序", id, g.Records)
		}
	}
	last := all[5]
	if len(last.Records) != 2 || last.Records[0].Cell != 44 || last.Records[1].Cell != 53 || last.Records[0].LocalTileIndex != 0 || last.Records[1].LocalTileIndex != 1 {
		t.Fatal("partial主图错stride", last.Records)
	}
	r7CheckSurfaceCopies(t, state, ps, nil)
	// 实际packed坐标在512列周期折返；不是author origin+128*actual x。
	l, alias := r7Snapshot(t, 1025, 3, cliff.Vec2{-32768, -32768})
	alias.View.Points[1025+771][4] |= 32
	as := r7Surface(t, l, alias)
	a := r7Compile(t, alias, as, false, 0)
	g, e := a.ExportChunks([]cliff.ChunkID{192})
	if e != nil || len(g[0].Records) != 4 {
		t.Fatal("实际packed别名夹具", e)
	}
	r7CheckSurfaceCopies(t, a, as, []cliff.ChunkID{192})
	for i, r := range g[0].Records {
		base := cliff.PointID((uint32(r.Cell)/1024)*1025 + uint32(r.Cell)%1024)
		want := r7XY(1025, cliff.Vec2{-32768, -32768}, base)
		got := g[0].Position[4*i]
		if got[0] != want[0] || got[1] != want[1] || got[0] == -32768+float32(uint32(base)%1025)*128 {
			t.Fatal("几何被作者坐标替代", base, got, want)
		}
	}
}
