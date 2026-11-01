package render

import (
	"math"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func pre2Finite3(v [3]float32) bool { return finite(v[0]) && finite(v[1]) && finite(v[2]) }

func pre2DepthValue(m mdx.ClassicMatrix48, p [3]float32) float32 {
	if !finite(m[2]) || !finite(m[5]) || !finite(m[8]) || !finite(m[11]) || !pre2Finite3(p) {
		return float32((float64(m[8])*float64(p[2]) + float64(m[5])*float64(p[1])) + float64(m[2])*float64(p[0]) + float64(m[11]))
	}
	z := float64(float64(m[8]) * float64(p[2]))
	y := float64(float64(m[5]) * float64(p[1]))
	x := float64(float64(m[2]) * float64(p[0]))
	s := float64(z + y)
	s = float64(s + x)
	return float32(s + float64(m[11]))
}

func pre2Distance(a, b [3]float32) float32 {
	if !pre2Finite3(a) || !pre2Finite3(b) {
		// 保原括号与最终store；有限f32两因子积不先降f32，避免制造另一种溢出分类。
		x, y, z := float64(a[0])-float64(b[0]), float64(a[1])-float64(b[1]), float64(a[2])-float64(b[2])
		return float32((z*z + x*x) + y*y)
	}
	x, y, z := float64(a[0])-float64(b[0]), float64(a[1])-float64(b[1]), float64(a[2])-float64(b[2])
	s := float64(float64(z*z) + float64(x*x))
	return float32(s + float64(y*y))
}
func pre2Square(v [3]float32, order [3]int) float64 {
	n := float64(v[order[0]])
	s := float64(n * n)
	for _, i := range order[1:] {
		n = float64(v[i])
		s = float64(s + float64(n*n))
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
	if s == 0 {
		for i := range out {
			out[i] = math.Float32frombits(0xffc00000)
		}
		return
	}
	r := 1 / math.Sqrt(s)
	for i, n := range v {
		out[i] = float32(float64(n) * r)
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
	// 70A52C..70A5DC：Y基X/Z的base先落f32，Y分量保中间精度；X基Z先落f32。
	bx := [3]float64{}
	by := [3]float64{}
	for a := 0; a < 3; a++ {
		bx[a] = float64(float64(float32(x[a]*sx)) * float64(scale))
		by[a] = float64(float64(float32(y[a]*sy)) * float64(scale))
	}
	bx[2] = float64(float32(bx[2]))
	by[2] = float64(float32(by[2]))
	for a := 0; a < 3; a++ {
		base := float64(float64(center[a]) + by[a])
		if a != 1 {
			base = float64(float32(base))
		}
		q[a] = float32(base + bx[a])
	}
	return
}

func pre2TailCorners(center, delta [3]float32, scale float32) (q [4][3]float32) {
	var end [3]float32
	for a := range end {
		end[a] = float32(center[a] + delta[a])
	}
	// 原19E96C逐次落f32；19F4E0按低DWORD无符号选择，不改写IEEE类别。
	xx := float32(delta[0] * delta[0])
	yy := float32(delta[1] * delta[1])
	sum := float32(xx + yy)
	square := float32(sum + float32(0))
	if math.Float32bits(square) < 0x3f800000 {
		square = 1
	}
	// 沿既有sqrt原语，返回先落f32，再做比例及两个宽积。
	length := float32(math.Sqrt(float64(square)))
	r := float32(scale / length)
	wx := float32(r * delta[1])
	wy := float32(r * delta[0])
	q[0] = [3]float32{float32(center[0] - wx), float32(center[1] + wy), center[2]}
	q[1] = [3]float32{float32(center[0] + wx), float32(center[1] - wy), center[2]}
	q[2] = [3]float32{float32(end[0] - wx), float32(end[1] + wy), end[2]}
	q[3] = [3]float32{float32(end[0] + wx), float32(end[1] - wy), end[2]}
	return
}
