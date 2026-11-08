package mdx

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
)

type r64SizeSourceInput struct {
	width, length                    string
	mixed, modelSpace, nan, badSpeed bool
}

// 只编码合法作者源；全部want来自R64事前字面，不能调用出生核生成。
func r64SizeSource(t testing.TB, in r64SizeSourceInput) []byte {
	t.Helper()
	if in.width == "" {
		in.width = "static Width 0,"
	}
	if in.length == "" {
		in.length = "static Length 0,"
	}
	flags := ""
	if in.modelSpace {
		flags = "ModelSpace,"
	}
	source := strings.NewReplacer(
		"static Speed 2,", "static Speed 0,",
		"static Variation 0.25,", "static Variation 0,",
		"static Latitude 30,", "static Latitude 0,",
		"static Gravity 1,", "static Gravity 0,",
		"static Width 4,", in.width,
		"static Length 6,", in.length,
		"LifeSpan 2,", "LifeSpan 4,",
		"static EmissionRate 8,", "EmissionRate 3 { DontInterp, 0:0, 500:0, 1000:2, }",
		"GlobalSequences 1 { Duration 1000, }", "GlobalSequences 2 { Duration 1200, Duration 3000, }",
	).Replace(string(r13PRE2Source(1, flags, "", nil)))
	if in.nan {
		source = strings.Replace(source, "Interval {0,2000}", "Interval {0,4000}", 1)
	}
	if in.badSpeed {
		source = strings.NewReplacer("static Speed 0,", "static Speed 2,", "static Variation 0,", "static Variation 340282346638528859811704183484516925440,").Replace(source)
	}
	if in.mixed {
		source = strings.Replace(source, "PivotPoints 1 {{0,0,0},}",
			`Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, static Alpha 0, } } }
RibbonEmitter "R64" { ObjectId 1, static HeightAbove 0, static HeightBelow 0, static Alpha 0, static Color {1,1,1}, LifeSpan 1, TextureSlot 0, EmissionRate 0, Rows 1, Columns 1, MaterialID 0, Gravity 0, }
PivotPoints 2 { {0,0,0}, {0,0,0}, }`, 1)
	}
	wire, err := CompileMDL([]byte(source))
	if err != nil {
		t.Fatal("R64合法源未到wire", err)
	}
	return wire.Binary
}

// PRE2固定prefix为八个f32：Length在+24，Width在+28；只构造静态原值与坏源负控制。
func r64SizeRawStatic(t testing.TB, source []byte, width, length uint32) []byte {
	t.Helper()
	raw := append([]byte(nil), source...)
	for off := 4; off+8 <= len(raw); off += 8 + int(binary.LittleEndian.Uint32(raw[off+4:])) {
		if string(raw[off:off+4]) == "PRE2" {
			record := off + 8
			base := record + 4 + int(binary.LittleEndian.Uint32(raw[record+4:]))
			binary.LittleEndian.PutUint32(raw[base+24:], length)
			binary.LittleEndian.PutUint32(raw[base+28:], width)
			return raw
		}
	}
	t.Fatal("R64源缺PRE2固定prefix")
	return nil
}

func r64SizeFrames(t testing.TB, raw []byte, mixed bool, frames []int32, preF []bool) *r63GravityFixture {
	t.Helper()
	f := r63GravityNew(t, raw, mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
	for i, frame := range frames {
		e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: preF[i]}
		if !preF[i] {
			e.playback = &ModelPlaybackInput{FrameMS: &frame}
		} else {
			e.increment = frame - frames[i-1]
		}
		f.publish(t, e)
	}
	return f
}

func TestR64PRE2SizeParameters(t *testing.T) {
	t.Run("both_callers_default_f_and_static", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, c := range []struct {
				width, length string
				w, l          uint32
			}{
				{"", "", 0x41100000, 0x40e00000},
				{"Width 0 { DontInterp, }", "Length 0 { DontInterp, }", 0x41100000, 0x40e00000},
				{"Width 1 { DontInterp, 3000:5, }", "Length 1 { DontInterp, 3000:4, }", 0, 0},
				{"Width 1 { DontInterp, 5:-0.0, }", "Length 1 { DontInterp, 5:-0.0, }", 0x80000000, 0x80000000},
			} {
				raw := r64SizeSource(t, r64SizeSourceInput{width: c.width, length: c.length, mixed: mixed, modelSpace: true})
				raw = r64SizeRawStatic(t, raw, 0x41100000, 0x40e00000)
				f := r64SizeFrames(t, raw, mixed, []int32{5, 5}, []bool{false, true})
				e := f.emitter(t)
				if math.Float32bits(e.parameters.width) != c.w || math.Float32bits(e.parameters.length) != c.l {
					t.Fatal("公共尺寸nil/compiled0/空窗/单键F不同", mixed, c, e.parameters)
				}
			}
			for mode, name := range []string{"DontInterp", "Linear", "Hermite", "Bezier"} {
				tan := ""
				if mode > 1 {
					tan = "InTan 0, OutTan 0,"
				}
				width := "Width 2 { " + name + ", 0:8, " + tan + "2000:8, " + tan + "}"
				length := strings.Replace(width, "Width", "Length", 1)
				f := r64SizeFrames(t, r64SizeSource(t, r64SizeSourceInput{width: width, length: length, mixed: mixed, modelSpace: true}), mixed, []int32{1000}, []bool{false})
				want := []uint32{0x41000000, 0x41000000, 0x41000000, 0x40000000}[mode]
				if math.Float32bits(f.emitter(t).parameters.width) != want || math.Float32bits(f.emitter(t).parameters.length) != want {
					t.Fatal("两尺寸未接同四mode壳", mixed, mode, f.emitter(t).parameters)
				}
			}
		}
	})
	t.Run("independent_hint_and_effective_digest", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			raw := r64SizeSource(t, r64SizeSourceInput{width: "Width 3 { DontInterp, 0:3, 800:5, 400:7, }", length: "Length 3 { DontInterp, 0:2, 800:4, 400:6, }", mixed: mixed, modelSpace: true})
			f := r63GravityNew(t, raw, mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			ids := []uint64{1, 2}
			cold := f.system.digest(f.system.stamp, ids)
			for _, id := range ids {
				f.system.getEmitter(id).modelTrackCache[5], f.system.getEmitter(id).modelTrackCache[6] = 2, 2
			}
			if f.system.digest(f.system.stamp, ids) != cold {
				t.Fatal("prototype/冷unbound增加尺寸段")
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
				if e.parameters.width != []float32{3, 7, 7, 3}[i] || e.parameters.length != []float32{2, 6, 6, 2}[i] || e.modelTrackCache[5] != []int{0, 2, 2, 0}[i] || e.modelTrackCache[6] != []int{0, 2, 2, 0}[i] {
					t.Fatal("尺寸hint互串或F0/F1续态不同", mixed, i, e.parameters, e.modelTrackCache)
				}
			}
			before := f.system.digest(f.system.stamp, ids)
			e := f.emitter(t)
			for _, slot := range []int{5, 6} {
				e.modelTrackCache[slot] = 2
				if f.system.digest(f.system.stamp, ids) == before {
					t.Fatal("有效尺寸低word未入流", slot)
				}
				e.modelTrackCache[slot] = 0
			}
			if uint64(^uint(0)) > math.MaxUint32 {
				hi := uint64(1) << 32
				for _, slot := range []int{5, 6} {
					e.modelTrackCache[slot] = int(hi)
					if f.system.digest(f.system.stamp, ids) != before {
						t.Fatal("尺寸机器高word进入摘要", slot)
					}
					v, write := f.definition.sampleParameter(f.definition.emitters[0].tracks[slot], ClassicTime{Sequence: 0, FrameMS: 900}, true, &e.modelTrackCache[slot])
					want := float32(6)
					if slot == 6 {
						want = 7
					}
					if !write || v != want || e.modelTrackCache[slot] != 2 {
						t.Fatal("尺寸低32入口/规范输出不同", slot, v, write, e.modelTrackCache[slot])
					}
					e.modelTrackCache[slot] = 0
				}
			}
			for _, empty := range []string{"", "Width 0 { DontInterp, }"} {
				n := r64SizeFrames(t, r64SizeSource(t, r64SizeSourceInput{width: empty, length: strings.Replace(empty, "Width", "Length", 1), mixed: mixed, modelSpace: true}), mixed, []int32{0}, []bool{false})
				digest := n.system.digest(n.system.stamp, ids)
				n.emitter(t).modelTrackCache[5], n.emitter(t).modelTrackCache[6] = 11, 12
				if n.system.digest(n.system.stamp, ids) != digest {
					t.Fatal("nil/compiled0增加尺寸hint段")
				}
			}
		}
	})
	t.Run("single_work_quote_and_physical_identity", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			raw := r64SizeSource(t, r64SizeSourceInput{width: "Width 2 { Linear, 0:0, 2000:2, }", length: "Length 2 { Linear, 0:0, 2000:2, }", mixed: mixed, modelSpace: true})
			f := r63GravityNew(t, raw, mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			legacy, err := CompilePRE2(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
			if err != nil || legacy.Info().Key != f.definition.Info().Key || legacy.Info().CompilerABI != f.definition.Info().CompilerABI {
				t.Fatal("公共尺寸拆物理Key/ABI", err)
			}
			// f1476ce（R66）起QuoteVisibilityWork另计动画EmissionRate（夹具恒为3键），static尺寸基线不再为0；断言相对同夹具static尺寸的增量。
			base := r63GravityNew(t, r64SizeSource(t, r64SizeSourceInput{mixed: mixed, modelSpace: true}), mixed, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			for _, domain := range []PRE2VisibilityDomain{PRE2VisibilityLegacy, PRE2VisibilityGame} {
				q, e := f.definition.QuoteVisibilityWork(domain)
				b, e2 := base.definition.QuoteVisibilityWork(domain)
				if e != nil || e2 != nil || q-b != 288 {
					t.Fatal("双绑定WorkSteps不是288增量", domain, q, b, e, e2)
				}
			}
			if mixed {
				a, e := base.ribbon.QuoteUpdate(1)
				b, e2 := f.ribbon.QuoteUpdate(1)
				if e != nil || e2 != nil || a.WorkStepsUpper != b.WorkStepsUpper {
					t.Fatal("mixed QuoteUpdate二付尺寸K", e, e2)
				}
			}
			// 重复绑定不去重：各emitter独立计工作，Game域每emitter另计128基数。
			legacyOne, e := f.definition.QuoteVisibilityWork(PRE2VisibilityLegacy)
			gameOne, e2 := f.definition.QuoteVisibilityWork(PRE2VisibilityGame)
			f.definition.emitters = append(f.definition.emitters, f.definition.emitters[0])
			legacyTwo, e3 := f.definition.QuoteVisibilityWork(PRE2VisibilityLegacy)
			gameTwo, e4 := f.definition.QuoteVisibilityWork(PRE2VisibilityGame)
			if e != nil || e2 != nil || e3 != nil || e4 != nil || legacyTwo != 2*legacyOne || gameTwo != 2*gameOne-128 {
				t.Fatal("实际重复绑定错误去重", legacyOne, legacyTwo, gameOne, gameTwo)
			}
		}
	})
}

// 两独立原型各随即clone，公开seed1的CRT顺序保持101后102；不注入局部随机词。
func r64SizePair(t testing.TB, modelSpace bool, ieee int) [2]*r63GravityFixture {
	t.Helper()
	// 有限出生夹具在采样中点给出尺寸 3，保留原位置和随机词控例。
	left, right := "2", "4"
	a, b := "0", "2000"
	leftTan, rightTan := "0", "0"
	const max = "340282346638528859811704183484516925440"
	switch ieee {
	case 1:
		left, right, leftTan, rightTan = max, max, max, "-"+max
	case 2:
		a, b = "3000", "3500"
		left, right, leftTan, rightTan = max, max, max, max
	case 3:
		left, right, leftTan, rightTan = "-"+max, "-"+max, "-"+max, max
	}
	track := func(name, global string) string {
		return name + " 2 { Hermite, " + global + a + ":" + left + ", InTan " + leftTan + ", OutTan " + leftTan + ", " + b + ":" + right + ", InTan " + rightTan + ", OutTan " + rightTan + ", }"
	}
	global := "GlobalSeqId 1, "
	if ieee == 2 {
		global = ""
	}
	sources := [2][]byte{
		r64SizeSource(t, r64SizeSourceInput{width: track("Width", ""), modelSpace: modelSpace, nan: ieee == 2}),
		r64SizeSource(t, r64SizeSourceInput{length: track("Length", global), mixed: true, modelSpace: modelSpace, nan: ieee == 2}),
	}
	system, process := r13System(t), r13Process(t, 1)
	var pair [2]*r63GravityFixture
	for i, raw := range sources {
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
			t.Fatal("尺寸构造/clone改变CRT词数", tx.Draws())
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
			t.Fatal("尺寸真实初始seed不同", i)
		}
	}
	return pair
}

func r64SizeAdvance(t testing.TB, pair [2]*r63GravityFixture, frame int32) {
	t.Helper()
	shared := pair[0].system
	for i, f := range pair {
		f.system = shared
		e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: uint32(frame)}, preF: frame != 0, delta: .5, increment: 500, step: i == 0 && frame != 0}
		if frame == 0 {
			e.delta, e.increment = 0, 0
			if i == 1 {
				global := uint32(3000)
				e.playback = &ModelPlaybackInput{GlobalElapsedMS: &global}
			}
		}
		f.publish(t, e)
		shared = f.system
	}
	for _, f := range pair {
		f.system = shared
	}
}

func r64SizeBorn(t testing.TB, space bool, ieee int) [2]*r63GravityFixture {
	t.Helper()
	pair := r64SizePair(t, space, ieee)
	for i, frame := range []int32{0, 500, 1000} {
		r64SizeAdvance(t, pair, frame)
		for _, f := range pair {
			e := f.emitter(t)
			if i < 2 && len(e.live) != 0 || i == 0 && (e.flags&0x80 == 0 || e.flags&0x800 != 0) || i == 1 && e.flags&0x8c0 != 0x8c0 {
				t.Fatal("尺寸未沿原Held/Active门预热", frame, e.flags, len(e.live))
			}
		}
	}
	for _, f := range pair {
		e := f.emitter(t)
		// 第十六批容量合同按实际9槽分配；尺寸与出生预期保持。
		if len(e.live) != 1 || e.live[0] != 8 || len(e.particles) != 9 || cap(e.particles) != 9 {
			t.Fatal("尺寸实际出生/池不同", e.live, len(e.particles), cap(e.particles))
		}
		p := e.particles[e.live[0]]
		if p.Stage != 0 || !p2finite(p.Age) || p.Age < .5 || p.Age >= 1 || !nativeNodeFinite(p.Velocity[:]...) {
			t.Fatal("尺寸源改变Age/stage/Velocity资格", p)
		}
	}
	if pair[1].ribbon.controller.globals[0] != 400 || pair[1].ribbon.controller.globals[1] != 1000 || pair[1].ribbon.controller.previewGlobal != 4000 {
		t.Fatal("尺寸mixed实际global槽不同")
	}
	return pair
}

func r64SizeSnapshot(t testing.TB, s *PRE2System) (*PRE2RenderSnapshot, map[uint64]PRE2EmitterSnapshot) {
	t.Helper()
	snap, err := s.Snapshot(PRE2SnapshotInput{Stamp: s.stamp})
	if err != nil {
		t.Fatal(err)
	}
	out := map[uint64]PRE2EmitterSnapshot{}
	for i := 0; i < snap.EmitterCount(); i++ {
		e, e2 := snap.Emitter(i)
		if e2 != nil {
			t.Fatal(e2)
		}
		out[e.ModelInstanceID] = e
	}
	return snap, out
}

func TestR64PRE2SizeBirthPosition(t *testing.T) {
	t.Run("model_space_real_birth", func(t *testing.T) {
		pair := r64SizeBorn(t, true, 0)
		for i, f := range pair {
			e := f.emitter(t)
			p := e.particles[e.live[0]]
			axis := i
			if math.Float32bits(p.Position[axis]) != []uint32{0x3f77fc32, 0xbf8a8bd6}[i] || p.Position[1-axis] != 0 || p.Position[2] != 0 {
				t.Fatal("ModelSpace尺寸不是独立出生位型", i, p)
			}
			if i == 0 && e.parameters.width != 3 || i == 1 && e.parameters.length != 3 {
				t.Fatal("Hermite尺寸不是3", i, e.parameters)
			}
		}
	})
	t.Run("world_space_real_birth", func(t *testing.T) {
		pair := r64SizeBorn(t, false, 0)
		for i, f := range pair {
			e := f.emitter(t)
			p := e.particles[e.live[0]]
			if math.Float32bits(e.world[0]) != 0xb33bbd2e || math.Float32bits(e.world[8]) != 0x3f7fffff {
				t.Fatal("原quarterturn前态不同", e.world)
			}
			want := [2][2]uint32{{0xb335dc7a, 0x3f77fc32}, {0x3f8a8bd6, 0x334b350f}}
			if math.Float32bits(p.Position[0]) != want[i][0] || math.Float32bits(p.Position[1]) != want[i][1] || p.Position[2] != 0 {
				t.Fatal("真实w1出生位置不同", i, p.Position)
			}
		}
	})
	t.Run("static_size_and_sse_store_points", func(t *testing.T) {
		for _, width := range []string{"static Width 2.802596928649634e-45,", "Width 0 { DontInterp, }"} {
			raw := r64SizeRawStatic(t, r64SizeSource(t, r64SizeSourceInput{width: width, modelSpace: true}), 2, 0)
			f := r63GravityNew(t, raw, false, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
			for i, frame := range []int32{0, 500, 1000} {
				e := r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: frame}, preF: i > 0, delta: .5, step: i > 0}
				if i == 0 {
					e.delta = 0
				}
				f.publish(t, e)
			}
			e := f.emitter(t)
			if math.Float32bits(e.parameters.width) != 2 || len(e.live) != 1 || math.Float32bits(e.particles[e.live[0]].Position[0]) != 0 {
				t.Fatal("真实static/compiled0两store未得+0；旧一链为1ulp", e.parameters, e.live)
			}
		}
		// 此有限w1输入只隔离原落点/顺序，真实callee可达由上个公开子承证。
		m := classicIdentity48()
		m[0], m[3], m[9] = 16777216, 1, -16777216
		p := p2spawnPosition(m, [3]float32{1, 1, 0})
		if math.Float32bits(p[0]) != 0 || math.Float32bits(p[1]) != 0x3f800000 || math.Float32bits(p[2]) != 0 {
			t.Fatal("w1误用扩展/提前平移次序；旧X=1", p)
		}
	})
	t.Run("generated_ieee_position_and_velocity", func(t *testing.T) {
		for _, space := range []bool{false, true} {
			for _, ieee := range []int{1, 2, 3} {
				pair := r64SizeBorn(t, space, ieee)
				snap, rows := r64SizeSnapshot(t, pair[0].system)
				if snap.EmitterCount() != 2 {
					t.Fatal("合法Position IEEE快照丢实例")
				}
				for i, f := range pair {
					p := rows[f.key.ModelInstanceID].Live[0].Particle
					if ieee == 2 {
						if !math.IsNaN(float64(p.Position[i])) || !space && (!math.IsNaN(float64(p.Position[0])) || !math.IsNaN(float64(p.Position[1])) || !math.IsNaN(float64(p.Position[2]))) {
							t.Fatal("Position NaN被拒/规范化", space, i, p)
						}
					} else {
						sign := 1
						if ieee == 3 {
							sign = -1
						}
						if space {
							if !math.IsInf(float64(p.Position[i]), sign*[]int{1, -1}[i]) {
								t.Fatal("局部尺寸Inf符号不同", i, p)
							}
						} else if !math.IsInf(float64(p.Position[0]), sign*[]int{-1, 1}[i]) || !math.IsInf(float64(p.Position[1]), sign) || !math.IsNaN(float64(p.Position[2])) {
							t.Fatal("w1零乘Inf传播不同", i, p)
						}
					}
					if !nativeNodeFinite(p.Velocity[:]...) || !p2finite(p.Age) {
						t.Fatal("错误放宽Velocity/Age")
					}
				}
			}
		}
		for _, domain := range []ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
			f := r63GravityNew(t, r64SizeSource(t, r64SizeSourceInput{modelSpace: true, badSpeed: true}), false, true, domain, PRE2VisibilityLegacy)
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0}})
			f.publish(t, r63GravityEvent{time: ClassicTime{Sequence: 0, FrameMS: 500}, preF: true, delta: .5, step: true})
			next := r16PRE2Candidate(t, f.system, r16Stamp(3))
			if err := next.Step(.5); err != nil {
				t.Fatal(err)
			}
			in := r13Publish(1, .5)
			in.Time, in.VisibilityPreF, in.NodeDomain = ClassicTime{Sequence: 0, FrameMS: 1000}, true, domain
			if err := next.PublishParams(f.key, in); err != nil {
				t.Fatal("R65合法Speed/Variation源未成功出生IEEE", domain, err)
			}
			e := next.getEmitter(next.getModel(f.key).emitters[0])
			if len(e.live) != 1 {
				t.Fatal("R65合法速度IEEE丢失live", domain, e.live)
			}
			p := e.particles[e.live[0]]
			if !math.IsNaN(float64(p.Velocity[0])) || !math.IsNaN(float64(p.Velocity[1])) || !math.IsInf(float64(p.Velocity[2]), -1) || !p2finite(p.Age) || p.Stage != 0 {
				t.Fatal("R65速度IEEE或原Age/stage不同", domain, p)
			}
		}
		for _, word := range []uint32{0x7f800000, 0x7fc00000} {
			raw := r64SizeRawStatic(t, r64SizeSource(t, r64SizeSourceInput{modelSpace: true}), word, 0)
			if _, err := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}); err == nil {
				t.Fatal("尺寸raw非finite被放宽")
			}
		}
	})
	t.Run("warm_flight_retired_and_candidate_boundary", func(t *testing.T) {
		pair := r64SizeBorn(t, true, 0)
		oldRoot := pair[0].system
		old, rows := r64SizeSnapshot(t, oldRoot)
		warm, err := oldRoot.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range pair {
			f.system = warm
		}
		r64SizeAdvance(t, pair, 1500)
		// t=3/4 时零切线两端值的权重为 5/32、27/32。
		const nextSize = (2.0*5 + 4.0*27) / 32
		// 用 R13 独立表的第九词和第八词分别换算第二次出生的 X、Y 位型。
		wantPosition := [2]uint32{0x3f60f899, 0x3bea0e30}
		for i, f := range pair {
			e := f.emitter(t)
			if len(e.live) != 2 || e.live[0] != 8 || e.live[1] != 7 {
				t.Fatal("尺寸后继出生目录不同")
			}
			before := rows[f.key.ModelInstanceID].Live[0].Particle.Position
			if e.particles[8].Position != before {
				t.Fatal("新尺寸回改旧粒子", i)
			}
			if size := [2]float32{e.parameters.width, e.parameters.length}[i]; size != nextSize {
				t.Fatalf("实例 %d 后继尺寸为 %g，预期 %g", i, size, nextSize)
			}
			position := e.particles[7].Position
			if math.Float32bits(position[i]) != wantPosition[i] || position[1-i] != 0 || position[2] != 0 {
				t.Fatalf("实例 %d 后继出生位置为 %v，预期轴 %d 位型 %08x", i, position, i, wantPosition[i])
			}
			if err = f.system.RetireInstance(f.key); err != nil {
				t.Fatal(err)
			}
		}
		for i := 0; i < 10 && (pair[0].system.ModelReferences(pair[0].key) != 0 || pair[0].system.ModelReferences(pair[1].key) != 0); i++ {
			if err = pair[0].system.Step(.5); err != nil {
				t.Fatal(err)
			}
		}
		if pair[0].system.ModelReferences(pair[0].key) != 0 || pair[0].system.ModelReferences(pair[1].key) != 0 {
			t.Fatal("尺寸退休阻止TTL释放")
		}
		again, oldRows := r64SizeSnapshot(t, oldRoot)
		if old.Info() != again.Info() || !r63GravitySameEmitter(rows[101], oldRows[101]) || !r63GravitySameEmitter(rows[102], oldRows[102]) {
			t.Fatal("暖候选污染旧冻结根；flight另由B承证")
		}
		// 实际pool预算失败可留下未接纳尺寸hint，不能承诺直接调用全面rollback。
		raw := r64SizeSource(t, r64SizeSourceInput{width: "Width 3 { DontInterp, 0:3, 800:5, 400:7, }", length: "Length 3 { DontInterp, 0:2, 800:4, 400:6, }", modelSpace: true})
		f := r63GravityNew(t, raw, false, true, ClassicNodeLegacy, PRE2VisibilityLegacy)
		next := r16PRE2Candidate(t, f.system, r16Stamp(1))
		next.options.Budget.MaxParticles = 1
		in := r13Publish(1, .5)
		in.Time.FrameMS = 1000
		if err = next.PublishParams(f.key, in); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("未触发真实后置预算失败", err)
		}
		e := next.getEmitter(next.getModel(f.key).emitters[0])
		if next.getModel(f.key).published || e.modelTrackCache[5] != 2 || e.modelTrackCache[6] != 2 {
			t.Fatal("尺寸半失败状态边界不同")
		}
		before := next.digest(next.stamp, []uint64{1, 2})
		e.modelTrackCache[5] = 0
		if next.digest(next.stamp, []uint64{1, 2}) == before || f.emitter(t).modelTrackCache[5] != 0 {
			t.Fatal("半失败有效hint漏入流或写回旧根")
		}
	})
}
