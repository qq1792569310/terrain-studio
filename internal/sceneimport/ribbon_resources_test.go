package sceneimport

import (
	"errors"
	"fmt"
	"strings"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
)

func r16ResourceSource(pre2, geometry bool, layers int) []byte {
	s := `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,1000}, } } Textures 2 { Bitmap { Image "a.blp", ReplaceableId 31, WrapWidth, } Bitmap { Image "b.blp", ReplaceableId 32, WrapHeight, } } Materials 1 { Material {`
	for n := 0; n < layers; n++ {
		s += fmt.Sprintf("Layer { FilterMode Blend, Unshaded, static TextureID %d, static Alpha 0.25, }", n%2)
	}
	s += "} }"
	if pre2 {
		part := r13ResourceFX[strings.Index(r13ResourceFX, "ParticleEmitter2"):strings.Index(r13ResourceFX, "PivotPoints")]
		s += part
	}
	if !pre2 {
		s += "Helper \"h0\" { ObjectId 0, } Helper \"h1\" { ObjectId 1, }"
	}
	s += `RibbonEmitter "R" { ObjectId 2, static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {0.25,0.5,0.75}, LifeSpan 2, TextureSlot 0, EmissionRate 4, Rows 1, Columns 1, MaterialID 0, Gravity 0, }`
	if geometry {
		s += `Geoset { Vertices 3 { {0,0,0},{16,0,0},{0,16,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {2}, } MaterialID 0, }`
	}
	s += "PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }"
	return []byte(s)
}
func r16ResourceFiles(source []byte) resourceMap {
	return resourceMap{"ribbon.mdl": source, "a.blp": fixtureMips(), "b.blp": fixtureMips(), "replacement.tga": r5WaterTGA(1, 1, []byte{1, 19, 53, 255})}
}
func r16ImportModel(t *testing.T, source []byte) (*importer, render.ModelAsset) {
	t.Helper()
	i, _ := r3Importer(r16ResourceFiles(source))
	p := Profile{Path: "ribbon.mdl"}
	m, e := i.modelRequest(&p, true)
	if e != nil {
		t.Fatal(e)
	}
	return i, m
}
func TestR16SceneImportRibbonPureMixedAndSpecializedSources(t *testing.T) {
	for _, v := range []struct{ pre2, geometry bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			source := r16ResourceSource(v.pre2, v.geometry, 2)
			_, m := r16ImportModel(t, source)
			if m.Ribbon == nil || m.Ribbon.Info().EmitterCount != 1 || (m.PRE2 != nil) != v.pre2 || (m.Definition != nil) != v.geometry || len(m.RibbonTextures) != 2 || len(m.Unsupported) != 0 {
				t.Fatal("纯/混合消费者未闭", m)
			}
			if v.geometry {
				d, e := mdx.CompileTerrainSource(source, mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: uint64(len(source)), MaxRetainedBytes: 16 << 20}})
				if e != nil || d.Info().GeosetCount != 1 {
					t.Fatal("专用静态GEOS链资格改变", e)
				}
			}
		})
	}
	_, empty := r16ImportModel(t, r16ResourceSource(false, false, 0))
	if empty.Ribbon == nil || len(empty.RibbonTextures) != 0 {
		t.Fatal("零层合法源被省掉")
	}
	// 007084D0把life钳到0.25；负life是合法原构造，不应充当坏源。
	source := strings.Replace(string(r16ResourceSource(false, false, 1)), "LifeSpan 2", "LifeSpan -1", 1)
	files := r16ResourceFiles([]byte(source))
	i, _ := r3Importer(files)
	clamped, e := i.model(&Profile{Path: "ribbon.mdl"})
	if e != nil || clamped.Ribbon == nil || clamped.Ribbon.Emitters()[0].LifeSpan != 0.25 {
		t.Fatal("原life下限未保留", e)
	}
	// 同路径正文改坏仍须重核，不可命中先前同profile的冷缓存。
	files["ribbon.mdl"] = []byte(strings.Replace(source, "Rows 1", "Rows 0", 1))
	if _, e = i.model(&Profile{Path: "ribbon.mdl"}); !errors.Is(e, mdx.ErrRibbonInput) {
		t.Fatal("坏冷源被旧定义缓存掩盖", e)
	}
}
func TestR16SceneImportRibbonLayersReplacementMipsAndSourceIdentity(t *testing.T) {
	source := r16ResourceSource(false, true, 2)
	i, _ := r3Importer(r16ResourceFiles(source))
	plain, e := i.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
	if e != nil {
		t.Fatal(e)
	}
	changed, e := i.modelRequest(&Profile{Path: "ribbon.mdl", TextureID: 31, TextureFile: "replacement.tga"}, true)
	if e != nil {
		t.Fatal(e)
	}
	if plain.RuntimeSourceKey != changed.RuntimeSourceKey || plain.Key == changed.Key || plain.SourceKey == changed.SourceKey || len(changed.RibbonTextures) != 2 {
		t.Fatal("源/资源/profile身份混淆")
	}
	for n, v := range changed.RibbonTextures {
		wantFlags := uint32(6)
		if n == 1 {
			wantFlags = 10
		}
		if v.SourceOrdinal != 0 || v.LayerOrdinal != uint32(n) || v.Binding.TextureID != uint32(n) || v.ReplaceableID != uint32(31+n) || v.Binding.NativeSamplerFlags != wantFlags {
			t.Fatal("全静态层/原sampler错误", v)
		}
	}
	if plain.RibbonTextures[0].Binding.Texture == changed.RibbonTextures[0].Binding.Texture || plain.RibbonTextures[1].Binding.Texture != changed.RibbonTextures[1].Binding.Texture {
		t.Fatal("ReplaceableID换错层")
	}
	original := i.textures[plain.RibbonTextures[0].Binding.Texture]
	if len(original.Levels) != 3 || original.Levels[2].Width != 1 || original.Levels[2].Height != 1 {
		t.Fatal("原mip尾被改写")
	}
	layers, e := changed.Ribbon.MaterialLayers(0)
	if e != nil || layers[0].Layer.StaticAlpha != 0.25 || layers[1].SourceLayer != 1 {
		t.Fatal("材质声明丢失", e)
	}
	layers[0].Layer.TextureID = 99
	again, _ := changed.Ribbon.MaterialLayers(0)
	if again[0].Layer.TextureID == 99 {
		t.Fatal("目录非自有副本")
	}
}
