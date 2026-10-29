package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

type r40TXANCase struct {
	ID, SourceBase64, SourceMDL                                                                string
	SourceBytes                                                                                int
	Time                                                                                       ClassicTime
	LayerID                                                                                    uint32
	TextureAnimationID                                                                         int32
	DefaultUV, HasRibbon, LegacySampleOK, LegacyPrepareOK                                      bool
	GameMatrixBits, LegacyMatrixBits                                                           [12]uint32
	GameMatrixClasses, LegacyMatrixClasses                                                     [12]string
	GameTranslationBits, GameScalingBits, LegacyTranslationBits, LegacyScalingBits             [3]uint32
	GameTranslationClasses, GameScalingClasses, LegacyTranslationClasses, LegacyScalingClasses [3]string
	GameRotationBits, LegacyRotationBits                                                       [4]uint32
	GameRotationClasses, LegacyRotationClasses                                                 [4]string
	GameCounts, LegacyCounts                                                                   [3]int
	GameRatioBits, LegacyRatioBits                                                             [3]uint32
}

func r40TXANCases(t testing.TB) ([]r40TXANCase, []r40TXANCase) {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("R40缺测试源码来源")
	}
	want, e := filepath.Abs(filepath.Join(filepath.Dir(source), "..", "..", "..", "tmp", "r40-game-txan-20261029", "a", "cpu-expected-r0.json"))
	path := os.Getenv("TERRAIN_V3_R40_CPU_ORACLE_PATH")
	if path == "" {
		path = want
	}
	if e != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), filepath.Clean(want)) {
		t.Fatal("R40 oracle不是本轮绝对路径", e)
	}
	b, e := os.ReadFile(path)
	var v struct {
		SchemaVersion        int
		Frozen               bool
		Cases, ConsumerCases []r40TXANCase
	}
	if e != nil || json.Unmarshal(b, &v) != nil || v.SchemaVersion != 1 || !v.Frozen || len(v.Cases) != 20 || len(v.ConsumerCases) != 21 {
		t.Fatal("R40独立oracle结构不同", e)
	}
	return v.Cases, v.ConsumerCases
}

func r40TXANRaw(t testing.TB, c r40TXANCase) []byte {
	t.Helper()
	b, e := base64.StdEncoding.Strict().DecodeString(c.SourceBase64)
	if e != nil || len(b) != c.SourceBytes || len(b) < 4 || string(b[:4]) != "MDLX" {
		t.Fatal("独立raw不完整", c.ID, e)
	}
	return b
}

func r40TXANWord(t testing.TB, id string, got float32, word uint32, class string) {
	t.Helper()
	actual := "finite"
	if math.IsNaN(float64(got)) {
		actual = "nan"
	} else if math.IsInf(float64(got), 1) {
		actual = "positive_inf"
	} else if math.IsInf(float64(got), -1) {
		actual = "negative_inf"
	}
	if actual != class || class != "nan" && math.Float32bits(got) != word {
		t.Fatalf("%s bits=%08x/%s want=%08x/%s", id, math.Float32bits(got), actual, word, class)
	}
}

func r40TXANMatrix(t testing.TB, id string, got ClassicMatrix48, words [12]uint32, classes [12]string) {
	t.Helper()
	for i, v := range got {
		r40TXANWord(t, id, v, words[i], classes[i])
	}
}

func r40TXANDefinition(t testing.TB, c r40TXANCase, game bool, format ClassicFormat) *ClassicDefinition {
	t.Helper()
	raw := r40TXANRaw(t, c)
	if format == ClassicTextMDL {
		raw = []byte(c.SourceMDL)
		if len(raw) == 0 {
			t.Fatal("缺独立MDL", c.ID)
		}
	}
	domain := ClassicMaterialLegacy
	if game {
		domain = ClassicMaterialGameD3D9
	}
	d, e := CompileClassic(raw, ClassicCompileOptions{format, ClassicKKWEEditorD3D8}, domain)
	if e != nil {
		t.Fatal("完整合法源未达TXAN", c.ID, format, e)
	}
	g := d.ExportGeometry()
	if d.Info().CompiledSequenceCount == 0 || len(g.Geosets) != 1 || len(g.Geosets[0].Draws) != 1 || len(g.Geosets[0].Draws[0].Indices) != 3 || len(g.BoneSlotToVisualNode) != 1 || len(d.txans) != 1 {
		t.Fatal("夹具未达真实三角/BONE/TXAN", c.ID)
	}
	return d
}

func r40TXANInput(t testing.TB, d *ClassicDefinition, time ClassicTime, pub *ModelPublication) ClassicSampleInput {
	t.Helper()
	in := r3Input(time.FrameMS)
	in.Time = time
	if pub != nil {
		in = pub.ClassicInput(255)
	}
	if d.Info().ScalarDomain == ClassicScalarGame {
		state, e := d.NewScalarState()
		if e != nil {
			t.Fatal(e)
		}
		_, in.Scalar, e = d.PrepareScalar(state, ClassicScalarPrepareInput{Time: in.Time, Opacity: 255, Publication: pub})
		if e != nil {
			t.Fatal(e)
		}
	}
	return in
}

func r40TXANCheck(t testing.TB, c r40TXANCase, format ClassicFormat) {
	t.Helper()
	for _, game := range []bool{false, true} {
		d := r40TXANDefinition(t, c, game, format)
		words, classes, counts, ratios := c.LegacyMatrixBits, c.LegacyMatrixClasses, c.LegacyCounts, c.LegacyRatioBits
		vb := [2][3]uint32{c.LegacyTranslationBits, c.LegacyScalingBits}
		vc := [2][3]string{c.LegacyTranslationClasses, c.LegacyScalingClasses}
		qb, qc := c.LegacyRotationBits, c.LegacyRotationClasses
		if game {
			words, classes, counts, ratios = c.GameMatrixBits, c.GameMatrixClasses, c.GameCounts, c.GameRatioBits
			vb = [2][3]uint32{c.GameTranslationBits, c.GameScalingBits}
			vc = [2][3]string{c.GameTranslationClasses, c.GameScalingClasses}
			qb, qc = c.GameRotationBits, c.GameRotationClasses
		}
		trs := d.txans[0]
		for i, tr := range []*classicTrack{trs.translation, trs.scaling, trs.rotation} {
			_, _, r, n, _ := tr.texturePair(c.Time, d.sequences, d.globals, d.info.MaterialDomain)
			if n != counts[i] || math.Float32bits(r) != ratios[i] {
				t.Fatal("pair与独立oracle不同", c.ID, i, n, r, counts[i], ratios[i])
			}
		}
		for i, tr := range []*classicTrack{trs.translation, trs.scaling} {
			fallback := [3]float32{}
			if i == 1 {
				fallback = [3]float32{1, 1, 1}
			}
			value := tr.textureVector(c.Time, d.sequences, d.globals, fallback, d.info.MaterialDomain)
			for j, v := range value {
				r40TXANWord(t, c.ID, v, vb[i][j], vc[i][j])
			}
		}
		q := trs.rotation.textureRotation(c.Time, d.sequences, d.globals, d.info.MaterialDomain)
		for j, v := range q {
			r40TXANWord(t, c.ID, v, qb[j], qc[j])
		}
		out, e := d.NewSampler().Sample(r40TXANInput(t, d, c.Time, nil))
		if !game && !c.LegacySampleOK {
			if e == nil || len(out.TextureMatrices) != 0 {
				t.Fatal("Legacy溢出门被放开", c.ID)
			}
			continue
		}
		if e != nil || len(out.TextureMatrices) != 1 {
			t.Fatal("合法TXAN采样未成功", c.ID, game, e)
		}
		r40TXANMatrix(t, c.ID, out.TextureMatrices[0].Matrix, words, classes)
	}
}

func TestR40GameTXANArithmeticAndProofClosure(t *testing.T) {
	cases, consumers := r40TXANCases(t)
	by := map[string]r40TXANCase{}
	for _, c := range consumers {
		if _, exists := by[c.ID]; exists {
			t.Fatal("独立ID重复", c.ID)
		}
		by[c.ID] = c
	}
	check := func(ids ...string) {
		t.Helper()
		for _, id := range ids {
			c, ok := by[id]
			if !ok {
				t.Fatal("缺冻结case", id)
			}
			r40TXANCheck(t, c, ClassicBinaryMDX)
		}
	}
	t.Run("entrypoints_domains_identity_and_shared", func(t *testing.T) {
		c := by["nonunit_ktar"]
		raw := r40TXANRaw(t, c)
		o := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
		l, e := CompileClassic(raw, o)
		if e != nil {
			t.Fatal(e)
		}
		m, e := CompileClassic(raw, o, ClassicMaterialGameD3D9)
		if e != nil {
			t.Fatal(e)
		}
		s, e := CompileClassicGameScalar(raw, o)
		if e != nil {
			t.Fatal(e)
		}
		n, e := CompileClassicGameNodeArithmetic(raw, o)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(raw)
		input := append(append(append([]byte(nil), h[:]...), 1, 0, 0, 0), 1, 1)
		legacy := sha256.Sum256(input)
		m1 := sha256.Sum256(append(bytes.Clone(input), 1))
		wrap := func(tag string, key [32]byte) [32]byte {
			return sha256.Sum256(append(append([]byte(tag), 0, 1), key[:]...))
		}
		m2 := wrap("classic-game-material-definition-v2", m1)
		m3 := wrap("classic-game-material-definition-v3", m2)
		s1 := wrap("classic-game-scalar-definition-v1", m3)
		n2 := wrap("classic-game-node-arithmetic-definition-v2", s1)
		for i, d := range []*ClassicDefinition{l, m, s, n} {
			want := [][32]byte{legacy, m3, s1, n2}[i]
			if d.Info().Key != ClassicDefinitionKey(want) || d.Info().SharedKey != ClassicDefinitionKey(legacy) || d.Info().NodeDomain != []ClassicNodeDomain{0, 0, 0, 1}[i] || d.Info().ScalarDomain != []ClassicScalarDomain{0, 0, 1, 1}[i] {
				t.Fatal("完整身份/执行域不符", i, d.Info())
			}
			if i > 0 {
				sample, e := d.NewSampler().Sample(r40TXANInput(t, d, c.Time, nil))
				if e != nil {
					t.Fatal(e)
				}
				r40TXANMatrix(t, "100/110/111", sample.TextureMatrices[0].Matrix, c.GameMatrixBits, c.GameMatrixClasses)
			}
		}
		if !bytes.Equal(raw, r40TXANRaw(t, c)) || ClassicCompilerABI != 1 || SourceAssetParseABI != 2 {
			t.Fatal("源/ABI被改")
		}
	})
	t.Run("source_finite_qualification_mdx_mdl", func(t *testing.T) {
		for _, c := range cases {
			r40TXANCheck(t, c, ClassicTextMDL)
		}
		raw := r40TXANRaw(t, by["linear_store"])
		bad := bytes.Clone(raw)
		found := false
		for p := 4; p < len(bad); {
			n := int(binary.LittleEndian.Uint32(bad[p+4:]))
			if string(bad[p:p+4]) == "TXAN" {
				if string(bad[p+12:p+16]) != "KTAT" {
					t.Fatal("独立TXAN首轨不同")
				}
				binary.LittleEndian.PutUint32(bad[p+32:], 0x7fc00000)
				found = true
				break
			}
			p += 8 + n
		}
		if !found {
			t.Fatal("缺KTAT源")
		}
		for _, domain := range []ClassicMaterialDomain{0, 1} {
			if _, e := CompileClassic(bad, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, domain); e == nil {
				t.Fatal("raw非finite值准入", domain)
			}
		}
	})
	t.Run("absence_empty_single_mode0_presence", func(t *testing.T) {
		check("absence", "empty_window", "translation_mode0", "rotation_mode0", "rotation_single_mode3", "zero_den")
		// 从独立raw剔除整个SEQS块，核现无编译序列不发布TXAN键的兼容门。
		original := r40TXANRaw(t, by["linear_store"])
		without := bytes.Clone(original[:4])
		for p := 4; p < len(original); {
			end := p + 8 + int(binary.LittleEndian.Uint32(original[p+4:]))
			if string(original[p:p+4]) != "SEQS" {
				without = append(without, original[p:end]...)
			}
			p = end
		}
		empty, err := CompileClassic(without, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal(err)
		}
		emptyInput := r3Input(0)
		emptyInput.Time.Sequence = -1
		emptySample, err := empty.NewSampler().Sample(emptyInput)
		if err != nil || empty.Info().CompiledSequenceCount != 0 || len(emptySample.TextureMatrices) != 1 || emptySample.TextureMatrices[0].Matrix != (ClassicMatrix48{0: 1, 4: 1, 8: 1}) {
			t.Fatal("无SEQS未保默认", err)
		}
		m := r4StaticModel()
		m.TextureAnimations = []TextureAnimation{{Scaling: r3Track(3, []int32{200}, [][4]float32{{1, 1, 1}})}}
		d, e := compileClassicModel(m, [32]byte{40}, 32, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, ClassicMaterialGameD3D9)
		if e != nil {
			t.Fatal(e)
		}
		a, b := r4Input(10), r4Input(210)
		b.Time.Sequence = 1
		ka, e := d.PrepareSampleKey(a)
		if e != nil {
			t.Fatal(e)
		}
		kb, e := d.PrepareSampleKey(b)
		if e != nil || ka.Equivalent(kb) {
			t.Fatal("默认数值掩盖presence", e)
		}
	})
	t.Run("local_pair_ratio_fallback_zero_signed_wrap", func(t *testing.T) {
		check("fallback", "zero_den", "ratio_store")
		// 直接纯核输入只核wrapped整数规则，不冒这组极值已走源parser。
		wrapped := &classicTrack{keys: []TrackKey{{Frame: 0}, {Frame: math.MaxInt32}}, global: 0, compiledCount: 2, dimensions: 3, interpolation: 1}
		_, _, wr, wc, ws := wrapped.texturePair(ClassicTime{Sequence: 0, GlobalElapsedMS: 0x80000000}, []ClassicSequenceInfo{{Start: -1, End: math.MaxInt32}}, []uint32{math.MaxUint32}, ClassicMaterialGameD3D9)
		if wc != 2 || ws || wr != -2147483648 {
			t.Fatal("负den未按wrapped当前跨度仅补一次", wr, wc, ws)
		}
		d := r40TXANDefinition(t, by["ratio_store"], true, ClassicBinaryMDX)
		a := r40TXANInput(t, d, by["ratio_store"].Time, nil)
		b := a
		b.Time.FrameMS++
		ka, e := d.PrepareSampleKey(a)
		if e != nil {
			t.Fatal(e)
		}
		kb, e := d.PrepareSampleKey(b)
		if e != nil || ka.Equivalent(kb) {
			t.Fatal("新ratio未入proof", e)
		}
	})
	t.Run("global_current_sequence_span_and_minus_one", func(t *testing.T) {
		check("global_span")
		d := r40TXANDefinition(t, by["global_span"], true, ClassicBinaryMDX)
		tr := d.txans[0].translation
		tm := by["global_span"].Time
		tm.Sequence = -1
		_, _, ratio, count, step := tr.texturePair(tm, d.sequences, d.globals, 1)
		if count != 2 || step || math.Float32bits(ratio) != math.Float32bits(.75) {
			t.Fatal("Sequence=-1未保GLBS旧period", count, ratio)
		}
		tm.GlobalElapsedMS = 0
		_, _, zr, zc, zs := tr.texturePair(tm, d.sequences, []uint32{0}, 1)
		if zr != 0 || zc != 2 || zs {
			t.Fatal("零GLBS周期兼容不同", zr, zc, zs)
		}
	})
	t.Run("vec3_linear_store_order_three_axes", func(t *testing.T) {
		check("linear_store", "scaling_linear")
		d := r40TXANDefinition(t, by["linear_store"], true, ClassicBinaryMDX)
		original := d.txans[0].translation
		tr := *original
		tr.keys = append([]TrackKey(nil), original.keys...)
		tr.keys[0].Value[3] = float32(math.NaN())
		got := tr.textureVector(by["linear_store"].Time, d.sequences, d.globals, [3]float32{}, 1)
		r40TXANWord(t, "三维不消费第4槽", got[0], 0xb3800000, "finite")
	})
	t.Run("vec3_cubic_slots_modes2_3_ieee", func(t *testing.T) { check("translation_mode2", "translation_mode3", "cubic_ieee") })
	t.Run("ktar_modes1_2_3_and_single_override", func(t *testing.T) {
		check("nonunit_ktar", "rotation_mode2", "rotation_mode3", "rotation_mode0", "rotation_single_mode3")
	})
	t.Run("rst_center_nonunit_three_components", func(t *testing.T) {
		check("http_rst_identity_trs", "matrix_inf", "large_finite")
		c := by["http_rst_identity_trs"]
		d := r40TXANDefinition(t, c, true, ClassicBinaryMDX)
		if len(d.layers) != 2 || d.geometry.Geosets[0].MaterialID != 1 || d.geometry.Materials[1].Layers[0].ID != c.LayerID {
			t.Fatal("没有实际Layer1")
		}
	})
	t.Run("publication_per_track_globals_and_scalar_independence", func(t *testing.T) {
		c := by["publication_layer1"]
		raw := r40TXANRaw(t, c)
		_, pub, _ := r37MixedPose(t, raw)
		before := pub.Info()
		d, e := CompileClassicGameNodeArithmetic(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		in := r40TXANInput(t, d, c.Time, pub)
		sampler := d.NewSampler()
		out, e := sampler.Sample(in)
		if e != nil {
			t.Fatal(e)
		}
		r40TXANMatrix(t, "真实publication Layer1", out.TextureMatrices[0].Matrix, c.GameMatrixBits, c.GameMatrixClasses)
		key, e := d.PrepareSampleKey(in)
		if e != nil {
			t.Fatal(e)
		}
		again, e := d.PrepareSampleKey(in)
		if e != nil || !key.Equivalent(again) || !reflect.DeepEqual(before, pub.Info()) {
			t.Fatal("publication证明/标量/时钟不稳定", e)
		}
		// 私有fixture只核既有每轨Time适配；真实pub来源及Sample已在上方完整走过。
		frozen := pub.clone()
		frozen.globals = []uint32{90, 70, 40}
		probe := in
		probe.Publication = frozen
		for i, want := range []uint32{90, 70, 40} {
			tr := &classicTrack{global: int32(i)}
			if d.publicationTime(tr, probe).GlobalElapsedMS != want {
				t.Fatal("三轨被混成单一global", i)
			}
		}
	})
	t.Run("sample_key_equivalent_proof_and_borrowed_ieee", func(t *testing.T) {
		c := by["cubic_ieee"]
		d := r40TXANDefinition(t, c, true, ClassicBinaryMDX)
		in := r40TXANInput(t, d, c.Time, nil)
		sampler := d.NewSampler()
		out, e := sampler.Sample(in)
		if e != nil {
			t.Fatal(e)
		}
		frozen := append([]ClassicTextureMatrixSample(nil), out.TextureMatrices...)
		k, e := d.PrepareSampleKey(in)
		if e != nil {
			t.Fatal(e)
		}
		again, e := d.PrepareSampleKey(in)
		if e != nil || !k.Equivalent(again) {
			t.Fatal("同源IEEE不等价", e)
		}
		bad := in
		bad.Time.FrameMS = 2001
		if _, e = sampler.Sample(bad); e == nil || sampler.valid {
			t.Fatal("失败未终结旧借用")
		}
		r40TXANMatrix(t, "已复制旧IEEE", frozen[0].Matrix, c.GameMatrixBits, c.GameMatrixClasses)
		fresh := r40TXANDefinition(t, c, true, ClassicBinaryMDX)
		other, e := fresh.PrepareSampleKey(in)
		if e != nil || k.Equivalent(other) {
			t.Fatal("丢Definition指针依赖", e)
		}
		g := by["global_span"]
		gd := r40TXANDefinition(t, g, true, ClassicBinaryMDX)
		a := r40TXANInput(t, gd, g.Time, nil)
		b := a
		b.Time.GlobalElapsedMS = 40
		ka, e := gd.PrepareSampleKey(a)
		if e != nil {
			t.Fatal(e)
		}
		kb, e := gd.PrepareSampleKey(b)
		if e != nil || ka.Equivalent(kb) {
			t.Fatal("不同global被误合", e)
		}
	})
	t.Run("layout_retained_quote_and_no_state", func(t *testing.T) {
		if unsafe.Sizeof(classicSampleTrackUse{}) != 16 || unsafe.Sizeof(classicTRS{}) != 24 || unsafe.Sizeof(ClassicTextureMatrixSample{}) != 52 || unsafe.Sizeof(ClassicDefinition{}) != 560 || unsafe.Sizeof(ClassicDefinitionInfo{}) != 184 || unsafe.Sizeof(Geoset{}) != 256 || unsafe.Sizeof(ClassicGeoset{}) != 224 || unsafe.Sizeof(Model{}) != 728 || unsafe.Sizeof(SourceAsset{}) != 24 {
			t.Fatal("布局增加")
		}
		if classicSampleTextureRotation != 3 || classicSampleTextureVector != 7 || SourceAssetParseABI != 2 || ClassicCompilerABI != 1 {
			t.Fatal("私有用途或ABI改变")
		}
		for _, c := range cases {
			raw := r40TXANRaw(t, c)
			a := r40TXANDefinition(t, c, false, ClassicBinaryMDX)
			b := r40TXANDefinition(t, c, true, ClassicBinaryMDX)
			if a.Info().RetainedBytes != b.Info().RetainedBytes || cap(a.samplePlan.tracks) != cap(b.samplePlan.tracks) {
				t.Fatal("同raw retained/条目增长", c.ID)
			}
			owned := uint64(sourceAssetRetainedBytes(reflect.ValueOf(b), make(map[sourceAssetVisit]bool)))
			if owned+uint64(len(raw)) != b.Info().RetainedBytes {
				t.Fatal("真实cap visitor漏计", c.ID)
			}
			q, e := QuoteRibbonCompile(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, 1<<30)
			if e != nil || a.Info().RetainedBytes+b.Info().RetainedBytes > q.WorkspacePeakUpper || q.ParseWorkspaceUpper < uint64(len(raw))*7+65536 {
				t.Fatal("现Quote不覆盖真实定义/7n", c.ID, e)
			}
		}
	})
}
