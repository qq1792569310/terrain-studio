package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/w3i"
)

func TestR2SceneImportObjectConsumesAuthoritativeRuntimeAngle(t *testing.T) {
	// raw=1的冷记录已由A解释为1度；C不能再按raw弧度，也不能二次转换RuntimeAngle。
	p := editdoc.Placement{Angle: 1, RuntimeAngle: math.Float32frombits(0x3c8efa36), Scale: [3]float32{1, 1, 1}}
	o := ObjectFor(p, Profile{DefinitionScale: 1})
	if math.Abs(float64(o.World[0])-.999847695) > 1e-6 || math.Abs(float64(o.World[2])-.017452406) > 1e-6 || p.Angle != 1 {
		t.Fatal("冷作者raw与运行角混用，或擅改了DOO作者角")
	}
	// 同一个作者raw经显式热旋转可得到1弧度，必须消费A给出的不同运行姿态。
	p.RuntimeAngle = 1
	o = ObjectFor(p, Profile{DefinitionScale: 1})
	if math.Abs(float64(o.World[0])-.540302306) > 1e-6 || math.Abs(float64(o.World[2])-.841470985) > 1e-6 {
		t.Fatal("热运行角被重新套冷兼容转换")
	}
}

func TestSceneImportDoodadDefinitionScaleUsesMetadataField(t *testing.T) {
	base, child, grand := [4]byte{'D', '0', '0', '0'}, [4]byte{'D', '0', '0', '1'}, [4]byte{'D', '0', '0', '2'}
	doodads, err := slk.Parse(r2SLK([]string{"ID", "file", "defScale"}, []string{"D000", "Tree.mdx", "2"}))
	if err != nil {
		t.Fatal(err)
	}
	if p := resolveProfile(base, 0, doodads, nil, nil, nil); p.Error != "" || p.Kind != "doodad" || p.DefinitionScale != 2 {
		t.Fatal("没有物编覆盖时未保留SLK定义比例", p)
	}
	ddes, dsca, bsca := [4]byte{'d', 'd', 'e', 's'}, [4]byte{'d', 's', 'c', 'a'}, [4]byte{'b', 's', 'c', 'a'}
	// 冻结DoodadMetaData的ddes→defScale是unreal；复用Build→Parse建立真实W3D父链索引。
	mods := r3ColorMods(t, []obj.Entry{
		{OldID: base, Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: ddes, Type: obj.ValueUnreal, Real: .5}, {FieldID: dsca, Type: obj.ValueReal, Real: 9}}},
		{OldID: base, NewID: child, Block: obj.CustomBlock, Mods: []obj.Modification{{FieldID: dsca, Type: obj.ValueReal, Real: 7}}},
		{OldID: child, NewID: grand, Block: obj.CustomBlock},
	}, true)
	profile := resolveProfile(grand, 0, doodads, nil, mods, nil)
	if profile.Error != "" || profile.Kind != "doodad" || profile.DefinitionScale != .5 {
		t.Fatal("自定义父链未继承ddes，或误把dsca当定义比例", profile)
	}
	onlyDsca := r3ColorMods(t, []obj.Entry{{OldID: base, Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: dsca, Type: obj.ValueReal, Real: 9}}}}, true)
	if p := resolveProfile(base, 0, doodads, nil, onlyDsca, nil); p.Error != "" || p.DefinitionScale != 2 {
		t.Fatal("dsca被保留为定义比例兼容别名", p)
	}
	placement := editdoc.Placement{TypeID: grand, Position: [3]float32{3, 5, 7}, Angle: 1, Scale: [3]float32{2, 3, 4}, Life: 255}
	before := placement
	object := ObjectFor(placement, profile)
	// 字面期望独立于World构造：定义0.5只乘一次，随后只作既有Y-up换轴。
	if object.Appearance.EffectiveScale != ([3]float32{1, 1.5, 2}) || object.World != ([16]float32{0: 1, 5: 2, 10: 1.5, 12: 3, 13: 7, 14: 5, 15: 1}) || placement != before {
		t.Fatal("定义比例重复相乘、轴转换错误或作者Placement被修改", object, placement)
	}
	destructibles, err := slk.Parse(r2SLK([]string{"ID", "file", "defScale"}, []string{"B000", "Destructible.mdx", "3"}))
	if err != nil {
		t.Fatal(err)
	}
	destructibleID := [4]byte{'B', '0', '0', '0'}
	// W3B仍按非leveled布局真实解析，ddes不能覆盖可破坏物的bsca。
	destructibleMods := r3ColorMods(t, []obj.Entry{{OldID: destructibleID, Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: bsca, Type: obj.ValueReal, Real: .75}, {FieldID: ddes, Type: obj.ValueUnreal, Real: .125}}}}, false)
	if p := resolveProfile(destructibleID, 0, nil, destructibles, nil, destructibleMods); p.Error != "" || p.Kind != "destructible" || p.DefinitionScale != .75 {
		t.Fatal("可破坏物bsca被错误改路由", p)
	}
}

func r2TGA(width, height int, rgba []byte) []byte {
	out := make([]byte, 18+width*height*4)
	out[2], out[16], out[17] = 2, 32, 0x28
	binary.LittleEndian.PutUint16(out[12:], uint16(width))
	binary.LittleEndian.PutUint16(out[14:], uint16(height))
	for n := 0; n < width*height; n++ {
		copy(out[18+n*4:], []byte{rgba[n*4+2], rgba[n*4+1], rgba[n*4], rgba[n*4+3]})
	}
	return out
}

func r2SLK(columns []string, rows ...[]string) []byte {
	var out strings.Builder
	out.WriteString("ID;PWXL;N;E\n")
	for y, row := range append([][]string{columns}, rows...) {
		for x, value := range row {
			fmt.Fprintf(&out, "C;X%d;Y%d;K%q\n", x+1, y+1, value)
		}
	}
	return []byte(out.String())
}

func r2W3I() []byte {
	var out bytes.Buffer
	write := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	write(int32(25))
	write([2]int32{1, 52240})
	out.Write([]byte{0, 0, 0, 0})
	write([8]float32{})
	write([4]int32{1, 2, 3, 4})
	write([2]int32{21, 17})
	write(uint32(0x400))
	out.WriteByte('Y')
	write(int32(-1))
	out.Write([]byte{0, 0, 0, 0})
	write(int32(0))
	out.Write([]byte{0, 0, 0, 0})
	write(int32(0))
	write([3]float32{0, 0, 0})
	out.Write(make([]byte, 4+4))
	out.WriteByte(0)
	out.WriteByte('Y')
	out.Write([]byte{255, 255, 255, 255})
	return out.Bytes()
}

func TestR2SceneImportFixedShadowUsesStrictAlphaAndOriginalAnchor(t *testing.T) {
	image := &blp.Image{Width: 3, Height: 2, Pix: []byte{
		0, 0, 0, 128, 9, 0, 0, 0, 0, 0, 0, 129,
		1, 0, 0, 255, 0, 0, 0, 0, 2, 0, 0, 0,
	}}
	mask, err := fixedShadowFromImage(image, strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	if mask.AnchorX != 1 || mask.AnchorY != 1 || !bytes.Equal(mask.Mask, []byte{0, 0, 255, 255, 0, 0}) {
		t.Fatal("anchor扫描、顶行正文或严格alpha>128不符")
	}
	other, _ := fixedShadowFromImage(image, strings.Repeat("b", 64))
	if other.Key == mask.Key {
		t.Fatal("来源正文身份未绑定影子Key")
	}
	image.Pix[0] = 1
	if mask.Mask[0] != 0 {
		t.Fatal("返回Mask借用了可变图像")
	}
	for _, bad := range []*blp.Image{nil, {Width: 0, Height: 1}, {Width: 2, Height: 2, Pix: make([]byte, 15)}} {
		if _, err := fixedShadowFromImage(bad, ""); err == nil {
			t.Fatal("损坏图像被发布")
		}
	}
}

func TestR2SceneImportFootprintFormatAndMapReadFailuresStayDistinct(t *testing.T) {
	rgba := []byte{3, 5, 7, 255}
	game := &resourceGame{files: resourceMap{`pathtextures\test.tga`: r2TGA(1, 1, rgba)}}
	i := &importer{ctx: context.Background(), doc: resourceMap{`pathtextures\test.blp`: []byte("另一格式不能抢先")}, game: game}
	image, err := i.footprint(`PathTextures\Test.BLP`)
	if err != nil || image == nil || !bytes.Equal(image.RGBA, rgba) || len(image.SourceSHA256) != 64 {
		t.Fatalf("原去扩展→TGA/BLP或RGBA不符：%v", err)
	}
	if len(i.sourceList()) != 1 || i.sourceList()[0].Source != "client/patch.mpq" {
		t.Fatal("资源优先级身份丢失")
	}
	for _, none := range []string{"", "_", "none", "None", "-"} {
		if image, err := i.footprint(none); err != nil || image != nil {
			t.Fatal("明确无图被猜成文件")
		}
	}
	i.doc = resourceMap{`pathtextures\test.tga`: []byte("损坏地图覆盖")}
	if _, err = i.footprint(`PathTextures\Test`); err == nil {
		t.Fatal("地图坏TGA退到客户端或BLP")
	}
	i.doc = fakeMap{err: errors.New("原包I/O失败")}
	if _, err = i.footprint(`PathTextures\Test`); err == nil {
		t.Fatal("真实坏读被降格缺失")
	}
}

func TestR2SceneImportBoundsUseOriginalBranchAndWaterUnits(t *testing.T) {
	terrain := editdoc.TerrainSeed{MainTileset: 'Y', Width: 25, Height: 25, CenterX: -1024, CenterY: -512}
	env := &w3i.Environment{Flags: 0x400, CameraBoundsComplements: [4]int32{1, 2, 3, 4}}
	want := [4][2]float32{{-896, -128}, {1792, -128}, {-896, 2048}, {1792, 2048}}
	if got, err := pathingBoundsFromEnvironment(terrain, env, [4]float32{90, 90, 90, 90}, [4]float32{}); err != nil || got != want {
		t.Fatalf("补边分支误用CameraMargins或错轴：%v %v", got, err)
	}
	env.Flags = 0
	env.CameraBounds = [4][2]float32{{10, 20}, {1000, 900}, {99, 98}, {97, 96}}
	want = [4][2]float32{{-118, -364}, {1256, -364}, {-118, 1412}, {1256, 1412}}
	if got, err := pathingBoundsFromEnvironment(terrain, env, [4]float32{1, 2, 3, 4}, [4]float32{}); err != nil || got != want {
		t.Fatalf("原相机min/max或边距不符：%v %v", got, err)
	}
	env.CameraBounds = [4][2]float32{}
	want = [4][2]float32{{-768, 256}, {1536, 256}, {-768, 1536}, {1536, 1536}}
	if got, err := pathingBoundsFromEnvironment(terrain, env, [4]float32{90, 90, 90, 90}, [4]float32{2, 4, 6, 8}); err != nil || got != want {
		t.Fatal("默认camera没有按真实UnpathableMargins消去CameraMargins", got, err)
	}
	env.CameraBounds[0][0] = float32(math.Inf(1))
	if _, err := pathingBoundsFromEnvironment(terrain, env, [4]float32{}, [4]float32{}); err == nil {
		t.Fatal("非法边界被发布")
	}
	files := resourceMap{`terrainart\water.slk`: r2SLK([]string{"ID", "height", "impassable"}, []string{"LSha", "1.25", "1"}), `ui\miscdata.txt`: []byte("[Water]\nDeepLevelPathing=64\n")}
	i := &importer{ctx: context.Background(), doc: resourceMap{}, game: &resourceGame{files: files}}
	water, err := i.pathingWater(terrain)
	if err != nil || !water.Present || water.Height != 160 || water.DeepLevelPathing != 64 || water.Special != 1 {
		t.Fatalf("Sha fallback或仅height×128不符：%+v %v", water, err)
	}
	files[`terrainart\water.slk`] = r2SLK([]string{"ID", "height", "impassable"}, []string{"YSha", "bad", "0"}, []string{"LSha", "1", "1"})
	if _, err = i.pathingWater(terrain); err == nil {
		t.Fatal("已存在坏主行被LSha掩盖")
	}
	// 走真实W3I读取入口，默认矩形也必须来自实际配置，缺键不得用0补齐。
	data := r2W3I()
	binary.LittleEndian.PutUint32(data[72:], 0)
	i.doc = resourceMap{`war3map.w3i`: data}
	files[`ui\miscdata.txt`] = []byte("[UnpathableMargins]\nLeft=2\nRight=4\nBottom=6\nTop=8\n")
	if got, err := i.pathingBounds(terrain); err != nil || got != want {
		t.Fatal("默认cold边界没读取真实UnpathableMargins", got, err)
	}
	files[`ui\miscdata.txt`] = []byte("[UnpathableMargins]\nLeft=2\nRight=4\nBottom=6\n")
	if _, err = i.pathingBounds(terrain); err == nil {
		t.Fatal("缺Top使用隐式0")
	}
}

func TestR2SceneImportColdRulesCoverFullPaletteAndNonDrawableShadows(t *testing.T) {
	i, game := ruleImporter()
	mapFiles := resourceMap{`war3map.w3i`: r2W3I()}
	i.doc = mapFiles
	game.files[`terrainart\water.slk`] = r2SLK([]string{"ID", "height", "impassable"}, []string{"YSha", ".5", "0"})
	game.files[`ui\miscdata.txt`] = append(game.files[`ui\miscdata.txt`], []byte("[Water]\nDeepLevelPathing=64\n")...)
	pixels := bytes.Repeat([]byte{0, 0, 0, 255}, 16)
	mapFiles[`pathtextures\alive.tga`] = r2TGA(4, 4, pixels)
	mapFiles[`pathtextures\dead.tga`] = r2TGA(4, 4, pixels)
	mapFiles[`pathtextures\special.tga`] = r2TGA(4, 4, pixels)
	mapFiles[`replaceabletextures\shadows\fixed.tga`] = r2TGA(4, 4, pixels)
	seed := ordinarySeed()
	seed.Terrain.MainTileset = 'Y'
	seed.Terrain.CenterX = -1024
	seed.Terrain.CenterY = -512
	ground := &slk.Table{ByID: map[string]map[string]string{}}
	for n := 0; n < 17; n++ {
		var id [4]byte
		copy(id[:], fmt.Sprintf("T%03d", n))
		seed.Terrain.GroundIDs = append(seed.Terrain.GroundIDs, id)
		ground.ByID[string(id[:])] = map[string]string{"buildable": "1", "walkable": "1", "flyable": "1"}
	}
	id, specialID := [4]byte{'B', '0', '0', '1'}, [4]byte{'C', 'l', 'i', 'f'}
	profile := Profile{TypeID: id, Kind: "destructible", PathingAlive: `PathTextures\Alive`, PathingDead: `PathTextures\Dead`, Pathing: "Alive|Dead", PathingKnown: true, WalkableKnown: true, Shadow: "Fixed", ShadowKnown: true, Error: "无有效主网格"}
	seed.Placements = []editdoc.Placement{{Handle: editdoc.Handle{Slot: 7, Generation: 3}, TypeID: id, Life: 255, Position: [3]float32{11, 22, 33}}}
	var special bytes.Buffer
	_ = binary.Write(&special, binary.LittleEndian, uint32(0))
	_ = binary.Write(&special, binary.LittleEndian, uint32(1))
	special.Write(specialID[:])
	_ = binary.Write(&special, binary.LittleEndian, uint32(9))
	_ = binary.Write(&special, binary.LittleEndian, int32(2))
	_ = binary.Write(&special, binary.LittleEndian, int32(3))
	dooBody, err := (&doo.File{Version: 8, SubVersion: 11, Entries: []doo.Entry{{TypeID: id, X: 11, Y: 22, Z: 33, Life: 255, ItemTable: -1}}, Special: special.Bytes()}).Build()
	if err != nil {
		t.Fatal(err)
	}
	mapFiles[doo.FileName] = dooBody
	doodads := &slk.Table{Columns: []string{"file", "pathtex", "shadow"}, ByID: map[string]map[string]string{"Clif": {"file": "Cliff.mdx", "pathtex": `PathTextures\Special.tga`, "shadow": "0"}}}
	p := &Prepared{Terrain: seed.Terrain, Profiles: []Profile{profile}}
	if err = i.prepareR2Resources(p, seed, ground, doodads, nil); err != nil {
		t.Fatal(err)
	}
	if len(p.PathingRules.Ground) != 17 || len(p.PathingRules.Placements) != 1 || len(p.PathingRules.TerrainDoodads) != 1 || p.PathingRules.ID == "" || p.PathingRules.Water.Height != 64 {
		t.Fatal("只准备可编辑子集或遗漏水/特殊terrain")
	}
	if p.PathingRules.TerrainDoodads[0].Variation != 9 || p.PathingRules.TerrainDoodads[0].X != 2 || p.PathingRules.TerrainDoodads[0].Y != 3 {
		t.Fatal("特殊DOO变体/格起点被改写")
	}
	if len(p.Scene.ShadowMasks) != 1 || p.Profiles[0].Editable || !p.Profiles[0].PathingPrepared || !p.Profiles[0].ShadowPrepared {
		t.Fatal("主mesh不可见导致真实贡献漏建或被错放行编辑")
	}
	placement := editdoc.Placement{Handle: editdoc.Handle{Slot: 7, Generation: 3}, TypeID: id, Life: 255, Position: [3]float32{11, 22, 33}}
	object, present := sceneObjectFor(placement, p.Profiles[0])
	if !present || !object.ShadowOnly || object.Asset != (render.AssetKey{}) || object.ShadowMask != (p.Scene.ShadowMasks[0].Key) || object.World[12] != 11 || object.World[13] != 33 || object.World[14] != 22 {
		t.Fatal("非drawable的活bshd未以同ID独立贡献")
	}
	placement.Life = 0
	if _, present = sceneObjectFor(placement, p.Profiles[0]); present {
		t.Fatal("死态谓词倒置，Life0仍有bshd")
	}
	// 仍保全原special身份；原getter已证none时可零贡献，不借空图掩盖未知路径。
	doodads.ByID["Clif"]["pathtex"] = "None"
	zero := &Prepared{Terrain: seed.Terrain, Profiles: []Profile{profile}}
	if err = i.prepareR2Resources(zero, seed, ground, doodads, nil); err != nil || len(zero.PathingRules.TerrainDoodads) != 1 || zero.PathingRules.TerrainDoodads[0].Image.Width != 0 {
		t.Fatal("known-none特殊terrain被丢行或猜图", err)
	}
	// a1aa741起无点引用或越出4位下标的未知地面行只作表头登记、不阻断；被点引用的行仍须有定义。
	delete(ground.ByID, "T016")
	skipped := &Prepared{Terrain: seed.Terrain, Profiles: []Profile{profile}}
	if err = i.prepareR2Resources(skipped, seed, ground, doodads, nil); err != nil || len(skipped.PathingRules.Ground) != 16 {
		t.Fatal("4位不可达的未知地面行阻断打开或被猜规则", err)
	}
	delete(ground.ByID, "T000")
	if err = i.prepareR2Resources(&Prepared{Terrain: seed.Terrain, Profiles: []Profile{profile}}, seed, ground, doodads, nil); err == nil {
		t.Fatal("被点引用的地面行缺定义仍放行")
	}
}

func TestR2SceneImportTypedFootprintAndWalkableDefinitionsFailClosed(t *testing.T) {
	id := [4]byte{'T', 'E', 'S', 'T'}
	base := &slk.Table{Columns: []string{"file", "pathtex", "pathtexdeath", "walkable", "shadow"}, ByID: map[string]map[string]string{"TEST": {"file": "Test.mdx", "pathtex": "Alive.tga", "pathtexdeath": "Dead.tga", "walkable": "1", "shadow": "none"}}}
	parse := func(mods ...obj.Modification) *obj.Table {
		t.Helper()
		data, err := (&obj.Table{Version: 2, Entries: []obj.Entry{{OldID: id, Block: obj.OriginalBlock, Mods: mods}}}).Build()
		if err != nil {
			t.Fatal(err)
		}
		result, err := obj.ParsePreservingTail(data, false)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	mods := parse(obj.Modification{FieldID: [4]byte{'b', 'p', 't', 'x'}, Type: obj.ValueString, String: "none"}, obj.Modification{FieldID: [4]byte{'b', 'p', 't', 'd'}, Type: obj.ValueString, String: "_"}, obj.Modification{FieldID: [4]byte{'b', 'w', 'a', 'l'}, Type: obj.ValueInt, Value: 0})
	p := resolveProfile(id, 0, nil, base, nil, mods)
	if !p.PathingKnown || !p.WalkableKnown || p.Walkable || !nonePath(p.PathingAlive) || !nonePath(p.PathingDead) {
		t.Fatal("真实typed覆盖未清除活/死图或walkable")
	}
	for _, mod := range []obj.Modification{{FieldID: [4]byte{'b', 'p', 't', 'x'}, Type: obj.ValueReal, Real: 0}, {FieldID: [4]byte{'b', 'p', 't', 'd'}, Type: obj.ValueInt, Value: 0}, {FieldID: [4]byte{'b', 'w', 'a', 'l'}, Type: obj.ValueString, String: "false"}} {
		bad := resolveProfile(id, 0, nil, base, nil, parse(mod))
		if bad.PathingKnown && bad.WalkableKnown {
			t.Fatal("非法getter类型被填成false/none")
		}
	}
	doodad := resolveProfile(id, 0, base, nil, nil, nil)
	if !doodad.WalkableKnown || doodad.Walkable {
		t.Fatal("destructible的walkable列被误套普通doodad")
	}
}

func TestR2SceneImportTextureWeightsAndPolicyDoNotWeakenOtherConsumers(t *testing.T) {
	i, game := ruleImporter()
	rules, err := i.brushRules()
	if err != nil {
		t.Fatal(err)
	}
	if rules.TextureWeights[0] != 1 || rules.TextureWeights[17] != 18 {
		t.Fatal("自动权重未从真实18键读取")
	}
	i.doc = resourceMap{`war3map.w3e`: r8RuleTerrain(), `war3mapmisc.txt`: []byte("[TerrainCellRarity]\n17=99\n")}
	override, err := i.brushRules()
	if err != nil || override.TextureWeights[17] != 99 || override.ID == rules.ID {
		t.Fatal("地图权重覆盖/身份未绑定")
	}
	game.files[`ui\worldeditdata.txt`] = []byte("[WorldEditMisc]\nSmoothBrushWeightsNormal=1,0\nSmoothBrushWeightsReverse=1,0\n[TerrainCellRarity]\n00=1\n")
	if _, err = i.brushRules(); err == nil {
		t.Fatal("缺17个权重用猜测默认补齐")
	}
	p := Profile{Ready: true, PathingKnown: true, Pathing: "alive", PathingPrepared: true, ShadowKnown: true, Shadow: "fixed", ShadowPrepared: true, ModelShadow: true}
	qualifyProfile(&p)
	if !p.Editable {
		t.Fatal("已准备的WPM/bshd及dshd静态裁决没有解除单独限制")
	}
	p.ConsumerReason = "未实现FilterMode=5"
	qualifyProfile(&p)
	if p.Editable {
		t.Fatal("材质警告随dshd门一并丢失")
	}
	prepared := &Prepared{}
	for n := 0; n < 17; n++ {
		var id [4]byte
		copy(id[:], fmt.Sprintf("T%03d", n))
		prepared.Terrain.GroundIDs = append(prepared.Terrain.GroundIDs, id)
	}
	prepared.Terrain.GroundIDs[5] = prepared.Terrain.GroundIDs[1]
	choices := prepared.GroundChoices()
	if len(choices) != 17 || choices[5].Editable || choices[16].Editable || !prepared.CanPaint(choices[1].ID) {
		t.Fatal("原palette被截断、重排或同ID选非首项")
	}
	choices[1].ID = [4]byte{}
	if prepared.Terrain.GroundIDs[1] == ([4]byte{}) {
		t.Fatal("GUI目录暴露原表可写别名")
	}
}

// 复现实际覆盖表的列号和BTtw行形态：声明X18/36/37，但行内可不写这些C记录。
func r2SparseDestructibleBytes(walkableLiteral string, present bool) []byte {
	data := "ID;PWXL;N;E\nB;X39;Y5;D0\n" +
		"C;X1;Y1;K\"DestructableID\"\nC;X5;K\"file\"\nC;X18;K\"walkable\"\n" +
		"C;X36;K\"pathTex\"\nC;X37;K\"pathTexDeath\"\nC;X39;K\"shadow\"\n" +
		"C;X1;Y5;K\"BTtw\"\nC;X5;K\"Tree.mdx\"\nC;X39;K\"None\"\n"
	if present {
		data += "C;X18;K" + walkableLiteral + "\n"
	}
	return []byte(data + "E\n")
}

func TestR2SceneImportWalkableSparseSLKCellsClassified(t *testing.T) {
	id := [4]byte{'B', 'T', 't', 'w'}
	cases := []struct {
		name, literal         string
		present, known, value bool
	}{
		{"省略单元", "", false, true, false},
		{"显式空串", `""`, true, true, false},
		{"显式空白", `"   "`, true, true, false},
		{"数值零", "0", true, true, false},
		{"字符串零", `"0"`, true, true, false},
		{"数值一", "1", true, true, true},
		{"负数非零", "-1", true, true, true},
		{"正号非零", "+2", true, true, true},
		{"最大int32", "2147483647", true, true, true},
		{"最小int32", "-2147483648", true, true, true},
		{"小数", "1.5", true, false, false},
		{"文字布尔", `"false"`, true, false, false},
		{"下划线", `"_"`, true, false, false},
		{"非数", `"NaN"`, true, false, false},
		{"十六进制", `"0x1"`, true, false, false},
		{"前缀数字", `"1tail"`, true, false, false},
		{"正溢出", "2147483648", true, false, false},
		{"负溢出", "-2147483649", true, false, false},
		{"无符号越界", "4294967295", true, false, false},
		{"指数", "1e0", true, false, false},
	}
	accepted, rejected := 0, 0
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			table, err := slk.Parse(r2SparseDestructibleBytes(test.literal, test.present))
			if err != nil {
				t.Fatal(err)
			}
			_, cellPresent := table.Row("BTtw")["walkable"]
			if cellPresent != test.present || !tableHasColumn(table, "walkable") {
				t.Fatal("夹具没有保留声明列与省略单元的区别")
			}
			p := resolveProfile(id, 6, nil, table, nil, nil)
			if p.Kind != "destructible" || p.WalkableKnown != test.known || p.Walkable != test.value || (p.WalkableReason == "") != test.known {
				t.Fatalf("稀疏/显式空/合法数值/非法非空分类不符：%+v", p)
			}
			if !p.PathingKnown || !nonePath(p.PathingAlive) || !nonePath(p.PathingDead) {
				t.Fatal("walkable修复改变了既有声明路径列的空值解释")
			}
			if test.known {
				accepted++
			} else {
				rejected++
				if !strings.Contains(p.WalkableReason, "非空单元") {
					t.Fatal("坏非空值没有独立诊断")
				}
			}
		})
	}
	if accepted != 10 || rejected != 10 {
		t.Fatal("20种真实SLK单元分类未完整执行", accepted, rejected)
	}
}

func TestR2SceneImportWalkableTypedOverridesRemainStrict(t *testing.T) {
	id, customID := [4]byte{'B', 'T', 't', 'w'}, [4]byte{'B', '0', '0', '1'}
	field := [4]byte{'b', 'w', 'a', 'l'}
	parse := func(entries ...obj.Entry) *obj.Table {
		t.Helper()
		body, err := (&obj.Table{Version: 2, Entries: entries}).Build()
		if err != nil {
			t.Fatal(err)
		}
		mods, err := obj.ParsePreservingTail(body, false)
		if err != nil {
			t.Fatal(err)
		}
		return mods
	}
	base, err := slk.Parse(r2SparseDestructibleBytes(`"bad"`, true))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		mod   obj.Modification
		known bool
		value bool
	}{
		{"整数零", obj.Modification{Type: obj.ValueInt}, true, false},
		{"整数一", obj.Modification{Type: obj.ValueInt, Value: 1}, true, true},
		{"整数负值", obj.Modification{Type: obj.ValueInt, Value: -1}, true, true},
		{"字符串数字", obj.Modification{Type: obj.ValueString, String: "0"}, false, false},
		{"字符串空", obj.Modification{Type: obj.ValueString}, false, false},
		{"real零", obj.Modification{Type: obj.ValueReal}, false, false},
		{"unreal零", obj.Modification{Type: obj.ValueUnreal}, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.mod.FieldID = field
			mods := parse(obj.Entry{OldID: id, Block: obj.OriginalBlock, Mods: []obj.Modification{test.mod}})
			if _, ok := mods.Find(id); !ok {
				t.Fatal("W3B夹具没有经过生产解析索引")
			}
			p := resolveProfile(id, 6, nil, base, nil, mods)
			if p.WalkableKnown != test.known || p.Walkable != test.value || (p.WalkableReason == "") != test.known {
				t.Fatalf("typed覆盖被坏基值挡住或被零默认吞掉：%+v", p)
			}
		})
	}
	parent := obj.Entry{OldID: id, Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: field, Type: obj.ValueInt, Value: 1}}}
	child := obj.Entry{OldID: id, NewID: customID, Block: obj.CustomBlock}
	if p := resolveProfile(customID, 0, nil, base, nil, parse(parent, child)); !p.WalkableKnown || !p.Walkable {
		t.Fatal("合法祖先整数覆盖没有优先于SLK坏值")
	}
	child.Mods = []obj.Modification{{FieldID: field, Type: obj.ValueString, String: "0"}}
	if p := resolveProfile(customID, 0, nil, base, nil, parse(parent, child)); p.WalkableKnown || !strings.Contains(p.WalkableReason, "bwal覆盖类型") {
		t.Fatal("非法子项类型退到了祖先整数或稀疏默认")
	}
	child.Mods[0] = obj.Modification{FieldID: field, Type: obj.ValueInt}
	if p := resolveProfile(customID, 0, nil, base, nil, parse(parent, child)); !p.WalkableKnown || p.Walkable {
		t.Fatal("子项显式零没有覆盖祖先非零")
	}
	missingColumn, err := slk.Parse(bytes.Replace(r2SparseDestructibleBytes("", false), []byte(`K"walkable"`), []byte(`K"other"`), 1))
	if err != nil {
		t.Fatal(err)
	}
	if p := resolveProfile(id, 0, nil, missingColumn, nil, parse(parent)); !p.WalkableKnown || !p.Walkable || p.WalkableReason != "" {
		t.Fatal("合法显式bwal没有独立提供原基表缺列的值")
	}
}

func TestR2SceneImportWalkableMissingDefinitionsStayDistinct(t *testing.T) {
	id := [4]byte{'B', 'T', 't', 'w'}
	table, err := slk.Parse(r2SparseDestructibleBytes("", false))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = destructibleWalkable(table, nil); err == nil || !strings.Contains(err.Error(), "定义行") {
		t.Fatal("缺行与省略单元混为零默认")
	}
	missingColumn, err := slk.Parse(bytes.Replace(r2SparseDestructibleBytes("", false), []byte(`K"walkable"`), []byte(`K"other"`), 1))
	if err != nil {
		t.Fatal(err)
	}
	p := resolveProfile(id, 6, nil, missingColumn, nil, nil)
	if p.WalkableKnown || !strings.Contains(p.WalkableReason, "未声明walkable列") {
		t.Fatal("缺列与已声明的省略单元混为一类")
	}
	// 通用地表/水整数仍须真实单元，不能顺手扩散此bool字段的兼容规则。
	for _, key := range []string{"buildable", "walkable", "flyable", "impassable"} {
		for _, row := range []map[string]string{nil, {}, {key: ""}, {key: "bad"}} {
			if _, err = strictSLKInt(row, key); err == nil {
				t.Fatal("字段窄默认泄漏到其他必需定义", key)
			}
		}
	}
	// 冷资源门报告具体缺列；未ready的profile不能进入已完成派生规则。
	i, _ := ruleImporter()
	prepared := &Prepared{Profiles: []Profile{p}}
	if err = i.prepareR2Resources(prepared, ordinarySeed(), nil, nil, nil); err == nil || !strings.Contains(err.Error(), "BTtw/6") || !strings.Contains(err.Error(), "未声明walkable列") || prepared.Profiles[0].PathingPrepared {
		t.Fatal("冷资源门丢失缺列身份或发布了未知输入", err)
	}
}

func TestR2SceneImportSparseMapDefinitionsDoNotMergeClientTable(t *testing.T) {
	i, game := ruleImporter()
	const name = `units\destructabledata.slk`
	mapFiles := resourceMap{name: r2SparseDestructibleBytes("", false), `war3map.w3i`: r2W3I()}
	i.doc = mapFiles
	// 同名客户端表刻意有不同非空值；地图已有覆盖绝不能按缺单元进行merge/fallback。
	game.files[name] = r2SLK([]string{"ID", "file", "walkable", "pathTex", "pathTexDeath", "shadow"}, []string{"BTtw", "Other.mdx", "1", "MissingAlive.tga", "MissingDead.tga", "None"})
	game.files[`terrainart\water.slk`] = r2SLK([]string{"ID", "height", "impassable"}, []string{"YSha", "-.7", "0"})
	game.files[`ui\miscdata.txt`] = append(game.files[`ui\miscdata.txt`], []byte("[Water]\nDeepLevelPathing=64\n")...)
	table, err := i.table(name)
	if err != nil || game.reads != 0 {
		t.Fatal("已有地图表读取时访问了客户端补列", err)
	}
	profile := resolveProfile([4]byte{'B', 'T', 't', 'w'}, 6, nil, table, nil, nil)
	if !profile.WalkableKnown || profile.Walkable || profile.Path != "Tree.mdx" || profile.PathingAlive != "" || profile.PathingDead != "" {
		t.Fatal("稀疏原行被客户端不同定义替换", profile)
	}
	seed := ordinarySeed()
	seed.Terrain.MainTileset = 'Y'
	prepared := &Prepared{Profiles: []Profile{profile}}
	if err = i.prepareR2Resources(prepared, seed, nil, nil, nil); err != nil {
		t.Fatal("真实稀疏形态仍卡在完整寻路冷门", err)
	}
	if len(prepared.PathingRules.Placements) != 1 || prepared.PathingRules.Placements[0].Walkable || prepared.PathingRules.Placements[0].Alive != nil || prepared.PathingRules.Placements[0].Dead != nil || !prepared.Profiles[0].PathingPrepared {
		t.Fatal("省略值没有按本次窄规则形成零walkable/无图的冷规则")
	}
	for _, source := range i.sourceList() {
		if source.Path == name && source.Source != "map" {
			t.Fatal("真实来源丢失或伪造了base-table merge")
		}
	}
	game.reads = 0
	mapFiles[name] = []byte("损坏地图SLK")
	if _, err = i.table(name); err == nil || game.reads != 0 {
		t.Fatal("地图坏表被当缺单元并退回客户端")
	}
}
