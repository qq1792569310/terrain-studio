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
)

type TerrainEventKind uint8

const (
	TerrainEventAuthor TerrainEventKind = iota + 1
	TerrainEventMaintenance
)

type TerrainPlanInfo struct {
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
}
type TerrainPlan struct {
	info         TerrainPlanInfo
	before, next cliff.GroundStamp
	surface      cliff.HeightPatch
	blight       blight.Patch
	topology     *cliff.TopologyPlan
	changes      []cliff.PointChange
	points       []cliff.PointID
	cells        []cliff.CellID
	chunks       []cliff.ChunkID
	palette      TerrainPaletteDelta
	schedule     cliff.SchedulePatch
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
	if p == nil || before == nil || beforeBlight == nil || p.surface.Next == nil || p.blight.Next == nil || catalog == (cliff.Key{}) || catalog != p.info.CatalogKey || before.TopologyCatalogKey() != catalog || before.Info().Key != p.info.BeforeSurfaceKey || beforeBlight.Info().Key != p.info.BeforeBlightKey || in.Before.Stamp != p.before || in.Next != p.next || len(in.Changes) != len(p.changes) || len(in.Before.View.Patch) != len(p.changes) {
		return fmt.Errorf("%w：TerrainPlan完整前驱不符", ErrInvalidEdit)
	}
	for i, c := range p.changes {
		if c != in.Changes[i] || uint64(c.Index) >= uint64(len(in.Before.View.Points)) || in.Before.View.Points[c.Index] != c.Before || in.Before.View.Patch[uint32(c.Index)] != c.After {
			return fmt.Errorf("%w：TerrainPlan净7B证明不符", ErrInvalidEdit)
		}
	}
	if p.info.AfterSurfaceKey != p.surface.Next.Info().Key || p.info.AfterBlightKey != p.blight.Next.Info().Key || p.blight.Next.Info().SurfaceKey != p.surface.Next.Info().Key {
		return fmt.Errorf("%w：TerrainPlan派生正文不符", ErrInvalidEdit)
	}
	if before.Scheduled() {
		i := p.info
		if i.BeforeOrder != before.ScheduleInfo().Order || i.BeforeAuthorKey != before.AuthorKey() || i.BeforePaletteKey != before.PaletteKey() || p.schedule.Next != p.surface.Next || p.schedule.Before != i.BeforeSchedule || p.schedule.After != i.AfterSchedule || i.AfterSchedule != p.surface.Next.ScheduleInfo() || i.AfterOrder <= i.BeforeOrder || i.AfterAuthorKey != p.surface.Next.AuthorKey() || i.AfterPaletteKey != p.surface.Next.PaletteKey() {
			return fmt.Errorf("%w：TerrainPlan调度/作者/完整表边界不符", ErrInvalidEdit)
		}
	}
	if p.topology != nil {
		return p.topology.Validate(before, in, catalog)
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
	if r.surface.Scheduled() && len(points) == 0 && !authorChanged && work == nil {
		return nil, nil
	}
	if e := d.preflightTerrainCandidate(points, work, false); e != nil {
		return nil, e
	}
	lim := r.limits
	if uint64(len(points)) > lim.MaxWorkSteps || uint64(len(points))*uint64(unsafe.Sizeof(cliff.PointChange{})) > lim.MaxTraceBytes {
		return nil, ErrHistoryBudget
	}
	next := r.surface.Info().GroundStamp
	if authorChanged {
		if next.Revision == ^uint64(0) {
			return nil, ErrInvalidEdit
		}
		next.Revision++
	}
	in := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: r.surface.Info().GroundStamp, Ground: r.rules.Height.Ground(), View: water.GroundView{Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), Points: r.author, Deformation: water.GroundDeformationInactive, Patch: map[uint32][7]byte{}}}, Next: next, Limits: cliff.Limits{MaxOwnedBytes: lim.MaxOwnedBytes, MaxExportBytes: lim.MaxExportBytes}}
	for _, c := range points {
		q := uint32(c.Y*int(d.terrain.Width) + c.X)
		if uint64(q) >= uint64(len(r.author)) || r.author[q] != c.Before {
			return nil, ErrInvalidEdit
		}
		in.Changes = append(in.Changes, cliff.PointChange{Index: cliff.PointID(q), Before: c.Before, After: c.After})
		in.Before.View.Patch[q] = c.After
	}
	kind := TerrainPlanHeightMaterial
	if len(points) == 0 && authorChanged {
		kind = TerrainPlanStampOnly
	}
	if work != nil {
		kind = TerrainPlanTopology
		if work.Ramp {
			kind = TerrainPlanRamp
		}
	}
	p := &TerrainPlan{before: in.Before.Stamp, next: next, changes: append([]cliff.PointChange(nil), in.Changes...)}
	p.info = TerrainPlanInfo{DocID: d.id, CommandID: meta.CommandID, BaseRevision: d.revision, Revision: next.Revision, Kind: kind, CatalogKey: r.catalog.Info().Key, BeforeSurfaceKey: r.surface.Info().Key, BeforeBlightKey: r.blight.Info().Key, BeforeLayerKey: r.surface.LayerState().Info().Key, AuthorChanged: authorChanged, RandomDraws: draws, TraceKey: terrainTrace(in.Changes, kind)}
	var queries []cliff.PointID
	for _, c := range in.Changes {
		queries = append(queries, c.Index)
	}
	var e error
	if r.surface.Scheduled() {
		w := cliff.TopologyWork{TraceKey: cliff.Key(p.info.TraceKey)}
		if work != nil {
			w = *work
		}
		if len(w.GroundIDs) == 0 {
			w.GroundIDs = r.surface.GroundIDs()
		}
		lc := make([]special.LayerChange, len(in.Changes))
		for i, c := range in.Changes {
			lc[i] = special.LayerChange{Index: uint32(c.Index), Before: c.Before, After: c.After}
		}
		layer, e := special.PreserveLayers(r.surface.LayerState(), special.LayerUpdate{Changes: lc, Point: func(q uint32) ([7]byte, error) {
			if uint64(q) >= uint64(len(r.author)) {
				return [7]byte{}, ErrInvalidEdit
			}
			if v, ok := in.Before.View.Patch[q]; ok {
				return v, nil
			}
			return r.author[q], nil
		}, Limits: special.LayerLimits{MaxValidationPoints: lim.MaxWorkSteps, MaxOwnedBytes: lim.MaxOwnedBytes}})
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
		p.topology, p.schedule, e = cliff.PrepareAuthor(r.surface, cliff.TopologyInput{UpdateInput: in, Catalog: r.catalog, Layers: layer.Next, Work: w}, order)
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
			if p, ok := in.Before.View.Patch[q]; ok {
				return p, nil
			}
			return r.author[q], nil
		}, Limits: special.LayerLimits{MaxValidationPoints: lim.MaxWorkSteps, MaxOwnedBytes: lim.MaxOwnedBytes}})
		if e != nil {
			return nil, e
		}
		p.topology, e = cliff.PrepareTopology(r.surface, cliff.TopologyInput{UpdateInput: in, Catalog: r.catalog, Layers: layer.Next, Work: *work})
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
	own := uint64(unsafe.Sizeof(*p)) + uint64(len(p.changes))*uint64(unsafe.Sizeof(cliff.PointChange{})) + uint64(len(p.points)+len(p.cells)+len(p.chunks))*4
	own += uint64(len(p.surface.NativeVisits)+len(p.surface.ReverseVisits)+len(p.surface.Touched)+len(p.surface.ChangedSurfaceCells)+len(p.blight.NativeVisits)+len(p.blight.ReverseVisits)+len(p.blight.ConsideredChunks)+len(p.blight.ChangedChunks)+len(p.blight.RemovedChunks)+len(p.blight.ChangedCells))*4 + uint64(len(p.surface.PointNormals))*uint64(unsafe.Sizeof(cliff.PointNormalChange{})) + uint64(len(p.surface.DisplayDelta))*uint64(unsafe.Sizeof(cliff.DisplayTile{}))
	if p.topology != nil {
		own += p.topology.Info().PlanBytes
	}
	own += p.surface.CopiedBytes + p.blight.CopiedBytes + p.schedule.CopiedBytes + uint64(len(p.palette.AfterGroundIDs))*4 + uint64(len(p.palette.Appended))*uint64(unsafe.Sizeof(TerrainPaletteAppend{})) + uint64(len(p.palette.Grants))*uint64(unsafe.Sizeof(TerrainMaterialGrant{}))
	p.info.RetainedBytes = own
	// Getter只复制实际patch目录；不会再次导出Topology正文/资格ID或共享State。
	p.info.ExportBytes = uint64(len(p.surface.NativeVisits)+len(p.surface.ReverseVisits)+len(p.surface.Touched)+len(p.surface.ChangedSurfaceCells)+len(p.blight.NativeVisits)+len(p.blight.ReverseVisits)+len(p.blight.ConsideredChunks)+len(p.blight.ChangedChunks)+len(p.blight.RemovedChunks)+len(p.blight.ChangedCells))*4 + uint64(len(p.surface.PointNormals))*uint64(unsafe.Sizeof(cliff.PointNormalChange{})) + uint64(len(p.surface.DisplayDelta))*uint64(unsafe.Sizeof(cliff.DisplayTile{}))
	docExtra := uint64(len(r.author))*7 + uint64(unsafe.Sizeof(*r)) + uint64(len(p.palette.AfterGroundIDs))*4
	if p.info.SurfaceCost.OwnedBytes > lim.MaxOwnedBytes || p.info.BlightCost.OwnedBytes > lim.MaxOwnedBytes-p.info.SurfaceCost.OwnedBytes || docExtra > lim.MaxOwnedBytes-p.info.SurfaceCost.OwnedBytes-p.info.BlightCost.OwnedBytes {
		return nil, ErrHistoryBudget
	}
	remainingOwned := lim.MaxOwnedBytes - p.info.SurfaceCost.OwnedBytes - p.info.BlightCost.OwnedBytes - docExtra
	if own > lim.MaxTraceBytes || own > remainingOwned || p.info.SurfaceCost.ExportBytes > lim.MaxExportBytes || p.info.BlightCost.ExportBytes > lim.MaxExportBytes-p.info.SurfaceCost.ExportBytes || p.info.ExportBytes > lim.MaxExportBytes-p.info.SurfaceCost.ExportBytes-p.info.BlightCost.ExportBytes {
		return nil, ErrHistoryBudget
	}
	return p, nil
}
func (d *Document) installTerrain(p *TerrainPlan) {
	if p == nil {
		return
	}
	r := d.terrainRuntime
	r.surface, r.blight = p.surface.Next, p.blight.Next
	r.order = p.info.AfterOrder
	if d.stroke != nil && d.stroke.begin.MaterialGrant != nil && r.materials != nil {
		id := d.stroke.begin.MaterialGrant.info.GroundID
		grant, _ := r.materials.Grant(d.id, r.surface.PaletteKey(), id)
		d.stroke.begin.MaterialGrant = grant
	}
	if p.palette.AfterGroundIDs != nil {
		d.terrain.GroundIDs = append([][4]byte(nil), p.palette.AfterGroundIDs...)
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
	overlay := map[int][7]byte{}
	for _, p := range points {
		overlay[p.Y*int(d.terrain.Width)+p.X] = p.After
	}
	v := &TerrainPolicyView{active: true, info: TerrainPolicyInfo{DocID: d.id, BaseRevision: d.revision, Width: int(d.terrain.Width), Height: int(d.terrain.Height)}, point: d.pointValue, overlay: overlay}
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
	if e != nil {
		return e
	}
	p.palette = delta
	p.info.AuthorChanged = p.info.AuthorChanged || len(delta.Appended) > 0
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
