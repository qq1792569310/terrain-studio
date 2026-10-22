package render

import (
	"encoding/binary"
	"math"
	"testing"

	"kaijuengine.com/rendering"
)

// 独立冻结571CE0/608800普通分支，用显式邻点向量叉积表达，不调用新normal/height/point。
// 来源样本78b857…1789a，642B原函数6c0e86…4afeb，normal-kernel/normal-ready-r0.json。
func reference571CE0(p [][7]byte, w, h, x, y int) [3]float32 {
	a, b := [3]float64{1, 0, 0}, [3]float64{0, 1, 0}
	height := func(i int) float64 { return float64(binary.LittleEndian.Uint16(p[i][:2])&16383)/4 - 2048 }
	if uint(x-1) < uint(w) && uint(x+1) < uint(w) {
		a = [3]float64{256, 0, height(y*w+x+1) - height(y*w+x-1)}
	}
	if uint(y-1) < uint(h) && uint(y+1) < uint(h) {
		b = [3]float64{0, 256, height((y+1)*w+x) - height((y-1)*w+x)}
	}
	n := [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
	length := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
	inv := float32(1 / length)
	return [3]float32{float32(n[0] / length), float32(n[2]) * inv, float32(n[1]) * inv}
}

func TestTerrainKKWENormalKernelAndEdges(t *testing.T) {
	s := testScene(11)
	for y := 0; y < 11; y++ {
		for x := 0; x < 11; x++ {
			i := y*11 + x
			binary.LittleEndian.PutUint16(s.Terrain.Points[i][:2], uint16(8192+x*x*9+y*31))
			s.Terrain.Points[i][6] = byte((x + y) % 5)
		}
	}
	td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 11; y++ {
		for x := 0; x < 11; x++ {
			got := td.normal(x, y, nil)
			want := reference571CE0(s.Terrain.Points, 11, 11, x, y)
			for j := range want {
				if math.Float32bits(got[j]) != math.Float32bits(want[j]) {
					t.Fatalf("坐标(%d,%d)分量%d got=%v want=%v", x, y, j, got, want)
				}
			}
		}
	}
	for _, p := range [][2]int{{0, 0}, {0, 10}, {10, 0}, {10, 10}} {
		if got := td.normal(p[0], p[1], nil); got != ([3]float32{0, 1, 0}) {
			t.Fatal("角点发生单边差分", p, got)
		}
	}
	if td.normal(0, 5, nil)[0] != 0 || td.normal(5, 0, nil)[2] != 0 {
		t.Fatal("边沿丢失同轴缺邻闸门")
	}
}

func TestTerrainHeightClosureRejectsUnsupportedDomains(t *testing.T) {
	s := testScene(9)
	td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	before := s.Terrain.Points[40]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8704)
	for _, flag := range []byte{0x10, 0x20, 0x40} {
		td.source.Points[41][4] = flag
		if _, _, err = td.planHeight([]TerrainPointChange{{Index: 40, Before: before, After: after}}); err == nil {
			t.Fatal("复杂消费者借普通高度路径通过", flag)
		}
	}
	td.source.Points[41][4] = 0
	td.source.Points[41][6] = 3
	if _, _, err = td.planHeight([]TerrainPointChange{{Index: 40, Before: before, After: after}}); err == nil {
		t.Fatal("跨cliff层的候选被接纳")
	}
}
