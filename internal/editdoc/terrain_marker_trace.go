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

// Key及来源均来自实际读取根；紧凑正文不伪装成NativePointView。
type TerrainMarkerC0Info struct {
	Key, SourceSHA, InitializationKey [32]byte
	Width, Height, PointCount         uint32
	SetSourceCellRect                 [4]uint32
}

type terrainMarkerC0Cell struct {
	value uint32
	known [7]uint32
}

type TerrainMarkerC0Snapshot struct {
	info  TerrainMarkerC0Info
	cells []terrainMarkerC0Cell
	seal  [32]byte
}

func (s *TerrainMarkerC0Snapshot) Info() TerrainMarkerC0Info {
	if s == nil {
		return TerrainMarkerC0Info{}
	}
	return s.info
}

func (s *TerrainMarkerC0Snapshot) C0(slot uint32) (uint32, error) {
	if s == nil || s.info.Width == 0 || slot >= s.info.PointCount {
		return 0, ErrInvalidEdit
	}
	x, y := slot%s.info.Width, slot/s.info.Width
	r := s.info.SetSourceCellRect
	if x < r[0] || x >= r[2] || y < r[1] || y >= r[3] {
		return 0, ErrInvalidEdit
	}
	c := s.cells[uint64(y-r[1])*uint64(r[2]-r[0])+uint64(x-r[0])]
	mask := [7]uint32{0, 0, 0, 0xc0}
	if c.known[3]&0xc0 != 0xc0 {
		return 0, &water.NativePointUnknownError{Slot: slot, Required: mask, KnownMask: c.known}
	}
	return c.value, nil
}

type terrainMarkerTrace struct {
	info         TerrainMarkerTraceInfo
	refresh      []TerrainMarkerRefresh
	prefix       []TerrainMarkerC0Info
	captured     []*TerrainMarkerC0Snapshot
	captureOwned uint64
}

func markerTraceMetadataBytes(t *terrainMarkerTrace) uint64 {
	if t == nil {
		return 0
	}
	return uint64(unsafe.Sizeof(*t)) + uint64(cap(t.refresh))*uint64(unsafe.Sizeof(TerrainMarkerRefresh{})) + uint64(cap(t.prefix))*uint64(unsafe.Sizeof(TerrainMarkerC0Info{})) + uint64(cap(t.captured))*8
}

func markerTraceOwnedBytes(t *terrainMarkerTrace) uint64 {
	if t == nil {
		return 0
	}
	return markerTraceMetadataBytes(t) + t.captureOwned
}

func markerC0Source(info TerrainMarkerC0Info) TerrainMarkerC0Info {
	info.SetSourceCellRect = [4]uint32{}
	return info
}

func markerAppendMetadataUpper(t *terrainMarkerTrace, info TerrainMarkerC0Info) (uint64, error) {
	var n uint64
	if len(t.refresh) == cap(t.refresh) {
		c := max(1, 2*cap(t.refresh))
		if c < len(t.refresh) || uint64(c) > math.MaxUint64/uint64(unsafe.Sizeof(TerrainMarkerRefresh{})) {
			return 0, ErrHistoryBudget
		}
		n = uint64(c) * uint64(unsafe.Sizeof(TerrainMarkerRefresh{}))
	}
	if len(t.captured) == cap(t.captured) {
		c := max(1, 2*cap(t.captured))
		if c < len(t.captured) || uint64(c) > (math.MaxUint64-n)/8 {
			return 0, ErrHistoryBudget
		}
		n += uint64(c) * 8
	}
	found := false
	for _, v := range t.prefix {
		found = found || v == markerC0Source(info)
	}
	if !found && len(t.prefix) == cap(t.prefix) {
		c := max(1, 2*cap(t.prefix))
		if c < len(t.prefix) || uint64(c) > (math.MaxUint64-n)/uint64(unsafe.Sizeof(TerrainMarkerC0Info{})) {
			return 0, ErrHistoryBudget
		}
		n += uint64(c) * uint64(unsafe.Sizeof(TerrainMarkerC0Info{}))
	}
	return n, nil
}

func markerCaptureInfo(native *water.NativePointView, rect cliff.MarkerRefreshRect) (TerrainMarkerC0Info, uint64, error) {
	if native == nil {
		return TerrainMarkerC0Info{}, 0, ErrInvalidEdit
	}
	i, r := native.Info(), rect.SetSourceCellRect
	if i.Width < 2 || i.Height < 2 || r[0] > r[2] || r[1] > r[3] || r[2] >= i.Width || r[3] >= i.Height {
		return TerrainMarkerC0Info{}, 0, ErrInvalidEdit
	}
	count := uint64(r[2]-r[0]) * uint64(r[3]-r[1])
	if count > uint64(int(^uint(0)>>1)) || count > (math.MaxUint64-uint64(unsafe.Sizeof(TerrainMarkerC0Snapshot{})))/uint64(unsafe.Sizeof(terrainMarkerC0Cell{})) {
		return TerrainMarkerC0Info{}, 0, ErrHistoryBudget
	}
	info := TerrainMarkerC0Info{Key: i.Key, SourceSHA: i.SourceSHA, InitializationKey: i.InitializationKey, Width: i.Width, Height: i.Height, PointCount: i.PointCount, SetSourceCellRect: r}
	return info, uint64(unsafe.Sizeof(TerrainMarkerC0Snapshot{})) + count*uint64(unsafe.Sizeof(terrainMarkerC0Cell{})), nil
}

func markerAppendUpper(t *terrainMarkerTrace, native *water.NativePointView, rect cliff.MarkerRefreshRect) (uint64, error) {
	info, body, e := markerCaptureInfo(native, rect)
	if e != nil {
		return 0, e
	}
	metadata, e := markerAppendMetadataUpper(t, info)
	if e != nil {
		return 0, e
	}
	return historyAdd(metadata, body)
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
	if p.nativeBefore == nil || p.nativeAfter == nil || i.DocID != p.info.DocID || i.CommandID != p.info.CommandID || i.Kind != p.info.Kind || i.EventKind != p.info.EventKind || i.BaseRevision != p.info.BaseRevision || i.Revision != p.info.Revision || i.ParentStagesKey != p.info.StagesKey || i.BeforeNativeKey != p.nativeBefore.Info().Key || i.AfterNativeKey != p.nativeAfter.Info().Key || i.BeforeOrder != p.info.BeforeOrder || i.AfterOrder != p.info.AfterOrder || int(i.RefreshCount) != len(t.refresh) || len(t.captured) != len(t.refresh) || int(i.PrefixCount) != len(t.prefix) || i.LayoutKey != [32]byte(p.surface.Next.Layout().Info().Key) {
		return ErrInvalidEdit
	}
	for n, r := range t.refresh {
		capture := t.captured[n]
		if r.Ordinal != uint32(n) || r.PrefixIndex >= uint32(len(t.prefix)) || capture == nil || r.ReadNativeKey != capture.info.Key || markerC0Source(capture.info) != t.prefix[r.PrefixIndex] || capture.info.SetSourceCellRect != r.SetSourceCellRect || capture.info.SourceSHA != p.nativeBefore.Info().SourceSHA || capture.info.InitializationKey != p.nativeBefore.Info().InitializationKey || capture.info.Width != i.VertexWidth || capture.info.Height != i.VertexHeight || capture.seal == ([32]byte{}) || r.Source < TerrainMarkerNothingImmediate || r.Source > TerrainMarkerCompositeHistoryTarget || r.BeforeOrder > r.AfterOrder || r.BeforeOrder < i.BeforeOrder || r.AfterOrder > i.AfterOrder {
			return ErrInvalidEdit
		}
		if r.ClearRawRect[0] > r.ClearRawRect[2] || r.ClearRawRect[1] > r.ClearRawRect[3] || r.ClearRawRect[2] > i.GridWidth || r.ClearRawRect[3] > i.GridHeight || r.SetSourceCellRect[0] > r.SetSourceCellRect[2] || r.SetSourceCellRect[1] > r.SetSourceCellRect[3] || r.SetSourceCellRect[2] > i.CellWidth || r.SetSourceCellRect[3] > i.CellHeight {
			return ErrInvalidEdit
		}
		if uint64(len(capture.cells)) != uint64(r.SetSourceCellRect[2]-r.SetSourceCellRect[0])*uint64(r.SetSourceCellRect[3]-r.SetSourceCellRect[1]) {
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
func (p *TerrainPlan) MarkerRefreshC0(n uint32) (*TerrainMarkerC0Snapshot, error) {
	if p == nil || p.markerTrace == nil || n >= uint32(len(p.markerTrace.captured)) {
		return nil, ErrInvalidEdit
	}
	return p.markerTrace.captured[n], nil
}

func markerProfileKey() [32]byte {
	return sha256.Sum256([]byte("R25/560280/NativeC0/4x/SetInteriorHalo/1"))
}

func appendMarkerRefresh(t *terrainMarkerTrace, source TerrainMarkerRefreshSource, leaf uint32, beforeOrder, afterOrder uint64, trace [32]byte, native *water.NativePointView, rect cliff.MarkerRefreshRect) error {
	info, _, e := markerCaptureInfo(native, rect)
	if e != nil {
		return e
	}
	r := info.SetSourceCellRect
	snapshot := &TerrainMarkerC0Snapshot{info: info, cells: make([]terrainMarkerC0Cell, int(uint64(r[2]-r[0])*uint64(r[3]-r[1])))}
	h := sha256.New()
	h.Write([]byte("R75/MarkerC0Capture/1"))
	h.Write(info.Key[:])
	h.Write(info.SourceSHA[:])
	h.Write(info.InitializationKey[:])
	var b [32]byte
	for _, v := range [7]uint32{info.Width, info.Height, info.PointCount, r[0], r[1], r[2], r[3]} {
		binary.LittleEndian.PutUint32(b[:4], v)
		h.Write(b[:4])
	}
	index := 0
	for y := r[1]; y < r[3]; y++ {
		for x := r[0]; x < r[2]; x++ {
			record, e := native.Record(y*info.Width + x)
			if e != nil {
				return e
			}
			cell := terrainMarkerC0Cell{value: record.Words[3] & 0xc0, known: record.KnownMask}
			snapshot.cells[index] = cell
			index++
			binary.LittleEndian.PutUint32(b[:4], cell.value)
			for n, mask := range cell.known {
				binary.LittleEndian.PutUint32(b[4+n*4:], mask)
			}
			h.Write(b[:])
		}
	}
	copy(snapshot.seal[:], h.Sum(snapshot.seal[:0]))
	return appendCapturedMarkerRefresh(t, source, leaf, beforeOrder, afterOrder, trace, snapshot, rect)
}

func appendCapturedMarkerRefresh(t *terrainMarkerTrace, source TerrainMarkerRefreshSource, leaf uint32, beforeOrder, afterOrder uint64, trace [32]byte, snapshot *TerrainMarkerC0Snapshot, rect cliff.MarkerRefreshRect) error {
	if snapshot == nil || len(t.refresh) >= math.MaxUint32 || snapshot.info.SetSourceCellRect != rect.SetSourceCellRect {
		return ErrInvalidEdit
	}
	identity := markerC0Source(snapshot.info)
	index := len(t.prefix)
	for n, p := range t.prefix {
		if p == identity {
			index = n
			break
		}
	}
	if index == len(t.prefix) {
		if len(t.prefix) == cap(t.prefix) {
			next := make([]TerrainMarkerC0Info, len(t.prefix), max(1, 2*cap(t.prefix)))
			copy(next, t.prefix)
			t.prefix = next
		}
		t.prefix = append(t.prefix, identity)
	}
	shared := false
	for _, old := range t.captured {
		shared = shared || old == snapshot
	}
	if !shared {
		body := uint64(unsafe.Sizeof(*snapshot)) + uint64(cap(snapshot.cells))*uint64(unsafe.Sizeof(terrainMarkerC0Cell{}))
		if body > math.MaxUint64-t.captureOwned {
			return ErrHistoryBudget
		}
		t.captureOwned += body
	}
	if len(t.captured) == cap(t.captured) {
		next := make([]*TerrainMarkerC0Snapshot, len(t.captured), max(1, 2*cap(t.captured)))
		copy(next, t.captured)
		t.captured = next
	}
	t.captured = append(t.captured, snapshot)
	if len(t.refresh) == cap(t.refresh) {
		next := make([]TerrainMarkerRefresh, len(t.refresh), max(1, 2*cap(t.refresh)))
		copy(next, t.refresh)
		t.refresh = next
	}
	t.refresh = append(t.refresh, TerrainMarkerRefresh{Ordinal: uint32(len(t.refresh)), LeafOrdinal: leaf, PrefixIndex: uint32(index), Source: source, BeforeOrder: beforeOrder, AfterOrder: afterOrder, SourceTraceKey: trace, ReadNativeKey: snapshot.info.Key, ClearRawRect: rect.ClearRawRect, SetSourceCellRect: rect.SetSourceCellRect})
	return nil
}

func (p *TerrainPlan) sealMarkerTrace() error {
	t := p.markerTrace
	if t == nil || len(t.refresh) == 0 {
		p.markerTrace = nil
		return nil
	}
	if p.nativeBefore == nil || p.nativeAfter == nil || len(t.captured) != len(t.refresh) {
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
	h.Write([]byte("R25/MarkerActualCalls/2"))
	for ordinal, r := range t.refresh {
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
		if t.captured[ordinal] == nil {
			return ErrInvalidEdit
		}
		h.Write(t.captured[ordinal].seal[:])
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
	i.RetainedBytes = markerTraceOwnedBytes(t)
	copy(i.TraceKey[:], h.Sum(i.TraceKey[:0]))
	t.info = i
	return p.ValidateMarkerTraceSeal()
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
	// 父trace只共享子项已捕获的正文；完整Native仅保留真实阶段端点。
	for _, s := range p.stages {
		if s.markerTrace != nil {
			if p.markerTrace == nil || s.markerTrace == p.markerTrace {
				return 0, ErrInvalidEdit
			}
			for _, r := range s.markerTrace.captured {
				found := false
				for _, q := range p.markerTrace.captured {
					found = found || r == q
				}
				if !found {
					return 0, ErrInvalidEdit
				}
			}
		}
	}
	owned, e := water.NativePointsOwnedBytes(endpoints[:count])
	if e != nil {
		return 0, e
	}
	base := p.nativeBefore.Info().OwnedBytes
	if owned < base {
		return 0, ErrInvalidEdit
	}
	extra := owned - base
	if p.markerTrace != nil {
		extra, e = historyAdd(extra, p.markerTrace.captureOwned)
		if e != nil {
			return 0, e
		}
	}
	if !nativePrefixScratchFits(d.terrainRuntime.limits.MaxTraceBytes, d.batchRetained, live, extra) {
		return 0, ErrHistoryBudget
	}
	if p.markerTrace != nil {
		if e = p.sealMarkerTrace(); e != nil {
			return 0, e
		}
	}
	for _, s := range p.stages {
		if s.markerTrace == nil {
			continue
		}
		if e = s.sealMarkerTrace(); e != nil {
			return 0, e
		}
	}
	return extra, nil
}
