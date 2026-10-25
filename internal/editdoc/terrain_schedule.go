package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

// 维护不占公网memo或历史；唯一worker已冻结的scope可穿插于活动笔画。
func (d *Document) PlanMaintenance(meta Meta, in cliff.ScheduleInput) (ChangeSet, error) {
	if e := d.lockWrite(); e != nil {
		return ChangeSet{}, e
	}
	defer d.unlockWrite()
	if meta.ExpectedRevision != d.revision {
		return ChangeSet{}, ErrRevisionConflict
	}
	r := d.terrainRuntime
	if r == nil || !r.surface.Scheduled() {
		return ChangeSet{}, ErrUnsupported
	}
	if meta.TerrainOrder != 0 && in.AfterOrder != meta.TerrainOrder {
		return ChangeSet{}, ErrInvalidEdit
	}
	snapshot := cliff.GroundSnapshot{Stamp: r.surface.Info().GroundStamp, Ground: r.rules.Height.Ground(), View: water.GroundView{Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), Points: r.author, Native: d.nativePoints, Deformation: water.GroundDeformationInactive}}
	if e := d.preflightTerrainCandidate(nil, nil, true); e != nil {
		return ChangeSet{}, e
	}
	in.CandidateBytes = r.limits.MaxTraceBytes - r.limits.MaxTraceBytes/4
	bp := blight.Patch{Next: r.blight}
	var bpLive uint64
	consume := func(step cliff.ScheduleExecution) error {
		if step.Kind != cliff.ScheduleBuild && step.Kind != cliff.ScheduleHeight && step.Kind != cliff.ScheduleBlight {
			return nil
		}
		ids := []cliff.ChunkID{step.Chunk}
		upper, e := blight.ScheduledPeakBytes(bp.Next, ids)
		if e != nil {
			return e
		}
		live := bpLive + blightPatchBytes(bp)
		if e = d.preflightDocWorkspace(live, upper+8192+blight.OwnedUnionWorkspaceBytes); e != nil {
			return e
		}
		part, e := blight.Scheduled(bp.Next, blight.UpdateInput{Before: snapshot, Surface: cliff.HeightPatch{Next: step.Surface}, Limits: d.blightLimits()}, ids)
		if e != nil {
			return e
		}
		bpLive = blight.NewOwnedBytes(r.blight, part.Next)
		if bpLive > r.limits.MaxTraceBytes/4 {
			return ErrHistoryBudget
		}
		bp.Next = part.Next
		bp.Cost = part.Cost
		bp.CopiedBytes += part.CopiedBytes
		bp.NativeVisits = append(bp.NativeVisits, part.NativeVisits...)
		bp.ConsideredChunks = appendChunkUnique(bp.ConsideredChunks, part.ConsideredChunks...)
		bp.ChangedChunks = appendChunkUnique(bp.ChangedChunks, part.ChangedChunks...)
		bp.RemovedChunks = appendChunkUnique(bp.RemovedChunks, part.RemovedChunks...)
		bp.ChangedCells = appendCellUnique(bp.ChangedCells, part.ChangedCells...)
		return nil
	}
	sp, e := cliff.PrepareScheduleConsumed(r.surface, in, snapshot, cliff.Limits{MaxOwnedBytes: r.limits.MaxOwnedBytes, MaxExportBytes: r.limits.MaxExportBytes}, consume)
	if e != nil {
		return ChangeSet{}, e
	}
	if e = d.preflightDocWorkspace(bpLive+blightPatchBytes(bp), d.paletteWorkspaceUpper()); e != nil {
		return ChangeSet{}, e
	}
	delta, e := d.paletteDelta(r.surface, sp.Next, 0)
	if e != nil {
		return ChangeSet{}, e
	}
	var pathing *pathingPlan
	if len(sp.PathingChunks) > 0 {
		upper := d.pathingWorkspaceUpper(uint64(len(sp.PathingChunks))) + paletteBytes(delta) + uint64(len(sp.PathingChunks))*64
		if e = d.preflightDocWorkspace(bpLive+blightPatchBytes(bp), upper); e != nil {
			return ChangeSet{}, e
		}
		pathing = newPathingPlan(d.pathing, max(1, int(min(r.limits.MaxWorkSteps, uint64(d.pathing.width*d.pathing.height)))))
		pathing.palette = delta.AfterGroundIDs
		pathing.touched = true
		view := pointPlan{d: d}
		for _, id := range sp.PathingChunks {
			if e := pathing.rebuildTerrainChunks(&view, []cliff.ChunkID{id}); e != nil {
				return ChangeSet{}, e
			}
		}
	}
	sp = cliff.BindSchedulePathing(sp, d.executedPathingKeys(pathing, sp.PathingChunks))

	if bp.Next == r.blight {
		bpLive = uint64(unsafe.Sizeof(blight.State{}))
	}
	bp.Next = blight.RebindSurface(bp.Next, sp.Next)
	bp.Cost = bp.Next.Info().Cost
	bp.Cost.ExportBytes = bp.Next.SelectedExportBytes(bp.ChangedChunks) + bp.Next.SelectedExportBytes(bp.RemovedChunks)

	after := sp.Next.Info()
	p := &TerrainPlan{before: snapshot.Stamp, next: after.GroundStamp, surface: sp.Surface, blight: bp, palette: delta, schedule: sp}
	p.blightNewBytes = bpLive
	p.blightBudgetReady = true
	p.info = TerrainPlanInfo{DocID: d.id, CommandID: meta.CommandID, BaseRevision: d.revision, Revision: after.GroundStamp.Revision, Kind: TerrainPlanTopology, EventKind: TerrainEventMaintenance, CatalogKey: r.catalog.Info().Key, BeforeSurfaceKey: r.surface.Info().Key, AfterSurfaceKey: after.Key, BeforeBlightKey: r.blight.Info().Key, AfterBlightKey: bp.Next.Info().Key, BeforeLayerKey: r.surface.LayerState().Info().Key, AfterLayerKey: sp.Next.LayerState().Info().Key, TraceKey: [32]byte(sp.After.Key), AuthorChanged: len(delta.Appended) > 0, RuntimeChanged: r.surface.Info().DerivedKey != after.DerivedKey || r.blight.Info().DerivedKey != bp.Next.Info().DerivedKey, NativeMaintenance: true, SurfaceCost: sp.Next.Cost(), BlightCost: bp.Cost, BeforeOrder: sp.Before.Order, AfterOrder: sp.After.Order, BeforeAuthorKey: r.surface.AuthorKey(), AfterAuthorKey: sp.Next.AuthorKey(), BeforePaletteKey: r.surface.PaletteKey(), AfterPaletteKey: sp.Next.PaletteKey(), MaterialUniverseKey: cliff.Key(r.materials.info.Key), CommittedScopeKey: sp.After.ScopeKey, BeforeSchedule: sp.Before, AfterSchedule: sp.After, Ramp: true}
	d.bindPlanNative(p, &NativePointDelta{before: d.nativePoints, after: sp.Next.NativePoints()})
	p.budgetBefore = d.terrainBudgetCosts()
	p.info.SurfaceCost.ExportBytes = sp.Next.SelectedExportBytes(sp.Surface.Touched)
	for _, id := range sp.Touched {
		p.chunks = append(p.chunks, id)
	}
	sort.Slice(p.chunks, func(i, j int) bool { return p.chunks[i] < p.chunks[j] })
	if e := d.sealTerrainBudget(p); e != nil {
		return ChangeSet{}, e
	}
	if e := d.checkPoliciesTerrain(nil, nil, nil, nil, nil, p); e != nil {
		return ChangeSet{}, e
	}
	result := ChangeSet{DocID: d.id, CommandID: meta.CommandID, BaseRevision: d.revision, Revision: p.info.Revision, Terrain: p}
	if pathing != nil {
		result.Pathing = pathing.changes()
	}
	d.installPathing(pathing)
	d.installTerrain(p)
	d.revision = p.info.Revision
	d.publishState()
	return result, nil
}
func (d *Document) executedPathingKeys(plan *pathingPlan, chunks []cliff.ChunkID) map[cliff.ChunkID]cliff.Key {
	keys := map[cliff.ChunkID]cliff.Key{}
	if d.pathing == nil {
		return keys
	}
	cw := int(d.terrainRuntime.surface.Layout().Info().ChunkWidth)
	for _, id := range chunks {
		if _, ok := keys[id]; ok {
			continue
		}
		h := sha256.New()
		h.Write([]byte("R11/ExecutedWPMChunk/1"))
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(id)))
		cx, cy := int(id)%cw, int(id)/cw
		for y := cy * 16; y < min(d.pathing.height, (cy+1)*16); y++ {
			for x := cx * 16; x < min(d.pathing.width, (cx+1)*16); x++ {
				v := d.pathing.cell(y*d.pathing.width + x)
				if plan != nil {
					v = plan.cell(y*d.pathing.width + x)
				}
				h.Write(binary.LittleEndian.AppendUint32(nil, v.layers))
				for _, c := range v.counts {
					h.Write(binary.LittleEndian.AppendUint32(nil, c))
				}
			}
		}
		var key cliff.Key
		copy(key[:], h.Sum(nil))
		keys[id] = key
	}
	return keys
}

// 作者即时WPM尾也封入同笔执行根，不把纯palette或失败尝试冒刷新。
func (d *Document) bindTerrainPathing(p *TerrainPlan, pathing *pathingPlan, work *cliff.TopologyWork) error {
	if p == nil || !p.surface.Next.Scheduled() {
		return nil
	}
	var ids []cliff.ChunkID
	if pathing != nil && pathing.touched {
		if work != nil && !work.History && !work.RampFailure {
			ids = append(ids, work.PrimaryDisplayChunks...)
		} else if work == nil {
			for _, xy := range pointChunks(fromCliffChanges(p.changes, int(d.terrain.Width)), int(d.terrain.Width), int(d.terrain.Height)) {
				ids = append(ids, cliff.ChunkID(xy[1]*int(p.surface.Next.Layout().Info().ChunkWidth)+xy[0]))
			}
		}
	}
	if pathing != nil {
		cw := int(p.surface.Next.Layout().Info().ChunkWidth)
		extra := map[cliff.ChunkID]bool{}
		for index := range pathing.before {
			x, y := index%d.pathing.width, index/d.pathing.width
			extra[cliff.ChunkID(y/16*cw+x/16)] = true
		}
		var sorted []cliff.ChunkID
		for id := range extra {
			sorted = append(sorted, id)
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
		ids = appendChunkUnique(ids, sorted...)
	}
	sp := cliff.BindSchedulePathing(p.schedule, d.executedPathingKeys(pathing, ids))
	p.schedule = sp
	p.surface.Next = sp.Next
	p.info.AfterSurfaceKey = sp.Next.Info().Key
	p.info.AfterAuthorKey = sp.Next.AuthorKey()
	p.info.AfterPaletteKey = sp.Next.PaletteKey()
	p.info.AfterSchedule = sp.After
	p.blight.Next = blight.RebindSurface(p.blight.Next, sp.Next)
	p.info.AfterBlightKey = p.blight.Next.Info().Key
	p.info.RuntimeChanged = p.info.RuntimeChanged || p.info.BeforeSchedule.DerivedKey != sp.After.DerivedKey
	if p.topology != nil {
		var e error
		p.topology, e = p.topology.RebindScheduledAfter(sp.Next)
		if e != nil {
			return e
		}
	}
	if e := d.sealTerrainBudget(p); e != nil {
		return e
	}
	return nil
}
func fromCliffChanges(v []cliff.PointChange, width int) []TerrainPointChange {
	out := make([]TerrainPointChange, len(v))
	for i, c := range v {
		out[i] = TerrainPointChange{X: int(c.Index) % width, Y: int(c.Index) / width, Before: c.Before, After: c.After}
	}
	return out
}

func appendChunkUnique(dst []cliff.ChunkID, src ...cliff.ChunkID) []cliff.ChunkID {
	for _, id := range src {
		found := false
		for _, v := range dst {
			found = found || v == id
		}
		if !found {
			dst = append(dst, id)
		}
	}
	return dst
}
func appendCellUnique(dst []cliff.CellID, src ...cliff.CellID) []cliff.CellID {
	for _, id := range src {
		found := false
		for _, v := range dst {
			found = found || v == id
		}
		if !found {
			dst = append(dst, id)
		}
	}
	sort.Slice(dst, func(i, j int) bool { return dst[i] < dst[j] })
	return dst
}

// 32MiB预留分为纯核最多3/4和Doc表/路径/导出最多1/4，重体分配前即拒绝。
func (d *Document) preflightTerrainCandidate(points []TerrainPointChange, work *cliff.TopologyWork, maintenance bool) error {
	r := d.terrainRuntime
	if r == nil || !r.surface.Scheduled() {
		return nil
	}
	cap := r.limits.MaxTraceBytes
	if cap > 32<<20 {
		return ErrHistoryBudget
	}
	doc := d.batchRetained + uint64(unsafe.Sizeof(TerrainPlan{})) + d.paletteWorkspaceUpper() + uint64(len(points))*160 + blight.OwnedUnionWorkspaceBytes
	chunks := uint64(0)
	if work != nil {
		chunks = uint64(len(work.PrimaryDisplayChunks) + len(work.DirtyRebuildChunks) + len(work.HeightChunks))
		doc += uint64(len(work.PathingPoints)+len(work.QualificationPoints)) * 32
	}
	if maintenance {
		doc += d.pathingWorkspaceUpper(uint64(r.surface.SchedulePathingCount()))
	} else {
		doc += chunks * (pathingPageCells*uint64(unsafe.Sizeof(pathingCell{})) + 8192)
	}
	if doc > cap/4 {
		return ErrHistoryBudget
	}
	if !maintenance {
		cow := uint64(len(points))*8192 + chunks*(256*512+64<<10)
		if cow > cap*3/4 {
			return ErrHistoryBudget
		}
	}
	return nil
}

func (d *Document) paletteWorkspaceUpper() uint64 {
	r := d.terrainRuntime
	n := uint64(r.surface.RuntimeGroundCount())
	if r.materials != nil {
		n += uint64(r.materials.info.MaterialCount)
	}
	return n*(32+uint64(unsafe.Sizeof(TerrainPaletteAppend{}))+uint64(unsafe.Sizeof(TerrainMaterialGrant{}))+8) + 8192
}
func (d *Document) pathingWorkspaceUpper(chunks uint64) uint64 {
	if d.pathing == nil || chunks == 0 {
		return 0
	}
	cells := min(uint64(d.pathing.width)*uint64(d.pathing.height), chunks*256)
	pages := min(uint64(len(d.pathing.pages)), chunks*4)
	return pages*(pathingPageCells*uint64(unsafe.Sizeof(pathingCell{}))+64) + cells*64 + chunks*128 + 8192
}

func (d *Document) preflightDocWorkspace(live, extra uint64) error {
	cap := d.terrainRuntime.limits.MaxTraceBytes / 4
	if d.batchRetained > cap {
		return ErrHistoryBudget
	}
	cap -= d.batchRetained
	if live > cap || extra > cap-live {
		return ErrHistoryBudget
	}
	return nil
}
