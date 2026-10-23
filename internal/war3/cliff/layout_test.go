package cliff

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestR6PackedGridWriterReference(t *testing.T) {
	var fixture struct {
		Writer []struct {
			Width  uint32
			Origin Vec2
			Point  PointID
			XY     Vec2
		}
	}
	b, e := os.ReadFile("testdata/native-reference-r0.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &fixture); e != nil {
		t.Fatal(e)
	}
	for _, c := range fixture.Writer {
		l, e := CompileLayout(GridInput{c.Width, 514, c.Origin})
		if e != nil {
			t.Fatal(e)
		}
		got, e := l.PointXY(c.Point)
		if e != nil || got != c.XY {
			t.Fatalf("固定writer got=%v err=%v want=%v", got, e, c.XY)
		}
	}
	for _, origin := range []Vec2{{.25, -.25}, {-32896.5, -32900}, {123.75, -47.5}, {-32768, -32768}} {
		l, e := CompileLayout(GridInput{1025, 258, origin})
		if e != nil {
			t.Fatal(e)
		}
		for _, id := range []PointID{0, 1, 511, 512, 1024, 262143, 262144, 264449} {
			got, e := l.PointXY(id)
			if e != nil {
				t.Fatal(e)
			}
			if want := rpointXY(1025, origin, id); got != want {
				t.Fatalf("writer id%d %v != %v", id, got, want)
			}
		}
	}
	// Y没有先mask；Y=-1使OR高位污染X，反证先各自9位截断的伪writer。
	l, e := CompileLayout(GridInput{3, 3, Vec2{0, -32896}})
	if e != nil {
		t.Fatal(e)
	}
	xy, _ := l.PointXY(0)
	if xy != (Vec2{32640, 32640}) {
		t.Fatal(xy)
	}
	large, e := CompileLayout(GridInput{1025, 258, Vec2{-32768, -32768}})
	if e != nil {
		t.Fatal(e)
	}
	s, e := large.NativeCell(Vec2{-32384, 0})
	if e != nil {
		t.Fatal(e)
	}
	if s.SelectedActualPoint != 262403 || s.ReturnedID18 != 259 || s.AliasOriginPoint != 259 {
		t.Fatal(s)
	}
	if _, e = CompileLayout(GridInput{2, 2, Vec2{math.MaxFloat32, 0}}); e == nil {
		t.Fatal("_ftol溢出未拒")
	}
	if _, e = large.PointXY(PointID(1025 * 258)); e == nil {
		t.Fatal("越界未拒")
	}
}
