package cliff

import (
	"maps"
	"slices"
	"testing"
)

func TestHeightQualificationRegionUnion(t *testing.T) {
	const denseWidth = 103
	dense := make([]PointID, 0, 81*81)
	for y := 7; y < 7+81; y++ {
		for x := 11; x < 11+81; x++ {
			dense = append(dense, PointID(y*denseWidth+x))
		}
	}
	cases := []struct {
		name          string
		width, height uint32
		seeds         []PointID
	}{
		{"empty", 2, 2, nil},
		{"corners", 17, 13, []PointID{0, 16, 12 * 17, 13*17 - 1}},
		{"separateWithHole", 45, 29, []PointID{
			5*45 + 5, 5*45 + 14, 5*45 + 23,
			14*45 + 5, 14*45 + 23, 14*45 + 39,
			23*45 + 5, 23*45 + 14, 23*45 + 23,
		}},
		{"dense81x81", denseWidth, 99, dense},
		{"oddWidth", 7, 15, []PointID{3*7 + 6, 10 * 7}},
		// 初始点先别名到0x3ffff，合法邻点0x40000再别名到0。
		{"doubleAlias", 513, 1023, []PointID{0x7ffff}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			layout, err := CompileLayout(GridInput{Width: tc.width, Height: tc.height})
			if err != nil {
				t.Fatal(err)
			}
			got := newHeightQuerySet[PointID](tc.width * tc.height)
			want := make(map[PointID]bool, len(tc.seeds))
			for _, p := range tc.seeds {
				got.add(p)
				want[p] = true
			}
			expandHeightQualificationReference(layout, want)
			expandHeightQualificationRegions(layout, got)
			gotIDs := got.ids()
			if len(gotIDs) != len(want) {
				t.Fatalf("资格点数量不符，得到 %d，期望 %d", len(gotIDs), len(want))
			}
			for i, p := range slices.Sorted(maps.Keys(want)) {
				if gotIDs[i] != p {
					t.Fatalf("资格点 %d 不符，得到 %d，期望 %d", i, gotIDs[i], p)
				}
			}
		})
	}
}

// 独立参照冻结自05d4967的dependencies.go第222至248行。
func expandHeightQualificationReference(l *GridLayout, qual map[PointID]bool) {
	base := make([]PointID, 0, len(qual))
	for p := range qual {
		base = append(base, p)
	}
	for _, p := range base {
		a := uint32(p) & 0x3ffff
		ax, ay := int(a%l.info.Width), int(a/l.info.Width)
		addRegion := func(x, y, r int) {
			for nx := x - r; nx <= x+r; nx++ {
				for ny := y - r; ny <= y+r; ny++ {
					if nx >= 0 && ny >= 0 && nx < int(l.info.Width) && ny < int(l.info.Height) {
						qual[PointID(ny*int(l.info.Width)+nx)] = true
					}
				}
			}
		}
		addRegion(ax, ay, 4)
		for nx := ax - 1; nx <= ax+1; nx++ {
			for ny := ay - 1; ny <= ay+1; ny++ {
				if nx >= 0 && ny >= 0 && nx < int(l.info.Width) && ny < int(l.info.Height) {
					b := (uint32(ny)*l.info.Width + uint32(nx)) & 0x3ffff
					addRegion(int(b%l.info.Width), int(b/l.info.Width), 2)
				}
			}
		}
	}
}
