package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type historyEntry struct {
	metadata       *staticHistory
	composite      *compositeHistorySeal
	special        *specialHistoryGroup
	native         []water.NativePointWrite
	waterOrigin    TerrainWaterOrigin
	added, removed []Handle
	points         []TerrainPointChange
	updated        []PlacementChange
	events         []PlacementEvent
	cost           int64
	terrainSource  TerrainHistorySource
	global         bool
	palette        *terrainPaletteHistory
	shadow         []ShadowCell
}

const nativeHistoryRecordBytes = int64(unsafe.Sizeof(water.NativePointWrite{}))

const historyEntryBaseCost = int64(unsafe.Sizeof(historyEntry{}))

type commandMemo struct {
	fingerprint      [32]byte
	base, next       uint64
	noop             bool
	stroke           string
	nextSequence     uint64
	ended, cancelled bool
}

func requestFingerprint(meta Meta, kind byte, edit Edit) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte{kind})
	var buffer [8]byte
	put := func(value uint64) {
		binary.LittleEndian.PutUint64(buffer[:], value)
		_, _ = h.Write(buffer[:])
	}
	put(meta.ExpectedRevision)
	put(uint64(len(edit.Add)))
	for _, p := range edit.Add {
		_, _ = h.Write(p.TypeID[:])
		put(uint64(uint32(p.Variation)))
		for _, value := range p.Position {
			put(uint64(math.Float32bits(value)))
		}
		put(uint64(math.Float32bits(p.Angle)))
		for _, value := range p.Scale {
			put(uint64(math.Float32bits(value)))
		}
		// 两元Position与Z=0三元的语义不同，并入Flags字的空闲位；三元请求指纹不变。
		flags := uint64(p.Flags)
		if p.OmitZ {
			flags |= 1 << 8
		}
		put(flags)
		put(uint64(p.Life))
	}
	put(uint64(len(edit.Remove)))
	for _, handle := range edit.Remove {
		put(uint64(handle.Slot))
		put(uint64(handle.Generation))
	}
	put(uint64(len(edit.Update)))
	for _, p := range edit.Update {
		put(uint64(p.Handle.Slot))
		put(uint64(p.Handle.Generation))
		for _, v := range p.Position {
			put(uint64(math.Float32bits(v)))
		}
		put(uint64(math.Float32bits(p.Angle)))
		for _, v := range p.Scale {
			put(uint64(math.Float32bits(v)))
		}
		angle := uint64(0)
		if p.SetAngle {
			angle = 1
		}
		if p.OmitZ {
			angle |= 2
		}
		put(angle)
		if p.Variation != nil {
			put(1)
			put(uint64(uint32(*p.Variation)))
		} else {
			put(0)
		}
		if p.Flags != nil {
			put(1)
			put(uint64(*p.Flags))
		} else {
			put(0)
		}
	}
	put(uint64(len(edit.Height)))
	for _, p := range edit.Height {
		for _, value := range p.Rect {
			put(uint64(int64(value)))
		}
		put(uint64(uint32(p.DeltaRaw)))
	}
	var out [32]byte
	writeStaticFingerprint(h, edit)
	copy(out[:], h.Sum(nil))
	return out
}

func (d *Document) begin(meta Meta, kind byte, edit Edit) (ChangeSet, [32]byte, bool, error) {
	return d.beginFingerprint(meta, requestFingerprint(meta, kind, edit))
}

func (d *Document) beginFingerprint(meta Meta, fingerprint [32]byte) (ChangeSet, [32]byte, bool, error) {
	var empty [32]byte
	if meta.CommandID == "" || len(meta.CommandID) > 128 {
		return ChangeSet{}, empty, false, fmt.Errorf("%w：命令标识需为1..128字节", ErrInvalidEdit)
	}
	if old, exists := d.memos[meta.CommandID]; exists {
		if old.fingerprint != fingerprint {
			return ChangeSet{}, empty, false, ErrCommandConflict
		}
		return ChangeSet{DocID: d.id, CommandID: meta.CommandID, BaseRevision: old.base, Revision: old.next, Replayed: true, Noop: old.noop}, fingerprint, true, nil
	}
	if meta.ExpectedRevision != d.revision {
		return ChangeSet{}, empty, false, fmt.Errorf("%w：预期%d，实际%d", ErrRevisionConflict, meta.ExpectedRevision, d.revision)
	}
	return ChangeSet{DocID: d.id, CommandID: meta.CommandID, BaseRevision: d.revision, Revision: d.revision}, fingerprint, false, nil
}

func (d *Document) remember(result ChangeSet, fingerprint [32]byte) {
	if len(d.memoOrder) == commandMemoLimit {
		delete(d.memos, d.memoOrder[d.memoHead])
		d.memoOrder[d.memoHead] = result.CommandID
		d.memoHead = (d.memoHead + 1) % commandMemoLimit
	} else {
		d.memoOrder = append(d.memoOrder, result.CommandID)
	}
	d.memos[result.CommandID] = commandMemo{fingerprint: fingerprint, base: result.BaseRevision, next: result.Revision, noop: result.Noop}
}

func (d *Document) lockWrite() error {
	if d.dead.Load() {
		return ErrClosed
	}
	if !d.opMu.TryLock() {
		return ErrBusy
	}
	if d.dead.Load() {
		d.opMu.Unlock()
		return ErrClosed
	}
	d.mu.Lock()
	return nil
}

func (d *Document) unlockWrite() {
	d.mu.Unlock()
	d.opMu.Unlock()
}

func (d *Document) Apply(meta Meta, edit Edit) (ChangeSet, error) {
	if err := d.lockWrite(); err != nil {
		return ChangeSet{}, err
	}
	defer d.unlockWrite()
	d.resetNativeCandidate()
	defer func() { d.resetNativeCandidate(); d.specialPending = nil; d.pendingStatic = nil }()
	result, fingerprint, replayed, err := d.begin(meta, 'a', edit)
	if err != nil || replayed {
		return result, err
	}
	if d.stroke != nil {
		return ChangeSet{}, ErrStrokeActive
	}
	hb, err := d.beginHistoryBudget(meta, HistoryBudgetApply, "", 0)
	if err != nil {
		return ChangeSet{}, err
	}
	defer hb.close()
	metadata, err := d.planStatic(edit, hb)
	if err != nil {
		return ChangeSet{}, err
	}
	d.pendingStatic = metadata
	// 先规划高度：本事务新增/变换对象的地面Z取高度变化之后的地面。
	points, err := d.planHeights(edit.Height)
	if err != nil {
		return ChangeSet{}, err
	}
	if delta, e := d.nativeDelta(points); e != nil {
		return ChangeSet{}, e
	} else if delta != nil {
		d.pendingNative = delta.after
	}
	// 绑定Native时地面Z只能经本事务之后的Native视图取值，故先求Native再规划对象。
	placements, err := d.planPlacements(edit, points, d.pendingNative)
	if err != nil {
		return ChangeSet{}, err
	}
	dirty := d.dirtyChunks(points)
	authorChanged := len(placements.added)+len(placements.removed)+len(placements.updated)+len(points) != 0 || metadata.changed()
	terrain, err := d.planTerrain(meta, points, authorChanged, nil, 0)
	if err != nil {
		return ChangeSet{}, err
	}
	if !authorChanged {
		if err := hb.projectUnchanged(nil); err != nil {
			return ChangeSet{}, err
		}
		if err := d.checkPoliciesTerrain(points, dirty, placements.added, placements.removed, placements.updated, terrain); err != nil {
			return ChangeSet{}, err
		}
		if err := hb.admitFinal(); err != nil {
			return ChangeSet{}, err
		}
		hb.commit()
		result.Noop = true
		d.remember(result, fingerprint)
		return result, nil
	}
	result.PlacementEvents = placementEvents(placements.added, placements.removed, placements.updated)
	pathing, err := d.planPathingMode(points, placements.added, placements.removed, placements.updated, result.PlacementEvents, nil, len(points) != 0)
	if err != nil {
		return ChangeSet{}, err
	}
	if err := d.bindTerrainPathing(terrain, pathing, nil); err != nil {
		return ChangeSet{}, err
	}
	// 普通DOO的Z跟随并入同一历史项；不进入寻路事件，Z变化不重挂footprint。
	follow, err := d.planGroundFollow(points, d.pendingNative, &placements)
	if err != nil {
		return ChangeSet{}, err
	}
	placements.updated = append(placements.updated, follow...)
	if d.revision == math.MaxUint64 {
		return ChangeSet{}, fmt.Errorf("%w：文档版本耗尽", ErrInvalidEdit)
	}
	native, err := d.nativeDelta(points)
	if err != nil {
		return ChangeSet{}, err
	}
	if n, e := historyMul(uint64(cap(points)), uint64(unsafe.Sizeof(TerrainPointChange{}))); e != nil {
		return ChangeSet{}, e
	} else if e = hb.hold(n); e != nil {
		return ChangeSet{}, e
	}
	updated, err := historyClone(hb, placements.updated)
	if err != nil {
		return ChangeSet{}, err
	}
	events, err := historyClone(hb, result.PlacementEvents)
	if err != nil {
		return ChangeSet{}, err
	}
	quota, err := historyQuotaCost(len(points), len(placements.added)+len(placements.removed), len(placements.updated), len(result.PlacementEvents), 0)
	if err != nil {
		return ChangeSet{}, err
	}
	entry := historyEntry{points: points, updated: updated, events: events, cost: quota}
	if metadata.changed() {
		entry.metadata = metadata.history
		cost, err := staticHistoryCost(entry.metadata)
		if err != nil || cost > uint64(math.MaxInt64-entry.cost) {
			return ChangeSet{}, ErrHistoryBudget
		}
		entry.cost += int64(cost)
	}
	if native != nil {
		entry.native, err = historyClone(hb, native.writes)
		if err != nil {
			return ChangeSet{}, err
		}
		baseCost, e := historyQuotaCost(len(points), len(placements.added)+len(placements.removed), len(placements.updated), len(result.PlacementEvents), len(entry.native))
		if e != nil {
			return ChangeSet{}, e
		}
		entry.cost += baseCost - quota
	}
	if len(points) != 0 {
		entry.terrainSource = TerrainHistoryRawHeight
	}
	retained := d.historyUsed
	for _, old := range d.history[d.cursor:] {
		retained -= old.cost
	}
	if entry.cost > d.historyLimit-retained {
		return ChangeSet{}, ErrHistoryBudget
	}
	if n, e := historyMul(uint64(len(placements.added)+len(placements.removed)), uint64(unsafe.Sizeof(Handle{}))); e != nil {
		return ChangeSet{}, e
	} else if e = hb.hold(n); e != nil {
		return ChangeSet{}, e
	}
	entry.added = make([]Handle, len(placements.added))
	for i, p := range placements.added {
		entry.added[i] = p.Handle
	}
	entry.removed = make([]Handle, len(placements.removed))
	for i, p := range placements.removed {
		entry.removed[i] = p.Handle
	}
	historyPlan, err := hb.appendPlan(entry)
	if err != nil {
		return ChangeSet{}, err
	}
	if err = hb.project(historyPlan.view(d), terrain, true); err != nil {
		return ChangeSet{}, err
	}
	if err = d.checkPoliciesTerrain(points, dirty, placements.added, placements.removed, placements.updated, terrain); err != nil {
		return ChangeSet{}, err
	}
	if err = hb.admitFinal(); err != nil {
		return ChangeSet{}, err
	}
	// 从这里起没有可失败步骤；先占用计划中的空槽，再释放被新分支截断的历史。
	result.PlacementEvents = groundFollowEvents(result.PlacementEvents, follow)
	d.installPlacements(placements)
	metadata.install()
	d.dropRedo()
	d.retainHistory(entry)
	d.applyPlacementEvents(result.PlacementEvents, placements.updated)
	for _, change := range points {
		d.setPoint(change)
	}
	d.installPathing(pathing)
	d.installTerrain(terrain)
	if native != nil {
		d.nativePoints = native.after
		result.Native = native
	}
	historyPlan.install(d)
	d.cursor++
	d.historyUsed += entry.cost
	d.revision++
	hb.commit()
	result.Revision = d.revision
	if metadata != nil {
		result.MetadataChanges, result.Units = metadata.mask, unitChanges(metadata)
	}
	result.Added = placements.added
	result.Removed = placements.removed
	result.Points = append([]TerrainPointChange(nil), points...)
	result.Updated = placements.updated
	result.DirtyChunks = dirty
	result.Terrain = terrain
	if pathing != nil {
		result.Pathing = pathing.changes()
	}
	d.remember(result, fingerprint)
	d.publishState()
	return result, nil
}

func (d *Document) retainHistory(entry historyEntry) {
	retainStaticHistory(&d.regions, staticRegionChanges(entry.metadata), true)
	retainStaticHistory(&d.cameras, staticCameraChanges(entry.metadata), true)
	retainStaticHistory(&d.units.table, staticUnitChanges(entry.metadata), true)
	for _, handles := range [][]Handle{entry.added, entry.removed} {
		for _, handle := range handles {
			slot, _ := d.slot(handle)
			slot.historyRef++
		}
	}
	for _, change := range entry.updated {
		slot, _ := d.slot(change.Before.Handle)
		slot.historyRef++
	}
}

func (d *Document) dropRedo() {
	for _, entry := range d.history[d.cursor:] {
		retainStaticHistory(&d.regions, staticRegionChanges(entry.metadata), false)
		retainStaticHistory(&d.cameras, staticCameraChanges(entry.metadata), false)
		retainStaticHistory(&d.units.table, staticUnitChanges(entry.metadata), false)
		d.historyUsed -= entry.cost
		for _, handles := range [][]Handle{entry.added, entry.removed} {
			for _, handle := range handles {
				slot, _ := d.slot(handle)
				slot.historyRef--
				if slot.historyRef == 0 && !slot.alive && handle.Generation < math.MaxUint32 {
					d.free = append(d.free, handle.Slot)
				}
			}
		}
		for _, change := range entry.updated {
			slot, _ := d.slot(change.Before.Handle)
			slot.historyRef--
			if slot.historyRef == 0 && !slot.alive && change.Before.Handle.Generation < math.MaxUint32 {
				d.free = append(d.free, change.Before.Handle.Slot)
			}
		}
	}
	clear(d.history[d.cursor:])
	d.history = d.history[:d.cursor]
}

func (d *Document) Undo(meta Meta) (ChangeSet, error) { return d.moveHistory(meta, false) }
func (d *Document) Redo(meta Meta) (ChangeSet, error) { return d.moveHistory(meta, true) }

func (d *Document) moveHistory(meta Meta, redo bool) (ChangeSet, error) {
	if err := d.lockWrite(); err != nil {
		return ChangeSet{}, err
	}
	defer d.unlockWrite()
	d.resetNativeCandidate()
	defer func() { d.resetNativeCandidate(); d.specialPending = nil; d.pendingStatic = nil }()
	kind := byte('u')
	if redo {
		kind = 'r'
	}
	result, fingerprint, replayed, err := d.begin(meta, kind, Edit{})
	if err != nil || replayed {
		return result, err
	}
	if d.stroke != nil {
		return ChangeSet{}, ErrStrokeActive
	}
	mutation := HistoryBudgetUndo
	if redo {
		mutation = HistoryBudgetRedo
	}
	hb, err := d.beginHistoryBudget(meta, mutation, "", 0)
	if err != nil {
		return ChangeSet{}, err
	}
	defer hb.close()
	if (!redo && d.cursor == 0) || (redo && d.cursor == len(d.history)) {
		if err = hb.projectUnchanged(nil); err != nil {
			return ChangeSet{}, err
		}
		if err = hb.admitFinal(); err != nil {
			return ChangeSet{}, err
		}
		hb.commit()
		result.Noop = true
		d.remember(result, fingerprint)
		return result, nil
	}
	if d.revision == math.MaxUint64 {
		return ChangeSet{}, fmt.Errorf("%w：文档版本耗尽", ErrInvalidEdit)
	}
	index := d.cursor
	if !redo {
		index--
	}
	entry := d.history[index]
	metadata, err := d.replayStatic(entry.metadata, redo, hb)
	if err != nil {
		return ChangeSet{}, err
	}
	d.pendingStatic = metadata
	if entry.composite != nil {
		d.compositeReplay = entry.composite
	}
	var specialWork *cliff.TopologyWork
	if entry.special != nil {
		growth := specialHistoryGrowth(entry.special, redo)
		if growth > uint64(^uint32(0)-d.currentSpecial().Info().RuntimeCount) {
			return ChangeSet{}, ErrHistoryBudget
		}
		t, e := d.beginSpecialCandidate(d.currentSpecial().Info().RuntimeCount + uint32(growth))
		if e != nil {
			return ChangeSet{}, e
		}
		t.history = true
		a := d.newCliffAuthor(nil, 0, d.nativePoints)
		a.p.before = d.nativePoints
		if e = d.replaySpecial(entry.special, redo, a); e != nil {
			return ChangeSet{}, e
		}
		result.Points = a.p.changes()
		if a.p.err != nil {
			return ChangeSet{}, a.p.err
		}
		w := a.work()
		w.History = true
		specialWork = &w
	}
	if entry.special == nil {
		n, e := historyMul(uint64(len(entry.native)), uint64(nativeHistoryRecordBytes))
		if e != nil {
			return ChangeSet{}, e
		}
		if e = hb.hold(n); e != nil {
			return ChangeSet{}, e
		}
		if e := func() error {
			if entry.composite != nil {
				return d.prepareCompositeNativeHistory(entry, redo)
			}
			return d.prepareNativeHistory(entry, redo)
		}(); e != nil {
			return ChangeSet{}, e
		}
		hb.release(n)
	}
	result.PlacementEvents = append([]PlacementEvent(nil), entry.events...)
	if !redo {
		for i, j := 0, len(result.PlacementEvents)-1; i < j; i, j = i+1, j-1 {
			result.PlacementEvents[i], result.PlacementEvents[j] = result.PlacementEvents[j], result.PlacementEvents[i]
		}
		for i := range result.PlacementEvents {
			switch result.PlacementEvents[i].Kind {
			case PlacementEventAdd:
				result.PlacementEvents[i].Kind = PlacementEventRemove
			case PlacementEventRemove:
				result.PlacementEvents[i].Kind = PlacementEventAdd
			}
		}
	}
	added, removed := entry.added, entry.removed
	if !redo {
		added, removed = removed, added
	}
	for _, handle := range added {
		slot, ok := d.slot(handle)
		if !ok || slot.alive {
			return ChangeSet{}, fmt.Errorf("%w：历史对象状态不匹配", ErrInvalidEdit)
		}
		result.Added = append(result.Added, slot.placement)
	}
	for _, handle := range removed {
		slot, ok := d.slot(handle)
		if !ok || !slot.alive {
			return ChangeSet{}, fmt.Errorf("%w：历史对象状态不匹配", ErrInvalidEdit)
		}
		result.Removed = append(result.Removed, slot.placement)
	}
	for _, change := range entry.updated {
		if !redo {
			change.Before, change.After = change.After, change.Before
		}
		slot, ok := d.slot(change.Before.Handle)
		if !ok || !slot.alive || !sameRuntimePlacement(slot.placement, change.Before) {
			return ChangeSet{}, fmt.Errorf("%w：历史对象变换状态不匹配", ErrInvalidEdit)
		}
		result.Updated = append(result.Updated, change)
	}
	for _, change := range entry.points {
		if entry.special != nil {
			break
		}
		if !redo {
			change.Before, change.After = change.After, change.Before
		}
		old, e := d.pointKnown(change.Y*int(d.terrain.Width) + change.X)
		if e != nil {
			return ChangeSet{}, e
		}
		if old != change.Before {
			return ChangeSet{}, fmt.Errorf("%w：历史高度状态不匹配", ErrInvalidEdit)
		}
		result.Points = append(result.Points, change)
	}
	result.DirtyChunks = d.dirtyChunks(result.Points)
	work := d.historyTopology(result.Points)
	if specialWork != nil {
		work = specialWork
	}
	if work != nil {
		result.DirtyChunks = d.dirtyWithWork(result.DirtyChunks, *work)
	}
	if work != nil && (entry.waterOrigin == TerrainWaterOriginDeepShallow || entry.waterOrigin == TerrainWaterOriginCliffTail) {
		work.Water = true
	}
	if entry.palette != nil {
		defer func() { d.pendingCliff = TerrainCliffPaletteDelta{} }()
		if work, err = d.paletteHistoryWork(entry.palette, redo, result.Points); err != nil {
			return ChangeSet{}, err
		}
	}
	changed := true
	if entry.composite != nil {
		work = d.compositeHistoryWork(entry, work)
		delta, e := d.nativeDelta(result.Points)
		if e != nil {
			return ChangeSet{}, e
		}
		changed = len(result.Points) != 0 || delta != nil && compositeNativePayload(delta.writes)
		if t := d.specialPending; t != nil {
			changed = changed || d.effectiveSpecialTailKey(t.beforeCanonical, [32]byte(t.before.AuthorKey())) != d.effectiveSpecialTailKey(t.beforeCanonical || t.structural, [32]byte(t.after.AuthorKey()))
		}
	}
	// terrain.global的历史回放沿用正向递延报价（见terrainAuthorCowUpper）。
	d.terrainGlobal = entry.global
	terrain, err := d.planTerrain(meta, result.Points, changed, work, 0)
	d.terrainGlobal = false
	if err != nil {
		return ChangeSet{}, err
	}
	if terrain != nil {
		// 只借已入栈原作者类别；work.History与净7B都不能证明原操作类型。
		terrain.info.History, terrain.info.HistorySource = true, entry.terrainSource
		if terrain.waterInfo != nil {
			terrain.waterInfo.Origin = entry.waterOrigin
		}
	}
	native, eNative := d.nativeDelta(result.Points)
	if eNative != nil {
		return ChangeSet{}, eNative
	}
	pathing, err := d.planPathingWork(result.Points, result.Added, result.Removed, result.Updated, result.PlacementEvents, work)
	if err != nil {
		return ChangeSet{}, err
	}
	if e := d.bindTerrainPathing(terrain, pathing, work); e != nil {
		return ChangeSet{}, e
	}
	result.PlacementEvents = appendGroundFollowEvents(result.PlacementEvents, result.Updated)
	if entry.composite != nil {
		terrain, err = d.wrapCompositeHistory(meta, entry, redo, terrain)
		if err != nil {
			return ChangeSet{}, err
		}
		changed = terrain.info.AuthorChanged
	}
	if pathing != nil {
		result.Pathing = pathing.changes()
	}
	if err = hb.project(historyStorageView{entries: d.history, directory: d.history}, terrain, changed); err != nil {
		return ChangeSet{}, err
	}
	if err = d.checkPoliciesTerrain(result.Points, result.DirtyChunks, result.Added, result.Removed, result.Updated, terrain); err != nil {
		return ChangeSet{}, err
	}
	if err = hb.admitFinal(); err != nil {
		return ChangeSet{}, err
	}
	d.applyPlacementEvents(result.PlacementEvents, result.Updated)
	metadata.install()
	if metadata != nil {
		result.MetadataChanges, result.Units = metadata.mask, unitChanges(metadata)
	}
	if len(entry.shadow) != 0 {
		result.Shadow = d.setShadowCells(entry.shadow, redo)
	}
	for _, change := range result.Points {
		d.setPoint(change)
	}
	d.installPathing(pathing)
	d.installTerrain(terrain)
	result.Terrain = terrain
	if native != nil {
		d.nativePoints = native.after
		result.Native = native
	}
	if redo {
		d.cursor++
	} else {
		d.cursor--
	}
	if changed {
		d.revision++
	}
	hb.commit()
	result.Revision = d.revision
	result.Noop = !changed
	d.remember(result, fingerprint)
	d.publishState()
	return result, nil
}

// 分组正文保原调用顺序，事件序才是贡献和作者提交的唯一应用顺序。
// 这是V3公开事务设计，不推断KKWE外层多选历史的未证排列。
func placementEvents(added, removed []Placement, updated []PlacementChange) []PlacementEvent {
	var out []PlacementEvent
	for _, p := range removed {
		out = append(out, PlacementEvent{PlacementEventRemove, p.Handle})
	}
	for _, p := range added {
		out = append(out, PlacementEvent{PlacementEventAdd, p.Handle})
	}
	for _, p := range updated {
		out = append(out, PlacementEvent{PlacementEventUpdate, p.After.Handle})
	}
	return out
}
func (d *Document) applyPlacementEvents(events []PlacementEvent, updated []PlacementChange) {
	values := make(map[Handle]Placement, len(updated))
	for _, p := range updated {
		values[p.After.Handle] = p.After
	}
	for _, event := range events {
		switch event.Kind {
		case PlacementEventAdd:
			d.setAlive(event.Handle, true)
		case PlacementEventRemove:
			d.setAlive(event.Handle, false)
		case PlacementEventUpdate:
			d.setPlacement(values[event.Handle])
		}
	}
}
