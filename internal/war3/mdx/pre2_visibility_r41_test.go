package mdx

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"unsafe"
)

// 所有数值期望来自事前Python逐f32表；公开发布、opaque回调及内部cursor分别核实。
type r41VisibilityStep struct {
	Time               ClassicTime
	VisibilityPreF     bool
	DeltaSeconds       float32
	ExpectedGameLive   int
	ExpectedLegacyLive int
}
type r41VisibilityExpected struct {
	Hint, Count, Delta, Denominator int
	RatioBits                       uint32
	ValueClass                      string
	ValueBits                       *uint32
	Visible                         bool
}
type r41VisibilityCase struct {
	ID                              string
	SourceBase64                    string
	Format                          ClassicFormat
	Bytes                           int
	HasGeometry, HasPRE2, HasRibbon bool
	GameVisible, LegacyVisible      bool
	LegacyError                     bool
	Steps                           []r41VisibilityStep
	Expected                        []r41VisibilityExpected
}
type r41VisibilityOracle struct {
	SchemaVersion int
	Policy        string
	Cases         []r41VisibilityCase
	ConsumerCases []r41VisibilityCase
}

func r41VisibilityInputs(t testing.TB) r41VisibilityOracle {
	t.Helper()
	path := filepath.Join("..", "..", "..", "tmp", "r41-game-pre2-visibility-20261029", "a", "cpu-expected-r0.json")
	info, err := os.Stat(path)
	if err != nil || info.Size() != 107977 || info.ModTime().UTC().UnixNano() != 1793241244450467600 {
		t.Fatal("R41事前CPU表大小/时间不符", err)
	}
	raw, err := os.ReadFile(path)
	var input r41VisibilityOracle
	if err != nil || json.Unmarshal(raw, &input) != nil || input.SchemaVersion != 1 || input.Policy != "r41-game-pre2-visibility-independent-r0" || len(input.Cases) != 18 || len(input.ConsumerCases) != 13 {
		t.Fatal("R41事前CPU表格式不符", err)
	}
	return input
}
func r41VisibilityFind(t testing.TB, cases []r41VisibilityCase, id string) r41VisibilityCase {
	t.Helper()
	for _, c := range cases {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("事前表缺case", id)
	return r41VisibilityCase{}
}
func r41VisibilityCompile(t testing.TB, c r41VisibilityCase) (*PRE2Definition, []byte) {
	t.Helper()
	raw, err := base64.StdEncoding.Strict().DecodeString(c.SourceBase64)
	if err != nil || len(raw) != c.Bytes || c.Format != ClassicBinaryMDX || !bytes.HasPrefix(raw, []byte("MDLX")) {
		t.Fatal("独立wire不完整", c.ID, err)
	}
	d, err := CompilePRE2Game(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8})
	if err != nil || d.Info().EmitterCount != 1 {
		t.Fatal("合法wire未达PRE2", c.ID, err)
	}
	return d, raw
}

// 只拼接冻结mixed_default的node1 whole RIBB和独立零pivot；IEEE PRE2 node0整保，同用事前数学期望。
func r41VisibilityOpaqueCase(t testing.TB, c, ribbonCase r41VisibilityCase) r41VisibilityCase {
	t.Helper()
	raw, err := base64.StdEncoding.Strict().DecodeString(c.SourceBase64)
	ribbon, ribbonErr := base64.StdEncoding.Strict().DecodeString(ribbonCase.SourceBase64)
	if err != nil || ribbonErr != nil {
		t.Fatal(err, ribbonErr)
	}
	var ribbonChunk []byte
	for at := 4; at < len(ribbon); {
		size := int(binary.LittleEndian.Uint32(ribbon[at+4:]))
		if string(ribbon[at:at+4]) == "RIBB" {
			ribbonChunk = append([]byte(nil), ribbon[at:at+8+size]...)
		}
		at += 8 + size
	}
	if len(ribbonChunk) == 0 || c.HasRibbon || c.HasGeometry {
		t.Fatal("opaque独立拼接不是已封plain+whole RIBB")
	}
	out := append([]byte(nil), raw[:4]...)
	for at := 4; at < len(raw); {
		size := int(binary.LittleEndian.Uint32(raw[at+4:]))
		body := raw[at+8 : at+8+size]
		out = append(out, raw[at:at+4]...)
		if string(raw[at:at+4]) == "PIVT" {
			out = binary.LittleEndian.AppendUint32(out, uint32(size+12))
			out = append(out, body...)
			out = append(out, make([]byte, 12)...)
		} else {
			out = binary.LittleEndian.AppendUint32(out, uint32(size))
			out = append(out, body...)
		}
		at += 8 + size
	}
	out = append(out, ribbonChunk...)
	c.ID, c.SourceBase64, c.Bytes, c.HasRibbon = "opaque_"+c.ID, base64.StdEncoding.EncodeToString(out), len(out), true
	return c
}
func r41VisibilityMath(t testing.TB, c r41VisibilityCase) {
	t.Helper()
	d, _ := r41VisibilityCompile(t, c)
	track := d.emitters[0].tracks[7]
	hint := -1
	for i, step := range c.Steps {
		want := c.Expected[i]
		if track != nil && track.compiledCount != 0 {
			probe := hint
			_, _, ratio, count, zeroDen := d.gameVisibilityPair(track, step.Time, step.VisibilityPreF, &probe)
			if probe != want.Hint || count != want.Count || math.Float32bits(ratio) != want.RatioBits || count > 1 && zeroDen != (want.Denominator == 0) {
				t.Fatal("独立pair/分母/ratio不同", c.ID, i, probe, count, math.Float32bits(ratio), zeroDen, want)
			}
		}
		value := d.gameVisibility(track, step.Time, step.VisibilityPreF, &hint)
		if hint != want.Hint || (value > 0) != want.Visible {
			t.Fatal("独立cursor/布尔不同", c.ID, i, hint, want, value)
		}
		switch want.ValueClass {
		case "finite":
			if want.ValueBits == nil || math.Float32bits(value) != *want.ValueBits {
				t.Fatalf("%s[%d] f32=%08x want=%v", c.ID, i, math.Float32bits(value), want.ValueBits)
			}
		case "+Inf":
			if !math.IsInf(float64(value), 1) {
				t.Fatal("未保派生+Inf", c.ID, value)
			}
		case "-Inf":
			if !math.IsInf(float64(value), -1) {
				t.Fatal("未保派生-Inf", c.ID, value)
			}
		case "NaN":
			if !math.IsNaN(float64(value)) {
				t.Fatal("未保派生NaN", c.ID, value)
			}
		default:
			t.Fatal("未授权值分类", want.ValueClass)
		}
	}
}
func r41VisibilitySystem(t testing.TB, c r41VisibilityCase) (*PRE2System, *PRE2Definition, PRE2ModelKey) {
	t.Helper()
	d, _ := r41VisibilityCompile(t, c)
	s := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	return s, d, key
}
func r41VisibilityPlainInput(step r41VisibilityStep, domain PRE2VisibilityDomain) PRE2PublishInput {
	return PRE2PublishInput{VisibilityDomain: domain, VisibilityPreF: step.VisibilityPreF, Time: step.Time,
		ModelWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Deltas: []PRE2EmitterDelta{{Seconds: step.DeltaSeconds}}}
}

func r41VisibilityRibbonCompile(t testing.TB, raw []byte, format ClassicFormat) *RibbonDefinition {
	t.Helper()
	d, err := CompileRibbonGame(raw, ClassicCompileOptions{format, ClassicKKWEEditorD3D8}, RibbonCompileBudget{MaxWorkspaceBytes: 1 << 30, MaxRetainedBytes: 1 << 30, MaxWorkSteps: 1 << 30})
	if err != nil {
		t.Fatal("合法mixed没有进入真实Ribbon", err)
	}
	return d
}
func r41VisibilityRibbonCandidate(t testing.TB, s *RibbonModelState, sample uint64, poses uint32) *RibbonModelCandidate {
	t.Helper()
	q, err := s.QuoteUpdate(poses)
	if err != nil {
		t.Fatal(err)
	}
	stamp := r16Stamp(sample)
	stamp.DocID = s.key.DocID
	c, err := s.BeginUpdate(stamp, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// mixed经真实candidate/后序token，两次pose间不重新seek以保F1。
func r41VisibilityPublishCases(t testing.TB, c r41VisibilityCase, domain PRE2VisibilityDomain) (*PRE2System, *RibbonModelState) {
	t.Helper()
	s, _, key := r41VisibilitySystem(t, c)
	var ribbon *RibbonModelState
	if c.HasRibbon {
		raw, _ := base64.StdEncoding.Strict().DecodeString(c.SourceBase64)
		d := r41VisibilityRibbonCompile(t, raw, c.Format)
		var err error
		ribbon, err = NewRibbonModel(d, RibbonModelCreateInput{Key: RibbonModelKey{key.DocID, key.ModelInstanceID, key.Generation}, Budget: r16Budget()})
		if err != nil {
			t.Fatal(err)
		}
	}
	for i, step := range c.Steps {
		var err error
		if ribbon == nil {
			err = s.PublishParams(key, r41VisibilityPlainInput(step, domain))
		} else {
			candidate := r41VisibilityRibbonCandidate(t, ribbon, uint64(i+1), 1)
			if i == 0 {
				speed := float32(0)
				frame := step.Time.FrameMS
				err = candidate.SetPlayback(ModelPlaybackInput{FrameMS: &frame, Speed: &speed})
			}
			increment := int32(500)
			if err == nil {
				err = candidate.AdvanceAnimation(ModelAnimationInput{IncrementMS: &increment})
			}
			s = r16PRE2Candidate(t, s, candidate.next.stamp)
			if err == nil {
				err = candidate.Publish(ModelPoseInput{VisibilityDomain: domain, InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}, ModelPublishHooks{
					ReadRibbonTick: func() (uint32, error) { return 0, nil }, PublishPRE2Node: func(node *ModelNodePublication) error {
						if node.Info().VisibilityDomain != domain {
							t.Fatal("真实token丢显隐域")
						}
						return s.PublishModelNode(key, node)
					}})
			}
			if err == nil {
				ribbon, _, err = candidate.Freeze()
			} else {
				candidate.Abort()
			}
		}
		if domain == PRE2VisibilityLegacy && c.LegacyError {
			if err == nil {
				t.Fatal("旧域派生非有限错误被放宽", c.ID)
			}
			return s, ribbon
		}
		if err != nil {
			t.Fatal("合法发布未达消费者", c.ID, i, domain, err)
		}
		e := s.emitters[s.models[key].emitters[0]]
		want := step.ExpectedGameLive
		if domain == PRE2VisibilityLegacy {
			want = step.ExpectedLegacyLive
		}
		if len(e.live) != want || e.flags&1 != 0 {
			t.Fatal("实际出生/step末清enable不符", c.ID, i, domain, len(e.live), want, e.flags)
		}
	}
	return s, ribbon
}

func TestR41GamePRE2VisibilityExecutionAndClosure(t *testing.T) {
	oracle := r41VisibilityInputs(t)
	t.Run("explicit_policy_and_node_domain_independence", func(t *testing.T) {
		c := r41VisibilityFind(t, oracle.ConsumerCases, "plain_hermite")
		d, raw := r41VisibilityCompile(t, c)
		legacy, err := CompilePRE2(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if err != nil || !reflect.DeepEqual(d.Info(), legacy.Info()) || !reflect.DeepEqual(d.PRE2Emitters(), legacy.PRE2Emitters()) {
			t.Fatal("CompilePRE2Game污染相同raw物理正文", err)
		}
		for _, node := range []ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
			for _, domain := range []PRE2VisibilityDomain{PRE2VisibilityLegacy, PRE2VisibilityGame} {
				s, _, key := r41VisibilitySystem(t, c)
				in := r41VisibilityPlainInput(c.Steps[0], domain)
				in.NodeDomain = node
				if err = s.PublishParams(key, in); err != nil {
					t.Fatal(err)
				}
				want := 0
				if domain == PRE2VisibilityGame {
					want = 2
				}
				if len(s.emitters[s.models[key].emitters[0]].live) != want {
					t.Fatal("节点域误选显隐策略", node, domain)
				}
			}
		}
	})
	t.Run("missing_empty_and_no_compiled_sequences_default_one", func(t *testing.T) {
		for _, id := range []string{"missing", "no_sequences", "local_empty"} {
			c := r41VisibilityFind(t, oracle.Cases, id)
			d, _ := r41VisibilityCompile(t, c)
			track := d.emitters[0].tracks[7]
			switch id {
			case "missing":
				if track != nil {
					t.Fatal("缺席轨道未保nil")
				}
			case "no_sequences":
				// compileClassicTrack:33由非零原键、无SEQS产生非nil compiled0，不是raw零键准入。
				sourceTrack := d.emitters[0].properties.VisibilityTrack
				if d.Info().CompiledSequenceCount != 0 || track == nil || track.compiledCount != 0 || sourceTrack == nil || len(sourceTrack.Keys) != 2 {
					t.Fatal("合法原两键无SEQS未产生compiled空轨")
				}
			case "local_empty":
				if track == nil || track.compiledCount != 2 || len(track.windows) != 1 || track.windows[0].Count != 0 {
					t.Fatal("非零compiled键未保独立local空窗")
				}
			}
			r41VisibilityMath(t, c)
		}
		empty := r41VisibilityFind(t, oracle.Cases, "empty")
		raw, err := base64.StdEncoding.Strict().DecodeString(empty.SourceBase64)
		if err != nil || len(raw) != empty.Bytes {
			t.Fatal("冻结零键负夹具不完整", err)
		}
		// 只核现V3公开Compile的零键拒绝，不冒原生整资产硬拒；原raw和oracle不改。
		if _, err = CompilePRE2Game(raw, ClassicCompileOptions{empty.Format, ClassicKKWEEditorD3D8}); err == nil || !bytes.Contains([]byte(err.Error()), []byte("KP2V 关键帧数量 0")) {
			t.Fatal("冻结零键raw不再走既有准入错误", err)
		}
		noSequence := r41VisibilityFind(t, oracle.Cases, "no_sequences")
		compiledEmpty := noSequence
		compiledEmpty.ID = "empty_compiled0_from_no_sequences"
		compiledEmpty.Expected = empty.Expected
		compiledEmpty.Steps = append([]r41VisibilityStep(nil), empty.Steps...)
		for i := range compiledEmpty.Steps {
			// 来源显式借冻结no_sequences合法两键raw及Sequence=-1；保empty两条原期望/F0F1。
			compiledEmpty.Steps[i].Time = noSequence.Steps[0].Time
		}
		r41VisibilityMath(t, compiledEmpty)
		for _, id := range []string{"plain_default", "mixed_default"} {
			c := r41VisibilityFind(t, oracle.ConsumerCases, id)
			r41VisibilityPublishCases(t, c, PRE2VisibilityGame)
			r41VisibilityPublishCases(t, c, PRE2VisibilityLegacy)
		}
		s, _, key := r41VisibilitySystem(t, noSequence)
		births := r41VisibilityFind(t, oracle.ConsumerCases, "plain_default")
		for i, step := range compiledEmpty.Steps {
			if err := s.PublishParams(key, r41VisibilityPlainInput(step, PRE2VisibilityGame)); err != nil {
				t.Fatal("合法compiled0公开发布未保默认1", i, err)
			}
			e := s.emitters[s.models[key].emitters[0]]
			if len(e.live) != births.Steps[i].ExpectedGameLive || e.modelTrackCache[7] != empty.Expected[i].Hint {
				t.Fatal("compiled0的F0/F1出生2/4或原hint保持不符", i, len(e.live), e.modelTrackCache[7])
			}
		}
	})
	t.Run("single_key_written_every_pose_plain_and_opaque", func(t *testing.T) {
		r41VisibilityMath(t, r41VisibilityFind(t, oracle.Cases, "single"))
		for _, id := range []string{"plain_single", "mixed_single"} {
			c := r41VisibilityFind(t, oracle.ConsumerCases, id)
			r41VisibilityPublishCases(t, c, PRE2VisibilityGame)
			r41VisibilityPublishCases(t, c, PRE2VisibilityLegacy)
		}
	})
	t.Run("local_hint_history_pref_reset_and_compat_seed", func(t *testing.T) {
		for _, id := range []string{"local_history", "before_first", "cold_f1"} {
			r41VisibilityMath(t, r41VisibilityFind(t, oracle.Cases, id))
		}
		c := r41VisibilityFind(t, oracle.Cases, "local_history")
		d, _ := r41VisibilityCompile(t, c)
		track := d.emitters[0].tracks[7]
		hint := 2
		d.gameVisibility(track, ClassicTime{Sequence: 0, FrameMS: 0}, false, &hint)
		if hint != 0 {
			t.Fatal("local F0未重置探键", hint)
		}
	})
	t.Run("global_hint_history_ignores_pref", func(t *testing.T) {
		c := r41VisibilityFind(t, oracle.Cases, "global_history")
		r41VisibilityMath(t, c)
		d, _ := r41VisibilityCompile(t, c)
		for _, f := range []bool{false, true} {
			hint := 1
			d.gameVisibility(d.emitters[0].tracks[7], c.Steps[0].Time, f, &hint)
			if hint != 0 {
				t.Fatal("global旧left未按实际时刻回first", f, hint)
			}
		}
	})
	t.Run("fallback_delta_signed_wrap_den_zero_and_minus_one_compat", func(t *testing.T) {
		for _, id := range []string{"before_first", "den_zero", "global_minus_one"} {
			r41VisibilityMath(t, r41VisibilityFind(t, oracle.Cases, id))
		}
		// 内部classicTrack/Sequence布局隔离789830选点及既有Game标量的signed32差/SSE转值；
		// MinInt..MaxInt只作算术极值，不代表公开raw序列准入，字面期望不从helper构造。
		d := &PRE2Definition{sequences: []ClassicSequenceInfo{{Start: math.MinInt32, End: math.MaxInt32}}}
		track := &classicTrack{global: -1, interpolation: 1, compiledCount: 2, dimensions: 1,
			keys: []TrackKey{{Frame: math.MinInt32, Value: [4]float32{0}}, {Frame: math.MaxInt32, Value: [4]float32{1}}}, windows: []TrackWindow{{Count: 2}}}
		hint := -1
		_, _, ratio, count, step := d.gameVisibilityPair(track, ClassicTime{Sequence: 0, FrameMS: 0}, false, &hint)
		if count != 2 || step || math.Float32bits(ratio) != 0x4e800000 {
			t.Fatal("signed32差或负分母单次补span不符", ratio, count, step)
		}
	})
	t.Run("f32_ratio_linear_and_mode0", func(t *testing.T) {
		for _, id := range []string{"linear_rounding", "mode0"} {
			r41VisibilityMath(t, r41VisibilityFind(t, oracle.Cases, id))
		}
	})
	t.Run("hermite_right_slot_and_bezier_horner", func(t *testing.T) {
		for _, id := range []string{"local_hermite", "bezier"} {
			r41VisibilityMath(t, r41VisibilityFind(t, oracle.Cases, id))
		}
		for _, id := range []string{"plain_hermite", "mixed_hermite"} {
			c := r41VisibilityFind(t, oracle.ConsumerCases, id)
			r41VisibilityPublishCases(t, c, PRE2VisibilityGame)
			r41VisibilityPublishCases(t, c, PRE2VisibilityLegacy)
		}
	})
	t.Run("source_finite_and_internal_ieee_boolean_only", func(t *testing.T) {
		for _, id := range []string{"ieee_positive", "ieee_nan", "ieee_negative"} {
			c := r41VisibilityFind(t, oracle.ConsumerCases, id)
			r41VisibilityMath(t, c)
			r41VisibilityPublishCases(t, c, PRE2VisibilityGame)
			r41VisibilityPublishCases(t, c, PRE2VisibilityLegacy)
			opaque := r41VisibilityOpaqueCase(t, c, r41VisibilityFind(t, oracle.ConsumerCases, "mixed_default"))
			r41VisibilityPublishCases(t, opaque, PRE2VisibilityGame)
			r41VisibilityPublishCases(t, opaque, PRE2VisibilityLegacy)
		}
		c := r41VisibilityFind(t, oracle.Cases, "local_hermite")
		_, raw := r41VisibilityCompile(t, c)
		at := bytes.Index(raw, []byte("KP2V"))
		bad := append([]byte(nil), raw...)
		binary.LittleEndian.PutUint32(bad[at+20:], 0x7f800000)
		if _, err := CompilePRE2Game(bad, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}); err == nil {
			t.Fatal("源Inf误获派生IEEE资格")
		}
		physical := r41VisibilityFind(t, oracle.ConsumerCases, "ieee_nan")
		s, d, key := r41VisibilitySystem(t, physical)
		// 仅变异内部已编译tracks[0]/[7]以隔离旧七参数finite门；不授予新raw资格。
		d.emitters[0].tracks[0], d.emitters[0].tracks[7] = d.emitters[0].tracks[7], nil
		if err := s.PublishParams(key, r41VisibilityPlainInput(physical.Steps[0], PRE2VisibilityGame)); err == nil {
			t.Fatal("其它七参数被Game显隐放宽")
		}
	})
	t.Run("continuous_squirt_and_hidden_live_tail", func(t *testing.T) {
		c := r41VisibilityFind(t, oracle.ConsumerCases, "plain_hermite")
		s, d, key := r41VisibilitySystem(t, c)
		in := r41VisibilityPlainInput(c.Steps[0], PRE2VisibilityGame)
		if err := s.PublishParams(key, in); err != nil {
			t.Fatal(err)
		}
		e := s.emitters[s.models[key].emitters[0]]
		oldAge := e.particles[e.live[0]].Age
		in.Time.FrameMS, in.VisibilityPreF = 0, true
		if err := s.PublishParams(key, in); err != nil || len(e.live) != 2 || e.particles[e.live[0]].Age <= oldAge {
			t.Fatal("隐藏错误丢活尾或停止aging", err)
		}
		in.Time.FrameMS, in.Deltas[0].Seconds = 1, 0
		if err := s.PublishParams(key, in); err != nil || e.flags&1 == 0 {
			t.Fatal("零delta仍应发布连续门", err)
		}
		d.emitters[0].properties.Squirt = 1
		e.parameters.rate = 0
		if err := s.PublishParams(key, in); err != nil || e.flags&1 != 0 || e.flags&0x20 == 0 {
			t.Fatal("Squirt速率边沿被visibility连续门替代", err, e.flags)
		}
	})
	t.Run("binding_before_side_effects_candidate_abort_and_prototype", func(t *testing.T) {
		c := r41VisibilityFind(t, oracle.ConsumerCases, "plain_hermite")
		s, _, key := r41VisibilitySystem(t, c)
		before := s.digest(s.stamp, []uint64{1, 2})
		in := r41VisibilityPlainInput(c.Steps[0], PRE2VisibilityDomain(2))
		if err := s.PublishParams(key, in); !errors.Is(err, ErrPRE2Input) || s.digest(s.stamp, []uint64{1, 2}) != before || s.models[key].visibilityDomainBound {
			t.Fatal("坏enum未在首副作用前拒", err)
		}
		candidate, err := s.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		in.VisibilityDomain = PRE2VisibilityGame
		in.Time.FrameMS = 99
		if err = candidate.PublishParams(key, in); err == nil || !candidate.models[key].visibilityDomainBound || candidate.models[key].published {
			t.Fatal("半候选绑定不符", err)
		}
		in.Time.FrameMS, in.VisibilityDomain = 1, PRE2VisibilityLegacy
		if err = candidate.PublishParams(key, in); err == nil || s.models[key].visibilityDomainBound || s.digest(s.stamp, []uint64{1, 2}) != before {
			t.Fatal("published=false绕过绑定或污染旧根", err)
		}
		proto := s.emitters[s.prototypes[1].emitters[0]]
		if proto.visibilityDomain != PRE2VisibilityLegacy || proto.modelTrackCache[7] != -1 {
			t.Fatal("prototype提前绑定或采样")
		}
		mixed := r41VisibilityFind(t, oracle.ConsumerCases, "mixed_hermite")
		_, raw := r41VisibilityCompile(t, mixed)
		rd := r41VisibilityRibbonCompile(t, raw, ClassicBinaryMDX)
		rs := r16New(t, rd)
		rc := r41VisibilityRibbonCandidate(t, rs, 1, 1)
		calls := 0
		err = rc.Publish(ModelPoseInput{VisibilityDomain: 2, InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}, ModelPublishHooks{PublishPRE2Node: func(*ModelNodePublication) error { calls++; return nil }})
		if err == nil || calls != 0 || rc.calls != 0 || rc.ringsOwned || rs.visibilityDomainBound {
			t.Fatal("mixed坏域晚于hook/calls/COW", err)
		}
		rc.Abort()
	})
	t.Run("cold_clone_warm_recovery_and_hidden_cursor_identity", func(t *testing.T) {
		c := r41VisibilityFind(t, oracle.ConsumerCases, "plain_hermite")
		s, _, key := r41VisibilitySystem(t, c)
		if err := s.PublishParams(key, r41VisibilityPlainInput(c.Steps[0], PRE2VisibilityGame)); err != nil {
			t.Fatal(err)
		}
		ids := []uint64{1, 2}
		before := s.digest(s.stamp, ids)
		warm, err := s.WarmClone()
		if err != nil || warm.digest(warm.stamp, ids) != before || warm.models[key].visibilityDomain != PRE2VisibilityGame || !warm.models[key].visibilityDomainBound {
			t.Fatal("warm丢独立策略续态", err)
		}
		e := warm.emitters[warm.models[key].emitters[0]]
		e.modelTrackCache[7] = 1
		if warm.digest(warm.stamp, ids) == before || s.digest(s.stamp, ids) != before {
			t.Fatal("Game隐藏cursor不入摘要或warm借可写根")
		}
		cursorDigest := warm.digest(warm.stamp, ids)
		e.modelTrackCache[0] = 55
		if warm.digest(warm.stamp, ids) != cursorDigest {
			t.Fatal("顺手把原七cache扩成了新摘要合同")
		}
		e.modelTrackCache[0] = 0
		if unsafe.Sizeof(int(0)) == 8 {
			// 只核摘要的固定32位词，不以内部非法hint扩展公开源/恢复资格。
			hiWord := int64(1) << 32
			e.modelTrackCache[7] += int(hiWord)
			if warm.digest(warm.stamp, ids) != cursorDigest {
				t.Fatal("Game hint用了机器int字宽")
			}
			e.modelTrackCache[7] = 1
		}
		if e.modelTrackCache[0] != 0 || s.emitters[s.models[key].emitters[0]].modelTrackCache[7] != 0 {
			t.Fatal("复用slot7污染其它旧cache")
		}
		cold, _, coldKey := r41VisibilitySystem(t, c)
		ce := cold.emitters[cold.models[coldKey].emitters[0]]
		if ce.modelTrackCache[7] != -1 || cold.models[coldKey].visibilityDomainBound || ce.visibilityDomain != PRE2VisibilityLegacy {
			t.Fatal("新Doc冷实例继承执行态")
		}
		mixed := r41VisibilityFind(t, oracle.ConsumerCases, "mixed_single")
		_, rs := r41VisibilityPublishCases(t, mixed, PRE2VisibilityGame)
		clone, err := rs.CloneNative(RibbonModelKey{"clone", 9, 2}, 1000, r16Budget())
		if err != nil || clone.visibilityDomain != PRE2VisibilityGame || !clone.visibilityDomainBound || clone.publication.Info().VisibilityDomain != PRE2VisibilityGame || rs.WarmClone() != rs {
			t.Fatal("已有ordinary clone/warm丢绑定", err)
		}
	})
	t.Run("logical_source_snapshot_and_legacy_digest_boundaries", func(t *testing.T) {
		c := r41VisibilityFind(t, oracle.ConsumerCases, "plain_single")
		s, _, key := r41VisibilitySystem(t, c)
		ids := []uint64{1, 2}
		legacy := s.digest(s.stamp, ids)
		s.emitters[s.models[key].emitters[0]].modelTrackCache[7] = 123
		if s.digest(s.stamp, ids) != legacy {
			t.Fatal("Legacy摘要增加了新hint字节")
		}
		if err := s.PublishParams(key, r41VisibilityPlainInput(c.Steps[0], PRE2VisibilityGame)); err != nil {
			t.Fatal(err)
		}
		snap, err := s.Snapshot(PRE2SnapshotInput{s.stamp})
		if err != nil {
			t.Fatal(err)
		}
		frozen, err := snap.Emitter(0)
		if err != nil || frozen.VisibilityDomain != PRE2VisibilityGame {
			t.Fatal("公开snapshot丢可信显隐域", err)
		}
		if len(frozen.Live) != 0 {
			frozen.Live[0].Particle.Age = 100
		}
		again, _ := snap.Emitter(0)
		if len(again.Live) != 2 || again.Live[0].Particle.Age == 100 {
			t.Fatal("getter泄漏可写活池")
		}
		p := &ModelPublication{world: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}
		p.rehash()
		visual0, digest0, clock0 := p.info.VisualKey, p.info.Digest, p.info.ClockDigest
		p.info.VisibilityDomain = PRE2VisibilityGame
		p.rehash()
		if p.info.VisualKey == visual0 || p.info.ClockDigest != clock0 {
			t.Fatal("publication新域未分visual或误改clock")
		}
		p.info.VisibilityDomain = PRE2VisibilityLegacy
		p.rehash()
		if p.info.VisualKey != visual0 || p.info.Digest != digest0 {
			t.Fatal("Legacy零域没有沿原字节流")
		}
		_, rs := r41VisibilityPublishCases(t, r41VisibilityFind(t, oracle.ConsumerCases, "mixed_default"), PRE2VisibilityGame)
		rsnap := r16Snapshot(t, rs)
		m, err := rsnap.Model(0)
		if err != nil || m.VisibilityDomain != PRE2VisibilityGame || rs.publication.Info().VisibilityDomain != PRE2VisibilityGame {
			t.Fatal("mixed冻结三载体未齐", err)
		}
		copyState := *rs
		clock := copyState.clockHash()
		gameHash := copyState.hash()
		copyState.visibilityDomainBound = false
		if copyState.hash() == gameHash || copyState.clockHash() != clock {
			t.Fatal("Game独立绑定不入state或误掺clock")
		}
		copyState.visibilityDomain = PRE2VisibilityLegacy
		legacyHash := copyState.hash()
		copyState.visibilityDomainBound = true
		if copyState.hash() != legacyHash {
			t.Fatal("Legacy state额外写入新bound零段")
		}
	})
	t.Run("actual_layout_quotes_and_linear_work", func(t *testing.T) {
		c := r41VisibilityFind(t, oracle.ConsumerCases, "plain_hermite")
		d, _ := r41VisibilityCompile(t, c)
		if q, err := d.QuoteVisibilityWork(PRE2VisibilityGame); err != nil || q != 272 {
			t.Fatal("Game新增work不等128*(1+1)+8*2", q, err)
		}
		if q, err := d.QuoteVisibilityWork(PRE2VisibilityLegacy); err != nil || q != 0 {
			t.Fatal("Legacy多收费", q, err)
		}
		if _, err := d.QuoteVisibilityWork(2); err == nil {
			t.Fatal("报价接纳未知域")
		}
		d.emitters = append(d.emitters, d.emitters[0])
		if q, err := d.QuoteVisibilityWork(PRE2VisibilityGame); err != nil || q != 416 {
			t.Fatal("重复消费错误按track指针去重", q, err)
		}
		d.emitters[0].tracks[7].compiledCount = math.MaxInt
		// 内部编译元数据极值只隔离uint64报价溢出，不代表可解析如此大的raw。
		if _, err := d.QuoteVisibilityWork(PRE2VisibilityGame); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("work乘加溢出未拒", err)
		}
		if unsafe.Sizeof(pre2Emitter{}) > 512 || unsafe.Sizeof(pre2Model{}) > 128 || unsafe.Sizeof(PRE2EmitterSnapshot{}) > 192 {
			t.Fatal("新增域越原保守费用，必须修实际预算")
		}
		if unsafe.Offsetof(pre2Emitter{}.visibilityDomain) <= unsafe.Offsetof(pre2Emitter{}.nodeDomain) || unsafe.Offsetof(pre2Model{}.visibilityDomainBound) <= unsafe.Offsetof(pre2Model{}.nodeDomainBound) {
			t.Fatal("独立域layout异常")
		}
		t.Logf("actual layout emitter=%d/model=%d/snapshot=%d/ribbon=%d/publication=%d", unsafe.Sizeof(pre2Emitter{}), unsafe.Sizeof(pre2Model{}), unsafe.Sizeof(PRE2EmitterSnapshot{}), unsafe.Sizeof(RibbonModelState{}), unsafe.Sizeof(ModelPublication{}))
	})
}
