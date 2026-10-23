package sceneimport

import (
	"bytes"
	"encoding/binary"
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
	// 无动画句柄的合法静态结构可被Classic编译；实际材质发布仍须单独检查。
	classic, e := mdx.CompileClassic(source, mdx.ClassicCompileOptions{Target: mdx.ClassicKKWEEditorD3D8, Format: mdx.ClassicBinaryMDX})
	if e != nil {
		t.Fatal("合法静态源被Classic错误拒绝", e)
	}
	geometry := classic.ExportGeometry()
	if classic.Info().HasAnimationHandle || len(geometry.Geosets) != 1 || geometry.Geosets[0].SkinMode != mdx.ClassicNoAnimationTree {
		t.Fatal("静态源被伪造动画或骨组资格", classic.Info(), geometry)
	}
	// 期望直接来自手写源：负例只改一个材质字段，其余原数组必须完整保留。
	assertRaw := func(t *testing.T, d *mdx.TerrainSourceDefinition, mode, shading uint32) {
		t.Helper()
		got := d.Export()
		wantGeosets := []mdx.TerrainGeoset{{
			Position: [][3]float32{{0, 0, 0}, {128, 0, 0}, {0, 128, 0}},
			Normal:   [][3]float32{{0, 0, 2}, {0, 0, 2}, {0, 0, 2}},
			UVSets:   [][][2]float32{{{0, 0}, {1, 0}, {0, 1}}, {{.2, .3}, {.4, .5}, {.6, .7}}},
			Primitives: []mdx.TerrainPrimitive{
				{Ordinal: 0, Type: 5, Count: 3, Indices: []uint16{0, 1, 2}},
				{Ordinal: 1, Type: 4, Count: 3, Indices: []uint16{2, 1, 0}},
			},
		}}
		wantMaterials := []mdx.TerrainMaterial{{Flags: mode, Layers: []mdx.TerrainLayer{
			{Ordinal: 0, TextureID: 0, CoordID: 0, FilterMode: 5, ShadingFlags: shading, TextureAnimationID: -1, Alpha: .5},
			{Ordinal: 1, TextureID: 1, CoordID: 1, FilterMode: 5, TextureAnimationID: -1, Alpha: .5},
		}}}
		wantTextures := []mdx.Texture{{Path: "a.blp"}, {Path: "b.blp"}}
		wantRequirements := []mdx.TerrainTextureRequirement{
			{TextureID: 0, Source: wantTextures[0], ReferencedBy: []mdx.TerrainLayerID{{GeosetID: 0, MaterialID: 0, LayerID: 0}}},
			{TextureID: 1, Source: wantTextures[1], ReferencedBy: []mdx.TerrainLayerID{{GeosetID: 0, MaterialID: 0, LayerID: 1}}},
		}
		if !reflect.DeepEqual(got.Geosets, wantGeosets) || !reflect.DeepEqual(got.Materials, wantMaterials) || !reflect.DeepEqual(got.Textures, wantTextures) || !reflect.DeepEqual(d.TextureRequirements(), wantRequirements) {
			t.Fatal("原静态字段/全层/UV/primitive被发布筛选或修复", got, d.TextureRequirements())
		}
	}
	assertRaw(t, definition, 0, 0)
	for _, tc := range []struct {
		name, reason  string
		offset        int
		value         uint32
		mode, shading uint32
	}{
		{"RenderMode", "模型models/r6-unsupported.mdx material=0的RenderMode=1尚未支持", 8, 1, 1, 0},
		{"Sphere", "模型models/r6-unsupported.mdx layer=0的filter=5/shading=0x2尚未支持", 28, 2, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := bytes.Clone(source)
			at := bytes.Index(candidate, []byte("MTLS"))
			if at < 0 || len(candidate)-at < 8+76 || binary.LittleEndian.Uint32(candidate[at+4:]) != 76 || binary.LittleEndian.Uint32(candidate[at+8:]) != 76 || string(candidate[at+20:at+24]) != "LAYS" || binary.LittleEndian.Uint32(candidate[at+24:]) != 2 || tc.offset < 0 || tc.offset > 76-4 {
				t.Fatal("手写材质负例布局错误")
			}
			binary.LittleEndian.PutUint32(candidate[at+8+tc.offset:], tc.value)
			raw, err := mdx.CompileTerrainSource(candidate, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 1 << 20}})
			if err != nil {
				t.Fatal("专用静态源不应受普通材质发布门筛选", err)
			}
			assertRaw(t, raw, tc.mode, tc.shading)
			if _, err = mdx.CompileClassic(candidate, mdx.ClassicCompileOptions{Target: mdx.ClassicKKWEEditorD3D8, Format: mdx.ClassicBinaryMDX}); err != nil {
				t.Fatal("把实际材质发布资格错误当成结构编译失败", err)
			}
			i, original, _ := r6CliffImporter(resourceMap{`models\r6-unsupported.mdx`: candidate})
			profile := Profile{Path: "models/r6-unsupported.mdx"}
			if _, err = i.model(&profile); err == nil || err.Error() != tc.reason || profile.Path != "models/r6-unsupported.mdx" {
				t.Fatal("未在真实普通材质发布门按原字段拒绝", profile.Path, err)
			}
			if len(i.models) != 0 || len(i.modelOrder) != 0 || len(i.modelCache) != 0 || len(i.textures) != 0 {
				t.Fatal("拒绝后留下半模型或纹理登记", i.models, i.modelCache, i.textures)
			}
			if !reflect.DeepEqual(original.reads, []string{`models\r6-unsupported0.mdx`, `models\r6-unsupported.mdx`}) || i.source(profile.Path).Source != "map" {
				t.Fatal("拒绝误由缺纹理/坏源或来源切换造成", original.reads, i.source(profile.Path))
			}
		})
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
