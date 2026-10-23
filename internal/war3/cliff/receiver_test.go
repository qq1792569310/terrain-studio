package cliff

import (
	"math"
	"testing"
)

func TestR6CliffGroundAndNodeReceiverReference(t *testing.T) {
	l, e := CompileLayout(GridInput{8, 6, Vec2{.25, -.25}})
	if e != nil {
		t.Fatal(e)
	}
	// 末chunk实宽3、高1；1/3必须先落f32，不能把最后结果当作单次double除法。
	uv, e := l.GroundReceiverUV(3, PointID(5*8+5))
	if e != nil {
		t.Fatal(e)
	}
	rx := float32(1.0 / 3)
	wantX := rf(ra(rm(rm(rr(1), r32(rx)), rr(.9375)), rr(.0390625)))
	if math.Float32bits(uv[0]) != math.Float32bits(wantX) || uv[1] != .9765625 {
		t.Fatal(uv, wantX)
	}
	if _, e = l.GroundReceiverUV(3, 0); e == nil {
		t.Fatal("跨chunkreceiver未拒")
	}
	n := NodeGeometry{Position: []Vec3{{256, 128, 0}}, Primitives: []PrimitiveGeometry{{SourceType: 5, NativeTopology: 4, Indices: []uint16{0}}}}
	zero, _ := CompileLayout(GridInput{5, 5, Vec2{}})
	if e = nodeReceiver(zero, 0, &n, KKWEEditorPreviewProfile()); e != nil {
		t.Fatal(e)
	}
	if n.ShadeUV[0] != (Vec2{.5078125, .2734375}) || len(n.Materials) != 0 || len(n.Primitives) != 1 {
		t.Fatal(n)
	}
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = false
	state, s := rcliff(t, 9, 5, Vec2{}, p, []Vec3{{-64, 64, 0}}, []Vec3{{0, 0, 1}}, 0)
	patch, e := HeightUpdate(state, rupdate(t, state, s, []PointID{2}, 4))
	if e != nil {
		t.Fatal(e)
	}
	g, e := patch.Next.ExportChunks([]ChunkID{0})
	if e != nil {
		t.Fatal(e)
	}
	for _, slot := range g[0].Slots {
		for _, node := range slot.Nodes {
			if len(node.Materials) != 0 || len(node.Primitives) != 1 || len(node.ShadeUV) != len(node.Position) {
				t.Fatal("0-layer receiver丢失")
			}
			for i, pos := range node.Position {
				for a := 0; a < 2; a++ {
					want := rf(ra(rm(rm(rs(r32(pos[a]), r32(g[0].NativeBase[a])), r32(1.0/512)), rr(.9375)), rr(.0390625)))
					if math.Float32bits(node.ShadeUV[i][a]) != math.Float32bits(want) {
						t.Fatal(node.ShadeUV[i], want)
					}
				}
			}
		}
	}
}
