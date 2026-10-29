package sceneimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 独立遍历固定合法MDX结构，只补丁首层和主extent，不调用被测中心核。
func r39SceneSortBinary(t *testing.T, mixed bool) []byte {
	t.Helper()
	raw := bytes.Clone(r38SceneBinary(t, mixed))
	geos, materials := 0, 0
	for offset := 4; offset < len(raw); {
		if len(raw)-offset < 8 {
			t.Fatal("排序源chunk头截断")
		}
		size := int(binary.LittleEndian.Uint32(raw[offset+4:]))
		if size < 0 || size > len(raw)-offset-8 {
			t.Fatal("排序源chunk跨度越界")
		}
		body := raw[offset+8 : offset+8+size]
		switch string(raw[offset : offset+4]) {
		case "MTLS":
			if len(body) < 28 || string(body[12:16]) != "LAYS" {
				t.Fatal("排序源材质层目录不同")
			}
			binary.LittleEndian.PutUint32(body[24:], 2)
			materials++
		case "GEOS":
			if len(body) < 4 || int(binary.LittleEndian.Uint32(body)) != len(body) {
				t.Fatal("排序源必须只有一个完整GEOS记录")
			}
			at := 4
			for _, section := range []struct {
				tag    string
				stride int
			}{{"VRTX", 12}, {"NRMS", 12}, {"PTYP", 4}, {"PCNT", 4}, {"PVTX", 2}, {"GNDX", 1}, {"MTGC", 4}, {"MATS", 4}} {
				if len(body)-at < 8 || string(body[at:at+4]) != section.tag {
					t.Fatal("排序源GEOS子块顺序不同", section.tag)
				}
				count := int(binary.LittleEndian.Uint32(body[at+4:]))
				if count < 0 || count > (len(body)-at-8)/section.stride {
					t.Fatal("排序源GEOS子块跨度越界", section.tag)
				}
				at += 8 + count*section.stride
			}
			if len(body)-at < 44 {
				t.Fatal("排序源缺主extent完整尾")
			}
			for _, valueOffset := range []int{at + 16, at + 20, at + 24, at + 28, at + 32, at + 36} {
				if binary.LittleEndian.Uint32(body[valueOffset:])&0x7f800000 == 0x7f800000 {
					t.Fatal("排序母本extent不是finite输入")
				}
			}
			binary.LittleEndian.PutUint32(body[at+16:], 0x7f7fffff)
			binary.LittleEndian.PutUint32(body[at+28:], 0x7f7fffff)
			geos++
		}
		offset += 8 + size
	}
	if geos != 1 || materials != 1 {
		t.Fatal("排序补丁没有唯一实际源", geos, materials)
	}
	return raw
}

// 身份只对自造内存源按冻结协议求值，不对磁盘文件计算hash。
func r39SceneFullKeys(raw []byte) (legacy, game mdx.ClassicDefinitionKey) {
	source := sha256.Sum256(raw)
	var base [38]byte
	copy(base[:32], source[:])
	binary.LittleEndian.PutUint32(base[32:], 1)
	base[36], base[37] = byte(mdx.ClassicBinaryMDX), byte(mdx.ClassicKKWEEditorD3D8)
	legacy = sha256.Sum256(base[:])
	material := sha256.Sum256(append(base[:], 1))
	m2 := r38SceneProtocol("classic-game-material-definition-v2", material)
	// 先保留R39独立M2协议，再包当前M3；不能从旧N2完整键外包。
	m3 := r38SceneProtocol("classic-game-material-definition-v3", m2)
	s1 := r38SceneProtocol("classic-game-scalar-definition-v1", m3)
	game = r38SceneProtocol("classic-game-node-arithmetic-definition-v2", s1)
	return
}

func r39SceneCheckCenter(t *testing.T, model render.ModelAsset) {
	t.Helper()
	if model.Definition == nil {
		t.Fatal("正式排序资源没有Classic定义")
	}
	geometry := model.Definition.ExportGeometry()
	if len(geometry.Geosets) != 1 || !geometry.Geosets[0].HasSortCenter || math.Float32bits(geometry.Geosets[0].SortCenter[0]) != 0x7f800000 {
		t.Fatal("有限raw的主中点溢出没有进入实际Game几何")
	}
	if len(geometry.Materials) != 1 || len(geometry.Materials[0].Layers) == 0 || geometry.Materials[0].Layers[0].FilterMode != 2 {
		t.Fatal("正式排序源未到首透明层")
	}
}

func r39ScenePrepared(t *testing.T) (*Prepared, *editdoc.Document) {
	t.Helper()
	_, gameDir, files := r27ColdDocument(t, r27DirectionalBinary(t))
	body := r39SceneSortBinary(t, false)
	files[`models\bad0.mdx`], files[`models\good0.mdx`], files["a.blp"] = bytes.Clone(body), bytes.Clone(body), fixtureMips()
	path := filepath.Join(t.TempDir(), "r39-sort-source.w3x")
	r8Archive(t, path, files)
	rules, err := ReadOpenRules(context.Background(), path, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	document, err := editdoc.Open(path, editdoc.OpenOptions{DocumentID: "r39-sort-source", WorkDir: t.TempDir(), BrushRules: &rules, Random: random})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	prepared, err := Prepare(context.Background(), document, gameDir, nil)
	if err != nil || len(prepared.Scene.Objects) != 2 {
		t.Fatal("有限源溢出没有完成正式冷准备", err)
	}
	for _, model := range prepared.Scene.Models {
		r39SceneCheckCenter(t, model)
	}
	// 同Doc恢复沿正式宿主接纳顺序读取Native根，不绕过恢复资格门。
	if prepared.Scene.NativePoints == nil {
		t.Fatal("正式冷准备缺少Native运行根")
	}
	if err = document.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
		t.Fatal("绑定Native运行根：", err)
	}
	if err = document.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal("绑定同版寻路规则：", err)
	}
	// 完整拓扑恢复还读取已接纳TerrainRuntime；沿R30合法冷安装闭合全部根。
	if prepared.TopologyReady() {
		if prepared.Water != nil || prepared.Scene.Water != nil || prepared.Scene.WaterResources != nil {
			t.Fatal("冷夹具意外具有水根")
		}
		topology := prepared.Cliffs.Topology
		var materials *editdoc.MaterialUniverse
		if prepared.Ramp != nil {
			materials = prepared.Ramp.Universe
		}
		binding := editdoc.TerrainRuntimeBinding{DocID: prepared.Scene.DocID, Revision: prepared.Scene.Revision, Catalog: topology.Catalog, Surface: prepared.Cliffs.State, Materials: materials, ScheduleEnabled: prepared.RampReady(), Blight: prepared.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topology.Catalog.Info().Key, Height: topology.Height, SourceKey: [32]byte(topology.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}
		if err = document.BindTerrainRuntime(binding); err != nil {
			t.Fatal("绑定同版地形运行根：", err)
		}
		if prepared.SpecialUniverse != nil && prepared.SpecialUniverse.Universe != nil {
			if err = document.BindSpecialUniverse(prepared.Scene.DocID, prepared.Scene.Revision, prepared.SpecialUniverse.Universe, prepared.SpecialUniverse); err != nil {
				t.Fatal("绑定同版特殊对象资源：", err)
			}
		}
		runtime, readErr := document.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
		if readErr != nil {
			t.Fatal("读取接纳的同版地形运行根：", readErr)
		}
		prepared.Cliffs.State, prepared.Scene.Cliffs.State = runtime.Surface, runtime.Surface
		prepared.Blight.State, prepared.Scene.Blight.State = runtime.Blight, runtime.Blight
	}
	return prepared, document
}

func TestR39SceneGameGEOSSortKeyIdentity(t *testing.T) {
	t.Run("formal_sources_material_v2_cache_and_ieee_center", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			body := r39SceneSortBinary(t, mixed)
			i, _ := r3Importer(resourceMap{"sort.mdx": body, "a.blp": fixtureMips(), "b.blp": fixtureMips()})
			game, err := i.model(&Profile{Path: "sort.mdx"})
			if err != nil {
				t.Fatal("正式Game排序资源被拒绝", err)
			}
			r39SceneCheckCenter(t, game)
			legacy, err := i.modelRequest(&Profile{Path: "sort.mdx"}, true)
			if err != nil || legacy.Definition == nil {
				t.Fatal("Legacy资源准入被本轮扩大拒绝", err)
			}
			wantLegacy, wantGame := r39SceneFullKeys(body)
			if legacy.Definition.Info().Key != wantLegacy || game.Definition.Info().Key != wantGame || game.Definition.Info().CompilerABI != 1 ||
				game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.RuntimeSourceKey != legacy.RuntimeSourceKey || game.Key == legacy.Key {
				t.Fatal("M2完整键或既有共享身份未闭合")
			}
			if legacy.Definition.ExportGeometry().Geosets[0].HasSortCenter {
				t.Fatal("Legacy中心资格被派生Inf放宽")
			}
			m3 := r38SceneProtocol("game-geos-material-source-v3", legacy.SourceKey)
			s1 := r38SceneProtocol("game-geos-scalar-source-v1", m3)
			wantSource := r38SceneProtocol("game-model-node-arithmetic-source-v3", s1)
			if game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.LogicalSourceKey(wantSource), mixed), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) || game.NodeDomain != mdx.ClassicNodeGameArithmetic || mixed && (game.PRE2 == nil || game.Ribbon == nil) {
				t.Fatal("正式逻辑源或完整消费者未承接M2")
			}
			for key, cached := range i.modelCache {
				if cached.Definition != nil && cached.Definition.Info().MaterialDomain == mdx.ClassicMaterialGameD3D9 && !strings.HasSuffix(key, "|material=game-d3d9-v3|scalar=game|node=game-arithmetic-v3") {
					t.Fatal("Game缓存仍用旧材质语义", key)
				}
			}
			warm, err := i.model(&Profile{Path: "sort.mdx"})
			if err != nil || warm.Definition != game.Definition || warm.Key != game.Key || warm.SourceKey != game.SourceKey {
				t.Fatal("同域warm未保M2完整资源", err)
			}
		}
		row := r13ShoreRow()
		row["shoredir"], row["shoresfile"], row["shoresvar"] = "shore", "sort", "1"
		files := r13ShoreFiles(row)
		files[`shore\sort\sort0.mdl`], files["a.blp"], files["b.blp"] = r39SceneSortBinary(t, true), fixtureMips(), fixtureMips()
		i, _ := r32ShoreImporter(files)
		prepared := r5WaterPrepared()
		if err := i.prepareWaterAndShore(prepared, nil); err != nil || prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("Game派生源中心未到正式岸浪目录", err)
		}
		r39SceneCheckCenter(t, prepared.Shore.Families[0].Slots[0].Asset)
	})
	t.Run("current_semantics_warm_rebind_and_pure_fx_views", func(t *testing.T) {
		prepared, document := r39ScenePrepared(t)
		before := document.State()
		fresh, err := PrepareRecovery(context.Background(), document, prepared)
		if err != nil || !SameResources(prepared, fresh) || document.State() != before {
			t.Fatal("新源中心未完成同Doc fresh恢复", err)
		}
		for _, model := range fresh.Scene.Models {
			r39SceneCheckCenter(t, model)
		}
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		bad.Scene.Models[0].SourceKey[0] ^= 0x80
		if err = retainModelSourceOrder(prepared, &bad); err == nil || !SameResources(prepared, fresh) {
			t.Fatal("来源漂移被恢复或污染原当前目录")
		}
		for _, gameFirst := range []bool{false, true} {
			i, _ := r3Importer(r16ResourceFiles([]byte(r13ResourceFX)))
			first, err := r30Load(t, i, gameFirst, "ribbon.mdl")
			if err != nil {
				t.Fatal(err)
			}
			cost, billed, directories := i.modelBank().cost, maps.Clone(i.modelBank().billed), maps.Clone(i.modelBank().directories)
			second, err := r30Load(t, i, !gameFirst, "ribbon.mdl")
			if err != nil {
				t.Fatal(err)
			}
			r37CheckFXViews(t, first, second)
			r37CheckViewDirectoryCost(t, i, cost, billed, directories)
			game, err := r30Load(t, i, true, "ribbon.mdl")
			if err != nil || len(i.modelCache) != 1 {
				t.Fatal("M2升级拆了纯FX canonical槽", err)
			}
			for _, canonical := range i.modelCache {
				if canonical.NodeDomain != mdx.ClassicNodeLegacy || canonical.VisibilityDomain != mdx.PRE2VisibilityLegacy || canonical.Definition != nil || game.Key != canonical.Key || game.PRE2 != canonical.PRE2 || game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v3", canonical.SourceKey)), true), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) {
					t.Fatal("纯FX view被错误包装M2或改变物理正文")
				}
			}
		}
	})
}
