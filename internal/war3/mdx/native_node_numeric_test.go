package mdx

import (
	"math"
	"testing"
)

func TestGameNodeCurveFloatStorage(t *testing.T) {
	// 期望由二进制中点手算：上边先存s，Y／Z先存v，Z还先存right。
	for _, c := range []struct {
		name  string
		b, tb [3]float32
		t     float32
		upper bool
		want  [3]uint32
	}{
		{"lower_factor_and_yz_store", [3]float32{0x1p25, 0x1p25, 0x1p25}, [3]float32{0x1p25, 0x1p25, 0x1p25}, 0x1p-25, false, [3]uint32{0x33000000, 0, 0}},
		{"upper_factor_store", [3]float32{0x1p25, 0x1p25, 0x1p25}, [3]float32{0x1p25, 0x1p25, 0x1p25}, 0x1p-25, true, [3]uint32{}},
		{"z_right_store", [3]float32{1, 1, 1}, [3]float32{-0x1p-22, -0x1p-22, -0x1p-22}, .75, false, [3]uint32{0x3f400001, 0x3f400001, 0x3f400000}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := nodeCurveForDomain([3]float32{}, c.b, [3]float32{}, c.tb, c.t, c.upper, ClassicNodeGameArithmetic)
			for i, v := range got {
				if math.Float32bits(v) != c.want[i] {
					t.Fatalf("分量%d的f32存储不同：实际%08x，期望%08x", i, math.Float32bits(v), c.want[i])
				}
			}
		})
	}
}
