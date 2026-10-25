package cliff

import (
	"math"
	"sort"
	"unsafe"
)

func validateUpdate(s *State, in UpdateInput) ([]PointID, []PointID, error) {
	if s == nil || in.Before.Stamp != s.stamp || in.Next.DocumentID != s.stamp.DocumentID || in.Next.SourceSHA != s.stamp.SourceSHA || in.Next.Revision < s.stamp.Revision {
		return nil, nil, fault(IdentityMismatch, "height", "地形身份或版本不符")
	}
	if len(in.Changes) > 0 && in.Next.Revision == s.stamp.Revision && !validAuthorBatch(s, in) {
		return nil, nil, fault(IdentityMismatch, "height", "真实变更未推进版本")
	}
	if e := validateSnapshot(s.layout, in.Before); e != nil {
		return nil, nil, e
	}
	bound, m, e := ruleIdentity(in.Before.Ground)
	if e != nil {
		return nil, nil, e
	}
	if bound != s.bound || m != s.minimum {
		return nil, nil, fault(IdentityMismatch, "height", "实际ground规则语义漂移")
	}
	if e := checkLimits(in.Limits); e != nil {
		return nil, nil, e
	}
	if !snapshotOverlayCount(in) {
		return nil, nil, fault(InvalidInput, "height", "overlay与完整净证键不相等")
	}
	seen := map[PointID]bool{}
	var height, material []PointID
	for _, c := range in.Changes {
		if !s.layout.validPoint(c.Index) || seen[c.Index] {
			return nil, nil, fault(InvalidInput, "height", "重复或越界点")
		}
		seen[c.Index] = true
		old, e := snapshotBefore(s, in, c.Index)
		if e != nil {
			return nil, nil, e
		}
		if old != c.Before {
			return nil, nil, fault(IdentityMismatch, "height", "Before不匹配")
		}
		if s.catalog != nil && s.native == nil && pageGet(s.authorPages, uint32(c.Index)) != c.Before {
			return nil, nil, fault(IdentityMismatch, "height", "绑定作者页与真实Before不符")
		}
		p, e := snapshotAfter(in, c.Index)
		if e != nil {
			return nil, nil, e
		}
		if p != c.After {
			return nil, nil, fault(IdentityMismatch, "height", "After与overlay不匹配")
		}
		var x [7]byte
		for i := range x {
			x[i] = c.Before[i] ^ c.After[i]
		}
		if x[1]&0xc0 != 0 || x[2] != 0 || x[3] != 0 || x[4]&^byte(0x2f) != 0 || x[5]&^byte(0x1f) != 0 || x[6] != 0 {
			return nil, nil, fault(UnsupportedDomain, "height", "超出低14或既有material净证")
		}
		if x[0] != 0 || x[1]&0x3f != 0 {
			height = append(height, c.Index)
		}
		if x[4] != 0 || x[5] != 0 {
			material = append(material, c.Index)
		}
	}
	return height, material, nil
}
func EstimateHeightUpdate(s *State, in UpdateInput) (Cost, error) {
	return guardNativeRead(func() (Cost, error) { return estimateHeightUpdate(s, in, true) })
}
func estimateHeightUpdate(s *State, in UpdateInput, coldCheck bool) (Cost, error) {
	p, _, e := validateUpdate(s, in)
	if e != nil {
		return Cost{}, e
	}
	// 冷/恢复的公开零patch核完整输入；暖内部估算绝不借此扫描全图。
	if coldCheck && s.catalog != nil && s.native == nil && len(in.Changes) == 0 && in.Before.View.Patch == nil {
		for i := uint32(0); uint64(i) < in.Before.View.PointCount(); i++ {
			p := snapshotPoint(in.Before, PointID(i))
			if p != pageGet(s.authorPages, uint32(i)) {
				return Cost{}, fault(IdentityMismatch, "height-cold-view", "完整当前作者与绑定运行体不符")
			}
		}
	}
	c := s.cost
	c.ExportBytes = 0
	if len(p) > 0 {
		closure, e := s.deps.Query(p)
		if e != nil {
			return Cost{}, e
		}
		for _, id := range closure.Execution {
			if chunk := pageGet(s.chunks, uint32(id)); chunk != nil {
				c.ExportBytes += geometryCost(chunk).ExportBytes
			}
		}
	}
	if e := costWithin(c, in.Limits); e != nil {
		return Cost{}, e
	}
	return c, nil
}
func equalVec(a, b Vec3) bool {
	for i := range a {
		if math.Float32bits(a[i]) != math.Float32bits(b[i]) {
			return false
		}
	}
	return true
}
func equalGroundCell(a, b GroundCellPublication) bool {
	if a.Cell != b.Cell || a.Visible != b.Visible || a.Reason != b.Reason || a.CornerIndices != b.CornerIndices || len(a.Layers) != len(b.Layers) {
		return false
	}
	for i := range a.Layers {
		if a.Layers[i] != b.Layers[i] {
			return false
		}
	}
	return true
}
func heightUpdateNative(old *State, in UpdateInput) (HeightPatch, error) {
	height, material, e := validateUpdate(old, in)
	if e != nil {
		return HeightPatch{}, e
	}
	if _, e = estimateHeightUpdate(old, in, false); e != nil {
		return HeightPatch{}, e
	}
	next := old.Clone()
	next.stamp = in.Next
	next.native = in.Before.View.Native
	next.exportLimit = in.Limits.MaxExportBytes
	out := HeightPatch{Next: next}
	updates := map[uint32]pointValue{}
	actualSurface := map[CellID]bool{}
	markSurface := func(q PointID) {
		for _, id := range old.layout.incident(q) {
			actualSurface[id] = true
		}
	}
	for _, q := range height {
		v := pageGet(old.points, uint32(q))
		p, e := PointSurface(old.layout, in.Before, q)
		if e != nil {
			return HeightPatch{}, e
		}
		if !equalVec(v.surface.Position, p) {
			markSurface(q)
		}
		v.surface.Position = p
		updates[uint32(q)] = v
	}
	for _, q := range material {
		v, ok := updates[uint32(q)]
		if !ok {
			v = pageGet(old.points, uint32(q))
		}
		raw := rawPoint(in.Before, q)
		v.variation = raw[5] & 31
		v.surface.Display.AuthorGroundIndex = raw[4] & 15
		v.surface.Display = old.resolveDisplay(v.surface.Display)
		next.noteFallback(q, v.surface.Display)
		updates[uint32(q)] = v
		out.DisplayDelta = append(out.DisplayDelta, v.surface.Display)
	}
	var closure HeightClosure
	if len(height) > 0 {
		closure, e = old.deps.Query(height)
		if e != nil {
			return HeightPatch{}, e
		}
		out.NativeVisits = closure.NativeVisits
		out.ReverseVisits = closure.ReverseVisits
		out.Touched = closure.Execution
		// Query保完整原访问/资格上界；实际地表消费者另按位值变化收集，含正负零。
		for _, q := range closure.PointNormalWrites {
			v, ok := updates[uint32(q)]
			if !ok {
				v = pageGet(old.points, uint32(q))
			}
			normal, e := PointNormal(old.layout, in.Before, q)
			if e != nil {
				return HeightPatch{}, e
			}
			if !equalVec(v.surface.Normal, normal) {
				out.PointNormals = append(out.PointNormals, PointNormalChange{q, v.surface.Normal, normal})
				markSurface(q)
			}
			v.surface.Normal = normal
			updates[uint32(q)] = v
		}
	}
	var copied uint64
	next.points, copied = pageApply(old.points, updates, pointBytes)
	if next.catalog != nil {
		raw := map[uint32][7]byte{}
		for _, c := range in.Changes {
			raw[uint32(c.Index)] = c.After
		}
		var b uint64
		next.authorPages, b = pageApply(old.authorPages, raw, rawBytes)
		copied += b
	}
	// 只计本次分配的自有正文/页载荷，不把共享base、primitive和读计划再算为复制。
	// 这是正文成本，非Go分配器/map桶或总heap计量。
	out.CopiedBytes = copied
	// material可独立于height；只比较其incident候选的真实有序发布记录，不把DisplayDelta当变化证明。
	materialCells := map[CellID]bool{}
	for _, q := range material {
		for _, id := range old.layout.incident(q) {
			materialCells[id] = true
		}
	}
	for id := range materialCells {
		before, e := old.GroundCell(id)
		if e != nil {
			return HeightPatch{}, e
		}
		after, e := next.GroundCell(id)
		if e != nil {
			return HeightPatch{}, e
		}
		if !equalGroundCell(before, after) {
			actualSurface[id] = true
		}
	}
	for id := range actualSurface {
		out.ChangedSurfaceCells = append(out.ChangedSurfaceCells, id)
	}
	sort.Slice(out.ChangedSurfaceCells, func(i, j int) bool { return out.ChangedSurfaceCells[i] < out.ChangedSurfaceCells[j] })
	for _, id := range closure.Execution {
		c := pageGet(old.chunks, uint32(id))
		if c == nil {
			continue
		}
		n := *c
		n.slots = append([]slotState(nil), c.slots...)
		for i, slot := range c.slots {
			n.slots[i].geometry = slot.geometry
			n.slots[i].geometry.Nodes = append([]NodeGeometry(nil), slot.geometry.Nodes...)
			for j, node := range slot.geometry.Nodes {
				n.slots[i].geometry.Nodes[j].Normal = append([]Vec3(nil), node.Normal...)
			}
			if e := deformSlot(&n.slots[i], next, in.Before, false); e != nil {
				return HeightPatch{}, e
			}
		}
		refreshChunk(&n, next)
		out.CopiedBytes += pageDirectoryCopied(next.chunks, uint32(id)) + 256*uint64(unsafe.Sizeof((*chunkState)(nil)))
		next.chunks = pageSet(next.chunks, uint32(id), &n, chunkBytes)
		out.CopiedBytes += hotCopied(&n)
	}
	next.seal()
	if next.catalog != nil {
		next.refreshTopologyCost()
		next.seal()
	}
	out.OwnedBytes = next.Cost().OwnedBytes
	return out, nil
}

func hotCopied(c *chunkState) uint64 {
	n := uint64(unsafe.Sizeof(chunkState{})) + uint64(len(c.slots))*uint64(unsafe.Sizeof(slotState{})) + uint64(len(c.geometry.Slots))*uint64(unsafe.Sizeof(SlotGeometry{}))
	for _, s := range c.slots {
		n += uint64(len(s.geometry.Nodes)) * uint64(unsafe.Sizeof(NodeGeometry{}))
		for _, v := range s.geometry.Nodes {
			n += uint64(len(v.Position)+len(v.Normal))*12 + uint64(len(v.ShadeUV))*8
			if v.NormalLines != nil {
				n += uint64(unsafe.Sizeof(NormalGeometry{})) + uint64(len(v.NormalLines.Position))*12 + uint64(len(v.NormalLines.Indices))*2
			}
		}
	}
	return n
}
