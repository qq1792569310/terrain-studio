package cliff

func normalLines(n *NodeGeometry, enabled bool, key TextureObjectKey) error {
	if !enabled {
		n.NormalLines = nil
		return nil
	}
	if len(n.Position) > 32768 {
		return fault(CapacityExceeded, "normalLines", "原u16两端点容量不足")
	}
	if key == (TextureObjectKey{}) {
		return fault(MissingResource, "normalLines", "stock12对象未绑定")
	}
	out := &NormalGeometry{Position: make([]Vec3, len(n.Position)*2), Indices: make([]uint16, len(n.Position)*2), Normal: Vec3{0, 0, 1}, NativeTopology: 1, TextureObject: key}
	for i, p := range n.Position {
		out.Position[i] = p
		for a := range p {
			out.Position[i+len(n.Position)][a] = store(add(mul(n32(n.Normal[i][a]), ni(32)), n32(p[a])))
		}
		out.Indices[i*2] = uint16(i)
		out.Indices[i*2+1] = uint16(i + len(n.Position))
	}
	n.NormalLines = out
	return nil
}
