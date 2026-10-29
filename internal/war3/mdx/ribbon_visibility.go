package mdx

import "math"

// RIBBVisibilityDomain只选择KRVS调用者语义，与源准入、Node和PRE2策略独立。
type RIBBVisibilityDomain uint8

const (
	RIBBVisibilityLegacy RIBBVisibilityDomain = iota
	RIBBVisibilityGame
)

const ribbVisibilityTag = "ribb-visibility/1\x00"

func validRIBBVisibilityDomain(domain RIBBVisibilityDomain) bool {
	return domain == RIBBVisibilityLegacy || domain == RIBBVisibilityGame
}

// QuoteVisibilityWork只报价新增KRVS增量；宿主沿原发布wallet统一预扣。
func (d *RibbonDefinition) QuoteVisibilityWork(domain RIBBVisibilityDomain) (uint64, error) {
	if d == nil || !validRIBBVisibilityDomain(domain) {
		return 0, riberr("Ribbon显隐报价定义或执行域无效")
	}
	if domain == RIBBVisibilityLegacy {
		return 0, nil
	}
	e := uint64(len(d.emitters))
	if e > math.MaxUint64/128-1 {
		return 0, ErrRibbonBudget
	}
	work := 128 * (1 + e)
	for _, emitter := range d.emitters {
		if t := emitter.tracks[0]; t != nil {
			k := uint64(t.compiledCount)
			if k > (math.MaxUint64-work)/8 {
				return 0, ErrRibbonBudget
			}
			work += 8 * k
		}
	}
	return work, nil
}

// 77F9D0合并77A940结果：总键0仍置默认1，其余先lookup再作F的no-write门。
func ribbonGameVisibility(t *classicTrack, c ribbonController, seqs []ClassicSequenceInfo, periods []uint32, cache *int) (float32, bool) {
	if t == nil || t.compiledCount == 0 {
		return 1, true
	}
	a, b, ratio, count, step := ribbonGameVisibilityPair(t, c, seqs, periods, cache)
	if count == 0 {
		return 1, c.flags&1 == 0
	}
	if count == 1 {
		return a.Value[0], c.flags&1 == 0
	}
	return classicGameScalarValue(t.interpolation, a, b, ratio, step), true
}

// 789EB0/789960保真实slot相位和旧left；delta在fallback前保存。
func ribbonGameVisibilityPair(t *classicTrack, c ribbonController, seqs []ClassicSequenceInfo, periods []uint32, cache *int) (a, b *TrackKey, ratio float32, count int, step bool) {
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
