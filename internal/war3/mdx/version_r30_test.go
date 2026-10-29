package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// 字面记录沿已封work15读取合同；只用现编码器准备输入，不从解析结果生成预期。
type r30VersionChunk struct {
	tag  string
	body []byte
}

func r30VersionChunks(t testing.TB, source []byte) []r30VersionChunk {
	t.Helper()
	if len(source) < 4 || string(source[:4]) != "MDLX" {
		t.Fatal("夹具没有MDLX")
	}
	var out []r30VersionChunk
	for p := 4; p < len(source); {
		if len(source)-p < 8 {
			t.Fatal("夹具chunk头截断")
		}
		n := int(binary.LittleEndian.Uint32(source[p+4:]))
		if n > len(source)-p-8 {
			t.Fatal("夹具chunk越界")
		}
		out = append(out, r30VersionChunk{string(source[p : p+4]), append([]byte(nil), source[p+8:p+8+n]...)})
		p += 8 + n
	}
	return out
}
func r30VersionJoin(chunks ...r30VersionChunk) []byte {
	out := []byte("MDLX")
	for _, c := range chunks {
		out = append(out, r27SNDSChunk(c.tag, c.body)...)
	}
	return out
}
func r30VersionSet(t testing.TB, source []byte, version uint32) []byte {
	t.Helper()
	out := append([]byte(nil), source...)
	if len(out) < 16 || string(out[4:8]) != "VERS" || binary.LittleEndian.Uint32(out[8:12]) != 4 {
		t.Fatal("夹具首VERS不是四字节")
	}
	binary.LittleEndian.PutUint32(out[12:16], version)
	return out
}
func r30VersionBinary(t testing.TB, text []byte) []byte {
	t.Helper()
	c, e := CompileMDL(text)
	if e != nil {
		t.Fatal("合法输入编码失败", e)
	}
	return c.Binary
}

const r30VersionGeoset = `Geoset {
 Vertices 3 { {0,0,0}, {1,0,0}, {0,1,0}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0,
}`
const r30VersionBone = `Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, } `

func r30VersionMeshText() []byte {
	return []byte(`Version { FormatVersion 800, } Textures 1 { Bitmap { Image "a.blp", } } Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } } ` + r30VersionGeoset)
}
func r30VersionMixedText(joint bool) []byte {
	nodes, n := r30VersionBone+r16Node(1, -1), 2
	if joint {
		p := string(r13PRE2Source(1, "", "", nil))
		a, b := strings.Index(p, "ParticleEmitter2"), strings.Index(p, "PivotPoints")
		nodes += strings.Replace(p[a:b], "ObjectId 0", "ObjectId 2", 1)
		n = 3
	}
	return append(r16Source(nodes, n), []byte(r30VersionGeoset)...)
}
func r30VersionQuote(t testing.TB, source []byte, format ClassicFormat) RibbonCompileQuote {
	t.Helper()
	q, e := QuoteRibbonCompile(source, ClassicCompileOptions{format, ClassicKKWEEditorD3D8}, 1<<30)
	if e != nil {
		t.Fatal("合法输入未过有界报价", e)
	}
	return q
}
func r30VersionBudget(q RibbonCompileQuote) RibbonCompileBudget {
	return RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper}
}
func r30VersionSample(t testing.TB, d *ClassicDefinition) {
	t.Helper()
	if d == nil || d.Info().GeosetCount != 1 {
		t.Fatal("合法输入没有主网格定义")
	}
	g := d.ExportGeometry()
	if len(g.Geosets) != 1 || !reflect.DeepEqual(g.Geosets[0].Vertices, []float32{0, 0, 0, 1, 0, 0, 0, 1, 0}) || !reflect.DeepEqual(g.Geosets[0].UVSets, [][]float32{{0, 0, 1, 0, 0, 1}}) {
		t.Fatal("合法输入未保真实几何/UV")
	}
	in := r3Input(0)
	in.Time.Sequence = d.Info().DefaultSequence
	got, e := d.NewSampler().Sample(in)
	if e != nil || len(got.Geosets) != 1 || !got.Geosets[0].Visible || len(got.Layers) != 1 || got.Layers[0].Visibility == 0 || got.Layers[0].TextureID != 0 {
		t.Fatal("源没有到真实可见采样层", got, e)
	}
}
func r30VersionGameReject(t testing.TB, source []byte, marker string) {
	t.Helper()
	o := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	check := func(err error) {
		if err == nil || !strings.Contains(err.Error(), marker) || errors.Is(err, ErrNoGeometry) {
			t.Fatalf("Game准入未明确拒绝%s：%v", marker, err)
		}
	}
	_, e := CompileClassicGame(source, o)
	check(e)
	_, e = CompilePRE2Game(source, o)
	check(e)
	q, e := QuoteRibbonCompile(source, o, 1<<30)
	if e != nil {
		t.Fatal("前置合法夹具先被报价拒绝", e)
	}
	if q.GameVersionAdmissible {
		t.Fatal("未知声明/顺序获准共享Game缓存")
	}
	_, e = CompileRibbonGame(source, o, r30VersionBudget(q))
	check(e)
}

// fixed28/44分别保原ambient缺省/显式字段；外层record和Node inclusiveSize分开计。
func r30VersionLight(id int32, fixed int, track []byte) []byte {
	node := make([]byte, 96)
	binary.LittleEndian.PutUint32(node, 96)
	copy(node[4:84], "r30-light")
	binary.LittleEndian.PutUint32(node[84:], uint32(id))
	binary.LittleEndian.PutUint32(node[88:], math.MaxUint32)
	binary.LittleEndian.PutUint32(node[92:], 0x200)
	body := append(make([]byte, 4), node...)
	body = append(body, ts32(1)...)
	body = append(body, tsfloat(16, 256, 1, .5, .25, 2)...)
	if fixed == 44 {
		body = append(body, tsfloat(.25, .5, .75, .125)...)
	}
	body = append(body, track...)
	binary.LittleEndian.PutUint32(body, uint32(len(body)))
	return body
}
func r30VersionLightTrack() []byte {
	return append(append([]byte("KLAV"), ts32(1, 0, math.MaxUint32)...), append(ts32(0), tsfloat(1)...)...)
}
func r30VersionPrefirstTrack() []byte {
	out := append([]byte("KLAV"), ts32(2, 2, math.MaxUint32)...)
	return append(out, ts32(1447119947, 2, 0, 0, 1447119948, 0x3f800000, 0, 0)...)
}
func r30VersionLitMesh(t testing.TB, version uint32, fixed int, track []byte, final *uint32) []byte {
	t.Helper()
	text := strings.Replace(string(r30VersionMeshText()), "Geoset {", r30VersionBone+" PivotPoints 1 {{0,0,0},} Geoset {", 1)
	chunks := r30VersionChunks(t, r30VersionSet(t, r30VersionBinary(t, []byte(text)), version))
	var out []r30VersionChunk
	for _, c := range chunks {
		if c.tag != "PIVT" {
			out = append(out, c)
		}
	}
	out = append(out, r30VersionChunk{"LITE", r30VersionLight(1, fixed, track)}, r30VersionChunk{"PIVT", make([]byte, 24)})
	if final != nil {
		out = append(out, r30VersionChunk{"VERS", ts32(*final)})
	}
	return r30VersionJoin(out...)
}
func r30VersionPrefirstPRE2(t testing.TB) []byte {
	t.Helper()
	chunks := r30VersionChunks(t, r30VersionBinary(t, r13PRE2Source(1, "", "", nil)))
	out := []r30VersionChunk{{"LITE", r30VersionLight(0, 28, r30VersionPrefirstTrack())}, {"VERS", ts32(800)}}
	for _, c := range chunks {
		if c.tag == "VERS" || c.tag == "SEQS" || c.tag == "GLBS" || c.tag == "PIVT" {
			continue
		}
		if c.tag == "PRE2" {
			if len(c.body) < 100 {
				t.Fatal("原PRE2节点短")
			}
			binary.LittleEndian.PutUint32(c.body[88:], 1)
		}
		out = append(out, c)
	}
	return r30VersionJoin(append(out, r30VersionChunk{"PIVT", make([]byte, 24)})...)
}
func r30VersionLightFields(t testing.TB, source []byte, ambient [3]float32, intensity float32) *Model {
	t.Helper()
	m, e := ParseSource(source)
	if e != nil || m == nil || m.lightError != nil || len(m.Lights) != 1 {
		t.Fatal("合法LITE未完整解析", m, e)
	}
	l := m.Lights[0]
	if l.Type != 1 || l.AttenuationStart != 16 || l.AttenuationEnd != 256 || l.Color != [3]float32{1, .5, .25} || l.Intensity != 2 || l.AmbientColor != ambient || l.AmbientIntensity != intensity {
		t.Fatal("LITE静态字段不等事前字面", l)
	}
	if l.VisibilityTrack != nil && (len(l.VisibilityTrack.Keys) != 1 || l.VisibilityTrack.Keys[0].Frame != 0 || l.VisibilityTrack.Keys[0].Value[0] != 1) {
		t.Fatal("合法轨道被fixed错位吞掉")
	}
	return m
}

func TestR30GameSourceVersionAdmissionAndOrderedLightQuote(t *testing.T) {
	o := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	t.Run("explicit_0_classic", func(t *testing.T) {
		source := r30VersionSet(t, r3BinaryMesh(), 0)
		q := r30VersionQuote(t, source, o.Format)
		if !q.GameVersionAdmissible {
			t.Fatal("显式0误作缺声明")
		}
		d, e := CompileClassicGame(source, o)
		if e != nil || d.Info().SourceVersion != 0 {
			t.Fatal(d, e)
		}
		r30VersionSample(t, d)
		if _, e = CompileClassic(source, o); e == nil || !strings.Contains(e.Error(), "版本0") {
			t.Fatal("Legacy0门变化", e)
		}
	})
	t.Run("explicit_9999_classic", func(t *testing.T) {
		source := r30VersionSet(t, r3BinaryMesh(), 9999)
		before := append([]byte(nil), source...)
		d, e := CompileClassicGame(source, o)
		if e != nil || d.Info().SourceVersion != 9999 || d.Info().SourceSHA != sha256.Sum256(before) {
			t.Fatal(d, e)
		}
		r30VersionSample(t, d)
		if !bytes.Equal(source, before) {
			t.Fatal("Game改写原声明")
		}
		source[12] = 0
		if d.Info().SourceVersion != 9999 {
			t.Fatal("定义借用源缓冲")
		}
		if _, e = CompileClassic(before, o, ClassicMaterialGameD3D9); e == nil || !strings.Contains(e.Error(), "版本9999") {
			t.Fatal("材质域冒源准入", e)
		}
	})
	t.Run("explicit_9999_pure_pre2", func(t *testing.T) {
		source := r30VersionSet(t, r30VersionBinary(t, r13PRE2Source(1, "", "", nil)), 9999)
		if _, e := CompileClassicGame(source, o); !errors.Is(e, ErrNoGeometry) {
			t.Fatal("纯效果不是真ErrNoGeometry", e)
		}
		d, e := CompilePRE2Game(source, o)
		if e != nil || d.Info().EmitterCount != 1 || d.Info().SourceVersion != 9999 || len(d.PRE2TextureRequirements()) != 1 || len(d.PRE2Emitters()) != 1 {
			t.Fatal(d, e)
		}
		if _, e = CompilePRE2(source, o); !errors.Is(e, ErrPRE2Unsupported) {
			t.Fatal("LegacyPRE2门变化", e)
		}
	})
	t.Run("explicit_9999_pure_ribbon", func(t *testing.T) {
		source := r30VersionSet(t, r30VersionBinary(t, r16Source("", 0)), 9999)
		q := r30VersionQuote(t, source, o.Format)
		d, e := CompileRibbonGame(source, o, r30VersionBudget(q))
		if e != nil || d.Info().EmitterCount != 1 || d.Info().SourceVersion != 9999 {
			t.Fatal(d, e)
		}
		s := r16New(t, d)
		s = r16Publish(t, s, 1, 0, 0)
		s = r16Publish(t, s, 2, 500, 4)
		if s == nil || len(d.TextureRequirements()) != 1 {
			t.Fatal("真实Ribbon消费者不可达")
		}
		if _, e = CompileRibbon(source, o, r30VersionBudget(q)); !errors.Is(e, ErrRibbonUnsupported) {
			t.Fatal("LegacyRibbon门变化", e)
		}
	})
	t.Run("explicit_9999_mixed_geos_ribbon", func(t *testing.T) {
		source := r30VersionSet(t, r30VersionBinary(t, r30VersionMixedText(false)), 9999)
		q := r30VersionQuote(t, source, o.Format)
		d, e := CompileClassicGame(source, o)
		if e != nil {
			t.Fatal(e)
		}
		r30VersionSample(t, d)
		r, e := CompileRibbonGame(source, o, r30VersionBudget(q))
		if e != nil || r.Info().SourceSHA != d.Info().SourceSHA || r.Info().SourceVersion != 9999 || !d.Info().Dependencies.RIBB {
			t.Fatal(r, e)
		}
		if uint64(d.Info().RetainedBytes+r.Info().RetainedBytes) > q.WorkspacePeakUpper {
			t.Fatal("共同报价不足两typed并存")
		}
	})
	t.Run("mdl_declared_and_missing_compatibility", func(t *testing.T) {
		for _, base := range [][]byte{r30VersionMeshText(), r13PRE2Source(1, "", "", nil), r16Source("", 0)} {
			for _, declaration := range []string{"Version { FormatVersion 9999, }", ""} {
				source := []byte(strings.Replace(string(base), "Version { FormatVersion 800, }", declaration, 1))
				opts := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
				q := r30VersionQuote(t, source, opts.Format)
				m, e := ParseMDLSource(source)
				want := uint32(0)
				if declaration != "" {
					want = 9999
				}
				if e != nil || m.Version != 800 || m.SourceVersion != want || !q.GameVersionAdmissible {
					t.Fatal("MDL真实声明与规范表示混淆", m, e)
				}
				if len(m.Geosets) > 0 {
					a, e := CompileClassic(source, opts)
					if e != nil {
						t.Fatal(e)
					}
					b, e := CompileClassicGame(source, opts)
					if e != nil || a.Info() != b.Info() {
						t.Fatal("MDL原可达Classic改变", e)
					}
				} else if len(m.ParticleEmitters2) > 0 {
					a, e := CompilePRE2(source, opts)
					if e != nil {
						t.Fatal(e)
					}
					b, e := CompilePRE2Game(source, opts)
					if e != nil || a.Info() != b.Info() {
						t.Fatal("MDL原可达PRE2改变", e)
					}
				} else {
					a, e := CompileRibbon(source, opts, r30VersionBudget(q))
					if e != nil {
						t.Fatal(e)
					}
					b, e := CompileRibbonGame(source, opts, r30VersionBudget(q))
					if e != nil || a.Info() != b.Info() {
						t.Fatal("MDL原可达Ribbon改变", e)
					}
				}
			}
		}
	})
	t.Run("missing_vers_game_rejected", func(t *testing.T) {
		chunks := r30VersionChunks(t, r3BinaryMesh())
		source := r30VersionJoin(chunks[1:]...)
		m, e := ParseSource(source)
		if e != nil || m.Version != 0 || m.sourceVersionSeen {
			t.Fatal("旧reader缺VERS行为变化", m, e)
		}
		r30VersionGameReject(t, source, "缺少显式VERS")
		if _, e = CompileClassic(source, o); e == nil || !strings.Contains(e.Error(), "版本0") {
			t.Fatal("旧缺VERS门变化", e)
		}
	})
	t.Run("lite_before_first_vers_game_rejected", func(t *testing.T) {
		source := r30VersionPrefirstPRE2(t)
		q := r30VersionQuote(t, source, o.Format)
		m, e := ParseSource(source)
		if e != nil || m.lightError != nil || len(m.Lights) != 1 || len(m.ParticleEmitters2) != 1 || len(m.Sequences) != 0 || !m.lightBeforeVersion || !m.sourceVersionSeen || m.Version != 800 || q.GameVersionAdmissible || q.TrackKeyUpper != 2 || q.SourceNodeUpper != 2 {
			t.Fatal("反向cache夹具未先证明真实前置", m, q, e)
		}
		v := m.Lights[0].VisibilityTrack
		if v == nil || v.Interpolation != 2 || v.GlobalSequence != -1 || len(v.Keys) != 2 || v.Keys[0].Frame != 1447119947 || v.Keys[1].Frame != 1447119948 || math.Float32bits(v.Keys[0].Value[0]) != 2 || v.Keys[1].Value[0] != 1 || nativeCompiledKeyCount(v) != 0 {
			t.Fatal("真实两键被误当旧quote假布局", v)
		}
		if _, e = CompileClassic(source, o); !errors.Is(e, ErrNoGeometry) {
			t.Fatal("Legacy完整源没有到纯效果分支", e)
		}
		p, e := CompilePRE2(source, o)
		if e != nil || p.Info().EmitterCount != 1 || !p.Info().Dependencies.LocalLights {
			t.Fatal("合法前置纯PRE2未过原完整编译门", p, e)
		}
		r30VersionGameReject(t, source, "首VERS前存在非空LITE")
	})
	t.Run("lite_699_short_tracks", func(t *testing.T) {
		for _, track := range [][]byte{nil, r30VersionLightTrack()} {
			source := r30VersionLitMesh(t, 699, 28, track, nil)
			q := r30VersionQuote(t, source, o.Format)
			r30VersionLightFields(t, source, [3]float32{1, 1, 1}, 0)
			want := uint64(0)
			if track != nil {
				want = 1
			}
			if !q.GameVersionAdmissible || q.SourceNodeUpper != 2 || q.TrackKeyUpper != want {
				t.Fatal("短灯报价跳过真实轨道", q)
			}
			d, e := CompileClassicGame(source, o)
			if e != nil {
				t.Fatal(e)
			}
			r30VersionSample(t, d)
		}
	})
	t.Run("lite_700_long_tracks", func(t *testing.T) {
		source := r30VersionLitMesh(t, 700, 44, r30VersionLightTrack(), nil)
		q := r30VersionQuote(t, source, o.Format)
		r30VersionLightFields(t, source, [3]float32{.25, .5, .75}, .125)
		if !q.GameVersionAdmissible || q.TrackKeyUpper != 1 {
			t.Fatal("700边界错计", q)
		}
		d, e := CompileClassicGame(source, o)
		if e != nil {
			t.Fatal(e)
		}
		r30VersionSample(t, d)
	})
	t.Run("lite_low_then_final_800", func(t *testing.T) {
		final := uint32(800)
		for _, first := range []uint32{0, 699} {
			source := r30VersionLitMesh(t, first, 28, r30VersionLightTrack(), &final)
			q := r30VersionQuote(t, source, o.Format)
			m := r30VersionLightFields(t, source, [3]float32{1, 1, 1}, 0)
			if m.Version != 800 || !q.GameVersionAdmissible || q.TrackKeyUpper != 1 {
				t.Fatal("最后版本倒改此前短灯", q)
			}
			a, e := CompileClassic(source, o)
			if e != nil {
				t.Fatal("共享quote纠错后的原800源不合法", e)
			}
			b, e := CompileClassicGame(source, o)
			if e != nil || a.Info() != b.Info() {
				t.Fatal("同800表示被无谓重键", e)
			}
		}
	})
	t.Run("lite_high_then_final_0", func(t *testing.T) {
		final := uint32(0)
		source := r30VersionLitMesh(t, 800, 44, r30VersionLightTrack(), &final)
		q := r30VersionQuote(t, source, o.Format)
		m := r30VersionLightFields(t, source, [3]float32{.25, .5, .75}, .125)
		if m.Version != 0 || !q.GameVersionAdmissible || q.TrackKeyUpper != 1 {
			t.Fatal("末0倒改此前长灯", q)
		}
		d, e := CompileClassicGame(source, o)
		if e != nil || d.Info().SourceVersion != 0 {
			t.Fatal(d, e)
		}
		if _, e = CompileClassic(source, o); e == nil || !strings.Contains(e.Error(), "版本0") {
			t.Fatal("Legacy最终版本门变化", e)
		}
	})
	t.Run("vers_after_geos_and_empty_lite", func(t *testing.T) {
		chunks := r30VersionChunks(t, r3BinaryMesh())
		out := append([]r30VersionChunk{{"LITE", nil}}, chunks[1:]...)
		out = append(out, r30VersionChunk{"VERS", ts32(9999)})
		source := r30VersionJoin(out...)
		if !r30VersionQuote(t, source, o.Format).GameVersionAdmissible {
			t.Fatal("空LITE/前置GEOS被误拒")
		}
		d, e := CompileClassicGame(source, o)
		if e != nil {
			t.Fatal(e)
		}
		r30VersionSample(t, d)
	})
	t.Run("malformed_vers_and_chunk_span", func(t *testing.T) {
		good := r3BinaryMesh()
		if _, e := CompileClassicGame(good, o); e != nil {
			t.Fatal("坏例母本未合法", e)
		}
		var bad [][]byte
		for _, n := range []int{0, 1, 3, 5} {
			chunks := r30VersionChunks(t, good)
			chunks[0].body = make([]byte, n)
			bad = append(bad, r30VersionJoin(chunks...))
		}
		bad = append(bad, append(append([]byte(nil), good...), 1), append([]byte(nil), good[:len(good)-1]...))
		for _, source := range bad {
			if q, e := QuoteRibbonCompile(source, o, 1<<30); e == nil || q.GameVersionAdmissible {
				t.Fatal("坏跨度获报价资格", q, e)
			}
			if _, e := CompileClassicGame(source, o); e == nil || errors.Is(e, ErrNoGeometry) {
				t.Fatal("坏结构未拒", e)
			}
		}
	})
	t.Run("malformed_lite_properties_and_tracks", func(t *testing.T) {
		good := r30VersionLitMesh(t, 700, 44, r30VersionLightTrack(), nil)
		if _, e := CompileClassicGame(good, o); e != nil {
			t.Fatal("坏灯母本未合法", e)
		}
		bodies := [][]byte{r30VersionLight(1, 28, nil), r30VersionLight(1, 44, []byte("KLAV")), r30VersionLight(1, 44, append([]byte("KLAV"), ts32(2, 0, math.MaxUint32)...)), r30VersionLight(1, 44, append([]byte("KLAV"), ts32(1, 4, math.MaxUint32, 0, 0)...))}
		for _, body := range bodies {
			chunks := r30VersionChunks(t, good)
			for i := range chunks {
				if chunks[i].tag == "LITE" {
					chunks[i].body = body
				}
			}
			source := r30VersionJoin(chunks...)
			if _, e := QuoteRibbonCompile(source, o, 1<<30); e == nil {
				t.Fatal("坏灯报价被跳过")
			}
			if _, e := CompileClassicGame(source, o); e == nil {
				t.Fatal("HANIM把坏灯伪成合法")
			}
			if _, e := ParseLighting(source); e == nil {
				t.Fatal("DNC旧结构错误被降级")
			}
		}
	})
	t.Run("incompatible_mtls_layout", func(t *testing.T) {
		good := r30VersionSet(t, r3BinaryMesh(), 9999)
		if _, e := CompileClassicGame(good, o); e != nil {
			t.Fatal(e)
		}
		chunks := r30VersionChunks(t, good)
		for i := range chunks {
			if chunks[i].tag == "MTLS" {
				b := chunks[i].body
				x := append(append(append([]byte(nil), b[:12]...), make([]byte, 80)...), b[12:]...)
				binary.LittleEndian.PutUint32(x, uint32(len(x)))
				chunks[i].body = x
			}
		}
		bad := r30VersionJoin(chunks...)
		if _, e := CompileClassicGame(bad, o); e == nil || errors.Is(e, ErrNoGeometry) {
			t.Fatal("具体shader错位绕过经典MTLS门", e)
		}
		if _, e := CompilePRE2Game(bad, o); e == nil {
			t.Fatal("共同reader漏坏MTLS", e)
		}
	})
	t.Run("terrain_and_lighting_boundaries", func(t *testing.T) {
		source := r3BinaryMesh()
		to := TerrainSourceOptions{Format: ClassicBinaryMDX, Limits: TerrainSourceLimits{MaxSourceBytes: 1 << 30, MaxRetainedBytes: 1 << 30}}
		if _, e := CompileTerrainSource(source, to); e != nil {
			t.Fatal("Terrain合法母本未达原门", e)
		}
		if _, e := CompileTerrainSource(r30VersionSet(t, source, 9999), to); e == nil || !strings.Contains(e.Error(), "800") {
			t.Fatal("专用factory被Game入口放宽", e)
		}
		light := r30VersionJoin(r30VersionChunk{"LITE", r30VersionLight(0, 28, r30VersionPrefirstTrack())}, r30VersionChunk{"PIVT", make([]byte, 12)}, r30VersionChunk{"VERS", ts32(800)})
		l, e := ParseLighting(light)
		if e != nil || len(l.Lights) != 1 {
			t.Fatal("本轮误改DNC原reader边界", e)
		}
		if _, e = CompileClassicGame(light, o); e == nil || !strings.Contains(e.Error(), "首VERS前") {
			t.Fatal("普通Game未独立拒首前LITE", e)
		}
	})
	t.Run("identity_snapshot_and_layout_budget", func(t *testing.T) {
		if unsafe.Sizeof(Model{}) != 728 || reflect.TypeFor[Model]().Field(3).Name != "Version" || reflect.TypeFor[Model]().Field(3).Offset != 4 || unsafe.Sizeof(RibbonCompileQuote{}) != 128 || unsafe.Sizeof(ClassicDefinitionInfo{}) != 184 || unsafe.Sizeof(ClassicDefinition{}) != 560 {
			t.Fatal("实际布局不等事前合同", unsafe.Sizeof(Model{}), unsafe.Sizeof(RibbonCompileQuote{}))
		}
		for _, source := range [][]byte{r3BinaryMesh(), r30VersionBinary(t, r13PRE2Source(1, "", "", nil)), r30VersionBinary(t, r16Source("", 0))} {
			q := r30VersionQuote(t, source, o.Format)
			if c, e := CompileClassic(source, o); e == nil {
				g, e := CompileClassicGame(source, o)
				if e != nil || c.Info() != g.Info() {
					t.Fatal("800Classic原Key/ABI变更", e)
				}
			}
			if p, e := CompilePRE2(source, o); e == nil {
				g, e := CompilePRE2Game(source, o)
				if e != nil || p.Info() != g.Info() {
					t.Fatal("800PRE2原Key/ABI变更", e)
				}
			}
			if r, e := CompileRibbon(source, o, r30VersionBudget(q)); e == nil {
				g, e := CompileRibbonGame(source, o, r30VersionBudget(q))
				if e != nil || r.Info() != g.Info() {
					t.Fatal("800Ribbon原Key/ABI变更", e)
				}
			}
		}
		source := r30VersionPrefirstPRE2(t)
		asset, e := ParseSourceAsset(source, "MDX")
		if e != nil {
			t.Fatal(e)
		}
		snap, held := asset.Snapshot()
		if !snap.sourceVersionSeen || !snap.lightBeforeVersion || held <= 0 || asset.RetainedBytes() <= 0 || SourceAssetParseABI != 3 {
			t.Fatal("私有源事实在快照或计费丢失")
		}
		snap.lightBeforeVersion = false
		other, _ := asset.Snapshot()
		if !other.lightBeforeVersion {
			t.Fatal("快照写回不可变源")
		}
		lit := r30VersionLitMesh(t, 699, 28, r30VersionLightTrack(), nil)
		q := r30VersionQuote(t, lit, o.Format)
		n := uint64(len(lit))
		parse := n*7 + 72 + 96 + 2*256 + 128 + 65536
		retained := n*8 + 256 + 128 + 2*512 + 256 + 65536
		if q.ParseWorkspaceUpper != parse || q.TypedDefinitionsUpper != retained || q.WorkspacePeakUpper != parse+2*retained || q.WorkStepsUpper != n*8+1 || q.TrackKeyUpper != 1 {
			t.Fatal("报价未按独立记录计数", q)
		}
		joint := r30VersionSet(t, r30VersionBinary(t, r30VersionMixedText(true)), 9999)
		jq := r30VersionQuote(t, joint, o.Format)
		c, e := CompileClassicGame(joint, o)
		if e != nil {
			t.Fatal(e)
		}
		p, e := CompilePRE2Game(joint, o)
		if e != nil {
			t.Fatal(e)
		}
		r, e := CompileRibbonGame(joint, o, r30VersionBudget(jq))
		if e != nil {
			t.Fatal(e)
		}
		if c.Info().RetainedBytes+p.Info().RetainedBytes+r.Info().RetainedBytes > jq.WorkspacePeakUpper {
			t.Fatal("真实三typed并存超报价")
		}
		for _, limit := range []uint64{0, jq.WorkStepsUpper - 1} {
			if _, e := QuoteRibbonCompile(joint, o, limit); !errors.Is(e, ErrRibbonBudget) {
				t.Fatal("工作预算未先拒", e)
			}
		}
		b := r30VersionBudget(jq)
		b.MaxWorkspaceBytes--
		if _, e = CompileRibbonGame(joint, o, b); !errors.Is(e, ErrRibbonBudget) {
			t.Fatal("不足workspace仍分配定义", e)
		}
		b = r30VersionBudget(jq)
		b.MaxRetainedBytes = 0
		if _, e = CompileRibbonGame(joint, o, b); !errors.Is(e, ErrRibbonBudget) {
			t.Fatal("零retained仍接纳", e)
		}
	})
}
