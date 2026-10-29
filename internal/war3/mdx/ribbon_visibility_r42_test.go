package mdx

import (
	"bytes"
	"encoding/base64"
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

type r42VS struct {
	Time                         ClassicTime
	GlobalPhases                 []uint32
	VisibilityPreF               bool
	TickMS                       uint32
	IncrementMS, FrameMS         int32
	WorldWar3, World             [16]float32
	ExpectedGame, ExpectedLegacy r42RingExpected
}
type r42ValueExpected struct {
	Hint, Count    int
	RatioBits      uint32
	Write, Visible bool
	ValueClass     string
	ValueBits      *uint32
}
type r42RingExpected struct {
	Visible, Ready                                              bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags, LastTick uint32
	WORD                                                        []uint16
	Vertices                                                    []RibbonVertex
	Ages                                                        []float32
}
type r42VC struct {
	ID, SourceBase64                                        string
	Format                                                  ClassicFormat
	Bytes                                                   int
	HasGeometry, HasPRE2, HasRibbon                         bool
	Keys                                                    [][4]float64
	Sequences                                               [][2]int32
	Periods                                                 []uint32
	Interpolation                                           uint32
	GlobalSequence                                          int32
	InitialHint                                             int
	InitialVisible, InternalArithmeticOnly, CompileRejected bool
	Steps                                                   []r42VS
	ExpectedGame, ExpectedLegacy                            []r42ValueExpected
}
type r42SnapshotExpected struct {
	ID, FullDigest, RenderDigest, FullStreamBase64, RenderModeStreamBase64 string
	BoundOrdinals                                                          []int
	DefaultIDs, RenderIDs                                                  []uint64
	ModeBytes, BudgetBytes                                                 int
}
type r42SnapshotCase struct {
	SourceBase64, DocID, DefinitionKey string
	Format                             ClassicFormat
	Bytes                              int
	Seed                               uint32
	PrototypeID                        PRE2PrototypeID
	ModelIDs                           []uint64
	Generation                         uint64
	Cases                              []r42SnapshotExpected
}
type r42VOracle struct {
	SchemaVersion        int
	Policy               string
	Cases, ConsumerCases []r42VC
	SnapshotCases        r42SnapshotCase
}

func r42VInput(t testing.TB) r42VOracle {
	t.Helper()
	p := filepath.Join("..", "..", "..", "tmp", "r42-game-ribb-visibility-20261029", "a", "cpu-expected-r0.json")
	info, e := os.Stat(p)
	if e != nil || info.Size() != 621992 || info.ModTime().UTC().UnixNano() != 1793252837434876400 {
		t.Fatal("R42独立CPU表来源", e)
	}
	b, e := os.ReadFile(p)
	var o r42VOracle
	if e != nil || json.Unmarshal(b, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r42-game-ribb-visibility-independent-r0" || len(o.Cases) != 19 || len(o.ConsumerCases) != 14 {
		t.Fatal("R42独立CPU表格式", e)
	}
	return o
}
func r42VFind(t testing.TB, cs []r42VC, id string) r42VC {
	t.Helper()
	for _, c := range cs {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("冻结表缺case", id)
	return r42VC{}
}
func r42VRaw(t testing.TB, c r42VC) []byte {
	t.Helper()
	b, e := base64.StdEncoding.Strict().DecodeString(c.SourceBase64)
	if e != nil || len(b) != c.Bytes || c.Format != ClassicBinaryMDX || !bytes.HasPrefix(b, []byte("MDLX")) {
		t.Fatal("R42合法wire不完整", c.ID, e)
	}
	return b
}
func r42VCompile(t testing.TB, c r42VC) (*RibbonDefinition, []byte) {
	t.Helper()
	b := r42VRaw(t, c)
	opt := ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}
	q, e := QuoteRibbonCompile(b, opt, 1<<28)
	if e != nil {
		t.Fatal("合法RIBB未过报价", c.ID, e)
	}
	d, e := CompileRibbonGame(b, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
	if e != nil || d.Info().EmitterCount != 1 || !d.Info().FullControllerMode {
		t.Fatal("合法RIBB未达full消费者", c.ID, e)
	}
	return d, b
}
func r42VMath(t testing.TB, c r42VC) {
	t.Helper()
	var track *classicTrack
	var seqs []ClassicSequenceInfo
	periods := c.Periods
	if c.InternalArithmeticOnly {
		// signed极值仅隔离汇编32位回绕/逐f32，不冒公开raw准入。
		track = &classicTrack{global: c.GlobalSequence, interpolation: c.Interpolation, dimensions: 1, compiledCount: len(c.Keys)}
		for _, k := range c.Keys {
			track.keys = append(track.keys, TrackKey{Frame: int32(k[0]), Value: [4]float32{float32(k[1])}, InTan: [4]float32{float32(k[2])}, OutTan: [4]float32{float32(k[3])}})
		}
		for _, s := range c.Sequences {
			seqs = append(seqs, ClassicSequenceInfo{Start: s[0], End: s[1], Compiled: true})
			track.windows = append(track.windows, TrackWindow{Count: len(track.keys)})
		}
	} else {
		d, _ := r42VCompile(t, c)
		track = d.emitters[0].tracks[0]
		seqs = d.sequences
		periods = d.globals
	}
	hint := c.InitialHint
	visible := c.InitialVisible
	for i, st := range c.Steps {
		want := c.ExpectedGame[i]
		cc := ribbonController{sequence: st.Time.Sequence, frame: st.Time.FrameMS, globals: st.GlobalPhases, previewGlobal: math.MaxUint32}
		if st.VisibilityPreF {
			cc.flags = 1
		}
		if track != nil && track.compiledCount != 0 {
			probe := hint
			_, _, ratio, count, _ := ribbonGameVisibilityPair(track, cc, seqs, periods, &probe)
			if count != want.Count || math.Float32bits(ratio) != want.RatioBits || probe != want.Hint {
				t.Fatal("独立pair/ratio/hint", c.ID, i, count, math.Float32bits(ratio), probe, want)
			}
		}
		v, w := ribbonGameVisibility(track, cc, seqs, periods, &hint)
		if w {
			visible = v > 0
		}
		if hint != want.Hint || w != want.Write || visible != want.Visible {
			t.Fatal("KRVS lookup/F/write", c.ID, i, hint, w, visible, want)
		}
		if w {
			switch want.ValueClass {
			case "NaN":
				if !math.IsNaN(float64(v)) {
					t.Fatal("应为派生NaN", c.ID, v)
				}
			case "+Inf":
				if !math.IsInf(float64(v), 1) {
					t.Fatal("应为派生+Inf", c.ID, v)
				}
			case "-Inf":
				if !math.IsInf(float64(v), -1) {
					t.Fatal("应为派生-Inf", c.ID, v)
				}
			default:
				if want.ValueBits == nil || math.Float32bits(v) != *want.ValueBits {
					t.Fatal("KRVS逐f32", c.ID, i, math.Float32bits(v), want)
				}
			}
		}
	}
}
func r42VExpected(t testing.TB, s *RibbonModelState, w r42RingExpected) {
	t.Helper()
	snap := r16Snapshot(t, s)
	e, err := snap.Emitter(0)
	if err != nil || e.Head != w.Head || e.Tail != w.Tail || e.IndexCount != w.IndexCount || e.VertexCount != w.VertexCount || e.RuntimeFlags != w.RuntimeFlags || s.rings[0].ready != w.Ready || s.rings[0].lastTick != w.LastTick {
		t.Fatal("原环目录/门", e, w, err)
	}
	for i := uint32(0); i < e.VertexCount; i++ {
		v, err := snap.Vertex(0, i)
		if err != nil || v != w.Vertices[i] {
			t.Fatal("独立全槽顶点/UV", i, v, w.Vertices[i], err)
		}
	}
	for i := uint32(0); i < e.IndexCount; i++ {
		v, err := snap.Index(0, i)
		if err != nil || v != w.WORD[i] {
			t.Fatal("独立原WORD", i, v, err)
		}
	}
	if !reflect.DeepEqual(s.rings[0].ages, w.Ages) {
		t.Fatal("独立原环年龄", s.rings[0].ages, w.Ages)
	}
}
func r42VPublish(t testing.TB, c r42VC, domain RIBBVisibilityDomain, nodeDomain ClassicNodeDomain) *RibbonModelState {
	t.Helper()
	d, raw := r42VCompile(t, c)
	s := r16New(t, d)
	var particles *PRE2System
	if c.HasPRE2 {
		pd, e := CompilePRE2Game(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		particles = r13System(t)
		tx, _ := r13Process(t, 1).Begin()
		if e = particles.RegisterPrototype(1, pd, tx); e == nil {
			e = particles.CloneInstance(PRE2ModelKey{"r16", 1, 1}, 1, tx)
		}
		if e != nil {
			tx.Abort()
			t.Fatal(e)
		}
		tx.Commit()
	}
	for i, st := range c.Steps {
		candidate := r16Candidate(t, s, uint64(i+1), 1)
		if i == 0 {
			seq := int32(0)
			speed := float32(0)
			fr := st.FrameMS
			if e := candidate.SetPlayback(ModelPlaybackInput{Sequence: &seq, FrameMS: &fr, Speed: &speed}); e != nil {
				t.Fatal(e)
			}
		} else if st.FrameMS != s.controller.frame {
			fr := st.FrameMS
			if e := candidate.SetPlayback(ModelPlaybackInput{FrameMS: &fr}); e != nil {
				t.Fatal(e)
			}
		}
		if e := candidate.AdvanceAnimation(ModelAnimationInput{IncrementMS: &st.IncrementMS}); e != nil {
			t.Fatal(e)
		}
		hooks := ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return st.TickMS, nil }}
		if particles != nil {
			stamp := r16Stamp(uint64(i + 1))
			ps := PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: uint64(i + 1), PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
			var e error
			particles, e = particles.BeginStep(ps)
			if e != nil {
				t.Fatal(e)
			}
			if e = particles.Step(float32(st.IncrementMS) * .001); e != nil {
				t.Fatal(e)
			}
			hooks.PublishPRE2Node = func(n *ModelNodePublication) error {
				if i == 0 && n.flags&1 != 0 {
					t.Fatal("真实首次opaque不是F0")
				}
				return particles.PublishModelNode(PRE2ModelKey{"r16", 1, 1}, n)
			}
		}
		in := ModelPoseInput{InstanceWorld: st.WorldWar3, NodeDomain: nodeDomain, RibbonVisibilityDomain: domain}
		if e := candidate.Publish(in, hooks); e != nil {
			t.Fatal("真实Publish", c.ID, i, e)
		}
		var pub *ModelPublication
		var e error
		s, pub, e = candidate.Freeze()
		if e != nil {
			t.Fatal(e)
		}
		if pub.Info().RibbonVisibilityDomain != domain {
			t.Fatal("publication丢KRVS域")
		}
		if c.HasGeometry {
			mesh, e := CompileClassic(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8})
			if e != nil {
				t.Fatal("合法GEOS母本", e)
			}
			if _, e = mesh.NewSampler().Sample(pub.ClassicInput(255)); e != nil {
				t.Fatal("同publication的GEOS消费者", e)
			}
		}
		want := st.ExpectedLegacy
		if domain == RIBBVisibilityGame {
			want = st.ExpectedGame
		}
		r42VExpected(t, s, want)
	}
	return s
}
func r42VSSystem(t testing.TB, c r42SnapshotCase) *PRE2System {
	t.Helper()
	b, e := base64.StdEncoding.Strict().DecodeString(c.SourceBase64)
	if e != nil || len(b) != c.Bytes {
		t.Fatal(e)
	}
	d, e := CompilePRE2Game(b, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal("冷系统合法源", e)
	}
	key := d.Info().Key
	if hex.EncodeToString(key[:]) != c.DefinitionKey {
		t.Fatal("独立定义身份不符")
	}
	s, e := NewPRE2System(PRE2SystemOptions{Density: 1, Budget: PRE2Budget{MaxEmitters: 100, MaxParticles: 10000, MaxRuntimeBytes: 4 << 20, MaxSnapshotBytes: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	s, e = s.BeginStep(r13Stamp(c.DocID))
	if e != nil {
		t.Fatal(e)
	}
	tx, _ := r13Process(t, c.Seed).Begin()
	if e = s.RegisterPrototype(c.PrototypeID, d, tx); e != nil {
		t.Fatal(e)
	}
	for _, id := range c.ModelIDs {
		if e = s.CloneInstance(PRE2ModelKey{c.DocID, id, c.Generation}, c.PrototypeID, tx); e != nil {
			t.Fatal(e)
		}
	}
	if tx.Draws() != 6 {
		t.Fatal("冷构造不应省CRT")
	}
	tx.Commit()
	return s
}
func r42VSHalf(t testing.TB, s *PRE2System, c r42SnapshotCase, ordinal int) {
	t.Helper()
	key := PRE2ModelKey{c.DocID, c.ModelIDs[ordinal-1], c.Generation}
	in := PRE2PublishInput{Time: ClassicTime{Sequence: 0, FrameMS: 99}, ModelWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Deltas: []PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: 0}}}
	if e := s.PublishParams(key, in); !errors.Is(e, ErrPRE2Input) || s.models[key].published || !s.models[key].nodeDomainBound || !s.models[key].visibilityDomainBound {
		t.Fatal("真实半失败前置绑定", e)
	}
}
func r42VSIDs(t testing.TB, s *PRE2RenderSnapshot) []uint64 {
	t.Helper()
	ids := make([]uint64, 0, s.EmitterCount())
	for i := 0; i < s.EmitterCount(); i++ {
		e, err := s.Emitter(i)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, e.EmitterInstanceID)
	}
	return ids
}

func TestR42GameRIBBVisibilityExecutionAndClosure(t *testing.T) {
	o := r42VInput(t)
	mathCases := func(tb testing.TB, ids ...string) {
		for _, id := range ids {
			r42VMath(tb, r42VFind(tb, o.Cases, id))
		}
	}
	t.Run("explicit_policy_and_node_domain_independence", func(t *testing.T) {
		c := r42VFind(t, o.ConsumerCases, "plain_hermite")
		d, raw := r42VCompile(t, c)
		q, _ := QuoteRibbonCompile(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}, 1<<28)
		old, e := CompileRibbon(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		if e != nil || old.Info() != d.Info() {
			t.Fatal("执行域拆物理typed", e)
		}
		for _, nd := range []ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
			r42VPublish(t, c, RIBBVisibilityGame, nd)
		}
		r42VPublish(t, c, RIBBVisibilityLegacy, ClassicNodeLegacy)
		if (ModelPoseInput{}).RibbonVisibilityDomain != RIBBVisibilityLegacy {
			t.Fatal("低层默认不是Legacy")
		}
	})
	t.Run("missing_compiled_zero_local_empty_and_raw_zero_rejection", func(t *testing.T) {
		mathCases(t, "missing", "no_sequences", "local_empty")
		c := r42VFind(t, o.Cases, "zero_wire")
		b := r42VRaw(t, c)
		opt := ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}
		q, e := QuoteRibbonCompile(b, opt, 1<<28)
		if e == nil {
			_, e = CompileRibbonGame(b, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		}
		if e == nil || !strings.Contains(e.Error(), "KRVS") || !strings.Contains(e.Error(), "关键帧数量 0") {
			t.Fatal("零key必须保现V3准入负断言", e)
		}
		// 合法非零wire/无SEQ是compiled0；真实两pose各F保默认1，不能拿零key wire冒此路径。
		d, _ := r42VCompile(t, r42VFind(t, o.Cases, "no_sequences"))
		s := r16New(t, d)
		for i := 0; i < 2; i++ {
			c := r16Candidate(t, s, uint64(i+1), 1)
			in := r16Pose(float32(i * 32))
			in.RibbonVisibilityDomain = RIBBVisibilityGame
			if e := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return uint32(i * 250), nil }}); e != nil {
				t.Fatal(e)
			}
			s, _, e = c.Freeze()
			if e != nil || s.rings[0].flags&1 == 0 || s.rings[0].trackCache[0] != 0 {
				t.Fatal("compiled0真实默认1/hint", e)
			}
		}
	})
	t.Run("single_key_lookup_before_f_no_write", func(t *testing.T) {
		// 非零first/F1只隔离77A940的lookup先于no-write，不伪造公开首Game冷F1。
		mathCases(t, "single_one", "single_zero", "single_nonzero_first")
		r42VPublish(t, r42VFind(t, o.ConsumerCases, "plain_single"), RIBBVisibilityGame, ClassicNodeLegacy)
	})
	t.Run("local_hint_history_and_pref_reset", func(t *testing.T) { mathCases(t, "local_history") })
	t.Run("global_actual_phase_history_ignores_pref", func(t *testing.T) { mathCases(t, "global_history") })
	t.Run("fallback_delta_signed_wrap_and_den_zero", func(t *testing.T) { mathCases(t, "before_first", "signed_wrap", "den_zero") })
	t.Run("f32_ratio_linear_and_mode0", func(t *testing.T) { mathCases(t, "linear_rounding", "mode0") })
	t.Run("hermite_right_slot_and_bezier_horner", func(t *testing.T) { mathCases(t, "hermite", "bezier") })
	t.Run("source_finite_and_derived_ieee_boolean_only", func(t *testing.T) {
		mathCases(t, "ieee_positive", "ieee_negative", "ieee_nan")
		c := r42VFind(t, o.Cases, "hermite")
		bad := r42VRaw(t, c)
		at := bytes.Index(bad, []byte("KRVS"))
		binary.LittleEndian.PutUint32(bad[at+20:], 0x7f800000)
		opt := ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}
		q, e := QuoteRibbonCompile(bad, opt, 1<<28)
		if e == nil {
			_, e = CompileRibbonGame(bad, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		}
		if e == nil {
			t.Fatal("源非finite被放宽")
		}
	})
	t.Run("three_pose_births_hidden_tail_and_no_draw_gate", func(t *testing.T) {
		for _, c := range o.ConsumerCases {
			r42VPublish(t, c, RIBBVisibilityGame, ClassicNodeLegacy)
			r42VPublish(t, c, RIBBVisibilityLegacy, ClassicNodeLegacy)
		}
	})
	t.Run("binding_before_side_effects_cow_abort_and_prototype", func(t *testing.T) {
		d, _ := r42VCompile(t, r42VFind(t, o.ConsumerCases, "plain_hermite"))
		s := r16New(t, d)
		old := s.digest
		c := r16Candidate(t, s, 1, 1)
		calls := 0
		in := r16Pose(0)
		in.RibbonVisibilityDomain = 2
		if e := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls++; return 0, nil }}); e == nil || calls != 0 || c.calls != 0 || c.ringsOwned || s.ribbonVisibilityDomainBound {
			t.Fatal("坏域晚于首副作用", e)
		}
		c.Abort()
		c = r16Candidate(t, s, 1, 1)
		in.RibbonVisibilityDomain = RIBBVisibilityGame
		sentinel := errors.New("受控tick拒")
		if e := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, sentinel }}); !errors.Is(e, sentinel) {
			t.Fatal(e)
		}
		if _, _, e := c.Freeze(); !errors.Is(e, sentinel) {
			t.Fatal("半候选可接纳", e)
		}
		c.Abort()
		if s.digest != old || s.ribbonVisibilityDomainBound || s.rings[0].trackCache != ([6]int{}) {
			t.Fatal("失败污染prototype/旧root")
		}
		bound := r42VPublish(t, r42VFind(t, o.ConsumerCases, "plain_default"), RIBBVisibilityGame, ClassicNodeLegacy)
		c = r16Candidate(t, bound, 9, 1)
		in.RibbonVisibilityDomain = RIBBVisibilityLegacy
		if e := c.Publish(in, ModelPublishHooks{}); e == nil || c.calls != 0 || c.ringsOwned {
			t.Fatal("已绑可换域")
		}
		c.Abort()
	})
	t.Run("native_clone_zero_hints_warm_and_no_pose_freeze", func(t *testing.T) {
		s := r42VPublish(t, r42VFind(t, o.ConsumerCases, "mixed_single"), RIBBVisibilityGame, ClassicNodeLegacy)
		before := s.digest
		// 私有独立中间态只核V3既有六槽reset，不冒M18原生冷初值或公开失效hint。
		cloneSource := *s
		cloneSource.rings = ribbonCopy(s.rings)
		cloneSource.rings[0] = s.rings[0].clone()
		cloneSource.rings[0].trackCache = [6]int{1, 2, 3, 4, 5, 6}
		cloneSource.digest = cloneSource.hash()
		clone, e := cloneSource.CloneNative(RibbonModelKey{"r16", 9, 2}, 1000, r16Budget())
		if e != nil || clone.ribbonVisibilityDomain != RIBBVisibilityGame || !clone.ribbonVisibilityDomainBound || clone.rings[0].trackCache != ([6]int{}) || clone.controller.flags&1 != 0 || s.WarmClone() != s {
			t.Fatal("Clone reset/暖态域", e)
		}
		q, _ := s.QuoteUpdate(0)
		c, e := s.BeginUpdate(r16Stamp(9), q, r16Budget())
		if e != nil {
			t.Fatal(e)
		}
		warm, pub, e := c.Freeze()
		if e != nil || warm.rings[0] != s.rings[0] || pub.Info().RibbonVisibilityDomain != RIBBVisibilityGame || s.digest != before {
			t.Fatal("无pose Freeze推进/回写", e)
		}
		ps := r42VSSystem(t, o.SnapshotCases)
		a, e := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp})
		if e != nil || a.EmitterCount() != 0 {
			t.Fatal("pristine冷渲染资格", e)
		}
		w, e := ps.WarmClone()
		if e != nil {
			t.Fatal(e)
		}
		b, e := w.SnapshotForRender(PRE2SnapshotInput{w.stamp})
		if e != nil || a.Info() != b.Info() {
			t.Fatal("warm改变冷分类", e)
		}
	})
	t.Run("logical_publication_snapshot_and_legacy_digest_boundaries", func(t *testing.T) {
		s := r42VPublish(t, r42VFind(t, o.ConsumerCases, "plain_default"), RIBBVisibilityGame, ClassicNodeLegacy)
		m, e := r16Snapshot(t, s).Model(0)
		if e != nil || m.RibbonVisibilityDomain != RIBBVisibilityGame || s.publication.Info().RibbonVisibilityDomain != RIBBVisibilityGame {
			t.Fatal("三载体未齐", e)
		}
		ringBefore := s.rings[0].hash()
		copyState := *s
		clock := copyState.clockHash()
		copyState.ribbonVisibilityDomainBound = false
		if copyState.hash() == s.digest || copyState.clockHash() != clock || copyState.rings[0].hash() != ringBefore {
			t.Fatal("state绑定/clock/ring合同")
		}
		p := &ModelPublication{world: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}
		p.rehash()
		v0, d0 := p.info.VisualKey, p.info.Digest
		p.info.RibbonVisibilityDomain = RIBBVisibilityGame
		p.rehash()
		if p.info.VisualKey == v0 {
			t.Fatal("pub新域未分")
		}
		p.info.RibbonVisibilityDomain = RIBBVisibilityLegacy
		p.rehash()
		if p.info.VisualKey != v0 || p.info.Digest != d0 {
			t.Fatal("Legacy多零段")
		}
		copyState.ribbonVisibilityDomain = RIBBVisibilityLegacy
		copyState.ribbonVisibilityDomainBound = false
		legacyState := copyState.hash()
		copyState.ribbonVisibilityDomainBound = true
		if copyState.hash() != legacyState || copyState.clockHash() != clock {
			t.Fatal("Legacy绑定追加了字节或污染clock")
		}
		ps := r42VSSystem(t, o.SnapshotCases)
		for _, x := range o.SnapshotCases.Cases {
			for _, ord := range x.BoundOrdinals {
				key := PRE2ModelKey{o.SnapshotCases.DocID, o.SnapshotCases.ModelIDs[ord-1], 1}
				if !ps.models[key].nodeDomainBound {
					r42VSHalf(t, ps, o.SnapshotCases, ord)
				}
			}
			full, e := ps.Snapshot(PRE2SnapshotInput{ps.stamp})
			if e != nil {
				t.Fatal(e)
			}
			view, e := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp})
			if e != nil {
				t.Fatal(e)
			}
			fd, vd := full.Info().Digest, view.Info().Digest
			if hex.EncodeToString(fd[:]) != x.FullDigest || hex.EncodeToString(vd[:]) != x.RenderDigest || !reflect.DeepEqual(r42VSIDs(t, full), x.DefaultIDs) || !reflect.DeepEqual(r42VSIDs(t, view), x.RenderIDs) || cap(view.emitters) != 2 {
				t.Fatal("独立Dfull/mode字流/有序正文", x.ID, hex.EncodeToString(fd[:]), hex.EncodeToString(vd[:]))
			}
		}
		// 外Doc冷项不触发本Doc包装；这是默认/窄视图关系合同，不从got回填固定数值gold。
		tx, _ := r13Process(t, 9).Begin()
		if e := ps.CloneInstance(PRE2ModelKey{"other", 301, 1}, 1, tx); e != nil {
			t.Fatal(e)
		}
		tx.Commit()
		full, err := ps.Snapshot(PRE2SnapshotInput{ps.stamp})
		if err != nil {
			t.Fatal(err)
		}
		view, err := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp})
		if err != nil || full.Info().Digest != view.Info().Digest || !reflect.DeepEqual(r42VSIDs(t, view), []uint64{2, 3}) {
			t.Fatal("外Doc冷项误触发mode", err)
		}
		// 活尾沿真实公开发布/退休产生；窄冻结不得改目录、随机流或提前释放。
		raw, _ := base64.StdEncoding.Strict().DecodeString(o.SnapshotCases.SourceBase64)
		pd, err := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		tail := r13System(t)
		key := PRE2ModelKey{"doc", 1, 1}
		r13Construct(t, tail, pd, key)
		in := r13Publish(1, .5)
		in.Time.FrameMS = 1
		if err = tail.PublishParams(key, in); err != nil {
			t.Fatal(err)
		}
		if err = tail.RetireInstance(key); err != nil {
			t.Fatal(err)
		}
		oldAux, oldID := tail.aux, tail.nextID
		dirs := [][]uint64{ribbonCopy(tail.held), ribbonCopy(tail.active), ribbonCopy(tail.retired)}
		rng := tail.emitters[2].random
		a, err := tail.Snapshot(PRE2SnapshotInput{tail.stamp})
		if err != nil {
			t.Fatal(err)
		}
		b, err := tail.SnapshotForRender(PRE2SnapshotInput{tail.stamp})
		if err != nil || a.Info().Digest != b.Info().Digest || b.EmitterCount() != 1 {
			t.Fatal("retired活尾未完整保留", err)
		}
		particle, err := b.Emitter(0)
		if err != nil || !particle.Retired || len(particle.Live) == 0 || tail.aux != oldAux || tail.nextID != oldID || tail.emitters[2].random != rng ||
			!reflect.DeepEqual(dirs, [][]uint64{tail.held, tail.active, tail.retired}) {
			t.Fatal("窄冻结变更活尾/目录/RNG", err)
		}
		// 冻结的旧R13退休日程另回归；此处仅隔离已存状态的保留资格，不冒新合法wire。
		for _, kind := range []string{"published", "active", "retired", "unknown"} {
			ps := r42VSSystem(t, o.SnapshotCases)
			id := ps.models[PRE2ModelKey{o.SnapshotCases.DocID, 101, 1}].emitters[0]
			e := ps.emitters[id]
			switch kind {
			case "published":
				ps.models[e.model].published = true
			case "active":
				e.flags |= 0x800
			case "retired":
				e.flags |= 0x100
			case "unknown":
				delete(ps.models, e.model)
			}
			view, err := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp})
			if err != nil || view.EmitterCount() != 1 {
				t.Fatal("保留非pristine", kind, err)
			}
		}
	})
	t.Run("actual_layout_quotes_and_linear_work", func(t *testing.T) {
		d, _ := r42VCompile(t, r42VFind(t, o.Cases, "hermite"))
		if q, e := d.QuoteVisibilityWork(RIBBVisibilityGame); e != nil || q != 272 {
			t.Fatal(q, e)
		}
		if q, e := d.QuoteVisibilityWork(RIBBVisibilityLegacy); e != nil || q != 0 {
			t.Fatal(q, e)
		}
		if _, e := d.QuoteVisibilityWork(2); e == nil {
			t.Fatal("坏报价域")
		}
		no, _ := r42VCompile(t, r42VFind(t, o.Cases, "no_sequences"))
		if q, e := no.QuoteVisibilityWork(RIBBVisibilityGame); e != nil || q != 256 {
			t.Fatal("K应compiled0", q, e)
		}
		d.emitters = append(d.emitters, d.emitters[0])
		if q, e := d.QuoteVisibilityWork(RIBBVisibilityGame); e != nil || q != 416 {
			t.Fatal("不可按指针去重", q, e)
		}
		// 编译metadata极值仅隔离乘加溢出，不冒公开raw容量。
		d.emitters[0].tracks[0].compiledCount = math.MaxInt
		if _, e := d.QuoteVisibilityWork(RIBBVisibilityGame); !errors.Is(e, ErrRibbonBudget) {
			t.Fatal("报价溢出", e)
		}
		ps := r42VSSystem(t, o.SnapshotCases)
		r42VSHalf(t, ps, o.SnapshotCases, 2)
		ps.options.Budget.MaxSnapshotBytes = 663
		if _, e := ps.Snapshot(PRE2SnapshotInput{ps.stamp}); !errors.Is(e, ErrPRE2Budget) {
			t.Fatal(e)
		}
		if _, e := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp}); !errors.Is(e, ErrPRE2Budget) {
			t.Fatal("不能按省略减额", e)
		}
		ps.options.Budget.MaxSnapshotBytes = 664
		view, e := ps.SnapshotForRender(PRE2SnapshotInput{ps.stamp})
		if e != nil || view.EmitterCount() != 1 || cap(view.emitters) != 2 {
			t.Fatal("完整预算恰好", e)
		}
		t.Logf("实际layout state=%d/publication=%d/pose=%d/snapshot=%d; ring原=%d", unsafe.Sizeof(RibbonModelState{}), unsafe.Sizeof(ModelPublication{}), unsafe.Sizeof(ModelPoseInput{}), unsafe.Sizeof(RibbonModelSnapshot{}), unsafe.Sizeof(ribbonRing{}))
		t.Logf("实际offset state node=%d/nodeBound=%d/PV=%d/PVBound=%d/RV=%d/RVBound=%d", unsafe.Offsetof(RibbonModelState{}.nodeDomain), unsafe.Offsetof(RibbonModelState{}.nodeDomainBound), unsafe.Offsetof(RibbonModelState{}.visibilityDomain), unsafe.Offsetof(RibbonModelState{}.visibilityDomainBound), unsafe.Offsetof(RibbonModelState{}.ribbonVisibilityDomain), unsafe.Offsetof(RibbonModelState{}.ribbonVisibilityDomainBound))
		t.Logf("实际offset publicationInfo node=%d/PV=%d/RV=%d/sequence=%d", unsafe.Offsetof(ModelPublicationInfo{}.NodeDomain), unsafe.Offsetof(ModelPublicationInfo{}.VisibilityDomain), unsafe.Offsetof(ModelPublicationInfo{}.RibbonVisibilityDomain), unsafe.Offsetof(ModelPublicationInfo{}.Sequence))
		t.Logf("实际offset pose PV=%d/RV=%d/node=%d", unsafe.Offsetof(ModelPoseInput{}.VisibilityDomain), unsafe.Offsetof(ModelPoseInput{}.RibbonVisibilityDomain), unsafe.Offsetof(ModelPoseInput{}.NodeDomain))
		t.Logf("实际offset snapshot node=%d/PV=%d/RV=%d/emitterFirst=%d", unsafe.Offsetof(RibbonModelSnapshot{}.NodeDomain), unsafe.Offsetof(RibbonModelSnapshot{}.VisibilityDomain), unsafe.Offsetof(RibbonModelSnapshot{}.RibbonVisibilityDomain), unsafe.Offsetof(RibbonModelSnapshot{}.EmitterFirst))
	})
}
