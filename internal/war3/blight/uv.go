package blight

import "terrainstudiokaijuv3/internal/war3/cliff"

// 62D940先折图案；是否发布仍由collector的原mask决定。
func packedUV(mask, variation uint8, extended bool) uint32 {
	if mask != 15 {
		if extended {
			return uint32(mask) | 0x100
		}
		return uint32(mask)
	}
	if !extended {
		if variation&1 != 0 {
			return 15
		}
		return 0
	}
	r := uint32(variation) % 18
	if r < 16 {
		return r | 0x300
	}
	if r == 16 {
		return 0x10f
	}
	return 0x100
}

// 固定边表[+1,-1]四次重复使quality0/1下的分子均为精确小整数，
// 分母均为二次幂；float64不引入额外舍入，只在最终数组落点FST32。
// 这保留本链原式；普通ground UV不经此函数。
func quadUV(p uint32, quality uint8) [4]cliff.Vec2 {
	s := int64(64 >> quality)
	var out [4]cliff.Vec2
	for i, corner := range [4][2]int64{{0, 1}, {1, 1}, {0, 0}, {1, 0}} {
		x, y := corner[0], corner[1]
		u := int64(p&3)*s + x*s + 1 - 2*x
		if p&0x200 != 0 {
			u += 4 * s
		}
		du := 4 * s
		if p&0x100 != 0 {
			du = 8 * s
		}
		v := (int64((p>>2)&63)*s + 1 - 2*y) + y*s
		out[i] = cliff.Vec2{float32(float64(u) / float64(du)), float32(float64(v) / float64(4*s))}
	}
	return out
}
