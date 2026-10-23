package sceneimport

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
)

type resourceMap map[string][]byte

func (m resourceMap) ReadOriginalMember(name string) ([]byte, error) {
	data, ok := m[strings.ToLower(strings.ReplaceAll(name, "/", `\`))]
	if !ok {
		return nil, editdoc.ErrMemberNotFound
	}
	return append([]byte(nil), data...), nil
}

type resourceGame struct {
	files resourceMap
	bad   error
	reads int
}

func (g *resourceGame) Has(name string) bool {
	_, ok := g.files[strings.ToLower(strings.ReplaceAll(name, "/", `\`))]
	return ok
}
func (g *resourceGame) Read(name string) ([]byte, error) {
	data, _, err := g.ReadSource(name)
	return data, err
}
func (g *resourceGame) ReadSource(name string) ([]byte, string, error) {
	g.reads++
	if g.bad != nil {
		return nil, "client/patch.mpq", g.bad
	}
	data, err := g.files.ReadOriginalMember(name)
	return data, "client/patch.mpq", err
}
func ruleImporter() (*importer, *resourceGame) {
	editor := "[WorldEditMisc]\nSmoothBrushWeightsNormal=0.7,0.3\nSmoothBrushWeightsReverse=1,0.1\n[TerrainCellRarity]\n"
	for n := 0; n < 18; n++ {
		editor += fmt.Sprintf("%02d=%d\n", n, n+1)
	}
	game := &resourceGame{files: resourceMap{`terrainart\terrain.slk`: r2SLK([]string{"ID", "blightPri"}, []string{"Ldrt", "2"}), `ui\miscdata.txt`: []byte("[Terrain]\nMinHeight=-144\nMaxHeight=1234\nMaxSlope=47\n"), `ui\worldeditdata.txt`: []byte(editor)}}
	return &importer{ctx: context.Background(), doc: resourceMap{"war3map.w3e": r8RuleTerrain()}, game: game}, game
}
func TestSceneImportBrushRulesUseActualBodiesAndIdentity(t *testing.T) {
	i, g := ruleImporter()
	rules, err := i.brushRules()
	if err != nil {
		t.Fatal(err)
	}
	if rules.MinHeight != -144 || rules.MaxHeight != 1234 || rules.MaxSlope != 47 || rules.SmoothNormal != [2]float32{.7, .3} || rules.ID == "" {
		t.Fatal("采用了样本硬编码而非实际资源")
	}
	i.doc = resourceMap{"war3map.w3e": r8RuleTerrain(), "war3mapmisc.txt": []byte("[Terrain]\nMinHeight=-200\n")}
	changed, err := i.brushRules()
	if err != nil || changed.MinHeight != -200 || changed.ID == rules.ID {
		t.Fatal("地图逐键覆盖或来源身份丢失")
	}
	g.files[`ui\worldeditdata.txt`] = []byte("[WorldEditMisc]\nSmoothBrushWeightsNormal=0.7\n")
	if _, err = i.brushRules(); err == nil {
		t.Fatal("缺元素采用了猜测默认")
	}
	if _, err = parseINI([]byte("[Terrain]\nMaxHeight=1\nMAXHEIGHT=2\n")); err == nil {
		t.Fatal("冲突配置被静默最后值覆盖")
	}
	if _, err = parseINI([]byte("[Terrain]\nMaxHeight=1\nMAXHEIGHT=1\n")); err != nil {
		t.Fatal("等值重复被错误拒绝")
	}
}
func TestSceneImportRulesBadMapDoesNotReadClientFallback(t *testing.T) {
	i, g := ruleImporter()
	i.doc = fakeMap{err: errors.New("地图配置损坏")}
	if _, err := i.brushRules(); err == nil || g.reads != 0 {
		t.Fatal("坏地图覆盖回退到客户端")
	}
	i.doc = resourceMap{}
	g.bad = errors.New("同代客户端坏读")
	if _, err := i.brushRules(); err == nil {
		t.Fatal("客户端坏读变成可用配置")
	}
}
func TestSceneImportNativeGroundSelectionAndSamplerIdentity(t *testing.T) {
	p := render.DefaultGroundProfile()
	levels := []rendering.TextureMipRGBA{{Width: 1024, Height: 512}, {Width: 512, Height: 256}, {Width: 256, Height: 128}}
	selected, err := selectGroundMip(levels, p)
	if err != nil || selected != 1 {
		t.Fatal("Quality2没有先capsFold")
	}
	p.TextureQuality = 0
	if selected, err = selectGroundMip(levels, p); err != nil || selected != 2 {
		t.Fatal("Quality0相对原级不符")
	}
	p.TextureQuality = 1
	if selected, err = selectGroundMip(levels, p); err != nil || selected != 1 {
		t.Fatal("Quality1被误当更低一级")
	}
	p = render.DefaultGroundProfile()
	if _, err = selectGroundMip(levels[:1], p); err == nil {
		t.Fatal("需要的原级不存在却伪降级")
	}
	one := []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}}}
	k := nativeGroundIdentity(one, 2, p)
	if nativeGroundIdentity(one, 3, p) == k {
		t.Fatal("原作者级没有纳入键")
	}
	p.UVQualityCache = 1
	if nativeGroundIdentity(one, 2, p) == k {
		t.Fatal("采样profile未纳入键")
	}
	if textureIdentity(one, 0) == k {
		t.Fatal("普通模型与原生地表sampler身份混用")
	}
}

func TestSceneImportNativeGroundTGAUsesOriginalSizeAndFormatOrder(t *testing.T) {
	// 实际Western形状：1024×512，故意大于BLP配置512；原TGA不能被折半或人为拒绝。
	data := make([]byte, 18+1024*512*4)
	data[2], data[16], data[17] = 2, 32, 0x28
	binary.LittleEndian.PutUint16(data[12:], 1024)
	binary.LittleEndian.PutUint16(data[14:], 512)
	for p := 18; p < len(data); p += 4 {
		data[p], data[p+1], data[p+2], data[p+3] = 3, 5, 7, 255
	}
	game := &resourceGame{files: resourceMap{`terrainart\terrain.slk`: r2SLK([]string{"ID", "blightPri"}, []string{"Ldrt", "2"}), `terrain\test.tga`: data}}
	i := &importer{ctx: context.Background(), doc: resourceMap{`terrain\test.blp`: []byte("坏BLP不应抢过客户端真实TGA")}, game: game, textures: map[render.AssetKey]render.TextureAsset{}}
	profile := render.DefaultGroundProfile()
	key, mip, err := i.groundTexture(`Terrain\Test.BLP`, profile)
	if err != nil {
		t.Fatal(err)
	}
	asset := i.textures[key]
	if mip != 0 || len(asset.Levels) != 1 || asset.Levels[0].Width != 1024 || asset.Levels[0].Height != 512 || asset.Sampling != render.SamplingNativeGroundSingleLevel || asset.RepeatU || asset.RepeatV {
		t.Fatal("TGA误套BLP fold、生成低级或sampler")
	}
	if got := asset.Levels[0].Pixels[:4]; got[0] != 7 || got[1] != 5 || got[2] != 3 || got[3] != 255 {
		t.Fatal("原TGA像素被猜测缩放或改通道")
	}
	for _, source := range i.sourceList() {
		if strings.HasSuffix(source.Path, ".blp") {
			t.Fatal("格式优先级被地图优先级吞掉")
		}
	}
	for _, quality := range []uint8{0, 1} {
		profile.TextureQuality = quality
		if _, _, err = i.groundTexture(`terrain\test`, profile); err == nil {
			t.Fatal("未闭合的TGA低级或颜色域被偷偷开放")
		}
	}
	broken := &importer{ctx: context.Background(), doc: fakeMap{err: errors.New("地图TGA读取失败")}, game: game, textures: map[render.AssetKey]render.TextureAsset{}}
	if _, _, err = broken.groundTexture(`terrain\test`, render.DefaultGroundProfile()); err == nil {
		t.Fatal("地图坏读被客户端或另一格式隐藏")
	}
}
func TestSceneImportFogLUTHasNativeEndpointsAndQuantization(t *testing.T) {
	p := ini{"fogofwar": {}}
	for _, key := range []string{"foggedterrain", "foggedboundaryterrain", "foggedobject", "foggedboundaryobject"} {
		p["fogofwar"][key] = "128,80,60,40"
	}
	for _, key := range []string{"boundaryterrain", "boundaryobject"} {
		p["fogofwar"][key] = "200,10,20,30"
	}
	for _, key := range []string{"darkmaskedterrain", "darkmaskedobject"} {
		p["fogofwar"][key] = "255,3,4,5"
	}
	for _, key := range []string{"blackmaskedterrain", "blackmaskedobject"} {
		p["fogofwar"][key] = "255,0,0,0"
	}
	lut, err := shadeLUT(p, true)
	if err != nil {
		t.Fatal(err)
	}
	if lut[0][0] != [4]byte{} || lut[2][0] != [4]byte{255, 255, 255, 255} || lut[1][0] != [4]byte{10, 20, 30, 200} || lut[3][0] != lut[1][0] {
		t.Fatal("terrain/object或边界行0混淆")
	}
	if lut[0][128] != [4]byte{80, 60, 40, 128} || lut[0][255] != [4]byte{3, 4, 5, 255} || lut[0][64] != [4]byte{40, 30, 20, 64} {
		t.Fatal("128/127分段整数或ARGB转换不符")
	}
	black, err := shadeLUT(p, false)
	if err != nil || black[0][255] != [4]byte{0, 0, 0, 255} {
		t.Fatal("地图dark/black开关未实际选择")
	}
	p["fogofwar"]["foggedobject"] = "1,2,3"
	if _, err = shadeLUT(p, true); err == nil {
		t.Fatal("坏端点被默认白色覆盖")
	}
}
func TestSceneImportFixedDNCKeepsTwoDomainsAndRealColorRules(t *testing.T) {
	model := &mdx.Model{Sequences: []mdx.Sequence{{Name: "Stand", Start: 333, End: 60333}}, Nodes: []mdx.Node{{ObjectID: 0, ParentID: -1}}, Lights: []mdx.Light{{NodeIndex: 0, Type: 1, Color: [3]float32{1, .5, .25}, Intensity: 2, AmbientColor: [3]float32{.2, .4, .6}, AmbientIntensity: 1}}}
	// 原标量路径有numerator==day直取1秒的明确分支，不用Go通用除法猜近似倒数的末位。
	pose, err := model.FixedDNCPose(12, 2, 24)
	if err != nil || pose.Frame != 1333 || pose.Elapsed != 0 {
		t.Fatalf("固定日时错误或推进了global：%+v %v", pose, err)
	}
	state, err := sampleDNC(model, 12, 60, 24)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Directional) != 1 || state.Directional[0].Direction != [3]float32{0, -1, 0} {
		t.Fatalf("DNC传播方向/换轴错误：%+v", state)
	}
	if state.Directional[0].Diffuse[0] != 2 || math.Abs(float64(state.Directional[0].Diffuse[1]-float32(254.0/255.0))) > 1e-6 {
		t.Fatal("静态LIGHT字节量化/强度错误")
	}
	if _, err = model.FixedDNCPose(12, 60, 0); err == nil {
		t.Fatal("零分母被猜测默认")
	}
	model.Lights[0].Type = 0
	if _, err = sampleDNC(model, 12, 60, 24); err == nil {
		t.Fatal("局部点灯冒方向光支持")
	}
}

func ordinarySeed() editdoc.SceneSeed {
	t := editdoc.TerrainSeed{Version: 11, Width: 25, Height: 25, Points: make([]byte, 25*25*7)}
	for n := 0; n < 25*25; n++ {
		binary.LittleEndian.PutUint16(t.Points[n*7:], 8192)
		t.Points[n*7+6] = 2
	}
	return editdoc.SceneSeed{DocID: "doc", Revision: 1, Terrain: t}
}
func TestSceneImportPolicyHolderAndPartialCoverageAreHonest(t *testing.T) {
	h := &PolicyHolder{}
	if !errors.Is(h.Terrain(editdoc.TerrainIntent{}), editdoc.ErrUnsupported) {
		t.Fatal("未ready没有关闭写入")
	}
	i, _ := ruleImporter()
	seed := ordinarySeed()
	seed.Terrain.Points[(12*25+12)*7+4] = 0x40
	profile := Profile{TypeID: [4]byte{'A', 'B', 'C', 'D'}, Ready: true, PathingKnown: true, ShadowKnown: true}
	qualifyProfile(&profile)
	m, err := i.newCapabilityManifest(seed, []Profile{profile})
	if err != nil {
		t.Fatal(err)
	}
	stats := m.Stats()
	if stats.SupportedCells <= 0 || stats.SupportedCells >= stats.TotalCells || stats.EditableProfiles != 1 {
		t.Fatal("没有可用域或把未支持域算支持")
	}
	if err = h.Publish(m); err != nil {
		t.Fatal(err)
	}
	if h.Publish(m) == nil {
		t.Fatal("同Doc能力被重新发布")
	}
	if h.Terrain(editdoc.TerrainIntent{}) != nil {
		t.Fatal("Begin ready探测被当实际编辑")
	}
	stats.Rejected["mutation"] = 99
	if m.Stats().Rejected["mutation"] != 0 {
		t.Fatal("统计暴露了内部map")
	}
	point := editdoc.TerrainPointChange{X: 2, Y: 2}
	if err = r8CheckTerrainWith(t, seed, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}, DirtyChunks: []editdoc.DirtyChunk{{X: 0, Y: 0, Mask: editdoc.DirtyGeometry}}}, h.Terrain); err != nil {
		t.Fatal("干净完整halo被拒", err)
	}
	point.X, point.Y = 10, 12
	if err = r8CheckTerrainWith(t, seed, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{point}}, h.Terrain); err == nil {
		t.Fatal("松弛/法线外圈跨水域被漏检")
	}
	if err = r8CheckTerrainWith(t, seed, editdoc.TerrainIntent{DirtyChunks: []editdoc.DirtyChunk{{X: 0, Y: 0, Mask: editdoc.DirtyWater}}}, h.Terrain); err == nil || !strings.Contains(err.Error(), "未知派生域") {
		t.Fatal("未知域被客户端mask放过")
	}
}
func TestSceneImportPlacementEligibilityDoesNotTreatUnknownAsNone(t *testing.T) {
	p := Profile{TypeID: [4]byte{'A', 'B', 'C', 'D'}, Ready: true, PathingKnown: true, ShadowKnown: true}
	qualifyProfile(&p)
	if !p.Editable {
		t.Fatal("明确none普通资源不可编辑")
	}
	for _, change := range []func(*Profile){func(v *Profile) { v.PathingKnown = false }, func(v *Profile) { v.Pathing = "Path.tga" }, func(v *Profile) { v.ShadowKnown = false }, func(v *Profile) { v.Shadow = "ShadowTree" }, func(v *Profile) { v.ConsumerReason = "PRE2" }} {
		bad := p
		change(&bad)
		qualifyProfile(&bad)
		if bad.Editable || bad.EditReason == "" {
			t.Fatal("未知/派生consumer被冒none")
		}
	}
	i, _ := ruleImporter()
	m, err := i.newCapabilityManifest(ordinarySeed(), []Profile{p})
	if err != nil {
		t.Fatal(err)
	}
	object := editdoc.Placement{TypeID: p.TypeID, Life: 255}
	if m.CheckPlacement(editdoc.PlacementIntent{After: object, AfterPresent: true}) != nil {
		t.Fatal("合格新对象未通过同一policy")
	}
	unknown := object
	unknown.TypeID[0] = 'Z'
	if m.CheckPlacement(editdoc.PlacementIntent{Before: unknown, BeforePresent: true}) == nil {
		t.Fatal("Undo/Remove旧对象绕过同一policy")
	}
	row := map[string]string{"file": "Plain.mdx", "pathtex": "", "shadow": ""}
	table := &slk.Table{Columns: []string{"file", "pathtex", "shadow"}, ByID: map[string]map[string]string{"TEST": row}}
	missingDeath := resolveProfile([4]byte{'T', 'E', 'S', 'T'}, 0, nil, table, nil, nil)
	if missingDeath.PathingKnown {
		t.Fatal("可破坏物缺死态寻路列却冒明确none")
	}
	table.Columns = append(table.Columns, "pathtexdeath")
	row["pathtexdeath"] = "DeathFootprint.tga"
	withDeath := resolveProfile([4]byte{'T', 'E', 'S', 'T'}, 0, nil, table, nil, nil)
	if !withDeath.PathingKnown || nonePath(withDeath.Pathing) {
		t.Fatal("死态footprint被只看活态的资格吞掉")
	}
}

func TestSceneImportShadowPolicyBoundsUseActualBitmapAnchor(t *testing.T) {
	// 独立TGA32顶行优先；两个alpha0红marker，按底到顶扫描最后上行marker胜。
	data := make([]byte, 18+2*3*4)
	data[2] = 2
	binary.LittleEndian.PutUint16(data[12:], 2)
	binary.LittleEndian.PutUint16(data[14:], 3)
	data[16] = 32
	data[17] = 0x28
	data[18+2] = 255
	data[18+(2*2+1)*4+2] = 255
	i := &importer{ctx: context.Background(), doc: resourceMap{`replaceabletextures\shadows\test.tga`: data}, game: &resourceGame{files: resourceMap{}}}
	bounds, err := i.shadowInfluence("Test", [3]float32{256, 384, 0}, editdoc.TerrainSeed{Width: 25, Height: 25})
	if err != nil || bounds != [4]int{0, 0, 4, 5} {
		t.Fatalf("marker被alpha抹掉、方向或平滑halo错误：%v %v", bounds, err)
	}
	if len(i.sourceList()) != 1 || i.sourceList()[0].Source != "map" {
		t.Fatal("影子范围没有绑定实际资源正文")
	}
	seed := ordinarySeed()
	seed.Terrain.Points[(4*25+4)*7+4] = 0x20
	m, err := i.newCapabilityManifest(seed, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r8CheckTerrain(t, seed, m, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: 4, Y: 4}}}) == nil {
		t.Fatal("荒芜域要等renderer才拒绝，作者会提前成功")
	}
}

func TestSceneImportDoodadShadowBooleanIsNotBitmapPath(t *testing.T) {
	id := [4]byte{'T', 'E', 'S', 'T'}
	parseMods := func(leveled bool, field [4]byte, modification obj.Modification) *obj.Table {
		t.Helper()
		// 生产入口解析后才使用Find；直接手造Table只有Entries，没有查询索引。
		modification.FieldID = field
		data, err := (&obj.Table{Version: 2, Leveled: leveled, Entries: []obj.Entry{{OldID: id, Block: obj.OriginalBlock, Mods: []obj.Modification{modification}}}}).Build()
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := obj.ParsePreservingTail(data, leveled)
		if err != nil {
			t.Fatal(err)
		}
		if entry, ok := parsed.Find(id); !ok || len(entry.Mods) != 1 || entry.Mods[0].FieldID != field {
			t.Fatal("物编夹具未经过生产解析/索引链，覆盖字段不可达")
		}
		return parsed
	}
	dshd, bshd := [4]byte{'d', 's', 'h', 'd'}, [4]byte{'b', 's', 'h', 'd'}
	row := map[string]string{"file": "Plain.mdx", "pathtex": "none", "shadow": "1"}
	table := &slk.Table{Columns: []string{"file", "pathtex", "shadow"}, ByID: map[string]map[string]string{"TEST": row}}
	p := resolveProfile(id, 0, table, nil, nil, nil)
	if p.Kind != "doodad" || !p.ShadowKnown || !p.ModelShadow || p.Shadow != "" {
		t.Fatal("布尔1仍被当bshd文件名或被抹掉")
	}
	p.Ready = true
	qualifyProfile(&p)
	if !p.Editable {
		t.Fatal("仅dshd显式bake资格仍被冒成对象自动编辑消费者")
	}
	seed := ordinarySeed()
	seed.Placements = []editdoc.Placement{{TypeID: id, Life: 255, Position: [3]float32{256, 384, 0}}}
	i, _ := ruleImporter()
	manifest, err := i.newCapabilityManifest(seed, []Profile{p})
	if err != nil {
		t.Fatal(err)
	}
	if stats := manifest.Stats(); stats.SupportedCells != stats.TotalCells {
		t.Fatal("显式烘焙caster布尔又被冒成高度全图阻断")
	}
	if r8CheckTerrain(t, seed, manifest, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: 2, Y: 2}}, DirtyChunks: []editdoc.DirtyChunk{{Mask: editdoc.DirtyGeometry}}}) != nil {
		t.Fatal("已知SavedSHD接收面高度更新被错误拒绝")
	}
	if manifest.CheckPlacement(editdoc.PlacementIntent{Before: seed.Placements[0], BeforePresent: true}) != nil {
		t.Fatal("完整编辑调用链已裁决保SavedSHD，但caster仍被自动bake门阻挡")
	}
	for _, value := range []int32{0, 1, 2, -1} {
		mods := parseMods(true, dshd, obj.Modification{Type: obj.ValueInt, Value: value})
		changed := resolveProfile(id, 0, table, nil, mods, nil)
		if !changed.ShadowKnown || changed.ModelShadow != (value != 0) || changed.Shadow != "" {
			t.Fatal("W3D整数覆盖没有按独立bool语义解析")
		}
		row["shadow"] = strconv.FormatInt(int64(value), 10)
		if changed := resolveProfile(id, 0, table, nil, nil, nil); !changed.ShadowKnown || changed.ModelShadow != (value != 0) || changed.Shadow != "" {
			t.Fatal("SLK整数bool未遵循原getter的非零语义")
		}
	}
	bitmapTable := &slk.Table{Columns: []string{"file", "pathtex", "pathtexdeath", "shadow"}, ByID: map[string]map[string]string{"TEST": {"file": "Plain.mdx", "pathtex": "none", "pathtexdeath": "none", "shadow": "Test"}}}
	bitmap := resolveProfile(id, 0, nil, bitmapTable, nil, nil)
	if bitmap.Kind != "destructible" || !bitmap.ShadowKnown || bitmap.ModelShadow || bitmap.Shadow != "Test" {
		t.Fatal("bshd字符串被dshd布尔分型吞掉")
	}
	image := make([]byte, 18+4)
	image[2], image[12], image[14], image[16], image[17], image[21] = 2, 1, 1, 32, 0x28, 255
	bitmapImporter := &importer{ctx: context.Background(), doc: resourceMap{`replaceabletextures\shadows\test.tga`: image}, game: &resourceGame{files: resourceMap{}}}
	bitmapManifest, err := bitmapImporter.newCapabilityManifest(seed, []Profile{bitmap})
	if err != nil {
		t.Fatal(err)
	}
	if stats := bitmapManifest.Stats(); stats.SupportedCells == 0 || stats.SupportedCells == stats.TotalCells {
		t.Fatal("真实bshd影响区被全丢或扩大到全图")
	}
	if r8CheckTerrain(t, seed, bitmapManifest, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: 2, Y: 2}}}) == nil || r8CheckTerrain(t, seed, bitmapManifest, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: 20, Y: 20}}}) != nil {
		t.Fatal("bshd局部拒绝范围在dshd修复中被绕过")
	}
	bitmapOverride := parseMods(false, bshd, obj.Modification{Type: obj.ValueString, String: "OtherShadow"})
	if changed := resolveProfile(id, 0, nil, bitmapTable, nil, bitmapOverride); !changed.ShadowKnown || changed.ModelShadow || changed.Shadow != "OtherShadow" {
		t.Fatal("真实W3B字符串覆盖未保留独立bshd路由")
	}
	bitmapBad := parseMods(false, bshd, obj.Modification{Type: obj.ValueInt, Value: 0})
	if changed := resolveProfile(id, 0, nil, bitmapTable, nil, bitmapBad); changed.ShadowKnown {
		t.Fatal("bshd整数被误接为dshd布尔")
	}
	for _, invalid := range []obj.Modification{{Type: obj.ValueString, String: "ShadowCrates"}, {Type: obj.ValueReal, Real: 1}, {Type: obj.ValueUnreal, Real: 0}} {
		bad := parseMods(true, dshd, invalid)
		if changed := resolveProfile(id, 0, table, nil, bad, nil); changed.ShadowKnown {
			t.Fatal("非法dshd类型冒整数布尔资格")
		}
	}
	row["shadow"] = "ShadowCrates"
	if changed := resolveProfile(id, 0, table, nil, nil, nil); changed.ShadowKnown {
		t.Fatal("SLK布尔列非法值被当none")
	} else {
		unknown, err := i.newCapabilityManifest(seed, []Profile{changed})
		if err != nil {
			t.Fatal(err)
		}
		if unknown.Stats().SupportedCells != 0 {
			t.Fatal("真正未知handler随着bool修复被放行")
		}
	}
}
