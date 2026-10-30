package weather

import (
	"math"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
)

func TestR71WeatherProfile(t *testing.T) {
	oracle := readMath(t)
	if len(oracle.Appearances) != 9 {
		t.Fatal("原九外观例缺失")
	}
	for i, tc := range oracle.Appearances {
		d := tc.Definition
		d.ID = "RAzz"
		d.Rows, d.Columns = 2, 4
		p, err := Compile(1, d)
		if err != nil {
			t.Fatal(i, err)
		}
		sample, err := mdx.SamplePRE2Stage(p.stages[tc.Phase], tc.Age)
		if err != nil {
			t.Fatal(i, err)
		}
		want := uint32(tc.RGBABytes[3])<<24 | uint32(tc.RGBABytes[0])<<16 | uint32(tc.RGBABytes[1])<<8 | uint32(tc.RGBABytes[2])
		if sample.PackedARGB != want || sample.HeadCell != tc.HeadFrame || sample.TailCell != tc.TailFrame {
			t.Fatalf("原外观%d色／帧不符 %+v", i, sample)
		}
		closeFloat(t, "外观scale", sample.Scale, tc.Scale, 0)
	}
	d := testDefinition("SN71")
	d.Angles = [2]float32{90, -90}
	d.Latitude, d.Longitude = 180, 360
	p, err := Compile(8, d)
	if err != nil {
		t.Fatal(err)
	}
	info := p.Info()
	if info.ProfileID != 8 || info.Category != 1 || info.MaterialConfig != 11 || info.SamplerFlags != 14 || info.FilterMode != d.FilterMode || p.latitude != radians(180) {
		t.Fatal("真实材质／角度源丢失", info)
	}
	info.Definition.Scale[0] = 999
	if p.Info().Definition.Scale[0] == 999 {
		t.Fatal("Info泄漏可写定义")
	}
	for _, middle := range []float32{0, 1} {
		d.MidTime = middle
		p, err := Compile(1, d)
		if err != nil {
			t.Fatal("合法零阶段被拒绝", err)
		}
		at := 0
		if middle == 1 {
			at = 1
		}
		if !math.IsInf(float64(math.Float32frombits(p.stages[at].Words[9])), 1) {
			t.Fatal("零阶段倒数未保IEEE")
		}
	}
	for mode, want := range []uint32{2, 3, 4, 5, 1, 0} {
		d.AlphaMode = mode
		d.FilterMode = want
		p, err := Compile(1, d)
		if err != nil || p.Info().FilterMode != want {
			t.Fatal("filter丢失", mode, err)
		}
	}
	for _, headTail := range [][2]bool{{true, false}, {false, true}, {true, true}, {false, false}} {
		d.Head, d.Tail = headTail[0], headTail[1]
		p, err := Compile(1, d)
		if err != nil || p.Info().Head != headTail[0] || p.Info().Tail != headTail[1] {
			t.Fatal("合法头尾组合被改写", err)
		}
	}
}
