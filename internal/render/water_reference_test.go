package render

import (
	"math"

	"terrainstudiokaijuv3/internal/war3/water"
)

// 原5F0090两次byte乘除的独立参考；不调用水生产颜色或shader造期望。
func r5ReferenceColor(authored, global [4]byte, lut [3]byte) (out [4]byte) {
	for i := 0; i < 4; i++ {
		v := int(authored[i]) * int(global[i]) / 255
		if i < 3 {
			v = v * int(lut[i]) / 255
		}
		out[i] = byte(v)
	}
	return
}

// 同原5ECDA0/DF0的独立枚举参考：不引用生产accepts/visible或其选角函数。
func r5ReferenceActive(c *waterChunk, s waterScope) bool {
	if c.max[0] <= s.rect[0] || c.max[1] <= s.rect[1] || c.min[0] >= s.rect[2] || c.min[1] >= s.rect[3] {
		return false
	}
	for _, plane := range s.planes {
		best := math.Inf(1)
		for mask := 0; mask < 8; mask++ {
			var p [3]float32
			for a := 0; a < 3; a++ {
				p[a] = c.min[a]
				if mask&(1<<a) != 0 {
					p[a] = c.max[a]
				}
			}
			v := float64(p[0])*float64(plane[0]) + float64(p[1])*float64(plane[1]) + float64(p[2])*float64(plane[2]) + float64(plane[3])
			best = math.Min(best, v)
		}
		if float32(best) >= 0 {
			return false
		}
	}
	return true
}
func r5Rules(d WaterDefinition) water.PhaseRules {
	return water.PhaseRules{Cells: int32(d.Cells), Min: d.Motion.Min, Max: d.Motion.Max, Rate: d.Motion.Rate, Reverse: d.Motion.ReverseUV, TextureCount: int32(len(d.Frames)), TextureOffset: d.TextureOffset, TextureRate: d.TextureRate}
}
