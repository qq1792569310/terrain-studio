package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"terrainstudiokaijuv3/internal/war3/water"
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
	ScheduleShore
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
	// Deferrable：仅物理0100寻路块；消费者可回Deferred留待下一笔维护（resident重建块须在build前完成）。
	Deferrable bool
}

type SchedulePatch struct {
	CopiedBytes                                    uint64
	AllocatedBytes, PeakBytes, RetainedBytes       uint64
	Executions                                     []ScheduleExecution
	Next                                           *State
	Before, After                                  ScheduleSummary
	Surface                                        HeightPatch
	Rebuilt, Destroyed, CacheCreated, CacheRetired []ChunkID
	Touched, PathingChunks, BlightChunks           []ChunkID
	Actions                                        []ScheduleAction
}

type scheduleRoot struct {
	tileQuery                                NativeTileQueryInfo
	copied                                   uint64
	pendingPages                             *pageNode[Key]
	pendingCount                             uint32
	chunks                                   *pageNode[ChunkSchedule]
	resident                                 []ChunkID
	heightSources                            []PointID
	key, pending, scope, bootstrap, coverage Key
	tick                                     uint32
	order, required, visible                 uint64
	writer                                   *scheduleWriter
}

type ScheduleStageConsumer func(ScheduleExecution) error

// 返回现有不可变目录借用及其真实cap元数据；不得分配、重入文档或执行I/O。
type ScheduleNativePrefixHolder func() ([]*water.NativePointView, uint64)

func PrepareScheduleMarkerConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, pathing SchedulePathingConsumer, _ ScheduleNativePrefixHolder) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) {
		return prepareSchedule(before, in, snapshot, limits, consume, pathing, nil, nil, consume == nil, true)
	})
}

// 寻路反馈只属于这次同步调用，不留入历史或公网载荷。
type SchedulePathingResult struct {
	VisitedCells     uint32
	Selector1Changed bool
	// Deferred：消费者按工作量延期此块，0100保留，本笔不再取后续物理寻路块。
	Deferred bool
}
type SchedulePathingConsumer func(ScheduleExecution) (SchedulePathingResult, error)

// writer只服务本笔私有schedule页；freeze撤销本epoch所有写权，旧pageSet完全不变。
// 私有页写入只改值并标脏；键在下次读取（重建票据或封口）前由flush对每个脏节点自底向上算一次，
// 与原逐次整页重算的结果相同。owned仍逐次增量维护，refreshTopologyCost随时可读。
type scheduleWriter struct {
	chunks    privatePageWriter[ChunkSchedule]
	pending   privatePageWriter[Key]
	allocated uint64
}
type privatePageWriter[T any] struct {
	// owned记本epoch私有节点，值为自上次flush后是否待重算键；dirty按层（shift/8）记待重算节点。
	owned map[uintptr]bool
	dirty [4][]*pageNode[T]
}

func (w *privatePageWriter[T]) set(n *pageNode[T], id uint32, v T, shift uint) (*pageNode[T], uint64) {
	var allocated uint64
	if w.owned == nil {
		w.owned = map[uintptr]bool{}
	}
	stale, own := false, false
	if n != nil {
		stale, own = w.owned[uintptr(unsafe.Pointer(n))]
	}
	if !own {
		old := n
		n = &pageNode[T]{}
		if old != nil {
			*n = *old
		}
		allocated += uint64(unsafe.Sizeof(*n))
		if shift == 0 {
			n.page = new([256]T)
			if old != nil && old.page != nil {
				*n.page = *old.page
			}
			allocated += uint64(unsafe.Sizeof(*n.page))
			n.owned = uint64(unsafe.Sizeof(*n)) + uint64(unsafe.Sizeof(*n.page))
		} else {
			n.branches = make(map[byte]*pageNode[T])
			if old != nil {
				for k, c := range old.branches {
					n.branches[k] = c
				}
			} else {
				n.owned = uint64(unsafe.Sizeof(*n))
			}
			allocated += uint64(len(n.branches)+1) * 16
		}
	}
	if !stale {
		w.owned[uintptr(unsafe.Pointer(n))] = true
		w.dirty[shift/8] = append(w.dirty[shift/8], n)
	}
	if shift == 0 {
		n.page[byte(id)] = v
		return n, allocated
	}
	key := byte(id >> shift)
	prev, had := n.branches[key]
	// 子节点可能原地改写，先取旧owned再下行。
	var prevOwned uint64
	if had {
		prevOwned = prev.owned
	} else {
		n.owned += 16
	}
	child, a := w.set(prev, id, v, shift-8)
	n.branches[key] = child
	n.owned += child.owned - prevOwned
	return n, allocated + a
}

// 叶先于其目录：目录读到的子键已是本次flush后的值。
func (w *privatePageWriter[T]) flush(encode func(T) []byte) {
	for level := range w.dirty {
		for _, n := range w.dirty[level] {
			w.owned[uintptr(unsafe.Pointer(n))] = false
			h := sha256.New()
			if level == 0 {
				for _, x := range n.page {
					h.Write(encode(x))
				}
			} else {
				for i := 0; i < 256; i++ {
					if p := n.branches[byte(i)]; p != nil {
						h.Write([]byte{byte(i)})
						h.Write(p.key[:])
					}
				}
			}
			h.Sum(n.key[:0])
		}
		w.dirty[level] = w.dirty[level][:0]
	}
}
func (w *scheduleWriter) flush() {
	var encoded [scheduleChunkEncodedBytes]byte
	w.chunks.flush(func(v ChunkSchedule) []byte { return scheduleChunkBytes(encoded[:0], v) })
	w.pending.flush(keyBytes)
}
func (w *scheduleWriter) freeze() { w.flush(); w.chunks.owned = nil; w.pending.owned = nil }

const scheduleChunkEncodedBytes = 174

// 固定174B正文按原序追加；页摘要同步消费返回的缓冲借用。
func scheduleChunkBytes(b []byte, v ChunkSchedule) []byte {
	b = appendU32(appendU32(b, uint32(v.ID)), uint32(v.Dirty))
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
	if r.tileQuery.Representation != NativeTileQueryUnknown {
		r.tileQuery.Order = r.order
		sealNativeTileQuery(&r.tileQuery)
	}
	r.pending = pageKey(r.pendingPages)
	h := sha256.New()
	h.Write([]byte("R11/Schedule/1"))
	key := pageKey(r.chunks)
	h.Write(key[:])
	h.Write(r.tileQuery.StateKey[:])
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
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(r.heightSources))))
	for _, id := range r.heightSources {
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
func (s *State) ScheduleChunk(id ChunkID) (ChunkSchedule, error) {
	if !s.Scheduled() || uint64(id) >= uint64(s.layout.info.ChunkWidth)*uint64(s.layout.info.ChunkHeight) {
		return ChunkSchedule{}, fault(InvalidInput, "schedule-chunk", "无调度或块越界")
	}
	v := pageGet(s.schedule.chunks, uint32(id))
	if v.ID != id {
		return ChunkSchedule{}, fault(IdentityMismatch, "schedule-chunk", "块目录身份错位")
	}
	return v, nil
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

// 只接受真正无实例初根；拒绝把已执行预览清空后伪装冷调度。
func ColdSchedule(before *State, limits Limits) (*State, error) {
	if before == nil || before.catalog == nil || !before.logicalCold || before.schedule != nil || before.stamp != before.catalog.stamp {
		return nil, fault(IdentityMismatch, "schedule-cold", "缺初始同体目录或重复绑定")
	}
	if before.logicalPointKey != (pageKey(before.points)) || before.RuntimeGroundCount() != uint32(len(before.catalog.ground)) {
		return nil, fault(IdentityMismatch, "schedule-cold", "初始PN/display页或原N被提前执行改写")
	}
	for i, id := range before.catalog.ground {
		row, e := before.RuntimeGround(uint32(i))
		if e != nil || row.ID != id {
			return nil, fault(IdentityMismatch, "schedule-cold", "原表顺序被提前改写")
		}
	}
	n := before.Clone()

	if n.slots != 0 || n.chunks != nil || n.groundPublications != nil {
		return nil, fault(IdentityMismatch, "schedule-cold", "逻辑初根夹带已执行体或发布")
	}
	r := &scheduleRoot{tileQuery: newNativeTileQuery(n)}
	h := sha256.New()
	h.Write([]byte("V3LogicalColdBounds1/PNUp1"))
	h.Write(n.layout.info.Key[:])
	var chunks *[256]ChunkSchedule
	var pending *[256]Key
	var encoded [scheduleChunkEncodedBytes]byte
	encode := func(v ChunkSchedule) []byte { return scheduleChunkBytes(encoded[:0], v) }
	count := n.layout.info.ChunkWidth * n.layout.info.ChunkHeight
	for _, id := range n.layout.ColdChunkOrder() {
		if uint32(id)&255 == 0 {
			chunks = new([256]ChunkSchedule)
			pending = new([256]Key)
		}
		bounds := chunkStoredBounds(n, id)
		v := ChunkSchedule{ID: id, Dirty: 0x8000, StoredBounds: bounds, StoredBoundsKey: boundsKey(bounds)}
		h.Write(v.StoredBoundsKey[:])
		chunks[byte(id)] = v
		pending[byte(id)] = sha256.Sum256(encode(v))
		r.pendingCount++
		if uint32(id)&255 == 255 || uint32(id)+1 == count {
			base := uint32(id) &^ 255
			r.copied += pageDirectoryCopied(r.pendingPages, base) + uint64(unsafe.Sizeof(*pending))
			r.pendingPages = pageInstall(r.pendingPages, base, pending, 24, keyBytes)
			r.copied += pageDirectoryCopied(r.chunks, base) + uint64(unsafe.Sizeof(*chunks))
			r.chunks = pageInstall(r.chunks, base, chunks, 24, encode)
		}
	}
	copy(r.bootstrap[:], h.Sum(nil))
	r.seal(n.layout)
	n.schedule = r
	n.refreshTopologyCost()
	n.seal()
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

// 逐项使用Go float64中间值及显式转换固定舍入，避免乘加融合。
// 最后仍落到float32，并保留有限性和正负零符号位判定。
func scheduleFrustum(bounds AABB, camera ScheduleCamera) bool {
	for i, plane := range camera.Planes {
		var point Vec3
		for a := range point {
			point[a] = bounds.Min[a]
			if camera.CornerSelection[i][a] != 0 {
				point[a] = bounds.Max[a]
			}
		}
		px := float64(float64(plane[0]) * float64(point[0]))
		py := float64(float64(plane[1]) * float64(point[1]))
		xy := float64(px + py)
		pz := float64(float64(plane[2]) * float64(point[2]))
		xyz := float64(xy + pz)
		v := float32(float64(xyz + float64(plane[3])))
		if !finite(v) || math.Float32bits(v)&0x80000000 == 0 {
			return false
		}
	}
	return true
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
func prepareScheduleNative(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits) (SchedulePatch, error) {
	return prepareSchedule(before, in, snapshot, limits, nil, nil, nil, nil, true, false)
}

// consumer同步返回后只允许其最新BP继续pin该冻结Stage，不得把阶段发往队列或另留历史。
func PrepareScheduleConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) {
		return prepareSchedule(before, in, snapshot, limits, consume, nil, nil, nil, false, false)
	})
}

// 生产Doc必须同步消费真实层0；nil不能冒作一次无净变化的执行。
func PrepareSchedulePathingConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, pathing SchedulePathingConsumer) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) {
		return prepareSchedule(before, in, snapshot, limits, consume, pathing, nil, nil, consume == nil, false)
	})
}
func prepareSchedule(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, pathingConsumer SchedulePathingConsumer, readPathing SchedulePathingReadConsumer, readPathingBatch SchedulePathingReadBatchConsumer, collect bool, markers bool) (SchedulePatch, error) {
	if !before.Scheduled() || snapshot.Stamp != before.stamp || in.DocID != before.stamp.DocumentID || in.AuthorRevision != before.stamp.Revision || in.BeforeOrder != before.schedule.order || in.Tick != before.schedule.tick || in.BeforeSurfaceKey != before.key || in.BeforeScheduleKey != before.schedule.key || in.CurrentPaletteKey != before.PaletteKey() || in.LayoutKey != before.layout.info.Key || in.Policy.BootstrapKey != before.schedule.bootstrap {
		return SchedulePatch{}, fault(IdentityMismatch, "schedule-input", "worker真实前驱、tick或冷根不符")
	}
	if e := validateSnapshot(before.layout, snapshot); e != nil {
		return SchedulePatch{}, e
	}
	if (before.native == nil) != (snapshot.View.Native == nil) || before.native != nil && before.native.Info().Key != snapshot.View.Native.Info().Key {
		return SchedulePatch{}, fault(IdentityMismatch, "schedule-native", "维护首snapshot与实际Native前驱不同")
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
	var heightTargets []ChunkID
	if len(before.schedule.heightSources) != 0 {
		heightTargets, e = before.deps.deferredHeightTargets(before.schedule.heightSources)
		if e != nil {
			return SchedulePatch{}, e
		}
	}
	n := before.Clone()
	root := *before.schedule
	writer := &scheduleWriter{}
	root.writer = writer
	root.copied = 0
	root.resident = nil
	root.order = order
	root.tileQuery.LastConsumedCount = 0
	// 来源已转成此笔真实维护目标；未resident者会以下面的height dirty继续保留。
	root.heightSources = nil
	n.schedule = &root
	out := SchedulePatch{Before: before.ScheduleInfo()}
	sealStage := func(s *State) error {
		// 私有页的延后键在冻结前补齐；阶段不建立纯预算票据。
		writer.flush()
		s.sealKeys()
		return nil
	}
	freezeStage := func(kind ScheduleActionKind, id ChunkID) ScheduleExecution {
		writer.flush()
		frozen := root
		frozen.writer = nil
		frozen.resident = append([]ChunkID(nil), root.resident...)
		frozen.seal(n.layout)
		stage := n.Clone()
		stage.schedule = &frozen
		stage.refreshTopologyCost()
		_ = sealStage(stage)
		writer.freeze()
		return ScheduleExecution{Kind: kind, Chunk: id, Surface: stage}
	}
	emit := func(kind ScheduleActionKind, id ChunkID) error {
		step := freezeStage(kind, id)
		if collect {
			out.Executions = append(out.Executions, step)
		} else if consume != nil {
			return consume(step)
		}
		return nil
	}
	out.Surface.Next = n
	var merged scheduleSurfaceMerge
	heightDone := make(map[ChunkID]bool, len(heightTargets))
	for _, id := range heightTargets {
		heightDone[id] = false
	}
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
	destroy := func(id ChunkID) error {
		// 未构造且无cache的块销毁不分配也不写目录；不为它重冻并遍历整张票据并集。
		if v := get(id); v.Flags&2 == 0 && !v.CachePresent {
			return nil
		}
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
		return nil
	}
	build := func(id ChunkID, kind ScheduleActionKind) error {
		work := TopologyWork{TraceKey: scope, Ramp: true, nativeBaseline: snapshot.View.Native}
		switch kind {
		case ScheduleBuild:
			work.DirtyRebuildChunks = []ChunkID{id}
		case ScheduleHeight:
			work.HeightChunks = []ChunkID{id}
		case ScheduleMaterial:
			work.PrimaryDisplayChunks = []ChunkID{id}
		}
		// 每块沿上一真实维护的28B根继续；固定首snapshot不能抹掉先前块生产的normal。
		stageSnapshot := snapshot
		stageSnapshot.View.Native = n.native
		p, e := guardNativeRead(func() (*TopologyPlan, error) {
			return prepareTopologyWithSealNative(n, TopologyInput{UpdateInput: UpdateInput{Before: stageSnapshot, Next: n.stamp, Limits: limits}, Catalog: n.catalog, Layers: n.layerState, Work: work}, sealStage, false)
		})
		if e != nil {
			return fmt.Errorf("%w（维护拓扑阶段：kind=%d chunk=%d）", e, kind, id)
		}
		n = p.after
		n.schedule = &root
		merged.merge(&out.Surface, p.patch)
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
		if kind == ScheduleBuild || kind == ScheduleHeight {
			if _, target := heightDone[id]; target {
				heightDone[id] = true
			}
		}
		set(v)
		for _, q := range p.patch.Touched {
			out.Touched = appendUnique(out.Touched, q)
		}
		out.Touched = appendUnique(out.Touched, id)
		action(kind, id, oldDirty)
		if kind == ScheduleBuild || kind == ScheduleHeight || kind == ScheduleMaterial && markers {
			return emit(kind, id)
		}
		return nil
	}
	// 先对调用前bounds快照做rect，build后frustum仍用该快照。
	for _, id := range n.layout.ColdChunkOrder() {
		v := get(id)
		saved := v.StoredBounds
		// 无观察者的清位/复位合并一次；LastUse仍落旧tick，frustum仍读saved。
		v.Flags &^= 1
		if scheduleRect(saved, in.Camera.Rect) {
			if v.Flags&2 == 0 {
				set(v)
				if e := build(id, ScheduleBuild); e != nil {
					return SchedulePatch{}, e
				}
			}
			v = get(id)
			v.Flags &^= 1
			v.LastUse = root.tick
			if scheduleFrustum(saved, in.Camera) {
				v.Flags |= 1
				root.resident = append(root.resident, id)
			}
			set(v)
		} else if in.Policy.EvictInactiveEnabled && uint32(root.tick-v.LastUse) > 200 {
			if e := destroy(id); e != nil {
				return SchedulePatch{}, e
			}
			v = get(id)
			v.Flags &^= 1
			set(v)
		} else {
			set(v)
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
	pathingSource := func() *schedulePathingSource {
		source := &schedulePathingSource{state: *n}
		source.state.schedule = nil
		return source
	}
	applyPathingFeedback := func(id ChunkID, feedback SchedulePathingResult) error {
		if feedback.Deferred || feedback.VisitedCells > 256 || feedback.VisitedCells == 0 && feedback.Selector1Changed {
			return fault(IdentityMismatch, "schedule-pathing-feedback", "寻路反馈超出单块实际访问域")
		}
		v := get(id)
		v.Dirty &^= 0x0100
		if feedback.Selector1Changed {
			v.Dirty |= 0x0020
		}
		set(v)
		out.PathingChunks = append(out.PathingChunks, id)
		action(SchedulePathing, id, v.Dirty)
		return nil
	}
	pathingDeferred := false
	pathing := func(id ChunkID, deferrable bool) error {
		if pathingConsumer == nil && readPathing == nil {
			return fault(IdentityMismatch, "schedule-pathing-consumer", "寻路维护缺少真实同步消费者")
		}
		var feedback SchedulePathingResult
		var e error
		if readPathing != nil {
			feedback, e = readPathing(SchedulePathingReadExecution{Chunk: id, Deferrable: deferrable, Source: pathingSource()})
		} else {
			step := freezeStage(SchedulePathing, id)
			step.Deferrable = deferrable
			feedback, e = pathingConsumer(step)
		}
		if e != nil {
			return e
		}
		if feedback.Deferred && deferrable {
			pathingDeferred = true
			return nil
		}
		return applyPathingFeedback(id, feedback)
	}
	if in.Policy.EditorPathingEnabled {
		if readPathingBatch != nil {
			// 这一段只改调度位，全部待办块共用同一作者读面。
			var ids []ChunkID
			for _, id := range n.layout.ColdChunkOrder() {
				if get(id).Dirty&0x0100 != 0 {
					ids = append(ids, id)
				}
			}
			if len(ids) != 0 {
				feedback, e := readPathingBatch(pathingSource(), ids)
				if e != nil {
					return SchedulePatch{}, e
				}
				if len(feedback) != len(ids) {
					return SchedulePatch{}, fault(IdentityMismatch, "schedule-pathing-feedback", "批寻路反馈数量与块数不符")
				}
				for i, id := range ids {
					if e := applyPathingFeedback(id, feedback[i]); e != nil {
						return SchedulePatch{}, e
					}
				}
			}
		} else {
			// 串行消费者可延期物理寻路；未执行块保留0100供下一笔维护。
			for _, id := range n.layout.ColdChunkOrder() {
				if pathingDeferred {
					break
				}
				if get(id).Dirty&0x0100 != 0 {
					if e := pathing(id, true); e != nil {
						return SchedulePatch{}, e
					}
				}
			}
		}
	}
	for _, id := range root.resident {
		v := get(id)
		if v.Flags&2 == 0 {
			continue
		}
		if v.Dirty&0x8000 != 0 {
			if e := destroy(id); e != nil {
				return SchedulePatch{}, e
			}
			if in.Policy.EditorPathingEnabled {
				if e := pathing(id, false); e != nil {
					return SchedulePatch{}, e
				}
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
				if e := emit(ScheduleBlight, id); e != nil {
					return SchedulePatch{}, e
				}
			case 0x20:
				action(ScheduleDiagnostic, id, v.Dirty)
			case 2:
				out.Touched = appendUnique(out.Touched, id)
				action(ScheduleWater, id, v.Dirty)
			case 0x40:
				action(ScheduleShore, id, v.Dirty)
			case 0x80:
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
	// 原生本地Actions先执行；反向读消费者在同一真实维护内只走Height，不造Build/shore。
	for _, id := range heightTargets {
		if heightDone[id] {
			continue
		}
		v := get(id)
		v.Dirty |= 1
		set(v)
		if v.Flags&3 != 3 {
			continue
		}
		if e := build(id, ScheduleHeight); e != nil {
			return SchedulePatch{}, e
		}
		v = get(id)
		v.Dirty &^= 1
		if v.CachePresent {
			v.CacheKey = scheduleCacheKey(n, id)
		}
		set(v)
	}
	// 5E54B0先56D8C0低位/Build，再进入独立5B1F70；Build清0是取消pending，不冒一次消费。
	for _, id := range n.layout.ColdChunkOrder() {
		v := get(id)
		if v.Dirty&8 != 0 {
			consumeNativeTileQuery(&root, id)
			v.Dirty &^= 8
			set(v)
			action(ScheduleTileQueryConsume, id, v.Dirty)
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
	writer.freeze()
	root.writer = nil
	n.schedule = &root
	n.refreshTopologyCost()
	// 最终正文只封存一次；执行阶段由各消费者的真实引用保活。
	n.seal()
	if e := sealScheduleCoverageWithSeal(n, func(s *State) error { s.sealKeys(); return nil }); e != nil {
		return SchedulePatch{}, e
	}
	out.Next = n
	out.After = n.ScheduleInfo()
	out.CopiedBytes = root.copied
	out.AllocatedBytes = root.copied + out.Surface.CopiedBytes
	out.Surface.Next = n
	out.Surface.OwnedBytes = n.Cost().OwnedBytes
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
	return out, nil
}
func sealScheduleCoverage(s *State) {
	_ = sealScheduleCoverageWithSeal(s, nil)
}

func sealScheduleCoverageWithSeal(s *State, seal func(*State) error) error {
	if seal == nil {
		seal = func(s *State) error { s.seal(); return nil }
	}
	r := s.schedule
	if e := seal(s); e != nil {
		return e
	}
	h := sha256.New()
	h.Write([]byte("R11/VisibleCoverage/1"))
	for _, key := range []Key{s.AuthorKey(), s.PaletteKey(), s.derived, r.scope} {
		h.Write(key[:])
	}
	for _, v := range []uint64{r.order, r.required, r.visible} {
		h.Write(binary.LittleEndian.AppendUint64(nil, v))
	}
	var encoded [scheduleChunkEncodedBytes]byte
	for _, id := range r.resident {
		h.Write(scheduleChunkBytes(encoded[:0], pageGet(r.chunks, uint32(id))))
	}
	copy(r.coverage[:], h.Sum(nil))
	r.seal(s.layout)
	// coverage与调度键只改schedule小头的键值，正文、页与票据都未变；首次seal的冻结量继续有效，只重封键。
	s.sealKeys()
	return nil
}

// WPM由Doc分层核实际执行后返回小页键；这里不重跑地形或推进tick。
func BindSchedulePathing(p SchedulePatch, keys map[ChunkID]Key) SchedulePatch {
	if p.Next == nil || !p.Next.Scheduled() {
		return p
	}
	n := p.Next.Clone()
	root := *n.schedule
	n.schedule = &root
	// 最终绑定期间没有阶段观察者；同页只复制一次，封口后仍是不可变根。
	writer := &scheduleWriter{}
	root.writer = writer
	var executed privatePageWriter[Key]
	for id, key := range keys {
		v := pageGet(root.chunks, uint32(id))
		v.ExecutedWPMKey = key
		scheduleSet(&root, v)
		n.executedWPM, _ = executed.set(n.executedWPM, uint32(id), key, 24)
	}
	executed.flush(keyBytes)
	writer.freeze()
	root.writer = nil
	n.refreshTopologyCost()
	sealScheduleCoverage(n)
	p.CopiedBytes = root.copied
	p.AllocatedBytes = p.CopiedBytes + p.Surface.CopiedBytes
	p.Next = n
	p.Surface.Next = n
	p.Surface.OwnedBytes = n.Cost().OwnedBytes
	p.After = n.ScheduleInfo()
	return p
}

func scheduleSet(r *scheduleRoot, v ChunkSchedule) {
	if r.tileQuery.Representation == NativeTileQueryKnownUniform00 {
		old := pageGet(r.chunks, uint32(v.ID))
		if old.Dirty&8 == 0 && v.Dirty&8 != 0 {
			r.tileQuery.Pending8Count++
		}
		if old.Dirty&8 != 0 && v.Dirty&8 == 0 {
			r.tileQuery.Pending8Count--
		}
		if r.tileQuery.Pending8Count == 0 {
			r.tileQuery.Pending8Key = Key{}
		} else {
			r.tileQuery.Pending8Key = r.tileQuery.ProducerTraceKey
		}
	}
	old := pageGet(r.chunks, uint32(v.ID))
	if old == v {
		return
	}

	if old.Dirty == 0 && v.Dirty != 0 {
		r.pendingCount++
	}
	if old.Dirty != 0 && v.Dirty == 0 {
		r.pendingCount--
	}
	var key Key
	var encoded [scheduleChunkEncodedBytes]byte
	encode := func(v ChunkSchedule) []byte { return scheduleChunkBytes(encoded[:0], v) }
	if v.Dirty != 0 {
		key = sha256.Sum256(encode(v))
	}
	if r.writer != nil {
		var a, b uint64
		if pageGet(r.pendingPages, uint32(v.ID)) != key {
			r.pendingPages, a = r.writer.pending.set(r.pendingPages, uint32(v.ID), key, 24)
		}
		r.chunks, b = r.writer.chunks.set(r.chunks, uint32(v.ID), v, 24)
		r.copied += a + b
		r.writer.allocated += a + b
	} else {
		r.copied += pageDirectoryCopied(r.chunks, uint32(v.ID)) + 256*uint64(unsafe.Sizeof(ChunkSchedule{})) + pageDirectoryCopied(r.pendingPages, uint32(v.ID)) + 256*uint64(unsafe.Sizeof(Key{}))
		r.pendingPages = pageSet(r.pendingPages, uint32(v.ID), key, keyBytes)
		r.chunks = pageSet(r.chunks, uint32(v.ID), v, encode)
	}
}

func heightSourceChanged(c PointChange) bool {
	return c.Before[0] != c.After[0] || (c.Before[1]^c.After[1])&63 != 0 || (c.Before[6]^c.After[6])&15 != 0 || (c.Before[4]^c.After[4])&0x10 != 0
}

// 只封存真实作者高度来源，不在作者阶段查询读依赖或执行PN。
// 来源排序去重后跨连续作者/三段共享；旧CP持有的来源数组始终不可写。
func appendHeightSources(old []PointID, changes []PointChange) ([]PointID, uint64, error) {
	count := 0
	for _, c := range changes {
		if heightSourceChanged(c) {
			count++
		}
	}
	if count == 0 {
		return old, 0, nil
	}
	added := make([]PointID, 0, count)
	for _, c := range changes {
		if heightSourceChanged(c) {
			added = append(added, c.Index)
		}
	}
	sort.Slice(added, func(i, j int) bool { return added[i] < added[j] })
	merged := func(yield func(PointID)) {
		i, j := 0, 0
		for i < len(old) || j < len(added) {
			var q PointID
			if j == len(added) || i < len(old) && old[i] < added[j] {
				q = old[i]
				i++
			} else {
				q = added[j]
				j++
			}
			for i < len(old) && old[i] == q {
				i++
			}
			for j < len(added) && added[j] == q {
				j++
			}
			yield(q)
		}
	}
	total := 0
	merged(func(PointID) { total++ })
	if total == len(old) {
		return old, 0, nil
	}
	out := make([]PointID, 0, total)
	merged(func(q PointID) { out = append(out, q) })
	return out, uint64(cap(out)) * 4, nil
}
