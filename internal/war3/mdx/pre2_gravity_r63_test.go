package mdx

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// 只构造合法源；数值want来自R63事前表，不调用采样或运动核生成。
func r63GravitySource(t testing.TB, gravity, rate, sequences, globals string, mixed bool) []byte {
	t.Helper()
	if gravity == "" {
		gravity = "static Gravity 9,"
	}
	if rate == "" {
		rate = "static EmissionRate 0,"
	}
	source := strings.NewReplacer(
		"static Speed 2,", "static Speed 0,",
		"static Variation 0.25,", "static Variation 0,",
		"static Latitude 30,", "static Latitude 0,",
		"static Gravity 1,", gravity,
		"static EmissionRate 8,", rate,
		"LifeSpan 2,", "LifeSpan 4,",
		"static Width 4,", "static Width 0,",
		"static Length 6,", "static Length 0,",
	).Replace(string(r13PRE2Source(1, "ModelSpace,", "", nil)))
	if sequences != "" {
		source = strings.Replace(source, `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, sequences, 1)
	}
	if globals != "" {
		source = strings.Replace(source, "GlobalSequences 1 { Duration 1000, }", globals, 1)
	}
	if mixed {
		source = strings.Replace(source, "PivotPoints 1 {{0,0,0},}",
			`Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, static Alpha 0, } } }
RibbonEmitter "r63" { ObjectId 1, static HeightAbove 0, static HeightBelow 0, static Alpha 0, static Color {1,1,1}, LifeSpan 1, TextureSlot 0, EmissionRate 0, Rows 1, Columns 1, MaterialID 0, Gravity 0, }
PivotPoints 2 { {0,0,0}, {0,0,0}, }`, 1)
	}
	wire, err := CompileMDL([]byte(source))
	if err != nil {
		t.Fatal("R63合法MDL未到wire", err)
	}
	raw := append([]byte(nil), wire.Binary...)
	// wire固定属性与KP2G并存；显式静态9用于区分空窗默认0和nil不写。
	for off := 4; off+8 <= len(raw); {
		n := int(binary.LittleEndian.Uint32(raw[off+4:]))
		if n < 0 || off+8+n > len(raw) {
			t.Fatal("R63源chunk边界无效")
		}
		if string(raw[off:off+4]) == "PRE2" {
			record := off + 8
			base := record + 4 + int(binary.LittleEndian.Uint32(raw[record+4:]))
			binary.LittleEndian.PutUint32(raw[base+12:], 0x41100000)
			return raw
		}
		off += 8 + n
	}
	t.Fatal("R63源缺PRE2")
	return nil
}

type r63GravityFixture struct {
	system     *PRE2System
	definition *PRE2Definition
	ribbon     *RibbonModelState
	key        PRE2ModelKey
	node       ClassicNodeDomain
	visibility PRE2VisibilityDomain
	serial     uint64
	lastNode   *ModelNodePublication
	process    *kkwerand.Process
}

func r63GravityNew(t testing.TB, raw []byte, mixed, game bool, node ClassicNodeDomain, visibility PRE2VisibilityDomain) *r63GravityFixture {
	t.Helper()
	opt := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	compile := CompilePRE2
	if game {
		compile = CompilePRE2Game
	}
	d, err := compile(raw, opt)
	if err != nil {
		t.Fatal("R63合法wire未到PRE2", err)
	}
	f := &r63GravityFixture{system: r13System(t), definition: d, key: PRE2ModelKey{"r16", 1, 1}, node: node, visibility: visibility}
	f.process = r13Construct(t, f.system, d, f.key)
	if mixed {
		q, e := QuoteRibbonCompile(raw, opt, 1<<30)
		if e != nil {
			t.Fatal(e)
		}
		rd, e := CompileRibbonGame(raw, opt, RibbonCompileBudget{q.WorkStepsUpper})
		if e != nil {
			t.Fatal("R63合法mixed未到Ribbon", e)
		}
		f.ribbon = r16New(t, rd)
	}
	return f
}

type r63GravityEvent struct {
	time      ClassicTime
	preF      bool
	delta     float32
	playback  *ModelPlaybackInput
	increment int32
	step      bool
}

// mixed只从真实candidate产生token和preF；两个系统按同一事件stamp接线。
func (f *r63GravityFixture) publish(t testing.TB, e r63GravityEvent) {
	t.Helper()
	f.serial++
	stamp := r16Stamp(f.serial)
	next := r16PRE2Candidate(t, f.system, stamp)
	if e.step {
		if err := next.Step(e.delta); err != nil {
			t.Fatal("R63原全局Step失败", err)
		}
	}
	world := [16]float32{0: 1, 5: 1, 10: 1, 15: 1}
	if f.ribbon == nil {
		if err := next.PublishParams(f.key, PRE2PublishInput{Time: e.time, VisibilityPreF: e.preF, NodeDomain: f.node, VisibilityDomain: f.visibility, ModelWorld: world, Deltas: []PRE2EmitterDelta{{Seconds: e.delta}}}); err != nil {
			t.Fatal("R63真实plain发布失败", err)
		}
	} else {
		c := r16Candidate(t, f.ribbon, f.serial, 1)
		if e.playback != nil {
			if err := c.SetPlayback(*e.playback); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &e.increment}); err != nil {
			t.Fatal(err)
		}
		if err := c.Publish(ModelPoseInput{NodeDomain: f.node, VisibilityDomain: f.visibility, InstanceWorld: world}, ModelPublishHooks{
			ReadRibbonTick: func() (uint32, error) { return uint32(e.time.FrameMS), nil },
			PublishPRE2Node: func(n *ModelNodePublication) error {
				if n.sequence != e.time.Sequence || n.frame != e.time.FrameMS || (n.flags&1 != 0) != e.preF {
					t.Fatal("R63真实opaque时刻或preF不同", n.sequence, n.frame, n.flags, e)
				}
				f.lastNode = n
				return next.PublishModelNode(f.key, n)
			},
		}); err != nil {
			t.Fatal("R63真实opaque发布失败", err)
		}
		var err error
		f.ribbon, _, err = c.Freeze()
		if err != nil {
			t.Fatal(err)
		}
	}
	f.system = next
}

func (f *r63GravityFixture) emitter(t testing.TB) *pre2Emitter {
	t.Helper()
	m := f.system.getModel(f.key)
	if m == nil || len(m.emitters) != 1 || f.system.getEmitter(m.emitters[0]) == nil {
		t.Fatal("R63模型与emitter实际目录缺失")
	}
	return f.system.getEmitter(m.emitters[0])
}

func r63GravityTrack(frames []int32, values []float32, mode uint32) *classicTrack {
	t := &classicTrack{global: -1, interpolation: mode, dimensions: 1, compiledCount: len(frames), windows: []TrackWindow{{Count: len(frames)}}}
	for i, frame := range frames {
		t.keys = append(t.keys, TrackKey{Frame: frame, Value: [4]float32{values[i]}})
	}
	return t
}

func r63GravityCheck(t testing.TB, d *PRE2Definition, track *classicTrack, time ClassicTime, preF bool, hint *int, word uint32, write bool) {
	t.Helper()
	v, w := d.sampleParameter(track, time, preF, hint)
	if w != write || w && math.Float32bits(v) != word {
		t.Fatal("R63事前caller值/write不同", math.Float32bits(v), w, word, write)
	}
}

func TestR63PRE2GravitySampling(t *testing.T) {
	t.Run("caller_default_and_pref_write", func(t *testing.T) {
		d := &PRE2Definition{sequences: []ClassicSequenceInfo{{Start: 0, End: 10}}}
		for _, preF := range []bool{false, true} {
			for _, track := range []*classicTrack{nil, {global: -1}} {
				hint := 77
				r63GravityCheck(t, d, track, ClassicTime{Sequence: 0}, preF, &hint, 0, false)
				if hint != 77 {
					t.Fatal("nil/compiled0写hint")
				}
			}
			empty := r63GravityTrack([]int32{20}, []float32{5}, 0)
			empty.windows[0] = TrackWindow{}
			hint := 77
			r63GravityCheck(t, d, empty, ClassicTime{Sequence: 0}, preF, &hint, 0, !preF)
			if hint != 77 {
				t.Fatal("空窗seed了hint")
			}
			single := r63GravityTrack([]int32{0, 5}, []float32{2, math.Float32frombits(0x80000000)}, 0)
			single.windows[0] = TrackWindow{First: 1, Count: 1}
			hint = 0
			r63GravityCheck(t, d, single, ClassicTime{Sequence: 0, FrameMS: 5}, preF, &hint, 0x80000000, !preF)
			if hint != 1 {
				t.Fatal("单键no-write漏接left", hint)
			}
		}
		for _, mixed := range []bool{false, true} {
			for _, gravity := range []string{"", "Gravity 0 { DontInterp, }", "Gravity 1 { DontInterp, 3000:5, }", "Gravity 1 { DontInterp, 5:-0.0, }"} {
				f := r63GravityNew(t, r63GravitySource(t, gravity, "", "", "", mixed), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
				frame := int32(5)
				f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, playback: &ModelPlaybackInput{FrameMS: &frame}})
				want := uint32(0)
				if gravity == "" || strings.Contains(gravity, "Gravity 0") {
					want = 0x41100000
				} else if strings.Contains(gravity, "-0.0") {
					want = 0x80000000
				}
				if math.Float32bits(f.emitter(t).parameters.gravity) != want {
					t.Fatal("公开caller构造/空窗/单键不符", mixed, gravity, f.emitter(t).parameters.gravity)
				}
				f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: true})
				if math.Float32bits(f.emitter(t).parameters.gravity) != want {
					t.Fatal("真实F1未保前值", mixed, gravity)
				}
			}
		}
		noSEQ := r63GravityNew(t, r63GravitySource(t, "Gravity 1 { DontInterp, 0:5, }", "", "Sequences 0 { }", "", false), false, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
		noSEQ.publish(t, r63GravityEvent{time: ClassicTime{Sequence: -1}})
		if noSEQ.emitter(t).parameters.gravity != 9 || noSEQ.emitter(t).modelTrackCache[3] != 0 {
			t.Fatal("没有编译SEQS仍执行Gravity setter")
		}
	})
	t.Run("four_modes_ratio_and_zero_den", func(t *testing.T) {
		d := &PRE2Definition{sequences: []ClassicSequenceInfo{{Start: 0, End: 2000}}}
		for mode, want := range []uint32{0x41000000, 0x41000000, 0x41000000, 0x40000000} {
			track := r63GravityTrack([]int32{0, 2000}, []float32{8, 8}, uint32(mode))
			hint := 0
			r63GravityCheck(t, d, track, ClassicTime{Sequence: 0, FrameMS: 1000}, false, &hint, want, true)
			r63GravityCheck(t, d, track, ClassicTime{Sequence: 0, FrameMS: 2000}, true, &hint, 0x41000000, true)
		}
		d.sequences[0].End = 16777217
		track := r63GravityTrack([]int32{0, 16777217}, []float32{0, 2}, 1)
		hint := 0
		r63GravityCheck(t, d, track, ClassicTime{Sequence: 0, FrameMS: 16777216}, false, &hint, 0x40000000, true)
		// signed32极值只隔离原减法/补跨度，不冒公开raw序列准入。
		d.sequences[0] = ClassicSequenceInfo{Start: math.MinInt32, End: math.MaxInt32}
		track = r63GravityTrack([]int32{math.MinInt32, math.MaxInt32}, []float32{0, 1}, 1)
		r63GravityCheck(t, d, track, ClassicTime{Sequence: 0}, false, &hint, 0x4e800000, true)
	})
	t.Run("local_history_reset_fallback_and_compat", func(t *testing.T) {
		d := &PRE2Definition{sequences: []ClassicSequenceInfo{{Start: 0, End: 10}}}
		track := r63GravityTrack([]int32{0, 8, 4}, []float32{2, 4, 6}, 0)
		hint := 0
		for i, frame := range []int32{6, 9, 6, 6} {
			r63GravityCheck(t, d, track, ClassicTime{Sequence: 0, FrameMS: frame}, i == 1 || i == 2, &hint, []uint32{0x40000000, 0x40c00000, 0x40c00000, 0x40000000}[i], true)
			if hint != []int{0, 2, 2, 0}[i] {
				t.Fatal("local续态或F0重选不同", i, hint)
			}
		}
		track = r63GravityTrack([]int32{2, 8}, []float32{2, 8}, 1)
		r63GravityCheck(t, d, track, ClassicTime{Sequence: 0}, false, &hint, 0x41300000, true)
		if hint != 1 {
			t.Fatal("before-first未保fallback left")
		}
		d.sequences = append(d.sequences, ClassicSequenceInfo{Start: 20, End: 30})
		track = r63GravityTrack([]int32{0, 2, 20, 22}, []float32{0, 2, 4, 8}, 1)
		track.windows = []TrackWindow{{Count: 2}, {First: 2, Count: 2}}
		hint = 0
		r63GravityCheck(t, d, track, ClassicTime{Sequence: 1, FrameMS: 21}, true, &hint, 0x40c00000, true)
		if hint != 2 {
			t.Fatal("跨窗冷F1兼容seed不同")
		}
		for _, mixed := range []bool{false, true} {
			raw := r63GravitySource(t, "Gravity 3 { DontInterp, 0:2, 8:4, 4:6, }", "", `Sequences 1 { Anim "Stand" { Interval {0,10}, } }`, "", mixed)
			f := r63GravityNew(t, raw, mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			for i, frame := range []int32{6, 9, 6, 6} {
				e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: i == 1 || i == 2}
				if i == 0 || i == 3 {
					e.playback = &ModelPlaybackInput{FrameMS: &frame}
				} else {
					e.increment = []int32{0, 3, -3, 0}[i]
				}
				f.publish(t, e)
				if f.emitter(t).parameters.gravity != []float32{2, 6, 6, 2}[i] || f.emitter(t).modelTrackCache[3] != []int{0, 2, 2, 0}[i] {
					t.Fatal("真实local事件续态不同", mixed, i)
				}
			}
		}
	})
	t.Run("global_actual_slot_and_history", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			raw := r63GravitySource(t, "Gravity 2 { Linear, GlobalSeqId 1, 0:0, 8:8, }", "", "", "GlobalSequences 2 { Duration 10, Duration 14, }", mixed)
			f := r63GravityNew(t, raw, mixed, true, ClassicNodeGameArithmetic, PRE2VisibilityGame)
			global := uint32(0xfffffff8)
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 8, GlobalElapsedMS: 4}, playback: &ModelPlaybackInput{GlobalElapsedMS: &global}, increment: 8})
			if f.emitter(t).parameters.gravity != 4 {
				t.Fatal("错误借Preview或global slot0", mixed, f.emitter(t).parameters.gravity)
			}
			if mixed && (f.ribbon.controller.globals[0] != 6 || f.ribbon.controller.globals[1] != 4 || f.ribbon.controller.previewGlobal != 0) {
				t.Fatal("真实global回绕前提不符", f.ribbon.controller)
			}
			raw = r63GravitySource(t, "Gravity 3 { DontInterp, GlobalSeqId 0, 0:2, 8:4, 4:6, }", "", "", "GlobalSequences 1 { Duration 10, }", mixed)
			f = r63GravityNew(t, raw, mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			global = 6
			for i, frame := range []int32{0, 3, 0, 0} {
				e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: []uint32{6, 9, 6, 6}[i]}, preF: i == 1 || i == 2}
				if i == 0 {
					e.playback = &ModelPlaybackInput{GlobalElapsedMS: &global}
				} else if i == 3 {
					e.playback = &ModelPlaybackInput{FrameMS: &frame}
				} else {
					e.increment = []int32{0, 3, -3, 0}[i]
				}
				f.publish(t, e)
				if f.emitter(t).parameters.gravity != []float32{2, 6, 6, 6}[i] {
					t.Fatal("global错误受F0重置", mixed, i)
				}
			}
		}
		d := &PRE2Definition{globals: []uint32{14}}
		track := r63GravityTrack([]int32{0, 8}, []float32{0, 8}, 1)
		track.global = 0
		hint := 0
		r63GravityCheck(t, d, track, ClassicTime{Sequence: -1, GlobalElapsedMS: 11}, true, &hint, 0x40800000, true)
	})
	t.Run("source_finite_and_generated_ieee", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, c := range r63GravityIEEECases() {
				f := r63GravityNew(t, r63GravitySource(t, c.track, "", c.sequence, "", mixed), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
				frame := int32(1000)
				f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, playback: &ModelPlaybackInput{FrameMS: &frame}})
				r63GravityIEEE(t, f.emitter(t).parameters.gravity, c.gravity, c.nan)
			}
		}
		raw := r63GravitySource(t, "", "", "", "", false)
		for off := 4; off+8 <= len(raw); off += 8 + int(binary.LittleEndian.Uint32(raw[off+4:])) {
			if string(raw[off:off+4]) == "PRE2" {
				record := off + 8
				base := record + 4 + int(binary.LittleEndian.Uint32(raw[record+4:]))
				for _, property := range []int{0, 12} {
					bad := append([]byte(nil), raw...)
					binary.LittleEndian.PutUint32(bad[base+property:], 0x7f800000)
					if _, err := CompilePRE2Game(bad, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}); err == nil {
						t.Fatal("放宽了raw Speed/Gravity非finite源门", property)
					}
				}
				break
			}
		}
	})
	t.Run("entry_domains_remain_independent", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			raw := r63GravitySource(t, "Gravity 2 { Hermite, 0:8, InTan 0, OutTan 0, 2000:8, InTan 0, OutTan 0, }", "", "", "", mixed)
			var physical ClassicDefinitionKey
			for _, game := range []bool{false, true} {
				for _, node := range []ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
					for _, visibility := range []PRE2VisibilityDomain{PRE2VisibilityLegacy, PRE2VisibilityGame} {
						f := r63GravityNew(t, raw, mixed, game, node, visibility)
						if physical != (ClassicDefinitionKey{}) && f.definition.Info().Key != physical {
							t.Fatal("公共Gravity错误拆物理定义")
						}
						physical = f.definition.Info().Key
						frame := int32(1000)
						f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, playback: &ModelPlaybackInput{FrameMS: &frame}})
						if f.emitter(t).parameters.gravity != 8 {
							t.Fatal("Gravity暗借源/节点/PV域选旧算法", mixed, game, node, visibility)
						}
					}
				}
			}
		}
	})
}

type r63GravityIEEECase struct {
	track, sequence string
	gravity, z, vz  uint32
	nan             bool
}

func r63GravityIEEECases() []r63GravityIEEECase {
	m := "340282346638528859811704183484516925440"
	track := func(v, rightInTan string, a, b int) string {
		return fmt.Sprintf("Gravity 2 { Hermite, %d:%s, InTan %s, OutTan %s, %d:%s, InTan %s, OutTan %s, }", a, v, v, v, b, v, rightInTan, v)
	}
	// 中点两端值已达有限上限，符号相反的两切线同向贡献并使其溢出。
	return []r63GravityIEEECase{
		{track(m, "-"+m, 0, 2000), "", 0x7f800000, 0xff800000, 0xff800000, false},
		{track("-"+m, m, 0, 2000), "", 0xff800000, 0x7f800000, 0x7f800000, false},
		{track(m, m, 3000, 3500), `Sequences 1 { Anim "Stand" { Interval {0,4000}, } }`, 0, 0, 0, true},
	}
}

func r63GravityIEEE(t testing.TB, got float32, word uint32, nan bool) {
	t.Helper()
	if nan {
		if !math.IsNaN(float64(got)) {
			t.Fatal("应保内生NaN类别", got)
		}
	} else if math.Float32bits(got) != word {
		t.Fatal("事前IEEE位型不同", math.Float32bits(got), word)
	}
}

// NaN只按已证类别断言数值；不可变旧正文则逐word核对，不能用float相等丢掉NaN自反边界。
func r63GravitySameEmitter(a, b PRE2EmitterSnapshot) bool {
	if len(a.Live) != len(b.Live) {
		return false
	}
	for i, particle := range a.Live {
		if particle.PoolSlot != b.Live[i].PoolSlot || r55MotionWords(particle.Particle) != r55MotionWords(b.Live[i].Particle) {
			return false
		}
	}
	a.Live, b.Live = nil, nil
	return reflect.DeepEqual(a, b)
}

func r63GravityBirth(t testing.TB, mixed bool, c r63GravityIEEECase) *r63GravityFixture {
	t.Helper()
	if c.track == "" {
		c.track = "Gravity 2 { Hermite, 0:8, InTan 0, OutTan 0, 2000:8, InTan 0, OutTan 0, }"
		c.gravity, c.z, c.vz = 0x41000000, 0xbf800000, 0xc0800000
	}
	rate := "EmissionRate 3 { DontInterp, 0:0, 500:0, 1000:2, }"
	f := r63GravityNew(t, r63GravitySource(t, c.track, rate, c.sequence, "", mixed), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
	for i, frame := range []int32{0, 500, 1000} {
		e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: i > 0, increment: 500, delta: .5, step: i > 0}
		if i == 0 {
			e.increment, e.delta = 0, 0
		}
		f.publish(t, e)
		p := f.emitter(t)
		if i < 2 && len(p.live) != 0 || i == 0 && (p.flags&0x80 == 0 || p.flags&0x800 != 0) || i == 1 && p.flags&0x800 == 0 {
			t.Fatal("未经过真实Held/Active预热", mixed, i, p.flags, len(p.live))
		}
	}
	e := f.emitter(t)
	// 第十六批容量合同按实际9槽分配；出生槽及原数值预期保持。
	if len(e.live) != 1 || len(e.particles) != 9 || cap(e.particles) != 9 || e.live[0] != 8 {
		t.Fatal("真实rate2/dt.5未生唯一slot8", mixed, len(e.live), len(e.particles), cap(e.particles), e.live)
	}
	p := e.particles[e.live[0]]
	if p.Stage != 0 || !p2finite(p.Age) || p.Age < .5 || p.Age >= 1 {
		t.Fatal("随机初龄/原stage不符", p)
	}
	r63GravityIEEE(t, e.parameters.gravity, c.gravity, c.nan)
	r63GravityIEEE(t, p.Position[2], c.z, c.nan)
	r63GravityIEEE(t, p.Velocity[2], c.vz, c.nan)
	return f
}

func TestR63PRE2GravityLifecycleAndIdentity(t *testing.T) {
	for _, child := range []struct {
		name  string
		mixed bool
	}{{"plain_finite_and_ieee_live", false}, {"mixed_finite_and_ieee_live", true}} {
		t.Run(child.name, func(t *testing.T) {
			for _, c := range append([]r63GravityIEEECase{{}}, r63GravityIEEECases()...) {
				f := r63GravityBirth(t, child.mixed, c)
				before, frozen := r55MotionSnapshot(t, f.system)
				warm, err := f.system.WarmClone()
				if err != nil {
					t.Fatal(err)
				}
				if err = warm.Step(.5); err != nil {
					t.Fatal(err)
				}
				_, skipped := r55MotionSnapshot(t, warm)
				if len(skipped.Live) != 1 || r55MotionWords(skipped.Live[0].Particle) != r55MotionWords(frozen.Live[0].Particle) {
					t.Fatal("40清门错误重积分")
				}
				if err = warm.Step(.5); err != nil {
					t.Fatal(err)
				}
				_, next := r55MotionSnapshot(t, warm)
				z, vz := c.z, c.vz
				if c.track == "" {
					z, vz = 0xc0800000, 0xc1000000
				}
				if len(next.Live) != 1 {
					t.Fatal("原live被Gravity类别删除")
				}
				r63GravityIEEE(t, next.Live[0].Particle.Position[2], z, c.nan)
				r63GravityIEEE(t, next.Live[0].Particle.Velocity[2], vz, c.nan)
				if err = warm.RetireInstance(f.key); err != nil {
					t.Fatal(err)
				}
				if err = warm.Step(.5); err != nil {
					t.Fatal(err)
				}
				_, retired := r55MotionSnapshot(t, warm)
				if !retired.Retired || len(retired.Live) != 1 {
					t.Fatal("退休tail未沿原目录续态")
				}
				if c.track == "" {
					z, vz = 0xc1100000, 0xc1400000
				}
				r63GravityIEEE(t, retired.Live[0].Particle.Position[2], z, c.nan)
				r63GravityIEEE(t, retired.Live[0].Particle.Velocity[2], vz, c.nan)
				again, unchanged := r55MotionSnapshot(t, f.system)
				old, e := before.Emitter(0)
				if e != nil || again.Info() != before.Info() || !r63GravitySameEmitter(old, frozen) || !r63GravitySameEmitter(unchanged, frozen) {
					t.Fatal("新候选污染旧根/冻结snapshot")
				}
				for i := 0; i < 8 && warm.ModelReferences(f.key) != 0; i++ {
					if err = warm.Step(.5); err != nil {
						t.Fatal(err)
					}
				}
				if warm.ModelReferences(f.key) != 0 {
					t.Fatal("Gravity IEEE阻止了原TTL回收")
				}
			}
		})
	}
	t.Run("warm_clone_cold_instance_and_continuation", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			raw := r63GravitySource(t, "Gravity 3 { DontInterp, 0:2, 8:4, 4:6, }", "", `Sequences 1 { Anim "Stand" { Interval {0,10}, } }`, "", mixed)
			f := r63GravityNew(t, raw, mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			frame := int32(9)
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, playback: &ModelPlaybackInput{FrameMS: &frame}})
			warm, err := f.system.WarmClone()
			if err != nil {
				t.Fatal(err)
			}
			beforeRandom := f.emitter(t).random
			f.system = warm
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 6}, preF: true, increment: -3})
			if f.emitter(t).parameters.gravity != 6 || f.emitter(t).modelTrackCache[3] != 2 || f.emitter(t).random != beforeRandom {
				t.Fatal("warm续态丢left/F或重复抽数")
			}
			tx, _ := f.process.Begin()
			coldKey := PRE2ModelKey{"cold", 2, 1}
			if err = f.system.CloneInstance(coldKey, 1, tx); err != nil {
				t.Fatal(err)
			}
			tx.Commit()
			cold := f.system.getModel(coldKey)
			ce := f.system.getEmitter(cold.emitters[0])
			if ce.parameters.gravity != 9 || ce.modelTrackCache[3] != 0 || cold.nodeDomainBound || cold.visibilityDomainBound || len(ce.live) != 0 {
				t.Fatal("新clone继承已发Gravity实例续态")
			}
		}
	})
	t.Run("effective_hint_low_word_digest_and_snapshot", func(t *testing.T) {
		raw := r63GravitySource(t, "Gravity 3 { DontInterp, 0:2, 8:4, 4:6, }", "", `Sequences 1 { Anim "Stand" { Interval {0,10}, } }`, "", false)
		f := r63GravityNew(t, raw, false, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
		ids := []uint64{1, 2}
		coldDigest := f.system.digest(f.system.stamp, ids)
		proto := f.system.getEmitter(f.system.prototypes[1].emitters[0])
		proto.modelTrackCache[3] = 2
		f.emitter(t).modelTrackCache[3] = 2
		if f.system.digest(f.system.stamp, ids) != coldDigest {
			t.Fatal("prototype/未绑定冷clone额外纳hint")
		}
		frame := int32(9)
		f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}})
		e := f.emitter(t)
		before := f.system.digest(f.system.stamp, ids)
		e.modelTrackCache[3] = 0
		if f.system.digest(f.system.stamp, ids) == before {
			t.Fatal("有效Gravity低word未进摘要")
		}
		e.modelTrackCache[3] = 2
		if uint64(^uint(0)) > math.MaxUint32 {
			hi := uint64(1) << 32
			e.modelTrackCache[3] = int(hi | 2)
			if f.system.digest(f.system.stamp, ids) != before {
				t.Fatal("机器int高word污染摘要")
			}
			v, write := f.definition.sampleParameter(f.definition.emitters[0].tracks[3], ClassicTime{Sequence: 0, FrameMS: 6}, true, &e.modelTrackCache[3])
			if !write || v != 6 || e.modelTrackCache[3] != 2 {
				t.Fatal("高word改变入口left或输出未规范32位")
			}
		}
		for _, slot := range []int{0, 1, 2, 4, 5, 6} {
			e.modelTrackCache[slot] = 33
		}
		if f.system.digest(f.system.stamp, ids) != before {
			t.Fatal("顺手把其它六hint写入Gravity段")
		}
		for _, gravity := range []string{"", "Gravity 0 { DontInterp, }"} {
			n := r63GravityNew(t, r63GravitySource(t, gravity, "", "", "", false), false, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			n.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0}})
			old := n.system.digest(n.system.stamp, ids)
			n.emitter(t).modelTrackCache[3] = 22
			if n.system.digest(n.system.stamp, ids) != old {
				t.Fatal("nil/compiled0绑定额外纳hint")
			}
		}
	})
	t.Run("candidate_lease_and_failure_boundaries", func(t *testing.T) {
		f := r63GravityNew(t, r63GravitySource(t, "Gravity 3 { DontInterp, 0:2, 800:4, 400:6, }", "static EmissionRate 2,", "", "", false), false, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
		old := f.system.digest(f.system.stamp, []uint64{1, 2})
		failed := r16PRE2Candidate(t, f.system, r16Stamp(2))
		failed.options.Budget.MaxParticles = 1
		in := r13Publish(1, .5)
		in.Time = ClassicTime{Sequence: 0, FrameMS: 900}
		if err := failed.PublishParams(f.key, in); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("实际pool预算未触发后置失败", err)
		}
		fe := failed.getEmitter(failed.getModel(f.key).emitters[0])
		if fe.modelTrackCache[3] != 2 || !failed.getModel(f.key).nodeDomainBound || !failed.getModel(f.key).visibilityDomainBound || failed.getModel(f.key).published {
			t.Fatal("错误要求失败候选回滚真实hint/绑定")
		}
		half := failed.digest(failed.stamp, []uint64{1, 2})
		fe.modelTrackCache[3] = 0
		if failed.digest(failed.stamp, []uint64{1, 2}) == half {
			t.Fatal("published=false漏掉半失败候选有效hint")
		}
		fe.modelTrackCache[3] = 2
		if f.system.digest(f.system.stamp, []uint64{1, 2}) != old || f.emitter(t).modelTrackCache[3] != 0 {
			t.Fatal("丢弃候选污染旧根")
		}
		mixed := r63GravityNew(t, r63GravitySource(t, "Gravity 1 { DontInterp, 0:5, }", "", "", "", true), true, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
		mixed.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0}})
		old = mixed.system.digest(mixed.system.stamp, []uint64{1, 2})
		if err := mixed.system.PublishModelNode(mixed.key, mixed.lastNode); err == nil || mixed.system.digest(mixed.system.stamp, []uint64{1, 2}) != old {
			t.Fatal("过期/已消费opaque token未在副作用前拒绝")
		}
	})
	t.Run("quote_formula_and_single_payment", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			base := r63GravityNew(t, r63GravitySource(t, "", "", "", "", mixed), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			f := r63GravityNew(t, r63GravitySource(t, "Gravity 2 { Linear, 0:0, 2000:2, }", "", "", "", mixed), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			for _, domain := range []PRE2VisibilityDomain{PRE2VisibilityLegacy, PRE2VisibilityGame} {
				old, err := base.definition.QuoteVisibilityWork(domain)
				if err != nil {
					t.Fatal(err)
				}
				q, err := f.definition.QuoteVisibilityWork(domain)
				if err != nil || q != old+144 || domain == PRE2VisibilityLegacy && q != 144 || domain == PRE2VisibilityGame && q != 400 {
					t.Fatal("公共G1/K2未按128+16一次计费", mixed, domain, old, q, err)
				}
			}
			if mixed {
				a, err := base.ribbon.QuoteUpdate(1)
				b, e := f.ribbon.QuoteUpdate(1)
				if err != nil || e != nil || a.WorkStepsUpper != b.WorkStepsUpper {
					t.Fatal("mixed原TRS/point报价重复计Gravity K", a.WorkStepsUpper, b.WorkStepsUpper, err, e)
				}
			}
			f.definition.emitters = append(f.definition.emitters, f.definition.emitters[0])
			if q, err := f.definition.QuoteVisibilityWork(PRE2VisibilityLegacy); err != nil || q != 288 {
				t.Fatal("真实重复绑定错误按track指针去重", q, err)
			}
		}
	})
}
