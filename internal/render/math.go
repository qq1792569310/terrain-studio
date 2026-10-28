package render

import "math"

type bounds struct {
	min, max [3]float32
	valid    bool
	// 未知动态盒只作保守诊断，min/max不代表真实AABB；empty仍为两个false。
	conservative bool
}

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
func identity() [16]float32 { return [16]float32{0: 1, 5: 1, 10: 1, 15: 1} }

func mirrored(m [16]float32) bool {
	return float64(m[0])*(float64(m[5])*float64(m[10])-float64(m[9])*float64(m[6]))-float64(m[4])*(float64(m[1])*float64(m[10])-float64(m[9])*float64(m[2]))+float64(m[8])*(float64(m[1])*float64(m[6])-float64(m[5])*float64(m[2])) < 0
}
func multiply(a, b [16]float32) (out [16]float32) {
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			for k := 0; k < 4; k++ {
				out[c*4+r] += a[k*4+r] * b[c*4+k]
			}
		}
	}
	return
}
func transform(m [16]float32, p [3]float32) (out [4]float32) {
	for r := 0; r < 4; r++ {
		out[r] = m[r]*p[0] + m[4+r]*p[1] + m[8+r]*p[2] + m[12+r]
	}
	return
}
func (b *bounds) add(p [3]float32) {
	if !b.valid {
		b.min = p
		b.max = p
		b.valid = true
		return
	}
	for i := 0; i < 3; i++ {
		b.min[i] = min(b.min[i], p[i])
		b.max[i] = max(b.max[i], p[i])
	}
}
func (b bounds) corner(i int) (p [3]float32) {
	for a := 0; a < 3; a++ {
		p[a] = b.min[a]
		if i&(1<<a) != 0 {
			p[a] = b.max[a]
		}
	}
	return
}
func (b bounds) world(m [16]float32) (out bounds) {
	for i := 0; i < 8; i++ {
		p := transform(m, b.corner(i))
		out.add([3]float32{p[0], p[1], p[2]})
	}
	return
}

// 直接在 Vulkan 齐次裁剪域检查 AABB 八角；不引用旧研究的射线函数。
func visible(b bounds, vp [16]float32) bool {
	if b.conservative {
		return true
	}
	if !b.valid {
		return false
	}
	outside := [6]bool{true, true, true, true, true, true}
	for i := 0; i < 8; i++ {
		p := transform(vp, b.corner(i))
		for _, v := range p {
			if !finite(v) {
				return true
			}
		}
		out := [6]bool{p[0] < -p[3], p[0] > p[3], p[1] < -p[3], p[1] > p[3], p[2] < 0, p[2] > p[3]}
		for j := range outside {
			outside[j] = outside[j] && out[j]
		}
	}
	for _, v := range outside {
		if v {
			return false
		}
	}
	return true
}
