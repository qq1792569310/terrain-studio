package cliff

import (
	"errors"
	"math"
	"testing"
)

func TestR6GroundSurfaceNormalReference(t *testing.T) {
	for _, origin := range []Vec2{{.25, -.25}, {32640, -128}, {-32768, -32768}} {
		l, s := rsnapshot(t, 5, 5, origin)
		for i := range s.View.Points {
			rheight(&s.View.Points[i], uint16(8100+(i*i*13)%430))
		}
		for _, q := range []PointID{0, 1, 4, 5, 6, 7, 12, 19, 24} {
			got, e := PointNormal(l, s, q)
			if e != nil {
				t.Fatal(e)
			}
			rbits(t, got, rnormal(5, 5, origin, s.View.Points, q))
			p, e := PointSurface(l, s, q)
			if e != nil {
				t.Fatal(e)
			}
			xy := rpointXY(5, origin, q)
			rbits(t, p, Vec3{xy[0], xy[1], rraw(s.View.Points, q)})
		}
	}
	l, s := rsnapshot(t, 5, 5, Vec2{})
	for i := range s.View.Points {
		s.View.Points[i][4] |= 16
	}
	// 全同层ramp为原未发表class !，无rampOffset；normal两次raw增量是571CE0实际分支。
	for i := range s.View.Points {
		rheight(&s.View.Points[i], uint16(8192+i*4))
	}
	got, e := PointNormal(l, s, 12)
	if e != nil {
		t.Fatal(e)
	}
	p := append([][7]byte(nil), s.View.Points...)
	for i := range p {
		rheight(&p[i], uint16(8192+2*i*4))
	}
	rbits(t, got, rnormal(5, 5, Vec2{}, p, 12))
	s.Ground = nil
	if _, e = PointSurface(l, s, 12); e == nil {
		t.Fatal("实际ramp缺规则未拒")
	}
	s.View.Points = nil
	if _, e = PointNormal(l, s, 0); e == nil {
		t.Fatal("坏shape未拒")
	}
}
func TestR6GroundPublicationReference(t *testing.T) {
	l, s := rsnapshot(t, 9, 5, Vec2{})
	for y := 0; y < 5; y++ {
		for x := 3; x < 9; x++ {
			s.View.Points[y*9+x][6] = 3
		}
	}
	s.View.Points[0][4] = 3
	s.View.Points[0][5] = 1
	palette := make([]FourCC, 16)
	for i := range palette {
		palette[i] = FourCC{'G', '0', '0', byte('A' + i)}
	}
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = false
	state := rprepare(t, l, s, p, palette, []Vec3{{-16, 16, 0}}, []Vec3{{0, 0, 1}}, 1)
	for _, c := range []struct {
		id    PointID
		code  uint8
		index uint32
		kind  DisplayKind
	}{{0, 14, 3, DisplayInvalid}, {2, 0, 0, DisplayRuntimeGround}, {3, 15, 15, DisplayNothing}} {
		v, e := state.Point(c.id)
		if e != nil {
			t.Fatal(e)
		}
		d := v.Display
		if d.Code != c.code || d.RuntimeGroundIndex != c.index || d.Kind != c.kind || d.UsesStock0 {
			t.Fatalf("display %d %+v", c.id, d)
		}
		if c.id == 2 && (!d.HasAllocation || d.AllocatedRuntimeGroundIndex != 16 || d.GroundID != palette[0]) {
			t.Fatal("未保full16截0", d)
		}
	}
	g, e := state.GroundCell(0)
	if e != nil {
		t.Fatal(e)
	}
	if !g.Visible || g.CornerIndices != ([4]uint8{3, 0, 0, 0}) || len(g.Layers) != 2 || g.Layers[0].Ordinal != 0 || g.Layers[0].CornerMask != 15 || g.Layers[1].CornerMask != 2 {
		t.Fatalf("原层序/mask %+v", g)
	}
	// F依然发布，palette不足时走stock0，不能按Nothing省三角。
	small := rprepare(t, l, s, p, []FourCC{{'L', 'd', 'r', 't'}}, []Vec3{{-16, 16, 0}}, []Vec3{{0, 0, 1}}, 1)
	g, e = small.GroundCell(3)
	hasF := false
	for _, v := range g.Layers {
		hasF = hasF || (v.UsesStock0 && v.RuntimeGroundIndex == 15)
	}
	if e != nil || !g.Visible || !hasF {
		t.Fatalf("F/stock0 %+v %v", g, e)
	}
	if _, e = state.SurfaceTriangle(2, 0); e == nil {
		t.Fatal("层界整格发布未拒")
	}
}
func TestR6AuthorBrushSurfaceReference(t *testing.T) {
	l, s := rsnapshot(t, 514, 3, Vec2{.25, -.25})
	state, e := CompileSurface(SurfaceInput{l, s, []FourCC{{'L', 'd', 'r', 't'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		cell    CellID
		tri     uint8
		indices [3]PointID
	}{{0, 0, [3]PointID{0, 1, 514}}, {0, 1, [3]PointID{514, 1, 515}}, {512, 0, [3]PointID{512, 513, 1026}}} {
		tri, e := state.SurfaceTriangle(c.cell, c.tri)
		if e != nil || tri.Points != c.indices {
			t.Fatalf("triangle %+v %v", tri, e)
		}
		for j, q := range c.indices {
			xy := rpointXY(514, Vec2{.25, -.25}, q)
			rbits(t, tri.Position[j], Vec3{xy[0], xy[1], 0})
		}
	}
	a, e := l.AuthorBrushPoint(SurfaceHit{0, 0, [3]float32{.25, .5, .25}})
	if e != nil || a != ([2]float64{64.25, 31.75}) {
		t.Fatal(a, e)
	}
	b, e := l.AuthorBrushPoint(SurfaceHit{512, 0, [3]float32{.25, .5, .25}})
	if e != nil || b != ([2]float64{65600.25, 31.75}) {
		t.Fatal(b, e)
	}
	if _, e = l.AuthorBrushPoint(SurfaceHit{0, 0, [3]float32{float32(math.NaN()), 0, 0}}); e == nil {
		t.Fatal("非有限重心未拒")
	}
	s.View.Points[1][6] = 3
	hidden, e := CompileSurface(SurfaceInput{l, s, nil, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	_, e = hidden.SurfaceTriangle(0, 0)
	var typed *Error
	if !errors.As(e, &typed) || typed.Code != NoSurface {
		t.Fatal(e)
	}
}
