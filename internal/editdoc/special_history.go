package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type specialHistoryAction struct {
	add    bool
	record special.RawRecord
	handle special.Handle
	child  *specialHistoryGroup
	writes []water.NativePointWrite
}
type specialHistoryGroup struct{ actions []specialHistoryAction }
type specialTraceEvent struct {
	kind                      byte
	record                    special.RawRecord
	handle                    special.Handle
	before, after             special.Key
	nativeBefore, nativeAfter [32]byte
}
type specialTransaction struct {
	budget                               *historyBudgetAttempt
	before, after                        *special.Definition
	planAfter                            *special.Definition
	planEvents                           []specialTraceEvent
	group                                *specialHistoryGroup
	points                               *specialHistoryGroup
	events                               []specialTraceEvent
	beforeCanonical, structural, history bool
	explicit                             bool
	quote                                SpecialCatalogQuote
	stepCount                            uint32
	writeCount                           uint64
	rampSlots                            map[uint32]uint8
	dirty                                map[cliff.ChunkID]bool
	trace                                [32]byte
}

// registerPointGroup在原调用者注册子组时占位，后续点写仍进入该组。
func (t *specialTransaction) registerPointGroup() error {
	points, e := historyNewGroup(t.budget)
	if e != nil {
		return e
	}
	if e = historyAppendAction(t.budget, t.group, specialHistoryAction{child: points}); e != nil {
		return e
	}
	t.points = points
	return nil
}

func (d *Document) beginSpecialCandidate(maximum uint32) (*specialTransaction, error) {
	if d.specialUniverse == nil {
		return nil, nil
	}
	before := d.currentSpecial()
	if before == nil {
		return nil, ErrUnsupported
	}
	q, e := d.quoteSpecial(maximum)
	if e != nil {
		return nil, e
	}
	group, e := historyNewGroup(d.historyAttempt)
	if e != nil {
		return nil, e
	}
	t := &specialTransaction{budget: d.historyAttempt, before: before, after: before, group: group, beforeCanonical: d.specialCanonical, quote: q, dirty: map[cliff.ChunkID]bool{}}
	if e = t.registerPointGroup(); e != nil {
		return nil, e
	}
	d.specialPending = t
	return t, nil
}
func (d *Document) captureSpecialPoint(w water.NativePointWrite) error {
	t := d.specialPending
	if t == nil || t.points == nil || t.history {
		return nil
	}
	if t.writeCount >= uint64(d.historyLimit)/(uint64(nativeHistoryRecordBytes)+uint64(unsafe.Sizeof(specialHistoryAction{}))) {
		return ErrHistoryBudget
	}
	t.writeCount++
	if (w.Before.Words[3]^w.After.Words[3])&0x02 != 0 {
		t.captureRamp(w)
	}
	if e := t.budget.hold(uint64(nativeHistoryRecordBytes)); e != nil {
		return e
	}
	return historyAppendAction(t.budget, t.points, specialHistoryAction{writes: []water.NativePointWrite{w}})
}
func (t *specialTransaction) sealTrace() {
	h := sha256.New()
	h.Write([]byte("R15/SpecialPrimitiveTrace/1"))
	for _, e := range t.events {
		h.Write([]byte{e.kind})
		h.Write(e.record.TypeID[:])
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(e.record.X)))
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(e.record.Y)))
		h.Write(binary.LittleEndian.AppendUint32(nil, e.handle.Slot))
		h.Write(binary.LittleEndian.AppendUint32(nil, e.handle.Generation))
		h.Write(e.before[:])
		h.Write(e.after[:])
		h.Write(e.nativeBefore[:])
		h.Write(e.nativeAfter[:])
	}
	copy(t.trace[:], h.Sum(nil))
}
func (a *cliffAuthor) specialFlush() (*water.NativePointView, error) {
	v, e := a.p.nativeAfter()
	if e != nil {
		return nil, e
	}
	a.p.native = v
	a.p.records = nil
	return v, nil
}
func (a *cliffAuthor) specialCoverage() error {
	t := a.p.d.specialPending
	v, e := a.specialFlush()
	if e != nil {
		return e
	}
	v, e = v.WithSpecialCoverage(t.after.CoverageRanges(), a.p.d.nativeLimitsFor(v))
	if e != nil {
		return e
	}
	a.p.native = v
	a.p.d.pendingNative = v
	return nil
}
func (a *cliffAuthor) specialDirty(r special.RuntimeInfo) { a.specialTouch(r, true) }
func (a *cliffAuthor) specialTouch(r special.RuntimeInfo, nativeDirty bool) {
	t := a.p.d.specialPending
	w := int(a.p.d.terrain.Width)
	cw := (w + 2) / 4
	for x := int(r.Range.X0); x <= int(r.Range.X1)+1; x++ {
		for y := int(r.Range.Y0); y <= int(r.Range.Y1)+1; y++ {
			a.step('s', y*w+x)
			if a.err != nil {
				return
			}
			if !a.valid(x, y) {
				continue
			}
			if nativeDirty && x <= int(r.Range.X1) && y <= int(r.Range.Y1) {
				c := cliff.ChunkID((y/4)*cw + x/4)
				a.dirty[c] = true
				t.dirty[c] = true
			}
			a.reads[cliff.PointID(y*int(a.p.d.terrain.Width)+x)] = true
			a.pathing[cliff.PointID(y*int(a.p.d.terrain.Width)+x)] = true
		}
	}
}
func (a *cliffAuthor) specialRemove(x, y int32, register bool) (bool, error) {
	t := a.p.d.specialPending
	if t == nil {
		return false, nil
	}
	i, ok := t.after.FirstAtOrigin(x, y)
	if !ok {
		return false, nil
	}
	old, _ := t.after.Runtime(i)
	a.step('D', int(i))
	if a.err != nil {
		return false, a.err
	}
	last, _ := t.after.Runtime(t.after.Info().RuntimeCount - 1)
	before := t.after.Info().Key
	v, e := a.specialFlush()
	if e != nil {
		return false, e
	}
	next, r, h, ok, e := t.after.RemoveOrigin(x, y)
	if e != nil || !ok {
		return ok, e
	}
	t.after = next
	t.structural = true
	a.specialDirty(old)
	a.specialTouch(last, false)
	if register {
		if e = historyAppendAction(t.budget, t.group, specialHistoryAction{record: special.RawRecord{TypeID: r.TypeID, X: r.X, Y: r.Y}, handle: h}); e != nil {
			return false, e
		}
	}
	if e = a.specialCoverage(); e != nil {
		return false, e
	}
	t.events = append(t.events, specialTraceEvent{'D', special.RawRecord{TypeID: r.TypeID, X: r.X, Y: r.Y}, h, before, next.Info().Key, v.Info().Key, a.p.native.Info().Key})
	return true, nil
}
func (a *cliffAuthor) specialAppend(record special.RawRecord, h special.Handle, hot, register bool) (bool, error) {
	d := a.p.d
	t := d.specialPending
	v, e := a.specialFlush()
	if e != nil {
		return false, e
	}
	candidate, admit, e := t.after.Candidate(record, v)
	if e != nil || !admit {
		return admit, e
	}
	var addAt int
	var pointGroup *specialHistoryGroup
	if hot {
		if register {
			addAt = len(t.group.actions)
			if e = historyAppendAction(t.budget, t.group, specialHistoryAction{add: true, record: record, handle: h}); e != nil {
				return false, e
			}
			pointGroup, e = historyNewGroup(t.budget)
			if e != nil {
				return false, e
			}
			if e = historyAppendAction(t.budget, t.group, specialHistoryAction{child: pointGroup}); e != nil {
				return false, e
			}
		}
		origins, e := t.after.ConflictingOrigins(candidate, func(i uint32) (water.NativePointRecord, error) { return a.p.record(int(i)) })
		if e != nil {
			return false, e
		}
		for _, o := range origins {
			if _, e = a.specialRemove(o[0], o[1], register); e != nil {
				return false, e
			}
		}
		oldGroup := t.points
		if register {
			t.points = pointGroup
		}
		r, _ := candidate.Runtime(0)
		w := int(d.terrain.Width)
		cx, cy := int(r.X)+int(r.Width/8), int(r.Y)+int(r.Height/8)
		base := int(a.point(cx, cy)[6] & 15)
		oldPrimary, oldSet := a.primary, a.primarySet
		a.primary = nil
		a.primarySet = map[cliff.ChunkID]bool{}
		e = candidate.VisitFlatten(0, func(x, y int32, delta int32) error {
			a.step('S', int(y)*w+int(x))
			a.p.setStamp(int(y)*w+int(x), 1)
			a.stamps[int(y)*w+int(x)] = 1
			a.primaryAt(int(x), int(y))
			if a.p.err != nil {
				return a.p.err
			}
			if delta < 0 {
				return nil
			}
			minimal := a.p.project(int(y)*w+int(x), [7]byte{0, 0, 0, 0, 0x10, 0, 0xff})
			if a.p.err != nil {
				return a.p.err
			}
			if minimal[4]&0x10 == 0 && int(minimal[6]&15) == base+int(delta) && minimal[6]>>4 != 15 {
				return nil
			}
			q := a.point(int(x), int(y))
			q[4] &^= 0x10
			q[6] = (q[6] & 0xf0) | byte(base+int(delta))&15
			if q[6]>>4 == 15 {
				q[6] &= 15
			}
			a.write(int(x), int(y), q, true)
			return a.err
		})
		if e == nil {
			origin := a.p.project(int(r.Y)*w+int(r.X), [7]byte{0, 0, 0, 0, 0, 0, 0xf0})
			a.layerTail(a.primary, int(origin[6]>>4))
			e = a.err
		}
		a.primary, a.primarySet = oldPrimary, oldSet
		t.points = oldGroup
		if e != nil {
			return false, e
		}
		v, e = a.specialFlush()
		if e != nil {
			return false, e
		}
	}
	before := t.after.Info().Key
	next, ok, e := t.after.AppendAdmitted(record, h, candidate, hot)
	if e != nil || !ok {
		return ok, e
	}
	t.after = next
	t.structural = true
	r, _ := next.Runtime(next.Info().RuntimeCount - 1)
	actual, _ := next.RuntimeHandle(next.Info().RuntimeCount - 1)
	if hot && register {
		t.group.actions[addAt].handle = actual
	}
	a.specialDirty(r)
	if e = a.specialCoverage(); e != nil {
		return false, e
	}
	t.events = append(t.events, specialTraceEvent{'A', record, actual, before, next.Info().Key, v.Info().Key, a.p.native.Info().Key})
	return true, nil
}
func (a *cliffAuthor) clearSpecial() {
	defer a.compositeRole(TerrainCompositeSpecialCleanup)()
	t := a.p.d.specialPending
	if t == nil || a.err != nil {
		return
	}
	origins, e := t.after.InconsistentOrigins(func(i uint32) (water.NativePointRecord, error) { return a.p.record(int(i)) })
	if e != nil {
		a.err = e
		return
	}
	for _, o := range origins {
		if _, e = a.specialRemove(o[0], o[1], true); e != nil {
			a.err = e
			return
		}
	}
}
func (d *Document) replaySpecial(g *specialHistoryGroup, redo bool, a *cliffAuthor) error {
	if g == nil {
		return nil
	}
	one := func(q specialHistoryAction) error {
		if q.child != nil {
			return d.replaySpecial(q.child, redo, a)
		}
		if len(q.writes) > 0 {
			for j := 0; j < len(q.writes); j++ {
				i := j
				if !redo {
					i = len(q.writes) - 1 - j
				}
				w := q.writes[i]
				if !redo {
					w.Before, w.After = w.After, w.Before
				}
				cur, e := a.p.record(int(w.TargetSlot))
				if e != nil {
					return e
				}
				if d.compositeReplay != nil {
					w, e = compositeMaskedReplay(cur, w, d.compositeReplay)
					if e != nil {
						return e
					}
				}
				for n, mask := range [4]uint32{0xffffffff, 0xffffffff, 0x00ffff0f, 0xd6} {
					known := w.Before.KnownMask[n] & mask
					if cur.KnownMask[n]&known != known || (cur.Words[n]^w.Before.Words[n])&known != 0 {
						return fmt.Errorf("%w：special历史点作者前态不符", ErrInvalidEdit)
					}
				}
				w.Before = cur
				if (w.Before.Words[3]^w.After.Words[3])&0x02 != 0 {
					d.specialPending.captureRamp(w)
				}
				w.SourceSlot = w.TargetSlot
				w.DirtyMask = 0x8000
				v, e := a.specialFlush()
				if e != nil {
					return e
				}
				p, e := v.Apply([]water.NativePointWrite{w}, d.nativeLimitsFor(v))
				if e != nil {
					return e
				}
				a.p.native = p.Next
				value, e := p.Next.AuthorPoint(w.TargetSlot)
				if e != nil {
					return e
				}
				if a.p.values == nil {
					a.p.values = map[int][7]byte{}
				}
				a.p.values[int(w.TargetSlot)] = value
				a.pathing[cliff.PointID(w.TargetSlot)] = true
				a.step('U', int(w.TargetSlot))
				x, y := int(w.TargetSlot)%int(d.terrain.Width), int(w.TargetSlot)/int(d.terrain.Width)
				for _, chunk := range a.chunks(x, y, 1) {
					a.dirty[chunk] = true
				}
				if a.err != nil {
					return a.err
				}
			}
			return nil
		}
		add := q.add
		if !redo {
			add = !add
		}
		if add {
			ok, e := a.specialAppend(q.record, q.handle, false, false)
			if e != nil {
				return e
			}
			if !ok {
				return fmt.Errorf("%w：special hot0历史重新准入失败", ErrInvalidEdit)
			}
			return nil
		}
		_, e := a.specialRemove(q.record.X, q.record.Y, false)
		return e
	}
	for j := 0; j < len(g.actions); j++ {
		i := j
		if !redo {
			i = len(g.actions) - 1 - j
		}
		if e := one(g.actions[i]); e != nil {
			return e
		}
	}
	return nil
}

type SpecialTransitionInfo struct {
	DocID, CommandID                                string
	BaseRevision, Revision, BeforeOrder, AfterOrder uint64
	UniverseKey                                     cliff.Key
	BeforeAuthorKey, AfterAuthorKey                 special.Key
	BeforeRuntimeKey, AfterRuntimeKey               special.Key
	BeforeEffectiveTailKey, AfterEffectiveTailKey   [32]byte
	BeforeCatalogKey, AfterCatalogKey               cliff.Key
	BeforeNativeKey, AfterNativeKey                 [32]byte
	TraceKey                                        [32]byte
	StepCount, EventCount                           uint32
	AuthorChanged, RuntimeChanged, History          bool
	BeforeCanonical, AfterCanonical                 bool
}
type SpecialTransition struct {
	info          SpecialTransitionInfo
	before, after *special.Definition
	parent        *TerrainPlan
	prefix        *cliff.CliffPrefixTransition
	events        []specialTraceEvent
	rampSlots     map[uint32]uint8
}

func (p *TerrainPlan) SpecialTransition() *SpecialTransition {
	if p == nil {
		return nil
	}
	return p.specialTransition
}
func (t *SpecialTransition) Info() SpecialTransitionInfo {
	if t == nil {
		return SpecialTransitionInfo{}
	}
	return t.info
}
func (t *SpecialTransition) Before() *special.Definition {
	if t == nil {
		return nil
	}
	return t.before
}
func (t *SpecialTransition) After() *special.Definition {
	if t == nil {
		return nil
	}
	return t.after
}
func (t *SpecialTransition) Validate(before *cliff.State, u cliff.Key) error {
	if t == nil || before == nil || t.parent == nil {
		return ErrInvalidEdit
	}
	p := t.parent
	i := t.info
	if p.surface.Next == nil || p.specialTransition != t || p.cliffPalette.Transition != t.prefix || u != i.UniverseKey || before.SpecialRuntime() != t.before || before.TopologyCatalogKey() != i.BeforeCatalogKey || p.surface.Next.SpecialRuntime() != t.after || p.surface.Next.TopologyCatalogKey() != i.AfterCatalogKey || before.NativePoints() == nil || p.nativeBefore == nil || p.nativeAfter == nil || i.BeforeNativeKey != before.NativePoints().Info().Key || i.AfterNativeKey != p.nativeAfter.Info().Key || i.BeforeRuntimeKey != t.before.Info().Key || i.AfterRuntimeKey != t.after.Info().Key || i.BeforeAuthorKey != t.before.AuthorKey() || i.AfterAuthorKey != t.after.AuthorKey() || i.BeforeOrder != p.info.BeforeOrder || i.AfterOrder != p.info.AfterOrder {
		return fmt.Errorf("%w：special完整前驱/最终证明不符", ErrInvalidEdit)
	}
	if e := p.validateSpecialCatalogChain(before, u); e != nil {
		return e
	}
	return p.validateNativeEndpoints()
}

func sameSpecialCliffDelta(a, b TerrainCliffPaletteDelta) bool {
	if a.UniverseKey != b.UniverseKey || a.BeforePaletteKey != b.BeforePaletteKey || a.AfterPaletteKey != b.AfterPaletteKey || a.BeforeCatalogKey != b.BeforeCatalogKey || a.AfterCatalogKey != b.AfterCatalogKey || a.BeforeCount != b.BeforeCount || a.Transition != b.Transition || len(a.AfterCliffIDs) != len(b.AfterCliffIDs) || len(a.Appended) != len(b.Appended) {
		return false
	}
	for i, id := range a.AfterCliffIDs {
		if b.AfterCliffIDs[i] != id {
			return false
		}
	}
	for i, row := range a.Appended {
		if b.Appended[i] != row {
			return false
		}
	}
	return true
}

func (p *TerrainPlan) validateSpecialCatalogLeaf(before *cliff.State, u cliff.Key) error {
	if p == nil || before == nil || p.surface.Next == nil || p.catalogBefore != before.TopologyCatalog() || p.catalogAfter != p.surface.Next.TopologyCatalog() || p.catalogBefore == nil || p.catalogAfter == nil || p.catalogBefore.Info().UniverseKey != u || p.catalogAfter.Info().UniverseKey != u {
		return fmt.Errorf("%w：special目录不是同leaf前后根", ErrInvalidEdit)
	}
	d := p.cliffPalette
	if d.Transition == nil {
		if !sameSpecialCliffDelta(d, TerrainCliffPaletteDelta{}) {
			return fmt.Errorf("%w：Cliff头变化没有真实前缀", ErrInvalidEdit)
		}
	} else {
		i := d.Transition.Info()
		b := p.catalogBefore.Info()
		middle := d.Transition.AfterCatalog()
		if middle == nil || i.UniverseKey != u || d.UniverseKey != [32]byte(u) || i.BeforeCatalogKey != b.Key || i.BeforePaletteKey != b.CliffPaletteKey || i.BeforeCatalogKey != d.BeforeCatalogKey || i.AfterCatalogKey != d.AfterCatalogKey || i.BeforePaletteKey != cliff.Key(d.BeforePaletteKey) || i.AfterPaletteKey != cliff.Key(d.AfterPaletteKey) || i.BeforeCount != d.BeforeCount || uint64(i.AfterCount) != uint64(i.BeforeCount)+1 || uint64(i.AfterCount) != uint64(len(d.AfterCliffIDs)) || i.AfterPaletteKey != TerrainCliffPaletteKey(d.AfterCliffIDs) || middle.Info().Key != i.AfterCatalogKey || middle.Info().CliffPaletteKey != i.AfterPaletteKey || middle.Info().UniverseKey != u || len(d.Appended) != 1 {
			return fmt.Errorf("%w：special组合前缀完整头/目录封口不符", ErrInvalidEdit)
		}
		a := d.Appended[0]
		stored := uint8(i.BeforeCount) & 15
		consumed := stored != 15 && uint64(stored) < uint64(len(d.AfterCliffIDs))
		if a.FullIndex != i.BeforeCount || a.CliffID != d.AfterCliffIDs[len(d.AfterCliffIDs)-1] || a.StoredType != stored || a.HasConsumedType != consumed || a.SourceKey != [32]byte(u) || a.RowKey != i.AfterCatalogKey || consumed && a.ConsumedTypeID != d.AfterCliffIDs[stored] || !consumed && a.ConsumedTypeID != ([4]byte{}) {
			return fmt.Errorf("%w：special组合前缀fullN/byte投影不符", ErrInvalidEdit)
		}
	}
	return p.catalogBefore.ValidateSpecialSuccessor(p.catalogAfter, d.Transition)
}

// 水外层只复核已封的三leaf原链，不把首尾兼容冒作中间前缀证明。
func (p *TerrainPlan) validateSpecialCatalogChain(before *cliff.State, u cliff.Key) error {
	if p.composite != nil {
		if e := p.ValidateCompositeSeal(); e != nil {
			return e
		}
		current := before
		for _, child := range p.stages {
			if child.info.BeforeSurfaceKey != current.Info().Key || child.catalogBefore != current.TopologyCatalog() {
				return ErrInvalidEdit
			}
			if child.specialTransition != nil {
				if e := child.specialTransition.Validate(current, u); e != nil {
					return e
				}
			} else if e := child.validateSpecialCatalogLeaf(current, u); e != nil {
				return e
			}
			current = child.surface.Next
		}
		if current != p.surface.Next || p.catalogBefore != before.TopologyCatalog() || p.catalogAfter != current.TopologyCatalog() {
			return ErrInvalidEdit
		}
		return nil
	}
	if len(p.stages) == 0 {
		return p.validateSpecialCatalogLeaf(before, u)
	}
	if p.info.Kind != TerrainPlanWater || len(p.stages) != 3 || p.waterInfo == nil || p.waterInfo.Origin != TerrainWaterOriginDeepShallow || p.catalogBefore != before.TopologyCatalog() || p.catalogAfter != p.surface.Next.TopologyCatalog() || p.stages[0] == nil || !sameSpecialCliffDelta(p.cliffPalette, p.stages[0].cliffPalette) {
		return fmt.Errorf("%w：special水外层不符原三段/前缀", ErrInvalidEdit)
	}
	copyPlan := *p
	for _, child := range p.stages {
		if child == nil || len(child.stages) != 0 || child.nativeBefore == nil || child.nativeAfter == nil {
			return ErrInvalidEdit
		}
	}
	sealTerrainStages(&copyPlan)
	if copyPlan.info.StagesKey != p.info.StagesKey {
		return fmt.Errorf("%w：special水三段身份不符", ErrInvalidEdit)
	}
	current := before
	for index, child := range p.stages {
		if child.surface.Next == nil || child.info.BeforeSurfaceKey != current.Info().Key || child.info.CatalogKey != current.TopologyCatalogKey() || child.info.BeforeOrder != current.ScheduleInfo().Order || child.info.AfterOrder != child.surface.Next.ScheduleInfo().Order || child.info.AfterOrder <= child.info.BeforeOrder || index > 0 && child.info.AfterOrder != child.info.BeforeOrder+1 || current.NativePoints() == nil || child.nativeBefore.Info().Key != current.NativePoints().Info().Key || index > 0 && !sameSpecialCliffDelta(child.cliffPalette, TerrainCliffPaletteDelta{}) {
			return fmt.Errorf("%w：special水leaf不是连续真实前驱", ErrInvalidEdit)
		}
		if child.specialTransition != nil {
			if e := child.specialTransition.Validate(current, u); e != nil {
				return e
			}
		} else {
			if current.SpecialRuntime() != child.surface.Next.SpecialRuntime() {
				return fmt.Errorf("%w：special水leaf缺实际转移", ErrInvalidEdit)
			}
			if e := child.validateNativeEndpoints(); e != nil {
				return e
			}
			if e := child.validateSpecialCatalogLeaf(current, u); e != nil {
				return e
			}
		}
		current = child.surface.Next
	}
	if current != p.surface.Next {
		return fmt.Errorf("%w：special水最终目录不是末leaf", ErrInvalidEdit)
	}
	return nil
}
func (d *Document) sealSpecialTransition(p *TerrainPlan, before, after *special.Definition, events []specialTraceEvent) error {
	t := d.specialPending
	if p == nil || t == nil || len(events) == 0 {
		return nil
	}
	t.sealTrace()
	i := SpecialTransitionInfo{DocID: p.info.DocID, CommandID: p.info.CommandID, BaseRevision: p.info.BaseRevision, Revision: p.info.Revision, BeforeOrder: p.info.BeforeOrder, AfterOrder: p.info.AfterOrder, UniverseKey: cliff.Key(d.specialUniverse.Info().ResourceUniverseKey), BeforeAuthorKey: before.AuthorKey(), AfterAuthorKey: after.AuthorKey(), BeforeRuntimeKey: before.Info().Key, AfterRuntimeKey: after.Info().Key, BeforeCatalogKey: p.info.CatalogKey, AfterCatalogKey: p.surface.Next.TopologyCatalogKey(), BeforeNativeKey: p.nativeBefore.Info().Key, AfterNativeKey: p.nativeAfter.Info().Key, TraceKey: t.trace, StepCount: t.stepCount, EventCount: uint32(len(events)), AuthorChanged: p.info.AuthorChanged, RuntimeChanged: true, History: t.history, BeforeCanonical: t.beforeCanonical, AfterCanonical: t.beforeCanonical || t.structural}
	i.BeforeEffectiveTailKey = d.effectiveSpecialTailKey(i.BeforeCanonical, [32]byte(before.AuthorKey()))
	i.AfterEffectiveTailKey = d.effectiveSpecialTailKey(i.AfterCanonical, [32]byte(after.AuthorKey()))
	p.specialTransition = &SpecialTransition{info: i, before: before, after: after, parent: p, prefix: p.cliffPalette.Transition, events: append([]specialTraceEvent(nil), events...), rampSlots: t.rampSlots}
	p.info.RuntimeChanged = true
	return nil
}
func (t *SpecialTransition) retainedBytes() uint64 {
	if t == nil {
		return 0
	}
	return uint64(unsafe.Sizeof(*t)) + uint64(cap(t.events))*uint64(unsafe.Sizeof(specialTraceEvent{})) + uint64(len(t.rampSlots))*32
}

// AllowsRampChange不授shadow或水位；历史置位必须来自私有28B回放的实际槽。
func (t *specialTransaction) captureRamp(w water.NativePointWrite) {
	if t.rampSlots == nil {
		t.rampSlots = map[uint32]uint8{}
	}
	direction := uint8(1)
	if w.After.Words[3]&0x02 != 0 {
		direction = 2
	}
	t.rampSlots[w.TargetSlot] |= direction
}
func (t *SpecialTransition) AllowsRampChange(c cliff.PointChange) bool {
	if t == nil || t.parent == nil || (c.Before[4]^c.After[4])&0x10 == 0 || (c.Before[4]^c.After[4])&0x80 != 0 {
		return false
	}
	found := false
	for _, q := range t.parent.changes {
		if q == c {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	direction := uint8(1)
	if c.After[4]&0x10 != 0 {
		direction = 2
	}
	if t.rampSlots[uint32(c.Index)]&direction == 0 {
		return false
	}
	if !t.info.History {
		return direction == 1
	}
	return t.parent.info.History && t.parent.info.HistorySource != TerrainHistoryUnknown
}
func specialHistoryGrowth(g *specialHistoryGroup, redo bool) uint64 {
	if g == nil {
		return 0
	}
	var n uint64
	for _, a := range g.actions {
		if a.child != nil {
			n += specialHistoryGrowth(a.child, redo)
		} else if len(a.writes) == 0 && a.add == redo {
			n++
		}
	}
	return n
}

func (d *Document) specialCandidateCatalog(base *cliff.TopologyCatalog, snapshot cliff.GroundSnapshot) (*cliff.TopologyCatalog, *special.LayerState, error) {
	t := d.specialPending
	after := d.currentSpecial()
	if t != nil && t.planAfter != nil {
		after = t.planAfter
	}
	if t == nil || after == nil {
		return nil, nil, ErrUnsupported
	}
	lim := d.terrainRuntime.limits
	layer, e := special.CompileLayerState(special.LayerInput{Definition: after, Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), Point: func(q uint32) ([7]byte, error) { return snapshot.View.Project(q, [7]byte{0, 0, 0, 0, 0, 0, 15}) }, Limits: special.LayerLimits{MaxValidationPoints: lim.MaxWorkSteps, MaxOwnedBytes: lim.MaxTraceBytes}})
	if e != nil {
		return nil, nil, e
	}
	if base == nil {
		return nil, nil, ErrInvalidEdit
	}
	if matched, e := base.SpecialMatches(after, snapshot.View.Native); e != nil {
		return nil, nil, e
	} else if matched {
		return base, layer, nil
	}
	ids := base.CliffIDs()
	q := t.quote
	if q.BeforeCatalogKey != d.terrainRuntime.catalog.Info().Key || q.CliffPaletteKey != cliff.CliffPaletteKey(ids) {
		var e error
		q, e = d.specialCatalogs.QuoteSpecialCatalog(SpecialCatalogQuoteInput{Before: d.terrainRuntime.catalog, CliffIDs: ids, MaxRuntimeCount: max(after.Info().RuntimeCount, t.quote.MaxRuntimeCount), MaxOwnedBytes: lim.MaxTraceBytes})
		if e != nil {
			return nil, nil, e
		}
	}
	if q.Key == (cliff.Key{}) || q.ResourceUniverseKey != base.Info().UniverseKey || q.WorkspacePeakUpper > lim.MaxTraceBytes || q.MetadataOwnedUpper > lim.MaxTraceBytes-q.WorkspacePeakUpper {
		return nil, nil, ErrHistoryBudget
	}
	if e = d.preflightDocWorkspace(0, q.WorkspacePeakUpper+q.MetadataOwnedUpper); e != nil {
		return nil, nil, e
	}
	c, e := d.specialCatalogs.CompileSpecialCatalog(SpecialCatalogInput{Before: d.terrainRuntime.catalog, Base: base, After: after, Native: snapshot.View.Native, Stamp: snapshot.Stamp, GroundIDs: d.terrainRuntime.surface.GroundIDs(), CliffIDs: ids, Quote: q, Limits: cliff.Limits{MaxOwnedBytes: q.MetadataOwnedUpper, MaxExportBytes: lim.MaxExportBytes}})
	if e != nil {
		return nil, nil, e
	}
	if c == nil || c.Info().UniverseKey != base.Info().UniverseKey || c.MetadataBytes() > q.MetadataOwnedUpper || !base.PrefixCompatible(c) {
		return nil, nil, ErrInvalidEdit
	}
	if len(t.planEvents) == 0 && len(t.events) == 0 {
		ev := specialTraceEvent{kind: 'C', before: after.Info().Key, after: after.Info().Key}
		if t.planAfter != nil {
			t.planEvents = append(t.planEvents, ev)
		} else {
			t.events = append(t.events, ev)
		}
	}
	return c, layer, nil
}

func (d *Document) ApplySpecial(meta Meta, edit SpecialEdit) (ChangeSet, error) {
	if e := d.lockWrite(); e != nil {
		return ChangeSet{}, e
	}
	defer d.unlockWrite()
	f, e := specialFingerprint(meta, edit)
	if e != nil {
		return ChangeSet{}, e
	}
	result, f, replay, e := d.beginFingerprint(meta, f)
	if e != nil || replay {
		return result, e
	}
	if d.stroke != nil {
		return ChangeSet{}, ErrStrokeActive
	}
	if e = validateSpecialEdit(edit); e != nil {
		return ChangeSet{}, e
	}
	if d.specialUniverse == nil || d.terrainRuntime == nil || d.pathing == nil || d.nativePoints == nil || d.brushRules == nil || d.brushRules.Cliff == nil {
		return ChangeSet{}, ErrUnsupported
	}
	hb, e := d.beginHistoryBudget(meta, HistoryBudgetSpecial, "", 0)
	if e != nil {
		return ChangeSet{}, e
	}
	defer hb.close()
	d.resetNativeCandidate()
	defer func() { d.specialPending = nil; d.resetNativeCandidate() }()
	t, e := d.beginSpecialCandidate(d.currentSpecial().Info().RuntimeCount + uint32(len(edit.Steps)))
	if e != nil {
		return ChangeSet{}, e
	}
	t.explicit = true
	// 显式特殊命令没有普通地形点组；每个hot1原语在Add之后注册自己的子组。
	t.group.actions = nil
	t.points = nil
	random, e := d.random.Begin()
	if e != nil {
		return ChangeSet{}, e
	}
	defer random.Abort()
	a := d.newCliffAuthor(random, 0, d.nativePoints)
	d.nativeHeld[0] = d.nativePoints
	d.nativeHeldCount = 1
	a.p.before = d.nativePoints
	t.stepCount = uint32(len(edit.Steps))
	for _, step := range edit.Steps {
		var keep special.Handle
		var target *SpecialPlace
		if step.Remove != nil || step.Reset != nil {
			h := SpecialHandle{}
			if step.Remove != nil {
				h = step.Remove.Handle
			} else {
				h = step.Reset.Handle
			}
			idx, ok := t.after.FindHandle(special.Handle{Slot: h.Slot, Generation: h.Generation})
			if !ok {
				return ChangeSet{}, ErrInvalidEdit
			}
			r, _ := t.after.Runtime(idx)
			first, _ := t.after.FirstAtOrigin(r.X, r.Y)
			if first != idx {
				return ChangeSet{}, ErrSpecialNotFirstAtOrigin
			}
			keep = special.Handle{h.Slot, h.Generation}
			if _, e = a.specialRemove(r.X, r.Y, true); e != nil {
				return ChangeSet{}, e
			}
		}
		if step.Place != nil {
			target = step.Place
		}
		if step.Reset != nil {
			target = &SpecialPlace{TypeID: step.Reset.TargetTypeID, World: step.Reset.World}
		}
		if target != nil {
			v, e := a.specialFlush()
			if e != nil {
				return ChangeSet{}, e
			}
			record, ok, e := d.specialUniverse.PlacementOrigin(special.PlacementInput{TypeID: special.FourCC(target.TypeID), World: target.World, Center: [2]float32{d.terrain.CenterX, d.terrain.CenterY}, Native: v})
			if e != nil {
				return ChangeSet{}, e
			}
			if ok {
				ok, e = a.specialAppend(record, keep, true, true)
				if e != nil {
					return ChangeSet{}, e
				}
			}
			if !ok && step.Reset != nil {
				return ChangeSet{}, ErrSpecialResetTargetRejected
			}
		}
	}
	if a.err != nil {
		return ChangeSet{}, a.err
	}
	points := a.p.changes()
	if a.p.err != nil {
		return ChangeSet{}, a.p.err
	}
	t.sealTrace()
	beforeKey := d.effectiveSpecialTailKey(d.specialCanonical, [32]byte(t.before.AuthorKey()))
	afterKey := d.effectiveSpecialTailKey(d.specialCanonical || t.structural, [32]byte(t.after.AuthorKey()))
	changed := len(points) > 0 || beforeKey != afterKey
	if !t.structural && !changed {
		if e = hb.projectUnchanged(nil); e != nil {
			return ChangeSet{}, e
		}
		if e = hb.admitFinal(); e != nil {
			return ChangeSet{}, e
		}
		hb.commit()
		result.Noop = true
		d.remember(result, f)
		random.Commit()
		return result, nil
	}
	work := a.work()
	work.Water = false
	work.TraceKey = cliff.Key(t.trace)
	plan, e := d.planTerrain(meta, points, changed, &work, random.Draws())
	if e != nil {
		return ChangeSet{}, e
	}
	if plan == nil {
		return ChangeSet{}, ErrUnsupported
	}
	plan.info.Kind = TerrainPlanSpecial
	plan.info.AuthorChanged = changed
	if e = d.sealSpecialTransition(plan, t.before, t.after, t.events); e != nil {
		return ChangeSet{}, e
	}
	if e = d.sealTerrainBudget(plan); e != nil {
		return ChangeSet{}, e
	}
	path, e := d.planPathingWork(points, nil, nil, nil, nil, &work)
	if e != nil {
		return ChangeSet{}, e
	}
	if e = d.bindTerrainPathing(plan, path, &work); e != nil {
		return ChangeSet{}, e
	}
	native, e := d.nativeDelta(points)
	if e != nil {
		return ChangeSet{}, e
	}
	var follow []PlacementChange
	if changed {
		if follow, e = d.planGroundFollow(points, native.After(), nil); e != nil {
			return ChangeSet{}, e
		}
	}
	specialBytes, e := checkedSpecialHistoryBytes(t.group, hb)
	if e != nil || specialBytes > math.MaxInt64 {
		return ChangeSet{}, ErrHistoryBudget
	}
	cost, e := historyQuotaCost(len(points), 0, len(follow), 0, 0)
	if e != nil || specialBytes > uint64(math.MaxInt64-cost) {
		return ChangeSet{}, ErrHistoryBudget
	}
	cost += int64(specialBytes)
	if cost < 0 || cost > d.historyLimit-d.historyUsed {
		return ChangeSet{}, ErrHistoryBudget
	}
	if changed && d.revision == ^uint64(0) {
		return ChangeSet{}, ErrInvalidEdit
	}
	var historyPlan historyAppendPlan
	if changed {
		stored, e := historyClone(hb, points)
		if e != nil {
			return ChangeSet{}, e
		}
		storedFollow, e := historyClone(hb, follow)
		if e != nil {
			return ChangeSet{}, e
		}
		historyPlan, e = hb.appendPlan(historyEntry{points: stored, updated: storedFollow, special: t.group, terrainSource: TerrainHistorySpecial, cost: cost})
		if e != nil {
			return ChangeSet{}, e
		}
		if e = hb.project(historyPlan.view(d), plan, true); e != nil {
			return ChangeSet{}, e
		}
	} else if e = hb.project(historyStorageView{entries: d.history, directory: d.history}, plan, false); e != nil {
		return ChangeSet{}, e
	}
	if e = d.checkPoliciesTerrain(points, d.dirtyWithWork(d.dirtyChunks(points), work), nil, nil, nil, plan); e != nil {
		return ChangeSet{}, e
	}
	if e = hb.admitFinal(); e != nil {
		return ChangeSet{}, e
	}
	if changed {
		d.dropRedo()
		d.retainHistory(historyPlan.entry)
		historyPlan.install(d)
		d.cursor++
		d.historyUsed += cost
		d.revision++
	}
	for _, p := range points {
		d.setPoint(p)
	}
	result.PlacementEvents = groundFollowEvents(nil, follow)
	d.applyPlacementEvents(result.PlacementEvents, follow)
	result.Updated = follow
	d.installPathing(path)
	d.installTerrain(plan)
	d.specialCanonical = d.specialCanonical || t.structural
	if native != nil {
		d.nativePoints = native.after
	}
	hb.commit()
	result.Revision = d.revision
	result.Noop = !changed
	result.Points = points
	result.Native = native
	result.Terrain = plan
	result.DirtyChunks = d.dirtyWithWork(d.dirtyChunks(points), work)
	if path != nil {
		result.Pathing = path.changes()
	}
	d.remember(result, f)
	random.Commit()
	d.publishState()
	return result, nil
}
