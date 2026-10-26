package render

import (
	"math"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
)

func TestTerrainOriginalUVGoldenAndSampling(t *testing.T) {
	// 数值冻结自work25/native-uv-oracle01.json的KKWE原指令输出，不用产品函数生成期望。
	cases := []struct {
		variation int
		u, v      float32
	}{{0, .501953125, .24609375}, {15, .876953125, .99609375}, {16, .376953125, .99609375}, {17, .001953125, .24609375}, {18, .501953125, .24609375}, {31, .626953125, .99609375}}
	for _, c := range cases {
		uv := nativeGroundUV(nativeGroundCell(8, c.variation), 8, 0, 0)
		if math.Float32bits(uv[0]) != math.Float32bits(c.u) || math.Float32bits(uv[1]) != math.Float32bits(c.v) {
			t.Fatalf("原UV不符：variation=%d got=%v want=%v", c.variation, uv, [2]float32{c.u, c.v})
		}
	}
	if uv := nativeGroundUV(0, 4, 0, 1); uv != ([2]float32{.0078125, .2421875}) {
		t.Fatal("S32完整区间映射被源像素尺寸或半texel替代", uv)
	}
	if err := validateGroundProfile(DefaultGroundProfile()); err != nil {
		t.Fatal(err)
	}
	for _, c := range []GroundProfile{{}, {Target: GroundKKWEEditorD3D8, TextureQuality: 3, LegacyMaxDimension: 512}, {Target: GroundKKWEEditorD3D8, LegacyMaxDimension: 513}} {
		if validateGroundProfile(c) == nil {
			t.Fatal("未知配置冒用默认", c)
		}
	}
	one := TextureAsset{Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 2, Height: 2, Pixels: make([]byte, 16)}}}
	o, err := textureSampler(one)
	if err != nil || o.MinFilter != gpu_types.FilterLinear || o.MagFilter != gpu_types.FilterLinear || o.MipmapLinear || o.RepeatU || o.RepeatV {
		t.Fatal("原级单层采样错误", o, err)
	}
	one.Levels = append(one.Levels, rendering.TextureMipRGBA{Width: 1, Height: 1, Pixels: make([]byte, 4)})
	if _, err = textureSampler(one); err == nil {
		t.Fatal("普通ground偷偷接纳完整mip链")
	}
}

func TestTerrainIndependentLayerMaterialBoundaries(t *testing.T) {
	s := testScene(2)
	s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, 123)
	// 同像素的两个逻辑对象仍分组；blend取已发布材质tag，不能取chunk首组。
	s.Ground = append(s.Ground, GroundTexture{TileID: 123, Texture: AssetKey{1}, Columns: 4})
	s.Terrain.Points[1][4] = 1
	td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	c := td.buildChunk(0, nil)
	if len(c.groups) != 2 || c.groups[0].palette != 0 || c.groups[0].blend != BlendOpaque || c.groups[1].palette != 1 || c.groups[1].blend != BlendAlpha {
		t.Fatal("原表/alpha边界被合并", c.groups)
	}
	for _, g := range c.groups {
		if len(g.indices) != 6 || len(g.vertices) != 4 {
			t.Fatal("独立层不是独立4顶点/6索引")
		}
	}
	// 冷目录允许同一逻辑纹理对象被不同palette记录引用；异档仍须分开。
	td.runtimeObjects[1] = td.runtimeObjects[0]
	aliased := td.buildChunk(0, nil)
	if len(aliased.groups) != 2 || aliased.groups[0].blend != BlendOpaque || aliased.groups[1].blend != BlendAlpha || aliased.groups[0].palette != 0 || aliased.groups[1].palette != 1 {
		t.Fatal("同对象的零/非零tag被合成同档，或原记录序改变", aliased.groups)
	}
	for i := range s.Terrain.Points {
		s.Terrain.Points[i][4] = 1
	}
	first, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	actual := first.buildChunk(0, nil)
	if len(actual.groups) != 1 || actual.groups[0].palette != 1 || actual.groups[0].blend != BlendAlpha {
		t.Fatal("没有tag0时，首实际组也必须消费非零tag的mode2", actual.groups)
	}
	opaque := pipelineSettings(pipelineKey{terrain: true})
	overlay := pipelineSettings(pipelineKey{terrain: true, blend: BlendAlpha})
	shade := pipelineSettings(pipelineKey{shade: true, blend: BlendAlpha})
	if opaque.ColorBlendAttachments[0].BlendEnable || !opaque.DepthStencil.DepthWriteEnable {
		t.Fatal("base mode0发生blend或丢深度")
	}
	for _, p := range []rendering.ShaderPipelineDataCompiled{overlay, shade} {
		b := p.ColorBlendAttachments[0]
		if !p.DepthStencil.DepthWriteEnable || b.SrcColorBlendFactor != gpu_enums.BlendFactorSrcAlpha || b.SrcAlphaBlendFactor != gpu_enums.BlendFactorSrcAlpha || b.DstAlphaBlendFactor != gpu_enums.BlendFactorOneMinusSrcAlpha {
			t.Fatal("mode2不是原RGB/A统一混合和LEQUAL写深度", p)
		}
	}
	for _, f := range []gpu_types.Format{gpu_types.FormatR8g8b8a8Unorm, gpu_types.FormatB8g8r8a8Unorm} {
		if !numericPresentationFormat(f) {
			t.Fatal("UNORM原数字路径误拒", f)
		}
	}
	if numericPresentationFormat(gpu_types.FormatR8g8b8a8Srgb) {
		t.Fatal("额外sRGB编码路径未经处理却接纳")
	}
}
