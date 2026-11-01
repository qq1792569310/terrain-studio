package sceneimport

import (
	"fmt"
	"testing"
)

// R86e：地表图集4/8列只由宽高比定。实图510×255（69461368）与2×2占位（45F90762）的高不能被4整除，
// 原生仍按4行取格，V3不能拒图；宽高比不成4或8列的仍拒绝。
func TestR86eGroundAtlasColumnsFollowAspectRatio(t *testing.T) {
	for _, tc := range []struct {
		w, h    int
		columns uint32
	}{{256, 256, 4}, {512, 256, 8}, {510, 255, 8}, {2, 2, 4}, {4, 3, 0}, {96, 64, 0}} {
		t.Run(fmt.Sprintf("%d×%d", tc.w, tc.h), func(t *testing.T) {
			i, _, _ := r6CliffImporter(resourceMap{"war3map.w3e": []byte("原source"), `grounddir\ground.tga`: r5WaterTGA(tc.w, tc.h, []byte{1, 2, 3, 255})})
			b, e := newCliffBuilder(i, r6CliffPrepared(), 4<<20)
			if e != nil {
				t.Fatal(e)
			}
			g, _, e := b.ground([4]byte{'L', 'd', 'r', 't'}, "grounddir", "ground")
			if tc.columns == 0 {
				if e == nil {
					t.Fatal("宽高比不成4或8列的图集被接受", g.Columns)
				}
				return
			}
			if e != nil || g.Columns != tc.columns {
				t.Fatal("图集列数不按宽高比定", e, g.Columns, tc.columns)
			}
		})
	}
}
