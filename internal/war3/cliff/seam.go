package cliff

import (
	"math/big"
	"terrainstudiokaijuv3/internal/war3/special"
)

func coldSeams(l *GridLayout, chunks map[ChunkID]*chunkState, definitions ...*special.Definition) error {
	var runtime *special.Definition
	if len(definitions) > 0 {
		runtime = definitions[0]
	}
	for _, id := range l.ColdChunkOrder() {
		c := chunks[id]
		for i := range c.slots {
			a := &c.slots[i]
			r := a.geometry.Range
			for _, xy := range [2][2]int{{int(r[1]) - 1, int(r[0])}, {int(r[1]), int(r[0]) - 1}} {
				b, e := specialSlotLookup(l, chunks, runtime, xy[0], xy[1])
				if e != nil {
					return e
				}
				if b != nil && b != a {
					if e := seamPair(a, b); e != nil {
						return e
					}
				}
			}
		}
	}
	return nil
}
func seamPair(a, b *slotState) error {
	for nodeIndex := range a.geometry.Nodes {
		node := &a.geometry.Nodes[nodeIndex]
		for vi, p := range node.Position {
			refs := []*Vec3{&node.Normal[vi]}
			for _, slot := range []*slotState{a, b} {
				for n := range slot.geometry.Nodes {
					other := &slot.geometry.Nodes[n]
					for v, q := range other.Position {
						if slot == a && n == nodeIndex && v == vi {
							continue
						}
						// float64预筛：输入是精确float32，平方和相对误差约1e-15；只有贴近阈值4时才走原高精度比较，结果相同。
						fx, fy, fz := float64(p[0])-float64(q[0]), float64(p[1])-float64(q[1]), float64(p[2])-float64(q[2])
						if f := fz*fz + fy*fy + fx*fx; f > 4+1e-9 {
							continue
						} else if f >= 4-1e-9 {
							dx, dy, dz := sub(n32(p[0]), n32(q[0])), sub(n32(p[1]), n32(q[1])), sub(n32(p[2]), n32(q[2]))
							if add(add(mul(dz, dz), mul(dy, dy)), mul(dx, dx)).Cmp(ni64Four()) > 0 {
								continue
							}
						}
						refs = append(refs, &other.Normal[v])
					}
				}
			}
			if len(refs) < 2 {
				continue
			}
			sum := [3]*big.Float{ni(0), ni(0), ni(0)}
			for _, r := range refs {
				for j := range sum {
					sum[j] = add(sum[j], n32(r[j]))
				}
			}
			zs := store(sum[2])
			length := add(add(mul(sum[2], sum[2]), mul(sum[1], sum[1])), mul(sum[0], sum[0]))
			if length.Sign() <= 0 {
				return fault(UnsupportedDomain, "seam", "原接缝零长度")
			}
			inv := div(ni(1), sqr(length))
			inv32 := store(inv)
			n := Vec3{store(mul(sum[0], inv)), store(mul(sum[1], n32(inv32))), store(mul(n32(zs), n32(inv32)))}
			for _, r := range refs {
				*r = n
			}
		}
	}
	return nil
}
func ni64Four() *big.Float { return ni(4) }

// 热拓扑接缝只复制可写法线，旧slot/base/primitive保不可变共享。
func copyChunkForNormals(c *chunkState) *chunkState {
	if c == nil {
		return nil
	}
	n := *c
	n.slots = append([]slotState(nil), c.slots...)
	for i := range n.slots {
		n.slots[i].geometry.Nodes = append([]NodeGeometry(nil), c.slots[i].geometry.Nodes...)
		for j := range n.slots[i].geometry.Nodes {
			n.slots[i].geometry.Nodes[j].Normal = append([]Vec3(nil), c.slots[i].geometry.Nodes[j].Normal...)
		}
	}
	return &n
}
