package mdx

import "math"

func compilePRE2Stages(p ParticleEmitter2) ([2]PRE2Stage, error) {
	var out [2]PRE2Stage
	var colors [3]uint32
	for i, c := range p.SegmentColors {
		colors[i] = uint32(p.SegmentAlphas[i]) << 24
		for channel, v := range c {
			if !p2finite(v) {
				return out, p2err("segment颜色不是有限值")
			}
			q := float32(v * float32(255))
			var integer int32
			// CVTTSS2SI的indefinite只消费AL，低byte与这里的0相同。
			if q >= -0x1p31 && q < 0x1p31 {
				integer = int32(q)
			}
			colors[i] |= uint32(uint8(integer)) << uint(16-8*channel)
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
		duration := float32(end - start)
		reciprocal := float32(float32(1) / duration)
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

// 原1A1040逐次落f32，内部IEEE值继续沿相同运算传播。
func p2stageRatio(stage PRE2Stage, age float32) float32 {
	w := stage.Words
	start, reciprocal := math.Float32frombits(w[10]), math.Float32frombits(w[9])
	diff := float32(age - start)
	ratio := float32(diff * reciprocal)
	ratio = float32(ratio * math.Float32frombits(0x3f7d70a4))
	return float32(ratio + math.Float32frombits(0x3ba3d70a))
}

func p2stageQuantized(base, delta int32, t float32) uint32 {
	baseValue, deltaValue := float32(base), float32(delta)
	product := float32(deltaValue * t)
	value := float32(product + baseValue)
	value = float32(value + 512)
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
	scaleProduct := float32(deltaScale * t)
	out.Scale = float32(scaleProduct + baseScale)
	phase := t
	repeat := math.Float32frombits(w[20])
	if repeat != 1 {
		// 原1A1199先mulss，_CIfmod返回后在1A11BC先存f32再量化。
		product := float32(repeat * t)
		phase = float32(math.Mod(float64(product), 1))
	}
	out.HeadCell = p2stageQuantized(int32(w[4]), int32(w[5]), phase)
	out.TailCell = p2stageQuantized(int32(w[6]), int32(w[7]), phase)
	return out, nil
}
