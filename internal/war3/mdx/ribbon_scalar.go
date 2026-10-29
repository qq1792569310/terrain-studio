package mdx

// RIBBScalarDomain选择普通Game三scalar调用者及KRCO的local F0 hint，不推断loader的flags&4降级profile。
type RIBBScalarDomain uint8

const (
	RIBBScalarLegacy RIBBScalarDomain = iota
	RIBBScalarGame
)

const ribbScalarTag = "ribb-scalars/1\x00"

func validRIBBScalarDomain(domain RIBBScalarDomain) bool {
	return domain == RIBBScalarLegacy || domain == RIBBScalarGame
}

// QuoteScalarWork报价三scalar采样及KRCO local F0重选上界，共用宿主原wallet。
func (d *RibbonDefinition) QuoteScalarWork(domain RIBBScalarDomain) (uint64, error) {
	if d == nil || !validRIBBScalarDomain(domain) {
		return 0, riberr("Ribbon标量报价定义或执行域无效")
	}
	if domain == RIBBScalarLegacy {
		return 0, nil
	}
	e, ok := ribMul(uint64(len(d.emitters)), 3)
	if !ok {
		return 0, ErrRibbonBudget
	}
	e, ok = ribAdd(e, 1)
	if !ok {
		return 0, ErrRibbonBudget
	}
	work, ok := ribMul(e, 128)
	if !ok {
		return 0, ErrRibbonBudget
	}
	for _, emitter := range d.emitters {
		for _, slot := range [...]int{1, 2, 5} {
			if t := emitter.tracks[slot]; t != nil {
				k, valid := ribMul(uint64(t.compiledCount), 8)
				if !valid {
					return 0, ErrRibbonBudget
				}
				work, valid = ribAdd(work, k)
				if !valid {
					return 0, ErrRibbonBudget
				}
			}
		}
		if t := emitter.tracks[4]; t != nil && t.compiledCount > 0 && t.global == -1 {
			// 逐实际local绑定覆盖重置和从First重扫，不按共享轨指针去重。
			k, valid := ribMul(uint64(t.compiledCount), 8)
			if !valid {
				return 0, ErrRibbonBudget
			}
			k, valid = ribAdd(k, 128)
			if !valid {
				return 0, ErrRibbonBudget
			}
			work, valid = ribAdd(work, k)
			if !valid {
				return 0, ErrRibbonBudget
			}
		}
	}
	return work, nil
}

// 77F9D0的三个float1调用者：总键0保前值，选窗为空仅F0写0；单键先lookup再作F门。
func ribbonGameScalar(t *classicTrack, c ribbonController, seqs []ClassicSequenceInfo, periods []uint32, cache *int) (float32, bool) {
	if t == nil || t.compiledCount == 0 {
		return 0, false
	}
	a, b, ratio, count, step := ribbonGameScalarPair(t, c, seqs, periods, cache)
	if count == 0 {
		return 0, c.flags&1 == 0
	}
	if count == 1 {
		return a.Value[0], c.flags&1 == 0
	}
	return classicGameScalarValue(t.interpolation, a, b, ratio, step), true
}

// 19C0F0两次f32落点后，仅在既交ftoui的有限unsigned域内取截断low8；域外不猜异常转换。
func ribbonGameAlphaByte(v float32) (uint32, error) {
	q := float32(v * 255)
	q = float32(q + .5)
	if !classicFinite(q) || q < 0 || float64(q) >= 4294967296 {
		return 0, ErrRibbonUnsupported
	}
	return uint32(q) & 255, nil
}

// 789EB0/789960保真实slot相位和旧left；delta在fallback前保存。
func ribbonGameScalarPair(t *classicTrack, c ribbonController, seqs []ClassicSequenceInfo, periods []uint32, cache *int) (a, b *TrackKey, ratio float32, count int, step bool) {
	window := TrackWindow{Count: len(t.keys)}
	frame := c.frame
	period := int32(0)
	if c.sequence >= 0 && int(c.sequence) < len(seqs) {
		period = int32(uint32(seqs[c.sequence].End) - uint32(seqs[c.sequence].Start))
	}
	if t.global >= 0 {
		if int(t.global) >= len(c.globals) || int(t.global) >= len(periods) {
			return
		}
		frame = int32(c.globals[t.global])
	} else {
		if c.sequence < 0 || int(c.sequence) >= len(t.windows) {
			return
		}
		window = t.windows[c.sequence]
	}
	count = window.Count
	if count == 0 {
		return
	}
	first, end := window.First, window.First+count
	if count == 1 {
		if cache != nil {
			*cache = first
		}
		return &t.keys[first], &t.keys[first], 0, 1, true
	}
	left := first
	if cache != nil && *cache >= first && *cache < end && (t.global >= 0 || c.flags&1 != 0) {
		left = *cache
	}
	// 非法内部hint只沿既有RIBB的first/forward，不扩公开冷F1资格。
	left = classicScalarLocalLeft(t.keys, window, left, frame)
	delta := int32(uint32(frame) - uint32(t.keys[left].Frame))
	if left == first && t.keys[left].Frame > frame {
		fallback := int32(0)
		if t.global >= 0 {
			fallback = int32(periods[t.global])
		} else {
			fallback = seqs[c.sequence].End
		}
		left = classicScalarLocalLeft(t.keys, window, left, fallback)
	}
	if cache != nil {
		*cache = left
	}
	right := left + 1
	if right == end {
		right = first
	}
	den := int32(uint32(t.keys[right].Frame) - uint32(t.keys[left].Frame))
	if den < 0 {
		den = int32(uint32(den) + uint32(period))
	}
	step = den == 0
	if !step {
		ratio = float32(float32(delta) / float32(den))
	}
	return &t.keys[left], &t.keys[right], ratio, count, step
}
