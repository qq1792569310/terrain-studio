package editdoc

import (
	"math"
	"slices"
)

// 历史字节仅供状态展示，不参与作者准入或裁剪。
func historyAdd(a, b uint64) (uint64, error) {
	if b > math.MaxUint64-a {
		return 0, ErrInvalidEdit
	}
	return a + b, nil
}
func historyMul(a, b uint64) (uint64, error) {
	if b != 0 && a > math.MaxUint64/b {
		return 0, ErrInvalidEdit
	}
	return a * b, nil
}
func historyCapacity(old, need int) (int, error) {
	if old < 0 || need < 0 {
		return 0, ErrInvalidEdit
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

type historyAppendPlan struct {
	directory []historyEntry
	entry     historyEntry
	reuse     bool
}

func (d *Document) appendHistoryPlan(entry historyEntry) (historyAppendPlan, error) {
	p := historyAppendPlan{directory: d.history, entry: entry, reuse: d.cursor < cap(d.history)}
	if p.reuse {
		return p, nil
	}
	capacity, err := historyCapacity(cap(d.history), d.cursor+1)
	if err != nil {
		return p, err
	}
	p.directory = make([]historyEntry, d.cursor+1, capacity)
	copy(p.directory, d.history[:d.cursor])
	p.directory[d.cursor] = entry
	return p, nil
}
func (p historyAppendPlan) install(d *Document) {
	if p.reuse {
		d.history = append(d.history, p.entry)
	} else {
		d.history = p.directory
	}
}
func historyNewGroup() (*specialHistoryGroup, error) { return &specialHistoryGroup{}, nil }
func historyAppendAction(g *specialHistoryGroup, x specialHistoryAction) error {
	g.actions = append(g.actions, x)
	return nil
}
func checkedSpecialHistoryBytes(g *specialHistoryGroup) (uint64, error) {
	return specialHistoryBytes(g), nil
}
func historyQuotaCost(points, handles, updated, events, native int) (int64, error) {
	n := historyEntryBaseCost
	for i, count := range [5]int{points, handles, updated, events, native} {
		n += int64(count) * [5]int64{32, 160, 256, 16, nativeHistoryRecordBytes}[i]
	}
	return n, nil
}

// 只复制本stamp要替换的历史目录；活动点和跟随map仍在无错提交段更新。
func (d *Document) prepareStrokeHistory(s *brushSession, p *TerrainPlan) (*brushSession, error) {
	next := *s
	if p != nil && p.composite != nil {
		next.compositeProof = make([]TerrainCompositeReplayPoint, len(s.compositeProof), len(s.compositeProof)+len(p.composite.points))
		copy(next.compositeProof, s.compositeProof)
		next.compositeProof = mergeCompositeProof(next.compositeProof, p.composite.points)
	}
	if t := d.specialPending; t != nil {
		length := 1
		if s.specialBuffered != nil {
			length += len(s.specialBuffered.actions)
		}
		g := &specialHistoryGroup{actions: make([]specialHistoryAction, length)}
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
	if p != nil && s.begin.Tool == BrushTexture && len(p.palette.Appended) > 0 && next.paletteBefore == nil {
		next.paletteBefore = slices.Clone(d.terrain.GroundIDs)
	}
	return &next, nil
}

// 过渡统计供地形报价调用侧迁移；不持有政策、租约或准入回调。
type HistoryBudgetSnapshot struct {
	DocID    string
	Revision uint64
	Costs    TerrainBudgetCosts
}

func (d *Document) ReadHistoryBudgetSnapshot(docID string) (HistoryBudgetSnapshot, error) {
	if d.dead.Load() {
		return HistoryBudgetSnapshot{}, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if docID != d.id {
		return HistoryBudgetSnapshot{}, ErrRevisionConflict
	}
	return HistoryBudgetSnapshot{DocID: d.id, Revision: d.revision, Costs: d.terrainBudgetCosts()}, nil
}
