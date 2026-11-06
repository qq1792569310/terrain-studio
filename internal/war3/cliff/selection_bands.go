package cliff

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// 冷选择逐格/逐点两段同时计算的worker上限。
const selectionBandWorkers = 8

// selectionBand 是一段连续行的局部产出：slot按原遍历序追加，需求位按类型OR，合并后与串行逐次addReq相同。
type selectionBand struct {
	slots []slotPlan
	req   map[uint32]CliffFieldMask
	err   error
	panic any
}

func (b *selectionBand) addReq(t uint32, mask CliffFieldMask) {
	if b.req == nil {
		b.req = map[uint32]CliffFieldMask{}
	}
	b.req[t] |= mask
}

// runSelectionBands 把[0,rows)切成连续行段，各段在自己的局部band上执行run(b,y0,y1)。
// 各段只读快照与规则、只写互不相交的格/点；结束后按段序取首个失败（含panic，转回调用goroutine再抛），
// 与按原序串行遍历遇到的首个失败相同。worker不足2或行数不足时直接串行。
func runSelectionBands(rows int, run func(b *selectionBand, y0, y1 int) error) ([]selectionBand, error) {
	workers := min(runtime.GOMAXPROCS(0), selectionBandWorkers)
	count := min(rows, workers*4)
	if workers < 2 || count < 2 {
		bands := make([]selectionBand, 1)
		if e := run(&bands[0], 0, rows); e != nil {
			return nil, e
		}
		return bands, nil
	}
	bands := make([]selectionBand, count)
	var wg sync.WaitGroup
	var cursor atomic.Int64
	for range min(count, workers) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(cursor.Add(1) - 1)
				if i >= count {
					return
				}
				func() {
					defer func() {
						if p := recover(); p != nil {
							bands[i].panic = p
						}
					}()
					bands[i].err = run(&bands[i], i*rows/count, (i+1)*rows/count)
				}()
			}
		}()
	}
	wg.Wait()
	for i := range bands {
		if bands[i].panic != nil {
			panic(bands[i].panic)
		}
		if bands[i].err != nil {
			return nil, bands[i].err
		}
	}
	return bands, nil
}
