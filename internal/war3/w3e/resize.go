package w3e

import "encoding/binary"

// Resize 四边各扩／缩若干格（正扩负缩），返回新地形；原地形不变。
// 新角点从最近旧角点钳取复制完整七字节（高度、水、纹理、崖层、荒芜等），
// 只清坡道位，避免把坡道沿平地外延；地面变体沿用钳取值。中心随左／下边移动，
// 世界坐标保持绝对不变（HiveWE terrain.resize 做法）。
func (t *Terrain) Resize(left, right, bottom, top int) *Terrain {
	out := *t
	out.GroundIDs = append([][4]byte(nil), t.GroundIDs...)
	out.CliffIDs = append([][4]byte(nil), t.CliffIDs...)
	w, h := int(t.Width), int(t.Height)
	nw, nh := w+left+right, h+bottom+top
	out.Width, out.Height = int32(nw), int32(nh)
	out.CenterX = t.CenterX - float32(left*128)
	out.CenterY = t.CenterY - float32(bottom*128)
	out.Points = make([]byte, nw*nh*TPBytes)
	for y := 0; y < nh; y++ {
		oy := min(max(y-bottom, 0), h-1)
		for x := 0; x < nw; x++ {
			ox := min(max(x-left, 0), w-1)
			p := out.Points[(y*nw+x)*TPBytes:][:TPBytes]
			copy(p, t.Points[(oy*w+ox)*TPBytes:][:TPBytes])
			if ox != x-left || oy != y-bottom {
				p[4] &^= RampFlag
			}
		}
	}
	return &out
}

// SetMapEdges 按四边不可玩格数重写全部角点水字 0x4000（地图边缘位）。
// 一格以其左下角点为准，所以右／上非零时多含一列角点（HiveWE set_unplayable_boundaries）；
// 最后一行／列角点不是任何格的左下角，按实图（LostTemple、刷刷刷）一律清零。
func (t *Terrain) SetMapEdges(left, right, bottom, top int) {
	w, h := int(t.Width), int(t.Height)
	if right > 0 {
		right++
	}
	if top > 0 {
		top++
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := t.Points[(y*w+x)*TPBytes:]
			word := binary.LittleEndian.Uint16(p[2:]) &^ BoundaryFlag
			if x < w-1 && y < h-1 && (x < left || x >= w-right || y < bottom || y >= h-top) {
				word |= BoundaryFlag
			}
			binary.LittleEndian.PutUint16(p[2:], word)
		}
	}
}
