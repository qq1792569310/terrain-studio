package app

import (
	"runtime"
	"sync"
	"sync/atomic"

	"terrainstudiokaijuv3/internal/render"
)

// 帧内逐实例并行的下标槽：只活在单次prepare调用内，结果在返回前已串行写入新目录map；
// 放回前清空本次用过的槽，存放的槽恒为零值，不跨帧保留任何实例状态，只省每帧重新分配。
// 单槽而非sync.Pool：Pool放回的对象在本P私有位，owner线程换P后取不到，实测仍每帧新建。
// 并发调用者取到空槽时自建一份，互不共享。
type frameScratch struct {
	ids       []render.ObjectID
	states    []scalarObjectState
	observed  []ScalarObservation
	published []bool
}

var frameScratchSlot atomic.Pointer[frameScratch]

func takeFrameScratch() *frameScratch {
	if s := frameScratchSlot.Swap(nil); s != nil {
		return s
	}
	return new(frameScratch)
}

func (s *frameScratch) release() {
	clear(s.states)
	clear(s.observed)
	clear(s.published)
	s.ids, s.states, s.observed, s.published = s.ids[:0], s.states[:0], s.observed[:0], s.published[:0]
	frameScratchSlot.Store(s)
}

// 同上单槽复用：只活在一次调用内，放回前由调用方清空。
type reuseSlot[T any] struct{ p atomic.Pointer[T] }

func (r *reuseSlot[T]) take(fresh func() T) *T {
	if p := r.p.Swap(nil); p != nil {
		return p
	}
	v := fresh()
	return &v
}

func (r *reuseSlot[T]) put(p *T) { r.p.Store(p) }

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
