package mdx

import (
	"math"
	"testing"
)

func TestR58PRE2DrawNativeTransforms(t *testing.T) {
	t.Run("compose_f32_and_ieee", func(t *testing.T) {
		left := ClassicMatrix48{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
		right := ClassicMatrix48{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37}
		if got := PRE2MultiplyMatrices(left, right); got != (ClassicMatrix48{49, 59, 69, 142, 173, 204, 254, 313, 372, 422, 520, 618}) {
			t.Fatal("R58绘制复合的列距或左右参数错误", got)
		}
		left, right = classicIdentity48(), classicIdentity48()
		left[0], left[3] = math.Float32frombits(0x3dcccccd), 1
		right[0], right[1] = math.Float32frombits(0x4dc00000), math.Float32frombits(0xcc19999a)
		if got := PRE2MultiplyMatrices(left, right); math.Float32bits(got[0]) != 0 {
			t.Fatal("R58绘制复合乘积未先落f32消去", got)
		}
		// 此字面View与纯平移来自事前实际Camera推导，不调用新叶生成期望。
		u := math.Float32frombits(0x3f3504f3)
		left = ClassicMatrix48{1, 0, 0, 0, u, -u, 0, u, u, 0, -23726570, 23726478}
		right = classicIdentity48()
		right[10] = 33554436
		got := PRE2MultiplyMatrices(left, right)
		if ([3]float32{got[9], got[10], got[11]}) != ([3]float32{0, -2, -90}) {
			t.Fatal("R58绘制复合平移末次store延迟", got)
		}
		left = ClassicMatrix48{math.MaxFloat32, math.MaxFloat32, 0, -math.MaxFloat32, 0, 0, 0, 0, 1, 0, 0, 0}
		right = classicIdentity48()
		right[0], right[1] = 2, 2
		got = PRE2MultiplyMatrices(left, right)
		if !math.IsNaN(float64(got[0])) || !math.IsInf(float64(got[1]), 1) || got[2] != 0 {
			t.Fatal("R58有限复合中间溢出没有按原IEEE传播", got)
		}
		right = classicIdentity48()
		right[0] = float32(math.Inf(1))
		got = PRE2MultiplyMatrices(classicIdentity48(), right)
		if !math.IsInf(float64(got[0]), 1) || !math.IsNaN(float64(got[1])) || !math.IsNaN(float64(got[2])) {
			t.Fatal("R58内部IEEE复合错误删除零乘积", got)
		}
	})
	t.Run("point_f32_and_ieee", func(t *testing.T) {
		m := ClassicMatrix48{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
		if got := PRE2TransformDrawPoint(m, [3]float32{2, 3, 5}); got != ([3]float32{59, 70, 81}) {
			t.Fatal("R58绘制点列距或平移错误", got)
		}
		one := math.Float32frombits(0x3f800001)
		translation := math.Float32frombits(0xbf800002)
		m = ClassicMatrix48{one, 0, 0, 0, one, 0, 0, 0, one, translation, translation, translation}
		if got := PRE2TransformDrawPoint(m, [3]float32{one, one, one}); got != ([3]float32{}) {
			t.Fatal("R58三轴绘制点乘积未先落f32再消去", got)
		}
		m = ClassicMatrix48{math.MaxFloat32, math.MaxFloat32, 0, -math.MaxFloat32, 0, 0, 0, 0, 1, 0, 0, 0}
		got := PRE2TransformDrawPoint(m, [3]float32{2, 2, 0})
		if !math.IsNaN(float64(got[0])) || !math.IsInf(float64(got[1]), 1) || got[2] != 0 {
			t.Fatal("R58有限绘制点中间溢出未保原IEEE", got)
		}
		m = classicIdentity48()
		m[9], m[10], m[11] = float32(math.Inf(1)), float32(math.Inf(-1)), math.Float32frombits(0x7fc12345)
		got = PRE2TransformDrawPoint(m, [3]float32{1, 2, 3})
		if !math.IsInf(float64(got[0]), 1) || !math.IsInf(float64(got[1]), -1) || !math.IsNaN(float64(got[2])) {
			t.Fatal("R58绘制点已有IEEE平移未传播", got)
		}
	})
	t.Run("direction_f32_and_ieee", func(t *testing.T) {
		m := ClassicMatrix48{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
		if got := PRE2TransformDirection(m, [3]float32{2, 3, 5}); got != ([3]float32{49, 59, 69}) {
			t.Fatal("R58绘制方向列距或w0错误", got)
		}
		m = classicIdentity48()
		m[0], m[3] = math.Float32frombits(0x3dcccccd), 1
		v := [3]float32{math.Float32frombits(0x4dc00000), math.Float32frombits(0xcc19999a), 0}
		if got := PRE2TransformDirection(m, v); got != ([3]float32{0, -40265320, 0}) {
			t.Fatal("R58绘制方向未先落乘积再消去", got)
		}
		m = ClassicMatrix48{math.MaxFloat32, math.MaxFloat32, 0, -math.MaxFloat32, 0, 0, 0, 0, 1, 0, 0, 0}
		got := PRE2TransformDirection(m, [3]float32{2, 2, 0})
		if !math.IsNaN(float64(got[0])) || !math.IsInf(float64(got[1]), 1) || got[2] != 0 {
			t.Fatal("R58有限方向中间溢出未保原IEEE", got)
		}
		m = classicIdentity48()
		m[9], m[10], m[11] = float32(math.Inf(1)), float32(math.Inf(-1)), math.Float32frombits(0x7fc12345)
		got = PRE2TransformDirection(m, [3]float32{1, 2, 3})
		if !math.IsNaN(float64(got[0])) || !math.IsNaN(float64(got[1])) || !math.IsNaN(float64(got[2])) {
			t.Fatal("R58 w0错误代数删除平移乘积", got)
		}
	})
}
