package cliff

import (
	"math"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

func TestR25MarkerRefreshGeometryAndTrace(t *testing.T) {
	for _, tc := range []struct {
		input      [4]int64
		clear, set [4]uint32
	}{
		{[4]int64{2, 3, 6, 7}, [4]uint32{11, 7, 29, 25}, [4]uint32{2, 1, 8, 7}},
		{[4]int64{0, 0, 1, 1}, [4]uint32{3, 3, 5, 5}, [4]uint32{0, 0, 2, 2}},
		{[4]int64{0, 0, 0, 0}, [4]uint32{}, [4]uint32{0, 0, 1, 1}},
		{[4]int64{15, 15, 16, 16}, [4]uint32{59, 59, 61, 61}, [4]uint32{14, 14, 16, 16}},
	} {
		r, e := NormalizeMarkerRefresh(16, 16, tc.input)
		if e != nil || r.ClearRawRect != tc.clear || r.SetSourceCellRect != tc.set {
			t.Fatal("独立row/col扩夹金值不符", r, tc, e)
		}
	}
	r, e := NormalizeMarkerRefresh(1, 1, [4]int64{0, 0, 1, 1})
	if e != nil || r.ClearRawRect != ([4]uint32{}) || r.SetSourceCellRect != ([4]uint32{0, 0, 1, 1}) {
		t.Fatal("空clear吞Set", r, e)
	}
	h, e := MarkerSetHalo([4]uint32{2, 3, 6, 7}, 2, 3)
	if e != nil || h != ([4]uint32{8, 12, 13, 17}) {
		t.Fatal("向Set外扩写", h, e)
	}
	h, e = MarkerSetHalo([4]uint32{2, 3, 6, 7}, 5, 6)
	if e != nil || h != ([4]uint32{19, 23, 24, 28}) {
		t.Fatal("末边halo错误", h, e)
	}
	if _, e = NormalizeMarkerRefresh(math.MaxUint32, 16, [4]int64{}); e == nil {
		t.Fatal("4倍尺寸溢出漏过")
	}
	if _, e = NormalizeMarkerRefresh(16, 16, [4]int64{math.MinInt64, 0, 1, 1}); e == nil {
		t.Fatal("signed扩边溢出漏过")
	}
	points := make([][7]byte, 289)
	for n := range points {
		points[n] = [7]byte{0, 32, 0, 32, 0, 7, 2}
	}
	limits := water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}
	n, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{25}, Width: 17, Height: 17, GroundCount: 1, DiskPoints: points, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	roots := []*water.NativePointView{n}
	for k := uint32(1); k < 70; k++ {
		old, e := n.Record(k)
		if e != nil {
			t.Fatal(e)
		}
		next := old
		next.Words[4] = k
		p, e := n.Apply([]water.NativePointWrite{{SourceSlot: k, TargetSlot: k, Before: old, After: next}}, limits)
		if e != nil {
			t.Fatal(e)
		}
		n = p.Next
		roots = append(roots, n)
	}
	if _, e = water.NativePointsOwnedBytes(roots[:65]); e == nil {
		t.Fatal("旧64门被泛抬")
	}
	owned, e := water.NativePointsOwnedManyBytes(roots, limits)
	if e != nil || owned == 0 {
		t.Fatal("真实70前缀被人为裁64", e)
	}
	duplicate := append(append([]*water.NativePointView(nil), roots...), roots[0], roots[69])
	same, e := water.NativePointsOwnedManyBytes(duplicate, limits)
	if e != nil || same != owned {
		t.Fatal("同指针重复收费", same, owned, e)
	}
	if _, e = water.NativePointsOwnedManyBytes(roots, water.NativePointLimits{MaxOwnedBytes: 8, MaxWorkSteps: 1 << 24}); e == nil {
		t.Fatal("目录首次分配前预算未拒绝")
	}
	if _, e = water.NativePointsOwnedManyBytes(roots, water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1}); e == nil {
		t.Fatal("显式工作界未拒绝")
	}
	old, _ := roots[0].Record(0)
	next := old
	next.Words[4] = 1
	changed, e := roots[0].Apply([]water.NativePointWrite{{SourceSlot: 0, TargetSlot: 0, Before: old, After: next}}, limits)
	if e != nil {
		t.Fatal(e)
	}
	back := old
	restored, e := changed.Next.Apply([]water.NativePointWrite{{SourceSlot: 0, TargetSlot: 0, Before: next, After: back}}, limits)
	if e != nil {
		t.Fatal(e)
	}
	three := []*water.NativePointView{roots[0], restored.Next}
	expected, e := water.NativePointsOwnedBytes(three)
	if e != nil {
		t.Fatal(e)
	}
	actual, e := water.NativePointsOwnedManyBytes(three, limits)
	single, _ := water.NativePointsOwnedManyBytes(three[:1], limits)
	if e != nil || actual != expected || actual <= single {
		t.Fatal("同内容异分配/共享页错误去重", actual, expected, single, e)
	}
}
