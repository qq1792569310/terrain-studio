package w3e

import (
	"bytes"
	"testing"
)

func resizeFixture() *Terrain {
	t := &Terrain{Version: 11, MainTileset: 'L', Width: 3, Height: 3, CenterX: -256, CenterY: -256, Points: make([]byte, 9*TPBytes)}
	for i := 0; i < 9; i++ {
		p := t.Points[i*TPBytes:]
		p[0], p[1], p[4], p[5], p[6] = byte(i), 0x20, RampFlag|byte(i%4), byte(i), 0x22
	}
	return t
}

func TestResizeClampsCornersAndMovesOrigin(t *testing.T) {
	src := resizeFixture()
	out := src.Resize(1, 0, 0, 2)
	if out.Width != 4 || out.Height != 5 || out.CenterX != -384 || out.CenterY != -256 || len(out.Points) != 20*TPBytes {
		t.Fatalf("尺寸或原点错误：%dx%d %v,%v", out.Width, out.Height, out.CenterX, out.CenterY)
	}
	// 旧角点平移后七字节原样保留，含坡道位。
	if !bytes.Equal(out.GetTP(1, 0), src.GetTP(0, 0)) || !bytes.Equal(out.GetTP(3, 2), src.GetTP(2, 2)) {
		t.Fatal("旧角点未按左边增量平移")
	}
	// 新角点复制最近旧角点，只清坡道位。
	want := append([]byte(nil), src.GetTP(2, 2)...)
	want[4] &^= RampFlag
	if !bytes.Equal(out.GetTP(3, 4), want) || out.GetTP(0, 1)[4]&RampFlag != 0 || out.GetTP(0, 1)[0] != src.GetTP(0, 1)[0] {
		t.Fatal("新角点没有钳取复制或保留了坡道")
	}
	shrunk := out.Resize(-1, 0, 0, -2)
	if shrunk.CenterX != src.CenterX || !bytes.Equal(shrunk.Points, src.Points) {
		t.Fatal("扩后再缩不能还原旧角点")
	}
}

func TestSetMapEdgesIncludesRightTopCorner(t *testing.T) {
	src := resizeFixture().Resize(2, 2, 2, 2) // 7x7
	src.SetMapEdges(1, 1, 0, 2)
	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			edge := x < 6 && y < 6 && (x < 1 || x >= 5 || y >= 4)
			if IsBoundary(src.GetTP(x, y)) != edge {
				t.Fatalf("角点(%d,%d)边缘位=%t", x, y, !edge)
			}
		}
	}
	src.SetMapEdges(0, 0, 0, 0)
	for i := 0; i < 49; i++ {
		if IsBoundary(src.Points[i*TPBytes:]) {
			t.Fatal("零补边仍留边缘位")
		}
	}
}
