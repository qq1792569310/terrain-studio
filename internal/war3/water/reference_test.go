package water

import (
	"encoding/binary"
	"math"
	"math/big"
)

// 独立参考只读公开源字段，用有理数和整数余数实现另一套二进制舍入器。
// 来源：同SHA78b857…的5EFC90(190971d8…)、572BC0实际体(370b1d75…)、
// 5EEFE0(8e91255b…)及5EFC00(fb334a2b…)；不调用生产native_float/Compile/Advance。
type refNumber struct {
	value        *big.Rat
	negativeZero bool
}

func refInteger(v int64) refNumber { return refNumber{value: new(big.Rat).SetInt64(v)} }
func refFloat(v float32) refNumber {
	return refNumber{new(big.Rat).SetFloat64(float64(v)), v == 0 && math.Signbit(float64(v))}
}
func refSign(v refNumber) bool { return v.value.Sign() < 0 || v.value.Sign() == 0 && v.negativeZero }
func refNeg(v refNumber) refNumber {
	return refNumber{new(big.Rat).Neg(v.value), v.value.Sign() == 0 && !v.negativeZero}
}

func refExponent(n, d *big.Int) int {
	e := n.BitLen() - d.BitLen()
	if e >= 0 {
		if n.Cmp(new(big.Int).Lsh(new(big.Int).Set(d), uint(e))) < 0 {
			e--
		}
	} else if new(big.Int).Lsh(new(big.Int).Set(n), uint(-e)).Cmp(d) < 0 {
		e--
	}
	return e
}
func refMantissa(q *big.Rat, precision int, minExponent int) (*big.Int, int) {
	n := new(big.Int).Abs(q.Num())
	d := new(big.Int).Set(q.Denom())
	e := refExponent(n, d)
	scale := precision - 1 - max(e, minExponent)
	if scale >= 0 {
		n.Lsh(n, uint(scale))
	} else {
		d.Lsh(d, uint(-scale))
	}
	m, r := new(big.Int), new(big.Int)
	m.QuoRem(n, d, r)
	comparison := new(big.Int).Lsh(r, 1).Cmp(d)
	if comparison > 0 || comparison == 0 && m.Bit(0) != 0 {
		m.Add(m, big.NewInt(1))
	}
	return m, scale
}
func refRound(v refNumber) refNumber {
	if v.value.Sign() == 0 {
		return v
	}
	m, scale := refMantissa(v.value, 64, -16382)
	if v.value.Sign() < 0 {
		m.Neg(m)
	}
	q := new(big.Rat).SetInt(m)
	if scale >= 0 {
		q.Quo(q, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(scale))))
	} else {
		q.Mul(q, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(-scale))))
	}
	return refNumber{value: q}
}
func refAdd(a, b refNumber) refNumber {
	return refRound(refNumber{new(big.Rat).Add(a.value, b.value), a.value.Sign() == 0 && b.value.Sign() == 0 && refSign(a) && refSign(b)})
}
func refSub(a, b refNumber) refNumber { return refAdd(a, refNeg(b)) }
func refMul(a, b refNumber) refNumber {
	return refRound(refNumber{new(big.Rat).Mul(a.value, b.value), refSign(a) != refSign(b)})
}
func refDiv(a, b refNumber) refNumber {
	return refRound(refNumber{new(big.Rat).Quo(a.value, b.value), refSign(a) != refSign(b)})
}

func refStore(v refNumber) float32 {
	sign := uint32(0)
	if refSign(v) {
		sign = 1 << 31
	}
	if v.value.Sign() == 0 {
		return math.Float32frombits(sign)
	}
	m, scale := refMantissa(v.value, 24, -126)
	if m.Sign() == 0 {
		return math.Float32frombits(sign)
	}
	if scale == 149 && m.BitLen() <= 23 {
		return math.Float32frombits(sign | uint32(m.Uint64()))
	}
	e := 23 - scale
	if m.BitLen() > 24 {
		m.Rsh(m, 1)
		e++
	}
	if e > 127 {
		return math.Float32frombits(sign | 0x7f800000)
	}
	return math.Float32frombits(sign | uint32(e+127)<<23 | uint32(m.Uint64())&0x7fffff)
}
func refTruncate(v refNumber) (int32, bool) {
	i := new(big.Int).Quo(v.value.Num(), v.value.Denom())
	if !i.IsInt64() || i.Int64() < math.MinInt32 || i.Int64() > math.MaxInt32 {
		return 0, false
	}
	return int32(i.Int64()), true
}

func refPhase(r PhaseRules, p PhaseState, delta float32) (PhaseState, bool) {
	lo, hi, rate := r.Min, r.Max, r.Rate
	divisor := refMul(refInteger(int64(r.Cells)), refInteger(128))
	for axis := 0; axis < 2; axis++ {
		factor := refDiv(refInteger(1), divisor)
		lo[axis] = refStore(refMul(refFloat(lo[axis]), factor))
		hi[axis] = refStore(refMul(refFloat(hi[axis]), factor))
		rate[axis] = refStore(refMul(refFloat(rate[axis]), factor))
	}
	out := p
	for _, axis := range []int{2, 0, 1} {
		step := refMul(refFloat(delta), refFloat(rate[axis]))
		candidate := refAdd(refFloat(p.Offset[axis]), refMul(step, refInteger(int64(p.Direction[axis]))))
		if axis == 0 {
			candidate = refFloat(refStore(candidate))
		}
		if axis == 2 || r.Reverse[axis] {
			if candidate.value.Cmp(refFloat(hi[axis]).value) > 0 {
				out.Offset[axis] = hi[axis]
				out.Direction[axis] = -1
			} else if candidate.value.Cmp(refFloat(lo[axis]).value) < 0 {
				out.Offset[axis] = lo[axis]
				out.Direction[axis] = 1
			} else {
				out.Offset[axis] = refStore(candidate)
			}
		} else {
			if candidate.value.Cmp(refFloat(hi[axis]).value) > 0 {
				candidate = refSub(candidate, refInteger(1))
			} else if candidate.value.Cmp(refFloat(lo[axis]).value) < 0 {
				candidate = refAdd(candidate, refInteger(1))
			}
			out.Offset[axis] = refStore(candidate)
		}
	}
	time := refAdd(refFloat(p.TextureTime), refFloat(delta))
	out.TextureTime = refStore(time)
	period := refDiv(refInteger(int64(r.TextureCount)), refFloat(r.TextureRate))
	frequency := refDiv(refInteger(1), period)
	cycle, ok := refTruncate(refMul(frequency, time))
	if !ok {
		return PhaseState{}, false
	}
	fraction := refSub(time, refMul(refInteger(int64(cycle)), period))
	frame, ok := refTruncate(refMul(refMul(fraction, frequency), refInteger(int64(r.TextureCount))))
	if !ok {
		return PhaseState{}, false
	}
	sum := int64(frame) + int64(r.TextureOffset)
	if sum < math.MinInt32 || sum > math.MaxInt32 || int32(sum)%r.TextureCount < 0 {
		return PhaseState{}, false
	}
	out.TextureIndex = int32(sum) % r.TextureCount
	return out, true
}

func refDepth(r DepthRules) ([256][4]uint8, int) {
	var result [256][4]uint8
	split, _ := refTruncate(refMul(refDiv(refSub(refFloat(r.DeepLevel), refFloat(r.MinDepth)), refSub(refFloat(r.MaxDepth), refFloat(r.MinDepth))), refInteger(255)))
	ranges := [][2]int{{0, int(split)}, {int(split), 255}}
	colors := [][2][4]uint8{{r.SMin, r.SMax}, {r.DMin, r.DMax}}
	for segment, bounds := range ranges {
		inverse := refDiv(refInteger(1), refInteger(int64(bounds[1]-bounds[0])))
		for row := bounds[0]; row <= bounds[1]; row++ {
			weight := refMul(refInteger(int64(row-bounds[0])), inverse)
			for _, channel := range []int{3, 0, 1, 2} {
				first, last := int64(colors[segment][0][channel]), int64(colors[segment][1][channel])
				value, _ := refTruncate(refAdd(refMul(refInteger(last-first), weight), refInteger(first)))
				result[row][channel] = uint8(value)
			}
		}
	}
	return result, int(split)
}
func refDepthIndex(r DepthRules, depth float32) int {
	if depth <= r.MinDepth {
		return 0
	}
	if depth >= r.MaxDepth {
		return 255
	}
	i, _ := refTruncate(refMul(refDiv(refSub(refFloat(depth), refFloat(r.MinDepth)), refSub(refFloat(r.MaxDepth), refFloat(r.MinDepth))), refInteger(255)))
	return int(i)
}

// ground参考按原608800列主序临时记录展开，无生产memo、分类或作者包调用。
type refTerrain struct {
	view    GroundView
	initial int
}

func (r refTerrain) get(x, y int) ([7]byte, bool) {
	if x < 0 || y < 0 || x >= int(r.view.Width) || y >= int(r.view.Height) {
		return [7]byte{}, false
	}
	i := uint32(y)*r.view.Width + uint32(x)
	if p, ok := r.view.Patch[i]; ok {
		return p, true
	}
	return r.view.Points[i], true
}
func (r refTerrain) upper(x, y int) bool {
	minimum, maximum := r.initial, 0
	for dx := 0; dx < 2; dx++ {
		for dy := 0; dy < 2; dy++ {
			if x-dx < 0 || y-dy < 0 || x-dx >= int(r.view.Width)-1 || y-dy >= int(r.view.Height)-1 {
				continue
			}
			for _, corner := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				p, _ := r.get(x-dx+corner[0], y-dy+corner[1])
				if p[4]&0x10 == 0 {
					continue
				}
				if n := int(p[6] & 15); n < minimum {
					minimum = n
				}
				if n := int(p[6] & 15); n > maximum {
					maximum = n
				}
			}
		}
	}
	p, _ := r.get(x, y)
	return minimum != maximum && maximum == int(p[6]&15)
}
func (r refTerrain) neighbors(x, y int) ([9][7]byte, [9]bool) {
	var points [9][7]byte
	var present [9]bool
	for i := 0; i < 9; i++ {
		points[i], present[i] = r.get(x+i/3-1, y+i%3-1)
	}
	return points, present
}
func (r refTerrain) rank(x, y int) int {
	p, _ := r.get(x, y)
	if p[4]&0x10 == 0 {
		return -1
	}
	if r.upper(x, y) {
		return 0
	}
	points, present := r.neighbors(x, y)
	a, b, c, d := int(p[6]&15), int(p[6]&15), int(p[6]&15), int(p[6]&15)
	all := true
	for i, q := range points {
		if !present[i] {
			all = false
			continue
		}
		n := int(q[6] & 15)
		a = min(a, n)
		b = max(b, n)
		if q[4]&0x10 == 0 {
			all = false
		} else {
			c = min(c, n)
			d = max(d, n)
		}
	}
	if all && a == b || d-c > 1 {
		return -1
	}
	crossA := present[1] && present[7] && points[1][4]&0x10 != 0 && points[7][4]&0x10 != 0 && (points[1][6]^points[7][6])&15 != 0
	crossB := present[3] && present[5] && points[3][4]&0x10 != 0 && points[5][4]&0x10 != 0 && (points[3][6]^points[5][6])&15 != 0
	if all && !crossA && !crossB {
		return 2
	}
	if crossA && crossB {
		if b-a <= 1 {
			return 2
		}
		return -1
	}
	if crossA || crossB {
		if b-a <= 1 {
			return 1
		}
		return -1
	}
	return 0
}
func (r refTerrain) kind(x, y int) byte {
	p, _ := r.get(x, y)
	if p[4]&0x10 == 0 {
		if r.upper(x, y) {
			return 'B'
		}
		return 'A'
	}
	if r.upper(x, y) {
		return 'H'
	}
	switch r.rank(x, y) {
	case 0:
		return 'L'
	case 1:
		return 'R'
	case 2:
		return 'S'
	}
	return '!'
}
func (r refTerrain) quarter(x, y int) int {
	switch r.kind(x, y) {
	case 'R':
		return 2
	case 'S':
	default:
		return 0
	}
	var kinds [9]byte
	for i := range kinds {
		nx, ny := x+i/3-1, y+i%3-1
		if _, ok := r.get(nx, ny); !ok {
			return 0
		}
		alias := (uint32(ny)*r.view.Width + uint32(nx)) & 0x3ffff
		kinds[i] = r.kind(int(alias%r.view.Width), int(alias/r.view.Width))
	}
	cornerIndices := [4]int{0, 2, 6, 8}
	low, high, li, hi := 0, 0, 0, 0
	for _, i := range cornerIndices {
		if kinds[i] == 'L' {
			low++
			li = i
		}
		if kinds[i] == 'H' {
			high++
			hi = i
		}
	}
	if low == 1 && high == 3 {
		x, y := li/3, li%3
		if kinds[x*3+1] == 'R' && kinds[3+y] == 'R' && kinds[7-x*3] == 'H' && kinds[5-y] == 'H' {
			return 3
		}
	}
	if low == 2 && high == 2 && kinds[8-li] == 'L' && kinds[1] == 'R' && kinds[7] == 'R' && kinds[3] == 'R' && kinds[5] == 'R' {
		return 2
	}
	if low == 3 && high == 1 {
		x, y := hi/3, hi%3
		if kinds[x*3+1] == 'R' && kinds[3+y] == 'R' && kinds[7-x*3] == 'L' && kinds[5-y] == 'L' {
			return 1
		}
	}
	return 0
}
func (r refTerrain) height(record [7]byte, x, y int) refNumber {
	base := refSub(refDiv(refInteger(int64(binary.LittleEndian.Uint16(record[:2])&0x3fff)), refInteger(4)), refInteger(2048))
	base = refAdd(base, refAdd(refMul(refInteger(int64(record[6]&15)), refInteger(128)), refInteger(-256)))
	if record[4]&0x10 != 0 {
		base = refAdd(refFloat(refStore(base)), refInteger(int64(r.quarter(x, y))*32))
	}
	return base
}
func refGround(view GroundView, maxHeight float32, index uint32, typeHeight float32) CornerSample {
	minimum, _ := refTruncate(refDiv(refSub(refFloat(maxHeight), refInteger(-256)), refInteger(128)))
	r := refTerrain{view, int(minimum)}
	p, _ := r.get(int(index%view.Width), int(index/view.Width))
	alias := index & 0x3ffff
	ground := r.height(p, int(alias%view.Width), int(alias/view.Width))
	direct := r.height(p, int(index%view.Width), int(index/view.Width))
	water := refAdd(refSub(refDiv(refInteger(int64(binary.LittleEndian.Uint16(p[2:4])&0x3fff)), refInteger(4)), refInteger(2048)), refFloat(typeHeight))
	static := refStore(water)
	return CornerSample{GroundZ: refStore(ground), StaticZ: static, Depth: refStore(refSub(refFloat(static), direct)), Wet: p[4]&0x40 != 0 && refSub(water, ground).value.Sign() > 0}
}
