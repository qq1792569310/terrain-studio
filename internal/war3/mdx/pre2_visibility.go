package mdx

import "math"

// PRE2VisibilityDomain只选择KP2V执行语义；源资格、节点域及物理定义身份独立。
type PRE2VisibilityDomain uint8

const (
	PRE2VisibilityLegacy PRE2VisibilityDomain = iota
	PRE2VisibilityGame
)

const pre2VisibilityTag = "pre2-visibility/1\x00"

func validPRE2VisibilityDomain(domain PRE2VisibilityDomain) bool {
	return domain == PRE2VisibilityLegacy || domain == PRE2VisibilityGame
}

// QuoteVisibilityWork保KP2V增量并逐绑定加公共Gravity/Length/Width工作，plain/mixed共用宿主一次预扣。
func (d *PRE2Definition) QuoteVisibilityWork(domain PRE2VisibilityDomain) (uint64, error) {
	if !validPRE2VisibilityDomain(domain) || d == nil {
		return 0, p2err("PRE2采样报价定义或显隐执行域无效")
	}
	work := uint64(0)
	if domain == PRE2VisibilityGame {
		e := uint64(len(d.emitters))
		if e > math.MaxUint64/128-1 {
			return 0, ErrPRE2Budget
		}
		work = 128 * (1 + e)
	}
	for _, emitter := range d.emitters {
		if t := emitter.tracks[7]; domain == PRE2VisibilityGame && t != nil {
			k := uint64(t.compiledCount)
			if k > (math.MaxUint64-work)/8 {
				return 0, ErrPRE2Budget
			}
			work += 8 * k
		}
		for _, slot := range [...]int{3, 5, 6} {
			if t := emitter.tracks[slot]; t != nil && t.compiledCount > 0 {
				if work > math.MaxUint64-128 {
					return 0, ErrPRE2Budget
				}
				work += 128
				k := uint64(t.compiledCount)
				if k > (math.MaxUint64-work)/8 {
					return 0, ErrPRE2Budget
				}
				work += 8 * k
			}
		}
	}
	return work, nil
}

// 77EC10/77D350→77A940：每次调用先默认1，单键不受F的no-write门控制。
func (d *PRE2Definition) gameVisibility(t *classicTrack, time ClassicTime, preF bool, cache *int) float32 {
	if t == nil || t.compiledCount == 0 {
		return 1
	}
	a, b, ratio, count, step := d.gameVisibilityPair(t, time, preF, cache)
	if count == 0 {
		return 1
	}
	if count == 1 {
		return a.Value[0]
	}
	return classicGameScalarValue(t.interpolation, a, b, ratio, step)
}

// 789830与789960/7898C0分别保local F和global旧left历史；delta在fallback前保存。
func (d *PRE2Definition) gameVisibilityPair(t *classicTrack, time ClassicTime, preF bool, cache *int) (a, b *TrackKey, ratio float32, count int, step bool) {
	window := TrackWindow{Count: len(t.keys)}
	frame := time.FrameMS
	period := int32(0)
	if time.Sequence >= 0 && int(time.Sequence) < len(d.sequences) {
		period = d.sequences[time.Sequence].End - d.sequences[time.Sequence].Start
	}
	if t.global >= 0 {
		if int(t.global) >= len(d.globals) {
			return
		}
		duration := d.globals[t.global]
		frame = 0
		if duration != 0 {
			frame = int32(time.GlobalElapsedMS % duration)
		}
		// SEQ=-1是既有公开组合，沿旧GLBS分母兼容；不冒原生currentSEQ。
		if time.Sequence < 0 {
			period = int32(duration)
		}
	} else {
		if time.Sequence < 0 || int(time.Sequence) >= len(t.windows) {
			return
		}
		window = t.windows[time.Sequence]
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
	validHint := cache != nil && *cache >= first && *cache < end
	compat := t.global < 0 && preF && !validHint
	if compat {
		// R36已保留的冷F1/跨window公开组合只作一次原无状态选点。
		low, high := first, end
		for low < high {
			mid := low + (high-low)/2
			if t.keys[mid].Frame <= frame {
				low = mid + 1
			} else {
				high = mid
			}
		}
		left = max(first, low-1)
	} else {
		if validHint && (t.global >= 0 || preF) {
			left = *cache
		}
		left = classicScalarLocalLeft(t.keys, window, left, frame)
	}
	delta := int32(uint32(frame) - uint32(t.keys[left].Frame))
	if left == first && t.keys[left].Frame > frame {
		if t.global >= 0 {
			left = classicScalarLocalLeft(t.keys, window, left, int32(d.globals[t.global]))
		} else if compat {
			left = end - 1
		} else {
			left = classicScalarLocalLeft(t.keys, window, left, d.sequences[time.Sequence].End)
		}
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
		numerator := float32(delta)
		denominator := float32(den)
		ratio = float32(numerator / denominator)
	}
	return &t.keys[left], &t.keys[right], ratio, count, step
}
