package sceneimport

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR6SceneImportCliffRawSourcesKeepAllStaticLayers(t *testing.T) {
	source := r6TerrainModel()
	definition, e := mdx.CompileTerrainSource(source, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	body := definition.Export()
	if len(body.Geosets) != 1 || len(body.Materials) != 1 || len(body.Materials[0].Layers) != 2 || len(body.Geosets[0].UVSets) != 2 || body.Geosets[0].Normal[0] != ([3]float32{0, 0, 2}) || body.Geosets[0].Primitives[0].Type != 5 || body.Geosets[0].Primitives[1].Type != 4 || !reflect.DeepEqual(body.Geosets[0].Primitives[1].Indices, []uint16{2, 1, 0}) {
		t.Fatal("源数组被Classic发布/法线修复/拓扑展开", body)
	}
	requirements := definition.TextureRequirements()
	if len(requirements) != 2 || requirements[0].TextureID != 0 || requirements[1].TextureID != 1 || requirements[1].ReferencedBy[0].LayerID != 1 {
		t.Fatal("静态层纹理需求不完整", requirements)
	}
	body.Geosets[0].Normal[0][2] = 77
	if definition.Export().Geosets[0].Normal[0][2] != 2 {
		t.Fatal("raw定义暴露可变别名")
	}
	b, _, _ := r6CliffBuilder(t, resourceMap{"a.tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 255}), "b.tga": r5WaterTGA(1, 1, []byte{7, 8, 9, 255})})
	for _, r := range requirements {
		if _, e = b.texture(r.Source.Path, 14, false); e != nil {
			t.Fatal(e)
		}
	}
	if len(b.bindings) != 2 || len(b.manifest.TextureRequests) != 2 || b.bindings[0].ObjectKey == b.bindings[1].ObjectKey {
		t.Fatal("只准备首层/误合逻辑对象", b.bindings)
	}
	// 不借此出口解除普通Classic的不支持发布门。
	if _, e = mdx.CompileClassic(source, mdx.ClassicCompileOptions{Target: mdx.ClassicKKWEEditorD3D8, Format: mdx.ClassicBinaryMDX}); e == nil {
		t.Fatal("源专用出口放宽Classic门")
	}
}
func TestR6SceneImportCliffErrorsKeepTypedSourceChain(t *testing.T) {
	bad := errors.New("归档CRC错误")
	i, m, g := r6CliffImporter(nil)
	m.bad = map[string]error{"bad.mdx": bad}
	_, _, _, _, e := i.cliffSelectedBody("bad.mdl")
	var cold *CliffColdError
	var read *ResourceReadError
	if !errors.As(e, &cold) || !errors.As(e, &read) || !errors.Is(e, bad) || cold.Selected != "bad.mdx" || cold.Resource.Source != "map" || cold.Resource.SHA256 != "" || len(g.probes) != 0 {
		t.Fatal("source/stage/attempt错误链丢失", e)
	}
	b, _, _ := r6CliffBuilder(t, resourceMap{"bad.tga": r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18], "bad.blp": fixtureMips()})
	_, e = b.texture("bad.blp", 14, false)
	if !errors.As(e, &cold) || cold.Stage != "selected-decode" || cold.Selected != "bad.tga" || cold.Resource.SHA256 == "" || len(b.importer.textures) != 0 || !bytes.Equal(b.importer.doc.(*r6CliffMap).files["bad.blp"], fixtureMips()) {
		t.Fatal("选中后像素坏丢来源或回退", e)
	}
	c := &cliffCatalog{table: r6CliffTable(t, r6CliffRows()), resource: ResourceSource{Path: "table", Source: "patch", SHA256: "actual"}}
	_, e = c.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'N', 'O', 'N', 'E'}, Fields: cliff.NeedModelStem}})
	var field *CliffFieldError
	if !errors.As(e, &field) || field.Field.Resource.Source != "patch" || field.Field.State != "missing-row" {
		t.Fatal("行错误没有真实表来源", e)
	}
	if cliffCatalogIdentity(CliffManifest{CatalogBytes: 1}) == cliffCatalogIdentity(CliffManifest{CatalogBytes: 2}) {
		t.Fatal("声明账本未绑定恢复目录")
	}
}
