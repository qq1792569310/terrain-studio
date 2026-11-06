package app

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// 单槽复用：只活在一次调用内，放回前由调用方清空。
type reuseSlot[T any] struct{ p atomic.Pointer[T] }

func (r *reuseSlot[T]) take(fresh func() T) *T {
	if p := r.p.Swap(nil); p != nil {
		return p
	}
	v := fresh()
	return &v
}

func (r *reuseSlot[T]) put(p *T) { r.p.Store(p) }

// 帧内逐实例准备彼此独立：按连续区段分给少量goroutine，结果写回调用方按下标预分配的槽，
// 合并仍由调用方串行完成。实例少时直接串行。区段按下标升序，返回首个出错区段的错误即下标最小者，与串行首错一致。
// 至多4路：实测8路与4路稳态FPS相同，但8路使同时运行的编辑worker（StampBrush/维护）CPU时间多约30%。
func parallelFrameRange(n int, work func(i int) error) error {
	workers := min(runtime.GOMAXPROCS(0), 4, n/32)
	if workers <= 1 {
		for i := 0; i < n; i++ {
			if err := work(i); err != nil {
				return err
			}
		}
		return nil
	}
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w * n / workers; i < (w+1)*n/workers; i++ {
				if err := work(i); err != nil {
					errs[w] = err
					return
				}
			}
		}(w)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
