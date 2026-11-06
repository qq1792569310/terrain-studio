package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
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
	if e := d.preflightTerrainCandidate(nil, nil, &in); e != nil {
		return ChangeSet{}, e
	}
	in.CandidateBytes = r.limits.MaxTraceBytes - r.limits.MaxTraceBytes/4
	bp := blight.Patch{Next: r.blight}
	var bpLive uint64
	var bpScratch uint64
	var pathing *pathingPlan
	lastKeys := map[cliff.ChunkID]cliff.Key{}
	markerCalls := &terrainMarkerTrace{}
	pathingLive := func() uint64 { return maintenancePathingBytes(pathing, lastKeys) }
	docLive := func() (uint64, error) {
		n, e := historyAdd(bpLive, blightPatchBytes(bp))
		if e != nil {
			return 0, e
		}
		n, e = historyAdd(n, bpScratch)
		if e != nil {
			return 0, e
		}
		n, e = historyAdd(n, pathingLive())
		if e != nil {
			return 0, e
		}
		return historyAdd(n, markerTraceOwnedBytes(markerCalls))
	}
	bpSession, scratch, e := blight.BeginScheduledMaintenance(r.blight, func(workspace uint64) error {
		live, e := docLive()
		if e != nil {
			return e
		}
		return d.preflightDocWorkspace(live, workspace)
	})
	if e != nil {
		return ChangeSet{}, e
	}
	bpScratch = scratch
	consume := func(step cliff.ScheduleExecution) error {
		if (step.Kind == cliff.ScheduleBuild || step.Kind == cliff.ScheduleMaterial) && step.Surface.NativePoints() != nil {
			l := step.Surface.Layout().Info()
			x, y := uint32(step.Chunk)%l.ChunkWidth*4, uint32(step.Chunk)/l.ChunkWidth*4
			rect, e := cliff.NormalizeMarkerRefresh(l.Width-1, l.Height-1, [4]int64{int64(y), int64(x), int64(min(y+4, l.Height-1)), int64(min(x+4, l.Width-1))})
			if e != nil {
				return e
			}
			upper, e := markerAppendUpper(markerCalls, step.Surface.NativePoints(), rect)
			if e != nil {
				return e
			}
			live, e := docLive()
			if e != nil {
				return e
			}
			if e = d.preflightDocWorkspace(live, upper); e != nil {
				return e
			}
			source := TerrainMarkerScheduledBuild
			if step.Kind == cliff.ScheduleMaterial {
				source = TerrainMarkerScheduledMaterial
			}
			if e = appendMarkerRefresh(markerCalls, source, TerrainMarkerNoLeaf, in.BeforeOrder, step.Surface.ScheduleInfo().Order, [32]byte(step.Surface.ScheduleInfo().Key), step.Surface.NativePoints(), rect); e != nil {
				return e
			}
			markerCalls.info.RetainedBytes = markerTraceOwnedBytes(markerCalls)
		}
		if step.Kind != cliff.ScheduleBuild && step.Kind != cliff.ScheduleHeight && step.Kind != cliff.ScheduleBlight {
			return nil
		}
		ids := []cliff.ChunkID{step.Chunk}
		upper, e := blight.ScheduledPeakBytes(bp.Next, ids)
		if e != nil {
			return e
		}
		live, e := docLive()
		if e != nil {
			return e
		}
		// R86c：荒芜去重工作区按本图布局预扣（NewOwnedBytes(r.blight, part.Next)同布局一对）。
		if e = d.preflightDocWorkspace(live, upper+8192+r.blight.PairWorkspaceBytes()); e != nil {
			return e
		}
		part, added, e := bpSession.Apply(blight.UpdateInput{Before: snapshot, Surface: cliff.HeightPatch{Next: step.Surface}, Limits: d.blightLimits()}, ids)
		if e != nil {
			return e
		}
		bpLive = added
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
	consumePathing := func(step cliff.ScheduleExecution) (cliff.SchedulePathingResult, error) {
		if step.Kind != cliff.SchedulePathing || step.Surface == nil {
			return cliff.SchedulePathingResult{}, ErrInvalidEdit
		}
		// 每块首次分配前合计BP与WPM，不能让两者各占满同一Doc信用。
		upper := d.pathingWorkspaceUpper(1) + (128 << 10)
		live, e := docLive()
		if e != nil {
			return cliff.SchedulePathingResult{}, e
		}
		// 物理寻路块按实际持有量分笔：已过Doc信用一半即留待下一笔维护，余量给resident重建块与封口；每笔至少执行一块。
		if step.Deferrable && pathing != nil && live+upper > r.limits.MaxTraceBytes/8 {
			return cliff.SchedulePathingResult{Deferred: true}, nil
		}
		if e := d.preflightDocWorkspace(live, upper); e != nil {
			return cliff.SchedulePathingResult{}, e
		}
		if pathing == nil {
			pathing = newPathingPlan(d.pathing, max(1, int(min(r.limits.MaxWorkSteps, uint64(d.pathing.width*d.pathing.height)))))
		}
		view := pointPlan{d: d, native: step.Surface.NativePoints()}
		feedback, e := pathing.rebuildTerrainMaintenanceChunk(&view, step.Surface, step.Chunk)
		if e != nil {
			return cliff.SchedulePathingResult{}, e
		}
		if feedback.VisitedCells != 0 {
			key, err := d.executedPathingStageKey(step.Surface, pathing, step.Chunk)
			if err != nil {
				return cliff.SchedulePathingResult{}, err
			}
			lastKeys[step.Chunk] = key
		}
		live, e = docLive()
		if e != nil {
			return cliff.SchedulePathingResult{}, e
		}
		if e = d.preflightDocWorkspace(live, 0); e != nil {
			return cliff.SchedulePathingResult{}, e
		}
		return feedback, nil
	}
	sp, e := cliff.PrepareScheduleMarkerConsumed(r.surface, in, snapshot, cliff.Limits{MaxOwnedBytes: r.limits.MaxOwnedBytes, MaxExportBytes: r.limits.MaxExportBytes}, consume, consumePathing, func() ([]*water.NativePointView, uint64) {
		return nil, markerTraceOwnedBytes(markerCalls)
	})
	if e != nil {
		return ChangeSet{}, e
	}
	live, e := docLive()
	if e != nil {
		return ChangeSet{}, e
	}
	if e = d.preflightDocWorkspace(live, d.paletteWorkspaceUpper()); e != nil {
		return ChangeSet{}, e
	}
	delta, e := d.paletteDelta(r.surface, sp.Next, 0)
	if e != nil {
		return ChangeSet{}, e
	}
	// 键已在每次真实callback内取当时输入与输出；末尾不再重算或借末根替代。
	fullAfter := sp.Next.Cost().OwnedBytes
	var nativeRoots [2]*water.NativePointView
	nativeRoots[0], nativeRoots[1] = r.surface.NativePoints(), sp.Next.NativePoints()
	nativeOwned, e := water.NativePointsOwnedBytes(nativeRoots[:])
	if e != nil {
		return ChangeSet{}, e
	}
	var nativeBase uint64
	if nativeRoots[0] != nil {
		nativeBase = nativeRoots[0].Info().OwnedBytes
	}
	if nativeOwned < nativeBase {
		return ChangeSet{}, ErrInvalidEdit
	}
	nativeExtra := nativeOwned - nativeBase
	sp, e = cliff.BindSchedulePathingWithWorkspace(sp, lastKeys, func(addedUpper, workspace uint64) error {
		if e := d.preflightDocWorkspace(live, addedUpper); e != nil {
			return e
		}
		if workspace <= cliff.OwnedUnionWorkspaceBytes {
			return nil
		}
		// fullAfter在freeze前冻结；回调时新票据尚未填owned，不能读取候选Cost。
		remaining := r.limits.MaxTraceBytes
		for _, n := range []uint64{d.batchRetained, fullAfter, addedUpper, live, nativeExtra, workspace} {
			if n > remaining {
				return ErrHistoryBudget
			}
			remaining -= n
		}
		return nil
	})
	if e != nil {
		return ChangeSet{}, e
	}

	bp.Next, bpLive, e = bpSession.RebindSurface(sp.Next)
	if e != nil {
		return ChangeSet{}, e
	}
	// 会话仅属本次M的scratch；Plan封口继续只记真实返回根。
	bpSession = nil
	bpScratch = 0
	bp.Cost = bp.Next.Info().Cost
	bp.Cost.ExportBytes = bp.Next.SelectedExportBytes(bp.ChangedChunks) + bp.Next.SelectedExportBytes(bp.RemovedChunks)

	after := sp.Next.Info()
	p := &TerrainPlan{before: snapshot.Stamp, next: after.GroundStamp, surface: sp.Surface, blight: bp, palette: delta, schedule: sp, markerTrace: markerCalls}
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

// 执行键只取该call实际输入与输出；不混入维护票据或结束后的另一个Surface。
func (d *Document) executedPathingStageKey(stage *cliff.State, plan *pathingPlan, id cliff.ChunkID) (cliff.Key, error) {
	if stage == nil || plan == nil || plan.source == nil || d.terrainRuntime == nil || len(d.id) > math.MaxUint32 || len(plan.source.rules.ID) > math.MaxUint32 {
		return cliff.Key{}, ErrInvalidEdit
	}
	x0, y0, x1, y1, e := maintenanceChunkRect(stage, id, plan.source.width, plan.source.height)
	if e != nil {
		return cliff.Key{}, e
	}
	h := sha256.New()
	h.Write([]byte("R21/ExecutedWPMStage/1"))
	var b [4]byte
	u32 := func(v uint32) { binary.LittleEndian.PutUint32(b[:], v); h.Write(b[:]) }
	f32 := func(v float32) { u32(math.Float32bits(v)) }
	u8 := func(v bool) {
		if v {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	text := func(v string) { u32(uint32(len(v))); io.WriteString(h, v) }
	text(d.id)
	text(plan.source.rules.ID)
	h.Write(d.terrainRuntime.rules.SourceKey[:])
	g := stage.Layout().Info()
	h.Write(g.Key[:])
	for _, v := range []uint32{g.Width, g.Height, g.CellWidth, g.CellHeight, g.ChunkWidth, g.ChunkHeight} {
		u32(v)
	}
	for _, v := range []float32{g.AuthorOrigin[0], g.AuthorOrigin[1], g.NativeOrigin[0], g.NativeOrigin[1]} {
		f32(v)
	}
	author := stage.AuthorKey()
	h.Write(author[:])
	var zero [32]byte
	native := stage.NativePoints()
	u8(native != nil)
	if native != nil {
		key := native.Info().Key
		h.Write(key[:])
	} else {
		h.Write(zero[:])
	}
	palette := stage.PaletteKey()
	h.Write(palette[:])
	count := stage.RuntimeGroundCount()
	u32(count)
	prefix := min(count, 16)
	h.Write([]byte{byte(prefix)})
	for i := uint32(0); i < prefix; i++ {
		runtime, err := stage.RuntimeGround(i)
		if err != nil {
			return cliff.Key{}, err
		}
		id := [4]byte(runtime.ID)
		h.Write(id[:])
		row, present := plan.source.ground[id]
		u8(present)
		u32(uint32(row.Buildable))
		u32(uint32(row.Walkable))
		u32(uint32(row.Flyable))
	}
	special := stage.SpecialRuntime()
	u8(special != nil)
	if special != nil {
		key := special.Info().Key
		h.Write(key[:])
	} else {
		h.Write(zero[:])
	}
	u8(d.brushRules != nil)
	if d.brushRules != nil {
		f32(d.brushRules.MaxHeight)
	} else {
		f32(0)
	}
	for _, corner := range plan.source.rules.Bounds {
		f32(corner[0])
		f32(corner[1])
	}
	water := plan.source.rules.Water
	u8(water.Present)
	f32(water.Height)
	f32(water.DeepLevelPathing)
	u32(uint32(water.Special))
	for _, v := range []int{plan.source.width, plan.source.height, int(id), x0, y0, x1, y1} {
		u32(uint32(v))
	}
	// 字节编码固定row-major；真实writer的x外y内访问序保持独立。
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			v := plan.cell(y*plan.source.width + x)
			u32(v.layers)
			u32(v.counts[0])
			u32(v.counts[1])
		}
	}
	var key cliff.Key
	copy(key[:], h.Sum(nil))
	return key, nil
}

// 只计本笔WPM候选及最后执行键的仍活私有分配；旧source由Doc已有预算持有。
func maintenancePathingBytes(p *pathingPlan, keys map[cliff.ChunkID]cliff.Key) uint64 {
	n := uint64(len(keys))*128 + 512
	if p == nil {
		return n
	}
	n += uint64(unsafe.Sizeof(*p)) + uint64(len(p.before))*96 + uint64(len(p.pages))*128 + uint64(cap(p.palette))*4 + 1024
	for _, page := range p.pages {
		n += uint64(cap(page)) * uint64(unsafe.Sizeof(pathingCell{}))
	}
	return n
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
	retained := p.info.RetainedBytes
	var added uint64
	sp, e := cliff.BindSchedulePathingWithWorkspace(p.schedule, d.executedPathingKeys(pathing, ids), func(addedUpper, workspace uint64) error {
		added = addedUpper
		cap := d.terrainRuntime.limits.MaxTraceBytes
		for _, n := range []uint64{d.batchRetained, retained, addedUpper, workspace} {
			if n > cap {
				return ErrHistoryBudget
			}
			cap -= n
		}
		return nil
	})
	if e != nil {
		return e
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
	if p.topology != nil {
		var e error
		p.topology, e = p.topology.RebindScheduledAfter(sp.Next)
		if e != nil {
			return e
		}
	}
	upper, e := historyAdd(retained, added)
	if e != nil {
		return e
	}
	if e := d.sealTerrainBudgetWithUpper(p, upper); e != nil {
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

// cliff.CandidateBudgetBytes预留分为纯核最多3/4和Doc表/路径/导出最多1/4，重体分配前即拒绝。
func (d *Document) preflightTerrainCandidate(points []TerrainPointChange, work *cliff.TopologyWork, maintenance *cliff.ScheduleInput) error {
	r := d.terrainRuntime
	if r == nil || !r.surface.Scheduled() {
		return nil
	}
	cap := r.limits.MaxTraceBytes
	if cap > cliff.CandidateBudgetBytes {
		return ErrHistoryBudget
	}
	// R86c：荒芜NewOwnedBytes去重工作区按本图布局计，不再固定2MiB（大图不足、小图多扣）。
	doc := d.batchRetained + uint64(unsafe.Sizeof(TerrainPlan{})) + d.paletteWorkspaceUpper() + uint64(len(points))*160 + r.blight.PairWorkspaceBytes()
	chunks := uint64(0)
	if work != nil {
		// 调度历史回放只置脏位，块重建与寻路留给维护；特殊结构回放仍按块重建寻路。
		// 水作者不走地形寻路重建（plateau段的块寻路另按实际块预检），特殊结构真变时才按块重建。
		special := d.specialPending != nil && (!work.Water || d.specialPending.structural)
		if !work.History && !work.Water || special {
			chunks = uint64(len(work.PrimaryDisplayChunks) + len(work.DirtyRebuildChunks) + len(work.HeightChunks))
		}
		doc += uint64(len(work.PathingPoints)+len(work.QualificationPoints)) * 32
	}
	if maintenance != nil {
		// 整轮维护先付寻路页COW与逐块键的最坏上界；逐格before项随实际改格增长，
		// 由consumePathing每块分配前后按实际持有量核同一1/4 Doc信用，不再按全部脏块格数预扣（大图整图改动）。
		unique, calls := r.surface.SchedulePathingUpperBound(*maintenance)
		if d.pathing != nil && unique != 0 {
			pages := min(uint64(len(d.pathing.pages)), uint64(unique)*4)
			doc += pages*(pathingPageCells*uint64(unsafe.Sizeof(pathingCell{}))+64) + uint64(unique)*128 + 8192
		}
		doc += uint64(calls) * 128
	} else {
		doc += chunks * (pathingPageCells*uint64(unsafe.Sizeof(pathingCell{})) + 8192)
	}
	if doc > cap/4 {
		return candidateBudgetError("作者候选Doc表/寻路/导出工作区", doc, cap/4)
	}
	if maintenance == nil {
		cow := d.terrainAuthorCowUpper(points, work)
		if cow > cap*3/4 {
			return candidateBudgetError(fmt.Sprintf("作者候选地形COW（%d点）", len(points)), cow, cap*3/4)
		}
	}
	return nil
}

// 重体分配前按预算拒绝：写明哪项预算、需多少、剩多少。
func candidateBudgetError(stage string, need, remain uint64) error {
	return fmt.Errorf("%w：%s需%d字节，剩%d", ErrHistoryBudget, stage, need, remain)
}

func (d *Document) terrainAuthorCowUpper(points []TerrainPointChange, work *cliff.TopologyWork) uint64 {
	scheduled := d.terrainRuntime.surface.Scheduled()
	chunks := uint64(0)
	// 历史回放的作者步清空三类块表（prepareAuthorWithWorkspace），不计块COW。
	// 调度表面作者均递延（prepareAuthorWithWorkspace）：重建块与高度块只置脏位交维护，作者期只复制主显示块。
	if work != nil && !work.History {
		switch {
		case !scheduled:
			chunks = uint64(len(work.PrimaryDisplayChunks) + len(work.DirtyRebuildChunks) + len(work.HeightChunks))
		case !work.RampFailure:
			chunks = uint64(len(work.PrimaryDisplayChunks))
		}
	}
	// 递延作者每改点同cliff报价：整表纯下标重映射按PaletteChangeUpperBytes，其余按DeferredChangeUpperBytes；
	// 非调度表面的高度改动按8KiB。
	var n uint64
	for _, c := range points {
		switch {
		case work != nil && (work.PaletteRewrite || work.CliffPalette) && cliff.PaletteOnlyChange(cliff.PointChange{Before: c.Before, After: c.After}):
			n += cliff.PaletteChangeUpperBytes
		case scheduled:
			n += cliff.DeferredChangeUpperBytes
		default:
			n += 8192
		}
	}
	return n + chunks*(256*512+64<<10)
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
		return candidateBudgetError("Doc工作区（批内已留）", d.batchRetained, cap)
	}
	cap -= d.batchRetained
	if live > cap || extra > cap-live {
		return candidateBudgetError(fmt.Sprintf("Doc工作区（已持%d字节）本步", live), extra, cap-min(live, cap))
	}
	return nil
}
