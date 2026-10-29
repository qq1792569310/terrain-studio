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
	a, b, ratio, count, step := ribbonGameScalarPair(t, c, seqs, periods, cache)
	if count == 0 {
		return 1, c.flags&1 == 0
	}
	if count == 1 {
		return a.Value[0], c.flags&1 == 0
	}
	return classicGameScalarValue(t.interpolation, a, b, ratio, step), true
}
