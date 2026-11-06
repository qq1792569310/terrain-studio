package cliff

import (
	"sync"
	"sync/atomic"
)

// 同时构造同一chunk槽的worker上限。
const coldSlotWorkers = 4

// buildColdSlots 冷建一个chunk的全部槽。各槽互相独立：只读源目录、布局、已写好本chunk normal的next与快照，
// 各写自己的槽；接缝仍由调用方在全部槽就绪后串行做。槽数≥2时有界并行，结果、SlotID与返回的首个失败
// （含native读故障panic，转回调用goroutine再抛）均按原槽序，与逐槽串行相同。
func buildColdSlots(plans []slotPlan, sources resourceSet, l *GridLayout, next *State, snapshot GroundSnapshot) ([]slotState, error) {
	build := func(i int) (slotState, error) {
		plan := plans[i]
		nodes, b, e := instanceNodes(plan, sources)
		if e != nil {
			return slotState{}, e
		}
		anchor, e := slotAnchor(l, plan)
		if e != nil {
			return slotState{}, e
		}
		slot := slotState{plan: plan, anchor: anchor, base: b, geometry: SlotGeometry{SlotID: uint32(i), Range: plan.range4, Ramp: plan.ramp, Nodes: nodes}}
		if e := deformSlot(&slot, next, snapshot, true); e != nil {
			return slotState{}, e
		}
		if e := prepareHotReads(&slot, l); e != nil {
			return slotState{}, e
		}
		return slot, nil
	}
	slots := make([]slotState, len(plans))
	if len(plans) < 2 {
		for i := range plans {
			var e error
			if slots[i], e = build(i); e != nil {
				return nil, e
			}
		}
		return slots, nil
	}
	errs := make([]error, len(plans))
	panics := make([]any, len(plans))
	var wg sync.WaitGroup
	var cursor atomic.Int64
	for range min(len(plans), coldSlotWorkers) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(cursor.Add(1) - 1)
				if i >= len(plans) {
					return
				}
				func() {
					defer func() {
						if p := recover(); p != nil {
							panics[i] = p
						}
					}()
					slots[i], errs[i] = build(i)
				}()
			}
		}()
	}
	wg.Wait()
	for i := range plans {
		if panics[i] != nil {
			panic(panics[i])
		}
		if errs[i] != nil {
			return nil, errs[i]
		}
	}
	return slots, nil
}
