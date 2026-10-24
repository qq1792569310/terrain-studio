package cliff

import (
	"math"
	"reflect"
	"testing"
)

// 16点逐bits转录冻结four-wall-reference，保完整矩阵零项与默认源normal。
var r10WallBits = []struct {
	chunk    ChunkID
	cell     CellID
	position [4][3]uint32
	normal   [4][3]uint32
}{
	{5, 119, [4][3]uint32{{0xc3000000, 0xc3000000, 0x00000000}, {0xc2fffffd, 0x00000000, 0x42ffffff}, {0x00000000, 0xc3000001, 0x00000000}, {0x37aeef4c, 0xb7aeef4c, 0x42ffffff}}, [4][3]uint32{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}}},
	{6, 120, [4][3]uint32{{0x00000000, 0xc3000000, 0x00000000}, {0x37aeef4c, 0x00000000, 0x42ffffff}, {0x43000000, 0xc3000001, 0x00000000}, {0x43000001, 0xb7aeef4c, 0x42ffffff}}, [4][3]uint32{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}}},
	{9, 135, [4][3]uint32{{0xc3000000, 0x00000000, 0x00000000}, {0xc2fffffd, 0x43000000, 0x42ffffff}, {0x00000000, 0xb7aeef4c, 0x00000000}, {0x37aeef4c, 0x42fffffd, 0x42ffffff}}, [4][3]uint32{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}}},
	{10, 136, [4][3]uint32{{0x00000000, 0x00000000, 0x00000000}, {0x37aeef4c, 0x43000000, 0x42ffffff}, {0x43000000, 0xb7aeef4c, 0x00000000}, {0x43000001, 0x42fffffd, 0x42ffffff}}, [4][3]uint32{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}}},
}

func TestR10TopologyColdRebuildAndPublicationReference(t *testing.T) {
	old, snap, cat := r10TopologyFixture(t, 17, 17, 14, false, 3)
	p, e := PrepareTopology(old, r10WallInput(old, snap, cat))
	if e != nil {
		t.Fatal(e)
	}
	for _, want := range r10WallBits {
		g, e := p.After().ExportChunks([]ChunkID{want.chunk})
		if e != nil || len(g) != 1 || len(g[0].Slots) != 1 {
			t.Fatal("四墙原slot", want.chunk, e)
		}
		node := g[0].Slots[0].Nodes[0]
		for v := 0; v < 4; v++ {
			for a := 0; a < 3; a++ {
				if got := math.Float32bits(node.Position[v][a]); got != want.position[v][a] {
					t.Fatalf("chunk%d vertex%d axis%d got%08x want%08x", want.chunk, v, a, got, want.position[v][a])
				}
				if got := math.Float32bits(node.Normal[v][a]); got != want.normal[v][a] {
					t.Fatalf("法线chunk%d vertex%d axis%d got%08x want%08x", want.chunk, v, a, got, want.normal[v][a])
				}
			}
		}
		pub, e := p.After().GroundCell(want.cell)
		if e != nil || pub.Visible || pub.Reason != GroundCliffCovered {
			t.Fatal("专用墙未退休地面", pub, e)
		}
		if _, e = p.After().SurfaceTriangle(want.cell, 0); e == nil {
			t.Fatal("隐藏格仍可地面拾取")
		}
	}
	// 真拓扑删除必须交空slots与NoSurface→Visible，旧held仍保墙。
	before := snap
	before.Stamp = p.After().stamp
	before.View.Points = append([][7]byte(nil), snap.View.Points...)
	before.View.Patch = nil
	for _, c := range p.changes {
		before.View.Points[c.Index] = c.After
	}
	u := UpdateInput{Before: before, Next: before.Stamp, Limits: rlimits()}
	u.Next.Revision++
	u.Before.View.Patch = map[uint32][7]byte{}
	for _, c := range p.changes {
		q := PointChange{c.Index, c.After, c.Before}
		u.Changes = append(u.Changes, q)
		u.Before.View.Patch[uint32(q.Index)] = q.After
	}
	gone, e := PrepareTopology(p.After(), TopologyInput{UpdateInput: u, Catalog: cat, Layers: p.After().LayerState(), Work: TopologyWork{PrimaryDisplayChunks: []ChunkID{5, 9, 6, 10}, DirtyRebuildChunks: []ChunkID{5, 6, 9, 10}, TraceKey: Key{8}}})
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(gone.Patch().Touched, []ChunkID{5, 6, 9, 10}) {
		t.Fatal("空槽退休Touched丢失")
	}
	for _, want := range r10WallBits {
		g, e := gone.After().ExportChunks([]ChunkID{want.chunk})
		if e != nil || len(g[0].Slots) != 0 {
			t.Fatal("删除未导出空slot", e)
		}
		pub, e := gone.After().GroundCell(want.cell)
		if e != nil || !pub.Visible {
			t.Fatal("去墙未恢复发布地面", e)
		}
	}
	for _, size := range [][2]uint32{{2, 2}, {3, 3}, {6, 7}} {
		s, _, _ := r10TopologyFixture(t, size[0], size[1], 14, false, 0)
		last := CellID((size[0]-1)*(size[1]-1) - 1)
		g, e := s.GroundCell(last)
		if e != nil || !g.Visible {
			t.Fatal("小/非4倍图边界破坏", size, e)
		}
	}
}
