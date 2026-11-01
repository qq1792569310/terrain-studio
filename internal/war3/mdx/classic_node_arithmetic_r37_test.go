package mdx

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// 此字面由独立容器构造冻结；合法finite源产生内部IEEE，不由被测采样器生成expected。
const r37BadBinary = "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"

func r37Source(track string, end int32, mixed bool) []byte {
	var s string
	if mixed {
		s = string(r16MixedSource(true))
		s = strings.Replace(s, `Bone "b" { ObjectId 0, }`, `Bone "b" { ObjectId 0, `+track+` }`, 1)
	} else {
		s = string(r31AppearanceSource("static Alpha 1,", "", "static Alpha 1,"))
		s = strings.Replace(s, `Bone "root" { ObjectId 0,`, `Bone "root" { ObjectId 0, `+track, 1)
	}
	s = strings.Replace(s, "Interval {0,1000}", fmt.Sprintf("Interval {0,%d}", end), 1)
	return []byte(s)
}
func r37Compile(t testing.TB, source []byte) *ClassicDefinition {
	t.Helper()
	d, e := CompileClassicGameNodeArithmetic(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal("完整合法源未达节点域", e)
	}
	return d
}
func r37Bad(t testing.TB) []byte {
	t.Helper()
	b, e := base64.StdEncoding.DecodeString(r37BadBinary)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func r37Sample(t testing.TB, d *ClassicDefinition, time ClassicTime, p *ModelPublication) ClassicSample {
	t.Helper()
	in := r3Input(time.FrameMS)
	in.Time = time
	if p != nil {
		in = p.ClassicInput(255)
	}
	if d.info.ScalarDomain == ClassicScalarGame {
		st, e := d.NewScalarState()
		if e != nil {
			t.Fatal(e)
		}
		_, r, e := d.PrepareScalar(st, ClassicScalarPrepareInput{Time: in.Time, Opacity: 255, Publication: p})
		if e != nil {
			t.Fatal(e)
		}
		in.Scalar = r
	}
	sample, e := d.NewSampler().Sample(in)
	if e != nil {
		t.Fatal("真实节点sample", e)
	}
	return sample
}
func r37Key(t testing.TB, d *ClassicDefinition, time ClassicTime) ClassicSampleKey {
	t.Helper()
	st, e := d.NewScalarState()
	if e != nil {
		t.Fatal(e)
	}
	_, r, e := d.PrepareScalar(st, ClassicScalarPrepareInput{Time: time, Opacity: 255})
	if e != nil {
		t.Fatal(e)
	}
	in := r3Input(time.FrameMS)
	in.Time = time
	in.Scalar = r
	k, e := d.PrepareSampleKey(in)
	if e != nil {
		t.Fatal(e)
	}
	return k
}
func r37CheckBadGroup(t testing.TB, g ClassicMatrix48) {
	t.Helper()
	for _, i := range []int{0, 4, 8} {
		if !math.IsInf(float64(g[i]), 1) {
			t.Fatalf("真实child group diag%d不是+Inf：%v", i, g)
		}
	}
	for _, i := range []int{9, 10, 11} {
		if !math.IsNaN(float64(g[i])) {
			t.Fatalf("真实child group平移%d不是NaN：%v", i, g)
		}
	}
}
func r37PRE2(t testing.TB, raw []byte) (*PRE2System, PRE2ModelKey) {
	t.Helper()
	d, e := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal(e)
	}
	s := r13System(t)
	key := PRE2ModelKey{"doc", 37, 1}
	r13Construct(t, s, d, key)
	return s, key
}
func r37MixedPose(t testing.TB, raw []byte) (*RibbonModelState, *ModelPublication, *PRE2System) {
	t.Helper()
	o := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	q, e := QuoteRibbonCompile(raw, o, 1<<30)
	if e != nil {
		t.Fatal(e)
	}
	d, e := CompileRibbonGame(raw, o, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
	if e != nil {
		t.Fatal(e)
	}
	s := r16New(t, d)
	ps := r13System(t)
	pd, e := CompilePRE2Game(raw, o)
	if e != nil {
		t.Fatal(e)
	}
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, ps, pd, key)
	var pub *ModelPublication
	for i, tick := range []uint32{3000, 3500} {
		ps = r16PRE2Candidate(t, ps, r16Stamp(uint64(i+1)))
		if e = ps.Step(.25); e != nil {
			t.Fatal(e)
		}
		c := r16Candidate(t, s, uint64(i+1), 1)
		if i == 0 {
			frame := int32(350)
			glob := uint32(900)
			speed := float32(0)
			if e = c.SetPlayback(ModelPlaybackInput{FrameMS: &frame, GlobalElapsedMS: &glob, Speed: &speed}); e != nil {
				t.Fatal(e)
			}
			// 真实小步先激活Held发射器；零倍率保目标姿态，不能私清0x80。
			inc := int32(1)
			if e = c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &inc}); e != nil {
				t.Fatal(e)
			}
		} else {
			speed := float32(0)
			inc := int32(500)
			if e = c.SetPlayback(ModelPlaybackInput{Speed: &speed}); e != nil {
				t.Fatal(e)
			}
			if e = c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &inc}); e != nil {
				t.Fatal(e)
			}
		}
		in := r16Pose(0)
		in.NodeDomain = ClassicNodeGameArithmetic
		if e = c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }, PublishPRE2Node: func(n *ModelNodePublication) error { return ps.PublishModelNode(key, n) }}); e != nil {
			t.Fatal("共同实际pose", e)
		}
		emitter := ps.emitters[ps.models[key].emitters[0]]
		wantLive := 0
		wantDelta := float32(.001)
		if i == 1 {
			wantLive, wantDelta = 8, .5
		}
		if c.next.controller.frame != 350 || c.next.controller.previewGlobal != 900 || c.next.controller.pre2Delta != wantDelta || emitter.flags&0x800 == 0 || emitter.flags&0x80 != 0 || emitter.parameters.rate != 16 || emitter.parameters.life != 2 || len(emitter.live) != wantLive {
			t.Fatal("真实激活/后继出生时序或目标姿态不符", i, c.next.controller, emitter.flags, len(emitter.live), wantLive)
		}
		s, pub, e = c.Freeze()
		if e != nil {
			t.Fatal(e)
		}
	}
	return s, pub, ps
}

func TestR37GameNodeArithmeticAndConsumerClosure(t *testing.T) {
	t.Run("explicit_strategy_keys_and_legacy", func(t *testing.T) {
		source := r37Source(`Translation 2 { Linear, 0:{0,0,0}, 1000:{10,20,30}, }`, 1000, false)
		for _, format := range []ClassicFormat{ClassicTextMDL, ClassicBinaryMDX} {
			raw := r31AppearanceInput(t, source, format)
			frozen := append([]byte(nil), raw...)
			opts := ClassicCompileOptions{format, ClassicKKWEEditorD3D8}
			n, e := CompileClassicGameNodeArithmetic(raw, opts)
			if e != nil {
				t.Fatal(e)
			}
			legacy, e := CompileClassic(raw, opts)
			if e != nil {
				t.Fatal(e)
			}
			game, e := CompileClassicGame(raw, opts, ClassicMaterialGameD3D9)
			if e != nil {
				t.Fatal(e)
			}
			scalar, e := CompileClassicGameScalar(raw, opts)
			if e != nil {
				t.Fatal(e)
			}
			if n.info.NodeDomain != ClassicNodeGameArithmetic || n.info.ScalarDomain != ClassicScalarGame || n.info.MaterialDomain != ClassicMaterialGameD3D9 || legacy.info.NodeDomain != 0 || game.info.NodeDomain != 0 || scalar.info.NodeDomain != 0 || n.info.Key == scalar.info.Key || n.info.SharedKey != scalar.info.SharedKey || legacy.info.Key != classicKey(legacy.info.SourceSHA, opts) || !bytes.Equal(raw, frozen) {
				t.Fatal("显式域/旧键/源所有权不符")
			}
			if !reflect.DeepEqual(n.ExportGeometry(), scalar.ExportGeometry()) {
				t.Fatal("节点策略改raw geometry")
			}
		}
	})
	t.Run("selected_pair_delta_before_fallback", func(t *testing.T) {
		d := r37Compile(t, r37Source(`Translation 2 { Linear, 100:{0,0,0}, 200:{10,0,0}, }`, 300, false))
		tr := d.nodes[0].trs.translation
		a, b, ratio, count, step := tr.nodePair(ClassicTime{Sequence: 0, FrameMS: 50}, d.sequences, d.globals)
		if a.Frame != 200 || b.Frame != 100 || count != 2 || step || math.Float32bits(ratio) != 0xbe800000 {
			t.Fatal("fallback前delta被重算", a, b, ratio, count, step)
		}
		s := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 50}, nil)
		if s.Groups[0][9] != 12.5 {
			t.Fatal("真实组未消费负比率", s.Groups)
		}
	})
	t.Run("global_phase_and_sequence_span", func(t *testing.T) {
		src := append(r37Source(`Translation 2 { Linear, GlobalSeqId 0, 0:{0,0,0}, 700:{2,3,4}, }`, 700, false), []byte(`GlobalSequences 1 { Duration 1000, }`)...)
		d := r37Compile(t, src)
		s := r37Sample(t, d, ClassicTime{Sequence: 0, GlobalElapsedMS: 900}, nil)
		if s.Groups[0][9] != 2 || s.Groups[0][10] != 3 || s.Groups[0][11] != 4 {
			t.Fatal("GLBS的P代替SEQ D", s.Groups)
		}
		tr := d.nodes[0].trs.translation
		a, _, _, _, step := tr.nodePair(ClassicTime{Sequence: 0, GlobalElapsedMS: 900}, d.sequences, d.globals)
		if !step || a.Frame != 700 {
			t.Fatal("D导致零den未复制左键")
		}
	})
	t.Run("ratio_f32_and_proof_false_hit", func(t *testing.T) {
		src := r37Source(`Translation 2 { Linear, 0:{33554432,0,0}, 33554435:{-33554432,0,0}, }`, 33554435, false)
		d := r37Compile(t, src)
		old, e := CompileClassicGameScalar(src, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		a, b := ClassicTime{Sequence: 0, FrameMS: 16777217}, ClassicTime{Sequence: 0, FrameMS: 16777218}
		sa := r37Sample(t, d, a, nil)
		sb := r37Sample(t, d, b, nil)
		if math.Float32bits(sa.Groups[0][9]) != 0x40800000 || math.Float32bits(sb.Groups[0][9]) != 0 {
			t.Fatal("独立4/0字面不符", sa.Groups, sb.Groups)
		}
		if r37Key(t, d, a).Equivalent(r37Key(t, d, b)) || !r37Key(t, old, a).Equivalent(r37Key(t, old, b)) {
			t.Fatal("新ratio假命中或旧proof改变")
		}
	})
	t.Run("vector_mode0_and_mode1", func(t *testing.T) {
		for mode, word := range []string{"DontInterp", "Linear"} {
			d := r37Compile(t, r37Source(`Translation 2 { `+word+`, 0:{1,2,3}, 1000:{4,5,6}, }`, 1000, false))
			s := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 500}, nil)
			want := [3]float32{1, 2, 3}
			if mode == 1 {
				want = [3]float32{2.5, 3.5, 4.5}
			}
			for i, v := range want {
				if s.Groups[0][9+i] != v {
					t.Fatal(mode, s.Groups, want)
				}
			}
		}
	})
	t.Run("hermite_bezier_slots_and_three_axes", func(t *testing.T) {
		for mode, name := range []string{"Hermite", "Bezier"} {
			track := `Translation 2 { ` + name + `, 0:{1,2,3}, InTan {0,0,0}, OutTan {8,16,32}, 1000:{4,5,6}, InTan {64,128,256}, OutTan {0,0,0}, }`
			d := r37Compile(t, r37Source(track, 1000, false))
			s := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 500}, nil)
			want := [3]float32{33, 66.375, 132.75}
			if mode == 1 {
				want = [3]float32{27.625, 54.875, 109.125}
			}
			for i, v := range want {
				if s.Groups[0][9+i] != v {
					t.Fatal("真实cubic槽位或f32加序不符", name, s.Groups, want)
				}
			}
		}
	})
	t.Run("empty_single_and_minus_one_compatibility", func(t *testing.T) {
		d := r37Compile(t, r37Source(`Translation 1 { Linear, 0:{5,6,7}, }`, 1000, false))
		s := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 500}, nil)
		if s.Groups[0][9] != 5 {
			t.Fatal(s.Groups)
		}
		tr := &classicTrack{global: -1}
		if tr.nodeVector(ClassicTime{Sequence: -1}, nil, nil, [3]float32{1, 1, 1}, ClassicNodeGameArithmetic) != ([3]float32{1, 1, 1}) {
			t.Fatal("空默认改变")
		}
		src := []byte(strings.Replace(string(r13PRE2Source(1, "", "Translation 2 { Linear, GlobalSeqId 0, 0:{0,0,0}, 700:{2,0,0}, }", nil)), `Interval {0,2000}`, `Interval {0,700}`, 1))
		pd, e := CompilePRE2Game(src, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		in := r13Publish(1, 0)
		in.NodeDomain = ClassicNodeGameArithmetic
		in.Time = ClassicTime{Sequence: -1, GlobalElapsedMS: 900}
		nodes, e := pd.sampleNodes(in)
		if e != nil || math.Float32bits(nodes[0][12]) != 0x3f2aaaaa {
			t.Fatal("-1公开组合新增拒绝/强选SEQ", nodes, e)
		}
	})
	t.Run("classic_pre2_and_mixed_common_pose", func(t *testing.T) {
		src := r37Source(`Translation 2 { Linear, 0:{0,0,0}, 1000:{10,0,0}, }`, 1000, true)
		d := r37Compile(t, src)
		pd, e := CompilePRE2Game(src, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		in := r13Publish(1, 0)
		in.NodeDomain = ClassicNodeGameArithmetic
		in.Time.FrameMS = 500
		nodes, e := pd.sampleNodes(in)
		if e != nil {
			t.Fatal(e)
		}
		rd := r16Compile(t, src)
		state := r16New(t, rd)
		ps := r13System(t)
		key := PRE2ModelKey{"r16", 1, 1}
		r13Construct(t, ps, pd, key)
		ps = r16PRE2Candidate(t, ps, r16Stamp(1))
		c := r16Candidate(t, state, 1, 1)
		frame := int32(500)
		if e = c.SetPlayback(ModelPlaybackInput{FrameMS: &frame}); e != nil {
			t.Fatal(e)
		}
		pose := r16Pose(0)
		pose.NodeDomain = ClassicNodeGameArithmetic
		if e = c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }, PublishPRE2Node: func(n *ModelNodePublication) error { return ps.PublishModelNode(key, n) }}); e != nil {
			t.Fatal(e)
		}
		_, pub, e := c.Freeze()
		if e != nil {
			t.Fatal(e)
		}
		normal := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 500}, nil)
		shared := r37Sample(t, d, ClassicTime{}, pub)
		root, e := pub.NodeWorld(0)
		if e != nil || nodes[0][12] != 5 || root[9] != 5 || normal.Groups[0][9] != 5 || !reflect.DeepEqual(normal.Groups, shared.Groups) || pub.Info().NodeDomain != ClassicNodeGameArithmetic {
			t.Fatal("三链没有同一次Game姿态", e)
		}
	})
	t.Run("generated_ieee_nodes_groups_and_publication", func(t *testing.T) {
		raw := r37Bad(t)
		d, e := CompileClassicGameNodeArithmetic(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		s := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 350}, nil)
		r37CheckBadGroup(t, s.Groups[0])
		state, pub, _ := r37MixedPose(t, raw)
		sample := r37Sample(t, d, ClassicTime{}, pub)
		r37CheckBadGroup(t, sample.Groups[0])
		clone, e := state.CloneNative(RibbonModelKey{"copy", 2, 1}, 0, r16Budget())
		if e != nil || clone.nodeDomain != ClassicNodeGameArithmetic || !clone.nodeDomainBound {
			t.Fatal("真clone丢执行域", e)
		}
		input := r3Input(350)
		st, e := d.NewScalarState()
		if e != nil {
			t.Fatal(e)
		}
		_, result, e := d.PrepareScalar(st, ClassicScalarPrepareInput{Time: input.Time, Opacity: 255})
		if e != nil {
			t.Fatal(e)
		}
		input.Scalar = result
		input.InstanceWorld[0] = float32(math.Inf(1))
		if _, e = d.NewSampler().Sample(input); e == nil || !strings.Contains(e.Error(), "有限") {
			t.Fatal("外部WORLD被内生IEEE资格放行或未到目标门", e)
		}
		a := ClassicMatrix48{0: 1, 4: 1, 8: 1}
		a[9] = float32(math.Inf(1))
		a[10] = float32(math.NaN())
		a[11] = float32(math.Inf(-1))
		dir := nodeTransformIEEE(a, [3]float32{1, 2, 3}, false)
		if dir != ([3]float32{1, 2, 3}) {
			t.Fatal("方向错误读取translation", dir)
		}
	})
	t.Run("fx_spawn_integrate_and_ribbon_ieee", func(t *testing.T) {
		raw := r37Bad(t)
		state, _, ps := r37MixedPose(t, raw)
		snap, e := ps.Snapshot(PRE2SnapshotInput{Stamp: ps.stamp})
		if e != nil {
			t.Fatal(e)
		}
		em, e := snap.Emitter(0)
		if e != nil || em.NodeDomain != ClassicNodeGameArithmetic || len(em.Live) != 8 {
			t.Fatal("真实bad PRE2无出生", e)
		}
		for _, live := range em.Live {
			if !math.IsNaN(float64(live.Particle.Position[0])) || !p2finite(live.Particle.Age) {
				t.Fatal("实际出生IEEE/age错误", live)
			}
		}
		if e = ps.Step(.125); e != nil {
			t.Fatal("后继integrate不能承接NaN", e)
		}
		ring := state.rings[0]
		if ring.distance() == 0 {
			t.Fatal("真实RIBB未发射")
		}
		if !math.IsNaN(float64(ring.vertices[ring.tail*2].Position[0])) {
			t.Fatal("实际ring丢内部IEEE")
		}
		// 只把两有限平移相加成Inf；R65起非ModelSpace速度沿1AA660 w0仍乘平移，Inf·0使速度同为NaN。
		translation := append([]byte(nil), raw...)
		for off := 4; off < len(translation); {
			n := int(binary.LittleEndian.Uint32(translation[off+4:]))
			if string(translation[off:off+4]) == "BONE" {
				p := off + 8
				for j := 0; j < 2; j++ {
					ns := int(binary.LittleEndian.Uint32(translation[p:]))
					copy(translation[p+96:p+100], []byte("KGTR"))
					for axis := 0; axis < 3; axis++ {
						binary.LittleEndian.PutUint32(translation[p+116+axis*4:], 0x7f7fffff)
					}
					p += ns + 8
				}
				break
			}
			off += 8 + n
		}
		system, key := r37PRE2(t, translation)
		in := r13Publish(1, .001)
		in.NodeDomain = ClassicNodeGameArithmetic
		if e = system.PublishParams(key, in); e != nil {
			t.Fatal(e)
		}
		emitter := system.emitters[system.models[key].emitters[0]]
		if emitter.flags&0x800 == 0 || emitter.flags&0x80 != 0 || len(emitter.live) != 0 {
			t.Fatal("方向夹具未以真实小步激活Held", emitter.flags, len(emitter.live))
		}
		if e = system.Step(.25); e != nil {
			t.Fatal(e)
		}
		if emitter.flags&0xc0 != 0 {
			t.Fatal("真实全局Step未清前次发布门", emitter.flags)
		}
		in.Deltas[0].Seconds = .5
		if e = system.PublishParams(key, in); e != nil {
			t.Fatal(e)
		}
		if len(emitter.live) != 8 {
			t.Fatal("方向实际spawn未到达")
		}
		for _, slot := range emitter.live {
			p := emitter.particles[slot]
			if nativeNodeFinite(p.Velocity[:]...) || nativeNodeFinite(p.Position[:]...) {
				t.Fatal("Inf平移未经w0方向变换派生IEEE速度或位置", p)
			}
		}
	})
	t.Run("policy_binding_clone_retry_and_warm_quotes", func(t *testing.T) {
		d := r13PRE2Definition(t, 2, "", "", nil)
		s, e := NewPRE2System(PRE2SystemOptions{Density: 1, Budget: PRE2Budget{MaxEmitters: 100, MaxParticles: 32, MaxRuntimeBytes: 4 << 20, MaxSnapshotBytes: 1 << 20}})
		if e != nil {
			t.Fatal(e)
		}
		s, e = s.BeginStep(r13Stamp("doc"))
		if e != nil {
			t.Fatal(e)
		}
		key := PRE2ModelKey{"doc", 37, 1}
		process := r13Construct(t, s, d, key)
		before, e := process.Begin()
		if e != nil {
			t.Fatal(e)
		}
		before.Abort()
		in := r13Publish(2, .5)
		in.NodeDomain = ClassicNodeGameArithmetic
		e = s.PublishParams(key, in)
		m := s.models[key]
		if !errors.Is(e, ErrPRE2Budget) || m.published || !m.nodeDomainBound || len(s.emitters[m.emitters[0]].particles) == 0 {
			t.Fatal("没有触发真实后部预算失败/半候选绑定", e)
		}
		digest := s.digest(s.stamp, []uint64{})
		in.NodeDomain = ClassicNodeLegacy
		if e = s.PublishParams(key, in); e == nil || digest != s.digest(s.stamp, []uint64{}) || m.nodeDomain != ClassicNodeGameArithmetic {
			t.Fatal("半候选可切域或错误有副作用", e)
		}
		warm, e := s.WarmClone()
		if e != nil || warm.models[key].nodeDomain != m.nodeDomain || !warm.models[key].nodeDomainBound {
			t.Fatal(e)
		}
		if unsafe.Sizeof(pre2Emitter{}) > 528 || unsafe.Sizeof(PRE2EmitterSnapshot{}) > 192 {
			t.Fatal("固定预扣未覆盖实际header")
		}
		rd := r16Compile(t, r16Source("", 0))
		state := r16New(t, rd)
		q, e := state.QuoteUpdate(2)
		if e != nil || q.RuntimePeakUpper < state.Cost().OwnedBytes || q.FrozenPeakUpper < uint64(unsafe.Sizeof(ModelPublication{})) {
			t.Fatal("真实quote不覆盖header", e)
		}
	})
	t.Run("proof_cache_and_failed_candidate", func(t *testing.T) {
		raw := r37Bad(t)
		state, pub, _ := r37MixedPose(t, raw)
		before := state.digest
		c := r16Candidate(t, state, 3, 1)
		calls := 0
		in := r16Pose(0)
		in.NodeDomain = ClassicNodeLegacy
		if e := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls++; return 0, nil }}); e == nil || calls != 0 || state.digest != before {
			t.Fatal("换域在tick/旧根之后拒绝")
		}
		c.Abort()
		next := r16Candidate(t, state, 3, 0)
		warm, p, e := next.Freeze()
		if e != nil || p.Info().NodeDomain != ClassicNodeGameArithmetic || p.Info().VisualKey != pub.Info().VisualKey || warm.nodeDomain != state.nodeDomain {
			t.Fatal("重封丢策略/重算数值", e)
		}
		old, e := CompileClassicGameScalar(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		st, e := old.NewScalarState()
		if e != nil {
			t.Fatal(e)
		}
		_, result, e := old.PrepareScalar(st, ClassicScalarPrepareInput{Time: p.ClassicInput(255).Time, Opacity: 255, Publication: p})
		if e == nil {
			input := p.ClassicInput(255)
			input.Scalar = result
			if _, e = old.PrepareSampleKey(input); e == nil {
				t.Fatal("跨节点域pub被同raw资格接纳")
			}
		}
	})
}
