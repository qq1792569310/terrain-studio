package cliff

import (
	"cmp"
	"math"
	"slices"
	"sort"
)

type HeightDependencies struct {
	layout                *GridLayout
	raw, normal           map[PointID][]ChunkID
	reads                 map[ChunkID][]PointID
	bytes                 uint64
	paged                 bool
	rawPages, normalPages *pageNode[[]ChunkID]
	readPages             *pageNode[[]PointID]
	payloadBytes          uint64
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
	// 每轴下标只取决于该轴原坐标与角向，按（轴、坐标位、向）缓存精确换算；块按首次出现序去重，结果与逐角重算相同。
	type axisKey struct {
		axis int
		bits uint32
		dir  int64
	}
	axes := map[axisKey]uint32{}
	seen := make([]bool, uint64(l.info.ChunkWidth)*uint64(l.info.ChunkHeight))
	var out []ChunkID
	for _, id := range ordered {
		xy, e := l.PointXY(id)
		if e != nil {
			return nil, e
		}
		for _, c := range [4][2]int64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			var q [2]uint32
			for a := range q {
				k := axisKey{a, math.Float32bits(xy[a]), c[a]}
				v, ok := axes[k]
				if !ok {
					world := store(add(n32(xy[a]), ni(c[a]*129)))
					t, e := trunc(div(sub(n32(world), n32(l.info.NativeOrigin[a])), ni(512)))
					if e != nil {
						return nil, e
					}
					v = uint32(t)
					axes[k] = v
				}
				q[a] = v
			}
			if q[0] < l.info.ChunkWidth && q[1] < l.info.ChunkHeight {
				if chunk := q[1]*l.info.ChunkWidth + q[0]; !seen[chunk] {
					seen[chunk] = true
					out = append(out, ChunkID(chunk))
				}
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
			for _, id := range d.normalAt(p) {
				reverse[id] = true
			}
			for _, cell := range l.incident(p) {
				reverse[l.cellChunk(cell)] = true
			}
		}
		for _, id := range d.rawAt(q) {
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
		for _, p := range d.readAt(id) {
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
	expandHeightQualificationRegions(l, qual)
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

func expandHeightQualificationRegions(l *GridLayout, qual map[PointID]bool) {
	type interval struct {
		first, last PointID
	}
	const aliasMask = 0x3ffff
	width := l.info.Width
	maxX, maxY := int(width)-1, int(l.info.Height)-1
	intervals := make([]interval, 0, len(qual)*min(9, int(l.info.Height)))
	addRegion := func(x, y, radius int) {
		left, right := max(0, x-radius), min(maxX, x+radius)
		top, bottom := max(0, y-radius), min(maxY, y+radius)
		for row := top; row <= bottom; row++ {
			start := PointID(uint32(row) * width)
			intervals = append(intervals, interval{start + PointID(left), start + PointID(right)})
		}
	}
	// 先收集初始资格点的区域，新增点不再参与展开。
	for p := range qual {
		a := uint32(p) & aliasMask
		ax, ay := int(a%width), int(a/width)
		addRegion(ax, ay, 4)
		for ny := max(0, ay-1); ny <= min(maxY, ay+1); ny++ {
			for nx := max(0, ax-1); nx <= min(maxX, ax+1); nx++ {
				raw := uint32(ny)*width + uint32(nx)
				b := raw & aliasMask
				// 未发生第二次别名变化时，半径2区域已包含在首层半径4区域内。
				if b != raw {
					addRegion(int(b%width), int(b/width), 2)
				}
			}
		}
	}
	slices.SortFunc(intervals, func(a, b interval) int { return cmp.Compare(a.first, b.first) })
	// 布局点数至多为MaxUint32，合法闭区间的末端加一仍可表示。
	for i := 0; i < len(intervals); {
		merged := intervals[i]
		i++
		for i < len(intervals) && intervals[i].first <= merged.last+1 {
			merged.last = max(merged.last, intervals[i].last)
			i++
		}
		for p := merged.first; p <= merged.last; p++ {
			qual[p] = true
		}
	}
}

// deferredHeightTargets只在真实维护读取当前Built依赖，不执行PN或变形。
func (d *HeightDependencies) deferredHeightTargets(points []PointID) ([]ChunkID, error) {
	if d == nil || d.layout == nil {
		return nil, fault(IdentityMismatch, "deferred-height", "缺维护依赖目录")
	}
	seen := map[ChunkID]bool{}
	for _, q := range points {
		if !d.layout.validPoint(q) {
			return nil, fault(IdentityMismatch, "deferred-height", "封定来源点越界")
		}
		for _, p := range d.layout.normalCandidates(q) {
			for _, id := range d.normalAt(p) {
				seen[id] = true
			}
			for _, cell := range d.layout.incident(p) {
				seen[d.layout.cellChunk(cell)] = true
			}
		}
		for _, id := range d.rawAt(q) {
			seen[id] = true
		}
	}
	out := make([]ChunkID, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

func chunkIDsBytes(v []ChunkID) []byte {
	b := appendU32(nil, uint32(len(v)))
	for _, x := range v {
		b = appendU32(b, uint32(x))
	}
	return b
}
func pointIDsBytes(v []PointID) []byte {
	b := appendU32(nil, uint32(len(v)))
	for _, x := range v {
		b = appendU32(b, uint32(x))
	}
	return b
}
func (d *HeightDependencies) rawAt(p PointID) []ChunkID {
	if d.paged {
		return pageGet(d.rawPages, uint32(p))
	}
	return d.raw[p]
}
func (d *HeightDependencies) normalAt(p PointID) []ChunkID {
	if d.paged {
		return pageGet(d.normalPages, uint32(p))
	}
	return d.normal[p]
}
func (d *HeightDependencies) readAt(p ChunkID) []PointID {
	if d.paged {
		return pageGet(d.readPages, uint32(p))
	}
	return d.reads[p]
}
func (d *HeightDependencies) refreshBytes() {
	d.bytes = d.payloadBytes + pageOwned(d.rawPages) + pageOwned(d.normalPages) + pageOwned(d.readPages) + 128
}
func (d *HeightDependencies) pagedCopy() *HeightDependencies {
	if d.paged {
		return d
	}
	n := &HeightDependencies{layout: d.layout, paged: true}
	for p, v := range d.raw {
		n.rawPages = pageSet(n.rawPages, uint32(p), v, chunkIDsBytes)
		n.payloadBytes += uint64(len(v)) * 4
	}
	for p, v := range d.normal {
		n.normalPages = pageSet(n.normalPages, uint32(p), v, chunkIDsBytes)
		n.payloadBytes += uint64(len(v)) * 4
	}
	for p, v := range d.reads {
		n.readPages = pageSet(n.readPages, uint32(p), v, pointIDsBytes)
		n.payloadBytes += uint64(len(v)) * 4
	}
	n.refreshBytes()
	return n
}
func chunkDependencyLists(c *chunkState) (raw, normal, reads []PointID) {
	if c == nil {
		return
	}
	for _, slot := range c.slots {
		for _, plans := range [][][]vertexRead{slot.cold, slot.hot} {
			for _, node := range plans {
				for _, r := range node {
					reads = appendUnique(reads, r.origin)
					for _, p := range r.points {
						reads = appendUnique(reads, p)
						if r.inside {
							raw = appendUnique(raw, p)
							if r.normal {
								normal = appendUnique(normal, p)
							}
						}
					}
				}
			}
		}
	}
	return
}
func (d *HeightDependencies) updateChunks(chunks *pageNode[*chunkState], ids []ChunkID) *HeightDependencies {
	n := *d.pagedCopy()
	// 先在本次批内累积改动值，最后每棵页树一次写回；读取先看批内值，与逐个pageSet结果相同。
	rawChanges, normalChanges := map[uint32][]ChunkID{}, map[uint32][]ChunkID{}
	readChanges := map[uint32][]PointID{}
	change := func(root **pageNode[[]ChunkID], q PointID, id ChunkID, add bool) {
		pending := rawChanges
		if root == &n.normalPages {
			pending = normalChanges
		}
		old, ok := pending[uint32(q)]
		if !ok {
			old = pageGet(*root, uint32(q))
		}
		v := make([]ChunkID, 0, len(old)+1)
		for _, x := range old {
			if x != id {
				v = append(v, x)
			}
		}
		if add {
			v = append(v, id)
		}
		sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
		n.payloadBytes -= uint64(len(old)) * 4
		n.payloadBytes += uint64(len(v)) * 4
		pending[uint32(q)] = v
	}
	for _, id := range ids {
		previous, ok := readChanges[uint32(id)]
		if !ok {
			previous = n.readAt(id)
		}
		raw, normal, reads := chunkDependencyLists(pageGet(chunks, uint32(id)))
		rawSet, normalSet := map[PointID]bool{}, map[PointID]bool{}
		for _, p := range raw {
			rawSet[p] = true
		}
		for _, p := range normal {
			normalSet[p] = true
		}
		all := append([]PointID(nil), previous...)
		for _, p := range reads {
			all = appendUnique(all, p)
		}
		for _, p := range all {
			change(&n.rawPages, p, id, rawSet[p])
			change(&n.normalPages, p, id, normalSet[p])
		}
		n.payloadBytes -= uint64(len(previous)) * 4
		n.payloadBytes += uint64(len(reads)) * 4
		readChanges[uint32(id)] = reads
	}
	if len(rawChanges) != 0 {
		n.rawPages = pageSetMany(n.rawPages, rawChanges, 24, chunkIDsBytes)
	}
	if len(normalChanges) != 0 {
		n.normalPages = pageSetMany(n.normalPages, normalChanges, 24, chunkIDsBytes)
	}
	if len(readChanges) != 0 {
		n.readPages = pageSetMany(n.readPages, readChanges, 24, pointIDsBytes)
	}
	n.refreshBytes()
	return &n
}
