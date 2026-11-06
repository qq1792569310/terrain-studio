package editdoc

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/water"
)

var ErrHistoryAdmissionBusy = errors.New("历史预算准入忙，请保持原命令重试")

type HistoryBudgetMutation uint8

const (
	HistoryBudgetBegin HistoryBudgetMutation = iota + 1
	HistoryBudgetApply
	HistoryBudgetStamp
	HistoryBudgetEnd
	HistoryBudgetUndo
	HistoryBudgetRedo
	HistoryBudgetSpecial
)

type HistoryBudgetPhase uint8

const (
	HistoryBudgetGrowth HistoryBudgetPhase = iota + 1
	HistoryBudgetFinal
)

type HistoryBudgetSnapshot struct {
	DocID                                          string
	Revision, HistoryEpoch                         uint64
	Costs                                          TerrainBudgetCosts
	HistoryManagedBytes, HistoryTransferLeaseBytes uint64
}
type HistoryBudgetQuote struct {
	DocID, CommandID, StrokeID            string
	BaseRevision, Revision, Sequence      uint64
	BeforeHistoryEpoch, AfterHistoryEpoch uint64
	Mutation                              HistoryBudgetMutation
	Phase                                 HistoryBudgetPhase
	Ordinal, WorkspaceCeilingBytes        uint64
	Before, After                         TerrainBudgetCosts
	HBefore, HPeakAbsolute, HAfter        uint64
	EndLeaseBefore, EndLeaseAfter         uint64
	HasTerrainPlan                        bool
	PlanRetainedBytes, PlanExportBytes    uint64
}
type HistoryBudgetPolicy func(HistoryBudgetQuote) error
type historyBudgetState struct {
	policy                                 HistoryBudgetPolicy
	ceiling, epoch, managed, lease, stored uint64
}

func (d *Document) BindHistoryBudgetPolicy(docID string, revision uint64, ceiling uint64, policy HistoryBudgetPolicy) error {
	if e := d.lockWrite(); e != nil {
		return e
	}
	defer d.unlockWrite()
	if docID != d.id || revision == 0 || revision != d.revision {
		return ErrRevisionConflict
	}
	if policy == nil || ceiling == 0 || ceiling == math.MaxUint64 || d.historyBudget.policy != nil || d.stroke != nil || len(d.history) != 0 {
		return ErrInvalidEdit
	}
	d.historyBudget.policy, d.historyBudget.ceiling = policy, ceiling
	return nil
}
func (d *Document) historySnapshotLocked() (HistoryBudgetSnapshot, error) {
	h := d.historyBudget
	if h.stored > h.managed || h.lease > h.managed-h.stored {
		return HistoryBudgetSnapshot{}, ErrHistoryBudget
	}
	c := d.terrainBudgetCosts()
	if c.DocumentOwnedBytes < h.managed || c.DocumentOwnedBytes == math.MaxUint64 {
		return HistoryBudgetSnapshot{}, ErrHistoryBudget
	}
	return HistoryBudgetSnapshot{d.id, d.revision, h.epoch, c, h.managed, h.lease}, nil
}
func (d *Document) ReadHistoryBudgetSnapshot(docID string) (HistoryBudgetSnapshot, error) {
	if d.dead.Load() {
		return HistoryBudgetSnapshot{}, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return HistoryBudgetSnapshot{}, ErrClosed
	}
	if docID != d.id {
		return HistoryBudgetSnapshot{}, ErrRevisionConflict
	}
	return d.historySnapshotLocked()
}
func historyAdd(a, b uint64) (uint64, error) {
	if b > math.MaxUint64-a {
		return 0, ErrHistoryBudget
	}
	return a + b, nil
}
func historyMul(a, b uint64) (uint64, error) {
	if b != 0 && a > math.MaxUint64/b {
		return 0, ErrHistoryBudget
	}
	return a * b, nil
}
func historyCapacity(old, need int) (int, error) {
	if old < 0 || need < 0 {
		return 0, ErrHistoryBudget
	}
	if old >= need {
		return old, nil
	}
	n := max(need, 1)
	if old > 0 && old <= int(^uint(0)>>1)/2 {
		n = max(n, old*2)
	}
	return n, nil
}

type historyBudgetAttempt struct {
	d                                                 *Document
	before                                            HistoryBudgetSnapshot
	quote                                             HistoryBudgetQuote
	live, peak, finalManaged, finalLease, finalStored uint64
	endRemaining                                      uint64
	projected, final, committed                       bool
}

func (d *Document) beginHistoryBudget(meta Meta, mutation HistoryBudgetMutation, stroke string, sequence uint64) (*historyBudgetAttempt, error) {
	before, e := d.historySnapshotLocked()
	if e != nil {
		return nil, e
	}
	if before.HistoryEpoch == math.MaxUint64 || d.historyAttempt != nil {
		return nil, ErrHistoryBudget
	}
	k := d.historyBudget.ceiling
	if k == 0 {
		k = math.MaxUint64 - 1
	}
	q := HistoryBudgetQuote{DocID: d.id, CommandID: meta.CommandID, StrokeID: stroke, BaseRevision: d.revision, Revision: d.revision, Sequence: sequence, BeforeHistoryEpoch: before.HistoryEpoch, AfterHistoryEpoch: before.HistoryEpoch + 1, Mutation: mutation, WorkspaceCeilingBytes: k, Before: before.Costs, After: before.Costs, HBefore: before.HistoryManagedBytes, HAfter: before.HistoryManagedBytes, EndLeaseBefore: before.HistoryTransferLeaseBytes, EndLeaseAfter: before.HistoryTransferLeaseBytes}
	work := uint64(unsafe.Sizeof(historyBudgetAttempt{}))
	remaining := uint64(0)
	if mutation == HistoryBudgetEnd {
		if work > before.HistoryTransferLeaseBytes && d.stroke != nil && (len(d.stroke.points) > 0 || d.stroke.special != nil || len(d.stroke.follow) > 0) {
			return nil, ErrHistoryBudget
		}
		used := min(work, before.HistoryTransferLeaseBytes)
		work -= used
		remaining = before.HistoryTransferLeaseBytes - used
	}
	n, e := historyAdd(before.HistoryManagedBytes, work)
	if e != nil || n > k {
		return nil, ErrHistoryBudget
	}
	q.HPeakAbsolute = n
	if n > before.HistoryManagedBytes {
		q.Phase, q.Ordinal = HistoryBudgetGrowth, 1
		if p := d.historyBudget.policy; p != nil {
			if e = p(q); e != nil {
				return nil, e
			}
		}
	}
	a := &historyBudgetAttempt{d: d, before: before, quote: q, live: n, peak: n, endRemaining: remaining}
	d.historyAttempt = a
	return a, nil
}
func (a *historyBudgetAttempt) hold(n uint64) error {
	if a == nil {
		return nil
	}
	if a.final || a.projected {
		return ErrInvalidEdit
	}
	if a.quote.Mutation == HistoryBudgetEnd && a.before.HistoryTransferLeaseBytes > 0 {
		if n > a.endRemaining {
			return ErrHistoryBudget
		}
		a.endRemaining -= n
		return nil
	}
	v, e := historyAdd(a.live, n)
	if e != nil || v > a.quote.WorkspaceCeilingBytes {
		return fmt.Errorf("%w：历史工作区需%d字节，剩%d（上限%d）", ErrHistoryBudget, n, a.quote.WorkspaceCeilingBytes-min(a.live, a.quote.WorkspaceCeilingBytes), a.quote.WorkspaceCeilingBytes)
	}
	if v > a.peak {
		if a.quote.Ordinal >= a.quote.WorkspaceCeilingBytes {
			return ErrHistoryBudget
		}
		// 增长按historyGrowthGrain整档准入：逐点小额hold（整湖床抬升约10万点）不逐次进宿主政策。
		admitted := v
		if r := v % historyGrowthGrain; r != 0 && v <= math.MaxUint64-(historyGrowthGrain-r) {
			admitted = v + historyGrowthGrain - r
		}
		admitted = min(admitted, a.quote.WorkspaceCeilingBytes)
		q := a.quote
		q.Phase, q.Ordinal, q.HPeakAbsolute = HistoryBudgetGrowth, q.Ordinal+1, admitted
		if p := a.d.historyBudget.policy; p != nil {
			if e = p(q); e != nil {
				return e
			}
		}
		a.quote, a.peak = q, admitted
	}
	a.live = v
	return nil
}

// historyGrowthGrain：增长准入的档宽；准入峰值最多多报一档。
const historyGrowthGrain uint64 = 1 << 20

func (a *historyBudgetAttempt) release(n uint64) {
	if a != nil && a.quote.Mutation != HistoryBudgetEnd {
		a.live -= min(a.live-a.before.HistoryManagedBytes, n)
	}
}
func (a *historyBudgetAttempt) close() {
	if a.d.historyAttempt == a {
		a.d.historyAttempt = nil
	}
}
func (a *historyBudgetAttempt) commit() {
	a.d.historyBudget.managed, a.d.historyBudget.lease = a.finalManaged, a.finalLease
	a.d.historyBudget.stored = a.finalStored
	a.d.historyBudget.epoch = a.quote.AfterHistoryEpoch
	a.committed = true
}

// 目录只描述可达的有类型cap区间；不按内容相同减少真实分配。
type historyRegion struct {
	lo, hi uintptr
	kind   uint8
}
type historyInventory struct {
	regions     []historyRegion
	count       uint64
	stack       [64]*specialHistoryGroup
	materialize bool
}

func (v *historyInventory) region(ptr unsafe.Pointer, count, unit uint64, kind uint8) error {
	if count == 0 {
		return nil
	}
	n, e := historyMul(count, unit)
	if e != nil {
		return e
	}
	lo := uintptr(ptr)
	if lo == 0 || n > uint64(^uintptr(0)-lo) {
		return ErrHistoryBudget
	}
	if v.count == math.MaxUint64 {
		return ErrHistoryBudget
	}
	v.count++
	if v.materialize {
		v.regions = append(v.regions, historyRegion{lo, lo + uintptr(n), kind})
	}
	return nil
}
func historySlice[T any](v *historyInventory, s []T, kind uint8) error {
	return v.region(unsafe.Pointer(unsafe.SliceData(s)), uint64(cap(s)), uint64(unsafe.Sizeof(*new(T))), kind)
}
func (v *historyInventory) special(g *specialHistoryGroup, depth int) error {
	if g == nil {
		return nil
	}
	if depth >= len(v.stack) {
		return ErrHistoryBudget
	}
	for _, old := range v.stack[:depth] {
		if old == g {
			return ErrInvalidEdit
		}
	}
	v.stack[depth] = g
	if e := v.region(unsafe.Pointer(g), 1, uint64(unsafe.Sizeof(*g)), 7); e != nil {
		return e
	}
	if e := historySlice(v, g.actions, 8); e != nil {
		return e
	}
	for _, x := range g.actions {
		if e := historySlice(v, x.writes, 2); e != nil {
			return e
		}
		if e := v.special(x.child, depth+1); e != nil {
			return e
		}
	}
	return nil
}
func (v *historyInventory) entry(h historyEntry) error {
	if e := v.static(h.metadata); e != nil {
		return e
	}
	if h.composite != nil {
		if e := v.region(unsafe.Pointer(h.composite), 1, uint64(unsafe.Sizeof(*h.composite)), 9); e != nil {
			return e
		}
		if e := historySlice(v, h.composite.points, 10); e != nil {
			return e
		}
	}
	if e := historySlice(v, h.points, 1); e != nil {
		return e
	}
	if e := historySlice(v, h.native, 2); e != nil {
		return e
	}
	if e := historySlice(v, h.added, 3); e != nil {
		return e
	}
	if e := historySlice(v, h.removed, 3); e != nil {
		return e
	}
	if e := historySlice(v, h.updated, 4); e != nil {
		return e
	}
	if e := historySlice(v, h.events, 5); e != nil {
		return e
	}
	if e := v.palette(h.palette); e != nil {
		return e
	}
	if e := historySlice(v, h.shadow, 17); e != nil {
		return e
	}
	return v.special(h.special, 0)
}

type historyStorageView struct {
	entries   []historyEntry
	directory []historyEntry
	extra     *historyEntry
	stroke    *brushSession
	lease     uint64
}

func (v *historyInventory) collect(s historyStorageView) error {
	if e := historySlice(v, s.directory, 6); e != nil {
		return e
	}
	for _, h := range s.entries {
		if e := v.entry(h); e != nil {
			return e
		}
	}
	if s.extra != nil {
		if e := v.entry(*s.extra); e != nil {
			return e
		}
	}
	if s.stroke != nil {
		if e := historySlice(v, s.stroke.compositeProof, 10); e != nil {
			return e
		}
		if e := historySlice(v, s.stroke.paletteBefore, 16); e != nil {
			return e
		}
		if e := v.special(s.stroke.specialBuffered, 0); e != nil {
			return e
		}
		if e := v.special(s.stroke.special, 0); e != nil {
			return e
		}
	}
	return nil
}
func historyStorageBytes(s historyStorageView, a *historyBudgetAttempt) (uint64, error) {
	base := uint64(unsafe.Sizeof(historyInventory{}))
	if e := a.hold(base); e != nil {
		return 0, e
	}
	defer a.release(base)
	v := historyInventory{}
	if e := v.collect(s); e != nil {
		return 0, e
	}
	if v.count > uint64(int(^uint(0)>>1)) {
		return 0, ErrHistoryBudget
	}
	w, e := historyMul(v.count, uint64(unsafe.Sizeof(historyRegion{})))
	if e != nil {
		return 0, e
	}
	if w > uint64(int(^uint(0)>>1)) {
		return 0, ErrHistoryBudget
	}
	if e = a.hold(w); e != nil {
		return 0, e
	}
	defer a.release(w)
	v.regions = make([]historyRegion, 0, int(v.count))
	v.count = 0
	v.materialize = true
	if e = v.collect(s); e != nil {
		return 0, e
	}
	slices.SortFunc(v.regions, func(x, y historyRegion) int {
		if x.kind < y.kind {
			return -1
		}
		if x.kind > y.kind {
			return 1
		}
		if x.lo < y.lo {
			return -1
		}
		if x.lo > y.lo {
			return 1
		}
		return 0
	})
	n := s.lease
	var last historyRegion
	for _, r := range v.regions {
		lo := r.lo
		if r.kind == last.kind && lo < last.hi {
			lo = last.hi
		}
		if r.hi > lo {
			n, e = historyAdd(n, uint64(r.hi-lo))
			if e != nil {
				return 0, e
			}
		}
		if r.kind != last.kind || r.hi > last.hi {
			last = r
		}
	}
	if b := s.stroke; b != nil {
		settings, e := historyBrushSettings(b.begin)
		if e != nil {
			return 0, e
		}
		n, e = historyAdd(n, settings)
		if e != nil {
			return 0, e
		}
		points := max(b.historyPointSlots, uint64(len(b.points)))
		native := max(b.historyNativeSlots, uint64(len(b.nativeRecords)))
		p, e := historyMul(points, 64)
		if e != nil {
			return 0, e
		}
		q, e := historyMul(native, uint64(nativeHistoryRecordBytes)+48)
		if e != nil {
			return 0, e
		}
		f, e := historyMul(max(b.historyFollowSlots, uint64(len(b.follow))), groundFollowSlotBytes)
		if e != nil {
			return 0, e
		}
		for _, x := range []uint64{uint64(unsafe.Sizeof(*b)), p, q, f} {
			n, e = historyAdd(n, x)
			if e != nil {
				return 0, e
			}
		}
		if b.begin.CliffPrefix != nil {
			n, e = historyAdd(n, b.begin.CliffPrefix.RetainedMetadataBytes())
			if e != nil {
				return 0, e
			}
		}
	}
	return n, nil
}

// project只完成后态与Plan重封；原作者政策拒绝时不能先发Final。
func (a *historyBudgetAttempt) project(s historyStorageView, p *TerrainPlan, changed bool) error {
	if a.projected || a.final {
		return ErrInvalidEdit
	}
	stored := a.d.historyBudget.stored
	var e error
	sameStored := s.extra == nil && len(s.entries) == len(a.d.history) && cap(s.directory) == cap(a.d.history) && unsafe.SliceData(s.directory) == unsafe.SliceData(a.d.history)
	if !sameStored {
		stored, e = historyStorageBytes(historyStorageView{entries: s.entries, directory: s.directory, extra: s.extra}, a)
		if e != nil {
			return e
		}
	}
	n := stored
	if s.stroke != nil {
		if sameStored && s.stroke == a.d.stroke && s.lease == a.before.HistoryTransferLeaseBytes {
			n = a.before.HistoryManagedBytes
		} else {
			n, e = historyStorageBytes(s, a)
			if e != nil {
				return e
			}
		}
	}
	if n > a.live {
		if e = a.hold(n - a.live); e != nil {
			return e
		}
	}
	a.finalManaged, a.finalLease, a.finalStored, a.projected = n, s.lease, stored, true
	if p != nil {
		p.budgetBefore = a.before.Costs
		if e = a.d.sealTerrainBudget(p); e != nil {
			return e
		}
	}
	after := a.before.Costs
	if p != nil {
		after = p.budgetAfter
	} else {
		if after.DocumentOwnedBytes < a.before.HistoryManagedBytes {
			return ErrHistoryBudget
		}
		after.DocumentOwnedBytes, e = historyAdd(after.DocumentOwnedBytes-a.before.HistoryManagedBytes, n)
		if e != nil {
			return e
		}
		after.DocumentOwnedBytes, e = a.d.staticProjectedBytes(after.DocumentOwnedBytes)
		if e != nil {
			return e
		}
	}
	q := a.quote
	if q.Ordinal == math.MaxUint64 || q.Ordinal >= q.WorkspaceCeilingBytes+1 {
		return ErrHistoryBudget
	}
	q.Phase, q.Ordinal, q.HPeakAbsolute = HistoryBudgetFinal, q.Ordinal+1, a.peak
	q.After, q.HAfter, q.EndLeaseAfter = after, n, s.lease
	q.Revision = a.before.Revision
	if changed {
		if q.Revision == math.MaxUint64 {
			return ErrInvalidEdit
		}
		q.Revision++
	}
	if p != nil {
		q.HasTerrainPlan = true
		q.PlanRetainedBytes = p.info.RetainedBytes
		q.PlanExportBytes = p.info.ExportBytes
	}
	a.quote = q
	return nil
}

// admitFinal是原政策之后、persistent安装之前唯一可失败的历史准入。
func (a *historyBudgetAttempt) admitFinal() error {
	if !a.projected || a.final {
		return ErrInvalidEdit
	}
	if policy := a.d.historyBudget.policy; policy != nil {
		if e := policy(a.quote); e != nil {
			return e
		}
	}
	a.final = true
	return nil
}
func (a *historyBudgetAttempt) projectUnchanged(p *TerrainPlan) error {
	return a.project(historyStorageView{entries: a.d.history, directory: a.d.history, stroke: a.d.stroke, lease: a.before.HistoryTransferLeaseBytes}, p, false)
}

type historyAppendPlan struct {
	directory []historyEntry
	entry     historyEntry
	reuse     bool
}

func (a *historyBudgetAttempt) appendPlan(entry historyEntry) (historyAppendPlan, error) {
	if e := a.hold(uint64(unsafe.Sizeof(historyAppendPlan{}))); e != nil {
		return historyAppendPlan{}, e
	}
	d := a.d
	p := historyAppendPlan{directory: d.history, entry: entry, reuse: d.cursor < cap(d.history)}
	if p.reuse {
		return p, nil
	}
	c, e := historyCapacity(cap(d.history), d.cursor+1)
	if e != nil {
		return p, e
	}
	n, e := historyMul(uint64(c), uint64(unsafe.Sizeof(historyEntry{})))
	if e != nil {
		return p, e
	}
	if n > uint64(int(^uint(0)>>1)) {
		return p, ErrHistoryBudget
	}
	if e = a.hold(n); e != nil {
		return p, e
	}
	p.directory = make([]historyEntry, d.cursor+1, c)
	copy(p.directory, d.history[:d.cursor])
	p.directory[d.cursor] = entry
	return p, nil
}
func (p historyAppendPlan) view(d *Document) historyStorageView {
	return historyStorageView{entries: d.history[:d.cursor], directory: p.directory, extra: &p.entry}
}
func (p historyAppendPlan) install(d *Document) {
	if p.reuse {
		d.history = append(d.history, p.entry)
	} else {
		d.history = p.directory
	}
}
func historyClone[T any](a *historyBudgetAttempt, s []T) ([]T, error) {
	if len(s) == 0 {
		return nil, nil
	}
	n, e := historyMul(uint64(len(s)), uint64(unsafe.Sizeof(*new(T))))
	if e != nil {
		return nil, e
	}
	if n > uint64(int(^uint(0)>>1)) {
		return nil, ErrHistoryBudget
	}
	if e = a.hold(n); e != nil {
		return nil, e
	}
	out := make([]T, len(s))
	copy(out, s)
	return out, nil
}
func historyNewGroup(a *historyBudgetAttempt) (*specialHistoryGroup, error) {
	if e := a.hold(uint64(unsafe.Sizeof(specialHistoryGroup{}))); e != nil {
		return nil, e
	}
	return &specialHistoryGroup{}, nil
}
func historyAppendAction(a *historyBudgetAttempt, g *specialHistoryGroup, x specialHistoryAction) error {
	if len(g.actions) == cap(g.actions) {
		c, e := historyCapacity(cap(g.actions), len(g.actions)+1)
		if e != nil {
			return e
		}
		n, e := historyMul(uint64(c), uint64(unsafe.Sizeof(x)))
		if e != nil {
			return e
		}
		if n > uint64(int(^uint(0)>>1)) {
			return ErrHistoryBudget
		}
		if e = a.hold(n); e != nil {
			return e
		}
		v := make([]specialHistoryAction, len(g.actions), c)
		copy(v, g.actions)
		a.release(uint64(cap(g.actions)) * uint64(unsafe.Sizeof(x)))
		g.actions = v
	}
	g.actions = append(g.actions, x)
	return nil
}

// 配额沿旧树求和语义；只补溢出和非法环检查，不把storage去重规则套入quota。
func checkedSpecialHistoryBytes(g *specialHistoryGroup, a *historyBudgetAttempt) (uint64, error) {
	work := uint64(unsafe.Sizeof([64]*specialHistoryGroup{})) + 32
	if e := a.hold(work); e != nil {
		return 0, e
	}
	defer a.release(work)
	var stack [64]*specialHistoryGroup
	var walk func(*specialHistoryGroup, int) (uint64, error)
	walk = func(g *specialHistoryGroup, depth int) (uint64, error) {
		if g == nil {
			return 0, nil
		}
		if depth == len(stack) {
			return 0, ErrHistoryBudget
		}
		for _, p := range stack[:depth] {
			if p == g {
				return 0, ErrInvalidEdit
			}
		}
		stack[depth] = g
		n, e := historyMul(uint64(cap(g.actions)), uint64(unsafe.Sizeof(specialHistoryAction{})))
		if e != nil {
			return 0, e
		}
		n, e = historyAdd(n, uint64(unsafe.Sizeof(*g)))
		if e != nil {
			return 0, e
		}
		for _, x := range g.actions {
			v, e := historyMul(uint64(cap(x.writes)), uint64(nativeHistoryRecordBytes))
			if e != nil {
				return 0, e
			}
			n, e = historyAdd(n, v)
			if e != nil {
				return 0, e
			}
			v, e = walk(x.child, depth+1)
			if e != nil {
				return 0, e
			}
			n, e = historyAdd(n, v)
			if e != nil {
				return 0, e
			}
		}
		return n, nil
	}
	return walk(g, 0)
}

func historyQuotaCost(points, handles, updated, events, native int) (int64, error) {
	n := uint64(historyEntryBaseCost)
	for i, count := range [5]int{points, handles, updated, events, native} {
		if count < 0 {
			return 0, ErrHistoryBudget
		}
		v, e := historyMul(uint64(count), [5]uint64{32, 160, 256, 16, uint64(nativeHistoryRecordBytes)}[i])
		if e != nil {
			return 0, e
		}
		n, e = historyAdd(n, v)
		if e != nil || n > math.MaxInt64 {
			return 0, ErrHistoryBudget
		}
	}
	return int64(n), nil
}

func (a *historyBudgetAttempt) endLease(points, native, follow int, stroke *brushSession) (uint64, error) {
	if points < 0 || native < 0 || follow < 0 {
		return 0, ErrHistoryBudget
	}
	n, e := historyMul(uint64(points), uint64(unsafe.Sizeof(TerrainPointChange{}))+uint64(unsafe.Sizeof(int(0))))
	if e != nil {
		return 0, e
	}
	w, e := historyMul(uint64(native), uint64(nativeHistoryRecordBytes)+uint64(unsafe.Sizeof(int(0))))
	if e != nil {
		return 0, e
	}
	n, e = historyAdd(n, w)
	if e != nil {
		return 0, e
	}
	// End把Z跟随map转成按作者顺序的切片。
	w, e = historyMul(uint64(follow), uint64(unsafe.Sizeof(PlacementChange{})))
	if e != nil {
		return 0, e
	}
	n, e = historyAdd(n, w)
	if e != nil {
		return 0, e
	}
	if stroke.begin.Tool == BrushComposite {
		n, e = historyAdd(n, uint64(unsafe.Sizeof(compositeHistorySeal{})))
		if e != nil {
			return 0, e
		}
	}
	if stroke.paletteBefore != nil {
		n, e = historyAdd(n, uint64(unsafe.Sizeof(terrainPaletteHistory{}))+8*uint64(len(stroke.paletteBefore)+1))
		if e != nil {
			return 0, e
		}
	}
	if a.d.cursor >= cap(a.d.history) {
		c, e := historyCapacity(cap(a.d.history), a.d.cursor+1)
		if e != nil {
			return 0, e
		}
		w, e = historyMul(uint64(c), uint64(unsafe.Sizeof(historyEntry{})))
		if e != nil {
			return 0, e
		}
		n, e = historyAdd(n, w)
		if e != nil {
			return 0, e
		}
	}
	// 转存inventory也会与maps/切片同时存活，按所有当前记录和新增切片的目录上界预留。
	base := uint64(unsafe.Sizeof(historyInventory{}))
	if e = a.hold(base); e != nil {
		return 0, e
	}
	defer a.release(base)
	v := historyInventory{}
	if e = v.collect(historyStorageView{entries: a.d.history, directory: a.d.history, stroke: stroke}); e != nil {
		return 0, e
	}
	count, e := historyAdd(v.count, 16)
	if e != nil {
		return 0, e
	}
	w, e = historyMul(count, 2*uint64(unsafe.Sizeof(historyRegion{})))
	if e != nil {
		return 0, e
	}
	n, e = historyAdd(n, w)
	if e != nil {
		return 0, e
	}
	for _, b := range []uint64{uint64(unsafe.Sizeof(historyBudgetAttempt{})), uint64(unsafe.Sizeof(historyAppendPlan{})), 2 * base} {
		n, e = historyAdd(n, b)
		if e != nil {
			return 0, e
		}
	}
	return n, nil
}

func historyBrushSettings(b BrushBegin) (uint64, error) {
	var n uint64
	add := func(v uint64) error { var e error; n, e = historyAdd(n, v); return e }
	if b.Composite != nil {
		if e := add(uint64(unsafe.Sizeof(*b.Composite))); e != nil {
			return 0, e
		}
		if b.Composite.Structure.CliffID != nil {
			if e := add(4); e != nil {
				return 0, e
			}
		}
		if b.Composite.Structure.Operation != nil {
			if e := add(uint64(unsafe.Sizeof(CliffOperation(0)))); e != nil {
				return 0, e
			}
		}
		if b.Composite.Material.GroundID != nil {
			if e := add(4); e != nil {
				return 0, e
			}
		}
		if b.Composite.Material.Variation != nil {
			if e := add(4); e != nil {
				return 0, e
			}
		}
		if b.Composite.Height != nil {
			if e := add(uint64(unsafe.Sizeof(*b.Composite.Height))); e != nil {
				return 0, e
			}
		}
	}
	if b.Composite != nil && b.MaterialGrant != nil {
		if e := add(uint64(unsafe.Sizeof(*b.MaterialGrant))); e != nil {
			return 0, e
		}
	}
	if b.Texture != nil {
		if e := add(uint64(unsafe.Sizeof(*b.Texture))); e != nil {
			return 0, e
		}
	}
	if b.Cliff != nil {
		if e := add(uint64(unsafe.Sizeof(*b.Cliff))); e != nil {
			return 0, e
		}
	}
	if b.Water != nil {
		if e := add(uint64(unsafe.Sizeof(*b.Water))); e != nil {
			return 0, e
		}
	}
	if b.Ramp != nil {
		if e := add(uint64(unsafe.Sizeof(*b.Ramp))); e != nil {
			return 0, e
		}
		if m := b.Ramp.Material; m != nil {
			if e := add(uint64(unsafe.Sizeof(*m))); e != nil {
				return 0, e
			}
			if m.GroundID != nil {
				if e := add(uint64(unsafe.Sizeof(*m.GroundID))); e != nil {
					return 0, e
				}
			}
			if m.Variation != nil {
				if e := add(uint64(unsafe.Sizeof(*m.Variation))); e != nil {
					return 0, e
				}
			}
		}
	}
	return n, nil
}
func (a *historyBudgetAttempt) prepareStroke(s *brushSession, points []TerrainPointChange, native *NativePointDelta, count int, p *TerrainPlan, changed bool, follow []PlacementChange) (*brushSession, error) {
	if e := a.hold(uint64(unsafe.Sizeof(brushSession{}))); e != nil {
		return nil, e
	}
	next := *s
	if p != nil && p.composite != nil {
		upper := len(s.compositeProof) + len(p.composite.points)
		bytes, e := historyMul(uint64(upper), uint64(compositeProofBytes))
		if e != nil {
			return nil, e
		}
		if e = a.hold(bytes); e != nil {
			return nil, e
		}
		next.compositeProof = make([]TerrainCompositeReplayPoint, len(s.compositeProof), upper)
		copy(next.compositeProof, s.compositeProof)
		next.compositeProof = mergeCompositeProof(next.compositeProof, p.composite.points)
	}
	pointSlots := uint64(len(s.points))
	for _, c := range points {
		index := c.Y*int(a.d.terrain.Width) + c.X
		if _, ok := s.points[index]; !ok && c.Before != c.After {
			pointSlots++
		}
	}
	nativeCount := len(s.nativeRecords)
	nativeSlots := uint64(nativeCount)
	if (count != 0 || s.begin.Tool == BrushComposite) && native != nil {
		for _, w := range native.writes {
			old, ok := s.nativeRecords[w.TargetSlot]
			if ok {
				if old.Before == w.After || s.begin.Tool == BrushComposite && !compositeNativePayload([]water.NativePointWrite{{Before: old.Before, After: w.After}}) {
					nativeCount--
				}
			} else if w.Before != w.After {
				nativeCount++
				nativeSlots++
			}
		}
	}
	next.historyPointSlots = max(s.historyPointSlots, pointSlots)
	next.historyNativeSlots = max(s.historyNativeSlots, nativeSlots)
	oldPoints := max(s.historyPointSlots, uint64(len(s.points)))
	oldNative := max(s.historyNativeSlots, uint64(len(s.nativeRecords)))
	x, e := historyMul(next.historyPointSlots-oldPoints, 64)
	if e != nil {
		return nil, e
	}
	y, e := historyMul(next.historyNativeSlots-oldNative, uint64(nativeHistoryRecordBytes)+48)
	if e != nil {
		return nil, e
	}
	x, e = historyAdd(x, y)
	if e != nil {
		return nil, e
	}
	followCount, followAdded := s.groundFollowCount(follow)
	next.historyFollowSlots = max(s.historyFollowSlots, uint64(len(s.follow))+followAdded)
	y, e = historyMul(next.historyFollowSlots-max(s.historyFollowSlots, uint64(len(s.follow))), groundFollowSlotBytes)
	if e != nil {
		return nil, e
	}
	x, e = historyAdd(x, y)
	if e != nil {
		return nil, e
	}
	if e = a.hold(x); e != nil {
		return nil, e
	}
	if t := a.d.specialPending; t != nil {
		g, e := historyNewGroup(a)
		if e != nil {
			return nil, e
		}
		length := 1
		if s.specialBuffered != nil {
			length += len(s.specialBuffered.actions)
		}
		n, e := historyMul(uint64(length), uint64(unsafe.Sizeof(specialHistoryAction{})))
		if e != nil {
			return nil, e
		}
		if e = a.hold(n); e != nil {
			return nil, e
		}
		g.actions = make([]specialHistoryAction, length)
		if s.specialBuffered != nil {
			copy(g.actions, s.specialBuffered.actions)
		}
		g.actions[length-1] = specialHistoryAction{child: t.group}
		next.specialBuffered = g
		if t.structural || s.special != nil {
			next.special = g
		}
	}
	if p != nil && len(p.cliffPalette.Appended) > 0 {
		next.begin.CliffPrefix = nil
	}
	// 纹理自动追加：首个追加stamp固定笔画前表头，EndBrush据此封存表历史，Undo恢复原表。
	if p != nil && s.begin.Tool == BrushTexture && len(p.palette.Appended) > 0 && next.paletteBefore == nil {
		if e := a.hold(4 * uint64(len(a.d.terrain.GroundIDs))); e != nil {
			return nil, e
		}
		next.paletteBefore = make([][4]byte, len(a.d.terrain.GroundIDs))
		copy(next.paletteBefore, a.d.terrain.GroundIDs)
	}
	lease := uint64(unsafe.Sizeof(historyBudgetAttempt{}))
	if count != 0 || next.special != nil || s.begin.Tool == BrushComposite && nativeCount != 0 || followCount != 0 || next.paletteBefore != nil {
		lease, e = a.endLease(count, nativeCount, followCount, &next)
		if e != nil {
			return nil, e
		}
	}
	if lease > s.endHistoryCredit {
		if e = a.hold(lease - s.endHistoryCredit); e != nil {
			return nil, e
		}
	}
	next.endHistoryCredit = lease
	entries := a.d.history
	t := a.d.specialPending
	if !s.branched && (len(points) != 0 || len(follow) != 0 || s.begin.Tool == BrushComposite && native != nil && len(native.writes) != 0 || t != nil && (t.structural || s.special != nil) && changed || next.paletteBefore != nil) {
		entries = entries[:a.d.cursor]
	}
	if e = a.project(historyStorageView{entries: entries, directory: a.d.history, stroke: &next, lease: lease}, p, changed); e != nil {
		return nil, e
	}
	return &next, nil
}
