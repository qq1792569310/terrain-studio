package mdx

import (
	"math"
	"math/big"
	"sync"
)

// 三角叶保原有限角输入和扩展有效数；先以高精度求值，再单次落RNE64。
// 这与现崖坡参考的数学边界一致，不把宿主math.Sin的53位值当原x87寄存器。
var p2PiOnce sync.Once
var p2Pi *big.Float

func p2high() *big.Float { return new(big.Float).SetPrec(384).SetMode(big.ToNearestEven) }
func p2pi() *big.Float {
	p2PiOnce.Do(func() {
		atan := func(den int64) *big.Float {
			x := p2high().Quo(p2high().SetInt64(1), p2high().SetInt64(den))
			xx := p2high().Mul(x, x)
			term := p2high().Set(x)
			sum := p2high()
			for k := int64(0); k < 512; k++ {
				v := p2high().Quo(term, p2high().SetInt64(2*k+1))
				if k&1 != 0 {
					sum.Sub(sum, v)
				} else {
					sum.Add(sum, v)
				}
				term.Mul(term, xx)
				if term.MantExp(nil) < -420 {
					break
				}
			}
			return sum
		}
		p2Pi = p2high().Sub(p2high().Mul(atan(5), p2high().SetInt64(16)), p2high().Mul(atan(239), p2high().SetInt64(4)))
	})
	return p2high().Set(p2Pi)
}
func p2sincos(value float32) (*big.Float, *big.Float, error) {
	if !p2finite(value) {
		return nil, nil, p2err("发射角不是有限值")
	}
	// 原FSIN/FCOS在|x|>=2^63置C2并保留输入；这里保留其寄存器正文。
	if math.Abs(float64(value)) >= math.Ldexp(1, 63) {
		return p2f(value), p2f(value), nil
	}
	if value == 0 {
		return p2f(value), p2f(1), nil
	}
	x := p2high().SetFloat64(float64(value))
	pi := p2pi()
	twoPi := p2high().Mul(pi, p2high().SetInt64(2))
	q, _ := p2high().Quo(x, twoPi).Int(nil)
	x.Sub(x, p2high().Mul(p2high().SetInt(q), twoPi))
	if x.Cmp(pi) > 0 {
		x.Sub(x, twoPi)
	}
	negativePi := p2high().Neg(pi)
	if x.Cmp(negativePi) < 0 {
		x.Add(x, twoPi)
	}
	xx := p2high().Mul(x, x)
	calc := func(cos bool) *big.Float {
		term := p2high().Set(x)
		if cos {
			term.SetInt64(1)
		}
		sum := p2high()
		for k := int64(0); k < 256; k++ {
			sum.Add(sum, term)
			a, b := 2*k+2, 2*k+3
			if cos {
				a, b = 2*k+1, 2*k+2
			}
			term.Neg(p2high().Quo(p2high().Mul(term, xx), p2high().SetInt64(a*b)))
			if k > 24 && term.MantExp(nil) < -350 {
				break
			}
		}
		return p2num().Set(sum)
	}
	return calc(false), calc(true), nil
}

// p2transform沿4BA600的分量相乘顺序；输入w为0方向或1位置。
func p2transform(m ClassicMatrix48, v [3]float32, position bool) [3]float32 {
	var out [3]float32
	w := float32(0)
	if position {
		w = 1
	}
	for i := range out {
		sum := p2mul(p2f(v[1]), p2f(m[3+i]))
		if i == 0 {
			sum = p2add(sum, p2mul(p2f(w), p2f(m[9+i])))
			sum = p2add(sum, p2mul(p2f(v[2]), p2f(m[6+i])))
			sum = p2add(sum, p2mul(p2f(v[0]), p2f(m[i])))
		} else {
			sum = p2add(sum, p2mul(p2f(v[0]), p2f(m[i])))
			sum = p2add(sum, p2mul(p2f(w), p2f(m[9+i])))
			sum = p2add(sum, p2mul(p2f(v[2]), p2f(m[6+i])))
		}
		out[i] = p2store(sum)
	}
	return out
}

// 4BA540与四分量4BA600有不同乘加次序，专供原PIVT中心的ModelWORLD变换。
func p2sortCenter(m ClassicMatrix48, v [3]float32) (out [3]float32) {
	for i := range out {
		out[i] = p2store(p2add(p2add(p2add(p2mul(p2f(v[2]), p2f(m[6+i])), p2mul(p2f(v[1]), p2f(m[3+i]))), p2mul(p2f(v[0]), p2f(m[i]))), p2f(m[9+i])))
	}
	return
}

// PRE2TransformDrawPoint沿原1AA530逐乘逐加落f32；私有4BA540排序中心保持。
func PRE2TransformDrawPoint(m ClassicMatrix48, p [3]float32) (out [3]float32) {
	out[0] = float32(float32(float32(float32(m[3]*p[1])+float32(p[0]*m[0]))+float32(m[6]*p[2])) + m[9])
	out[1] = float32(float32(float32(float32(m[1]*p[0])+float32(m[4]*p[1]))+float32(m[7]*p[2])) + m[10])
	out[2] = float32(float32(float32(float32(m[2]*p[0])+float32(m[5]*p[1]))+float32(m[8]*p[2])) + m[11])
	return
}

// PRE2TransformDirection沿原1AA660逐f32，w0仍实际乘平移以保IEEE传播。
func PRE2TransformDirection(m ClassicMatrix48, v [3]float32) (out [3]float32) {
	out[0] = float32(float32(float32(float32(m[3]*v[1])+float32(v[0]*m[0]))+float32(m[6]*v[2])) + float32(m[9]*float32(0)))
	out[1] = float32(float32(float32(float32(m[1]*v[0])+float32(m[4]*v[1]))+float32(m[7]*v[2])) + float32(m[10]*float32(0)))
	out[2] = float32(float32(float32(float32(m[2]*v[0])+float32(m[5]*v[1]))+float32(m[8]*v[2])) + float32(m[11]*float32(0)))
	return
}
func p2ieeeStore(value float64) float32 {
	if math.IsNaN(value) {
		return math.Float32frombits(0xffc00000)
	}
	return float32(value)
}

// PRE2MultiplyMatrices沿原1AA2B0计算left∘right，每步落f32，不改私有4BA2C0。
func PRE2MultiplyMatrices(left, right ClassicMatrix48) (out ClassicMatrix48) {
	for column := 0; column < 4; column++ {
		for row := 0; row < 3; row++ {
			x := float32(right[column*3] * left[row])
			y := float32(right[column*3+1] * left[3+row])
			z := float32(right[column*3+2] * left[6+row])
			sum := float32(x + y)
			sum = float32(sum + z)
			if column == 3 {
				sum = float32(sum + left[9+row])
			}
			out[column*3+row] = sum
		}
	}
	return
}

// 4BA2C0保三个乘积的逐分量原顺序；本PRE2新叶不复用53位宿主加法。
func p2multiply48(left, right ClassicMatrix48) (out ClassicMatrix48) {
	pairs := [12][3][2]int{{{0, 0}, {2, 6}, {1, 3}}, {{2, 7}, {1, 4}, {0, 1}}, {{1, 5}, {2, 8}, {0, 2}}, {{5, 6}, {4, 3}, {3, 0}}, {{3, 1}, {5, 7}, {4, 4}}, {{5, 8}, {3, 2}, {4, 5}}, {{6, 0}, {8, 6}, {7, 3}}, {{8, 7}, {7, 4}, {6, 1}}, {{8, 8}, {6, 2}, {7, 5}}, {{11, 6}, {10, 3}, {9, 0}}, {{10, 4}, {9, 1}, {11, 7}}, {{10, 5}, {9, 2}, {11, 8}}}
	for i, p := range pairs {
		finite := true
		for _, pair := range p {
			finite = finite && p2finite(right[pair[0]]) && p2finite(left[pair[1]])
		}
		if i >= 9 {
			finite = finite && p2finite(left[i])
		}
		if !finite {
			value := (float64(right[p[0][0]])*float64(left[p[0][1]]) + float64(right[p[1][0]])*float64(left[p[1][1]])) + float64(right[p[2][0]])*float64(left[p[2][1]])
			if i >= 9 {
				value += float64(left[i])
			}
			out[i] = p2ieeeStore(value)
			continue
		}
		value := p2add(p2mul(p2f(right[p[0][0]]), p2f(left[p[0][1]])), p2mul(p2f(right[p[1][0]]), p2f(left[p[1][1]])))
		value = p2add(value, p2mul(p2f(right[p[2][0]]), p2f(left[p[2][1]])))
		if i >= 9 {
			value = p2add(value, p2f(left[i]))
		}
		out[i] = p2store(value)
	}
	return
}

// 出生位置只走原1AA660的w1叶，每乘每加落f32；不复用4BA600或绘制w0方向。
func p2spawnPosition(m ClassicMatrix48, p [3]float32) (out [3]float32) {
	out[0] = float32(float32(float32(float32(m[3]*p[1])+float32(p[0]*m[0]))+float32(m[6]*p[2])) + float32(m[9]*float32(1)))
	out[1] = float32(float32(float32(float32(m[1]*p[0])+float32(m[4]*p[1]))+float32(m[7]*p[2])) + float32(m[10]*float32(1)))
	out[2] = float32(float32(float32(float32(m[2]*p[0])+float32(m[5]*p[1]))+float32(m[8]*p[2])) + float32(m[11]*float32(1)))
	return
}

func (e *pre2Emitter) spawn(seconds float32) (PRE2Particle, error) {
	p := PRE2Particle{Age: p2store(p2mul(p2unsigned(e.random.next()), p2f(seconds)))}
	y := p2store(p2signed(e.random.next()))
	x := p2store(p2signed(e.random.next()))
	p.Position = [3]float32{float32(float32(e.parameters.width*x) * float32(.5)), float32(float32(e.parameters.length*y) * float32(.5)), 0}
	if e.flags&0x200 == 0 {
		p.Position = p2spawnPosition(e.world, p.Position)
	}
	latitude := p2store(p2mul(p2signed(e.random.next()), p2f(e.parameters.latitude)))
	longitude := p2store(p2mul(p2signed(e.random.next()), p2f(e.parameters.longitude)))
	speed := p2mul(p2add(p2mul(p2signed(e.random.next()), p2f(e.parameters.variation)), p2f(1)), p2f(e.parameters.speed))
	sinLat, cosLat, err := p2sincos(latitude)
	if err != nil {
		return p, err
	}
	sinLon, cosLon, err := p2sincos(longitude)
	if err != nil {
		return p, err
	}
	radius := p2mul(sinLat, speed)
	p.Velocity = [3]float32{p2store(p2mul(cosLon, radius)), p2store(p2mul(sinLon, radius)), p2store(p2mul(cosLat, speed))}
	if e.nodeDomain == ClassicNodeGameArithmetic && !nativeNodeFinite(p.Velocity[:]...) {
		return p, p2err("发射结果超过有限f32")
	}
	if e.flags&0x200 == 0 {
		if e.nodeDomain == ClassicNodeGameArithmetic && !nativeNodeFinite(e.world[:]...) {
			p.Velocity = nodeTransformIEEE(e.world, p.Velocity, false)
		} else {
			p.Velocity = p2transform(e.world, p.Velocity, false)
		}
	}
	if e.nodeDomain != ClassicNodeGameArithmetic && !nativeNodeFinite(p.Velocity[:]...) {
		return p, p2err("发射结果超过有限f32")
	}
	return p, nil
}
