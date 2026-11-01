package mdx

import (
	"math"
	"testing"
)

// R88d守护（batch02 §5，A级）：sub_6F77C9D0在Game域给Billboarded（flags 8）组基：
// a1＝参考向量原样（含dz、不归一），a4＝(−a1y,a1x,0)只按xy归一，a5＝cross(a1,a4)。
// 期望按该式独立逐步落f32；参考向量取非单位且带俯仰，区分归一、z分量与叉积次序。
func TestR88dGameBillboardedBasisFollowsC9D0(t *testing.T) {
	direction := [3]float64{0.96, 0.72, 1.6}
	got, err := nativeNodeBillboard(nativeNodeIdentity(), 8, direction, ClassicNodeGameArithmetic)
	if err != nil {
		t.Fatal(err)
	}
	a1 := [3]float32{-float32(direction[0]), -float32(direction[1]), -float32(direction[2])}
	sum := float32(float32(float32(a1[1]*a1[1])+float32(a1[0]*a1[0])) + float32(0))
	inv := float32(1 / float32(math.Sqrt(float64(sum))))
	a4 := [3]float32{float32(-a1[1] * inv), float32(a1[0] * inv), 0}
	a5 := [3]float32{float32(-float32(a4[1] * a1[2])), float32(a1[2] * a4[0]), float32(float32(a4[1]*a1[0]) - float32(a1[1]*a4[0]))}
	for row := 0; row < 3; row++ {
		if got[row] != a1[row] || got[4+row] != a4[row] || got[8+row] != a5[row] {
			t.Fatal("Billboarded基不等于C9D0的a1／a4／cross(a1,a4)", row, got, a1, a4, a5)
		}
	}
	if got[10] == 1 || got[2] == a1[2]/2 {
		t.Fatal("第三轴应含dz随俯仰倾斜、首轴不应归一", got)
	}
}
