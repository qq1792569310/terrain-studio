package mdx

import "math"

// DoodadCullBox 保留原记录盒的两个有序槽；反号或负缩放不授予交换两槽的资格。
type DoodadCullBox struct {
	Corner1, Corner2 [3]float32
}

// DoodadCullView 使用 War3 XYZ；Rect 为 minX/minY/maxX/maxY，平面外侧为正。
type DoodadCullView struct {
	Rect   [4]float32
	Planes [6][4]float32
}

// DoodadDeclaredCullBox 对应原 753A00；有效缩放已由同轴 DOO 缩放乘定义缩放得到。
func DoodadDeclaredCullBox(extent ModelExtent, origin, effectiveScale [3]float32) DoodadCullBox {
	scale := effectiveScale
	dx := float32(float64(extent.Maximum[0]) - float64(extent.Minimum[0]))
	dy := float32(float64(extent.Maximum[1]) - float64(extent.Minimum[1]))
	if dx > dy && dy > float32(0.1) {
		ratio := float32(float64(dx) / float64(dy))
		scale[1] = float32(float64(ratio) * float64(scale[1]))
	} else if !(dy <= dx || dx <= float32(0.1)) {
		// 保留原比较树；无序值不能改写成有限输入下等价的两个大于比较。
		ratio := float32(float64(dy) / float64(dx))
		scale[0] = float32(float64(ratio) * float64(scale[0]))
	}
	var out DoodadCullBox
	for axis := range scale {
		lo := float32(float64(scale[axis]) * float64(extent.Minimum[axis]))
		hi := float32(float64(scale[axis]) * float64(extent.Maximum[axis]))
		out.Corner1[axis] = float32(float64(lo) + float64(origin[axis]))
		out.Corner2[axis] = float32(float64(hi) + float64(origin[axis]))
	}
	return out
}

// DoodadVisibleInView 对应原 6EFEF0 后接 6EFF30，不把两槽归一化成几何 AABB。
func DoodadVisibleInView(box DoodadCullBox, view DoodadCullView) bool {
	if !(view.Rect[2] > box.Corner1[0] && view.Rect[3] > box.Corner1[1] && box.Corner2[0] > view.Rect[0] && box.Corner2[1] > view.Rect[1]) {
		return false
	}
	for _, plane := range view.Planes {
		point := box.Corner1
		for axis := range point {
			if plane[axis] < 0 {
				point[axis] = box.Corner2[axis]
			}
		}
		x := float32(float64(point[0]) * float64(plane[0]))
		y := float32(float64(point[1]) * float64(plane[1]))
		z := float32(float64(point[2]) * float64(plane[2]))
		xy := float32(float64(y) + float64(x))
		xyz := float32(float64(xy) + float64(z))
		distance := float32(float64(xyz) + float64(plane[3]))
		// 原门检查 float 原字的符号位，+0 与 -0 的接纳结果不同。
		if math.Float32bits(distance)&0x80000000 == 0 {
			return false
		}
	}
	return true
}
