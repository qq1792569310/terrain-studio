package cliff

func mergeEligible(s slotState) bool {
	r := s.geometry.Range
	if r[0] != r[2] || r[1] != r[3] {
		return false
	}
	for _, n := range s.geometry.Nodes {
		if len(n.Materials) != 1 {
			return false
		}
	}
	return true
}
func mergeChunk(c *chunkState, l *GridLayout) error {
	var keep []slotState
	var sources []slotState
	var region [4]uint32
	minimum := int32(0)
	for _, s := range c.slots {
		if !mergeEligible(s) {
			keep = append(keep, s)
			continue
		}
		if len(sources) == 0 {
			region = s.geometry.Range
			minimum = s.plan.minimum
		} else {
			region[0] = min(region[0], s.geometry.Range[0])
			region[1] = min(region[1], s.geometry.Range[1])
			region[2] = max(region[2], s.geometry.Range[2])
			region[3] = max(region[3], s.geometry.Range[3])
			minimum = min(minimum, s.plan.minimum)
		}
		sources = append(sources, s)
	}
	if len(sources) == 0 {
		return nil
	}
	combined := slotState{plan: slotPlan{chunk: c.geometry.Chunk, minimum: minimum, range4: region}, geometry: SlotGeometry{SlotID: uint32(len(keep)), Range: region, Merged: true}}
	anchor, e := slotAnchor(l, combined.plan)
	if e != nil {
		return e
	}
	combined.anchor = anchor
	var keys []TextureObjectKey
	for _, source := range sources {
		for ni, node := range source.geometry.Nodes {
			key := node.Materials[0].TextureObject
			group := -1
			for i, k := range keys {
				if k == key {
					group = i
					break
				}
			}
			if group < 0 {
				group = len(keys)
				keys = append(keys, key)
				n := node
				n.NodeID = uint32(group)
				n.Position = nil
				n.Normal = nil
				n.Primitives = nil
				n.ShadeUV = nil
				n.NormalLines = nil
				n.Materials = []MaterialGeometry{node.Materials[0]}
				n.Materials[0].UV = nil
				n.Materials[0].Primitives = nil
				combined.geometry.Nodes = append(combined.geometry.Nodes, n)
				combined.base = append(combined.base, nil)
				combined.cold = append(combined.cold, nil)
			}
			target := &combined.geometry.Nodes[group]
			offset := len(target.Position)
			if offset+len(node.Position) > 65536 {
				return fault(CapacityExceeded, "merge", "原u16合并顶点容量不足")
			}
			for _, p := range source.base[ni] {
				p[0] = store(sub(n32(p[0]), n32(float32(int64(source.geometry.Range[0])-int64(region[0]))*128)))
				p[1] = store(add(n32(float32(int64(source.geometry.Range[1])-int64(region[1]))*128), n32(p[1])))
				p[2] = store(add(n32(float32(source.plan.minimum-minimum)*128), n32(p[2])))
				combined.base[group] = append(combined.base[group], p)
			}
			target.Position = append(target.Position, node.Position...)
			target.Normal = append(target.Normal, node.Normal...)
			combined.cold[group] = append(combined.cold[group], source.cold[ni]...)
			target.Materials[0].UV = append(target.Materials[0].UV, node.Materials[0].UV...)
			for _, p := range node.Primitives {
				at := -1
				for i, q := range target.Primitives {
					if q.NativeTopology == p.NativeTopology {
						at = i
						break
					}
				}
				if at < 0 {
					at = len(target.Primitives)
					q := p
					q.SourcePrimitive = uint32(at)
					q.Indices = nil
					target.Primitives = append(target.Primitives, q)
				}
				dst := &target.Primitives[at]
				if p.NativeTopology == 4 && len(dst.Indices) > 0 {
					if len(p.Indices) == 0 {
						return fault(MalformedResource, "merge", "strip首索引缺失")
					}
					old := len(dst.Indices)
					dst.Indices = append(dst.Indices, dst.Indices[old-1], uint16(offset+int(p.Indices[0])))
					if old&1 != 0 {
						dst.Indices = append(dst.Indices, uint16(offset+int(p.Indices[0])))
					}
				}
				for _, i := range p.Indices {
					v := offset + int(i)
					if v > 65535 {
						return fault(CapacityExceeded, "merge", "原u16索引偏移会回绕")
					}
					dst.Indices = append(dst.Indices, uint16(v))
				}
			}
		}
	}
	for i := range combined.geometry.Nodes {
		combined.geometry.Nodes[i].Materials[0].Primitives = clonePrimitives(combined.geometry.Nodes[i].Primitives)
	}
	if len(combined.geometry.Nodes) > 0 {
		keep = append(keep, combined)
	}
	c.slots = keep
	for i := range c.slots {
		c.slots[i].geometry.SlotID = uint32(i)
	}
	return nil
}
