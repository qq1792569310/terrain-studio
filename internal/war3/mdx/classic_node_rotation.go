package mdx

import "math"

// 节点KGRT使用77AE30的调用方初值；TXAN由材质分派借同核，Legacy仍走原rotation。
func (t *classicTrack) nodeRotation(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, domain ClassicNodeDomain) [4]float32 {
	value, _ := t.nodeRotationSample(time, sequences, globals, domain)
	return value
}

// 77AE30有pair即返回1，mode3保identity值也不取消实际矩阵调用。
func (t *classicTrack) nodeRotationSample(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, domain ClassicNodeDomain) ([4]float32, bool) {
	identity := [4]float32{0, 0, 0, 1}
	if domain != ClassicNodeGameArithmetic {
		return t.rotation(time, sequences, globals, identity), true
	}
	a, b, ratio, count, step := t.nodePair(time, sequences, globals)
	return t.nodeRotationPair(a, b, ratio, count, step), a != nil
}

func (t *classicTrack) nodeRotationPair(a, b *TrackKey, ratio float32, count int, step bool) [4]float32 {
	identity := [4]float32{0, 0, 0, 1}
	if a == nil {
		return identity
	}
	if count == 1 || step || t.interpolation == 0 {
		return a.Value
	}
	switch t.interpolation {
	case 1:
		return nodeQuaternionSlerp(a.Value, b.Value, ratio)
	case 2:
		// 883FA0先求切线临时量，再求端点临时量；原栈回写不改变源键。
		tangent := nodeQuaternionSlerp(a.OutTan, b.InTan, ratio)
		value := nodeQuaternionSlerp(a.Value, b.Value, ratio)
		s := float32(1 - ratio)
		twice := float32(ratio * float32(2))
		weight := float32(s * twice)
		return nodeQuaternionSlerp(value, tangent, weight)
	default:
		return identity
	}
}

// 883CA0的每个SSE落点显式转f32；CRT只按兼容ABI，不冒全libm逐bit。
func nodeQuaternionSlerp(a, b [4]float32, ratio float32) (out [4]float32) {
	y := float32(b[1] * a[1])
	x := float32(b[0] * a[0])
	dot := float32(x + y)
	z := float32(b[2] * a[2])
	dot = float32(dot + z)
	w := float32(b[3] * a[3])
	dot = float32(dot + w)
	// COMISS/JB将unordered也送入slerp，不能用普通小于判断替换。
	if !math.IsNaN(float64(dot)) && dot >= math.Float32frombits(0x3f666666) {
		var right [4]float32
		for i := range right {
			right[i] = float32(b[i] * ratio)
		}
		s := float32(1 - ratio)
		for i := range out {
			left := float32(a[i] * s)
			out[i] = float32(left + right[i])
		}
		y2 := float32(out[1] * out[1])
		x2 := float32(out[0] * out[0])
		length := float32(y2 + x2)
		z2 := float32(out[2] * out[2])
		length = float32(length + z2)
		w2 := float32(out[3] * out[3])
		length = float32(length + w2)
		root := float32(math.Sqrt(float64(length)))
		inverse := float32(float32(1) / root)
		for i := range out {
			out[i] = float32(out[i] * inverse)
		}
		return out
	}
	sign := float32(1)
	if dot < 0 {
		dot = math.Float32frombits(math.Float32bits(dot) ^ 0x80000000)
		sign = -1
	}
	dot2 := float32(dot * dot)
	rad := float32(float32(1) - dot2)
	absolute := float32(math.Abs(float64(rad)))
	sine := float32(math.Sqrt(float64(absolute)))
	absSine := float32(math.Abs(float64(sine)))
	// COMISS/JBE的unordered继续常规分支；仅有序的小S复制A。
	if !math.IsNaN(float64(absSine)) && absSine < math.Float32frombits(0x35000000) {
		return a
	}
	inverse := float32(float32(1) / sine)
	// 原先fld S、再fld dot；兼容CIatan2的C参数次序为atan2(S,dot)。
	theta := float32(math.Atan2(float64(sine), float64(dot)))
	s := float32(1 - ratio)
	angleA := float32(s * theta)
	sinA := float32(math.Sin(float64(angleA)))
	weightA := float32(sinA * inverse)
	angleB := float32(theta * ratio)
	sinB := float32(math.Sin(float64(angleB)))
	weightB := float32(sinB * inverse)
	weightB = float32(weightB * sign)
	for i := range out {
		right := float32(b[i] * weightB)
		left := float32(a[i] * weightA)
		out[i] = float32(left + right)
	}
	return out
}
