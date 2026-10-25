package mdx

import (
	"math"
	"math/big"
)

func compilePRE2Stages(p ParticleEmitter2) ([2]PRE2Stage, error) {
	var out [2]PRE2Stage
	var colors [3]uint32
	for i, c := range p.SegmentColors {
		colors[i] = uint32(p.SegmentAlphas[i]) << 24
		for channel, v := range c {
			if !p2finite(v) {
				return out, p2err("segment颜色不是有限值")
			}
			b, e := p2trunc(p2mul(p2f(v), p2f(255)))
			if e != nil {
				return out, e
			}
			colors[i] |= uint32(uint8(b)) << uint(16-8*channel)
		}
		if !p2finite(p.SegmentScaling[i]) {
			return out, p2err("segment大小不是有限值")
		}
	}
	cut := p2store(p2mul(p2f(p.LifeSpan), p2f(p.TimeMiddle)))
	for i := range out {
		s := &out[i]
		start, end := float32(0), cut
		if i == 1 {
			start, end = cut, p.LifeSpan
		}
		w := &s.Words
		w[10], w[11] = math.Float32bits(start), math.Float32bits(end)
		duration := p2sub(p2f(end), p2f(start))
		reciprocal := float32(math.Inf(1))
		if duration.Sign() != 0 {
			reciprocal = p2store(p2div(p2f(1), duration))
		}
		w[9] = math.Float32bits(reciprocal)
		w[12], w[13] = colors[i], colors[i+1]
		for channel := 0; channel < 4; channel++ {
			shift := uint(24 - 8*channel)
			w[channel] = uint32(int32(uint8(colors[i+1]>>shift)) - int32(uint8(colors[i]>>shift)))
		}
		w[18], w[19] = math.Float32bits(p.SegmentScaling[i]), math.Float32bits(p.SegmentScaling[i+1])
		w[8] = math.Float32bits(p2store(p2sub(p2f(p.SegmentScaling[i+1]), p2f(p.SegmentScaling[i]))))
		// 原两个stage共用其head interval的重复周期；不另发明tail周期字段。
		w[20] = math.Float32bits(p2store(p2num().SetUint64(uint64(p.HeadIntervals[i][2]))))
		cells := p.Rows * p.Columns
		for kind, interval := range [2][3]uint32{p.HeadIntervals[i], p.TailIntervals[i]} {
			first, last := interval[0], interval[1]
			if first > cells || last > cells {
				first, last = 0, 0
			}
			at := 4 + kind*2
			source := 14 + kind*2
			w[source], w[source+1] = first, last
			if int32(last) >= int32(first) {
				w[at], w[at+1] = first, last-first+1
			} else {
				w[at], w[at+1] = first+1, last-first-1
			}
		}
	}
	return out, nil
}

// 原masked无效运算生成负quiet NaN；这里只处理stage零时长的IEEE边界。
func p2stageNumber(value float32) bool { return p2finite(value) }
func p2stageRatio(stage PRE2Stage, age float32) float32 {
	w := stage.Words
	start, reciprocal := math.Float32frombits(w[10]), math.Float32frombits(w[9])
	if !p2stageNumber(reciprocal) {
		diff := float64(age) - float64(start)
		if diff == 0 {
			return math.Float32frombits(0xffc00000)
		}
		return float32(diff * float64(reciprocal))
	}
	return p2store(p2add(p2mul(p2mul(p2sub(p2f(age), p2f(start)), p2f(reciprocal)), p2f(math.Float32frombits(0x3f7d70a4))), p2f(math.Float32frombits(0x3ba3d70a))))
}

func p2stageQuantized(base, delta int32, t float32) uint32 {
	if !p2finite(t) {
		return (math.Float32bits(math.Float32frombits(0xffc00000)) >> 14) & 255
	}
	value := p2store(p2add(p2add(p2mul(p2i(int64(delta)), p2f(t)), p2i(int64(base))), p2f(512)))
	return (math.Float32bits(value) >> 14) & 255
}

// SamplePRE2Stage是唯一产品stage采样核；UV仍是原byte提取后的cell索引。
func SamplePRE2Stage(stage PRE2Stage, age float32) (PRE2StageSample, error) {
	if !p2finite(age) {
		return PRE2StageSample{}, p2err("粒子年龄不是有限值")
	}
	w := stage.Words
	t := p2stageRatio(stage, age)
	out := PRE2StageSample{}
	for channel := 0; channel < 4; channel++ {
		shift := uint(24 - 8*channel)
		base := int32(uint8(w[12] >> shift))
		out.PackedARGB |= p2stageQuantized(base, int32(w[channel]), t) << shift
	}
	deltaScale, baseScale := math.Float32frombits(w[8]), math.Float32frombits(w[18])
	if p2finite(t) && p2finite(deltaScale) && p2finite(baseScale) {
		out.Scale = p2store(p2add(p2mul(p2f(t), p2f(deltaScale)), p2f(baseScale)))
	} else {
		out.Scale = float32(float64(deltaScale)*float64(t) + float64(baseScale))
		if math.IsNaN(float64(out.Scale)) {
			out.Scale = math.Float32frombits(0xffc00000)
		}
	}
	uvt := t
	repeat := math.Float32frombits(w[20])
	if repeat != 1 {
		if !p2finite(t) || !p2finite(repeat) {
			uvt = math.Float32frombits(0xffc00000)
		} else {
			// 原_CIfmod在x87中保扩展余数，不能在进入UV量化前落f32。
			value := p2mul(p2f(t), p2f(repeat))
			whole, _ := value.Int(nil)
			fraction := p2sub(value, p2num().SetInt(whole))
			out.HeadCell = p2stageCellExtended(w[4], w[5], fraction)
			out.TailCell = p2stageCellExtended(w[6], w[7], fraction)
			return out, nil
		}
	}
	out.HeadCell = p2stageQuantized(int32(w[4]), int32(w[5]), uvt)
	out.TailCell = p2stageQuantized(int32(w[6]), int32(w[7]), uvt)
	return out, nil
}

func p2stageCellExtended(base, delta uint32, fraction *big.Float) uint32 {
	stored := p2store(p2add(p2add(p2mul(p2i(int64(int32(delta))), fraction), p2i(int64(int32(base)))), p2f(512)))
	return (math.Float32bits(stored) >> 14) & 255
}
