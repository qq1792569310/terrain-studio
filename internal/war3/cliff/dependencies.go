package cliff

import "sort"

type HeightDependencies struct {
	layout      *GridLayout
	raw, normal map[PointID][]ChunkID
	reads       map[ChunkID][]PointID
	bytes       uint64
}

func appendUnique[T comparable](v []T, x T) []T {
	for _, q := range v {
		if q == x {
			return v
		}
	}
	return append(v, x)
}
func buildDependencies(s *State) *HeightDependencies {
	d := &HeightDependencies{layout: s.layout, raw: map[PointID][]ChunkID{}, normal: map[PointID][]ChunkID{}, reads: map[ChunkID][]PointID{}}
	for _, id := range s.layout.ColdChunkOrder() {
		c := pageGet(s.chunks, uint32(id))
		if c == nil {
			continue
		}
		for _, slot := range c.slots {
			for _, plans := range [][][]vertexRead{slot.cold, slot.hot} {
				for _, node := range plans {
					for _, r := range node {
						d.reads[id] = appendUnique(d.reads[id], r.origin)
						for _, p := range r.points {
							d.reads[id] = appendUnique(d.reads[id], p)
							if r.inside {
								d.raw[p] = appendUnique(d.raw[p], id)
								if r.normal {
									d.normal[p] = appendUnique(d.normal[p], id)
								}
							}
						}
					}
				}
			}
		}
	}
	for _, v := range d.raw {
		d.bytes += 48 + uint64(len(v))*4
	}
	for _, v := range d.normal {
		d.bytes += 48 + uint64(len(v))*4
	}
	for _, v := range d.reads {
		d.bytes += 48 + uint64(len(v))*4
	}
	return d
}
func PlanNativeVisits(l *GridLayout, ordered []PointID) ([]ChunkID, error) {
	if l == nil {
		return nil, fault(InvalidInput, "nativeVisit", "layout为空")
	}
	var out []ChunkID
	for _, id := range ordered {
		xy, e := l.PointXY(id)
		if e != nil {
			return nil, e
		}
		for _, c := range [4][2]int64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			var q [2]uint32
			for a := range q {
				world := store(add(n32(xy[a]), ni(c[a]*129)))
				v, e := trunc(div(sub(n32(world), n32(l.info.NativeOrigin[a])), ni(512)))
				if e != nil {
					return nil, e
				}
				q[a] = uint32(v)
			}
			if q[0] < l.info.ChunkWidth && q[1] < l.info.ChunkHeight {
				out = appendUnique(out, ChunkID(q[1]*l.info.ChunkWidth+q[0]))
			}
		}
	}
	return out, nil
}
func (l *GridLayout) incident(id PointID) []CellID {
	x, y := int(uint32(id)%l.info.Width), int(uint32(id)/l.info.Width)
	var out []CellID
	for ny := y - 1; ny <= y; ny++ {
		for nx := x - 1; nx <= x; nx++ {
			if nx >= 0 && ny >= 0 && nx < int(l.info.CellWidth) && ny < int(l.info.CellHeight) {
				out = append(out, CellID(ny*int(l.info.CellWidth)+nx))
			}
		}
	}
	return out
}
func (l *GridLayout) cellChunk(id CellID) ChunkID {
	x, y := uint32(id)%l.info.CellWidth, uint32(id)/l.info.CellWidth
	return ChunkID((y/4)*l.info.ChunkWidth + x/4)
}
func (l *GridLayout) chunkPoints(id ChunkID) []PointID {
	x, y, e := l.chunk(id)
	if e != nil {
		return nil
	}
	var out []PointID
	for nx := x * 4; nx <= min(x*4+4, l.info.Width-1); nx++ {
		for ny := y * 4; ny <= min(y*4+4, l.info.Height-1); ny++ {
			out = append(out, PointID(ny*l.info.Width+nx))
		}
	}
	return out
}
func (l *GridLayout) normalCandidates(q PointID) []PointID {
	x, y := uint32(q)%l.info.Width, uint32(q)/l.info.Width
	out := []PointID{q}
	if x > 0 {
		out = append(out, q-1)
	}
	if x+1 < l.info.Width {
		out = append(out, q+1)
	}
	if y > 0 {
		out = append(out, q-PointID(l.info.Width))
	}
	if y+1 < l.info.Height {
		out = append(out, q+PointID(l.info.Width))
	}
	return out
}
func (d *HeightDependencies) Query(ordered []PointID) (HeightClosure, error) {
	var out HeightClosure
	if d == nil || d.layout == nil {
		return out, fault(InvalidInput, "dependencies", "计划为空")
	}
	l := d.layout
	seen := map[PointID]bool{}
	for _, p := range ordered {
		if !l.validPoint(p) || seen[p] {
			return out, fault(InvalidInput, "dependencies", "点越界或重复")
		}
		seen[p] = true
	}
	visits, e := PlanNativeVisits(l, ordered)
	if e != nil {
		return out, e
	}
	out.NativeVisits = visits
	reverse := map[ChunkID]bool{}
	normals := map[PointID]bool{}
	for _, q := range ordered {
		for _, p := range l.normalCandidates(q) {
			normals[p] = true
			for _, id := range d.normal[p] {
				reverse[id] = true
			}
			for _, cell := range l.incident(p) {
				reverse[l.cellChunk(cell)] = true
			}
		}
		for _, id := range d.raw[q] {
			reverse[id] = true
		}
	}
	native := map[ChunkID]bool{}
	for _, id := range visits {
		native[id] = true
	}
	for id := range reverse {
		if !native[id] {
			out.ReverseVisits = append(out.ReverseVisits, id)
		}
	}
	sort.Slice(out.ReverseVisits, func(i, j int) bool { return out.ReverseVisits[i] < out.ReverseVisits[j] })
	out.Execution = append(append([]ChunkID(nil), visits...), out.ReverseVisits...)
	surface := map[CellID]bool{}
	qual := map[PointID]bool{}
	for _, p := range ordered {
		qual[p] = true
	}
	for _, id := range out.Execution {
		for _, p := range l.chunkPoints(id) {
			normals[p] = true
			qual[p] = true
		}
		for _, p := range d.reads[id] {
			qual[p] = true
		}
	}
	for p := range normals {
		out.PointNormalWrites = append(out.PointNormalWrites, p)
		for _, cell := range l.incident(p) {
			surface[cell] = true
		}
		for _, q := range l.normalCandidates(p) {
			qual[q] = true
		}
	}
	// 固定拓扑仍核完整H7/二级alias读资格，不能拿低14值域较小跳过未知消费者。
	base := make([]PointID, 0, len(qual))
	for p := range qual {
		base = append(base, p)
	}
	for _, p := range base {
		a := uint32(p) & 0x3ffff
		ax, ay := int(a%l.info.Width), int(a/l.info.Width)
		addRegion := func(x, y, r int) {
			for nx := x - r; nx <= x+r; nx++ {
				for ny := y - r; ny <= y+r; ny++ {
					if nx >= 0 && ny >= 0 && nx < int(l.info.Width) && ny < int(l.info.Height) {
						qual[PointID(ny*int(l.info.Width)+nx)] = true
					}
				}
			}
		}
		addRegion(ax, ay, 4)
		for nx := ax - 1; nx <= ax+1; nx++ {
			for ny := ay - 1; ny <= ay+1; ny++ {
				if nx >= 0 && ny >= 0 && nx < int(l.info.Width) && ny < int(l.info.Height) {
					b := (uint32(ny)*l.info.Width + uint32(nx)) & 0x3ffff
					addRegion(int(b%l.info.Width), int(b/l.info.Width), 2)
				}
			}
		}
	}
	qCells, qChunks := map[CellID]bool{}, map[ChunkID]bool{}
	for p := range qual {
		out.QualificationPoints = append(out.QualificationPoints, p)
		for _, c := range l.incident(p) {
			qCells[c] = true
			qChunks[l.cellChunk(c)] = true
		}
	}
	for c := range surface {
		out.SurfaceCells = append(out.SurfaceCells, c)
	}
	for c := range qCells {
		out.QualificationCells = append(out.QualificationCells, c)
	}
	for c := range qChunks {
		out.QualificationChunks = append(out.QualificationChunks, c)
	}
	sort.Slice(out.PointNormalWrites, func(i, j int) bool { return out.PointNormalWrites[i] < out.PointNormalWrites[j] })
	sort.Slice(out.SurfaceCells, func(i, j int) bool { return out.SurfaceCells[i] < out.SurfaceCells[j] })
	sort.Slice(out.QualificationPoints, func(i, j int) bool { return out.QualificationPoints[i] < out.QualificationPoints[j] })
	sort.Slice(out.QualificationCells, func(i, j int) bool { return out.QualificationCells[i] < out.QualificationCells[j] })
	sort.Slice(out.QualificationChunks, func(i, j int) bool { return out.QualificationChunks[i] < out.QualificationChunks[j] })
	return out, nil
}
