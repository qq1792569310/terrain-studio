package editdoc

import (
	"crypto/sha256"
	"math"
	"sort"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

// 三阶段在私有运行前缀上规划，既不安装作者页，也不执行shore/FX构造。
func (d *Document) planWaterTerrain(meta Meta, a *waterAuthor, forceAuthor bool) (*TerrainPlan, *pathingPlan, error) {
	originalRuntime, originalNative, originalPath := d.terrainRuntime, d.nativePoints, d.pathing
	if originalRuntime == nil || originalPath == nil || len(a.stages) == 0 || len(a.stages) > 3 {
		return nil, nil, ErrInvalidEdit
	}
	changed := forceAuthor || len(a.points) != 0 || len(a.cliffDelta.Appended) != 0
	if t := d.specialPending; t != nil && t.structural {
		changed = changed || d.effectiveSpecialTailKey(t.beforeCanonical, [32]byte(t.before.AuthorKey())) != d.effectiveSpecialTailKey(true, [32]byte(t.after.AuthorKey()))
	}
	next := originalRuntime.surface.Info().GroundStamp
	if changed {
		if next.Revision == math.MaxUint64 {
			return nil, nil, ErrInvalidEdit
		}
		next.Revision++
	}
	batch, e := cliff.BeginAuthorBatch(originalRuntime.surface, next)
	if e != nil {
		return nil, nil, e
	}
	current := *originalRuntime
	pathState := *originalPath
	pathState.pages = append([][]pathingCell(nil), originalPath.pages...)
	d.terrainRuntime = &current
	d.pathing = &pathState
	d.terrainBatch = batch
	d.terrainBatchNext = next
	defer func() {
		d.terrainRuntime = originalRuntime
		d.nativePoints = originalNative
		d.pathing = originalPath
		d.terrainBatch = nil
		d.terrainBatchNext = cliff.GroundStamp{}
		d.batchRetained = 0
		d.pendingCliff = TerrainCliffPaletteDelta{}
	}()
	order := meta.TerrainOrder
	if order == 0 {
		order = originalRuntime.surface.ScheduleInfo().Order + 1
	}
	if order <= originalRuntime.surface.ScheduleInfo().Order || order > math.MaxUint64-uint64(len(a.stages)-1) {
		return nil, nil, ErrInvalidEdit
	}
	outer := &TerrainPlan{nativeBefore: originalNative, nativeAfter: a.stages[len(a.stages)-1].native, cliffPalette: a.cliffDelta, catalogBefore: originalRuntime.catalog, changes: toCliffChanges(a.points, int(d.terrain.Width)), ensures: append([]TerrainWaterEnsure(nil), a.ensures...)}
	combinedPath := newPathingPlan(originalPath, max(1, int(min(d.historyLimit/16, 1<<20))))
	for i, stage := range a.stages {
		if t := d.specialPending; t != nil {
			t.planAfter = stage.special
			t.planEvents = stage.events
		}
		d.pendingNative = stage.native
		d.pendingNativeErr = nil
		d.pendingCliff = TerrainCliffPaletteDelta{}
		if i == 0 {
			d.pendingCliff = a.cliffDelta
		}
		m := meta
		m.TerrainOrder = order + uint64(i)
		work := stage.work
		p, e := d.planTerrain(m, stage.points, len(stage.points) != 0 || i == 0 && len(a.cliffDelta.Appended) > 0, &work, 0)
		if e != nil {
			return nil, nil, e
		}
		var path *pathingPlan
		if i != 0 {
			if len(stage.pathing) > 0 {
				work.PrimaryDisplayChunks = stage.pathing
				if e = d.preflightDocWorkspace(0, d.pathingWorkspaceUpper(uint64(len(stage.pathing)))); e != nil {
					return nil, nil, e
				}
			}
			path, e = d.planPathingWork(stage.points, nil, nil, nil, nil, &work)
			if e != nil {
				return nil, nil, e
			}
			if e = d.bindTerrainPathing(p, path, &work); e != nil {
				return nil, nil, e
			}
		}
		if e = batch.RebindCurrent(p.surface.Next); e != nil {
			return nil, nil, e
		}
		if path != nil {
			for index := range path.before {
				if _, ok := combinedPath.before[index]; !ok {
					combinedPath.before[index] = pathingDisk(originalPath.cell(index).layers, 3)
				}
			}
			for id, page := range path.pages {
				combinedPath.pages[id] = page
			}
			combinedPath.touched = combinedPath.touched || path.touched
			d.installPathing(path)
		}
		outer.stages = append(outer.stages, p)
		d.batchRetained += p.info.RetainedBytes
		current.surface, current.blight = p.surface.Next, p.blight.Next
		current.catalog = p.catalogAfter
		d.nativePoints = stage.native
	}
	first, last := outer.stages[0], outer.stages[len(outer.stages)-1]
	outer.info = last.info
	outer.info.Kind = TerrainPlanWater
	outer.info.BaseRevision = meta.ExpectedRevision
	outer.info.AuthorChanged = changed
	outer.info.RandomDraws = a.draws
	outer.info.BeforeSurfaceKey = first.info.BeforeSurfaceKey
	outer.info.BeforeBlightKey = first.info.BeforeBlightKey
	outer.info.BeforeLayerKey = first.info.BeforeLayerKey
	outer.info.CatalogKey = first.info.CatalogKey
	outer.info.BeforeAuthorKey = first.info.BeforeAuthorKey
	outer.info.BeforePaletteKey = first.info.BeforePaletteKey
	outer.info.BeforeOrder = first.info.BeforeOrder
	outer.info.BeforeSchedule = first.info.BeforeSchedule
	outer.info.RuntimeChanged = true
	outer.info.NativeMaintenance = true
	outer.before, outer.next = first.before, last.next
	outer.surface = last.surface
	outer.blight = last.blight
	outer.schedule = last.schedule
	outer.schedule.Before = first.schedule.Before
	outer.schedule.Surface = outer.surface
	outer.catalogAfter = last.catalogAfter
	if t := d.specialPending; t != nil {
		if e := d.sealSpecialTransition(outer, t.before, t.after, t.events); e != nil {
			return nil, nil, e
		}
	}
	outer.palette = last.palette
	if first.palette.AfterGroundIDs != nil {
		outer.palette.BeforePaletteKey = first.palette.BeforePaletteKey
		outer.palette.BeforeCount = first.palette.BeforeCount
		outer.palette.Appended = nil
		outer.palette.Grants = nil
		for _, s := range outer.stages {
			outer.palette.Appended = append(outer.palette.Appended, s.palette.Appended...)
			outer.palette.Grants = append(outer.palette.Grants, s.palette.Grants...)
		}
	}
	pm, cm, km := map[cliff.PointID]bool{}, map[cliff.CellID]bool{}, map[cliff.ChunkID]bool{}
	for _, s := range outer.stages {
		for _, q := range s.points {
			pm[q] = true
		}
		for _, q := range s.cells {
			cm[q] = true
		}
		for _, q := range s.chunks {
			km[q] = true
		}
	}
	outer.points = sortedCliffPoints(pm)
	for q := range cm {
		outer.cells = append(outer.cells, q)
	}
	for q := range km {
		outer.chunks = append(outer.chunks, q)
	}
	sort.Slice(outer.cells, func(i, j int) bool { return outer.cells[i] < outer.cells[j] })
	sort.Slice(outer.chunks, func(i, j int) bool { return outer.chunks[i] < outer.chunks[j] })
	b := originalRuntime.water
	outer.waterInfo = &TerrainWaterPlanInfo{Origin: TerrainWaterOriginDeepShallow, CatalogKey: b.CatalogKey, DefinitionKey: b.DefinitionKey, BeforeNativeKey: originalNative.Info().Key, AfterNativeKey: outer.nativeAfter.Info().Key, BeforeCreated: originalRuntime.waterCreated, AfterCreated: a.created, CliffID: d.stroke.begin.Water.CliffID, FullCliffIndex: int32(a.typ), StoredCliffType: uint8(a.typ) & 15}
	finalNativeKey := outer.nativeAfter.Info().Key
	outer.info.TraceKey = sha256.Sum256(append([]byte("R14/5F0510/1"), finalNativeKey[:]...))
	outer.budgetBefore = first.budgetBefore
	outer.budgetAfter = first.budgetAfter
	outer.budgetAfter.SurfaceOwnedBytes = last.budgetAfter.SurfaceOwnedBytes
	outer.budgetAfter.BlightOwnedBytes = last.budgetAfter.BlightOwnedBytes
	outer.budgetAfter.NativeOwnedBytes = last.budgetAfter.NativeOwnedBytes
	if len(last.palette.AfterGroundIDs) > len(first.palette.AfterGroundIDs) {
		outer.budgetAfter.DocumentOwnedBytes += uint64(len(last.palette.AfterGroundIDs)-len(first.palette.AfterGroundIDs)) * 4
	}
	mergeWaterStagePatches(outer)
	var metaBytes, exports uint64
	states := []*cliff.State{originalRuntime.surface}
	bs := []*blight.State{originalRuntime.blight}
	ns := []*water.NativePointView{originalNative}
	for _, s := range outer.stages {
		states = append(states, s.surface.Next)
		bs = append(bs, s.blight.Next)
		ns = append(ns, s.nativeAfter)
		metaBytes += s.info.RetainedBytes
		exports += s.info.ExportBytes
	}
	outerBytes := uint64(unsafe.Sizeof(*outer)) + uint64(cap(outer.stages))*8 + uint64(cap(outer.changes))*uint64(unsafe.Sizeof(cliff.PointChange{})) + uint64(cap(outer.points)+cap(outer.cells)+cap(outer.chunks))*4 + surfacePatchBytes(outer.surface) + blightPatchBytes(outer.blight) + scheduleListBytes(outer.schedule) + uint64(cap(outer.ensures))*uint64(unsafe.Sizeof(TerrainWaterEnsure{}))
	census, e := cliff.NewOwnedUnionCensus(states)
	if e != nil {
		return nil, nil, e
	}
	workspace := census.Workspace()
	// batchRetained已含本组stage R；只另付父小头及本次目录，不重复加metaBytes。
	// R86d：荒芜目录按本图布局与不同根数报价，替代原固定2MiB。
	remaining := current.limits.MaxTraceBytes
	for _, n := range []uint64{d.batchRetained, outerBytes, workspace, blight.OwnedUnionWorkspace(bs)} {
		if n > remaining {
			return nil, nil, ErrHistoryBudget
		}
		remaining -= n
	}
	if _, e = census.UnionBytes(workspace); e != nil {
		return nil, nil, e
	}
	if _, e = blight.OwnedUnionBytes(bs); e != nil {
		return nil, nil, e
	}
	nativeUnion, e := water.NativePointsOwnedBytes(ns)
	if e != nil {
		return nil, nil, e
	}
	if nativeUnion < originalNative.Info().OwnedBytes {
		return nil, nil, ErrInvalidEdit
	}
	metaBytes += outerBytes
	exports += 3*surfacePatchBytes(outer.surface) + blightPatchBytes(outer.blight) + 2*scheduleListBytes(outer.schedule) + uint64(cap(outer.changes))*uint64(unsafe.Sizeof(cliff.PointChange{}))
	if metaBytes > current.limits.MaxTraceBytes || exports > current.limits.MaxExportBytes {
		return nil, nil, ErrHistoryBudget
	}
	outer.info.RetainedBytes = metaBytes
	outer.info.ExportBytes = exports
	// display真追加Ground头也属持久作者净变；仅重新规划纯派生，不重跑作者/RNG。
	if !changed && len(outer.palette.Appended) > 0 {
		d.terrainRuntime = originalRuntime
		d.nativePoints = originalNative
		d.pathing = originalPath
		d.terrainBatch = nil
		d.batchRetained = 0
		outer = nil
		combinedPath = nil
		batch = nil
		return d.planWaterTerrain(meta, a, true)
	}
	savedRuntime := d.terrainRuntime
	d.terrainRuntime = originalRuntime
	renderErr := d.sealTerrainRenderBudget(outer)
	d.terrainRuntime = savedRuntime
	if renderErr != nil {
		return nil, nil, renderErr
	}
	sealTerrainStages(outer)
	return outer, combinedPath, nil
}

// 外层patch从真正旧Scene通向末根；子段的中间净差仍只留在有序束里。
func mergeWaterStagePatches(p *TerrainPlan) {
	finalS, finalB, finalSchedule := p.surface, p.blight, p.schedule
	h := cliff.HeightPatch{Next: finalS.Next, OwnedBytes: finalS.OwnedBytes}
	b := blight.Patch{Next: finalB.Next, Cost: finalB.Cost}
	sp := cliff.SchedulePatch{Next: finalSchedule.Next, Before: p.stages[0].schedule.Before, After: finalSchedule.After}
	normals := map[cliff.PointID]cliff.PointNormalChange{}
	display := map[cliff.PointID]cliff.DisplayTile{}
	for _, s := range p.stages {
		q := s.surface
		h.NativeVisits = append(h.NativeVisits, q.NativeVisits...)
		h.ReverseVisits = append(h.ReverseVisits, q.ReverseVisits...)
		h.Touched = appendChunkUnique(h.Touched, q.Touched...)
		h.ChangedSurfaceCells = appendCellUnique(h.ChangedSurfaceCells, q.ChangedSurfaceCells...)
		h.CopiedBytes += q.CopiedBytes
		for _, n := range q.PointNormals {
			if old, ok := normals[n.Point]; ok {
				n.Before = old.Before
			}
			normals[n.Point] = n
		}
		for _, d := range q.DisplayDelta {
			display[d.Point] = d
		}
		r := s.blight
		b.NativeVisits = append(b.NativeVisits, r.NativeVisits...)
		b.ReverseVisits = append(b.ReverseVisits, r.ReverseVisits...)
		b.ConsideredChunks = appendChunkUnique(b.ConsideredChunks, r.ConsideredChunks...)
		b.ChangedChunks = appendChunkUnique(b.ChangedChunks, r.ChangedChunks...)
		b.RemovedChunks = appendChunkUnique(b.RemovedChunks, r.RemovedChunks...)
		b.ChangedCells = appendCellUnique(b.ChangedCells, r.ChangedCells...)
		b.CopiedBytes += r.CopiedBytes
		v := s.schedule
		sp.Actions = append(sp.Actions, v.Actions...)
		sp.Executions = append(sp.Executions, v.Executions...)
		sp.Rebuilt = appendChunkUnique(sp.Rebuilt, v.Rebuilt...)
		sp.Destroyed = appendChunkUnique(sp.Destroyed, v.Destroyed...)
		sp.CacheCreated = appendChunkUnique(sp.CacheCreated, v.CacheCreated...)
		sp.CacheRetired = appendChunkUnique(sp.CacheRetired, v.CacheRetired...)
		sp.Touched = appendChunkUnique(sp.Touched, v.Touched...)
		sp.PathingChunks = appendChunkUnique(sp.PathingChunks, v.PathingChunks...)
		sp.BlightChunks = appendChunkUnique(sp.BlightChunks, v.BlightChunks...)
		sp.CopiedBytes += v.CopiedBytes
		sp.AllocatedBytes += v.AllocatedBytes
		sp.RetainedBytes += v.RetainedBytes
		sp.PeakBytes = max(sp.PeakBytes, v.PeakBytes)
	}
	ids := make([]cliff.PointID, 0, len(normals))
	for id := range normals {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		h.PointNormals = append(h.PointNormals, normals[id])
	}
	ids = ids[:0]
	for id := range display {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		h.DisplayDelta = append(h.DisplayDelta, display[id])
	}
	sp.Surface = h
	p.surface, p.blight, p.schedule = h, b, sp
}
