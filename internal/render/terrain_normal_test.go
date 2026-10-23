package render

import (
	"encoding/binary"
	"math"
	"testing"

	"kaijuengine.com/rendering"
)

// 独立冻结571CE0/608800普通分支，用显式邻点向量叉积表达，不调用新normal/height/point。
// 保留完整叉积的零乘项；IEEE符号零不能用代数化简或比较时归零抹去。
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
					t.Fatalf("坐标(%d,%d)分量%d got=%v(%08x) want=%v(%08x)", x, y, j, got, math.Float32bits(got[j]), want, math.Float32bits(want[j]))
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
	// packed的col510=32512、col512=-32768，差为-65280；平面法线随原叉积翻转，不能写死256。
	fold := testScene(513)
	fold.Terrain.Height = 3
	fold.Terrain.Points = fold.Terrain.Points[:1539]
	fold.Terrain.Center = [2]float32{-32768, -32768}
	ft, err := newTerrain(fold.Terrain, fold.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if n := ft.normal(511, 1, nil); n[1] != -1 || n[0] != 0 || n[2] != 0 {
		t.Fatal("折返跨度未消费packed邻点", n)
	}
}

func TestTerrainKKWENormalSignedZeroInstructionOrder(t *testing.T) {
	// 字面期望直接来自571EEE/571F04乘+0和571EFF/571F10相减的IEEE语义。
	// 两项负坡分别给另一零分量保留负号，避免把修复退化为全量canonicalize(+0)。
	for _, tc := range []struct {
		name           string
		sx, sy         int
		checkX, checkZ bool
		xBits, zBits   uint32
	}{
		{name: "平面", checkX: true, checkZ: true},
		{name: "正X坡", sx: 1, checkZ: true},
		{name: "负X坡", sx: -1, checkZ: true, zBits: 0x80000000},
		{name: "正Y坡", sy: 1, checkX: true},
		{name: "负Y坡", sy: -1, checkX: true, xBits: 0x80000000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testScene(5)
			for y := 0; y < 5; y++ {
				for x := 0; x < 5; x++ {
					binary.LittleEndian.PutUint16(s.Terrain.Points[y*5+x][:2], uint16(8192+tc.sx*x*16+tc.sy*y*16))
				}
			}
			td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
			if err != nil {
				t.Fatal(err)
			}
			got := td.normal(2, 2, nil)
			if tc.checkX && math.Float32bits(got[0]) != tc.xBits || tc.checkZ && math.Float32bits(got[2]) != tc.zBits {
				t.Fatalf("原运算的零符号不符：gotX=%08x gotZ=%08x wantX=%08x wantZ=%08x", math.Float32bits(got[0]), math.Float32bits(got[2]), tc.xBits, tc.zBits)
			}
			for _, at := range [][2]int{{0, 0}, {0, 4}, {4, 0}, {4, 4}} {
				corner := td.normal(at[0], at[1], nil)
				if math.Float32bits(corner[0]) != 0 || math.Float32bits(corner[1]) != 0x3f800000 || math.Float32bits(corner[2]) != 0 {
					t.Fatalf("缺邻初值的原角点应为正零/up/正零：at=%v got=%v", at, corner)
				}
			}
		})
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
