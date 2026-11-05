package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type TopologyBindInput struct {
	Catalog  *TopologyCatalog
	Layers   *special.LayerState
	Snapshot GroundSnapshot
	Limits   Limits
}
type TopologyWork struct {
	// 仅已证NOTH尾的独立0008请求；marker维护本身不生产该位。
	TileQueryChunks                                        []ChunkID
	Water                                                  bool
	PrimaryDisplayChunks, DirtyRebuildChunks, HeightChunks []ChunkID
	PathingPoints, QualificationPoints                     []PointID
	TraceKey                                               Key
	Ramp, RampFailure, History, Deferred                   bool
	GroundIDs                                              []FourCC
	AuthorAppendCount                                      uint32
	// PaletteRewrite：GroundIDs为作者整表替换/删除后的完整新表，不按前缀追加。
	// Material：纯材质作者（纹理自动追加、地面表操作），Plan仍按高度/材质类别准入，不冒层级作者。
	// CliffPalette：作者崖表操作；Prefix改义的崖型下标在维护时重建（字节未变的点也补标）。
	PaletteRewrite, Material, CliffPalette bool
	nativeBaseline                         *water.NativePointView
	// Global：terrain.global全图／矩形高度作者及其历史回放；递延时每改点按GlobalChangeUpperBytes报价。
	Global bool
}
type TopologyInput struct {
	Prefix *CliffPrefixTransition
	UpdateInput
	Catalog *TopologyCatalog
	Layers  *special.LayerState
	Work    TopologyWork
}

// ProjectAuthorPoint只读本阶段作者根；原生视图仍按实际请求mask验证已知位。
func (s *State) ProjectAuthorPoint(id PointID, mask [7]byte) ([7]byte, error) {
	if s == nil || s.catalog == nil || s.layout == nil || !s.layout.validPoint(id) {
		return [7]byte{}, fault(InvalidInput, "stage-author-point", "阶段作者根或点身份无效")
	}
	if s.native != nil {
		return s.native.ProjectAuthor(uint32(id), mask)
	}
	return pageGet(s.authorPages, uint32(id)), nil
}

type TopologyPlanInfo struct {
	CatalogKey, BeforeKey, AfterKey, TraceKey Key
	Before, Next                              GroundStamp
	RuntimeChanged, NativeMaintenance         bool
	Cost                                      Cost
	CopiedBytes, PlanBytes                    uint64
}
type TopologyPlan struct {
	prefix        *CliffPrefixTransition
	permit        *authorBatchPermit
	water         bool
	info          TopologyPlanInfo
	after         *State
	patch         HeightPatch
	changes       []PointChange
	qualification HeightClosure
}

// 只在Doc未发布的候选内换同笔WPM封口；返回新小头，不改已公开Plan。
func (p *TopologyPlan) RebindScheduledAfter(after *State) (*TopologyPlan, error) {
	if p == nil || after == nil || !after.Scheduled() || after.AuthorKey() != p.after.AuthorKey() || after.PaletteKey() != p.after.PaletteKey() {
		return nil, fault(IdentityMismatch, "topology-schedule", "维护封口不是同作者/表")
	}
	n := *p
	n.after = after
	n.patch.Next = after
	n.patch.OwnedBytes = after.Cost().OwnedBytes
	n.info.AfterKey = after.Info().Key
	n.info.Cost.OwnedBytes = after.Cost().OwnedBytes
	return &n, nil
}
func (p *TopologyPlan) RetainedMetadataBytes() uint64 {
	if p == nil {
		return 0
	}
	q := p.qualification
	n := uint64(unsafe.Sizeof(*p)) + uint64(cap(p.changes))*uint64(unsafe.Sizeof(PointChange{})) + uint64(cap(p.patch.NativeVisits)+cap(p.patch.ReverseVisits)+cap(p.patch.Touched)+cap(p.patch.ChangedSurfaceCells))*4 + uint64(cap(p.patch.PointNormals))*uint64(unsafe.Sizeof(PointNormalChange{})) + uint64(cap(p.patch.DisplayDelta))*uint64(unsafe.Sizeof(DisplayTile{}))
	n += uint64(cap(q.NativeVisits)+cap(q.ReverseVisits)+cap(q.Execution)+cap(q.PointNormalWrites)+cap(q.SurfaceCells)+cap(q.QualificationPoints)+cap(q.QualificationCells)+cap(q.QualificationChunks)) * 4
	return n
}

type runtimeIndex struct {
	index uint32
	found bool
}

func (s *State) TopologyCatalogKey() Key {
	if s == nil || s.catalog == nil {
		return Key{}
	}
	return s.catalog.info.Key
}
func (s *State) LayerState() *special.LayerState {
	if s == nil {
		return nil
	}
	return s.layerState
}
func (s *State) RuntimeGroundCount() uint32 {
	if s == nil {
		return 0
	}
	if s.catalog != nil {
		return s.runtimeCount
	}
	return uint32(len(s.runtime))
}
func (s *State) RuntimeGround(index uint32) (RuntimeGround, error) {
	if s == nil || index >= s.RuntimeGroundCount() {
		return RuntimeGround{}, fault(InvalidInput, "runtime-ground", "索引越界")
	}
	if s.catalog != nil {
		return pageGet(s.runtimePages, index), nil
	}
	return s.runtime[index], nil
}
func runtimeBytes(v RuntimeGround) []byte {
	return appendU32(appendU32(nil, v.Index), binary.LittleEndian.Uint32(v.ID[:]))
}
func runtimeIndexBytes(v runtimeIndex) []byte {
	b := appendU32(nil, v.index)
	if v.found {
		return append(b, 1)
	}
	return append(b, 0)
}
func rawBytes(v [7]byte) []byte { return v[:] }
func keyBytes(v Key) []byte     { return v[:] }
func boolBytes(v bool) []byte {
	if v {
		return []byte{1}
	}
	return []byte{0}
}
func (s *State) noteFallback(q PointID, d DisplayTile) {
	if s.catalog != nil && d.UsesStock0 && d.RuntimeGroundIndex < 16 {
		s.fallbackPages[d.RuntimeGroundIndex] = pageSet(s.fallbackPages[d.RuntimeGroundIndex], uint32(q), true, boolBytes)
	}
}
func visitFallback(n *pageNode[bool], prefix uint32, shift uint, fn func(PointID)) {
	if n == nil {
		return
	}
	if shift == 0 {
		for i, v := range n.page {
			if v {
				fn(PointID(prefix | uint32(i)))
			}
		}
		return
	}
	for i := 0; i < 256; i++ {
		if c := n.branches[byte(i)]; c != nil {
			visitFallback(c, prefix|uint32(i)<<shift, shift-8, fn)
		}
	}
}
func (s *State) resolveDisplay(d DisplayTile) DisplayTile {
	index := uint32(d.Code)
	if d.Code == 14 {
		index = uint32(d.AuthorGroundIndex)
	}
	d.RuntimeGroundIndex = index
	d.UsesStock0 = index >= s.RuntimeGroundCount()
	d.GroundID = FourCC{}
	if !d.UsesStock0 {
		r, _ := s.RuntimeGround(index)
		d.GroundID = r.ID
	}
	return d
}
func (s *State) appendRuntime(id FourCC) error {
	k := binary.LittleEndian.Uint32(id[:])
	if pageGet(s.runtimeLookup, k).found {
		return nil
	}
	if s.runtimeCount == ^uint32(0) {
		return fault(CapacityExceeded, "runtime-ground", "运行表溢出")
	}
	s.runtimePages = pageSet(s.runtimePages, s.runtimeCount, RuntimeGround{s.runtimeCount, id}, runtimeBytes)
	s.runtimeLookup = pageSet(s.runtimeLookup, k, runtimeIndex{s.runtimeCount, true}, runtimeIndexBytes)
	s.runtimeCount++
	return nil
}
func (s *State) topologyBytes() uint64 {
	b := pageOwned(s.runtimePages) + pageOwned(s.runtimeLookup) + pageOwned(s.authorPages) + pageOwned(s.topologySelection) + pageOwned(s.groundPublications) + s.groundOwned + pageOwned(s.executedWPM)
	if s.schedule != nil {
		b += pageOwned(s.schedule.chunks) + pageOwned(s.schedule.pendingPages) + uint64(unsafe.Sizeof(scheduleRoot{})) + uint64(len(s.schedule.resident))*4
	}
	for _, p := range s.fallbackPages {
		b += pageOwned(p)
	}
	if s.layerState != nil {
		b += s.layerState.Info().OwnedBytes
	}
	if s.special != nil && s.special.ResourceUniverse() != nil {
		b += s.special.DynamicOwnedBytes()
	}
	return b
}
func (s *State) refreshTopologyCost() {
	if s.catalog == nil {
		return
	}
	s.cost.OwnedBytes -= s.topologyOwned
	s.topologyOwned = s.topologyBytes()
	s.cost.OwnedBytes += s.topologyOwned
}
func slotSelectionKey(slots []slotState) Key {
	h := sha256.New()
	for _, v := range slots {
		h.Write([]byte(fmt.Sprint(v.plan)))
	}
	var k Key
	copy(k[:], h.Sum(nil))
	return k
}
func (s *State) sealTopologySelection() {
	h := sha256.New()
	h.Write(s.catalog.info.Key[:])
	k := pageKey(s.topologySelection)
	h.Write(k[:])
	if s.reasons != nil {
		h.Write(s.reasons.key[:])
	}
	copy(s.selectionKey[:], h.Sum(nil))
}

func bindTopologyNative(before *State, in TopologyBindInput) (*State, error) {
	if before == nil || in.Catalog == nil || in.Layers == nil {
		return nil, fault(InvalidInput, "topology-bind", "缺初始State/目录/层态")
	}
	if before.catalog != nil {
		return nil, fault(IdentityMismatch, "topology-bind", "运行目录不能重绑")
	}
	if e := checkLimits(in.Limits); e != nil {
		return nil, e
	}
	c := in.Catalog
	if in.Snapshot.Stamp != before.stamp || c.stamp != before.stamp || c.initialKey != before.selectionKey || c.layout.info.Key != before.layout.info.Key || in.Layers.Info().DefinitionKey != specialDefinitionKey(before.special) {
		return nil, fault(IdentityMismatch, "topology-bind", "冷目录/作者/激活来源不一致")
	}
	if e := validateSnapshot(before.layout, in.Snapshot); e != nil {
		return nil, e
	}
	if len(in.Snapshot.View.Patch) != 0 {
		return nil, fault(InvalidInput, "topology-bind", "初冷不接受overlay")
	}
	upper := in.Snapshot.View.PointCount()*16 + uint64(len(before.runtime))*64 + in.Layers.Info().OwnedBytes
	if upper > in.Limits.MaxOwnedBytes || before.cost.OwnedBytes > in.Limits.MaxOwnedBytes-upper {
		return nil, fault(CapacityExceeded, "topology-bind", "完整运行元数据预检失败")
	}
	next := before.Clone()
	next.catalog = c
	next.layerState = in.Layers
	next.resourceKey = c.info.ResourceKey
	next.exportLimit = in.Limits.MaxExportBytes
	for _, r := range before.runtime {
		next.runtimePages = pageSet(next.runtimePages, r.Index, r, runtimeBytes)
		k := binary.LittleEndian.Uint32(r.ID[:])
		if !pageGet(next.runtimeLookup, k).found {
			next.runtimeLookup = pageSet(next.runtimeLookup, k, runtimeIndex{r.Index, true}, runtimeIndexBytes)
		}
		next.runtimeCount++
	}
	next.runtime = nil
	updates := map[uint32][7]byte{}
	for i := uint32(0); uint64(i) < in.Snapshot.View.PointCount(); i++ {
		if in.Snapshot.View.Native != nil {
			continue
		}
		p := snapshotPoint(in.Snapshot, PointID(i))
		updates[uint32(i)] = p
	}
	next.authorPages, _ = pageApply(next.authorPages, updates, rawBytes)
	for i := uint32(0); uint64(i) < in.Snapshot.View.PointCount(); i++ {
		v := pageGet(next.points, uint32(i))
		next.noteFallback(PointID(i), v.surface.Display)
	}
	for _, id := range before.layout.ColdChunkOrder() {
		v := pageGet(before.chunks, uint32(id))
		if v != nil {
			next.topologySelection = pageSet(next.topologySelection, uint32(id), slotSelectionKey(v.slots), keyBytes)
		}
	}
	next.deps = before.deps.pagedCopy()
	next.cost.OwnedBytes += next.deps.bytes - before.deps.bytes

	next.refreshTopologyCost()
	next.sealTopologySelection()
	next.seal()
	if e := costWithin(next.cost, in.Limits); e != nil {
		return nil, e
	}
	return next, nil
}
func specialDefinitionKey(d *special.Definition) special.Key {
	if d == nil {
		return special.Key{}
	}
	return d.Info().Key
}

func (p *TopologyPlan) Info() TopologyPlanInfo {
	if p == nil {
		return TopologyPlanInfo{}
	}
	return p.info
}
func (p *TopologyPlan) After() *State {
	if p == nil {
		return nil
	}
	return p.after
}
func cloneHeightPatch(p HeightPatch) HeightPatch {
	p.NativeVisits = append([]ChunkID(nil), p.NativeVisits...)
	p.ReverseVisits = append([]ChunkID(nil), p.ReverseVisits...)
	p.Touched = append([]ChunkID(nil), p.Touched...)
	p.PointNormals = append([]PointNormalChange(nil), p.PointNormals...)
	p.ChangedSurfaceCells = append([]CellID(nil), p.ChangedSurfaceCells...)
	p.DisplayDelta = append([]DisplayTile(nil), p.DisplayDelta...)
	return p
}
func (p *TopologyPlan) Patch() HeightPatch {
	if p == nil {
		return HeightPatch{}
	}
	return cloneHeightPatch(p.patch)
}
func (p *TopologyPlan) Validate(before *State, in UpdateInput, catalog Key) error {
	if p != nil {
		in.batch = p.permit
		in.nativeWater = p.water
	}
	if p == nil || before == nil || p.after == nil || catalog == (Key{}) || catalog != p.info.CatalogKey || before.key != p.info.BeforeKey || in.Before.Stamp != p.info.Before || in.Next != p.info.Next || len(in.Changes) != len(p.changes) {
		return fault(IdentityMismatch, "topology-plan", "完整before/目录/版本不符")
	}
	for i, c := range in.Changes {
		if c != p.changes[i] {
			return fault(IdentityMismatch, "topology-plan", "净7B证明不符")
		}
	}
	if p.prefix != nil {
		if e := p.prefix.Validate(before.catalog, before.catalog.cliff); e != nil {
			return e
		}
	}
	return validateTopologyNet(before, in)
}
func validateTopologyNet(s *State, in UpdateInput) error {
	if s == nil || s.catalog == nil || in.Before.Stamp != s.stamp || in.Next.DocumentID != s.stamp.DocumentID || in.Next.SourceSHA != s.stamp.SourceSHA || in.Next.Revision < s.stamp.Revision {
		return fault(IdentityMismatch, "topology-net", "基底版本/目录不符")
	}
	if e := validateSnapshot(s.layout, in.Before); e != nil {
		return e
	}
	if e := checkLimits(in.Limits); e != nil {
		return e
	}
	if !snapshotOverlayCount(in) {
		return fault(InvalidInput, "topology-net", "overlay键与净证不同")
	}
	bound, m, e := ruleIdentity(in.Before.Ground)
	if e != nil {
		return e
	}
	if bound != s.bound || m != s.minimum {
		return fault(IdentityMismatch, "topology-net", "真实规则不符")
	}
	seen := map[PointID]bool{}
	for _, c := range in.Changes {
		if !s.layout.validPoint(c.Index) || seen[c.Index] || c.Before == c.After {
			return fault(InvalidInput, "topology-net", "重复/越界/非净点")
		}
		seen[c.Index] = true
		if in.Next.Revision == s.stamp.Revision && !validAuthorBatch(s, in) {
			return fault(IdentityMismatch, "topology-net", "净变化未推进版本")
		}
		old, e := snapshotBefore(s, in, c.Index)
		if e != nil {
			return e
		}
		after, e := snapshotAfter(in, c.Index)
		if e != nil {
			return e
		}
		if old != c.Before || s.native == nil && pageGet(s.authorPages, uint32(c.Index)) != c.Before || after != c.After {
			return fault(IdentityMismatch, "topology-net", "真实before/after不符")
		}
		var d [7]byte
		for i := range d {
			d[i] = c.Before[i] ^ c.After[i]
		}
		mask := byte(0x2f)
		if s.Scheduled() {
			mask = 0xbf
		}
		if in.nativeWater && s.native != nil && in.Before.View.Native != nil {
			mask |= 0x40
		}
		if d[1]&0xc0 != 0 || (!in.nativeWater && (d[2] != 0 || d[3] != 0)) || d[3]&0xc0 != 0 || d[4]&^mask != 0 {
			return fault(UnsupportedDomain, "topology-net", "夹带水/坡/保留位")
		}
	}
	return nil
}

func (c *TopologyCatalog) displayPlan(s GroundSnapshot, q PointID) (displayPlan, error) {
	l := c.layout
	x, y := int(uint32(q)%l.info.Width), int(uint32(q)/l.info.Width)
	chosen := -1
	upper := false
	var around []CellID
	for _, d := range [4][2]int{{0, 0}, {-1, 0}, {0, -1}, {-1, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx >= 0 && ny >= 0 && nx < int(l.info.CellWidth) && ny < int(l.info.CellHeight) {
			around = append(around, CellID(ny*int(l.info.CellWidth)+nx))
		}
	}
	anyRamp := false
	for _, cell := range around {
		v, e := classes(l, s, cell)
		if e != nil {
			return displayPlan{}, e
		}
		if hasRamp(v) {
			anyRamp = true
			if rampScore(v) > 1 {
				continue
			}
			t, e := rampType(l, s, cell)
			if e != nil {
				return displayPlan{}, e
			}
			chosen = int(t)
			break
		}
	}
	if !anyRamp {
		for _, cell := range around {
			pts, _ := l.cellPoints(cell)
			lo := c.height.Info().MaxLayer
			first := rawPoint(s, pts[0])[6] & 15
			different := false
			for _, p := range pts {
				v := rawPoint(s, p)[6] & 15
				lo = min(lo, int32(v))
				different = different || v != first
			}
			if different {
				t, _ := ordinaryType(l, s, cell)
				chosen = int(t)
				upper = int32(rawPoint(s, q)[6]&15) != lo
				break
			}
		}
	}
	if !anyRamp && chosen < 0 && c.special != nil {
		ok, e := c.special.TouchesPoint(int32(x), int32(y))
		if e != nil {
			return displayPlan{}, e
		}
		if ok {
			chosen = int(rawPoint(s, q)[6] >> 4)
		}
	}
	return displayPlan{int32(chosen), upper}, nil
}
func (c *TopologyCatalog) chunkPlans(s GroundSnapshot, id ChunkID, old *chunkState) ([]slotPlan, map[CellID]GroundSkipReason, error) {
	l := c.layout
	cx, cy, e := l.chunk(id)
	if e != nil {
		return nil, nil, e
	}
	var out []slotPlan
	reasons := map[CellID]GroundSkipReason{}
	for x := cx * 4; x < min(cx*4+4, l.info.CellWidth); x++ {
		for y := cy * 4; y < min(cy*4+4, l.info.CellHeight); y++ {
			cell := CellID(y*l.info.CellWidth + x)
			covered := false
			if c.special != nil {
				_, covered, e = c.special.FirstAtCell(int32(x), int32(y))
				if e != nil {
					return nil, nil, e
				}
			}
			r, e := cellReason(l, s, cell, map[CellID]bool{cell: covered})
			if e != nil {
				return nil, nil, e
			}
			reasons[cell] = r
			if covered {
				continue
			}

			cls, e := classes(l, s, cell)
			if e != nil {
				return nil, nil, e
			}
			pts, _ := l.cellPoints(cell)
			lo, hi := c.height.Info().MaxLayer, int32(0)
			var v [4]int32
			for i, p := range pts {
				v[i] = int32(rawPoint(s, p)[6] & 15)
				lo = min(lo, v[i])
				hi = max(hi, v[i])
			}
			if hasRamp(cls) {
				pattern := rampPattern(cls)
				if pattern < 0 || rampScore(cls) > 1 {
					continue
				}
				typ, e := rampType(l, s, cell)
				if e != nil {
					return nil, nil, e
				}
				if typ == 15 {
					typ = 0
				}
				if int(typ) >= len(c.cliff) {
					continue
				}
				entry := rampEntries[pattern]
				r2, c2 := int64(y)+int64(entry.dr), int64(x)+int64(entry.dc)
				if r2 < 0 || c2 < 0 || r2 >= int64(l.info.CellHeight) || c2 >= int64(l.info.CellWidth) {
					return nil, nil, fault(UnsupportedDomain, "ramp-range", "第二端点越界")
				}
				key := strings.ReplaceAll(quadKey(cls), "R", "L")
				row := c.rows[typ]
				path := fmt.Sprintf("Doodads\\Terrain\\%s%s0.mdl", row.RampStem, key)
				model, ok := c.modelIDs[catalogModelKey{typ, path, true, false}]
				if !ok {
					continue
				}
				out = append(out, slotPlan{cell: cell, chunk: id, typ: typ, ramp: true, pattern: pattern, key: key, minimum: lo, range4: [4]uint32{y, x, uint32(r2), uint32(c2)}, model: model})
				continue
			}

			if hi == lo || min(hi, lo+2) > c.height.Info().MaxLayer {
				continue
			}
			var chars [4]byte
			for i, a := range v {
				chars[i] = byte('A' + min(a-lo, 2))
			}
			key := quadKey(chars)
			typ, variation := ordinaryType(l, s, cell)
			if int(typ) >= len(c.cliff) {
				continue
			}
			count, ok := c.counts[catalogGroupKey{typ, key}]
			if !ok {
				return nil, nil, fault(MissingResource, "topology-select", "实际类型/key不在完整目录")
			}
			if count == 0 {
				continue
			}
			variation %= count
			row := c.rows[typ]
			path := fmt.Sprintf("Doodads\\Terrain\\%s%s%d.mdl", row.ModelStem, key, variation)
			model, ok := c.modelIDs[catalogModelKey{typ, path, false, false}]
			if !ok {
				return nil, nil, fault(MissingResource, "topology-model", "实际模型域不在目录")
			}
			out = append(out, slotPlan{cell: cell, chunk: id, typ: typ, key: key, variation: variation, minimum: lo, range4: [4]uint32{y, x, y, x}, model: model})
		}
	}
	if len(c.specialPlans[id]) != 0 {
		for _, template := range c.specialPlans[id] {
			sp := template
			origin := uint32(sp.cell)/l.info.CellWidth*l.info.Width + uint32(sp.cell)%l.info.CellWidth
			typ := uint32(rawPoint(s, PointID(origin))[6] >> 4)
			if typ == 15 {
				typ = 0
			}
			model, ok := c.modelIDs[catalogModelKey{typ, sp.specialPath, false, true}]
			if !ok {
				return nil, nil, fault(MissingResource, "topology-special", "active替换域未准备")
			}
			sp.typ, sp.model = typ, model
			sp.minimum = c.height.Info().MaxLayer
			for x := min(sp.range4[1], sp.range4[3]); x <= max(sp.range4[1], sp.range4[3])+1; x++ {
				for y := min(sp.range4[0], sp.range4[2]); y <= max(sp.range4[0], sp.range4[2])+1; y++ {
					if x >= l.info.Width || y >= l.info.Height {
						return nil, nil, fault(UnsupportedDomain, "topology-special", "原模型层读域越界")
					}
					sp.minimum = min(sp.minimum, int32(rawPoint(s, PointID(y*l.info.Width+x))[6]&15))
				}
			}
			out = append(out, sp)
		}
	}
	return out, reasons, nil
}

func orderedChunks(l *GridLayout, v []ChunkID, ascending bool) error {
	seen := map[ChunkID]bool{}
	for i, id := range v {
		if _, _, e := l.chunk(id); e != nil {
			return e
		}
		if seen[id] || ascending && i > 0 && v[i-1] >= id {
			return fault(InvalidInput, "topology-work", "工作chunk重复或非原数组序")
		}
		seen[id] = true
	}
	return nil
}
func mergeQualification(a, b HeightClosure) HeightClosure {
	ps, cs, ks := map[PointID]bool{}, map[CellID]bool{}, map[ChunkID]bool{}
	for _, v := range a.QualificationPoints {
		ps[v] = true
	}
	for _, v := range a.QualificationCells {
		cs[v] = true
	}
	for _, v := range a.QualificationChunks {
		ks[v] = true
	}
	for _, v := range b.QualificationPoints {
		ps[v] = true
	}
	for _, v := range b.QualificationCells {
		cs[v] = true
	}
	for _, v := range b.QualificationChunks {
		ks[v] = true
	}
	a.QualificationPoints = nil
	a.QualificationCells = nil
	a.QualificationChunks = nil
	for v := range ps {
		a.QualificationPoints = append(a.QualificationPoints, v)
	}
	for v := range cs {
		a.QualificationCells = append(a.QualificationCells, v)
	}
	for v := range ks {
		a.QualificationChunks = append(a.QualificationChunks, v)
	}
	sort.Slice(a.QualificationPoints, func(i, j int) bool { return a.QualificationPoints[i] < a.QualificationPoints[j] })
	sort.Slice(a.QualificationCells, func(i, j int) bool { return a.QualificationCells[i] < a.QualificationCells[j] })
	sort.Slice(a.QualificationChunks, func(i, j int) bool { return a.QualificationChunks[i] < a.QualificationChunks[j] })
	return a
}
func prepareTopologyNative(before *State, in TopologyInput) (*TopologyPlan, error) {
	return prepareTopologyWithSealNative(before, in, nil, nil, true)
}

// 有预算调用方按新增页/源构造上界付费，不重复计入旧H整根。
func PrepareTopologyWithWorkspace(before *State, in TopologyInput, check func(addedUpper, workspace uint64) error) (*TopologyPlan, error) {
	return guardNativeRead(func() (*TopologyPlan, error) {
		return prepareTopologyWithSealNative(before, in, nil, check, true)
	})
}

func prepareTopologyWithSealNative(before *State, in TopologyInput, seal func(*State) error, check func(addedUpper, workspace uint64) error, wantQualification bool) (*TopologyPlan, error) {
	in.nativeWater = in.Work.Water && before != nil && before.native != nil && in.Before.View.Native != nil
	if e := validateTopologyNet(before, in.UpdateInput); e != nil {
		return nil, e
	}
	for i, v := range [][]ChunkID{in.Work.PrimaryDisplayChunks, in.Work.DirtyRebuildChunks, in.Work.HeightChunks} {
		if e := orderedChunks(before.layout, v, i == 1); e != nil {
			return nil, e
		}
	}
	if check != nil {
		upper, e := topologyWorkspaceUpper(before, in)
		if e != nil {
			return nil, e
		}
		seal = func(s *State) error { return s.sealWithUpper(upper, check) }
		metadata, e := checkedAdd(upper, freezeMemoryUpper(before))
		if e != nil {
			return nil, e
		}
		if e := check(metadata, 0); e != nil {
			return nil, e
		}
		if in.Prefix != nil || in.Catalog != nil && in.Catalog.info.Key != before.TopologyCatalogKey() {
			// 前缀小头仍走原raw封存；其有限八MiB窗口在构造前一并付清。
			if e := check(metadata, OwnedUnionWorkspaceBytes); e != nil {
				return nil, e
			}
		}
	}
	originalBefore := before
	var specialMetadata []ChunkID
	if in.Prefix != nil {
		var e error
		before, e = before.RebindCliffPrefix(in.Prefix)
		if e != nil {
			return nil, e
		}
	}
	if in.Catalog != nil && in.Catalog.info.Key != before.TopologyCatalogKey() && in.Catalog.specialBaseKey == before.TopologyCatalogKey() {
		var e error
		before, specialMetadata, e = before.rebindSpecialCatalog(in.Catalog, in.Layers)
		if e != nil {
			return nil, e
		}
	}
	if in.Catalog == nil || in.Catalog.info.Key != before.TopologyCatalogKey() || in.Layers == nil || in.Layers.Info().DefinitionKey != specialDefinitionKey(before.special) || in.Layers.Info().InconsistentCount != 0 && (before.special == nil || before.special.ResourceUniverse() == nil) {
		return nil, fault(IdentityMismatch, "topology-input", "目录/当前层态未准备或不一致")
	}
	if in.Work.TraceKey == (Key{}) && len(in.Work.PrimaryDisplayChunks)+len(in.Work.DirtyRebuildChunks)+len(in.Work.HeightChunks) > 0 {
		return nil, fault(IdentityMismatch, "topology-work", "真实工作缺轨迹身份")
	}
	l := before.layout
	plans := map[ChunkID][]slotPlan{}
	reasonUpdates := map[uint32]GroundSkipReason{}
	var models []ModelID
	ownedUpper := before.cost.OwnedBytes
	var exportUpper uint64
	// 在任何实例复制前，先按每个真实新槽的源info核最坏正文预算。
	for _, id := range in.Work.DirtyRebuildChunks {
		old := pageGet(before.chunks, uint32(id))
		p, r, e := in.Catalog.chunkPlans(in.Before, id, old)
		if e != nil {
			return nil, e
		}
		plans[id] = p
		for cell, reason := range r {
			reasonUpdates[uint32(cell)] = reason
		}
		if old != nil {
			ownedUpper -= chunkOwned(old)
		}
		for _, sp := range p {
			m, ok := in.Catalog.models[sp.model]
			if !ok {
				return nil, fault(MissingResource, "topology-plan", "真实模型缺失")
			}
			n, e := checkedMul(m.Source.Info().RetainedBytes, 8)
			if e != nil {
				return nil, e
			}
			n, e = checkedAdd(n, 2048)
			if e != nil {
				return nil, e
			}
			ownedUpper, e = checkedAdd(ownedUpper, n)
			if e != nil {
				return nil, e
			}
			n, e = checkedMul(m.Source.Info().RetainedBytes, 4)
			if e != nil {
				return nil, e
			}
			n, e = checkedAdd(n, 1024)
			if e != nil {
				return nil, e
			}
			exportUpper, e = checkedAdd(exportUpper, n)
			if e != nil {
				return nil, e
			}
			models = appendUnique(models, sp.model)
		}
	}
	if ownedUpper > in.Limits.MaxOwnedBytes || exportUpper > in.Limits.MaxExportBytes {
		return nil, fault(CapacityExceeded, "topology-preflight", "完整候选实例或导出复制上界超预算")
	}
	sources, e := in.Catalog.instanceSources(models)
	if e != nil {
		return nil, e
	}
	next := before.Clone()
	next.stamp = in.Next
	next.native = in.Before.View.Native
	if !in.Work.Deferred && len(in.Changes) == 0 && before.native != nil && next.native != nil && before.native.Info().Key == next.native.Info().Key {
		next.native = before.native
	}
	next.layerState = in.Layers
	next.exportLimit = in.Limits.MaxExportBytes
	if in.Work.PaletteRewrite {
		next.rewriteRuntime(in.Work.GroundIDs)
	} else if len(in.Work.GroundIDs) > 0 {
		if len(in.Work.GroundIDs) < int(before.runtimeCount) {
			return nil, fault(IdentityMismatch, "palette", "完整表不得缩小")
		}
		for i, id := range in.Work.GroundIDs {
			if i < int(before.runtimeCount) {
				old, _ := before.RuntimeGround(uint32(i))
				if old.ID != id {
					return nil, fault(IdentityMismatch, "palette", "旧表前缀不符")
				}
			} else {
				if e := next.appendRuntime(id); e != nil {
					return nil, e
				}
			}
		}
	}
	p := &TopologyPlan{after: next, changes: append([]PointChange(nil), in.Changes...), permit: in.batch, water: in.nativeWater, prefix: in.Prefix}
	p.patch.Next = next
	p.info = TopologyPlanInfo{CatalogKey: originalBefore.TopologyCatalogKey(), BeforeKey: originalBefore.key, TraceKey: in.Work.TraceKey, Before: originalBefore.stamp, Next: in.Next, NativeMaintenance: len(in.Work.DirtyRebuildChunks)+len(in.Work.HeightChunks) > 0}
	pointUpdates := map[uint32]pointValue{}
	rawUpdates := map[uint32][7]byte{}
	surfaceCandidates := map[CellID]bool{}
	normalChanged := map[PointID]bool{}
	mark := func(q PointID) {
		for _, cell := range l.incident(q) {
			surfaceCandidates[cell] = true
		}
	}
	for _, change := range in.Changes {
		q := change.Index
		v := pageGet(next.points, uint32(q))
		pos, e := PointSurface(l, in.Before, q)
		if e != nil {
			return nil, e
		}
		if !equalVec(v.surface.Position, pos) {
			mark(q)
		}
		if !in.Work.Deferred {
			v.surface.Position = pos
		}
		if !in.Work.Deferred {
			v.variation = change.After[5] & 31
			v.surface.Display.AuthorGroundIndex = change.After[4] & 15
		}
		if !in.Work.Deferred {
			v.surface.Display = next.resolveDisplay(v.surface.Display)
		}
		if !in.Work.Deferred {
			pointUpdates[uint32(q)] = v
		}
		rawUpdates[uint32(q)] = change.After
		mark(q)
	}
	var copied uint64
	next.points, copied = pageApply(next.points, pointUpdates, pointBytes)
	p.patch.CopiedBytes += copied
	next.authorPages, copied = pageApply(next.authorPages, rawUpdates, rawBytes)
	p.patch.CopiedBytes += copied
	display := func(id ChunkID) error {
		updates := map[uint32]pointValue{}
		for _, q := range l.chunkPoints(id) {
			pd, e := in.Catalog.displayPlan(in.Before, q)
			if e != nil {
				return e
			}
			v := pageGet(next.points, uint32(q))
			raw := rawPoint(in.Before, q)
			d := DisplayTile{Point: q, AuthorGroundIndex: raw[4] & 15, Code: 14, Kind: DisplayInvalid}
			if pd.typ >= 0 && int(pd.typ) < len(in.Catalog.cliff) {
				row, ok := in.Catalog.rows[uint32(pd.typ)]
				if !ok {
					return fault(MissingResource, "topology-display", "实际类型行缺失")
				}
				tile := row.GroundTile
				if pd.upper {
					tile = row.UpperTile
				}
				if tile.Kind == CliffTileNothing {
					d.Code = 15
					d.Kind = DisplayNothing
				} else if tile.Kind == CliffTileID && tile.ID == (FourCC{}) {
					// 已知getter零值走55EDC0的早退；不查Ground池、不追加、不冒NOTH。
					d.Code = 15
					d.Kind = DisplayRuntimeGround
				} else if tile.Kind == CliffTileID {
					if !in.Catalog.groundSet[tile.ID] {
						return fault(MissingResource, "topology-display", "真实Ground池缺项")
					}
					if e := next.appendRuntime(tile.ID); e != nil {
						return e
					}
					index := pageGet(next.runtimeLookup, binary.LittleEndian.Uint32(tile.ID[:])).index
					d.Code = uint8(index) & 15
					d.Kind = DisplayRuntimeGround
					d.HasAllocation = true
					d.AllocatedRuntimeGroundIndex = index
					d.RequestedGroundID = tile.ID
				} else {
					return fault(MalformedResource, "topology-display", "tile分型不符")
				}
			}
			d = next.resolveDisplay(d)
			if v.surface.Display != d || v.variation != raw[5]&31 {
				v.variation = raw[5] & 31
				v.surface.Display = d
				next.noteFallback(q, d)
				updates[uint32(q)] = v
				mark(q)
			}
		}
		var b uint64
		next.points, b = pageApply(next.points, updates, pointBytes)
		p.patch.CopiedBytes += b
		return nil
	}
	nativeNormals := map[uint32][3]float32{}
	normals := func(points []PointID) error {
		updates := map[uint32]pointValue{}
		for _, q := range points {
			v := pageGet(next.points, uint32(q))
			if next.Scheduled() {
				pos, e := PointSurface(l, in.Before, q)
				if e != nil {
					return e
				}
				if !equalVec(v.surface.Position, pos) {
					v.surface.Position = pos
					updates[uint32(q)] = v
					mark(q)
				}
			}
			n, e := PointNormal(l, in.Before, q)
			if e != nil {
				return e
			}
			if next.native != nil {
				nativeNormals[uint32(q)] = [3]float32(n)
			}
			if !equalVec(v.surface.Normal, n) {
				v.surface.Normal = n
				updates[uint32(q)] = v
				normalChanged[q] = true
				mark(q)
			}
		}
		var b uint64
		next.points, b = pageApply(next.points, updates, pointBytes)
		p.patch.CopiedBytes += b
		return nil
	}
	changed := map[ChunkID]*chunkState{}
	getChunk := func(id ChunkID) *chunkState {
		if c := changed[id]; c != nil {
			return c
		}
		return pageGet(next.chunks, uint32(id))
	}
	cloneChunk := func(id ChunkID) *chunkState {
		if c := changed[id]; c != nil {
			return c
		}
		c := copyChunkForNormals(pageGet(next.chunks, uint32(id)))
		if c == nil {
			base, _ := l.NativeChunkBase(id)
			c = &chunkState{geometry: ChunkGeometry{Chunk: id, NativeBase: base}}
		}
		changed[id] = c
		return c
	}
	seam := func(a *slotState) error {
		if !next.profile.ColdSeam {
			return nil
		}
		r := a.geometry.Range
		for _, xy := range [2][2]int{{int(r[1]) - 1, int(r[0])}, {int(r[1]), int(r[0]) - 1}} {
			x, y := xy[0], xy[1]
			if x < 0 || y < 0 || x >= int(l.info.CellWidth) || y >= int(l.info.CellHeight) {
				continue
			}
			if next.special != nil {
				q, ok, e := next.special.FirstAtCell(int32(x), int32(y))
				if e != nil {
					return e
				}
				if ok {
					x, y = int(q.X), int(q.Y)
				}
			}
			id := l.cellChunk(CellID(y*int(l.info.CellWidth) + x))
			b := getChunk(id)
			if b == nil {
				continue
			}
			index := -1
			for i, s := range b.slots {
				q := s.geometry.Range
				if int64(x) >= int64(min(q[1], q[3])) && int64(x) <= int64(max(q[1], q[3])) && int64(y) >= int64(min(q[0], q[2])) && int64(y) <= int64(max(q[0], q[2])) {
					index = i
					break
				}
			}
			if index < 0 {
				continue
			}
			b = cloneChunk(id)
			if &b.slots[index] != a {
				if e := seamPair(a, &b.slots[index]); e != nil {
					return e
				}
			}
		}
		return nil
	}
	for _, id := range in.Work.PrimaryDisplayChunks {
		if e := display(id); e != nil {
			return nil, e
		}
	}
	dirty := map[ChunkID]bool{}
	for _, id := range in.Work.DirtyRebuildChunks {
		dirty[id] = true
		if e := display(id); e != nil {
			return nil, e
		}
		if e := normals(l.chunkPoints(id)); e != nil {
			return nil, e
		}
		base, _ := l.NativeChunkBase(id)
		c := &chunkState{geometry: ChunkGeometry{Chunk: id, NativeBase: base}}
		changed[id] = c
		// 原逐chunk先完成全部普通/坡道及special槽，再逐槽接缝；未来chunk仍为旧体。
		for _, plan := range plans[id] {
			nodes, b, e := instanceNodes(plan, sources)
			if e != nil {
				return nil, e
			}
			anchor, e := slotAnchor(l, plan)
			if e != nil {
				return nil, e
			}
			slot := slotState{plan: plan, anchor: anchor, base: b, geometry: SlotGeometry{SlotID: uint32(len(c.slots)), Range: plan.range4, Ramp: plan.ramp, Nodes: nodes}}
			if e := deformSlot(&slot, next, in.Before, true); e != nil {
				return nil, e
			}
			if e := prepareHotReads(&slot, l); e != nil {
				return nil, e
			}
			c.slots = append(c.slots, slot)
		}
		for i := range c.slots {
			if e := seam(&c.slots[i]); e != nil {
				return nil, e
			}
		}
		next.topologySelection = pageSet(next.topologySelection, uint32(id), slotSelectionKey(c.slots), keyBytes)
	}
	var heightPoints []PointID
	for _, c := range in.Changes {
		if c.Before[0] != c.After[0] || (c.Before[1]^c.After[1])&63 != 0 {
			heightPoints = append(heightPoints, c.Index)
		}
	}
	var hot HeightClosure
	// 作者递延阶段只留作者/dirty与display；真实PN及槽热变形属于后继维护。
	if len(heightPoints) != 0 && !in.Work.Deferred {
		hot, e = before.deps.Query(heightPoints)
		if e != nil {
			return nil, e
		}
		if !before.Scheduled() {
			if e := normals(hot.PointNormalWrites); e != nil {
				return nil, e
			}
		}
	}
	hotOrder := append([]ChunkID(nil), in.Work.HeightChunks...)
	for _, id := range hot.Execution {
		hotOrder = appendUnique(hotOrder, id)
	}
	for _, id := range hotOrder {
		if dirty[id] {
			continue
		}
		if before.Scheduled() {
			if e := normals(l.chunkPoints(id)); e != nil {
				return nil, e
			}
		}
		c := cloneChunk(id)
		for i := range c.slots {
			if e := deformSlot(&c.slots[i], next, in.Before, false); e != nil {
				return nil, e
			}
		}
	}
	next.reasons, copied = pageApply(next.reasons, reasonUpdates, reasonBytes)
	p.patch.CopiedBytes += copied
	for id := range reasonUpdates {
		surfaceCandidates[CellID(id)] = true
	}
	// 运行表只增不删；此前stock0的低编号最多16个，追加命中时局部重解原display。
	if !before.Scheduled() && next.runtimeCount > before.runtimeCount {
		for index := before.runtimeCount; index < min(next.runtimeCount, 16); index++ {
			visitFallback(next.fallbackPages[index], 0, 24, func(q PointID) {
				v := pageGet(next.points, uint32(q))
				if v.surface.Display.UsesStock0 && v.surface.Display.RuntimeGroundIndex == index {
					v.surface.Display = next.resolveDisplay(v.surface.Display)
					next.points = pageSet(next.points, uint32(q), v, pointBytes)
					mark(q)
				}
			})
			next.fallbackPages[index] = nil
		}
	}
	ids := make([]ChunkID, 0, len(changed))
	for id := range changed {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	full := before.cost
	var thisExport uint64
	for _, id := range ids {
		c := changed[id]
		for i := range c.slots {
			for j := range c.slots[i].geometry.Nodes {
				node := &c.slots[i].geometry.Nodes[j]
				if e := nodeReceiver(l, id, node, next.profile); e != nil {
					return nil, e
				}
				if e := normalLines(node, next.profile.DebugNormals, next.line); e != nil {
					return nil, e
				}
			}
		}
		refreshChunk(c, next)
		old := pageGet(before.chunks, uint32(id))
		if old != nil {
			oldCost := geometryCost(old)
			topologyAddCost(&full, oldCost, true)
			next.slots -= uint64(len(old.slots))
			for _, s := range old.slots {
				next.nodes -= uint64(len(s.geometry.Nodes))
				for _, n := range s.geometry.Nodes {
					next.layers -= uint64(len(n.Materials))
				}
			}
		}
		newCost := geometryCost(c)
		topologyAddCost(&full, newCost, false)
		thisExport += newCost.ExportBytes
		next.slots += uint64(len(c.slots))
		for _, s := range c.slots {
			next.nodes += uint64(len(s.geometry.Nodes))
			for _, n := range s.geometry.Nodes {
				next.layers += uint64(len(n.Materials))
			}
		}
		next.chunks = pageSet(next.chunks, uint32(id), c, chunkBytes)
		p.patch.CopiedBytes += hotCopied(c)
	}
	next.deps = before.deps.updateChunks(next.chunks, ids)
	if next.deps.bytes >= before.deps.bytes {
		full.OwnedBytes += next.deps.bytes - before.deps.bytes
	} else {
		full.OwnedBytes -= before.deps.bytes - next.deps.bytes
	}
	next.cost = full
	if next.Scheduled() && !in.Work.Deferred {
		for _, id := range in.Work.DirtyRebuildChunks {
			if e := next.publishGroundChunk(id); e != nil {
				return nil, e
			}
		}
		for _, id := range in.Work.PrimaryDisplayChunks {
			if e := next.publishGroundChunk(id); e != nil {
				return nil, e
			}
		}
	}
	if next.native != nil && len(nativeNormals) > 0 {
		ids := make([]uint32, 0, len(nativeNormals))
		for id := range nativeNormals {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		writes := make([]water.NativePointNormal, 0, len(ids))
		for _, id := range ids {
			writes = append(writes, water.NativePointNormal{Slot: id, Normal: nativeNormals[id]})
		}
		var e error
		nativeLimit := in.Limits.MaxOwnedBytes
		if in.Before.View.Native != nil || in.Work.nativeBaseline != nil {
			owned, err := water.NativePointsOwnedBytes([]*water.NativePointView{next.native, in.Before.View.Native, in.Work.nativeBaseline})
			if err != nil {
				return nil, err
			}
			extra := owned - next.native.Info().OwnedBytes
			if extra >= nativeLimit {
				return nil, fault(CapacityExceeded, "native-normal", "旧采样根与候选峰值不足")
			}
			nativeLimit -= extra
		}
		next.native, e = next.native.WithNormals(writes, water.NativePointLimits{MaxOwnedBytes: nativeLimit, MaxWorkSteps: uint64(len(ids)) + 1})
		if e != nil {
			return nil, e
		}
	}
	next.refreshTopologyCost()
	next.sealTopologySelection()
	if seal == nil {
		next.seal()
	} else if e := seal(next); e != nil {
		return nil, e
	}
	for id := range surfaceCandidates {
		a, e := before.GroundCell(id)
		if e != nil {
			return nil, e
		}
		b, e := next.GroundCell(id)
		if e != nil {
			return nil, e
		}
		different := !equalGroundCell(a, b)
		pts, _ := l.cellPoints(id)
		for _, q := range pts {
			old, _ := before.Point(q)
			n, _ := next.Point(q)
			different = different || !equalVec(old.Position, n.Position) || !equalVec(old.Normal, n.Normal)
		}
		if different {
			p.patch.ChangedSurfaceCells = append(p.patch.ChangedSurfaceCells, id)
		}
	}
	sort.Slice(p.patch.ChangedSurfaceCells, func(i, j int) bool { return p.patch.ChangedSurfaceCells[i] < p.patch.ChangedSurfaceCells[j] })
	for q := range normalChanged {
		a, _ := before.Point(q)
		b, _ := next.Point(q)
		if !equalVec(a.Normal, b.Normal) {
			p.patch.PointNormals = append(p.patch.PointNormals, PointNormalChange{q, a.Normal, b.Normal})
		}
	}
	sort.Slice(p.patch.PointNormals, func(i, j int) bool { return p.patch.PointNormals[i].Point < p.patch.PointNormals[j].Point })
	// display导出只列真正变化点，字段来源仍来自原执行顺序；这里排序仅规范出参。
	seenDisplay := map[PointID]bool{}
	for _, list := range [][]ChunkID{in.Work.PrimaryDisplayChunks, in.Work.DirtyRebuildChunks} {
		for _, id := range list {
			for _, q := range l.chunkPoints(id) {
				if seenDisplay[q] {
					continue
				}
				seenDisplay[q] = true
				a, _ := before.Point(q)
				b, _ := next.Point(q)
				if a.Display != b.Display {
					p.patch.DisplayDelta = append(p.patch.DisplayDelta, b.Display)
				}
			}
		}
	}
	sort.Slice(p.patch.DisplayDelta, func(i, j int) bool { return p.patch.DisplayDelta[i].Point < p.patch.DisplayDelta[j].Point })
	// M只消费after/patch，不构造随后丢弃的资格目录；普通作者仍保完整结果。
	if wantQualification {
		var qualify []PointID
		qualifySet := map[PointID]bool{}
		for _, q := range in.Work.QualificationPoints {
			qualifySet[q] = true
		}
		for _, c := range in.Changes {
			qualifySet[c.Index] = true
		}
		for _, id := range in.Work.DirtyRebuildChunks {
			for _, q := range l.chunkPoints(id) {
				qualifySet[q] = true
			}
		}
		for q := range qualifySet {
			qualify = append(qualify, q)
		}
		sort.Slice(qualify, func(i, j int) bool { return qualify[i] < qualify[j] })
		if len(qualify) != 0 {
			a, e := before.deps.Query(qualify)
			if e != nil {
				return nil, e
			}
			b, e := next.deps.Query(qualify)
			if e != nil {
				return nil, e
			}
			p.qualification = mergeQualification(a, b)
		}
	}
	p.patch.NativeVisits = append([]ChunkID(nil), in.Work.DirtyRebuildChunks...)
	for _, id := range in.Work.HeightChunks {
		p.patch.NativeVisits = appendUnique(p.patch.NativeVisits, id)
	}
	for _, id := range hot.NativeVisits {
		p.patch.NativeVisits = appendUnique(p.patch.NativeVisits, id)
	}
	p.patch.Touched = ids
	for _, id := range specialMetadata {
		p.patch.Touched = appendUnique(p.patch.Touched, id)
	}
	sort.Slice(p.patch.Touched, func(i, j int) bool { return p.patch.Touched[i] < p.patch.Touched[j] })
	for _, id := range ids {
		present := false
		for _, n := range p.patch.NativeVisits {
			present = present || n == id
		}
		if !present {
			p.patch.ReverseVisits = append(p.patch.ReverseVisits, id)
		}
	}
	p.patch.OwnedBytes = next.Cost().OwnedBytes
	p.info.AfterKey = next.key
	p.info.RuntimeChanged = next.derived != before.derived
	p.info.Cost = next.Cost()
	p.info.Cost.ExportBytes = thisExport
	p.info.CopiedBytes = p.patch.CopiedBytes
	p.info.PlanBytes = uint64(unsafe.Sizeof(*p)) + uint64(len(p.changes))*uint64(unsafe.Sizeof(PointChange{})) + uint64(len(ids)+len(p.patch.NativeVisits)+len(p.patch.ReverseVisits)+len(p.qualification.QualificationPoints)+len(p.qualification.QualificationCells)+len(p.qualification.QualificationChunks))*4 + uint64(len(p.patch.DisplayDelta))*uint64(unsafe.Sizeof(DisplayTile{})) + uint64(len(p.patch.PointNormals))*uint64(unsafe.Sizeof(PointNormalChange{})) + uint64(len(p.patch.ChangedSurfaceCells))*4
	if e := costWithin(p.info.Cost, in.Limits); e != nil {
		return nil, e
	}
	if p.info.PlanBytes > in.Limits.MaxOwnedBytes-p.info.Cost.OwnedBytes {
		return nil, fault(CapacityExceeded, "topology-plan", "计划自有正文超过剩余预算")
	}
	return p, nil
}
func EstimateTopology(before *State, in TopologyInput) (Cost, error) {
	p, e := PrepareTopology(before, in)
	if e != nil {
		return Cost{}, e
	}
	return p.info.Cost, nil
}

// 作者只执行成功尾的display；槽、PN与GPU cache由以后真实维护消费。
func PrepareAuthor(before *State, in TopologyInput, order uint64) (*TopologyPlan, SchedulePatch, error) {
	return PrepareAuthorWithWorkspace(before, in, order, nil)
}

func PrepareAuthorWithWorkspace(before *State, in TopologyInput, order uint64, check func(addedUpper, workspace uint64) error) (*TopologyPlan, SchedulePatch, error) {
	var sp SchedulePatch
	p, e := guardNativeRead(func() (*TopologyPlan, error) {
		var p *TopologyPlan
		var e error
		p, sp, e = prepareAuthorWithWorkspace(before, in, order, check)
		return p, e
	})
	return p, sp, e
}

func prepareAuthorWithWorkspace(before *State, in TopologyInput, order uint64, check func(addedUpper, workspace uint64) error) (*TopologyPlan, SchedulePatch, error) {
	if !before.Scheduled() || order <= before.schedule.order {
		return nil, SchedulePatch{}, fault(IdentityMismatch, "author-order", "前驱未调度或Order非后继")
	}
	original := in.Work
	limits := in.Limits
	oldOwned := before.Cost().OwnedBytes
	if oldOwned > limits.MaxOwnedBytes {
		return nil, SchedulePatch{}, fault(CapacityExceeded, "deferred-height", "前驱已超过作者候选信用")
	}
	var outerUpper, surfaceUpper uint64
	if check != nil {
		// 新merge数组含旧来源副本；旧H数组本身不在本次新增账内。
		outerUpper = uint64(unsafe.Sizeof(State{})) + uint64(unsafe.Sizeof(scheduleRoot{})) + uint64(len(before.schedule.resident))*4 + (uint64(len(before.schedule.heightSources))+2*uint64(len(in.Changes)))*4 + scheduleMetadataReserve(before)
		if e := check(outerUpper, 0); e != nil {
			return nil, SchedulePatch{}, e
		}
	}
	heightSources, heightCopied, e := appendHeightSources(before.schedule.heightSources, in.Changes, limits.MaxOwnedBytes-oldOwned)
	if e != nil {
		return nil, SchedulePatch{}, e
	}
	// 新来源候选在纯拓扑构造期间也存活，不能让两者分别占满同一上限。
	in.Limits.MaxOwnedBytes -= heightCopied
	in.Work.Deferred = true
	in.Work.DirtyRebuildChunks = nil
	in.Work.HeightChunks = nil
	if original.RampFailure || original.History {
		in.Work.PrimaryDisplayChunks = nil
	}
	var topologyCheck func(addedUpper, workspace uint64) error
	if check != nil {
		topologyCheck = func(addedUpper, workspace uint64) error {
			upper, e := checkedAdd(outerUpper, addedUpper)
			if e != nil {
				return e
			}
			surfaceUpper = max(surfaceUpper, upper)
			return check(upper, workspace)
		}
	}
	p, e := PrepareTopologyWithWorkspace(before, in, topologyCheck)
	if e != nil {
		return nil, SchedulePatch{}, e
	}
	n := p.after
	if n.runtimeCount > before.runtimeCount && n.stamp.Revision == before.stamp.Revision && in.batch == nil {
		if n.stamp.Revision == ^uint64(0) {
			return nil, SchedulePatch{}, fault(CapacityExceeded, "author-revision", "作者版本溢出")
		}
		n.stamp.Revision++
		p.info.Next = n.stamp
	}
	r := *before.schedule
	r.copied = 0
	r.resident = append([]ChunkID(nil), before.schedule.resident...)
	r.order = order
	if len(original.TileQueryChunks) > 0 {
		r.tileQuery.LastProducedCount = 0
	}
	r.required = order
	r.heightSources = heightSources
	r.copied += heightCopied
	updates := map[uint32]ChunkSchedule{}
	mark := func(id ChunkID, bits uint16) {
		v, ok := updates[uint32(id)]
		if !ok {
			v = pageGet(r.chunks, uint32(id))
		}
		v.Dirty |= bits
		v.PendingAuthorOrder = order
		updates[uint32(id)] = v
	}
	// 作者只累加原维护请求；特殊完整Build及纯调色板display仍保各自来源域。
	for _, id := range original.DirtyRebuildChunks {
		bits := uint16(0x8100)
		if in.Catalog != nil && in.Catalog.specialBaseKey == before.TopologyCatalogKey() && len(original.PrimaryDisplayChunks) == 0 {
			bits = 0x8000
		}
		mark(id, bits)
	}
	for _, id := range original.HeightChunks {
		mark(id, 0x0103)
	}
	if len(original.DirtyRebuildChunks)+len(original.HeightChunks) == 0 {
		for _, change := range in.Changes {
			bits := uint16(0)
			d := change.Before
			v := change.After
			if d[0] != v[0] || (d[1]^v[1])&63 != 0 {
				bits |= 0x0103
			}
			if (d[4]^v[4])&0x9f != 0 || d[5] != v[5] || d[6] != v[6] {
				bits |= 0x8114
			}
			if (d[4]^v[4])&32 != 0 {
				bits |= 0x0110
			}
			for _, cell := range n.layout.incident(change.Index) {
				mark(n.layout.cellChunk(cell), bits)
			}
		}
	}
	for _, id := range original.PrimaryDisplayChunks {
		if !original.RampFailure && !original.History {
			mark(id, 0x0004)
		}
	}
	if original.PaletteRewrite {
		for _, id := range paletteRewriteChunks(before, n) {
			mark(id, 0x0004)
		}
	}
	if original.CliffPalette && in.Prefix != nil {
		// 崖型不入寻路核，不另置0x0100；0x8000重建仍按原destroy→pathing→build次序重派生。
		for _, id := range cliffRewriteChunks(before, n, in.Before) {
			mark(id, 0x8014)
		}
	}
	for _, id := range original.TileQueryChunks {
		mark(id, 8)
		produceNativeTileQuery(&r, id, original.TraceKey)
	}
	if original.CliffPalette {
		// 崖表作者（含Undo/Redo）：display将重算的块所需的崖GroundTile/UpperTile并入本作者运行表。
		var display []ChunkID
		for id, v := range updates {
			if v.Dirty&0x8004 != 0 {
				display = append(display, ChunkID(id))
			}
		}
		if e := n.appendCliffDisplayTiles(in.Catalog, in.Before, display); e != nil {
			return nil, SchedulePatch{}, e
		}
	}
	for _, v := range updates {
		scheduleSet(&r, v)
	}
	r.seal(n.layout)
	n.schedule = &r
	n.refreshTopologyCost()
	if e := n.sealWithUpper(surfaceUpper, check); e != nil {
		return nil, SchedulePatch{}, e
	}
	if e := costWithin(n.Cost(), limits); e != nil {
		return nil, SchedulePatch{}, e
	}
	p.info.AfterKey = n.key
	p.info.RuntimeChanged = n.derived != before.derived
	p.patch.Next = n
	p.info.Cost = n.Cost()
	sp := SchedulePatch{Next: n, Before: before.ScheduleInfo(), After: n.ScheduleInfo(), Surface: p.Patch(), CopiedBytes: r.copied}
	for _, id := range original.TileQueryChunks {
		sp.Actions = append(sp.Actions, ScheduleAction{Kind: ScheduleTileQueryProduce, Chunk: id, Dirty: 8})
	}
	return p, sp, nil
}
