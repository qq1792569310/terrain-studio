package sceneimport

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func TestR11SceneImportRampMaterialUniverseSourcesAndBudget(t *testing.T) {
	p, i, b, _ := r10ColdFixture(t, func(files resourceMap, _ *Prepared) {
		files[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"ldrt", "grounddir", "ground", "0", "1", "1", "3"}, []string{"Ldro", "grounddir", "ground", "1", "1", "1", "1"}, []string{"GILB", "grounddir", "ground", "1", "1", "1", "4"})
	})
	if !p.RampReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
	rows := p.Ramp.Universe.Rows()
	if len(rows) != 4 || len(p.Ramp.Bindings) != 4 || len(p.PathingRules.Ground) != 4 {
		t.Fatal("完整Master被截或按大小写折叠", rows)
	}
	for j, row := range rows {
		if row.SourceKey == ([32]byte{}) || row.ObjectKey == ([32]byte{}) || row.TextureKey == ([32]byte{}) || row.ProfileKey != rampGroundProfileKey(p.Scene.GroundProfile) {
			t.Fatal("真实源/对象/像素/采样缺失", row)
		}
		binding := p.Ramp.Bindings[j]
		if binding.ProfileKey != render.LogicalSourceKey(row.ProfileKey) || binding.SourceKey != render.LogicalSourceKey(row.SourceKey) {
			t.Fatal("pool不是同一来源")
		}
		if _, ok := i.textures[binding.Ground.Texture]; !ok {
			t.Fatal("只登记头没有真实像素")
		}
	}
	if rows[0].Buildable != 1 || rows[1].Buildable != 0 || !editdoc.RampGroundReserved(rows[3].ID) {
		t.Fatal("大小写行/原哨兵被改写")
	}
	rows[0].Buildable = 99
	if p.Ramp.Universe.Rows()[0].Buildable == 99 {
		t.Fatal("Universe行借用")
	}
	before := p.Cliffs.State
	objects, textures := len(b.objects), len(i.textures)
	budget := *b.budget
	budget.remaining = 0
	limited := *b
	limited.budget = &budget
	started := 0
	budget.started = func(string) { started++ }
	_, err := i.rampTerrainTable(&limited)
	var capacity *CliffBudgetError
	if !errors.As(err, &capacity) || capacity.Stage != "ramp-terrain-table-parse" || started != 0 {
		t.Fatal("Parse先于预扣", err)
	}
	if _, _, err = limited.rampPreviewGround([4]byte{'L', 'd', 'r', 't'}, "grounddir", "ground"); !errors.As(err, &capacity) || capacity.Stage != "ramp-ground-decode-and-upload" || started != 0 {
		t.Fatal("原表首次地表解码没有先扣临时峰值", err)
	}
	table, err := i.table(`TerrainArt\Terrain.slk`)
	if err != nil {
		t.Fatal(err)
	}
	if err = i.prepareRampMaterials(p, table, &limited); !errors.As(err, &capacity) || capacity.Stage != "ramp-material-directory" || started != 0 {
		t.Fatal("Master map/slice先于预扣", err)
	}
	if p.Cliffs.State != before || len(b.objects) != objects || len(i.textures) != textures {
		t.Fatal("拒绝污染原包")
	}
	bad, _, _, _ := r10ColdFixture(t, func(fs resourceMap, _ *Prepared) {
		fs[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"Ldro", "missing", "image", "1", "1", "1", "1"})
	})
	if bad.RampReady() || bad.Ramp != nil || bad.Scene.TerrainMaterials != nil || bad.Cliffs.State == nil {
		t.Fatal("未来缺材质发布半份目录", bad.Cliffs.TopologyPreparation)
	}
	// 冷发布后的来源保全；授权查询不再读归档，Grant失配必须拒。
	snap := p.Scene.TerrainMaterials
	grant, err := p.Ramp.Universe.Grant(p.Scene.DocID, snap.PaletteKey, [4]byte{'L', 'd', 'r', 'o'})
	if err != nil || grant.Info().ObjectKey == ([32]byte{}) {
		t.Fatal(err)
	}
	reserved, err := p.Ramp.Universe.Grant(p.Scene.DocID, snap.PaletteKey, [4]byte{'G', 'I', 'L', 'B'})
	if err != nil || reserved.Info().GroundID != ([4]byte{'G', 'I', 'L', 'B'}) {
		t.Fatal("不可变来源目录误删原哨兵", err)
	}
	// 该资源事实不是ordinary许可；typed入口及发现已单独拒绝该ground模式。
}
