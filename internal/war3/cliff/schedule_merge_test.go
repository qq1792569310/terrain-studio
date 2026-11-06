package cliff

import (
	"math/rand"
	"reflect"
	"testing"
)

// 集合合并与原逐项appendUnique同结果：首次出现序、去重、容量增长（容量计入调度票据），追加列表原样拼接。
func TestScheduleSurfaceMergeMatchesAppendUnique(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	ids := func(n, span int) []ChunkID {
		v := make([]ChunkID, n)
		for i := range v {
			v[i] = ChunkID(rng.Intn(span))
		}
		return v
	}
	var want, got HeightPatch
	var m scheduleSurfaceMerge
	for round := 0; round < 40; round++ {
		src := HeightPatch{CopiedBytes: uint64(round), NativeVisits: ids(rng.Intn(30), 200), ReverseVisits: ids(rng.Intn(5), 20), Touched: ids(rng.Intn(10), 50), PointNormals: make([]PointNormalChange, rng.Intn(3)), DisplayDelta: make([]DisplayTile, rng.Intn(3))}
		for _, id := range ids(rng.Intn(400), 3000) {
			src.ChangedSurfaceCells = append(src.ChangedSurfaceCells, CellID(id))
		}
		want.CopiedBytes += src.CopiedBytes
		for _, id := range src.NativeVisits {
			want.NativeVisits = appendUnique(want.NativeVisits, id)
		}
		for _, id := range src.ReverseVisits {
			want.ReverseVisits = appendUnique(want.ReverseVisits, id)
		}
		for _, id := range src.Touched {
			want.Touched = appendUnique(want.Touched, id)
		}
		for _, id := range src.ChangedSurfaceCells {
			want.ChangedSurfaceCells = appendUnique(want.ChangedSurfaceCells, id)
		}
		want.PointNormals = append(want.PointNormals, src.PointNormals...)
		want.DisplayDelta = append(want.DisplayDelta, src.DisplayDelta...)
		m.merge(&got, src)
		if !reflect.DeepEqual(got, want) || cap(got.ChangedSurfaceCells) != cap(want.ChangedSurfaceCells) || cap(got.NativeVisits) != cap(want.NativeVisits) || cap(got.Touched) != cap(want.Touched) {
			t.Fatal("集合合并与逐项appendUnique不同", round)
		}
	}
}
