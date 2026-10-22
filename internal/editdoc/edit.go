package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

type historyEntry struct {
	added, removed []Handle
	heights        []HeightChange
	cost           int64
}

type commandMemo struct {
	fingerprint [32]byte
	base, next  uint64
	noop        bool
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
		put(uint64(p.Flags))
		put(uint64(p.Life))
	}
	put(uint64(len(edit.Remove)))
	for _, handle := range edit.Remove {
		put(uint64(handle.Slot))
		put(uint64(handle.Generation))
	}
	put(uint64(len(edit.Height)))
	for _, p := range edit.Height {
		for _, value := range p.Rect {
			put(uint64(int64(value)))
		}
		put(uint64(uint32(p.DeltaRaw)))
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func (d *Document) begin(meta Meta, kind byte, edit Edit) (ChangeSet, [32]byte, bool, error) {
	var empty [32]byte
	if meta.CommandID == "" || len(meta.CommandID) > 128 {
		return ChangeSet{}, empty, false, fmt.Errorf("%w：命令标识需为1..128字节", ErrInvalidEdit)
	}
	fingerprint := requestFingerprint(meta, kind, edit)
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
	d.memos[result.CommandID] = commandMemo{fingerprint, result.BaseRevision, result.Revision, result.Noop}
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
	result, fingerprint, replayed, err := d.begin(meta, 'a', edit)
	if err != nil || replayed {
		return result, err
	}
	placements, err := d.planPlacements(edit)
	if err != nil {
		return ChangeSet{}, err
	}
	heights, err := d.planHeights(edit.Height)
	if err != nil {
		return ChangeSet{}, err
	}
	if len(placements.added)+len(placements.removed)+len(heights) == 0 {
		result.Noop = true
		d.remember(result, fingerprint)
		return result, nil
	}
	if d.revision == math.MaxUint64 {
		return ChangeSet{}, fmt.Errorf("%w：文档版本耗尽", ErrInvalidEdit)
	}
	entry := historyEntry{heights: heights, cost: 128 + int64(len(heights))*24 + int64(len(placements.added)+len(placements.removed))*160}
	retained := d.historyUsed
	for _, old := range d.history[d.cursor:] {
		retained -= old.cost
	}
	if entry.cost > d.historyLimit-retained {
		return ChangeSet{}, ErrHistoryBudget
	}
	for _, p := range placements.added {
		entry.added = append(entry.added, p.Handle)
	}
	for _, p := range placements.removed {
		entry.removed = append(entry.removed, p.Handle)
	}
	// 从这里起没有可失败步骤；先占用计划中的空槽，再释放被新分支截断的历史。
	d.installPlacements(placements)
	d.dropRedo()
	d.retainHistory(entry)
	for _, p := range placements.removed {
		d.setAlive(p.Handle, false)
	}
	for _, p := range placements.added {
		d.setAlive(p.Handle, true)
	}
	for _, change := range heights {
		d.setHeight(change)
	}
	d.history = append(d.history, entry)
	d.cursor++
	d.historyUsed += entry.cost
	d.revision++
	result.Revision = d.revision
	result.Added = placements.added
	result.Removed = placements.removed
	result.Heights = append([]HeightChange(nil), heights...)
	result.DirtyChunks = d.dirtyChunks(heights)
	d.remember(result, fingerprint)
	d.publishState()
	return result, nil
}

func (d *Document) retainHistory(entry historyEntry) {
	for _, handles := range [][]Handle{entry.added, entry.removed} {
		for _, handle := range handles {
			slot, _ := d.slot(handle)
			slot.historyRef++
		}
	}
}

func (d *Document) dropRedo() {
	for _, entry := range d.history[d.cursor:] {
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
	kind := byte('u')
	if redo {
		kind = 'r'
	}
	result, fingerprint, replayed, err := d.begin(meta, kind, Edit{})
	if err != nil || replayed {
		return result, err
	}
	if (!redo && d.cursor == 0) || (redo && d.cursor == len(d.history)) {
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
	for _, change := range entry.heights {
		if !redo {
			change.Before, change.After = change.After, change.Before
		}
		if w := d.point(change.Y*int(d.terrain.Width) + change.X); uint16(w[0])|uint16(w[1]&0x3f)<<8 != change.Before {
			return ChangeSet{}, fmt.Errorf("%w：历史高度状态不匹配", ErrInvalidEdit)
		}
		result.Heights = append(result.Heights, change)
	}
	for _, p := range result.Removed {
		d.setAlive(p.Handle, false)
	}
	for _, p := range result.Added {
		d.setAlive(p.Handle, true)
	}
	for _, change := range result.Heights {
		d.setHeight(change)
	}
	if redo {
		d.cursor++
	} else {
		d.cursor--
	}
	d.revision++
	result.Revision = d.revision
	result.DirtyChunks = d.dirtyChunks(result.Heights)
	d.remember(result, fingerprint)
	d.publishState()
	return result, nil
}
