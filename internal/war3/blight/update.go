package blight

import (
	"math"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

type chunkPlan struct {
	id               cliff.ChunkID
	records          [16]CellRecord
	tile             [16]uint8
	count            int
	draw, diagnostic bool
}
type updatePlan struct {
	meta                         map[uint32]pointMeta
	chunks                       []chunkPlan
	considered, changed, removed []cliff.ChunkID
	cells                        []cliff.CellID
	full, cost                   Cost
}

func validateUpdate(s *State, in UpdateInput) (map[uint32]pointMeta, error) {
	return validateUpdateMode(s, in, false)
}
func validateUpdateMode(s *State, in UpdateInput, topology bool) (map[uint32]pointMeta, error) {
	if s == nil || s.surface == nil || s.surface.Layout() == nil || s.meta.root == nil || s.chunks.root == nil || !validDefinition(s.definition) {
		return nil, fault(InvalidInput, "update", "旧态未编译")
	}
	if in.Before.Stamp != s.stamp {
		return nil, fault(IdentityMismatch, "update", "旧canonical版本不匹配")
	}
	if e := snapshotShape(s.layout, in.Before); e != nil {
		return nil, e
	}
	if s.pointCount() > in.Limits.MaxPoints {
		return nil, fault(CapacityExceeded, "update", "当前点数超过显式预算")
	}
	if in.Surface.Next == nil || in.Surface.Next.Layout() == nil {
		return nil, fault(InvalidInput, "update", "缺同笔R6下一态")
	}
	before, next := s.surface.Info(), in.Surface.Next.Info()
	if next.Key == (cliff.Key{}) || next.LayoutKey != s.layout.Key || in.Surface.Next.Layout().Info().Key != s.layout.Key || (!topology && next.SelectionKey != before.SelectionKey) || (next.ResourceKey != before.ResourceKey && !sameCliffUniverse(s.surface, in.Surface.Next)) || next.Profile != before.Profile || next.GroundStamp.DocumentID != s.stamp.DocumentID || next.GroundStamp.SourceSHA != s.stamp.SourceSHA || next.GroundStamp.Revision < s.stamp.Revision {
		return nil, fault(IdentityMismatch, "update", "R6布局/规则目录/版本漂移")
	}
	if len(in.Changes) > 0 && next.GroundStamp.Revision == s.stamp.Revision && !(topology && s.surface.NativePoints() != nil && in.Surface.Next.NativePoints() != nil) {
		return nil, fault(IdentityMismatch, "update", "净变化未推进作者版本")
	}
	if uint64(len(in.Changes)) > s.pointCount() || (in.Before.View.Native == nil && len(in.Before.View.Patch) != len(in.Changes) || in.Before.View.Native != nil && len(in.Before.View.Patch) != 0) {
		return nil, fault(InvalidInput, "update", "overlay与完整净证键不相等")
	}
	if len(in.Changes) == 0 && !topology {
		if next.DerivedKey != before.DerivedKey || (next.GroundStamp == s.stamp && next.Key != before.Key) {
			return nil, fault(IdentityMismatch, "update", "空事务夹带R6几何变化")
		}
		if len(in.Surface.NativeVisits)+len(in.Surface.ReverseVisits)+len(in.Surface.Touched)+len(in.Surface.PointNormals)+len(in.Surface.ChangedSurfaceCells)+len(in.Surface.DisplayDelta) != 0 {
			return nil, fault(IdentityMismatch, "update", "空事务夹带访问或变化列表")
		}
		return nil, nil
	}
	updates := make(map[uint32]pointMeta)
	seen := make(map[cliff.PointID]bool, len(in.Changes))
	for _, c := range in.Changes {
		if uint64(c.Index) >= s.pointCount() || seen[c.Index] {
			return nil, fault(InvalidInput, "update", "净证重复或越界")
		}
		seen[c.Index] = true
		if c.Before == c.After {
			return nil, fault(InvalidInput, "update", "Before等于After不是净证")
		}
		old := c.Before
		if n := s.surface.NativePoints(); n != nil {
			var e error
			old, e = n.AuthorPoint(uint32(c.Index))
			if e != nil {
				return nil, e
			}
		} else {
			old = in.Before.View.Points[c.Index]
		}
		if old != c.Before {
			return nil, fault(IdentityMismatch, "update", "Before不匹配canonical")
		}
		after, e := in.Before.View.Point(uint32(c.Index))
		if e != nil {
			return nil, e
		}
		if after != c.After {
			return nil, fault(IdentityMismatch, "update", "After不匹配overlay")
		}
		if s.meta.get(uint32(c.Index)) != pointMetadata(c.Before) {
			return nil, fault(IdentityMismatch, "update", "旧紧凑源不匹配Before")
		}
		var delta [7]byte
		for i := range delta {
			delta[i] = c.Before[i] ^ c.After[i]
		}
		mask := byte(0x2f)
		if topology && s.surface.Scheduled() {
			mask = 0xbf
		}
		nativeWater := topology && s.surface.NativePoints() != nil && in.Surface.Next.NativePoints() != nil
		if nativeWater {
			mask |= 0x40
		}
		if delta[1]&0xc0 != 0 || (!nativeWater && (delta[2] != 0 || delta[3] != 0)) || delta[3]&0xc0 != 0 || delta[4]&^mask != 0 || (!topology && (delta[5]&^byte(0x1f) != 0 || delta[6] != 0)) {
			return nil, fault(UnsupportedDomain, "update", "净证超出既有low14/material兼容域")
		}
		if v := pointMetadata(c.After); v != s.meta.get(uint32(c.Index)) {
			updates[uint32(c.Index)] = v
		}
	}
	return updates, nil
}
func cellChunk(layout cliff.GridInfo, id cliff.CellID) cliff.ChunkID {
	return cliff.ChunkID((uint32(id)/layout.CellWidth/4)*layout.ChunkWidth + (uint32(id) % layout.CellWidth / 4))
}
func incident(layout cliff.GridInfo, q cliff.PointID, add func(cliff.CellID)) {
	x, y := int64(uint32(q)%layout.Width), int64(uint32(q)/layout.Width)
	for row := y - 1; row <= y; row++ {
		for col := x - 1; col <= x; col++ {
			if col >= 0 && row >= 0 && col < int64(layout.CellWidth) && row < int64(layout.CellHeight) {
				add(cliff.CellID(uint64(row)*uint64(layout.CellWidth) + uint64(col)))
			}
		}
	}
}
func sameVec3(a, b cliff.Vec3) bool {
	for i := range a {
		if math.Float32bits(a[i]) != math.Float32bits(b[i]) {
			return false
		}
	}
	return true
}
func sameVec2(a, b cliff.Vec2) bool {
	for i := range a {
		if math.Float32bits(a[i]) != math.Float32bits(b[i]) {
			return false
		}
	}
	return true
}
func equalCellDraw(old *chunkData, oldIndex int, r CellRecord, surface *cliff.State, layout cliff.GridInfo, d *Definition) (bool, error) {
	if oldIndex < 0 || oldIndex >= len(old.geometry.Records) {
		return false, nil
	}
	previous := old.geometry.Records[oldIndex]
	if previous.Cell != r.Cell || previous.LocalTileIndex != r.LocalTileIndex {
		return false, nil
	}
	p, n, uv, e := cellGeometry(surface, layout, r.Cell, r.PackedUV, d.info.UVQualityCache)
	if e != nil {
		return false, e
	}
	for j := 0; j < 4; j++ {
		k := oldIndex*4 + j
		if !sameVec3(old.geometry.Position[k], p[j]) || !sameVec3(old.geometry.Normal[k], n[j]) || !sameVec2(old.geometry.UV[k], uv[j]) {
			return false, nil
		}
	}
	return true, nil
}
func planUpdate(s *State, in UpdateInput) (updatePlan, error) {
	return planUpdateMode(s, in, false)
}
func planUpdateMode(s *State, in UpdateInput, topology bool) (updatePlan, error) {
	meta, e := validateUpdateMode(s, in, topology)
	if e != nil {
		return updatePlan{}, e
	}
	p := updatePlan{meta: meta, full: s.cost, cost: s.cost}
	p.cost.ExportBytes = 0
	if len(in.Changes) == 0 && !topology {
		if e = within(p.cost, s.pointCount(), in.Limits); e != nil {
			return updatePlan{}, e
		}
		return p, nil
	}
	// 缩小/移除事务按最终候选核预算，不能用旧态数量提前拒绝能释放正文的合法事务。
	minimum, e := fullCost(s.layout, 0, uint64(len(s.stamp.DocumentID)))
	if e != nil {
		return updatePlan{}, e
	}
	minimum.ExportBytes = 0
	if e = within(minimum, s.pointCount(), in.Limits); e != nil {
		return updatePlan{}, e
	}
	get := func(id uint32) pointMeta {
		if v, ok := meta[id]; ok {
			return v
		}
		return s.meta.get(id)
	}
	seen := make(map[cliff.ChunkID]bool)
	for _, id := range in.Surface.Touched {
		if uint64(id) >= s.chunkCount() || seen[id] {
			return updatePlan{}, fault(InvalidInput, "update", "R6候选chunk重复或越界")
		}
		seen[id] = true
		p.considered = append(p.considered, id)
	}
	// 保原访问身份；不能用删减Touched替换真实R6闭包。
	for _, visits := range [][]cliff.ChunkID{in.Surface.NativeVisits, in.Surface.ReverseVisits} {
		for _, id := range visits {
			if uint64(id) >= s.chunkCount() || !seen[id] {
				return updatePlan{}, fault(IdentityMismatch, "update", "原访问不在同笔完整R6执行集")
			}
		}
	}
	direct := make(map[cliff.ChunkID]bool)
	addCell := func(id cliff.CellID) { direct[cellChunk(s.layout, id)] = true }
	last := cliff.CellID(0)
	for j, id := range in.Surface.ChangedSurfaceCells {
		if uint64(id) >= uint64(s.layout.CellWidth)*uint64(s.layout.CellHeight) || (j > 0 && id <= last) {
			return updatePlan{}, fault(InvalidInput, "update", "R6实际变化格越界或非升序唯一")
		}
		last = id
		addCell(id)
	}
	for _, c := range in.Changes {
		if (c.Before[4]^c.After[4])&0x2f != 0 {
			incident(s.layout, c.Index, addCell)
		}
		if (c.Before[5]^c.After[5])&31 != 0 {
			x, y := uint32(c.Index)%s.layout.Width, uint32(c.Index)/s.layout.Width
			if x < s.layout.CellWidth && y < s.layout.CellHeight {
				addCell(cliff.CellID(y*s.layout.CellWidth + x))
			}
		}
	}
	extra := make([]cliff.ChunkID, 0, len(direct))
	for id := range direct {
		if !seen[id] {
			extra = append(extra, id)
		}
	}
	sort.Slice(extra, func(i, j int) bool { return extra[i] < extra[j] })
	p.considered = append(p.considered, extra...)
	quads := s.cost.QuadCount
	var exported uint64
	for _, id := range p.considered {
		old := s.chunks.get(uint32(id))
		if old == nil {
			return updatePlan{}, fault(IdentityMismatch, "update", "旧chunk派生缺页")
		}
		r, t, n := collectRecords(s.layout, id, s.definition, get)
		cp := chunkPlan{id: id, records: r, tile: t, count: n}
		cp.diagnostic = n != len(old.geometry.Records)
		if !cp.diagnostic {
			for i := 0; i < n; i++ {
				if r[i] != old.geometry.Records[i] {
					cp.diagnostic = true
					break
				}
			}
		}
		x0, y0, sx, sy := chunkRange(s.layout, id)
		for tile := uint32(0); tile < sx*sy; tile++ {
			oi, ni := old.tile[tile], t[tile]
			equal := oi == 0 && ni == 0
			if oi != 0 && ni != 0 {
				equal, e = equalCellDraw(old, int(oi)-1, r[ni-1], in.Surface.Next, s.layout, s.definition)
				if e != nil {
					return updatePlan{}, e
				}
			}
			if !equal {
				cp.draw = true
				p.cells = append(p.cells, cliff.CellID((y0+tile/sx)*s.layout.CellWidth+x0+tile%sx))
			}
		}
		oldN := uint64(len(old.geometry.Records))
		if quads < oldN {
			return updatePlan{}, fault(IdentityMismatch, "update", "完整计数缓存损坏")
		}
		quads -= oldN
		quads, e = checkedAdd(quads, uint64(n))
		if e != nil {
			return updatePlan{}, e
		}
		if cp.draw {
			if n == 0 {
				p.removed = append(p.removed, id)
			} else {
				p.changed = append(p.changed, id)
			}
			b, err := chunkExportBytes(uint64(n))
			if err != nil {
				return updatePlan{}, err
			}
			exported, e = checkedAdd(exported, b)
			if e != nil {
				return updatePlan{}, e
			}
		}
		if cp.draw || cp.diagnostic {
			p.chunks = append(p.chunks, cp)
		}
	}
	p.full, e = fullCost(s.layout, quads, uint64(len(s.stamp.DocumentID)))
	if e != nil {
		return updatePlan{}, e
	}
	p.cost = p.full
	p.cost.ExportBytes = exported
	if e = within(p.cost, s.pointCount(), in.Limits); e != nil {
		return updatePlan{}, e
	}
	sort.Slice(p.changed, func(i, j int) bool { return p.changed[i] < p.changed[j] })
	sort.Slice(p.removed, func(i, j int) bool { return p.removed[i] < p.removed[j] })
	sort.Slice(p.cells, func(i, j int) bool { return p.cells[i] < p.cells[j] })
	return p, nil
}
func EstimateUpdate(s *State, in UpdateInput) (Cost, error) {
	p, e := planUpdate(s, in)
	return p.cost, e
}
func Update(s *State, in UpdateInput) (Patch, error) {
	p, e := planUpdate(s, in)
	if e != nil {
		return Patch{}, e
	}
	return applyUpdatePlan(s, in, p, false)
}
func applyUpdatePlan(s *State, in UpdateInput, p updatePlan, force bool) (Patch, error) {
	return applyUpdatePlanOwned(s, in, p, force, nil)
}

func applyUpdatePlanOwned(s *State, in UpdateInput, p updatePlan, force bool, measure func(*State) (uint64, error)) (Patch, error) {
	var e error
	out := Patch{Cost: p.cost}
	if !force && len(in.Changes) == 0 && in.Surface.Next.Info().GroundStamp == s.stamp {
		out.Next = s
		return out, nil
	}
	next := s.Clone()
	next.surface = in.Surface.Next
	next.stamp = in.Surface.Next.Info().GroundStamp
	next.exportLimit = in.Limits.MaxExportBytes
	next.cost = p.full
	var copied uint64
	next.meta, copied = next.meta.apply(p.meta, encodeMeta)
	out.CopiedBytes = copied
	chunks := make(map[uint32]*chunkData, len(p.chunks))
	for _, cp := range p.chunks {
		var c *chunkData
		if cp.draw {
			c, e = materializeChunk(next.definition, next.layout, cp.id, cp.records[:cp.count], cp.tile, next.surface)
			if e != nil {
				return Patch{}, e
			}
			out.CopiedBytes += uint64(unsafe.Sizeof(chunkData{})) + uint64(cp.count)*quadPayloadBytes()
		} else {
			old := s.chunks.get(uint32(cp.id))
			value := *old
			c = &value
			c.tile = cp.tile
			c.geometry.Records = append([]CellRecord(nil), cp.records[:cp.count]...)
			sealChunk(c)
			out.CopiedBytes += uint64(unsafe.Sizeof(chunkData{})) + uint64(cp.count)*uint64(unsafe.Sizeof(CellRecord{}))
		}
		chunks[uint32(cp.id)] = c
	}
	next.chunks, copied = next.chunks.apply(chunks, encodeChunk)
	out.CopiedBytes += copied
	next.seal()
	if measure != nil || next.surface.Scheduled() {
		var owned uint64
		if measure != nil {
			owned, e = measure(next)
		} else {
			owned, e = OwnedUnionBytes([]*State{next})
		}
		if e != nil {
			return Patch{}, e
		}
		next.cost.OwnedBytes = owned
		out.Cost.OwnedBytes = owned
	}
	out.Next = next
	out.NativeVisits = append([]cliff.ChunkID(nil), in.Surface.NativeVisits...)
	out.ReverseVisits = append([]cliff.ChunkID(nil), in.Surface.ReverseVisits...)
	out.ConsideredChunks = p.considered
	out.ChangedChunks = p.changed
	out.RemovedChunks = p.removed
	out.ChangedCells = p.cells
	return out, nil
}

func sameCliffUniverse(a, b *cliff.State) bool {
	if a == nil || b == nil || a.TopologyCatalog() == nil || b.TopologyCatalog() == nil {
		return false
	}
	x, y := a.TopologyCatalog().Info().UniverseKey, b.TopologyCatalog().Info().UniverseKey
	return x != (cliff.Key{}) && x == y
}
