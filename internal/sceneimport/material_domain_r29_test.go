package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 基于已有合法UVAS模型，只改首层四个固定字段，不用待测编译器生成输入。
func r29ImportLayer(t *testing.T, shading, coord, txan uint32) []byte {
	t.Helper()
	source := r3SourceModel()
	chunk := bytes.Index(source, []byte("MTLS"))
	if chunk < 0 || chunk+8+12+8+28 > len(source) || string(source[chunk+20:chunk+24]) != "LAYS" {
		t.Fatal("原冷模型缺少预期材质层")
	}
	layer := chunk + 8 + 12 + 8
	binary.LittleEndian.PutUint32(source[layer+8:], shading)
	binary.LittleEndian.PutUint32(source[layer+16:], txan)
	binary.LittleEndian.PutUint32(source[layer+20:], coord)
	binary.LittleEndian.PutUint32(source[layer+24:], 0x3f800000)
	return source
}

// 混合源Game完整逻辑源：材质→标量→节点→PRE2可见性→RIBB可见性／标量／图集槽，同classic_resources.go包装顺序。
func r29SceneGameSource(legacy render.LogicalSourceKey) render.LogicalSourceKey {
	return r29SceneGameFXSource(render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy)))
}

// 纯效果Game节点view：canonical源外包节点及PRE2／RIBB策略（gameNodeFXView）。
func r29SceneGameFXSource(base render.LogicalSourceKey) render.LogicalSourceKey {
	return r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.GameClassicNodeSourceKey(base), true), true), true), true)
}

func TestR29SceneImportGameDefaultUVResourceDomainsAndRecovery(t *testing.T) {
	t.Run("同源双域与不同替换声明", func(t *testing.T) {
		source := r16ResourceSource(true, true, 2)
		i, _ := r3Importer(r16ResourceFiles(source))
		load := func(game, replace bool) render.ModelAsset {
			t.Helper()
			p := Profile{Path: "ribbon.mdl"}
			if replace {
				p.TextureID, p.TextureFile = 31, "replacement.tga"
			}
			var model render.ModelAsset
			var err error
			if game {
				model, err = i.model(&p)
			} else {
				model, err = i.modelRequest(&p, true)
			}
			if err != nil || model.Definition == nil || model.PRE2 == nil || model.Ribbon == nil {
				t.Fatal("真实共享loader未准备完整混合源：", game, replace, err)
			}
			return model
		}
		legacy, game := load(false, false), load(true, false)
		legacyReplace, gameReplace := load(false, true), load(true, true)
		for _, pair := range [][2]render.ModelAsset{{legacy, game}, {legacyReplace, gameReplace}} {
			li, gi := pair[0].Definition.Info(), pair[1].Definition.Info()
			// 54ce4c6（R34）／f463afc（R37）起Game完整逻辑源依次包材质、标量、节点及PRE2／RIBB策略；Game RIBB另持域内结果，只比物理Key。
			if li.MaterialDomain != mdx.ClassicMaterialLegacy || gi.MaterialDomain != mdx.ClassicMaterialGameD3D9 || li.SharedKey != gi.SharedKey || li.Key == gi.Key || pair[0].Key == pair[1].Key || pair[0].SourceKey == pair[1].SourceKey || pair[1].SourceKey != r29SceneGameSource(pair[0].SourceKey) || pair[0].RuntimeSourceKey != pair[1].RuntimeSourceKey || pair[0].PRE2.Info() != pair[1].PRE2.Info() || pair[0].Ribbon.Info().Key != pair[1].Ribbon.Info().Key || !reflect.DeepEqual(pair[0].Textures, pair[1].Textures) {
				t.Fatal("完整材质身份、共同正文或物理效果源混淆")
			}
		}
		if legacy.SourceKey == legacyReplace.SourceKey || game.SourceKey == gameReplace.SourceKey || legacy.RuntimeSourceKey != legacyReplace.RuntimeSourceKey || game.SourceKey == r29SceneGameSource(legacyReplace.SourceKey) {
			t.Fatal("同物理源的不同替换声明被错误配对")
		}
		again := load(true, false)
		if again.Definition != game.Definition || again.Key != game.Key || again.SourceKey != game.SourceKey {
			t.Fatal("相同Game请求没有命中自己的冷缓存")
		}
		previous := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{legacy, game, legacyReplace, gameReplace}}}
		fresh := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{gameReplace, legacyReplace, game, legacy}}}
		if err := retainModelSourceOrder(previous, fresh); err != nil {
			t.Fatal("同Doc双域目录无法恢复：", err)
		}
		for n, want := range previous.Scene.Models {
			if fresh.Scene.Models[n].Key != want.Key || fresh.Scene.Models[n].SourceKey != want.SourceKey || fresh.Scene.Models[n].Definition.Info() != want.Definition.Info() {
				t.Fatal("恢复改变完整来源顺序或定义", n)
			}
		}
		fresh.Scene.Models[1].Definition = legacy.Definition
		if err := retainModelSourceOrder(previous, fresh); err == nil {
			t.Fatal("同Doc目录允许Game资产换成Legacy定义")
		}
	})

	t.Run("纯效果跨域仍共享原缓存和物理源", func(t *testing.T) {
		for _, gameFirst := range []bool{false, true} {
			i, _ := r3Importer(r16ResourceFiles(r16ResourceSource(true, false, 1)))
			load := func(game bool) render.ModelAsset {
				t.Helper()
				p := Profile{Path: "ribbon.mdl"}
				var m render.ModelAsset
				var e error
				if game {
					m, e = i.model(&p)
				} else {
					m, e = i.modelRequest(&p, true)
				}
				if e != nil || m.Definition != nil || m.PRE2 == nil || m.Ribbon == nil {
					t.Fatal("纯效果前置未准备：", e)
				}
				return m
			}
			first := load(gameFirst)
			cost := i.modelBank().cost
			second := load(!gameFirst)
			game, legacy := first, second
			if !gameFirst {
				game, legacy = second, first
			}
			// f463afc起Game请求返回独立节点策略view：逻辑源另包一层并另登记目录；PRE2／RIBB正文与冷缓存仍共享，不重复计正文。
			body := legacy.PRE2.Info().RetainedBytes + legacy.Ribbon.Info().RetainedBytes
			grown := i.modelBank().cost.RetainedBytes - cost.RetainedBytes
			if first.Key != second.Key || game.SourceKey != r29SceneGameFXSource(legacy.SourceKey) || first.RuntimeSourceKey != second.RuntimeSourceKey || first.PRE2 != second.PRE2 || first.Ribbon != second.Ribbon || len(i.modelCache) != 1 || grown >= body {
				t.Fatal("纯效果因无关材质域重复构造或重复计正文", gameFirst, grown, body)
			}
		}
	})

	t.Run("有效默认输入与坏引用隔离", func(t *testing.T) {
		cases := []struct {
			name                 string
			shading, coord, txan uint32
			wantTXAN             int32
		}{{"Sphere", 2, 99, ^uint32(1), -2}, {"普通MAX", 0, ^uint32(0), 3, 3}}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				files := r3ModelFiles()
				files[`models\tree0.mdx`] = r29ImportLayer(t, tc.shading, tc.coord, tc.txan)
				i, _ := r3Importer(files)
				if _, err := i.modelRequest(&Profile{Path: `models\tree.mdx`}, false); err == nil {
					t.Fatal("Legacy错误接受此默认输入")
				}
				p := Profile{Path: `models\tree.mdx`}
				model, err := i.model(&p)
				if err != nil || model.Definition == nil || model.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || model.Definition.Info().DefaultUVBytes != 24 || !strings.EqualFold(p.Path, "models/tree0.mdx") {
					t.Fatal("Game默认输入未从首选源准备：", p, err)
				}
				g := model.Definition.ExportGeometry()
				if len(g.Geosets) != 1 || len(g.Geosets[0].UVSets) != 1 || len(g.Materials) != 1 || len(g.Materials[0].Layers) != 1 || g.Materials[0].Layers[0].Shading != tc.shading || g.Materials[0].Layers[0].CoordID != tc.coord || g.Materials[0].Layers[0].TextureAnimationID != tc.wantTXAN {
					t.Fatal("默认输入篡改原始层或UVAS正文")
				}
			})
		}
		files := r3ModelFiles()
		files[`models\seed.mdx`] = r3SourceModel()
		files[`models\bad0.mdx`] = r29ImportLayer(t, 0, 3, ^uint32(0))
		files[`models\bad.mdx`] = r3SourceModel()
		tracked := &r27TrackedMap{files: files}
		i, client := r3Importer(files)
		i.doc = tracked
		client.files[`models\bad0.mdx`] = r3SourceModel()
		seed, err := i.model(&Profile{Path: `models\seed.mdx`})
		if err != nil {
			t.Fatal("合法前驱无法准备：", err)
		}
		i.registerModel(seed)
		bank := i.modelBank()
		cost, billed, directories := bank.cost, maps.Clone(bank.billed), maps.Clone(bank.directories)
		models, order, cache := maps.Clone(i.models), slices.Clone(i.modelOrder), maps.Clone(i.modelCache)
		textures, textureCache := maps.Clone(i.textures), maps.Clone(i.textureCache)
		sources, consumers := maps.Clone(i.sources), maps.Clone(i.modelConsumer)
		reads := client.reads
		tracked.sizes, tracked.reads = nil, nil
		bad := Profile{Path: `models\bad.mdx`}
		before := bad
		if _, err = i.model(&bad); err == nil || bad != before || client.reads != reads || !reflect.DeepEqual(tracked.reads, []string{`models\bad0.mdx`}) {
			t.Fatal("真正消费的坏UV引用未拒绝或回退了其它候选：", err, tracked.reads)
		}
		if bank.cost != cost || !reflect.DeepEqual(bank.billed, billed) || !reflect.DeepEqual(bank.directories, directories) || !reflect.DeepEqual(i.models, models) || !reflect.DeepEqual(i.modelOrder, order) || !reflect.DeepEqual(i.modelCache, cache) || !reflect.DeepEqual(i.textures, textures) || !reflect.DeepEqual(i.textureCache, textureCache) || !reflect.DeepEqual(i.sources, sources) || !reflect.DeepEqual(i.modelConsumer, consumers) {
			t.Fatal("坏引用污染原来源、模型、纹理或资源信用")
		}
		if _, err = i.model(&Profile{Path: `models\tree.mdx`}); err != nil {
			t.Fatal("坏源失败后其它合法实例不可准备：", err)
		}
		missingUV := r29ImportLayer(t, 2, 99, ^uint32(1))
		at := bytes.Index(missingUV, []byte("UVAS"))
		if at < 0 {
			t.Fatal("合法源缺UVAS前置")
		}
		copy(missingUV[at:at+4], "FAIL")
		if _, err = mdx.ParseSource(missingUV); err == nil {
			t.Fatal("共享reader接受缺失UVAS的普通GEOS")
		}
	})

	t.Run("正式准备和同Doc恢复保作者与两种默认输入", func(t *testing.T) {
		_, gameDir, files := r27ColdDocument(t, r27DirectionalBinary(t))
		_, initial := r9ColdFiles(t, r9DefaultRaw())
		files[`models\bad0.mdx`] = r29ImportLayer(t, 2, 99, ^uint32(1))
		files[`models\good0.mdx`] = r29ImportLayer(t, 0, ^uint32(0), 3)
		// 正式宿主在Open前读取同一包的规则，再以该规则建立作者文档。
		mapPath := filepath.Join(t.TempDir(), "r29-default-uv.w3x")
		r8Archive(t, mapPath, files)
		rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
		if err != nil {
			t.Fatal("打开前读取真实规则：", err)
		}
		random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
		if err != nil {
			t.Fatal(err)
		}
		doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: initial.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &rules, Random: random})
		if err != nil {
			t.Fatal("以同源规则打开作者文档：", err)
		}
		t.Cleanup(func() { _ = doc.Close() })
		beforeState := doc.State()
		before := doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})
		if len(before) != 2 {
			t.Fatal("真实冷输入没有两条作者记录")
		}
		reached := false
		prepared, err := Prepare(context.Background(), doc, gameDir, func(stage string) {
			if stage == "解析普通模型定义" {
				reached = true
			}
		})
		if !reached || err != nil || prepared == nil {
			t.Fatal("真实普通Prepare未完成：", reached, err)
		}
		if prepared.Rules.ID != rules.ID {
			t.Fatal("打开前规则与真实Prepare规则来源不同")
		}
		ids := [][4]byte{{'B', '0', '2', '7'}, {'G', '0', '2', '7'}}
		for _, id := range ids {
			profile, ready := prepared.FindProfile(id, 0)
			if !ready || !profile.Ready || !profile.Editable || profile.Error != "" || profile.Asset == (render.AssetKey{}) || profile.ModelSourceKey == (render.LogicalSourceKey{}) {
				t.Fatal("默认UV的真实profile未达到作者资格：", profile)
			}
			found := false
			for _, asset := range prepared.Scene.Models {
				if asset.Key == profile.Asset && asset.SourceKey == profile.ModelSourceKey {
					found = asset.Definition != nil && asset.Definition.Info().MaterialDomain == mdx.ClassicMaterialGameD3D9 && asset.Definition.Info().DefaultUVBytes == 24
				}
			}
			if !found {
				t.Fatal("profile没有绑定对应Game材质域的真实资源：", id)
			}
		}
		if doc.State() != beforeState || !reflect.DeepEqual(before, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) || len(prepared.Placements) != 2 || len(prepared.Scene.Objects) != 2 {
			t.Fatal("准备过程更改作者或漏实例")
		}
		// 正式宿主先接纳冷Native根和寻路；有完整拓扑时再绑定同版地形根。
		if prepared.Scene.NativePoints == nil {
			t.Fatal("真实冷准备缺少Native运行根")
		}
		if err = doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
			t.Fatal("绑定Native运行根：", err)
		}
		if err = doc.BindPathingRules(prepared.PathingRules); err != nil {
			t.Fatal("绑定同版寻路：", err)
		}
		if prepared.TopologyReady() {
			// R9表缺cells等必需字段，且原格点无水旗；此夹具没有水运行根。
			if prepared.Water != nil || prepared.Scene.Water != nil || prepared.Scene.WaterResources != nil {
				t.Fatal("冷夹具意外产生了未绑定的普通水根")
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
		if len(fresh.Scene.Models) != len(prepared.Scene.Models) {
			t.Fatal("恢复改变完整模型目录")
		}
		for n, previous := range prepared.Scene.Models {
			current := fresh.Scene.Models[n]
			if previous.Key != current.Key || previous.SourceKey != current.SourceKey || previous.RuntimeSourceKey != current.RuntimeSourceKey || previous.Definition == nil != (current.Definition == nil) || previous.Definition != nil && previous.Definition.Info() != current.Definition.Info() {
				t.Fatal("恢复改变域、来源或目录顺序：", n)
			}
		}
	})
}
