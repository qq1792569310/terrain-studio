package mdx

import "math"

// Game变换的特殊值沿IEEE传播；有限参与项保f64指数余量，原存储点才落f32。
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
		out[i] = nodeCurveComponentIEEE(a[i], b[i], ta[i], tb[i], t, i, upper)
	}
	return
}

func nodeRibbonDistance(a, b [3]float32) float32 {
	dx, dy, dz := float64(a[0])-float64(b[0]), float64(a[1])-float64(b[1]), float64(a[2])-float64(b[2])
	return float32(math.Sqrt(dx*dx + (dy*dy + dz*dz)))
}
func nodeRibbonOffset(value, scale, axis float32, above bool) float32 {
	product := float64(scale) * float64(axis)
	if above {
		return float32(float64(value) + product)
	}
	return float32(float64(value) - product)
}
func nodeRibbonProduct(a, b float32) float32 {
	return float32(float64(a) * float64(b))
}
