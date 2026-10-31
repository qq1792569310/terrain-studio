package sceneimport

import (
	"errors"
	"fmt"
	"strings"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
)

// r16ResourceNoBoneSource保留首轮无BONE的原夹具；GEOS的MATS{2}没有本模型palette生产者。
func r16ResourceNoBoneSource(pre2, geometry bool, layers int) []byte {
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

// r16ResourceBoneSlotSource另建真实Bone槽正例，不改写原无Bone负源。
func r16ResourceBoneSlotSource(pre2 bool, layers int) []byte {
	s := string(r16ResourceNoBoneSource(pre2, true, layers))
	s = strings.Replace(s, "Geoset {", `Bone "r16-bound" { ObjectId 3, GeosetId Multiple, GeosetAnimId None, } Geoset {`, 1)
	s = strings.Replace(s, "Matrices {2}", "Matrices {0}", 1)
	s = strings.Replace(s, "PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }", "PivotPoints 4 { {0,0,0},{0,0,0},{0,0,0},{3,5,7}, }", 1)
	return []byte(s)
}

func r16ResourceSource(pre2, geometry bool, layers int) []byte {
	if geometry {
		return r16ResourceBoneSlotSource(pre2, layers)
	}
	return r16ResourceNoBoneSource(pre2, false, layers)
}

func r16AssertResourceBoneSlot(t *testing.T, source []byte, definition *mdx.ClassicDefinition) {
	t.Helper()
	parsed, e := mdx.ParseMDLSource(source)
	if e != nil {
		t.Fatal(e)
	}
	if len(parsed.Nodes) != 4 || parsed.Nodes[3].Kind != "BONE" || parsed.Nodes[3].ObjectID != 3 || parsed.Nodes[3].ParentID != -1 || len(parsed.Pivots) != 4 || parsed.Pivots[3] != [3]float32{3, 5, 7} {
		t.Fatal("合法正例的visual3与独立pivot未闭合", parsed.Nodes, parsed.Pivots)
	}
	g := definition.ExportGeometry()
	if len(g.BoneSlotToVisualNode) != 1 || g.BoneSlotToVisualNode[0] != 3 || len(g.Geosets) != 1 || len(g.Geosets[0].MATS) != 1 || g.Geosets[0].MATS[0] != 0 || g.Geosets[0].SkinMode != mdx.ClassicRigidWorld {
		t.Fatal("合法正例把MATS Bone槽误当visual ID", g.BoneSlotToVisualNode, g.Geosets)
	}
	if len(g.Identities) != 4 || g.Identities[3].Kind != "BONE" || g.Identities[3].VisualID != 3 || g.Identities[3].BoneSlot != 0 || g.Identities[3].FileObjectID != 3 {
		t.Fatal("合法正例的源身份/visual/Bone槽未分域", g.Identities)
	}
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
	for _, pre2 := range []bool{false, true} {
		t.Run(fmt.Sprint("无Bone原源MATS2未支持-", pre2), func(t *testing.T) {
			source := r16ResourceNoBoneSource(pre2, true, 2)
			options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
			if _, e := mdx.CompileClassic(source, options); !errors.Is(e, mdx.ErrClassicUnsupported) {
				t.Fatal("原无Bone/HANIM源须保V3具名负合同，不冒原生安全拒绝", e)
			}
			i, _ := r3Importer(r16ResourceFiles(source))
			if _, e := i.modelRequest(&Profile{Path: "ribbon.mdl"}, true); !errors.Is(e, mdx.ErrClassicUnsupported) {
				t.Fatal("资源入口丢失原无Bone源的未支持原因", e)
			}
			game, _ := r3Importer(r16ResourceFiles(source))
			model, e := game.model(&Profile{Path: "ribbon.mdl"})
			if e != nil || model.Definition == nil || model.Ribbon == nil || (model.PRE2 != nil) != pre2 || model.NodePose == nil {
				t.Fatal("正式Game无骨WORLD或原FX没有完整准入", e)
			}
			geometry := model.Definition.ExportGeometry()
			if model.NodeDomain != mdx.ClassicNodeGameArithmetic || !model.Definition.Info().HasAnimationHandle || len(geometry.BoneSlotToVisualNode) != 0 || len(geometry.Geosets) != 1 || geometry.Geosets[0].SkinMode != mdx.ClassicNoAnimationTree || len(geometry.Geosets[0].MATS) != 1 || geometry.Geosets[0].MATS[0] != 2 || len(model.Textures) != 2 || len(model.RibbonTextures) != 2 {
				t.Fatal("Game政策改写源组或省略材质／真实效果", geometry)
			}
		})
	}
	for _, v := range []struct{ pre2, geometry bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			source := r16ResourceSource(v.pre2, v.geometry, 2)
			_, m := r16ImportModel(t, source)
			if m.Ribbon == nil || m.Ribbon.Info().EmitterCount != 1 || (m.PRE2 != nil) != v.pre2 || (m.Definition != nil) != v.geometry || len(m.RibbonTextures) != 2 || len(m.Unsupported) != 0 {
				t.Fatal("纯/混合消费者未闭", m)
			}
			if v.geometry {
				r16AssertResourceBoneSlot(t, source, m.Definition)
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
