package render

// 每步整数除255必须独立；先合并成浮点乘法会改变已发布顶点色。
// R89g：Game水面顶点色只有构建期深度LUT与绘制期全局水色两段（batch03 §2：
// water_build_layer_mesh写LUT，sub_6F72F6E0逐顶点×CTerrain+0x324/255）；ObjectLUT属KKWE，不乘。
func waterVertexColor(t waterType, depth float32) ([4]byte, error) {
	c, err := t.depth.Color(depth)
	if err != nil {
		return [4]byte{}, err
	}
	for i := 0; i < 4; i++ {
		c[i] = byte(uint32(c[i]) * uint32(t.definition.GlobalRGBA[i]) / 255)
	}
	return c, nil
}
