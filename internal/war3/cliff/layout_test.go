package cliff

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"testing"
)

func TestR6PackedGridWriterReference(t *testing.T) {
	var fixture struct {
		Writer []struct {
			Width  uint32
			Origin Vec2
			Point  PointID
			XY     Vec2
		}
	}
	b, e := os.ReadFile("testdata/native-reference-r0.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &fixture); e != nil {
		t.Fatal(e)
	}
	for _, c := range fixture.Writer {
		l, e := CompileLayout(GridInput{c.Width, 514, c.Origin})
		if e != nil {
			t.Fatal(e)
		}
		got, e := l.PointXY(c.Point)
		if e != nil || got != c.XY {
			t.Fatalf("固定writer got=%v err=%v want=%v", got, e, c.XY)
		}
	}
	for _, origin := range []Vec2{{.25, -.25}, {-32896.5, -32900}, {123.75, -47.5}, {-32768, -32768}} {
		l, e := CompileLayout(GridInput{1025, 258, origin})
		if e != nil {
			t.Fatal(e)
		}
		for _, id := range []PointID{0, 1, 511, 512, 1024, 262143, 262144, 264449} {
			got, e := l.PointXY(id)
			if e != nil {
				t.Fatal(e)
			}
			if want := rpointXY(1025, origin, id); got != want {
				t.Fatalf("writer id%d %v != %v", id, got, want)
			}
		}
	}
	// Y没有先mask；Y=-1使OR高位污染X，反证先各自9位截断的伪writer。
	l, e := CompileLayout(GridInput{3, 3, Vec2{0, -32896}})
	if e != nil {
		t.Fatal(e)
	}
	xy, _ := l.PointXY(0)
	if xy != (Vec2{32640, 32640}) {
		t.Fatal(xy)
	}
	large, e := CompileLayout(GridInput{1025, 258, Vec2{-32768, -32768}})
	if e != nil {
		t.Fatal(e)
	}
	s, e := large.NativeCell(Vec2{-32384, 0})
	if e != nil {
		t.Fatal(e)
	}
	if s.SelectedActualPoint != 262403 || s.ReturnedID18 != 259 || s.AliasOriginPoint != 259 {
		t.Fatal(s)
	}
	if _, e = CompileLayout(GridInput{2, 2, Vec2{math.MaxFloat32, 0}}); e == nil {
		t.Fatal("_ftol溢出未拒")
	}
	if _, e = large.PointXY(PointID(1025 * 258)); e == nil {
		t.Fatal("越界未拒")
	}
}

func TestR104ObjectCellBoundaryQuantization(t *testing.T) {
	// 九组期望由R104计划事前冻结；负边界保减64后的f32落点不对称。
	cases := []struct {
		name                     string
		origin, native, position Vec2
		want                     [2]int16
	}{
		{name: "微负仍在零格", position: Vec2{0, -math.SmallestNonzeroFloat32}, want: [2]int16{0, 0}},
		{name: "正向半单位边界", position: Vec2{math.Float32frombits(0x42feffff), 127.5}, want: [2]int16{0, 1}},
		{name: "负向相邻字不对称", position: Vec2{math.Float32frombits(0xc2feffff), math.Float32frombits(0xc2fefffe)}, want: [2]int16{-1, 0}},
		{name: "正负完整网格", position: Vec2{128, -128}, want: [2]int16{1, -1}},
		{name: "非对齐作者原点", origin: Vec2{-1000.25, -513.75}, native: Vec2{-1024, -640}, position: Vec2{-1024, -640}, want: [2]int16{0, 0}},
		{name: "非对齐半单位边界", origin: Vec2{-1000.25, -513.75}, native: Vec2{-1024, -640}, position: Vec2{-896.5, -512.5}, want: [2]int16{1, 1}},
		{name: "两端原点", origin: Vec2{32640, -32768}, native: Vec2{32640, -32768}, position: Vec2{32767.5, -32640.5}, want: [2]int16{1, 1}},
		{name: "短字位提取回绕", position: Vec2{4194176, 4194304}, want: [2]int16{32767, 0}},
		{name: "最大有限坐标", position: Vec2{math.MaxFloat32, -math.MaxFloat32}, want: [2]int16{32767, -32767}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			layout, err := CompileLayout(GridInput{Width: 2, Height: 2, AuthorOrigin: c.origin})
			if err != nil {
				t.Fatal(err)
			}
			if got := layout.NativeOrigin(); got != c.native {
				t.Fatalf("原生原点=%v，期望=%v", got, c.native)
			}
			if got, err := layout.ObjectCell(c.position); err != nil || got != c.want {
				t.Fatalf("坐标=%v，格=%v，错误=%v，期望=%v", c.position, got, err, c.want)
			}
		})
	}
	t.Run("非有限输入保原部分结果", func(t *testing.T) {
		layout, err := CompileLayout(GridInput{Width: 2, Height: 2})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			position Vec2
			want     [2]int16
		}{
			{Vec2{float32(math.NaN()), 127.5}, [2]int16{0, 0}},
			{Vec2{127.5, float32(math.Inf(1))}, [2]int16{1, 0}},
			{Vec2{127.5, float32(math.Inf(-1))}, [2]int16{1, 0}},
		} {
			got, err := layout.ObjectCell(c.position)
			var typed *Error
			if got != c.want || !errors.As(err, &typed) || typed.Code != InvalidInput || typed.Stage != "objectCell" {
				t.Fatalf("非有限坐标=%v，部分结果=%v，错误=%v，期望=%v及原输入错误", c.position, got, err, c.want)
			}
		}
	})
}

var r104ObjectCellBenchResult [2]int16

func BenchmarkR104ObjectCell(b *testing.B) {
	layout, err := CompileLayout(GridInput{Width: 2, Height: 2, AuthorOrigin: Vec2{-1000.25, -513.75}})
	if err != nil {
		b.Fatal(err)
	}
	positions := [8]Vec2{{-1024, -640}, {-1000.25, -513.75}, {-896.5, -512.5}, {-896.50006, -512.50006}, {0, 0}, {128, -128}, {32640, -32768}, {1024, 2048}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cell, err := layout.ObjectCell(positions[i&7])
		if err != nil {
			b.Fatal(err)
		}
		r104ObjectCellBenchResult = cell
	}
}
