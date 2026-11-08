package sceneimport

import (
	"runtime"
	"sync"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

const (
	terrainCellBatchSize        = 512
	terrainCellBatchParallelMin = 128
	terrainCellBatchMaxWorkers  = 4
)

type terrainCellBatch struct {
	cells [terrainCellBatchSize]cliff.CellID
	count int
	check func(cliff.CellID) error
}

func (b *terrainCellBatch) add(id cliff.CellID) error {
	b.cells[b.count] = id
	b.count++
	if b.count == len(b.cells) {
		return b.finish(nil)
	}
	return nil
}

// 先完成已收集的原序前缀，再报告收集阶段发现的后续错误。
func (b *terrainCellBatch) finish(collectErr error) error {
	if b.count == 0 {
		return collectErr
	}
	cells := b.cells[:b.count]
	b.count = 0
	check := b.check
	checkSpan := func(span []cliff.CellID) error {
		for _, id := range span {
			if err := check(id); err != nil {
				return err
			}
		}
		return nil
	}
	workers := 1
	if len(cells) >= terrainCellBatchParallelMin {
		workers = min(runtime.GOMAXPROCS(0), terrainCellBatchMaxWorkers)
	}
	if workers == 1 {
		if err := checkSpan(cells); err != nil {
			return err
		}
		return collectErr
	}

	// 工作段各自只读原序切片，先等待全部退出，再按段序取首错。
	var failures [terrainCellBatchMaxWorkers]error
	var wg sync.WaitGroup
	for i := 1; i < workers; i++ {
		wg.Go(func() {
			failures[i] = checkSpan(cells[i*len(cells)/workers : (i+1)*len(cells)/workers])
		})
	}
	failures[0] = checkSpan(cells[:len(cells)/workers])
	wg.Wait()
	for _, err := range failures[:workers] {
		if err != nil {
			return err
		}
	}
	return collectErr
}
