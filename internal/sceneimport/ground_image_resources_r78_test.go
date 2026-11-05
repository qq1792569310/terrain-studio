package sceneimport

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/units"
)

// 9×9 bshd掩码：解码行0在顶；红anchor在(4,6)，即底行起算(4,2)；另有一个非anchor不透明点。
func r78Mask() []byte {
	pixels := make([]byte, 9*9*4)
	for _, p := range [][3]int{{4, 6, 255}, {5, 6, 0}, {4, 5, 0}} {
		at := (p[1]*9 + p[0]) * 4
		pixels[at], pixels[at+3] = byte(p[2]), 255
	}
	return r2TGA(9, 9, pixels)
}

func TestR78SceneImportObjectShadowsAndUberSplat(t *testing.T) {
	files, game := r8FullColdFiles()
	values := []units.Placement{
		{TypeID: [4]byte{'h', 'f', 'o', 'o'}, X: 64, Y: 32, Scale: [3]float32{1, 1, 1}, Owner: 0, HitPoints: -1, CustomColor: -1},
		{TypeID: [4]byte{'h', 'h', 'o', 'u'}, X: 0, Y: 0, Scale: [3]float32{1, 1, 1}, Owner: 1, HitPoints: -1, CustomColor: -1},
		{TypeID: [4]byte{'r', 'a', 't', 'f'}, X: -100, Y: 40, Scale: [3]float32{1, 1, 1}, Owner: 15, HitPoints: -1, CustomColor: -1},
		{TypeID: [4]byte{'h', 'd', 'u', 'p'}, X: 128, Y: -128, Scale: [3]float32{1, 1, 1}, Owner: 2, HitPoints: -1, CustomColor: -1},
		{TypeID: [4]byte{'h', 'd', 'e', 'a'}, X: -128, Y: -128, Scale: [3]float32{1, 1, 1}, Owner: 3, HitPoints: 0, CustomColor: -1},
	}
	files[normalizedResource(units.FileName)] = r75SceneWire(values, false)
	game[`units\unitdata.slk`] = r2SLK([]string{"unitID", "movetp"}, []string{"hfoo", "foot"}, []string{"hhou", "_"}, []string{"hdup", "_"}, []string{"hdea", "foot"})
	game[`units\unitui.slk`] = r2SLK([]string{"unitUIID", "file", "uberSplat", "unitShadow", "buildingShadow", "shadowW", "shadowH", "shadowX", "shadowY"},
		[]string{"hfoo", "r75/unit.mdl", "_", "Shadow", "_", "140", "130", "50", "45"},
		[]string{"hhou", "r75/unit.mdl", "HSMA", "_", "ShadowHouse", "", "", "", ""},
		[]string{"hdup", "r75/unit.mdl", "_", "_", "ShadowNone", "", "", "", ""},
		[]string{"hdea", "r75/unit.mdl", "_", "Shadow", "_", "100", "100", "40", "40"})
	game[`units\unitbalance.slk`] = r2SLK([]string{"unitBalanceID", "isbldg"}, []string{"hfoo", "0"}, []string{"hhou", "1"}, []string{"hdup", "1"}, []string{"hdea", "0"})
	game[`splats\ubersplatdata.slk`] = r2SLK([]string{"Name", "Dir", "file", "BlendMode", "Scale", "MiddleR", "MiddleG", "MiddleB", "MiddleA"}, []string{"HSMA", "ReplaceableTextures/Splats", "HumanUberSplat", "1", "100", "255", "128", "0", "300"})
	game[`units\itemdata.slk`] = r2SLK([]string{"itemID", "file"}, []string{"ratf", "r75/item.mdl"})
	game[`ui\miscdata.txt`] = append(game[`ui\miscdata.txt`], []byte("[FogOfWar]\nShadowImageColor=170,0,0,0\n")...)
	game[`units\miscdata.txt`] = []byte("[Misc]\nItemShadowFile=Shadow\nItemShadowSize=120,110\nItemShadowOffset=50,45\n")
	game[`replaceabletextures\shadows\shadow.tga`] = r2TGA(2, 2, []byte{0, 0, 0, 0, 0, 0, 0, 191, 0, 0, 0, 191, 0, 0, 0, 0})
	game[`replaceabletextures\shadows\shadowhouse.tga`] = r78Mask()
	game[`replaceabletextures\splats\humanubersplat.tga`] = r2TGA(1, 1, []byte{200, 180, 160, 255})
	files[`r75\unit.mdl`] = []byte(r75SceneMesh)
	files[`r75\item.mdl`] = []byte(strings.Replace(r75SceneMesh, "ReplaceableId 1,", `Image "r75/item.tga",`, 1))
	files[`r75\item.tga`] = r2TGA(1, 1, []byte{255, 255, 255, 255})
	for color := 0; color < 4; color++ {
		files[fmtTeamColor(color)] = r2TGA(1, 1, []byte{byte(64 * color), 0, 0, 255})
	}
	mapPath, gameDir := filepath.Join(t.TempDir(), "r78.w3x"), t.TempDir()
	r8Archive(t, mapPath, files)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), game)
	doc, p, _ := r70SceneOpen(t, mapPath, gameDir)
	check := func(p *Prepared) {
		t.Helper()
		g := p.UnitItems.GroundImages
		if len(g) != 5 {
			t.Fatal("对象影子／ubersplat冷目录条数", len(g), g)
		}
		origin := [2]float32{p.Terrain.CenterX, p.Terrain.CenterY}
		if p.Cliffs != nil && p.Cliffs.State != nil {
			origin = [2]float32(p.Cliffs.State.Layout().Info().NativeOrigin)
		}
		shadowColor := [4]float32{0, 0, 0, 170.0 / 255}
		unit := g[0]
		if unit.Ordinal != 0 || unit.Source != GroundImageUnitShadow || unit.Name != `ReplaceableTextures\Shadows\Shadow` || unit.Size != ([2]float32{140, 130}) || unit.Offset != ([2]float32{50, 45}) || unit.Color != shadowColor || unit.Reason != "" {
			t.Fatal("单位影子没有取unitShadow＋shadowW/H/X/Y与type0前缀／全局色", unit)
		}
		house := g[1]
		if house.Ordinal != 1 || house.Source != GroundImageBuildingShadow || house.Anchor != ([2]int32{5, 3}) || house.Size != ([2]float32{11 * 32, 11 * 32}) || house.Reason != "" {
			t.Fatal("建筑影子没有沿bshd解码＋1px边", house)
		}
		var stamp [4]float32
		for n, c := range p.Scene.Shade.LUT[0][groundImageStampIndex] {
			stamp[n] = float32(c) / 255
		}
		if house.Color != stamp {
			t.Fatal("建筑影子色不是固定bshd单层shade色", house.Color, stamp)
		}
		mask := p.textureAsset(house.Texture)
		if len(mask.Levels) != 1 || mask.Levels[0].Width != 11 || mask.Levels[0].Height != 11 || mask.Sampling != render.SamplingExistingModel || mask.RepeatU || mask.RepeatV {
			t.Fatal("建筑掩码纹理", mask.Levels, mask.Sampling)
		}
		pixel := func(x, y int) []byte { return mask.Levels[0].Pixels[(y*11+x)*4 : (y*11+x)*4+4] }
		if a := pixel(5, 7); a[3] != 255 || a[0] != 255 || pixel(6, 7)[3] != 255 || pixel(5, 6)[3] != 255 || pixel(0, 0)[3] != 0 || pixel(10, 10)[3] != 0 || pixel(0, 0)[0] != 255 {
			t.Fatal("掩码texel／透明边布局", pixel(5, 7), pixel(0, 0))
		}
		splat := g[2]
		if splat.Ordinal != 1 || splat.Source != GroundImageUberSplat || splat.Name != `ReplaceableTextures\Splats\HumanUberSplat` || splat.Offset != ([2]float32{100, 100}) || splat.Size != ([2]float32{200, 200}) || !splat.Additive || splat.Color != ([4]float32{1, 128.0 / 255, 0, 1}) || splat.Reason != "" {
			t.Fatal("ubersplat没有按UberSplatData行静态政策", splat)
		}
		item := g[3]
		if item.Ordinal != 2 || item.Source != GroundImageItemShadow || item.Size != ([2]float32{120, 110}) || item.Offset != ([2]float32{50, 45}) || item.Texture != unit.Texture || item.Color != shadowColor || item.Reason != "" {
			t.Fatal("物品影子没有走[Misc]ItemShadow*", item)
		}
		missing := g[4]
		if missing.Ordinal != 3 || missing.Source != GroundImageBuildingShadow || !strings.Contains(missing.Reason, "明确缺失") {
			t.Fatal("缺失建筑影子贴图未具名", missing)
		}
		// HP0单位（ordinal4）按V3政策不留影子；未画项进Scene.Unsupported。
		images := p.Scene.GroundImages
		if len(images) != 4 {
			t.Fatal("场景贴地图条数", len(images))
		}
		want := []render.GroundImage{
			{Kind: render.GroundImageShadow, Owner: p.UnitItemObjects[0].ID, Texture: unit.Texture, Min: [2]float32{14, -13}, Size: unit.Size, Color: shadowColor},
			{Kind: render.GroundImageShadow, Owner: p.UnitItemObjects[1].ID, Texture: house.Texture, Size: house.Size, Color: stamp},
			{Kind: render.GroundImageSplat, Owner: p.UnitItemObjects[1].ID, Texture: splat.Texture, Min: [2]float32{-100, -100}, Size: splat.Size, Color: splat.Color, Additive: true},
			{Kind: render.GroundImageShadow, Owner: p.UnitItemObjects[2].ID, Texture: unit.Texture, Min: [2]float32{-150, -5}, Size: item.Size, Color: shadowColor},
		}
		for axis := 0; axis < 2; axis++ {
			texel := math.Trunc((0 - float64(origin[axis])) / 32)
			want[1].Min[axis] = float32(float64(origin[axis]) + (texel-float64(house.Anchor[axis]))*32)
		}
		for n := range want {
			if images[n] != want[n] {
				t.Fatal("场景贴地图矩形／归属", n, images[n], want[n])
			}
		}
		found := false
		for _, u := range p.Scene.Unsupported {
			found = found || u.Feature == "未画对象影子／ubersplat" && strings.Contains(u.Detail, "ordinal=3")
		}
		if !found {
			t.Fatal("未画影子没有进Unsupported说明")
		}
	}
	check(p)
	if err := doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err := doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	fresh, err := PrepareRecovery(context.Background(), doc, p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fresh.UnitItems.GroundImages, p.UnitItems.GroundImages) || !SameResources(p, fresh) {
		t.Fatal("暖恢复重读或改变影子目录")
	}
	check(fresh)
	_, cold, _ := r70SceneOpen(t, mapPath, gameDir)
	check(cold)
	if !sameUnitItems(cold.UnitItems, p.UnitItems) {
		t.Fatal("同源冷开影子目录不等")
	}
}

func (p *Prepared) textureAsset(key render.AssetKey) render.TextureAsset {
	for _, texture := range p.Scene.Textures {
		if texture.Key == key {
			return texture
		}
	}
	return render.TextureAsset{}
}

// 真实客户端只读核对：设TERRAIN_V3_R78_GAME_DIRECTORY为客户端目录时运行。
func TestR78SceneImportRealClientShadowRows(t *testing.T) {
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
	for n, v := range []units.Placement{{TypeID: [4]byte{'h', 'f', 'o', 'o'}, HitPoints: -1}, {TypeID: [4]byte{'h', 'h', 'o', 'u'}, HitPoints: -1}, {TypeID: [4]byte{'g', 'c', 'o', 'n'}, HitPoints: -1}} {
		kind := UnitItemUnit
		if n == 2 {
			kind = UnitItemGroundItem
		}
		g.resolve(uint32(n), UnitItemEntry{Kind: kind, Ready: true}, v)
	}
	if len(g.entries) != 4 {
		t.Fatal("真实hfoo／hhou／物品条数", g.entries)
	}
	for _, e := range g.entries {
		if e.Reason != "" {
			t.Fatal("真实资源未画", e)
		}
	}
	foot, house, splat, item := g.entries[0], g.entries[1], g.entries[2], g.entries[3]
	if foot.Size != ([2]float32{140, 140}) || foot.Offset != ([2]float32{50, 50}) || foot.Color != ([4]float32{0, 0, 0, 170.0 / 255}) {
		t.Fatal("hfoo影子行", foot)
	}
	if house.Source != GroundImageBuildingShadow || house.Size != ([2]float32{11 * 32, 11 * 32}) || house.Anchor != ([2]int32{5, 3}) {
		t.Fatal("ShadowHouse掩码", house)
	}
	if house.Color != ([4]float32{12.0 / 255, 12.0 / 255, 24.0 / 255, 130.0 / 255}) {
		t.Fatal("固定bshd单层色", house.Color)
	}
	if splat.Name != `ReplaceableTextures\Splats\HumanUberSplat` || splat.Size != ([2]float32{220, 220}) || splat.Additive || splat.Color != ([4]float32{1, 1, 1, 1}) {
		t.Fatal("HSMA行", splat)
	}
	if item.Size != ([2]float32{120, 120}) || item.Offset != ([2]float32{50, 50}) || item.Texture != foot.Texture {
		t.Fatal("ItemShadow行", item)
	}
}
