package mdx

import "fmt"

// classicTrack是冷编译自有值；采样不回写源Track或首次懒建window。
type classicTrack struct {
	keys          []TrackKey
	windows       []TrackWindow
	global        int32
	interpolation uint32
	dimensions    int
	integer       bool
	compiledCount int
}

func compileClassicTrack(t *Track, sequences []Sequence, globals []uint32, dimensions int, integer bool) (*classicTrack, error) {
	if t == nil {
		return nil, nil
	}
	if t.Dimensions != dimensions || t.Integer != integer || t.Interpolation > 3 || t.GlobalSequence < -1 {
		return nil, fmt.Errorf("轨道布局/类型无效")
	}
	out := &classicTrack{global: t.GlobalSequence, interpolation: t.Interpolation, dimensions: dimensions, integer: integer}
	for i, k := range t.Keys {
		if !integer && (!classicFinite(k.Value[:dimensions]...) || (t.Interpolation > 1 && (!classicFinite(k.InTan[:dimensions]...) || !classicFinite(k.OutTan[:dimensions]...)))) {
			return nil, fmt.Errorf("键%d含非有限值", i)
		}
	}
	// 原Model没有编译SEQS时，不发布local或global键；源表身份仍保留在定义metadata。
	if len(sequences) == 0 {
		return out, nil
	}
	if t.GlobalSequence >= int32(len(globals)) {
		return nil, fmt.Errorf("GLBS %d越界（有效%d）", t.GlobalSequence, len(globals))
	}
	out.keys = append([]TrackKey(nil), t.Keys...)
	out.compiledCount = len(out.keys)
	if out.global >= 0 {
		if len(out.keys) > 0 {
			origin := out.keys[0].Frame
			for i := range out.keys {
				out.keys[i].Frame -= origin
			}
		}
	} else {
		out.windows = BuildTrackWindows(t, sequences)
	}
	return out, nil
}

func (t *classicTrack) reachableKeys() []TrackKey {
	if t == nil || t.compiledCount == 0 {
		return nil
	}
	if t.global >= 0 {
		return t.keys
	}
	out := []TrackKey{}
	for _, w := range t.windows {
		out = append(out, t.keys[w.First:w.First+w.Count]...)
	}
	return out
}

// selectedPair只复用现V3索引选择，delta保留fallback前的首次取差，不新增cursor。
func (t *classicTrack) selectedPair(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32) (a, b *TrackKey, delta, period int32, count int) {
	if t == nil || t.compiledCount == 0 {
		return
	}
	window := TrackWindow{Count: len(t.keys)}
	frame := time.FrameMS
	if t.global >= 0 {
		duration := globals[t.global]
		period = int32(duration)
		frame = 0
		if duration > 0 {
			frame = int32(time.GlobalElapsedMS % duration)
		}
	} else {
		if time.Sequence < 0 || int(time.Sequence) >= len(t.windows) {
			return
		}
		window = t.windows[time.Sequence]
		seq := sequences[time.Sequence]
		period = seq.End - seq.Start
	}
	count = window.Count
	if count == 0 {
		return
	}
	first, end := window.First, window.First+count
	if count == 1 {
		return &t.keys[first], &t.keys[first], 0, period, 1
	}
	low, high := first, end
	for low < high {
		mid := low + (high-low)/2
		if t.keys[mid].Frame <= frame {
			low = mid + 1
		} else {
			high = mid
		}
	}
	left := max(first, low-1)
	delta = frame - t.keys[left].Frame
	if left == first && t.keys[left].Frame > frame {
		left = end - 1
	}
	right := left + 1
	if right == end {
		right = first
	}
	return &t.keys[left], &t.keys[right], delta, period, count
}

func (t *classicTrack) pair(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32) (a, b *TrackKey, ratio float32, count int, step bool) {
	a, b, delta, period, count := t.selectedPair(time, sequences, globals)
	if count < 2 {
		step = count == 1
		return
	}
	den := b.Frame - a.Frame
	if den < 0 {
		den += period
	}
	step = den == 0
	if !step {
		ratio = float32(float64(delta) / float64(den))
	}
	return
}

func (t *classicTrack) vector(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, fallback [3]float32) [3]float32 {
	a, b, tf, count, step := t.pair(time, sequences, globals)
	if a == nil {
		return fallback
	}
	if count == 1 || step || t.interpolation == 0 {
		return [3]float32{a.Value[0], a.Value[1], a.Value[2]}
	}
	x := float64(tf)
	var out [3]float32
	for i := 0; i < min(t.dimensions, 3); i++ {
		av, bv := float64(a.Value[i]), float64(b.Value[i])
		var value float64
		switch t.interpolation {
		case 1:
			value = av + (bv-av)*x
		case 2:
			x2 := x * x
			x3 := x2 * x
			value = (2*x3-3*x2+1)*av + (x3-2*x2+x)*float64(a.OutTan[i]) + (-2*x3+3*x2)*bv + (x3-x2)*float64(b.InTan[i])
		case 3:
			s := 1 - x
			value = s*s*s*av + 3*s*s*x*float64(a.OutTan[i]) + 3*s*x*x*float64(b.InTan[i]) + x*x*x*bv
		}
		out[i] = float32(value)
	}
	return out
}

// KGRT的4AD110先置identity，type3多键不写；TXAN的4AC460调用空helper，
// 其4AB9E0 caller也独立先置identity。单键始终复制原值，不泛化其它caller。
func (t *classicTrack) rotation(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, fallback [4]float32) [4]float32 {
	a, b, tf, count, step := t.pair(time, sequences, globals)
	if a == nil {
		return fallback
	}
	if count == 1 || step || t.interpolation == 0 {
		return a.Value
	}
	if t.interpolation == 3 {
		return fallback
	}
	// type1/2沿用已有V2非归一球面算法；本批新证限定caller初值与f32比例，
	// 不把该复用表述成4C08F0/4C16F0全部指令或原运行逐bit证明。
	x := float64(tf)
	q := slerp(sourceQuaternion(a.Value), sourceQuaternion(b.Value), x)
	if t.interpolation == 2 {
		q = slerp(q, slerp(sourceQuaternion(a.OutTan), sourceQuaternion(b.InTan), x), 2*x*(1-x))
	}
	return [4]float32{float32(q[0]), float32(q[1]), float32(q[2]), float32(q[3])}
}

func (t *classicTrack) texture(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, fallback int32) int32 {
	a, _, _, _, _ := t.pair(time, sequences, globals)
	if a == nil {
		return fallback
	}
	return a.TextureID
}
