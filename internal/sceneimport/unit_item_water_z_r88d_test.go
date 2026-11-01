package sceneimport

import (
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/water"
)

// R88d：原生出生与移动取Z_getSurface_maxTerrainWater（batch02 §4），步行单位在浅水格取水皮。
// 5×5平地；格(1,1)四角置水位且水面raw 8352（=(40+2048)×4），类型水高0；其余干。
// 期望值由WaterCorner／GroundHeight独立取得，不由被测函数回填。
func TestR88dSceneImportWalkingUnitTakesWaterSurface(t *testing.T) {
	points := make([][7]byte, 25)
	for n := range points {
		points[n] = [7]byte{0, 32, 0, 0, 0, 0, 2}
	}
	for _, n := range []int{6, 7, 11, 12} {
		points[n] = [7]byte{0, 32, 0xa0, 0x20, 0x40, 0, 2}
	}
	ground, err := water.CompileGround(water.GroundRules{MaxHeight: 1536})
	if err != nil {
		t.Fatal(err)
	}
	p := &Prepared{Terrain: editdoc.TerrainSeed{Width: 5, Height: 5}, Cliffs: &PreparedCliffs{Ground: ground}, Water: &PreparedWater{Source: render.WaterSource{Definitions: []render.WaterDefinition{{HeightOffset: 0}}}}}
	view := water.GroundView{Width: 5, Height: 5, Points: points, Deformation: water.GroundDeformationInactive}
	corner, err := ground.WaterCorner(view, 6, 0)
	if err != nil {
		t.Fatal(err)
	}
	dry, err := ground.GroundHeight(view, 18)
	if err != nil {
		t.Fatal(err)
	}
	if !corner.Wet || corner.StaticZ != 40 || corner.GroundZ != 0 || dry != 0 {
		t.Fatal("夹具前提：湿角水皮40、地高0", corner, dry)
	}
	height := func(move string, extra float32, x, y float32) float32 {
		t.Helper()
		z, note, err := unitItemHeight(p, units.Placement{X: x, Y: y}, nil, view, UnitItemEntry{Kind: UnitItemUnit, MoveType: move, MoveHeight: extra})
		if err != nil || note != "" {
			t.Fatal(move, err, note)
		}
		return z
	}
	wet := max(corner.GroundZ, corner.StaticZ)
	if height("foot", 0, 192, 192) != wet || height("horse", 0, 192, 192) != wet || height("_", 0, 192, 192) != wet {
		t.Fatal("步行／马匹／建筑在浅水格未取max(地形,水皮)")
	}
	// 既有分支不变：float取水皮，fly在水皮上再加移动高度；干格步行仍贴地。
	if height("float", 0, 192, 192) != wet || height("fly", 100, 192, 192) != wet+100 || height("foot", 0, 448, 448) != dry {
		t.Fatal("float／fly分支或干格贴地被改变")
	}
}
