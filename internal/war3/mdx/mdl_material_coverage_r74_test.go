package mdx

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

func TestR74MDLMaterialKeywords(t *testing.T) {
	// 828240/8284B0的原词到原word；Bitmap同名词仍属于TEXS，不从被测位表造预期。
	cases := []struct {
		name, material, layer, bitmap       string
		wantMaterial, wantLayer, wantBitmap uint32
	}{
		{"material_unfogged", "Unfogged,", "Unshaded,", "", 0x04, 0x01, 0},
		{"layer_wrap_width", "", "Unshaded, WrapWidth,", "", 0, 0x05, 0},
		{"layer_wrap_height", "", "Unshaded, WrapHeight,", "", 0, 0x09, 0},
		{"full_native_material", "ConstantColor, TwoSided, Unfogged, SortPrimsNearZ, SortPrimsFarZ, FullResolution,", "Unshaded, WrapWidth, WrapHeight,", "WrapWidth, WrapHeight,", 0x3f, 0x0d, 0x03},
		{"unfogged_contexts", "Unfogged,", "Unshaded, Unfogged, WrapWidth, WrapHeight,", "WrapWidth, WrapHeight,", 0x04, 0x2d, 0x03},
		{"existing_word_preserved", "ConstantColor, TwoSided, SortPrimsNearZ, SortPrimsFarZ, FullResolution,", "Unshaded, SphereEnvMap, TwoSided, Unfogged, NoDepthTest, NoDepthSet,", "WrapWidth, WrapHeight,", 0x3b, 0xf3, 0x03},
	}
	for _, tc := range cases {
		source := []byte(fmt.Sprintf(`Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "a.blp", %s } }
Materials 1 { Material { %s PriorityPlane -7,
 Layer { FilterMode Blend, %s static TextureID 0, CoordId 0, static Alpha 0.75, }
} }
Geoset {
 Vertices 3 { {0,0,0}, {1,0,0}, {0,1,0}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup { 0, 0, 0, }
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices { 0 }, }
 MaterialID 0,
}
Bone "root" { ObjectId 0, GeosetId 0, GeosetAnimId -1, }
PivotPoints 1 { {0,0,0}, }
`, tc.bitmap, tc.material, tc.layer))
		before := append([]byte(nil), source...)
		model, err := ParseMDLSource(source)
		if err != nil {
			t.Fatalf("%s：合法完整MDL被拒：%v", tc.name, err)
		}
		if !bytes.Equal(source, before) {
			t.Fatalf("%s：解析改写原文本", tc.name)
		}
		if model.SourceVersion != 800 || model.Version != 800 || len(model.Materials) != 1 || len(model.Materials[0].Layers) != 1 || len(model.Textures) != 1 || len(model.Geosets) != 1 || len(model.Nodes) != 1 {
			t.Fatalf("%s：完整源目录／版本丢失", tc.name)
		}
		material, layer, texture := model.Materials[0], model.Materials[0].Layers[0], model.Textures[0]
		if material.RenderMode != tc.wantMaterial || layer.Shading != tc.wantLayer || texture.Flags != tc.wantBitmap {
			t.Fatalf("%s：原word material=%#x layer=%#x bitmap=%#x，要%#x/%#x/%#x", tc.name, material.RenderMode, layer.Shading, texture.Flags, tc.wantMaterial, tc.wantLayer, tc.wantBitmap)
		}
		if material.PriorityPlane != -7 || layer.FilterMode != 2 || layer.TextureID != 0 || layer.CoordID != 0 || layer.Alpha != .75 || texture.Path != "a.blp" {
			t.Fatalf("%s：改动了原材质／纹理字段", tc.name)
		}
		geo := model.Geosets[0]
		if !reflect.DeepEqual(geo.Vertices, []float32{0, 0, 0, 1, 0, 0, 0, 1, 0}) || !reflect.DeepEqual(geo.UVs, []float32{0, 0, 1, 0, 0, 1}) || !reflect.DeepEqual(geo.Indices, []uint16{0, 1, 2}) || !reflect.DeepEqual(geo.MatrixGroups, [][]uint32{{0}}) {
			t.Fatalf("%s：改动了实际GEOS／UV／骨骼组", tc.name)
		}
	}
}
