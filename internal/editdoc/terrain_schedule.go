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
	snapshot := cliff.GroundSnapshot{Stamp: r.surface.Info().GroundStamp, Ground: r.rules.Height.Ground(), View: water.GroundView{Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), Points: r.author, Deformation: water.GroundDeformationInactive}}
	if e := d.preflightTerrainCandidate(nil, nil, true); e != nil {
		return ChangeSet{}, e
	}
	in.CandidateBytes = r.limits.MaxTraceBytes - r.limits.MaxTraceBytes/4
	sp, e := cliff.PrepareSchedule(r.surface, in, snapshot, cliff.Limits{MaxOwnedBytes: r.limits.MaxOwnedBytes, MaxExportBytes: r.limits.MaxExportBytes})
	if e != nil {
		return ChangeSet{}, e
	}
	delta, e := d.paletteDelta(r.surface, sp.Next, 0)
	if e != nil {
		return ChangeSet{}, e
	}
	var pathing *pathingPlan
	if len(sp.PathingChunks) > 0 {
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
	bp := blight.Patch{Next: r.blight}
	for _, step := range sp.Executions {
		if step.Kind != cliff.ScheduleBuild && step.Kind != cliff.ScheduleHeight && step.Kind != cliff.ScheduleBlight {
			continue
		}
		part, e := blight.Scheduled(bp.Next, blight.UpdateInput{Before: snapshot, Surface: cliff.HeightPatch{Next: step.Surface}, Limits: d.blightLimits()}, []cliff.ChunkID{step.Chunk})
		if e != nil {
			return ChangeSet{}, e
		}
		bp.Next = part.Next
		bp.Cost = part.Cost
		bp.CopiedBytes += part.CopiedBytes
		bp.NativeVisits = append(bp.NativeVisits, part.NativeVisits...)
		bp.ConsideredChunks = append(bp.ConsideredChunks, part.ConsideredChunks...)
		bp.ChangedChunks = appendChunkUnique(bp.ChangedChunks, part.ChangedChunks...)
		bp.RemovedChunks = appendChunkUnique(bp.RemovedChunks, part.RemovedChunks...)
		bp.ChangedCells = appendCellUnique(bp.ChangedCells, part.ChangedCells...)
	}
	sp.Executions = nil
	bp.Next = blight.RebindSurface(bp.Next, sp.Next)
	bp.Cost = bp.Next.Info().Cost

	after := sp.Next.Info()
	p := &TerrainPlan{before: snapshot.Stamp, next: after.GroundStamp, surface: sp.Surface, blight: bp, palette: delta, schedule: sp}
	p.info = TerrainPlanInfo{DocID: d.id, CommandID: meta.CommandID, BaseRevision: d.revision, Revision: after.GroundStamp.Revision, Kind: TerrainPlanTopology, EventKind: TerrainEventMaintenance, CatalogKey: r.catalog.Info().Key, BeforeSurfaceKey: r.surface.Info().Key, AfterSurfaceKey: after.Key, BeforeBlightKey: r.blight.Info().Key, AfterBlightKey: bp.Next.Info().Key, BeforeLayerKey: r.surface.LayerState().Info().Key, AfterLayerKey: sp.Next.LayerState().Info().Key, TraceKey: [32]byte(sp.After.Key), AuthorChanged: len(delta.Appended) > 0, RuntimeChanged: r.surface.Info().DerivedKey != after.DerivedKey || r.blight.Info().DerivedKey != bp.Next.Info().DerivedKey, NativeMaintenance: true, SurfaceCost: sp.Next.Cost(), BlightCost: bp.Cost, BeforeOrder: sp.Before.Order, AfterOrder: sp.After.Order, BeforeAuthorKey: r.surface.AuthorKey(), AfterAuthorKey: sp.Next.AuthorKey(), BeforePaletteKey: r.surface.PaletteKey(), AfterPaletteKey: sp.Next.PaletteKey(), MaterialUniverseKey: cliff.Key(r.materials.info.Key), CommittedScopeKey: sp.After.ScopeKey, BeforeSchedule: sp.Before, AfterSchedule: sp.After, Ramp: true}
	p.info.RetainedBytes = uint64(unsafe.Sizeof(*p)) + uint64(len(sp.Actions))*uint64(unsafe.Sizeof(cliff.ScheduleAction{})) + uint64(len(delta.AfterGroundIDs))*4 + uint64(len(delta.Appended))*uint64(unsafe.Sizeof(TerrainPaletteAppend{})) + sp.CopiedBytes + sp.Surface.CopiedBytes + bp.CopiedBytes
	full := p.info.SurfaceCost.OwnedBytes + p.info.BlightCost.OwnedBytes + uint64(len(r.author))*7 + uint64(unsafe.Sizeof(*r))
	if full > r.limits.MaxOwnedBytes || p.info.RetainedBytes > r.limits.MaxOwnedBytes-full || p.info.RetainedBytes > r.limits.MaxTraceBytes {
		return ChangeSet{}, ErrHistoryBudget
	}
	for _, id := range sp.Touched {
		p.chunks = append(p.chunks, id)
	}
	sort.Slice(p.chunks, func(i, j int) bool { return p.chunks[i] < p.chunks[j] })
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
	oldCopied := p.schedule.CopiedBytes
	sp := cliff.BindSchedulePathing(p.schedule, d.executedPathingKeys(pathing, ids))
	p.info.RetainedBytes += sp.CopiedBytes - oldCopied
	if p.info.RetainedBytes > d.terrainRuntime.limits.MaxTraceBytes {
		return ErrHistoryBudget
	}
	p.schedule = sp
	p.surface.Next = sp.Next
	p.info.AfterSurfaceKey = sp.Next.Info().Key
	p.info.AfterAuthorKey = sp.Next.AuthorKey()
	p.info.AfterPaletteKey = sp.Next.PaletteKey()
	p.info.AfterSchedule = sp.After
	p.blight.Next = blight.RebindSurface(p.blight.Next, sp.Next)
	p.info.AfterBlightKey = p.blight.Next.Info().Key
	p.info.RuntimeChanged = p.info.RuntimeChanged || p.info.BeforeSchedule.DerivedKey != sp.After.DerivedKey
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
	n := uint64(r.surface.RuntimeGroundCount())
	if r.materials != nil {
		n += uint64(r.materials.info.MaterialCount)
	}
	doc := uint64(unsafe.Sizeof(TerrainPlan{})) + n*32 + uint64(len(points))*160
	chunks := uint64(0)
	if work != nil {
		chunks = uint64(len(work.PrimaryDisplayChunks) + len(work.DirtyRebuildChunks) + len(work.HeightChunks))
		doc += uint64(len(work.PathingPoints)+len(work.QualificationPoints)) * 32
	}
	if maintenance {
		pages := uint64(r.surface.SchedulePathingCount())
		doc += pages * (pathingPageCells*uint64(unsafe.Sizeof(pathingCell{})) + 8192)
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
