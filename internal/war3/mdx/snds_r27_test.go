package mdx

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// 原格式字节和黄金字段分别固定；不从产品解析或采样结果生成预期。
func r27SNDSChunk(tag string, payload []byte) []byte {
	out := append([]byte(tag), 0, 0, 0, 0)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(payload)))
	return append(out, payload...)
}

func r27SNDSAppend(source, payload []byte) []byte {
	out := append([]byte(nil), source...)
	return append(out, r27SNDSChunk("SNDS", payload)...)
}

func r27SNDSPayload(count int) []byte {
	out := make([]byte, count*272)
	for i := 0; i < count; i++ {
		body := out[i*272 : (i+1)*272]
		if i == 0 {
			copy(body, "r27-a.wav")
			binary.LittleEndian.PutUint32(body[260:], 0x40200000)
			binary.LittleEndian.PutUint32(body[264:], 0x40700000)
			binary.LittleEndian.PutUint32(body[268:], 0x11223344)
		} else {
			copy(body, "r27-b.wav")
			binary.LittleEndian.PutUint32(body[260:], 0x3f000000)
			binary.LittleEndian.PutUint32(body[264:], 0x3f800000)
			binary.LittleEndian.PutUint32(body[268:], 0xaabbccdd)
		}
	}
	return out
}

func r27SNDSRecords(t *testing.T, m *Model, count int, text bool) {
	t.Helper()
	if m == nil || len(m.Sounds) != count {
		t.Fatalf("合法声音描述符数量错误：model=%v，期望%d条", m, count)
	}
	wantPaths := []string{"r27-a.wav", "r27-b.wav"}
	wantWords := [][3]uint32{{0x40200000, 0x40700000, 0x11223344}, {0x3f000000, 0x3f800000, 0xaabbccdd}}
	for i, sound := range m.Sounds {
		flags := wantWords[i][2]
		if text {
			flags = 0
		}
		if sound.Path != wantPaths[i] || math.Float32bits(sound.MaximumDistance) != wantWords[i][0] || math.Float32bits(sound.MinimumDistance) != wantWords[i][1] || sound.Flags != flags {
			t.Fatalf("声音描述符%d偏离事前字段：%+v", i, sound)
		}
	}
	for _, warning := range m.Warnings {
		if strings.Contains(warning, "SNDS") {
			t.Fatalf("合法SNDS被降为警告：%s", warning)
		}
	}
}

func r27SNDSError(t *testing.T, err error, size int) {
	t.Helper()
	want := fmt.Sprintf("mdx: SNDS字节数%d不是272的整数倍", size)
	if err == nil || err.Error() != want || errors.Is(err, ErrNoGeometry) || errors.Is(err, ErrClassicUnsupported) || errors.Is(err, ErrPRE2Unsupported) || errors.Is(err, ErrRibbonUnsupported) {
		t.Fatalf("坏SNDS未原样传播结构错误：得到%v，期望%s", err, want)
	}
}

func r27SNDSBadParse(t *testing.T, source []byte, size int) {
	t.Helper()
	m, err := Parse(source)
	if m != nil {
		t.Fatal("坏SNDS发布了局部普通模型")
	}
	r27SNDSError(t, err, size)
}

func r27SNDSBinary(t *testing.T, text []byte) []byte {
	t.Helper()
	compiled, err := CompileMDL(text)
	if err != nil {
		t.Fatal("合法夹具规范编码失败", err)
	}
	return compiled.Binary
}

func r27SNDSClassicSample(t *testing.T, d *ClassicDefinition) {
	t.Helper()
	if d == nil || d.Info().GeosetCount != 1 || !d.Info().Dependencies.Sounds {
		t.Fatal("合法SNDS没有保留完整主网格和声音依赖")
	}
	geometry := d.ExportGeometry()
	if len(geometry.Geosets) != 1 || !reflect.DeepEqual(geometry.Geosets[0].Vertices, []float32{0, 0, 0, 1, 0, 0, 0, 1, 0}) {
		t.Fatal("合法SNDS改变原三角顶点")
	}
	input := r3Input(0)
	input.Time.Sequence = -1
	sample, err := d.NewSampler().Sample(input)
	if err != nil || len(sample.Geosets) != 1 || !sample.Geosets[0].Visible || len(sample.Layers) != 1 || sample.Layers[0].TextureID != 0 || sample.Layers[0].Visibility != 255 || sample.Layers[0].RawAlpha != 1 {
		t.Fatal("合法SNDS主网格未到真实可见采样层", sample, err)
	}
}

func r27SNDSMeshMDL() []byte {
	return []byte(`Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "a.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Geoset {
 Vertices 3 { {0,0,0}, {1,0,0}, {0,1,0}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup { 0, 0, 0, }
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices { 0 }, }
 MaterialID 0,
}
Sounds 1 { SoundFile { Path "r27-a.wav", MaximumDistance 2.5, MinimumDistance 3.75, } }
`)
}

func TestR27SNDSSourceFailurePropagationAndValidConsumers(t *testing.T) {
	options := ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}
	for _, tc := range []struct {
		name  string
		count int
	}{{"legal_zero", 0}, {"legal_272", 1}, {"legal_544", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := Parse(r27SNDSAppend(r3BinaryMesh(), r27SNDSPayload(tc.count)))
			if err != nil || m == nil || len(m.Geosets) != 1 {
				t.Fatal("合法SNDS未完整读入普通模型", err)
			}
			r27SNDSRecords(t, m, tc.count, false)
		})
	}
	for _, size := range []int{1, 271, 273, 543} {
		t.Run(fmt.Sprintf("bad_%d", size), func(t *testing.T) {
			r27SNDSBadParse(t, r27SNDSAppend(r3BinaryMesh(), make([]byte, size)), size)
		})
	}
	t.Run("bad_before_geos", func(t *testing.T) {
		original := r3BinaryMesh()
		at := bytes.Index(original, []byte("GEOS"))
		if at < 16 {
			t.Fatal("独立主网格夹具缺少GEOS头")
		}
		source := append([]byte(nil), original[:at]...)
		source = append(source, r27SNDSChunk("SNDS", make([]byte, 271))...)
		source = append(source, original[at:]...)
		r27SNDSBadParse(t, source, 271)
	})
	t.Run("bad_then_valid", func(t *testing.T) {
		source := r27SNDSAppend(r3BinaryMesh(), make([]byte, 271))
		r27SNDSBadParse(t, r27SNDSAppend(source, r27SNDSPayload(1)), 271)
	})
	t.Run("valid_then_bad", func(t *testing.T) {
		source := r27SNDSAppend(r3BinaryMesh(), r27SNDSPayload(1))
		r27SNDSBadParse(t, r27SNDSAppend(source, make([]byte, 271)), 271)
	})
	t.Run("parse_source", func(t *testing.T) {
		m, err := ParseSource(r27SNDSAppend(r3BinaryMesh(), r27SNDSPayload(1)))
		if err != nil {
			t.Fatal("合法共享源读入失败", err)
		}
		r27SNDSRecords(t, m, 1, false)
		m, err = ParseSource(r27SNDSAppend(r3BinaryMesh(), make([]byte, 271)))
		if m != nil {
			t.Fatal("共享源发布坏SNDS模型")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("parse_source_object_ids", func(t *testing.T) {
		m, err := ParseSourceWithObjectIDs(r27SNDSAppend(r3BinaryMesh(), r27SNDSPayload(1)))
		if err != nil {
			t.Fatal("合法文本ObjectID桥读入失败", err)
		}
		r27SNDSRecords(t, m, 1, false)
		m, err = ParseSourceWithObjectIDs(r27SNDSAppend(r3BinaryMesh(), make([]byte, 271)))
		if m != nil {
			t.Fatal("ObjectID桥发布坏SNDS模型")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("source_asset", func(t *testing.T) {
		asset, err := ParseSourceAsset(r27SNDSAppend(r3BinaryMesh(), r27SNDSPayload(1)), "MDX")
		if err != nil || asset == nil {
			t.Fatal("合法不可变源资产失败", err)
		}
		m, _ := asset.Snapshot()
		r27SNDSRecords(t, m, 1, false)
		asset, err = ParseSourceAsset(r27SNDSAppend(r3BinaryMesh(), make([]byte, 271)), "MDX")
		if asset != nil {
			t.Fatal("坏SNDS生成不可变源资产")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("lighting", func(t *testing.T) {
		text := []byte(`Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,60000}, } }
Light "r27-sun" { ObjectId 0, Directional, static Color {1,0.5,0.25}, static Intensity 2, static AmbColor {0.2,0.4,0.6}, static AmbIntensity 1, }
PivotPoints 1 { {0,0,0}, }`)
		source := r27SNDSBinary(t, text)
		lighting, err := ParseLighting(r27SNDSAppend(source, r27SNDSPayload(1)))
		if err != nil || lighting == nil || lighting.Model == nil || len(lighting.Lights) != 1 || lighting.Lights[0].Type != 1 {
			t.Fatal("合法DNC未读入一个真实方向灯", err)
		}
		r27SNDSRecords(t, lighting.Model, 1, false)
		rig, err := lighting.Model.BuildSceneLightRig()
		if err != nil || rig == nil || rig.CameraDependent || len(rig.EmitterGroups) != 1 {
			t.Fatal("合法DNC未到固定真实灯rig", err)
		}
		lighting, err = ParseLighting(r27SNDSAppend(source, make([]byte, 271)))
		if lighting != nil {
			t.Fatal("坏SNDS发布DNC模型")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("classic", func(t *testing.T) {
		good := r27SNDSAppend(r3BinaryMesh(), r27SNDSPayload(1))
		bad := r27SNDSAppend(r3BinaryMesh(), make([]byte, 271))
		for _, source := range [][]byte{good, bad} {
			if _, err := QuoteRibbonCompile(source, options, 1<<30); err != nil {
				t.Fatal("完整SNDS外层被报价提前拒绝", err)
			}
		}
		d, err := CompileClassic(good, options)
		if err != nil {
			t.Fatal("合法SNDS完整主网格定义失败", err)
		}
		r27SNDSClassicSample(t, d)
		d, err = CompileClassic(bad, options)
		if d != nil {
			t.Fatal("坏SNDS发布普通主网格定义")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("pre2", func(t *testing.T) {
		source := r27SNDSBinary(t, r13PRE2Source(1, "", "", nil))
		d, err := CompilePRE2(r27SNDSAppend(source, r27SNDSPayload(1)), options)
		if err != nil || d == nil || d.Info().EmitterCount != 1 || !d.Info().Dependencies.PRE2 || !d.Info().Dependencies.Sounds {
			t.Fatal("合法SNDS未到真实PRE2完整定义", err)
		}
		d, err = CompilePRE2(r27SNDSAppend(source, make([]byte, 271)), options)
		if d != nil {
			t.Fatal("坏SNDS发布PRE2定义")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("ribbon", func(t *testing.T) {
		source := r27SNDSBinary(t, r16Source("", 0))
		good := r27SNDSAppend(source, r27SNDSPayload(1))
		bad := r27SNDSAppend(source, make([]byte, 271))
		quote, err := QuoteRibbonCompile(good, options, 1<<30)
		if err != nil {
			t.Fatal("合法RIBB报价失败", err)
		}
		badQuote, err := QuoteRibbonCompile(bad, options, 1<<30)
		if err != nil {
			t.Fatal("完整坏SNDS在RIBB报价被提前拒绝", err)
		}
		d, err := CompileRibbon(good, options, RibbonCompileBudget{quote.WorkspacePeakUpper, quote.RetainedUpper, quote.WorkStepsUpper})
		if err != nil || d == nil || d.Info().EmitterCount != 1 || !d.Info().Dependencies.RIBB || !d.Info().Dependencies.Sounds {
			t.Fatal("合法SNDS未保真实Ribbon定义及声音资格", err)
		}
		candidate := r16Candidate(t, r16New(t, d), 1, 1)
		if err = candidate.Publish(r16Pose(0), ModelPublishHooks{}); !errors.Is(err, ErrRibbonUnsupported) {
			t.Fatal("合法声音依赖错误松动原Ribbon发布门", err)
		}
		d, err = CompileRibbon(bad, options, RibbonCompileBudget{badQuote.WorkspacePeakUpper, badQuote.RetainedUpper, badQuote.WorkStepsUpper})
		if d != nil {
			t.Fatal("坏SNDS发布Ribbon定义")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("mdl_bridge", func(t *testing.T) {
		source := r27SNDSMeshMDL()
		m, err := ParseMDLSource(source)
		if err != nil || m == nil || len(m.Geosets) != 1 {
			t.Fatal("合法Sounds文本桥完整源失败", err)
		}
		r27SNDSRecords(t, m, 1, true)
		asset, err := ParseSourceAsset(source, "MDL")
		if err != nil || asset == nil {
			t.Fatal("合法Sounds文本源资产失败", err)
		}
		m, _ = asset.Snapshot()
		r27SNDSRecords(t, m, 1, true)
		d, err := CompileClassic(source, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal("合法Sounds文本主网格失败", err)
		}
		r27SNDSClassicSample(t, d)
	})
	t.Run("dedicated_terrain", func(t *testing.T) {
		source := r3BinaryMesh()
		baseline, err := CompileTerrainSource(source, tsopts(ClassicBinaryMDX))
		if err != nil || baseline == nil || baseline.Info().GeosetCount != 1 {
			t.Fatal("合法专用地形源基线失败", err)
		}
		parsed, err := ParseSource(source)
		if err != nil || parsed == nil || len(parsed.Geosets) != 1 || parsed.Geosets[0].VertexCount != 3 || len(parsed.Geosets[0].UVSets) != 1 || len(parsed.Geosets[0].UVs) != 6 {
			t.Fatal("同一合法几何源未到共享读入入口", err)
		}
		bad := r27SNDSAppend(source, make([]byte, 271))
		d, err := CompileTerrainSource(bad, tsopts(ClassicBinaryMDX))
		if err != nil || d == nil {
			t.Fatal("普通SNDS门侵入独立地形factory", err)
		}
		want, got := baseline.Export(), d.Export()
		if !reflect.DeepEqual(got.Geosets, want.Geosets) || !reflect.DeepEqual(got.Materials, want.Materials) || !reflect.DeepEqual(got.Textures, want.Textures) || d.Info().GeosetCount != 1 {
			t.Fatal("专用地形factory改变原几何或材质")
		}
		m, err := ParseSource(bad)
		if m != nil {
			t.Fatal("普通共享源错误采用专用factory的忽略规则")
		}
		r27SNDSError(t, err, 271)
	})
	t.Run("unknown_tag", func(t *testing.T) {
		source := append(append([]byte(nil), r3BinaryMesh()...), r27SNDSChunk("R27X", make([]byte, 271))...)
		m, err := Parse(source)
		if err != nil || m == nil || len(m.Geosets) != 1 || len(m.Sounds) != 0 {
			t.Fatal("SNDS结构门误拒完整未知tag", err)
		}
	})
}
