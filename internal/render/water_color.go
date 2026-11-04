package render

// 两次整数除255独立截断；返回的基色用于合法LUT重绑，不能反除已量化最终色。
func waterVertexColor(t waterType, depth float32, object [3]byte) (base, color [4]byte, err error) {
	base, err = t.depth.Color(depth)
	if err != nil {
		return [4]byte{}, [4]byte{}, err
	}
	for i := 0; i < 4; i++ {
		base[i] = byte(uint32(base[i]) * uint32(t.definition.GlobalRGBA[i]) / 255)
	}
	return base, waterObjectColor(base, object), nil
}

// Game原调用强制Object alpha为255；共享LUT本身及水上影子的depth-only alpha不改。
func waterObjectColor(base [4]byte, object [3]byte) [4]byte {
	for i := range object {
		base[i] = byte(uint32(base[i]) * uint32(object[i]) / 255)
	}
	return base
}
