package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type TerrainCompositeMode uint8

const (
	TerrainCompositeForward TerrainCompositeMode = iota + 1
	TerrainCompositeUndo
	TerrainCompositeRedo
)

type TerrainCompositeSource uint8

const (
	TerrainCompositeCliff TerrainCompositeSource = iota + 1
	TerrainCompositeWaterWrite
	TerrainCompositeWaterPlateau
	TerrainCompositeWaterCliffFlatten
	TerrainCompositeRamp
	TerrainCompositeGround
	TerrainCompositeBlight
	TerrainCompositeNothing
	TerrainCompositeUnnothing
	TerrainCompositeHeight
	TerrainCompositeHistoryReplay
)

type TerrainCompositeOutcome uint8

const (
	TerrainCompositeApplied TerrainCompositeOutcome = iota + 1
	TerrainCompositeSameValueTouched
	TerrainCompositeHeaderOnly
	TerrainCompositeTargetSkipped
	TerrainCompositeLocalRampFailure
)

type TerrainCompositeWriteRole uint8

const (
	TerrainCompositeDirect TerrainCompositeWriteRole = iota + 1
	TerrainCompositeInternalMaterial
	TerrainCompositeCliffRepair
	TerrainCompositeBlightCleanup
	TerrainCompositeSpecialCleanup
	TerrainCompositeHeightLimitRepair
	TerrainCompositeDerivedDisplay
)

type TerrainCompositeInfo struct {
	Mode                                                 TerrainCompositeMode
	DocID, CommandID, StrokeID                           string
	BaseRevision, Revision, Sequence                     uint64
	ProgramKey, StagesKey, MarkerTraceKey                [32]byte
	ProgramStepCount, ActualStageCount, ReplayProofCount uint32
	BeforeOrder, AfterOrder                              uint64
	BeforeNativeKey, AfterNativeKey                      [32]byte
	BeforeSurfaceKey, AfterSurfaceKey                    cliff.Key
	BeforeBlightKey, AfterBlightKey                      blight.Key
	BeforeCatalogKey, AfterCatalogKey                    cliff.Key
	BeforePaletteKey, AfterPaletteKey                    cliff.Key
	BeforeSpecialRuntimeKey, AfterSpecialRuntimeKey      special.Key
	BeforeSpecialAuthorKey, AfterSpecialAuthorKey        special.Key
	BeforeTileQueryKey, AfterTileQueryKey                cliff.Key
	HasWaterBinding                                      bool
	WaterCatalogKey, WaterDefinitionKey                  [32]byte
	BeforeCreated, AfterCreated                          bool
	EnsureCount                                          uint32
	FirstEnsureOrder, LastEnsureOrder                    uint64
}
type TerrainCompositeStageInfo struct {
	Index, ProgramStepIndex                         uint32
	Source                                          TerrainCompositeSource
	Outcome                                         TerrainCompositeOutcome
	ParentStagesKey                                 [32]byte
	DocID, CommandID, StrokeID                      string
	BaseRevision, Revision, Sequence                uint64
	BeforeOrder, AfterOrder                         uint64
	BeforeGroundStamp, AfterGroundStamp             cliff.GroundStamp
	BeforeNativeKey, AfterNativeKey                 [32]byte
	BeforeSurfaceKey, AfterSurfaceKey               cliff.Key
	BeforeBlightKey, AfterBlightKey                 blight.Key
	BeforeCatalogKey, AfterCatalogKey               cliff.Key
	BeforePaletteKey, AfterPaletteKey               cliff.Key
	BeforeSpecialRuntimeKey, AfterSpecialRuntimeKey special.Key
	BeforeSpecialAuthorKey, AfterSpecialAuthorKey   special.Key
	BeforeTileQueryKey, AfterTileQueryKey           cliff.Key
	LocalAuthorChanged                              bool
	HeightTool                                      BrushTool
	WaterOrigin                                     TerrainWaterOrigin
	BeforeCreated, AfterCreated                     bool
	DrawStart, DrawEnd                              uint64
	EnsureStart, EnsureCount                        uint32
}
type TerrainCompositeReplayPoint struct {
	SourceSlot, TargetSlot uint32
	SourceKind             TerrainCompositeSource
	WriteRole              TerrainCompositeWriteRole
	ActualAuthorBits       [7]uint32
	WaterOrigin            TerrainWaterOrigin
}

type compositeProgramStep struct {
	first, count uint32
	source       TerrainCompositeSource
}
type terrainCompositeProof struct {
	authorChanged bool
	info          TerrainCompositeInfo
	stages        []TerrainCompositeStageInfo
	program       []compositeProgramStep
	points        []TerrainCompositeReplayPoint
	writes        []water.NativePointWrite
	nextGrant     *TerrainMaterialGrant
}

func (p *TerrainPlan) CompositeInfo() (TerrainCompositeInfo, bool) {
	if p == nil || p.composite == nil {
		return TerrainCompositeInfo{}, false
	}
	return p.composite.info, true
}
func (p *TerrainPlan) CompositeStageInfo(n int) (TerrainCompositeStageInfo, error) {
	if p == nil || p.composite == nil || n < 0 || n >= len(p.composite.stages) {
		return TerrainCompositeStageInfo{}, ErrInvalidEdit
	}
	return p.composite.stages[n], nil
}
func (p *TerrainPlan) CompositeReplayPoint(n uint32) (TerrainCompositeReplayPoint, error) {
	if p == nil || p.composite == nil || n >= uint32(len(p.composite.points)) {
		return TerrainCompositeReplayPoint{}, ErrInvalidEdit
	}
	return p.composite.points[n], nil
}

// 私有目录已经自有封存；此门只做有限目录和原始位证的只读核对。
func (p *TerrainPlan) ValidateCompositeSeal() error {
	if p == nil {
		return ErrInvalidEdit
	}
	if p.composite == nil {
		if p.info.Kind == TerrainPlanComposite {
			return ErrInvalidEdit
		}
		return nil
	}
	if p.info.Kind != TerrainPlanComposite || len(p.stages) == 0 || len(p.stages) > 5 || len(p.palette.Grants) != 0 {
		return ErrInvalidEdit
	}
	c := p.composite
	i := c.info
	if p.info.AuthorChanged != c.authorChanged || p.next.Revision < p.before.Revision || p.next.Revision-p.before.Revision > 1 || (p.next.Revision != p.before.Revision) != c.authorChanged {
		return ErrInvalidEdit
	}
	if i.DocID != p.info.DocID || i.CommandID != p.info.CommandID || i.BaseRevision != p.info.BaseRevision || i.Revision != p.info.Revision || i.StagesKey != p.info.StagesKey || i.ActualStageCount != uint32(len(p.stages)) || len(c.stages) != len(p.stages) || i.ProgramStepCount != uint32(len(c.program)) || i.ReplayProofCount != uint32(len(c.points)) || p.nativeBefore == nil || p.nativeAfter == nil || i.BeforeNativeKey != p.nativeBefore.Info().Key || i.AfterNativeKey != p.nativeAfter.Info().Key || i.BeforeSurfaceKey != p.info.BeforeSurfaceKey || i.AfterSurfaceKey != p.info.AfterSurfaceKey || i.BeforeOrder != p.info.BeforeOrder || i.AfterOrder != p.info.AfterOrder {
		return ErrInvalidEdit
	}
	if i.Mode != TerrainCompositeForward && (len(p.stages) != 1 || c.stages[0].Source != TerrainCompositeHistoryReplay || !p.info.History || p.info.RandomDraws != 0) {
		return ErrInvalidEdit
	}
	for n, s := range p.stages {
		if s == nil || len(s.stages) != 0 || s.composite != nil || s.nativeBefore == nil || s.nativeAfter == nil {
			return ErrInvalidEdit
		}
		v := c.stages[n]
		if v.Index != uint32(n) || v.ParentStagesKey != i.StagesKey || v.DocID != i.DocID || v.CommandID != i.CommandID || v.StrokeID != i.StrokeID || v.Sequence != i.Sequence || v.BaseRevision != i.BaseRevision || v.Revision != i.Revision || v.BeforeNativeKey != s.nativeBefore.Info().Key || v.AfterNativeKey != s.nativeAfter.Info().Key || v.BeforeSurfaceKey != s.info.BeforeSurfaceKey || v.AfterSurfaceKey != s.info.AfterSurfaceKey || v.BeforeOrder != s.info.BeforeOrder || v.AfterOrder != s.info.AfterOrder || v.AfterOrder <= v.BeforeOrder || v.BeforeGroundStamp != s.before || v.AfterGroundStamp != s.next || s.info.Revision != i.Revision || s.info.BaseRevision != i.BaseRevision || v.ProgramStepIndex >= uint32(len(c.program)) {
			return ErrInvalidEdit
		}
		if n == 0 {
			if v.BeforeNativeKey != i.BeforeNativeKey || v.BeforeSurfaceKey != i.BeforeSurfaceKey || v.BeforeBlightKey != i.BeforeBlightKey || v.BeforeOrder != i.BeforeOrder {
				return ErrInvalidEdit
			}
		} else {
			prev := c.stages[n-1]
			if v.BeforeNativeKey != prev.AfterNativeKey || v.BeforeSurfaceKey != prev.AfterSurfaceKey || v.BeforeBlightKey != prev.AfterBlightKey || v.BeforeCatalogKey != prev.AfterCatalogKey || v.BeforePaletteKey != prev.AfterPaletteKey || v.BeforeTileQueryKey != prev.AfterTileQueryKey || v.BeforeOrder != prev.AfterOrder || v.BeforeGroundStamp != p.next {
				return ErrInvalidEdit
			}
		}
		if v.AfterGroundStamp != p.next || int(v.EnsureStart+v.EnsureCount) > len(p.ensures) {
			return ErrInvalidEdit
		}
		for k := v.EnsureStart; k < v.EnsureStart+v.EnsureCount; k++ {
			if p.ensures[k].Stage != uint32(n) {
				return ErrInvalidEdit
			}
		}
	}
	last := c.stages[len(c.stages)-1]
	if last.AfterNativeKey != i.AfterNativeKey || last.AfterSurfaceKey != i.AfterSurfaceKey || last.AfterBlightKey != i.AfterBlightKey || last.AfterOrder != i.AfterOrder || last.AfterCreated != i.AfterCreated {
		return ErrInvalidEdit
	}
	var stages uint32
	for n, step := range c.program {
		if step.first != stages || step.count > 5-stages {
			return ErrInvalidEdit
		}
		for k := step.first; k < step.first+step.count; k++ {
			if c.stages[k].ProgramStepIndex != uint32(n) {
				return ErrInvalidEdit
			}
		}
		stages += step.count
	}
	if stages != uint32(len(p.stages)) {
		return ErrInvalidEdit
	}
	// 每个根7B变化必须恰等所有真实叶按序fold的首旧末新。
	for _, q := range p.changes {
		var before, after [7]byte
		found := false
		for _, s := range p.stages {
			for _, v := range s.changes {
				if v.Index == q.Index {
					if !found {
						before = v.Before
						found = true
					} else if after != v.Before {
						return ErrInvalidEdit
					}
					after = v.After
				}
			}
		}
		if !found || before != q.Before || after != q.After || before == after {
			return ErrInvalidEdit
		}
	}
	for _, s := range p.stages {
		for _, q := range s.changes {
			first, last := q.Before, q.After
			seen := false
			for _, child := range p.stages {
				for _, v := range child.changes {
					if v.Index == q.Index {
						if !seen {
							first = v.Before
							seen = true
						}
						last = v.After
					}
				}
			}
			if first != last {
				present := false
				for _, v := range p.changes {
					if v.Index == q.Index && v.Before == first && v.After == last {
						present = true
						break
					}
				}
				if !present {
					return ErrInvalidEdit
				}
			}
		}
	}
	for _, v := range c.points {
		if v.SourceKind < TerrainCompositeCliff || v.SourceKind > TerrainCompositeHistoryReplay || v.WriteRole < TerrainCompositeDirect || v.WriteRole > TerrainCompositeDerivedDisplay {
			return ErrInvalidEdit
		}
		for n, m := range v.ActualAuthorBits {
			if m&^compositeAuthorMasks[n] != 0 {
				return ErrInvalidEdit
			}
		}
	}
	for _, w := range c.writes {
		for n, m := range compositeAuthorMasks {
			changed := nativeAuthorChangedBits(w.Before, w.After, n) & m
			var allowed uint32
			for _, v := range c.points {
				if v.TargetSlot == w.TargetSlot {
					allowed |= v.ActualAuthorBits[n]
				}
			}
			if changed&^allowed != 0 {
				return ErrInvalidEdit
			}
		}
	}
	if e := p.validateCompositePaletteFold(); e != nil {
		return e
	}
	return p.ValidateMarkerTraceSeal()
}

func (p *TerrainPlan) validateCompositePaletteFold() error {
	first, last := p.stages[0], p.stages[len(p.stages)-1]
	if p.palette.BeforePaletteKey != first.palette.BeforePaletteKey || p.palette.AfterPaletteKey != last.palette.AfterPaletteKey || p.palette.BeforeCount != first.palette.BeforeCount || p.palette.UniverseKey != first.palette.UniverseKey || len(p.palette.AfterGroundIDs) != len(last.palette.AfterGroundIDs) || uint32(len(p.palette.AfterGroundIDs)) != p.surface.Next.RuntimeGroundCount() {
		return ErrInvalidEdit
	}
	cursor := 0
	for n, s := range p.stages {
		if s.palette.UniverseKey != p.palette.UniverseKey || len(s.palette.Grants) != len(s.palette.Appended) || uint64(s.palette.BeforeCount)+uint64(len(s.palette.Appended)) != uint64(len(s.palette.AfterGroundIDs)) {
			return ErrInvalidEdit
		}
		if n > 0 {
			prev := p.stages[n-1]
			if s.palette.BeforePaletteKey != prev.palette.AfterPaletteKey || int(s.palette.BeforeCount) != len(prev.palette.AfterGroundIDs) {
				return ErrInvalidEdit
			}
			for k, id := range prev.palette.AfterGroundIDs {
				if s.palette.AfterGroundIDs[k] != id {
					return ErrInvalidEdit
				}
			}
		}
		for k, a := range s.palette.Appended {
			if cursor >= len(p.palette.Appended) || p.palette.Appended[cursor] != a || a.FullIndex != s.palette.BeforeCount+uint32(k) || int(a.FullIndex) >= len(s.palette.AfterGroundIDs) || s.palette.AfterGroundIDs[a.FullIndex] != a.GroundID || s.palette.Grants[k] == nil {
				return ErrInvalidEdit
			}
			g := s.palette.Grants[k]
			v := g.info
			if g.universe == nil || v.DocID != p.info.DocID || v.BeforePaletteKey != s.palette.BeforePaletteKey || v.UniverseKey != s.palette.UniverseKey || v.GroundID != a.GroundID || v.SourceKey != a.SourceKey || v.ObjectKey != a.ObjectKey || v.TextureKey != a.TextureKey || v.ProfileKey != a.ProfileKey || g.universe.info.Key != v.UniverseKey {
				return ErrInvalidEdit
			}
			cursor++
		}
	}
	if cursor != len(p.palette.Appended) {
		return ErrInvalidEdit
	}
	for n, id := range p.palette.AfterGroundIDs {
		if id != last.palette.AfterGroundIDs[n] {
			return ErrInvalidEdit
		}
		row, e := p.surface.Next.RuntimeGround(uint32(n))
		if e != nil || [4]byte(row.ID) != id {
			return ErrInvalidEdit
		}
	}
	return nil
}

func compositeStageInfo(p *TerrainPlan, n, step uint32, a compositeAuthorStage) TerrainCompositeStageInfo {
	i := TerrainCompositeStageInfo{Index: n, ProgramStepIndex: step, Source: a.source, Outcome: a.outcome, DocID: p.info.DocID, CommandID: p.info.CommandID, BaseRevision: p.info.BaseRevision, Revision: p.info.Revision, BeforeOrder: p.info.BeforeOrder, AfterOrder: p.info.AfterOrder, BeforeGroundStamp: p.before, AfterGroundStamp: p.next, BeforeNativeKey: p.nativeBefore.Info().Key, AfterNativeKey: p.nativeAfter.Info().Key, BeforeSurfaceKey: p.info.BeforeSurfaceKey, AfterSurfaceKey: p.info.AfterSurfaceKey, BeforeBlightKey: p.info.BeforeBlightKey, AfterBlightKey: p.info.AfterBlightKey, BeforeCatalogKey: p.catalogBefore.Info().Key, AfterCatalogKey: p.catalogAfter.Info().Key, BeforePaletteKey: p.info.BeforePaletteKey, AfterPaletteKey: p.info.AfterPaletteKey, LocalAuthorChanged: p.info.AuthorChanged, HeightTool: a.height, WaterOrigin: a.origin, BeforeCreated: a.created, AfterCreated: a.created, DrawStart: a.drawStart, DrawEnd: a.drawEnd}
	if p.waterInfo != nil {
		i.BeforeCreated = p.waterInfo.BeforeCreated
		i.AfterCreated = p.waterInfo.AfterCreated
	}
	i.BeforeTileQueryKey = p.schedule.Before.Key
	if p.surface.Next != nil {
		i.AfterTileQueryKey = p.surface.Next.NativeTileQueryInfo().StateKey
	}
	if p.specialTransition != nil {
		t := p.specialTransition.info
		i.BeforeSpecialRuntimeKey = t.BeforeRuntimeKey
		i.AfterSpecialRuntimeKey = t.AfterRuntimeKey
		i.BeforeSpecialAuthorKey = t.BeforeAuthorKey
		i.AfterSpecialAuthorKey = t.AfterAuthorKey
	} else if r := p.surface.Next.SpecialRuntime(); r != nil {
		i.BeforeSpecialRuntimeKey = r.Info().Key
		i.AfterSpecialRuntimeKey = r.Info().Key
		i.BeforeSpecialAuthorKey = r.AuthorKey()
		i.AfterSpecialAuthorKey = r.AuthorKey()
	}
	return i
}

func (d *Document) finishComposite(meta Meta, s *brushSession, req BrushStamp, before *terrainRuntime, native *water.NativePointView, children []*TerrainPlan, infos []TerrainCompositeStageInfo, program []compositeProgramStep, authored []compositeAuthorStage, draws uint64) (*TerrainPlan, error) {
	first, last := children[0], children[len(children)-1]
	p := &TerrainPlan{stages: children, nativeBefore: native, nativeAfter: last.nativeAfter, ground: first.ground, before: first.before, next: last.next, surface: last.surface, blight: last.blight, schedule: last.schedule, catalogBefore: first.catalogBefore, catalogAfter: last.catalogAfter, cliffPalette: first.cliffPalette, budgetBefore: first.budgetBefore, budgetAfter: last.budgetAfter}
	p.info = last.info
	p.info.Kind = TerrainPlanComposite
	p.info.BaseRevision = meta.ExpectedRevision
	p.info.RandomDraws = draws
	p.info.BeforeSurfaceKey = first.info.BeforeSurfaceKey
	p.info.BeforeBlightKey = first.info.BeforeBlightKey
	p.info.BeforeLayerKey = first.info.BeforeLayerKey
	p.info.BeforeAuthorKey = first.info.BeforeAuthorKey
	p.info.BeforePaletteKey = first.info.BeforePaletteKey
	p.info.BeforeSchedule = first.info.BeforeSchedule
	p.info.BeforeOrder = first.info.BeforeOrder
	p.info.CatalogKey = first.info.CatalogKey
	p.info.RuntimeChanged = true
	p.info.NativeMaintenance = true
	p.palette = last.palette
	p.palette.BeforeCount = first.palette.BeforeCount
	p.palette.BeforePaletteKey = first.palette.BeforePaletteKey
	p.palette.Appended = nil
	p.palette.Grants = nil
	pointIDs := map[cliff.PointID]bool{}
	points, cells, chunks := map[cliff.PointID]bool{}, map[cliff.CellID]bool{}, map[cliff.ChunkID]bool{}
	var proofUpper, recordUpper uint64
	for n, child := range children {
		recordUpper += uint64(len(child.changes) + len(child.points) + len(child.surface.PointNormals) + len(child.surface.DisplayDelta))
		if n < len(authored) {
			proofUpper += uint64(len(authored[n].proof))
		}
	}
	proofBytes, e := historyMul(proofUpper, uint64(compositeProofBytes))
	if e != nil {
		return nil, e
	}
	recordBytes, e := historyMul(recordUpper*2, uint64(nativeHistoryRecordBytes))
	if e != nil {
		return nil, e
	}
	if proofBytes > ^uint64(0)-recordBytes || recordBytes+proofBytes > ^uint64(0)-8192 {
		return nil, ErrHistoryBudget
	}
	if e = d.preflightDocWorkspace(0, recordBytes+proofBytes+8192); e != nil {
		return nil, e
	}
	c := &terrainCompositeProof{stages: infos, program: append([]compositeProgramStep(nil), program...), points: make([]TerrainCompositeReplayPoint, 0, int(proofUpper))}
	p.composite = c
	for n, child := range children {
		p.palette.Appended = append(p.palette.Appended, child.palette.Appended...)
		for _, q := range child.changes {
			pointIDs[q.Index] = true
		}
		for _, q := range child.points {
			points[q] = true
		}
		for _, q := range child.cells {
			cells[q] = true
		}
		for _, q := range child.chunks {
			chunks[q] = true
		}
		infos[n].BeforeTileQueryKey = before.surface.NativeTileQueryInfo().StateKey
		if n > 0 {
			infos[n].BeforeTileQueryKey = infos[n-1].AfterTileQueryKey
		}
		infos[n].EnsureStart = uint32(len(p.ensures))
		infos[n].EnsureCount = uint32(len(child.ensures))
		p.ensures = append(p.ensures, child.ensures...)
		if n < len(authored) {
			c.points = mergeCompositeProof(c.points, authored[n].proof)
		}
		if child.markerTrace != nil {
			if p.markerTrace == nil {
				p.markerTrace = &terrainMarkerTrace{}
			}
			for _, r := range child.markerTrace.refresh {
				rect := cliff.MarkerRefreshRect{ClearRawRect: r.ClearRawRect, SetSourceCellRect: r.SetSourceCellRect}
				capture, e := child.MarkerRefreshC0(r.Ordinal)
				if e != nil {
					return nil, e
				}
				upper, e := markerAppendMetadataUpper(p.markerTrace, capture.Info())
				if e != nil {
					return nil, e
				}
				if e = d.preflightDocWorkspace(markerTraceMetadataBytes(p.markerTrace), upper); e != nil {
					return nil, e
				}
				if e = appendCapturedMarkerRefresh(p.markerTrace, r.Source, uint32(n), r.BeforeOrder, r.AfterOrder, r.SourceTraceKey, capture, rect); e != nil {
					return nil, e
				}
			}
		}
	}
	for id := range pointIDs {
		a, e := native.AuthorPoint(uint32(id))
		if e != nil {
			return nil, e
		}
		b, e := p.nativeAfter.AuthorPoint(uint32(id))
		if e != nil {
			return nil, e
		}
		if a != b {
			p.changes = append(p.changes, cliff.PointChange{Index: id, Before: a, After: b})
		}
	}
	sort.Slice(p.changes, func(a, b int) bool { return p.changes[a].Index < p.changes[b].Index })
	p.points = sortedCliffPoints(points)
	for id := range cells {
		p.cells = append(p.cells, id)
	}
	for id := range chunks {
		p.chunks = append(p.chunks, id)
	}
	sort.Slice(p.cells, func(a, b int) bool { return p.cells[a] < p.cells[b] })
	sort.Slice(p.chunks, func(a, b int) bool { return p.chunks[a] < p.chunks[b] })
	writes, e := p.nativeAfter.Changes(native, d.nativeLimits())
	if e != nil {
		return nil, e
	}
	c.writes = writes
	changed := len(p.changes) > 0 || len(p.palette.Appended) > 0 || len(p.cliffPalette.Appended) > 0 || compositeNativePayload(writes)
	if t := d.specialPending; t != nil {
		if e = d.sealSpecialTransition(p, t.before, t.after, t.events); e != nil {
			return nil, e
		}
		changed = changed || d.effectiveSpecialTailKey(t.beforeCanonical, [32]byte(t.before.AuthorKey())) != d.effectiveSpecialTailKey(t.beforeCanonical || t.structural, [32]byte(t.after.AuthorKey()))
	}
	p.info.AuthorChanged = changed
	c.authorChanged = changed
	if p.specialTransition != nil {
		p.specialTransition.info.AuthorChanged = changed
	}
	mergeWaterStagePatches(p)
	p.info.SurfaceCost.ExportBytes = p.surface.Next.SelectedExportBytes(p.surface.Touched)
	p.info.BlightCost.ExportBytes = p.blight.Next.SelectedExportBytes(p.blight.ChangedChunks) + p.blight.Next.SelectedExportBytes(p.blight.RemovedChunks)
	p.schedule.Before = first.schedule.Before
	ci := TerrainCompositeInfo{Mode: TerrainCompositeForward, DocID: p.info.DocID, CommandID: p.info.CommandID, StrokeID: req.StrokeID, BaseRevision: p.info.BaseRevision, Revision: p.info.Revision, Sequence: req.Sequence, ProgramStepCount: uint32(len(program)), ActualStageCount: uint32(len(children)), ReplayProofCount: uint32(len(c.points)), BeforeOrder: p.info.BeforeOrder, AfterOrder: p.info.AfterOrder, BeforeNativeKey: native.Info().Key, AfterNativeKey: p.nativeAfter.Info().Key, BeforeSurfaceKey: p.info.BeforeSurfaceKey, AfterSurfaceKey: p.info.AfterSurfaceKey, BeforeBlightKey: p.info.BeforeBlightKey, AfterBlightKey: p.info.AfterBlightKey, BeforeCatalogKey: p.catalogBefore.Info().Key, AfterCatalogKey: p.catalogAfter.Info().Key, BeforePaletteKey: p.info.BeforePaletteKey, AfterPaletteKey: p.info.AfterPaletteKey, BeforeTileQueryKey: before.surface.NativeTileQueryInfo().StateKey, AfterTileQueryKey: p.surface.Next.NativeTileQueryInfo().StateKey, BeforeCreated: before.waterCreated, AfterCreated: infos[len(infos)-1].AfterCreated, EnsureCount: uint32(len(p.ensures))}
	if before.water != nil {
		ci.HasWaterBinding = true
		ci.WaterCatalogKey = before.water.CatalogKey
		ci.WaterDefinitionKey = before.water.DefinitionKey
	}
	if len(p.ensures) > 0 {
		ci.FirstEnsureOrder = infos[p.ensures[0].Stage].AfterOrder
		ci.LastEnsureOrder = infos[p.ensures[len(p.ensures)-1].Stage].AfterOrder
	}
	if p.specialTransition != nil {
		t := p.specialTransition.info
		ci.BeforeSpecialRuntimeKey = t.BeforeRuntimeKey
		ci.AfterSpecialRuntimeKey = t.AfterRuntimeKey
		ci.BeforeSpecialAuthorKey = t.BeforeAuthorKey
		ci.AfterSpecialAuthorKey = t.AfterAuthorKey
	}
	h := sha256.New()
	h.Write([]byte("R25/CompositeProgram/1"))
	for _, v := range program {
		var b [12]byte
		binary.LittleEndian.PutUint32(b[:], v.first)
		binary.LittleEndian.PutUint32(b[4:], v.count)
		binary.LittleEndian.PutUint32(b[8:], uint32(v.source))
		h.Write(b[:])
	}
	copy(ci.ProgramKey[:], h.Sum(nil))
	h = sha256.New()
	h.Write([]byte("R25/CompositeStages/1"))
	h.Write(ci.ProgramKey[:])
	for _, v := range infos {
		h.Write(v.BeforeNativeKey[:])
		h.Write(v.AfterNativeKey[:])
		h.Write(v.BeforeSurfaceKey[:])
		h.Write(v.AfterSurfaceKey[:])
		h.Write([]byte{byte(v.Source), byte(v.Outcome)})
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], v.AfterOrder)
		h.Write(b[:])
	}
	copy(ci.StagesKey[:], h.Sum(nil))
	p.info.StagesKey = ci.StagesKey
	c.info = ci
	for n := range c.stages {
		c.stages[n].ParentStagesKey = ci.StagesKey
		c.stages[n].StrokeID = req.StrokeID
		c.stages[n].Sequence = req.Sequence
	}
	if e = p.sealMarkerTrace(); e != nil {
		return nil, e
	}
	if p.markerTrace != nil {
		c.info.MarkerTraceKey = p.markerTrace.info.TraceKey
	}
	if s != nil && s.begin.MaterialGrant != nil {
		if d.historyAttempt != nil {
			if e = d.historyAttempt.hold(uint64(unsafe.Sizeof(TerrainMaterialGrant{}))); e != nil {
				return nil, e
			}
		}
		c.nextGrant, e = before.materials.Grant(d.id, p.surface.Next.PaletteKey(), s.begin.MaterialGrant.info.GroundID)
		if e != nil {
			return nil, e
		}
	}
	// 第一遍只是私有派生草案；净零须由调用者以原Next重新规划后才可发布seal。
	if !changed && p.next.Revision != p.before.Revision {
		return p, nil
	}
	if e = p.ValidateCompositeSeal(); e != nil {
		return nil, e
	}
	return p, nil
}

// 净零只重建派生许可，不再调用作者/RNG；真实调用目录和同值touch保持。
func (d *Document) replanCompositeNetZero(meta Meta, s *brushSession, req BrushStamp, authored []compositeAuthorStage, program []compositeProgramStep, before *terrainRuntime, native *water.NativePointView, path *pathingState, draws uint64) (*TerrainPlan, *pathingPlan, error) {
	current := *before
	d.terrainRuntime = &current
	d.nativePoints = native
	next := before.surface.Info().GroundStamp
	batch, e := cliff.BeginCompositeAuthorBatch(before.surface, next)
	if e != nil {
		return nil, nil, e
	}
	d.terrainBatch, d.terrainBatchNext = batch, next
	copyPath := *path
	copyPath.pages = append([][]pathingCell(nil), path.pages...)
	d.pathing = &copyPath
	combined := newPathingPlan(path, max(1, int(min(d.historyLimit/16, 1<<20))))
	var stages []*TerrainPlan
	var infos []TerrainCompositeStageInfo
	for n, a := range authored {
		d.pendingNative = a.native
		d.pendingCliff = a.cliffDelta
		if t := d.specialPending; t != nil {
			t.planAfter = a.special
			t.planEvents = a.events
		}
		m := meta
		m.TerrainOrder = before.surface.ScheduleInfo().Order + uint64(n) + 1
		if meta.TerrainOrder != 0 {
			m.TerrainOrder = meta.TerrainOrder + uint64(n)
		}
		p, e := d.planTerrain(m, a.points, len(a.points) > 0, &a.work, a.drawEnd-a.drawStart)
		if e != nil {
			return nil, nil, e
		}
		part, e := d.planPathingWorkWithHeightAuthor(a.points, nil, nil, nil, nil, &a.work, a.source == TerrainCompositeHeight)
		if e != nil {
			return nil, nil, e
		}
		if e = d.bindTerrainPathing(p, part, &a.work); e != nil {
			return nil, nil, e
		}
		if e = batch.RebindCurrent(p.surface.Next); e != nil {
			return nil, nil, e
		}
		if part != nil {
			for index := range part.before {
				if _, ok := combined.before[index]; !ok {
					combined.before[index] = pathingDisk(path.cell(index).layers, 3)
				}
			}
			for id, page := range part.pages {
				combined.pages[id] = page
			}
			combined.touched = combined.touched || part.touched
			d.installPathing(part)
		}
		p.ensures = append([]TerrainWaterEnsure(nil), a.ensures...)
		for j := range p.ensures {
			p.ensures[j].Stage = uint32(n)
		}
		if p.waterInfo != nil {
			p.waterInfo.Origin = a.origin
			p.waterInfo.AfterCreated = a.created
		}
		if len(a.markers) > 0 || a.marker != nil {
			p.markerTrace = &terrainMarkerTrace{}
			rects := a.markers
			if a.marker != nil {
				rects = append(rects, *a.marker)
			}
			read := a.markerNative
			if read == nil {
				read = p.nativeAfter
			}
			for _, rect := range rects {
				upper, e := markerAppendUpper(p.markerTrace, read, rect)
				if e != nil {
					return nil, nil, e
				}
				if e = d.preflightDocWorkspace(markerTraceOwnedBytes(p.markerTrace), upper); e != nil {
					return nil, nil, e
				}
				if e = appendMarkerRefresh(p.markerTrace, TerrainMarkerNothingImmediate, TerrainMarkerNoLeaf, p.info.BeforeOrder, p.info.AfterOrder, [32]byte(a.work.TraceKey), read, rect); e != nil {
					return nil, nil, e
				}
			}
			if e = p.sealMarkerTrace(); e != nil {
				return nil, nil, e
			}
		}
		step := uint32(0)
		for j, q := range program {
			if uint32(n) >= q.first && uint32(n) < q.first+q.count {
				step = uint32(j)
				break
			}
		}
		infos = append(infos, compositeStageInfo(p, uint32(n), step, a))
		stages = append(stages, p)
		current.surface, current.blight, current.catalog, current.waterCreated = p.surface.Next, p.blight.Next, p.catalogAfter, a.created
		d.nativePoints = p.nativeAfter
		d.nativeCompleted = append(d.nativeCompleted, p.nativeAfter)
		if p.info.RetainedBytes > ^uint64(0)-d.batchRetained {
			return nil, nil, ErrHistoryBudget
		}
		d.batchRetained += p.info.RetainedBytes
	}
	p, e := d.finishComposite(meta, s, req, before, native, stages, infos, program, authored, draws)
	return p, combined, e
}

func compositeProofMetadata(c *terrainCompositeProof) uint64 {
	if c == nil {
		return 0
	}
	return uint64(unsafe.Sizeof(*c)) + uint64(cap(c.stages))*uint64(unsafe.Sizeof(TerrainCompositeStageInfo{})) + uint64(cap(c.program))*uint64(unsafe.Sizeof(compositeProgramStep{})) + uint64(cap(c.points))*uint64(compositeProofBytes) + uint64(cap(c.writes))*uint64(nativeHistoryRecordBytes)
}

func terrainPlanMetadata(p *TerrainPlan) uint64 {
	n := uint64(unsafe.Sizeof(*p)) + uint64(cap(p.cliffPalette.AfterCliffIDs))*4 + uint64(cap(p.cliffPalette.Appended))*uint64(unsafe.Sizeof(TerrainCliffPaletteAppend{})) + uint64(cap(p.ensures))*uint64(unsafe.Sizeof(TerrainWaterEnsure{})) + uint64(cap(p.changes))*uint64(unsafe.Sizeof(cliff.PointChange{})) + uint64(cap(p.points)+cap(p.cells)+cap(p.chunks))*4 + surfacePatchBytes(p.surface) + blightPatchBytes(p.blight) + paletteBytes(p.palette) + scheduleListBytes(p.schedule) + p.specialTransition.retainedBytes()
	if p.waterInfo != nil {
		n += uint64(unsafe.Sizeof(*p.waterInfo))
	}
	if p.topology != nil {
		n += p.topology.RetainedMetadataBytes()
	}
	if p.markerTrace != nil {
		n += markerTraceMetadataBytes(p.markerTrace)
	}
	return n
}

func (p *TerrainPlan) validateCompositeStages(before *cliff.State, beforeBlight *blight.State) error {
	if e := p.ValidateCompositeSeal(); e != nil {
		return e
	}
	s, b := before, beforeBlight
	for _, child := range p.stages {
		view := water.GroundView{Width: s.Layout().Info().Width, Height: s.Layout().Info().Height, Native: child.nativeAfter, Deformation: water.GroundDeformationInactive}
		in := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: child.before, Ground: child.ground, View: view}, Next: child.next, Changes: child.changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
		if e := child.Validate(s, b, in, s.TopologyCatalogKey()); e != nil {
			return e
		}
		s, b = child.surface.Next, child.blight.Next
	}
	if s != p.surface.Next || b != p.blight.Next {
		return ErrInvalidEdit
	}
	return nil
}
