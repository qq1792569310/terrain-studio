package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

type TerrainPlanKind uint8

const (
	TerrainPlanHeightMaterial TerrainPlanKind = iota + 1
	TerrainPlanTopology
	TerrainPlanStampOnly
	TerrainPlanRamp
	TerrainPlanWater
	TerrainPlanSpecial
	TerrainPlanComposite
)

type TerrainEventKind uint8

const (
	TerrainEventAuthor TerrainEventKind = iota + 1
	TerrainEventMaintenance
)

// TerrainHistorySource只由已接纳作者入栈时封存，不能从回放净位或调度Kind推断。
type TerrainHistorySource uint8

const (
	TerrainHistoryUnknown TerrainHistorySource = iota
	TerrainHistoryHeightMaterial
	TerrainHistoryTopology
	TerrainHistoryRamp
	TerrainHistoryRawHeight
	TerrainHistoryWater
	TerrainHistorySpecial
	TerrainHistoryComposite
)

type TerrainPlanInfo struct {
	StagesKey                                        [32]byte
	DocID, CommandID                                 string
	BaseRevision, Revision                           uint64
	Kind                                             TerrainPlanKind
	CatalogKey                                       cliff.Key
	BeforeSurfaceKey, AfterSurfaceKey                cliff.Key
	BeforeBlightKey, AfterBlightKey                  blight.Key
	BeforeLayerKey, AfterLayerKey                    special.Key
	TraceKey                                         [32]byte
	AuthorChanged, RuntimeChanged, NativeMaintenance bool
	SurfaceCost                                      cliff.Cost
	BlightCost                                       blight.Cost
	RandomDraws, RetainedBytes, ExportBytes          uint64
	EventKind                                        TerrainEventKind
	BeforeOrder, AfterOrder                          uint64
	BeforeAuthorKey, AfterAuthorKey                  cliff.Key
	BeforePaletteKey, AfterPaletteKey                cliff.Key
	MaterialUniverseKey, CommittedScopeKey           cliff.Key
	BeforeSchedule, AfterSchedule                    cliff.ScheduleSummary
	Ramp                                             bool
	// HistorySource保原作者类别；History只说明正在回放，零来源保持保守。
	History       bool
	HistorySource TerrainHistorySource
}
type TerrainPlan struct {
	composite                   *terrainCompositeProof
	markerTrace                 *terrainMarkerTrace
	specialTransition           *SpecialTransition
	ground                      *water.GroundDefinition
	stages                      []*TerrainPlan
	nativeBefore, nativeAfter   *water.NativePointView
	waterInfo                   *TerrainWaterPlanInfo
	ensures                     []TerrainWaterEnsure
	cliffPalette                TerrainCliffPaletteDelta
	catalogBefore, catalogAfter *cliff.TopologyCatalog
	info                        TerrainPlanInfo
	before, next                cliff.GroundStamp
	surface                     cliff.HeightPatch
	blight                      blight.Patch
	topology                    *cliff.TopologyPlan
	changes                     []cliff.PointChange
	points                      []cliff.PointID
	cells                       []cliff.CellID
	chunks                      []cliff.ChunkID
	palette                     TerrainPaletteDelta
	schedule                    cliff.SchedulePatch
	budgetBefore                TerrainBudgetCosts
	budgetAfter                 TerrainBudgetCosts
	blightNewBytes              uint64
	blightBudgetReady           bool
	renderBudget                TerrainRenderBudget
}
type TerrainRenderBudget struct{ GroundChunks, WaterChunks, SurfaceExportBytes, BlightExportBytes, RetireReferenceCount uint64 }

func (p *TerrainPlan) BudgetRenderWork() TerrainRenderBudget {
	if p == nil {
		return TerrainRenderBudget{}
	}
	return p.renderBudget
}

// 成本小值与opaque计划的真实前后键一起封存，不持有旧根或接收客户端填值。
type TerrainBudgetCosts struct {
	NativeOwnedBytes   uint64
	SurfaceOwnedBytes  uint64
	BlightOwnedBytes   uint64
	DocumentOwnedBytes uint64
}

type TerrainBudgetRoot struct {
	NativePoints *water.NativePointView
	Surface      *cliff.State
	Blight       *blight.State
}

func (p *TerrainPlan) BudgetBeforeCosts() TerrainBudgetCosts {
	if p == nil {
		return TerrainBudgetCosts{}
	}
	return p.budgetBefore
}
func (p *TerrainPlan) BudgetAfterCosts() TerrainBudgetCosts {
	if p == nil {
		return TerrainBudgetCosts{}
	}
	return p.budgetAfter
}

// 导出域只含本Plan实际触达的正文；规范getter bundle另由Info.ExportBytes计费。
func (p *TerrainPlan) BudgetExportCosts() TerrainBudgetCosts {
	if p == nil {
		return TerrainBudgetCosts{}
	}
	return TerrainBudgetCosts{SurfaceOwnedBytes: p.info.SurfaceCost.ExportBytes, BlightOwnedBytes: p.info.BlightCost.ExportBytes}
}

// 仅接纳有界的accepted/旧CP根；尾After必须由调用方以R计，不能再放入此并集。
func TerrainRootsOwnedBytes(roots []TerrainBudgetRoot) (uint64, error) {
	return terrainRootsOwnedBytes(roots, nil)
}

// 宿主先核真实目录quote和全部持有量；回调只活在本次量测栈内。
// quote为崖并集目录加荒芜按布局与不同根数计的去重目录，调用方在并集前持有，返回即释放，不进入R或Owned正文。
func TerrainRootsOwnedBytesWithWorkspace(roots []TerrainBudgetRoot, check func(workspace uint64) error) (uint64, error) {
	return terrainRootsOwnedBytes(roots, check)
}

func terrainRootsOwnedBytes(roots []TerrainBudgetRoot, check func(workspace uint64) error) (uint64, error) {
	if len(roots) > 16 {
		return 0, ErrHistoryBudget
	}
	var surfaces [32]*cliff.State
	var blights [16]*blight.State
	var nativeRoots [32]*water.NativePointView
	s, b, native := surfaces[:0], blights[:0], nativeRoots[:0]
	var stamp cliff.GroundStamp
	var layout, catalog cliff.Key
	firstSurface := true
	for _, r := range roots {
		if r.NativePoints != nil {
			native = append(native, r.NativePoints)
		}
		if r.Surface == nil && r.Blight == nil && r.NativePoints != nil {
			continue
		}
		if r.Surface == nil || r.Blight == nil || r.Blight.Info().SurfaceKey != r.Surface.Info().Key {
			return 0, ErrInvalidEdit
		}
		info := r.Surface.Info()
		if firstSurface {
			firstSurface = false
			stamp, layout, catalog = info.GroundStamp, info.LayoutKey, r.Surface.TopologyCatalogKey()
		} else if info.GroundStamp.DocumentID != stamp.DocumentID || info.GroundStamp.SourceSHA != stamp.SourceSHA || info.LayoutKey != layout || (r.Surface.TopologyCatalogKey() != catalog && !s[0].TopologyCatalog().PrefixCompatible(r.Surface.TopologyCatalog()) && !s[0].TopologyCatalog().RewriteCompatible(r.Surface.TopologyCatalog())) {
			// 作者崖表整表替换/删除后，同universe前后目录不再互为前缀，仍是同一文档的合法根。
			return 0, ErrInvalidEdit
		}
		s = append(s, r.Surface, r.Blight.SurfaceRoot())
		if r.Surface.NativePoints() != nil {
			native = append(native, r.Surface.NativePoints())
		}
		b = append(b, r.Blight)
	}
	var x uint64
	var e error
	var workspace uint64
	// 有报价时census与随后的字节遍历共用。
	var census *cliff.OwnedCensus
	if check != nil {
		if len(s) > 0 {
			census, e = cliff.NewOwnedUnionCensus(s)
			if e != nil {
				return 0, e
			}
			workspace = census.Workspace()
		}
		// R86d：荒芜份额按本图布局与不同meta根、块根数报价，替代原固定2MiB。
		quoted, e := historyAdd(workspace, blight.OwnedUnionWorkspace(b))
		if e != nil {
			return 0, e
		}
		if e := check(quoted); e != nil {
			return 0, e
		}
	}
	if len(s) > 0 {
		if check == nil {
			x, e = cliff.OwnedUnionBytes(s)
		} else {
			x, e = census.UnionBytes(workspace)
		}
	}
	if e != nil {
		return 0, e
	}
	var y uint64
	if len(b) > 0 {
		y, e = blight.OwnedUnionBytes(b)
	}
	if e != nil {
		return 0, e
	}
	if x > ^uint64(0)-y {
		return 0, ErrHistoryBudget
	}
	n, e := water.NativePointsOwnedBytes(native)
	if e != nil {
		return 0, e
	}
	if n > ^uint64(0)-x-y {
		return 0, ErrHistoryBudget
	}
	return x + y + n, nil
}

func (p *TerrainPlan) PaletteDelta() TerrainPaletteDelta {
	if p == nil {
		return TerrainPaletteDelta{}
	}
	return clonePaletteDelta(p.palette)
}

func (p *TerrainPlan) SchedulePatch() cliff.SchedulePatch {
	if p == nil {
		return cliff.SchedulePatch{}
	}
	v := p.schedule
	v.Executions = append([]cliff.ScheduleExecution(nil), v.Executions...)
	v.Surface = p.SurfacePatch()
	v.Rebuilt = append([]cliff.ChunkID(nil), v.Rebuilt...)
	v.Destroyed = append([]cliff.ChunkID(nil), v.Destroyed...)
	v.CacheCreated = append([]cliff.ChunkID(nil), v.CacheCreated...)
	v.CacheRetired = append([]cliff.ChunkID(nil), v.CacheRetired...)
	v.Touched = append([]cliff.ChunkID(nil), v.Touched...)
	v.PathingChunks = append([]cliff.ChunkID(nil), v.PathingChunks...)
	v.BlightChunks = append([]cliff.ChunkID(nil), v.BlightChunks...)
	v.Actions = append([]cliff.ScheduleAction(nil), v.Actions...)
	return v
}

func (p *TerrainPlan) Info() TerrainPlanInfo {
	if p == nil {
		return TerrainPlanInfo{}
	}
	return p.info
}
func (p *TerrainPlan) AfterSurface() *cliff.State {
	if p == nil {
		return nil
	}
	return p.surface.Next
}
func (p *TerrainPlan) AfterBlight() *blight.State {
	if p == nil {
		return nil
	}
	return p.blight.Next
}
func (p *TerrainPlan) Topology() *cliff.TopologyPlan {
	if p == nil {
		return nil
	}
	return p.topology
}
func (p *TerrainPlan) SurfacePatch() cliff.HeightPatch {
	if p == nil {
		return cliff.HeightPatch{}
	}
	v := p.surface
	v.NativeVisits = append([]cliff.ChunkID(nil), v.NativeVisits...)
	v.ReverseVisits = append([]cliff.ChunkID(nil), v.ReverseVisits...)
	v.Touched = append([]cliff.ChunkID(nil), v.Touched...)
	v.PointNormals = append([]cliff.PointNormalChange(nil), v.PointNormals...)
	v.ChangedSurfaceCells = append([]cliff.CellID(nil), v.ChangedSurfaceCells...)
	v.DisplayDelta = append([]cliff.DisplayTile(nil), v.DisplayDelta...)
	return v
}
func (p *TerrainPlan) BlightPatch() blight.Patch {
	if p == nil {
		return blight.Patch{}
	}
	v := p.blight
	v.NativeVisits = append([]cliff.ChunkID(nil), v.NativeVisits...)
	v.ReverseVisits = append([]cliff.ChunkID(nil), v.ReverseVisits...)
	v.ConsideredChunks = append([]cliff.ChunkID(nil), v.ConsideredChunks...)
	v.ChangedChunks = append([]cliff.ChunkID(nil), v.ChangedChunks...)
	v.RemovedChunks = append([]cliff.ChunkID(nil), v.RemovedChunks...)
	v.ChangedCells = append([]cliff.CellID(nil), v.ChangedCells...)
	return v
}
func (p *TerrainPlan) QualificationPoints(yield func(cliff.PointID) error) error {
	if p == nil || yield == nil {
		return ErrInvalidEdit
	}
	for _, q := range p.points {
		if e := yield(q); e != nil {
			return e
		}
	}
	return nil
}
func (p *TerrainPlan) QualificationCells(yield func(cliff.CellID) error) error {
	if p == nil || yield == nil {
		return ErrInvalidEdit
	}
	for _, q := range p.cells {
		if e := yield(q); e != nil {
			return e
		}
	}
	return nil
}
func (p *TerrainPlan) QualificationChunks(yield func(cliff.ChunkID) error) error {
	if p == nil || yield == nil {
		return ErrInvalidEdit
	}
	for _, q := range p.chunks {
		if e := yield(q); e != nil {
			return e
		}
	}
	return nil
}
func (p *TerrainPlan) Validate(before *cliff.State, beforeBlight *blight.State, in cliff.UpdateInput, catalog cliff.Key) error {
	if p != nil {
		if e := p.ValidateMarkerTraceSeal(); e != nil {
			return e
		}
		if p.composite != nil {
			if e := p.ValidateCompositeSeal(); e != nil {
				return e
			}
		}
	}
	if p == nil || before == nil || beforeBlight == nil || p.surface.Next == nil || p.blight.Next == nil || catalog == (cliff.Key{}) || catalog != p.info.CatalogKey || before.TopologyCatalogKey() != catalog || before.Info().Key != p.info.BeforeSurfaceKey || beforeBlight.Info().Key != p.info.BeforeBlightKey || in.Before.Stamp != p.before || in.Next != p.next || len(in.Changes) != len(p.changes) {
		return fmt.Errorf("%w：TerrainPlan完整前驱不符", ErrInvalidEdit)
	}
	if e := p.validateNativeEndpoints(); e != nil {
		return e
	}
	if p.nativeBefore != nil {
		if before.NativePoints() == nil || before.NativePoints().Info().Key != p.nativeBefore.Info().Key || in.Before.View.Native == nil || in.Before.View.Native.Info().Key != p.nativeAfter.Info().Key || len(in.Before.View.Patch) != 0 {
			return fmt.Errorf("%w：Native首尾或候选不符", ErrInvalidEdit)
		}
	} else if len(in.Before.View.Patch) != len(p.changes) {
		return ErrInvalidEdit
	}
	for i, c := range p.changes {
		if c != in.Changes[i] || uint64(c.Index) >= in.Before.View.PointCount() {
			return ErrInvalidEdit
		}
		var old [7]byte
		var e error
		if p.nativeBefore != nil {
			old, e = p.nativeBefore.AuthorPoint(uint32(c.Index))
		} else {
			old = in.Before.View.Points[c.Index]
		}
		if e != nil {
			return e
		}
		after, e := in.Before.View.Point(uint32(c.Index))
		if e != nil {
			return e
		}
		if old != c.Before || after != c.After {
			return fmt.Errorf("%w：TerrainPlan完整7B净证不符", ErrInvalidEdit)
		}
	}
	if p.info.AfterSurfaceKey != p.surface.Next.Info().Key || p.info.AfterBlightKey != p.blight.Next.Info().Key || p.blight.Next.Info().SurfaceKey != p.surface.Next.Info().Key {
		return ErrInvalidEdit
	}
	if p.specialTransition != nil {
		if e := p.specialTransition.Validate(before, before.TopologyCatalog().Info().UniverseKey); e != nil {
			return e
		}
	}
	if before.Scheduled() {
		i := p.info
		if p.budgetBefore.SurfaceOwnedBytes != before.Cost().OwnedBytes || p.budgetBefore.BlightOwnedBytes != beforeBlight.Cost().OwnedBytes || p.budgetAfter.SurfaceOwnedBytes != p.surface.Next.Cost().OwnedBytes || p.budgetAfter.BlightOwnedBytes != p.blight.Next.Cost().OwnedBytes {
			return ErrInvalidEdit
		}
		if i.BeforeOrder != before.ScheduleInfo().Order || i.BeforeAuthorKey != before.AuthorKey() || i.BeforePaletteKey != before.PaletteKey() || p.schedule.Next != p.surface.Next || p.schedule.Before != i.BeforeSchedule || p.schedule.After != i.AfterSchedule || i.AfterSchedule != p.surface.Next.ScheduleInfo() || i.AfterOrder <= i.BeforeOrder || i.AfterAuthorKey != p.surface.Next.AuthorKey() || i.AfterPaletteKey != p.surface.Next.PaletteKey() {
			return fmt.Errorf("%w：TerrainPlan调度边界不符", ErrInvalidEdit)
		}
	}
	if len(p.stages) > 0 {
		return p.validateStages(before, beforeBlight)
	}
	if p.topology != nil {
		return p.topology.Validate(before, in, catalog)
	}
	return nil
}

// 完整候选与消费者共享此门，防止作者NativeDelta和提前维护后的Surface分成两根。
func (p *TerrainPlan) validateNativeEndpoints() error {
	if p == nil || p.surface.Next == nil {
		return ErrInvalidEdit
	}
	native := p.surface.Next.NativePoints()
	if (p.nativeBefore == nil) != (p.nativeAfter == nil) || (native == nil) != (p.nativeAfter == nil) || native != nil && native.Info().Key != p.nativeAfter.Info().Key {
		return fmt.Errorf("%w：Native终点与Surface不在同根", ErrInvalidEdit)
	}
	return nil
}
func terrainTrace(points []cliff.PointChange, kind TerrainPlanKind) [32]byte {
	h := sha256.New()
	h.Write([]byte{byte(kind)})
	var b [4]byte
	for _, c := range points {
		binary.LittleEndian.PutUint32(b[:], uint32(c.Index))
		h.Write(b[:])
		h.Write(c.Before[:])
		h.Write(c.After[:])
	}
	var k [32]byte
	copy(k[:], h.Sum(nil))
	return k
}

// 当前分支在Doc锁内建立；After借用不进宿主BVH，也不等待渲染或IO。
func (d *Document) planTerrain(meta Meta, points []TerrainPointChange, authorChanged bool, work *cliff.TopologyWork, draws uint64) (*TerrainPlan, error) {
	r := d.terrainRuntime
	if r == nil {
		return nil, nil
	}
	if t := d.specialPending; t != nil && t.structural {
		after := t.after
		if t.planAfter != nil {
			after = t.planAfter
		}
		authorChanged = authorChanged || d.effectiveSpecialTailKey(t.beforeCanonical, [32]byte(r.surface.SpecialRuntime().AuthorKey())) != d.effectiveSpecialTailKey(true, [32]byte(after.AuthorKey()))
	}
	if r.surface.Scheduled() && len(points) == 0 && !authorChanged && work == nil && (d.specialPending == nil || !d.specialPending.structural) {
		return nil, nil
	}
	if e := d.preflightTerrainCandidate(points, work, nil); e != nil {
		return nil, e
	}
	lim := r.limits
	surfaceUpper := d.terrainAuthorCowUpper(points, work)
	if uint64(len(points)) > lim.MaxWorkSteps || uint64(len(points))*uint64(unsafe.Sizeof(cliff.PointChange{})) > lim.MaxTraceBytes {
		return nil, ErrHistoryBudget
	}
	next := r.surface.Info().GroundStamp
	if d.terrainBatch != nil {
		next = d.terrainBatchNext
	} else if authorChanged {
		if next.Revision == ^uint64(0) {
			return nil, ErrInvalidEdit
		}
		next.Revision++
	}
	in := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: r.surface.Info().GroundStamp, Ground: r.rules.Height.Ground(), View: water.GroundView{Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), Points: r.author, Deformation: water.GroundDeformationInactive, Patch: map[uint32][7]byte{}}}, Next: next, Limits: cliff.Limits{MaxOwnedBytes: lim.MaxOwnedBytes, MaxExportBytes: lim.MaxExportBytes}}
	nativeDelta, eNative := d.nativeDelta(points)
	if eNative != nil {
		return nil, eNative
	}
	if nativeDelta != nil {
		in.Before.View.Native = nativeDelta.after
		in.Before.View.Patch = nil
	}
	var nativeUpper uint64
	if nativeDelta != nil {
		var roots [2]*water.NativePointView
		roots[0], roots[1] = nativeDelta.before, nativeDelta.after
		owned, e := water.NativePointsOwnedBytes(roots[:])
		if e != nil {
			return nil, e
		}
		base, e := water.NativePointsOwnedBytes(roots[:1])
		if e != nil || owned < base {
			return nil, ErrInvalidEdit
		}
		nativeUpper = owned - base
	}
	checkAuthor := func(addedUpper, workspace uint64) error {
		surfaceUpper = max(surfaceUpper, addedUpper)
		cap := lim.MaxTraceBytes - lim.MaxTraceBytes/4
		if lim.MaxTraceBytes > cliff.CandidateBudgetBytes || surfaceUpper > cap || nativeUpper > cap-surfaceUpper || workspace > cap-surfaceUpper-nativeUpper {
			return ErrHistoryBudget
		}
		return nil
	}
	for _, c := range points {
		q := uint32(c.Y*int(d.terrain.Width) + c.X)
		if uint64(q) >= uint64(len(r.author)) {
			return nil, ErrInvalidEdit
		}
		old := r.author[q]
		if nativeDelta != nil {
			var e error
			old, e = nativeDelta.before.AuthorPoint(q)
			if e != nil {
				return nil, e
			}
		}
		if old != c.Before {
			return nil, ErrInvalidEdit
		}
		in.Changes = append(in.Changes, cliff.PointChange{Index: cliff.PointID(q), Before: c.Before, After: c.After})
		if nativeDelta == nil {
			in.Before.View.Patch[q] = c.After
		}
	}
	kind := TerrainPlanHeightMaterial
	if len(points) == 0 && authorChanged {
		kind = TerrainPlanStampOnly
	}
	if work != nil && !work.Material {
		kind = TerrainPlanTopology
		if work.Ramp {
			kind = TerrainPlanRamp
		}
	}
	p := &TerrainPlan{before: in.Before.Stamp, next: next, changes: append([]cliff.PointChange(nil), in.Changes...), cliffPalette: d.pendingCliff, ground: r.rules.Height.Ground()}
	p.budgetBefore = d.terrainBudgetCosts()
	p.info = TerrainPlanInfo{DocID: d.id, CommandID: meta.CommandID, BaseRevision: d.revision, Revision: next.Revision, Kind: kind, CatalogKey: r.catalog.Info().Key, BeforeSurfaceKey: r.surface.Info().Key, BeforeBlightKey: r.blight.Info().Key, BeforeLayerKey: r.surface.LayerState().Info().Key, AuthorChanged: authorChanged, RandomDraws: draws, TraceKey: terrainTrace(in.Changes, kind)}
	var queries []cliff.PointID
	// 作者改点下标集：层保持的Point回调按下标查，不逐点回扫全部改动（整图N²）。
	changed := make(map[uint32]bool, len(in.Changes))
	for _, c := range in.Changes {
		queries = append(queries, c.Index)
		changed[uint32(c.Index)] = true
	}
	var e error
	if r.surface.Scheduled() {
		w := cliff.TopologyWork{TraceKey: cliff.Key(p.info.TraceKey)}
		if work != nil {
			w = *work
		}
		w.Global = d.terrainGlobal
		if len(w.GroundIDs) == 0 {
			w.GroundIDs = r.surface.GroundIDs()
		}
		lc := make([]special.LayerChange, len(in.Changes))
		for i, c := range in.Changes {
			lc[i] = special.LayerChange{Index: uint32(c.Index), Before: c.Before, After: c.After}
		}
		layer, e := func() (special.LayerPatch, error) {
			if d.specialPending != nil {
				base := r.catalog
				if p.cliffPalette.Transition != nil {
					base = p.cliffPalette.Transition.AfterCatalog()
				}
				c, l, e := d.specialCandidateCatalog(base, in.Before)
				if e != nil {
					return special.LayerPatch{}, e
				}
				p.catalogAfter = c
				return special.LayerPatch{Next: l}, nil
			}
			return special.PreserveLayers(r.surface.LayerState(), special.LayerUpdate{Changes: lc, Point: func(q uint32) ([7]byte, error) {
				if uint64(q) >= uint64(len(r.author)) {
					return [7]byte{}, ErrInvalidEdit
				}
				if changed[q] {
					return in.Before.View.Point(q)
				}
				return in.Before.View.Project(q, [7]byte{0, 0, 0, 0, 0, 0, 15})
			}, Limits: special.LayerLimits{MaxValidationPoints: lim.MaxWorkSteps, MaxOwnedBytes: lim.MaxOwnedBytes}})
		}()
		if e != nil {
			return nil, e
		}
		order := r.surface.ScheduleInfo().Order + 1
		if meta.TerrainOrder != 0 {
			order = meta.TerrainOrder
		}
		if order <= r.surface.ScheduleInfo().Order {
			return nil, ErrInvalidEdit
		}
		catalog := r.catalog
		if p.cliffPalette.Transition != nil {
			catalog = p.cliffPalette.Transition.AfterCatalog()
		}
		if p.catalogAfter != nil {
			catalog = p.catalogAfter
		}
		ti := cliff.TopologyInput{UpdateInput: in, Catalog: catalog, Layers: layer.Next, Work: w, Prefix: p.cliffPalette.Transition}
		if d.terrainBatch != nil {
			p.topology, p.schedule, e = d.terrainBatch.PrepareWithWorkspace(ti, order, checkAuthor)
		} else {
			p.topology, p.schedule, e = cliff.PrepareAuthorWithWorkspace(r.surface, ti, order, checkAuthor)
		}
		if e != nil {
			return nil, e
		}
		p.surface = p.topology.Patch()
		p.info.SurfaceCost = p.topology.Info().Cost
		p.info.NativeMaintenance = true
		p.info.Ramp = w.Ramp
		p.blight, e = blight.DeferTopology(r.blight, blight.UpdateInput{Before: in.Before, Changes: in.Changes, Surface: p.surface, Limits: d.blightLimits()})
		if work != nil {
			queries = append(queries, work.QualificationPoints...)
			queries = append(queries, work.PathingPoints...)
			work.GroundIDs = p.surface.Next.GroundIDs()
		}
	} else if work != nil {
		lc := make([]special.LayerChange, len(in.Changes))
		for i, c := range in.Changes {
			lc[i] = special.LayerChange{Index: uint32(c.Index), Before: c.Before, After: c.After}
		}
		layer, e := special.PreserveLayers(r.surface.LayerState(), special.LayerUpdate{Changes: lc, Point: func(q uint32) ([7]byte, error) {
			if uint64(q) >= uint64(len(r.author)) {
				return [7]byte{}, ErrInvalidEdit
			}
			if changed[q] {
				return in.Before.View.Point(q)
			}
			return in.Before.View.Project(q, [7]byte{0, 0, 0, 0, 0, 0, 15})
		}, Limits: special.LayerLimits{MaxValidationPoints: lim.MaxWorkSteps, MaxOwnedBytes: lim.MaxOwnedBytes}})
		if e != nil {
			return nil, e
		}
		p.topology, e = cliff.PrepareTopologyWithWorkspace(r.surface, cliff.TopologyInput{UpdateInput: in, Catalog: r.catalog, Layers: layer.Next, Work: *work}, checkAuthor)
		if e != nil {
			return nil, e
		}
		p.surface = p.topology.Patch()
		p.info.SurfaceCost = p.topology.Info().Cost
		p.info.NativeMaintenance = p.topology.Info().NativeMaintenance
		p.info.TraceKey = work.TraceKey
		p.blight, e = blight.PrepareTopology(r.blight, blight.TopologyUpdateInput{Before: in.Before, Changes: in.Changes, Surface: p.topology, Limits: blight.Limits{MaxPoints: uint64(len(r.author)), MaxQuads: uint64(d.terrain.Width-1) * uint64(d.terrain.Height-1), MaxOwnedBytes: lim.MaxOwnedBytes, MaxExportBytes: lim.MaxExportBytes}})
		queries = append(queries, work.QualificationPoints...)
		queries = append(queries, work.PathingPoints...)
	} else {
		p.info.SurfaceCost, e = cliff.EstimateHeightUpdate(r.surface, in)
		if e != nil {
			return nil, e
		}
		p.surface, e = cliff.HeightUpdate(r.surface, in)
		if e != nil {
			return nil, e
		}
		p.info.SurfaceCost.OwnedBytes = p.surface.Next.Cost().OwnedBytes
		p.blight, e = blight.Update(r.blight, blight.UpdateInput{Before: in.Before, Changes: in.Changes, Surface: p.surface, Limits: blight.Limits{MaxPoints: uint64(len(r.author)), MaxQuads: uint64(d.terrain.Width-1) * uint64(d.terrain.Height-1), MaxOwnedBytes: lim.MaxOwnedBytes, MaxExportBytes: lim.MaxExportBytes}})
	}
	if e != nil {
		return nil, e
	}
	p.info.BlightCost = p.blight.Cost
	p.next = p.surface.Next.Info().GroundStamp
	p.info.Revision = p.next.Revision
	p.info.AfterSurfaceKey = p.surface.Next.Info().Key
	p.info.AfterBlightKey = p.blight.Next.Info().Key
	p.info.AfterLayerKey = p.surface.Next.LayerState().Info().Key
	if e := d.completeTerrainIdentity(p, meta, work); e != nil {
		return nil, e
	}
	p.info.RuntimeChanged = p.surface.Next.Info().DerivedKey != r.surface.Info().DerivedKey || p.blight.Next.Info().DerivedKey != r.blight.Info().DerivedKey
	d.bindPlanNative(p, nativeDelta)
	if t := d.specialPending; t != nil {
		events := t.events
		if t.planAfter != nil {
			events = t.planEvents
		}
		if e := d.sealSpecialTransition(p, r.surface.SpecialRuntime(), p.surface.Next.SpecialRuntime(), events); e != nil {
			return nil, e
		}
	}
	seen := map[cliff.PointID]bool{}
	unique := queries[:0]
	for _, q := range queries {
		if !seen[q] {
			seen[q] = true
			unique = append(unique, q)
		}
	}
	queries = unique
	pm, cm, km := map[cliff.PointID]bool{}, map[cliff.CellID]bool{}, map[cliff.ChunkID]bool{}
	for _, s := range []*cliff.State{r.surface, p.surface.Next} {
		q, e := s.HeightDependencies().Query(queries)
		if e != nil {
			return nil, e
		}
		for _, v := range q.QualificationPoints {
			pm[v] = true
		}
		for _, v := range q.QualificationCells {
			cm[v] = true
		}
		for _, v := range q.QualificationChunks {
			km[v] = true
		}
	}
	p.points = sortedCliffPoints(pm)
	for q := range cm {
		p.cells = append(p.cells, q)
	}
	for q := range km {
		p.chunks = append(p.chunks, q)
	}
	sort.Slice(p.cells, func(i, j int) bool { return p.cells[i] < p.cells[j] })
	sort.Slice(p.chunks, func(i, j int) bool { return p.chunks[i] < p.chunks[j] })
	p.info.SurfaceCost.ExportBytes = p.surface.Next.SelectedExportBytes(p.surface.Touched)
	p.info.BlightCost.ExportBytes = p.blight.Next.SelectedExportBytes(p.blight.ChangedChunks) + p.blight.Next.SelectedExportBytes(p.blight.RemovedChunks)
	if e := d.sealTerrainBudgetWithUpper(p, surfaceUpper); e != nil {
		return nil, e
	}
	return p, nil
}
func (d *Document) installTerrain(p *TerrainPlan) {
	if p == nil {
		return
	}
	r := d.terrainRuntime
	r.surface, r.blight = p.surface.Next, p.blight.Next
	if p.specialTransition != nil {
		d.specialCanonical = d.specialCanonical || p.specialTransition.info.AfterCanonical
		if d.pathing != nil {
			d.pathing.rules.SpecialRuntime = p.specialTransition.after
		}
	}
	if p.catalogAfter != nil {
		r.catalog = p.catalogAfter
		r.rules.CatalogKey = r.catalog.Info().Key
		if d.brushRules.Cliff != nil {
			d.brushRules.Cliff.CatalogKey = r.rules.CatalogKey
		}
	}
	if p.nativeAfter != nil {
		d.nativePoints = p.nativeAfter
	}
	if p.waterInfo != nil {
		r.waterCreated = p.waterInfo.AfterCreated
	}
	if p.composite != nil {
		r.waterCreated = p.composite.info.AfterCreated
	}
	if p.cliffPalette.AfterCliffIDs != nil {
		d.terrain.CliffIDs = append([][4]byte(nil), p.cliffPalette.AfterCliffIDs...)
	}
	r.order = p.info.AfterOrder
	if d.stroke != nil && d.stroke.begin.MaterialGrant != nil && r.materials != nil {
		id := d.stroke.begin.MaterialGrant.info.GroundID
		grant := (*TerrainMaterialGrant)(nil)
		if p.composite != nil {
			grant = p.composite.nextGrant
		} else {
			grant, _ = r.materials.Grant(d.id, r.surface.PaletteKey(), id)
		}
		d.stroke.begin.MaterialGrant = grant
		if p.composite != nil {
			p.composite.nextGrant = nil
		}
	}
	if p.palette.AfterGroundIDs != nil {
		d.terrain.GroundIDs = make([][4]byte, len(p.palette.AfterGroundIDs))
		copy(d.terrain.GroundIDs, p.palette.AfterGroundIDs)
		d.rebindBlightPalette(r.materials)
	}
	for _, c := range p.changes {
		r.author[c.Index] = c.After
	}
}
func (d *Document) checkPoliciesTerrain(points []TerrainPointChange, dirty []DirtyChunk, added, removed []Placement, updated []PlacementChange, plan *TerrainPlan) error {
	if plan == nil {
		return d.checkPolicies(points, dirty, added, removed, updated)
	}
	if d.terrainPolicy == nil {
		return ErrUnsupported
	}
	if plan.composite != nil {
		// 政策的逐叶净证副本、seen目录和单点资格Query临时体单独走Doc workspace。
		var upper uint64 = 8192
		for _, s := range plan.stages {
			for _, v := range []struct {
				count uint64
				size  uint64
			}{{uint64(len(s.changes)), uint64(unsafe.Sizeof(cliff.PointChange{})) + 128}, {uint64(len(s.points) + len(s.cells) + len(s.chunks)), 64}} {
				if v.count > (^uint64(0)-upper)/v.size {
					return ErrHistoryBudget
				}
				upper += v.count * v.size
			}
		}
		if e := d.preflightDocWorkspace(0, upper); e != nil {
			return e
		}
	}
	overlay := map[int][7]byte{}
	for _, p := range points {
		overlay[p.Y*int(d.terrain.Width)+p.X] = p.After
	}
	v := &TerrainPolicyView{active: true, info: TerrainPolicyInfo{DocID: d.id, BaseRevision: d.revision, Width: int(d.terrain.Width), Height: int(d.terrain.Height)}, point: d.pointValue, overlay: overlay}
	v.nativeBefore, v.nativeAfter = plan.nativeBefore, plan.nativeAfter
	e := func() error {
		defer v.expire()
		return d.terrainPolicy(TerrainIntent{Points: points, DirtyChunks: dirty, View: v, Terrain: plan})
	}()
	if e != nil {
		return e
	}
	return d.checkPolicies(nil, nil, added, removed, updated)
}
func (d *Document) historyTopology(points []TerrainPointChange) *cliff.TopologyWork {
	changed := false
	if d.terrainRuntime != nil && d.terrainRuntime.surface.Scheduled() && len(points) > 0 {
		changed = true
	}
	for _, c := range points {
		if c.Before[6] != c.After[6] || (c.Before[5]^c.After[5])&0xe0 != 0 {
			changed = true
			break
		}
	}
	if !changed {
		return nil
	}
	// Undo/Redo只应用已保存net，不重跑作者或抽随机；实际需要重造的相邻chunk仍沿margin1。
	a := &cliffAuthor{p: pointPlan{d: d}, primarySet: map[cliff.ChunkID]bool{}, dirty: map[cliff.ChunkID]bool{}, height: map[cliff.ChunkID]bool{}, reads: map[cliff.PointID]bool{}, pathing: map[cliff.PointID]bool{}, trace: sha256.New()}
	for _, c := range points {
		for _, id := range a.chunks(c.X, c.Y, 1) {
			a.dirty[id] = true
		}
		a.primaryAt(c.X, c.Y)
		id := cliff.PointID(c.Y*int(d.terrain.Width) + c.X)
		a.reads[id] = true
		a.pathing[id] = true
	}
	w := a.work()
	if d.terrainRuntime != nil && d.terrainRuntime.surface.Scheduled() {
		w.History = true
		for _, c := range points {
			if (c.Before[4]^c.After[4])&0x90 != 0 {
				w.Ramp = true
			}
		}
	}
	w.TraceKey = cliff.Key(terrainTrace(toCliffChanges(points, int(d.terrain.Width)), TerrainPlanTopology))
	return &w
}
func toCliffChanges(p []TerrainPointChange, width int) []cliff.PointChange {
	v := make([]cliff.PointChange, len(p))
	for i, c := range p {
		v[i] = cliff.PointChange{Index: cliff.PointID(c.Y*width + c.X), Before: c.Before, After: c.After}
	}
	return v
}

func (d *Document) blightLimits() blight.Limits {
	r := d.terrainRuntime
	return blight.Limits{MaxPoints: uint64(len(r.author)), MaxQuads: uint64(d.terrain.Width-1) * uint64(d.terrain.Height-1), MaxOwnedBytes: r.limits.MaxOwnedBytes, MaxExportBytes: r.limits.MaxExportBytes}
}
func (d *Document) completeTerrainIdentity(p *TerrainPlan, meta Meta, work *cliff.TopologyWork) error {
	r := d.terrainRuntime
	p.info.EventKind = TerrainEventAuthor
	p.info.BeforeOrder = r.surface.ScheduleInfo().Order
	p.info.AfterOrder = p.surface.Next.ScheduleInfo().Order
	p.info.BeforeAuthorKey = r.surface.AuthorKey()
	p.info.AfterAuthorKey = p.surface.Next.AuthorKey()
	p.info.BeforePaletteKey = r.surface.PaletteKey()
	p.info.AfterPaletteKey = p.surface.Next.PaletteKey()
	p.info.BeforeSchedule = r.surface.ScheduleInfo()
	p.info.AfterSchedule = p.surface.Next.ScheduleInfo()
	p.info.CommittedScopeKey = p.info.AfterSchedule.ScopeKey
	if r.materials == nil {
		return nil
	}
	p.info.MaterialUniverseKey = cliff.Key(r.materials.info.Key)
	authorCount := uint32(0)
	if work != nil {
		authorCount = work.AuthorAppendCount
	}
	delta, e := d.paletteDelta(r.surface, p.surface.Next, authorCount)
	if work != nil && work.PaletteRewrite {
		delta, e = d.paletteRewriteDelta(r.surface, p.surface.Next)
	}
	if e != nil {
		return e
	}
	p.palette = delta
	p.info.AuthorChanged = p.info.AuthorChanged || len(delta.Appended) > 0 || delta.Rewrite
	if r.surface.Scheduled() {
		p.schedule.Next = p.surface.Next
		p.schedule.Surface = p.surface
		p.schedule.Before = p.info.BeforeSchedule
		p.schedule.After = p.info.AfterSchedule
	}
	return nil
}
func (d *Document) paletteDelta(before, after *cliff.State, authorCount uint32) (TerrainPaletteDelta, error) {
	u := d.terrainRuntime.materials
	lim := d.terrainRuntime.limits
	if uint64(after.RuntimeGroundCount()) > lim.MaxExportBytes/4 || uint64(after.RuntimeGroundCount()) > lim.MaxTraceBytes/12 {
		return TerrainPaletteDelta{}, ErrHistoryBudget
	}
	old, ids := before.GroundIDs(), after.GroundIDs()
	delta := TerrainPaletteDelta{UniverseKey: u.info.Key, BeforePaletteKey: before.PaletteKey(), AfterPaletteKey: after.PaletteKey(), BeforeCount: uint32(len(old)), AfterGroundIDs: make([][4]byte, len(ids))}
	if len(ids) < len(old) || authorCount > uint32(len(ids)-len(old)) {
		return delta, ErrInvalidEdit
	}
	for i, id := range ids {
		delta.AfterGroundIDs[i] = [4]byte(id)
		if i < len(old) {
			if id != old[i] {
				return delta, ErrInvalidEdit
			}
			continue
		}
		row, ok := u.Rule([4]byte(id))
		if !ok {
			return delta, ErrInvalidEdit
		}
		reason := PaletteAppendDisplay
		if uint32(i-len(old)) < authorCount {
			reason = PaletteAppendAuthor
		}
		grant, e := u.Grant(d.id, before.PaletteKey(), [4]byte(id))
		if e != nil {
			return delta, e
		}
		delta.Appended = append(delta.Appended, TerrainPaletteAppend{FullIndex: uint32(i), GroundID: [4]byte(id), Reason: reason, SourceKey: row.SourceKey, ObjectKey: row.ObjectKey, TextureKey: row.TextureKey, ProfileKey: row.ProfileKey})
		delta.Grants = append(delta.Grants, grant)
	}
	return delta, nil
}

func surfacePatchBytes(p cliff.HeightPatch) uint64 {
	return uint64(cap(p.NativeVisits)+cap(p.ReverseVisits)+cap(p.Touched)+cap(p.ChangedSurfaceCells))*4 + uint64(cap(p.PointNormals))*uint64(unsafe.Sizeof(cliff.PointNormalChange{})) + uint64(cap(p.DisplayDelta))*uint64(unsafe.Sizeof(cliff.DisplayTile{}))
}
func blightPatchBytes(p blight.Patch) uint64 {
	return uint64(cap(p.NativeVisits)+cap(p.ReverseVisits)+cap(p.ConsideredChunks)+cap(p.ChangedChunks)+cap(p.RemovedChunks)+cap(p.ChangedCells)) * 4
}
func paletteBytes(p TerrainPaletteDelta) uint64 {
	n := uint64(cap(p.AfterGroundIDs))*4 + uint64(cap(p.Appended))*uint64(unsafe.Sizeof(TerrainPaletteAppend{})) + uint64(cap(p.Grants))*uint64(unsafe.Sizeof((*TerrainMaterialGrant)(nil)))
	for _, g := range p.Grants {
		if g != nil {
			n += uint64(unsafe.Sizeof(*g))
		}
	}
	return n
}
func scheduleListBytes(p cliff.SchedulePatch) uint64 {
	return uint64(cap(p.Actions))*uint64(unsafe.Sizeof(cliff.ScheduleAction{})) + uint64(cap(p.Rebuilt)+cap(p.Destroyed)+cap(p.CacheCreated)+cap(p.CacheRetired)+cap(p.Touched)+cap(p.PathingChunks)+cap(p.BlightChunks))*4 + uint64(cap(p.Executions))*uint64(unsafe.Sizeof(cliff.ScheduleExecution{}))
}

// R只数最终仍持有的新分配；累计Copied保留诊断含义，绝不进入此账。
func (d *Document) sealTerrainBudget(p *TerrainPlan) error {
	var upper uint64
	if p != nil {
		upper = p.info.RetainedBytes
	}
	return d.sealTerrainBudgetWithUpper(p, upper)
}

func (d *Document) sealTerrainBudgetWithUpper(p *TerrainPlan, surfaceUpper uint64) error {
	r := d.terrainRuntime
	if p == nil || r == nil || p.surface.Next == nil || p.blight.Next == nil {
		return ErrInvalidEdit
	}
	if e := p.validateNativeEndpoints(); e != nil {
		return e
	}
	if p.budgetBefore == (TerrainBudgetCosts{}) {
		p.budgetBefore = d.terrainBudgetCosts()
	}
	if e := d.sealTerrainRenderBudget(p); e != nil {
		return e
	}
	p.info.SurfaceCost.OwnedBytes = p.surface.Next.Cost().OwnedBytes
	p.info.BlightCost.OwnedBytes = p.blight.Next.Cost().OwnedBytes
	p.surface.OwnedBytes = p.info.SurfaceCost.OwnedBytes
	if p.surface.Next.Scheduled() {
		p.schedule.Surface = p.surface
	}
	afterDoc := p.budgetBefore.DocumentOwnedBytes
	var staticErr error
	afterDoc, staticErr = d.staticProjectedBytes(afterDoc)
	if staticErr != nil {
		return staticErr
	}
	if p.palette.AfterGroundIDs != nil {
		if !d.currentPaletteShared() {
			afterDoc -= uint64(cap(d.terrain.GroundIDs)) * 4
		}
		afterDoc += uint64(len(p.palette.AfterGroundIDs)) * 4
	}
	if p.cliffPalette.Transition != nil {
		held := p.cliffPalette.Transition.RetainedMetadataBytes()
		if d.historyAttempt == nil && d.stroke != nil && d.stroke.begin.CliffPrefix == p.cliffPalette.Transition {
			if held > afterDoc {
				return ErrHistoryBudget
			}
			afterDoc -= held
		}
		oldMeta := r.catalog.MetadataBytes()
		if oldMeta > afterDoc {
			return ErrHistoryBudget
		}
		afterDoc = afterDoc - oldMeta + p.cliffPalette.Transition.AfterCatalog().MetadataBytes()
		oldHead := uint64(cap(d.terrain.CliffIDs)) * 4
		if oldHead > afterDoc {
			return ErrHistoryBudget
		}
		afterDoc = afterDoc - oldHead + uint64(len(p.cliffPalette.AfterCliffIDs))*4
	}
	if p.specialTransition != nil && p.catalogAfter != nil {
		old := r.catalog.MetadataBytes()
		if p.cliffPalette.Transition != nil {
			old = p.cliffPalette.Transition.AfterCatalog().MetadataBytes()
		}
		if old > afterDoc {
			return ErrHistoryBudget
		}
		afterDoc = afterDoc - old + p.catalogAfter.MetadataBytes()
	}
	if a := d.historyAttempt; a != nil && a.projected {
		if afterDoc < a.before.HistoryManagedBytes {
			return ErrHistoryBudget
		}
		var e error
		afterDoc, e = historyAdd(afterDoc-a.before.HistoryManagedBytes, a.finalManaged)
		if e != nil {
			return e
		}
	}
	p.budgetAfter = TerrainBudgetCosts{SurfaceOwnedBytes: p.info.SurfaceCost.OwnedBytes, BlightOwnedBytes: p.info.BlightCost.OwnedBytes, DocumentOwnedBytes: afterDoc}
	if p.nativeAfter != nil {
		p.budgetAfter.NativeOwnedBytes = p.nativeAfter.Info().OwnedBytes
	}
	meta := uint64(unsafe.Sizeof(*p)) + uint64(cap(p.cliffPalette.AfterCliffIDs))*4 + uint64(cap(p.cliffPalette.Appended))*uint64(unsafe.Sizeof(TerrainCliffPaletteAppend{})) + uint64(cap(p.ensures))*uint64(unsafe.Sizeof(TerrainWaterEnsure{})) + uint64(cap(p.changes))*uint64(unsafe.Sizeof(cliff.PointChange{})) + uint64(cap(p.points)+cap(p.cells)+cap(p.chunks))*4 + surfacePatchBytes(p.surface) + blightPatchBytes(p.blight) + paletteBytes(p.palette) + scheduleListBytes(p.schedule)
	if p.waterInfo != nil {
		meta += uint64(unsafe.Sizeof(*p.waterInfo))
	}
	if p.topology != nil {
		meta += p.topology.RetainedMetadataBytes()
	}
	meta += p.specialTransition.retainedBytes()
	meta += compositeProofMetadata(p.composite)
	if p.composite != nil {
		for _, s := range p.stages {
			meta += terrainPlanMetadata(s)
		}
		meta += uint64(cap(p.stages)) * 8
	}
	if p.markerTrace != nil {
		if e := p.sealMarkerTrace(); e != nil {
			return e
		}
		meta += markerTraceMetadataBytes(p.markerTrace)
	}
	var workspace, snew uint64
	var states []*cliff.State
	// 报价与字节遍历共用同一census；无报价分支仍由NewOwnedBytes自做一次。
	var census *cliff.OwnedCensus
	if p.composite != nil {
		states = append(states, r.surface)
		surfaceUpper = 0
		for _, s := range p.stages {
			states = append(states, s.surface.Next)
			var e error
			surfaceUpper, e = historyAdd(surfaceUpper, s.info.RetainedBytes)
			if e != nil {
				return e
			}
		}
		var e error
		census, e = cliff.NewOwnedUnionCensus(states)
		if e != nil {
			return e
		}
		workspace = census.Workspace()
	} else if surfaceUpper != 0 || p.info.EventKind == TerrainEventMaintenance {
		census = cliff.NewOwnedDeltaCensus(r.surface, p.surface.Next)
		workspace = census.Workspace()
	}
	paidWorkspace := workspace > cliff.OwnedUnionWorkspaceBytes
	if !paidWorkspace && p.composite == nil {
		if census != nil {
			snew = census.DeltaBytes(cliff.OwnedUnionWorkspaceBytes)
		} else {
			snew = cliff.NewOwnedBytes(r.surface, p.surface.Next)
		}
	}
	if p.composite != nil && !paidWorkspace {
		n, e := census.UnionBytes(cliff.OwnedUnionWorkspaceBytes)
		if e != nil {
			return e
		}
		if n < r.surface.Cost().OwnedBytes {
			return ErrInvalidEdit
		}
		snew = n - r.surface.Cost().OwnedBytes
	}
	if !p.blightBudgetReady {
		p.blightNewBytes = blight.NewOwnedBytes(r.blight, p.blight.Next)
		p.blightBudgetReady = true
	}
	bnew := p.blightNewBytes
	if p.composite != nil {
		states := []*blight.State{r.blight}
		for _, s := range p.stages {
			states = append(states, s.blight.Next)
		}
		// R86d：去重目录按本图布局与不同根数报价，先与各stage R、父元数据一起核入trace再量测，替代原固定2MiB门。
		remaining := r.limits.MaxTraceBytes
		for _, n := range []uint64{d.batchRetained, surfaceUpper, meta, blight.OwnedUnionWorkspace(states)} {
			if n > remaining {
				return ErrHistoryBudget
			}
			remaining -= n
		}
		n, e := blight.OwnedUnionBytes(states)
		if e != nil {
			return e
		}
		if n < r.blight.Info().Cost.OwnedBytes {
			return ErrInvalidEdit
		}
		bnew = n - r.blight.Info().Cost.OwnedBytes
	}
	nativeExtra := uint64(0)
	if paidWorkspace {
		// 作者只用已付新增上界；M无首封上界时保原整After报价。
		upper := surfaceUpper
		if upper == 0 && p.info.EventKind == TerrainEventMaintenance {
			upper = p.surface.Next.Cost().OwnedBytes
		}
		cap := r.limits.MaxTraceBytes
		if d.batchRetained > cap {
			return ErrHistoryBudget
		}
		cap -= d.batchRetained
		if upper > cap || bnew > cap-upper || meta > cap-upper-bnew || workspace > cap-upper-bnew-meta {
			return ErrHistoryBudget
		}
		if p.nativeBefore != nil && p.nativeAfter != nil {
			var e error
			nativeExtra, e = d.sealTerrainNativeBudget(p, upper+bnew+meta+workspace)
			if e != nil {
				return e
			}
		}
		if p.composite == nil {
			snew = census.DeltaBytes(workspace)
		} else {
			n, e := census.UnionBytes(workspace)
			if e != nil {
				return e
			}
			if n < r.surface.Cost().OwnedBytes {
				return ErrInvalidEdit
			}
			snew = n - r.surface.Cost().OwnedBytes
		}
	}
	if snew > r.limits.MaxTraceBytes || bnew > r.limits.MaxTraceBytes-snew || meta > r.limits.MaxTraceBytes-snew-bnew {
		return ErrHistoryBudget
	}
	if !paidWorkspace && p.nativeBefore != nil && p.nativeAfter != nil {
		var e error
		nativeExtra, e = d.sealTerrainNativeBudget(p, snew+bnew+meta)
		if e != nil {
			return e
		}
	}
	if nativeExtra > r.limits.MaxTraceBytes-snew-bnew-meta {
		return ErrHistoryBudget
	}
	p.info.RetainedBytes = snew + bnew + meta + nativeExtra
	// 一个规范bundle容纳两个palette、两个Surface及一个嵌套Schedule/Blight getter；几何转换另由B报价。
	p.info.ExportBytes = 3*surfacePatchBytes(p.surface) + 2*paletteBytes(p.palette) + 2*scheduleListBytes(p.schedule) + blightPatchBytes(p.blight) + uint64(unsafe.Sizeof(cliff.SchedulePatch{})) + uint64(unsafe.Sizeof(cliff.HeightPatch{})) + uint64(unsafe.Sizeof(blight.Patch{})) + uint64(cap(p.changes))*(uint64(unsafe.Sizeof(cliff.PointChange{}))+128)
	if p.composite != nil {
		p.info.ExportBytes += uint64(cap(p.ensures)) * uint64(unsafe.Sizeof(TerrainWaterEnsure{}))
	}
	if p.composite != nil {
		for _, s := range p.stages {
			if s.info.ExportBytes > ^uint64(0)-p.info.ExportBytes {
				return ErrHistoryBudget
			}
			p.info.ExportBytes += s.info.ExportBytes
		}
	}
	lim := r.limits
	before := p.budgetBefore
	after := p.budgetAfter
	var bound uint64
	for _, n := range []uint64{before.SurfaceOwnedBytes, before.BlightOwnedBytes, max(before.DocumentOwnedBytes, after.DocumentOwnedBytes), max(before.NativeOwnedBytes, after.NativeOwnedBytes), p.info.RetainedBytes, p.info.ExportBytes} {
		if n > lim.MaxOwnedBytes-bound {
			return ErrHistoryBudget
		}
		bound += n
	}
	if p.info.RetainedBytes > lim.MaxTraceBytes || after.SurfaceOwnedBytes > lim.MaxOwnedBytes || after.BlightOwnedBytes > lim.MaxOwnedBytes-after.SurfaceOwnedBytes || after.DocumentOwnedBytes > lim.MaxOwnedBytes-after.SurfaceOwnedBytes-after.BlightOwnedBytes || p.info.ExportBytes > lim.MaxExportBytes {
		return ErrHistoryBudget
	}
	return nil
}

func (d *Document) sealTerrainRenderBudget(p *TerrainPlan) error {
	after, before := p.surface.Next, d.terrainRuntime.surface
	g, c, b, w, retired := map[cliff.ChunkID]bool{}, map[cliff.ChunkID]bool{}, map[cliff.ChunkID]bool{}, map[cliff.ChunkID]bool{}, map[cliff.ChunkID]bool{}
	put := func(dst map[cliff.ChunkID]bool, ids []cliff.ChunkID) {
		for _, id := range ids {
			dst[id] = true
		}
	}
	put(g, p.schedule.Rebuilt)
	put(g, p.schedule.CacheCreated)
	put(c, p.schedule.Rebuilt)
	put(c, p.schedule.CacheCreated)
	put(b, p.schedule.Rebuilt)
	put(b, p.schedule.CacheCreated)
	if p.info.EventKind == TerrainEventMaintenance || !after.Scheduled() {
		layout := after.Layout().Info()
		for _, id := range p.surface.ChangedSurfaceCells {
			x, y := uint32(id)%layout.CellWidth, uint32(id)/layout.CellWidth
			g[cliff.ChunkID(y/4*layout.ChunkWidth+x/4)] = true
		}
		put(c, p.surface.Touched)
		put(b, p.blight.ChangedChunks)
		put(b, p.blight.RemovedChunks)
		put(b, p.schedule.BlightChunks)
		if !after.Scheduled() {
			put(g, p.surface.Touched)
			put(w, p.surface.Touched)
		}
	}
	for _, a := range p.schedule.Actions {
		switch a.Kind {
		case cliff.ScheduleMaterial, cliff.ScheduleHeight:
			g[a.Chunk] = true
		}
		switch a.Kind {
		case cliff.ScheduleBuild, cliff.ScheduleWater:
			w[a.Chunk] = true
		}
	}
	put(w, p.schedule.Rebuilt)
	put(w, p.schedule.Destroyed)
	put(w, p.schedule.CacheCreated)
	put(w, p.schedule.CacheRetired)
	put(retired, p.schedule.CacheRetired)
	for id := range g {
		retired[id] = true
	}
	for id := range c {
		retired[id] = true
	}
	for id := range b {
		retired[id] = true
	}
	var out TerrainRenderBudget
	active := func(s *cliff.State, id cliff.ChunkID) (bool, error) {
		if !s.Scheduled() {
			return true, nil
		}
		q, e := s.ScheduleChunk(id)
		return q.CachePresent, e
	}
	for id := range g {
		ok, e := active(after, id)
		if e != nil {
			return e
		}
		if ok {
			out.GroundChunks++
		}
	}
	for id := range c {
		ok, e := active(after, id)
		if e != nil {
			return e
		}
		if ok {
			n, e := after.ChunkExportBytes(id)
			if e != nil {
				return e
			}
			out.SurfaceExportBytes += n
		}
	}
	for id := range b {
		ok, e := active(after, id)
		if e != nil {
			return e
		}
		if ok {
			out.BlightExportBytes += p.blight.Next.SelectedExportBytes([]cliff.ChunkID{id})
		}
	}
	for id := range retired {
		ok, e := active(before, id)
		if e != nil {
			return e
		}
		if !ok {
			continue
		}
		if g[id] || containsCliffChunk(p.schedule.CacheRetired, id) {
			out.RetireReferenceCount += 65
		}
		if b[id] || containsCliffChunk(p.schedule.CacheRetired, id) {
			out.RetireReferenceCount++
		}
		if c[id] || containsCliffChunk(p.schedule.CacheRetired, id) {
			n, e := before.ChunkRetireReferences(id)
			if e != nil {
				return e
			}
			out.RetireReferenceCount += n
		}
	}
	out.WaterChunks = uint64(len(w))
	p.renderBudget = out
	return nil
}
func containsCliffChunk(ids []cliff.ChunkID, id cliff.ChunkID) bool {
	for _, q := range ids {
		if q == id {
			return true
		}
	}
	return false
}
