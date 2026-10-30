package mdx

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
)

const r66RateFourKeys = "EmissionRate 4 { Hermite, 0:0, InTan 0, OutTan 0, 500:0, InTan 0, OutTan 0, 700:16, InTan 0, OutTan 0, 1300:16, InTan 0, OutTan 0, }"

type r66RateSourceInput struct {
	rate              string
	sequences         string
	life              float32
	zeroLife          bool
	staticRate        *float32
	colors            *[3][3]float32
	alphas            *[3]byte
	squirt            uint32
	mixed, modelSpace bool
}

// 复用已验MDL作者源；只编码原PRE2固定字段，不注入flags、粒子或局部随机状态。
func r66RateSource(t testing.TB, in r66RateSourceInput) []byte {
	t.Helper()
	if in.rate == "" {
		in.rate = "static EmissionRate 0,"
	}
	if in.life == 0 && !in.zeroLife {
		in.life = 4
	}
	raw := append([]byte(nil), r65VelocitySource(t, r65VelocitySourceInput{rate: in.rate, sequences: in.sequences, mixed: in.mixed, modelSpace: in.modelSpace, line: true})...)
	colors := [3][3]float32{{65536.0078125, 65536.0078125, 65536.0078125}, {65536.0078125, 65536.0078125, 65536.0078125}, {65536.0078125, 65536.0078125, 65536.0078125}}
	if in.colors != nil {
		colors = *in.colors
	}
	alphas := [3]byte{255, 255, 255}
	if in.alphas != nil {
		alphas = *in.alphas
	}
	for off := 4; off+8 <= len(raw); off += 8 + int(binary.LittleEndian.Uint32(raw[off+4:])) {
		if string(raw[off:off+4]) == "PRE2" {
			record := off + 8
			base := record + 4 + int(binary.LittleEndian.Uint32(raw[record+4:]))
			binary.LittleEndian.PutUint32(raw[base+16:], math.Float32bits(in.life))
			binary.LittleEndian.PutUint32(raw[base+32:], 1)
			if in.staticRate != nil {
				binary.LittleEndian.PutUint32(raw[base+20:], math.Float32bits(*in.staticRate))
			}
			binary.LittleEndian.PutUint32(raw[base+52:], 0x3e800000)
			for i := 0; i < 3; i++ {
				for channel := 0; channel < 3; channel++ {
					binary.LittleEndian.PutUint32(raw[base+56+(i*3+channel)*4:], math.Float32bits(colors[i][channel]))
				}
				raw[base+92+i] = alphas[i]
				binary.LittleEndian.PutUint32(raw[base+95+i*4:], 0x3e800000)
			}
			binary.LittleEndian.PutUint32(raw[base+159:], in.squirt)
			return raw
		}
	}
	t.Fatal("R66源缺PRE2固定字段")
	return nil
}

func r66RateNew(t testing.TB, in r66RateSourceInput, density float32) *r63GravityFixture {
	t.Helper()
	raw := r66RateSource(t, in)
	opt := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	d, err := CompilePRE2Game(raw, opt)
	if err != nil {
		t.Fatal("R66合法wire未到PRE2", err)
	}
	s, err := NewPRE2System(PRE2SystemOptions{Density: density, Budget: PRE2Budget{MaxEmitters: 100, MaxParticles: 10000, MaxRuntimeBytes: 4 << 20, MaxSnapshotBytes: 1 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	s, err = s.BeginStep(r13Stamp("doc"))
	if err != nil {
		t.Fatal(err)
	}
	f := &r63GravityFixture{system: s, definition: d, key: PRE2ModelKey{"r16", 1, 1}, node: ClassicNodeLegacy, visibility: PRE2VisibilityLegacy}
	f.process = r13Construct(t, s, d, f.key)
	if in.mixed {
		q, e := QuoteRibbonCompile(raw, opt, 1<<30)
		if e != nil {
			t.Fatal(e)
		}
		rd, e := CompileRibbonGame(raw, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		if e != nil {
			t.Fatal(e)
		}
		f.ribbon = r16New(t, rd)
		f.node, f.visibility = ClassicNodeGameArithmetic, PRE2VisibilityGame
	}
	return f
}

func r66RateFrames(t testing.TB, f *r63GravityFixture, frames []int32, preF []bool) {
	t.Helper()
	for i, frame := range frames {
		e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: preF[i]}
		if !e.preF {
			e.playback = &ModelPlaybackInput{FrameMS: &frame}
		} else if i > 0 {
			e.increment = frame - frames[i-1]
		}
		f.publish(t, e)
	}
}

func r66RateWarm(t testing.TB, f *r63GravityFixture) {
	t.Helper()
	for i, frame := range []int32{0, 500, 1000} {
		e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: i > 0, delta: .5, increment: 500, step: i > 0}
		if i == 0 {
			e.delta, e.increment = 0, 0
		}
		f.publish(t, e)
	}
}

func TestR66PRE2EmissionRate(t *testing.T) {
	t.Run("caller_default_f_static_and_four_modes", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, c := range []struct {
				rate string
				want float32
			}{{"", 10}, {"EmissionRate 0 { DontInterp, }", 10}, {"EmissionRate 1 { DontInterp, 5:6, }", 6}, {"EmissionRate 1 { DontInterp, 3000:6, }", 0}, {"EmissionRate 1 { DontInterp, 5:-0.0, }", 0}, {"EmissionRate 1 { DontInterp, 5:-6, }", 0}} {
				static := float32(10)
				f := r66RateNew(t, r66RateSourceInput{rate: c.rate, staticRate: &static, squirt: 2, mixed: mixed}, 1)
				r66RateFrames(t, f, []int32{5, 5}, []bool{false, true})
				if f.emitter(t).parameters.rate != c.want || f.emitter(t).flags&0x20 != 0 {
					t.Fatal("Rate无写未保构造或非正错误触发burst", mixed, c, f.emitter(t).parameters.rate, f.emitter(t).flags)
				}
				if c.rate == "" || c.rate == "EmissionRate 0 { DontInterp, }" {
					if cost, err := f.definition.QuoteVisibilityWork(PRE2VisibilityLegacy); err != nil || cost != 0 {
						t.Fatal("nil/compiled0 Rate多付工作", cost, err)
					}
				}
				hint := 0
				if _, write := f.definition.sampleParameter(f.definition.emitters[0].tracks[4], ClassicTime{Sequence: 0, FrameMS: 5}, true, &hint); write {
					t.Fatal("空窗/single F1错误写setter")
				}
			}
			for _, static := range []float32{-10, math.Float32frombits(0x80000000), 10} {
				f := r66RateNew(t, r66RateSourceInput{staticRate: &static, mixed: mixed}, 1)
				want := uint32(0)
				if static > 0 {
					want = 0x41200000
				}
				if math.Float32bits(f.emitter(t).parameters.rate) != want {
					t.Fatal("13E220静态有限clamp或clone复制不同", static, f.emitter(t).parameters.rate)
				}
			}
			for mode, name := range []string{"DontInterp", "Linear", "Hermite", "Bezier"} {
				rate := r65VelocityTrack("EmissionRate", name, "", "16", "0", "0", "2000")
				f := r66RateNew(t, r66RateSourceInput{rate: rate, mixed: mixed}, 1)
				r66RateFrames(t, f, []int32{1000}, []bool{false})
				if math.Float32bits(f.emitter(t).parameters.rate) != []uint32{0x41800000, 0x41800000, 0x40c00000, 0x40800000}[mode] {
					t.Fatal("Rate未接公共四mode", mixed, mode, f.emitter(t).parameters.rate)
				}
			}
		}
	})
	t.Run("ordered_burst_hint_and_work_identity", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			f := r66RateNew(t, r66RateSourceInput{rate: "EmissionRate 3 { DontInterp, 0:0, 500:6, 1000:0, }", squirt: 2, mixed: mixed}, 1)
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0}})
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 500}, preF: true, delta: .5, increment: 500, step: true})
			if f.emitter(t).parameters.rate != 6 || f.emitter(t).flags&0xa0 != 0xa0 || len(f.emitter(t).live) != 0 {
				t.Fatal("新正/旧0/Squirt非0未置真实pending", mixed, f.emitter(t).flags)
			}
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 1000}, preF: true, increment: 500})
			if f.emitter(t).parameters.rate != 0 || f.emitter(t).flags&0x20 == 0 {
				t.Fatal("归零错误清理既有pending", mixed, f.emitter(t).flags)
			}
			nanRate := r65VelocityTrack("EmissionRate", "Hermite", "", r65VelocityMaximum, r65VelocityMaximum, "3000", "3500")
			// 合法before-first的有限键产生NaN；ordered门必须写+0并跳过旧rate/burst。
			n := r66RateNew(t, r66RateSourceInput{rate: nanRate, sequences: `Sequences 1 { Anim "Stand" { Interval {0,4000}, } }`, squirt: 2, mixed: mixed}, 1)
			r66RateFrames(t, n, []int32{1000}, []bool{false})
			if n.emitter(t).parameters.rate != 0 || n.emitter(t).flags&0x20 != 0 {
				t.Fatal("非正新值错误触发burst", mixed)
			}
			in := r66RateSourceInput{rate: "EmissionRate 3 { DontInterp, 0:3, 800:5, 400:7, }", mixed: mixed}
			h := r66RateNew(t, in, 1)
			ids := []uint64{1, 2}
			cold := h.system.digest(h.system.stamp, ids)
			for _, id := range ids {
				h.system.emitters[id].modelTrackCache[4] = 2
			}
			if h.system.digest(h.system.stamp, ids) != cold {
				t.Fatal("prototype/cold unbound纳Rate hint")
			}
			frames := []int32{600, 900, 600, 600}
			for i, frame := range frames {
				event := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: i == 1 || i == 2}
				if !event.preF {
					event.playback = &ModelPlaybackInput{FrameMS: &frame}
				} else {
					event.increment = frame - frames[i-1]
				}
				h.publish(t, event)
				if h.emitter(t).parameters.rate != []float32{3, 7, 7, 3}[i] || h.emitter(t).modelTrackCache[4] != []int{0, 2, 2, 0}[i] {
					t.Fatal("Rate真实local F1续态或F0重选不同", mixed, i, h.emitter(t).parameters.rate, h.emitter(t).modelTrackCache)
				}
			}
			e := h.emitter(t)
			if e.parameters.rate != 3 || e.modelTrackCache[4] != 0 {
				t.Fatal("Rate local F0未重选", e.parameters.rate, e.modelTrackCache)
			}
			before := h.system.digest(h.system.stamp, ids)
			e.modelTrackCache[4] = 2
			if h.system.digest(h.system.stamp, ids) == before {
				t.Fatal("有效Rate低word未入摘要")
			}
			e.modelTrackCache[4] = 0
			hi := uint64(1) << 32
			e.modelTrackCache[4] = int(hi)
			if h.system.digest(h.system.stamp, ids) != before {
				t.Fatal("Rate高word进入身份")
			}
			value, write := h.definition.sampleParameter(h.definition.emitters[0].tracks[4], ClassicTime{Sequence: 0, FrameMS: 900}, true, &e.modelTrackCache[4])
			if !write || value != 7 || e.modelTrackCache[4] != 2 {
				t.Fatal("Rate低32入口或规范输出不同", value, write, e.modelTrackCache[4])
			}
			for _, rate := range []string{"", "EmissionRate 0 { DontInterp, }"} {
				z := r66RateNew(t, r66RateSourceInput{rate: rate, mixed: mixed}, 1)
				r66RateFrames(t, z, []int32{0}, []bool{false})
				digest := z.system.digest(z.system.stamp, ids)
				z.emitter(t).modelTrackCache[4] = 11
				if z.system.digest(z.system.stamp, ids) != digest {
					t.Fatal("nil/compiled0额外纳Rate段")
				}
			}
			q := r66RateNew(t, r66RateSourceInput{rate: r66RateFourKeys, mixed: mixed}, 1)
			for _, c := range []struct {
				domain PRE2VisibilityDomain
				want   uint64
			}{{PRE2VisibilityLegacy, 160}, {PRE2VisibilityGame, 416}} {
				if cost, err := q.definition.QuoteVisibilityWork(c.domain); err != nil || cost != c.want {
					t.Fatal("Rate四键不是单次160 WorkSteps", cost, err)
				}
			}
			legacy, err := CompilePRE2(r66RateSource(t, r66RateSourceInput{rate: r66RateFourKeys, mixed: mixed}), ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
			if err != nil || legacy.Info().Key != q.definition.Info().Key || legacy.Info().CompilerABI != q.definition.Info().CompilerABI {
				t.Fatal("Rate/RGB拆物理Key/ABI", err)
			}
			base := r66RateNew(t, r66RateSourceInput{mixed: mixed}, 1)
			if cost, err := base.definition.QuoteVisibilityWork(PRE2VisibilityLegacy); err != nil || cost != 0 {
				t.Fatal("static Rate多付工作", cost, err)
			}
			if mixed {
				a, e1 := base.ribbon.QuoteUpdate(1)
				b, e2 := q.ribbon.QuoteUpdate(1)
				if e1 != nil || e2 != nil || a.WorkStepsUpper != b.WorkStepsUpper {
					t.Fatal("mixed QuoteUpdate二付Rate K", e1, e2)
				}
			}
		}
		g := r66RateNew(t, r66RateSourceInput{rate: "EmissionRate 2 { DontInterp, GlobalSeqId 1, 0:2, 1000:6, }", mixed: true}, 1)
		global := uint32(math.MaxUint32 - 2)
		g.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0}, playback: &ModelPlaybackInput{GlobalElapsedMS: &global}})
		g.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 5}, preF: true, increment: 5})
		if g.ribbon.controller.previewGlobal != 2 || g.ribbon.controller.globals[1] != 2298 || g.emitter(t).parameters.rate != 6 {
			t.Fatal("Rate误用Preview而非实际global槽", g.ribbon.controller.previewGlobal, g.ribbon.controller.globals, g.emitter(t).parameters.rate)
		}
	})
	t.Run("pool_and_squirt_low_word", func(t *testing.T) {
		for _, c := range []struct {
			rate, life       float32
			length, capacity int
		}{{10, 2, 23, 32}, {4294967296, 0.8695653676986694, 512, 512}} {
			f := r66RateNew(t, r66RateSourceInput{staticRate: &c.rate, life: c.life}, 1)
			// 零delta首次发布仍在Held；正delta预热才实际经过ensurePool。
			r66RateWarm(t, f)
			if e := f.emitter(t); len(e.particles) != c.length || cap(e.particles) != c.capacity {
				t.Fatal("pool未按两F/低EAX构造；Rate10旧为22", c, len(e.particles), cap(e.particles))
			}
		}
		large := float32(2147483648)
		f := r66RateNew(t, r66RateSourceInput{staticRate: &large, life: 1}, 1)
		next := r16PRE2Candidate(t, f.system, r16Stamp(1))
		if err := next.PublishParams(f.key, r13Publish(1, .5)); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("有效大EAX应经现预算，不是signed错误或无条件0", err)
		}
		for _, mixed := range []bool{false, true} {
			s := r66RateNew(t, r66RateSourceInput{rate: "EmissionRate 3 { DontInterp, 0:0, 500:0, 1000:4294967808, }", squirt: 1, life: 0x1p-30, mixed: mixed, modelSpace: true}, 1)
			r66RateWarm(t, s)
			if e := s.emitter(t); e.random.indices != 0x14c01410 || len(e.live) != 0 || e.flags&0x20 != 0 {
				t.Fatal("Squirt低EAX512未受真实free4约束/TTL消费", mixed, e.random, e.live, e.flags)
			}
			m := float32(math.MaxFloat32)
			zero := r66RateNew(t, r66RateSourceInput{staticRate: &m, zeroLife: true, mixed: mixed}, 1)
			r66RateWarm(t, zero)
			if e := zero.emitter(t); e.flags&0x800 == 0 || len(e.particles) != 0 {
				t.Fatal("正delta激活后的pool Inf乘0未得低EAX0", mixed, e.flags, len(e.particles))
			}
			inf := r66RateNew(t, r66RateSourceInput{rate: r65VelocityTrack("EmissionRate", "Hermite", "", r65VelocityMaximum, r65VelocityMaximum, "0", "2000"), squirt: 1, mixed: mixed}, 0)
			r66RateWarm(t, inf)
			if e := inf.emitter(t); !math.IsInf(float64(e.parameters.rate), 1) || e.flags&0x20 != 0 || len(e.live) != 0 || e.random.indices != 0x74387cc8 {
				t.Fatal("Squirt密度0乘Inf未按原fstp/异常低EAX消费", mixed, e.parameters.rate, e.random, e.flags)
			}
		}
	})
	t.Run("continuous_ieee_and_actual_remainder", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, density := range []float32{0, 1} {
				rate := r65VelocityTrack("EmissionRate", "Hermite", "", r65VelocityMaximum, r65VelocityMaximum, "0", "2000")
				f := r66RateNew(t, r66RateSourceInput{rate: rate, mixed: mixed}, density)
				r66RateWarm(t, f)
				e := f.emitter(t)
				if !math.IsInf(float64(e.parameters.rate), 1) || len(e.live) != 0 || density == 0 && !math.IsNaN(float64(e.accumulator)) || density == 1 && !math.IsInf(float64(e.accumulator), 1) {
					t.Fatal("连续内生IEEE被拒/归零或ftoui未取异常低word", mixed, density, e.parameters.rate, e.accumulator)
				}
				f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 1500}, preF: true, delta: .5, increment: 500, step: true})
				if density == 0 && !math.IsNaN(float64(f.emitter(t).accumulator)) || density == 1 && !math.IsInf(float64(f.emitter(t).accumulator), 1) {
					t.Fatal("后继乘加未保实际零出生的IEEE余值")
				}
			}
		}
		f := r66RateNew(t, r66RateSourceInput{rate: r65VelocityTrack("EmissionRate", "Hermite", "", r65VelocityMaximum, r65VelocityMaximum, "0", "2000")}, 1)
		r66RateWarm(t, f)
		// 正常发布恢复末步清掉的连续位；负非零delta通过发布门，内部dt才裁成0。
		delta := PRE2PublishDelta(999, 1000, false, false)
		if math.Float32bits(delta) != 0xba83126f {
			t.Fatal("原signed发布差未得真实负非零delta", delta)
		}
		f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 999}, preF: true, delta: delta, step: true})
		if !math.IsInf(float64(f.emitter(t).parameters.rate), 1) {
			t.Fatal("同一合法源在999帧未保持派生正Inf")
		}
		if !math.IsNaN(float64(f.emitter(t).accumulator)) {
			t.Fatal("真实dt0的Inf乘0未继续到NaN accumulator")
		}
	})
	t.Run("three_births_eighteen_words", func(t *testing.T) {
		pair := r66RatePair(t)
		_, rows := r64SizeSnapshot(t, pair[0].system)
		ages := [2][3]uint32{{0x3f73048a, 0x3f463fb0, 0x3f02217c}, {0x3f5a7089, 0x3f405df1, 0x3f503d8a}}
		for i, f := range pair {
			e := f.emitter(t)
			if e.parameters.rate != 6 || len(e.particles) != 27 || cap(e.particles) != 32 || len(e.live) != 3 || e.random.value != []uint32{0x7dba0ba9, 0x534dd2f3}[i] || e.random.indices != []uint32{0x2c34a4b8, 0x10a0a8c8}[i] {
				t.Fatal("真实三次出生未完整消费18词/低EAX pool", i, e.parameters.rate, e.random, e.live)
			}
			row := rows[f.key.ModelInstanceID]
			for j, live := range row.Live {
				if live.PoolSlot != uint32(26-j) || live.Particle.Stage != 0 || math.Float32bits(live.Particle.Age) != ages[i][j] || live.Particle.Velocity != ([3]float32{}) {
					t.Fatal("第1/7/13词年龄或六词间隔/槽目录不同", i, j, live)
				}
			}
		}
		if pair[1].ribbon.controller.globals[0] != 400 || pair[1].ribbon.controller.globals[1] != 1000 || pair[1].ribbon.controller.previewGlobal != 4000 {
			t.Fatal("真实Rate mixed逐槽时刻不同")
		}
	})
	t.Run("warm_cold_retired_and_candidate_boundary", func(t *testing.T) {
		static := float32(7)
		f := r66RateNew(t, r66RateSourceInput{rate: "EmissionRate 5 { DontInterp, 0:0, 500:0, 1000:6, 1500:0, 2000:4, }", sequences: `Sequences 1 { Anim "Stand" { Interval {0,4000}, } }`, staticRate: &static, modelSpace: true}, 1)
		r66RateWarm(t, f)
		oldRoot := f.system
		old, rows := r64SizeSnapshot(t, oldRoot)
		warm, err := oldRoot.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		f.system = warm
		f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 1500}, preF: true, delta: .5, step: true})
		if e := f.emitter(t); e.parameters.rate != 0 || len(e.particles) != 27 || cap(e.particles) != 32 || len(e.live) != 3 {
			t.Fatal("Rate归零缩池或删除旧live", e.parameters.rate, e.live)
		}
		f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 2000}, preF: true, delta: .5, step: true})
		if e := f.emitter(t); e.parameters.rate != 4 || len(e.particles) != 27 || len(e.live) != 5 || e.live[0] != 26 || e.live[1] != 25 || e.live[2] != 24 {
			t.Fatal("后继Rate未只影响新生/旧目录", e.parameters.rate, e.live)
		}
		tx, err := f.process.Begin()
		if err != nil {
			t.Fatal(err)
		}
		coldKey := PRE2ModelKey{f.key.DocID, 2, 1}
		if err = f.system.CloneInstance(coldKey, 1, tx); err != nil {
			t.Fatal(err)
		}
		tx.Commit()
		cold := f.system.emitters[f.system.models[coldKey].emitters[0]]
		if cold.parameters.rate != 7 || cold.modelTrackCache[4] != 0 || len(cold.live) != 0 {
			t.Fatal("冷clone未保prototype静态Rate/冷hint", cold.parameters.rate, cold.modelTrackCache)
		}
		if err = f.system.RetireInstance(f.key); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 10 && f.system.ModelReferences(f.key) != 0; i++ {
			if err = f.system.Step(.5); err != nil {
				t.Fatal(err)
			}
		}
		if f.system.ModelReferences(f.key) != 0 {
			t.Fatal("Rate退休未按Age/TTL养尾")
		}
		again, oldRows := r64SizeSnapshot(t, oldRoot)
		if old.Info() != again.Info() || !r63GravitySameEmitter(rows[1], oldRows[1]) {
			t.Fatal("暖态/退休写回旧根；flight由B实际packet承证")
		}
		g := r66RateNew(t, r66RateSourceInput{rate: "EmissionRate 3 { DontInterp, 0:0, 800:5, 400:2147483648, }"}, 1)
		next := r16PRE2Candidate(t, g.system, r16Stamp(1))
		in := r13Publish(1, .5)
		in.Time.FrameMS = 900
		if err = next.PublishParams(g.key, in); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("未触发真实unsigned目标的后置预算失败", err)
		}
		failed := next.emitters[next.models[g.key].emitters[0]]
		if next.models[g.key].published || !next.models[g.key].nodeDomainBound || !next.models[g.key].visibilityDomainBound || failed.modelTrackCache[4] != 2 {
			t.Fatal("Rate半候选边界不同", failed.modelTrackCache)
		}
		before := next.digest(next.stamp, []uint64{1, 2})
		failed.modelTrackCache[4] = 0
		if next.digest(next.stamp, []uint64{1, 2}) == before || g.emitter(t).modelTrackCache[4] != 0 {
			t.Fatal("published=false漏有效Rate hint或污染旧根")
		}
	})
}

// 相同公开CRT顺序产生两个独立原型/clone，真实三次发布共用一个PRE2根。
func r66RatePair(t testing.TB) [2]*r63GravityFixture {
	t.Helper()
	system, process := r13System(t), r13Process(t, 1)
	var pair [2]*r63GravityFixture
	for i := 0; i < 2; i++ {
		rate := r66RateFourKeys
		if i == 1 {
			rate = strings.Replace(rate, "Hermite,", "Hermite, GlobalSeqId 1,", 1)
		}
		raw := r66RateSource(t, r66RateSourceInput{rate: rate, mixed: i == 1, modelSpace: i == 0})
		opt := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
		d, err := CompilePRE2Game(raw, opt)
		if err != nil {
			t.Fatal(err)
		}
		key := PRE2ModelKey{"r16", uint64(101 + i), 1}
		tx, err := process.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if err = system.RegisterPrototype(PRE2PrototypeID(i+1), d, tx); err != nil {
			t.Fatal(err)
		}
		if err = system.CloneInstance(key, PRE2PrototypeID(i+1), tx); err != nil {
			t.Fatal(err)
		}
		if tx.Draws() != 4 {
			t.Fatal("Rate原型/clone改变CRT四词", tx.Draws())
		}
		tx.Commit()
		f := &r63GravityFixture{system: system, definition: d, key: key, node: ClassicNodeLegacy, visibility: PRE2VisibilityLegacy, process: process}
		if i == 1 {
			q, e := QuoteRibbonCompile(raw, opt, 1<<30)
			if e != nil {
				t.Fatal(e)
			}
			rd, e := CompileRibbonGame(raw, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
			if e != nil {
				t.Fatal(e)
			}
			f.ribbon, e = NewRibbonModel(rd, RibbonModelCreateInput{Key: RibbonModelKey{key.DocID, key.ModelInstanceID, key.Generation}, Budget: r16Budget()})
			if e != nil {
				t.Fatal(e)
			}
			f.node, f.visibility = ClassicNodeGameArithmetic, PRE2VisibilityGame
		}
		pair[i] = f
		if f.emitter(t).random.value != []uint32{0x18be6784, 0x2cd672ae}[i] {
			t.Fatal("Rate真实clone种子不同", i)
		}
	}
	for _, frame := range []int32{0, 500, 1000} {
		r64SizeAdvance(t, pair, frame)
	}
	return pair
}

func TestR66PRE2ConstructRGB(t *testing.T) {
	t.Run("nine_sites_store_cvtt_low_byte", func(t *testing.T) {
		for _, c := range []struct {
			source float32
			want   byte
		}{
			{65536.0078125, 2}, {-65536.0078125, 254}, {.5, 127}, {1.5, 126}, {-.5, 129},
			{8421504, 128}, {-8421504, 128}, {8421505, 0}, {-8421505, 0}, {-8421506, 0},
			{math.MaxFloat32, 0}, {-math.MaxFloat32, 0}, {math.SmallestNonzeroFloat32, 0},
		} {
			colors := [3][3]float32{}
			for i := range colors {
				for channel := range colors[i] {
					colors[i][channel] = c.source
				}
			}
			raw := r66RateSource(t, r66RateSourceInput{colors: &colors})
			d, err := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
			if err != nil {
				t.Fatal("RGB合法finite全范围被旧signed门拒绝", c, err)
			}
			want := uint32(0xff000000) | uint32(c.want)*0x010101
			for _, stage := range d.PRE2Emitters()[0].Stages {
				if stage.Words[12] != want || stage.Words[13] != want || stage.Words[0] != 0 || stage.Words[1] != 0 || stage.Words[2] != 0 || stage.Words[3] != 0 {
					t.Fatal("九site未先F/CVTT/AL或错误夹取/加.5", c, stage.Words)
				}
			}
		}
	})
	t.Run("packed_gradients_alpha_and_source_boundaries", func(t *testing.T) {
		colors := [3][3]float32{{.5, 1.5, -.5}, {65536.0078125, -65536.0078125, 8421504}, {8421505, -8421505, math.MaxFloat32}}
		alphas := [3]byte{0x12, 0x34, 0x56}
		raw := r66RateSource(t, r66RateSourceInput{colors: &colors, alphas: &alphas})
		d, err := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		stages := d.PRE2Emitters()[0].Stages
		want := [2][6]uint32{{0x22, 0xffffff83, 0x80, 0xffffffff, 0x127f7e81, 0x3402fe80}, {0x22, 0xfffffffe, 0xffffff02, 0xffffff80, 0x3402fe80, 0x56000000}}
		for i, stage := range stages {
			w := stage.Words
			if [6]uint32{w[0], w[1], w[2], w[3], w[12], w[13]} != want[i] || w[9] != []uint32{0x3f800000, 0x3eaaaaab}[i] || w[10] != []uint32{0, 0x3f800000}[i] || w[11] != []uint32{0x3f800000, 0x40800000}[i] {
				t.Fatal("RGB通道/alpha/两段差错位或改写已闭duration", i, w)
			}
		}
		constant, err := CompilePRE2Game(r66RateSource(t, r66RateSourceInput{}), ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		for i, age := range []float32{.75, 1.5} {
			sample, e := SamplePRE2Stage(constant.PRE2Emitters()[0].Stages[i], age)
			if e != nil || sample.PackedARGB != 0xff020202 {
				t.Fatal("新构造颜色未沿既有两stage采样", i, sample, e)
			}
		}
		for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
			invalid := colors
			invalid[0][0] = bad
			if _, e := CompilePRE2Game(r66RateSource(t, r66RateSourceInput{colors: &invalid}), ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}); e == nil {
				t.Fatal("RGB raw非finite原源门被放宽")
			}
		}
	})
}
