package sceneimport

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 合成夹具：纯PREM父四槽依次为真实主网格child／缺失child／TGA路径／带PRE2 child。
// R95接入自身FX后，槽0与3都应成功，坏兄弟仍分别具名。
func r79SceneParent(paths ...string) []byte {
	s := `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,1000}, } } Helper "root" { ObjectId 0, }`
	for n, path := range paths {
		flag := "EmitterUsesMDL"
		if strings.HasSuffix(path, ".blp") {
			flag = "EmitterUsesTGA"
		}
		s += ` ParticleEmitter "e` + string(rune('0'+n)) + `" { ObjectId ` + string(rune('1'+n)) + `, Parent 0, ` + flag + `, static EmissionRate 10, static Gravity 0, static Longitude 0, static Latitude 0, Particle { static LifeSpan 1, static InitVelocity 10, Path "` + path + `", } }`
	}
	s += ` PivotPoints ` + string(rune('1'+len(paths))) + ` {`
	for range len(paths) + 1 {
		s += "{0,0,0},"
	}
	return []byte(s + "}")
}

const r79SceneChild = `Version { FormatVersion 800, }
Sequences 2 { Anim "Stand" { Interval {0,600}, } Anim "Stand 2" { Interval {700,1100}, } }
Textures 1 { Bitmap { Image "R79/Child.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, } } }
Geoset { Vertices 3 { {0,0,0},{8,0,0},{0,8,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup { 255,255,255, } Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }`

func r79SceneFiles(parent []byte) resourceMap {
	pre2 := r13ResourceFX
	return resourceMap{`r79\parent.mdl`: parent, `r79\child.mdl`: []byte(r79SceneChild), `r79\child.blp`: fixtureMips(), `r79\fx.mdl`: []byte(pre2), `a.blp`: fixtureMips()}
}

func TestR79SceneImportPREMChildClosureAndPolicy(t *testing.T) {
	t.Run("mixed_slots_keep_good_sibling", func(t *testing.T) {
		i, _ := r3Importer(r79SceneFiles(r79SceneParent("R79/Child.MDL", "R79/Missing.mdl", "R79/Spark.blp", "R79/FX.mdl")))
		profile := Profile{Path: `R79\Parent.mdl`}
		model, err := i.model(&profile)
		if err != nil {
			t.Fatal("合法PREM父未到断言", err)
		}
		if model.Definition != nil || model.PRE2 != nil || model.Ribbon != nil || model.Attachments != nil || model.PREM == nil || model.NodeDomain != mdx.ClassicNodeGameArithmetic || model.NodePose == nil || model.PREM.NodePoseDefinition() != model.NodePose {
			t.Fatal("纯PREM父伪造消费者或丢共同根")
		}
		if len(model.PREMModels) != 2 || model.PREMModels[0].SourceOrdinal != 0 || model.PREMModels[1].SourceOrdinal != 3 {
			t.Fatal("主网格与PRE2子源应各保原ordinal", model.PREMModels)
		}
		child, ok := i.models[modelIdentity{model.PREMModels[0].Asset, model.PREMModels[0].SourceKey}]
		if !ok || child.Definition == nil || child.PRE2 != nil || child.NodeDomain != mdx.ClassicNodeGameArithmetic || child.NodePose == nil || len(child.Textures) != 1 {
			t.Fatal("粒子子模型未经Game冷闭包登记", ok)
		}
		reasons := map[uint32]string{}
		for _, feature := range model.Unsupported {
			if feature.Feature == "附带消费者未实现" {
				t.Fatal("PREM消费者存在时仍标未实现", feature.Detail)
			}
			if feature.Feature != premResourceFeature || feature.Asset != model.Key {
				t.Fatal("诊断特征或资产身份不符", feature)
			}
			for _, ordinal := range []uint32{1, 2} {
				if strings.Contains(feature.Detail, "PREM槽"+string(rune('0'+ordinal))+" ") {
					reasons[ordinal] = feature.Detail
				}
			}
		}
		if len(model.Unsupported) != 2 || !strings.Contains(reasons[1], "缺失") || !strings.Contains(reasons[2], "非模型路径") || !strings.Contains(reasons[2], "0x11000") {
			t.Fatal("坏兄弟不得因FX准入而消失或降格", model.Unsupported)
		}
		fx := i.models[modelIdentity{model.PREMModels[1].Asset, model.PREMModels[1].SourceKey}]
		if fx.Definition != nil || fx.PRE2 == nil || len(fx.PRE2Textures) != 2 || fx.NodePose == nil || fx.PRE2.NodePoseDefinition() != fx.NodePose {
			t.Fatal("PRE2粒子源未沿Game共同根及纹理冷目录登记")
		}
		if i.modelConsumer[modelConsumerKey(profile)] == "" {
			t.Fatal("未就绪粒子子模型未进入消费者资格")
		}
	})
	t.Run("R95纯FX附件嵌套及中性来源", func(t *testing.T) {
		files := r79SceneFiles(r79SceneParent("R95/FX.mdl", "R95/Light.mdl", "R95/Attach.mdl", "R95/Nested.mdl", "R95/Event.mdl"))
		for path, raw := range r84SceneFiles() {
			files[path] = raw
		}
		files[`r95\fx.mdl`] = r16ResourceSource(true, false, 1)
		files[`r95\light.mdl`] = []byte(r92fSceneLight)
		files[`r95\attach.mdl`] = []byte(`Version { FormatVersion 800, }
Attachment "socket" { ObjectId 0, Path "R79/Child.mdl", AttachmentID 1, Visibility 1 { DontInterp, 0:0.5, } }
PivotPoints 1 { {7,11,13}, }`)
		files[`r95\nested.mdl`] = r79SceneParent("R79/Child.mdl")
		files[`r95\event.mdl`] = []byte(r92fSceneEvents)
		files[`b.blp`] = fixtureMips()
		i, _ := r3Importer(files)
		profile := Profile{Path: `R79\Parent.mdl`, teamColorKnown: true, teamColor: 5}
		parent, err := i.model(&profile)
		if err != nil || len(parent.PREMModels) != 4 {
			t.Fatal("合法纯FX／附件／嵌套PREM闭包缺失", err, parent.PREMModels)
		}
		children := make([]render.ModelAsset, 0, 4)
		for n, binding := range parent.PREMModels {
			child, ok := i.models[modelIdentity{binding.Asset, binding.SourceKey}]
			if !ok || binding.SourceOrdinal != uint32(n) || child.Definition != nil || child.NodePose == nil || child.NodeDomain != mdx.ClassicNodeGameArithmetic {
				t.Fatal("冷目录或纯源资格被伪GEOS替代", n, ok)
			}
			children = append(children, child)
		}
		if children[0].PRE2 == nil || children[0].Ribbon == nil || len(children[0].RibbonTextures) != 1 || children[1].Lights == nil || children[2].Attachments == nil || len(children[2].AttachmentModels) != 1 || children[3].PREM == nil || len(children[3].PREMModels) != 1 {
			t.Fatal("真实消费者／有序子绑定没有完整递归登记")
		}
		neutral, err := i.model(&Profile{Path: `R95\FX.mdl`, DefinitionScale: 1, DefinitionRGB: [3]byte{255, 255, 255}})
		if err != nil || neutral.SourceKey != children[0].SourceKey || neutral.Key != children[0].Key {
			t.Fatal("PREM冷profile仍继承父队色", err)
		}
		if len(parent.Unsupported) != 1 || parent.Unsupported[0].Feature != premResourceFeature || !strings.Contains(parent.Unsupported[0].Detail, "没有GEOS/PRE2/RIBB/ATCH/PREM/LITE") {
			t.Fatal("纯可视callback不应自行成为PREM可绘根", parent.Unsupported)
		}
		for _, path := range []string{`r95\fx.mdl`, `r95\light.mdl`, `r95\attach.mdl`, `r95\nested.mdl`} {
			if source := i.sources[path]; source.Source != "map" || source.SHA256 == "" || source.Bytes != len(files[path]) {
				t.Fatal("实际读取及来源SHA丢失", path, source)
			}
		}
	})
	t.Run("complete_child_is_editable_and_identity_covers_binding", func(t *testing.T) {
		i, _ := r3Importer(r79SceneFiles(r79SceneParent("R79/Child.MDL")))
		profile := Profile{Path: `R79\Parent.mdl`}
		full, err := i.model(&profile)
		if err != nil || len(full.Unsupported) != 0 || len(full.PREMModels) != 1 || i.modelConsumer[modelConsumerKey(profile)] != "" {
			t.Fatal("完整PREM父仍有未支持项", err, full.Unsupported)
		}
		again, err := i.model(&Profile{Path: `R79\Parent.mdl`})
		if err != nil || again.Key != full.Key || again.PREM != full.PREM {
			t.Fatal("同源暖请求未复用冷正文", err)
		}
		// 同一父源、仅child成员缺失：PREM定义同key，模型内容身份须因有序绑定不同而分开。
		files := r79SceneFiles(r79SceneParent("R79/Child.MDL"))
		delete(files, `r79\child.mdl`)
		missing, _ := r3Importer(files)
		empty, err := missing.model(&Profile{Path: `R79\Parent.mdl`})
		if err != nil || len(empty.PREMModels) != 0 || empty.Key == full.Key || empty.PREM.Info().Key != full.PREM.Info().Key {
			t.Fatal("内容身份未覆盖有序子绑定", err)
		}
		// 生产入口在i.model成功后登记父（import.go），夹具沿同一顺序。
		i.registerModel(full)
		p := &Prepared{}
		for _, id := range i.modelOrder {
			p.Scene.Models = append(p.Scene.Models, i.models[id])
		}
		copied := &Prepared{}
		copied.Scene.Models = append([]render.ModelAsset(nil), p.Scene.Models...)
		for n, asset := range copied.Scene.Models {
			if asset.Key == full.Key {
				asset.PREMModels = append([]render.PREMModelBinding(nil), asset.PREMModels...)
				asset.PREMModels[0].SourceKey[0] ^= 1
				copied.Scene.Models[n] = asset
			}
		}
		if err = retainModelSourceOrder(p, copied); err == nil {
			t.Fatal("同Doc冷目录接受了被替换的粒子子来源")
		}
	})
	t.Run("self_reference_is_named_cycle", func(t *testing.T) {
		i, _ := r3Importer(r79SceneFiles(r79SceneParent("R79/Parent.mdl")))
		model, err := i.model(&Profile{Path: `R79\Parent.mdl`})
		if err != nil || len(model.PREMModels) != 0 || len(model.Unsupported) != 1 || !strings.Contains(model.Unsupported[0].Detail, "循环") {
			t.Fatal("自引用PREM未成具名循环诊断", err, model.Unsupported)
		}
	})
}
