package sceneimport

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// HeightPointsAllowed 是全图高度工具的逐点笔刷门：与笔刷高度准入同一静态资格（heightAllowed、
// 水域高度消费者与完整高度依赖闭包）。整组闭包放行即全放行，否则二分到单点，不整笔拒绝。
// 岸浪等运行期资格仍由整笔最终政策核对。
func (h *PolicyHolder) HeightPointsAllowed(points []cliff.PointID) ([]bool, error) {
	m := h.value.Load()
	if m == nil {
		return nil, fmt.Errorf("%w：资源能力尚未准备", editdoc.ErrUnsupported)
	}
	out := make([]bool, len(points))
	var split func(lo, hi int)
	split = func(lo, hi int) {
		if m.checkHeightClosure(points[lo:hi]) == nil {
			for i := lo; i < hi; i++ {
				out[i] = true
			}
			return
		}
		if hi-lo > 1 {
			mid := (lo + hi) / 2
			split(lo, mid)
			split(mid, hi)
		}
	}
	if len(points) != 0 {
		split(0, len(points))
	}
	return out, nil
}
