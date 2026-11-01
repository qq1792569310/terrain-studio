package sceneimport

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 容器与资源由独立手写字节构造；首孔全缺是合法完整包，不伪造未来模型。
func r10ColdFixture(t *testing.T, change func(resourceMap, *Prepared)) (*Prepared, *importer, *cliffBuilder, resourceMap) {
	t.Helper()
	files, p := r9ColdFiles(t, nil)
	p.Terrain.CliffIDs = p.Terrain.CliffIDs[:1]
	// 初值11与原作者0..2变体域分离，使九点净证数不依赖受信随机种子。
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n][5] = 11
		p.GroundBytes[n*7+5] = 11
		p.Terrain.Points[n*7+5] = 11
	}
	if change != nil {
		change(files, p)
	}
	files["war3map.w3e"] = (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: int32(p.Terrain.Width), Height: int32(p.Terrain.Height), CenterX: p.Terrain.CenterX, CenterY: p.Terrain.CenterY, GroundIDs: p.Terrain.GroundIDs, CliffIDs: p.Terrain.CliffIDs, Points: bytes.Clone(p.GroundBytes)}).Build()
	i, b := r9CompleteCold(t, files, p, nil)
	return p, i, b, files
}

// 沿生产入口构造真正逻辑初根；原R9/R10默认fixture仍走明确的旧无调度兼容分支。
func r11LogicalInput(t *testing.T, change func(resourceMap, *Prepared)) (*Prepared, *importer, *cliffBuilder, *slk.Table, resourceMap) {
	t.Helper()
	files, p := r9ColdFiles(t, nil)
	p.Terrain.CliffIDs = p.Terrain.CliffIDs[:1]
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n][5] = 11
		p.GroundBytes[n*7+5], p.Terrain.Points[n*7+5] = 11, 11
	}
	if change != nil {
		change(files, p)
	}
	files["war3map.w3e"] = r10TerrainBody(p)
	i, b, ground, doodads := r9ColdSetup(t, files, p)
	i.logicalCold = true
	if err := i.prepareSpecial(p, r9Seed(p), doodads, nil, b, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareR2Resources(p, r9Seed(p), ground, doodads, nil); err != nil {
		t.Fatal(err)
	}
	return p, i, b, ground, files
}

func r11ColdFixture(t *testing.T, change func(resourceMap, *Prepared)) (*Prepared, *importer, *cliffBuilder, resourceMap) {
	t.Helper()
	p, i, b, ground, files := r11LogicalInput(t, change)
	if err := i.prepareTerrainCold(p, ground, b, nil); err != nil {
		t.Fatal(err)
	}
	if p.Special != nil {
		p.Special.freezeColdFacts(p.Cliffs)
	}
	var err error
	p.Manifest, err = i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special})
	if err != nil {
		t.Fatal(err)
	}
	p.Sources = i.sourceList()
	return p, i, b, files
}

func r10TerrainBody(p *Prepared) []byte {
	return (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: int32(p.Terrain.Width), Height: int32(p.Terrain.Height), CenterX: p.Terrain.CenterX, CenterY: p.Terrain.CenterY, GroundIDs: p.Terrain.GroundIDs, CliffIDs: p.Terrain.CliffIDs, Points: bytes.Clone(p.GroundBytes)}).Build()
}

func r10InitialSelection(t *testing.T, p *Prepared) (cliff.SelectionInput, *cliff.Selection) {
	t.Helper()
	s := p.Cliffs.State
	in := cliff.SelectionInput{Layout: s.Layout(), Snapshot: cliff.GroundSnapshot{Stamp: s.Info().GroundStamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height), Points: p.Scene.Terrain.Points, Deformation: water.GroundDeformationInactive}}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}}
	for _, id := range p.Terrain.GroundIDs {
		in.GroundIDs = append(in.GroundIDs, cliff.FourCC(id))
	}
	for _, id := range p.Terrain.CliffIDs {
		in.CliffIDs = append(in.CliffIDs, cliff.FourCC(id))
	}
	plan, e := cliff.PlanSelection(in)
	if e != nil {
		t.Fatal(e)
	}
	step, e := cliff.BeginSelection(plan, nil)
	if e != nil || step.Selection == nil {
		t.Fatal("平图不应依赖模型探测", e)
	}
	return in, step.Selection
}

func r10AssertGroundSources(t *testing.T, p *Prepared, i *importer) {
	t.Helper()
	for _, binding := range p.Scene.Cliffs.TopologyGroundPool {
		found := false
		for _, object := range p.Cliffs.Manifest.Objects {
			if object.Object == binding.ObjectKey {
				found = object.Texture == binding.Ground.Texture && object.SourceKey == binding.SourceKey && object.SourceKey != (render.LogicalSourceKey{}) && object.Profile == "ground" && object.Flags == 0
			}
		}
		asset, ok := i.textures[binding.Ground.Texture]
		if !found || !ok || asset.Sampling != render.SamplingNativeGroundSingleLevel {
			t.Fatal("完整冷pool未沿同一实际ground对象/来源/原级采样", binding)
		}
	}
	fallback := p.Scene.Cliffs.GroundFallback
	if fallback == nil || fallback.SourceKey == (render.LogicalSourceKey{}) || fallback.NativeSamplerFlags != 0xff000001 {
		t.Fatal("stock-ground真实fallback未绑定")
	}
	found := false
	for _, object := range p.Cliffs.Manifest.Objects {
		if object.Object == fallback.ObjectKey {
			found = object.Profile == "stock-ground" && object.Texture == fallback.Texture && object.SourceKey == fallback.SourceKey && object.Flags == fallback.NativeSamplerFlags
		}
	}
	asset, ok := i.textures[fallback.Texture]
	if !found || !ok || len(asset.Levels) != 1 || asset.Levels[0].Width != 8 || asset.Levels[0].Height != 8 || !bytes.Equal(asset.Levels[0].Pixels, bytes.Repeat([]byte{0, 0, 0, 255}, 64)) {
		t.Fatal("stock0来源或独立黑不透明8×8正文错误")
	}
}

func TestR10SceneImportTopologyCatalogCoversFiniteDomainAndFullN(t *testing.T) {
	p, i, _, _ := r10ColdFixture(t, func(_ resourceMap, p *Prepared) {
		for len(p.Terrain.CliffIDs) < 17 {
			p.Terrain.CliffIDs = append(p.Terrain.CliffIDs, p.Terrain.CliffIDs[0])
		}
	})
	if !p.TopologyReady() {
		t.Fatal("真实冷入口未完成", p.Cliffs.TopologyPreparation)
	}
	r10AssertGroundSources(t, p, i)
	seen := map[string]bool{}
	for _, probe := range p.Cliffs.Manifest.Probes {
		seen[strings.TrimSuffix(strings.TrimSuffix(probe.Path, ".mdl"), ".mdx")] = true
	}
	// 原64普通组加16条有限坡道组，双缺停止；不为坡道伪造普通变体。
	if len(seen) != 80 || len(p.Cliffs.Manifest.Probes) != 160 {
		t.Fatal("完整普通/坡道有限域首孔不是80×2", len(seen), len(p.Cliffs.Manifest.Probes))
	}
	total, choices, e := p.CliffChoices(0, 17)
	if e != nil || total != 17 || len(choices) != 17 {
		t.Fatal(total, e)
	}
	for n, c := range choices {
		if c.PaletteIndex != uint32(n) || c.FirstPaletteIndex != 0 || !c.Selectable || c.ID != p.Terrain.CliffIDs[n] {
			t.Fatal("完整N/重复原序被截", c)
		}
	}
	if p.Cliffs.State.RuntimeGroundCount() != uint32(len(p.Terrain.GroundIDs)) {
		t.Fatal("冷资源池提前分配了未来运行index")
	}
	if p.Cliffs.Topology.Catalog.Info().Key == (cliff.Key{}) || p.Scene.Blight.State.Info().SurfaceKey != p.Cliffs.State.Info().Key {
		t.Fatal("最终Surface/Blight未同体")
	}
}

func TestR10SceneImportTopologyProbeAndSourceStagesStaySeparate(t *testing.T) {
	const path = `doodads\terrain\cliffs\cliffsaaab0`
	p, _, _, _ := r10ColdFixture(t, func(files resourceMap, _ *Prepared) {
		files[path+".mdl"] = []byte("存在但不应读的MDL")
		files[path+".mdx"] = r6TerrainModel()
		files[`terrainart\123.tga`] = r5WaterTGA(1, 1, []byte{2, 3, 4, 255})
	})
	if !p.TopologyReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
	if len(p.Cliffs.Topology.Manifest.Models) != 1 || !strings.HasSuffix(strings.ToLower(p.Cliffs.Topology.Manifest.Models[0].Selected), ".mdx") {
		t.Fatal("存在优先序被混成正文扩展优先序", p.Cliffs.Manifest.Models)
	}
	for _, probe := range p.Cliffs.Manifest.Probes {
		if strings.Contains(strings.ToLower(probe.Path), "cliffsaaab2") {
			t.Fatal("首双缺后继续探测")
		}
	}
	bad, _, _, _ := r10ColdFixture(t, func(files resourceMap, _ *Prepared) {
		files[path+".mdl"] = []byte("invalid")
		files[path+".mdx"] = []byte("MDLX坏正文")
	})
	if bad.TopologyReady() || bad.Cliffs.State == nil || bad.Cliffs.TopologyPreparation.State != "unavailable" || !strings.Contains(bad.Cliffs.TopologyPreparation.Reason, "source-compile") {
		t.Fatal("未来坏源被当缺失/拖垮旧preview", bad.Cliffs.TopologyPreparation)
	}
}

func TestR10SceneImportTopologyOptionalBundlePreservesPreviewAndBudget(t *testing.T) {
	p, i, b, _ := r10ColdFixture(t, func(files resourceMap, _ *Prepared) {
		files[`terrainart\clifftypes.slk`] = r2SLK([]string{"cliffID", "texDir", "texFile"}, []string{"CLIF", "TerrainArt", "123"})
	})
	if p.TopologyReady() || p.Cliffs.State.TopologyCatalogKey() != (cliff.Key{}) {
		t.Fatal("不完整未来域没有保原preview")
	}
	// 使用同一实际冷输入重做受限分叉；任何目录预检失败不能碰旧State/注册表。
	preview := p.Cliffs.State
	objects := len(b.objects)
	textures := len(i.textures)
	remaining := b.budget.remaining
	in, selection := r10InitialSelection(t, p)
	b.budget.remaining = 1
	i.prepareOptionalTopology(p, nil, b, in, selection, nil)
	if p.TopologyReady() || p.Cliffs.State != preview || len(b.objects) != objects || len(i.textures) != textures || b.budget.remaining != 1 {
		t.Fatal("分叉失败污染源/预算")
	}
	b.budget.remaining = remaining
	t.Run("私有目录逐项前置与正文共享", func(t *testing.T) {
		need, err := topologyForkBytes(i, p, b)
		if err != nil || need == 0 {
			t.Fatal(need, err)
		}
		b.budget.remaining = need - 1
		started := 0
		b.budget.started = func(stage string) {
			if stage == "topology-private-fork" {
				started++
			}
		}
		_, _, _, err = forkTopology(i, p, b)
		var capacity *CliffBudgetError
		if !errors.As(err, &capacity) || capacity.Stage != "topology-private-fork" || started != 0 || p.Cliffs.State != preview || b.budget.remaining != need-1 {
			t.Fatal("私有目录超额先复制或污染原包", err)
		}
		b.budget.remaining, b.budget.started = remaining, nil
		fi, fp, fb, err := forkTopology(i, p, b)
		if err != nil || fp.Cliffs == p.Cliffs || fb.budget == b.budget {
			t.Fatal("分叉未私有", err)
		}
		for key, asset := range i.textures {
			copyAsset := fi.textures[key]
			if len(asset.Levels) > 0 && len(asset.Levels[0].Pixels) > 0 && &asset.Levels[0].Pixels[0] != &copyAsset.Levels[0].Pixels[0] {
				t.Fatal("不可变像素被无声明重复制")
			}
			delete(fi.textures, key)
			if _, ok := i.textures[key]; !ok {
				t.Fatal("私有注册表改了原表")
			}
			break
		}
	})
	t.Run("raw0表和pool构造前拒绝", func(t *testing.T) {
		si, _, _ := r6CliffImporter(resourceMap{`terrainart\clifftypes.slk`: []byte("坏SLK正文")})
		sb := &cliffBuilder{budget: newCliffBudget(0)}
		started := 0
		sb.budget.started = func(string) { started++ }
		_, err := si.topologyCliffTable(sb, "topology-initial-table")
		var capacity *CliffBudgetError
		if !errors.As(err, &capacity) || capacity.Stage != "topology-initial-table" || started != 0 {
			t.Fatal("raw0坏表先Parse而非预算前拒", err)
		}
		_, err = sb.topologyGroundPool(nil, []cliff.FourCC{{'L', 'd', 'r', 't'}})
		if !errors.As(err, &capacity) || capacity.Stage != "topology-ground-pool" || started != 0 {
			t.Fatal("pool在扣账前已创建或读row", err)
		}
	})
	// R86f：5866728（R14）起CompileTopologyCatalog改用只读VisitLayerTextures，不再Export深拷贝GEOS；
	// 该前检随之改为按模型/绑定目录报价的topology-texture-validation-workspace。原断言按旧Export阶段名与
	// RetainedBytes写，自那时起即失败（产品无此阶段），属过时测试；改核现行阶段仍在调用前单独前检。
	t.Run("目录Export临时正文单独前检", func(t *testing.T) {
		full, importer, builder, _ := r10ColdFixture(t, func(files resourceMap, _ *Prepared) {
			files[`doodads\terrain\cliffs\cliffsaaab0.mdx`] = r6TerrainModel()
		})
		if !full.TopologyReady() || len(full.Cliffs.Topology.Manifest.Resources.Models) != 1 {
			t.Fatal("独立单源夹具未闭", full.Cliffs.TopologyPreparation)
		}
		resources := full.Cliffs.Topology.Manifest.Resources
		want, err := topologyMemoryBytes(topologyMemoryPart{uint64(len(resources.Models)), 256}, topologyMemoryPart{uint64(len(resources.Textures)), 128})
		if err != nil || want == 0 {
			t.Fatal("只读纹理校核工作区报价为零", want, err)
		}
		fi, fp, fb, err := forkTopology(importer, full, builder)
		if err != nil {
			t.Fatal(err)
		}
		in, selected := r10InitialSelection(t, full)
		table, err := fi.table(`TerrainArt\Terrain.slk`)
		if err != nil {
			t.Fatal(err)
		}
		exported := 0
		fb.budget.started = func(stage string) {
			if stage == "topology-catalog-metadata" {
				fb.budget.remaining = want - 1
			}
			if stage == "topology-texture-validation-workspace" {
				exported++
			}
		}
		state, hash := full.Cliffs.State, full.Cliffs.CatalogHash
		err = fi.compileTopology(fp, table, fb, in, selected)
		var capacity *CliffBudgetError
		if !errors.As(err, &capacity) || capacity.Stage != "topology-texture-validation-workspace" || capacity.Required != want || exported != 0 || full.Cliffs.State != state || full.Cliffs.CatalogHash != hash {
			t.Fatal("额外Export预算不足仍调用或发布", err)
		}
	})
	// 受信夹具故意令Rules不同于直接Terrain源；正常生产Rules也读取Terrain节。
	files, q := r9ColdFiles(t, nil)
	q.Terrain.CliffIDs = q.Terrain.CliffIDs[:1]
	ii, bb, g, d := r9ColdSetup(t, files, q)
	q.Rules.MaxHeight = 8191
	if e := ii.prepareSpecial(q, r9Seed(q), d, nil, bb, nil); e != nil {
		t.Fatal(e)
	}
	if e := ii.prepareR2Resources(q, r9Seed(q), g, d, nil); e != nil {
		t.Fatal(e)
	}
	if e := ii.prepareCliffs(q, g, bb, nil); e != nil {
		t.Fatal(e)
	}
	if !q.TopologyReady() || q.Cliffs.Topology.Height.Info().MaxLayer != 14 {
		t.Fatal("raw0未沿真实Terrain MaxHeight", q.Cliffs.TopologyPreparation)
	}
	minimum, e := q.Cliffs.Ground.InitialMinLayer()
	if e != nil || minimum != 14 {
		t.Fatal(minimum, e)
	}
	// 另以原水资源入口取得真实Definition，核Terrain规则与最终Surface同为14。
	waterFiles := r5WaterFiles()
	wi, _ := r5WaterImporter(waterFiles)
	wp := r5WaterPrepared()
	if e = wi.prepareWater(wp, nil); e != nil {
		t.Fatal(e)
	}
	waterGround, e := water.CompileGround(wp.Water.Source.GroundRules)
	if e != nil {
		t.Fatal(e)
	}
	waterMin, e := waterGround.InitialMinLayer()
	if e != nil || waterMin != minimum {
		t.Fatal("已准备水/新Surface真实规则不符", waterMin, minimum, e)
	}
	for _, bad := range []bool{false, true} {
		t.Run(fmt.Sprintf("raw0-water-bad-future-%t", bad), func(t *testing.T) {
			files, waterPrepared := r9ColdFiles(t, nil)
			waterPrepared.Terrain.CliffIDs = waterPrepared.Terrain.CliffIDs[:1]
			waterPrepared.Scene.Terrain.Points[0][4] |= 0x40
			waterPrepared.GroundBytes[4] |= 0x40
			waterPrepared.Terrain.Points[4] |= 0x40
			files["war3map.w3e"] = r10TerrainBody(waterPrepared)
			for k, v := range r5WaterFiles() {
				if strings.HasPrefix(k, `water\`) {
					files[k] = v
				}
			}
			row := r5WaterRow()
			table := strings.TrimSuffix(string(r5WaterSLK(map[string]map[string]string{"LSha": row}, "")), "E\n")
			column := len(row) + 2
			files[`terrainart\water.slk`] = []byte(table + fmt.Sprintf("C;X%d;Y1;K\"impassable\"\nC;X%d;Y2;K\"0\"\nE\n", column, column))
			files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=10\nMaxDepth=74\nDeepLevel=42\n")...)
			const extra = `doodads\terrain\cliffs\cliffsaaab0.mdx`
			if bad {
				files[extra] = []byte("MDLX坏源")
			}
			i, b, g, d := r9ColdSetup(t, files, waterPrepared)
			if !bad {
				waterPrepared.Rules.MaxHeight = 8191
			} // 只属于受信差异夹具，正常Rules也读Terrain节。
			if e := i.prepareSpecial(waterPrepared, r9Seed(waterPrepared), d, nil, b, nil); e != nil {
				t.Fatal(e)
			}
			if e := i.prepareWater(waterPrepared, nil); e != nil {
				t.Fatal(e)
			}
			waterIdentity := waterPrepared.Water.Source.Phase.CatalogHash
			if e := i.prepareR2Resources(waterPrepared, r9Seed(waterPrepared), g, d, nil); e != nil {
				t.Fatal(e)
			}
			if e := i.prepareCliffs(waterPrepared, g, b, nil); e != nil {
				t.Fatal(e)
			}
			if waterPrepared.Water == nil || waterPrepared.Water.Source.Phase.CatalogHash != waterIdentity || waterPrepared.Water.Source.GroundRules.MaxHeight != 1536 {
				t.Fatal("可选包碰了真实水资源")
			}
			if bad {
				if waterPrepared.TopologyReady() || waterPrepared.Cliffs.State.TopologyCatalogKey() != (cliff.Key{}) || len(waterPrepared.Cliffs.Manifest.Models) != 0 {
					t.Fatal("未来坏源未回完整preview")
				}
				if _, ok := i.sources[normalizedResource(extra)]; ok {
					t.Fatal("失败分叉注册了未来源")
				}
			} else {
				min, e := waterPrepared.Cliffs.Ground.InitialMinLayer()
				if e != nil || !waterPrepared.TopologyReady() || min != 14 {
					t.Fatal("完整Water/新Surface实际规则不配", min, e, waterPrepared.Cliffs.TopologyPreparation)
				}
			}
		})
	}
}

func TestR10SceneImportTopologyCatalogStableAcrossSelectionAndRuntime(t *testing.T) {
	p, i, _, files := r10ColdFixture(t, nil)
	if !p.TopologyReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
	t.Run("恢复只借原Manifest不写水统计", func(t *testing.T) {
		manifest, before := p.Manifest, p.Manifest.Stats()
		fresh := *p
		fresh.Water = &PreparedWater{Manifest: WaterManifest{Frames: make([]WaterFrameSource, 3), FallbackSlots: 2}}
		var readers sync.WaitGroup
		readers.Add(1)
		go func() {
			defer readers.Done()
			for n := 0; n < 128; n++ {
				if !reflect.DeepEqual(manifest.Stats(), before) {
					t.Error("发布后Manifest被后台恢复写入")
				}
			}
		}()
		for n := 0; n < 32; n++ {
			if err := i.prepareCapabilities(&fresh, r9Seed(p), p); err != nil || fresh.Manifest != manifest {
				t.Error("完整恢复换policy身份", err)
			}
		}
		readers.Wait()
		if !reflect.DeepEqual(manifest.Stats(), before) {
			t.Fatal("原Manifest统计变化")
		}
		if err := i.prepareCapabilities(&fresh, r9Seed(p), nil); err != nil || fresh.Manifest == manifest || !fresh.Manifest.Stats().OrdinaryWaterPrepared || fresh.Manifest.Stats().WaterFrameSlots != 3 || fresh.Manifest.Stats().WaterFallbackSlots != 2 || !reflect.DeepEqual(manifest.Stats(), before) {
			t.Fatal("首次冷私有Manifest未独立写水统计", err)
		}
	})
	cat, key, source := p.Cliffs.Topology.Catalog, p.Cliffs.CatalogHash, p.Cliffs.Topology.SourceKey
	d := r10BoundSceneDoc(t, files, p, p.Manifest.CheckTerrain)
	change := r10SceneStamp(t, d, p, "first", editdoc.CliffRaiseOne, [2]float64{32, 32})
	if change.Terrain == nil || change.Terrain.AfterSurface().TopologyCatalogKey() != cat.Info().Key || change.Terrain.Info().CatalogKey != cat.Info().Key {
		t.Fatal("作者未沿真实目录同体")
	}
	if p.Cliffs.CatalogHash != key || p.Cliffs.Topology.SourceKey != source || p.Cliffs.Topology.Catalog != cat {
		t.Fatal("热选择/运行表污染稳定目录")
	}
	for _, c := range change.Points {
		if c.X < 7 || c.X > 9 || c.Y < 7 || c.Y > 9 {
			t.Fatal("独立九点允许域外写入", c)
		}
	}
	if len(change.Points) != 9 {
		t.Fatal("完整作者尾不是九点", len(change.Points))
	}
}

func TestR11SceneImportRampCatalogWholeDomain(t *testing.T) {
	p, i, _, _ := r11ColdFixture(t, nil)
	if !p.RampReady() {
		t.Fatal("完整Ramp/Universe未就绪", p.Cliffs.TopologyPreparation)
	}
	r10AssertGroundSources(t, p, i)
	expected := []string{"HLAA", "LHAA", "AALH", "AAHL", "AHLA", "ALHA", "HAAL", "LAAH", "HLAB", "LHBA", "BALH", "ABHL", "BHLA", "ALHB", "HBAL", "LABH"}
	// 此处只用原16表R→L的字面集合，不由生产probe反推目标。
	actual := map[string]bool{}
	for _, probe := range p.Cliffs.Manifest.Probes {
		name := strings.ToLower(probe.Path)
		if strings.Contains(name, "clifftrans") {
			actual[name] = true
		}
	}
	if len(actual) != 32 {
		t.Fatal("缺完整16坡道首孔双探针", len(actual))
	}
	for _, pattern := range expected {
		for _, ext := range []string{".mdl", ".mdx"} {
			key := `doodads\terrain\clifftrans\clifftrans` + strings.ToLower(pattern) + "0" + ext
			if !actual[key] {
				t.Fatal("原pattern丢失或误用secondary路径", key)
			}
		}
	}
	for _, probe := range p.Cliffs.Manifest.Probes {
		if strings.Contains(strings.ToLower(probe.Path), "clifftrans") && !strings.HasSuffix(probe.Path, "0.mdl") && !strings.HasSuffix(probe.Path, "0.mdx") {
			t.Fatal("坡道变体不应抽RNG或探1", probe)
		}
	}
	if p.Scene.TerrainMaterials.Universe != p.Ramp.Universe || len(p.Ramp.Bindings) != int(p.Ramp.Universe.Info().MaterialCount) {
		t.Fatal("目录同体丢失")
	}
	state := p.Cliffs.State
	info, schedule := state.Info(), state.ScheduleInfo()
	if !state.LogicalCold() || schedule.BootstrapKey == (cliff.Key{}) || schedule.Tick != 0 || schedule.ResidentCount != 0 || info.SlotCount != 0 || info.LayerCount != 0 || p.Blight.State.Cost().QuadCount != 0 {
		t.Fatal("资源齐备被冒为已执行的PN／实例／荒芜", info, schedule)
	}
	if got := state.GroundIDs(); len(got) != len(p.Terrain.GroundIDs) || len(p.Scene.Cliffs.RuntimeGround) != len(got) {
		t.Fatal("逻辑初根提前扩了完整作者表", got)
	}
	for _, chunk := range state.ScheduleChunks() {
		if chunk.Flags != 0 || chunk.Dirty != 0x8000 || chunk.LastUse != 0 || chunk.CachePresent || chunk.BuiltPaletteKey != (cliff.Key{}) || chunk.ExecutedWPMKey != (cliff.Key{}) {
			t.Fatal("未执行块夹带cache／旧执行身份", chunk)
		}
	}
	for id := cliff.CellID(0); uint64(id) < uint64(p.Terrain.Width-1)*uint64(p.Terrain.Height-1); id++ {
		cell, err := state.GroundCell(id)
		if err != nil || cell.Visible || len(cell.Layers) != 0 {
			t.Fatal("未执行格提前发布primitive", id, cell, err)
		}
	}
}
