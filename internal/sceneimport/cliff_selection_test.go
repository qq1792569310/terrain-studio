package sceneimport

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r6CliffPlan(t *testing.T) (*cliff.SelectionPlan, []cliff.CliffTypeRow) {
	t.Helper()
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: 2, Height: 2})
	if e != nil {
		t.Fatal(e)
	}
	ground, e := water.CompileGround(water.GroundRules{MaxHeight: 1234})
	if e != nil {
		t.Fatal(e)
	}
	points := [][7]byte{{0, 0x20, 0, 0, 0, 5 << 5, 3}, {0, 0x20, 0, 0, 0, 0, 2}, {0, 0x20, 0, 0, 0, 0, 2}, {0, 0x20, 0, 0, 0, 0, 2}}
	plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: layout, Snapshot: cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: "doc", SourceSHA: [32]byte{1}, Revision: 1}, Ground: ground, View: water.GroundView{Width: 2, Height: 2, Points: points, Deformation: water.GroundDeformationInactive}}, GroundIDs: []cliff.FourCC{{'L', 'd', 'r', 't'}}, CliffIDs: []cliff.FourCC{{'C', 'L', 'I', 'F'}, {'B', 'A', 'D', '!'}}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: cliff.Limits{MaxOwnedBytes: 1 << 24, MaxExportBytes: 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	catalog := &cliffCatalog{table: r6CliffTable(t, r6CliffRows())}
	rows, e := catalog.rows(plan.RequiredCliffTypes())
	if e != nil {
		t.Fatal(e)
	}
	return plan, rows
}
func TestR6SceneImportCliffProbesPreservePresenceOrderAndHoles(t *testing.T) {
	const stem = `Doodads\Terrain\Cliffs\CliffsAAAB`
	files := resourceMap{normalizedResource(stem + "0.mdl"): []byte("存在不等有效正文"), normalizedResource(stem + "1.mdx"): []byte("存在"), normalizedResource(stem + "3.mdl"): []byte("首缺后不查")}
	i, m, g := r6CliffImporter(files)
	plan, rows := r6CliffPlan(t)
	selection, probes, e := i.cliffSelect(plan, rows, newCliffBudget(4096))
	if e != nil {
		t.Fatal(e)
	}
	var got []string
	for _, p := range probes {
		got = append(got, p.Path)
	}
	want := []string{stem + "0.mdl", stem + "1.mdl", stem + "1.mdx", stem + "2.mdl", stem + "2.mdx"}
	if !reflect.DeepEqual(got, want) || len(m.reads) != 0 || g.reads != 0 {
		t.Fatal("存在序/首洞停止/正文边界", got, m.reads, g.reads)
	}
	models := selection.ModelRequests()
	if len(models) != 1 || models[0].RequestedPath != stem+"1.mdl" {
		t.Fatal("variation未按连续count取余", models)
	}
	bad := errors.New("名称表坏读")
	i, m, g = r6CliffImporter(nil)
	m.bad = map[string]error{normalizedResource(stem + "0.mdl"): bad}
	_, _, e = i.cliffSelect(plan, rows, newCliffBudget(4096))
	if !errors.Is(e, bad) || len(g.probes) != 0 {
		t.Fatal("存在错误变false/换来源", e)
	}
}
func TestR6SceneImportCliffSelectedBodyKeepsFormatAndBadRead(t *testing.T) {
	i, m, g := r6CliffImporter(resourceMap{`model.mdl`: []byte("原MDL"), `model.mdx`: r6TerrainModel()})
	data, path, format, attempts, e := i.cliffSelectedBody("model.mdl")
	if e != nil || path != "model.mdx" || format != mdx.ClassicBinaryMDX || !bytes.Equal(data, r6TerrainModel()) || len(attempts) != 1 || len(m.reads) != 1 {
		t.Fatal(path, format, attempts, e)
	}
	bad := errors.New("选中正文CRC坏")
	m.bad = map[string]error{"model.mdx": bad}
	_, path, _, attempts, e = i.cliffSelectedBody("model.mdl")
	if !errors.Is(e, bad) || path != "model.mdx" || len(attempts) != 1 || len(g.probes) != 0 || attempts[0].Source.SHA256 != "" {
		t.Fatal("坏读换MDL/伪SHA", attempts, e)
	}
	// 已选正文可读但解析坏，不再读取文本替代。
	i, m, _ = r6CliffImporter(resourceMap{`model.mdx`: []byte("broken"), `model.mdl`: []byte("合法替代也不读")})
	data, path, format, _, e = i.cliffSelectedBody("model.mdl")
	if e != nil {
		t.Fatal(e)
	}
	_, e = mdx.CompileTerrainSource(data, mdx.TerrainSourceOptions{Format: format, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 1 << 20}})
	if e == nil || path != "model.mdx" || len(m.reads) != 1 {
		t.Fatal("解析坏触发第二资源", e)
	}
}
func r6TerrainText() []byte {
	return []byte(`Version { FormatVersion 800, }
 Model "terrain" { NumGeosets 1, }
 Textures 1 { Bitmap { Image "a.blp", } }
 Materials 1 { Material { Layer { FilterMode None, static TextureID 0, } } }
 Geoset {
  Vertices 3 { {0,0,0}, {128,0,0}, {0,128,0}, }
  Normals 3 { {0,0,2}, {0,0,2}, {0,0,2}, }
  TVertices 3 { {0,0}, {1,0}, {0,1}, }
  VertexGroup { 255,255,255, }
  Faces 1 3 { Triangles { {0,1,2}, } }
  Groups 1 1 { Matrices {0}, }
  MaterialID 0, SelectionGroup 0,
 }`)
}
func TestR6SceneImportCliffMDLDispatchUsesInitialMagicWithoutParseFallback(t *testing.T) {
	for _, tc := range []struct {
		name   string
		body   []byte
		format mdx.ClassicFormat
	}{{"binary.mdl", r6TerrainModel(), mdx.ClassicBinaryMDX}, {"text.mdl", r6TerrainText(), mdx.ClassicTextMDL}, {"broken.mdl", []byte("MDLXbroken"), mdx.ClassicBinaryMDX}, {"binary.mdx", []byte("Version { FormatVersion 800, }"), mdx.ClassicBinaryMDX}} {
		t.Run(tc.name, func(t *testing.T) {
			i, m, _ := r6CliffImporter(resourceMap{tc.name: tc.body})
			data, path, format, attempts, e := i.cliffSelectedBody(tc.name)
			if e != nil || path != tc.name || format != tc.format || !bytes.Equal(data, tc.body) {
				t.Fatal(path, format, e)
			}
			_, parseErr := mdx.CompileTerrainSource(data, mdx.TerrainSourceOptions{Format: format, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 1 << 20}})
			if (strings.HasPrefix(tc.name, "broken") || tc.name == "binary.mdx") && parseErr == nil {
				t.Fatal("坏MDX被换parser")
			}
			if (tc.name == "binary.mdl" || tc.name == "text.mdl") && parseErr != nil {
				t.Fatal("合法选中正文没有按初始格式编译", parseErr)
			}
			if len(m.reads) != len(attempts) {
				t.Fatal("出现未记录解析回退")
			}
		})
	}
	// 逻辑源与实际选中源均由正文生成，未借其他资产的内容键。
	i, _, _ := r6CliffImporter(resourceMap{"x.mdl": r6TerrainModel()})
	_, _, _, _, _ = i.cliffSelectedBody("x.mdl")
	if i.source("x.mdl").SHA256 == "" || i.source("x.mdx").SHA256 != "" {
		t.Fatal("缺失资源伪正文身份")
	}
}
