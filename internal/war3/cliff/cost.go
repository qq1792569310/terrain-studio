package cliff

import (
	"unsafe"
)

func checkedAdd(a, b uint64) (uint64, error) {
	if b > ^uint64(0)-a {
		return 0, fault(CapacityExceeded, "cost", "加法溢出")
	}
	return a + b, nil
}
func checkedMul(a, b uint64) (uint64, error) {
	if a != 0 && b > ^uint64(0)/a {
		return 0, fault(CapacityExceeded, "cost", "乘法溢出")
	}
	return a * b, nil
}

// 旧输入保留字段以兼容调用方；内存大小不再参与准入。
func checkLimits(Limits) error      { return nil }
func costWithin(Cost, Limits) error { return nil }
func EstimateCold(in ColdInput) (Cost, error) {
	var c Cost
	if in.Selection == nil || in.Layout == nil {
		return c, fault(InvalidInput, "estimate", "冷输入为空")
	}
	if e := validateSnapshot(in.Layout, in.Snapshot); e != nil {
		return c, e
	}
	if e := checkLimits(in.Limits); e != nil {
		return c, e
	}
	r, e := prepareSources(in)
	if e != nil {
		return c, e
	}
	merge, e := in.Selection.plan.profile.MergeSingleLayer()
	if e != nil {
		return c, e
	}
	type mergeKey struct {
		chunk   ChunkID
		texture TextureObjectKey
	}
	mergedVertices := map[mergeKey]uint64{}
	for _, p := range in.Selection.slots {
		src := r.models[p.model]
		eligible := merge && p.range4[0] == p.range4[2] && p.range4[1] == p.range4[3]
		for _, g := range src.Geosets {
			eligible = eligible && len(src.Materials[g.MaterialID].Layers) == 1
		}
		for _, g := range src.Geosets {
			verts := uint64(len(g.Position))
			if eligible {
				layer := src.Materials[g.MaterialID].Layers[0]
				key := mergeKey{p.chunk, r.textures[[2]uint32{uint32(p.model), uint32(layer.TextureID)}]}
				total, err := checkedAdd(mergedVertices[key], verts)
				if err != nil {
					return c, err
				}
				limit := uint64(65536)
				if in.Selection.plan.profile.DebugNormals {
					limit = 32768
				}
				if total > limit {
					return c, fault(CapacityExceeded, "estimate", "合批及normal线u16容量预检失败")
				}
				mergedVertices[key] = total
			}
			var indices uint64
			for _, prim := range g.Primitives {
				indices += uint64(len(prim.Indices)) + 3
			}
			layers := uint64(len(src.Materials[g.MaterialID].Layers))
			c.LayerVertexCount += verts * layers
			c.IndexCount += indices * layers
			c.ReceiverVertexCount += verts
			c.ReceiverIndexCount += indices
			if in.Selection.plan.profile.DebugNormals {
				if verts > 32768 {
					return c, fault(CapacityExceeded, "estimate", "normal线u16容量不足")
				}
				c.NormalLineVertexCount += verts * 2
				c.NormalLineIndexCount += verts * 2
			}
		}
	}
	if e := costWithin(c, in.Limits); e != nil {
		return c, e
	}
	return c, nil
}
func chunkOwned(*chunkState) uint64 { return 0 }
func geometryCost(c *chunkState) Cost {
	out := Cost{OwnedBytes: chunkOwned(c)}
	out.ExportBytes = uint64(unsafe.Sizeof(ChunkGeometry{})) + uint64(len(c.slots))*uint64(unsafe.Sizeof(SlotGeometry{}))
	for _, s := range c.slots {
		out.ExportBytes += uint64(len(s.geometry.Nodes)) * uint64(unsafe.Sizeof(NodeGeometry{}))
		for _, n := range s.geometry.Nodes {
			out.ExportBytes += uint64(len(n.Position)+len(n.Normal))*12 + uint64(len(n.ShadeUV))*8
			out.ReceiverVertexCount += uint64(len(n.Position))
			for _, p := range n.Primitives {
				out.ReceiverIndexCount += uint64(len(p.Indices))
				out.ExportBytes += uint64(unsafe.Sizeof(PrimitiveGeometry{})) + uint64(len(p.Indices))*2
			}
			for _, m := range n.Materials {
				out.ExportBytes += uint64(unsafe.Sizeof(MaterialGeometry{})) + uint64(len(m.UV))*8
				out.LayerVertexCount += uint64(len(n.Position))
				for _, p := range m.Primitives {
					out.IndexCount += uint64(len(p.Indices))
					out.ExportBytes += uint64(unsafe.Sizeof(PrimitiveGeometry{})) + uint64(len(p.Indices))*2
				}
			}
			if n.NormalLines != nil {
				out.ExportBytes += uint64(unsafe.Sizeof(NormalGeometry{})) + uint64(len(n.NormalLines.Position))*12 + uint64(len(n.NormalLines.Indices))*2
				out.NormalLineVertexCount += uint64(len(n.NormalLines.Position))
				out.NormalLineIndexCount += uint64(len(n.NormalLines.Indices))
			}
		}
	}
	return out
}

// 完整缓存账用实际删除/新增chunk的几何账增量维护。
func topologyAddCost(dst *Cost, c Cost, remove bool) {
	a := []*uint64{&dst.OwnedBytes, &dst.ExportBytes, &dst.LayerVertexCount, &dst.IndexCount, &dst.ReceiverVertexCount, &dst.ReceiverIndexCount, &dst.NormalLineVertexCount, &dst.NormalLineIndexCount}
	b := []uint64{c.OwnedBytes, c.ExportBytes, c.LayerVertexCount, c.IndexCount, c.ReceiverVertexCount, c.ReceiverIndexCount, c.NormalLineVertexCount, c.NormalLineIndexCount}
	for i := range a {
		if remove {
			*a[i] -= b[i]
		} else {
			*a[i] += b[i]
		}
	}
}
