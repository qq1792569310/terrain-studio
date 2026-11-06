package sceneimport

import (
	"context"
	"encoding/binary"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 由既有完整冷模型追加合法静态GEOA；预期位型独立于被测打包函数。
func r31AppearanceSource(t *testing.T) []byte {
	t.Helper()
	source := r29ImportLayer(t, 0, 0, ^uint32(0))
	var chunk [36]byte
	copy(chunk[:4], "GEOA")
	for index, value := range [...]uint32{28, 28, 0x3c808040, 0, 0x3f800000, 0x3f800000, 0x3f800000, 0} {
		binary.LittleEndian.PutUint32(chunk[4+4*index:], value)
	}
	return append(source, chunk[:]...)
}

func r31CheckImportedAppearance(t *testing.T, model render.ModelAsset, domain mdx.ClassicMaterialDomain, expected byte) {
	t.Helper()
	if model.Definition == nil || model.Definition.Info().MaterialDomain != domain {
		t.Fatal("真实加载没有得到指定材质域的普通GEOS")
	}
	input := mdx.ClassicSampleInput{
		Time:          mdx.ClassicTime{Sequence: 0, FrameMS: 0},
		InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1},
		Opacity:       255,
	}
	input = r34ImportScalarInput(t, model.Definition, input)
	sample, err := model.Definition.NewSampler().Sample(input)
	if err != nil || len(sample.Geosets) != 1 || len(sample.Layers) != 1 {
		t.Fatal("真实定义无法在合法Stand首帧采样：", err)
	}
	geo := sample.Geosets[0]
	if math.Float32bits(geo.RawAlpha) != 0x3c808040 || byte(geo.PackedBGRA>>24) != expected || !geo.Visible || sample.Layers[0].Visibility != 255 {
		t.Fatalf("导入定义外观不同：raw=%08x alpha=%d visible=%v layer=%d，期望alpha=%d", math.Float32bits(geo.RawAlpha), byte(geo.PackedBGRA>>24), geo.Visible, sample.Layers[0].Visibility, expected)
	}
}

func TestR31SceneImportGameAppearanceDomainsAndRecovery(t *testing.T) {
	t.Run("same_source_loader_domain_and_cache", func(t *testing.T) {
		for _, gameFirst := range []bool{false, true} {
			files := r3ModelFiles()
			files[`models\tree0.mdx`] = r31AppearanceSource(t)
			i, _ := r3Importer(files)
			load := func(game bool) render.ModelAsset {
				t.Helper()
				profile := Profile{Path: `models\tree.mdx`, Variation: 0}
				var asset render.ModelAsset
				var err error
				if game {
					asset, err = i.model(&profile)
				} else {
					asset, err = i.modelRequest(&profile, false)
				}
				if err != nil || !strings.EqualFold(profile.Path, "models/tree0.mdx") {
					t.Fatal("真实loader没有命中受控源：", game, profile.Path, err)
				}
				return asset
			}
			first := load(gameFirst)
			second := load(!gameFirst)
			game, legacy := first, second
			if !gameFirst {
				game, legacy = second, first
			}
			r31CheckImportedAppearance(t, game, mdx.ClassicMaterialGameD3D9, 4)
			r31CheckImportedAppearance(t, legacy, mdx.ClassicMaterialLegacy, 3)
			gameInfo, legacyInfo := game.Definition.Info(), legacy.Definition.Info()
			// f463afc起Game完整逻辑源在材质、标量外再包节点策略；有PRE2／RIBB时依次包对应策略。
			wantSource := render.GameClassicNodeSourceKey(render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy.SourceKey)))
			wantSource = r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(wantSource, game.PRE2 != nil), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil)
			if gameInfo.Key == legacyInfo.Key || gameInfo.SharedKey != legacyInfo.SharedKey || game.Key == legacy.Key || game.SourceKey == legacy.SourceKey || game.SourceKey != wantSource || game.RuntimeSourceKey != legacy.RuntimeSourceKey {
				t.Fatal("相同物理源的完整材质域或共享身份错误")
			}
			cost, cacheCount := i.modelBank().cost, len(i.modelCache)
			if cacheCount != 2 {
				t.Fatal("同源两域没有独立冷缓存：", cacheCount)
			}
			for _, expectedGame := range []bool{false, true} {
				again := load(expectedGame)
				expected := legacy
				if expectedGame {
					expected = game
				}
				if again.Definition != expected.Definition || again.Key != expected.Key || again.SourceKey != expected.SourceKey || again.RuntimeSourceKey != expected.RuntimeSourceKey || len(i.modelCache) != cacheCount || i.modelBank().cost != cost {
					t.Fatal("暖命中改变定义、完整来源或模型预算：", expectedGame)
				}
			}
		}
	})

	t.Run("formal_prepare_and_same_doc_recovery", func(t *testing.T) {
		_, gameDir, files := r27ColdDocument(t, r27DirectionalBinary(t))
		_, initial := r9ColdFiles(t, r9DefaultRaw())
		source := r31AppearanceSource(t)
		files[`models\bad0.mdx`] = source
		files[`models\good0.mdx`] = source
		mapPath := filepath.Join(t.TempDir(), "r31-appearance.w3x")
		r8Archive(t, mapPath, files)
		rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
		if err != nil {
			t.Fatal("打开前读取同源规则：", err)
		}
		random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
		if err != nil {
			t.Fatal("建立冷文档随机事务：", err)
		}
		doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: initial.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &rules, Random: random})
		if err != nil {
			t.Fatal("使用同源规则打开作者文档：", err)
		}
		t.Cleanup(func() { _ = doc.Close() })
		beforeState := doc.State()
		before := doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})
		if len(before) != 2 {
			t.Fatal("正式冷输入没有两条作者记录")
		}
		reached := false
		prepared, err := Prepare(context.Background(), doc, gameDir, func(stage string) {
			if stage == "解析普通模型定义" {
				reached = true
			}
		})
		if !reached || err != nil || prepared == nil || prepared.Rules.ID != rules.ID {
			t.Fatal("真实冷准备未到模型阶段或规则来源不同：", reached, err)
		}
		ids := [][4]byte{{'B', '0', '2', '7'}, {'G', '0', '2', '7'}}
		check := func(p *Prepared) {
			t.Helper()
			for _, id := range ids {
				profile, ready := p.FindProfile(id, 0)
				if !ready || !profile.Ready || !profile.Editable || profile.Error != "" || profile.Asset == (render.AssetKey{}) || profile.ModelSourceKey == (render.LogicalSourceKey{}) {
					t.Fatal("受控普通profile未达到真实资格：", profile)
				}
				found := 0
				for _, asset := range p.Scene.Models {
					if asset.Key == profile.Asset && asset.SourceKey == profile.ModelSourceKey {
						found++
						r31CheckImportedAppearance(t, asset, mdx.ClassicMaterialGameD3D9, 4)
					}
				}
				if found != 1 {
					t.Fatal("profile与实际Game定义不唯一：", id, found)
				}
			}
		}
		check(prepared)
		if doc.State() != beforeState || !reflect.DeepEqual(before, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) || len(prepared.Placements) != 2 || len(prepared.Scene.Objects) != 2 {
			t.Fatal("冷准备改变作者或遗漏实际实例")
		}
		// 恢复前按正式宿主次序绑定所需Native／寻路和可用地形根。
		if prepared.Scene.NativePoints == nil {
			t.Fatal("冷准备缺少Native运行根")
		}
		if err = doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
			t.Fatal("绑定Native运行根：", err)
		}
		if err = doc.BindPathingRules(prepared.PathingRules); err != nil {
			t.Fatal("绑定同版寻路：", err)
		}
		if prepared.TopologyReady() {
			if prepared.Water != nil || prepared.Scene.Water != nil || prepared.Scene.WaterResources != nil {
				t.Fatal("冷夹具意外产生未绑定的普通水根")
			}
			topo := prepared.Cliffs.Topology
			var materials *editdoc.MaterialUniverse
			if prepared.Ramp != nil {
				materials = prepared.Ramp.Universe
			}
			binding := editdoc.TerrainRuntimeBinding{DocID: prepared.Scene.DocID, Revision: prepared.Scene.Revision, Catalog: topo.Catalog, Surface: prepared.Cliffs.State, Materials: materials, ScheduleEnabled: prepared.RampReady(), Blight: prepared.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topo.Catalog.Info().Key, Height: topo.Height, SourceKey: [32]byte(topo.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}
			if err = doc.BindTerrainRuntime(binding); err != nil {
				t.Fatal("绑定同版地形根：", err)
			}
			if prepared.SpecialUniverse != nil && prepared.SpecialUniverse.Universe != nil {
				if err = doc.BindSpecialUniverse(prepared.Scene.DocID, prepared.Scene.Revision, prepared.SpecialUniverse.Universe, prepared.SpecialUniverse); err != nil {
					t.Fatal("绑定同版特殊对象资源：", err)
				}
			}
			runtime, e := doc.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
			if e != nil {
				t.Fatal("读取接纳的同版地形根：", e)
			}
			prepared.Cliffs.State, prepared.Scene.Cliffs.State = runtime.Surface, runtime.Surface
			prepared.Blight.State, prepared.Scene.Blight.State = runtime.Blight, runtime.Blight
		}
		boundState := doc.State()
		if boundState.DocID != beforeState.DocID || boundState.Revision != beforeState.Revision || !reflect.DeepEqual(before, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) {
			t.Fatal("冷根绑定改变作者身份、版本或对象")
		}
		fresh, err := PrepareRecovery(context.Background(), doc, prepared)
		if err != nil || fresh == nil || doc.State() != boundState || !reflect.DeepEqual(before, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) {
			t.Fatal("同Doc正式恢复失败或改变作者：", err)
		}
		if fresh.Scene.DocID != prepared.Scene.DocID || fresh.Scene.Revision != prepared.Scene.Revision || !reflect.DeepEqual(prepared.Scene.Objects, fresh.Scene.Objects) || len(fresh.Scene.Models) != len(prepared.Scene.Models) {
			t.Fatal("恢复改变文档、实例或完整模型目录")
		}
		check(fresh)
		for n, previous := range prepared.Scene.Models {
			current := fresh.Scene.Models[n]
			if previous.Key != current.Key || previous.SourceKey != current.SourceKey || previous.RuntimeSourceKey != current.RuntimeSourceKey || (previous.Definition == nil) != (current.Definition == nil) || previous.Definition != nil && previous.Definition.Info() != current.Definition.Info() {
				t.Fatal("恢复改变材质域、来源或目录顺序：", n)
			}
		}
	})
}
