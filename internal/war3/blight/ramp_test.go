package blight

import (
	"errors"
	"reflect"
	"strings"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"testing"
	"unsafe"
)

func TestR11RampBlightFourNeighborNativeReference(t *testing.T) {
	old, snap, cat := r10BlightTopologyFixture(t, true)
	surface, e := cliff.ColdSchedule(old.surface, r7CliffLimits())
	if e != nil {
		t.Fatal(e)
	}
	old = RebindSurface(old, surface)
	empty, e := old.ExportChunks(nil)
	if e != nil || len(empty) != 16 || old.Cost().QuadCount != 0 {
		t.Fatal("真冷空头不能导出", e)
	}
	for _, chunk := range empty {
		if chunk.HasGeometry || chunk.NativeClass != 0xf0 || len(chunk.Records)+len(chunk.Position)+len(chunk.Normal)+len(chunk.UV)+len(chunk.Indices) != 0 {
			t.Fatal("空头夹带未执行几何", chunk.Chunk)
		}
	}
	before := snap.View.Points[144]
	after := before
	after[4] |= 0x30
	next := snap.Stamp
	next.Revision++
	snap.View.Patch = map[uint32][7]byte{144: after}
	net := []cliff.PointChange{{Index: 144, Before: before, After: after}}
	p, sp, e := cliff.PrepareAuthor(surface, cliff.TopologyInput{UpdateInput: cliff.UpdateInput{Before: snap, Next: next, Changes: net, Limits: r7CliffLimits()}, Catalog: cat, Layers: surface.LayerState(), Work: cliff.TopologyWork{Ramp: true, TraceKey: cliff.Key{1}, PrimaryDisplayChunks: []cliff.ChunkID{5, 9, 6, 10}, DirtyRebuildChunks: []cliff.ChunkID{5, 6, 9, 10}}}, 1)
	if e != nil {
		t.Fatal(e)
	}
	deferred, e := DeferTopology(old, UpdateInput{Before: snap, Changes: net, Surface: p.Patch(), Limits: r7Limits()})
	if e != nil || deferred.Next.Cost().QuadCount != 0 || old.Cost().QuadCount != 0 {
		t.Fatal("未维护作者Blight被eager重造", e)
	}
	snap.View.Points = append([][7]byte(nil), snap.View.Points...)
	snap.View.Points[144] = after
	snap.View.Patch = nil
	snap.Stamp = next
	c := cliff.ScheduleCamera{ProfileKey: cliff.Key{1}, SourceKey: cliff.Key{2}, Width: 1280, Height: 780, Rect: [4]float32{-4096, -4096, 8192, 8192}}
	for i := range c.Planes {
		c.Planes[i][3] = -1
	}
	input := cliff.ScheduleInput{DocID: next.DocumentID, AuthorRevision: next.Revision, BeforeOrder: sp.After.Order, Tick: sp.After.Tick, BeforeSurfaceKey: p.After().Info().Key, BeforeScheduleKey: sp.After.Key, CurrentPaletteKey: p.After().PaletteKey(), LayoutKey: p.After().Layout().Info().Key, Camera: c, Policy: cliff.SchedulePolicy{Key: cliff.Key{3}, BootstrapKey: sp.After.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
	maint, e := cliff.PrepareSchedulePathingConsumed(p.After(), input, snap, r7CliffLimits(), nil, r21BlightPathingReference)
	if e != nil {
		t.Fatal(e)
	}
	// nil仍是目录损坏；合法空头不授权吞掉缺页，失败也不得写穿前驱。
	broken := deferred.Next.Clone()
	broken.chunks, _ = broken.chunks.apply(map[uint32]*chunkData{5: nil}, encodeChunk)
	broken.seal()
	brokenKey := broken.Info().Key
	_, rejected := Scheduled(broken, UpdateInput{Before: snap, Surface: maint.Surface, Limits: r7Limits()}, []cliff.ChunkID{5, 6, 9, 10})
	var identity *Error
	if !errors.As(rejected, &identity) || identity.Code != IdentityMismatch || broken.Info().Key != brokenKey {
		t.Fatal("损坏nil被当合法空头接纳或失败改根", rejected)
	}
	actual, e := Scheduled(deferred.Next, UpdateInput{Before: snap, Surface: maint.Surface, Limits: r7Limits()}, []cliff.ChunkID{5, 6, 9, 10})
	if e != nil || actual.Next.Cost().QuadCount != 4 || actual.Next.Cost().VertexCount != 16 || !reflect.DeepEqual(actual.ChangedChunks, []cliff.ChunkID{5, 6, 9, 10}) {
		t.Fatal("ramp仍应保原四邻mask和完整R7几何", e, actual.Cost)
	}
	if old.Cost().QuadCount != 0 || old.Info().GroundStamp != surface.Info().GroundStamp {
		t.Fatal("新派生写穿旧态")
	}
	// 真实同步消费只pin最新阶段；旧BP所借Surface不能因下一块PN/schedule写而改变。
	bp := deferred.Next
	oldBP := bp.Info()
	var paid uint64
	session, scratch, e := BeginScheduledMaintenance(bp, func(workspace uint64) error { paid = workspace; return nil })
	if e != nil || scratch != uint64(unsafe.Sizeof(ScheduledMaintenance{})) || paid != scratch+OwnedUnionWorkspace([]*State{bp}) {
		t.Fatal("会话首次真量测未按工作区预付", e, scratch, paid)
	}
	stop := errors.New("受控会话工作区拒绝")
	if refused, scratch, e := BeginScheduledMaintenance(bp, func(workspace uint64) error {
		if workspace > paid-1 {
			return stop
		}
		return nil
	}); !errors.Is(e, stop) || refused != nil || scratch != 0 || bp.Info() != oldBP {
		t.Fatal("会话少付仍量测或改写旧根", e)
	}
	slow := bp
	unchanged, changed := 0, 0
	stages := 0
	stream, e := cliff.PrepareSchedulePathingConsumed(p.After(), input, snap, r7CliffLimits(), func(step cliff.ScheduleExecution) error {
		prior := bp
		identity := prior.Info()
		stage := prior.SurfaceRoot()
		stageInfo := stage.Info()
		in := UpdateInput{Before: snap, Surface: cliff.HeightPatch{Next: step.Surface}, Limits: r7Limits()}
		ids := []cliff.ChunkID{step.Chunk}
		reference, e := Scheduled(slow, in, ids)
		if e != nil {
			return e
		}
		part, added, e := session.Apply(in, ids)
		if e != nil {
			return e
		}
		r86uBlightSessionOracle(t, deferred.Next, part.Next, added)
		a, b := part, reference
		a.Next, b.Next = nil, nil
		if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(part.Next, reference.Next) {
			t.Fatal("会话与原逐阶段完整量测的正文或Patch不同")
		}
		if prior.meta.root == part.Next.meta.root && prior.chunks.root == part.Next.chunks.root {
			unchanged++
		} else {
			changed++
		}
		if prior.Info() != identity || stage.Info() != stageInfo {
			t.Fatal("下一荒芜阶段写穿上一BP pin")
		}
		bp = part.Next
		slow = reference.Next
		stages++
		return nil
	}, r21BlightPathingReference)
	if e != nil || stages != 16 || len(stream.Executions) != 0 || unchanged == 0 || changed == 0 {
		t.Fatal("同步荒芜阶段不完整", e, stages)
	}
	current, cachedOwned, cachedNew := session.current, session.owned, session.newOwned
	bad := UpdateInput{Before: snap, Surface: cliff.HeightPatch{Next: stream.Next}, Limits: r7Limits()}
	bad.Limits.MaxPoints = bp.pointCount() - 1
	if refused, _, e := session.Apply(bad, []cliff.ChunkID{5}); e == nil || refused.Next != nil || session.current != current || session.owned != cachedOwned || session.newOwned != cachedNew {
		t.Fatal("失败Stage推进会话或暴露半成品", e)
	}
	var added uint64
	bp, added, e = session.RebindSurface(stream.Next)
	if e != nil || !reflect.DeepEqual(bp, RebindSurface(slow, stream.Next)) {
		t.Fatal("会话最终rebind与原真量测不同", e)
	}
	r86uBlightSessionOracle(t, deferred.Next, bp, added)
	if bp.SurfaceRoot() != stream.Next || bp.Cost().QuadCount != 4 || deferred.Next.Info() != oldBP {
		t.Fatal("最终rebind丢四邻或保留可写Stage")
	}
	owned, e := OwnedUnionBytes([]*State{bp, bp})
	if e != nil || owned != bp.Cost().OwnedBytes {
		t.Fatal("荒芜union重算借用Surface或重复引用", e, owned, bp.Cost())
	}
	r86uBlightDiagnosticSession(t, bp, snap, cat)
	// 同值DocID也可有另一份backing；同正文的小头账不能只比较字符串值。
	headerSession, _, e := BeginScheduledMaintenance(bp, func(uint64) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	alias := bp.Clone()
	alias.stamp.DocumentID = strings.Clone(bp.stamp.DocumentID)
	if blightDocumentPart(alias) == blightDocumentPart(bp) {
		t.Fatal("字符串夹具未生成独立backing")
	}
	one, newBytes, e := headerSession.measure(alias)
	want, _ := OwnedUnionBytes([]*State{alias})
	if e != nil || one != want || newBytes != NewOwnedBytes(bp, alias) || newBytes != uint64(unsafe.Sizeof(State{}))+uint64(len(alias.stamp.DocumentID)) {
		t.Fatal("同值不同backing的小头/DocID账不符", e, one, want, newBytes)
	}
}

func r86uBlightSessionOracle(t *testing.T, before, after *State, added uint64) {
	t.Helper()
	owned, e := OwnedUnionBytes([]*State{after})
	if e != nil || after.Cost().OwnedBytes != owned || added != NewOwnedBytes(before, after) {
		t.Fatal("会话Owned或相对M.before新增量与独立union不同", e, after.Cost().OwnedBytes, owned, added, NewOwnedBytes(before, after))
	}
}

func r86uBlightDiagnosticSession(t *testing.T, before *State, snapshot cliff.GroundSnapshot, catalog *cliff.TopologyCatalog) {
	t.Helper()
	q := cliff.PointID(7*17 + 7)
	old := snapshot.View.Points[q]
	next := old
	next[5] ^= 2
	snapshot.Stamp = before.Info().GroundStamp
	snapshot.View.Patch = map[uint32][7]byte{uint32(q): next}
	stamp := snapshot.Stamp
	stamp.Revision++
	changes := []cliff.PointChange{{Index: q, Before: old, After: next}}
	p, _, e := cliff.PrepareAuthor(before.SurfaceRoot(), cliff.TopologyInput{UpdateInput: cliff.UpdateInput{Before: snapshot, Next: stamp, Changes: changes, Limits: r7CliffLimits()}, Catalog: catalog, Layers: before.SurfaceRoot().LayerState(), Work: cliff.TopologyWork{PrimaryDisplayChunks: []cliff.ChunkID{5}, TraceKey: cliff.Key{86, 21}, Ramp: true}}, before.SurfaceRoot().ScheduleInfo().Order+1)
	if e != nil {
		t.Fatal(e)
	}
	deferred, e := DeferTopology(before, UpdateInput{Before: snapshot, Changes: changes, Surface: p.Patch(), Limits: r7Limits()})
	if e != nil {
		t.Fatal(e)
	}
	snapshot.View.Points = append([][7]byte(nil), snapshot.View.Points...)
	snapshot.View.Points[q] = next
	snapshot.View.Patch = nil
	snapshot.Stamp = stamp
	session, _, e := BeginScheduledMaintenance(deferred.Next, func(uint64) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	info := deferred.Next.Info()
	oldChunk := deferred.Next.chunks.get(5)
	part, added, e := session.Apply(UpdateInput{Before: snapshot, Surface: cliff.HeightPatch{Next: p.After()}, Limits: r7Limits()}, []cliff.ChunkID{5})
	if e != nil {
		t.Fatal(e)
	}
	newChunk := part.Next.chunks.get(5)
	if oldChunk == newChunk || &oldChunk.geometry.Records[0] == &newChunk.geometry.Records[0] || &oldChunk.geometry.Position[0] != &newChunk.geometry.Position[0] || &oldChunk.geometry.Normal[0] != &newChunk.geometry.Normal[0] || &oldChunk.geometry.UV[0] != &newChunk.geometry.UV[0] || &oldChunk.geometry.Indices[0] != &newChunk.geometry.Indices[0] || len(part.ChangedChunks)+len(part.RemovedChunks) != 0 || part.CopiedBytes == 0 || deferred.Next.Info() != info {
		t.Fatal("诊断Records未走真COW或复制/漏计共享几何")
	}
	r86uBlightSessionOracle(t, deferred.Next, part.Next, added)
}

// 此Standalone只声明全零selector1参考格，BP的16几何阶段仍沿真实同步consumer。
func r21BlightPathingReference(step cliff.ScheduleExecution) (cliff.SchedulePathingResult, error) {
	if step.Kind != cliff.SchedulePathing || step.Surface == nil {
		return cliff.SchedulePathingResult{}, errors.New("荒芜参考寻路阶段身份无效")
	}
	g := step.Surface.Layout().Info()
	x, y := uint32(step.Chunk)%g.ChunkWidth*16, uint32(step.Chunk)/g.ChunkWidth*16
	return cliff.SchedulePathingResult{VisitedCells: (min(x+16, g.CellWidth*4) - x) * (min(y+16, g.CellHeight*4) - y)}, nil
}
