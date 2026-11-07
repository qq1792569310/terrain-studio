package editdoc

import (
	"runtime"
	"sync"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

type maintenancePathingChunk struct {
	x0, y0, x1, y1 int
	cells          [16 * 16]pathingCell
	feedback       cliff.SchedulePathingResult
}

func (c *maintenancePathingChunk) cell(x, y int) pathingCell {
	return c.cells[(x-c.x0)*(c.y1-c.y0)+(y-c.y0)]
}

func (p *pathingPlan) applyTerrainMaintenanceChunk(c *maintenancePathingChunk) error {
	for x := c.x0; x < c.x1; x++ {
		for y := c.y0; y < c.y1; y++ {
			if err := p.set(y*p.source.width+x, c.cell(x, y)); err != nil {
				return err
			}
		}
	}
	p.touched = p.touched || c.feedback.VisitedCells != 0
	return nil
}

func (p *pathingPlan) rebuildTerrainMaintenanceBatch(d *Document, stage cliff.SchedulePathingSource, ids []cliff.ChunkID, lastKeys map[cliff.ChunkID]cliff.Key) ([]cliff.SchedulePathingResult, error) {
	type chunkResult struct {
		maintenancePathingChunk
		key cliff.Key
		err error
	}
	chunks := make([]chunkResult, len(ids))
	// 各块写域互斥，求值与封键期间共同读取尚未写入的候选页。
	work := func(first, stride int) {
		for i := first; i < len(ids); i += stride {
			result := &chunks[i]
			view := pointPlan{d: d}
			result.err = p.readTerrainMaintenanceChunk(&view, stage, ids[i], &result.maintenancePathingChunk)
			if result.err == nil && result.feedback.VisitedCells != 0 {
				result.key, result.err = d.executedPathingStageKeyCells(stage, p.source, ids[i], result.cell)
			}
		}
	}
	workers := min(runtime.GOMAXPROCS(0), pathingColdWorkers, len(ids))
	if workers < 2 {
		work(0, 1)
	} else {
		var wg sync.WaitGroup
		for i := range workers {
			wg.Go(func() { work(i, workers) })
		}
		wg.Wait()
	}

	// 所有计算完成后先按块序查错，失败时整批保留原候选与执行键。
	for i := range chunks {
		if chunks[i].err != nil {
			return nil, chunks[i].err
		}
	}
	feedback := make([]cliff.SchedulePathingResult, len(ids))
	for i, id := range ids {
		result := &chunks[i]
		if err := p.applyTerrainMaintenanceChunk(&result.maintenancePathingChunk); err != nil {
			return nil, err
		}
		feedback[i] = result.feedback
		if result.feedback.VisitedCells != 0 {
			lastKeys[id] = result.key
		}
	}
	return feedback, nil
}
