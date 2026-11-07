package cliff

import (
	"slices"
	"testing"
)

func TestPrepareAuthorSchedulePageBatch(t *testing.T) {
	const width = 65
	logical, snap, catalog := r10TopologyFixture(t, width, 69, 14, false, 1, true)
	cold, err := ColdSchedule(logical, rlimits())
	if err != nil {
		t.Fatal(err)
	}
	maintained := r11ScheduleMaintain(t, cold, snap, [4]float32{-4096, -4096, 8192, 8192})
	before := BindSchedulePathing(maintained, map[ChunkID]Key{255: {1}, 256: {2}}).Next
	initial := before.ScheduleInfo()
	initialChunks := before.ScheduleChunks()
	if initial.PhysicalCount != 272 || initial.PendingCount != 0 ||
		!initialChunks[255].CachePresent || !initialChunks[256].CachePresent ||
		initialChunks[255].ExecutedWPMKey != (Key{1}) || initialChunks[256].ExecutedWPMKey != (Key{2}) {
		t.Fatal("夹具应有两个已执行页和非空缓存、寻路身份", initial)
	}
	snap.Stamp = before.Info().GroundStamp
	layers := before.LayerState()
	reference := before

	// 首笔跨页标记24块，后继覆盖其中16块并新增8块；块255叠加原Build请求。
	for i, step := range []struct {
		point         PointID
		start, end    ChunkID
		tile          [2]ChunkID
		rebuild       []ChunkID
		dirty         map[ChunkID]uint16
		pending, bit8 uint32
	}{
		{62*width + 62, 240, 264, [2]ChunkID{256, 255}, nil, map[ChunkID]uint16{255: 0x010b, 256: 0x010b}, 24, 2},
		{66*width + 2, 248, 272, [2]ChunkID{269, 255}, []ChunkID{255}, map[ChunkID]uint16{255: 0x810b, 256: 0x010b, 269: 0x010b}, 32, 3},
	} {
		order := initial.Order + uint64(i) + 1
		trace := Key{0x28, byte(i + 1)}
		update := rupdate(t, before, snap, []PointID{step.point}, 1)
		input := TopologyInput{UpdateInput: update, Catalog: catalog, Layers: layers}
		input.Work = TopologyWork{Deferred: true, TraceKey: trace}
		refPlan, err := PrepareTopology(reference, input)
		if err != nil {
			t.Fatal(err)
		}

		// schedule.go的逐项COW分支用来封存独立的预期调度页；块值来自固定区间和dirty字面。
		root := *reference.schedule
		root.writer = nil
		root.order, root.required = order, order
		root.heightSources = append(slices.Clone(root.heightSources), step.point)
		root.copied = uint64(len(root.heightSources)) * 4
		root.tileQuery.LastProducedCount = 0
		var actions []ScheduleAction
		for _, id := range step.tile {
			produceNativeTileQuery(&root, id, trace)
			actions = append(actions, ScheduleAction{Kind: ScheduleTileQueryProduce, Chunk: id, Dirty: 8})
		}
		for id := step.start; id < step.end; id++ {
			input.Work.HeightChunks = append(input.Work.HeightChunks, id)
			v := pageGet(root.chunks, uint32(id))
			v.Dirty = 0x0103
			if bits, ok := step.dirty[id]; ok {
				v.Dirty = bits
			}
			v.PendingAuthorOrder = order
			scheduleSet(&root, v)
		}
		root.seal(reference.Layout())
		reference = refPlan.After()
		reference.schedule = &root
		reference.refreshTopologyCost()
		reference.seal()

		oldInfo, oldSummary := before.Info(), before.ScheduleInfo()
		oldChunks, oldTile := before.ScheduleChunks(), before.NativeTileQueryInfo()
		oldPending := pageKey(before.schedule.pendingPages)
		oldSources := slices.Clone(before.schedule.heightSources)
		input.Work.Deferred = false
		input.Work.DirtyRebuildChunks = step.rebuild
		input.Work.TileQueryChunks = step.tile[:]
		plan, got, err := PrepareAuthor(before, input, order)
		if err != nil {
			t.Fatal(err)
		}
		next := got.Next
		if next.schedule.writer != nil || plan.After() != next || got.Surface.Next != next {
			t.Fatal("作者发布未撤销私有写权或返回了不同根", order)
		}
		if next.Info() != reference.Info() || plan.Info().AfterKey != reference.Info().Key ||
			got.Before != oldSummary || got.After != reference.ScheduleInfo() ||
			!slices.Equal(next.ScheduleChunks(), reference.ScheduleChunks()) ||
			!slices.Equal(next.schedule.heightSources, root.heightSources) || next.executedWPM != before.executedWPM {
			t.Fatal("跨页作者改变逐项COW身份、块正文或原执行结果", order)
		}
		query := next.NativeTileQueryInfo()
		if got.After.PendingCount != step.pending || query.Pending8Count != step.bit8 ||
			query.LastProducedCount != 2 || query != reference.NativeTileQueryInfo() ||
			!slices.Equal(got.Actions, actions) {
			t.Fatal("待执行计数或TileQuery生产顺序改变", order, got.After.PendingCount, query.Pending8Count, got.Actions)
		}
		if got.CopiedBytes != next.schedule.copied || got.CopiedBytes == 0 || got.CopiedBytes >= root.copied {
			t.Fatal("本笔私页复制量应小于逐项COW", order, got.CopiedBytes, root.copied)
		}
		if before.Info() != oldInfo || before.ScheduleInfo() != oldSummary || before.NativeTileQueryInfo() != oldTile ||
			pageKey(before.schedule.pendingPages) != oldPending || !slices.Equal(before.ScheduleChunks(), oldChunks) ||
			!slices.Equal(before.schedule.heightSources, oldSources) {
			t.Fatal("后续作者写穿旧调度根", order)
		}
		snap.Stamp = update.Next
		snap.View.Points = slices.Clone(snap.View.Points)
		snap.View.Points[step.point] = update.Changes[0].After
		before = next
	}
}
