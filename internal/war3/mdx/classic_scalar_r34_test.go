package mdx

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"strings"
	"testing"
)

// 所有源先经正式文件入口；预期位型来自本轮独立SSE算术表，不调用插值helper造gold。
func r34ScalarSource(sequences, globals, geo, layer string) []byte {
	s := string(r31AppearanceSource(geo, "", layer))
	if sequences != "" {
		s = strings.Replace(s, `Sequences 1 { Anim "Stand" { Interval {0,1000}, } }`, sequences, 1)
	}
	return []byte(s + globals)
}

func r34ScalarCompile(t testing.TB, source []byte, format ClassicFormat) (*ClassicDefinition, []byte) {
	t.Helper()
	raw := r31AppearanceInput(t, source, format)
	d, err := CompileClassicGameScalar(raw, ClassicCompileOptions{format, ClassicKKWEEditorD3D8})
	if err != nil || d == nil || d.Info().GeosetCount == 0 || d.Info().ScalarDomain != ClassicScalarGame {
		t.Fatal("合法完整文件未进入Game标量定义", err)
	}
	return d, raw
}

func r34ScalarPrepare(t testing.TB, d *ClassicDefinition, before *ClassicScalarState, in ClassicScalarPrepareInput) (*ClassicScalarState, *ClassicScalarResult, ClassicSample) {
	t.Helper()
	if before == nil {
		var err error
		before, err = d.NewScalarState()
		if err != nil {
			t.Fatal(err)
		}
	}
	next, result, err := d.PrepareScalar(before, in)
	if err != nil {
		t.Fatal("标量候选失败", err)
	}
	input := r3Input(in.Time.FrameMS)
	input.Time, input.Opacity, input.Scalar = in.Time, in.Opacity, result
	if in.Publication != nil {
		input = in.Publication.ClassicInput(in.Opacity)
		input.Scalar = result
	}
	sample, err := d.NewSampler().Sample(input)
	if err != nil {
		t.Fatal("真实sampler未消费同次不可变结果", err)
	}
	return next, result, sample
}

func r34ScalarValues(t testing.TB, result *ClassicScalarResult, geoBits uint32, geoByte byte, layerBits uint32, layerByte byte) {
	t.Helper()
	g, a, err := result.Geoset(0)
	l, v, layerErr := result.Layer(0)
	if err != nil || layerErr != nil || g != geoBits || a != geoByte || l != layerBits || v != layerByte {
		t.Fatalf("标量字面不同：geo=%08x/%d layer=%08x/%d err=%v/%v", g, a, l, v, err, layerErr)
	}
}

func TestR34ClassicGameScalarExecution(t *testing.T) {
	formats := []ClassicFormat{ClassicBinaryMDX, ClassicTextMDL}
	t.Run("explicit_policy_and_legacy_key", func(t *testing.T) {
		for _, format := range formats {
			d, raw := r34ScalarCompile(t, r34ScalarSource("", "", "static Alpha 0.5,", "static Alpha 1,"), format)
			frozen := append([]byte(nil), raw...)
			options := ClassicCompileOptions{format, ClassicKKWEEditorD3D8}
			legacy, err := CompileClassic(raw, options)
			material, materialErr := CompileClassicGame(raw, options, ClassicMaterialGameD3D9)
			if err != nil || materialErr != nil || legacy.Info().ScalarDomain != ClassicScalarLegacy || material.Info().ScalarDomain != ClassicScalarLegacy || legacy.Info().Key != classicKey(legacy.Info().SourceSHA, options) || material.Info().Key != classicMaterialKey(material.Info().SourceSHA, options, ClassicMaterialGameD3D9) || d.Info().Key == material.Info().Key || d.Info().SharedKey != material.Info().SharedKey || d.Info().SharedKey != legacy.Info().SharedKey || d.Info().CompilerABI != 1 || !bytes.Equal(raw, frozen) || !reflect.DeepEqual(d.ExportGeometry(), material.ExportGeometry()) {
				t.Fatal("新显式执行域污染旧键/共同正文", err, materialErr)
			}
			if _, err = d.NewSampler().Sample(r3Input(0)); err == nil {
				t.Fatal("Game定义接受没有宿主标量结果的输入")
			}
			_, result, _ := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255})
			input := r3Input(0)
			input.Scalar = result
			if _, err = material.NewSampler().Sample(input); err == nil {
				t.Fatal("旧定义误消费新结果")
			}
		}
	})
	t.Run("wire_slots_and_cold_defaults", func(t *testing.T) {
		geo := "Alpha 2 { Hermite, 0:0.25, InTan 0.5, OutTan 0.75, 1000:1, InTan 1.25, OutTan 1.5, }"
		d, raw := r34ScalarCompile(t, r34ScalarSource("", "", geo, "static Alpha 0.5,"), ClassicBinaryMDX)
		model, err := ParseSource(raw)
		if err != nil || len(model.GeosetAnimations) != 1 {
			t.Fatal(err)
		}
		track := model.GeosetAnimations[0].AlphaTrack
		if track == nil || len(track.Keys) != 2 || math.Float32bits(track.Keys[0].Value[0]) != 0x3e800000 || math.Float32bits(track.Keys[0].InTan[0]) != 0x3f000000 || math.Float32bits(track.Keys[0].OutTan[0]) != 0x3f400000 || math.Float32bits(track.Keys[1].InTan[0]) != 0x3fa00000 {
			t.Fatal("真实wire Value/InTan/OutTan映射不同", track)
		}
		state, err := d.NewScalarState()
		if err != nil || state.geos[0].raw != 1 || state.geos[0].alpha != 255 || state.layers[0].raw != .5 || state.layers[0].visibility != 127 {
			t.Fatal("冷carry没有静态源基值", state, err)
		}
		plain, _ := r34ScalarCompile(t, r34ScalarSource("", "", "", "static Alpha 1,"), ClassicTextMDL)
		_, result, _ := r34ScalarPrepare(t, plain, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255})
		r34ScalarValues(t, result, 0x3f800000, 255, 0x3f800000, 255)
		noSequence := strings.Replace(string(r34ScalarSource("", "", "Alpha 1 { DontInterp,0:0.25,}", "static Alpha 1,")), `Sequences 1 { Anim "Stand" { Interval {0,1000}, } }`, "", 1)
		without, _ := r34ScalarCompile(t, []byte(noSequence), ClassicTextMDL)
		if without.geos[0].alpha.compiledCount != 0 || without.Info().CompiledSequenceCount != 0 {
			t.Fatal("无SEQS旧compiler前置被新策略改变")
		}
		_, result, _ = r34ScalarPrepare(t, without, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: -1}, Opacity: 255})
		r34ScalarValues(t, result, 0x3f800000, 255, 0x3f800000, 255)
	})
	t.Run("empty_single_and_pref_no_write", func(t *testing.T) {
		seq := `Sequences 2 { Anim "Stand" { Interval {0,100}, } Anim "Second" { Interval {200,300}, } }`
		alpha := "Alpha 1 { DontInterp, 0:0.25, }"
		d, _ := r34ScalarCompile(t, r34ScalarSource(seq, "", alpha, alpha), ClassicBinaryMDX)
		cold, _ := d.NewScalarState()
		s, result, _ := r34ScalarPrepare(t, d, cold, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255, PreF: true})
		r34ScalarValues(t, result, 0x3f800000, 255, 0x3f800000, 255)
		s, result, _ = r34ScalarPrepare(t, d, s, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255})
		r34ScalarValues(t, result, 0x3e800000, 63, 0x3e800000, 63)
		s, result, _ = r34ScalarPrepare(t, d, s, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 1, FrameMS: 250}, Opacity: 255, PreF: true})
		r34ScalarValues(t, result, 0x3e800000, 63, 0x3e800000, 63)
		_, result, _ = r34ScalarPrepare(t, d, s, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 1, FrameMS: 250}, Opacity: 255})
		r34ScalarValues(t, result, 0x3f800000, 255, 0x3f800000, 255)
		if cold.geos[0].raw != 1 || cold.layers[0].raw != 1 {
			t.Fatal("候选覆盖冷前值")
		}
	})
	t.Run("global_seq_span_and_zero_den", func(t *testing.T) {
		seq := `Sequences 1 { Anim "Stand" { Interval {0,700}, } }`
		for _, mode := range []string{"DontInterp", "Linear", "Hermite", "Bezier"} {
			keys := "0:0,700:0.5,"
			if mode == "Hermite" || mode == "Bezier" {
				keys = "0:0,InTan 0,OutTan 0,700:0.5,InTan 0,OutTan 0,"
			}
			d, _ := r34ScalarCompile(t, r34ScalarSource(seq, "GlobalSequences 1 { Duration 1000, }", "Alpha 2 { "+mode+",GlobalSeqId 0,"+keys+"}", "static Alpha 0.04,"), ClassicTextMDL)
			_, result, sample := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0, GlobalElapsedMS: 900}, Opacity: 255, PreF: true})
			r34ScalarValues(t, result, 0x3f000000, 127, 0x3d23d70a, 10)
			if sample.Geosets[0].PackedBGRA != 0x7fffffff {
				t.Fatal("零den未走左值", sample.Geosets[0])
			}
		}
		d, _ := r34ScalarCompile(t, r34ScalarSource(seq, "GlobalSequences 1 { Duration 0, }", "Alpha 2 { Linear,GlobalSeqId 0,0:0.25,700:0.5,}", "static Alpha 1,"), ClassicTextMDL)
		_, result, _ := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0, GlobalElapsedMS: 900}, Opacity: 255})
		r34ScalarValues(t, result, 0x3e800000, 63, 0x3f800000, 255)
	})
	t.Run("signed_wrap_and_f32_ratio", func(t *testing.T) {
		seq := `Sequences 1 { Anim "Stand" { Interval {0,33554435}, } }`
		d, _ := r34ScalarCompile(t, r34ScalarSource(seq, "", "Alpha 2 { Linear,0:0,33554435:"+r31AppearanceNumber(0x3d008040)+",}", "static Alpha 1,"), ClassicBinaryMDX)
		_, _, ratio, count, step := d.gameScalarPair(d.geos[0].alpha, ClassicTime{Sequence: 0, FrameMS: 16777217}, false, nil)
		if math.Float32bits(ratio) != 0x3efffffe || count != 2 || step {
			t.Fatal("整数分别落f32的商不符", ratio, count, step)
		}
		wrap, _ := r34ScalarCompile(t, r34ScalarSource(`Sequences 1 { Anim "Stand" { Interval {0,700}, } }`, "GlobalSequences 1 { Duration 4294967295, }", "Alpha 2 { Linear,GlobalSeqId 0,0:0,2147483640:0.5,}", "static Alpha 1,"), ClassicTextMDL)
		_, _, ratio, count, step = wrap.gameScalarPair(wrap.geos[0].alpha, ClassicTime{Sequence: 0, GlobalElapsedMS: 2147483650}, false, nil)
		if math.Float32bits(ratio) != 0x3f800003 || count != 2 || step {
			t.Fatal("signed差/一次补跨度与回绕商不符", ratio, count, step)
		}
	})
	t.Run("linear_sse_rounding", func(t *testing.T) {
		for _, format := range formats {
			source := r34ScalarSource(`Sequences 1 { Anim "Stand" { Interval {0,33554435}, } }`, "", "Alpha 2 { Linear,0:0,33554435:"+r31AppearanceNumber(0x3d008040)+",}", "static Alpha 1,")
			d, raw := r34ScalarCompile(t, source, format)
			_, result, _ := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0, FrameMS: 16777217}, Opacity: 255})
			r34ScalarValues(t, result, 0x3c80803f, 3, 0x3f800000, 255)
			old, err := CompileClassicGame(raw, ClassicCompileOptions{format, ClassicKKWEEditorD3D8}, ClassicMaterialGameD3D9)
			if err != nil {
				t.Fatal(err)
			}
			r31AppearanceSample(t, old, r3Input(16777217), 0x04ffffff, 255, 0x3c808040)
		}
	})
	t.Run("hermite_right_value_and_tangent", func(t *testing.T) {
		d, _ := r34ScalarCompile(t, r34ScalarSource("", "", "Alpha 2 { Hermite,0:0,InTan 0,OutTan 0,700:1,InTan 0,OutTan 0,}", "static Alpha 1,"), ClassicBinaryMDX)
		raw, write := d.gameScalar(d.geos[0].alpha, ClassicTime{Sequence: 0, FrameMS: 350}, false, nil)
		if !write || raw != .5 {
			t.Fatal("零切线 Hermite 中点应为两端值的平均", raw, write)
		}
		_, result, sample := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0, FrameMS: 350}, Opacity: 255})
		r34ScalarValues(t, result, 0x3f000000, 127, 0x3f800000, 255)
		if !sample.Geosets[0].Visible {
			t.Fatal("中点半透明几何应可见")
		}
	})
	t.Run("bezier_horner_order", func(t *testing.T) {
		d, _ := r34ScalarCompile(t, r34ScalarSource("", "", "Alpha 2 { Bezier,0:0.1,InTan 0,OutTan 0.2,3:0.9,InTan 0.8,OutTan 0,}", "Alpha 2 { Bezier,0:0.1,InTan 0,OutTan 0.2,3:0.9,InTan 0.8,OutTan 0,}"), ClassicTextMDL)
		_, result, _ := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0, FrameMS: 1}, Opacity: 255})
		r34ScalarValues(t, result, 0x3ea8c537, 84, 0x3ea8c537, 84)
	})
	t.Run("finite_overflow_nan_and_negative_zero", func(t *testing.T) {
		maximum := r31AppearanceNumber(0x7f7fffff)
		alpha := "Alpha 2 { Linear,GlobalSeqId 0,0:" + maximum + ",700:" + maximum + ",}"
		d, _ := r34ScalarCompile(t, r34ScalarSource(`Sequences 1 { Anim "Stand" { Interval {0,701}, } }`, "GlobalSequences 1 { Duration 1000, }", alpha, alpha), ClassicBinaryMDX)
		in := ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0, GlobalElapsedMS: 900}, Opacity: 255}
		state, result, sample := r34ScalarPrepare(t, d, nil, in)
		g, a, _ := result.Geoset(0)
		l, v, _ := result.Layer(0)
		if !math.IsNaN(float64(math.Float32frombits(g))) || !math.IsNaN(float64(math.Float32frombits(l))) || a != 0 || v != 0 || !math.IsNaN(float64(sample.Geosets[0].RawAlpha)) {
			t.Fatal("有限键的中间NaN被拒绝、夹成常数或byte错误", g, a, l, v)
		}
		unchanged, repeated, _ := r34ScalarPrepare(t, d, state, in)
		if unchanged != state || repeated == result || repeated.Info().BodyKey != result.Info().BodyKey {
			t.Fatal("相同NaN位型仍应共享冻结状态并新建结果头")
		}
		// 这里只证unordered/负零和实际位提取；不固定原机NaN符号/payload全域。
		z, _ := r34ScalarCompile(t, r34ScalarSource("", "", "Alpha 1 { DontInterp,0:-0,}", "Alpha 1 { DontInterp,0:-0,}"), ClassicTextMDL)
		_, result, _ = r34ScalarPrepare(t, z, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255})
		r34ScalarValues(t, result, 0x80000000, 0, 0x80000000, 0)
		if math.Float32bits(classicScalarClamp(float32(math.Inf(1)))) != 0x3f800000 || math.Float32bits(classicScalarClamp(float32(math.Inf(-1)))) != 0 {
			t.Fatal("ordered边界不同")
		}
	})
	t.Run("unchanged_state_and_opacity_only_headers", func(t *testing.T) {
		source := strings.Replace(string(r34ScalarSource("", "", "static Alpha 0,", "static Alpha 1,")), `Bone "root" {`, `Bone "root" { Translation 2 { Linear, 0:{0,0,0}, 1000:{1,0,0}, }`, 1)
		d, _ := r34ScalarCompile(t, []byte(source), ClassicBinaryMDX)
		if d.StaticPose() {
			t.Fatal("合法动态节点未进入非静态定义分支")
		}
		cold, err := d.NewScalarState()
		if err != nil || cold.bodyKey != classicScalarBodyKey(cold) {
			t.Fatal("冷状态未在完整填值后保存正文摘要", err)
		}
		in := ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255}
		first, result, _ := r34ScalarPrepare(t, d, cold, in)
		in.Time.FrameMS, in.PreF = 250, true
		next, current, _ := r34ScalarPrepare(t, d, first, in)
		if first != cold || next != first || result == current || current.state != next || current.Info().Time != in.Time || !current.Info().PreF || result.Info().Time.FrameMS != 0 || result.Info().PreF || current.Info().BodyKey != cold.bodyKey {
			t.Fatal("未变标量没有共享状态，或本次时间/F头覆盖旧结果")
		}
		if allocs := testing.AllocsPerRun(10, func() {
			s, r, e := d.PrepareScalar(next, in)
			if e != nil || s != next || r.state != next {
				t.Fatal("未变分支未到达状态共享", e)
			}
		}); allocs != 1 {
			t.Fatal("未变分支应只分配本次结果头", allocs)
		}
		in.Opacity = 127
		opaque, changed, _ := r34ScalarPrepare(t, d, next, in)
		r34ScalarValues(t, changed, 0, 0, 0x3f800000, 255)
		if opaque == next || opaque.opacity != 127 || next.opacity != 255 || &opaque.geos[0] != &next.geos[0] || &opaque.layers[0] != &next.layers[0] || opaque.bodyKey != next.bodyKey || changed.Info().BodyKey != current.Info().BodyKey || changed.Info().Opacity != 127 {
			t.Fatal("仅opacity变化必须分离状态头并共享未变列及正文摘要")
		}
	})
	t.Run("raw_zero_sign_changes_body", func(t *testing.T) {
		alpha := "Alpha 2 { DontInterp,GlobalSeqId 0,0:0,500:-0,}"
		d, _ := r34ScalarCompile(t, r34ScalarSource("", "GlobalSequences 1 { Duration 1000, }", alpha, alpha), ClassicTextMDL)
		in := ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255}
		positive, before, _ := r34ScalarPrepare(t, d, nil, in)
		in.Time.GlobalElapsedMS = 500
		negative, after, _ := r34ScalarPrepare(t, d, positive, in)
		r34ScalarValues(t, before, 0, 0, 0, 0)
		r34ScalarValues(t, after, 0x80000000, 0, 0x80000000, 0)
		if positive == negative || positive.geos[0].left != negative.geos[0].left || positive.layers[0].left != negative.layers[0].left || &positive.geos[0] == &negative.geos[0] || &positive.layers[0] == &negative.layers[0] || before.Info().BodyKey == after.Info().BodyKey || positive.bodyKey != classicScalarBodyKey(positive) || negative.bodyKey != classicScalarBodyKey(negative) {
			t.Fatal("正负零位型变化丢失，或旧根/摘要被覆盖")
		}
	})
	t.Run("carry_opacity_and_private_instances", func(t *testing.T) {
		d, _ := r34ScalarCompile(t, r34ScalarSource("", "", "Alpha 1 { DontInterp,0:0.5,}", "static Alpha 1,"), ClassicBinaryMDX)
		cold, _ := d.NewScalarState()
		first, result, _ := r34ScalarPrepare(t, d, cold, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255})
		r34ScalarValues(t, result, 0x3f000000, 127, 0x3f800000, 255)
		next, result, _ := r34ScalarPrepare(t, d, first, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 127, PreF: true})
		r34ScalarValues(t, result, 0x3f000000, 63, 0x3f800000, 255)
		_, other, _ := r34ScalarPrepare(t, d, cold, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255, PreF: true})
		r34ScalarValues(t, other, 0x3f800000, 255, 0x3f800000, 255)
		if first.geos[0].alpha != 127 || cold.geos[0].raw != 1 || next == first || &next.geos[0] == &first.geos[0] || &next.layers[0] != &first.layers[0] || next.bodyKey == first.bodyKey || next.bodyKey != result.Info().BodyKey {
			t.Fatal("实例/候选carry互写")
		}
		bad := ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 999}, Opacity: 0}
		if n, r, err := d.PrepareScalar(next, bad); err == nil || n != nil || r != nil || next.geos[0].alpha != 63 {
			t.Fatal("失败事务改变前值", err)
		}
	})
	t.Run("publication_pref_result_and_proof", func(t *testing.T) {
		source := append(r16MixedSource(false), []byte(`GeosetAnim { GeosetId 0, Alpha 1 { DontInterp,0:0.25, } }`)...)
		ribbon := r16Compile(t, source)
		d, _ := r34ScalarCompile(t, source, ClassicTextMDL)
		state := r16New(t, ribbon)
		first := r16Candidate(t, state, 1, 1)
		if err := first.Publish(r16Pose(0), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }}); err != nil {
			t.Fatal(err)
		}
		state, pub, err := first.Freeze()
		if err != nil || pub.scalarPreF || state.controller.flags&1 == 0 {
			t.Fatal("把pose后F当采样前F", err)
		}
		scalar, result, _ := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: pub.ClassicInput(255).Time, Opacity: 255, PreF: true, Publication: pub})
		r34ScalarValues(t, result, 0x3e800000, 63, 0x3e800000, 63)
		input := pub.ClassicInput(255)
		input.Scalar = result
		key, err := d.PrepareSampleKey(input)
		if err != nil || key.input.Publication != nil || key.input.Scalar != nil || key.definition != d {
			t.Fatal("key保活新宿主根或误删旧Definition", err)
		}
		frozen := r16Candidate(t, state, 2, 0)
		_, reheader, err := frozen.Freeze()
		if err != nil || reheader.scalarPreF || reheader.Info().LastPoseStamp != pub.Info().LastPoseStamp {
			t.Fatal("重封丢原preF/逻辑pose", err)
		}
		retry := reheader.ClassicInput(255)
		retry.Scalar = result
		retryKey, err := d.PrepareSampleKey(retry)
		if err != nil || !key.Equivalent(retryKey) {
			t.Fatal("新attempt头要求重推进标量", err)
		}
		second := r16Candidate(t, state, 3, 1)
		if err = second.Publish(r16Pose(0), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 1, nil }}); err != nil {
			t.Fatal(err)
		}
		_, newPub, err := second.Freeze()
		if err != nil || !newPub.scalarPreF {
			t.Fatal("新pose未捕获前F", err)
		}
		sameState, sameBody, _ := r34ScalarPrepare(t, d, scalar, ClassicScalarPrepareInput{Time: newPub.ClassicInput(255).Time, Opacity: 255, Publication: newPub})
		if sameState != scalar || sameBody == result || result.Info().PreF || !sameBody.Info().PreF || !sameBody.Info().HasPublication || result.Info().BodyKey != sameBody.Info().BodyKey || result.Info().PoseKey == sameBody.Info().PoseKey {
			t.Fatal("同输出证明与逻辑pose身份混淆")
		}
		badTime := newPub.ClassicInput(255).Time
		badTime.FrameMS++
		frozenKey, frozenGeo, frozenLayer := scalar.bodyKey, scalar.geos[0], scalar.layers[0]
		if n, r, e := d.PrepareScalar(scalar, ClassicScalarPrepareInput{Time: badTime, Opacity: 0, Publication: newPub}); e == nil || n != nil || r != nil || scalar.bodyKey != frozenKey || scalar.geos[0] != frozenGeo || scalar.layers[0] != frozenLayer {
			t.Fatal("publication时间门失败仍改变冻结状态", e)
		}
		bad := newPub.ClassicInput(255)
		bad.Scalar = result
		if _, err = d.NewSampler().Sample(bad); err == nil {
			t.Fatal("旧result冒新逻辑pose")
		}
		// 相同global时刻而当前SEQ跨度不同，实际body必须进入Equivalent/proof。
		seqs := `Sequences 2 { Anim "Stand" { Interval {0,700}, } Anim "Long" { Interval {0,1000}, } }`
		track := "Alpha 2 { Linear,GlobalSeqId 0,0:0,700:0.5,}"
		span, _ := r34ScalarCompile(t, r34ScalarSource(seqs, "GlobalSequences 1 { Duration 1000, }", track, "static Alpha 1,"), ClassicTextMDL)
		keys := [2]ClassicSampleKey{}
		for i, bits := range []uint32{0x3f000000, 0x3e2aaaaa} {
			time := ClassicTime{Sequence: int32(i), GlobalElapsedMS: 900}
			_, r, _ := r34ScalarPrepare(t, span, nil, ClassicScalarPrepareInput{Time: time, Opacity: 255})
			g, _, _ := r.Geoset(0)
			if g != bits {
				t.Fatalf("当前SEQ跨度不同：%08x", g)
			}
			in := r3Input(0)
			in.Time, in.Scalar = time, r
			keys[i], err = span.PrepareSampleKey(in)
			if err != nil {
				t.Fatal(err)
			}
		}
		if keys[0].Equivalent(keys[1]) {
			t.Fatal("跨SEQ错误复用旧scalar结果")
		}
	})
	t.Run("immutable_state_quotes_and_recompiled_definition", func(t *testing.T) {
		source := r34ScalarSource("", "", "static Alpha 0.5,", "static Alpha 1,")
		text := string(source)
		start := strings.Index(text, "Geoset {")
		end := strings.Index(text, "GeosetAnim {")
		geometry := text[start:end]
		text = text[:end] + strings.Repeat(geometry, 4) + text[end:]
		text = strings.Replace(text, "static Alpha 1, } } }", "static Alpha 1, }"+strings.Repeat(" Layer { FilterMode None, Unshaded, static TextureID 0, static Alpha 1, }", 4)+" } }", 1)
		d, raw := r34ScalarCompile(t, []byte(text), ClassicBinaryMDX)
		if d.Info().GeosetCount != 5 || d.Info().LayerCount != 5 {
			t.Fatal("非sizeclass整齐目录未达5/5", d.Info())
		}
		q, err := d.QuoteScalar()
		if err != nil {
			t.Fatal("前置报价失败", q, err)
		}
		before, _ := d.NewScalarState()
		in := ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0}, Opacity: 255}
		next, result, _ := r34ScalarPrepare(t, d, before, in)
		if cap(next.geos) != 5 || cap(next.layers) != 5 || cap(before.geos) != 5 || cap(before.layers) != 5 {
			t.Fatal("slice append容量扩张绕过前置报价")
		}
		seen := map[any]bool{}
		var retained uint64
		visitor := func(id any, n uint64) error {
			if !seen[id] {
				seen[id] = true
				retained += n
			}
			return nil
		}
		// 此合法静态源的全部标量未变，State头与两列都复用，只计一份真实状态和结果。
		if err = VisitClassicScalarAllocations([]ClassicScalarBudgetRoot{{State: before}, {State: next, Result: result}, {Result: result}}, visitor); err != nil || before != next || retained != q.StateBytes+q.ResultBytes {
			t.Fatal("共享next/root去重后持有量不符", retained, err)
		}
		fresh, err := CompileClassicGameScalar(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if err != nil || fresh == d || fresh.Info().Key != d.Info().Key {
			t.Fatal(err)
		}
		_, again, _ := r34ScalarPrepare(t, fresh, next, in)
		if again.Info().BodyKey != result.Info().BodyKey {
			t.Fatal("暖重编译强绑旧Definition指针")
		}
		if _, _, err = result.Geoset(5); err == nil {
			t.Fatal("getter未拒目录外索引")
		}
		if _, _, err = result.Layer(5); err == nil {
			t.Fatal("layer getter未拒目录外索引")
		}
		// 实际MDX输入仍自有；新策略没有改wire字节或raw字段。
		if string(raw[:4]) != "MDLX" || binary.LittleEndian.Uint32(raw[12:16]) != 800 || !reflect.DeepEqual(d.ExportGeometry(), fresh.ExportGeometry()) {
			t.Fatal("源正文/重编译几何漂移")
		}
	})
}
