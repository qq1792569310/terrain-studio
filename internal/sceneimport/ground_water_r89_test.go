package sceneimport

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/units"
)

// shadowOnWater：单位为真时第二张同矩形type0带AboveWater两位；建筑即使列为1也不建（原走另一路）；
// 列为0不建。Terrain.slk footprints列按地表序冻结。
func TestR89SceneImportShadowOnWaterAndFootprints(t *testing.T) {
	files, game := r8FullColdFiles()
	values := []units.Placement{
		{TypeID: [4]byte{'h', 'f', 'o', 'o'}, X: 64, Y: 32, Scale: [3]float32{1, 1, 1}, Owner: 0, HitPoints: -1, CustomColor: -1},
		{TypeID: [4]byte{'h', 'h', 'o', 'u'}, X: 0, Y: 0, Scale: [3]float32{1, 1, 1}, Owner: 1, HitPoints: -1, CustomColor: -1},
		{TypeID: [4]byte{'h', 'k', 'n', 'i'}, X: -64, Y: -64, Scale: [3]float32{1, 1, 1}, Owner: 2, HitPoints: -1, CustomColor: -1},
	}
	files[normalizedResource(units.FileName)] = r75SceneWire(values, false)
	game[`units\unitdata.slk`] = r2SLK([]string{"unitID", "movetp"}, []string{"hfoo", "foot"}, []string{"hhou", "_"}, []string{"hkni", "horse"})
	game[`units\unitui.slk`] = r2SLK([]string{"unitUIID", "file", "uberSplat", "unitShadow", "buildingShadow", "shadowW", "shadowH", "shadowX", "shadowY", "shadowOnWater"},
		[]string{"hfoo", "r75/unit.mdl", "_", "Shadow", "_", "140", "130", "50", "45", "1"},
		[]string{"hhou", "r75/unit.mdl", "_", "_", "ShadowHouse", "", "", "", "", "1"},
		[]string{"hkni", "r75/unit.mdl", "_", "Shadow", "_", "100", "100", "40", "40", "0"})
	game[`units\unitbalance.slk`] = r2SLK([]string{"unitBalanceID", "isbldg"}, []string{"hfoo", "0"}, []string{"hhou", "1"}, []string{"hkni", "0"})
	game[`units\itemdata.slk`] = r2SLK([]string{"itemID", "file"})
	game[`ui\miscdata.txt`] = append(game[`ui\miscdata.txt`], []byte("[FogOfWar]\nShadowImageColor=170,0,0,0\n")...)
	game[`replaceabletextures\shadows\shadow.tga`] = r2TGA(2, 2, []byte{0, 0, 0, 0, 0, 0, 0, 191, 0, 0, 0, 191, 0, 0, 0, 0})
	game[`replaceabletextures\shadows\shadowhouse.tga`] = r78Mask()
	game[`terrainart\terrain.slk`] = r2SLK([]string{"ID", "dir", "file", "buildable", "footprints", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "GroundDir", "Ground", "1", "0", "1", "1", "2"})
	files[`r75\unit.mdl`] = []byte(r75SceneMesh)
	for color := 0; color < 4; color++ {
		files[fmtTeamColor(color)] = r2TGA(1, 1, []byte{byte(64 * color), 0, 0, 255})
	}
	mapPath, gameDir := filepath.Join(t.TempDir(), "r89.w3x"), t.TempDir()
	r8Archive(t, mapPath, files)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), game)
	_, p, _ := r70SceneOpen(t, mapPath, gameDir)
	g := p.UnitItems.GroundImages
	if len(g) != 3 || !g[0].OnWater || g[1].OnWater || g[1].Source != GroundImageBuildingShadow || g[2].OnWater || g[2].Reason != "" {
		t.Fatal("冷目录shadowOnWater", g)
	}
	images := p.Scene.GroundImages
	if len(images) != 4 {
		t.Fatal("场景贴地图应为单位陆地＋水面、建筑、第二单位陆地", len(images))
	}
	land, water := images[0], images[1]
	if land.AboveWater || land.WaterAlpha || !water.AboveWater || !water.WaterAlpha {
		t.Fatal("第二张影子应且只应带AboveWater两位", land, water)
	}
	water.AboveWater, water.WaterAlpha = false, false
	if water != land {
		t.Fatal("水面影子应与陆地影子同名同矩形同色同owner", water, land)
	}
	for _, image := range images[2:] {
		if image.AboveWater || image.WaterAlpha {
			t.Fatal("建筑或shadowOnWater=0的单位不应有水面影子", image)
		}
	}
	if len(p.GroundFootprints) != 1 || p.GroundFootprints[0] {
		t.Fatal("Terrain.slk footprints列未按地表序冻结", p.GroundFootprints)
	}
}

// SplatData Water列：别名行参数进绑定与冷身份；NULL、坏别名行只关水上分支，陆上行照常。
func TestR89SceneImportSplatWaterAlias(t *testing.T) {
	header := []string{"Name", "Dir", "file", "Rows", "Columns", "BlendMode", "Scale", "Lifespan", "Decay", "UVLifespanStart", "UVLifespanEnd", "LifespanRepeat", "UVDecayStart", "UVDecayEnd", "DecayRepeat", "StartR", "StartG", "StartB", "StartA", "MiddleR", "MiddleG", "MiddleB", "MiddleA", "EndR", "EndG", "EndB", "EndA", "Water", "Sound"}
	init := []string{"INIT", "ReplaceableTextures/Splats", "Splat01Mature", "16", "16", "0", "25", "2", "120", "0", "3", "1", "3", "3", "1", "255", "255", "255", "255", "255", "255", "255", "255", "100", "100", "100", "0", "INIT", "INIT"}
	bld := func(water string) []string {
		return []string{"BLD1", "", "", "", "", "1", "40", "1.5", "10", "4", "7", "2", "7", "9", "1", "255", "0", "0", "255", "200", "0", "0", "128", "50", "0", "0", "0", water, ""}
	}
	alias := func(scale, uv string) []string {
		return []string{"WBL1", "", "", "", "", "0", scale, "0.5", "0.5", uv, "135", "1", "135", "135", "1", "255", "255", "255", "255", "255", "255", "255", "200", "255", "255", "255", "0", "WBL1", ""}
	}
	load := func(rows ...[]string) render.ModelAsset {
		t.Helper()
		files := r84SceneFiles()
		files[`splats\splatdata.slk`] = r2SLK(header, append([][]string{init}, rows...)...)
		i, _ := r3Importer(files)
		model, err := i.model(&Profile{Path: `R84\Parent.mdl`})
		if err != nil || len(model.EventResources) != 3 || model.EventResources[0].Kind.String() == "" {
			t.Fatal("事件父未到断言", err)
		}
		return model
	}
	base := load(bld("WBL1"), alias("60", "128"))
	spl := base.EventResources[0]
	want := render.EventSplatParams{Rows: 16, Columns: 16, Scale: 60, Lifespan: 0.5, Decay: 0.5, UVLifespanStart: 128, UVLifespanEnd: 135, LifespanRepeat: 1, UVDecayStart: 135, UVDecayEnd: 135, DecayRepeat: 1, Start: [4]uint8{255, 255, 255, 255}, Middle: [4]uint8{255, 255, 255, 200}, End: [4]uint8{255, 255, 255, 0}}
	if !spl.HasWaterSplat || spl.WaterSplat != want || spl.Splat.Scale != 40 || !spl.Splat.Additive {
		t.Fatal("Water别名行参数未进绑定或改了陆上行", spl)
	}
	for name, rows := range map[string][][]string{
		"NULL别名":  {bld("NULL"), alias("60", "128")},
		"空别名":     {bld(""), alias("60", "128")},
		"别名UV越图集": {bld("WBL1"), alias("60", "300")},
	} {
		model := load(rows...)
		if b := model.EventResources[0]; b.HasWaterSplat || b.Splat != spl.Splat {
			t.Fatal(name, "应只关水上分支", b)
		}
	}
	if other := load(bld("WBL1"), alias("61", "128")); other.Key == base.Key {
		t.Fatal("别名行参数未进冷身份")
	}
	if !strings.Contains(string(r84SceneFiles()[`splats\splatdata.slk`]), "BLD1") {
		t.Fatal("夹具前提")
	}
}

// 真实客户端只读核对（设TERRAIN_V3_R78_GAME_DIRECTORY）：hfoo影子带shadowOnWater；
// 带EVTS的单位模型里SPL/FPT绑定大多解析到Water别名行（WSS*/WSL*/W?L*）。
func TestR89SceneImportRealClientWaterRows(t *testing.T) {
	dir := os.Getenv("TERRAIN_V3_R78_GAME_DIRECTORY")
	if dir == "" {
		t.Skip("未设TERRAIN_V3_R78_GAME_DIRECTORY")
	}
	client, err := gamedata.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	i := &importer{ctx: context.Background(), doc: resourceMap{}, game: client, textures: map[render.AssetKey]render.TextureAsset{}}
	misc, err := i.misc()
	if err != nil {
		t.Fatal(err)
	}
	lut, err := shadeLUT(misc, false)
	if err != nil {
		t.Fatal(err)
	}
	ui, err := i.table(`Units\UnitUI.slk`)
	if err != nil {
		t.Fatal(err)
	}
	g, err := i.newGroundImageResolver(i.table, ui, nil, lut)
	if err != nil {
		t.Fatal(err)
	}
	g.resolve(0, UnitItemEntry{Kind: UnitItemUnit, Ready: true}, units.Placement{TypeID: [4]byte{'h', 'f', 'o', 'o'}, HitPoints: -1})
	g.resolve(1, UnitItemEntry{Kind: UnitItemUnit, Ready: true}, units.Placement{TypeID: [4]byte{'h', 'h', 'o', 'u'}, HitPoints: -1})
	// hhou另有建筑影子与ubersplat两条，都不带水面影子。
	if len(g.entries) < 2 || g.entries[0].Ordinal != 0 || !g.entries[0].OnWater || g.entries[0].Reason != "" {
		t.Fatal("真实hfoo应带shadowOnWater", g.entries)
	}
	for _, e := range g.entries[1:] {
		if e.OnWater {
			t.Fatal("建筑影子／ubersplat不应带水面影子", e)
		}
	}
	splats, water, models := 0, 0, 0
	seen := map[string]bool{}
	for _, row := range ui.Rows {
		name := strings.TrimSpace(row["file"])
		if nonePath(name) || seen[strings.ToLower(name)] || models >= 60 {
			continue
		}
		seen[strings.ToLower(name)] = true
		model, err := i.model(&Profile{Path: name})
		if err != nil || model.Events == nil {
			continue
		}
		models++
		for _, b := range model.EventResources {
			if b.Kind == mdx.EventSplat || b.Kind == mdx.EventFootprint {
				splats++
				if b.HasWaterSplat {
					water++
					if b.WaterSplat.Rows != b.Splat.Rows || b.WaterSplat.Columns != b.Splat.Columns || b.WaterSplat.Scale <= 0 {
						t.Fatal("别名行应沿INIT图集", b.WaterSplat)
					}
				}
			}
		}
	}
	t.Logf("带EVTS模型%d：SPL/FPT绑定%d，其中有Water别名行%d", models, splats, water)
	if splats == 0 || water == 0 {
		t.Fatal("真实客户端SPL/FPT未解析到Water别名行")
	}
}
