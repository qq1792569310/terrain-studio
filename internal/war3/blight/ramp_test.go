package blight

import (
	"errors"
	"reflect"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"testing"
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
	stages := 0
	stream, e := cliff.PrepareSchedulePathingConsumed(p.After(), input, snap, r7CliffLimits(), func(step cliff.ScheduleExecution) error {
		prior := bp
		identity := prior.Info()
		stage := prior.SurfaceRoot()
		stageInfo := stage.Info()
		part, e := Scheduled(bp, UpdateInput{Before: snap, Surface: cliff.HeightPatch{Next: step.Surface}, Limits: r7Limits()}, []cliff.ChunkID{step.Chunk})
		if e != nil {
			return e
		}
		if prior.Info() != identity || stage.Info() != stageInfo {
			t.Fatal("下一荒芜阶段写穿上一BP pin")
		}
		bp = part.Next
		stages++
		return nil
	}, r21BlightPathingReference)
	if e != nil || stages != 16 || len(stream.Executions) != 0 {
		t.Fatal("同步荒芜阶段不完整", e, stages)
	}
	bp = RebindSurface(bp, stream.Next)
	if bp.SurfaceRoot() != stream.Next || bp.Cost().QuadCount != 4 || deferred.Next.Info() != oldBP {
		t.Fatal("最终rebind丢四邻或保留可写Stage")
	}
	owned, e := OwnedUnionBytes([]*State{bp, bp})
	if e != nil || owned != bp.Cost().OwnedBytes {
		t.Fatal("荒芜union重算借用Surface或重复引用", e, owned, bp.Cost())
	}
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
