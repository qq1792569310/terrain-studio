package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 只复制原材质给GEOS，保FX实际消费的MTLS0及原全部轨道；数值期望另读A独立oracle。
func r40SceneTXANBinary(t *testing.T, source []byte) []byte {
	t.Helper()
	if len(source) < 4 || string(source[:4]) != "MDLX" {
		t.Fatal("TXAN母本不是MDX")
	}
	result := []byte("MDLX")
	materials, geos := 0, 0
	for offset := 4; offset < len(source); {
		if len(source)-offset < 8 {
			t.Fatal("TXAN母本chunk头截断")
		}
		size := int(binary.LittleEndian.Uint32(source[offset+4:]))
		if size < 0 || size > len(source)-offset-8 {
			t.Fatal("TXAN母本chunk跨度越界")
		}
		tag := string(source[offset : offset+4])
		body := bytes.Clone(source[offset+8 : offset+8+size])
		switch tag {
		case "TXAN":
			t.Fatal("TXAN母本意外已有动画目录")
		case "MTLS":
			if len(body) < 48 || int(binary.LittleEndian.Uint32(body)) != len(body) || string(body[12:16]) != "LAYS" || binary.LittleEndian.Uint32(body[16:]) != 1 || binary.LittleEndian.Uint32(body[36:]) != ^uint32(0) || binary.LittleEndian.Uint32(body[40:]) != 0 {
				t.Fatal("TXAN母本不是单材质单非default层")
			}
			layer := bytes.Clone(body)
			binary.LittleEndian.PutUint32(layer[36:], 0)
			body = append(body, layer...)
			materials++
		case "GEOS":
			if len(body) < 4 || int(binary.LittleEndian.Uint32(body)) != len(body) {
				t.Fatal("TXAN母本不是单GEOS")
			}
			at := 4
			for _, section := range []struct {
				tag    string
				stride int
			}{{"VRTX", 12}, {"NRMS", 12}, {"PTYP", 4}, {"PCNT", 4}, {"PVTX", 2}, {"GNDX", 1}, {"MTGC", 4}, {"MATS", 4}} {
				if len(body)-at < 8 || string(body[at:at+4]) != section.tag {
					t.Fatal("TXAN母本GEOS子块不同", section.tag)
				}
				count := int(binary.LittleEndian.Uint32(body[at+4:]))
				if count < 0 || count > (len(body)-at-8)/section.stride {
					t.Fatal("TXAN母本GEOS子块越界")
				}
				at += 8 + count*section.stride
			}
			if len(body)-at < 44 || binary.LittleEndian.Uint32(body[at:]) != 0 {
				t.Fatal("TXAN母本材质索引或extent尾不同")
			}
			binary.LittleEndian.PutUint32(body[at:], 1)
			geos++
		}
		result = append(result, tag...)
		result = binary.LittleEndian.AppendUint32(result, uint32(len(body)))
		result = append(result, body...)
		offset += 8 + size
	}
	if materials != 1 || geos != 1 {
		t.Fatal("TXAN母本目录不唯一")
	}
	record := make([]byte, 4)
	for _, track := range []struct {
		tag    string
		values []uint32
	}{{"KTAT", []uint32{0, 0, 0}}, {"KTAS", []uint32{0x3f800000, 0x3f800000, 0x3f800000}}, {"KTAR", []uint32{0, 0, 0x3f800000, 0x3f800000}}} {
		record = append(record, track.tag...)
		for _, value := range []uint32{2, 1, ^uint32(0)} {
			record = binary.LittleEndian.AppendUint32(record, value)
		}
		for _, frame := range []uint32{0, 1000} {
			record = binary.LittleEndian.AppendUint32(record, frame)
			for _, value := range track.values {
				record = binary.LittleEndian.AppendUint32(record, value)
			}
		}
	}
	if len(record) != 156 {
		t.Fatal("TXAN独立wire跨度不同")
	}
	binary.LittleEndian.PutUint32(record, uint32(len(record)))
	result = append(result, "TXAN"...)
	result = binary.LittleEndian.AppendUint32(result, uint32(len(record)))
	return append(result, record...)
}

// 只消费事前冻结的独立算式，不从Sampler结果回填；此例与宿主原节点/标量轨无关。
func r40SceneMatrixGold(t *testing.T, game bool) [12]uint32 {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "tmp", "r40-game-txan-20261029", "a", "cpu-expected-r0.json"))
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		Cases []struct {
			ID                               string
			GameMatrixBits, LegacyMatrixBits []uint32
			Time                             struct{ Sequence, FrameMS int32 }
		}
	}
	if err = json.Unmarshal(raw, &oracle); err != nil {
		t.Fatal(err)
	}
	found := 0
	var out [12]uint32
	for _, entry := range oracle.Cases {
		if entry.ID != "http_rst_identity_trs" {
			continue
		}
		bits := entry.LegacyMatrixBits
		if game {
			bits = entry.GameMatrixBits
		}
		if len(bits) != len(out) || entry.Time.Sequence != 0 || entry.Time.FrameMS != 500 {
			t.Fatal("独立TXAN有限见证不完整")
		}
		copy(out[:], bits)
		found++
	}
	if found != 1 {
		t.Fatal("独立TXAN有限见证不唯一")
	}
	return out
}

func r40SceneCheckSample(t *testing.T, definition *mdx.ClassicDefinition, sample mdx.ClassicSample, gold [12]uint32) {
	t.Helper()
	geometry := definition.ExportGeometry()
	if len(geometry.Geosets) != 1 || geometry.Geosets[0].MaterialID != 1 || len(geometry.Materials) != 2 || len(geometry.Materials[1].Layers) != 1 || geometry.Materials[1].Layers[0].ID != 1 ||
		len(sample.Layers) != 2 || sample.Layers[1].LayerID != 1 || sample.Layers[1].TextureAnimationID != 0 || len(sample.TextureMatrices) != 1 || sample.TextureMatrices[0].TextureAnimationID != 0 {
		t.Fatal("真实GEOS未消费新材质的Layer1/TXAN0")
	}
	for index, value := range sample.TextureMatrices[0].Matrix {
		if math.Float32bits(value) != gold[index] {
			t.Fatalf("Layer1矩阵[%d]=%08x want=%08x", index, math.Float32bits(value), gold[index])
		}
	}
}

// 正式冷准备后接纳全部实际根；保R30/R39无水与schedule前提，不只补Native。
func r40ScenePrepared(t *testing.T) (*Prepared, *editdoc.Document) {
	t.Helper()
	base, previous := r39ScenePrepared(t)
	archiveBytes, err := os.ReadFile(previous.State().SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "r40-txan-scene.w3x")
	if err = os.WriteFile(path, archiveBytes, 0600); err != nil {
		t.Fatal(err)
	}
	archive, err := mpq.OpenRW(path)
	if err != nil {
		t.Fatal(err)
	}
	body := r40SceneTXANBinary(t, r39SceneSortBinary(t, false))
	for _, member := range []string{"models\\bad0.mdx", "models\\good0.mdx"} {
		if err = archive.Upsert(member, body); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err = previous.Close(); err != nil {
		t.Fatal(err)
	}
	rules, err := ReadOpenRulesWithProfile(context.Background(), path, base.GameDir, t.TempDir(), base.EditorProfile)
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	document, err := editdoc.Open(path, editdoc.OpenOptions{DocumentID: "r40-txan-scene", WorkDir: t.TempDir(), BrushRules: &rules, Random: random})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	prepared, err := PrepareWithProfile(context.Background(), document, base.GameDir, base.EditorProfile, nil)
	if err != nil || len(prepared.Scene.Objects) != 2 || prepared.Scene.NativePoints == nil || !prepared.TopologyReady() {
		t.Fatal("TXAN正式冷准备缺完整根", err)
	}
	if err = document.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = document.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal(err)
	}
	if prepared.Water != nil || prepared.Scene.Water != nil || prepared.Scene.WaterResources != nil {
		t.Fatal("无水母本意外带水根")
	}
	topology := prepared.Cliffs.Topology
	var materials *editdoc.MaterialUniverse
	if prepared.Ramp != nil {
		materials = prepared.Ramp.Universe
	}
	binding := editdoc.TerrainRuntimeBinding{DocID: prepared.Scene.DocID, Revision: prepared.Scene.Revision, Catalog: topology.Catalog, Surface: prepared.Cliffs.State, Materials: materials, ScheduleEnabled: prepared.RampReady(), Blight: prepared.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topology.Catalog.Info().Key, Height: topology.Height, SourceKey: [32]byte(topology.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}
	if err = document.BindTerrainRuntime(binding); err != nil {
		t.Fatal(err)
	}
	if prepared.SpecialUniverse != nil && prepared.SpecialUniverse.Universe != nil {
		if err = document.BindSpecialUniverse(prepared.Scene.DocID, prepared.Scene.Revision, prepared.SpecialUniverse.Universe, prepared.SpecialUniverse); err != nil {
			t.Fatal(err)
		}
	}
	accepted, err := document.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	prepared.Cliffs.State, prepared.Scene.Cliffs.State = accepted.Surface, accepted.Surface
	prepared.Blight.State, prepared.Scene.Blight.State = accepted.Blight, accepted.Blight
	return prepared, document
}

func r40SceneSample(t *testing.T, asset render.ModelAsset, game bool) {
	t.Helper()
	input := mdx.ClassicSampleInput{Time: mdx.ClassicTime{Sequence: 0, FrameMS: 500, GlobalElapsedMS: 900}, InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Opacity: 255}
	input = r34ImportScalarInput(t, asset.Definition, input)
	key, err := asset.Definition.PrepareSampleKey(input)
	if err != nil {
		t.Fatal(err)
	}
	sample, err := asset.Definition.NewSampler().Sample(input)
	if err != nil {
		t.Fatal("正式资源未到TXAN实际Sampler", err)
	}
	r40SceneCheckSample(t, asset.Definition, sample, r40SceneMatrixGold(t, game))
	again, err := asset.Definition.PrepareSampleKey(input)
	if err != nil || !key.Equivalent(again) {
		t.Fatal("同完整资源的TXAN proof不等价", err)
	}
}

func TestR40SceneGameTXANResourceIdentity(t *testing.T) {
	t.Run("formal_m3_sources_canonical_cache_and_pure_fx", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, withTXAN := range []bool{false, true} {
				body := r39SceneSortBinary(t, mixed)
				if withTXAN {
					body = r40SceneTXANBinary(t, body)
				}
				i, _ := r3Importer(resourceMap{"txan.mdx": body, "a.blp": fixtureMips(), "b.blp": fixtureMips()})
				game, err := i.model(&Profile{Path: "txan.mdx"})
				if err != nil || game.Definition == nil {
					t.Fatal("正式Game TXAN装配失败", err)
				}
				legacy, err := i.modelRequest(&Profile{Path: "txan.mdx"}, true)
				if err != nil || legacy.Definition == nil {
					t.Fatal(err)
				}
				wantLegacy, wantGame := r39SceneFullKeys(body)
				if game.Definition.Info().Key != wantGame || legacy.Definition.Info().Key != wantLegacy || game.Key == legacy.Key || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.RuntimeSourceKey != legacy.RuntimeSourceKey ||
					mixed && (game.PRE2 == nil || game.Ribbon == nil || game.PRE2.Info().Key != legacy.PRE2.Info().Key || game.Ribbon.Info().Key != legacy.Ribbon.Info().Key) {
					t.Fatal("M3/canonical或同raw物理FX身份不同")
				}
				source := r38SceneProtocol("game-geos-material-source-v3", legacy.SourceKey)
				source = r38SceneProtocol("game-geos-scalar-source-v1", source)
				source = r38SceneProtocol("game-model-node-arithmetic-source-v7", source)
				if game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.LogicalSourceKey(source), mixed), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) {
					t.Fatal("正式M3逻辑源未同步")
				}
				for cache, cached := range i.modelCache {
					if cached.Definition != nil && cached.Definition.Info().MaterialDomain == mdx.ClassicMaterialGameD3D9 && !strings.HasSuffix(cache, "|material=game-d3d9-v3|scalar=game|node=game-arithmetic-v7") {
						t.Fatal("TXAN仍借旧材质cache", cache)
					}
				}
				warm, err := i.model(&Profile{Path: "txan.mdx"})
				if err != nil || warm.Definition != game.Definition || warm.Key != game.Key || warm.SourceKey != game.SourceKey {
					t.Fatal("M3同域缓存未保完整身份", err)
				}
				if withTXAN {
					r40SceneSample(t, game, true)
					r40SceneSample(t, legacy, false)
				}
			}
		}
		row := r13ShoreRow()
		row["shoredir"], row["shoresfile"], row["shoreocfile"], row["shoreicfile"] = "shore", "txan", "txan", "txan"
		row["shoresvar"], row["shoreocvar"], row["shoreicvar"] = "1", "1", "1"
		files := r13ShoreFiles(row)
		files["shore\\txan\\txan0.mdl"], files["a.blp"], files["b.blp"] = r40SceneTXANBinary(t, r39SceneSortBinary(t, true)), fixtureMips(), fixtureMips()
		i, _ := r32ShoreImporter(files)
		prepared := r5WaterPrepared()
		if err := i.prepareWaterAndShore(prepared, nil); err != nil || prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("真实Game岸浪TXAN未准备", err)
		}
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != ShoreSlotReady {
				t.Fatal("TXAN三族未保完整声明槽")
			}
			r40SceneSample(t, family.Slots[0].Asset, true)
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
			if len(i.modelCache) != 1 {
				t.Fatal("TXAN语义拆了纯FX物理view")
			}
		}
	})
	t.Run("current_semantics_warm_rebind_and_rejected_sources", func(t *testing.T) {
		prepared, document := r40ScenePrepared(t)
		before := document.State()
		fresh, err := PrepareRecovery(context.Background(), document, prepared)
		if err != nil || !SameResources(prepared, fresh) || document.State() != before {
			t.Fatal("完整M3根未完成同Doc恢复", err)
		}
		for _, model := range fresh.Scene.Models {
			r40SceneSample(t, model, true)
		}
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		bad.Scene.Models[0].SourceKey[0] ^= 0x80
		if err = retainModelSourceOrder(prepared, &bad); err == nil || !SameResources(prepared, fresh) {
			t.Fatal("M3来源漂移被接纳或污染旧目录")
		}
		body := r40SceneTXANBinary(t, r39SceneSortBinary(t, false))
		legacy, err := mdx.CompileClassic(body, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		bad.Scene.Models[0].Definition = legacy
		if err = retainModelSourceOrder(prepared, &bad); err == nil || document.State() != before {
			t.Fatal("不同FullKey/typed定义被恢复")
		}
		for _, broken := range []string{"raw", "coordinate", "texture"} {
			input := bytes.Clone(body)
			files := resourceMap{"bad.mdx": input, "a.blp": fixtureMips(), "b.blp": fixtureMips()}
			if broken == "raw" {
				for at := 4; at < len(input); {
					size := int(binary.LittleEndian.Uint32(input[at+4:]))
					if string(input[at:at+4]) == "TXAN" {
						binary.LittleEndian.PutUint32(input[at+32:], 0x7f800000)
					}
					at += 8 + size
				}
			} else if broken == "coordinate" {
				for at := 4; at < len(input); {
					size := int(binary.LittleEndian.Uint32(input[at+4:]))
					if string(input[at:at+4]) == "MTLS" {
						first := int(binary.LittleEndian.Uint32(input[at+8:]))
						binary.LittleEndian.PutUint32(input[at+8+first+40:], 99)
					}
					at += 8 + size
				}
			} else {
				delete(files, "a.blp")
				delete(files, "b.blp")
			}
			i, _ := r3Importer(files)
			cost := i.modelBank().cost
			if _, err = i.model(&Profile{Path: "bad.mdx"}); err == nil || i.modelBank().cost != cost || len(i.modelCache) != 0 {
				t.Fatal("坏实际输入被fallback或污染冷候选", broken, err)
			}
		}
	})
}
