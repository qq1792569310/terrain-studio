package mdx

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"strconv"
	"testing"
)

func r31AppearanceNumber(bits uint32) string {
	return strconv.FormatFloat(float64(math.Float32frombits(bits)), 'g', -1, 32)
}

// 输入有真实BONE/PIVT及完整UV；动态GEOA/KMTA不会借无骨特殊构造放行。
func r31AppearanceSource(geoAlpha, color, layerAlpha string) []byte {
	geo := ""
	if geoAlpha != "" || color != "" {
		geo = "GeosetAnim { GeosetId 0, " + geoAlpha + color + " }"
	}
	return []byte(`Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "appearance.blp", } }
Materials 1 { Material { Layer { FilterMode None, Unshaded, static TextureID 0, ` + layerAlpha + ` } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
Geoset {
 Vertices 3 { {-96,-96,128},{96,-96,128},{0,96,128}, }
 Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
 TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0, MinimumExtent {-96,-96,128}, MaximumExtent {96,96,128},
}` + geo)
}

func r31AppearanceInput(t testing.TB, source []byte, format ClassicFormat) []byte {
	t.Helper()
	if format == ClassicTextMDL {
		return append([]byte(nil), source...)
	}
	c, err := CompileMDL(source)
	if err != nil {
		t.Fatal("合法MDL夹具未能建立二进制输入", err)
	}
	return c.Binary
}

func r31AppearanceCompile(t testing.TB, source []byte, format ClassicFormat, domain ClassicMaterialDomain) *ClassicDefinition {
	t.Helper()
	d, err := CompileClassicGame(source, ClassicCompileOptions{format, ClassicKKWEEditorD3D8}, domain)
	if err != nil {
		t.Fatal("合法外观源未达完整定义", err)
	}
	geometry := d.ExportGeometry()
	if len(geometry.Geosets) != 1 || len(geometry.Geosets[0].UVSets) != 1 || len(geometry.Geosets[0].Draws) != 1 || !reflect.DeepEqual(geometry.Geosets[0].Draws[0].Indices, []uint16{0, 1, 2}) {
		t.Fatal("外观夹具没有真实合法GEOS/UV/非零索引")
	}
	return d
}

func r31AppearanceSample(t testing.TB, d *ClassicDefinition, input ClassicSampleInput, packed uint32, layer byte, rawBits uint32) ClassicSample {
	t.Helper()
	sample, err := d.NewSampler().Sample(input)
	if err != nil || len(sample.Geosets) != 1 || len(sample.Layers) != 1 || sample.Geosets[0].PackedBGRA != packed || sample.Layers[0].Visibility != layer || math.Float32bits(sample.Geosets[0].RawAlpha) != rawBits || sample.Geosets[0].Visible != (packed>>24 != 0) {
		t.Fatalf("真实采样外观不同：packed=%08x layer=%d raw=%08x sample=%+v err=%v", packed, layer, rawBits, sample, err)
	}
	return sample
}

func TestR91StaticGEOAWireRGBNormalization(t *testing.T) {
	t.Run("binary_static_wire_rgb", func(t *testing.T) {
		// 桥只建立无GEOA的合法几何容器；被测静态颜色正文独立写入字面wire。
		source := r31AppearanceInput(t, r31AppearanceSource("", "", "static Alpha 1,"), ClassicBinaryMDX)
		var chunk [36]byte
		copy(chunk[:4], "GEOA")
		for index, word := range [...]uint32{28, 28, 0x3f800000, 2, 0x3e800000, 0x3f000000, 0x3f400000, 0} {
			binary.LittleEndian.PutUint32(chunk[4+4*index:], word)
		}
		source = append(source, chunk[:]...)
		model, err := ParseSource(source)
		if err != nil || len(model.GeosetAnimations) != 1 || model.GeosetAnimations[0].Color != ([3]float32{.75, .5, .25}) {
			t.Fatal("静态wire RGB未归一为typed BGR", model, err)
		}
		for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
			r31AppearanceSample(t, r31AppearanceCompile(t, source, ClassicBinaryMDX, domain), r3Input(0), 0xff3f7fbf, 255, 0x3f800000)
		}
	})
	t.Run("mdl_static_wire_rgb", func(t *testing.T) {
		source := r31AppearanceSource("static Alpha 1,", "static Color {0.25,0.5,0.75},", "static Alpha 1,")
		compiled, err := CompileMDL(source)
		if err != nil {
			t.Fatal("合法静态MDL未能进入共享表示", err)
		}
		at := bytes.Index(compiled.Binary, []byte("GEOA"))
		if at < 0 || at+36 > len(compiled.Binary) {
			t.Fatal("静态MDL缺少完整GEOA固定体")
		}
		words := [3]uint32{
			binary.LittleEndian.Uint32(compiled.Binary[at+20:]),
			binary.LittleEndian.Uint32(compiled.Binary[at+24:]),
			binary.LittleEndian.Uint32(compiled.Binary[at+28:]),
		}
		if words != ([3]uint32{0x3e800000, 0x3f000000, 0x3f400000}) {
			t.Fatalf("MDL静态RGB写入内部wire的顺序不同：%08x", words)
		}
		for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
			r31AppearanceSample(t, r31AppearanceCompile(t, source, ClassicTextMDL, domain), r3Input(0), 0xff3f7fbf, 255, 0x3f800000)
		}
	})
}

func TestR31ClassicGameAppearanceQuantization(t *testing.T) {
	edge4, edge3 := r31AppearanceNumber(0x3c808040), r31AppearanceNumber(0x3c40c040)
	staticAlpha := "static Alpha " + edge4 + ","
	staticColor := "static Color {" + edge4 + "," + edge3 + ",0.5},"
	formats := []ClassicFormat{ClassicBinaryMDX, ClassicTextMDL}

	t.Run("legacy_default_and_explicit_domain", func(t *testing.T) {
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource(staticAlpha, staticColor, staticAlpha), format)
			options := ClassicCompileOptions{format, ClassicKKWEEditorD3D8}
			old, err := CompileClassic(source, options)
			if err != nil {
				t.Fatal(err)
			}
			explicit := r31AppearanceCompile(t, source, format, ClassicMaterialLegacy)
			defaultGame, err := CompileClassicGame(source, options)
			if err != nil || old.Info().Key != explicit.Info().Key || old.Info().Key != defaultGame.Info().Key {
				t.Fatal("源准入或默认参数改变了Legacy材质身份", err)
			}
			for _, d := range []*ClassicDefinition{old, explicit, defaultGame} {
				r31AppearanceSample(t, d, r3Input(0), 0x0303027f, 3, 0x3c808040)
			}
		}
	})
	t.Run("same_source_domain_identity", func(t *testing.T) {
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource(staticAlpha, staticColor, "static Alpha 1,"), format)
			frozen := append([]byte(nil), source...)
			legacy := r31AppearanceCompile(t, source, format, ClassicMaterialLegacy)
			game := r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9)
			a, b := legacy.Info(), game.Info()
			if a.Key == b.Key || a.SharedKey != b.SharedKey || a.SourceSHA != b.SourceSHA || a.Target != b.Target || a.CompilerABI != b.CompilerABI || a.RetainedBytes != b.RetainedBytes || !reflect.DeepEqual(legacy.ExportGeometry(), game.ExportGeometry()) || !bytes.Equal(source, frozen) {
				t.Fatal("外观分域污染共同正文/布局/来源或未区分完整身份", a, b)
			}
		}
	})
	t.Run("static_geoa_rgb_alpha", func(t *testing.T) {
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource(staticAlpha, staticColor, "static Alpha 1,"), format)
			game := r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9)
			r31AppearanceSample(t, game, r3Input(0), 0x0404037f, 255, 0x3c808040)
		}
	})
	t.Run("dynamic_geoa_rgb_alpha", func(t *testing.T) {
		// 静态RGB在MDX解析边界归一为typed BGR，KGAC轨道保原向量；字面分别写到相同typed BGR。
		geo := "Alpha 1 { DontInterp, 0:" + edge4 + ", }"
		color := "Color 1 { DontInterp, 0:{0.5," + edge3 + "," + edge4 + "}, }"
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource(geo, color, "static Alpha 1,"), format)
			game := r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9)
			if !game.Info().HasAnimationHandle || game.Info().BoneCount != 1 {
				t.Fatal("动态正例未进入真实HANIM/BONE链")
			}
			r31AppearanceSample(t, game, r3Input(500), 0x0404037f, 255, 0x3c808040)
			legacy := r31AppearanceCompile(t, source, format, ClassicMaterialLegacy)
			r31AppearanceSample(t, legacy, r3Input(500), 0x0303027f, 255, 0x3c808040)
		}
	})
	t.Run("static_layer_alpha", func(t *testing.T) {
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource("", "", staticAlpha), format)
			for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
				want := byte(3)
				if domain == ClassicMaterialGameD3D9 {
					want = 4
				}
				s := r31AppearanceSample(t, r31AppearanceCompile(t, source, format, domain), r3Input(0), 0xffffffff, want, 0x3f800000)
				if math.Float32bits(s.Layers[0].RawAlpha) != 0x3c808040 {
					t.Fatal("独立层raw被量化或与GEOA混合")
				}
			}
		}
	})
	t.Run("dynamic_layer_alpha", func(t *testing.T) {
		layer := "Alpha 2 { DontInterp, 0:" + edge4 + ", 500:0, }"
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource("", "", layer), format)
			game := r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9)
			r31AppearanceSample(t, game, r3Input(0), 0xffffffff, 4, 0x3f800000)
			r31AppearanceSample(t, game, r3Input(500), 0xffffffff, 0, 0x3f800000)
			if len(game.ExportGeometry().Materials[0].Layers) != 1 {
				t.Fatal("隐藏未来层被删除")
			}
		}
	})
	t.Run("opacity_division_and_stores", func(t *testing.T) {
		// 位型及byte来自事前独立SSE算术，不调用生产pack函数生成期望。
		for _, tc := range []struct {
			raw          uint32
			opacity      byte
			game, legacy byte
		}{{0x3f010200, 127, 63, 64}, {0x3d7fff7e, 64, 4, 3}, {0x3cffff7e, 128, 4, 3}, {0x3c8101c3, 254, 4, 3}, {0x3c808040, 255, 4, 3}, {0x3c808040, 0, 0, 0}, {0x3f800000, 255, 255, 255}} {
			for _, format := range formats {
				source := r31AppearanceInput(t, r31AppearanceSource("static Alpha "+r31AppearanceNumber(tc.raw)+",", "", "static Alpha 1,"), format)
				in := r3Input(0)
				in.Opacity = tc.opacity
				r31AppearanceSample(t, r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9), in, uint32(tc.game)<<24|0xffffff, 255, tc.raw)
				r31AppearanceSample(t, r31AppearanceCompile(t, source, format, ClassicMaterialLegacy), in, uint32(tc.legacy)<<24|0xffffff, 255, tc.raw)
			}
		}
	})
	t.Run("defaults_and_visibility", func(t *testing.T) {
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource("", "", "static Alpha 1,"), format)
			r31AppearanceSample(t, r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9), r3Input(0), 0xffffffff, 255, 0x3f800000)
			source = r31AppearanceInput(t, r31AppearanceSource("static Alpha 0,", "", "static Alpha 1,"), format)
			r31AppearanceSample(t, r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9), r3Input(0), 0x00ffffff, 255, 0)
			// 两个正byte不能被一个任意raw乘积或最终combined0可见性替代。
			source = r31AppearanceInput(t, r31AppearanceSource("static Alpha 0.05,", "", "static Alpha 0.25,"), format)
			r31AppearanceSample(t, r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9), r3Input(0), 0x0cffffff, 63, 0x3d4ccccd)
		}
	})
	t.Run("finite_and_dynamic_clamp", func(t *testing.T) {
		for _, format := range formats {
			source := r31AppearanceInput(t, r31AppearanceSource("Alpha 2 { DontInterp, 0:-1, 500:2, }", "Color 1 { DontInterp, 0:{-1,2,0.5}, }", "Alpha 2 { DontInterp, 0:-1, 500:2, }"), format)
			game := r31AppearanceCompile(t, source, format, ClassicMaterialGameD3D9)
			r31AppearanceSample(t, game, r3Input(0), 0x007fff00, 0, 0)
			r31AppearanceSample(t, game, r3Input(500), 0xff7fff00, 255, 0x3f800000)
		}
		source := r31AppearanceInput(t, r31AppearanceSource("static Alpha 1,", "", "static Alpha 1,"), ClassicBinaryMDX)
		at := bytes.Index(source, []byte("GEOA"))
		if at < 0 || at+36 > len(source) {
			t.Fatal("坏值负例缺少完整GEOA固定体")
		}
		binary.LittleEndian.PutUint32(source[at+12:], 0x7fc00000)
		for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
			if d, err := CompileClassicGame(source, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, domain); err == nil || d != nil {
				t.Fatal("非有限静态GEOA未明确拒绝", domain)
			}
		}
	})
	t.Run("publication_and_sample_key", func(t *testing.T) {
		source := append(r16MixedSource(false), []byte("GeosetAnim { GeosetId 0, "+staticAlpha+" }")...)
		state := r16Publish(t, r16New(t, r16Compile(t, source)), 1, 0, 0)
		pub := state.publication
		pubBefore := pub.Info()
		game := r31AppearanceCompile(t, source, ClassicTextMDL, ClassicMaterialGameD3D9)
		legacy := r31AppearanceCompile(t, source, ClassicTextMDL, ClassicMaterialLegacy)
		// 混合源的真实材质层raw=.25；独立byte为63，不能重用主网格alpha。
		input := pub.ClassicInput(255)
		r31AppearanceSample(t, game, input, 0x04ffffff, 63, 0x3c808040)
		r31AppearanceSample(t, legacy, input, 0x03ffffff, 63, 0x3c808040)
		plain := input
		plain.Publication = nil
		r31AppearanceSample(t, game, plain, 0x04ffffff, 63, 0x3c808040)
		key, err := game.PrepareSampleKey(input)
		if err != nil {
			t.Fatal(err)
		}
		other, err := game.PrepareSampleKey(input)
		if err != nil || !key.Equivalent(other) {
			t.Fatal("同一publication不能证明同外观输入", err)
		}
		input.Opacity = 127
		changed, err := game.PrepareSampleKey(input)
		if err != nil || key.Equivalent(changed) || !reflect.DeepEqual(pub.Info(), pubBefore) {
			t.Fatal("opacity误复用或采样回写共同publication", err)
		}
		sampler := game.NewSampler()
		first, err := sampler.Sample(pub.ClassicInput(255))
		if err != nil {
			t.Fatal(err)
		}
		frozen := append([]ClassicGeosetSample(nil), first.Geosets...)
		if _, err = sampler.Sample(input); err != nil || frozen[0].PackedBGRA != 0x04ffffff {
			t.Fatal("后采样污染已复制外观正文", err)
		}
	})
}
