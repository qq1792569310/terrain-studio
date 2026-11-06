package sceneimport

import (
	"context"
	"os"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 合成夹具：主网格父带SPL／缺行FPT／UBR／PRE2子SPN／空Model的SPN／SND六个EVTS源。
const r84SceneParent = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "R84/Body.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, } } }
Geoset { Vertices 3 { {0,0,0},{8,0,0},{0,8,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup { 255,255,255, } Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
EventObject "SPLTBLD1" { ObjectId 0, EventTrack 1 { 250, } }
EventObject "FPTXMISS" { ObjectId 1, EventTrack 1 { 300, } }
EventObject "UBRLUBR1" { ObjectId 2, EventTrack 1 { 0, } }
EventObject "SPNXCHD1" { ObjectId 3, EventTrack 1 { 500, } }
EventObject "SPNXEMPT" { ObjectId 4, EventTrack 1 { 600, } }
EventObject "SNDXFOOT" { ObjectId 5, EventTrack 1 { 100, } }
PivotPoints 6 { {0,0,0},{0,0,0},{0,0,0},{0,0,0},{0,0,0},{0,0,0}, }`

func r84SceneFiles() resourceMap {
	splat := []string{"Name", "Dir", "file", "Rows", "Columns", "BlendMode", "Scale", "Lifespan", "Decay", "UVLifespanStart", "UVLifespanEnd", "LifespanRepeat", "UVDecayStart", "UVDecayEnd", "DecayRepeat", "StartR", "StartG", "StartB", "StartA", "MiddleR", "MiddleG", "MiddleB", "MiddleA", "EndR", "EndG", "EndB", "EndA", "Water", "Sound"}
	uber := []string{"Name", "Dir", "file", "BlendMode", "Scale", "BirthTime", "PauseTime", "Decay", "StartR", "StartG", "StartB", "StartA", "MiddleR", "MiddleG", "MiddleB", "MiddleA", "EndR", "EndG", "EndB", "EndA"}
	return resourceMap{
		`r84\parent.mdl`: []byte(r84SceneParent), `r84\body.blp`: fixtureMips(), `r84\fx.mdl`: []byte(r13ResourceFX), `a.blp`: fixtureMips(),
		`splats\spawndata.slk`: r2SLK([]string{"Name", "Model"}, []string{"CHD1", "R84/FX.mdl"}, []string{"EMPT", "_"}),
		`splats\splatdata.slk`: r2SLK(splat,
			[]string{"INIT", "ReplaceableTextures/Splats", "Splat01Mature", "16", "16", "0", "25", "2", "120", "0", "3", "1", "3", "3", "1", "255", "255", "255", "255", "255", "255", "255", "255", "100", "100", "100", "0", "INIT", "INIT"},
			[]string{"BLD1", "", "", "", "", "1", "40", "1.5", "10", "4", "7", "2", "7", "9", "1", "255", "0", "0", "255", "200", "0", "0", "128", "50", "0", "0", "0", "", ""}),
		`splats\ubersplatdata.slk`:                      r2SLK(uber, []string{"UBR1", "ReplaceableTextures/Splats", "HumanUberSplat", "1", "190", "1", "0", "2", "255", "255", "255", "0", "255", "255", "255", "255", "255", "255", "255", "0"}),
		`replaceabletextures\splats\splat01mature.tga`:  r2TGA(2, 2, []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255}),
		`replaceabletextures\splats\humanubersplat.tga`: r2TGA(1, 1, []byte{200, 180, 160, 255}),
	}
}

func TestR84SceneImportEventResourcesAndMark(t *testing.T) {
	i, _ := r3Importer(r84SceneFiles())
	profile := Profile{Path: `R84\Parent.mdl`}
	model, err := i.model(&profile)
	if err != nil {
		t.Fatal("合法事件父未到断言", err)
	}
	if model.Events == nil || model.Definition == nil || model.NodeDomain != mdx.ClassicNodeGameArithmetic || model.Events.NodePoseDefinition() != model.NodePose {
		t.Fatal("事件定义未入Game冷聚合或未借共同根")
	}
	if len(model.EventResources) != 3 {
		t.Fatal("只应绑定SPL／UBR／PRE2子SPN三项", model.EventResources)
	}
	spl, ubr, spn := model.EventResources[0], model.EventResources[1], model.EventResources[2]
	want := render.EventSplatParams{Rows: 16, Columns: 16, Scale: 40, Lifespan: 1.5, Decay: 10, UVLifespanStart: 4, UVLifespanEnd: 7, UVDecayStart: 7, UVDecayEnd: 9, LifespanRepeat: 2, DecayRepeat: 1, Start: [4]uint8{255, 0, 0, 255}, Middle: [4]uint8{200, 0, 0, 128}, End: [4]uint8{50, 0, 0, 0}, Additive: true}
	if spl.SourceOrdinal != 0 || spl.Kind != mdx.EventSplat || spl.Splat != want || i.textures[spl.Texture].Key != spl.Texture {
		t.Fatal("SPL行参数／INIT图集贴图不符", spl)
	}
	if ubr.SourceOrdinal != 2 || ubr.Kind != mdx.EventUberSplat || ubr.Uber != (render.EventUberParams{Scale: 190, Birth: 1, Decay: 2, Start: [4]uint8{255, 255, 255, 0}, Middle: [4]uint8{255, 255, 255, 255}, End: [4]uint8{255, 255, 255, 0}, Additive: true}) || i.textures[ubr.Texture].Key != ubr.Texture || ubr.Texture == spl.Texture {
		t.Fatal("UBR行参数或Dir\\file贴图不符", ubr)
	}
	child, ok := i.models[modelIdentity{spn.Asset, spn.SourceKey}]
	if spn.SourceOrdinal != 3 || spn.Kind != mdx.EventSpawn || !ok || child.PRE2 == nil || child.Definition != nil || child.NodeDomain != mdx.ClassicNodeGameArithmetic {
		t.Fatal("SPN子模型未按Game冷闭包登记（PRE2-only应接）", spn, ok)
	}
	reasons := map[string]string{}
	for _, f := range model.Unsupported {
		for _, name := range []string{"FPTXMISS", "SPNXEMPT"} {
			if f.Feature == eventResourceFeature && strings.Contains(f.Detail, name) {
				reasons[name] = f.Detail
			}
		}
		if f.Feature == "附带消费者未实现" {
			reasons["mark"] = f.Detail
		}
		if f.Feature == modelSoundFeature {
			reasons["sound"] = f.Detail
		}
	}
	if !strings.Contains(reasons["FPTXMISS"], "缺MISS行") || !strings.Contains(reasons["SPNXEMPT"], "Model为空") {
		t.Fatal("缺行／空Model未具名", reasons)
	}
	// 5de7f12起声音改为独立非视觉诊断modelSoundFeature，不再并入附带消费者列。
	if strings.Contains(reasons["mark"], "事件=true") || !strings.Contains(reasons["sound"], "声音=true") {
		t.Fatal("可视事件消费者存在后仍标事件，或SND未记独立声音诊断", reasons)
	}
	// 同父同源再请求复用冷正文；R79b起SPN子模型自身事件展开一层，子缓存键按层数独立。
	again, err := i.model(&Profile{Path: `R84\Parent.mdl`})
	if err != nil || again.Key != model.Key || again.Events != model.Events {
		t.Fatal("同源暖请求未复用", err)
	}
	// 表行改变⇒内容身份改变（canonical覆盖绑定参数）。
	files := r84SceneFiles()
	files[`splats\ubersplatdata.slk`] = []byte(strings.Replace(string(files[`splats\ubersplatdata.slk`]), `"190"`, `"191"`, 1))
	changed, _ := r3Importer(files)
	other, err := changed.model(&Profile{Path: `R84\Parent.mdl`})
	if err != nil || other.Key == model.Key || other.Events.Info().Key != model.Events.Info().Key {
		t.Fatal("内容身份未覆盖事件资源参数", err)
	}
	t.Run("SPN纯RIBB子源走真实冷绑定", func(t *testing.T) {
		files := r84SceneFiles()
		// R16独立纯源：无GEOS/PRE2，单RIBB含两层a/b纹理；只替换SpawnData原来指向的成员。
		files[`r84\fx.mdl`] = r16ResourceSource(false, false, 2)
		files["b.blp"] = fixtureMips()
		ribbonImporter, _ := r3Importer(files)
		parent, err := ribbonImporter.model(&Profile{Path: `R84\Parent.mdl`})
		if err != nil || len(parent.EventResources) != 3 {
			t.Fatal("SPN纯RIBB冷入口未生成完整事件绑定", err, parent.EventResources)
		}
		binding := parent.EventResources[2]
		child, ok := ribbonImporter.models[modelIdentity{binding.Asset, binding.SourceKey}]
		if binding.SourceOrdinal != 3 || binding.Kind != mdx.EventSpawn || !ok || child.Definition != nil || child.PRE2 != nil || child.Ribbon == nil || child.NodePose == nil || child.NodeDomain != mdx.ClassicNodeGameArithmetic || len(child.RibbonTextures) != 2 {
			t.Fatal("SPN纯RIBB未按独立源进入Game冷目录", binding, child, ok)
		}
		for n, texture := range child.RibbonTextures {
			wantFlags := uint32(6)
			if n == 1 {
				wantFlags = 10
			}
			asset, ok := ribbonImporter.textures[texture.Binding.Texture]
			if texture.SourceOrdinal != 0 || texture.LayerOrdinal != uint32(n) || texture.ReplaceableID != uint32(31+n) || texture.Binding.TextureID != uint32(n) || texture.Binding.NativeSamplerFlags != wantFlags || texture.Binding.SourceKey == (render.LogicalSourceKey{}) || !ok || asset.Key != texture.Binding.Texture || len(asset.Levels) != 3 {
				t.Fatal("纯RIBB的层序、sampler、纹理正文或逻辑来源丢失", n, texture, ok)
			}
		}
		for _, name := range []string{`r84\fx.mdl`, "a.blp", "b.blp"} {
			source := ribbonImporter.sources[normalizedResource(name)]
			if normalizedResource(source.Path) != normalizedResource(name) || source.Source != "map" || source.Bytes != len(files[name]) || source.SHA256 == "" {
				t.Fatal("纯RIBB子源或纹理未保本次实际读取来源", name, source)
			}
		}
	})
	t.Run("SPN纯PREM子源保粒子网格冷闭包", func(t *testing.T) {
		files := r84SceneFiles()
		for name, body := range r79SceneFiles(r79SceneParent("R79/Child.mdl")) {
			files[name] = body
		}
		// SpawnData仍指向R84/FX，只把实际成员换成R79纯PREM；粒子模型由原Path真实读取。
		files[`r84\fx.mdl`] = files[`r79\parent.mdl`]
		premImporter, _ := r3Importer(files)
		parent, err := premImporter.model(&Profile{Path: `R84\Parent.mdl`})
		if err != nil || len(parent.EventResources) != 3 {
			t.Fatal("SPN纯PREM冷入口未生成完整事件绑定", err, parent.EventResources)
		}
		binding := parent.EventResources[2]
		child, ok := premImporter.models[modelIdentity{binding.Asset, binding.SourceKey}]
		if binding.SourceOrdinal != 3 || binding.Kind != mdx.EventSpawn || !ok || child.Definition != nil || child.PRE2 != nil || child.Ribbon != nil || child.PREM == nil || child.NodePose == nil || child.PREM.NodePoseDefinition() != child.NodePose || child.NodeDomain != mdx.ClassicNodeGameArithmetic || len(child.PREMModels) != 1 {
			t.Fatal("SPN纯PREM未保Game共同节点及粒子绑定", binding, child, ok)
		}
		particleBinding := child.PREMModels[0]
		particle, ok := premImporter.models[modelIdentity{particleBinding.Asset, particleBinding.SourceKey}]
		if particleBinding.SourceOrdinal != 0 || !ok || particle.Definition == nil || particle.PRE2 != nil || particle.Ribbon != nil || particle.NodePose == nil || len(particle.Textures) != 1 {
			t.Fatal("SPN的PREM粒子网格未进入真实冷目录", particleBinding, ok)
		}
		texture := particle.Textures[0]
		if asset, ok := premImporter.textures[texture.Texture]; !ok || asset.Key != texture.Texture || len(asset.Levels) != 3 || texture.SourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("SPN的PREM粒子纹理或来源未闭合", texture, ok)
		}
		for _, name := range []string{`r84\fx.mdl`, `r79\child.mdl`, `r79\child.blp`} {
			source := premImporter.sources[normalizedResource(name)]
			if normalizedResource(source.Path) != normalizedResource(name) || source.Source != "map" || source.Bytes != len(files[name]) || source.SHA256 == "" {
				t.Fatal("SPN的PREM冷闭包未保实际读取来源", name, source)
			}
		}
	})
	t.Run("SPN纯ATCH子源闭合挂点与网格纹理", func(t *testing.T) {
		files := r84SceneFiles()
		// 独立字面纯挂点源，无GEOS/PRE2/RIBB/PREM；Path由原SpawnData成员实际递归读取。
		files[`r84\fx.mdl`] = []byte(`Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, NonLooping, } }
Attachment "socket" { ObjectId 0, Path "R84/Leaf.mdl", AttachmentID 7, Translation 1 { DontInterp, 0:{5,0,0}, } Visibility 1 { DontInterp, 0:0.5, } }
PivotPoints 1 { {10,0,0}, }`)
		files[`r84\leaf.mdl`] = []byte(strings.Replace(r84SceneParent, `EventObject "SPNXCHD1"`, `EventObject "SNDXCHD1"`, 1))
		loader, _ := r3Importer(files)
		parent, err := loader.model(&Profile{Path: `R84\Parent.mdl`})
		if err != nil || len(parent.EventResources) != 3 {
			t.Fatal("真实SPN纯ATCH入口未闭合", err)
		}
		binding := parent.EventResources[2]
		child, ok := loader.models[modelIdentity{binding.Asset, binding.SourceKey}]
		if !ok || child.Definition != nil || child.PRE2 != nil || child.Ribbon != nil || child.PREM != nil || child.Attachments == nil || child.NodePose == nil || child.Attachments.NodePoseDefinition() != child.NodePose || len(child.AttachmentModels) != 1 {
			t.Fatal("纯ATCH未保共同pose/冷子目录", child, ok)
		}
		leafBinding := child.AttachmentModels[0]
		leaf, ok := loader.models[modelIdentity{leafBinding.Asset, leafBinding.SourceKey}]
		if leafBinding.SourceOrdinal != 0 || !ok || leaf.Definition == nil || len(leaf.Textures) != 1 || loader.textures[leaf.Textures[0].Texture].Key != leaf.Textures[0].Texture {
			t.Fatal("SPN附件实际网格/纹理来源未闭合", leafBinding, ok)
		}
		for _, name := range []string{`r84\fx.mdl`, `r84\leaf.mdl`, `r84\body.blp`} {
			source := loader.sources[normalizedResource(name)]
			if source.Source != "map" || source.Bytes != len(files[name]) || source.SHA256 == "" {
				t.Fatal("SPN附件实际读取来源丢失", name, source)
			}
		}
	})
	t.Run("F格式覆盖表仍绑定真实事件资源", func(t *testing.T) {
		files := r84SceneFiles()
		// 只用事先固定的完整行替换既有合法表；无K注释与F头沿真实Excel源，不用新编码器生成。
		const header = "C;Y1;X5;A独立注释\nF;X1\nC;K\"Name\""
		files[`splats\splatdata.slk`] = []byte(strings.Replace(string(files[`splats\splatdata.slk`]), `C;X1;Y1;K"Name"`, header, 1))
		files[`splats\splatdata.slk`] = []byte(strings.Replace(string(files[`splats\splatdata.slk`]), `C;X7;Y3;K"40"`, "F;X7;Y3\nC;K\"40\"", 1))
		files[`splats\ubersplatdata.slk`] = []byte(strings.Replace(string(files[`splats\ubersplatdata.slk`]), `C;X1;Y1;K"Name"`, header, 1))
		files[`splats\ubersplatdata.slk`] = []byte(strings.Replace(string(files[`splats\ubersplatdata.slk`]), `C;X5;Y2;K"190"`, "F;X5;Y2\nC;K\"190\"", 1))
		formatImporter, _ := r3Importer(files)
		formatModel, err := formatImporter.model(&Profile{Path: `R84\Parent.mdl`})
		if err != nil || formatModel.Events == nil || len(formatModel.EventResources) != 3 {
			t.Fatal("合法F表未到真实模型事件绑定", err, formatModel.EventResources)
		}
		formatSplat, formatUber := formatModel.EventResources[0], formatModel.EventResources[1]
		if formatSplat.SourceOrdinal != 0 || formatSplat.Kind != mdx.EventSplat || formatSplat.Splat != want || formatImporter.textures[formatSplat.Texture].Key != formatSplat.Texture {
			t.Fatal("F表SPL参数不符独立字面预期", formatSplat)
		}
		if formatUber.SourceOrdinal != 2 || formatUber.Kind != mdx.EventUberSplat || formatUber.Uber != (render.EventUberParams{Scale: 190, Birth: 1, Decay: 2, Start: [4]uint8{255, 255, 255, 0}, Middle: [4]uint8{255, 255, 255, 255}, End: [4]uint8{255, 255, 255, 0}, Additive: true}) || formatImporter.textures[formatUber.Texture].Key != formatUber.Texture || formatUber.Texture == formatSplat.Texture {
			t.Fatal("F表UBR参数或纹理绑定错误", formatUber)
		}
	})
}

// 真实客户端只读核对：设TERRAIN_V3_R78_GAME_DIRECTORY时，逐UnitUI模型冷载并统计四类事件资源。
func TestR84SceneImportRealClientEventResources(t *testing.T) {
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
	ui, err := i.table(`Units\UnitUI.slk`)
	if err != nil {
		t.Fatal(err)
	}
	resolved, unresolved, models := map[mdx.EventKind]int{}, map[string]int{}, 0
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
			resolved[b.Kind]++
		}
		for _, f := range model.Unsupported {
			if f.Feature == eventResourceFeature {
				unresolved[f.Detail[strings.Index(f.Detail, "EVTS源"):]]++
			}
		}
	}
	t.Logf("带EVTS模型%d：已解析SPL=%d FPT=%d UBR=%d SPN=%d；未解析原因=%v", models, resolved[mdx.EventSplat], resolved[mdx.EventFootprint], resolved[mdx.EventUberSplat], resolved[mdx.EventSpawn], unresolved)
	if models < 20 || resolved[mdx.EventSplat] == 0 || resolved[mdx.EventFootprint] == 0 || resolved[mdx.EventUberSplat] == 0 || resolved[mdx.EventSpawn] == 0 {
		t.Fatal("真实客户端四类可视事件未都解析到资源")
	}
}
