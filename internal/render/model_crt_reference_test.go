package render

import (
	"math"
	"reflect"
	"testing"
)

// 固定CRT qsort原文SHA1acb6caa625c90f7a51e4b80ab0b0ae9751efc40f1045b9262e1037adaf335b6。
// 该独立参考保原显式栈和整数槽，不调用生产CRT/compare20/compare24。
func referenceCRT(items []int, compare func(int, int) int) {
	if len(items) < 2 {
		return
	}
	type span struct{ lo, hi int }
	stack := []span{{0, len(items) - 1}}
	cmp := func(i, j int) int { return compare(items[i], items[j]) }
	swap := func(i, j int) { items[i], items[j] = items[j], items[i] }
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		lo, hi := s.lo, s.hi
		for hi-lo+1 > 8 {
			mid := lo + (hi-lo+1)/2
			if cmp(lo, mid) > 0 {
				swap(lo, mid)
			}
			if cmp(lo, hi) > 0 {
				swap(lo, hi)
			}
			if cmp(mid, hi) > 0 {
				swap(mid, hi)
			}
			low, high := lo, hi
			before := hi
			for {
				jump := false
				if mid > low {
					for {
						low++
						if low >= mid {
							break
						}
						if cmp(low, mid) > 0 {
							jump = true
							break
						}
					}
				}
				if !jump {
					for {
						low++
						if low > hi || cmp(low, mid) > 0 {
							break
						}
					}
				}
				for {
					before = high
					high--
					if high <= mid || cmp(high, mid) <= 0 {
						break
					}
				}
				if high < low {
					break
				}
				swap(low, high)
				if mid == high {
					mid = low
				}
			}
			end := before
			finished := false
			if mid < end {
				for {
					end--
					if end <= mid {
						break
					}
					if cmp(end, mid) != 0 {
						finished = true
						break
					}
				}
			}
			if !finished {
				for {
					end--
					if end <= lo || cmp(end, mid) != 0 {
						break
					}
				}
			}
			if end-lo < hi-low {
				if low < hi {
					stack = append(stack, span{low, hi})
				}
				hi = end
			} else {
				if lo < end {
					stack = append(stack, span{lo, end})
				}
				lo = low
			}
		}
		for hi > lo {
			maxAt := lo
			for p := lo + 1; p <= hi; p++ {
				if cmp(p, maxAt) > 0 {
					maxAt = p
				}
			}
			swap(maxAt, hi)
			hi--
		}
	}
}
func TestR3RendererCRTFullFixedAlgorithm(t *testing.T) {
	for _, n := range []int{0, 1, 2, 8, 9, 17, 64, 257, 10000} {
		for _, kind := range []string{"equal-minus-one", "repeat", "reverse", "signed-priority-distance"} {
			values := make([][3]int, n)
			for i := range values {
				switch kind {
				case "repeat":
					values[i] = [3]int{i % 7, (i * 17) % 3, i}
				case "reverse":
					values[i] = [3]int{n - i, 0, i}
				case "signed-priority-distance":
					values[i] = [3]int{i%5 - 3, int(math.Float32bits(float32(i % 11))), i}
				}
			}
			cmp := func(a, b int) int {
				if values[a][0] < values[b][0] {
					return -1
				}
				if values[a][0] > values[b][0] {
					return 1
				}
				if values[a][1] < values[b][1] {
					return -1
				}
				if values[a][1] > values[b][1] {
					return 1
				}
				return -1
			}
			got, want := make([]int, n), make([]int, n)
			for i := range got {
				got[i] = i
				want[i] = i
			}
			nativeCRT(got, cmp)
			referenceCRT(want, cmp)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("固定CRT完整输出不同 n=%d kind=%s got=%v want=%v", n, kind, got, want)
			}
		}
	}
}
