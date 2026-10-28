package render

import (
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func war3World(m [16]float32) (out [16]float32) {
	p := [4]int{0, 2, 1, 3}
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			out[c*4+r] = m[p[c]*4+p[r]]
		}
	}
	return
}
func groupPoint(m mdx.ClassicMatrix48, p [3]float32) (out [3]float32) {
	for a := 0; a < 3; a++ {
		out[a] = float32(float64(m[a])*float64(p[0]) + float64(m[3+a])*float64(p[1]) + float64(m[6+a])*float64(p[2]) + float64(m[9+a]))
	}
	return
}
func classicBounds(geo mdx.ClassicGeoset, state mdx.ClassicGeosetSample, groups []mdx.ClassicMatrix48) (bounds, error) {
	return classicBoundsForNodeDomain(geo, state, groups, mdx.ClassicNodeLegacy)
}

func classicBoundsForNodeDomain(geo mdx.ClassicGeoset, state mdx.ClassicGeosetSample, groups []mdx.ClassicMatrix48, domain mdx.ClassicNodeDomain) (bounds, error) {
	var out bounds
	internalIEEE := domain == mdx.ClassicNodeGameArithmetic && state.SkinMode != mdx.ClassicNoAnimationTree
	if state.GroupCount == 0 || uint64(state.FirstGroup)+uint64(state.GroupCount) > uint64(len(groups)) {
		return out, fmt.Errorf("%w：采样组范围", ErrInvalidInput)
	}
	for i, b := range geo.GroupBindBounds {
		if !b.Valid {
			continue
		}
		if uint32(i) >= state.GroupCount {
			return out, ErrInvalidInput
		}
		m := groups[int(state.FirstGroup)+i]
		// GPU按precise f32逐乘加；仅把f64角点外扩一ULP不足以覆盖消去误差。
		// gamma7覆盖三乘三加及取整，另加下溢的绝对项，不依当前顶点姿态猜margin。
		var rounding [3]float64
		for a := 0; a < 3; a++ {
			sum := math.Abs(float64(m[9+a]))
			for axis := 0; axis < 3; axis++ {
				extent := max(math.Abs(float64(b.Min[axis])), math.Abs(float64(b.Max[axis])))
				sum += math.Abs(float64(m[3*axis+a])) * extent
			}
			rounding[a] = sum*(7.0/(1<<24))/(1-7.0/(1<<24)) + 8*math.SmallestNonzeroFloat32
		}
		for c := 0; c < 8; c++ {
			var p [3]float32
			for a := 0; a < 3; a++ {
				p[a] = b.Min[a]
				if c&(1<<a) != 0 {
					p[a] = b.Max[a]
				}
			}
			var lo, hi [3]float32
			for a := 0; a < 3; a++ {
				q := float64(m[a])*float64(p[0]) + float64(m[3+a])*float64(p[1]) + float64(m[6+a])*float64(p[2]) + float64(m[9+a])
				lo[a] = float32(q - rounding[a])
				hi[a] = float32(q + rounding[a])
				if !finite(lo[a]) || !finite(hi[a]) {
					if internalIEEE {
						return bounds{valid: true, conservative: true}, nil
					}
					return out, fmt.Errorf("%w：动态bounds溢出", ErrInvalidInput)
				}
			}
			out.add([3]float32{lo[0], lo[2], lo[1]})
			out.add([3]float32{hi[0], hi[2], hi[1]})
		}
	}
	if out.valid {
		for a := 0; a < 3; a++ {
			out.min[a] = math.Nextafter32(out.min[a], float32(math.Inf(-1)))
			out.max[a] = math.Nextafter32(out.max[a], float32(math.Inf(1)))
			if !finite(out.min[a]) || !finite(out.max[a]) {
				if internalIEEE {
					return bounds{valid: true, conservative: true}, nil
				}
				return bounds{}, fmt.Errorf("%w：动态bounds外扩溢出", ErrInvalidInput)
			}
		}
	}
	return out, nil
}

// 单组WORLD API映射；精确singular或逆落f32溢出采用已冻结的零normal策略。
func singleNormalMatrix(m mdx.ClassicMatrix48) (out mdx.ClassicMatrix48, fallback bool) {
	a, b, c := float64(m[0]), float64(m[3]), float64(m[6])
	d, e, f := float64(m[1]), float64(m[4]), float64(m[7])
	g, h, i := float64(m[2]), float64(m[5]), float64(m[8])
	co := [9]float64{e*i - f*h, c*h - b*i, b*f - c*e, f*g - d*i, a*i - c*g, c*d - a*f, d*h - e*g, b*g - a*h, a*e - b*d}
	det := a*co[0] + b*co[3] + c*co[6]
	if det == 0 {
		return out, true
	}
	for k, v := range co {
		out[k] = float32(v / det)
		if !finite(out[k]) {
			return mdx.ClassicMatrix48{}, true
		}
	}
	return out, false
}

// 仅实际Game内部组本身已非有限时调用；有限组仍走上方既有零normal政策。
func singleNormalMatrixIEEE(m mdx.ClassicMatrix48) (out mdx.ClassicMatrix48) {
	a, b, c := float64(m[0]), float64(m[3]), float64(m[6])
	d, e, f := float64(m[1]), float64(m[4]), float64(m[7])
	g, h, i := float64(m[2]), float64(m[5]), float64(m[8])
	co := [9]float64{e*i - f*h, c*h - b*i, b*f - c*e, f*g - d*i, a*i - c*g, c*d - a*f, d*h - e*g, b*g - a*h, a*e - b*d}
	det := a*co[0] + b*co[3] + c*co[6]
	for k, v := range co {
		out[k] = float32(v / det)
	}
	return
}
