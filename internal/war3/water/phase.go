package water

import "math"

// CompilePhase 按5EED50编译XY归一，不选择资源默认值。
func CompilePhase(r PhaseRules) (*PhaseDefinition, error) {
	if r.Cells <= 0 || r.TextureCount <= 0 || !finite(r.TextureRate) || r.TextureRate <= 0 {
		return nil, invalid("cells、帧数或贴图速率无效")
	}
	for axis := range 3 {
		if !finite(r.Min[axis]) || !finite(r.Max[axis]) || !finite(r.Rate[axis]) || r.Min[axis] > r.Max[axis] {
			return nil, invalid("相位向量或范围无效")
		}
	}
	d := &PhaseDefinition{min: r.Min, max: r.Max, rate: r.Rate, reverse: r.Reverse,
		count: r.TextureCount, offset: r.TextureOffset, textureRate: r.TextureRate}
	scale := nativeDiv(nativeInt(1), nativeMul(nativeInt(int64(r.Cells)), nativeInt(128)))
	for axis := range 2 {
		d.min[axis] = nativeStore(nativeMul(native32(r.Min[axis]), scale))
		d.max[axis] = nativeStore(nativeMul(native32(r.Max[axis]), scale))
		d.rate[axis] = nativeStore(nativeMul(native32(r.Rate[axis]), scale))
	}
	return d, nil
}

// InitialState 是原构造零态；不预先夹边或应用texOffset。
func (*PhaseDefinition) InitialState() PhaseState {
	return PhaseState{Direction: [3]int32{1, 1, 1}}
}

// Advance 只返回完整候选。调用失败不改previous，暂停应跳过本调用而非反复传0。
func (d *PhaseDefinition) Advance(previous PhaseState, deltaSeconds float32) (PhaseState, error) {
	if d == nil || d.count <= 0 {
		return PhaseState{}, invalid("相位定义未编译")
	}
	if !finite(deltaSeconds) || deltaSeconds < 0 || !finite(previous.TextureTime) || previous.TextureTime < 0 || previous.TextureIndex < 0 || previous.TextureIndex >= d.count {
		return PhaseState{}, invalid("相位时间、旧帧索引或delta无效")
	}
	for axis := range 3 {
		if !finite(previous.Offset[axis]) || previous.Direction[axis] != 1 && previous.Direction[axis] != -1 {
			return PhaseState{}, invalid("旧偏移或方向无效")
		}
	}
	next := previous
	for _, axis := range [...]int{2, 0, 1} {
		candidate := nativeAdd(native32(previous.Offset[axis]), nativeMul(nativeMul(native32(deltaSeconds), native32(d.rate[axis])), nativeInt(int64(previous.Direction[axis]))))
		if axis == 0 {
			// 5EFD1F/22先落f32，U边界重新加载；V/Z仍比较寄存器原值。
			candidate = native32(nativeStore(candidate))
		}
		value := nativeStore(candidate)
		if axis == 2 || d.reverse[axis] {
			if candidate.Cmp(native32(d.max[axis])) > 0 {
				value, next.Direction[axis] = d.max[axis], -1
			} else if candidate.Cmp(native32(d.min[axis])) < 0 {
				value, next.Direction[axis] = d.min[axis], 1
			}
		} else if candidate.Cmp(native32(d.max[axis])) > 0 {
			value = nativeStore(nativeSub(candidate, nativeInt(1)))
		} else if candidate.Cmp(native32(d.min[axis])) < 0 {
			value = nativeStore(nativeAdd(candidate, nativeInt(1)))
		}
		if !finite(value) {
			return PhaseState{}, invalid("偏移float32存储溢出")
		}
		next.Offset[axis] = value
	}
	time := nativeAdd(native32(previous.TextureTime), native32(deltaSeconds))
	next.TextureTime = nativeStore(time)
	if !finite(next.TextureTime) {
		return PhaseState{}, invalid("累计时间float32存储溢出")
	}
	period := nativeDiv(nativeInt(int64(d.count)), native32(d.textureRate))
	frequency := nativeDiv(nativeInt(1), period)
	cycle, err := nativeTruncate(nativeMul(frequency, time))
	if err != nil {
		return PhaseState{}, err
	}
	remainder := nativeSub(time, nativeMul(nativeInt(int64(cycle)), period))
	frame, err := nativeTruncate(nativeMul(nativeMul(remainder, frequency), nativeInt(int64(d.count))))
	if err != nil {
		return PhaseState{}, err
	}
	sum := int64(frame) + int64(d.offset)
	if sum < math.MinInt32 || sum > math.MaxInt32 {
		return PhaseState{}, invalid("贴图偏移加法溢出")
	}
	index := int32(sum) % d.count
	if index < 0 {
		return PhaseState{}, invalid("原有符号余数产生负贴图索引")
	}
	next.TextureIndex = index
	return next, nil
}
