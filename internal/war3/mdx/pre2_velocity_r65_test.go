package mdx

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
)

const r65VelocityMaximum = "340282346638528859811704183484516925440"

type r65VelocitySourceInput struct {
	speed, variation, latitude, rate string
	sequences                        string
	staticValues                     *[3]uint32
	mixed, modelSpace, line          bool
}

// 只编码作者源；prefix三字段、全部want和六词字面均来自R65事前计划。
func r65VelocitySource(t testing.TB, in r65VelocitySourceInput) []byte {
	t.Helper()
	if in.speed == "" {
		in.speed = "static Speed 0,"
	}
	if in.variation == "" {
		in.variation = "static Variation 0,"
	}
	if in.latitude == "" {
		in.latitude = "static Latitude 0,"
	}
	if in.rate == "" {
		in.rate = "EmissionRate 3 { DontInterp, 0:0, 500:0, 1000:2, }"
	}
	flags := ""
	if in.modelSpace {
		flags += "ModelSpace,"
	}
	if in.line {
		flags += "LineEmitter,"
	}
	source := strings.NewReplacer(
		"static Speed 2,", in.speed,
		"static Variation 0.25,", in.variation,
		"static Latitude 30,", in.latitude,
		"static Gravity 1,", "static Gravity 0,",
		"static EmissionRate 8,", in.rate,
		"static Width 4,", "static Width 0,",
		"static Length 6,", "static Length 0,",
		"LifeSpan 2,", "LifeSpan 4,",
		"Both,", "Head,",
		"GlobalSequences 1 { Duration 1000, }", "GlobalSequences 2 { Duration 1200, Duration 3000, }",
	).Replace(string(r13PRE2Source(1, flags, "", nil)))
	if in.sequences != "" {
		source = strings.Replace(source, `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, in.sequences, 1)
	}
	if in.mixed {
		source = strings.Replace(source, "PivotPoints 1 {{0,0,0},}",
			`Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, static Alpha 0, } } }
RibbonEmitter "R65" { ObjectId 1, static HeightAbove 0, static HeightBelow 0, static Alpha 0, static Color {1,1,1}, LifeSpan 1, TextureSlot 0, EmissionRate 0, Rows 1, Columns 1, MaterialID 0, Gravity 0, }
PivotPoints 2 { {0,0,0}, {0,0,0}, }`, 1)
	}
	wire, err := CompileMDL([]byte(source))
	if err != nil {
		t.Fatal("R65合法MDL未到wire", err)
	}
	if in.staticValues != nil {
		return r65VelocityRawStatic(t, wire.Binary, *in.staticValues)
	}
	return wire.Binary
}

// PRE2固定prefix的+0/+4/+8是Speed/Variation/Latitude，构造值与编译轨可并存。
func r65VelocityRawStatic(t testing.TB, source []byte, words [3]uint32) []byte {
	t.Helper()
	raw := append([]byte(nil), source...)
	for off := 4; off+8 <= len(raw); off += 8 + int(binary.LittleEndian.Uint32(raw[off+4:])) {
		if string(raw[off:off+4]) == "PRE2" {
			record := off + 8
			base := record + 4 + int(binary.LittleEndian.Uint32(raw[record+4:]))
			for i, word := range words {
				binary.LittleEndian.PutUint32(raw[base+i*4:], word)
			}
			return raw
		}
	}
	t.Fatal("R65源缺PRE2固定prefix")
	return nil
}

func r65VelocityTrack(name, mode, global, value, tangent, first, last string) string {
	tan := ""
	if mode == "Hermite" || mode == "Bezier" {
		tan = "InTan " + tangent + ", OutTan " + tangent + ", "
	}
	return name + " 2 { " + mode + ", " + global + first + ":" + value + ", " + tan + last + ":" + value + ", " + tan + "}"
}

func r65HermiteOverflowTrack(name string) string {
	// 两端为有限上限，区间内左出切线和右入切线都对插值产生正贡献。
	m := r65VelocityMaximum
	return name + " 2 { Hermite, 0:" + m + ", InTan 0, OutTan " + m + ", 2000:" + m + ", InTan -" + m + ", OutTan 0, }"
}

func r65VelocityBits(e *pre2Emitter) [3]uint32 {
	return [3]uint32{math.Float32bits(e.parameters.speed), math.Float32bits(e.parameters.variation), math.Float32bits(e.parameters.latitude)}
}

func r65VelocityFrames(t testing.TB, in r65VelocitySourceInput, frames []int32, preF []bool) *r63GravityFixture {
	t.Helper()
	in.rate = "static EmissionRate 0,"
	return r64SizeFrames(t, r65VelocitySource(t, in), in.mixed, frames, preF)
}

func TestR65PRE2VelocityParameters(t *testing.T) {
	t.Run("three_callers_default_f_and_constructor", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, c := range []struct {
				speed, variation, latitude string
				want                       [3]uint32
			}{
				{"", "", "", [3]uint32{0xc0000000, 0xbf800000, 0x3c8efa35}},
				{"Speed 0 { DontInterp, }", "Variation 0 { DontInterp, }", "Latitude 0 { DontInterp, }", [3]uint32{0xc0000000, 0xbf800000, 0x3c8efa35}},
				{"Speed 1 { DontInterp, 3000:9, }", "Variation 1 { DontInterp, 3000:8, }", "Latitude 1 { DontInterp, 3000:7, }", [3]uint32{}},
				{"Speed 1 { DontInterp, 5:-0.0, }", "Variation 1 { DontInterp, 5:-0.0, }", "Latitude 1 { DontInterp, 5:-0.0, }", [3]uint32{0x80000000, 0x80000000, 0x80000000}},
			} {
				static := [3]uint32{0xc0000000, 0xbf800000, 0x3f800000}
				in := r65VelocitySourceInput{speed: c.speed, variation: c.variation, latitude: c.latitude, staticValues: &static, mixed: mixed, modelSpace: true}
				f := r65VelocityFrames(t, in, []int32{5, 5}, []bool{false, true})
				if got := r65VelocityBits(f.emitter(t)); got != c.want {
					t.Fatal("三caller的构造/nil/compiled0/空窗/single F不同", mixed, c, got)
				}
				for slot := 0; slot < 3; slot++ {
					track := f.definition.emitters[0].tracks[slot]
					hint := 0
					_, write := f.definition.sampleParameter(track, ClassicTime{Sequence: 0, FrameMS: 5}, true, &hint)
					if write || track != nil && track.compiledCount > 0 && hint != 0 {
						t.Fatal("空窗/single F1错误写入或丢失lookup落点", slot, write, hint)
					}
				}
			}
			for _, degree := range []struct {
				text string
				word uint32
			}{{"-1", 0xbc8efa35}, {"-0.0", 0x80000000}, {r65VelocityMaximum, 0x7f800000}, {"-" + r65VelocityMaximum, 0xff800000}} {
				f := r65VelocityFrames(t, r65VelocitySourceInput{speed: "static Speed -2,", variation: "static Variation -1,", latitude: "static Latitude " + degree.text + ",", mixed: mixed}, []int32{0, 0}, []bool{false, true})
				if got := r65VelocityBits(f.emitter(t)); got != ([3]uint32{0xc0000000, 0xbf800000, degree.word}) {
					t.Fatal("合法负值/静态纬度构造被夹取或重转", mixed, degree, got)
				}
			}
		}
	})
	t.Run("four_modes_and_latitude_conversion", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for mode, name := range []string{"DontInterp", "Linear", "Hermite", "Bezier"} {
				in := r65VelocitySourceInput{
					speed:     r65VelocityTrack("Speed", name, "", "8", "0", "0", "2000"),
					variation: r65VelocityTrack("Variation", name, "", "8", "0", "0", "2000"),
					latitude:  r65VelocityTrack("Latitude", name, "", "8", "0", "0", "2000"),
					mixed:     mixed, modelSpace: true,
				}
				f := r65VelocityFrames(t, in, []int32{1000}, []bool{false})
				value := []uint32{0x41000000, 0x41000000, 0x41000000, 0x40000000}[mode]
				latitude := []uint32{0x3e0efa35, 0x3e0efa35, 0x3e0efa35, 0x3d0efa35}[mode]
				if got := r65VelocityBits(f.emitter(t)); got != ([3]uint32{value, value, latitude}) {
					t.Fatal("三参数四mode或写时纬度转换不同", mixed, name, got)
				}
			}
		}
		// den0应复制左值；本调用仍经过真实编译轨，不重新实现ratio公式。
		in := r65VelocitySourceInput{speed: "Speed 2 { Linear, 0:1, 0:2, }", variation: "Variation 2 { Linear, 0:1, 0:2, }", latitude: "Latitude 2 { Linear, 0:1, 0:2, }"}
		f := r65VelocityFrames(t, in, []int32{0}, []bool{false})
		if got := r65VelocityBits(f.emitter(t)); got != ([3]uint32{0x40000000, 0x40000000, 0x3d0efa35}) {
			t.Fatal("零分母原左值或纬度落点不同", got)
		}
	})
	t.Run("independent_hints_globals_and_effective_digest", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			in := r65VelocitySourceInput{speed: "Speed 3 { DontInterp, 0:3, 800:5, 400:7, }", variation: "Variation 3 { DontInterp, 0:2, 800:4, 400:6, }", latitude: "Latitude 3 { DontInterp, 0:1, 800:2, 400:3, }", rate: "static EmissionRate 0,", mixed: mixed, modelSpace: true}
			f := r63GravityNew(t, r65VelocitySource(t, in), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			ids := []uint64{1, 2}
			cold := f.system.digest(f.system.stamp, ids)
			for _, id := range ids {
				for slot := 0; slot < 3; slot++ {
					f.system.getEmitter(id).modelTrackCache[slot] = 2
				}
			}
			if f.system.digest(f.system.stamp, ids) != cold {
				t.Fatal("prototype/冷unbound纳入速度hint")
			}
			frames := []int32{600, 900, 600, 600}
			for i, frame := range frames {
				event := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: i == 1 || i == 2}
				if !event.preF {
					event.playback = &ModelPlaybackInput{FrameMS: &frame}
				} else {
					event.increment = frame - frames[i-1]
				}
				f.publish(t, event)
				e := f.emitter(t)
				want := [3]uint32{[]uint32{0x40400000, 0x40e00000, 0x40e00000, 0x40400000}[i], []uint32{0x40000000, 0x40c00000, 0x40c00000, 0x40000000}[i], []uint32{0x3c8efa35, 0x3d567750, 0x3d567750, 0x3c8efa35}[i]}
				if r65VelocityBits(e) != want || e.modelTrackCache[0] != []int{0, 2, 2, 0}[i] || e.modelTrackCache[1] != e.modelTrackCache[0] || e.modelTrackCache[2] != e.modelTrackCache[0] {
					t.Fatal("三hint互串或F0/F1续态不同", mixed, i, r65VelocityBits(e), e.modelTrackCache)
				}
			}
			e := f.emitter(t)
			before := f.system.digest(f.system.stamp, ids)
			for slot := 0; slot < 3; slot++ {
				e.modelTrackCache[slot] = 2
				if f.system.digest(f.system.stamp, ids) == before {
					t.Fatal("有效速度低word未入摘要", slot)
				}
				e.modelTrackCache[slot] = 0
				if uint64(^uint(0)) > math.MaxUint32 {
					hi := uint64(1) << 32
					e.modelTrackCache[slot] = int(hi)
					if f.system.digest(f.system.stamp, ids) != before {
						t.Fatal("速度hint高word进入身份", slot)
					}
					value, write := f.definition.sampleParameter(f.definition.emitters[0].tracks[slot], ClassicTime{Sequence: 0, FrameMS: 900}, true, &e.modelTrackCache[slot])
					if !write || value != []float32{7, 6, 3}[slot] || e.modelTrackCache[slot] != 2 {
						t.Fatal("低32入口或规范输出不同", slot, value, write, e.modelTrackCache[slot])
					}
					e.modelTrackCache[slot] = 0
				}
			}
			if e.modelTrackCache[3] != 0 || e.modelTrackCache[5] != 0 || e.modelTrackCache[6] != 0 || e.modelTrackCache[7] != -1 {
				t.Fatal("速度采样改写Gravity/尺寸/PV的hint", e.modelTrackCache)
			}
			for _, count := range []string{"", "0 { DontInterp, }"} {
				empty := r65VelocitySourceInput{mixed: mixed}
				if count != "" {
					empty.speed, empty.variation, empty.latitude = "Speed "+count, "Variation "+count, "Latitude "+count
				}
				n := r65VelocityFrames(t, empty, []int32{0}, []bool{false})
				digest := n.system.digest(n.system.stamp, ids)
				for slot := 0; slot < 3; slot++ {
					n.emitter(t).modelTrackCache[slot] = 11 + slot
				}
				if n.system.digest(n.system.stamp, ids) != digest {
					t.Fatal("nil/compiled0纳入速度hint段")
				}
			}
		}
		in := r65VelocitySourceInput{
			speed:     "Speed 2 { DontInterp, GlobalSeqId 0, 0:2, 1000:4, }",
			variation: "Variation 2 { Hermite, GlobalSeqId 1, 0:4, InTan 0, OutTan 0, 2000:12, InTan 0, OutTan 0, }",
			latitude:  "Latitude 2 { Hermite, 0:6, InTan 0, OutTan 0, 2000:10, InTan 0, OutTan 0, }",
			rate:      "static EmissionRate 0,",
			mixed:     true,
		}
		f := r63GravityNew(t, r65VelocitySource(t, in), true, true, ClassicNodeGameArithmetic, PRE2VisibilityGame)
		for i, frame := range []int32{0, 500, 1000} {
			event := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: i > 0, increment: 500}
			if i == 0 {
				global := uint32(3000)
				event.increment, event.playback = 0, &ModelPlaybackInput{GlobalElapsedMS: &global}
			}
			f.publish(t, event)
		}
		if got := r65VelocityBits(f.emitter(t)); got != ([3]uint32{0x40000000, 0x41000000, 0x3e0efa35}) || f.ribbon.controller.globals[0] != 400 || f.ribbon.controller.globals[1] != 1000 || f.ribbon.controller.previewGlobal != 4000 {
			t.Fatal("三轨未消费各自真实global/local槽", got, f.ribbon.controller.globals, f.ribbon.controller.previewGlobal)
		}
	})
	t.Run("quote_formula_and_single_payment", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			in := r65VelocitySourceInput{speed: "Speed 2 { Linear, 0:0, 2000:2, }", variation: "Variation 2 { Linear, 0:0, 2000:2, }", latitude: "Latitude 2 { Linear, 0:0, 2000:2, }", mixed: mixed}
			raw := r65VelocitySource(t, in)
			f := r63GravityNew(t, raw, mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			legacy, err := CompilePRE2(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
			if err != nil || legacy.Info().Key != f.definition.Info().Key || legacy.Info().CompilerABI != f.definition.Info().CompilerABI {
				t.Fatal("公共速度拆物理Key/ABI", err)
			}
			// f1476ce（R66）起QuoteVisibilityWork另计动画EmissionRate（夹具默认3键），静态速度基线不再为0；断言相对同夹具静态速度的增量。
			base := r63GravityNew(t, r65VelocitySource(t, r65VelocitySourceInput{mixed: mixed}), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			for _, domain := range []PRE2VisibilityDomain{PRE2VisibilityLegacy, PRE2VisibilityGame} {
				q, e := f.definition.QuoteVisibilityWork(domain)
				b, e2 := base.definition.QuoteVisibilityWork(domain)
				if e != nil || e2 != nil || q-b != 432 {
					t.Fatal("三实际绑定费用不是432 WorkSteps增量", domain, q, b, e, e2)
				}
			}
			if mixed {
				a, e := base.ribbon.QuoteUpdate(1)
				b, e2 := f.ribbon.QuoteUpdate(1)
				if e != nil || e2 != nil || a.WorkStepsUpper != b.WorkStepsUpper {
					t.Fatal("mixed QuoteUpdate二付速度K", e, e2)
				}
			}
			// 重复绑定不去重：各emitter独立计工作，Game域每emitter另计128基数。
			legacyOne, e := f.definition.QuoteVisibilityWork(PRE2VisibilityLegacy)
			gameOne, e2 := f.definition.QuoteVisibilityWork(PRE2VisibilityGame)
			f.definition.emitters = append(f.definition.emitters, f.definition.emitters[0])
			legacyTwo, e3 := f.definition.QuoteVisibilityWork(PRE2VisibilityLegacy)
			gameTwo, e4 := f.definition.QuoteVisibilityWork(PRE2VisibilityGame)
			if e != nil || e2 != nil || e3 != nil || e4 != nil || legacyTwo != 2*legacyOne || gameTwo != 2*gameOne-128 {
				t.Fatal("真实重复绑定错误去重", legacyOne, legacyTwo, gameOne, gameTwo)
			}
			// r65VelocityFrames固定static EmissionRate 0，单绑定与compiled0仍按绝对值。
			only := r65VelocityFrames(t, r65VelocitySourceInput{speed: in.speed, mixed: mixed}, []int32{0}, []bool{false})
			if q, e := only.definition.QuoteVisibilityWork(PRE2VisibilityLegacy); e != nil || q != 144 {
				t.Fatal("一个两键绑定不是144", q, e)
			}
			empty := r65VelocityFrames(t, r65VelocitySourceInput{speed: "Speed 0 { DontInterp, }", variation: "Variation 0 { DontInterp, }", latitude: "Latitude 0 { DontInterp, }", mixed: mixed}, []int32{0}, []bool{false})
			if q, e := empty.definition.QuoteVisibilityWork(PRE2VisibilityLegacy); e != nil || q != 0 {
				t.Fatal("compiled0速度多付工作", q, e)
			}
		}
	})
}

func r65VelocityBornOne(t testing.TB, in r65VelocitySourceInput) *r63GravityFixture {
	t.Helper()
	node, visibility := ClassicNodeLegacy, PRE2VisibilityLegacy
	if in.mixed {
		node, visibility = ClassicNodeGameArithmetic, PRE2VisibilityGame
	}
	f := r63GravityNew(t, r65VelocitySource(t, in), in.mixed, true, node, visibility)
	for i, frame := range []int32{0, 500, 1000} {
		event := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: uint32(frame)}, preF: i > 0, delta: .5, increment: 500, step: i > 0}
		if i == 0 {
			event.delta, event.increment = 0, 0
		}
		f.publish(t, event)
		e := f.emitter(t)
		if i < 2 && len(e.live) != 0 || i == 0 && (e.flags&0x80 == 0 || e.flags&0x800 != 0) || i == 1 && e.flags&0x8c0 != 0x8c0 {
			t.Fatal("速度源未沿Held/Active/Step真实出生", frame, e.flags, e.live)
		}
	}
	e := f.emitter(t)
	// 第十六批容量合同按实际9槽分配；原速度及出生预期保持。
	if len(e.live) != 1 || e.live[0] != 8 || len(e.particles) != 9 || cap(e.particles) != 9 {
		t.Fatal("速度真实出生/池目录不同", e.live, len(e.particles), cap(e.particles))
	}
	return f
}

// 两独立原型各随即clone，公开seed1共用CRT事务顺序；PRE2六词不注入。
func r65VelocityPair(t testing.TB, in [2]r65VelocitySourceInput) [2]*r63GravityFixture {
	t.Helper()
	system, process := r13System(t), r13Process(t, 1)
	var pair [2]*r63GravityFixture
	for i := range in {
		in[i].mixed = i == 1
		raw := r65VelocitySource(t, in[i])
		d, err := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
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
			t.Fatal("速度构造/clone改变CRT词数", tx.Draws())
		}
		tx.Commit()
		f := &r63GravityFixture{system: system, definition: d, key: key, node: ClassicNodeLegacy, visibility: PRE2VisibilityLegacy, process: process}
		if i == 1 {
			q, e := QuoteRibbonCompile(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, 1<<30)
			if e != nil {
				t.Fatal(e)
			}
			rd, e := CompileRibbonGame(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, RibbonCompileBudget{q.WorkStepsUpper})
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
			t.Fatal("速度原型/clone局部seed不同", i)
		}
	}
	for _, frame := range []int32{0, 500, 1000} {
		r64SizeAdvance(t, pair, frame)
	}
	return pair
}

func TestR65PRE2VelocityBirth(t *testing.T) {
	t.Run("static_store_points_and_six_words", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, compiled0 := range []bool{false, true} {
				in := r65VelocitySourceInput{speed: "static Speed 1,", variation: "static Variation 1.5212249755859375,", mixed: mixed, modelSpace: true, line: true}
				if compiled0 {
					in.speed, in.variation, in.latitude = "Speed 0 { DontInterp, }", "Variation 0 { DontInterp, }", "Latitude 0 { DontInterp, }"
					static := [3]uint32{0x3f800000, 0x3fc2b780, 0}
					in.staticValues = &static
				}
				f := r65VelocityBornOne(t, in)
				e := f.emitter(t)
				p := e.particles[e.live[0]]
				if math.Float32bits(p.Velocity[2]) != 0 || e.random.value != 0x1eabdb77 || e.random.indices != 0x5cc4d820 || math.Float32bits(p.Age) != 0x3f73048a || p.Stage != 0 {
					t.Fatal("静态三store或六词末态不同；旧Vz=b10ce000", mixed, compiled0, p, e.random)
				}
			}
			f := r65VelocityBornOne(t, r65VelocitySourceInput{speed: "static Speed 3,", latitude: "static Latitude 90,", mixed: mixed, modelSpace: true})
			e := f.emitter(t)
			p := e.particles[e.live[0]]
			if got := [3]uint32{math.Float32bits(p.Velocity[0]), math.Float32bits(p.Velocity[1]), math.Float32bits(p.Velocity[2])}; got != ([3]uint32{0x401719a4, 0x3fe3aa2f, 0x3f032507}) || e.random.value != 0x1eabdb77 || e.random.indices != 0x5cc4d820 {
				t.Fatal("四三角返回未先落f32；旧Vy=3fe3aa2e", mixed, got, e.random)
			}
			large := r65VelocityBornOne(t, r65VelocitySourceInput{speed: "static Speed 1,", latitude: "static Latitude 1180591620717411303424,", mixed: mixed, modelSpace: true, line: true})
			p = large.emitter(t).particles[8]
			if !nativeNodeFinite(p.Velocity[:]...) || math.Abs(float64(p.Velocity[0])) > 1 || math.Abs(float64(p.Velocity[2])) > 1 {
				t.Fatal("速度大有限角误走FSIN C2原值返回", mixed, p.Velocity)
			}
		}
	})
	t.Run("real_birth_spaces_and_w0", func(t *testing.T) {
		for _, space := range []bool{true, false} {
			// 用零切线两端值 2、4 保持出生所需的中点速度或变速量 3。
			in := [2]r65VelocitySourceInput{
				{speed: "Speed 2 { Hermite, 0:2, InTan 0, OutTan 0, 2000:4, InTan 0, OutTan 0, }", modelSpace: space, line: true},
				{speed: "static Speed 1,", variation: "Variation 2 { Hermite, GlobalSeqId 1, 0:2, InTan 0, OutTan 0, 2000:4, InTan 0, OutTan 0, }", modelSpace: space, line: true},
			}
			pair := r65VelocityPair(t, in)
			_, rows := r64SizeSnapshot(t, pair[0].system)
			for i, f := range pair {
				e := f.emitter(t)
				// 第十六批仅把容量改为实际9槽，随机词和运动数值预期保持。
				if len(e.live) != 1 || e.live[0] != 8 || len(e.particles) != 9 || cap(e.particles) != 9 || e.random.value != []uint32{0x1eabdb77, 0x6407c0da}[i] || e.random.indices != []uint32{0x5cc4d820, 0x405cdc30}[i] {
					t.Fatal("双入口真实池/六词目录不同", space, i, e.live, e.random)
				}
				p := rows[f.key.ModelInstanceID].Live[0].Particle
				wantV := []uint32{0x40400000, 0xbfe8bd72}[i]
				wantP := []uint32{0x3fc00000, 0xbf68bd72}[i]
				if !space {
					wantV = []uint32{0x403fffff, 0xbfe8bd71}[i]
					wantP = []uint32{0x3fbfffff, 0xbf68bd71}[i]
					if math.Float32bits(e.world[8]) != 0x3f7fffff {
						t.Fatal("速度真实w0前提不是原quarterturn", e.world)
					}
				}
				if math.Float32bits(p.Velocity[2]) != wantV || math.Float32bits(p.Position[2]) != wantP || p.Velocity[0] != 0 || p.Velocity[1] != 0 || p.Stage != 0 || math.Float32bits(p.Age) != []uint32{0x3f73048a, 0x3f5a7089}[i] {
					t.Fatal("参数中点未到真实速度/积分/快照", space, i, p)
				}
			}
			if pair[1].ribbon.controller.globals[0] != 400 || pair[1].ribbon.controller.globals[1] != 1000 || pair[1].ribbon.controller.previewGlobal != 4000 {
				t.Fatal("出生mixed未用真实global槽")
			}
		}
	})
	t.Run("generated_ieee_and_source_boundaries", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, c := range []struct {
				speed, variation, latitude, sequences string
				zSign                                 int
			}{
				{"static Speed 2,", "static Variation " + r65VelocityMaximum + ",", "", "", -1},
				{r65HermiteOverflowTrack("Speed"), "", "", "", 1},
				{"static Speed 1,", r65VelocityTrack("Variation", "Hermite", "", r65VelocityMaximum, r65VelocityMaximum, "3000", "3500"), "", `Sequences 1 { Anim "Stand" { Interval {0,4000}, } }`, 0},
				{"static Speed 1,", "", "static Latitude " + r65VelocityMaximum + ",", "", 0},
				{"static Speed 1,", "", "static Latitude -" + r65VelocityMaximum + ",", "", 0},
				{"static Speed 1,", "", r65VelocityTrack("Latitude", "Hermite", "", r65VelocityMaximum, r65VelocityMaximum, "3000", "3500"), `Sequences 1 { Anim "Stand" { Interval {0,4000}, } }`, 0},
			} {
				f := r65VelocityBornOne(t, r65VelocitySourceInput{speed: c.speed, variation: c.variation, latitude: c.latitude, sequences: c.sequences, mixed: mixed, modelSpace: !mixed, line: true})
				_, rows := r64SizeSnapshot(t, f.system)
				p := rows[f.key.ModelInstanceID].Live[0].Particle
				if !p2finite(p.Age) || p.Stage != 0 {
					t.Fatal("内部速度IEEE破坏Age/stage", mixed, p)
				}
				for axis := 0; axis < 3; axis++ {
					if axis == 2 && !mixed && c.zSign != 0 {
						if !math.IsInf(float64(p.Velocity[axis]), c.zSign) || !math.IsInf(float64(p.Position[axis]), c.zSign) {
							t.Fatal("局部速度Inf/积分符号不同", c, p)
						}
					} else if !math.IsNaN(float64(p.Velocity[axis])) || !math.IsNaN(float64(p.Position[axis])) {
						t.Fatal("速度IEEE被拒/归零或w0省略零乘项", mixed, axis, c, p)
					}
				}
				if err := f.system.RetireInstance(f.key); err != nil {
					t.Fatal(err)
				}
				for i := 0; i < 10 && f.system.ModelReferences(f.key) != 0; i++ {
					if err := f.system.Step(.5); err != nil {
						t.Fatal(err)
					}
				}
				if f.system.ModelReferences(f.key) != 0 {
					t.Fatal("速度IEEE阻止退休TTL释放")
				}
			}
		}
		base := r65VelocitySource(t, r65VelocitySourceInput{modelSpace: true})
		for slot := 0; slot < 3; slot++ {
			for _, bad := range []uint32{0x7f800000, 0x7fc00000} {
				words := [3]uint32{}
				words[slot] = bad
				if _, err := CompilePRE2Game(r65VelocityRawStatic(t, base, words), ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}); err == nil {
					t.Fatal("速度raw非finite源被放宽", slot, bad)
				}
			}
		}
		trackSource := r65VelocitySource(t, r65VelocitySourceInput{speed: r65VelocityTrack("Speed", "Hermite", "", "1", "0", "0", "2000")})
		for _, offset := range []int{20, 28} {
			raw := append([]byte(nil), trackSource...)
			at := bytes.Index(raw, []byte("KP2S"))
			if at < 0 {
				t.Fatal("负控制缺真实KP2S")
			}
			binary.LittleEndian.PutUint32(raw[at+offset:], 0x7fc00000)
			if _, err := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}); err == nil {
				t.Fatal("速度键/切线非finite源被放宽", offset)
			}
		}
		f := r65VelocityBornOne(t, r65VelocitySourceInput{speed: "static Speed -2,", variation: "static Variation -1,", latitude: "static Latitude -1,", modelSpace: true, line: true})
		if r65VelocityBits(f.emitter(t)) != ([3]uint32{0xc0000000, 0xbf800000, 0xbc8efa35}) {
			t.Fatal("负速度/variation/纬度被夹取")
		}
		for _, badWorld := range []bool{false, true} {
			next := r16PRE2Candidate(t, f.system, r16Stamp(4))
			in := r13Publish(1, .5)
			in.Time.FrameMS, in.VisibilityPreF = 1500, true
			if badWorld {
				in.ModelWorld[0] = float32(math.NaN())
			} else {
				in.Camera.Present = true
				in.Camera.Eye[0] = float32(math.NaN())
			}
			if err := next.PublishParams(f.key, in); err == nil {
				t.Fatal("速度IEEE错误放宽外部WORLD/Camera", badWorld)
			}
		}
	})
	t.Run("warm_live_retired_and_candidate_boundary", func(t *testing.T) {
		static := [3]uint32{0x40000000, 0, 0}
		f := r65VelocityBornOne(t, r65VelocitySourceInput{speed: "Speed 2 { DontInterp, 0:3, 1500:0, }", staticValues: &static, modelSpace: true, line: true})
		oldRoot := f.system
		old, rows := r64SizeSnapshot(t, oldRoot)
		warm, err := oldRoot.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		f.system = warm
		f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 1500}, preF: true, delta: .5, step: true})
		e := f.emitter(t)
		if len(e.live) != 2 || e.live[0] != 8 || e.live[1] != 7 || e.parameters.speed != 0 || e.particles[8].Velocity[2] != 3 || e.particles[8].Position[2] != 3 || e.particles[7].Velocity[2] != 0 || e.particles[7].Position[2] != 0 {
			t.Fatal("新速度回改旧live或未影响新生", e.live, e.parameters, e.particles)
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
		cold := f.system.getEmitter(f.system.getModel(coldKey).emitters[0])
		if cold.parameters.speed != 2 || cold.modelTrackCache[0] != 0 || cold.modelTrackCache[1] != 0 || cold.modelTrackCache[2] != 0 || len(cold.live) != 0 {
			t.Fatal("冷clone没有复制prototype静态/冷hint", cold.parameters, cold.modelTrackCache)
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
			t.Fatal("速度退休未按原TTL释放")
		}
		again, oldRows := r64SizeSnapshot(t, oldRoot)
		if old.Info() != again.Info() || !r63GravitySameEmitter(rows[1], oldRows[1]) {
			t.Fatal("暖候选污染旧冻结根；flight由B实际packet承证")
		}
		in := r65VelocitySourceInput{speed: "Speed 3 { DontInterp, 0:3, 800:5, 400:7, }", variation: "Variation 3 { DontInterp, 0:2, 800:4, 400:6, }", latitude: "Latitude 3 { DontInterp, 0:1, 800:2, 400:3, }", rate: "static EmissionRate 2,", modelSpace: true}
		g := r63GravityNew(t, r65VelocitySource(t, in), false, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
		next := r16PRE2Candidate(t, g.system, r16Stamp(1))
		next.options.Budget.MaxParticles = 1
		pub := r13Publish(1, .5)
		pub.Time.FrameMS = 900
		if err = next.PublishParams(g.key, pub); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("未触发真实后置pool失败", err)
		}
		failed := next.getEmitter(next.getModel(g.key).emitters[0])
		if next.getModel(g.key).published || !next.getModel(g.key).nodeDomainBound || !next.getModel(g.key).visibilityDomainBound || failed.modelTrackCache[0] != 2 || failed.modelTrackCache[1] != 2 || failed.modelTrackCache[2] != 2 {
			t.Fatal("速度半候选真实边界不同", failed.modelTrackCache)
		}
		before := next.digest(next.stamp, []uint64{1, 2})
		for slot := 0; slot < 3; slot++ {
			failed.modelTrackCache[slot] = 0
			if next.digest(next.stamp, []uint64{1, 2}) == before || g.emitter(t).modelTrackCache[slot] != 0 {
				t.Fatal("published=false遗漏速度有效hint或写回旧根", slot)
			}
			failed.modelTrackCache[slot] = 2
		}
	})
}
