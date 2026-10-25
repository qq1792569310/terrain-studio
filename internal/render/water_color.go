package render

import "encoding/binary"

// 每步整数除255必须独立；先合并成浮点乘法会改变已发布顶点色。
func waterVertexColor(t waterType, depth float32, object [3]byte) ([4]byte, error) {
	c, err := t.depth.Color(depth)
	if err != nil {
		return [4]byte{}, err
	}
	for i := 0; i < 4; i++ {
		c[i] = byte(uint32(c[i]) * uint32(t.definition.GlobalRGBA[i]) / 255)
	}
	for i := 0; i < 3; i++ {
		c[i] = byte(uint32(c[i]) * uint32(object[i]) / 255)
	}
	return c, nil
}

// 使用原静态XY及Object行，不用water waveZ、地表shade贴图或bshd texel代替。
func waterObjectRGB(s *sceneData, x, y float32, patch map[uint32][7]byte) [3]byte {
	c, err := waterObjectRGBChecked(s, x, y, patch)
	if err != nil {
		// 旧无error的私有dense便捷入口不能把未知悄悄变成黑色；生产用Checked。
		panic(err)
	}
	return c
}

func waterObjectRGBChecked(s *sceneData, x, y float32, patch map[uint32][7]byte) ([3]byte, error) {
	t := s.terrain
	cx, cy := t.objectCell(x, y)
	row, index := 2, 0
	if cx < 0 || cy < 0 || cx >= int(t.source.Width)-1 || cy >= int(t.source.Height)-1 {
		index = 255
	} else {
		at := uint32((cx + cy*int(t.source.Width)) & 0x3ffff)
		if uint64(at) >= t.nativeGroundView(patch).PointCount() {
			index = 255
		} else {
			if s.shade.source.ShadowEnabled {
				p, err := t.nativeGroundView(patch).Project(at, [7]byte{0, 0, 0, 0x40, 0x80})
				if err != nil {
					return [3]byte{}, err
				}
				if p[4]&0x80 != 0 || binary.LittleEndian.Uint16(p[2:4])&0x4000 != 0 {
					row = 3
				}
			}
		}
	}
	c := s.shade.source.LUT[row][index]
	return [3]byte{c[0], c[1], c[2]}, nil
}
