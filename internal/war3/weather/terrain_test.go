package weather

import (
	"fmt"
	"reflect"
	"testing"
)

func TestR71WeatherTerrain(t *testing.T) {
	oracle := readMath(t)
	if len(oracle.Matrices) != 12 || len(oracle.Regions) != 7 {
		t.Fatal("缺原矩阵／分格例")
	}
	for i, tc := range oracle.Matrices {
		d := testDefinition("RA71")
		d.Height = tc.Altitude
		p, err := Compile(1, d)
		if err != nil {
			t.Fatal(err)
		}
		p.angles = tc.Angles
		m, w, l := emitterTransform(tc.Rect, 0, p)
		if w != tc.Width || l != tc.Length {
			t.Fatal("原宽／长交换", i)
		}
		for at := range m {
			closeFloat(t, fmt.Sprintf("矩阵%d 字%d", i, at), m[at], tc.Matrix[at], 2)
		}
	}
	for i, tc := range oracle.Regions {
		s, err := New(Scope{Stamp: Stamp{DocID: "region-oracle"}, Bounds: tc.MapBounds, NativeOrigin: [2]float32{tc.MapBounds[0], tc.MapBounds[1]}, MaxU: 12, MaxV: 12, Heights: testHeights{}}, 0)
		if err != nil {
			t.Fatal(err)
		}
		// 旧producer把canonical[left,bottom,right,top]写成R+24的[bottom,left,top,right]。
		// 这里只适配已封夹具的输入表示，产品RectNative仍是原四槽。
		nativeRect := RectNative{tc.Rect[1], tc.Rect[0], tc.Rect[3], tc.Rect[2]}
		_, ids, err := s.covered(nativeRect)
		if err != nil || !reflect.DeepEqual(ids, tc.Indices) || s.n1 != tc.GridWidth || s.n0 != tc.GridHeight {
			t.Fatal("闭区间／原格序不符", i, ids, err)
		}
	}
	s := testSystem(t)
	d := testDefinition("RA71")
	p, _ := Compile(1, d)
	r := testAdd(t, s, p, RectNative{-511, -511, -1, -1}, 0)
	testHost(t, s, true, nil)
	testCall(t, s, NativeCall{Kind: Enable, Handle: r.Handle, Enabled: true})
	dt := float32(.125)
	testHost(t, s, true, &dt)
	old := s.Clone()
	z := make([]float32, 81)
	z[20] = 25
	after := testHeights{width: 9, values: z}
	stamp := testStamp(s)
	stamp.TerrainOrder++
	delta, err := s.RebaseTerrain(stamp, after, []uint32{20})
	if err != nil || !reflect.DeepEqual(delta.Grids, []GridID{0}) || len(delta.Changed) != 1 || s.grids[0].mean != 1 || s.grids[0].emitters[0].transform[11] != 257 {
		t.Fatal("局部真视觉高度均值／轴不符", delta, err)
	}
	a, b := s.grids[0].emitters[0], old.grids[0].emitters[0]
	if !reflect.DeepEqual(a.particles, b.particles) || a.random != b.random || a.published != b.published || a.carry != b.carry {
		t.Fatal("重基重写world粒子／发布点／随机")
	}
	for _, id := range []GridID{1, 2, 3, 4, 5, 6, 7, 8} {
		if s.grids[id].mean != old.grids[id].mean {
			t.Fatal("无关格被改", id)
		}
	}
	// 共边点(u=4,v=4)属于四格；最大端点属于原包含边界格及其前格。
	z[40] = 100
	delta, err = s.RebaseTerrain(testStamp(s), after, []uint32{40})
	if err != nil || !reflect.DeepEqual(delta.Grids, []GridID{0, 1, 3, 4}) {
		t.Fatal("共边漏依赖", delta.Grids, err)
	}
	z[80] = 100
	delta, err = s.RebaseTerrain(testStamp(s), after, []uint32{80})
	if err != nil || !reflect.DeepEqual(delta.Grids, []GridID{4, 5, 7, 8}) {
		t.Fatal("最大边界漏依赖", delta.Grids, err)
	}
	checkpoint := s.Clone()
	if _, err = s.RebaseTerrain(testStamp(s), testHeights{fail: true}, []uint32{20}); err == nil || !reflect.DeepEqual(s, checkpoint) {
		t.Fatal("坏高度部分提交")
	}
	// 轴身份直接来自Q1/U、Q0/V；非对称高度防止把列和行凭直觉交换。
	values := make([]float32, 81)
	for v := 0; v < 9; v++ {
		for u := 0; u < 9; u++ {
			values[u+v*9] = float32(u + 10*v)
		}
	}
	mean, err := meanHeight(testHeights{width: 9, values: values}, 0, 4, 4, 8)
	if err != nil || mean != 62 {
		t.Fatal("原row-major高度轴不符", mean, err)
	}
}
