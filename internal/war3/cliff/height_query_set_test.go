package cliff

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestHeightDependencyDenseSetsAndOrdering(t *testing.T) {
	t.Run("surface", func(t *testing.T) {
		const width = 17
		layout, flat := rsnapshot(t, width, width, Vec2{})
		surface, err := CompileSurface(SurfaceInput{layout, flat, []FourCC{{'L', 'd', 'r', 't'}}, rlimits()})
		if err != nil {
			t.Fatal(err)
		}
		deps := surface.HeightDependencies()

		// 右下角先访块15，中心及东邻再访中心四块。法线点取两组块的全域，
		// 地表取邻格。中心四块的9×9法线点各外扩四点，资格已覆盖全图。
		native := []ChunkID{15, 5, 6, 9, 10}
		want := HeightClosure{NativeVisits: native, Execution: slices.Clone(native)}
		for y := range width {
			for x := range width {
				p := PointID(y*width + x)
				want.QualificationPoints = append(want.QualificationPoints, p)
				if (x >= 4 && x <= 12 && y >= 4 && y <= 12) || (x >= 12 && y >= 12) {
					want.PointNormalWrites = append(want.PointNormalWrites, p)
				}
			}
		}
		for y := range width - 1 {
			for x := range width - 1 {
				c := CellID(y*(width-1) + x)
				want.QualificationCells = append(want.QualificationCells, c)
				if (x >= 3 && x <= 12 && y >= 3 && y <= 12) || (x >= 11 && y >= 11) {
					want.SurfaceCells = append(want.SurfaceCells, c)
				}
			}
		}
		for id := range 16 {
			want.QualificationChunks = append(want.QualificationChunks, ChunkID(id))
		}
		got, err := deps.Query([]PointID{288, 144, 145})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("高度闭包或执行顺序不符，得到 %+v，期望 %+v，错误 %v", got, want, err)
		}
		next, err := deps.Query([]PointID{0})
		if err != nil || !reflect.DeepEqual(next.NativeVisits, []ChunkID{0}) {
			t.Fatalf("左上角查询失败，原序 %v，错误 %v", next.NativeVisits, err)
		}
		next.NativeVisits[0] = 1
		if !reflect.DeepEqual(next.Execution, []ChunkID{0}) || !reflect.DeepEqual(got, want) {
			t.Fatal("后次查询或修改其原序覆盖了已返回的闭包")
		}

		for _, ordered := range [][]PointID{{144, 144}, {144, width * width}} {
			invalid, err := deps.Query(ordered)
			var typed *Error
			if !reflect.DeepEqual(invalid, HeightClosure{}) || !errors.As(err, &typed) || typed.Code != InvalidInput || typed.Stage != "dependencies" {
				t.Fatalf("无效输入 %v 的闭包为 %+v，错误 %v", ordered, invalid, err)
			}
		}
		for _, ordered := range [][]PointID{nil, {}} {
			empty, err := deps.Query(ordered)
			if err != nil || !reflect.DeepEqual(empty, HeightClosure{}) {
				t.Fatalf("空输入闭包应全部为 nil，得到 %+v，错误 %v", empty, err)
			}
		}
	})

	t.Run("wordBoundaries", func(t *testing.T) {
		set := newHeightQuerySet[PointID](130)
		set.add(0)
		set.addRange(2, 4)
		set.addRange(62, 65)
		set.addRange(64, 67)
		set.addRange(126, 129)
		want := []PointID{0, 2, 3, 4, 62, 63, 64, 65, 66, 67, 126, 127, 128, 129}
		if got := set.ids(); !slices.Equal(got, want) {
			t.Fatalf("闭区间并集不符，得到 %v，期望 %v", got, want)
		}
	})
}
