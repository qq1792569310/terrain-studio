package sceneimport

import (
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func TestR11SceneImportRampMaterialUniverseSourcesAndBudget(t *testing.T) {
	p, i, b, _ := r11ColdFixture(t, func(files resourceMap, _ *Prepared) {
		files[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"ldrt", "grounddir", "ground", "0", "1", "1", "3"}, []string{"Ldro", "grounddir", "ground", "1", "1", "1", "1"}, []string{"GILB", "grounddir", "ground", "1", "1", "1", "4"})
	})
	if !p.RampReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
	waterReady := p.Cliffs.Topology.WaterReady
	p.Cliffs.Topology.WaterReady = false
	if p.RampReady() {
		t.Fatal("普通水消费者未齐也签完整RampReady")
	}
	p.Cliffs.Topology.WaterReady = waterReady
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
	bad, _, _, _ := r11ColdFixture(t, func(fs resourceMap, _ *Prepared) {
		fs[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"Ldro", "missing", "image", "1", "1", "1", "1"})
	})
	if bad.RampReady() || bad.Ramp != nil || bad.Scene.TerrainMaterials != nil || bad.Cliffs.State == nil {
		t.Fatal("未来缺材质发布半份目录", bad.Cliffs.TopologyPreparation)
	}
	t.Run("未来缺源先丢私候选再一次旧预览", func(t *testing.T) {
		preview, loader, builder, table, _ := r11LogicalInput(t, func(fs resourceMap, _ *Prepared) {
			fs[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"Ldro", "future", "one", "1", "1", "1", "1"}, []string{"Lgrs", "missing", "image", "1", "1", "1", "1"})
			fs[`future\one.tga`] = r5WaterTGA(4, 4, []byte{37, 38, 39, 255})
		})
		discarded, fallback := 0, 0
		builder.budget.started = func(stage string) {
			if stage == "logical-cold-discarded" {
				discarded++
			}
			if stage == "legacy-preview-fallback" {
				fallback++
				if discarded != 1 || preview.Cliffs != nil || preview.Ramp != nil || preview.Scene.TerrainMaterials != nil || loader.source(`future\one.tga`).SHA256 != "" {
					t.Fatal("回退前未释放私有根／源目录，或半表已经泄漏")
				}
			}
		}
		if err := loader.prepareTerrainCold(preview, table, builder, nil); err != nil {
			t.Fatal("合法旧预览被完整包缺源拖垮", err)
		}
		if discarded != 1 || fallback != 1 || preview.RampReady() || preview.TopologyReady() || preview.Ramp != nil || preview.Scene.TerrainMaterials != nil || preview.Cliffs.State.LogicalCold() || preview.Cliffs.State.ScheduleInfo().BootstrapKey != ([32]byte{}) || preview.Cliffs.TopologyPreparation.State != "unavailable" || preview.Cliffs.TopologyPreparation.Stage == "" {
			t.Fatal("回退次数／来源阶段／无调度能力不准确", discarded, fallback, preview.Cliffs.TopologyPreparation)
		}
		if loader.source(`future\one.tga`).SHA256 != "" || len(preview.Cliffs.State.GroundIDs()) != len(preview.Terrain.GroundIDs) {
			t.Fatal("失败完整包的未来资源或追加表混入旧preview")
		}
	})
	t.Run("完整包预算拒绝仍只回退一次", func(t *testing.T) {
		preview, loader, builder, table, _ := r11LogicalInput(t, nil)
		used := builder.budget.limit - builder.budget.remaining
		builder.budget.limit, builder.budget.remaining = used+(1<<20), 1<<20
		fallback := 0
		builder.budget.started = func(stage string) {
			if stage == "legacy-preview-fallback" {
				fallback++
			}
		}
		if err := loader.prepareTerrainCold(preview, table, builder, nil); err != nil {
			t.Fatal("旧预览自身在该有界预算内不应失败", err)
		}
		fact := preview.Cliffs.TopologyPreparation
		if fallback != 1 || preview.RampReady() || preview.TopologyReady() || preview.Ramp != nil || preview.Scene.TerrainMaterials != nil || preview.Cliffs.State.LogicalCold() || fact.State != "unavailable" || !strings.Contains(fact.Reason, "预算") || !strings.HasPrefix(fact.Stage, "topology-") {
			t.Fatal("预算失败丢失具体阶段或反复完整包尝试", fallback, fact)
		}
	})
	t.Run("选中地图坏读不换客户端同名源", func(t *testing.T) {
		preview, loader, builder, table, _ := r11LogicalInput(t, func(fs resourceMap, _ *Prepared) {
			fs[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"Ldro", "future", "one", "1", "1", "1", "1"})
		})
		broken := errors.New("受控地图覆盖坏读")
		loader.doc.(*r6CliffMap).bad = map[string]error{`future\one.tga`: broken}
		client := loader.game.(*r6CliffGame)
		client.files[`future\one.tga`] = r5WaterTGA(4, 4, []byte{37, 38, 39, 255})
		if err := loader.prepareTerrainCold(preview, table, builder, nil); err != nil {
			t.Fatal(err)
		}
		fact := preview.Cliffs.TopologyPreparation
		if preview.RampReady() || fact.Stage != "resource-read" || fact.Source.Source != "map" || !strings.Contains(fact.Reason, broken.Error()) || client.reads != 0 {
			t.Fatal("坏覆盖被低来源抹平", fact, client.reads)
		}
	})
	t.Run("旧预览必需源也坏则返回Open错误", func(t *testing.T) {
		preview, loader, builder, table, _ := r11LogicalInput(t, nil)
		broken := errors.New("受控荒芜必需源坏读")
		loader.doc.(*r6CliffMap).bad = map[string]error{`ui\worldeditdata.txt`: broken}
		fallback := 0
		builder.budget.started = func(stage string) {
			if stage == "legacy-preview-fallback" {
				fallback++
			}
		}
		err := loader.prepareTerrainCold(preview, table, builder, nil)
		if !errors.Is(err, broken) || fallback != 1 || preview.Ramp != nil || preview.Scene.TerrainMaterials != nil {
			t.Fatal("旧preview失败仍发布半编辑包或无限重试", fallback, err)
		}
	})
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

// 完整材质只按冷目录真实持有计：TGA留一份RGBA，JPEG地表只留编码源；上传副本归渲染器，不再按每材质两份RGBA常驻预留。
func TestBigmapRampUniverseKeepsOnlyRealTextureBytes(t *testing.T) {
	const side = 256
	base := uint64(side * side * 4)
	catalog := func(extra []byte, name string) uint64 {
		p, _, _, _ := r11ColdFixture(t, func(files resourceMap, _ *Prepared) {
			files[`terrainart\terrain.slk`] = r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"Xtra", "extra", "one", "1", "1", "1", "1"})
			files[`extra\one.tga`] = r5WaterTGA(1, 1, []byte{5, 6, 7, 255})
			if extra != nil {
				delete(files, `extra\one.tga`)
				files[name] = extra
			}
		})
		if !p.RampReady() {
			t.Fatal("完整材质未完成", p.Cliffs.TopologyPreparation)
		}
		return p.Cliffs.CatalogBytes
	}
	plain := catalog(nil, "")
	if tga := catalog(r5WaterTGA(side, side, []byte{9, 8, 7, 255}), `extra\one.tga`) - plain; tga < base-4 || tga >= 2*base {
		t.Fatal("TGA材质应只多留一份RGBA", tga, base)
	}
	if jpeg := catalog(r86vGroundJPEG(t, side, 200), `extra\one.blp`) - plain; jpeg >= base {
		t.Fatal("JPEG地表材质不应按RGBA常驻", jpeg, base)
	}
}

// 地图同名成员遮住客户端地表纹理但正文不是原构造格式（TGA正文存成.blp）：
// 未在本图地面表的该行不进完整目录，拓扑仍完整；同样坏的客户端正文不按此放过。
func TestRampMapShadowNullRowLeavesUniverse(t *testing.T) {
	tgaAsBLP := r5WaterTGA(4, 4, []byte{37, 38, 39, 255})
	rows := r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}, []string{"Vdrt", "shadow", "image", "1", "1", "1", "1"})
	p, _, _, _ := r11ColdFixture(t, func(fs resourceMap, _ *Prepared) {
		fs[`terrainart\terrain.slk`] = rows
		fs[`shadow\image.blp`] = tgaAsBLP
	})
	if !p.RampReady() || len(p.Ramp.Universe.Rows()) != 1 || p.Ramp.Universe.Rows()[0].ID != [4]byte{'L', 'd', 'r', 't'} || len(p.PathingRules.Ground) != 1 {
		t.Fatal("地图遮蔽NULL的候选行未离开完整目录或拖垮拓扑", p.Cliffs.TopologyPreparation)
	}
	preview, loader, builder, table, _ := r11LogicalInput(t, func(fs resourceMap, _ *Prepared) {
		fs[`terrainart\terrain.slk`] = rows
	})
	loader.game.(*r6CliffGame).files[`shadow\image.blp`] = tgaAsBLP
	if err := loader.prepareTerrainCold(preview, table, builder, nil); err != nil {
		t.Fatal(err)
	}
	if preview.RampReady() || !strings.Contains(preview.Cliffs.TopologyPreparation.Reason, "缺原可构造纹理") {
		t.Fatal("客户端坏正文被当作地图遮蔽放过", preview.Cliffs.TopologyPreparation)
	}
}
