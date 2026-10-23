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

// 非方128×64、离轴非对称透视：near512/far1024，光心为WC3(256,-128,1024)。
// 以d=1024-z表示前向深度，直接得到clip=(-dx/2-d/4,dy-d/2,2d-1024,d)。
func r5ReferencePerspectiveView() ViewState {
	v := testView()
	v.Revision, v.Width, v.Height = 2, 128, 64
	v.View = [16]float32{0: -1, 6: 1, 9: -1, 12: 256, 13: -128, 14: -1024, 15: 1}
	v.Projection = [16]float32{0: .5, 5: -1, 8: .25, 9: .5, 10: -2, 11: -1, 14: -1024}
	v.NativeCamera.Eye = [3]float32{256, -128, 1024}
	v.NativeCamera.Target = [3]float32{256, -128, 0}
	v.NativeCamera.Direction = [3]float32{0, 0, -1}
	return v
}

// 从上面的四个解析clip量独立解六个不等式；不调用生产矩阵乘法、反投或scope。
// dx∈(-2.5d,1.5d)、dy∈(-.5d,1.5d)、d∈(512,1024)，八角XY范围如下。
func r5ReferencePerspectiveScope() waterScope {
	return waterScope{
		rect: [4]float32{-2304, -640, 1792, 1408},
		planes: [6][4]float32{
			{.5, 0, .75, -896},
			{-.5, 0, 1.25, -1152},
			{0, -1, .5, -640},
			{0, 1, 1.5, -1408},
			{0, 0, 2, -1024},
			{0, 0, -1, 0},
		},
	}
}
