package mdx

import (
	"math"
	"math/big"
)

// 4B8760选窗；4B86B0的负分母补数始终来自local SEQS，不能换GLBS period。
func ribbonPair(t *classicTrack, sequence, frame int32, globals, periods []uint32, seqs []ClassicSequenceInfo, cache *int) (a, b *TrackKey, ratio float32, count int, step bool) {
	if t == nil || t.compiledCount == 0 {
		return
	}
	first := 0
	count = len(t.keys)
	period := int32(0)
	if sequence >= 0 && int(sequence) < len(seqs) {
		period = seqs[sequence].End - seqs[sequence].Start
	}
	if t.global >= 0 {
		if int(t.global) >= len(globals) {
			return nil, nil, 0, 0, false
		}
		frame = int32(globals[t.global])
	} else {
		if sequence < 0 || int(sequence) >= len(t.windows) {
			return nil, nil, 0, 0, false
		}
		w := t.windows[sequence]
		first, count = w.First, w.Count
	}
	if count == 0 {
		return
	}
	if count == 1 {
		return &t.keys[first], &t.keys[first], 0, 1, true
	}
	end := first + count
	left := first
	if cache != nil && *cache >= first && *cache < end {
		left = *cache
	}
	choose := func(at int32, index int) int {
		if at < t.keys[index].Frame {
			index = first
		}
		for index+1 < end && at >= t.keys[index+1].Frame {
			index++
		}
		return index
	}
	left = choose(frame, left)
	delta := int32(uint32(frame) - uint32(t.keys[left].Frame))
	if left == first && t.keys[left].Frame > frame {
		if t.global >= 0 && int(t.global) < len(periods) {
			left = choose(int32(periods[t.global]), left)
		} else {
			left = end - 1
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
		ratio = p2store(p2div(p2i(int64(delta)), p2i(int64(den))))
	}
	return &t.keys[left], &t.keys[right], ratio, count, step
}
func ribbonSample(t *classicTrack, sequence, frame int32, globals, periods []uint32, seqs []ClassicSequenceInfo, F bool, integer bool, cache *int) (value [3]float32, word uint32, write bool) {
	if t == nil || t.compiledCount == 0 {
		return
	}
	a, b, r, n, step := ribbonPair(t, sequence, frame, globals, periods, seqs, cache)
	if n <= 1 && F {
		return
	}
	write = true
	if a == nil {
		return
	}
	if integer {
		if n == 1 || step || t.interpolation == 0 {
			word = uint32(a.TextureID)
		}
		return
	}
	if n == 1 || step || t.interpolation == 0 {
		return [3]float32{a.Value[0], a.Value[1], a.Value[2]}, 0, true
	}
	if t.interpolation == 1 {
		left := p2sub(p2f(1), p2f(r))
		for i := 0; i < min(t.dimensions, 3); i++ {
			x := p2mul(left, p2f(a.Value[i]))
			y := p2mul(p2f(r), p2f(b.Value[i]))
			if t.dimensions > 1 && i > 0 {
				x = p2f(p2store(x))
			}
			if t.dimensions > 1 && i == 2 {
				y = p2f(p2store(y))
			}
			value[i] = p2store(p2add(x, y))
		}
		return
	}
	return ribbonCubic(a, b, r, t.interpolation, t.dimensions), 0, true
}

// 4B8B30先Horner扩展计算、四权重各FST32；scalar/vector随后落点并不相同。
func ribbonCubic(a, b *TrackKey, t float32, mode uint32, dimensions int) (out [3]float32) {
	table := [4][4]float32{{2, -3, 0, 1}, {1, -2, 1, 0}, {1, -1, 0, 0}, {-2, 3, 0, 0}}
	if mode == 3 {
		table = [4][4]float32{{-1, 3, -3, 1}, {3, -6, 3, 0}, {-3, 3, 0, 0}, {1, 0, 0, 0}}
	}
	var w [4]float32
	for i, c := range table {
		v := p2f(c[0])
		for j := 1; j < 4; j++ {
			v = p2add(p2mul(v, p2f(t)), p2f(c[j]))
		}
		w[i] = p2store(v)
	}
	var p [4][3]*big.Float
	for i := 0; i < min(dimensions, 3); i++ {
		p[0][i] = p2mul(p2f(w[0]), p2f(a.Value[i]))
		p[1][i] = p2mul(p2f(w[1]), p2f(a.OutTan[i]))
		p[2][i] = p2mul(p2f(w[2]), p2f(b.InTan[i]))
		p[3][i] = p2mul(p2f(w[3]), p2f(b.Value[i]))
	}
	if dimensions == 1 {
		out[0] = p2store(p2add(p2add(p2add(p[3][0], p[2][0]), p[1][0]), p[0][0]))
		return
	}
	x01 := p2store(p2add(p[0][0], p[1][0]))
	x012 := p2store(p2add(p2f(x01), p[2][0]))
	out[0] = p2store(p2add(p2f(x012), p[3][0]))
	out[1] = p2store(p2add(p2add(p2add(p2f(p2store(p[0][1])), p[1][1]), p[2][1]), p[3][1]))
	z01 := p2store(p2add(p2f(p2store(p[0][2])), p2f(p2store(p[1][2]))))
	z012 := p2store(p2add(p2f(z01), p2f(p2store(p[2][2]))))
	out[2] = p2store(p2add(p2f(z012), p2f(p2store(p[3][2]))))
	return
}
func ribbonByte(v float32) uint32 {
	if !classicFinite(v) {
		return 0
	}
	return uint32(int64(math.Trunc(float64(v)*255+.5))) & 255
}
func (r *ribbonRing) publishProperties(e ribbonEmitterDefinition, c ribbonController, seqs []ClassicSequenceInfo, periods []uint32, domain RIBBVisibilityDomain, scalarDomain RIBBScalarDomain, textureSlotDomain RIBBTextureSlotDomain) error {
	F := c.flags&1 != 0
	if domain == RIBBVisibilityGame {
		if v, write := ribbonGameVisibility(e.tracks[0], c, seqs, periods, &r.trackCache[0]); write {
			r.flags &^= 1
			if v > 0 {
				r.flags |= 1
			}
		}
	} else if e.tracks[0] == nil || e.tracks[0].compiledCount == 0 {
		r.flags |= 1
	} else if v, _, w := ribbonSample(e.tracks[0], c.sequence, c.frame, c.globals, periods, seqs, F, false, &r.trackCache[0]); w {
		r.flags &^= 1
		if v[0] > 0 {
			r.flags |= 1
		}
	}
	if r.flags&3 != 3 {
		r.ready = false
	}
	if scalarDomain == RIBBScalarGame {
		if v, w := ribbonGameScalar(e.tracks[1], c, seqs, periods, &r.trackCache[1]); w {
			r.above = v
		}
	} else if v, _, w := ribbonSample(e.tracks[1], c.sequence, c.frame, c.globals, periods, seqs, F, false, &r.trackCache[1]); w {
		r.above = v[0]
	}
	if scalarDomain == RIBBScalarGame {
		if v, w := ribbonGameScalar(e.tracks[2], c, seqs, periods, &r.trackCache[2]); w {
			r.below = v
		}
	} else if v, _, w := ribbonSample(e.tracks[2], c.sequence, c.frame, c.globals, periods, seqs, F, false, &r.trackCache[2]); w {
		r.below = v[0]
	}
	if textureSlotDomain == RIBBTextureSlotGame {
		if v, w := ribbonGameTextureSlot(e.tracks[3], c, seqs, periods, &r.trackCache[3]); w {
			r.slot = v
		}
	} else if _, v, w := ribbonSample(e.tracks[3], c.sequence, c.frame, c.globals, periods, seqs, F, true, &r.trackCache[3]); w {
		r.slot = v
	}
	// KRCO保wire向量及其每分量FST；4AB119..139反序压参到708AB0。
	// 708AB0的旧alpha走两次255，取低8位仍等原byte；RGB各只乘一次255。
	// Game只纠正local F0的起点；原ratio、值叶及颜色量化继续沿既有兼容路径。
	if scalarDomain == RIBBScalarGame && !F {
		if t := e.tracks[4]; t != nil && t.compiledCount > 0 && t.global == -1 && c.sequence >= 0 && int(c.sequence) < len(t.windows) {
			if window := t.windows[c.sequence]; window.Count > 0 {
				r.trackCache[4] = window.First
			}
		}
	}
	if v, _, w := ribbonSample(e.tracks[4], c.sequence, c.frame, c.globals, periods, seqs, F, false, &r.trackCache[4]); w {
		r.argb = r.argb&0xff000000 | ribbonByte(v[2])<<16 | ribbonByte(v[1])<<8 | ribbonByte(v[0])
	}
	if scalarDomain == RIBBScalarGame {
		if v, w := ribbonGameScalar(e.tracks[5], c, seqs, periods, &r.trackCache[5]); w {
			alpha, err := ribbonGameAlphaByte(v)
			if err != nil {
				return err
			}
			r.argb = r.argb&0xffffff | alpha<<24
		}
	} else if v, _, w := ribbonSample(e.tracks[5], c.sequence, c.frame, c.globals, periods, seqs, F, false, &r.trackCache[5]); w {
		r.argb = r.argb&0xffffff | ribbonByte(v[0])<<24
	}
	return nil
}
