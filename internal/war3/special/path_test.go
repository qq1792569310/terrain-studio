package special

import (
	"math"
	"strings"
	"testing"
)

func TestR9SpecialColdModelPathReference(t *testing.T) {
	for _, tc := range []struct {
		file  string
		count int32
		want  string
	}{
		{"Floor", math.MinInt32, "Floor.mdl"}, {"Floor", -1, "Floor.mdl"}, {"Floor", 0, "Floor.mdl"}, {"Floor", 1, "Floor.mdl"}, {"Floor", 2, "Floor0.mdl"}, {"Floor", math.MaxInt32, "Floor0.mdl"},
		{"", 0, ".mdl"}, {"", 2, "0.mdl"}, {"dir\\a.b\\floor", 2, "dir\\a.b\\floor0.mdl"}, {"dir/a.b/floor", 2, "dir/a.mdl"}, {"floor.mdx", 2, "floor.mdl"}, {"floor.", 1, "floor.mdl"}, {" floor ", 2, " floor 0.mdl"},
	} {
		got, e := ColdModelPath(ModelRule{FourCC{'S', 'P', '0', '1'}, tc.file, tc.count, Key{1}, Key{2}})
		if e != nil || got != tc.want {
			t.Fatalf("原byte路径：%q/%d 得%q，期望%q：%v", tc.file, tc.count, got, tc.want, e)
		}
	}
	for _, r := range []ModelRule{{File: "x", NumVarSourceKey: Key{1}}, {File: "x\x00y", FileSourceKey: Key{1}, NumVarSourceKey: Key{2}}, {File: strings.Repeat("x", 260), FileSourceKey: Key{1}, NumVarSourceKey: Key{2}}} {
		if _, e := ColdModelPath(r); e == nil {
			t.Fatal("坏字段/缓冲被接受")
		}
	}
	in := r9Input(t, 4, 4, 1, 1, 0, 2)
	d, e := Compile(in)
	if e != nil {
		t.Fatal(e)
	}
	r, _ := d.Runtime(0)
	if r.Variation != 0 || d.Info().RawCount != 1 {
		t.Fatal("盘FFFFFFFF改变冷variation")
	}
}
