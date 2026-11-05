package sceneimport

import (
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

// 冻结样本：刷刷刷原图DOO slot6019（D041）原记录与Game运行时同一实例世界矩阵，
// 均见work45附篇十§3.2与evidence/rpm/doo_special_out.txt；矩阵按原打印4位小数取值。
func TestSceneImportPlacementScalesAlongWorldAxesAfterRotation(t *testing.T) {
	p := editdoc.Placement{Position: [3]float32{5049.65185546875, -9978.955078125, 118}, Scale: [3]float32{3.5, 13, 15.423100471496582}, RuntimeAngle: 1.5707964897155762}
	o := ObjectFor(p, Profile{DefinitionScale: 4})
	// Game行向量（War3 Z-up）：局部X、局部Y、局部Z的像与平移；Kaiju为P*W*P，列与分量均按(x,z,y)换轴。
	game := [4][3]float64{{0, 52, 0}, {-14, 0, 0}, {0, 0, 61.6924}, {5049.6519, -9978.9551, 118}}
	for column, row := range [4]int{0, 2, 1, 3} {
		want := [3]float64{game[row][0], game[row][2], game[row][1]}
		for axis, value := range want {
			if got := float64(o.World[column*4+axis]); math.Abs(got-value) > 1e-3 {
				t.Fatalf("摆放世界矩阵列%d轴%d=%v，Game实测为%v；缩放应在旋转后沿世界轴施加", column, axis, got, value)
			}
		}
	}
}
