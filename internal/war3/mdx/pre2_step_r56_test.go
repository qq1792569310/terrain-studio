package mdx

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// 复用R13合法MDL，仅替换本轮的有限源字段与普通mode0发射率。
func r56StepSystem(t testing.TB, life float32, squirt bool, rateTrack string) (*PRE2System, PRE2ModelKey, *PRE2Definition) {
	t.Helper()
	flags := ""
	if squirt {
		flags = "Squirt,"
	}
	source := strings.NewReplacer(
		"Interval {0,2000}", "Interval {0,10000}",
		"static Speed 2,", "static Speed 0,",
		"static Variation 0.25,", "static Variation 0,",
		"static Latitude 30,", "static Latitude 0,",
		"static Gravity 1,", "static Gravity 0,",
		"LifeSpan 2,", fmt.Sprintf("LifeSpan %.9g,", life),
		"static EmissionRate 8,", rateTrack,
		"static Width 4,", "static Width 0,",
		"static Length 6,", "static Length 0,",
		"Rows 2, Columns 2, Both,", "Rows 1, Columns 2, Head,",
		"Alpha {255,128,0}", "Alpha {255,255,255}",
		"ParticleScaling {1,2,0}", "ParticleScaling {1,1,1}",
		"LifeSpanUVAnim {0,3,2}", "LifeSpanUVAnim {0,0,1}",
		"DecayUVAnim {2,1,1}", "DecayUVAnim {1,1,1}",
	).Replace(string(r13PRE2Source(1, flags, "", nil)))
	d, err := CompilePRE2Game([]byte(source), ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R56正常源未到PRE2编译", err)
	}
	s := r13System(t)
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, s, d, key)
	return s, key, d
}

func r56StepEmitter(t testing.TB, s *PRE2System, key PRE2ModelKey) *pre2Emitter {
	t.Helper()
	m := s.getModel(key)
	if m == nil || len(m.emitters) != 1 || s.getEmitter(m.emitters[0]) == nil {
		t.Fatal("R56真实模型发射器目录缺失")
	}
	return s.getEmitter(m.emitters[0])
}

// 每次先按真实毫秒差全局推进，再进入公开参数发布；暂停seek跳过全局推进。
func r56StepPublish(t testing.TB, s *PRE2System, key PRE2ModelKey, frame, previous int32, first, paused bool) *PRE2System {
	t.Helper()
	next := r16PRE2Candidate(t, s, r16Stamp(s.stamp.SampleSerial+1))
	delta := PRE2PublishDelta(frame, previous, first, paused)
	if !first && !paused {
		if err := next.Step(delta); err != nil {
			t.Fatal("R56正常全局推进失败", err)
		}
	}
	in := r13Publish(1, delta)
	in.Time = ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: uint32(frame)}
	in.NodeDomain = ClassicNodeGameArithmetic
	in.VisibilityDomain = PRE2VisibilityGame
	in.VisibilityPreF = !first
	if err := next.PublishParams(key, in); err != nil {
		t.Fatal("R56正常公开发布失败", frame, err)
	}
	return next
}

func TestR56PRE2AgeBoundaryPublication(t *testing.T) {
	t.Run("ttl_rounded_equal", func(t *testing.T) {
		s, key, _ := r56StepSystem(t, math.Float32frombits(0x3e99999a), true, `EmissionRate 3 { DontInterp, 0: 0, 100: 0, 200: 4, }`)
		s = r56StepPublish(t, s, key, 0, 0, true, false)
		s = r56StepPublish(t, s, key, 100, 0, false, false)
		s = r56StepPublish(t, s, key, 200, 100, false, false)
		_, born := r55MotionSnapshot(t, s)
		if len(born.Live) != 1 || math.Float32bits(born.Live[0].Particle.Age) != 0x3dcccccd {
			t.Fatal("R56寿命用例未从真实零龄burst到达前态", born)
		}
		s = r56StepPublish(t, s, key, 400, 200, false, false)
		_, expired := r55MotionSnapshot(t, s)
		if len(expired.Live) != 0 || s.Cost().LiveParticles != 0 {
			t.Fatal("R56年龄落f32等于寿命时仍留粒子", expired)
		}
	})
	t.Run("stage_rounded_equal_atlas", func(t *testing.T) {
		s, key, d := r56StepSystem(t, math.Float32frombits(0x3f4ccccd), true, `EmissionRate 3 { DontInterp, 0: 0, 100: 0, 200: 2, }`)
		s = r56StepPublish(t, s, key, 0, 0, true, false)
		s = r56StepPublish(t, s, key, 100, 0, false, false)
		s = r56StepPublish(t, s, key, 200, 100, false, false)
		s = r56StepPublish(t, s, key, 400, 200, false, false)
		s = r56StepPublish(t, s, key, 500, 400, false, false)
		_, emitter := r55MotionSnapshot(t, s)
		if len(emitter.Live) != 1 {
			t.Fatal("R56分段用例未保唯一真实粒子", emitter)
		}
		p := emitter.Live[0].Particle
		definition := d.PRE2Emitters()[0]
		if math.Float32bits(p.Age) != 0x3ecccccd || definition.Stages[0].Words[11] != 0x3ecccccd || p.Stage != 0 {
			t.Fatal("R56等于分段末端时提前切段", p, definition.Stages[0].Words[11])
		}
		sample, err := SamplePRE2Stage(definition.Stages[p.Stage], p.Age)
		if err != nil || sample.HeadCell != 0 || sample.Scale != 1 || sample.PackedARGB != 0xffffffff {
			t.Fatal("R56真实stage未保左半atlas单元", err, sample)
		}
	})
}

func TestR56PRE2PendingSquirtPublication(t *testing.T) {
	t.Run("first_zero_delta_and_retired_gate", func(t *testing.T) {
		s, key, _ := r56StepSystem(t, 2, true, `EmissionRate 2 { DontInterp, 0: 1, 10000: 1, }`)
		s = r56StepPublish(t, s, key, 0, 0, true, false)
		_, first := r55MotionSnapshot(t, s)
		if first.RuntimeFlags&0x8a0 != 0xa0 || len(first.Live) != 0 {
			t.Fatal("R56首个零delta未到真实held请求", first)
		}
		s = r56StepPublish(t, s, key, 500, 0, false, false)
		frozen, pending := r55MotionSnapshot(t, s)
		oldInfo := frozen.Info()
		if pending.RuntimeFlags&0x8e0 != 0x8e0 || len(pending.Live) != 0 {
			t.Fatal("R56被80抑制时丢失20", pending)
		}
		warm, err := s.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		warmSnapshot, warmPending := r55MotionSnapshot(t, warm)
		if warmSnapshot.Info() != oldInfo || !reflect.DeepEqual(warmPending, pending) {
			t.Fatal("R56暖clone重置待补发请求")
		}
		next := r56StepPublish(t, warm, key, 1000, 500, false, false)
		_, born := r55MotionSnapshot(t, next)
		if born.RuntimeFlags&0x20 != 0 || len(born.Live) != 1 || math.Float32bits(born.Live[0].Particle.Age) != 0x3f000000 {
			t.Fatal("R56清80后未消费原请求真实补发", born)
		}
		unchanged, oldPending := r55MotionSnapshot(t, s)
		frozenAgain, err := frozen.Emitter(0)
		if err != nil || unchanged.Info() != oldInfo || !reflect.DeepEqual(oldPending, pending) || !reflect.DeepEqual(frozenAgain, pending) {
			t.Fatal("R56丢弃补发候选写回旧根或冻结正文", err)
		}

		retiring, retireKey, _ := r56StepSystem(t, 2, true, `EmissionRate 5 { DontInterp, 0: 0, 100: 0, 200: 1, 300: 0, 400: 1, }`)
		retiring = r56StepPublish(t, retiring, retireKey, 0, 0, true, false)
		retiring = r56StepPublish(t, retiring, retireKey, 100, 0, false, false)
		retiring = r56StepPublish(t, retiring, retireKey, 200, 100, false, false)
		retiring = r56StepPublish(t, retiring, retireKey, 300, 200, false, false)
		retiring = r56StepPublish(t, retiring, retireKey, 400, 300, false, true)
		if err = retiring.RetireInstance(retireKey); err != nil {
			t.Fatal(err)
		}
		if err = retiring.Step(.1); err != nil {
			t.Fatal(err)
		}
		if err = retiring.Step(.1); err != nil {
			t.Fatal(err)
		}
		_, tail := r55MotionSnapshot(t, retiring)
		if !tail.Retired || tail.RuntimeFlags&0x120 != 0x120 || len(tail.Live) != 1 {
			t.Fatal("R56退休100未保请求或错误补生", tail)
		}
		for i := 0; i < 4; i++ {
			if err = retiring.Step(.5); err != nil {
				t.Fatal(err)
			}
		}
		if retiring.ModelReferences(retireKey) != 0 || retiring.Cost().LiveParticles != 0 {
			t.Fatal("R56退休pending阻止真实寿命释放")
		}
	})
}

func TestR56PRE2ContinuousBirthArithmetic(t *testing.T) {
	t.Run("stored_rounding_birth", func(t *testing.T) {
		s, key, _ := r56StepSystem(t, math.Float32frombits(0x3b83126f), false, `EmissionRate 3 { DontInterp, 0: 0, 1: 0, 2: 999.9999389648438, }`)
		s = r56StepPublish(t, s, key, 0, 0, true, false)
		s = r56StepPublish(t, s, key, 1, 0, false, false)
		s = r56StepPublish(t, s, key, 2, 1, false, false)
		e := r56StepEmitter(t, s, key)
		_, emitter := r55MotionSnapshot(t, s)
		if math.Float32bits(e.parameters.rate) != 0x4479ffff || math.Float32bits(PRE2PublishDelta(2, 1, false, false)) != 0x3a83126f || math.Float32bits(e.accumulator) != 0 || len(emitter.Live) != 1 {
			t.Fatal("R56连续路径没有先存f32再转换出生数", e.parameters.rate, e.accumulator, emitter)
		}
		if age := emitter.Live[0].Particle.Age; age < math.Float32frombits(0x3a83126f) || age >= math.Float32frombits(0x3b83126f) {
			t.Fatal("R56连续首粒未真实存活", age)
		}
	})
	t.Run("actual_spawned_remainder", func(t *testing.T) {
		s, key, _ := r56StepSystem(t, .25, false, `EmissionRate 3 { DontInterp, 0: 0, 500: 0, 1000: 4, }`)
		s = r56StepPublish(t, s, key, 0, 0, true, false)
		s = r56StepPublish(t, s, key, 500, 0, false, false)
		s = r56StepPublish(t, s, key, 1000, 500, false, false)
		e := r56StepEmitter(t, s, key)
		_, emitter := r55MotionSnapshot(t, s)
		if math.Float32bits(e.accumulator) != 0x3f800000 || len(emitter.Live) != 0 {
			t.Fatal("R56一槽池未按实际k1扣余值或出生TTL顺序错误", e.accumulator, emitter)
		}
	})
	t.Run("signed64_low32_and_inf_continuation", func(t *testing.T) {
		// 事前字面表覆盖实际返回低32；不由产品转换结果生成期望。
		for _, c := range [][2]uint32{
			{0x00000000, 0}, {0x80000000, 0}, {0x3f7fffff, 0},
			{0x3fc00000, 1}, {0xbfc00000, 0xffffffff},
			{0x4f000001, 0x80000100}, {0xcf000001, 0x7fffff00},
			{0x4f800001, 0x00000200}, {0xcf800001, 0xfffffe00},
			{0x5effffff, 0}, {0x5f000000, 0}, {0xdf000000, 0}, {0xdf000001, 0},
			{0x7f800000, 0}, {0xff800000, 0}, {0x7fc12345, 0},
		} {
			if got := p2ftouiLow32(math.Float32frombits(c[0])); got != c[1] {
				t.Fatalf("R56原低32返回不同：输入%08x，实际%08x，期望%08x", c[0], got, c[1])
			}
		}
		s, key, _ := r56StepSystem(t, math.Float32frombits(0x00800000), false, `EmissionRate 4 { DontInterp, 0: 0, 500: 0, 1000: 8.507059173023462e37, 5500: 0, }`)
		s = r56StepPublish(t, s, key, 0, 0, true, false)
		s = r56StepPublish(t, s, key, 500, 0, false, false)
		beforeRandom := r56StepEmitter(t, s, key).random
		for i, want := range [...]uint32{0x7e000000, 0x7e800000, 0x7ec00000, 0x7f000000, 0x7f200000, 0x7f400000, 0x7f600000} {
			frame := int32(1000 + i*500)
			s = r56StepPublish(t, s, key, frame, frame-500, false, false)
			e := r56StepEmitter(t, s, key)
			_, emitter := r55MotionSnapshot(t, s)
			if math.Float32bits(e.parameters.rate) != 0x7e800000 || math.Float32bits(e.accumulator) != want || e.random != beforeRandom || len(emitter.Live) != 0 {
				t.Fatal("R56有限大acc低32非零、错误出生或累积位型不同", i+1, e.accumulator, e.random, emitter)
			}
		}
		frozen, oldEmitter := r55MotionSnapshot(t, s)
		oldInfo := frozen.Info()
		warm, err := s.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		next := r56StepPublish(t, warm, key, 4500, 4000, false, false)
		e := r56StepEmitter(t, next, key)
		if math.Float32bits(e.accumulator) != 0x7f800000 || e.random != beforeRandom || len(e.live) != 0 {
			t.Fatal("R56有限源第8步未产生可继续的Inf或错误出生", e.accumulator, e.random)
		}
		unchanged, oldAgain := r55MotionSnapshot(t, s)
		frozenAgain, err := frozen.Emitter(0)
		if err != nil || math.Float32bits(r56StepEmitter(t, s, key).accumulator) != 0x7f600000 || unchanged.Info() != oldInfo || !reflect.DeepEqual(oldAgain, oldEmitter) || !reflect.DeepEqual(frozenAgain, oldEmitter) {
			t.Fatal("R56溢出候选污染旧根或冻结正文", err)
		}
		s, err = next.WarmClone()
		if err != nil || math.Float32bits(r56StepEmitter(t, s, key).accumulator) != 0x7f800000 {
			t.Fatal("R56暖clone未保Inf历史", err)
		}
		for _, frame := range [...]int32{5000, 5500} {
			s = r56StepPublish(t, s, key, frame, frame-500, false, false)
			e = r56StepEmitter(t, s, key)
			_, emitter := r55MotionSnapshot(t, s)
			if math.Float32bits(e.accumulator) != 0x7f800000 || e.random != beforeRandom || len(emitter.Live) != 0 || frame == 5500 && e.parameters.rate != 0 {
				t.Fatal("R56 Inf后续或rate回0时中断、清历史或错误出生", frame, e.accumulator, e.random, emitter)
			}
		}
		if err = s.RetireInstance(key); err != nil {
			t.Fatal(err)
		}
		if err = s.Step(.5); err != nil || s.ModelReferences(key) != 0 || s.Cost().LiveParticles != 0 {
			t.Fatal("R56 Inf历史阻止空尾正常退休", err)
		}
	})
}
