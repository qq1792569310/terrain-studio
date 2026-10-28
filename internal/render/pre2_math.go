package render

import (
	"math"
	"math/big"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 原x87有效数64位；中间积和不先降成宿主float64的53位，再由fstp位置落f32。
func pre2Number() *big.Float             { return new(big.Float).SetPrec(64).SetMode(big.ToNearestEven) }
func pre2Float(v float32) *big.Float     { return pre2Number().SetFloat64(float64(v)) }
func pre2Add(a, b *big.Float) *big.Float { return pre2Number().Add(a, b) }
func pre2Mul(a, b *big.Float) *big.Float { return pre2Number().Mul(a, b) }
func pre2Store(a *big.Float) float32     { v, _ := a.Float32(); return v }
func pre2Finite3(v [3]float32) bool      { return finite(v[0]) && finite(v[1]) && finite(v[2]) }

func pre2DepthValue(m mdx.ClassicMatrix48, p [3]float32) float32 {
	if !finite(m[2]) || !finite(m[5]) || !finite(m[8]) || !finite(m[11]) || !pre2Finite3(p) {
		return float32((float64(m[8])*float64(p[2]) + float64(m[5])*float64(p[1])) + float64(m[2])*float64(p[0]) + float64(m[11]))
	}
	s := pre2Add(pre2Mul(pre2Float(m[8]), pre2Float(p[2])), pre2Mul(pre2Float(m[5]), pre2Float(p[1])))
	s = pre2Add(s, pre2Mul(pre2Float(m[2]), pre2Float(p[0])))
	return pre2Store(pre2Add(s, pre2Float(m[11])))
}

func pre2Distance(a, b [3]float32) float32 {
	if !pre2Finite3(a) || !pre2Finite3(b) {
		// 保原括号与最终store；有限f32两因子积不先降f32，避免制造另一种溢出分类。
		x, y, z := float64(a[0])-float64(b[0]), float64(a[1])-float64(b[1]), float64(a[2])-float64(b[2])
		return float32((z*z + x*x) + y*y)
	}
	d := [3]*big.Float{}
	for i := range d {
		d[i] = pre2Number().Sub(pre2Float(a[i]), pre2Float(b[i]))
	}
	s := pre2Add(pre2Mul(d[2], d[2]), pre2Mul(d[0], d[0]))
	return pre2Store(pre2Add(s, pre2Mul(d[1], d[1])))
}
func pre2Square(v [3]float32, order [3]int) *big.Float {
	s := pre2Mul(pre2Float(v[order[0]]), pre2Float(v[order[0]]))
	for _, i := range order[1:] {
		s = pre2Add(s, pre2Mul(pre2Float(v[i]), pre2Float(v[i])))
	}
	return s
}
func pre2Normalize(v [3]float32, order [3]int) (out [3]float32) {
	if !pre2Finite3(v) {
		r := 1 / math.Sqrt(float64(v[order[0]])*float64(v[order[0]])+float64(v[order[1]])*float64(v[order[1]])+float64(v[order[2]])*float64(v[order[2]]))
		for a, n := range v {
			out[a] = float32(float64(n) * r)
		}
		return
	}
	s := pre2Square(v, order)
	if s.Sign() == 0 {
		for i := range out {
			out[i] = math.Float32frombits(0xffc00000)
		}
		return
	}
	r := pre2Number().Quo(pre2Float(1), pre2Number().Sqrt(s))
	for i, n := range v {
		out[i] = pre2Store(pre2Mul(pre2Float(n), r))
	}
	return
}

func pre2XYCorner(center, x, y [3]float32, scale, sx, sy float32) (q [3]float32) {
	if !finite(scale) || !pre2Finite3(x) || !pre2Finite3(y) || !pre2Finite3(center) {
		for a := range q {
			q[a] = float32(float64(center[a]) + float64(y[a]*sy)*float64(scale) + float64(x[a]*sx)*float64(scale))
		}
		return
	}
	// 70A52C..70A5DC：Y基X/Z的base先落f32，Y分量继续留ST；X基Z先落f32。
	bx := [3]*big.Float{}
	by := [3]*big.Float{}
	for a := 0; a < 3; a++ {
		bx[a] = pre2Mul(pre2Float(x[a]*sx), pre2Float(scale))
		by[a] = pre2Mul(pre2Float(y[a]*sy), pre2Float(scale))
	}
	bx[2] = pre2Float(pre2Store(bx[2]))
	by[2] = pre2Float(pre2Store(by[2]))
	for a := 0; a < 3; a++ {
		base := pre2Add(pre2Float(center[a]), by[a])
		if a != 1 {
			base = pre2Float(pre2Store(base))
		}
		q[a] = pre2Store(pre2Add(base, bx[a]))
	}
	return
}

func pre2TailCorners(center, delta [3]float32, scale float32) (q [4][3]float32) {
	if !finite(scale) || !pre2Finite3(center) || !pre2Finite3(delta) {
		square := float32(float64(delta[1])*float64(delta[1]) + float64(delta[0])*float64(delta[0]))
		r := float64(scale) / math.Sqrt(float64(max(square, float32(1))))
		x, y := float64(delta[1])*r, float64(delta[0])*r
		for i := range q {
			c := center
			if i >= 2 {
				for a := range c {
					c[a] = float32(float64(center[a]) + float64(delta[a]))
				}
			}
			sign := float64(1)
			if i&1 != 0 {
				sign = -1
			}
			q[i] = [3]float32{float32(float64(c[0]) - sign*x), float32(float64(c[1]) + sign*y), c[2]}
		}
		return
	}
	var end [3]float32
	for a := range end {
		end[a] = pre2Store(pre2Add(pre2Float(center[a]), pre2Float(delta[a])))
	}
	square := pre2Store(pre2Add(pre2Mul(pre2Float(delta[1]), pre2Float(delta[1])), pre2Mul(pre2Float(delta[0]), pre2Float(delta[0]))))
	r := pre2Number().Quo(pre2Float(scale), pre2Number().Sqrt(pre2Float(max(square, float32(1)))))
	x, y := pre2Mul(pre2Float(delta[1]), r), pre2Mul(pre2Float(delta[0]), r)
	for i := 0; i < 4; i++ {
		c := center
		if i >= 2 {
			c = end
		}
		if i&1 == 0 {
			q[i] = [3]float32{pre2Store(pre2Number().Sub(pre2Float(c[0]), x)), pre2Store(pre2Add(pre2Float(c[1]), y)), c[2]}
		} else {
			q[i] = [3]float32{pre2Store(pre2Add(pre2Float(c[0]), x)), pre2Store(pre2Number().Sub(pre2Float(c[1]), y)), c[2]}
		}
	}
	return
}
