package editdoc

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/water"
)

type CliffOperation uint8

const (
	CliffLowerTwo CliffOperation = iota
	CliffLowerOne
	CliffFlatten
	CliffRaiseOne
	CliffRaiseTwo
)

type CliffBrush struct {
	CliffID   [4]byte
	Operation CliffOperation
}

// 原临时stamp和所有中间写只进私有覆盖；净7B归原不擦掉已发生的dirty。
type cliffAuthor struct {
	cliffDelta                TerrainCliffPaletteDelta
	waterCreated              bool
	ensures                   []TerrainWaterEnsure
	invalidTarget             bool
	p                         pointPlan
	random                    *kkwerand.Transaction
	typ, maxLayer             int
	stamps                    map[int]byte
	primary                   []cliff.ChunkID
	primarySet, dirty, height map[cliff.ChunkID]bool
	reads, pathing            map[cliff.PointID]bool
	trace                     hash.Hash
	steps, traceBytes, draws  uint64
	err                       error
}

func (d *Document) cliffIndex(b *CliffBrush) (int, error) {
	if b == nil || b.Operation > CliffRaiseTwo {
		return 0, ErrInvalidEdit
	}
	for i, id := range d.terrain.CliffIDs {
		if id == b.CliffID {
			return i, nil
		}
	}
	return 0, fmt.Errorf("%w：悬崖ID不在原完整调色板", ErrUnsupported)
}
func (a *cliffAuthor) step(tag byte, id int) {
	if a.err != nil {
		return
	}
	a.steps++
	a.traceBytes += 13
	lim := a.p.d.terrainRuntime.limits
	if a.steps > lim.MaxWorkSteps || a.traceBytes > lim.MaxTraceBytes {
		a.err = fmt.Errorf("%w：悬崖原工作/轨迹容量不足", ErrHistoryBudget)
		return
	}
	var b [13]byte
	b[0] = tag
	binary.LittleEndian.PutUint64(b[1:], uint64(id))
	binary.LittleEndian.PutUint32(b[9:], uint32(a.steps))
	a.trace.Write(b[:])
}
func (a *cliffAuthor) valid(x, y int) bool {
	return x >= 0 && y >= 0 && x < int(a.p.d.terrain.Width) && y < int(a.p.d.terrain.Height)
}
func (a *cliffAuthor) point(x, y int) [7]byte {
	id := y*int(a.p.d.terrain.Width) + x
	a.step('r', id)
	a.reads[cliff.PointID(id)] = true
	v := a.p.point(id)
	if a.p.err != nil {
		a.err = a.p.err
	}
	return v
}
func (a *cliffAuthor) roll() byte {
	a.step('R', int(a.draws))
	if a.err != nil {
		return 0
	}
	a.draws++
	v, e := a.random.Range(0, 3)
	if e != nil {
		a.err = fmt.Errorf("%w：%w", ErrUnsupported, e)
		return 0
	}
	return byte(v)
}

// 572800的margin0探针是X外/Y内；真dirty的margin1对应±129世界单位。
func (a *cliffAuthor) chunks(x, y, margin int) []cliff.ChunkID {
	w, h := int(a.p.d.terrain.Width), int(a.p.d.terrain.Height)
	cw, ch := (w+2)/4, (h+2)/4
	px, py := float64(x*128), float64(y*128)
	if a.p.nativeBase() != nil {
		r, e := a.p.record(y*w + x)
		if e != nil {
			a.err = e
			return nil
		}
		if r.KnownMask[0]&0xffffc000 != 0xffffc000 {
			a.err = &water.NativePointUnknownError{Slot: uint32(y*w + x), Required: [7]uint32{0xffffc000}, KnownMask: r.KnownMask}
			return nil
		}
		v := r.Words[0]
		origin := a.p.d.terrainRuntime.surface.Layout().NativeOrigin()
		px = float64(math.Float32frombits(0x47800000|(v>>9&0x7fc000)) - 98304 - origin[0])
		py = float64(math.Float32frombits(0x47800000|(v&0x7fc000)) - 98304 - origin[1])
	}
	out := make([]cliff.ChunkID, 0, 4)
	seen := map[cliff.ChunkID]bool{}
	for _, dx := range []int{-margin*128 - 1, margin*128 + 1} {
		for _, dy := range []int{-margin*128 - 1, margin*128 + 1} {
			cx := int(math.Floor((px + float64(dx)) / 512))
			cy := int(math.Floor((py + float64(dy)) / 512))
			if cx < 0 || cy < 0 || cx >= cw || cy >= ch {
				continue
			}
			id := cliff.ChunkID(cy*cw + cx)
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}
func (a *cliffAuthor) primaryAt(x, y int) []cliff.ChunkID {
	v := a.chunks(x, y, 0)
	for _, id := range v {
		if !a.primarySet[id] {
			a.primarySet[id] = true
			a.primary = append(a.primary, id)
		}
	}
	return v
}
func (a *cliffAuthor) write(x, y int, v [7]byte, topology bool) {
	if a.err != nil {
		return
	}
	id := y*int(a.p.d.terrain.Width) + x
	target := id
	if a.p.nativeBase() != nil {
		r, e := a.p.record(id)
		if e != nil {
			a.err = e
			return
		}
		if r.KnownMask[1]&0x3ffff != 0x3ffff {
			a.err = &water.NativePointUnknownError{Slot: uint32(id), Required: [7]uint32{0, 0x3ffff}, KnownMask: r.KnownMask}
			return
		}
		target = int(r.Words[1] & 0x3ffff)
	}
	old := a.p.point(target)
	a.step('w', id)
	if old == v && a.p.nativeBase() == nil {
		return
	}
	nativeWrites := a.p.nativeWrites
	if e := a.p.setValue(id, v); e != nil {
		a.err = e
		return
	}
	if a.p.nativeBase() != nil && a.p.nativeWrites == nativeWrites {
		return
	}
	a.trace.Write(old[:])
	a.trace.Write(v[:])
	a.traceBytes += 14
	a.pathing[cliff.PointID(target)] = true
	for _, c := range a.chunks(x, y, 1) {
		if topology {
			a.dirty[c] = true
		} else if old[0] != v[0] || old[1] != v[1] {
			a.height[c] = true
		}
	}
}
func (a *cliffAuthor) chunkPoints(chunks []cliff.ChunkID, fn func(int, int)) {
	w, h := int(a.p.d.terrain.Width), int(a.p.d.terrain.Height)
	cw := (w + 2) / 4
	for _, id := range chunks {
		cx, cy := int(id)%cw, int(id)/cw
		for x := cx * 4; x <= min(w-1, cx*4+4); x++ {
			for y := cy * 4; y <= min(h-1, cy*4+4); y++ {
				if a.err != nil {
					return
				}
				fn(x, y)
			}
		}
	}
}

// 角色只在私有组合capture存活时有效，不改变旧核的写入和随机顺序。
func (a *cliffAuthor) compositeRole(role TerrainCompositeWriteRole) func() {
	c := a.p.d.compositeCapture
	if c == nil {
		return func() {}
	}
	old := c.role
	c.role = role
	return func() { c.role = old }
}
func sortedCliffPoints(m map[cliff.PointID]bool) []cliff.PointID {
	v := make([]cliff.PointID, 0, len(m))
	for q := range m {
		v = append(v, q)
	}
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	return v
}
func sortedCliffChunks(m map[cliff.ChunkID]bool) []cliff.ChunkID {
	v := make([]cliff.ChunkID, 0, len(m))
	for q := range m {
		v = append(v, q)
	}
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	return v
}
func (a *cliffAuthor) work() cliff.TopologyWork {
	var k cliff.Key
	copy(k[:], a.trace.Sum(nil))
	return cliff.TopologyWork{PrimaryDisplayChunks: append([]cliff.ChunkID(nil), a.primary...), DirtyRebuildChunks: sortedCliffChunks(a.dirty), HeightChunks: sortedCliffChunks(a.height), PathingPoints: sortedCliffPoints(a.pathing), QualificationPoints: sortedCliffPoints(a.reads), TraceKey: k, Water: a.waterDefinition() != nil && a.p.nativeBase() != nil}
}
func (d *Document) planCliff(s *brushSession, req BrushStamp, r *kkwerand.Transaction) ([]TerrainPointChange, float64, *cliffAuthor, error) {
	if d.terrainRuntime == nil || d.brushRules == nil || d.brushRules.Cliff == nil || d.pathing == nil {
		return nil, 0, nil, fmt.Errorf("%w：完整悬崖运行分支未绑定", ErrUnsupported)
	}
	typ, delta, e := d.cliffCandidate(s.begin.Cliff.CliffID, s.begin.CliffPrefix)
	if e != nil {
		return nil, 0, nil, e
	}
	points, anchor, a, e := d.planCliffAt(s, req, r, typ, nil, d.terrainRuntime.waterCreated)
	if a != nil {
		a.cliffDelta = delta
	}
	return points, anchor, a, e
}
func (d *Document) planCliffAt(s *brushSession, req BrushStamp, r *kkwerand.Transaction, typ int, native *water.NativePointView, created bool) ([]TerrainPointChange, float64, *cliffAuthor, error) {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	cx, ok := brushPointIndex(req.World[0], d.terrain.CenterX, w)
	cy, okY := brushPointIndex(req.World[1], d.terrain.CenterY, h)
	if !ok || !okY {
		return nil, 0, nil, ErrInvalidEdit
	}
	a := d.newCliffAuthor(r, typ, native)
	a.waterCreated = created
	a.trace.Reset()
	a.trace.Write([]byte("R10/57F870/1"))
	target := int(s.anchor)
	if !s.hasAnchor {
		target = int(a.point(cx, cy)[6]&15) + int(s.begin.Cliff.Operation) - 2
	}
	// 原first已捕获超界target，但该次不执行主核与十三尾；成功Noop仍安装首锚。
	if target < 0 || target > a.maxLayer {
		a.invalidTarget = true
		return nil, float64(target), a, a.err
	}
	size := int(s.begin.Size)
	x0, x1 := max(0, cx-size+1), min(w-1, cx+size-1)
	y0, y1 := max(0, cy-size+1), min(h-1, cy+size-1)
	hist := make([]uint32, a.maxLayer+1)
	count := uint32(0)
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			dx, dy := x-cx, y-cy
			if s.begin.Shape == BrushCircle && size > 1 && dx*dx+dy*dy > (size-1)*(size-1) {
				continue
			}
			p := a.point(x, y)
			targetAt := max(a.wetMinimum(x, y), target)
			if int(p[6]&15) == targetAt && int(p[6]>>4) == typ {
				continue
			}
			oldLayer := int(p[6] & 15)
			if oldLayer >= len(hist) {
				return nil, 0, nil, fmt.Errorf("%w：原层超出真实MaxLayer", ErrUnsupported)
			}
			hist[oldLayer]++
			count++
			p[6] = byte(typ<<4) | byte(targetAt)
			p[5] = p[5]&31 | a.roll()<<5
			a.write(x, y, p, true)
			a.stamps[y*w+x] = 1
			a.p.setStamp(y*w+x, 1)
			for nx := x - 1; nx <= x+1; nx++ {
				for ny := y - 1; ny <= y+1; ny++ {
					if !a.valid(nx, ny) || (nx == x && ny == y) {
						continue
					}
					q := a.point(nx, ny)
					q[6] = byte(typ<<4) | q[6]&15
					q[5] = q[5]&31 | a.roll()<<5
					func() { defer a.compositeRole(TerrainCompositeCliffRepair)(); a.write(nx, ny, q, true) }()
				}
			}
			a.primaryAt(x, y)
		}
	}
	if count > 0 {
		majority, best := 0, uint32(0)
		for layer, n := range hist {
			if n > best {
				majority, best = layer, n
			}
		}
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				a.majorityRepair(x, y, majority)
			}
		}
	}
	a.layerTail(a.primary, typ)
	a.clearInvalidRamps()
	a.clearSpecial()
	a.chunkPoints(a.primary, func(x, y int) { a.repairWater(x, y) })
	a.layerTail(a.primary, typ)
	k := newTerrainPathingKernel(&a.p, d.pathing)
	a.chunkPoints(a.primary, func(x, y int) {
		p := a.point(x, y)
		if p[4]&0x20 != 0 && !k.canBlight(x, y) {
			defer a.compositeRole(TerrainCompositeBlightCleanup)()
			p[4] &^= 0x20
			a.write(x, y, p, false)
		}
	})
	a.chunkPoints(a.primary, func(x, y int) { a.heightLimit(x, y) })
	for id := range a.stamps {
		a.p.setStamp(id, 0)
	}
	clear(a.stamps)
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			a.stamps[y*w+x] = 1
			a.p.setStamp(y*w+x, 1)
		}
	}
	// 原5801C0在5801FB同样从depth1开始，不能反写本轮stamp1源。
	a.chunkPoints(a.primary, func(x, y int) { a.typeDFS(x, y, 1) })
	for id := range a.stamps {
		a.p.setStamp(id, 0)
	}
	clear(a.stamps)
	// 显示、bounds、无效表和pathing尾的实际读取点由同一Work交给纯派生核。
	a.chunkPoints(a.primary, func(x, y int) { a.point(x, y); a.pathing[cliff.PointID(y*w+x)] = true })
	if a.err != nil {
		return nil, 0, nil, a.err
	}
	points := a.p.changes()
	if a.p.err != nil {
		return nil, 0, nil, a.p.err
	}
	return points, float64(target), a, nil
}
