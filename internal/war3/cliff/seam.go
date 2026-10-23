package cliff

import "math/big"

func coldSeams(l *GridLayout, chunks map[ChunkID]*chunkState) error {
	lookup := func(x, y int) *slotState {
		if x < 0 || y < 0 || x >= int(l.info.CellWidth) || y >= int(l.info.CellHeight) {
			return nil
		}
		id := l.cellChunk(CellID(y*int(l.info.CellWidth) + x))
		c := chunks[id]
		for i := range c.slots {
			r := c.slots[i].geometry.Range
			if uint32(x) >= min(r[1], r[3]) && uint32(x) <= max(r[1], r[3]) && uint32(y) >= min(r[0], r[2]) && uint32(y) <= max(r[0], r[2]) {
				return &c.slots[i]
			}
		}
		return nil
	}
	for _, id := range l.ColdChunkOrder() {
		c := chunks[id]
		for i := range c.slots {
			a := &c.slots[i]
			r := a.geometry.Range
			for _, xy := range [2][2]int{{int(r[1]) - 1, int(r[0])}, {int(r[1]), int(r[0]) - 1}} {
				b := lookup(xy[0], xy[1])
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
						dx, dy, dz := sub(n32(p[0]), n32(q[0])), sub(n32(p[1]), n32(q[1])), sub(n32(p[2]), n32(q[2]))
						d := add(add(mul(dz, dz), mul(dy, dy)), mul(dx, dx))
						if d.Cmp(ni64Four()) <= 0 {
							refs = append(refs, &other.Normal[v])
						}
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
