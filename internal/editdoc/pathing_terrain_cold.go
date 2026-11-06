package editdoc

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// 冷寻路全图重建的worker上限。
const pathingColdWorkers = 8

// rebuildAllTerrainCold 只用于打开时的冷pathingPlan：按行带有界并行计算每格地形flags。
// 每带有自己的核（只读点/规则/special，带内memo）与pointPlan错误槽；冷plan直接写各自格，带间不重叠。
// 每格结果与串行相同；返回值同串行时最后一带结束后的view.err（各带独立，最后一个非nil即串行终值）。
func (p *pathingPlan) rebuildAllTerrainCold(view *pointPlan) error {
	workers := min(runtime.GOMAXPROCS(0), pathingColdWorkers)
	bands := workers * 4
	if workers < 2 || p.source.height < bands {
		return p.rebuildTerrainRows(view, 0, p.source.height)
	}
	errs := make([]error, bands)
	var wg sync.WaitGroup
	var cursor atomic.Int64
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				b := int(cursor.Add(1) - 1)
				if b >= bands {
					return
				}
				band := pointPlan{d: view.d}
				errs[b] = p.rebuildTerrainRows(&band, b*p.source.height/bands, (b+1)*p.source.height/bands)
			}
		}()
	}
	wg.Wait()
	for b := bands - 1; b >= 0; b-- {
		if errs[b] != nil {
			return errs[b]
		}
	}
	return nil
}

func (p *pathingPlan) rebuildTerrainRows(view *pointPlan, y0, y1 int) error {
	k := newTerrainPathingKernelPalette(view, p.source, p.palette)
	k.stagePoints = make(map[int]terrainPathingPoint)
	for y := y0; y < y1; y++ {
		for x := 0; x < p.source.width; x++ {
			if err := p.replaceLayer(y*p.source.width+x, 0, k.flags(x, y)); err != nil {
				return err
			}
		}
	}
	return view.err
}
