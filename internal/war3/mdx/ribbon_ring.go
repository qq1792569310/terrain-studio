package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"unsafe"
)

type ribbonRing struct {
	trackCache                                           [6]int
	capacity, head, tail, lastTick, slot, flags, argb    uint32
	ready                                                bool
	nodeDomain                                           ClassicNodeDomain
	carry, rate, life, above, below, gravity             float32
	rows, columns                                        uint32
	oldPos, newPos, oldUp, newUp, oldTangent, newTangent [3]float32
	pivotWorld                                           [3]float32
	serial                                               uint64
	ages                                                 []float32
	vertices                                             []RibbonVertex
	words                                                []uint16
}

func newRibbonRing(e RibbonEmitterDefinition) *ribbonRing {
	r := &ribbonRing{capacity: e.Capacity, rate: e.EmissionRate, life: e.LifeSpan, above: e.HeightAbove, below: e.HeightBelow, gravity: e.Gravity, rows: e.Rows, columns: e.Columns, slot: e.TextureSlot, flags: 3, argb: ribbonByte(e.Alpha)<<24 | ribbonByte(e.Color[0])<<16 | ribbonByte(e.Color[1])<<8 | ribbonByte(e.Color[2]), ages: make([]float32, int(e.Capacity)), vertices: make([]RibbonVertex, int(e.Capacity)*2), words: make([]uint16, int(e.Capacity)*4)}
	// 对应7084D0→413730，原全部XYZUV槽确实逐字段初始化为+0。
	for i := range r.words {
		r.words[i] = uint16(uint64(i) % uint64(e.Capacity*2))
	}
	r.pivotWorld = e.SourcePivot
	return r
}
func (r *ribbonRing) clone() *ribbonRing {
	v := *r
	v.ages = ribbonCopy(r.ages)
	v.vertices = ribbonCopy(r.vertices)
	v.words = ribbonCopy(r.words)
	return &v
}
func (r *ribbonRing) distance() uint32 {
	if r.head >= r.tail {
		return r.head - r.tail
	}
	return r.capacity - r.tail + r.head
}
func (r *ribbonRing) next(v uint32) uint32 {
	v++
	if v == r.capacity {
		return 0
	}
	return v
}
func (r *ribbonRing) bytes() uint64 {
	return uint64(unsafe.Sizeof(*r)) + uint64(cap(r.ages))*4 + uint64(cap(r.vertices))*uint64(unsafe.Sizeof(RibbonVertex{})) + uint64(cap(r.words))*2
}
func (r *ribbonRing) world(m ClassicMatrix48) {
	if r.flags&3 != 3 {
		return
	}
	p := [3]float32{m[9], m[10], m[11]}
	up := [3]float32{m[3], m[4], m[5]}
	tangent := [3]float32{m[6], m[7], m[8]}
	if r.ready {
		r.oldPos, r.oldUp, r.oldTangent = r.newPos, r.newUp, r.newTangent
	} else {
		r.oldPos, r.oldUp, r.oldTangent = p, up, tangent
		r.carry = 0
		r.ready = true
	}
	r.newPos, r.newUp, r.newTangent = p, up, tangent
}

// 707E10保原逐向量落f32的嵌套混合；控制向量由707BE0的位移长度生成。
func ribCurve(a, b, ta, tb [3]float32, t float32) (out [3]float32) {
	return ribCurveAt(a, b, ta, tb, t, false)
}

func ribCurveAt(a, b, ta, tb [3]float32, t float32, upper bool) (out [3]float32) {
	sExtended := p2sub(p2f(1), p2f(t))
	s := p2store(sExtended)
	for i := 0; i < 3; i++ {
		left := p2store(p2add(p2f(a[i]), p2mul(p2f(t), p2f(ta[i]))))
		factor := sExtended
		if upper {
			factor = p2f(s)
		}
		v := p2mul(factor, p2f(tb[i]))
		if i > 0 {
			v = p2f(p2store(v))
		}
		right := p2sub(p2f(b[i]), v)
		if i == 2 {
			right = p2f(p2store(right))
		}
		lv := p2store(p2mul(p2f(left), p2f(s)))
		rv := p2store(p2mul(right, p2f(t)))
		out[i] = p2store(p2add(p2f(lv), p2f(rv)))
	}
	return
}
func (r *ribbonRing) insert(age, fraction float32, advance bool) {
	var lower0, lower1, upper0, upper1, ta, tb [3]float32
	var distance float32
	if r.nodeDomain == ClassicNodeGameArithmetic {
		distance = nodeRibbonDistance(r.oldPos, r.newPos)
	} else {
		dx, dy, dz := p2sub(p2f(r.oldPos[0]), p2f(r.newPos[0])), p2sub(p2f(r.oldPos[1]), p2f(r.newPos[1])), p2sub(p2f(r.oldPos[2]), p2f(r.newPos[2]))
		distance = p2store(p2num().Sqrt(p2add(p2mul(dx, dx), p2add(p2mul(dy, dy), p2mul(dz, dz)))))
	}
	for i := 0; i < 3; i++ {
		if r.nodeDomain == ClassicNodeGameArithmetic {
			lower0[i] = nodeRibbonOffset(r.oldPos[i], r.below, r.oldUp[i], false)
			lower1[i] = nodeRibbonOffset(r.newPos[i], r.below, r.newUp[i], false)
			upper0[i] = nodeRibbonOffset(r.oldPos[i], r.above, r.oldUp[i], true)
			upper1[i] = nodeRibbonOffset(r.newPos[i], r.above, r.newUp[i], true)
			ta[i] = nodeRibbonProduct(distance, r.oldTangent[i])
			tb[i] = nodeRibbonProduct(distance, r.newTangent[i])
		} else {
			lower0[i] = p2store(p2sub(p2f(r.oldPos[i]), p2mul(p2f(r.below), p2f(r.oldUp[i]))))
			lower1[i] = p2store(p2sub(p2f(r.newPos[i]), p2mul(p2f(r.below), p2f(r.newUp[i]))))
			upper0[i] = p2store(p2add(p2f(r.oldPos[i]), p2mul(p2f(r.above), p2f(r.oldUp[i]))))
			upper1[i] = p2store(p2add(p2f(r.newPos[i]), p2mul(p2f(r.above), p2f(r.newUp[i]))))
			ta[i] = p2store(p2mul(p2f(distance), p2f(r.oldTangent[i])))
			tb[i] = p2store(p2mul(p2f(distance), p2f(r.newTangent[i])))
		}
	}
	r.vertices[r.head*2].Position = nodeCurveForDomain(lower0, lower1, ta, tb, fraction, false, r.nodeDomain)
	r.vertices[r.head*2+1].Position = nodeCurveForDomain(upper0, upper1, ta, tb, fraction, true, r.nodeDomain)
	r.ages[r.head] = age
	if advance {
		r.head = r.next(r.head)
	}
}
func (r *ribbonRing) uv(age float32, domain RIBBTextureSlotDomain) (u0, u1, v float32) {
	if domain == RIBBTextureSlotGame {
		us := float32(1 / float32(r.rows))
		vs := float32(1 / float32(r.columns))
		q, rem := r.slot/r.columns, r.slot%r.columns
		u0 = float32(float32(q) * us)
		u1 = float32(u0 + us)
		v0 := float32(float32(rem) * vs)
		invLife := float32(1 / r.life)
		v = float32(age * vs)
		v = float32(v * invLife)
		v = float32(v + v0)
		return
	}
	us := float32(1 / float64(r.rows))
	vs := float32(1 / float64(r.columns))
	q, rem := r.slot/r.columns, r.slot%r.columns
	u0 = p2store(p2mul(p2i(int64(q)), p2f(us)))
	u1 = p2store(p2add(p2f(u0), p2f(us)))
	v0 := p2store(p2mul(p2i(int64(rem)), p2f(vs)))
	invLife := float32(1 / float64(r.life))
	v = p2store(p2add(p2mul(p2mul(p2f(age), p2f(invLife)), p2f(vs)), p2f(v0)))
	return
}
func (r *ribbonRing) step(tick uint32, domain RIBBTextureSlotDomain) error {
	dt := p2store(p2mul(p2i(int64(uint32(tick-r.lastTick))), p2f(float32(.001))))
	r.lastTick = tick
	if dt >= r.life {
		r.oldPos, r.oldTangent, r.oldUp = r.newPos, r.newTangent, r.newUp
		r.head, r.tail = 0, 0
		r.carry = 0
		dt = 0
	}
	for r.tail != r.head && float64(r.ages[r.tail]) >= float64(r.life)-float64(dt) {
		r.tail = r.next(r.tail)
	}
	if r.flags&3 == 3 && r.ready {
		total := p2store(p2add(p2mul(p2f(dt), p2f(r.rate)), p2f(r.carry)))
		if total >= 1 {
			n := uint64(math.Floor(float64(total)-1)) + 1
			if n > uint64(r.capacity) {
				return riberr("发射阈值超过已证环容量")
			}
			inv := p2store(p2div(p2f(1), p2sub(p2f(total), p2f(r.carry))))
			for k := uint64(1); k <= n; k++ {
				fraction := p2store(p2mul(p2sub(p2i(int64(k)), p2f(r.carry)), p2f(inv)))
				age := p2store(p2mul(p2f(-fraction), p2f(dt)))
				r.insert(age, fraction, true)
			}
		}
		r.carry = float32(float64(total) - math.Floor(float64(total)))
		r.insert(0, 1, false)
		u0, u1, v := r.uv(0, domain)
		r.vertices[r.head*2].UV = [2]float32{u0, v}
		r.vertices[r.head*2+1].UV = [2]float32{u1, v}
	}
	for p := r.tail; p != r.head; p = r.next(p) {
		age := r.ages[p]
		delta := p2mul(p2mul(p2add(p2add(p2f(age), p2f(age)), p2f(dt)), p2f(r.gravity)), p2f(dt))
		for j := uint32(0); j < 2; j++ {
			v := &r.vertices[p*2+j]
			if r.nodeDomain == ClassicNodeGameArithmetic && !p2finite(v.Position[2]) {
				d, _ := delta.Float64()
				v.Position[2] = float32(float64(v.Position[2]) + d)
			} else {
				v.Position[2] = p2store(p2add(p2f(v.Position[2]), delta))
			}
		}
		r.ages[p] = p2store(p2add(p2f(age), p2f(dt)))
		u0, u1, v := r.uv(r.ages[p], domain)
		r.vertices[p*2].UV = [2]float32{u0, v}
		r.vertices[p*2+1].UV = [2]float32{u1, v}
	}
	r.serial++
	return nil
}
func (r *ribbonRing) hash() [32]byte {
	h := sha256.New()
	var b [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(b[:], v); h.Write(b[:]) }
	for _, v := range []uint32{r.capacity, r.head, r.tail, r.lastTick, r.slot, r.flags, r.argb, math.Float32bits(r.carry), math.Float32bits(r.above), math.Float32bits(r.below), math.Float32bits(r.gravity)} {
		put(uint64(v))
	}
	put(r.serial)
	put(uint64(r.nodeDomain))
	if r.ready {
		put(1)
	} else {
		put(0)
	}
	put(uint64(r.rows))
	put(uint64(r.columns))
	for _, v := range []float32{r.rate, r.life} {
		put(uint64(math.Float32bits(v)))
	}
	for _, a := range [][3]float32{r.oldPos, r.newPos, r.oldUp, r.newUp, r.oldTangent, r.newTangent, r.pivotWorld} {
		for _, v := range a {
			put(uint64(math.Float32bits(v)))
		}
	}
	for _, v := range r.trackCache {
		put(uint64(v))
	}
	for _, v := range r.vertices {
		for _, x := range v.Position {
			put(uint64(math.Float32bits(x)))
		}
		for _, x := range v.UV {
			put(uint64(math.Float32bits(x)))
		}
	}
	for _, v := range r.ages {
		put(uint64(math.Float32bits(v)))
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
