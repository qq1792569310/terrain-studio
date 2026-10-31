package editdoc

import (
	"crypto/sha256"
	"fmt"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 原盘页保保护基线，运行记录另持；只能同Doc冷绑定一次，不能经HTTP换根。
func (d *Document) BindNativePoints(docID string, revision uint64, view *water.NativePointView) error {
	if e := d.lockWrite(); e != nil {
		return e
	}
	defer d.unlockWrite()
	if d.id != docID || d.revision != revision || d.nativePoints != nil || d.stroke != nil || view == nil {
		return ErrRevisionConflict
	}
	i := view.Info()
	if i.Width != uint32(d.terrain.Width) || i.Height != uint32(d.terrain.Height) || i.SourceSHA != sha256.Sum256(d.rawTerrain) {
		return ErrInvalidEdit
	}
	if i.OwnedBytes > 512<<20 {
		return ErrHistoryBudget
	}
	d.nativePoints = view
	d.nativeOriginalAuthorKey = view.AuthorKey()
	d.nativeSavedAuthorKey = d.nativeOriginalAuthorKey
	d.publishState()
	return nil
}
func (d *Document) pointKnown(index int) ([7]byte, error) {
	if index < 0 || index >= int(d.terrain.Width)*int(d.terrain.Height) {
		return [7]byte{}, ErrInvalidEdit
	}
	if d.nativePoints != nil {
		return d.nativePoints.AuthorPoint(uint32(index))
	}
	return d.pointValue(index), nil
}

type NativePointDelta struct {
	before, after *water.NativePointView
	writes        []water.NativePointWrite
}

func (p *NativePointDelta) Before() *water.NativePointView {
	if p == nil {
		return nil
	}
	return p.before
}
func (p *NativePointDelta) After() *water.NativePointView {
	if p == nil {
		return nil
	}
	return p.after
}
func (p *NativePointDelta) Validate(before *water.NativePointView) error {
	if p == nil || p.before == nil || p.after == nil || before == nil || before.Info().Key != p.before.Info().Key || p.before.Info().SourceSHA != p.after.Info().SourceSHA || p.before.Info().Width != p.after.Info().Width || p.before.Info().Height != p.after.Info().Height {
		return fmt.Errorf("%w：Native前驱不符", ErrInvalidEdit)
	}
	return nil
}

func (d *Document) nativeDelta(points []TerrainPointChange) (*NativePointDelta, error) {
	if d.pendingNativeErr != nil {
		return nil, d.pendingNativeErr
	}
	if d.pendingNative != nil {
		w, e := d.pendingNative.Changes(d.nativePoints, d.nativeLimits())
		if e != nil {
			return nil, e
		}
		return &NativePointDelta{before: d.nativePoints, after: d.pendingNative, writes: w}, nil
	}
	if d.nativePoints == nil {
		return nil, nil
	}
	base := d.nativePoints
	var writes []water.NativePointWrite
	for _, p := range points {
		slot := uint32(p.Y*int(d.terrain.Width) + p.X)
		before, e := base.AuthorPoint(slot)
		if e != nil {
			return nil, e
		}
		if before != p.Before {
			return nil, ErrInvalidEdit
		}
		r, e := base.Record(slot)
		if e != nil {
			return nil, e
		}
		next, e := base.EncodeAuthor(slot, p.After)
		if e != nil {
			return nil, e
		}
		writes = append(writes, water.NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: r, After: next})
	}
	limits := water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}
	if d.terrainRuntime != nil {
		limits.MaxOwnedBytes = d.terrainRuntime.limits.MaxOwnedBytes
		limits.MaxWorkSteps = d.terrainRuntime.limits.MaxWorkSteps
	}
	n, e := base.Apply(writes, limits)
	if e != nil {
		return nil, e
	}
	return &NativePointDelta{before: base, after: n.Next, writes: writes}, nil
}
func (d *Document) nativeLimits() water.NativePointLimits {
	v := water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}
	if d.terrainRuntime != nil {
		v.MaxOwnedBytes = d.terrainRuntime.limits.MaxOwnedBytes
		v.MaxWorkSteps = d.terrainRuntime.limits.MaxWorkSteps
	}
	return v
}

// 历史只回放已封存的物理记录；不重新选低18目标，不抽随机，也不倒写Created。
func (d *Document) prepareNativeHistory(entry historyEntry, redo bool) error {
	if d.nativePoints == nil || len(entry.native) == 0 {
		return nil
	}
	writes := make([]water.NativePointWrite, len(entry.native))
	for i, w := range entry.native {
		if !redo {
			w.Before, w.After = w.After, w.Before
		}
		current, e := d.nativePoints.Record(w.TargetSlot)
		if e != nil {
			return e
		}
		// 正常维护可更新normal/display/stamp；作者与坐标身份仍须匹配历史前态。
		for word, mask := range [4]uint32{0xffffffff, 0xffffffff, 0x00ffff0f, 0xffff} {
			known := w.Before.KnownMask[word] & mask
			if current.KnownMask[word]&known != known || (current.Words[word]^w.Before.Words[word])&known != 0 {
				return fmt.Errorf("%w：历史Native作者或身份不匹配", ErrInvalidEdit)
			}
		}
		w.Before = current
		writes[i] = w
	}
	p, e := d.nativePoints.Apply(writes, d.nativeLimits())
	if e != nil {
		return e
	}
	d.pendingNative = p.Next
	return nil
}
func (d *Document) resetNativeCandidate() {
	d.pendingNative = nil
	d.pendingNativeErr = nil
	d.nativeHeld = [4]*water.NativePointView{}
	d.nativeHeldCount = 0
	d.nativeCompleted = nil
	d.compositeCapture = nil
	d.compositeReplay = nil
	d.compositeGroundIndex = nil
}
func (d *Document) ReadNativePoints(docID string, revision uint64) (*water.NativePointView, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return nil, ErrClosed
	}
	if d.id != docID || d.revision != revision {
		return nil, ErrRevisionConflict
	}
	return d.nativePoints, nil
}

// 作者三段同时保活的旧根先从Apply候选额度扣除，不能只报最后一个根。
func (d *Document) nativeLimitsFor(base *water.NativePointView) water.NativePointLimits {
	l := d.nativeLimits()
	if base == nil || d.nativeHeldCount == 0 && len(d.nativeCompleted) == 0 {
		return l
	}
	var roots [16]*water.NativePointView
	copy(roots[:], d.nativeHeld[:d.nativeHeldCount])
	count := d.nativeHeldCount
	if len(d.nativeCompleted) > len(roots)-count-1 {
		l.MaxOwnedBytes = 0
		return l
	}
	copy(roots[count:], d.nativeCompleted)
	count += len(d.nativeCompleted)
	roots[count] = base
	n, e := water.NativePointsOwnedBytes(roots[:count+1])
	if e != nil || n < base.Info().OwnedBytes {
		l.MaxOwnedBytes = 0
		return l
	}
	extra := n - base.Info().OwnedBytes
	if extra >= l.MaxOwnedBytes {
		l.MaxOwnedBytes = 0
	} else {
		l.MaxOwnedBytes -= extra
	}
	return l
}

// Native作者基线独立于原盘保护页：别名运行值可碰巧等于disk而仍有真实作者变化。
func (d *Document) terrainAuthorDirty() bool {
	if d.nativePoints != nil {
		return d.nativePoints.AuthorKey() != d.nativeSavedAuthorKey
	}
	return d.heightDiff != 0
}
