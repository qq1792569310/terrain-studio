package sceneimport

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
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

func TestR10SceneImportTopologyCatalogCoversFiniteDomainAndFullN(t *testing.T) {
	p, _, _, _ := r10ColdFixture(t, func(_ resourceMap, p *Prepared) {
		for len(p.Terrain.CliffIDs) < 17 {
			p.Terrain.CliffIDs = append(p.Terrain.CliffIDs, p.Terrain.CliffIDs[0])
		}
	})
	if !p.TopologyReady() {
		t.Fatal("真实冷入口未完成", p.Cliffs.TopologyPreparation)
	}
	seen := map[string]bool{}
	for _, probe := range p.Cliffs.Manifest.Probes {
		seen[strings.TrimSuffix(strings.TrimSuffix(probe.Path, ".mdl"), ".mdx")] = true
	}
	// 单类型64组，每组首个双缺均停止，仅variant0；不是27，也不探variant3。
	if len(seen) != 64 || len(p.Cliffs.Manifest.Probes) != 128 {
		t.Fatal("有限域/首孔不是64×2", len(seen), len(p.Cliffs.Manifest.Probes))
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
	p, _, _, files := r10ColdFixture(t, nil)
	if !p.TopologyReady() {
		t.Fatal(p.Cliffs.TopologyPreparation)
	}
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
