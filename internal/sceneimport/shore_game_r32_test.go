package sceneimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 严格客户端夹具区分显式缺席与查询、尺寸和正文读取失败。
type r32ShoreGame struct {
	*resourceGame
	queryErr, sizeErr, readErr error
	sizeOrigin, readOrigin     string
}

type r32BrokenShoreMap struct{ resourceMap }

func (m r32BrokenShoreMap) OriginalMemberSize(string) (uint64, error) {
	return 0, fmt.Errorf("原归档查询失败：%w", editdoc.ErrMemberNotFound)
}

func (g *r32ShoreGame) HasSource(name string) (bool, string, error) {
	if g.queryErr != nil {
		return false, "client/patch.mpq", g.queryErr
	}
	if !g.Has(name) {
		return false, "", nil
	}
	return true, "client/patch.mpq", nil
}
func (g *r32ShoreGame) SizeSource(name string) (uint64, string, error) {
	if g.sizeErr != nil {
		return 0, "client/patch.mpq", g.sizeErr
	}
	n, origin, err := g.resourceGame.SizeSource(name)
	if g.sizeOrigin != "" {
		origin = g.sizeOrigin
	}
	return n, origin, err
}
func (g *r32ShoreGame) ReadSource(name string) ([]byte, string, error) {
	if g.readErr != nil {
		return nil, "client/patch.mpq", g.readErr
	}
	body, origin, err := g.resourceGame.ReadSource(name)
	if g.readOrigin != "" {
		origin = g.readOrigin
	}
	return body, origin, err
}
func r32ShoreImporter(files resourceMap) (*importer, *r32ShoreGame) {
	i, base := r3Importer(files)
	client := &r32ShoreGame{resourceGame: base}
	i.game = client
	return i, client
}
func r32GameLoad(i *importer, path string) (render.ModelAsset, modelRequestEvidence, error) {
	p := Profile{Path: path}
	return i.modelGameShore(&p)
}
func r32LegacyLoad(i *importer, path string) (render.ModelAsset, error) {
	p := Profile{Path: path}
	return i.modelRequest(&p, true)
}
func r32FilesWithModel(name string, body []byte) resourceMap {
	return resourceMap{name: body, "a.blp": fixtureMips(), "b.blp": fixtureMips(), "c.blp": fixtureMips()}
}

// SYLK只将双引号加倍；资源路径中的反斜线必须按原字节写入。
func r32FormalWaterSLK(row map[string]string) []byte {
	keys := make([]string, 0, len(row))
	for key := range row {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	quote := func(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
	var table strings.Builder
	table.WriteString("ID;PWXL;N;E\nC;X1;Y1;K\"waterID\"\nC;X1;Y2;K\"LSha\"\n")
	for n, key := range keys {
		fmt.Fprintf(&table, "C;X%d;Y1;K%s\nC;X%d;Y2;K%s\n", n+2, quote(key), n+2, quote(row[key]))
	}
	table.WriteString("E\n")
	return []byte(table.String())
}

func TestR32SceneImportGameShoreRequestsSlotsAndRecovery(t *testing.T) {
	t.Run("dispatch_mdx_priority", func(t *testing.T) {
		files := r32FilesWithModel(`shore\wave.mdx`, r3SourceModel())
		files[`shore\wave.mdl`] = []byte(r13ResourceFX)
		i, _ := r32ShoreImporter(files)
		asset, evidence, err := r32GameLoad(i, `shore\wave.mdl`)
		if err != nil || evidence.Selected != "shore/wave.mdx" || evidence.Format != mdx.ClassicBinaryMDX || asset.Definition == nil || asset.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || asset.Definition.Info().ScalarDomain != mdx.ClassicScalarGame {
			t.Fatal("Game优先选实际MDX和Game域：", evidence, err)
		}
	})
	t.Run("binary_mdl_game_legacy_and_two_orders", func(t *testing.T) {
		for _, gameFirst := range []bool{true, false} {
			i, _ := r32ShoreImporter(r32FilesWithModel(`shore\wave.mdl`, r3SourceModel()))
			game := func() {
				asset, ev, err := r32GameLoad(i, `shore\wave.mdl`)
				if err != nil || ev.Format != mdx.ClassicBinaryMDX || asset.Definition == nil {
					t.Fatal("二进制MDL Game失败：", ev, err)
				}
			}
			legacy := func() {
				if _, err := r32LegacyLoad(i, `shore\wave.mdl`); err == nil {
					t.Fatal("Legacy按文本误接二进制MDL")
				}
			}
			if gameFirst {
				game()
				legacy()
			} else {
				legacy()
				game()
			}
			game()
			legacy()
		}
	})
	t.Run("text_mdl_native_reject_legacy", func(t *testing.T) {
		i, _ := r32ShoreImporter(r32FilesWithModel(`shore\wave.mdl`, []byte(r13ResourceFX)))
		asset, err := r32LegacyLoad(i, `shore\wave.mdl`)
		if err != nil || asset.PRE2 == nil {
			t.Fatal("旧文本入口不可达：", err)
		}
		_, ev, err := r32GameLoad(i, `shore\wave.mdl`)
		var native *shoreNativeBinaryError
		if !errors.As(err, &native) || !errors.Is(err, mdx.ErrNativeBinaryRejected) || ev.Format != mdx.ClassicBinaryMDX || ev.Source.Source != "map" {
			t.Fatal("真实正文原生拒绝缺来源：", ev, err)
		}
	})
	t.Run("strict_absence_and_bad_source", func(t *testing.T) {
		i, client := r32ShoreImporter(resourceMap{})
		_, ev, err := r32GameLoad(i, `shore\absent.mdl`)
		if !errors.Is(err, errShoreBothMissing) || ev.Selected != "" || ev.Format != 0 || ev.Source != (ResourceSource{}) {
			t.Fatal("两候选确实缺席未记录：", ev, err)
		}
		client.queryErr = ErrMissing
		_, _, err = r32GameLoad(i, `shore\absent.mdl`)
		if err == nil || errors.Is(err, errShoreBothMissing) {
			t.Fatal("失败查询包装ErrMissing被吞：", err)
		}
		client.queryErr = nil
		client.files[`shore\absent.mdx`] = r3SourceModel()
		client.sizeOrigin = "client/other.mpq"
		_, _, err = r32GameLoad(i, `shore\absent.mdl`)
		if err == nil || errors.Is(err, errShoreBothMissing) {
			t.Fatal("来源漂移被当作缺席：", err)
		}
		i.doc = r32BrokenShoreMap{resourceMap{}}
		client.sizeOrigin = ""
		_, _, err = r32GameLoad(i, `shore\absent.mdl`)
		if err == nil || errors.Is(err, errShoreBothMissing) {
			t.Fatal("地图查询失败包装缺席被误降：", err)
		}
	})
	t.Run("native_reject_vs_unavailable", func(t *testing.T) {
		i, client := r32ShoreImporter(resourceMap{`shore\wave.mdl`: r3SourceModel()})
		client.files["a.blp"] = fixtureMips()
		client.sizeErr = mdx.ErrNativeBinaryRejected
		_, _, err := r32GameLoad(i, `shore\wave.mdl`)
		var native *shoreNativeBinaryError
		if err == nil || !errors.Is(err, mdx.ErrNativeBinaryRejected) || errors.As(err, &native) || errors.Is(err, errShoreBothMissing) {
			t.Fatal("后续纹理错误误分类为模型原生拒绝：", err)
		}
		// R81b起明确缺失的贴图换默认纹理照画；这里以客户端贴图正文坏读I/O保后续纹理错误的分类。
		client.sizeErr = nil
		client.readErr = errors.New("客户端贴图坏读")
		_, _, err = r32GameLoad(i, `shore\wave.mdl`)
		if err == nil || errors.As(err, &native) || errors.Is(err, errShoreBothMissing) {
			t.Fatal("贴图坏读误成岸浪候选缺席：", err)
		}
		client.readErr = nil
		missingVersion := append([]byte("MDLX"), r3SourceModel()[16:]...)
		missingFiles := r32FilesWithModel(`shore\novers.mdl`, missingVersion)
		missingImporter, _ := r32ShoreImporter(missingFiles)
		_, _, err = r32GameLoad(missingImporter, `shore\novers.mdl`)
		if err == nil || errors.As(err, &native) || errors.Is(err, errShoreBothMissing) {
			t.Fatal("缺VERS未知资格被当作原生拒绝：", err)
		}
	})
	t.Run("pure_effect_format_cache_and_identity", func(t *testing.T) {
		binaryFX := r30Binary(t, []byte(r13ResourceFX), 800)
		for _, gameFirst := range []bool{true, false} {
			i, _ := r32ShoreImporter(r32FilesWithModel(`shore\fx.mdx`, binaryFX))
			var game, legacy render.ModelAsset
			var err error
			if gameFirst {
				game, _, err = r32GameLoad(i, `shore\fx.mdl`)
				if err == nil {
					legacy, err = r32LegacyLoad(i, `shore\fx.mdl`)
				}
			} else {
				legacy, err = r32LegacyLoad(i, `shore\fx.mdl`)
				if err == nil {
					game, _, err = r32GameLoad(i, `shore\fx.mdl`)
				}
			}
			if err != nil || game.PRE2 == nil || game.PRE2 != legacy.PRE2 || game.RuntimeSourceKey != legacy.RuntimeSourceKey || len(i.modelCache) != 1 {
				t.Fatal("同格式纯效果未共享可信正文/单槽：", err, len(i.modelCache))
			}
		}
		for _, gameFirst := range []bool{true, false} {
			i, _ := r32ShoreImporter(r32FilesWithModel(`shore\fx.mdl`, binaryFX))
			game := func() {
				model, _, err := r32GameLoad(i, `shore\fx.mdl`)
				if err != nil || model.PRE2 == nil {
					t.Fatal("Game二进制MDL纯FX不可达：", err)
				}
			}
			legacy := func() {
				if _, err := r32LegacyLoad(i, `shore\fx.mdl`); err == nil {
					t.Fatal("跨格式纯FX缓存绕过Legacy文本门")
				}
			}
			if gameFirst {
				game()
				legacy()
			} else {
				legacy()
				game()
			}
			game()
			legacy()
		}
	})
	t.Run("ordered_slots_fork_and_credit", func(t *testing.T) {
		// 比较现结构与原三slice、三Fact及Models slice头的真实amd64布局。
		type legacyShoreLayout struct {
			Key                       render.AssetKey
			Rules                     water.ShoreRules
			GatesKnown                bool
			Ground                    *water.GroundDefinition
			RequestedRow, OriginalRow string
			MinimapRGBA               [4]byte
			ShoreInFog, Impassable    bool
			Families                  [3][]render.ModelAsset
			FamilyFacts               [3]PreparationFact
			Models                    []struct{}
			Fields                    []WaterFieldSource
			Failure                   PreparationFact
		}
		if unsafe.Sizeof([3]ShoreFamily{}) != 240 || unsafe.Sizeof(PreparedShore{}) != unsafe.Sizeof(legacyShoreLayout{}) || unsafe.Offsetof(PreparedShore{}.mode) != unsafe.Offsetof(PreparedShore{}.GatesKnown)+1 || unsafe.Offsetof(PreparedShore{}.Ground) != unsafe.Offsetof(legacyShoreLayout{}.Ground) {
			t.Fatal("实际岸浪头布局与原持有报价不符")
		}
		row := r13ShoreRow()
		row["shoresvar"], row["shoresfile"], row["shoredir"] = "2", "wave", "shore"
		files := r13ShoreFiles(row)
		files[`shore\wave\wave1.mdl`] = r3SourceModel()
		for _, name := range []string{"a.blp", "b.blp", "c.blp"} {
			files[name] = fixtureMips()
		}
		i, client := r32ShoreImporter(files)
		_ = client
		credit := &r16Credit{}
		i.modelBudget, _ = modelCredit([]ModelPreparationCredit{credit})
		p := r5WaterPrepared()
		if err := i.prepareWaterAndShore(p, nil); err != nil || p.Shore == nil {
			t.Fatal(err)
		}
		f := p.Shore.Families[0]
		if !f.Complete() || f.DeclaredCount != 2 || f.Slots[0].Reject != ShoreRejectBothMissing || f.Slots[1].State != ShoreSlotReady {
			t.Fatal("声明顺序或失败槽被压缩：", f)
		}
		if err := i.freezeModelColdReceipt(p); err != nil {
			t.Fatal(err)
		}
		var leaf uint64
		if err := p.VisitModelColdAllocations(func(_ any, n uint64) error { leaf += n; return nil }); err != nil || leaf == 0 || leaf != p.ModelPreparationCost.RetainedBytes {
			t.Fatal("真实producer冷收据缺槽：", leaf, err)
		}
		// 单独记录每次Set，证明存活槽从workspace到retained的一步交换。
		probe := &r16Credit{}
		bank, _ := modelCredit([]ModelPreparationCredit{probe})
		owner := &importer{modelBudget: bank}
		stage := &modelPreparationStage{bank: bank}
		n := uint64(unsafe.Sizeof(ShoreSlot{})) + 64
		if err := stage.add(n); err != nil {
			t.Fatal(err)
		}
		slots := []ShoreSlot{{Requested: strings.Clone("wave")}}
		if err := owner.billShoreSlots(slots, stage); err != nil {
			t.Fatal(err)
		}
		if len(probe.events) != 2 || probe.events[0].WorkspaceBytes != n || probe.events[1].WorkspaceBytes != 0 || probe.events[1].RetainedBytes != uint64(unsafe.Sizeof(ShoreSlot{}))+4 || stage.held != 0 {
			t.Fatal("信用交换非单步：", probe.events)
		}
		// 第一个ready后第二个成员的纹理声明出错，整个族fork不可泄漏半套资源。
		// R81b起明确缺失的贴图换默认纹理照画，故以TEXS未支持采样声明（Flags位2）触发失败。
		badFiles := r13ShoreFiles(row)
		badFiles[`shore\wave\wave0.mdl`] = r3SourceModel()
		badSource := bytes.Clone(r3SourceModel())
		textureOffset := bytes.Index(badSource, []byte("a.blp"))
		if textureOffset < 0 || textureOffset+264 > len(badSource) {
			t.Fatal("坏纹理夹具源字段不存在")
		}
		clear(badSource[textureOffset : textureOffset+260])
		copy(badSource[textureOffset:], "missing.blp")
		binary.LittleEndian.PutUint32(badSource[textureOffset+260:], 4)
		badFiles[`shore\wave\wave1.mdl`] = badSource
		for _, name := range []string{"a.blp", "b.blp", "c.blp"} {
			badFiles[name] = fixtureMips()
		}
		badImporter, _ := r32ShoreImporter(badFiles)
		badPrepared := r5WaterPrepared()
		if err := badImporter.prepareWaterAndShore(badPrepared, nil); err != nil || badPrepared.Shore == nil || badPrepared.Shore.Families[0].Fact.State != "unavailable" || len(badPrepared.Shore.Families[0].Slots) != 0 {
			t.Fatal("同族第二成员错误未按整族失败隔离：", err)
		}
		if len(badImporter.models) != 0 || len(badImporter.modelCache) != 0 || badImporter.modelBank().cost != (ModelPreparationCost{}) || len(badImporter.modelBank().billed) != 0 || len(badImporter.modelBank().directories) != 0 {
			t.Fatal("失败族泄漏模型／缓存／信用")
		}
		for _, name := range []string{`shore\wave\wave0.mdl`, `shore\wave\wave1.mdl`, "a.blp", "b.blp", "c.blp"} {
			if _, ok := badImporter.sources[normalizedResource(name)]; ok {
				t.Fatal("失败族泄漏模型或纹理来源：", name)
			}
		}
	})
	t.Run("formal_prepare_and_recovery", func(t *testing.T) { r32FormalShoreRecovery(t) })
	t.Run("explicit_legacy_shore_contract", func(t *testing.T) {
		row := r13ShoreRow()
		row["shoresvar"], row["shoresfile"], row["shoredir"] = "1", "wave", "shore"
		files := r13ShoreFiles(row)
		files[`shore\wave\wave0.mdl`] = []byte(r13ResourceFX)
		files["a.blp"] = fixtureMips()
		i, _ := r32ShoreImporter(files)
		p := r5WaterPrepared()
		if err := i.prepareWaterAndShoreWithMode(p, nil, shoreRequestLegacy); err != nil || p.Shore.mode != shoreRequestLegacy || !p.Shore.Families[0].Complete() || p.Shore.Families[0].Slots[0].Asset.PRE2 == nil {
			t.Fatal("显式Legacy旧文本合同失败：", err)
		}
		copyShore := *p.Shore
		copyShore.mode = shoreRequestGame
		copyShore.Key = shoreCatalogKey(&copyShore)
		if copyShore.Key == p.Shore.Key || sameShoreResources(p.Shore, &copyShore) {
			t.Fatal("空或同资源跨策略复用目录")
		}
	})
}

func r32FormalShoreRecovery(t *testing.T) {
	t.Helper()
	_, gameDir, files := r27ColdDocument(t, r27DirectionalBinary(t))
	_, initial := r9ColdFiles(t, r9DefaultRaw())
	initial.Terrain.CliffIDs = initial.Terrain.CliffIDs[:1]
	for index := range initial.Scene.Terrain.Points {
		x, y := index%17, index/17
		point := [7]byte{128, 31, 0, 32, 0, 7, 2}
		if x >= 4 && x <= 12 && y >= 4 && y <= 12 {
			point[4] = 0x40
		}
		initial.Scene.Terrain.Points[index] = point
		copy(initial.GroundBytes[index*7:], point[:])
	}
	initial.Terrain.Points = bytes.Clone(initial.GroundBytes)
	files["war3map.w3e"] = r10TerrainBody(initial)
	row := r13ShoreRow()
	row["height"], row["shoredir"] = "0", "shore"
	row["shoresvar"], row["shoresfile"] = "1", "bad"
	row["shoreicvar"], row["shoreicfile"] = "1", "good"
	files[`terrainart\water.slk`] = r32FormalWaterSLK(row)
	for name, body := range r5WaterFiles() {
		if strings.HasPrefix(name, `water\`) {
			files[name] = body
		}
	}
	waterTable, parseErr := slk.Parse(files[`terrainart\water.slk`])
	if parseErr != nil || waterTable.Get("LSha", "texfile") != `Water\Frame` {
		t.Fatal("正式冷图的SYLK水贴图前缀不是单反斜线：", parseErr)
	}
	field, present := waterTable.Cell("LSha", "texfile")
	if !present || field.Kind != slk.CellString || field.MalformedQuote || field.Token != `"Water\Frame"` || len(files[`water\frame00.tga`]) == 0 {
		t.Fatal("正式冷图水贴图字符串或首帧成员前置不合法：", field)
	}
	files[`shore\bad\bad0.mdl`] = []byte(r13ResourceFX)
	files[`shore\good\good0.mdl`] = r3SourceModel()
	files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=10\nMaxDepth=74\nDeepLevel=42\nWavesDepth=16\n")...)
	binary.LittleEndian.PutUint32(files["war3map.w3i"][72:], binary.LittleEndian.Uint32(files["war3map.w3i"][72:])|1<<11|1<<12)
	files[`models\bad0.mdx`], files[`models\good0.mdx`] = r3SourceModel(), r3SourceModel()
	mapPath := filepath.Join(t.TempDir(), "r32-shore.w3x")
	r8Archive(t, mapPath, files)
	rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: initial.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &rules, Random: random})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	before := doc.State()
	authors := doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})
	credit := &r16Credit{}
	profile, err := ResolveEditorProfile("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := PrepareWithProfile(context.Background(), doc, gameDir, profile, nil, credit)
	if err != nil || p == nil || p.Shore == nil || !p.Shore.Complete() || p.Shore.mode != shoreRequestGame || len(p.Shore.Families[0].Slots) != 1 || len(p.Shore.Families[2].Slots) != 1 || p.Shore.Families[0].Slots[0].Reject != ShoreRejectNativeBinary || p.Shore.Families[2].Slots[0].State != ShoreSlotReady || p.Scene.NativePoints == nil {
		t.Fatal("正式Game岸浪准备失败：", err)
	}
	if doc.State() != before || !reflect.DeepEqual(authors, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) || len(authors) != 2 {
		t.Fatal("岸浪准备改变作者")
	}
	var cold uint64
	if err = p.VisitModelColdAllocations(func(_ any, n uint64) error { cold += n; return nil }); err != nil || cold == 0 || cold != p.ModelPreparationCost.RetainedBytes {
		t.Fatal("正式冷收据不完整：", cold, err)
	}
	if err = doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	if p.TopologyReady() {
		topo := p.Cliffs.Topology
		var materials *editdoc.MaterialUniverse
		if p.Ramp != nil {
			materials = p.Ramp.Universe
		}
		var waterBinding *editdoc.TerrainWaterBinding
		if p.Water != nil && p.Scene.WaterResources != nil && len(p.Water.Source.Definitions) == 1 {
			d := p.Water.Source.Definitions[0]
			native := p.Scene.NativePoints.Info()
			source := sha256.Sum256(append(append([]byte("v3/water-author-source/1"), d.Key[:]...), native.SourceSHA[:]...))
			waterBinding = &editdoc.TerrainWaterBinding{CatalogKey: [32]byte(p.Scene.WaterResources.Info().CatalogHash), DefinitionKey: [32]byte(d.Key), SourceKey: source, HeightOffset: d.HeightOffset, DeepLevel: d.DeepLevel, InitiallyCreated: p.Scene.Water != nil, NativePoints: p.Scene.NativePoints}
		}
		binding := editdoc.TerrainRuntimeBinding{Water: waterBinding, DocID: p.Scene.DocID, Revision: p.Scene.Revision, Catalog: topo.Catalog, Surface: p.Cliffs.State, Materials: materials, ScheduleEnabled: p.RampReady(), Blight: p.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topo.Catalog.Info().Key, Height: topo.Height, SourceKey: [32]byte(topo.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20}}
		if err = doc.BindTerrainRuntime(binding); err != nil {
			t.Fatal(err)
		}
		if p.SpecialUniverse != nil && p.SpecialUniverse.Universe != nil {
			if err = doc.BindSpecialUniverse(p.Scene.DocID, p.Scene.Revision, p.SpecialUniverse.Universe, p.SpecialUniverse); err != nil {
				t.Fatal(err)
			}
		}
		runtime, e := doc.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
		if e != nil {
			t.Fatal(e)
		}
		p.Cliffs.State, p.Scene.Cliffs.State = runtime.Surface, runtime.Surface
		p.Blight.State, p.Scene.Blight.State = runtime.Blight, runtime.Blight
	}
	bound := doc.State()
	fresh, err := PrepareRecovery(context.Background(), doc, p, &r16Credit{})
	if err != nil || fresh == nil || doc.State() != bound || !sameShoreResources(p.Shore, fresh.Shore) || !reflect.DeepEqual(authors, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) {
		t.Fatal("同Doc恢复资源或作者不同：", err)
	}
}
