package sceneimport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r45SceneCase struct {
	ID           string
	Format       int
	SourceBase64 []byte
	SourceBytes  int
	Structure    struct {
		HasGeometry, HasPRE2, HasRibbon bool
	}
	ExpectedNative struct {
		NativeKRTX8Layout bool
		Quote             struct {
			WorkspacePeakUpper, RetainedUpper, WorkStepsUpper uint64
		}
	}
	ExpectedIdentity struct {
		NativeDefinitionKeyHex, TypedDefinitionKeyHex string
	}
}

// 只消费仓内事前独立冻结的原始正文与身份期望，不从编译结果生成输入。
func r45SceneSource(t *testing.T, id string) r45SceneCase {
	t.Helper()
	name := filepath.Join("..", "war3", "mdx", "testdata", "r45_krtx_native8_reference.json")
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SchemaVersion int
		Policy        string
		Cases         []r45SceneCase
	}
	if err = json.Unmarshal(raw, &fixture); err != nil || fixture.SchemaVersion != 1 || fixture.Policy != "r45-krtx-native8-independent-v1" || len(fixture.Cases) != 24 {
		t.Fatal("R45持久夹具格式不同", err)
	}
	var result r45SceneCase
	count := 0
	for _, item := range fixture.Cases {
		if item.ID == id {
			result, count = item, count+1
		}
	}
	if count != 1 || len(result.SourceBase64) != result.SourceBytes || !result.Structure.HasRibbon {
		t.Fatal("R45源不唯一或原始长度不同", id, count)
	}
	return result
}

func r45SceneFiles(c r45SceneCase) (resourceMap, string) {
	name := "native.mdx"
	if c.Format == int(mdx.ClassicTextMDL) {
		name = "native.mdl"
	}
	pixel := r5WaterTGA(1, 1, []byte{255, 255, 255, 255})
	return resourceMap{name: bytes.Clone(c.SourceBase64), `r44\atlas.tga`: pixel, "ribbon.tga": pixel}, name
}

func r45SceneQuote(t *testing.T, c r45SceneCase) mdx.RibbonCompileQuote {
	t.Helper()
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicFormat(c.Format), Target: mdx.ClassicKKWEEditorD3D8}
	q, err := mdx.QuoteGameNativeKRTX8Compile(c.SourceBase64, options, ModelCompileMaxWorkSteps)
	if err != nil || q.NativeKRTX8Layout != c.ExpectedNative.NativeKRTX8Layout {
		t.Fatal("原生报价标志与冻结值不同", c.ID, q, err)
	}
	if c.ExpectedNative.Quote.WorkspacePeakUpper != 0 && (q.WorkspacePeakUpper != c.ExpectedNative.Quote.WorkspacePeakUpper || q.RetainedUpper != c.ExpectedNative.Quote.RetainedUpper || q.WorkStepsUpper != c.ExpectedNative.Quote.WorkStepsUpper) {
		t.Fatal("原生报价与冻结逻辑上界不同", c.ID, q)
	}
	return q
}

// 沿R41的真实冷文档和terrain绑定，替换资源时不调用旧typed解析器。
func r45ScenePrepared(t *testing.T, c r45SceneCase) (*Prepared, *editdoc.Document) {
	t.Helper()
	_, gameDir, files := r27ColdDocument(t, r27DirectionalBinary(t))
	files[`models\bad0.mdx`] = bytes.Clone(c.SourceBase64)
	files[`models\good0.mdx`] = bytes.Clone(c.SourceBase64)
	files[`r44\atlas.tga`] = r5WaterTGA(1, 1, []byte{255, 255, 255, 255})
	filename := filepath.Join(t.TempDir(), "r45-native-scene.w3x")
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
	doc, err := editdoc.Open(filename, editdoc.OpenOptions{DocumentID: "r45-native-scene", WorkDir: work, BrushRules: &rules, Random: random, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	p, err := Prepare(context.Background(), doc, gameDir, nil)
	if err != nil || len(p.Scene.Objects) != 2 || !p.TopologyReady() || p.Scene.NativePoints == nil {
		t.Fatal("R45真实冷准备缺完整前置", err)
	}
	if err = doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	topology := p.Cliffs.Topology
	var materials *editdoc.MaterialUniverse
	if p.Ramp != nil {
		materials = p.Ramp.Universe
	}
	binding := editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: p.Scene.Revision, Catalog: topology.Catalog, Surface: p.Cliffs.State, Materials: materials, ScheduleEnabled: p.RampReady(), Blight: p.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topology.Catalog.Info().Key, Height: topology.Height, SourceKey: [32]byte(topology.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}
	if err = doc.BindTerrainRuntime(binding); err != nil {
		t.Fatal(err)
	}
	if p.SpecialUniverse != nil && p.SpecialUniverse.Universe != nil {
		if err = doc.BindSpecialUniverse(p.Scene.DocID, p.Scene.Revision, p.SpecialUniverse.Universe, p.SpecialUniverse); err != nil {
			t.Fatal(err)
		}
	}
	accepted, err := doc.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	p.Cliffs.State, p.Scene.Cliffs.State = accepted.Surface, accepted.Surface
	p.Blight.State, p.Scene.Blight.State = accepted.Blight, accepted.Blight
	if err = holder.Publish(p.Manifest); err != nil {
		t.Fatal(err)
	}
	return p, doc
}

func TestR45SceneGameKRTXNativeWireLoading(t *testing.T) {
	t.Run("native_ordinary_and_shore_same_source", func(t *testing.T) {
		for _, id := range []string{"mixed_fx_mode2", "mixed_geos_mode3"} {
			c := r45SceneSource(t, id)
			r45SceneQuote(t, c)
			files, _ := r45SceneFiles(c)
			i, _ := r3Importer(files)
			ordinary, err := i.model(&Profile{Path: "native.mdl", Life: 255})
			if err != nil {
				t.Fatal("普通Game正式源失败", id, err)
			}
			shore, evidence, err := i.modelGameShore(&Profile{Path: "native.mdl", Life: 255})
			if err != nil || evidence.Selected != "native.mdx" || evidence.Format != mdx.ClassicBinaryMDX || ordinary.RuntimeSourceKey == (render.LogicalSourceKey{}) || shore.RuntimeSourceKey != ordinary.RuntimeSourceKey || ordinary.Key != shore.Key || ordinary.SourceKey != shore.SourceKey || ordinary.Ribbon == nil || ordinary.PRE2 == nil || shore.Ribbon != ordinary.Ribbon || shore.PRE2 != ordinary.PRE2 {
				t.Fatal("普通与岸浪没有按同实际二进制源准备共同Game资源", id, evidence, err)
			}
			if (ordinary.Definition != nil) != c.Structure.HasGeometry || fmt.Sprintf("%x", ordinary.Ribbon.Info().Key) != c.ExpectedIdentity.NativeDefinitionKeyHex || ordinary.RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || ordinary.VisibilityDomain != mdx.PRE2VisibilityGame {
				t.Fatal("正式Game消费者或独立Ribbon键不同", id)
			}
			// 特殊岸浪即使选中.mdl，也按既有二进制分派，不按后缀猜文本。
			files, _ = r45SceneFiles(c)
			files["native.mdl"] = files["native.mdx"]
			delete(files, "native.mdx")
			fallback, _ := r32ShoreImporter(files)
			actual, selected, err := fallback.modelGameShore(&Profile{Path: "native.mdl", Life: 255})
			if err != nil || selected.Selected != "native.mdl" || selected.Format != mdx.ClassicBinaryMDX || actual.Ribbon == nil || actual.Ribbon.Info().Key != ordinary.Ribbon.Info().Key {
				t.Fatal("岸浪mdl候选没有按真实二进制合同读取", id, selected, err)
			}
		}
	})
	t.Run("pure_fx_dual_reader_cache_two_orders", func(t *testing.T) {
		for _, id := range []string{"dual_mode2", "dual_mode3"} {
			c := r45SceneSource(t, id)
			r45SceneQuote(t, c)
			for _, gameFirst := range []bool{false, true} {
				files, name := r45SceneFiles(c)
				i, _ := r3Importer(files)
				first, err := r30Load(t, i, gameFirst, name)
				if err != nil {
					t.Fatal("双解释首请求失败", id, gameFirst, err)
				}
				second, err := r30Load(t, i, !gameFirst, name)
				if err != nil {
					t.Fatal("双解释次请求失败", id, gameFirst, err)
				}
				legacy, game := first, second
				if gameFirst {
					legacy, game = second, first
				}
				if legacy.Definition != nil || game.Definition != nil || legacy.Ribbon == nil || game.Ribbon == nil || legacy.Ribbon == game.Ribbon || legacy.Key == game.Key || legacy.RuntimeSourceKey != game.RuntimeSourceKey || len(i.modelCache) != 2 || fmt.Sprintf("%x", legacy.Ribbon.Info().Key) != c.ExpectedIdentity.TypedDefinitionKeyHex || fmt.Sprintf("%x", game.Ribbon.Info().Key) != c.ExpectedIdentity.NativeDefinitionKeyHex {
					t.Fatal("两个解释错借缓存或拆了实际源", id, gameFirst)
				}
				cost := i.modelBank().cost
				for _, g := range []bool{false, true} {
					again, e := r30Load(t, i, g, name)
					want := legacy
					if g {
						want = game
					}
					if e != nil || again.Ribbon != want.Ribbon || again.Key != want.Key || again.SourceKey != want.SourceKey || i.modelBank().cost != cost {
						t.Fatal("同策略暖缓存重编译或多收费", id, g, e)
					}
				}
			}
		}
	})
	t.Run("raw01_mdl_kmtf_legacy_sharing", func(t *testing.T) {
		for _, id := range []string{"plain_mode0", "plain_mode1", "plain_no_krtx", "kmtf_typed_mode2", "mdl_hermite", "mdl_bezier"} {
			c := r45SceneSource(t, id)
			if r45SceneQuote(t, c).NativeKRTX8Layout {
				t.Fatal("无版式差异被分槽", id)
			}
			for _, gameFirst := range []bool{false, true} {
				files, name := r45SceneFiles(c)
				i, _ := r3Importer(files)
				first, err := r30Load(t, i, gameFirst, name)
				if err != nil {
					t.Fatal(id, gameFirst, err)
				}
				second, err := r30Load(t, i, !gameFirst, name)
				if err != nil || first.Ribbon == nil || first.Ribbon != second.Ribbon || first.Key != second.Key || first.RuntimeSourceKey != second.RuntimeSourceKey || len(i.modelCache) != 1 || fmt.Sprintf("%x", first.Ribbon.Info().Key) != c.ExpectedIdentity.NativeDefinitionKeyHex {
					t.Fatal("旧reader与无差异Game未共享正文", id, gameFirst, err)
				}
			}
		}
	})
	t.Run("source_budget_failure_and_warm_recovery", func(t *testing.T) {
		bad := r45SceneSource(t, "mixed_bad_ribb_zero_count")
		r45SceneQuote(t, bad)
		files, name := r45SceneFiles(bad)
		i, _ := r3Importer(files)
		before := i.modelBank().cost
		if _, err := i.model(&Profile{Path: name}); err == nil || i.modelBank().cost != before || len(i.modelCache) != 0 || len(i.modelBank().billed) != 0 {
			t.Fatal("坏RIBB降格或泄漏候选预算", err)
		}
		valid := r45SceneSource(t, "mixed_geos_mode3")
		files, name = r45SceneFiles(valid)
		i, _ = r3Importer(files)
		seed, err := i.model(&Profile{Path: name})
		if err != nil || seed.Ribbon == nil || seed.PRE2 == nil {
			t.Fatal("合法原生前驱资源未准备", err)
		}
		bank := i.modelBank()
		cost, billed, directories := bank.cost, maps.Clone(bank.billed), maps.Clone(bank.directories)
		cache, sources, textures := maps.Clone(i.modelCache), maps.Clone(i.sources), maps.Clone(i.textures)
		files[name] = bytes.Clone(bad.SourceBase64)
		if _, err = i.model(&Profile{Path: name}); err == nil || bank.cost != cost || !reflect.DeepEqual(bank.billed, billed) || !reflect.DeepEqual(bank.directories, directories) || !reflect.DeepEqual(i.modelCache, cache) || !reflect.DeepEqual(i.sources, sources) || !reflect.DeepEqual(i.textures, textures) {
			t.Fatal("同路径坏新正文命中旧缓存或污染已接纳资源", err)
		}
		files, name = r45SceneFiles(valid)
		i, _ = r3Importer(files)
		i.modelBank().limit = 1
		before = i.modelBank().cost
		_, err = i.model(&Profile{Path: name})
		var budget *ModelPreparationBudgetError
		if !errors.As(err, &budget) || i.modelBank().cost != before || len(i.modelCache) != 0 || len(i.modelBank().billed) != 0 {
			t.Fatal("资源预算拒绝未保旧候选", err)
		}
		p, doc := r45ScenePrepared(t, valid)
		state := doc.State()
		fresh, err := PrepareRecovery(context.Background(), doc, p)
		if err != nil || doc.State() != state || len(fresh.Scene.Models) != len(p.Scene.Models) {
			t.Fatal("同Doc真实暖恢复失败", err)
		}
		for n, old := range p.Scene.Models {
			got := fresh.Scene.Models[n]
			if old.Key != got.Key || old.SourceKey != got.SourceKey || old.RuntimeSourceKey != got.RuntimeSourceKey || old.Ribbon == nil || got.Ribbon == nil || old.Ribbon.Info().Key != got.Ribbon.Info().Key {
				t.Fatal("暖恢复改变原生源或定义", n)
			}
		}
		broken := *fresh
		broken.Scene = fresh.Scene
		broken.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		broken.Scene.Models[0].SourceKey[0] ^= 0x80
		if err = retainModelSourceOrder(p, &broken); err == nil || !reflect.DeepEqual(doc.State(), state) {
			t.Fatal("暖恢复接纳错误来源或改变作者", err)
		}
	})
}
