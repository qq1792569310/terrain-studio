package sceneimport

import (
	"errors"
	"reflect"
	"slices"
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

// 崖型所需GroundTile/UpperTile不在完整材质目录（被地图同名成员遮蔽成NULL）：候选不可选并带原因，
// add/replace资格直接拒绝且不动原目录；其它崖型照常可选可资格。
func TestPaletteEdgeCliffTileOutsideMaterials(t *testing.T) {
	cvdi, new1 := [4]byte{'C', 'V', 'd', 'i'}, [4]byte{'N', 'E', 'W', '1'}
	vdrt := [4]byte{'V', 'd', 'r', 't'}
	p, _, _, _ := r11ColdFixture(t, func(files resourceMap, _ *Prepared) {
		files[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"Vdrt", "shadow", "image", "1", "1", "1", "1"})
		files[`shadow\image.blp`] = r5WaterTGA(4, 4, []byte{37, 38, 39, 255})
		files[`terrainart\clifftypes.slk`] = r2SLK([]string{"cliffID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"}, []string{"CLIF", "Cliffs", "CliffTrans", "Ldrt", "_", "TerrainArt", "123"}, []string{"NEW1", "Cliffs", "CliffTrans", "Ldrt", "Ldrt", "TerrainArt", "123"}, []string{"CVdi", "Cliffs", "CliffTrans", "Vdrt", "_", "TerrainArt", "123"})
	})
	if !p.TopologyReady() || !reflect.DeepEqual(p.Ramp.Shadowed, [][4]byte{vdrt}) {
		t.Fatal("夹具未到拓扑完整或遮蔽行未登记", p.Cliffs.TopologyPreparation, p.Ramp.Shadowed)
	}
	before := p.Cliffs.Topology.Catalog
	key, ids := before.Info().Key, append([][4]byte(nil), p.Terrain.CliffIDs...)
	_, choices, err := p.CliffChoicesFor(ids, 0, 256)
	if err != nil {
		t.Fatal(err)
	}
	got := map[[4]byte]CliffChoice{}
	for _, c := range choices {
		got[c.ID] = c
	}
	if c := got[cvdi]; c.Selectable || c.Reason != "所需地表行Vdrt被地图同名成员遮蔽，不在完整目录" {
		t.Fatal("所需地表不在完整目录的崖型仍可选或无原因", c)
	}
	if !got[new1].Selectable {
		t.Fatal("其它崖型被误标不可选", got[new1])
	}
	if err = p.validateCliffPrefix(before, ids, cvdi); !errors.Is(err, editdoc.ErrUnsupported) {
		t.Fatal("add资格未拒", err)
	}
	if _, err = p.CliffPrefix(before, ids, cvdi); !errors.Is(err, editdoc.ErrUnsupported) {
		t.Fatal("add过渡未拒", err)
	}
	if err = p.validateCliffRewrite(before, [][4]byte{cvdi}); !errors.Is(err, editdoc.ErrUnsupported) {
		t.Fatal("replace资格未拒", err)
	}
	if err = p.validateCliffPrefix(before, ids, new1); err != nil {
		t.Fatal("其它崖型资格被拒", err)
	}
	if before.Info().Key != key || !slices.Equal(p.Terrain.CliffIDs, ids) {
		t.Fatal("拒绝改了原目录或表头")
	}
}
