package sceneimport

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r41SceneConsumer struct {
	ID, SourceBase64                string
	Bytes                           int
	HasGeometry, HasPRE2, HasRibbon bool
	GameVisible                     bool
	Sequence, FrameMS               int32
	GlobalElapsedMS                 uint32
}

// 期望source只读A事前独立容器，不以待测编译器结果回填。
func r41SceneSource(t *testing.T, id string) ([]byte, r41SceneConsumer) {
	t.Helper()
	filename := filepath.Join("..", "..", "tmp", "r41-game-pre2-visibility-20261029", "a", "cpu-expected-r0.json")
	before, err := os.Stat(filename)
	if err != nil || before.Size() != 107977 || before.ModTime().UnixNano() != 1793241244450467600 {
		t.Fatal("独立CPU oracle的事前大小／mtime不同", err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		SchemaVersion int
		Policy        string
		ConsumerCases []r41SceneConsumer
	}
	if err = json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filename)
	if err != nil || after.Size() != before.Size() || after.ModTime() != before.ModTime() || expected.SchemaVersion != 1 || expected.Policy != "r41-game-pre2-visibility-independent-r0" || len(expected.ConsumerCases) != 13 {
		t.Fatal("独立CPU oracle加载漂移或schema不同", err)
	}
	found := 0
	var result []byte
	var entry r41SceneConsumer
	for _, candidate := range expected.ConsumerCases {
		if candidate.ID != id {
			continue
		}
		result, err = base64.StdEncoding.Strict().DecodeString(candidate.SourceBase64)
		if err != nil || len(result) != candidate.Bytes || !candidate.HasPRE2 || !candidate.GameVisible || candidate.Sequence != 0 || candidate.FrameMS != 1 {
			t.Fatal("独立PRE2正式source的字节／时间前置不同", id, err)
		}
		entry, found = candidate, found+1
	}
	if found != 1 || !bytes.HasPrefix(result, []byte("MDLX")) {
		t.Fatal("独立PRE2正式source不唯一或非MDX", id)
	}
	return result, entry
}

func r41SceneVisibilitySource(base render.LogicalSourceKey, hasPRE2 bool) render.LogicalSourceKey {
	if !hasPRE2 {
		return base
	}
	return render.LogicalSourceKey(r38SceneProtocol("game-pre2-visibility-source-v1", base))
}

func r41SceneFiles(t *testing.T, body []byte) resourceMap {
	t.Helper()
	model, err := mdx.ParseSource(body)
	if err != nil || len(model.ParticleEmitters2) != 1 {
		t.Fatal("独立源没有唯一实际PRE2", err)
	}
	files := resourceMap{"visibility.mdx": bytes.Clone(body)}
	for _, texture := range model.Textures {
		name := strings.ReplaceAll(texture.Path, "\\", "/")
		if name == "" {
			t.Fatal("独立source必须显式给纹理来源")
		}
		name = strings.TrimSuffix(name, path.Ext(name)) + ".tga"
		name = strings.ToLower(strings.ReplaceAll(name, "/", "\\"))
		files[name] = r5WaterTGA(1, 1, []byte{255, 255, 255, 255})
	}
	return files
}

// Native、Pathing及完整Terrain/Special根接纳后才恢复，并保真实双policy。
func r41ScenePrepared(t *testing.T, body []byte) (*Prepared, *editdoc.Document) {
	t.Helper()
	_, gameDir, files := r27ColdDocument(t, r27DirectionalBinary(t))
	for name, value := range r41SceneFiles(t, body) {
		files[name] = bytes.Clone(value)
	}
	files["models\\bad0.mdx"], files["models\\good0.mdx"] = bytes.Clone(body), bytes.Clone(body)
	filename := filepath.Join(t.TempDir(), "r41-visibility-scene.w3x")
	r8Archive(t, filename, files)
	work := t.TempDir()
	rules, err := ReadOpenRules(context.Background(), filename, gameDir, work)
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	holder := new(PolicyHolder)
	document, err := editdoc.Open(filename, editdoc.OpenOptions{DocumentID: "r41-visibility-scene", WorkDir: work, BrushRules: &rules, Random: random, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	prepared, err := Prepare(context.Background(), document, gameDir, nil)
	if err != nil || len(prepared.Scene.Objects) != 2 || !prepared.TopologyReady() || prepared.Scene.NativePoints == nil {
		t.Fatal("PRE2正式冷准备缺完整原生根", err)
	}
	if err = document.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = document.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal(err)
	}
	if prepared.Water != nil || prepared.Scene.Water != nil || prepared.Scene.WaterResources != nil {
		t.Fatal("无水母本意外携带水根")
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
	if err = holder.Publish(prepared.Manifest); err != nil {
		t.Fatal(err)
	}
	return prepared, document
}

func TestR41SceneGamePRE2VisibilityViews(t *testing.T) {
	t.Run("formal_views_and_physical_sharing", func(t *testing.T) {
		for _, id := range []string{"plain_hermite", "plain_single", "geos_hermite", "geos_single", "geos_mixed_hermite", "geos_mixed_single"} {
			body, source := r41SceneSource(t, id)
			for _, gameFirst := range []bool{false, true} {
				i, _ := r3Importer(r41SceneFiles(t, body))
				first, err := r30Load(t, i, gameFirst, "visibility.mdx")
				if err != nil {
					t.Fatal("正式首域", id, gameFirst, err)
				}
				second, err := r30Load(t, i, !gameFirst, "visibility.mdx")
				if err != nil {
					t.Fatal("正式第二域", id, err)
				}
				legacy, game := first, second
				if gameFirst {
					legacy, game = second, first
				}
				if legacy.VisibilityDomain != mdx.PRE2VisibilityLegacy || game.VisibilityDomain != mdx.PRE2VisibilityGame || game.PRE2 == nil || game.PRE2.Info() != legacy.PRE2.Info() || game.RuntimeSourceKey != legacy.RuntimeSourceKey ||
					(game.Definition != nil) != source.HasGeometry || (game.Ribbon != nil) != source.HasRibbon {
					t.Fatal("显式策略或物理PRE2正文／消费者改变", id)
				}
				base := legacy.SourceKey
				if source.HasGeometry {
					if game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.Definition.Info().Key == legacy.Definition.Info().Key || game.Key == legacy.Key {
						t.Fatal("GEOS完整键与Shared混淆")
					}
					base = render.LogicalSourceKey(r38SceneProtocol("game-geos-material-source-v3", base))
					base = render.LogicalSourceKey(r38SceneProtocol("game-geos-scalar-source-v1", base))
				} else if game.Key != legacy.Key || game.PRE2 != legacy.PRE2 || len(i.modelCache) != 1 {
					t.Fatal("pureFX策略拆canonical物理单槽")
				}
				base = render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v3", base))
				if game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(base, true), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) || game.SourceKey == base {
					t.Fatal("正式source未最外一次PV1")
				}
				if game.Ribbon != nil && game.Ribbon.Info() != legacy.Ribbon.Info() {
					t.Fatal("Visibility拆RIBB正文")
				}
				for key, cached := range i.modelCache {
					if cached.Definition == nil && cached.VisibilityDomain != mdx.PRE2VisibilityLegacy {
						t.Fatal("Game污染pureFX canonical槽", key)
					}
				}
				cost := i.modelBank().cost
				warm, err := r30Load(t, i, true, "visibility.mdx")
				if err != nil || warm.SourceKey != game.SourceKey || warm.VisibilityDomain != game.VisibilityDomain || warm.PRE2 != game.PRE2 || i.modelBank().cost != cost {
					t.Fatal("同Game暖命中重复PV1／正文／计费", err)
				}
			}
		}
		for _, id := range []string{"geos_hermite", "geos_mixed_hermite"} {
			body, _ := r41SceneSource(t, id)
			row := r13ShoreRow()
			row["shoredir"], row["shoresfile"], row["shoreocfile"], row["shoreicfile"] = "shore", "visibility", "visibility", "visibility"
			row["shoresvar"], row["shoreocvar"], row["shoreicvar"] = "1", "1", "1"
			files := r13ShoreFiles(row)
			for name, value := range r41SceneFiles(t, body) {
				files[name] = value
			}
			files["shore\\visibility\\visibility0.mdl"] = body
			i, _ := r32ShoreImporter(files)
			prepared := r5WaterPrepared()
			if err := i.prepareWaterAndShore(prepared, nil); err != nil || prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
				t.Fatal("真实Game岸浪PRE2未接纳", err)
			}
			for _, family := range prepared.Shore.Families {
				if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != ShoreSlotReady || family.Slots[0].Asset.VisibilityDomain != mdx.PRE2VisibilityGame {
					t.Fatal("实际三族完整槽丢失PRE2策略")
				}
			}
		}
	})
	t.Run("warm_recovery_and_source_binding", func(t *testing.T) {
		body, _ := r41SceneSource(t, "geos_mixed_hermite")
		prepared, document := r41ScenePrepared(t, body)
		state := document.State()
		authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		fresh, err := PrepareRecovery(context.Background(), document, prepared)
		if err != nil {
			t.Fatal("完整已接纳Native/Terrain根未到恢复", err)
		}
		if err = retainModelSourceOrder(prepared, fresh); err != nil || len(fresh.Scene.Models) != len(prepared.Scene.Models) {
			t.Fatal("同Doc完整source顺序漂移", err)
		}
		for n, model := range fresh.Scene.Models {
			old := prepared.Scene.Models[n]
			if model.SourceKey != old.SourceKey || model.VisibilityDomain != mdx.PRE2VisibilityGame || model.PRE2.Info() != old.PRE2.Info() || model.RuntimeSourceKey != old.RuntimeSourceKey {
				t.Fatal("恢复改变PRE2完整来源／策略")
			}
		}
		for _, changeDomain := range []bool{false, true} {
			bad := *fresh
			bad.Scene = fresh.Scene
			bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
			if changeDomain {
				bad.Scene.Models[0].VisibilityDomain = mdx.PRE2VisibilityLegacy
			} else {
				bad.Scene.Models[0].SourceKey[0] ^= 0x80
			}
			if err = retainModelSourceOrder(prepared, &bad); err == nil {
				t.Fatal("同key或同physical允许错误策略／来源暖迁移")
			}
		}
		files := r41SceneFiles(t, body)
		files["broken.mdx"] = []byte("bad")
		i, _ := r3Importer(files)
		if _, err = r30Load(t, i, true, "broken.mdx"); err == nil {
			t.Fatal("坏源因Game执行域被放行")
		}
		if document.State() != state || !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("策略恢复改了作者或文档根")
		}
	})
}
