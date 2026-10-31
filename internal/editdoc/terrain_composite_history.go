package editdoc

import (
	"crypto/sha256"
	"sort"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

var compositeAuthorMasks = [7]uint32{0x3fff, 0xfffc0000, 0x00ffff0f, 0xd6}

const compositeProofBytes = int64(unsafe.Sizeof(TerrainCompositeReplayPoint{}))

type compositeHistorySeal struct{ points []TerrainCompositeReplayPoint }
type compositeWriteCapture struct {
	source      TerrainCompositeSource
	role        TerrainCompositeWriteRole
	origin      TerrainWaterOrigin
	points      []TerrainCompositeReplayPoint
	touchChunks []cliff.ChunkID
}

func nativeAuthorChangedBits(a, b water.NativePointRecord, n int) uint32 {
	m := compositeAuthorMasks[n]
	ak, bk := a.KnownMask[n]&m, b.KnownMask[n]&m
	return (ak ^ bk) | ((a.Words[n] ^ b.Words[n]) & (ak & bk))
}
func compositeNativePayload(writes []water.NativePointWrite) bool {
	for _, w := range writes {
		for n := range compositeAuthorMasks {
			if nativeAuthorChangedBits(w.Before, w.After, n) != 0 {
				return true
			}
		}
	}
	return false
}
func sameCompositeProof(a, b TerrainCompositeReplayPoint) bool {
	return a.SourceSlot == b.SourceSlot && a.TargetSlot == b.TargetSlot && a.SourceKind == b.SourceKind && a.WriteRole == b.WriteRole && a.WaterOrigin == b.WaterOrigin
}
func mergeCompositeProof(out, in []TerrainCompositeReplayPoint) []TerrainCompositeReplayPoint {
	for _, v := range in {
		found := false
		for n := range out {
			if sameCompositeProof(out[n], v) {
				for k, m := range v.ActualAuthorBits {
					out[n].ActualAuthorBits[k] |= m
				}
				found = true
				break
			}
		}
		if !found {
			out = append(out, v)
		}
	}
	return out
}

func (d *Document) captureCompositePoint(w water.NativePointWrite) error {
	c := d.compositeCapture
	if c == nil {
		return nil
	}
	v := TerrainCompositeReplayPoint{SourceSlot: w.SourceSlot, TargetSlot: w.TargetSlot, SourceKind: c.source, WriteRole: c.role, WaterOrigin: c.origin}
	any := false
	for n := range compositeAuthorMasks {
		v.ActualAuthorBits[n] = nativeAuthorChangedBits(w.Before, w.After, n)
		any = any || v.ActualAuthorBits[n] != 0
	}
	if !any {
		return nil
	}
	for n := range c.points {
		if sameCompositeProof(c.points[n], v) {
			for k, m := range v.ActualAuthorBits {
				c.points[n].ActualAuthorBits[k] |= m
			}
			return nil
		}
	}
	if uint64(len(c.points))+1 > d.terrainRuntime.limits.MaxWorkSteps {
		return ErrHistoryBudget
	}
	bytes, e := historyMul(uint64(len(c.points)+1), uint64(compositeProofBytes))
	if e != nil {
		return e
	}
	if d.historyAttempt != nil {
		if e := d.historyAttempt.hold(bytes); e != nil {
			return e
		}
	}
	// 精确容量保证首次分配不越过已持信用。
	next := make([]TerrainCompositeReplayPoint, len(c.points)+1)
	copy(next, c.points)
	next[len(c.points)] = v
	old := uint64(cap(c.points)) * uint64(compositeProofBytes)
	c.points = next
	if d.historyAttempt != nil {
		d.historyAttempt.release(old)
	}
	return nil
}

func (d *Document) cloneCompositeProof(in []TerrainCompositeReplayPoint) ([]TerrainCompositeReplayPoint, error) {
	bytes, e := historyMul(uint64(len(in)), uint64(compositeProofBytes))
	if e != nil {
		return nil, e
	}
	if e = d.preflightDocWorkspace(0, bytes); e != nil {
		return nil, e
	}
	if d.historyAttempt != nil {
		if e = d.historyAttempt.hold(bytes); e != nil {
			return nil, e
		}
	}
	out := make([]TerrainCompositeReplayPoint, len(in))
	copy(out, in)
	return out, nil
}

func (d *Document) cloneCompositeSourceProof(in []TerrainCompositeReplayPoint, source TerrainCompositeSource) ([]TerrainCompositeReplayPoint, error) {
	count := 0
	for _, v := range in {
		if v.SourceKind == source {
			count++
		}
	}
	bytes, e := historyMul(uint64(count), uint64(compositeProofBytes))
	if e != nil {
		return nil, e
	}
	if e = d.preflightDocWorkspace(0, bytes); e != nil {
		return nil, e
	}
	if d.historyAttempt != nil {
		if e = d.historyAttempt.hold(bytes); e != nil {
			return nil, e
		}
	}
	out := make([]TerrainCompositeReplayPoint, 0, count)
	for _, v := range in {
		if v.SourceKind == source {
			out = append(out, v)
		}
	}
	return out, nil
}

func (d *Document) prepareCompositeNativeHistory(entry historyEntry, redo bool) error {
	if entry.composite == nil || d.nativePoints == nil {
		return ErrInvalidEdit
	}
	writes := make([]water.NativePointWrite, 0, len(entry.native))
	for _, w := range entry.native {
		if !redo {
			w.Before, w.After = w.After, w.Before
		}
		current, e := d.nativePoints.Record(w.TargetSlot)
		if e != nil {
			return e
		}
		next := current
		var allowed [7]uint32
		for _, p := range entry.composite.points {
			if p.TargetSlot == w.TargetSlot {
				for n, m := range p.ActualAuthorBits {
					allowed[n] |= m
				}
			}
		}
		for n, authorMask := range compositeAuthorMasks {
			mask := allowed[n] & authorMask
			if nativeAuthorChangedBits(w.Before, w.After, n)&^mask != 0 {
				return ErrInvalidEdit
			}
			if current.KnownMask[n]&mask != w.Before.KnownMask[n]&mask || ((current.Words[n]^w.Before.Words[n])&current.KnownMask[n]&w.Before.KnownMask[n]&mask) != 0 {
				return ErrInvalidEdit
			}
			next.KnownMask[n] = current.KnownMask[n]&^mask | w.After.KnownMask[n]&mask
			next.Words[n] = current.Words[n]&^mask | w.After.Words[n]&w.After.KnownMask[n]&mask
		}
		writes = append(writes, water.NativePointWrite{SourceSlot: w.SourceSlot, TargetSlot: w.TargetSlot, Before: current, After: next})
	}
	p, e := d.nativePoints.Apply(writes, d.nativeLimitsFor(d.nativePoints))
	if e != nil {
		return e
	}
	d.pendingNative = p.Next
	return nil
}

func compositeMaskedReplay(current water.NativePointRecord, w water.NativePointWrite, seal *compositeHistorySeal) (water.NativePointWrite, error) {
	if seal == nil {
		return w, ErrInvalidEdit
	}
	next := current
	var allowed [7]uint32
	for _, p := range seal.points {
		if p.TargetSlot == w.TargetSlot {
			for n, m := range p.ActualAuthorBits {
				allowed[n] |= m
			}
		}
	}
	for n, author := range compositeAuthorMasks {
		mask := allowed[n] & author
		if nativeAuthorChangedBits(w.Before, w.After, n)&^mask != 0 || current.KnownMask[n]&mask != w.Before.KnownMask[n]&mask || (current.Words[n]^w.Before.Words[n])&current.KnownMask[n]&w.Before.KnownMask[n]&mask != 0 {
			return w, ErrInvalidEdit
		}
		next.KnownMask[n] = current.KnownMask[n]&^mask | w.After.KnownMask[n]&mask
		next.Words[n] = current.Words[n]&^mask | w.After.Words[n]&w.After.KnownMask[n]&mask
	}
	w.Before, w.After = current, next
	return w, nil
}

func (d *Document) compositeHistoryWork(entry historyEntry, work *cliff.TopologyWork) *cliff.TopologyWork {
	if work == nil {
		work = &cliff.TopologyWork{TraceKey: cliff.Key(sha256.Sum256([]byte("R25/HistoryReplay/1"))), GroundIDs: d.terrainRuntime.surface.GroundIDs()}
	}
	work.History = true
	seen := map[cliff.ChunkID]bool{}
	l := d.terrainRuntime.surface.Layout().Info()
	for _, v := range entry.composite.points {
		if v.WaterOrigin == TerrainWaterOriginDeepShallow || v.WaterOrigin == TerrainWaterOriginCliffTail {
			work.Water = true
		}
		work.QualificationPoints = append(work.QualificationPoints, cliff.PointID(v.TargetSlot))
		col, row := v.TargetSlot%l.Width, v.TargetSlot/l.Width
		id := cliff.ChunkID(min(row/4, l.ChunkHeight-1)*l.ChunkWidth + min(col/4, l.ChunkWidth-1))
		if !seen[id] {
			work.DirtyRebuildChunks = appendChunkUnique(work.DirtyRebuildChunks, id)
			seen[id] = true
		}
	}
	sort.Slice(work.DirtyRebuildChunks, func(a, b int) bool { return work.DirtyRebuildChunks[a] < work.DirtyRebuildChunks[b] })
	return work
}

func (d *Document) wrapCompositeHistory(meta Meta, entry historyEntry, redo bool, child *TerrainPlan) (*TerrainPlan, error) {
	if child == nil || entry.composite == nil {
		return nil, ErrInvalidEdit
	}
	proof, e := d.cloneCompositeProof(entry.composite.points)
	if e != nil {
		return nil, e
	}
	a := compositeAuthorStage{source: TerrainCompositeHistoryReplay, outcome: TerrainCompositeApplied, created: d.terrainRuntime.waterCreated, proof: proof}
	child.info.History = true
	child.info.HistorySource = TerrainHistoryComposite
	if child.waterInfo != nil {
		a.origin = child.waterInfo.Origin
	}
	// 新回放仅从这次实际目标根产生一次重同步，不重放旧forward调用目录。
	var x0, y0, x1, y1 uint32
	has := false
	l := child.surface.Next.Layout().Info()
	for _, v := range entry.composite.points {
		if v.ActualAuthorBits[3]&0xc0 != 0 {
			x, y := v.TargetSlot%l.Width, v.TargetSlot/l.Width
			if x >= l.Width-1 || y >= l.Height-1 {
				continue
			}
			if !has {
				x0, y0, x1, y1 = x, y, x+1, y+1
				has = true
			} else {
				x0 = min(x0, x)
				y0 = min(y0, y)
				x1 = max(x1, x+1)
				y1 = max(y1, y+1)
			}
		}
	}
	if has {
		rect, e := cliff.NormalizeMarkerRefresh(l.Width-1, l.Height-1, [4]int64{int64(y0), int64(x0), int64(y1), int64(x1)})
		if e != nil {
			return nil, e
		}
		child.markerTrace = &terrainMarkerTrace{}
		upper, e := markerAppendUpper(child.markerTrace, child.nativeAfter, rect)
		if e != nil {
			return nil, e
		}
		if e = d.preflightDocWorkspace(markerTraceOwnedBytes(child.markerTrace), upper); e != nil {
			return nil, e
		}
		if e = appendMarkerRefresh(child.markerTrace, TerrainMarkerCompositeHistoryTarget, TerrainMarkerNoLeaf, child.info.BeforeOrder, child.info.AfterOrder, child.info.TraceKey, child.nativeAfter, rect); e != nil {
			return nil, e
		}
		if e = child.sealMarkerTrace(); e != nil {
			return nil, e
		}
	}
	i := compositeStageInfo(child, 0, 0, a)
	p, e := d.finishComposite(meta, nil, BrushStamp{}, d.terrainRuntime, d.nativePoints, []*TerrainPlan{child}, []TerrainCompositeStageInfo{i}, []compositeProgramStep{{first: 0, count: 1, source: TerrainCompositeHistoryReplay}}, []compositeAuthorStage{a}, 0)
	if e != nil {
		return nil, e
	}
	p.info.History = true
	p.info.HistorySource = TerrainHistoryComposite
	p.composite.info.Mode = TerrainCompositeUndo
	if redo {
		p.composite.info.Mode = TerrainCompositeRedo
	}
	if e = p.ValidateCompositeSeal(); e != nil {
		return nil, e
	}
	return p, nil
}
