package editdoc

import (
	"fmt"
	"math"
	"math/big"
	"sync"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 显式续帧保留原立即DFS返回点；depth的比较用int，写stamp才截byte。
func (a *cliffAuthor) layerDFS(x, y, typ, depth int) {
	defer a.compositeRole(TerrainCompositeCliffRepair)()
	type frame struct{ x, y, layer, depth, next int }
	stack := []frame{{x, y, int(a.point(x, y)[6] & 15), depth, 0}}
	w := int(a.p.d.terrain.Width)
	for len(stack) > 0 && a.err == nil {
		f := &stack[len(stack)-1]
		if f.next == 9 {
			stack = stack[:len(stack)-1]
			continue
		}
		n := f.next
		f.next++
		nx, ny := f.x+n/3-1, f.y+n%3-1
		if !a.valid(nx, ny) {
			continue
		}
		id := ny*w + nx
		q := a.point(nx, ny)
		if t := a.stamps[id]; t > 0 && int(t) <= f.depth {
			continue
		}
		old := int(q[6] & 15)
		next := max(a.wetMinimum(nx, ny), min(a.maxLayer, max(f.layer-2, min(old, f.layer+2))))
		if next == old {
			continue
		}
		q[6] = q[6]&0xf0 | byte(next)
		if typ != -1 {
			q[6] = byte(typ<<4) | byte(next)
		}
		q[5] = q[5]&31 | a.roll()<<5
		a.write(nx, ny, q, true)
		a.stamps[id] = byte(f.depth + 1)
		a.p.setStamp(id, byte(f.depth+1))
		stack = append(stack, frame{nx, ny, next, f.depth + 1, 0})
	}
}
func (a *cliffAuthor) layerTail(chunks []cliff.ChunkID, typ int) {
	// 原57FEF0在57FF2E传depth1，主核stamp1是本轮受保护源。
	a.chunkPoints(chunks, func(x, y int) { a.layerDFS(x, y, typ, 1) })
	for id := range a.stamps {
		a.p.setStamp(id, 0)
	}
	clear(a.stamps)
}
func (a *cliffAuthor) physicalCliff(x, y int) bool {
	if !a.valid(x+1, y+1) || x < 0 || y < 0 {
		return false
	}
	layer := a.point(x, y)[6] & 15
	different := false
	for _, p := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		q := a.point(x+p[0], y+p[1])
		if q[4]&0x10 != 0 {
			k := newTerrainPathingKernel(&a.p, a.p.d.pathing)
			any, _ := k.isRampTile(x, y)
			if any {
				return false
			}
		}
		different = different || q[6]&15 != layer
	}
	return different
}
func (a *cliffAuthor) ordinaryType(x, y int) int {
	for _, d := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		if t := int(a.point(x+d[0], y+d[1])[6] >> 4); t != 15 {
			return t
		}
	}
	for nx := max(0, x-2); nx <= min(int(a.p.d.terrain.Width)-1, x+2); nx++ {
		for ny := max(0, y-2); ny <= min(int(a.p.d.terrain.Height)-1, y+2); ny++ {
			if t := int(a.point(nx, ny)[6] >> 4); t != 15 {
				return t
			}
		}
	}
	return -1
}
func (a *cliffAuthor) majorityRepair(x, y, majority int) {
	defer a.compositeRole(TerrainCompositeCliffRepair)()
	found := -1
outer:
	for nx := x - 2; nx <= x+1; nx++ {
		for ny := y - 2; ny <= y+1; ny++ {
			if a.physicalCliff(nx, ny) {
				if t := a.ordinaryType(nx, ny); t != -1 && t != a.typ {
					found = t
					break outer
				}
			}
		}
	}
	if found == -1 {
		return
	}
	for nx := x - 2; nx <= x+2; nx++ {
		for ny := y - 2; ny <= y+2; ny++ {
			if !a.valid(nx, ny) || nx == x && ny == y {
				continue
			}
			q := a.point(nx, ny)
			if int(q[6]>>4) != a.typ && int(q[6]&15) != majority {
				q[6] = byte(found<<4) | byte(majority)
				a.write(nx, ny, q, true)
				a.layerTail(a.chunks(nx, ny, 0), found)
			}
		}
	}
}
func (a *cliffAuthor) typeDFS(x, y, depth int) {
	defer a.compositeRole(TerrainCompositeCliffRepair)()
	w := int(a.p.d.terrain.Width)
	if a.stamps[y*w+x] == 0 {
		return
	}
	type frame struct{ x, y, typ, depth, next int }
	stack := []frame{{x, y, int(a.point(x, y)[6] >> 4), depth, 0}}
	for len(stack) > 0 && a.err == nil {
		f := &stack[len(stack)-1]
		if f.next == 16 {
			stack = stack[:len(stack)-1]
			continue
		}
		n := f.next
		f.next++
		c := n / 4
		corner := n % 4
		cx, cy := f.x+c/2-1, f.y+c%2-1
		if !a.physicalCliff(cx, cy) {
			continue
		}
		nx, ny := cx+corner/2, cy+corner%2
		id := ny*w + nx
		if t := a.stamps[id]; t > 0 && int(t) <= f.depth {
			continue
		}
		q := a.point(nx, ny)
		if int(q[6]>>4) == f.typ {
			continue
		}
		q[6] = byte(f.typ<<4) | q[6]&15
		a.write(nx, ny, q, true)
		a.stamps[id] = byte(f.depth + 1)
		a.p.setStamp(id, byte(f.depth+1))
		stack = append(stack, frame{nx, ny, f.typ, f.depth + 1, 0})
	}
}

// 5A6320：full flags7比较、f32修复幅度、固定30度tan半径和cos下降核，写回只替换低14。
func (a *cliffAuthor) heightLimit(x, y int) {
	defer a.compositeRole(TerrainCompositeHeightLimitRepair)()
	if a.err != nil {
		return
	}
	rules := a.p.d.brushRules
	z := float64(a.ground(x, y))
	lower, upper := math.Min(float64(rules.MinHeight), -256), float64(rules.MaxHeight)
	delta := 0.0
	if z > upper {
		delta = upper - z
	} else if z < lower {
		delta = lower - z
	}
	df := float32(delta)
	if math.Abs(float64(df)) <= float64(math.Float32frombits(0x34800000)) {
		return
	}
	tangent, e := cliffTailTangent()
	if e != nil {
		a.err = e
		return
	}
	radius := ctDiv(ct32(float32(math.Abs(float64(df)))), tangent)
	radius2 := ctStore(ctMul(radius, radius))
	spanValue, _ := ctDiv(radius, ctInt(128)).Int64()
	span := int(spanValue) + 2
	if span < 0 {
		return
	}
	if uint64(2*span+1) > a.p.d.terrainRuntime.limits.MaxWorkSteps {
		a.err = ErrHistoryBudget
		return
	}
	// 原FABS后保绝对幅度，FPTAN/FDivP形成正半径；修复方向仍由原df决定。
	for dx := -span; dx <= span; dx++ {
		for dy := -span; dy <= span; dy++ {
			nx, ny := x+dx, y+dy
			if !a.valid(nx, ny) {
				continue
			}
			p := a.point(nx, ny)
			t := ctNum().Sqrt(ctDiv(ctMul(ctMul(ctInt(int64(dx*dx+dy*dy)), ctInt(128)), ctInt(128)), ct32(radius2)))
			if t.Cmp(ctInt(1)) >= 0 {
				continue
			}
			angle := ctMul(ctMul(t, ct32(math.Float32frombits(0x40490fdb))), ct32(.5))
			cos, e := cliffTailTrig(angle, true)
			if e != nil {
				a.err = e
				return
			}
			step := ctStore(ctMul(ctMul(ctAdd(cos, ctInt(1)), ct32(df)), ct32(.5)))
			full := float64(a.ground(nx, ny))
			if full >= lower+float64(step) && full <= upper+float64(step) {
				continue
			}
			next := rawHeight(p) + float64(step)
			raw := math.Trunc((next + 2048) * 4)
			if raw < 0 || raw > 16383 || math.IsNaN(raw) {
				a.err = ErrInvalidEdit
				return
			}
			p[0] = byte(uint16(raw))
			p[1] = p[1]&0xc0 | byte(uint16(raw)>>8)&63
			a.write(nx, ny, p, false)
		}
	}
}

// 新高度尾沿既有A数值合同逐指令RNE64，再保原fstp的f32点；不以宿主FMA重排。
func ctNum() *big.Float                { return new(big.Float).SetPrec(64).SetMode(big.ToNearestEven) }
func ct32(v float32) *big.Float        { return ctNum().SetFloat64(float64(v)) }
func ctInt(v int64) *big.Float         { return ctNum().SetInt64(v) }
func ctAdd(a, b *big.Float) *big.Float { return ctNum().Add(a, b) }
func ctMul(a, b *big.Float) *big.Float { return ctNum().Mul(a, b) }
func ctDiv(a, b *big.Float) *big.Float { return ctNum().Quo(a, b) }
func ctStore(v *big.Float) float32     { f, _ := v.Float32(); return f }

// 本尾角域0..pi/2；交错有理级数上下端同舍入才接受，不冒原现场FPTAN测量。
func cliffTailTrig(x *big.Float, cos bool) (*big.Float, error) {
	xr, _ := x.Rat(nil)
	xx := new(big.Rat).Mul(xr, xr)
	term := new(big.Rat).Set(xr)
	if cos {
		term.SetInt64(1)
	}
	sum := new(big.Rat)
	for k := 0; k < 256; k++ {
		sum.Add(sum, term)
		a, b := 2*k+2, 2*k+3
		if cos {
			a, b = 2*k+1, 2*k+2
		}
		next := new(big.Rat).Mul(term, xx)
		next.Quo(next, new(big.Rat).SetInt64(int64(a*b)))
		next.Neg(next)
		if k > 20 {
			lo := new(big.Rat).Set(sum)
			hi := new(big.Rat).Add(sum, next)
			if lo.Cmp(hi) > 0 {
				lo, hi = hi, lo
			}
			f, g := ctNum().SetRat(lo), ctNum().SetRat(hi)
			if f.Cmp(g) == 0 && f.Signbit() == g.Signbit() {
				return f, nil
			}
		}
		term = next
	}
	return nil, fmt.Errorf("%w：高度尾三角区间未收敛", ErrUnsupported)
}

var cliffTailTan struct {
	once  sync.Once
	value *big.Float
	err   error
}

func cliffTailTangent() (*big.Float, error) {
	cliffTailTan.once.Do(func() {
		angle := ctMul(ct32(math.Float32frombits(0x3c8efa36)), ctInt(30))
		s, e := cliffTailTrig(angle, false)
		if e != nil {
			cliffTailTan.err = e
			return
		}
		c, e := cliffTailTrig(angle, true)
		if e != nil {
			cliffTailTan.err = e
			return
		}
		cliffTailTan.value = ctDiv(s, c)
	})
	return cliffTailTan.value, cliffTailTan.err
}
