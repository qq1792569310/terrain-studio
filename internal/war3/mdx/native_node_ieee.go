package mdx

import "math"

// 特殊值只在具体Game几何叶进入IEEE旁路；有限参与项保f64指数余量，原存储点才落f32。
// 不归一NaN，不替换有限路径的64有效位big.Float算法。
func nodeTransformIEEE(m ClassicMatrix48, v [3]float32, position bool) (out [3]float32) {
	w := float64(0)
	if position {
		w = 1
	}
	for i := range out {
		sum := float64(v[1]) * float64(m[3+i])
		if i == 0 {
			if position {
				sum += w * float64(m[9+i])
			}
			sum += float64(v[2]) * float64(m[6+i])
			sum += float64(v[0]) * float64(m[i])
		} else {
			sum += float64(v[0]) * float64(m[i])
			if position {
				sum += w * float64(m[9+i])
			}
			sum += float64(v[2]) * float64(m[6+i])
		}
		out[i] = float32(sum)
	}
	return
}

func nodeCurveComponentIEEE(a, b, ta, tb, t float32, i int, upper bool) float32 {
	sExtended := 1 - float64(t)
	s := float32(sExtended)
	left := float32(float64(a) + float64(t)*float64(ta))
	factor := sExtended
	if upper {
		factor = float64(s)
	}
	v := factor * float64(tb)
	if i > 0 {
		v = float64(float32(v))
	}
	right := float64(b) - v
	if i == 2 {
		right = float64(float32(right))
	}
	lv := float32(float64(left) * float64(s))
	rv := float32(right * float64(t))
	return float32(float64(lv) + float64(rv))
}

func nodeCurveForDomain(a, b, ta, tb [3]float32, t float32, upper bool, domain ClassicNodeDomain) (out [3]float32) {
	if domain != ClassicNodeGameArithmetic {
		return ribCurveAt(a, b, ta, tb, t, upper)
	}
	for i := range out {
		fallback := func() float32 { return nodeCurveComponentIEEE(a[i], b[i], ta[i], tb[i], t, i, upper) }
		if !nativeNodeFinite(a[i], b[i], ta[i], tb[i], t) {
			out[i] = fallback()
			continue
		}
		sExtended := p2sub(p2f(1), p2f(t))
		s := p2store(sExtended)
		left := p2store(p2add(p2f(a[i]), p2mul(p2f(t), p2f(ta[i]))))
		if !p2finite(left) {
			out[i] = fallback()
			continue
		}
		factor := sExtended
		if upper {
			factor = p2f(s)
		}
		v := p2mul(factor, p2f(tb[i]))
		if i > 0 {
			stored := p2store(v)
			if !p2finite(stored) {
				out[i] = fallback()
				continue
			}
			v = p2f(stored)
		}
		right := p2sub(p2f(b[i]), v)
		if i == 2 {
			stored := p2store(right)
			if !p2finite(stored) {
				out[i] = fallback()
				continue
			}
			right = p2f(stored)
		}
		lv := p2store(p2mul(p2f(left), p2f(s)))
		rv := p2store(p2mul(right, p2f(t)))
		if !nativeNodeFinite(lv, rv) {
			out[i] = fallback()
			continue
		}
		out[i] = p2store(p2add(p2f(lv), p2f(rv)))
	}
	return
}

func nodeRibbonDistance(a, b [3]float32) float32 {
	if nativeNodeFinite(a[:]...) && nativeNodeFinite(b[:]...) {
		dx, dy, dz := p2sub(p2f(a[0]), p2f(b[0])), p2sub(p2f(a[1]), p2f(b[1])), p2sub(p2f(a[2]), p2f(b[2]))
		return p2store(p2num().Sqrt(p2add(p2mul(dx, dx), p2add(p2mul(dy, dy), p2mul(dz, dz)))))
	}
	dx, dy, dz := float64(a[0])-float64(b[0]), float64(a[1])-float64(b[1]), float64(a[2])-float64(b[2])
	return float32(math.Sqrt(dx*dx + (dy*dy + dz*dz)))
}
func nodeRibbonOffset(value, scale, axis float32, above bool) float32 {
	if nativeNodeFinite(value, scale, axis) {
		product := p2mul(p2f(scale), p2f(axis))
		if above {
			return p2store(p2add(p2f(value), product))
		}
		return p2store(p2sub(p2f(value), product))
	}
	product := float64(scale) * float64(axis)
	if above {
		return float32(float64(value) + product)
	}
	return float32(float64(value) - product)
}
func nodeRibbonProduct(a, b float32) float32 {
	if nativeNodeFinite(a, b) {
		return p2store(p2mul(p2f(a), p2f(b)))
	}
	return float32(float64(a) * float64(b))
}
