package mdx

// 节点按NodeDomain选择KGTR/KGSC；TXAN仅由独立材质分派借用这里的纯数学。
func validClassicNodeDomain(domain ClassicNodeDomain) bool {
	return domain == ClassicNodeLegacy || domain == ClassicNodeGameArithmetic
}

func (t *classicTrack) nodePair(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32) (a, b *TrackKey, ratio float32, count int, step bool) {
	a, b, delta, period, count := t.selectedPair(time, sequences, globals)
	if count < 2 {
		step = count == 1
		return
	}
	// PRE2已准入的Sequence=-1组合保旧period，不虚构当前SEQS或新增拒绝。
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
		numerator := float32(delta)
		denominator := float32(den)
		ratio = float32(numerator / denominator)
	}
	return
}

func nodeHorner(c [4]float32, t float32) float32 {
	a := float32(c[0] * t)
	a = float32(a + c[1])
	a = float32(a * t)
	a = float32(a + c[2])
	a = float32(a * t)
	return float32(a + c[3])
}

func (t *classicTrack) nodeVector(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, fallback [3]float32, domain ClassicNodeDomain) [3]float32 {
	if domain == ClassicNodeLegacy {
		return t.vector(time, sequences, globals, fallback)
	}
	a, b, x, count, step := t.nodePair(time, sequences, globals)
	return t.nodeVectorPair(a, b, x, count, step, fallback)
}

func (t *classicTrack) nodeVectorPair(a, b *TrackKey, x float32, count int, step bool, fallback [3]float32) [3]float32 {
	if a == nil {
		return fallback
	}
	if count == 1 || step || t.interpolation == 0 {
		return [3]float32{a.Value[0], a.Value[1], a.Value[2]}
	}
	var out [3]float32
	if t.interpolation == 1 {
		s := float32(1 - x)
		for i := 0; i < min(t.dimensions, 3); i++ {
			right := float32(b.Value[i] * x)
			left := float32(s * a.Value[i])
			out[i] = float32(left + right)
		}
		return out
	}
	tables := [2][4][4]float32{
		{{2, -3, 0, 1}, {1, -2, 1, 0}, {1, -1, 0, 0}, {-2, 3, 0, 0}},
		{{-1, 3, -3, 1}, {3, -6, 3, 0}, {-3, 3, 0, 0}, {1, 0, 0, 0}},
	}
	var basis [4]float32
	for i := range basis {
		basis[i] = nodeHorner(tables[t.interpolation-2][i], x)
	}
	for i := 0; i < min(t.dimensions, 3); i++ {
		p0 := float32(a.Value[i] * basis[0])
		p1 := float32(a.OutTan[i] * basis[1])
		p2 := float32(b.InTan[i] * basis[2])
		p3 := float32(b.Value[i] * basis[3])
		sum := float32(p0 + p1)
		sum = float32(sum + p2)
		out[i] = float32(sum + p3)
	}
	return out
}
