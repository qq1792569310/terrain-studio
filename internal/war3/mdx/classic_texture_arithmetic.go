package mdx

// TXAN只按实际材质域选数学，不改变节点域、共同publication或FX执行策略。
func (t *classicTrack) texturePair(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, material ClassicMaterialDomain) (a, b *TrackKey, ratio float32, count int, step bool) {
	if material == ClassicMaterialGameD3D9 {
		return t.nodePair(time, sequences, globals)
	}
	return t.pair(time, sequences, globals)
}

func (t *classicTrack) textureVector(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, fallback [3]float32, material ClassicMaterialDomain) [3]float32 {
	if material == ClassicMaterialGameD3D9 {
		// 常量仅选择已证纯核，实际Definition.NodeDomain仍由原入口保存。
		return t.nodeVector(time, sequences, globals, fallback, ClassicNodeGameArithmetic)
	}
	return t.vector(time, sequences, globals, fallback)
}

func (t *classicTrack) textureRotation(time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, material ClassicMaterialDomain) [4]float32 {
	if material == ClassicMaterialGameD3D9 {
		return t.nodeRotation(time, sequences, globals, ClassicNodeGameArithmetic)
	}
	return t.rotation(time, sequences, globals, [4]float32{0, 0, 0, 1})
}
