package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"runtime"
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

// Native不在State物理页账内；独立信用保留上一真实并集和尚在构造的临时体。
type scheduleNativeCredit struct {
	current  *water.NativePointView
	owned    uint64
	building uint64
}

func scheduleNativeMarginal(before, after *water.NativePointView) (uint64, error) {
	if before == after {
		return 0, nil
	}
	var roots [2]*water.NativePointView
	roots[0], roots[1] = before, after
	owned, e := water.NativePointsOwnedBytes(roots[:])
	if e != nil {
		return 0, e
	}
	base, e := water.NativePointsOwnedBytes(roots[:1])
	if e != nil || owned < base {
		return 0, fault(CapacityExceeded, "schedule-native-credit", "双根边际不含前驱")
	}
	return owned - base, nil
}

func (c *scheduleNativeCredit) advance(current *water.NativePointView) error {
	delta, e := scheduleNativeMarginal(c.current, current)
	if e != nil {
		return e
	}
	if delta > c.building || delta > math.MaxUint64-c.owned {
		return fault(CapacityExceeded, "schedule-native-credit", "实际Native构造超出前置信用")
	}
	c.owned += delta
	c.current = current
	c.building = 0
	return nil
}

func scheduleScratchFits(cap uint64, parts ...uint64) bool {
	for _, n := range parts {
		if n > cap {
			return false
		}
		cap -= n
	}
	return true
}

func scheduleNativeScratchBytes(count uint64) (uint64, uint64, error) {
	if count > uint64(int(^uint(0)>>1)) || count > math.MaxUint64/8 || count > math.MaxUint64/2 {
		return 0, 0, fault(CapacityExceeded, "schedule-marker", "根目录尺寸溢出")
	}
	capacity := uint64(1)
	for capacity < 2*count {
		if capacity > math.MaxUint64/2 {
			return 0, 0, fault(CapacityExceeded, "schedule-marker", "Many表尺寸溢出")
		}
		capacity *= 2
	}
	if capacity > uint64(int(^uint(0)>>1))/8 {
		return 0, 0, fault(CapacityExceeded, "schedule-marker", "Many表超地址域")
	}
	return count * 8, capacity * 8, nil
}

func scheduleNativeStageUpper(s *State, id ChunkID, kind ScheduleActionKind) (uint64, error) {
	if s.native == nil || kind != ScheduleBuild && kind != ScheduleHeight {
		return 0, nil
	}
	// scheduled的两条normal分支均只写本块最多5×5点；页号目录留在栈上。
	x, y, e := s.layout.chunk(id)
	if e != nil {
		return 0, e
	}
	var pageIDs [25]uint32
	count, points := 0, uint64(0)
	for row := y * 4; row <= min(y*4+4, s.layout.info.Height-1); row++ {
		for col := x * 4; col <= min(x*4+4, s.layout.info.Width-1); col++ {
			points++
			page := (row*s.layout.info.Width + col) >> 8
			seen := false
			for _, q := range pageIDs[:count] {
				seen = seen || q == page
			}
			if !seen {
				pageIDs[count] = page
				count++
			}
		}
	}
	// 对应nativePointPage的record/key/coverage字段；128覆盖104B元数据及对齐。
	pageBytes := 256*uint64(unsafe.Sizeof(water.NativePointRecord{})) + 128
	pages := (uint64(s.native.Info().PointCount) + 255) / 256
	// Apply页目录和返回writes的append按已定Go1.26容量上界2N；两个Native map固定头共256B。
	n := uint64(unsafe.Sizeof(water.NativePointView{}))
	for _, term := range []struct{ count, size uint64 }{{pages, 16}, {uint64(count), pageBytes + 64}, {points, 3*uint64(unsafe.Sizeof(water.NativePointWrite{})) + uint64(unsafe.Sizeof(water.NativePointNormal{})) + 4 + 32}, {1, 256}} {
		v, e := checkedMul(term.count, term.size)
		if e != nil {
			return 0, e
		}
		n, e = checkedAdd(n, v)
		if e != nil {
			return 0, e
		}
	}
	return n, nil
}

func PrepareScheduleMarkerConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, pathing SchedulePathingConsumer, heldNative ScheduleNativePrefixHolder) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) {
		return prepareSchedule(before, in, snapshot, limits, consume, pathing, consume == nil, heldNative)
	})
}

// 寻路反馈只属于这次同步调用，不留入历史或公网载荷。
type SchedulePathingResult struct {
	VisitedCells     uint32
	Selector1Changed bool
	// Deferred：本笔维护信用不足，块未执行、0100保留，本笔不再取后续物理寻路块。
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
	if err := checkLimits(limits); err != nil {
		return nil, err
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
	extra, e := logicalScheduleBytes(uint64(before.layout.info.ChunkWidth) * uint64(before.layout.info.ChunkHeight))
	if e != nil {
		return nil, e
	}
	if before.cost.OwnedBytes > limits.MaxOwnedBytes || extra > limits.MaxOwnedBytes-before.cost.OwnedBytes {
		return nil, fault(CapacityExceeded, "schedule-cold", "调度整页构造前超额")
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
	if err := costWithin(n.Cost(), limits); err != nil {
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

// 每条原指令独立落RNE64，与n32/mul/add逐步新建等值；接收者各不相同且不与操作数别名，
// 尾数在六个平面间复用，不再每步新建big.Float。
func scheduleFrustum(bounds AABB, camera ScheduleCamera) bool {
	var x, y, p, q, s, t big.Float
	for _, f := range []*big.Float{&x, &y, &p, &q, &s, &t} {
		f.SetPrec(64).SetMode(big.ToNearestEven)
	}
	for i, plane := range camera.Planes {
		var point Vec3
		for a := range point {
			point[a] = bounds.Min[a]
			if camera.CornerSelection[i][a] != 0 {
				point[a] = bounds.Max[a]
			}
		}
		// ((p0*x + p1*y) + p2*z) + p3
		p.Mul(x.SetFloat64(float64(plane[0])), y.SetFloat64(float64(point[0])))
		q.Mul(x.SetFloat64(float64(plane[1])), y.SetFloat64(float64(point[1])))
		s.Add(&p, &q)
		p.Mul(x.SetFloat64(float64(plane[2])), y.SetFloat64(float64(point[2])))
		t.Add(&s, &p)
		s.Add(&t, x.SetFloat64(float64(plane[3])))
		v := store(&s)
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
func prepareScheduleNative(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits) (SchedulePatch, error) {
	return prepareSchedule(before, in, snapshot, limits, nil, nil, true, nil)
}

// consumer同步返回后只允许其最新BP继续pin该冻结Stage，不得把阶段发往队列或另留历史。
func PrepareScheduleConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) {
		return prepareSchedule(before, in, snapshot, limits, consume, nil, false, nil)
	})
}

// 生产Doc必须同步消费真实层0；nil不能冒作一次无净变化的执行。
func PrepareSchedulePathingConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, pathing SchedulePathingConsumer) (SchedulePatch, error) {
	return guardNativeRead(func() (SchedulePatch, error) {
		return prepareSchedule(before, in, snapshot, limits, consume, pathing, consume == nil, nil)
	})
}
func prepareSchedule(before *State, in ScheduleInput, snapshot GroundSnapshot, limits Limits, consume ScheduleStageConsumer, pathingConsumer SchedulePathingConsumer, collect bool, heldNative ScheduleNativePrefixHolder) (SchedulePatch, error) {
	if !before.Scheduled() || snapshot.Stamp != before.stamp || in.DocID != before.stamp.DocumentID || in.AuthorRevision != before.stamp.Revision || in.BeforeOrder != before.schedule.order || in.Tick != before.schedule.tick || in.BeforeSurfaceKey != before.key || in.BeforeScheduleKey != before.schedule.key || in.CurrentPaletteKey != before.PaletteKey() || in.LayoutKey != before.layout.info.Key || in.Policy.BootstrapKey != before.schedule.bootstrap {
		return SchedulePatch{}, fault(IdentityMismatch, "schedule-input", "worker真实前驱、tick或冷根不符")
	}
	if e := validateSnapshot(before.layout, snapshot); e != nil {
		return SchedulePatch{}, e
	}
	if (before.native == nil) != (snapshot.View.Native == nil) || before.native != nil && before.native.Info().Key != snapshot.View.Native.Info().Key {
		return SchedulePatch{}, fault(IdentityMismatch, "schedule-native", "维护首snapshot与实际Native前驱不同")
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
		cap = CandidateBudgetBytes
	}
	if e := preflightSchedule(before, in, snapshot, cap); e != nil {
		return SchedulePatch{}, e
	}
	var heightTargets []ChunkID
	var heightWorkspace uint64
	if len(before.schedule.heightSources) != 0 {
		heightTargets, heightWorkspace, e = before.deps.deferredHeightTargets(before.schedule.heightSources, cap-scheduleMetadataReserve(before))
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
	var pinned *State
	var borrowed *State
	var liveBound uint64
	var paidUnionWorkspace uint64
	var memoryMeter scheduleMemoryTally
	var pinnedMemory, borrowedMemory scheduleMemoryRoot
	nativeCredit := scheduleNativeCredit{current: before.native}
	var beforeNative [1]*water.NativePointView
	beforeNative[0] = before.native
	nativeBase, e := water.NativePointsOwnedBytes(beforeNative[:])
	if e != nil {
		return SchedulePatch{}, e
	}
	checkMemoryWorkspace := func(workspace, freezeOwned uint64) error {
		var heldMetadata uint64
		if heldNative != nil {
			_, heldMetadata = heldNative()
		}
		nativeUpper, e := checkedAdd(nativeCredit.owned, nativeCredit.building)
		if e != nil {
			return e
		}
		meta := schedulePatchBytes(out) + scheduleMetadataReserve(before) + heightWorkspace
		workspace = max(workspace, memoryMeter.workspace())
		if !scheduleScratchFits(cap, liveBound, nativeUpper, heldMetadata, meta, freezeOwned, workspace) {
			return fault(CapacityExceeded, "schedule-freeze", "单根封存票据/目录分配前信用不足")
		}
		out.PeakBytes = max(out.PeakBytes, liveBound+nativeUpper+heldMetadata+meta+freezeOwned+workspace)
		return nil
	}
	sealM := func(s, stageBefore *State) error {
		freezeOwned := freezeMemoryUpper(s)
		check := func(workspace uint64) error { return checkMemoryWorkspace(workspace, freezeOwned) }
		if e := check(0); e != nil {
			return e
		}
		if stageBefore != nil {
			s.freezeScheduleStageMemory(stageBefore)
		} else {
			s.rebuildMemory()
			if e := memoryMeter.setCurrent(s, check); e != nil {
				return e
			}
			s.memory.owned = memoryMeter.owned
			s.sealKeys()
		}
		// 新票据可随Stage继续存活；下次checkPeak再以实际并集重基。
		liveBound += freezeOwned
		return nil
	}
	var measured struct {
		live, workspace, markerExtra, entries uint64
		heldPrefixCount, stateCount           int
	}
	// 仅build的只读报价两步之间复用此精确根账；其余调用先完整checkPeak。
	recheckPeak := func(extra, nativeRequested uint64) error {
		if nativeRequested > extra {
			return fault(CapacityExceeded, "schedule-native-credit", "Native信用超过整段信用")
		}
		if measured.workspace > cap || extra > cap-measured.workspace {
			return fault(CapacityExceeded, "schedule-candidate", "并集目录/阶段分配前信用不足")
		}
		meta := schedulePatchBytes(out) + scheduleMetadataReserve(before) + measured.workspace + heightWorkspace + measured.markerExtra
		if measured.live > cap || meta > cap-measured.live || extra > cap-measured.live-meta {
			return fault(CapacityExceeded, "schedule-candidate", fmt.Sprintf("真实held阶段/候选与本阶段分配前上界超过预留：cap=%d live=%d meta=%d extra=%d workspace=%d markerExtra=%d nativeOwned=%d heldPrefixCount=%d stateCount=%d entries=%d unionSentinel=%t", cap, measured.live, meta, extra, measured.workspace, measured.markerExtra, nativeCredit.owned, measured.heldPrefixCount, measured.stateCount, measured.entries, measured.live == math.MaxUint64))
		}
		out.PeakBytes = max(out.PeakBytes, measured.live+meta+extra)
		paidUnionWorkspace = measured.workspace
		// planning的extra并非正文；新构造信用以相同精确live重基，不累计流量。
		liveBound = measured.live + extra - nativeRequested
		nativeCredit.building = nativeRequested
		return nil
	}
	checkPeak := func(extra uint64, nativeBuild ...uint64) error {
		var markerExtra, nativeRequested uint64
		var heldPrefixCount int
		if len(nativeBuild) > 1 {
			return fault(CapacityExceeded, "schedule-native-credit", "构造信用重复")
		}
		if len(nativeBuild) == 1 {
			nativeRequested = nativeBuild[0]
		}
		if nativeRequested > extra {
			return fault(CapacityExceeded, "schedule-native-credit", "Native信用超过整段信用")
		}
		metadata := uint64(0)
		if heldNative != nil {
			if e := nativeCredit.advance(n.native); e != nil {
				return e
			}
			held, heldMetadata := heldNative()
			heldPrefixCount = len(held)
			metadata = heldMetadata
			count, e := checkedAdd(uint64(len(held)), 2)
			if e != nil {
				return e
			}
			count, e = checkedAdd(count, uint64(len(out.Executions)))
			if e != nil {
				return e
			}
			if pinned != nil {
				count, e = checkedAdd(count, 1)
				if e != nil {
					return e
				}
			}
			if borrowed != nil {
				count, e = checkedAdd(count, 1)
				if e != nil {
					return e
				}
			}
			dir, table, e := scheduleNativeScratchBytes(count)
			if e != nil {
				return e
			}
			baseMeta := schedulePatchBytes(out) + scheduleMetadataReserve(before) + heightWorkspace + memoryMeter.workspace()
			if !scheduleScratchFits(cap, liveBound, nativeCredit.owned, metadata, baseMeta, dir, table) {
				return fault(CapacityExceeded, "schedule-marker", "前缀目录首次分配前超信用")
			}
			roots := make([]*water.NativePointView, int(count))
			copy(roots, held)
			roots[len(held)], roots[len(held)+1] = before.native, n.native
			index := len(held) + 2
			if pinned != nil {
				roots[index] = pinned.native
				index++
			}
			if borrowed != nil {
				roots[index] = borrowed.native
				index++
			}
			for _, step := range out.Executions {
				roots[index] = step.Surface.native
				index++
			}
			limits := water.NativePointLimits{MaxOwnedBytes: InstanceBudgetBytes, MaxWorkSteps: 1 << 24}
			workspace, e := water.NativePointsOwnedManyWorkspace(roots, limits)
			if e != nil {
				return e
			}
			if workspace > table {
				return fault(CapacityExceeded, "schedule-marker", "Many实际scratch超过前报价")
			}
			if !scheduleScratchFits(cap, liveBound, nativeCredit.owned, metadata, baseMeta, dir, workspace) {
				return fault(CapacityExceeded, "schedule-marker", "前缀并集目录首次分配前超信用")
			}
			out.PeakBytes = max(out.PeakBytes, liveBound+nativeCredit.owned+metadata+baseMeta+dir+workspace)
			owned, e := water.NativePointsOwnedManyBytes(roots, limits)
			if e != nil {
				return e
			}
			if owned < nativeBase {
				return fault(CapacityExceeded, "schedule-marker", "前缀并集不含当前基底")
			}
			nativeCredit.owned = owned - nativeBase
			markerExtra = nativeCredit.owned + metadata
			// Native根目录和Many表只属上面的词法scratch；M票据目录仍继续持有。
			roots = nil
		}
		stateCount := 1 + len(out.Executions)
		if pinned != nil {
			stateCount++
		}
		if borrowed != nil {
			stateCount++
		}
		// 当前几何已由上一阶段信用构造；首次freeze只新增票据和schedule目录元数据。
		freezeOwned := freezeMemoryUpper(n)
		freezeScratch := memoryMeter.workspace()
		metaBefore := schedulePatchBytes(out) + scheduleMetadataReserve(before) + heightWorkspace + markerExtra
		if liveBound > cap || metaBefore > cap-liveBound || freezeOwned > cap-liveBound-metaBefore || freezeScratch > cap-liveBound-metaBefore-freezeOwned {
			return fault(CapacityExceeded, "schedule-freeze", fmt.Sprintf("票据/目录freeze首次分配前信用不足：cap=%d live=%d meta=%d reserve=%d markerExtra=%d freezeOwned=%d freezeScratch=%d actions=%d", cap, liveBound, metaBefore, scheduleMetadataReserve(before), markerExtra, freezeOwned, freezeScratch, len(out.Actions)))
		}
		out.PeakBytes = max(out.PeakBytes, liveBound+metaBefore+freezeOwned+freezeScratch)
		n.rebuildMemory()
		check := func(workspace uint64) error {
			if !scheduleScratchFits(cap, liveBound, metaBefore, freezeOwned, workspace) {
				return fault(CapacityExceeded, "schedule-freeze", "增量量测目录分配前信用不足")
			}
			out.PeakBytes = max(out.PeakBytes, liveBound+metaBefore+freezeOwned+workspace)
			return nil
		}
		if memoryMeter.before.state == nil {
			// 首次checkPeak之前三域均空；旧根一次遍历同时作Current/Held的基底。
			if e := memoryMeter.seedRoot(scheduleMemoryRootOf(before), check); e != nil {
				return e
			}
		}
		if e := memoryMeter.setCurrent(n, check); e != nil {
			return e
		}
		if r := scheduleMemoryRootOf(borrowed); r != borrowedMemory {
			if e := memoryMeter.retainRoot(r, scheduleMemoryHeld, check); e != nil {
				return e
			}
			memoryMeter.releaseRoot(borrowedMemory, scheduleMemoryHeld)
			borrowedMemory = r
		}
		workspace := memoryMeter.workspace()
		if workspace > cap || extra > cap-workspace {
			return fault(CapacityExceeded, "schedule-candidate", "并集目录/阶段分配前信用不足")
		}
		n.memory.owned = memoryMeter.owned
		measured.live = memoryMeter.live
		measured.workspace, measured.markerExtra, measured.entries = workspace, markerExtra, memoryMeter.entries+memoryMeter.roots
		measured.heldPrefixCount, measured.stateCount = heldPrefixCount, stateCount
		return recheckPeak(extra, nativeRequested)
	}
	freezeStage := func(kind ScheduleActionKind, id ChunkID, afterBuild bool) (ScheduleExecution, error) {
		stageHead := uint64(unsafe.Sizeof(State{})) + uint64(unsafe.Sizeof(scheduleRoot{})) + uint64(len(root.resident))*4
		fast := afterBuild && !collect && consume != nil
		var freezeOwned uint64
		if fast {
			var heldMetadata uint64
			var heldNativeRoots []*water.NativePointView
			if heldNative != nil {
				if e := nativeCredit.advance(n.native); e != nil {
					return ScheduleExecution{}, e
				}
				heldNativeRoots, heldMetadata = heldNative()
			}
			nativeUpper, e := checkedAdd(nativeCredit.owned, nativeCredit.building)
			if e != nil {
				return ScheduleExecution{}, e
			}
			meta := schedulePatchBytes(out) + scheduleMetadataReserve(before) + heightWorkspace + memoryMeter.workspace()
			freezeOwned = freezeMemoryUpper(n)
			fast = len(heldNativeRoots) == 0 && scheduleScratchFits(cap, liveBound, nativeUpper, heldMetadata, meta, stageHead, freezeOwned)
			if fast {
				out.PeakBytes = max(out.PeakBytes, liveBound+nativeUpper+heldMetadata+meta+stageHead+freezeOwned)
				liveBound += stageHead
			}
		}
		if !fast {
			if e := checkPeak(stageHead); e != nil {
				return ScheduleExecution{}, e
			}
		}
		// 冻结根与当前根共用私有页，封口前补齐其延后的键。
		writer.flush()
		frozen := root
		frozen.writer = nil
		frozen.resident = nil
		if len(root.resident) != 0 {
			frozen.resident = make([]ChunkID, len(root.resident))
			copy(frozen.resident, root.resident)
		}
		frozen.seal(n.layout)
		stage := n.Clone()
		stage.schedule = &frozen
		stage.refreshTopologyCost()
		if fast {
			// 冷建的两棵调度页不删目录；Topo后仅set改值，页与票据容量不变。
			// resident每笔从nil累积，空时无旧cap；Stage只需按实际新旧cap修正。
			stage.rebuildMemory()
			stage.memory.owned = n.memory.owned - sliceAllocation(root.resident).bytes + sliceAllocation(frozen.resident).bytes
			stage.sealKeys()
			liveBound += freezeOwned
		} else if e := sealM(stage, n); e != nil {
			return ScheduleExecution{}, e
		}
		writer.freeze()
		return ScheduleExecution{Kind: kind, Chunk: id, Surface: stage}, nil
	}
	emit := func(kind ScheduleActionKind, id ChunkID, afterBuild bool) error {
		step, e := freezeStage(kind, id, afterBuild)
		if e != nil {
			return e
		}
		if !collect && consume == nil {
			return nil
		}
		retained := scheduleMemoryRootOf(step.Surface)
		if e := memoryMeter.retainRoot(retained, scheduleMemoryHeld, func(workspace uint64) error { return checkMemoryWorkspace(workspace, 0) }); e != nil {
			return e
		}
		if collect {
			out.Executions = append(out.Executions, step)
		} else {
			if e := consume(step); e != nil {
				memoryMeter.releaseRoot(retained, scheduleMemoryHeld)
				return e
			}
			memoryMeter.releaseRoot(pinnedMemory, scheduleMemoryHeld)
			pinnedMemory = retained
			pinned = step.Surface
		}
		return nil
	}
	out.Surface.Next = n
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
		upper := scheduleMetadataReserve(n) + (256 << 10)
		if c := pageGet(n.chunks, uint32(id)); c != nil {
			upper += 16 * hotCopied(c)
		}
		if e := checkPeak(upper); e != nil {
			return e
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
		if e := checkPeak(scheduleStagePlanningBytes(n, id)); e != nil {
			return e
		}
		upper, e := scheduleStageUpper(n, snapshot, id, kind)
		if e != nil {
			return e
		}
		upper += 2 * schedulePatchBytes(out)
		nativeUpper := uint64(0)
		if heldNative != nil {
			nativeUpper, e = scheduleNativeStageUpper(n, id, kind)
			if e != nil {
				return e
			}
			upper, e = checkedAdd(upper, nativeUpper)
			if e != nil {
				return e
			}
		}
		// 自planning检查后只有只读源报价，根/Stage/marker均未改变。
		if e = recheckPeak(upper, nativeUpper); e != nil {
			return e
		}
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
			return prepareTopologyWithSealNative(n, TopologyInput{UpdateInput: UpdateInput{Before: stageSnapshot, Next: n.stamp, Limits: limits}, Catalog: n.catalog, Layers: n.layerState, Work: work}, func(s *State) error { return sealM(s, nil) }, nil, false)
		})
		if e != nil {
			return fmt.Errorf("%w（维护拓扑阶段：kind=%d chunk=%d）", e, kind, id)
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
		if kind == ScheduleBuild || kind == ScheduleHeight || kind == ScheduleMaterial && heldNative != nil {
			return emit(kind, id, kind == ScheduleBuild || kind == ScheduleHeight)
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
	pathingDeferred := false
	pathing := func(id ChunkID, deferrable bool) error {
		if pathingConsumer == nil {
			return fault(IdentityMismatch, "schedule-pathing-consumer", "寻路维护缺少真实同步消费者")
		}
		step, e := freezeStage(SchedulePathing, id, false)
		if e != nil {
			return e
		}
		step.Deferrable = deferrable
		// BP仍可持有上一几何Stage；短借寻路Stage必须另计，不能顶掉pinned。
		borrowed = step.Surface
		if e = checkPeak(2*schedulePatchBytes(out) + 256); e != nil {
			borrowed = nil
			return e
		}
		feedback, e := pathingConsumer(step)
		memoryMeter.releaseRoot(borrowedMemory, scheduleMemoryHeld)
		borrowedMemory = scheduleMemoryRoot{}
		borrowed = nil
		if e != nil {
			return e
		}
		if feedback.Deferred && deferrable {
			pathingDeferred = true
			return nil
		}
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
	if in.Policy.EditorPathingEnabled {
		// 大范围改动（整湖床抬升）分多笔维护：信用不足时余块保留0100，ScheduleIdle为假继续下一笔。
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
				if e := emit(ScheduleBlight, id, false); e != nil {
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
	if e := checkPeak(0); e != nil {
		return SchedulePatch{}, e
	}
	// checkPeak已冻结正文；下面三次封口只改同地址的键/coverage值。
	n.sealKeys()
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
	if e := checkPeak(uint64(len(out.Surface.PointNormals))*128 + uint64(len(out.Surface.DisplayDelta))*256); e != nil {
		return SchedulePatch{}, e
	}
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
	if e := costWithin(n.Cost(), limits); e != nil {
		return SchedulePatch{}, fmt.Errorf("%w（维护终态：singleEntries=%d singleQuote=%d）", e, memoryUnionEntries([]*State{n}, nil), memoryUnionWorkspace([]*State{n}, nil))
	}
	if e := checkPeak(0); e != nil {
		return SchedulePatch{}, e
	}
	// 保原最终独立union的信用门；实际返回差集和同值报价只读已有槽表。
	measured.workspace = max(measured.workspace, memoryMeter.finalWorkspace())
	if e := recheckPeak(0, 0); e != nil {
		return SchedulePatch{}, e
	}
	retained, workspace := memoryMeter.returnedMemory(collect, 2+uint64(len(out.Executions)))
	// 与原union相同，分配身份只存uintptr；强根保活至终态扫描结束。
	runtime.KeepAlive(before)
	runtime.KeepAlive(n)
	runtime.KeepAlive(out.Executions)
	memoryMeter = scheduleMemoryTally{}
	pinnedMemory, borrowedMemory = scheduleMemoryRoot{}, scheduleMemoryRoot{}
	if workspace > paidUnionWorkspace {
		return SchedulePatch{}, fault(CapacityExceeded, "schedule-candidate", "最终并集目录超出本次已付工作区")
	}
	if retained == math.MaxUint64 {
		return SchedulePatch{}, fault(CapacityExceeded, "schedule-candidate", "最终并集目录表满或信用不足")
	}
	out.RetainedBytes = retained + schedulePatchBytes(out)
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
	p, _ = bindSchedulePathing(p, keys, nil)
	return p
}

// 仅M用当前栈内回调预扣；普通作者仍走默认八MiB封存。
func BindSchedulePathingWithWorkspace(p SchedulePatch, keys map[ChunkID]Key, check func(addedUpper, workspace uint64) error) (SchedulePatch, error) {
	return bindSchedulePathing(p, keys, check)
}

func bindSchedulePathing(p SchedulePatch, keys map[ChunkID]Key, check func(addedUpper, workspace uint64) error) (SchedulePatch, error) {
	if p.Next == nil || !p.Next.Scheduled() {
		return p, nil
	}
	var addedUpper uint64
	if check != nil {
		// 整页旧/新窗口覆盖clone与pageSet；两次coverage封存各留一个票据窗口。
		addedUpper = uint64(unsafe.Sizeof(State{})) + uint64(unsafe.Sizeof(scheduleRoot{})) + scheduleMetadataReserve(p.Next) + 2*freezeMemoryUpper(p.Next)
		if e := check(addedUpper, 0); e != nil {
			return SchedulePatch{}, e
		}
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
	var seal func(*State) error
	if check != nil {
		seal = func(s *State) error {
			return s.sealWithWorkspace(func(workspace uint64) error { return check(addedUpper, workspace) })
		}
	}
	if e := sealScheduleCoverageWithSeal(n, seal); e != nil {
		return SchedulePatch{}, e
	}
	p.CopiedBytes = root.copied
	p.AllocatedBytes = p.CopiedBytes + p.Surface.CopiedBytes
	p.Next = n
	p.Surface.Next = n
	p.Surface.OwnedBytes = n.Cost().OwnedBytes
	p.After = n.ScheduleInfo()
	return p, nil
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

// 预扣目录/私有页的同时上界；实际模型和Stage在各自首次分配前另核。
func preflightSchedule(s *State, in ScheduleInput, snapshot GroundSnapshot, cap uint64) error {
	if cap == 0 || cap > CandidateBudgetBytes {
		return fault(CapacityExceeded, "schedule-candidate", "候选预算须在CandidateBudgetBytes预留内")
	}
	if scheduleMetadataReserve(s) > cap {
		return fault(CapacityExceeded, "schedule-candidate", "有界工作目录超过候选预留")
	}
	if memoryUnionWorkspace([]*State{s}, nil) > cap-scheduleMetadataReserve(s) {
		return fault(CapacityExceeded, "schedule-freeze", "初始冻结目录工作区分配前超额")
	}
	return nil
}
func scheduleMetadataReserve(s *State) uint64 {
	count := uint64(s.layout.info.ChunkWidth) * uint64(s.layout.info.ChunkHeight)
	pages := (count + 255) / 256
	// 同时有上一冻结页与当前writer页；按页收费，不按每个块/每次set累计收费。
	return uint64(unsafe.Sizeof(SchedulePatch{})) + (1 << 19) + count*128 + pages*(256*uint64(unsafe.Sizeof(ChunkSchedule{}))+256*32+8*uint64(unsafe.Sizeof(pageNode[Key]{}))+4096)*2
}
func schedulePatchBytes(p SchedulePatch) uint64 {
	n := uint64(unsafe.Sizeof(p)) + uint64(cap(p.Actions))*uint64(unsafe.Sizeof(ScheduleAction{})) + uint64(cap(p.Executions))*uint64(unsafe.Sizeof(ScheduleExecution{}))
	n += uint64(cap(p.Rebuilt)+cap(p.Destroyed)+cap(p.CacheCreated)+cap(p.CacheRetired)+cap(p.Touched)+cap(p.PathingChunks)+cap(p.BlightChunks)) * 4
	n += uint64(cap(p.Surface.NativeVisits)+cap(p.Surface.ReverseVisits)+cap(p.Surface.Touched)+cap(p.Surface.ChangedSurfaceCells))*4 + uint64(cap(p.Surface.PointNormals))*uint64(unsafe.Sizeof(PointNormalChange{})) + uint64(cap(p.Surface.DisplayDelta))*uint64(unsafe.Sizeof(DisplayTile{}))
	return n
}
func scheduleStagePlanningBytes(s *State, id ChunkID) uint64 {
	return 8192 + uint64(16+len(s.catalog.specialPlans[id]))*uint64(unsafe.Sizeof(slotPlan{}))*4
}

// DeferredChangeUpperBytes：递延作者期每改点上界（调度表面的笔刷、Edit、terrain.global及其Undo/Redo同一路径）。
// 递延不写点值、法线与槽热复制，只留原byte页项、incident候选格、变化格、资格表与依赖闭包临时表；
// 刷刷刷257²整图实测作者步堆增量约220–270B/点（GOGC=10）。
const DeferredChangeUpperBytes uint64 = 1024

// 沿现COW页和实例源报价新增体；不以完整After或净Owned差充当新增量。
func topologyWorkspaceUpper(s *State, in TopologyInput) (uint64, error) {
	upper := uint64(unsafe.Sizeof(State{})) + uint64(unsafe.Sizeof(TopologyPlan{})) + 8192
	for _, c := range in.Changes {
		// 递延作者只记原byte与incident候选格：整表纯下标重映射按PaletteChangeUpperBytes，其余递延改动按
		// DeferredChangeUpperBytes；非递延的高度/层/坡/水位改动按8KiB。
		switch {
		case in.Work.Deferred && (in.Work.PaletteRewrite || in.Work.CliffPalette) && PaletteOnlyChange(c):
			upper += PaletteChangeUpperBytes
		case in.Work.Deferred:
			upper += DeferredChangeUpperBytes
		default:
			upper += 8192
		}
	}
	var pages uint64
	previous := uint32(math.MaxUint32)
	var heights []PointID
	for _, c := range in.Changes {
		page := uint32(c.Index) >> 8
		if page != previous {
			pages++
			previous = page
		}
		if !in.Work.Deferred && heightSourceChanged(c) {
			heights = append(heights, c.Index)
		}
	}
	upper += pages * (256*(uint64(unsafe.Sizeof(pointValue{}))+7) + 8*uint64(unsafe.Sizeof(pageNode[pointValue]{})) + 32768)
	probe := *s
	probe.catalog = in.Catalog
	if probe.catalog == nil {
		return 0, fault(IdentityMismatch, "topology-input", "目录未准备")
	}
	metadata := scheduleMetadataReserve(&probe)
	for i, ids := range [][]ChunkID{in.Work.DirtyRebuildChunks, in.Work.HeightChunks, in.Work.PrimaryDisplayChunks} {
		kind := []ScheduleActionKind{ScheduleBuild, ScheduleHeight, ScheduleMaterial}[i]
		for _, id := range ids {
			n, e := scheduleStageUpper(&probe, in.Before, id, kind)
			if e != nil {
				return 0, e
			}
			upper, e = checkedAdd(upper, n-metadata)
			if e != nil {
				return 0, e
			}
		}
	}
	if len(heights) != 0 {
		closure, e := s.deps.Query(heights)
		if e != nil {
			return 0, e
		}
		for _, id := range closure.Execution {
			if c := pageGet(s.chunks, uint32(id)); c != nil {
				upper, e = checkedAdd(upper, hotCopied(c)+8192)
				if e != nil {
					return 0, e
				}
			}
		}
	}
	return upper, nil
}

func heightSourceChanged(c PointChange) bool {
	return c.Before[0] != c.After[0] || (c.Before[1]^c.After[1])&63 != 0 || (c.Before[6]^c.After[6])&15 != 0 || (c.Before[4]^c.After[4])&0x10 != 0
}

// 只封存真实作者高度来源，不在作者阶段查询读依赖或执行PN。
// 来源排序去重后跨连续作者/三段共享；旧CP持有的来源数组始终不可写。
func appendHeightSources(old []PointID, changes []PointChange, maxBytes uint64) ([]PointID, uint64, error) {
	count := 0
	for _, c := range changes {
		if heightSourceChanged(c) {
			count++
		}
	}
	if count == 0 {
		return old, 0, nil
	}
	// 排序输入与完整候选同时存活，先核峰值；旧数组由调用方前驱账保留。
	peak := (uint64(len(old)) + 2*uint64(count)) * 4
	if peak > maxBytes {
		return nil, 0, fault(CapacityExceeded, "deferred-height", "来源排序/候选分配前超额")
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
func scheduleStageUpper(s *State, snapshot GroundSnapshot, id ChunkID, kind ScheduleActionKind) (uint64, error) {
	n := scheduleStagePlanningBytes(s, id) + scheduleMetadataReserve(s)
	// 只读实际最多25个点的页号；允许display、PN和旧BP pin同时保留，旧页本身不重收费。
	pages := map[uint32]bool{}
	for _, q := range s.layout.chunkPoints(id) {
		pages[uint32(q)>>8] = true
	}
	n += uint64(len(pages)) * (256*uint64(unsafe.Sizeof(pointValue{})) + 4*uint64(unsafe.Sizeof(pageNode[pointValue]{})) + 128) * 3
	n += 256*(uint64(unsafe.Sizeof(GroundSkipReason(0)))+uint64(unsafe.Sizeof((*GroundCellPublication)(nil)))+uint64(unsafe.Sizeof(Key{}))) + 32768
	if kind == ScheduleBuild {
		plans, _, e := s.catalog.chunkPlans(snapshot, id, pageGet(s.chunks, uint32(id)))
		if e != nil {
			return 0, e
		}
		neighbors := map[ChunkID]bool{}
		for _, p := range plans {
			src := s.catalog.models[p.model].Source
			if src == nil {
				return 0, fault(MissingResource, "schedule-plan", "模型未冷准备")
			}
			v, e := checkedMul(src.Info().RetainedBytes, 8)
			if e != nil {
				return 0, e
			}
			n, e = checkedAdd(n, v+4096)
			if e != nil {
				return 0, e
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
						return 0, e
					}
					if ok {
						x, y = int(q.X), int(q.Y)
					}
				}
				q := s.layout.cellChunk(CellID(y*int(s.layout.info.CellWidth) + x))
				if neighbors[q] {
					continue
				}
				neighbors[q] = true
				if c := pageGet(s.chunks, uint32(q)); c != nil {
					n += hotCopied(c) + 8192
				}
			}
		}
	} else if kind == ScheduleHeight {
		if c := pageGet(s.chunks, uint32(id)); c != nil {
			n += hotCopied(c) + 8192
		}
	}
	return n, nil
}

// 上界只用于首次分配前信用，不替代真实顺序、访问或调用次数。
func (s *State) SchedulePathingUpperBound(in ScheduleInput) (uniqueChunks, calls uint32) {
	if !s.Scheduled() || !in.Policy.EditorPathingEnabled {
		return 0, 0
	}
	var unique, total uint64
	for index := uint32(0); index < s.layout.info.ChunkWidth*s.layout.info.ChunkHeight; index++ {
		v := pageGet(s.schedule.chunks, index)
		inside := scheduleRect(v.StoredBounds, in.Camera.Rect)
		if inside && v.Flags&2 == 0 {
			continue // 前置FullBuild真实清全WORD，不保留或补造100。
		}
		physical := v.Dirty&0x0100 != 0
		resident := inside && v.Flags&2 != 0 && v.Dirty&0x8000 != 0 && scheduleFrustum(v.StoredBounds, in.Camera)
		if physical || resident {
			unique++
		}
		if physical {
			total++
		}
		if resident {
			total++
		}
	}
	return uint32(min(unique, uint64(math.MaxUint32))), uint32(min(total, uint64(math.MaxUint32)))
}
