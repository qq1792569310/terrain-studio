package render

// 固定既存研究CRT的qsort控制流（来源SHA见独立合同），不调用Go稳定排序。
// 比较器允许原模型的相等返回-1；不得为满足现代sort接口把它改成0。
func nativeCRT(order []int, compare func(int, int) int) {
	cmp := func(a, b int) int { return compare(order[a], order[b]) }
	swap := func(a, b int) { order[a], order[b] = order[b], order[a] }
	var run func(int, int)
	run = func(lo, hi int) {
		for lo < hi {
			if hi-lo+1 <= 8 {
				for hi > lo {
					at := lo
					for i := lo + 1; i <= hi; i++ {
						if cmp(i, at) > 0 {
							at = i
						}
					}
					swap(at, hi)
					hi--
				}
				return
			}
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
			lowGuy, highGuy := lo, hi
			highBefore := hi
			for {
				stop := false
				if mid > lowGuy {
					for {
						lowGuy++
						if lowGuy >= mid {
							break
						}
						if cmp(lowGuy, mid) > 0 {
							stop = true
							break
						}
					}
				}
				if !stop {
					for {
						lowGuy++
						if lowGuy > hi || cmp(lowGuy, mid) > 0 {
							break
						}
					}
				}
				for {
					highBefore = highGuy
					highGuy--
					if highGuy <= mid || cmp(highGuy, mid) <= 0 {
						break
					}
				}
				if highGuy < lowGuy {
					break
				}
				swap(lowGuy, highGuy)
				if mid == highGuy {
					mid = lowGuy
				}
			}
			left := highBefore
			if mid < left {
				for {
					left--
					if left <= mid || cmp(left, mid) != 0 {
						break
					}
				}
			}
			if left <= mid {
				for {
					left--
					if left <= lo || cmp(left, mid) != 0 {
						break
					}
				}
			}
			if left-lo < hi-lowGuy {
				if lo < left {
					run(lo, left)
				}
				lo = lowGuy
			} else {
				if lowGuy < hi {
					run(lowGuy, hi)
				}
				hi = left
			}
		}
	}
	if len(order) > 1 {
		run(0, len(order)-1)
	}
}
