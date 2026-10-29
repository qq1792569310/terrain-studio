package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

type r43SAlpha struct {
	QClass, Error string
	QBits         *uint32
	Byte          *uint32
}
type r43SValue struct {
	Hint, Count, Delta, Denominator int
	RatioBits                       uint32
	Write                           bool
	ValueClass, HeldValueClass      string
	ValueBits, HeldValueBits        *uint32
	Alpha                           *r43SAlpha
}
type r43SVertex struct {
	PositionBits    [3]*uint32
	PositionClasses [3]string
	UVBits          [2]uint32
}
type r43SRing struct {
	Error                                                       string
	Accepted, BeforeTick, Visible, Ready                        bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags, LastTick uint32
	PackedARGB                                                  uint32
	AboveBits, BelowBits                                        *uint32
	AboveClass, BelowClass                                      string
	WORD                                                        []uint16
	Vertices                                                    []r43SVertex
	Ages                                                        []float32
}
type r43SStep struct {
	Time                                            ClassicTime
	GlobalPhases                                    []uint32
	ScalarPreF                                      bool
	TickMS                                          uint32
	IncrementMS, FrameMS                            int32
	WorldWar3, World                                [16]float32
	ExpectedGame, ExpectedLegacy, ExpectedNode1Game r43SRing
}
type r43SC struct {
	ID, TrackTag, SourceBase64                                 string
	Format                                                     ClassicFormat
	Bytes                                                      int
	HasGeometry, HasPRE2, HasRibbon, CompareLegacy             bool
	Keys                                                       [][4]float64
	Sequences                                                  [][2]int32
	Periods                                                    []uint32
	Interpolation                                              uint32
	GlobalSequence                                             int32
	InitialHint                                                int
	InitialValue                                               float32
	InternalArithmeticOnly, PrivateLookupOnly, CompileRejected bool
	Steps                                                      []r43SStep
	ExpectedGame, ExpectedLegacy                               []r43SValue
}
type r43SOracle struct {
	SchemaVersion                       int
	Policy                              string
	Cases, ConsumerCases, FiniteSources []r43SC
	SnapshotCases                       r42SnapshotCase
}

func r43SInput(t testing.TB) r43SOracle {
	t.Helper()
	p := filepath.Join("..", "..", "..", "tmp", "r43-game-ribb-scalars-20261029", "a", "cpu-expected-r1.json")
	st, err := os.Stat(p)
	if err != nil || st.Size() != 1988988 || st.ModTime().UnixNano() != 1793267677970532100 {
		t.Fatal("R43独立CPU来源", err)
	}
	b, err := os.ReadFile(p)
	var o r43SOracle
	if err != nil || json.Unmarshal(b, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r43-game-ribb-scalars-independent-r0" || len(o.Cases) != 29 || len(o.ConsumerCases) != 16 {
		t.Fatal("R43独立CPU表格式", err)
	}
	return o
}
func r43SFind(t testing.TB, cs []r43SC, id string) r43SC {
	t.Helper()
	for _, c := range cs {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("冻结表缺项", id)
	return r43SC{}
}
func r43SRaw(t testing.TB, c r43SC) []byte {
	t.Helper()
	return r42VRaw(t, r42VC{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: c.Bytes})
}
func r43SCompile(t testing.TB, c r43SC) (*RibbonDefinition, []byte) {
	t.Helper()
	return r42VCompile(t, r42VC{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: c.Bytes})
}
func r43SFloat(t testing.TB, v float32, class string, word *uint32) {
	t.Helper()
	ok := false
	switch class {
	case "NaN":
		ok = math.IsNaN(float64(v))
	case "+Inf":
		ok = math.IsInf(float64(v), 1)
	case "-Inf":
		ok = math.IsInf(float64(v), -1)
	case "finite":
		ok = word != nil && math.Float32bits(v) == *word
	}
	if !ok {
		t.Fatalf("独立f32/分类不符：got=%08x class=%s word=%v", math.Float32bits(v), class, word)
	}
}
func r43SMath(t testing.TB, c r43SC) {
	t.Helper()
	var tr *classicTrack
	var seqs []ClassicSequenceInfo
	periods := c.Periods
	if c.InternalArithmeticOnly {
		// 32位极值仅对应已交signed减法/逐f32叶；不冒公开raw合法准入。
		tr = &classicTrack{global: c.GlobalSequence, interpolation: c.Interpolation, dimensions: 1, compiledCount: len(c.Keys)}
		for _, k := range c.Keys {
			tr.keys = append(tr.keys, TrackKey{Frame: int32(k[0]), Value: [4]float32{float32(k[1])}, InTan: [4]float32{float32(k[2])}, OutTan: [4]float32{float32(k[3])}})
		}
		for _, sq := range c.Sequences {
			seqs = append(seqs, ClassicSequenceInfo{Start: sq[0], End: sq[1], Compiled: true})
			tr.windows = append(tr.windows, TrackWindow{Count: len(tr.keys)})
		}
	} else {
		d, _ := r43SCompile(t, c)
		slot := map[string]int{"KRHA": 1, "KRHB": 2, "KRAL": 5}[c.TrackTag]
		tr, seqs, periods = d.emitters[0].tracks[slot], d.sequences, d.globals
	}
	hint, held := c.InitialHint, c.InitialValue
	legacyHint, legacyHeld := c.InitialHint, c.InitialValue
	for i, st := range c.Steps {
		want := c.ExpectedGame[i]
		cc := ribbonController{sequence: st.Time.Sequence, frame: st.Time.FrameMS, globals: st.GlobalPhases, previewGlobal: math.MaxUint32}
		if st.ScalarPreF {
			cc.flags = 1
		}
		if tr != nil && tr.compiledCount != 0 {
			probe := hint
			_, _, ratio, count, _ := ribbonGameScalarPair(tr, cc, seqs, periods, &probe)
			if probe != want.Hint || count != want.Count || math.Float32bits(ratio) != want.RatioBits {
				t.Fatal("独立pair/hint/逐f32 ratio", c.ID, i, probe, count, math.Float32bits(ratio), want)
			}
		}
		v, write := ribbonGameScalar(tr, cc, seqs, periods, &hint)
		if hint != want.Hint || write != want.Write {
			t.Fatal("三scalar lookup/F/no-write", c.ID, i, hint, write, want)
		}
		if write {
			r43SFloat(t, v, want.ValueClass, want.ValueBits)
			held = v
			if want.Alpha != nil {
				byteValue := ribbonGameAlphaByte(v)
				if want.Alpha.Error != "" {
					current, ok := r53R43Override(t, c.ID, i)
					if !ok || !current.Accepted || current.Error != "" || byteValue != current.AlphaByte {
						t.Fatal("R53当前低字节与独立覆盖不同", c.ID, byteValue, current)
					}
				} else if want.Alpha.Byte == nil || byteValue != *want.Alpha.Byte {
					t.Fatal("Game两次f32及低8位", c.ID, byteValue, want.Alpha)
				}
			}
		}
		r43SFloat(t, held, want.HeldValueClass, want.HeldValueBits)
		// finite域内核旧调用者，派生IEEE不送入旧扩展数叶；Legacy异常转换也不借此扩资格。
		if !strings.HasPrefix(c.ID, "ieee_") {
			lv, _, lw := ribbonSample(tr, cc.sequence, cc.frame, cc.globals, periods, seqs, st.ScalarPreF, false, &legacyHint)
			old := c.ExpectedLegacy[i]
			if lw != old.Write || legacyHint != old.Hint {
				t.Fatal("Legacy caller变化", c.ID, i, lw, legacyHint, old)
			}
			if lw {
				legacyHeld = lv[0]
			}
			r43SFloat(t, legacyHeld, old.HeldValueClass, old.HeldValueBits)
		}
	}
}
func r43SExpected(t testing.TB, s *RibbonModelState, w r43SRing) {
	t.Helper()
	snap := r16Snapshot(t, s)
	e, err := snap.Emitter(0)
	if err != nil || e.Head != w.Head || e.Tail != w.Tail || e.IndexCount != w.IndexCount || e.VertexCount != w.VertexCount || e.RuntimeFlags != w.RuntimeFlags || e.PackedARGB != w.PackedARGB || s.rings[0].ready != w.Ready || s.rings[0].lastTick != w.LastTick {
		t.Fatal("三scalar完整环目录/ARGB", e, w, err)
	}
	r43SFloat(t, s.rings[0].above, w.AboveClass, w.AboveBits)
	r43SFloat(t, s.rings[0].below, w.BelowClass, w.BelowBits)
	if len(w.Vertices) != int(e.VertexCount) {
		t.Fatal("独立全槽目录不完整")
	}
	for i, want := range w.Vertices {
		v, err := snap.Vertex(0, uint32(i))
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 3; j++ {
			r43SFloat(t, v.Position[j], want.PositionClasses[j], want.PositionBits[j])
		}
		for j := 0; j < 2; j++ {
			if math.Float32bits(v.UV[j]) != want.UVBits[j] {
				t.Fatal("独立全槽UV", i, j, v, want)
			}
		}
	}
	for i := uint32(0); i < e.IndexCount; i++ {
		v, err := snap.Index(0, i)
		if err != nil || v != w.WORD[i] {
			t.Fatal("独立WORD", i, v, err)
		}
	}
	if !reflect.DeepEqual(s.rings[0].ages, w.Ages) {
		t.Fatal("独立全部年龄", s.rings[0].ages, w.Ages)
	}
}

func r43SPublish(t testing.TB, c r43SC, domain RIBBScalarDomain, node ClassicNodeDomain) *RibbonModelState {
	t.Helper()
	d, raw := r43SCompile(t, c)
	s := r16New(t, d)
	var particles *PRE2System
	if c.HasPRE2 {
		pd, err := CompilePRE2Game(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		particles = r13System(t)
		tx, _ := r13Process(t, 1).Begin()
		if err = particles.RegisterPrototype(1, pd, tx); err == nil {
			err = particles.CloneInstance(PRE2ModelKey{"r16", 1, 1}, 1, tx)
		}
		if err != nil {
			tx.Abort()
			t.Fatal(err)
		}
		tx.Commit()
	}
	for i, st := range c.Steps {
		candidate := r16Candidate(t, s, uint64(i+1), 1)
		if i == 0 {
			seq, fr, speed := int32(0), st.FrameMS, float32(0)
			if err := candidate.SetPlayback(ModelPlaybackInput{Sequence: &seq, FrameMS: &fr, Speed: &speed}); err != nil {
				t.Fatal(err)
			}
		} else if st.FrameMS != s.controller.frame {
			fr := st.FrameMS
			if err := candidate.SetPlayback(ModelPlaybackInput{FrameMS: &fr}); err != nil {
				t.Fatal(err)
			}
		}
		if err := candidate.AdvanceAnimation(ModelAnimationInput{IncrementMS: &st.IncrementMS}); err != nil {
			t.Fatal(err)
		}
		if got := candidate.next.controller.flags&1 != 0; got != st.ScalarPreF {
			t.Fatal("实际preF与冻结输入不同", c.ID, i, got, st.ScalarPreF)
		}
		tickCalls := 0
		hooks := ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { tickCalls++; return st.TickMS, nil }}
		if particles != nil {
			stamp := r16Stamp(uint64(i + 1))
			ps := PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: uint64(i + 1), PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
			var err error
			particles, err = particles.BeginStep(ps)
			if err != nil {
				t.Fatal(err)
			}
			if err = particles.Step(float32(st.IncrementMS) * .001); err != nil {
				t.Fatal(err)
			}
			hooks.PublishPRE2Node = func(n *ModelNodePublication) error { return particles.PublishModelNode(PRE2ModelKey{"r16", 1, 1}, n) }
		}
		want := st.ExpectedLegacy
		if domain == RIBBScalarGame {
			want = st.ExpectedGame
			if node == ClassicNodeGameArithmetic {
				want = st.ExpectedNode1Game
			}
		}
		oldDigest, oldRing, oldPublication := s.digest, s.rings[0].hash(), s.publication
		var current r53AlphaOverride
		overridden := false
		if domain == RIBBScalarGame {
			current, overridden = r53R43Override(t, c.ID, i)
			if overridden {
				if want.Error != "ErrRibbonUnsupported" {
					t.Fatal("R53覆盖的旧错误step不同", c.ID, i)
				}
				want.Error, want.Accepted, want.BeforeTick = current.Error, current.Accepted, current.BeforeTick
			}
		}
		in := ModelPoseInput{InstanceWorld: st.WorldWar3, NodeDomain: node, RibbonVisibilityDomain: RIBBVisibilityGame, RibbonScalarDomain: domain}
		err := candidate.Publish(in, hooks)
		if want.Error != "" {
			if !errors.Is(err, ErrRibbonUnsupported) || tickCalls != 0 || !want.BeforeTick || want.Accepted {
				t.Fatal("实际write/insert前受控边界", c.ID, i, err, tickCalls)
			}
			if _, _, err = candidate.Freeze(); !errors.Is(err, ErrRibbonUnsupported) {
				t.Fatal("失败候选仍能Freeze", err)
			}
			candidate.Abort()
			if s.digest != oldDigest || s.rings[0].hash() != oldRing || s.publication != oldPublication {
				t.Fatal("失败污染旧root/publication/hint")
			}
			// 首次受控失败没有成功pose来建立F1；不将表中后续纯数学续态冒公开冷F1。
			return s
		}
		if err != nil || tickCalls != 1 {
			t.Fatal("真实scalar Publish", c.ID, i, err, tickCalls)
		}
		var pub *ModelPublication
		s, pub, err = candidate.Freeze()
		if err != nil || pub.Info().RibbonScalarDomain != domain || pub.Info().RibbonVisibilityDomain != RIBBVisibilityGame {
			t.Fatal("publication丢独立域", err)
		}
		if c.HasGeometry {
			mesh, err := CompileClassic(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = mesh.NewSampler().Sample(pub.ClassicInput(255)); err != nil {
				t.Fatal("同pose的GEOS消费者", err)
			}
		}
		if overridden {
			if uint32(tickCalls) != current.TickCalls {
				t.Fatal("R53新接纳step的实际Tick次数", tickCalls)
			}
			r53CheckR43Publication(t, s, current)
		} else {
			r43SExpected(t, s, want)
		}
	}
	return s
}

func TestR43GameRIBBScalarExecutionAndClosure(t *testing.T) {
	o := r43SInput(t)
	mathCases := func(tb testing.TB, ids ...string) {
		for _, id := range ids {
			r43SMath(tb, r43SFind(tb, o.Cases, id))
		}
	}
	t.Run("explicit_scalar_policy_source_kind_and_domain_independence", func(t *testing.T) {
		c := r43SFind(t, o.ConsumerCases, "plain_hermite")
		d, raw := r43SCompile(t, c)
		q, err := QuoteRibbonCompile(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}, 1<<28)
		if err != nil {
			t.Fatal(err)
		}
		legacy, err := CompileRibbon(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		if err != nil || legacy.Info() != d.Info() {
			t.Fatal("仅执行域不得拆物理typed", err)
		}
		if (ModelPoseInput{}).RibbonScalarDomain != RIBBScalarLegacy {
			t.Fatal("低层零值不是Legacy")
		}
		// 域1只代表已审普通kind4；不能从Node.Flags、Target或F猜loader flags&4。
		r43SPublish(t, c, RIBBScalarGame, ClassicNodeLegacy)
		r43SPublish(t, c, RIBBScalarGame, ClassicNodeGameArithmetic)
		r43SPublish(t, c, RIBBScalarLegacy, ClassicNodeLegacy)
		for _, domain := range []RIBBScalarDomain{RIBBScalarLegacy, RIBBScalarGame} {
			if !validRIBBScalarDomain(domain) {
				t.Fatal("合法显式域被拒")
			}
		}
		if validRIBBScalarDomain(2) {
			t.Fatal("未知域被接纳")
		}
	})
	t.Run("missing_compiled_zero_local_empty_and_default_zero", func(t *testing.T) {
		mathCases(t, "missing", "no_sequences", "no_sequences_global", "local_empty")
		c := r43SFind(t, o.Cases, "zero_wire")
		raw := r43SRaw(t, c)
		opt := ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}
		q, err := QuoteRibbonCompile(raw, opt, 1<<28)
		if err == nil {
			_, err = CompileRibbonGame(raw, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		}
		if err == nil || !strings.Contains(err.Error(), "KRHA") || !strings.Contains(err.Error(), "关键帧数量 0") {
			t.Fatal("公开零key保原parser负断言，不冒原生整资产拒绝", err)
		}
		// 无SEQ的合法非空wire形成compiled0，真实两pose分别F0/F1均保静态64而非默认1/0。
		for _, id := range []string{"no_sequences", "no_sequences_global"} {
			d, _ := r43SCompile(t, r43SFind(t, o.Cases, id))
			s := r16New(t, d)
			for i := 0; i < 2; i++ {
				c := r16Candidate(t, s, uint64(i+1), 1)
				in := r16Pose(float32(i * 32))
				in.RibbonScalarDomain = RIBBScalarGame
				if err := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return uint32(i * 250), nil }}); err != nil {
					t.Fatal(err)
				}
				var err error
				s, _, err = c.Freeze()
				if err != nil || s.rings[0].above != 64 || s.rings[0].trackCache != ([6]int{}) || s.controller.flags&1 == 0 {
					t.Fatal("compiled0不应lookup/覆盖静态", id, err)
				}
			}
		}
	})
	t.Run("single_key_lookup_before_f_no_write", func(t *testing.T) {
		// lookup_f1只隔离已交调用者的先lookup后F门，不冒new→clone→first公开冷F1。
		mathCases(t, "single_one", "single_zero", "single_nonzero_first", "single_nonzero_first_lookup_f1", "alpha_bad_single_f1_no_write")
		r43SPublish(t, r43SFind(t, o.ConsumerCases, "plain_single"), RIBBScalarGame, ClassicNodeLegacy)
		// 仅核私有caller的no-write转换边界；MAX单键首次F0现写0，不伪造公开冷F1。
		d, _ := r43SCompile(t, r43SFind(t, o.Cases, "alpha_bad_single_f1_no_write"))
		r := newRibbonRing(d.emitters[0].public)
		r.argb = 0x55abcdef
		r.trackCache[5] = 7
		r.publishProperties(d.emitters[0], ribbonController{sequence: 0, frame: 1, flags: 1}, d.sequences, d.globals, RIBBVisibilityGame, RIBBScalarGame, RIBBTextureSlotLegacy)
		if r.argb != 0x55abcdef || r.trackCache[5] != 0 {
			t.Fatal("单键先lookup而F1不做KRAL量化")
		}
	})
	t.Run("local_hint_history_and_pref_reset", func(t *testing.T) { mathCases(t, "local_history") })
	t.Run("global_actual_phase_history_ignores_pref", func(t *testing.T) { mathCases(t, "global_history") })
	t.Run("fallback_delta_signed_wrap_and_den_zero", func(t *testing.T) { mathCases(t, "before_first", "signed_wrap", "den_zero") })
	t.Run("f32_ratio_linear_and_mode0", func(t *testing.T) { mathCases(t, "linear_rounding", "mode0") })
	t.Run("hermite_right_slot_and_bezier_horner", func(t *testing.T) { mathCases(t, "hermite", "bezier") })
	t.Run("alpha_f32_quantization_and_actual_consumer_boundaries", func(t *testing.T) {
		mathCases(t, "alpha_midpoint", "alpha_one", "alpha_negative_in_domain", "alpha_wrap", "alpha_unsigned_upper", "alpha_negative_q", "alpha_infinite_q", "ieee_positive", "ieee_negative", "ieee_nan")
		for _, c := range o.FiniteSources {
			raw := r43SRaw(t, c)
			opt := ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}
			q, err := QuoteRibbonCompile(raw, opt, 1<<28)
			if err == nil {
				_, err = CompileRibbonGame(raw, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
			}
			if err == nil {
				t.Fatal("原source finite门被放宽", c.ID)
			}
		}
		for _, id := range []string{"plain_alpha_write_error", "mixed_alpha_write_error"} {
			r43SPublish(t, r43SFind(t, o.ConsumerCases, id), RIBBScalarGame, ClassicNodeLegacy)
		}
		// 同一有限wire：Node0真实dt0 insert前拒；Node1保IEEE；hidden有旧尾则不提前拒。
		r43SPublish(t, r43SFind(t, o.ConsumerCases, "height_ieee"), RIBBScalarGame, ClassicNodeLegacy)
		r43SPublish(t, r43SFind(t, o.ConsumerCases, "height_ieee"), RIBBScalarGame, ClassicNodeGameArithmetic)
		r43SPublish(t, r43SFind(t, o.ConsumerCases, "height_hidden_old_tail"), RIBBScalarGame, ClassicNodeLegacy)
	})
	t.Run("three_pose_height_geometry_and_argb_publication", func(t *testing.T) {
		for _, c := range o.ConsumerCases[:12] {
			r43SPublish(t, c, RIBBScalarGame, ClassicNodeLegacy)
			r43SPublish(t, c, RIBBScalarLegacy, ClassicNodeLegacy)
		}
	})
	t.Run("binding_before_side_effects_cow_abort_and_prototype", func(t *testing.T) {
		d, _ := r43SCompile(t, r43SFind(t, o.ConsumerCases, "plain_hermite"))
		s := r16New(t, d)
		old, ring := s.digest, s.rings[0]
		in := r16Pose(0)
		in.RibbonScalarDomain = 2
		calls := 0
		c := r16Candidate(t, s, 1, 1)
		if err := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls++; return 0, nil }}); err == nil || calls != 0 || c.calls != 0 || c.ringsOwned || c.next.nodeDomainBound || c.next.visibilityDomainBound || c.next.ribbonVisibilityDomainBound || c.next.ribbonScalarDomainBound {
			t.Fatal("坏scalar域必须早于全部绑定/COW/hint/hook", err)
		}
		c.Abort()
		c = r16Candidate(t, s, 1, 1)
		in.RibbonScalarDomain = RIBBScalarGame
		failure := errors.New("受控tick错误")
		if err := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, failure }}); !errors.Is(err, failure) {
			t.Fatal(err)
		}
		if !c.ringsOwned || c.next.rings[0] == ring || !c.next.ribbonScalarDomainBound || s.ribbonScalarDomainBound {
			t.Fatal("首次bind/COW不在候选内")
		}
		if _, _, err := c.Freeze(); !errors.Is(err, failure) {
			t.Fatal("失败候选可Freeze", err)
		}
		c.Abort()
		if s.digest != old || s.rings[0] != ring || s.rings[0].trackCache != ([6]int{}) || s.ribbonScalarDomainBound {
			t.Fatal("失败污染prototype")
		}
		for _, domain := range []RIBBScalarDomain{RIBBScalarLegacy, RIBBScalarGame} {
			bound := r43SPublish(t, r43SFind(t, o.ConsumerCases, "plain_default"), domain, ClassicNodeLegacy)
			c = r16Candidate(t, bound, 9, 1)
			in.RibbonVisibilityDomain = RIBBVisibilityGame
			in.RibbonScalarDomain = 1 - domain
			if err := c.Publish(in, ModelPublishHooks{}); err == nil || c.calls != 0 || c.ringsOwned {
				t.Fatal("已绑包括Legacy0不得换域", domain, err)
			}
			c.Abort()
		}
	})
	t.Run("native_clone_zero_hints_warm_and_no_pose_freeze", func(t *testing.T) {
		s := r43SPublish(t, r43SFind(t, o.ConsumerCases, "mixed_single"), RIBBScalarGame, ClassicNodeLegacy)
		before := s.digest
		// 内部中间态只核既有Clone六槽reset；不冒节点持久hint的新资格。
		copyState := *s
		copyState.rings = ribbonCopy(s.rings)
		copyState.rings[0] = s.rings[0].clone()
		copyState.rings[0].trackCache = [6]int{1, 2, 3, 4, 5, 6}
		copyState.digest = copyState.hash()
		clone, err := copyState.CloneNative(RibbonModelKey{"r16", 9, 2}, 1000, r16Budget())
		if err != nil || !clone.ribbonScalarDomainBound || clone.ribbonScalarDomain != RIBBScalarGame || clone.controller.flags&1 != 0 || clone.rings[0].trackCache != ([6]int{}) || s.WarmClone() != s {
			t.Fatal("NativeClone/暖态域与六cache", err)
		}
		c := r16Candidate(t, s, 9, 0)
		warm, pub, err := c.Freeze()
		if err != nil || warm.rings[0] != s.rings[0] || pub.Info().RibbonScalarDomain != RIBBScalarGame || s.digest != before {
			t.Fatal("无pose Freeze重采样或回写", err)
		}
		d, _ := r43SCompile(t, r43SFind(t, o.ConsumerCases, "mixed_default"))
		cold := r16New(t, d)
		c = r16Candidate(t, cold, 1, 0)
		frozen, pub, err := c.Freeze()
		if err != nil || frozen.ribbonScalarDomainBound || pub.Info().RibbonScalarDomain != RIBBScalarLegacy || pub.Info().PosePublished || frozen.controller.flags&1 != 0 || frozen.rings[0] != cold.rings[0] {
			t.Fatal("010无pose不得预绑或造F1", err)
		}
	})
	t.Run("logical_source_publication_snapshot_and_cold010", func(t *testing.T) {
		s := r43SPublish(t, r43SFind(t, o.ConsumerCases, "plain_default"), RIBBScalarGame, ClassicNodeLegacy)
		m, err := r16Snapshot(t, s).Model(0)
		if err != nil || m.RibbonScalarDomain != RIBBScalarGame || s.publication.Info().RibbonScalarDomain != RIBBScalarGame {
			t.Fatal("四carrier core三处未齐", err)
		}
		ring, clock := s.rings[0].hash(), s.clockHash()
		c := *s
		c.ribbonScalarDomainBound = false
		if c.hash() == s.digest || c.clockHash() != clock || c.rings[0].hash() != ring {
			t.Fatal("Game bound段/原clock/ring边界")
		}
		c.ribbonScalarDomain = RIBBScalarLegacy
		v := c.hash()
		c.ribbonScalarDomainBound = true
		if c.hash() != v {
			t.Fatal("Legacy追加新零段")
		}
		p := &ModelPublication{world: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}
		var stream bytes.Buffer
		put := func(v uint64) { _ = binary.Write(&stream, binary.LittleEndian, v) }
		put(0)
		legacyBody := append([]byte(nil), stream.Bytes()...)
		stream.WriteString("ribb-scalars/1\x00")
		put(1)
		put(0)
		put(0)
		for _, x := range [16]float32{0: 1, 5: 1, 10: 1, 15: 1} {
			put(uint64(math.Float32bits(x)))
		}
		gameWant := sha256.Sum256(stream.Bytes())
		stream.Reset()
		stream.Write(legacyBody)
		put(0)
		put(0)
		for _, x := range [16]float32{0: 1, 5: 1, 10: 1, 15: 1} {
			put(uint64(math.Float32bits(x)))
		}
		legacyWant := sha256.Sum256(stream.Bytes())
		p.rehash()
		if p.info.VisualKey != legacyWant {
			t.Fatal("Legacy原完整字流")
		}
		p.info.RibbonScalarDomain = RIBBScalarGame
		p.rehash()
		if p.info.VisualKey != gameWant {
			t.Fatal("raw15+LE64域/插段位置")
		}
		p.info.RibbonScalarDomain = RIBBScalarLegacy
		p.rehash()
		if p.info.VisualKey != legacyWant {
			t.Fatal("Legacy多写0")
		}
		ps := r42VSSystem(t, o.SnapshotCases)
		for _, x := range o.SnapshotCases.Cases {
			for _, ord := range x.BoundOrdinals {
				key := PRE2ModelKey{o.SnapshotCases.DocID, o.SnapshotCases.ModelIDs[ord-1], 1}
				if !ps.models[key].nodeDomainBound {
					r42VSHalf(t, ps, o.SnapshotCases, ord)
				}
			}
			full, err := ps.Snapshot(PRE2SnapshotInput{ps.stamp})
			if err != nil {
				t.Fatal(err)
			}
			view, err := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp})
			if err != nil {
				t.Fatal(err)
			}
			fd, vd := full.Info().Digest, view.Info().Digest
			if hex.EncodeToString(fd[:]) != x.FullDigest || hex.EncodeToString(vd[:]) != x.RenderDigest || !reflect.DeepEqual(r42VSIDs(t, full), x.DefaultIDs) || !reflect.DeepEqual(r42VSIDs(t, view), x.RenderIDs) || cap(view.emitters) != 2 {
				t.Fatal("R43不得改Dfull/条件mode/完整预算", x.ID)
			}
		}
	})
	t.Run("actual_layout_quotes_and_linear_work", func(t *testing.T) {
		for _, x := range []struct {
			id   string
			work uint64
		}{{"plain_default", 512}, {"plain_single", 536}, {"plain_hermite", 560}} {
			d, _ := r43SCompile(t, r43SFind(t, o.ConsumerCases, x.id))
			if q, err := d.QuoteScalarWork(RIBBScalarGame); err != nil || q != x.work {
				t.Fatal("逐emitter三slot报价", x.id, q, err)
			}
			if q, err := d.QuoteScalarWork(RIBBScalarLegacy); err != nil || q != 0 {
				t.Fatal(q, err)
			}
			if _, err := d.QuoteScalarWork(2); err == nil {
				t.Fatal("未知报价域")
			}
		}
		var nilDefinition *RibbonDefinition
		if _, err := nilDefinition.QuoteScalarWork(RIBBScalarGame); err == nil {
			t.Fatal("nil报价")
		}
		d, _ := r43SCompile(t, r43SFind(t, o.Cases, "no_sequences"))
		if q, err := d.QuoteScalarWork(RIBBScalarGame); err != nil || q != 512 {
			t.Fatal("compiled0不按raw扣K", q, err)
		}
		d, _ = r43SCompile(t, r43SFind(t, o.ConsumerCases, "plain_hermite"))
		d.emitters = append(d.emitters, d.emitters[0])
		if q, err := d.QuoteScalarWork(RIBBScalarGame); err != nil || q != 992 {
			t.Fatal("共享指针不能去重", q, err)
		}
		// 只隔离metadata乘加溢出，不冒公开wire容量或轨道准入。
		d.emitters[0].tracks[1].compiledCount = math.MaxInt
		if _, err := d.QuoteScalarWork(RIBBScalarGame); !errors.Is(err, ErrRibbonBudget) {
			t.Fatal("报价溢出", err)
		}
		d, _ = r43SCompile(t, r43SFind(t, o.ConsumerCases, "plain_hermite"))
		q, err := QuoteNewRibbonModel(d)
		if err != nil || q.RetainedUpper != 1608 || q.FrozenPeakUpper != 1704 || q.WorkspacePeakUpper != 7040 || q.RuntimePeakUpper != 8648 || q.AdditionalPeakUpper != 17392 || q.WorkStepsUpper != 1072 {
			t.Fatal("完整创建峰值", q, err)
		}
		ps := r42VSSystem(t, o.SnapshotCases)
		r42VSHalf(t, ps, o.SnapshotCases, 2)
		ps.options.Budget.MaxSnapshotBytes = 663
		if _, err := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp}); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("窄冻结不能省完整预算", err)
		}
		ps.options.Budget.MaxSnapshotBytes = 664
		if view, err := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp}); err != nil || cap(view.emitters) != 2 || view.EmitterCount() != 1 {
			t.Fatal("完整预算恰好", err)
		}
		if unsafe.Sizeof(RibbonModelState{}) != 288 || unsafe.Sizeof(ModelPublicationInfo{}) != 368 || unsafe.Sizeof(ModelPublication{}) != 552 || unsafe.Sizeof(ModelPoseInput{}) != 112 || unsafe.Sizeof(RibbonModelSnapshot{}) != 160 || unsafe.Sizeof(ribbonRing{}) != 280 {
			t.Fatal("实际layout改变原完整峰值")
		}
		if unsafe.Offsetof(RibbonModelState{}.ribbonScalarDomain) != 282 || unsafe.Offsetof(RibbonModelState{}.ribbonScalarDomainBound) != 283 || unsafe.Offsetof(ModelPublicationInfo{}.RibbonScalarDomain) != 165 || unsafe.Offsetof(ModelPoseInput{}.RibbonScalarDomain) != 3 || unsafe.Offsetof(RibbonModelSnapshot{}.RibbonScalarDomain) != 156 {
			t.Fatal("新域未落既有padding")
		}
		t.Logf("实际sizeof state=%d/info=%d/publication=%d/pose=%d/snapshot=%d/ring=%d", unsafe.Sizeof(RibbonModelState{}), unsafe.Sizeof(ModelPublicationInfo{}), unsafe.Sizeof(ModelPublication{}), unsafe.Sizeof(ModelPoseInput{}), unsafe.Sizeof(RibbonModelSnapshot{}), unsafe.Sizeof(ribbonRing{}))
		t.Logf("实际offset state Node=%d/Bound=%d/PV=%d/Bound=%d/RV=%d/Bound=%d/RS=%d/Bound=%d", unsafe.Offsetof(RibbonModelState{}.nodeDomain), unsafe.Offsetof(RibbonModelState{}.nodeDomainBound), unsafe.Offsetof(RibbonModelState{}.visibilityDomain), unsafe.Offsetof(RibbonModelState{}.visibilityDomainBound), unsafe.Offsetof(RibbonModelState{}.ribbonVisibilityDomain), unsafe.Offsetof(RibbonModelState{}.ribbonVisibilityDomainBound), unsafe.Offsetof(RibbonModelState{}.ribbonScalarDomain), unsafe.Offsetof(RibbonModelState{}.ribbonScalarDomainBound))
		t.Logf("实际offset info Node=%d/PV=%d/RV=%d/RS=%d/Sequence=%d; pose PV=%d/RV=%d/Node=%d/RS=%d/World=%d", unsafe.Offsetof(ModelPublicationInfo{}.NodeDomain), unsafe.Offsetof(ModelPublicationInfo{}.VisibilityDomain), unsafe.Offsetof(ModelPublicationInfo{}.RibbonVisibilityDomain), unsafe.Offsetof(ModelPublicationInfo{}.RibbonScalarDomain), unsafe.Offsetof(ModelPublicationInfo{}.Sequence), unsafe.Offsetof(ModelPoseInput{}.VisibilityDomain), unsafe.Offsetof(ModelPoseInput{}.RibbonVisibilityDomain), unsafe.Offsetof(ModelPoseInput{}.NodeDomain), unsafe.Offsetof(ModelPoseInput{}.RibbonScalarDomain), unsafe.Offsetof(ModelPoseInput{}.InstanceWorld))
		t.Logf("实际offset snapshot Node=%d/PV=%d/RV=%d/EmitterFirst=%d/PubDigest=%d/RS=%d", unsafe.Offsetof(RibbonModelSnapshot{}.NodeDomain), unsafe.Offsetof(RibbonModelSnapshot{}.VisibilityDomain), unsafe.Offsetof(RibbonModelSnapshot{}.RibbonVisibilityDomain), unsafe.Offsetof(RibbonModelSnapshot{}.EmitterFirst), unsafe.Offsetof(RibbonModelSnapshot{}.PublicationDigest), unsafe.Offsetof(RibbonModelSnapshot{}.RibbonScalarDomain))
		// Clone/两次publication与old-root峰值沿根已选R16预算八个slash leaf完整回归，不缩预算。
	})
}
