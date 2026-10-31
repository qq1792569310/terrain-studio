package sceneimport

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 合成夹具：纯PREM父四槽依次为真实主网格child／缺失child／TGA路径／带PRE2 child。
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
		if len(model.PREMModels) != 1 || model.PREMModels[0].SourceOrdinal != 0 {
			t.Fatal("只应绑定成功的源槽0", model.PREMModels)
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
			for _, ordinal := range []uint32{1, 2, 3} {
				if strings.Contains(feature.Detail, "PREM槽"+string(rune('0'+ordinal))+" ") {
					reasons[ordinal] = feature.Detail
				}
			}
		}
		if len(model.Unsupported) != 3 || !strings.Contains(reasons[1], "缺失") || !strings.Contains(reasons[2], "非模型路径") || !strings.Contains(reasons[3], "纯主网格") || !strings.Contains(reasons[2], "0x11000") {
			t.Fatal("缺失／TGA／PRE2子模型三类具名诊断不符", model.Unsupported)
		}
		if i.modelConsumer[modelConsumerKey(profile)] == "" {
			t.Fatal("未就绪粒子子模型未进入消费者资格")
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
