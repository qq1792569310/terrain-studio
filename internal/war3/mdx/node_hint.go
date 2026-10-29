package mdx

// 两个普通类型银行各保T/R/S的left；right和delta在已证有SEQS路径每次重算。
type nodeHint struct{ left [3]uint32 }

type nodeHintBinding struct {
	bank    uint8
	ordinal uint32
}

// 原定位器保源序，从旧left向前；目标落在旧键之前才回本窗口首。
func nodeHintLeft(keys []TrackKey, first, count int, hint uint32, frame int32) uint32 {
	if count == 1 {
		return uint32(first)
	}
	left, last := int(hint), first+count-1
	if frame < keys[left].Frame {
		left = first
	} else if left >= last {
		return uint32(last)
	}
	for left < last && frame >= keys[left+1].Frame {
		left++
	}
	return uint32(left)
}

func (t *classicTrack) hintPair(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, preF bool, hint *uint32) (a, b *TrackKey, ratio float32, count int, step bool) {
	if t == nil || t.compiledCount == 0 {
		return
	}
	first, frame, tail, period := 0, time.FrameMS, int32(0), int32(0)
	count = len(t.keys)
	if t.global >= 0 {
		duration := globals[t.global]
		tail, period = int32(duration), int32(duration)
		frame = 0
		if duration != 0 {
			frame = int32(time.GlobalElapsedMS % duration)
		}
	} else {
		if time.Sequence < 0 || int(time.Sequence) >= len(t.windows) {
			count = 0
			return
		}
		window := t.windows[time.Sequence]
		first, count = window.First, window.Count
		seq := sequences[time.Sequence]
		tail = seq.End
		period = int32(uint32(seq.End) - uint32(seq.Start))
		if count == 0 {
			return
		}
		if !preF {
			*hint = uint32(first)
		}
	}
	if count == 0 {
		return
	}
	*hint = nodeHintLeft(t.keys, first, count, *hint, frame)
	selected := *hint
	delta := int32(uint32(frame) - uint32(t.keys[selected].Frame))
	if count > 1 && selected == uint32(first) && t.keys[selected].Frame > frame {
		*hint = nodeHintLeft(t.keys, first, count, selected, tail)
	}
	right := *hint
	if count > 1 {
		right++
		if right == uint32(first+count) {
			right = uint32(first)
		}
	}
	a, b = &t.keys[*hint], &t.keys[right]
	if count == 1 {
		step = true
		return
	}
	// 原global分母仍借当前有效SEQS跨度；-1兼容入口保已有global period。
	if time.Sequence >= 0 && int(time.Sequence) < len(sequences) {
		seq := sequences[time.Sequence]
		period = int32(uint32(seq.End) - uint32(seq.Start))
	}
	den := int32(uint32(b.Frame) - uint32(a.Frame))
	if den < 0 {
		den = int32(uint32(den) + uint32(period))
	}
	step = den == 0
	if !step {
		ratio = float32(float32(delta) / float32(den))
	}
	return
}

func (t *classicTrack) hintVector(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, fallback [3]float32, preF bool, hint *uint32) [3]float32 {
	a, b, ratio, count, step := t.hintPair(time, sequences, globals, preF, hint)
	return t.nodeVectorPair(a, b, ratio, count, step, fallback)
}

func (t *classicTrack) hintRotation(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, preF bool, hint *uint32) ([4]float32, bool) {
	a, b, ratio, count, step := t.hintPair(time, sequences, globals, preF, hint)
	return t.nodeRotationPair(a, b, ratio, count, step), a != nil
}
