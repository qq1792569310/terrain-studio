package sceneimport

import (
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 原图表头空行/无引用行：空崖行与无引用的未知崖行按首个真实崖型取行，被引用的未知非空崖行仍缺行；
// 无引用的未知地面行只作Ground池成员，不进材质。
func TestPaletteEdgeAliasAndUnusedGround(t *testing.T) {
	table := r6CliffTable(t, r2SLK([]string{"cliffID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"},
		[]string{"CBde", "Cliffs", "CliffTrans", "Bdrt", "_", `TerrainArt`, "Barrens_DirtCliff"}))
	points := make([]byte, 4*7)
	// 点崖型：0、2、3被引用；1（CBgr以外的未知XXXX）无引用。
	for q, typ := range []byte{0, 2, 3, 0} {
		points[q*7+6] = typ<<4 | 2
		points[q*7+4] = []byte{0, 1, 0, 1}[q]
	}
	ids := [][4]byte{{'C', 'B', 'd', 'e'}, {'X', 'X', 'X', 'X'}, {}, {'Y', 'Y', 'Y', 'Y'}}
	alias := cliffRowAlias(table, ids, points)
	want := map[[4]byte]string{{'X', 'X', 'X', 'X'}: "CBde", {}: "CBde"}
	if !reflect.DeepEqual(alias, want) {
		t.Fatal("崖行替身错误", alias)
	}
	c := &cliffCatalog{table: table, alias: alias}
	rows, err := c.rows([]cliff.CliffTypeRequirement{{PaletteIndex: 2, ID: cliff.FourCC{}, Fields: cliff.NeedModelStem | cliff.NeedGroundTile}})
	if err != nil || len(rows) != 1 || rows[0].ID != (cliff.FourCC{}) || rows[0].PaletteIndex != 2 || rows[0].ModelStem != `Cliffs\Cliffs` || rows[0].GroundTile.ID != (cliff.FourCC{'B', 'd', 'r', 't'}) {
		t.Fatal("空崖行未按替身取字段", rows, err)
	}
	if _, err = c.rows([]cliff.CliffTypeRequirement{{PaletteIndex: 3, ID: cliff.FourCC{'Y', 'Y', 'Y', 'Y'}, Fields: cliff.NeedModelStem}}); err == nil {
		t.Fatal("被引用的未知非空崖行未按缺行失败")
	}
	seed := editdoc.TerrainSeed{GroundIDs: [][4]byte{{'C', 'd', 'r', 't'}, {'C', 'd', 'r', 'd'}, {'C', 'A', 'c', '2'}}, Points: points}
	extra := unusedUnknownGround(seed, []cliff.FourCC{{'C', 'd', 'r', 't'}})
	if !reflect.DeepEqual(extra, []cliff.FourCC{{'C', 'A', 'c', '2'}}) {
		t.Fatal("无引用未知地面行登记错误（被引用的Cdrd不应登记）", extra)
	}
}
