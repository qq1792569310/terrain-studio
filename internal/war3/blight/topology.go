package blight

import (
	"runtime"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"unsafe"
)

type TopologyUpdateInput struct {
	Before  cliff.GroundSnapshot
	Changes []cliff.PointChange
	Surface *cliff.TopologyPlan
	Limits  Limits
}

func topologyUpdate(s *State, in TopologyUpdateInput) (UpdateInput, updatePlan, error) {
	if s == nil || s.surface == nil || in.Surface == nil {
		return UpdateInput{}, updatePlan{}, fault(InvalidInput, "topology", "缺旧态或同笔真实表面计划")
	}
	i := in.Surface.Info()
	catalog := s.surface.TopologyCatalogKey()
	if catalog == (cliff.Key{}) || catalog != i.CatalogKey {
		return UpdateInput{}, updatePlan{}, fault(IdentityMismatch, "topology", "完整稳定目录不符")
	}
	u := cliff.UpdateInput{Before: in.Before, Next: i.Next, Changes: in.Changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
	if e := in.Surface.Validate(s.surface, u, catalog); e != nil {
		return UpdateInput{}, updatePlan{}, e
	}
	input := UpdateInput{Before: in.Before, Changes: in.Changes, Surface: in.Surface.Patch(), Limits: in.Limits}
	plan, e := planUpdateMode(s, input, true)
	return input, plan, e
}
func EstimateTopology(s *State, in TopologyUpdateInput) (Cost, error) {
	_, p, e := topologyUpdate(s, in)
	return p.cost, e
}
func PrepareTopology(s *State, in TopologyUpdateInput) (Patch, error) {
	u, p, e := topologyUpdate(s, in)
	if e != nil {
		return Patch{}, e
	}
	// 普通GroundCell隐藏不筛除R7原四邻mask；只消费真实完整Point和原UV核。
	return applyUpdatePlan(s, u, p, true)
}

// 冷绑定或维护最终根只换同体Surface，不重算暖WPM，也不另造Blight正文。
func RebindSurface(s *State, surface *cliff.State) *State {
	if s == nil || surface == nil {
		return nil
	}
	n := s.Clone()
	n.surface = surface
	n.stamp = surface.Info().GroundStamp
	if surface.Scheduled() {
		if owned, e := OwnedUnionBytes([]*State{n}); e == nil {
			n.cost.OwnedBytes = owned
		}
	}
	n.seal()
	return n
}
func DeferTopology(s *State, in UpdateInput) (Patch, error) {
	meta, e := validateUpdateMode(s, in, true)
	if e != nil {
		return Patch{}, e
	}
	n := s.Clone()
	n.surface = in.Surface.Next
	n.stamp = in.Surface.Next.Info().GroundStamp
	var copied uint64
	n.meta, copied = n.meta.apply(meta, encodeMeta)
	if n.surface.Scheduled() {
		if owned, e := OwnedUnionBytes([]*State{n}); e == nil {
			n.cost.OwnedBytes = owned
		}
	}
	n.seal()
	cost := n.cost
	cost.ExportBytes = 0
	return Patch{Next: n, Cost: cost, CopiedBytes: copied}, nil
}

// 已延期的紧凑作者页是最新值；这里只运行实际选中的resident派生块。
func Scheduled(s *State, in UpdateInput, chunks []cliff.ChunkID) (Patch, error) {
	return scheduledWithOwned(s, in, chunks, nil)
}

func scheduledWithOwned(s *State, in UpdateInput, chunks []cliff.ChunkID, owned func(*State) (uint64, error)) (Patch, error) {
	in.Surface.Touched = append([]cliff.ChunkID(nil), chunks...)
	in.Surface.NativeVisits = append([]cliff.ChunkID(nil), chunks...)
	in.Surface.ReverseVisits = nil
	in.Surface.ChangedSurfaceCells = nil
	in.Changes = nil
	in.Before.View.Patch = nil
	plan, e := planUpdateMode(s, in, true)
	if e != nil {
		return Patch{}, e
	}
	return applyUpdatePlanOwned(s, in, plan, true, owned)
}

// ScheduledMaintenance只在同一次M内复用真实量测；不保索引或跨M缓存。
type ScheduledMaintenance struct {
	before, current *State
	owned, newOwned uint64
}

// 第二返回值仅为会话存活期间的scratch，不属于返回Plan的Retained。
func BeginScheduledMaintenance(before *State, check func(workspace uint64) error) (*ScheduledMaintenance, uint64, error) {
	if check == nil {
		return nil, 0, fault(InvalidInput, "scheduled-maintenance", "缺工作区预付回调")
	}
	retained := uint64(unsafe.Sizeof(ScheduledMaintenance{}))
	workspace, e := checkedAdd(retained, OwnedUnionWorkspace([]*State{before}))
	if e != nil {
		return nil, 0, e
	}
	if e = check(workspace); e != nil {
		return nil, 0, e
	}
	owned, e := OwnedUnionBytes([]*State{before})
	if e != nil {
		return nil, 0, e
	}
	return &ScheduledMaintenance{before: before, current: before, owned: owned}, retained, nil
}

func blightDocumentPart(s *State) ownedPart {
	return ownedPart{uintptr(unsafe.Pointer(unsafe.StringData(s.stamp.DocumentID))), uint64(len(s.stamp.DocumentID))}
}

func (m *ScheduledMaintenance) newHeadBytes(s *State) uint64 {
	var n uint64
	if s != m.before {
		n = uint64(unsafe.Sizeof(*s))
	}
	if p := blightDocumentPart(s); p.address != 0 && p != blightDocumentPart(m.before) {
		n += p.bytes
	}
	return n
}

func (m *ScheduledMaintenance) measure(next *State) (uint64, uint64, error) {
	if next.meta.root == m.current.meta.root && next.chunks.root == m.current.chunks.root {
		// 只换小头/借用Surface时，正文身份不变；字符串按实际backing而非值判断新增。
		owned, e := checkedAdd(m.owned-uint64(len(m.current.stamp.DocumentID)), uint64(len(next.stamp.DocumentID)))
		if e != nil {
			return 0, 0, e
		}
		added, e := checkedAdd(m.newOwned-m.newHeadBytes(m.current), m.newHeadBytes(next))
		return owned, added, e
	}
	owned, e := OwnedUnionBytes([]*State{next})
	if e != nil {
		return 0, 0, e
	}
	return owned, NewOwnedBytes(m.before, next), nil
}

// Apply仍走原规划/构造与验证；只有全部成功后才推进会话当前根。
func (m *ScheduledMaintenance) Apply(in UpdateInput, chunks []cliff.ChunkID) (Patch, uint64, error) {
	var added uint64
	p, e := scheduledWithOwned(m.current, in, chunks, func(next *State) (uint64, error) {
		owned, n, e := m.measure(next)
		added = n
		return owned, e
	})
	if e != nil {
		return Patch{}, 0, e
	}
	m.current, m.owned, m.newOwned = p.Next, p.Next.cost.OwnedBytes, added
	return p, added, nil
}

func (m *ScheduledMaintenance) RebindSurface(surface *cliff.State) (*State, uint64, error) {
	if surface == nil {
		return nil, 0, fault(InvalidInput, "scheduled-maintenance", "缺最终Surface")
	}
	next := m.current.Clone()
	next.surface = surface
	next.stamp = surface.Info().GroundStamp
	owned, added, e := m.measure(next)
	if e != nil {
		return nil, 0, e
	}
	next.cost.OwnedBytes = owned
	next.seal()
	m.current, m.owned, m.newOwned = next, owned, added
	return next, added, nil
}

// 只建作者紧凑meta与空块目录，首次实际维护才物化荒芜几何。
func EstimateLogicalCold(in ColdInput) (Cost, error) {
	if in.Surface == nil || !in.Surface.LogicalCold() {
		return Cost{}, fault(IdentityMismatch, "logical-cold", "表面不是真正逻辑初根")
	}
	layout, e := validateCold(in)
	if e != nil {
		return Cost{}, e
	}
	cost, e := fullCost(layout, 0, uint64(len(in.Ground.Stamp.DocumentID)))
	if e != nil {
		return Cost{}, e
	}
	cost.ExportBytes = 0
	if e = within(cost, in.Ground.View.PointCount(), in.Limits); e != nil {
		return Cost{}, e
	}
	return cost, nil
}

func CompileLogicalCold(in ColdInput) (*State, error) {
	cost, e := EstimateLogicalCold(in)
	if e != nil {
		return nil, e
	}
	layout := in.Surface.Layout().Info()
	s := &State{definition: in.Definition, surface: in.Surface, layout: layout, stamp: in.Ground.Stamp, cost: cost, exportLimit: in.Limits.MaxExportBytes}
	s.meta = newTable(in.Ground.View.PointCount(), func(id uint32) pointMeta { return nativePointMetadata(in.Ground.View, id) }, encodeMeta)
	// fullCost(0)已计每块头；合法空头闭合Export/首次维护读口，不生成records或顶点。
	s.chunks = newTable(s.chunkCount(), func(id uint32) *chunkData {
		c := &chunkData{geometry: ChunkGeometry{Chunk: cliff.ChunkID(id), DefinitionKey: in.Definition.info.Key, NativeClass: 0xf0}}
		sealChunk(c)
		return c
	}, encodeChunk)
	s.seal()
	return s, nil
}

// Blight只拥有表/荒芜体；借用的Surface由跨根并集统一收费。
func (s *State) SurfaceRoot() *cliff.State {
	if s == nil {
		return nil
	}
	return s.surface
}

type ownedPart struct {
	address uintptr
	bytes   uint64
}
type blightOwnership struct {
	seen  map[ownedPart]bool
	nodes map[uintptr]bool
	total uint64
}

// 去重工作区按根计：meta根每256点一页，块根每块约10项，每项按64B记，与OwnedUnionWorkspace同式。
func (s *State) metaWorkspaceBytes() uint64  { return ((s.pointCount()+255)/256*4 + 64) * 64 }
func (s *State) chunkWorkspaceBytes() uint64 { return (s.chunkCount()*10 + 64) * 64 }

// R86c：前后一对（同布局）NewOwnedBytes的去重工作区上界，即两状态头与两份meta根、两份块根全不共享时之和。
// 编辑侧按本图尺寸预扣，替代原固定2MiB：193×193图3040768B（约2.9MiB），17×17测试图38400B。
func (s *State) PairWorkspaceBytes() uint64 {
	return 2 * (256 + s.metaWorkspaceBytes() + s.chunkWorkspaceBytes())
}

// R86d：多根并集的去重工作区报价，每状态头256B，每个不同meta根、不同块根各按本布局计一份目录。
// 调用方在OwnedUnionBytes之前按此报价预扣，返回即释放；根超过64个时返回最大值，使预扣必然拒绝。
// 原固定2MiB门在257×257图上单状态单根即需2696192B（块目录约2.5MiB），复合笔刷、水批与维护全被拒绝。
func OwnedUnionWorkspace(states []*State) uint64 {
	var n uint64
	var roots [64]uintptr
	count := 0
	for _, s := range states {
		if s == nil {
			continue
		}
		n += 256
		for i, id := range [2]uintptr{uintptr(unsafe.Pointer(s.meta.root)), uintptr(unsafe.Pointer(s.chunks.root))} {
			seen := false
			for _, v := range roots[:count] {
				if v == id {
					seen = true
					break
				}
			}
			if seen {
				continue
			}
			if count == len(roots) {
				return ^uint64(0)
			}
			roots[count] = id
			count++
			if i == 0 {
				n += s.metaWorkspaceBytes()
			} else {
				n += s.chunkWorkspaceBytes()
			}
		}
	}
	return n
}
func (o *blightOwnership) add(address uintptr, bytes uint64, count bool) {
	if address == 0 || bytes == 0 {
		return
	}
	p := ownedPart{address, bytes}
	if !o.seen[p] {
		o.seen[p] = true
		if count {
			o.total += bytes
		}
	}
}
func addBlightSlice[T any](o *blightOwnership, v []T, count bool) {
	if cap(v) > 0 {
		o.add(uintptr(unsafe.Pointer(unsafe.SliceData(v))), uint64(cap(v))*uint64(unsafe.Sizeof(*new(T))), count)
	}
}
func walkBlightTable[T any](o *blightOwnership, n *tableNode[T], count bool, body func(*blightOwnership, T, bool)) {
	if n == nil {
		return
	}
	id := uintptr(unsafe.Pointer(n))
	if o.nodes[id] {
		return
	}
	o.nodes[id] = true
	o.add(id, uint64(unsafe.Sizeof(*n)), count)
	if n.page != nil {
		o.add(uintptr(unsafe.Pointer(n.page)), uint64(unsafe.Sizeof(*n.page)), count)
		if body != nil {
			for _, v := range n.page {
				body(o, v, count)
			}
		}
	}
	walkBlightTable(o, n.left, count, body)
	walkBlightTable(o, n.right, count, body)
}
func blightBody(o *blightOwnership, c *chunkData, count bool) {
	if c == nil {
		return
	}
	id := uintptr(unsafe.Pointer(c))
	if o.nodes[id] {
		return
	}
	o.nodes[id] = true
	o.add(id, uint64(unsafe.Sizeof(*c)), count)
	g := c.geometry
	addBlightSlice(o, g.Records, count)
	addBlightSlice(o, g.Position, count)
	addBlightSlice(o, g.Normal, count)
	addBlightSlice(o, g.UV, count)
	addBlightSlice(o, g.Indices, count)
}
func walkBlightState(o *blightOwnership, s *State, count bool) {
	if s == nil {
		return
	}
	o.add(uintptr(unsafe.Pointer(s)), uint64(unsafe.Sizeof(*s)), count)
	walkBlightTable(o, s.meta.root, count, (func(*blightOwnership, pointMeta, bool))(nil))
	walkBlightTable(o, s.chunks.root, count, blightBody)
	if len(s.stamp.DocumentID) > 0 {
		o.add(uintptr(unsafe.Pointer(unsafe.StringData(s.stamp.DocumentID))), uint64(len(s.stamp.DocumentID)), count)
	}
}

// 工作区已由调用方按OwnedUnionWorkspace预扣，这里只限状态数，不再按固定字节门拒绝。
func OwnedUnionBytes(states []*State) (uint64, error) {
	if len(states) > 16 {
		return 0, fault(CapacityExceeded, "owned-union", "held根超过16个")
	}
	o := blightOwnership{seen: map[ownedPart]bool{}, nodes: map[uintptr]bool{}}
	for _, s := range states {
		if s == nil || s.meta.root == nil || s.chunks.root == nil {
			return 0, fault(IdentityMismatch, "owned-union", "缺冻结表")
		}
		walkBlightState(&o, s, true)
	}
	runtime.KeepAlive(states)
	return o.total, nil
}

// R86b：前后一对最多两份meta根与两份块根，去重工作区只随布局定，不再按固定2MiB拒绝。
// 原门对193×193图（2304块/37249点）冷维护COW块表后实为2×(2304×10+64)×64+(146×4+64)×64+512≈2.9MB，
// 超2MiB即返回哨兵，编辑侧报“历史容量不足”，整图首帧不出（0F3A5842、C39F6F4C）。
func NewOwnedBytes(before, after *State) uint64 {
	o := blightOwnership{seen: map[ownedPart]bool{}, nodes: map[uintptr]bool{}}
	walkBlightState(&o, before, false)
	walkBlightState(&o, after, true)
	runtime.KeepAlive(before)
	runtime.KeepAlive(after)
	return o.total
}

func (s *State) SelectedExportBytes(ids []cliff.ChunkID) uint64 {
	if s == nil {
		return 0
	}
	var n uint64
	for _, id := range ids {
		c := s.chunks.get(uint32(id))
		if c == nil {
			continue
		}
		g := c.geometry
		n += uint64(unsafe.Sizeof(g)) + uint64(len(g.Records))*uint64(unsafe.Sizeof(CellRecord{})) + uint64(len(g.Position)+len(g.Normal))*12 + uint64(len(g.UV))*8 + uint64(len(g.Indices))*2
	}
	return n
}

// 规划/物化前的真实单阶段上界，包含旧BP pin和新头/目录/最多16个quad的同时正文。
func ScheduledPeakBytes(s *State, chunks []cliff.ChunkID) (uint64, error) {
	if s == nil || s.surface == nil {
		return 0, fault(InvalidInput, "scheduled-peak", "缺旧荒芜态")
	}
	n := uint64(unsafe.Sizeof(State{})) + uint64(unsafe.Sizeof(cliff.State{})) + uint64(len(chunks))*(uint64(unsafe.Sizeof(chunkPlan{}))+uint64(unsafe.Sizeof(chunkData{}))+16*quadPayloadBytes()+256*uint64(unsafe.Sizeof((*chunkData)(nil)))+uint64(s.chunks.level+1)*uint64(unsafe.Sizeof(tableNode[*chunkData]{}))+2048)
	return n, nil
}
