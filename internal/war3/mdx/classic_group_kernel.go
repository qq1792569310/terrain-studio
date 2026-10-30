package mdx

import (
	"fmt"
	"math"
)

// classicGroup对齐466970；不能重排重复项或把三个不同原分支统一成高精平均。
func classicGroup(bones []ClassicMatrix48, members []uint32) (ClassicMatrix48, error) {
	return classicGroupForNodeDomain(bones, members, ClassicNodeLegacy)
}

func classicGroupForNodeDomain(bones []ClassicMatrix48, members []uint32, domain ClassicNodeDomain) (ClassicMatrix48, error) {
	var out ClassicMatrix48
	if len(members) == 0 {
		return out, fmt.Errorf("原矩阵核不接受零成员组")
	}
	for i, id := range members {
		if uint64(id) >= uint64(len(bones)) {
			return out, fmt.Errorf("矩阵成员%d Bone槽%d越界", i, id)
		}
	}
	a := bones[members[0]]
	switch len(members) {
	case 1:
		return a, nil
	case 2:
		b := bones[members[1]]
		if domain == ClassicNodeGameArithmetic {
			// Game先按原B+A落f32，再乘原0.5；全部12分量保持同一指令顺序。
			for i := range out {
				sum := float32(b[i] + a[i])
				out[i] = float32(sum * float32(0.5))
			}
			return out, nil
		}
		for i := range out {
			sum := float64(b[i]) + float64(a[i])
			out[i] = float32(sum * .5)
		}
	case 3:
		b, c := bones[members[1]], bones[members[2]]
		if domain == ClassicNodeGameArithmetic {
			// 原常数3eaaaaaa不替换为最近1/3；两次加法和末乘各自落f32。
			factor := math.Float32frombits(0x3eaaaaaa)
			for i := range out {
				sum := float32(b[i] + a[i])
				sum = float32(sum + c[i])
				out[i] = float32(sum * factor)
			}
			return out, nil
		}
		factor := float64(math.Float32frombits(0x3eaaaaaa))
		for i := range out {
			sum := float64(a[i]) + float64(c[i])
			sum = sum + float64(b[i])
			out[i] = float32(sum * factor)
		}
	default:
		out = a
		if domain == ClassicNodeGameArithmetic {
			// Game的≥4成员分支逐次落f32，全部12分量最终真除；Legacy保原倒数策略。
			for _, id := range members[1:] {
				for i := range out {
					out[i] = float32(out[i] + bones[id][i])
				}
			}
			divisor := float32(uint32(len(members)))
			for i := range out {
				out[i] = float32(out[i] / divisor)
			}
			return out, nil
		}
		for _, id := range members[1:] {
			for i := range out {
				out[i] = float32(float64(out[i]) + float64(bones[id][i]))
			}
		}
		divisor := float32(uint32(len(members)))
		reciprocal := 1 / float64(divisor)
		stored := float64(float32(reciprocal))
		for i := range out {
			r := stored
			if i == 11 {
				r = reciprocal
			}
			out[i] = float32(float64(out[i]) * r)
		}
	}
	if domain != ClassicNodeGameArithmetic && !classicFinite(out[:]...) {
		return ClassicMatrix48{}, fmt.Errorf("原矩阵组输出超出有限f32")
	}
	return out, nil
}

func classicMatrix48(m nativeNodeMatrix) (out ClassicMatrix48) {
	for c := 0; c < 4; c++ {
		for r := 0; r < 3; r++ {
			out[c*3+r] = m[c*4+r]
		}
	}
	return
}
func classicMatrix16(m ClassicMatrix48) (out nativeNodeMatrix) {
	out = nativeNodeIdentity()
	for c := 0; c < 4; c++ {
		for r := 0; r < 3; r++ {
			out[c*4+r] = m[c*3+r]
		}
	}
	return
}
