package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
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
	return a.p.point(id)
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
	out := make([]cliff.ChunkID, 0, 4)
	seen := map[cliff.ChunkID]bool{}
	for _, dx := range []int{-margin*128 - 1, margin*128 + 1} {
		for _, dy := range []int{-margin*128 - 1, margin*128 + 1} {
			cx := int(math.Floor(float64(x*128+dx) / 512))
			cy := int(math.Floor(float64(y*128+dy) / 512))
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
	old := a.point(x, y)
	a.step('w', id)
	if old == v {
		return
	}
	if e := a.p.setValue(id, v); e != nil {
		a.err = e
		return
	}
	a.trace.Write(old[:])
	a.trace.Write(v[:])
	a.traceBytes += 14
	a.pathing[cliff.PointID(id)] = true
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
	return cliff.TopologyWork{PrimaryDisplayChunks: append([]cliff.ChunkID(nil), a.primary...), DirtyRebuildChunks: sortedCliffChunks(a.dirty), HeightChunks: sortedCliffChunks(a.height), PathingPoints: sortedCliffPoints(a.pathing), QualificationPoints: sortedCliffPoints(a.reads), TraceKey: k}
}
func (d *Document) planCliff(s *brushSession, req BrushStamp, r *kkwerand.Transaction) ([]TerrainPointChange, float64, *cliffAuthor, error) {
	if d.terrainRuntime == nil || d.brushRules == nil || d.brushRules.Cliff == nil || d.pathing == nil {
		return nil, 0, nil, fmt.Errorf("%w：完整悬崖运行分支未绑定", ErrUnsupported)
	}
	typ, e := d.cliffIndex(s.begin.Cliff)
	if e != nil {
		return nil, 0, nil, e
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	cx, ok := brushPointIndex(req.World[0], d.terrain.CenterX, w)
	cy, okY := brushPointIndex(req.World[1], d.terrain.CenterY, h)
	if !ok || !okY {
		return nil, 0, nil, ErrInvalidEdit
	}
	a := &cliffAuthor{p: pointPlan{d: d, values: map[int][7]byte{}}, random: r, typ: typ, maxLayer: int(d.brushRules.Cliff.Height.Info().MaxLayer), stamps: map[int]byte{}, primarySet: map[cliff.ChunkID]bool{}, dirty: map[cliff.ChunkID]bool{}, height: map[cliff.ChunkID]bool{}, reads: map[cliff.PointID]bool{}, pathing: map[cliff.PointID]bool{}, trace: sha256.New()}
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
			if int(p[6]&15) == target && int(p[6]>>4) == typ {
				continue
			}
			oldLayer := int(p[6] & 15)
			if oldLayer >= len(hist) {
				return nil, 0, nil, fmt.Errorf("%w：原层超出真实MaxLayer", ErrUnsupported)
			}
			hist[oldLayer]++
			count++
			p[6] = byte(typ<<4) | byte(target)
			p[5] = p[5]&31 | a.roll()<<5
			a.write(x, y, p, true)
			a.stamps[y*w+x] = 1
			for nx := x - 1; nx <= x+1; nx++ {
				for ny := y - 1; ny <= y+1; ny++ {
					if !a.valid(nx, ny) || (nx == x && ny == y) {
						continue
					}
					q := a.point(nx, ny)
					q[6] = byte(typ<<4) | q[6]&15
					q[5] = q[5]&31 | a.roll()<<5
					a.write(nx, ny, q, true)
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
	// 干陆准入核对的是原尾真实读取域；不把水/坡悄悄当无事。
	a.chunkPoints(a.primary, func(x, y int) {
		p := a.point(x, y)
		if p[4]&0x10 != 0 {
			a.err = fmt.Errorf("%w：原坡道修复尾尚未开放", ErrUnsupported)
		}
		for nx := max(0, x-1); nx <= min(w-1, x+1); nx++ {
			for ny := max(0, y-1); ny <= min(h-1, y+1); ny++ {
				q := a.point(nx, ny)
				if q[4]&0x40 != 0 {
					a.err = fmt.Errorf("%w：原水修复尾尚未开放", ErrUnsupported)
				}
			}
		}
	})
	a.layerTail(a.primary, typ)
	k := newTerrainPathingKernel(&a.p, d.pathing)
	a.chunkPoints(a.primary, func(x, y int) {
		p := a.point(x, y)
		if p[4]&0x20 != 0 && !k.canBlight(x, y) {
			p[4] &^= 0x20
			a.write(x, y, p, false)
		}
	})
	a.chunkPoints(a.primary, func(x, y int) { a.heightLimit(x, y) })
	clear(a.stamps)
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			a.stamps[y*w+x] = 1
		}
	}
	// 原5801C0在5801FB同样从depth1开始，不能反写本轮stamp1源。
	a.chunkPoints(a.primary, func(x, y int) { a.typeDFS(x, y, 1) })
	clear(a.stamps)
	// 显示、bounds、无效表和pathing尾的实际读取点由同一Work交给纯派生核。
	a.chunkPoints(a.primary, func(x, y int) { a.point(x, y); a.pathing[cliff.PointID(y*w+x)] = true })
	if a.err != nil {
		return nil, 0, nil, a.err
	}
	return a.p.changes(), float64(target), a, nil
}
