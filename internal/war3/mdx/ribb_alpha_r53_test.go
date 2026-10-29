package mdx

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"strings"
	"testing"
)

type r53AlphaRing struct {
	Capacity, Head, Tail, IndexCount, VertexCount, RuntimeFlags, LastTick uint32
	EmissionRate, LifeSpan, Above, Below                                  float32
	Ready                                                                 bool
	WORD                                                                  []uint16
	LivePositions                                                         [][3]float32
	RemainingZeroVertices                                                 int
}

type r53AlphaOverride struct {
	StepIndex                        int
	Accepted, BeforeTick             bool
	Error                            string
	AlphaByte, PackedARGB, TickCalls uint32
	Ring                             *r53AlphaRing
}

type r53AlphaOracle struct {
	SchemaVersion   int
	Policy          string
	ConversionCases []struct {
		ID                   string
		ValueBits, AlphaByte uint32
	}
	R43Overrides       map[string]r53AlphaOverride
	PublicationWitness struct {
		SequenceStart, SequenceEnd                                            int32
		KeyFrames                                                             [2]int32
		KeyValues                                                             [2]float32
		Interpolation                                                         uint32
		GlobalSequence                                                        int32
		AllTangentsZero                                                       bool
		Frames                                                                [3]int32
		Ticks                                                                 [3]uint32
		Increments                                                            [3]int32
		WorldX                                                                [3]float32
		RGB                                                                   uint32
		GameAlpha, LegacyAlpha                                                [3]uint32
		FrameMS                                                               int32
		ValueNumerator, ValueDenominator, QNumerator, QDenominator, Truncated int32
		GamePackedARGB, LegacyPackedARGB                                      uint32
	}
}

func r53AlphaExpected(t testing.TB) r53AlphaOracle {
	t.Helper()
	raw, err := os.ReadFile(os.Getenv("R53_ALPHA_EXPECTED"))
	var o r53AlphaOracle
	if err != nil || json.Unmarshal(raw, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r53-game-ribb-alpha-independent-r0" || len(o.ConversionCases) != 13 || len(o.R43Overrides) != 4 {
		t.Fatal("R53共同独立预期缺失或格式不同", err)
	}
	return o
}

// 四旧ID只在本轮被替换的step使用新字面，其余旧gold正文保持。
func r53R43Override(t testing.TB, id string, step int) (r53AlphaOverride, bool) {
	t.Helper()
	switch id {
	case "alpha_negative_q", "alpha_infinite_q", "plain_alpha_write_error", "mixed_alpha_write_error":
		o := r53AlphaExpected(t)
		w, ok := o.R43Overrides[id]
		if !ok {
			t.Fatal("R53缺少四旧ID覆盖", id)
		}
		return w, step == w.StepIndex
	default:
		return r53AlphaOverride{}, false
	}
}

func r53CheckR43Publication(t testing.TB, s *RibbonModelState, w r53AlphaOverride) {
	t.Helper()
	r := w.Ring
	snap := r16Snapshot(t, s)
	e, err := snap.Emitter(0)
	if r == nil || err != nil || !w.Accepted || w.Error != "" || w.BeforeTick || e.PackedARGB != w.PackedARGB || e.PackedARGB>>24 != w.AlphaByte || e.Capacity != r.Capacity || e.Head != r.Head || e.Tail != r.Tail || e.IndexCount != r.IndexCount || e.VertexCount != r.VertexCount || e.RuntimeFlags != r.RuntimeFlags || s.rings[0].ready != r.Ready || s.rings[0].lastTick != r.LastTick || s.rings[0].above != r.Above || s.rings[0].below != r.Below || s.rings[0].rate != r.EmissionRate || s.rings[0].life != r.LifeSpan {
		t.Fatal("R53旧合法源的当前接纳/字节/环不同", e, r, err)
	}
	if len(r.LivePositions)+r.RemainingZeroVertices != int(e.VertexCount) || len(r.WORD) != int(e.IndexCount) {
		t.Fatal("R53新增环预期范围不同")
	}
	for i := uint32(0); i < e.VertexCount; i++ {
		v, err := snap.Vertex(0, i)
		want := [3]float32{}
		if int(i) < len(r.LivePositions) {
			want = r.LivePositions[i]
		}
		if err != nil || v.Position != want {
			t.Fatal("R53新接纳step的全部位置", i, v, want, err)
		}
	}
	for i, word := range r.WORD {
		got, err := snap.Index(0, uint32(i))
		if err != nil || got != word {
			t.Fatal("R53新接纳step的WORD", i, got, word, err)
		}
	}
	for _, age := range s.rings[0].ages {
		if age != 0 {
			t.Fatal("R53单个阈值端点出生后年龄应为0", age)
		}
	}
}

func r53AlphaDefinition(t testing.TB, alpha string) *RibbonDefinition {
	t.Helper()
	node := strings.Replace(r16Node(0, -1), "static Alpha 1,", alpha, 1)
	node = strings.Replace(node, "static HeightAbove 1,", "static HeightAbove 64,", 1)
	node = strings.Replace(node, "static HeightBelow 1,", "static HeightBelow 32,", 1)
	source := strings.Replace(string(r16Source(node, 1)), "Interval {0,1000}", "Interval {0,2000}", 1)
	opt := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
	q, err := QuoteRibbonCompile([]byte(source), opt, 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	d, err := CompileRibbonGame([]byte(source), opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

const r53AlphaHermite = `Alpha 2 { Hermite, 0: 1, InTan 0, OutTan 0, 1000: 1, InTan 0, OutTan 0, }`

func r53AlphaPublish(t testing.TB, s *RibbonModelState, sample uint64, frame int32, seek bool, increment int32, tick uint32, x float32) *RibbonModelState {
	t.Helper()
	c := r16Candidate(t, s, sample, 1)
	speed := float32(0)
	control := ModelPlaybackInput{Speed: &speed}
	if seek {
		control.FrameMS = &frame
	}
	if err := c.SetPlayback(control); err != nil {
		t.Fatal(err)
	}
	if err := c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &increment}); err != nil {
		t.Fatal(err)
	}
	in := r16Pose(x)
	in.NodeDomain, in.RibbonScalarDomain = ClassicNodeGameArithmetic, RIBBScalarGame
	calls := 0
	if err := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls++; return tick, nil }}); err != nil || calls != 1 {
		t.Fatal("R53真实KRAL发布未继续ReadTick", err, calls)
	}
	next, _, err := c.Freeze()
	if err != nil || next.controller.frame != frame {
		t.Fatal("R53冻结时间不同", err)
	}
	return next
}

func TestR53GameRIBBAlphaConversion(t *testing.T) {
	o := r53AlphaExpected(t)
	t.Run("signed_low8_and_exception_zero", func(t *testing.T) {
		for _, c := range o.ConversionCases {
			if got := ribbonGameAlphaByte(math.Float32frombits(c.ValueBits)); got != c.AlphaByte {
				t.Fatal("R53独立截断字节不同", c.ID, got, c.AlphaByte)
			}
		}
	})
	t.Run("r45_hermite_875_and_pref", func(t *testing.T) {
		d := r53AlphaDefinition(t, r53AlphaHermite)
		w := o.PublicationWitness
		tr := d.emitters[0].tracks[5]
		if d.sequences[0].Start != w.SequenceStart || d.sequences[0].End != w.SequenceEnd || tr.interpolation != w.Interpolation || tr.global != w.GlobalSequence || len(tr.keys) != 2 || !w.AllTangentsZero {
			t.Fatal("R45同一KRAL轨道资格不同")
		}
		for i, k := range tr.keys {
			if k.Frame != w.KeyFrames[i] || k.Value[0] != w.KeyValues[i] || k.InTan != ([4]float32{}) || k.OutTan != ([4]float32{}) {
				t.Fatal("R45键/切线不同", i, k)
			}
		}
		cache := 0
		for _, preF := range []uint32{0, 1} {
			v, write := ribbonGameScalar(tr, ribbonController{sequence: 0, frame: w.FrameMS, flags: preF}, d.sequences, d.globals, &cache)
			if !write || v != float32(w.ValueNumerator)/float32(w.ValueDenominator) || ribbonGameAlphaByte(v) != w.GameAlpha[2] {
				t.Fatal("875两键F0/F1实际值或字节不同", v, write)
			}
		}
		single := r53AlphaDefinition(t, `Alpha 1 { DontInterp, 0: 3.4028234663852886e38, }`)
		r := newRibbonRing(single.emitters[0].public)
		r.argb, r.trackCache[5] = 0x55abcdef, 7
		r.publishProperties(single.emitters[0], ribbonController{sequence: 0, flags: 1}, single.sequences, single.globals, RIBBVisibilityGame, RIBBScalarGame, RIBBTextureSlotLegacy)
		if r.argb != 0x55abcdef || r.trackCache[5] != 0 {
			t.Fatal("单键F1必须先lookup但不转换/覆盖ARGB")
		}
	})
}

func TestR53GameRIBBAlphaPublication(t *testing.T) {
	o := r53AlphaExpected(t)
	t.Run("negative_and_overflow_actual_publication", func(t *testing.T) {
		d := r53AlphaDefinition(t, r53AlphaHermite)
		s := r16New(t, d)
		w := o.PublicationWitness
		var old *RibbonRenderSnapshot
		for i, frame := range w.Frames {
			s = r53AlphaPublish(t, s, uint64(i+1), frame, i != 1, w.Increments[i], w.Ticks[i], w.WorldX[i])
			e, err := r16Snapshot(t, s).Emitter(0)
			if err != nil || e.PackedARGB != w.RGB|w.GameAlpha[i]<<24 {
				t.Fatal("实际冻结ARGB不同", i, e, err)
			}
			if i == 1 {
				old = r16Snapshot(t, s)
			}
		}
		e, _ := r16Snapshot(t, s).Emitter(0)
		prior, _ := old.Emitter(0)
		if e.PackedARGB != w.GamePackedARGB || e.IndexCount != 6 || e.VertexCount != 20 || prior.PackedARGB != w.RGB|w.GameAlpha[1]<<24 {
			t.Fatal("新244未进入非空strip或污染旧快照", e, prior)
		}
		// 原有限MaxFloat32键保持，只有其派生qInf现在消费哨兵低字节0。
		overflow := r53AlphaDefinition(t, `Alpha 2 { Linear, 0: 1, 1000: 3.4028234663852886e38, }`)
		v := r53AlphaPublish(t, r16New(t, overflow), 1, 0, true, 0, 0, 0)
		first := r16Snapshot(t, v)
		v = r53AlphaPublish(t, v, 2, 1000, true, 250, 250, 32)
		after, _ := r16Snapshot(t, v).Emitter(0)
		before, _ := first.Emitter(0)
		want := o.R43Overrides["plain_alpha_write_error"]
		if after.PackedARGB != want.PackedARGB || after.PackedARGB>>24 != want.AlphaByte || before.PackedARGB != w.LegacyPackedARGB || after.IndexCount != want.Ring.IndexCount {
			t.Fatal("派生Inf未接纳为alpha0或改写旧根", after, before)
		}
	})
	t.Run("abort_clone_reframe_and_unchanged_quote", func(t *testing.T) {
		d := r53AlphaDefinition(t, r53AlphaHermite)
		s := r53AlphaPublish(t, r16New(t, d), 1, 500, true, 0, 0, 0)
		before, pub, ring := s.digest, s.publication, s.rings[0].hash()
		q, err := s.QuoteUpdate(1)
		if err != nil {
			t.Fatal(err)
		}
		c := r16Candidate(t, s, 2, 1)
		frame := o.PublicationWitness.FrameMS
		if err := c.SetPlayback(ModelPlaybackInput{FrameMS: &frame}); err != nil {
			t.Fatal(err)
		}
		failure := errors.New("R53受控Tick失败")
		in := r16Pose(32)
		in.NodeDomain, in.RibbonScalarDomain = ClassicNodeGameArithmetic, RIBBScalarGame
		if err := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, failure }}); !errors.Is(err, failure) {
			t.Fatal("alpha转换后仍须进入真实失败hook", err)
		}
		c.Abort()
		if s.digest != before || s.publication != pub || s.rings[0].hash() != ring || s.WarmClone() != s {
			t.Fatal("失败改写旧状态或warm根")
		}
		clone, err := s.CloneNative(RibbonModelKey{"r16", 2, 1}, 0, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		clone = r53AlphaPublish(t, clone, 2, frame, true, 250, 250, 32)
		if clone.rings[0].argb != o.PublicationWitness.GamePackedARGB || s.rings[0].argb != o.PublicationWitness.RGB|o.PublicationWitness.GameAlpha[0]<<24 {
			t.Fatal("clone字节未独立或修改原型")
		}
		c = r16Candidate(t, clone, 3, 0)
		kept, keptPub, err := c.Freeze()
		if err != nil || keptPub.NodePose().Info().BodyKey != clone.publication.NodePose().Info().BodyKey || keptPub.Info().LastPoseStamp != clone.publication.Info().LastPoseStamp || kept.rings[0].argb != clone.rings[0].argb {
			t.Fatal("重封重采样或丢真实pose", err)
		}
		nextQuote, err := clone.QuoteUpdate(1)
		// before身份自然随已接纳正文变化；这里只比较原容量与分配/工作上界。
		nextQuote.BeforeDigest = q.BeforeDigest
		if err != nil || q != nextQuote {
			t.Fatal("相同容量/已发布根不应改变原报价", q, nextQuote, err)
		}
		budget := r16Budget()
		budget.MaxRuntimeBytes = q.RuntimePeakUpper - 1
		if _, err := s.BeginUpdate(r16Stamp(4), q, budget); !errors.Is(err, ErrRibbonBudget) || s.digest != before {
			t.Fatal("原紧预算必须在候选前拒绝且保根", err)
		}
	})
}
