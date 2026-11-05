package app

import (
	"runtime"
	"sync"

	"terrainstudiokaijuv3/internal/render"
)

// 帧内逐实例并行的下标槽：只活在单次prepare调用内，结果在返回前已串行写入新目录map；
// 放回池前清空本次用过的槽，池内槽恒为零值，不跨帧保留任何实例状态，只省每帧重新分配。
type frameScratch struct {
	ids       []render.ObjectID
	states    []scalarObjectState
	observed  []ScalarObservation
	published []bool
}

var frameScratchPool = sync.Pool{New: func() any { return new(frameScratch) }}

func takeFrameScratch() *frameScratch { return frameScratchPool.Get().(*frameScratch) }

func (s *frameScratch) release() {
	clear(s.states)
	clear(s.observed)
	clear(s.published)
	s.ids, s.states, s.observed, s.published = s.ids[:0], s.states[:0], s.observed[:0], s.published[:0]
	frameScratchPool.Put(s)
}

func frameSlots[T any](slots []T, n int) []T {
	if cap(slots) < n {
		return make([]T, n)
	}
	return slots[:n]
}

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
