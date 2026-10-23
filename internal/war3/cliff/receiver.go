package cliff

import "math/big"

func (l *GridLayout) GroundReceiverUV(chunk ChunkID, point PointID) (Vec2, error) {
	x, y, e := l.chunk(chunk)
	if e != nil {
		return Vec2{}, e
	}
	if !l.validPoint(point) {
		return Vec2{}, fault(InvalidInput, "receiver", "点越界")
	}
	x0, y0 := x*4, y*4
	nx, ny := min(uint32(4), l.info.CellWidth-x0), min(uint32(4), l.info.CellHeight-y0)
	px, py := uint32(point)%l.info.Width, uint32(point)/l.info.Width
	if px < x0 || py < y0 || px > x0+nx || py > y0+ny {
		return Vec2{}, fault(InvalidInput, "receiver", "点不在chunk")
	}
	ix, iy := store(div(ni(1), ni(int64(nx)))), store(div(ni(1), ni(int64(ny))))
	return Vec2{receiverComponent(ni(int64(px-x0)), ix), receiverComponent(ni(int64(py-y0)), iy)}, nil
}
func receiverComponent(v *big.Float, reciprocal float32) float32 {
	return store(add(mul(mul(v, n32(reciprocal)), n32(.9375)), n32(.0390625)))
}
func nodeReceiver(l *GridLayout, chunk ChunkID, n *NodeGeometry, profile Profile) error {
	base, e := l.NativeChunkBase(chunk)
	if e != nil {
		return e
	}
	if !finite(profile.CliffReceiverSpan[0]) || !finite(profile.CliffReceiverSpan[1]) || profile.CliffReceiverSpan[0] <= 0 || profile.CliffReceiverSpan[1] <= 0 {
		return fault(InvalidInput, "receiver", "专用跨度无效")
	}
	rx, ry := store(div(ni(1), n32(profile.CliffReceiverSpan[0]))), store(div(ni(1), n32(profile.CliffReceiverSpan[1])))
	n.ShadeUV = make([]Vec2, len(n.Position))
	for i, p := range n.Position {
		n.ShadeUV[i] = Vec2{receiverComponent(sub(n32(p[0]), n32(base[0])), rx), receiverComponent(sub(n32(p[1]), n32(base[1])), ry)}
	}
	return nil
}
