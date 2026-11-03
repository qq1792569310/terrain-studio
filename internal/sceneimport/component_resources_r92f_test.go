package sceneimport

import (
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 独立纯源：无原五类消费者；Idle在0、Stand在1、Death在2，不能用默认0掩盖metadata缺口。
const r92fSceneEvents = `Version { FormatVersion 800, }
Sequences 3 { Anim "Idle" { Interval {0,100}, } Anim "Stand" { Interval {200,1200}, NonLooping, } Anim "Death" { Interval {2000,2100}, NonLooping, } }
Helper "ancestor" { ObjectId 0, Translation 1 { DontInterp, 200:{10,0,0}, } }
EventObject "UBRLUBR1" { ObjectId 1, Parent 0, Translation 1 { DontInterp, 200:{30,0,0}, } EventTrack 2 {200,700,} }
PivotPoints 2 { {0,0,0},{10,0,0}, }`

const r92fSceneLight = `Version { FormatVersion 800, }
Sequences 3 { Anim "Idle" { Interval {0,100}, } Anim "Stand" { Interval {200,1200}, NonLooping, } Anim "Death" { Interval {2000,2100}, NonLooping, } }
Light "provider" { ObjectId 0, Omnidirectional, static Color {0,1,0}, static Intensity 10, static AmbColor {0,0,0}, static AmbIntensity 0,
 Visibility 2 { DontInterp, 200:1, 700:0, } }
PivotPoints 1 { {0,0,90}, }`

func TestR92fSceneImportVisualProviders(t *testing.T) {
	files := r84SceneFiles()
	files[`r92f\events.mdl`] = []byte(r92fSceneEvents)
	files[`r92f\light.mdl`] = []byte(r92fSceneLight)
	// 真实SpawnData引用两种纯源，不用合成ModelAsset绕过eventSpawn门。
	files[`r92f\spawn.mdl`] = []byte(`Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, NonLooping, } }
EventObject "SPNXEVF1" { ObjectId 0, EventTrack 1 {500,} }
EventObject "SPNXLGF1" { ObjectId 1, EventTrack 1 {500,} }
PivotPoints 2 { {0,0,50},{100,0,50}, }`)
	files[`splats\spawndata.slk`] = r2SLK([]string{"Name", "Model"}, []string{"CHD1", "R84/FX.mdl"}, []string{"EMPT", "_"}, []string{"EVF1", "R92f/Events.mdl"}, []string{"LGF1", "R92f/Light.mdl"})
	i, _ := r3Importer(files)
	old, err := i.model(&Profile{Path: `R84\Parent.mdl`})
	if err != nil {
		t.Fatal("旧混合源控制未到断言", err)
	}
	for _, variant := range []struct {
		name, path, source string
		light              bool
	}{{"可视EVTS", `R92f\Events.mdl`, r92fSceneEvents, false}, {"LIGHT", `R92f\Light.mdl`, r92fSceneLight, true}} {
		t.Run(variant.name, func(t *testing.T) {
			model, err := i.model(&Profile{Path: variant.path})
			if err != nil {
				t.Fatal("真实纯provider冷请求", err)
			}
			if model.Definition != nil || model.PRE2 != nil || model.Ribbon != nil || model.Attachments != nil || model.PREM != nil || model.NodeDomain != mdx.ClassicNodeGameArithmetic || model.NodePose == nil || model.SourceKey == (render.LogicalSourceKey{}) || !modelHasDeath(model) {
				t.Fatal("纯源准入/共同根/Death资格未闭合", model)
			}
			if variant.light {
				if model.Lights == nil || model.Events != nil || model.Lights.Info().LightCount != 1 || model.Lights.Info().DefaultSequence != 1 || model.Lights.NodePoseDefinition() != model.NodePose || len(model.Lights.Sequences()) != 3 {
					t.Fatal("纯LIGHT metadata或共同根不符")
				}
			} else {
				if model.Events == nil || model.Lights != nil || model.Events.Info().VisualCount != 1 || model.Events.Info().DefaultSequence != 1 || model.Events.NodePoseDefinition() != model.NodePose || len(model.EventResources) != 1 || model.EventResources[0].Kind != mdx.EventUberSplat || model.EventResources[0].Uber.Scale != 190 {
					t.Fatal("纯事件定义/真实表绑定不符", model.EventResources)
				}
				binding := model.EventResources[0]
				if texture, ok := i.textures[binding.Texture]; !ok || texture.Key != binding.Texture {
					t.Fatal("纯事件缺实际纹理正文")
				}
			}
			actual := normalizedResource(variant.path)
			source := i.sources[actual]
			if source.Source != "map" || source.Bytes != len(variant.source) || source.SHA256 == "" {
				t.Fatal("纯源真实Read来源丢失", source)
			}
			// 原bank目录就是Prepared冷收据的来源，不加产品观察字段；新纯源必须在该域保真实来源。
			directory := i.modelBank().directories[modelIdentity{model.Key, model.SourceKey}]
			if directory == nil {
				t.Fatal("纯provider未进原cold目录")
			}
			found := false
			for _, s := range directory.sources {
				if normalizedResource(s.Path) == actual && s.Source == "map" && s.Bytes == len(variant.source) && s.SHA256 == source.SHA256 {
					found = true
				}
			}
			if !found {
				t.Fatal("cold目录未保本次实际源")
			}
			// 无纹理的替换声明只拆逻辑view，编译body应复用；不是命中后丢Light字段。
			other, err := i.model(&Profile{Path: variant.path, TextureID: 7})
			if err != nil || other.Key != model.Key || other.SourceKey == model.SourceKey || other.Events != model.Events || other.Lights != model.Lights || other.NodePose != model.NodePose {
				t.Fatal("同正文的body复用/独立SourceKey错误", err)
			}
			if _, err = i.modelRequest(&Profile{Path: variant.path}, false); err == nil {
				t.Fatal("Game纯provider污染了Legacy共享槽")
			}
			// 反向先Legacy拒绝，再Game成功，不能靠请求顺序取得资格。
			reverse, _ := r3Importer(files)
			if _, err = reverse.modelRequest(&Profile{Path: variant.path}, false); err == nil {
				t.Fatal("Legacy意外接纯provider")
			}
			again, err := reverse.model(&Profile{Path: variant.path})
			if err != nil || again.Key != model.Key || again.SourceKey != model.SourceKey {
				t.Fatal("Legacy拒绝污染后续Game请求", err)
			}
		})
	}
	t.Run("真实SPN两纯子源", func(t *testing.T) {
		parent, err := i.model(&Profile{Path: `R92f\Spawn.mdl`})
		if err != nil || parent.Definition != nil || parent.Events == nil || len(parent.EventResources) != 2 {
			t.Fatal("纯视觉父未冷闭合两SPN", err)
		}
		for n, binding := range parent.EventResources {
			child, ok := i.models[modelIdentity{binding.Asset, binding.SourceKey}]
			if !ok || binding.SourceOrdinal != uint32(n) || binding.Kind != mdx.EventSpawn || child.Definition != nil || child.NodePose == nil {
				t.Fatal("SPN纯provider目录/来源未闭合", n, binding)
			}
			if n == 0 && (child.Events == nil || child.Events.Info().VisualCount != 1 || len(child.EventResources) != 1) || n == 1 && (child.Lights == nil || child.Lights.Info().LightCount != 1) {
				t.Fatal("SPN子provider类别不符", n)
			}
		}
	})
	t.Run("声音及unknown不获视觉资格", func(t *testing.T) {
		for _, name := range []string{"SNDXONLY", "MRFXONLY"} {
			body := `Version { FormatVersion 800, } EventObject "` + name + `" { ObjectId 0, EventTrack 1 {0,} } PivotPoints 1 { {0,0,0}, }`
			source := resourceMap{`r92f\none.mdl`: []byte(body)}
			loader, _ := r3Importer(source)
			if _, err := loader.model(&Profile{Path: `R92f\None.mdl`}); err == nil || len(loader.models) != 0 {
				t.Fatal("纯声音/unknown被当可视provider", name, err)
			}
		}
	})
	t.Run("先读预算与正文漂移零发布", func(t *testing.T) {
		probe := &r16ReadProbe{resourceMap: files}
		loader, _ := r3Importer(nil)
		loader.doc = probe
		loader.modelBank().limit = 1
		_, err := loader.model(&Profile{Path: `R92f\Light.mdl`})
		var budget *ModelPreparationBudgetError
		if !errors.As(err, &budget) || probe.reads != 0 || loader.modelBank().cost != (ModelPreparationCost{}) || len(loader.models) != 0 {
			t.Fatal("读取前typed预算/失败退款错误", err, probe.reads)
		}
		loader.modelBank().limit = ModelColdLimitBytes
		probe.drift = true
		if _, err = loader.model(&Profile{Path: `R92f\Light.mdl`}); err == nil || loader.modelBank().cost != (ModelPreparationCost{}) || len(loader.models) != 0 {
			t.Fatal("Size/Read漂移被当缺失或发布", err)
		}
	})
	t.Run("同名新正文不能命中旧body", func(t *testing.T) {
		body := files[`r92f\light.mdl`]
		files[`r92f\light.mdl`] = []byte(strings.Replace(r92fSceneLight, "static Intensity 10", "static Intensity 11", 1))
		defer func() { files[`r92f\light.mdl`] = body }()
		changed, err := i.model(&Profile{Path: `R92f\Light.mdl`})
		if err != nil || changed.Lights == nil {
			t.Fatal(err)
		}
		original, _ := r3Importer(resourceMap{`r92f\light.mdl`: body})
		first, err := original.model(&Profile{Path: `R92f\Light.mdl`})
		if err != nil || changed.Key == first.Key || changed.Lights == first.Lights {
			t.Fatal("真实来源SHA变化仍复用旧正文", err)
		}
		files[`r92f\light.mdl`] = []byte(strings.Replace(r92fSceneLight, "static Intensity 10", "static Intensity malformed", 1))
		if _, err = i.model(&Profile{Path: `R92f\Light.mdl`}); err == nil {
			t.Fatal("坏正文被缓存掩盖")
		}
	})
	again, err := i.model(&Profile{Path: `R84\Parent.mdl`})
	if err != nil || again.Key != old.Key || again.SourceKey != old.SourceKey || again.Definition != old.Definition || again.Definition.Info().CompilerABI != old.Definition.Info().CompilerABI {
		t.Fatal("旧混源Key/ABI/body受纯provider接入影响", err)
	}
}
