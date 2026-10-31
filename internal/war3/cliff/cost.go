package cliff

import (
	"fmt"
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
func checkLimits(l Limits) error {
	if l.MaxOwnedBytes == 0 || l.MaxExportBytes == 0 || l.MaxOwnedBytes > InstanceBudgetBytes || l.MaxExportBytes > InstanceBudgetBytes {
		return fault(InvalidInput, "limits", "必须给出受联合上限约束的正预算")
	}
	return nil
}
func costWithin(c Cost, l Limits) error {
	if e := checkLimits(l); e != nil {
		return e
	}
	if c.OwnedBytes > l.MaxOwnedBytes || c.ExportBytes > l.MaxExportBytes {
		return fault(CapacityExceeded, "cost", fmt.Sprintf("实例或导出预算不足：Owned=%d Export=%d MaxOwned=%d MaxExport=%d OwnedMax=%t", c.OwnedBytes, c.ExportBytes, l.MaxOwnedBytes, l.MaxExportBytes, c.OwnedBytes == ^uint64(0)))
	}
	n, e := checkedAdd(c.LayerVertexCount, c.ReceiverVertexCount)
	if e != nil {
		return e
	}
	n, e = checkedAdd(n, c.NormalLineVertexCount)
	if e != nil {
		return e
	}
	vb, e := checkedMul(n, 108)
	if e != nil {
		return e
	}
	n, e = checkedAdd(c.IndexCount, c.ReceiverIndexCount)
	if e != nil {
		return e
	}
	n, e = checkedAdd(n, c.NormalLineIndexCount)
	if e != nil {
		return e
	}
	ib, e := checkedMul(n, 4)
	if e != nil {
		return e
	}
	total, e := checkedAdd(c.OwnedBytes, c.ExportBytes)
	if e != nil {
		return e
	}
	total, e = checkedAdd(total, vb)
	if e != nil {
		return e
	}
	total, e = checkedAdd(total, ib)
	if e != nil {
		return e
	}
	if total > InstanceBudgetBytes {
		return fault(CapacityExceeded, "cost", "A实例/CPU导出/三类GPU联合预算不足")
	}
	return nil
}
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
	n := uint64(in.Layout.info.Width) * uint64(in.Layout.info.Height)
	v, e := checkedMul(n, 256)
	if e != nil {
		return c, e
	}
	c.OwnedBytes = v
	chunks := uint64(in.Layout.info.ChunkWidth) * uint64(in.Layout.info.ChunkHeight)
	c.ExportBytes, e = checkedMul(chunks, uint64(unsafe.Sizeof(ChunkGeometry{})))
	if e != nil {
		return c, e
	}
	infos := map[ModelID]uint64{}
	for _, m := range in.Resources.Models {
		if m.Source == nil {
			return c, fault(MissingResource, "estimate", "源为空")
		}
		infos[m.ID] = m.Source.Info().RetainedBytes
	}
	for _, p := range in.Selection.slots {
		size, ok := infos[p.model]
		if !ok {
			return c, fault(MissingResource, "estimate", "选中模型未准备")
		}
		v, e = checkedMul(size, 8)
		if e != nil {
			return c, e
		}
		v, e = checkedAdd(v, 2048)
		if e != nil {
			return c, e
		}
		c.OwnedBytes, e = checkedAdd(c.OwnedBytes, v)
		if e != nil {
			return c, e
		}
		v, e = checkedMul(size, 4)
		if e != nil {
			return c, e
		}
		v, e = checkedAdd(v, 1024)
		if e != nil {
			return c, e
		}
		c.ExportBytes, e = checkedAdd(c.ExportBytes, v)
		if e != nil {
			return c, e
		}
	}
	// 先约束全部复制预留，才允许调用opaque源的自有Export。
	if c.OwnedBytes > in.Limits.MaxOwnedBytes || c.ExportBytes > in.Limits.MaxExportBytes {
		return c, fault(CapacityExceeded, "estimate", "冷复制预留超过预算")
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
func chunkOwned(c *chunkState) uint64 {
	n := uint64(unsafe.Sizeof(chunkState{})) + uint64(len(c.slots))*uint64(unsafe.Sizeof(slotState{})) + uint64(len(c.geometry.Slots))*uint64(unsafe.Sizeof(SlotGeometry{}))
	for _, s := range c.slots {
		n += uint64(len(s.plan.specialPath))
		n += uint64(len(s.base)+len(s.cold)+len(s.hot))*24 + uint64(len(s.geometry.Nodes))*uint64(unsafe.Sizeof(NodeGeometry{}))
		for i, v := range s.geometry.Nodes {
			n += uint64(len(v.Position)+len(v.Normal)+len(s.base[i]))*12 + uint64(len(v.ShadeUV))*8
			if i < len(s.cold) {
				n += uint64(len(s.cold[i])) * uint64(unsafe.Sizeof(vertexRead{}))
			}
			if i < len(s.hot) {
				n += uint64(len(s.hot[i])) * uint64(unsafe.Sizeof(vertexRead{}))
			}
			for _, p := range v.Primitives {
				n += uint64(unsafe.Sizeof(PrimitiveGeometry{})) + uint64(len(p.Indices))*2
			}
			for _, m := range v.Materials {
				n += uint64(unsafe.Sizeof(MaterialGeometry{})) + uint64(len(m.UV))*8
				for _, p := range m.Primitives {
					n += uint64(unsafe.Sizeof(PrimitiveGeometry{})) + uint64(len(p.Indices))*2
				}
			}
			if v.NormalLines != nil {
				n += uint64(unsafe.Sizeof(NormalGeometry{})) + uint64(len(v.NormalLines.Position))*12 + uint64(len(v.NormalLines.Indices))*2
			}
		}
	}
	return n
}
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
