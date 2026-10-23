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
	if len(n.Normal) != len(n.Position) {
		return fault(InvalidInput, "normalLines", "位置与normal数量不一致")
	}
	out := &NormalGeometry{Position: make([]Vec3, len(n.Position)*2), Indices: make([]uint16, len(n.Position)*2), Normal: Vec3{0, 0, 1}, NativeTopology: 1, TextureObject: key}
	for i, p := range n.Position {
		for a := range p {
			if !finite(p[a]) || !finite(n.Normal[i][a]) {
				return fault(UnsupportedDomain, "normalLines", "原辅助线输入非有限")
			}
		}
		x, y, z := n32(n.Normal[i][0]), n32(n.Normal[i][1]), n32(n.Normal[i][2])
		// 5809DE起先按z²+y²+x²归一；x留栈，y/z各自先落float32，不能复用通用norm。
		length := add(add(mul(z, z), mul(y, y)), mul(x, x))
		if length.Sign() <= 0 {
			return fault(UnsupportedDomain, "normalLines", "原辅助线normal零长度")
		}
		inv := div(ni(1), sqr(length))
		nx := mul(x, inv)
		ny, nz := n32(store(mul(y, inv))), n32(store(mul(z, inv)))
		// 822310静态128乘原0.25；x用仍在栈中的长度，y/z用其float32副本。
		scale := mul(ni(128), n32(.25))
		scale32 := n32(store(scale))
		end := Vec3{store(add(mul(scale, nx), n32(p[0]))), store(add(mul(ny, scale32), n32(p[1]))), store(add(mul(nz, scale32), n32(p[2])))}
		for _, v := range end {
			if !finite(v) {
				return fault(UnsupportedDomain, "normalLines", "原辅助线端点非有限")
			}
		}
		out.Position[i] = p
		out.Position[i+len(n.Position)] = end
		out.Indices[i*2] = uint16(i)
		out.Indices[i*2+1] = uint16(i + len(n.Position))
	}
	n.NormalLines = out
	return nil
}
