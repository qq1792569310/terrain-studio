package app

type ordinaryFrameBinding struct {
	anchor        playbackAnchor
	effectSlot    int
	anchorMatches bool
	sourceMatches bool
}

// 普通目录与效果目录只读共享。行只保锚值和原来源检查事实，候选值仍由本帧读取。
type ordinaryFrameBindings struct {
	ordinary         *ordinaryResultIndex
	effects          *effectObjectIndex
	byOrdinary       []ordinaryFrameBinding
	effectToOrdinary []int
}

// 在宿主进入并行准备前一次建立，旧关联不原地改写。
func (c *playbackClock) bindOrdinaryFrame(table scalarObjectTable, effects *effectObjectIndex) *ordinaryFrameBindings {
	index := table.index
	if current := c.ordinaryBindings; current != nil && current.ordinary == index && current.effects == effects {
		return current
	}
	bindings := &ordinaryFrameBindings{ordinary: index, effects: effects}
	if effects != nil {
		bindings.effectToOrdinary = make([]int, len(effects.ids))
		for i := range bindings.effectToOrdinary {
			bindings.effectToOrdinary[i] = -1
		}
	}
	if index != nil {
		bindings.byOrdinary = make([]ordinaryFrameBinding, len(index.slots))
		for i, slot := range index.slots {
			asset := table.states[i].asset
			anchor, ok := c.objects[slot.id]
			row := ordinaryFrameBinding{anchor: anchor, effectSlot: -1, anchorMatches: ok && anchor.asset == asset, sourceMatches: index.sources[slot.source].asset == asset}
			if effects != nil {
				if at, exists := effects.objects[slot.id]; exists {
					row.effectSlot = at
					bindings.effectToOrdinary[at] = i
				}
			}
			bindings.byOrdinary[i] = row
		}
	}
	c.ordinaryBindings = bindings
	return bindings
}
