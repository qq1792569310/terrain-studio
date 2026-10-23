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
	delete(ground.ByID, "T016")
	if err = i.prepareR2Resources(&Prepared{Terrain: seed.Terrain, Profiles: []Profile{profile}}, seed, ground, doodads, nil); err == nil {
		t.Fatal("只验证低4位可编辑项，完整17项冷规则却漏项")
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
	i.doc = resourceMap{`war3mapmisc.txt`: []byte("[TerrainCellRarity]\n17=99\n")}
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
