package blight

import (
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
	maint, e := cliff.PrepareSchedule(p.After(), input, snap, r7CliffLimits())
	if e != nil {
		t.Fatal(e)
	}
	actual, e := Scheduled(deferred.Next, UpdateInput{Before: snap, Surface: maint.Surface, Limits: r7Limits()}, []cliff.ChunkID{5, 6, 9, 10})
	if e != nil || actual.Next.Cost().QuadCount != 4 || actual.Next.Cost().VertexCount != 16 || !reflect.DeepEqual(actual.ChangedChunks, []cliff.ChunkID{5, 6, 9, 10}) {
		t.Fatal("ramp仍应保原四邻mask和完整R7几何", e, actual.Cost)
	}
	if old.Info().GroundStamp != surface.Info().GroundStamp {
		t.Fatal("新派生写穿旧态")
	}
}
