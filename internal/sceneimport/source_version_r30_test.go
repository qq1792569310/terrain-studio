package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"maps"
	"math"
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

// 只改已经完整编码的VERS声明，不以待测编译器的结果作预期。
func r30Versioned(t *testing.T, source []byte, version uint32) []byte {
	t.Helper()
	out := bytes.Clone(source)
	if len(out) < 16 || string(out[:8]) != "MDLXVERS" || binary.LittleEndian.Uint32(out[8:12]) != 4 {
		t.Fatal("模型缺少预期的完整VERS前置")
	}
	binary.LittleEndian.PutUint32(out[12:16], version)
	return out
}

func r30Binary(t *testing.T, source []byte, version uint32) []byte {
	t.Helper()
	encoded, err := mdx.CompileMDL(source)
	if err != nil {
		t.Fatal("真实文本夹具未编码为经典二进制：", err)
	}
	return r30Versioned(t, encoded.Binary, version)
}

func r30Chunk(t *testing.T, source []byte, tag string) (int, int) {
	t.Helper()
	for pos := 4; pos+8 <= len(source); {
		n := int(binary.LittleEndian.Uint32(source[pos+4 : pos+8]))
		if n < 0 || n > len(source)-pos-8 {
			t.Fatal("原二进制chunk越界：", tag)
		}
		if string(source[pos:pos+4]) == tag {
			return pos, n
		}
		pos += 8 + n
	}
	t.Fatal("原二进制缺少chunk：", tag)
	return 0, 0
}

// 首VERS前的非空灯保真实两键Hermite；旧报价的错起点恰好仍完整消费。
func r30PureLight(t *testing.T, version uint32, first bool) []byte {
	t.Helper()
	text := strings.Replace(r13ResourceFX, ` Sequences 1 { Anim "Stand" { Interval {0,1000}, } }`, "", 1)
	if text == r13ResourceFX {
		t.Fatal("纯效果夹具的无序列前置不存在")
	}
	source := r30Binary(t, []byte(text), version)
	pos, size := r30Chunk(t, source, "PRE2")
	begin := pos + 8
	firstSize := int(binary.LittleEndian.Uint32(source[begin:]))
	second := begin + size
	if firstSize < 100 || firstSize != size || second+8 > len(source) || string(source[second:second+4]) != "PRE2" {
		t.Fatal("纯效果夹具不是连续的两个完整PRE2块")
	}
	secondSize := int(binary.LittleEndian.Uint32(source[second+4:]))
	if secondSize < 100 || secondSize > len(source)-second-8 || binary.LittleEndian.Uint32(source[second+8:]) != uint32(secondSize) {
		t.Fatal("第二个PRE2跨度不符")
	}
	// 保留首个PRE2并改为文件节点1；新增独立根灯占文件节点0。
	binary.LittleEndian.PutUint32(source[begin+4+84:], 1)
	source = append(source[:second], source[second+8+secondSize:]...)
	var record []byte
	appendWord := func(v uint32) { record = binary.LittleEndian.AppendUint32(record, v) }
	appendWord(96)
	name := make([]byte, 80)
	copy(name, "r30-independent-light")
	record = append(record, name...)
	appendWord(0)
	appendWord(math.MaxUint32)
	appendWord(0x200)
	for _, v := range []uint32{1, 0, 0, math.Float32bits(1), math.Float32bits(1), math.Float32bits(1), math.Float32bits(1)} {
		appendWord(v)
	}
	if !first && version >= 700 {
		for _, v := range []uint32{math.Float32bits(1), math.Float32bits(1), math.Float32bits(1), 0} {
			appendWord(v)
		}
	}
	record = append(record, []byte("KLAV")...)
	for _, v := range []uint32{2, 2, math.MaxUint32, 1447119947, 2, 0, 0, 1447119948, math.Float32bits(1), 0, 0} {
		appendWord(v)
	}
	wrapped := binary.LittleEndian.AppendUint32(nil, uint32(len(record)+4))
	wrapped = append(wrapped, record...)
	chunk := append([]byte("LITE"), binary.LittleEndian.AppendUint32(nil, uint32(len(wrapped)))...)
	chunk = append(chunk, wrapped...)
	if first {
		return append(append(bytes.Clone(source[:4]), chunk...), source[4:]...)
	}
	return append(append(bytes.Clone(source[:16]), chunk...), source[16:]...)
}

func r30Load(t *testing.T, i *importer, game bool, name string) (render.ModelAsset, error) {
	t.Helper()
	p := Profile{Path: name}
	if game {
		return i.model(&p)
	}
	return i.modelRequest(&p, true)
}

// 按宿主的Open规则和接纳顺序建立真实作者根，供冷准备及同Doc恢复共用。
func r30Prepared(t *testing.T) (*Prepared, *editdoc.Document) {
	t.Helper()
	_, gameDir, files := r27ColdDocument(t, r27DirectionalBinary(t))
	_, initial := r9ColdFiles(t, r9DefaultRaw())
	files[`models\bad0.mdx`] = r30Versioned(t, r3SourceModel(), 9999)
	files[`models\good0.mdx`] = r30Versioned(t, r3SourceModel(), 800)
	mapPath := filepath.Join(t.TempDir(), "r30-version.w3x")
	r8Archive(t, mapPath, files)
	rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal("正式打开前规则：", err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: initial.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &rules, Random: random})
	if err != nil {
		t.Fatal("真实作者文档打开：", err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	before := doc.State()
	authors := doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})
	reached := false
	prepared, err := Prepare(context.Background(), doc, gameDir, func(stage string) {
		if stage == "解析普通模型定义" {
			reached = true
		}
	})
	if err != nil || prepared == nil || !reached || prepared.Rules.ID != rules.ID || len(authors) != 2 || doc.State() != before || !reflect.DeepEqual(authors, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) {
		t.Fatal("真实普通准备、同源规则或作者前置失败：", reached, err)
	}
	for _, item := range []struct {
		id      [4]byte
		version uint32
	}{{[4]byte{'B', '0', '2', '7'}, 9999}, {[4]byte{'G', '0', '2', '7'}, 800}} {
		p, ready := prepared.FindProfile(item.id, 0)
		if !ready || !p.Ready || !p.Editable || p.Error != "" || p.Asset == (render.AssetKey{}) || p.ModelSourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("版本模型的真实profile未准备：", p)
		}
		found := false
		for _, asset := range prepared.Scene.Models {
			if asset.Key == p.Asset && asset.SourceKey == p.ModelSourceKey && asset.Definition != nil {
				info := asset.Definition.Info()
				found = info.SourceVersion == item.version && info.MaterialDomain == mdx.ClassicMaterialGameD3D9
			}
		}
		if !found {
			t.Fatal("profile未绑定实际版本模型：", item.id, item.version)
		}
	}
	if len(prepared.Placements) != 2 || len(prepared.Scene.Objects) != 2 || prepared.Scene.NativePoints == nil {
		t.Fatal("普通作者、实例或Native根不完整")
	}
	if err = doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
		t.Fatal("绑定Native根：", err)
	}
	if err = doc.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal("绑定寻路规则：", err)
	}
	if prepared.TopologyReady() {
		if prepared.Water != nil || prepared.Scene.Water != nil || prepared.Scene.WaterResources != nil {
			t.Fatal("冷夹具意外具有水根")
		}
		topo := prepared.Cliffs.Topology
		var materials *editdoc.MaterialUniverse
		if prepared.Ramp != nil {
			materials = prepared.Ramp.Universe
		}
		binding := editdoc.TerrainRuntimeBinding{DocID: prepared.Scene.DocID, Revision: prepared.Scene.Revision, Catalog: topo.Catalog, Surface: prepared.Cliffs.State, Materials: materials, ScheduleEnabled: prepared.RampReady(), Blight: prepared.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topo.Catalog.Info().Key, Height: topo.Height, SourceKey: [32]byte(topo.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}
		if err = doc.BindTerrainRuntime(binding); err != nil {
			t.Fatal("绑定同版地形：", err)
		}
		if prepared.SpecialUniverse != nil && prepared.SpecialUniverse.Universe != nil {
			if err = doc.BindSpecialUniverse(prepared.Scene.DocID, prepared.Scene.Revision, prepared.SpecialUniverse.Universe, prepared.SpecialUniverse); err != nil {
				t.Fatal("绑定特殊对象：", err)
			}
		}
		runtime, e := doc.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
		if e != nil {
			t.Fatal("读取接纳的同版根：", e)
		}
		prepared.Cliffs.State, prepared.Scene.Cliffs.State = runtime.Surface, runtime.Surface
		prepared.Blight.State, prepared.Scene.Blight.State = runtime.Blight, runtime.Blight
	}
	if doc.State().DocID != before.DocID || doc.State().Revision != before.Revision || !reflect.DeepEqual(authors, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) {
		t.Fatal("接纳冷根改变作者")
	}
	return prepared, doc
}

func TestR30SceneImportSourceVersionConsumersAndRecovery(t *testing.T) {
	t.Run("game_and_legacy_mixed_geos", func(t *testing.T) {
		for _, version := range []uint32{800, 9999} {
			source := r30Binary(t, r16ResourceSource(true, true, 2), version)
			files := resourceMap{`models\mixed.mdx`: source, "a.blp": fixtureMips(), "b.blp": fixtureMips()}
			i, _ := r3Importer(files)
			legacy, err := r30Load(t, i, false, `models\mixed.mdx`)
			if version == 9999 {
				if err == nil || len(i.modelCache) != 0 {
					t.Fatal("Legacy接受非800混合源或留下缓存", err)
				}
			} else if err != nil || legacy.Definition == nil || legacy.PRE2 == nil || legacy.Ribbon == nil || legacy.Definition.Info().MaterialDomain != mdx.ClassicMaterialLegacy {
				t.Fatal("800 Legacy混合源不可达", err)
			}
			game, err := r30Load(t, i, true, `models\mixed.mdx`)
			if err != nil || game.Definition == nil || game.PRE2 == nil || game.Ribbon == nil || game.Definition.Info().SourceVersion != version || game.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || game.PRE2.Info().SourceVersion != version || game.Ribbon.Info().SourceVersion != version {
				t.Fatal("Game混合源或版本错误", version, err)
			}
			if version == 800 {
				expectedSource := render.GameClassicNodeSourceKey(render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy.SourceKey)))
				expectedSource = r41SceneVisibilitySource(expectedSource, true)
				expectedSource = r42SceneRibbonSource(expectedSource, true)
				expectedSource = r43SceneRibbonScalarSource(expectedSource, true)
				expectedSource = r44SceneRibbonTextureSlotSource(expectedSource, true)
				if game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.SourceKey != expectedSource || game.RuntimeSourceKey != legacy.RuntimeSourceKey {
					t.Fatal("800同源两材质域身份不同")
				}
			}
			again, err := r30Load(t, i, true, `models\mixed.mdx`)
			if err != nil || again.Definition != game.Definition || again.PRE2 != game.PRE2 || again.Ribbon != game.Ribbon {
				t.Fatal("Game混合暖缓存未命中", err)
			}
		}
	})
	t.Run("pure_fx_bidirectional_cache", func(t *testing.T) {
		variants := []struct {
			name             string
			text             []byte
			particle, ribbon bool
		}{
			{"pre2", []byte(r13ResourceFX), true, false}, {"ribbon", r16ResourceSource(false, false, 1), false, true}, {"pre2_and_ribbon", r16ResourceSource(true, false, 1), true, true},
		}
		for _, v := range variants {
			for _, version := range []uint32{800, 9999} {
				for _, gameFirst := range []bool{false, true} {
					files := resourceMap{`models\fx.mdx`: r30Binary(t, v.text, version), "a.blp": fixtureMips(), "b.blp": fixtureMips()}
					i, _ := r3Importer(files)
					first, err := r30Load(t, i, gameFirst, `models\fx.mdx`)
					if !gameFirst && version == 9999 {
						if err == nil || len(i.modelCache) != 0 || i.modelBank().cost.RetainedBytes != 0 {
							t.Fatal("非800 Legacy先请求未回滚", v.name, err)
						}
						first, err = r30Load(t, i, true, `models\fx.mdx`)
					}
					if err != nil || first.Definition != nil || (first.PRE2 != nil) != v.particle || (first.Ribbon != nil) != v.ribbon {
						t.Fatal("纯效果真实producer失败", v.name, version, err)
					}
					if first.PRE2 != nil && first.PRE2.Info().SourceVersion != version || first.Ribbon != nil && first.Ribbon.Info().SourceVersion != version {
						t.Fatal("纯效果未保真实源版本", v.name, version)
					}
					cost := i.modelBank().cost
					billed, directories := maps.Clone(i.modelBank().billed), maps.Clone(i.modelBank().directories)
					cache := maps.Clone(i.modelCache)
					second, err := r30Load(t, i, !gameFirst, `models\fx.mdx`)
					if version == 9999 {
						if gameFirst && err == nil {
							t.Fatal("Game独有纯效果被Legacy缓存命中", v.name)
						}
						if !gameFirst && (err != nil || first.PRE2 != second.PRE2 || first.Ribbon != second.Ribbon || first.Key != second.Key) {
							t.Fatal("Game暖缓存失败", err)
						}
					} else if err != nil {
						t.Fatal("800纯效果第二域不可达", v.name, err)
					}
					if err == nil {
						r37CheckFXViews(t, first, second)
					}
					// R37只分节点逻辑view；物理单槽仍不变，新增真实目录须如实计费。
					r37CheckViewDirectoryCost(t, i, cost, billed, directories)
					if len(i.modelCache) != 1 || !reflect.DeepEqual(cache, i.modelCache) {
						t.Fatal("纯效果暖／拒绝改变单槽或bank", v.name, version)
					}
					cost = i.modelBank().cost
					game := first
					if game.NodeDomain != mdx.ClassicNodeGameArithmetic {
						game = second
					}
					warm, e := r30Load(t, i, true, `models\fx.mdx`)
					if e != nil || warm.NodeDomain != mdx.ClassicNodeGameArithmetic || warm.PRE2 != first.PRE2 || warm.Ribbon != first.Ribbon || warm.Key != first.Key || warm.SourceKey != game.SourceKey || warm.RuntimeSourceKey != first.RuntimeSourceKey || i.modelBank().cost != cost || len(i.modelCache) != 1 {
						t.Fatal("纯效果Game暖命中改变typed、来源或bank", v.name, e)
					}
				}
			}
			for _, gameFirst := range []bool{false, true} {
				text := []byte(strings.Replace(string(v.text), "FormatVersion 800", "FormatVersion 9999", 1))
				parsed, e := mdx.ParseMDLSource(text)
				if e != nil || parsed.Version != 800 || parsed.SourceVersion != 9999 {
					t.Fatal("文本内部布局与源声明未分开", e)
				}
				i, _ := r3Importer(resourceMap{`models\fx.mdl`: text, "a.blp": fixtureMips(), "b.blp": fixtureMips()})
				first, e := r30Load(t, i, gameFirst, `models\fx.mdl`)
				if e != nil {
					t.Fatal("旧文本合法源未准备", e)
				}
				if first.PRE2 != nil && first.PRE2.Info().SourceVersion != 9999 || first.Ribbon != nil && first.Ribbon.Info().SourceVersion != 9999 {
					t.Fatal("纯效果文本typed未保真实源声明", v.name)
				}
				cost := i.modelBank().cost
				billed, directories := maps.Clone(i.modelBank().billed), maps.Clone(i.modelBank().directories)
				second, e := r30Load(t, i, !gameFirst, `models\fx.mdl`)
				if e != nil || len(i.modelCache) != 1 {
					t.Fatal("文本真实声明未保原内部800共享", e)
				}
				r37CheckFXViews(t, first, second)
				r37CheckViewDirectoryCost(t, i, cost, billed, directories)
			}
		}
		// 首VERS前旧可达缓存不能成为Game绕过顺序资格的捷径。
		source := r30PureLight(t, 800, true)
		parsed, e := mdx.ParseSource(source)
		if e != nil || parsed.Version != 800 || len(parsed.Sequences) != 0 || len(parsed.Nodes) != 2 || len(parsed.Pivots) != 2 || len(parsed.Lights) != 1 || len(parsed.ParticleEmitters2) != 1 {
			t.Fatal("首前灯完整共享reader前置失败", e)
		}
		track := parsed.Lights[0].VisibilityTrack
		if parsed.Nodes[0].Kind != "LITE" || parsed.Nodes[0].FileObjectID != 0 || parsed.Nodes[0].ParentID != -1 || parsed.Nodes[1].Kind != "PRE2" || parsed.Nodes[1].FileObjectID != 1 || parsed.Nodes[1].ParentID != -1 || track == nil || track.Interpolation != 2 || track.GlobalSequence != -1 || len(track.Keys) != 2 || track.Keys[0].Frame != 1447119947 || math.Float32bits(track.Keys[0].Value[0]) != 2 || track.Keys[1].Frame != 1447119948 || track.Keys[1].Value[0] != 1 {
			t.Fatal("首前灯真实轨道／节点前置不同")
		}
		q, e := mdx.QuoteRibbonCompile(source, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, ModelCompileMaxWorkSteps)
		if e != nil || q.GameVersionAdmissible || q.SourceNodeUpper != 2 || q.TrackKeyUpper != 2 {
			t.Fatal("首前灯旧报价或Game摘要前置不同", q, e)
		}
		i, _ := r3Importer(resourceMap{`models\fx.mdx`: source, "a.blp": fixtureMips()})
		legacy, e := r30Load(t, i, false, `models\fx.mdx`)
		if e != nil || legacy.Definition != nil || legacy.PRE2 == nil || legacy.Ribbon != nil || len(i.modelCache) != 1 || len(legacy.Unsupported) == 0 {
			t.Fatal("首前灯Legacy完整producer与单槽前置不可达", e)
		}
		bank := i.modelBank()
		cost, billed, directories := bank.cost, maps.Clone(bank.billed), maps.Clone(bank.directories)
		cache, textures, textureCache, sources, consumers := maps.Clone(i.modelCache), maps.Clone(i.textures), maps.Clone(i.textureCache), maps.Clone(i.sources), maps.Clone(i.modelConsumer)
		if _, e = r30Load(t, i, true, `models\fx.mdx`); e == nil || !reflect.DeepEqual(cache, i.modelCache) || !reflect.DeepEqual(textures, i.textures) || !reflect.DeepEqual(textureCache, i.textureCache) || !reflect.DeepEqual(sources, i.sources) || !reflect.DeepEqual(consumers, i.modelConsumer) || bank.cost != cost || !reflect.DeepEqual(billed, bank.billed) || !reflect.DeepEqual(directories, bank.directories) {
			t.Fatal("Game借用首前灯缓存或污染原资源", e)
		}
	})
	t.Run("explicit_zero_missing_and_order", func(t *testing.T) {
		zero := r30Versioned(t, r3SourceModel(), 0)
		i, _ := r3Importer(resourceMap{`models\zero.mdx`: zero, "a.blp": fixtureMips(), "b.blp": fixtureMips(), "c.blp": fixtureMips()})
		m, e := r30Load(t, i, true, `models\zero.mdx`)
		if e != nil || m.Definition == nil || m.Definition.Info().SourceVersion != 0 {
			t.Fatal("显式零声明未走Game真实入口", e)
		}
		if _, e = r30Load(t, i, false, `models\zero.mdx`); e == nil {
			t.Fatal("Legacy错误接受显式0")
		}
		missing := append(bytes.Clone(zero[:4]), zero[16:]...)
		q, e := mdx.QuoteRibbonCompile(missing, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, ModelCompileMaxWorkSteps)
		if e != nil || q.GameVersionAdmissible {
			t.Fatal("缺VERS与显式0被合并", q, e)
		}
		i, _ = r3Importer(resourceMap{`models\missing.mdx`: missing})
		if _, e = r30Load(t, i, true, `models\missing.mdx`); e == nil || len(i.modelCache) != 0 {
			t.Fatal("缺VERS未拒绝", e)
		}
	})
	t.Run("malformed_source_fork_rollback", func(t *testing.T) {
		files := r3ModelFiles()
		files[`models\seed.mdx`] = r3SourceModel()
		bad := r3SourceModel()
		bad = append(bytes.Clone(bad[:15]), bad[16:]...)
		binary.LittleEndian.PutUint32(bad[8:12], 3)
		files[`models\bad0.mdx`], files[`models\bad.mdx`] = bad, r3SourceModel()
		tracked := &r27TrackedMap{files: files}
		i, client := r3Importer(files)
		i.doc = tracked
		client.files[`models\bad0.mdx`] = r3SourceModel()
		seed, e := r30Load(t, i, true, `models\seed.mdx`)
		if e != nil {
			t.Fatal("合法前驱失败", e)
		}
		i.registerModel(seed)
		bank := i.modelBank()
		cost, billed, dirs := bank.cost, maps.Clone(bank.billed), maps.Clone(bank.directories)
		models, order, cache := maps.Clone(i.models), slices.Clone(i.modelOrder), maps.Clone(i.modelCache)
		textures, textureCache, sources, consumers := maps.Clone(i.textures), maps.Clone(i.textureCache), maps.Clone(i.sources), maps.Clone(i.modelConsumer)
		reads := client.reads
		tracked.reads, tracked.sizes = nil, nil
		p := Profile{Path: `models\bad.mdx`}
		before := p
		if _, e = i.model(&p); e == nil || p != before || client.reads != reads || !reflect.DeepEqual(tracked.reads, []string{`models\bad0.mdx`}) {
			t.Fatal("坏首选VERS被回退或改变profile", e, tracked.reads)
		}
		if bank.cost != cost || !reflect.DeepEqual(bank.billed, billed) || !reflect.DeepEqual(bank.directories, dirs) || !reflect.DeepEqual(i.models, models) || !reflect.DeepEqual(i.modelOrder, order) || !reflect.DeepEqual(i.modelCache, cache) || !reflect.DeepEqual(i.textures, textures) || !reflect.DeepEqual(i.textureCache, textureCache) || !reflect.DeepEqual(i.sources, sources) || !reflect.DeepEqual(i.modelConsumer, consumers) {
			t.Fatal("坏源污染资源fork或预算")
		}
		if _, e = r30Load(t, i, true, `models\tree.mdx`); e != nil {
			t.Fatal("失败后合法源不可达", e)
		}
	})
	t.Run("ordered_lite_quote_and_budget", func(t *testing.T) {
		for _, version := range []uint32{699, 700} {
			source := r30PureLight(t, version, false)
			q, e := mdx.QuoteRibbonCompile(source, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, ModelCompileMaxWorkSteps)
			if e != nil || !q.GameVersionAdmissible || q.SourceNodeUpper != 2 || q.TrackKeyUpper != 2 || q.WorkspacePeakUpper == 0 {
				t.Fatal("已见VERS后的灯报价错误", version, q, e)
			}
			i, _ := r3Importer(resourceMap{`models\fx.mdx`: source, "a.blp": fixtureMips()})
			m, e := r30Load(t, i, true, `models\fx.mdx`)
			// R80／R92f已接通有序LITE消费者，改核真实灯和共同根，不再要求历史未支持说明。
			if e != nil || m.PRE2 == nil || m.Definition != nil || m.PRE2.Info().SourceVersion != version || m.PRE2.Info().RetainedBytes > q.WorkspacePeakUpper || m.Lights == nil || m.Lights.Info().LightCount != 1 || m.Lights.NodePoseDefinition() != m.PRE2.NodePoseDefinition() {
				t.Fatal("有序灯真实producer或预算错误", version, e)
			}
		}
	})
	t.Run("real_cold_prepare_preserves_authors", func(t *testing.T) {
		prepared, doc := r30Prepared(t)
		if len(doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) != 2 || len(prepared.Placements) != 2 {
			t.Fatal("正式准备未保两作者")
		}
	})
	t.Run("same_doc_recovery_and_source_drift", func(t *testing.T) {
		prepared, doc := r30Prepared(t)
		before := doc.State()
		authors := doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})
		fresh, e := PrepareRecovery(context.Background(), doc, prepared)
		if e != nil || fresh == nil || doc.State() != before || !reflect.DeepEqual(authors, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) || len(fresh.Scene.Models) != len(prepared.Scene.Models) {
			t.Fatal("同Doc恢复或作者失败", e)
		}
		for n, old := range prepared.Scene.Models {
			current := fresh.Scene.Models[n]
			if old.NodeDomain != current.NodeDomain || old.Key != current.Key || old.SourceKey != current.SourceKey || old.RuntimeSourceKey != current.RuntimeSourceKey || (old.Definition == nil) != (current.Definition == nil) || old.Definition != nil && old.Definition.Info() != current.Definition.Info() {
				t.Fatal("恢复改变完整来源、版本或目录", n)
			}
		}
		if len(fresh.Scene.Models) == 0 {
			t.Fatal("缺少真实恢复模型目录")
		}
		fresh.Scene.Models = slices.Clone(fresh.Scene.Models)
		fresh.Scene.Models[0].SourceKey = render.LogicalSourceKey{9}
		if retainModelSourceOrder(prepared, fresh) == nil {
			t.Fatal("恢复接受不同源目录")
		}
	})
}
