package render

import (
	"math"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
)

func TestR3RendererBoundsNormalBranchesAndSingular(t *testing.T) {
	for _, m := range []mdx.ClassicMatrix48{{0: 1, 4: 1, 8: 1}, {0: -2, 1: .5, 3: 1, 4: 3, 8: .25}, {0: 0, 4: 1, 8: 1}, {0: math.SmallestNonzeroFloat32, 4: 1, 8: 1}, {0: 1e-20, 4: 1, 8: 1}} {
		got, fallback := singleNormalMatrix(m)
		want, wf := referenceNormalInverse(m)
		if fallback != wf {
			t.Fatal("singular策略", m, fallback, wf)
		}
		for i, v := range want {
			if math.Float32bits(got[i]) != math.Float32bits(v) {
				t.Fatalf("normal word%d got=%08x want=%08x", i, math.Float32bits(got[i]), math.Float32bits(v))
			}
		}
	}
	if got, _ := singleNormalMatrix(mdx.ClassicMatrix48{0: 2, 4: 3, 8: 4}); got[0] != .5 || got[4] != float32(1.0/3) || got[8] != .25 {
		t.Fatal("单组逆转置变成多组直接3x3")
	}
}
func TestR3RendererBoundsConservativeAnimatedGroups(t *testing.T) {
	geo := mdx.ClassicGeoset{GroupBindBounds: []mdx.ClassicAABB{{Min: [3]float32{-2, -3, -4}, Max: [3]float32{4, 5, 6}, Valid: true}, {Min: [3]float32{-1, -1, -1}, Max: [3]float32{1, 1, 1}, Valid: true}}}
	groups := []mdx.ClassicMatrix48{{0: 2, 1: .5, 4: 3, 8: -4, 9: 100}, {0: 1, 4: 1, 8: 1, 10: -200}}
	state := mdx.ClassicGeosetSample{FirstGroup: 0, GroupCount: 2, SkinMode: mdx.ClassicVertexGroups}
	got, e := classicBounds(geo, state, groups)
	if e != nil {
		t.Fatal(e)
	}
	// 独立穷举bind盒内均匀点并直接按各group乘，不能仅冷热比较同一个bounds函数。
	for group, b := range geo.GroupBindBounds {
		m := groups[group]
		for x := 0; x <= 8; x++ {
			for y := 0; y <= 8; y++ {
				for z := 0; z <= 8; z++ {
					p := [3]float64{}
					for a, n := range []int{x, y, z} {
						p[a] = float64(b.Min[a]) + (float64(b.Max[a])-float64(b.Min[a]))*float64(n)/8
					}
					var value [3]float32
					for a := 0; a < 3; a++ {
						value[a] = float32(float64(m[a])*p[0] + float64(m[3+a])*p[1] + float64(m[6+a])*p[2] + float64(m[9+a]))
					}
					v := [3]float32{value[0], value[2], value[1]}
					for a := range v {
						if v[a] < got.min[a] || v[a] > got.max[a] {
							t.Fatal("动态点被剔除盒排除", group, v, got)
						}
					}
				}
			}
		}
	}
	bad := groups
	bad[0][9] = float32(math.Inf(1))
	if _, e := classicBounds(geo, state, bad); e == nil {
		t.Fatal("非有限动态盒仍发布")
	}
}
