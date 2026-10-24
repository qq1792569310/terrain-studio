package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sort"
	"unsafe"
)

// 快照由B从同次成功SetView物化；A不另从Eye推导第二套矩阵。
type ScheduleCamera struct {
	ProfileKey, SourceKey                   Key
	ViewRevision, ViewEpoch, CameraRevision uint64
	Width, Height                           uint32
	View, Projection                        [16]float32
	Eye, Target, Direction                  [3]float32
	Rect                                    [4]float32
	Planes                                  [6][4]float32
	CornerSelection                         [6][3]uint8
}

type SchedulePolicy struct {
	Key, BootstrapKey                          Key
	EditorPathingEnabled, EvictInactiveEnabled bool
}

type ScheduleRequest struct {
	CycleSerial uint64
	Camera      ScheduleCamera
	Policy      SchedulePolicy
}

type ScheduleInput struct {
	CandidateBytes                          uint64
	DocID                                   string
	AuthorRevision, BeforeOrder, AfterOrder uint64
	CycleSerial                             uint64
	Tick                                    uint32
	BeforeSurfaceKey, BeforeScheduleKey     Key
	CurrentPaletteKey, LayoutKey            Key
	Camera                                  ScheduleCamera
	Policy                                  SchedulePolicy
}

type ChunkSchedule struct {
	ID                                               ChunkID
	Dirty                                            uint16
	Flags                                            uint8
	LastUse                                          uint32
	BuiltPaletteKey, ExecutedWPMKey, StoredBoundsKey Key
	StoredBounds                                     AABB
	CachePresent                                     bool
	CacheKey                                         Key
	PendingAuthorOrder                               uint64
}

type ScheduleSummary struct {
	Key, DerivedKey, PendingKey, ScopeKey, BootstrapKey Key
	Tick                                                uint32
	PhysicalCount, ResidentCount, PendingCount          uint32
	RequiredAuthorOrder, VisibleExecutedThroughOrder    uint64
	CoverageKey                                         Key
	Order                                               uint64
}

type ScheduleActionKind uint8

const (
	ScheduleBuild ScheduleActionKind = iota + 1
	ScheduleDestroy
	ScheduleCacheCreate
	ScheduleCacheRetire
	SchedulePathing
	ScheduleHeight
	ScheduleMaterial
	ScheduleBlight
	ScheduleDiagnostic
	ScheduleWater
)

type ScheduleAction struct {
	Kind  ScheduleActionKind
	Chunk ChunkID
	Dirty uint16
}

// 切片是实际执行序；Touched去重。B不能把它替换为扫描全部作者块。
type ScheduleExecution struct {
	Kind    ScheduleActionKind
	Chunk   ChunkID
	Surface *State
}

type SchedulePatch struct {
	CopiedBytes                                    uint64
	Executions                                     []ScheduleExecution
	Next                                           *State
	Before, After                                  ScheduleSummary
	Surface                                        HeightPatch
	Rebuilt, Destroyed, CacheCreated, CacheRetired []ChunkID
	Touched, PathingChunks, BlightChunks           []ChunkID
	Actions                                        []ScheduleAction
}

type scheduleRoot struct {
	copied                                   uint64
	pendingPages                             *pageNode[Key]
	pendingCount                             uint32
	chunks                                   *pageNode[ChunkSchedule]
	resident                                 []ChunkID
	key, pending, scope, bootstrap, coverage Key
	tick                                     uint32
	order, required, visible                 uint64
}

func scheduleChunkBytes(v ChunkSchedule) []byte {
	b := appendU32(appendU32(nil, uint32(v.ID)), uint32(v.Dirty))
	b = append(b, v.Flags)
	b = appendU32(b, v.LastUse)
	for _, key := range []Key{v.BuiltPaletteKey, v.ExecutedWPMKey, v.StoredBoundsKey, v.CacheKey} {
		b = append(b, key[:]...)
	}
	for _, vector := range []Vec3{v.StoredBounds.Min, v.StoredBounds.Max} {
		for _, x := range vector {
			b = appendU32(b, math.Float32bits(x))
		}
	}
	b = binary.LittleEndian.AppendUint64(b, v.PendingAuthorOrder)
	if v.CachePresent {
		return append(b, 1)
	}
	return append(b, 0)
}

func (r *scheduleRoot) seal(l *GridLayout) {
	r.pending = pageKey(r.pendingPages)
	h := sha256.New()
	h.Write([]byte("R11/Schedule/1"))
	key := pageKey(r.chunks)
	h.Write(key[:])
	for _, k := range []Key{r.scope, r.bootstrap, r.pending, r.coverage} {
		h.Write(k[:])
	}
	h.Write(binary.LittleEndian.AppendUint32(nil, r.tick))
	for _, n := range []uint64{r.order, r.required, r.visible} {
		h.Write(binary.LittleEndian.AppendUint64(nil, n))
	}
	for _, id := range r.resident {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(id)))
	}
	copy(r.key[:], h.Sum(nil))
}

func (s *State) Scheduled() bool { return s != nil && s.schedule != nil }

func (s *State) ScheduleInfo() ScheduleSummary {
	if !s.Scheduled() {
		return ScheduleSummary{}
	}
	r := s.schedule
	out := ScheduleSummary{Key: r.key, DerivedKey: s.derived, PendingKey: r.pending, ScopeKey: r.scope, BootstrapKey: r.bootstrap, Tick: r.tick, PhysicalCount: s.layout.info.ChunkWidth * s.layout.info.ChunkHeight, ResidentCount: uint32(len(r.resident)), RequiredAuthorOrder: r.required, VisibleExecutedThroughOrder: r.visible, CoverageKey: r.coverage, Order: r.order}
	out.PendingCount = r.pendingCount
	return out
}

func (s *State) ScheduleChunks() []ChunkSchedule {
	if !s.Scheduled() {
		return nil
	}
	out := make([]ChunkSchedule, 0, s.layout.info.ChunkWidth*s.layout.info.ChunkHeight)
	for _, id := range s.layout.ColdChunkOrder() {
		out = append(out, pageGet(s.schedule.chunks, uint32(id)))
	}
	return out
}

func (s *State) GroundIDs() []FourCC {
	if s == nil {
		return nil
	}
	out := make([]FourCC, s.RuntimeGroundCount())
	for i := range out {
		r, _ := s.RuntimeGround(uint32(i))
		out[i] = r.ID
	}
	return out
}

func PaletteKey(ids []FourCC) Key {
	h := sha256.New()
	h.Write([]byte("R11/Palette/1"))
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(ids))))
	for _, id := range ids {
		h.Write(id[:])
	}
	var k Key
	copy(k[:], h.Sum(nil))
	return k
}

func (s *State) PaletteKey() Key {
	if s == nil {
		return Key{}
	}
	h := sha256.New()
	h.Write([]byte("R11/Palette/1"))
	h.Write(binary.LittleEndian.AppendUint32(nil, s.RuntimeGroundCount()))
	for i := uint32(0); i < s.RuntimeGroundCount(); i++ {
		r, _ := s.RuntimeGround(i)
		h.Write(r.ID[:])
	}
	var k Key
	copy(k[:], h.Sum(nil))
	return k
}

func ScheduleScopeKey(camera ScheduleCamera, policy SchedulePolicy) (Key, error) {
	if camera.ProfileKey == (Key{}) || camera.SourceKey == (Key{}) || policy.Key == (Key{}) || policy.BootstrapKey == (Key{}) || camera.Width == 0 || camera.Height == 0 || camera.Rect[0] >= camera.Rect[2] || camera.Rect[1] >= camera.Rect[3] {
		return Key{}, fault(InvalidInput, "schedule-scope", "真实相机、政策或有限矩形缺失")
	}
	h := sha256.New()
	h.Write([]byte("R11/ScheduleScope/1"))
	for _, key := range []Key{camera.ProfileKey, camera.SourceKey, policy.Key, policy.BootstrapKey} {
		h.Write(key[:])
	}
	for _, array := range [][]float32{camera.View[:], camera.Projection[:], camera.Eye[:], camera.Target[:], camera.Direction[:], camera.Rect[:]} {
		for _, value := range array {
			if !finite(value) {
				return Key{}, fault(InvalidInput, "schedule-scope", "相机非有限")
			}
			h.Write(binary.LittleEndian.AppendUint32(nil, math.Float32bits(value)))
		}
	}
	for i, plane := range camera.Planes {
		for _, value := range plane {
			if !finite(value) {
				return Key{}, fault(InvalidInput, "schedule-scope", "平面非有限")
			}
			h.Write(binary.LittleEndian.AppendUint32(nil, math.Float32bits(value)))
		}
		for _, selectMax := range camera.CornerSelection[i] {
			if selectMax > 1 {
				return Key{}, fault(InvalidInput, "schedule-scope", "corner选择无效")
			}
			h.Write([]byte{selectMax})
		}
	}
	for _, n := range []uint64{camera.ViewRevision, camera.ViewEpoch, camera.CameraRevision, uint64(camera.Width), uint64(camera.Height)} {
		h.Write(binary.LittleEndian.AppendUint64(nil, n))
	}
	for _, flag := range []bool{policy.EditorPathingEnabled, policy.EvictInactiveEnabled} {
		if flag {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	var k Key
	copy(k[:], h.Sum(nil))
	return k, nil
}

// 这里只改变逻辑冷根，已编译的目录源不等于已驻留实例或GPU cache。
func ColdSchedule(before *State, limits Limits) (*State, error) {
	if before == nil || before.catalog == nil || before.schedule != nil {
		return nil, fault(IdentityMismatch, "schedule-cold", "缺同体目录或重复绑定")
	}
	if err := checkLimits(limits); err != nil {
		return nil, err
	}
	n := before.Clone()
	r := &scheduleRoot{}
	h := sha256.New()
	h.Write([]byte("V3LogicalColdBounds1"))
	h.Write(before.layout.info.Key[:])
	for _, id := range before.layout.ColdChunkOrder() {
		points := before.layout.chunkPoints(id)
		bounds := AABB{Min: Vec3{float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))}, Max: Vec3{float32(math.Inf(-1)), float32(math.Inf(-1)), float32(math.Inf(-1))}}
		for _, q := range points {
			p := pageGet(before.points, uint32(q)).surface.Position
			for axis := range p {
				bounds.Min[axis] = min(bounds.Min[axis], p[axis])
				bounds.Max[axis] = max(bounds.Max[axis], p[axis])
			}
		}
		if old := pageGet(before.chunks, uint32(id)); old != nil {
			n.cost.OwnedBytes -= chunkOwned(old)
		}
		v := ChunkSchedule{ID: id, Dirty: 0x8000, StoredBounds: bounds}
		v.StoredBoundsKey = boundsKey(bounds)
		h.Write(v.StoredBoundsKey[:])
		scheduleSet(r, v)
	}
	copy(r.bootstrap[:], h.Sum(nil))
	r.seal(before.layout)
	for _, id := range before.layout.ColdChunkOrder() {
		if err := n.publishGroundChunk(id); err != nil {
			return nil, err
		}
	}
	n.schedule = r
	n.refreshTopologyCost()
	n.chunks = nil
	oldDeps := n.deps.bytes
	n.deps = buildDependencies(n).pagedCopy()
	if n.deps.bytes >= oldDeps {
		n.cost.OwnedBytes += n.deps.bytes - oldDeps
	} else {
		n.cost.OwnedBytes -= oldDeps - n.deps.bytes
	}
	n.slots, n.nodes, n.layers = 0, 0, 0
	n.cost.ExportBytes, n.cost.LayerVertexCount, n.cost.IndexCount = 0, 0, 0
	n.cost.ReceiverVertexCount, n.cost.ReceiverIndexCount, n.cost.NormalLineVertexCount, n.cost.NormalLineIndexCount = 0, 0, 0, 0

	n.seal()
	if err := costWithin(n.cost, limits); err != nil {
		return nil, err
	}
	return n, nil
}

func boundsKey(b AABB) Key {
	h := sha256.New()
	for _, p := range []Vec3{b.Min, b.Max} {
		for _, value := range p {
			h.Write(binary.LittleEndian.AppendUint32(nil, math.Float32bits(value)))
		}
	}
	var out Key
	copy(out[:], h.Sum(nil))
	return out
}

func scheduleCacheKey(s *State, id ChunkID) Key {
	h := sha256.New()
	h.Write([]byte("R11/ExecutedCache/1"))
	if c := pageGet(s.chunks, uint32(id)); c != nil {
		h.Write(c.geometry.Key[:])
	}
	g := s.groundPublicationKey(id)
	h.Write(g[:])
	var k Key
	copy(k[:], h.Sum(nil))
	return k
}
func chunkStoredBounds(s *State, id ChunkID) AABB {
	cx, cy, _ := s.layout.chunk(id)
	bounds := AABB{Min: Vec3{float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))}, Max: Vec3{float32(math.Inf(-1)), float32(math.Inf(-1)), float32(math.Inf(-1))}}
	for _, q := range s.layout.chunkPoints(id) {
		v := pageGet(s.points, uint32(q)).surface.Position
		for a := range v {
			bounds.Min[a] = min(bounds.Min[a], v[a])
			bounds.Max[a] = max(bounds.Max[a], v[a])
		}
	}
	_ = cx
	_ = cy
	return bounds
}
func scheduleRect(bounds AABB, rect [4]float32) bool {
	return bounds.Max[0] > rect[0] && bounds.Min[0] < rect[2] && bounds.Max[1] > rect[1] && bounds.Min[1] < rect[3]
}
func scheduleFrustum(bounds AABB, camera ScheduleCamera) bool {
	for i, plane := range camera.Planes {
		var point Vec3
		for a := range point {
			point[a] = bounds.Min[a]
			if camera.CornerSelection[i][a] != 0 {
				point[a] = bounds.Max[a]
			}
		}
		v := store(add(add(add(mul(n32(plane[0]), n32(point[0])), mul(n32(plane[1]), n32(point[1]))), mul(n32(plane[2]), n32(point[2]))), n32(plane[3])))
		if !finite(v) || math.Float32bits(v)&0x80000000 == 0 {
			return false
		}
	}
	return true
}
func mergeScheduleSurface(dst *HeightPatch, src HeightPatch) {
	dst.CopiedBytes += src.CopiedBytes
	for _, id := range src.NativeVisits {
		dst.NativeVisits = appendUnique(dst.NativeVisits, id)
	}
	for _, id := range src.ReverseVisits {
		dst.ReverseVisits = appendUnique(dst.ReverseVisits, id)
	}
	for _, id := range src.Touched {
		dst.Touched = appendUnique(dst.Touched, id)
	}
	for _, id := range src.ChangedSurfaceCells {
		dst.ChangedSurfaceCells = appendUnique(dst.ChangedSurfaceCells, id)
	}
	dst.PointNormals = append(dst.PointNormals, src.PointNormals...)
	dst.DisplayDelta = append(dst.DisplayDelta, src.DisplayDelta...)
}
func destroyScheduledChunk(s *State, id ChunkID) {
	old := pageGet(s.chunks, uint32(id))
	if old == nil {
		return
	}
	topologyAddCost(&s.cost, geometryCost(old), true)
	s.slots -= uint64(len(old.slots))
	for _, slot := range old.slots {
		s.nodes -= uint64(len(slot.geometry.Nodes))
		for _, n := range slot.geometry.Nodes {
			s.layers -= uint64(len(n.Materials))
		}
	}
	s.chunks = pageSet(s.chunks, uint32(id), (*chunkState)(nil), chunkBytes)
	s.deps = s.deps.updateChunks(s.chunks, []ChunkID{id})
}

// 请求进入唯一worker以后才补齐这些前驱，当前desired相机不参与已冻结事务的重验。
func PrepareSchedule(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits) (SchedulePatch, error) {
	if !before.Scheduled() || snapshot.Stamp != before.stamp || in.DocID != before.stamp.DocumentID || in.AuthorRevision != before.stamp.Revision || in.BeforeOrder != before.schedule.order || in.Tick != before.schedule.tick || in.BeforeSurfaceKey != before.key || in.BeforeScheduleKey != before.schedule.key || in.CurrentPaletteKey != before.PaletteKey() || in.LayoutKey != before.layout.info.Key || in.Policy.BootstrapKey != before.schedule.bootstrap {
		return SchedulePatch{}, fault(IdentityMismatch, "schedule-input", "worker真实前驱、tick或冷根不符")
	}
	if e := validateSnapshot(before.layout, snapshot); e != nil {
		return SchedulePatch{}, e
	}
	if e := checkLimits(limits); e != nil {
		return SchedulePatch{}, e
	}
	scope, e := ScheduleScopeKey(in.Camera, in.Policy)
	if e != nil {
		return SchedulePatch{}, e
	}
	order := in.AfterOrder
	if order == 0 {
		order = in.BeforeOrder + 1
	}
	if order <= in.BeforeOrder {
		return SchedulePatch{}, fault(IdentityMismatch, "schedule-order", "维护Order必须推进")
	}
	cap := in.CandidateBytes
	if cap == 0 {
		cap = 32 << 20
	}
	if e := preflightSchedule(before, in, snapshot, cap); e != nil {
		return SchedulePatch{}, e
	}
	n := before.Clone()
	root := *before.schedule
	root.copied = 0
	root.resident = nil
	root.order = order
	n.schedule = &root
	out := SchedulePatch{Before: before.ScheduleInfo()}
	out.Surface.Next = n
	get := func(id ChunkID) ChunkSchedule { return pageGet(root.chunks, uint32(id)) }
	set := func(v ChunkSchedule) { scheduleSet(&root, v) }
	action := func(kind ScheduleActionKind, id ChunkID, dirty uint16) {
		out.Actions = append(out.Actions, ScheduleAction{Kind: kind, Chunk: id, Dirty: dirty})
	}
	retire := func(id ChunkID) {
		v := get(id)
		if v.CachePresent {
			v.CachePresent = false
			v.CacheKey = Key{}
			set(v)
			out.CacheRetired = appendUnique(out.CacheRetired, id)
			action(ScheduleCacheRetire, id, v.Dirty)
		}
	}
	destroy := func(id ChunkID) {
		retire(id)
		v := get(id)
		if v.Flags&2 != 0 {
			destroyScheduledChunk(n, id)
			v.Flags &^= 2
			set(v)
			out.Destroyed = appendUnique(out.Destroyed, id)
			out.Touched = appendUnique(out.Touched, id)
			action(ScheduleDestroy, id, v.Dirty)
		}
	}
	build := func(id ChunkID, kind ScheduleActionKind) error {
		work := TopologyWork{TraceKey: scope, Ramp: true}
		switch kind {
		case ScheduleBuild:
			work.DirtyRebuildChunks = []ChunkID{id}
		case ScheduleHeight:
			work.HeightChunks = []ChunkID{id}
		case ScheduleMaterial:
			work.PrimaryDisplayChunks = []ChunkID{id}
		}
		p, e := PrepareTopology(n, TopologyInput{UpdateInput: UpdateInput{Before: snapshot, Next: n.stamp, Limits: limits}, Catalog: n.catalog, Layers: n.layerState, Work: work})
		if e != nil {
			return e
		}
		n = p.after
		n.schedule = &root
		mergeScheduleSurface(&out.Surface, p.patch)
		v := get(id)
		oldDirty := v.Dirty
		if kind == ScheduleBuild {
			v.Flags |= 2
			v.Dirty = 0
			v.BuiltPaletteKey = n.PaletteKey()
			v.StoredBounds = chunkStoredBounds(n, id)
			v.StoredBoundsKey = boundsKey(v.StoredBounds)
			out.Rebuilt = appendUnique(out.Rebuilt, id)
			out.BlightChunks = appendUnique(out.BlightChunks, id)
		} else if kind == ScheduleHeight {
			v.StoredBounds = chunkStoredBounds(n, id)
			v.StoredBoundsKey = boundsKey(v.StoredBounds)
			out.BlightChunks = appendUnique(out.BlightChunks, id)
		} else {
			v.BuiltPaletteKey = n.PaletteKey()
		}
		set(v)
		for _, q := range p.patch.Touched {
			out.Touched = appendUnique(out.Touched, q)
		}
		out.Touched = appendUnique(out.Touched, id)
		action(kind, id, oldDirty)
		out.Executions = append(out.Executions, ScheduleExecution{Kind: kind, Chunk: id, Surface: n.Clone()})
		return nil
	}
	// 先对调用前bounds快照做rect，build后frustum仍用该快照。
	for _, id := range n.layout.ColdChunkOrder() {
		v := get(id)
		saved := v.StoredBounds
		v.Flags &^= 1
		set(v)
		if scheduleRect(saved, in.Camera.Rect) {
			if v.Flags&2 == 0 {
				if e := build(id, ScheduleBuild); e != nil {
					return SchedulePatch{}, e
				}
			}
			v = get(id)
			v.LastUse = root.tick
			if scheduleFrustum(saved, in.Camera) {
				v.Flags |= 1
				root.resident = append(root.resident, id)
			}
			set(v)
		} else if in.Policy.EvictInactiveEnabled && uint32(root.tick-v.LastUse) > 200 {
			destroy(id)
		}
	}
	root.tick++
	create := func(id ChunkID) {
		v := get(id)
		if !v.CachePresent {
			v.CachePresent = true
			v.CacheKey = scheduleCacheKey(n, id)
			set(v)
			out.CacheCreated = appendUnique(out.CacheCreated, id)
			action(ScheduleCacheCreate, id, v.Dirty)
		}
	}
	for _, id := range n.layout.ColdChunkOrder() {
		if get(id).Flags&1 == 0 {
			retire(id)
		}
	}
	for _, id := range root.resident {
		create(id)
	}
	pathing := func(id ChunkID) {
		v := get(id)
		v.Dirty &^= 8
		set(v)
		out.PathingChunks = append(out.PathingChunks, id)
		action(SchedulePathing, id, v.Dirty)
	}
	if in.Policy.EditorPathingEnabled {
		for _, id := range n.layout.ColdChunkOrder() {
			if get(id).Dirty&8 != 0 {
				pathing(id)
			}
		}
	}
	for _, id := range root.resident {
		v := get(id)
		if v.Flags&2 == 0 {
			continue
		}
		if v.Dirty&0x8000 != 0 {
			destroy(id)
			if in.Policy.EditorPathingEnabled {
				pathing(id)
			}
			if e := build(id, ScheduleBuild); e != nil {
				return SchedulePatch{}, e
			}
			create(id)
			continue
		}
		for _, bit := range []uint16{1, 4, 0x10, 0x20, 2, 0x40, 0x80} {
			v = get(id)
			if v.Dirty&bit == 0 {
				continue
			}
			switch bit {
			case 1:
				if e := build(id, ScheduleHeight); e != nil {
					return SchedulePatch{}, e
				}
			case 4:
				if e := build(id, ScheduleMaterial); e != nil {
					return SchedulePatch{}, e
				}
			case 0x10:
				out.BlightChunks = appendUnique(out.BlightChunks, id)
				action(ScheduleBlight, id, v.Dirty)
				out.Executions = append(out.Executions, ScheduleExecution{Kind: ScheduleBlight, Chunk: id, Surface: n.Clone()})
			case 0x20:
				action(ScheduleDiagnostic, id, v.Dirty)
			case 2:
				out.Touched = appendUnique(out.Touched, id)
				action(ScheduleWater, id, v.Dirty)
			case 0x40, 0x80:
				action(ScheduleDiagnostic, id, v.Dirty)
			}
			v = get(id)
			v.Dirty &^= bit
			set(v)
		}
		v = get(id)
		if v.CachePresent {
			v.CacheKey = scheduleCacheKey(n, id)
			set(v)
		}
	}
	if n.runtimeCount > before.runtimeCount {
		if n.stamp.Revision == ^uint64(0) {
			return SchedulePatch{}, fault(CapacityExceeded, "schedule-revision", "作者版本溢出")
		}
		n.stamp.Revision++
		root.required = order
	}
	root.scope = scope
	root.visible = root.required
	n.schedule = &root
	n.refreshTopologyCost()
	n.seal()
	sealScheduleCoverage(n)
	out.Next = n
	out.After = n.ScheduleInfo()
	out.CopiedBytes = root.copied
	out.Surface.Next = n
	out.Surface.OwnedBytes = n.cost.OwnedBytes
	for _, id := range out.Touched {
		out.Surface.Touched = appendUnique(out.Surface.Touched, id)
	}
	sort.Slice(out.Surface.Touched, func(i, j int) bool { return out.Surface.Touched[i] < out.Surface.Touched[j] })
	sort.Slice(out.Surface.ChangedSurfaceCells, func(i, j int) bool { return out.Surface.ChangedSurfaceCells[i] < out.Surface.ChangedSurfaceCells[j] })
	// 同一点可在相邻块PN阶段重复写；出参只保最初before与最终after。
	norms := map[PointID]PointNormalChange{}
	for _, v := range out.Surface.PointNormals {
		if old, ok := norms[v.Point]; ok {
			v.Before = old.Before
		}
		norms[v.Point] = v
	}
	out.Surface.PointNormals = nil
	for _, v := range norms {
		out.Surface.PointNormals = append(out.Surface.PointNormals, v)
	}
	sort.Slice(out.Surface.PointNormals, func(i, j int) bool { return out.Surface.PointNormals[i].Point < out.Surface.PointNormals[j].Point })
	ds := map[PointID]DisplayTile{}
	for _, v := range out.Surface.DisplayDelta {
		ds[v.Point] = v
	}
	out.Surface.DisplayDelta = nil
	for _, v := range ds {
		out.Surface.DisplayDelta = append(out.Surface.DisplayDelta, v)
	}
	sort.Slice(out.Surface.DisplayDelta, func(i, j int) bool { return out.Surface.DisplayDelta[i].Point < out.Surface.DisplayDelta[j].Point })
	if e := costWithin(n.cost, limits); e != nil {
		return SchedulePatch{}, e
	}
	return out, nil
}
func sealScheduleCoverage(s *State) {
	r := s.schedule
	s.seal()
	h := sha256.New()
	h.Write([]byte("R11/VisibleCoverage/1"))
	for _, key := range []Key{s.AuthorKey(), s.PaletteKey(), s.derived, r.scope} {
		h.Write(key[:])
	}
	for _, v := range []uint64{r.order, r.required, r.visible} {
		h.Write(binary.LittleEndian.AppendUint64(nil, v))
	}
	for _, id := range r.resident {
		h.Write(scheduleChunkBytes(pageGet(r.chunks, uint32(id))))
	}
	copy(r.coverage[:], h.Sum(nil))
	r.seal(s.layout)
	s.seal()
}

// WPM由Doc分层核实际执行后返回小页键；这里不重跑地形或推进tick。
func BindSchedulePathing(p SchedulePatch, keys map[ChunkID]Key) SchedulePatch {
	if p.Next == nil || !p.Next.Scheduled() {
		return p
	}
	n := p.Next.Clone()
	root := *n.schedule
	n.schedule = &root
	for id, key := range keys {
		v := pageGet(root.chunks, uint32(id))
		v.ExecutedWPMKey = key
		scheduleSet(&root, v)
		n.executedWPM = pageSet(n.executedWPM, uint32(id), key, keyBytes)
	}
	n.refreshTopologyCost()
	sealScheduleCoverage(n)
	p.CopiedBytes = root.copied
	p.Next = n
	p.Surface.Next = n
	p.Surface.OwnedBytes = n.cost.OwnedBytes
	p.After = n.ScheduleInfo()
	return p
}

func scheduleSet(r *scheduleRoot, v ChunkSchedule) {
	old := pageGet(r.chunks, uint32(v.ID))
	if old == v {
		return
	}
	r.copied += pageDirectoryCopied(r.chunks, uint32(v.ID)) + 256*uint64(unsafe.Sizeof(ChunkSchedule{})) + pageDirectoryCopied(r.pendingPages, uint32(v.ID)) + 256*uint64(unsafe.Sizeof(Key{}))

	if old.Dirty == 0 && v.Dirty != 0 {
		r.pendingCount++
	}
	if old.Dirty != 0 && v.Dirty == 0 {
		r.pendingCount--
	}
	var key Key
	if v.Dirty != 0 {
		key = sha256.Sum256(scheduleChunkBytes(v))
	}
	r.pendingPages = pageSet(r.pendingPages, uint32(v.ID), key, keyBytes)
	r.chunks = pageSet(r.chunks, uint32(v.ID), v, scheduleChunkBytes)
}

// 只用固定原布局、当前dirty/bounds和冷目录info预检；不导出或构造任何模型正文。
func preflightSchedule(s *State, in ScheduleInput, snapshot GroundSnapshot, cap uint64) error {
	if cap == 0 || cap > 32<<20 {
		return fault(CapacityExceeded, "schedule-candidate", "候选预算须在32MiB预留内")
	}
	used := uint64(unsafe.Sizeof(SchedulePatch{})) + uint64(s.runtimeCount)*32
	charge := func(bytes uint64) error {
		if bytes > cap-used {
			return fault(CapacityExceeded, "schedule-candidate", "fork/实例/复制上界超过候选预留")
		}
		used += bytes
		return nil
	}
	if used > cap {
		return fault(CapacityExceeded, "schedule-candidate", "完整表复制超过预留")
	}
	for index := uint32(0); index < s.layout.info.ChunkWidth*s.layout.info.ChunkHeight; index++ {
		id := ChunkID(index)
		v := pageGet(s.schedule.chunks, index)
		inside := scheduleRect(v.StoredBounds, in.Camera.Rect)
		resident := inside && scheduleFrustum(v.StoredBounds, in.Camera)
		build := inside && v.Flags&2 == 0 || resident && v.Flags&2 != 0 && v.Dirty&0x8000 != 0
		active := inside || v.Flags&1 != 0 || v.CachePresent || in.Policy.EditorPathingEnabled && v.Dirty&8 != 0 || !inside && in.Policy.EvictInactiveEnabled && uint32(in.Tick-v.LastUse) > 200 && v.Flags&2 != 0
		if !active {
			continue
		}
		page := pageDirectoryCopied(s.schedule.chunks, index) + 256*uint64(unsafe.Sizeof(ChunkSchedule{})) + pageDirectoryCopied(s.schedule.pendingPages, index) + 256*uint64(unsafe.Sizeof(Key{}))
		if e := charge(16*page + 64<<10); e != nil {
			return e
		}
		if build {
			if uint64(len(s.catalog.specialPlans[id])+16)*uint64(unsafe.Sizeof(slotPlan{})) > cap-used {
				return fault(CapacityExceeded, "schedule-plan", "槽目录分配前超额")
			}
			plans, _, e := s.catalog.chunkPlans(snapshot, id, pageGet(s.chunks, index))
			if e != nil {
				return e
			}
			if e = charge(uint64(len(plans)) * uint64(unsafe.Sizeof(slotPlan{}))); e != nil {
				return e
			}
			for _, p := range plans {
				source := s.catalog.models[p.model].Source
				if source == nil {
					return fault(MissingResource, "schedule-plan", "模型未冷准备")
				}
				if e = charge(source.Info().RetainedBytes*8 + 4096); e != nil {
					return e
				}
				r := p.range4
				for _, xy := range [2][2]int{{int(r[1]) - 1, int(r[0])}, {int(r[1]), int(r[0]) - 1}} {
					x, y := xy[0], xy[1]
					if x < 0 || y < 0 || x >= int(s.layout.info.CellWidth) || y >= int(s.layout.info.CellHeight) {
						continue
					}
					if s.special != nil {
						q, ok, e := s.special.FirstAtCell(int32(x), int32(y))
						if e != nil {
							return e
						}
						if ok {
							x, y = int(q.X), int(q.Y)
						}
					}
					neighbor := pageGet(s.chunks, uint32(s.layout.cellChunk(CellID(y*int(s.layout.info.CellWidth)+x))))
					if neighbor != nil {
						if e = charge(hotCopied(neighbor)); e != nil {
							return e
						}
					}
				}
			}
		} else if resident && v.Dirty&1 != 0 {
			if c := pageGet(s.chunks, index); c != nil {
				if e := charge(hotCopied(c) + 64<<10); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

func (s *State) SchedulePathingCount() uint32 {
	if !s.Scheduled() {
		return 0
	}
	var count uint32
	for index := uint32(0); index < s.layout.info.ChunkWidth*s.layout.info.ChunkHeight; index++ {
		if pageGet(s.schedule.chunks, index).Dirty&8 != 0 {
			count++
		}
	}
	return count
}
