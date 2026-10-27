package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type TerrainMarkerCoordinateProfile uint8

const TerrainMarkerNativeC0Shade4x TerrainMarkerCoordinateProfile = 1

type TerrainMarkerRefreshSource uint8

const (
	TerrainMarkerNothingImmediate TerrainMarkerRefreshSource = iota + 1
	TerrainMarkerScheduledBuild
	TerrainMarkerScheduledMaterial
	TerrainMarkerCompositeHistoryTarget
)
const TerrainMarkerNoLeaf uint32 = ^uint32(0)

type TerrainMarkerTraceInfo struct {
	DocID, CommandID, StrokeID                           string
	Kind                                                 TerrainPlanKind
	EventKind                                            TerrainEventKind
	BaseRevision, Revision, Sequence                     uint64
	ParentStagesKey, TraceKey                            [32]byte
	LayoutKey, SourceProfileKey                          [32]byte
	BeforeNativeKey, AfterNativeKey                      [32]byte
	BeforeOrder, AfterOrder                              uint64
	VertexWidth, VertexHeight                            uint32
	CellWidth, CellHeight                                uint32
	GridWidth, GridHeight, RowStrideBytes                uint32
	CoordinateProfile                                    TerrainMarkerCoordinateProfile
	RefreshCount, PrefixCount                            uint32
	ClearPixelVisitsUpper, SetCellVisitsUpper            uint64
	RawUniqueUpper, CombinedSeamUpper, TextureChunkUpper uint64
	RetainedBytes, ExportBytes                           uint64
}
type TerrainMarkerRefresh struct {
	Ordinal, LeafOrdinal, PrefixIndex uint32
	Source                            TerrainMarkerRefreshSource
	BeforeOrder, AfterOrder           uint64
	SourceTraceKey, ReadNativeKey     [32]byte
	ClearRawRect                      [4]uint32
	SetSourceCellRect                 [4]uint32
}

type terrainMarkerTrace struct {
	info    TerrainMarkerTraceInfo
	refresh []TerrainMarkerRefresh
	prefix  []*water.NativePointView
	// 边际上界只用于首次scratch信用，最终R仍由真实Many并集重封。
	nativeOwnedUpper    uint64
	nativeRetainedBytes uint64
}

func markerTraceMetadataBytes(t *terrainMarkerTrace) uint64 {
	if t == nil {
		return 0
	}
	return uint64(unsafe.Sizeof(*t)) + uint64(cap(t.refresh))*uint64(unsafe.Sizeof(TerrainMarkerRefresh{})) + uint64(cap(t.prefix))*8
}

func markerAppendUpper(t *terrainMarkerTrace, native *water.NativePointView) (uint64, error) {
	var n uint64
	if len(t.refresh) == cap(t.refresh) {
		c := max(1, 2*cap(t.refresh))
		if c < len(t.refresh) || uint64(c) > math.MaxUint64/uint64(unsafe.Sizeof(TerrainMarkerRefresh{})) {
			return 0, ErrHistoryBudget
		}
		n = uint64(c) * uint64(unsafe.Sizeof(TerrainMarkerRefresh{}))
	}
	found := false
	for _, v := range t.prefix {
		found = found || v == native
	}
	if !found && len(t.prefix) == cap(t.prefix) {
		c := max(1, 2*cap(t.prefix))
		if c < len(t.prefix) || uint64(c) > (math.MaxUint64-n)/8 {
			return 0, ErrHistoryBudget
		}
		n += uint64(c) * 8
	}
	return n, nil
}

func (p *TerrainPlan) ValidateMarkerTraceSeal() error {
	if p == nil {
		return ErrInvalidEdit
	}
	t := p.markerTrace
	if t == nil {
		return nil
	}
	i := t.info
	if p.nativeBefore == nil || p.nativeAfter == nil || i.DocID != p.info.DocID || i.CommandID != p.info.CommandID || i.Kind != p.info.Kind || i.EventKind != p.info.EventKind || i.BaseRevision != p.info.BaseRevision || i.Revision != p.info.Revision || i.ParentStagesKey != p.info.StagesKey || i.BeforeNativeKey != p.nativeBefore.Info().Key || i.AfterNativeKey != p.nativeAfter.Info().Key || i.BeforeOrder != p.info.BeforeOrder || i.AfterOrder != p.info.AfterOrder || int(i.RefreshCount) != len(t.refresh) || int(i.PrefixCount) != len(t.prefix) || i.LayoutKey != [32]byte(p.surface.Next.Layout().Info().Key) {
		return ErrInvalidEdit
	}
	for n, r := range t.refresh {
		if r.Ordinal != uint32(n) || r.PrefixIndex >= uint32(len(t.prefix)) || t.prefix[r.PrefixIndex] == nil || r.ReadNativeKey != t.prefix[r.PrefixIndex].Info().Key || r.Source < TerrainMarkerNothingImmediate || r.Source > TerrainMarkerCompositeHistoryTarget || r.BeforeOrder > r.AfterOrder || r.BeforeOrder < i.BeforeOrder || r.AfterOrder > i.AfterOrder {
			return ErrInvalidEdit
		}
		if r.ClearRawRect[0] > r.ClearRawRect[2] || r.ClearRawRect[1] > r.ClearRawRect[3] || r.ClearRawRect[2] > i.GridWidth || r.ClearRawRect[3] > i.GridHeight || r.SetSourceCellRect[0] > r.SetSourceCellRect[2] || r.SetSourceCellRect[1] > r.SetSourceCellRect[3] || r.SetSourceCellRect[2] > i.CellWidth || r.SetSourceCellRect[3] > i.CellHeight {
			return ErrInvalidEdit
		}
		if p.composite != nil && r.LeafOrdinal >= uint32(len(p.stages)) {
			return ErrInvalidEdit
		}
	}
	return nil
}
func (p *TerrainPlan) MarkerTraceInfo() (TerrainMarkerTraceInfo, bool) {
	if p == nil || p.markerTrace == nil {
		return TerrainMarkerTraceInfo{}, false
	}
	return p.markerTrace.info, true
}
func (p *TerrainPlan) MarkerRefreshAt(n uint32) (TerrainMarkerRefresh, error) {
	if p == nil || p.markerTrace == nil || n >= uint32(len(p.markerTrace.refresh)) {
		return TerrainMarkerRefresh{}, ErrInvalidEdit
	}
	return p.markerTrace.refresh[n], nil
}
func (p *TerrainPlan) MarkerRefreshNative(n uint32) (*water.NativePointView, error) {
	r, e := p.MarkerRefreshAt(n)
	if e != nil {
		return nil, e
	}
	return p.markerTrace.prefix[r.PrefixIndex], nil
}

func markerProfileKey() [32]byte {
	return sha256.Sum256([]byte("R25/560280/NativeC0/4x/SetInteriorHalo/1"))
}

func appendMarkerRefresh(t *terrainMarkerTrace, source TerrainMarkerRefreshSource, leaf uint32, beforeOrder, afterOrder uint64, trace [32]byte, native *water.NativePointView, rect cliff.MarkerRefreshRect) error {
	if native == nil || len(t.refresh) >= math.MaxUint32 {
		return ErrInvalidEdit
	}
	index := len(t.prefix)
	for n, p := range t.prefix {
		if p == native {
			index = n
			break
		}
	}
	if index == len(t.prefix) {
		var roots [2]*water.NativePointView
		roots[1] = native
		if len(t.prefix) > 0 {
			roots[0] = t.prefix[len(t.prefix)-1]
		}
		owned, e := water.NativePointsOwnedBytes(roots[:])
		if e != nil {
			return e
		}
		base, e := water.NativePointsOwnedBytes(roots[:1])
		if e != nil || owned < base || owned-base > math.MaxUint64-t.nativeOwnedUpper {
			return ErrHistoryBudget
		}
		t.nativeOwnedUpper += owned - base
		t.nativeRetainedBytes = 0
		if len(t.prefix) == cap(t.prefix) {
			next := make([]*water.NativePointView, len(t.prefix), max(1, 2*cap(t.prefix)))
			copy(next, t.prefix)
			t.prefix = next
		}
		t.prefix = append(t.prefix, native)
	}
	if len(t.refresh) == cap(t.refresh) {
		next := make([]TerrainMarkerRefresh, len(t.refresh), max(1, 2*cap(t.refresh)))
		copy(next, t.refresh)
		t.refresh = next
	}
	t.refresh = append(t.refresh, TerrainMarkerRefresh{Ordinal: uint32(len(t.refresh)), LeafOrdinal: leaf, PrefixIndex: uint32(index), Source: source, BeforeOrder: beforeOrder, AfterOrder: afterOrder, SourceTraceKey: trace, ReadNativeKey: native.Info().Key, ClearRawRect: rect.ClearRawRect, SetSourceCellRect: rect.SetSourceCellRect})
	return nil
}

func (p *TerrainPlan) sealMarkerTrace() error {
	t := p.markerTrace
	if t == nil || len(t.refresh) == 0 {
		p.markerTrace = nil
		return nil
	}
	if p.nativeBefore == nil || p.nativeAfter == nil {
		return ErrInvalidEdit
	}
	n := p.nativeAfter.Info()
	if n.Width < 2 || n.Height < 2 || n.Width-1 > math.MaxUint32/4 || n.Height-1 > math.MaxUint32/4 {
		return ErrInvalidEdit
	}
	i := TerrainMarkerTraceInfo{DocID: p.info.DocID, CommandID: p.info.CommandID, Kind: p.info.Kind, EventKind: p.info.EventKind, BaseRevision: p.info.BaseRevision, Revision: p.info.Revision, ParentStagesKey: p.info.StagesKey, LayoutKey: [32]byte(p.surface.Next.Layout().Info().Key), SourceProfileKey: markerProfileKey(), BeforeNativeKey: p.nativeBefore.Info().Key, AfterNativeKey: n.Key, BeforeOrder: p.info.BeforeOrder, AfterOrder: p.info.AfterOrder, VertexWidth: n.Width, VertexHeight: n.Height, CellWidth: n.Width - 1, CellHeight: n.Height - 1, GridWidth: 4 * (n.Width - 1), GridHeight: 4 * (n.Height - 1), RowStrideBytes: 4 * (n.Width - 1), CoordinateProfile: TerrainMarkerNativeC0Shade4x, RefreshCount: uint32(len(t.refresh)), PrefixCount: uint32(len(t.prefix))}
	if p.composite != nil {
		i.StrokeID = p.composite.info.StrokeID
		i.Sequence = p.composite.info.Sequence
	}
	h := sha256.New()
	h.Write([]byte("R25/MarkerActualCalls/1"))
	for _, r := range t.refresh {
		c, s := r.ClearRawRect, r.SetSourceCellRect
		clear := uint64(c[2]-c[0]) * uint64(c[3]-c[1])
		set := uint64(s[2]-s[0]) * uint64(s[3]-s[1])
		if math.MaxUint64-i.ClearPixelVisitsUpper < clear || math.MaxUint64-i.SetCellVisitsUpper < set {
			return ErrHistoryBudget
		}
		i.ClearPixelVisitsUpper += clear
		i.SetCellVisitsUpper += set
		h.Write(r.ReadNativeKey[:])
		h.Write(r.SourceTraceKey[:])
		h.Write([]byte{byte(r.Source)})
		var b [8]byte
		for _, v := range [12]uint32{r.Ordinal, r.LeafOrdinal, r.PrefixIndex, c[0], c[1], c[2], c[3], s[0], s[1], s[2], s[3], 0} {
			binary.LittleEndian.PutUint32(b[:4], v)
			h.Write(b[:4])
		}
		binary.LittleEndian.PutUint64(b[:], r.BeforeOrder)
		h.Write(b[:])
		binary.LittleEndian.PutUint64(b[:], r.AfterOrder)
		h.Write(b[:])
	}
	if i.SetCellVisitsUpper > (math.MaxUint64-i.ClearPixelVisitsUpper)/36 {
		return ErrHistoryBudget
	}
	visits := i.ClearPixelVisitsUpper + 36*i.SetCellVisitsUpper
	area := uint64(i.GridWidth) * uint64(i.GridHeight)
	i.RawUniqueUpper = min(area, visits)
	if i.RawUniqueUpper > math.MaxUint64/4 {
		return ErrHistoryBudget
	}
	i.CombinedSeamUpper = min(area, 4*i.RawUniqueUpper)
	if i.RawUniqueUpper > math.MaxUint64-i.CombinedSeamUpper {
		return ErrHistoryBudget
	}
	l := p.surface.Next.Layout().Info()
	i.TextureChunkUpper = min(uint64(l.ChunkWidth)*uint64(l.ChunkHeight), i.RawUniqueUpper+i.CombinedSeamUpper)
	i.RetainedBytes = markerTraceMetadataBytes(t)
	if t.nativeRetainedBytes > math.MaxUint64-i.RetainedBytes {
		return ErrHistoryBudget
	}
	i.RetainedBytes += t.nativeRetainedBytes
	copy(i.TraceKey[:], h.Sum(i.TraceKey[:0]))
	t.info = i
	return p.ValidateMarkerTraceSeal()
}

// 与Many的单开地址表模型相同，仅从完整引用槽数报价，不先分配根目录。
func nativePrefixScratchBytes(count uint64) (uint64, uint64, error) {
	if count > uint64(int(^uint(0)>>1)) || count > math.MaxUint64/8 || count > math.MaxUint64/2 {
		return 0, 0, ErrHistoryBudget
	}
	capacity := uint64(1)
	for capacity < 2*count {
		if capacity > math.MaxUint64/2 {
			return 0, 0, ErrHistoryBudget
		}
		capacity *= 2
	}
	if capacity > uint64(int(^uint(0)>>1))/8 {
		return 0, 0, ErrHistoryBudget
	}
	dir, table := count*8, capacity*8
	if dir > math.MaxUint64-table {
		return 0, 0, ErrHistoryBudget
	}
	return dir, table, nil
}

func nativePrefixScratchFits(limit uint64, parts ...uint64) bool {
	for _, v := range parts {
		if v > limit {
			return false
		}
		limit -= v
	}
	return true
}

// endpoint是root和至多五叶的Before/After引用槽，固定目录不分配正文。
func (p *TerrainPlan) nativePrefixUpper(endpoints []*water.NativePointView) (uint64, error) {
	base, e := water.NativePointsOwnedBytes(endpoints)
	if e != nil {
		return 0, e
	}
	t := p.markerTrace
	if t == nil || len(t.prefix) == 0 {
		return base, nil
	}
	if t.nativeOwnedUpper == 0 {
		return 0, ErrInvalidEdit
	}
	upper := t.nativeOwnedUpper
	for index, r := range endpoints {
		if r == nil {
			continue
		}
		seen := false
		for _, q := range endpoints[:index] {
			seen = seen || q == r
		}
		for _, q := range t.prefix {
			seen = seen || q == r
		}
		if seen {
			continue
		}
		// 只加相对首/末真实前缀的最小边际页，绝不把整个旧根再加一遍。
		delta := uint64(math.MaxUint64)
		for _, q := range [2]*water.NativePointView{t.prefix[0], t.prefix[len(t.prefix)-1]} {
			var pair [2]*water.NativePointView
			pair[0], pair[1] = q, r
			owned, e := water.NativePointsOwnedBytes(pair[:])
			if e != nil {
				return 0, e
			}
			old, e := water.NativePointsOwnedBytes(pair[:1])
			if e != nil || owned < old {
				return 0, ErrHistoryBudget
			}
			delta = min(delta, owned-old)
		}
		if delta > math.MaxUint64-upper {
			return 0, ErrHistoryBudget
		}
		upper += delta
	}
	if upper < base {
		return 0, ErrInvalidEdit
	}
	return upper, nil
}

func (d *Document) sealTerrainNativeBudget(p *TerrainPlan, live uint64) (uint64, error) {
	if len(p.stages) > 5 {
		return 0, ErrInvalidEdit
	}
	var endpoints [12]*water.NativePointView
	endpoints[0], endpoints[1] = p.nativeBefore, p.nativeAfter
	count := 2
	for _, s := range p.stages {
		if s == nil {
			return 0, ErrInvalidEdit
		}
		endpoints[count], endpoints[count+1] = s.nativeBefore, s.nativeAfter
		count += 2
	}
	// Composite父trace必须已收齐子trace实际Native，复用其目录，不重复append同一前缀。
	for _, s := range p.stages {
		if s.markerTrace != nil {
			if p.markerTrace == nil || s.markerTrace == p.markerTrace {
				return 0, ErrInvalidEdit
			}
			for _, r := range s.markerTrace.prefix {
				found := false
				for _, q := range p.markerTrace.prefix {
					found = found || r == q
				}
				if !found {
					return 0, ErrInvalidEdit
				}
			}
		}
	}
	prefixCount := 0
	if p.markerTrace != nil {
		prefixCount = len(p.markerTrace.prefix)
	}
	if uint64(prefixCount) > math.MaxUint64-uint64(count) {
		return 0, ErrHistoryBudget
	}
	total := uint64(count) + uint64(prefixCount)
	dir, table, e := nativePrefixScratchBytes(total)
	if e != nil {
		return 0, e
	}
	scratch, e := historyAdd(dir, table)
	if e != nil {
		return 0, e
	}
	upper, e := p.nativePrefixUpper(endpoints[:count])
	if e != nil {
		return 0, e
	}
	base := p.nativeBefore.Info().OwnedBytes
	if upper < base {
		return 0, ErrInvalidEdit
	}
	if !nativePrefixScratchFits(d.terrainRuntime.limits.MaxTraceBytes, d.batchRetained, live, upper-base, scratch) {
		return 0, ErrHistoryBudget
	}
	if e = d.preflightDocWorkspace(0, scratch); e != nil {
		return 0, e
	}
	// 完整count和全部持有量已核；首次根目录及其后Many表共用此笔付费scratch。
	roots := make([]*water.NativePointView, int(total))
	copy(roots, endpoints[:count])
	if p.markerTrace != nil {
		copy(roots[count:], p.markerTrace.prefix)
	}
	limits := d.nativeLimits()
	workspace, e := water.NativePointsOwnedManyWorkspace(roots, limits)
	if e != nil {
		return 0, e
	}
	if workspace > table {
		return 0, ErrInvalidEdit
	}
	owned, e := water.NativePointsOwnedManyBytes(roots, limits)
	if e != nil {
		return 0, e
	}
	if owned < base || owned > upper {
		return 0, ErrInvalidEdit
	}
	endpointOwned, e := water.NativePointsOwnedBytes(endpoints[:count])
	if e != nil || owned < endpointOwned {
		return 0, ErrHistoryBudget
	}
	if p.markerTrace != nil {
		p.markerTrace.nativeRetainedBytes = owned - endpointOwned
		if e = p.sealMarkerTrace(); e != nil {
			return 0, e
		}
	}
	for _, s := range p.stages {
		if s.markerTrace == nil {
			continue
		}
		childCount := len(s.markerTrace.prefix) + 2
		if childCount > len(roots) {
			return 0, ErrInvalidEdit
		}
		roots[0], roots[1] = s.nativeBefore, s.nativeAfter
		copy(roots[2:childCount], s.markerTrace.prefix)
		childOwned, e := water.NativePointsOwnedManyBytes(roots[:childCount], limits)
		if e != nil {
			return 0, e
		}
		childBase, e := water.NativePointsOwnedBytes(roots[:2])
		if e != nil || childOwned < childBase {
			return 0, ErrHistoryBudget
		}
		s.markerTrace.nativeRetainedBytes = childOwned - childBase
		if e = s.sealMarkerTrace(); e != nil {
			return 0, e
		}
	}
	return owned - base, nil
}
