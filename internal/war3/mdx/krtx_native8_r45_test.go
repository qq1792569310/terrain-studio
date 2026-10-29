package mdx

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// 持久独立表在产品执行前冻结；内部轨道字段仅用于核对其中的原始wire与选值。
type r45WireTrack struct {
	Count, Mode         uint32
	GlobalSequence      int32
	Keys                [][2]int64
	FrameValueInOut     [][4]int64
	FrameValueInOutBits [][4]int64
	FrameValueBits      [2]uint32
}

type r45WireQuote struct {
	ParseWorkspaceUpper, TypedDefinitionsUpper, RetainedUpper uint64
	WorkspacePeakUpper, WorkStepsUpper                        uint64
	TrackKeyUpper, SourceNodeUpper, EmitterUpper, LayerUpper  uint64
}

type r45WireExpected struct {
	QuoteSucceeds             *bool
	NativeKRTX8Layout         bool
	Tracks, Keys              uint64
	TextureSlotAtFrame1       *uint32
	TextureSlotAtFrameMinus1  *uint32
	TextureSlotAtGlobalPhase1 *uint32
	Quote                     r45WireQuote
	Samples                   []struct {
		Frame           int32
		F               uint32
		Write           bool
		Word, PriorWord uint32
	}
}

type r45WireCase struct {
	ID           string
	Format       ClassicFormat
	Target       ClassicTarget
	SourceBase64 []byte
	SourceBytes  int
	Structure    struct {
		HasGeometry, HasPRE2, HasRibbon                                         bool
		TexturePath                                                             string
		SequenceStart, SequenceEnd                                              int32
		GlobalPeriods                                                           []uint32
		KRTX, KRTXNative, KRTXTyped, KRHA, KRHANative, KMTF, KRTXInternalBridge r45WireTrack
	}
	ExpectedNative, ExpectedTyped r45WireExpected
	ExpectedIdentity              struct {
		NativeDefinitionKeyHex, TypedDefinitionKeyHex *string
		BaseDefinitionFormulaHex                      string
	}
}

func r45WireInput(t testing.TB) map[string]r45WireCase {
	t.Helper()
	b, err := os.ReadFile("testdata/r45_krtx_native8_reference.json")
	if err != nil {
		t.Fatal("读取R45持久夹具", err)
	}
	var oracle struct {
		SchemaVersion int
		Policy        string
		Cases         []r45WireCase
	}
	if err := json.Unmarshal(b, &oracle); err != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r45-krtx-native8-independent-v1" || len(oracle.Cases) != 24 {
		t.Fatal("R45持久夹具格式", err)
	}
	out := make(map[string]r45WireCase, len(oracle.Cases))
	for _, c := range oracle.Cases {
		if _, duplicate := out[c.ID]; duplicate || len(c.SourceBase64) != c.SourceBytes || c.Target != ClassicKKWEEditorD3D8 {
			t.Fatal("R45样本身份或源长度", c.ID)
		}
		out[c.ID] = c
	}
	return out
}

func r45WireFind(t testing.TB, cases map[string]r45WireCase, id string) r45WireCase {
	t.Helper()
	c, ok := cases[id]
	if !ok {
		t.Fatal("R45缺少样本", id)
	}
	return c
}

func r45Options(c r45WireCase) ClassicCompileOptions {
	return ClassicCompileOptions{Format: c.Format, Target: c.Target}
}

func r45Budget(q RibbonCompileQuote) RibbonCompileBudget {
	return RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper}
}

func r45Quote(t testing.TB, c r45WireCase, native bool) (RibbonCompileQuote, error) {
	t.Helper()
	if native {
		return QuoteGameNativeKRTX8Compile(c.SourceBase64, r45Options(c), 1<<30)
	}
	return QuoteRibbonCompile(c.SourceBase64, r45Options(c), 1<<30)
}

func r45AssertQuote(t testing.TB, c r45WireCase, native bool) {
	t.Helper()
	want := c.ExpectedTyped
	if native {
		want = c.ExpectedNative
	}
	q, err := r45Quote(t, c, native)
	if want.QuoteSucceeds == nil || (err == nil) != *want.QuoteSucceeds {
		t.Fatal("报价资格与独立表不符", c.ID, native, err)
	}
	if err != nil {
		if !errors.Is(err, ErrRibbonInput) {
			t.Fatal("报价错误层级", c.ID, native, err)
		}
		return
	}
	w := want.Quote
	if q.SourceBytes != uint64(c.SourceBytes) || !q.GameVersionAdmissible || q.NativeKRTX8Layout != want.NativeKRTX8Layout ||
		q.ParseWorkspaceUpper != w.ParseWorkspaceUpper || q.TypedDefinitionsUpper != w.TypedDefinitionsUpper ||
		q.RetainedUpper != w.RetainedUpper || q.WorkspacePeakUpper != w.WorkspacePeakUpper || q.WorkStepsUpper != w.WorkStepsUpper ||
		q.TrackKeyUpper != w.TrackKeyUpper || q.SourceNodeUpper != w.SourceNodeUpper || q.EmitterUpper != w.EmitterUpper || q.LayerUpper != w.LayerUpper {
		t.Fatal("报价与独立表不符", c.ID, native, q, w)
	}
}

func r45Compile(t testing.TB, c r45WireCase, native bool) (*RibbonDefinition, RibbonCompileQuote) {
	t.Helper()
	q, err := r45Quote(t, c, native)
	if err != nil {
		t.Fatal("编译前报价", c.ID, native, err)
	}
	var d *RibbonDefinition
	if native {
		d, err = CompileRibbonGameNativeKRTX8(c.SourceBase64, r45Options(c), r45Budget(q))
	} else {
		d, err = CompileRibbonGame(c.SourceBase64, r45Options(c), r45Budget(q))
	}
	if err != nil {
		t.Fatal("RIBB编译", c.ID, native, err)
	}
	var want *string
	if native {
		want = c.ExpectedIdentity.NativeDefinitionKeyHex
	} else {
		want = c.ExpectedIdentity.TypedDefinitionKeyHex
	}
	info := d.Info()
	if want == nil || hex.EncodeToString(info.Key[:]) != *want || info.RetainedBytes > q.RetainedUpper {
		t.Fatal("定义键或实际持有越界", c.ID, native, info, want)
	}
	return d, q
}

func r45CheckTrack(t testing.TB, id string, got *Track, want r45WireTrack) {
	t.Helper()
	if got == nil || got.Interpolation != want.Mode || got.GlobalSequence != want.GlobalSequence || !got.Integer || len(got.Keys) != len(want.Keys) {
		t.Fatal("整数轨头不符", id, got, want)
	}
	for i, key := range want.Keys {
		if got.Keys[i].Frame != int32(key[0]) || uint32(got.Keys[i].TextureID) != uint32(key[1]) {
			t.Fatal("整数轨原帧／DWORD不符", id, i, got.Keys[i], key)
		}
	}
}

func r45Model(t testing.TB, c r45WireCase, native bool) *Model {
	t.Helper()
	m, err := parseModelWithWire(c.SourceBase64, false, native)
	if err != nil || m.LegacyEffectError("RIBB") != nil || len(m.RibbonEmitters) != 1 {
		t.Fatal("完整RIBB模型", c.ID, native, err)
	}
	return m
}

func r45SelectedSlot(t testing.TB, d *RibbonDefinition, frame int32, globals []uint32, flags uint32) (uint32, bool) {
	t.Helper()
	if len(d.emitters) != 1 || d.emitters[0].tracks[3] == nil {
		t.Fatal("缺少已编译KRTX")
	}
	hint := 0
	return ribbonGameTextureSlot(d.emitters[0].tracks[3], ribbonController{sequence: 0, frame: frame, globals: globals, flags: flags}, d.sequences, d.globals, &hint)
}

func r45PublishedSlot(t testing.TB, d *RibbonDefinition, frame int32) uint32 {
	t.Helper()
	s := r16New(t, d)
	c := r16Candidate(t, s, 1, 1)
	sequence, speed, increment := int32(0), float32(0), int32(0)
	if err := c.SetPlayback(ModelPlaybackInput{Sequence: &sequence, FrameMS: &frame, Speed: &speed}); err != nil {
		t.Fatal("选定实际发布帧", err)
	}
	if err := c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &increment}); err != nil {
		t.Fatal("实际动画时间", err)
	}
	pose := r16Pose(0)
	pose.NodeDomain = ClassicNodeGameArithmetic
	pose.RibbonTextureSlotDomain = RIBBTextureSlotGame
	if err := c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }}); err != nil {
		t.Fatal("实际KRTX发布", err)
	}
	next, pub, err := c.Freeze()
	if err != nil || pub.Info().RibbonTextureSlotDomain != RIBBTextureSlotGame {
		t.Fatal("实际publication", err)
	}
	return next.rings[0].slot
}

func TestR45GameRIBBNativeKRTX8WireAndIdentity(t *testing.T) {
	cases := r45WireInput(t)

	t.Run("native_wire_modes_and_adjacent_tracks", func(t *testing.T) {
		for _, id := range []string{"gpu_mode2", "gpu_mode3", "adjacent_mode2", "adjacent_mode3", "native_single_mode2", "native_global_mode3"} {
			c := r45WireFind(t, cases, id)
			m := r45Model(t, c, true)
			r45CheckTrack(t, id, m.RibbonEmitters[0].TextureSlotTrack, c.Structure.KRTX)
			d, _ := r45Compile(t, c, true)
			tr := d.emitters[0].tracks[3]
			if tr == nil || tr.interpolation != c.Structure.KRTX.Mode || tr.compiledCount != int(c.Structure.KRTX.Count) {
				t.Fatal("编译后模式或键数不符", id, tr)
			}
			if c.Structure.KRHA.Count > 0 {
				ha := m.RibbonEmitters[0].HeightAboveTrack
				want := c.Structure.KRHA
				if ha == nil || ha.Interpolation != want.Mode || len(ha.Keys) != len(want.FrameValueInOutBits) {
					t.Fatal("邻接高度轨头", id, ha)
				}
				for i, key := range want.FrameValueInOutBits {
					got := ha.Keys[i]
					if got.Frame != int32(key[0]) || math.Float32bits(got.Value[0]) != uint32(key[1]) || math.Float32bits(got.InTan[0]) != uint32(key[2]) || math.Float32bits(got.OutTan[0]) != uint32(key[3]) {
						t.Fatal("邻接高度轨位字", id, i, got, key)
					}
				}
			}
		}
	})

	t.Run("section_scoped_policy_and_flag", func(t *testing.T) {
		for _, id := range []string{"pseudo_node_krtx", "pseudo_mtls_krtx", "kmtf_typed_mode2"} {
			c := r45WireFind(t, cases, id)
			q, err := r45Quote(t, c, true)
			if err != nil || q.NativeKRTX8Layout {
				t.Fatal("非RIBB属性同名轨污染标志", id, q, err)
			}
			m, err := parseModelWithWire(c.SourceBase64, false, true)
			switch id {
			case "pseudo_node_krtx":
				if err != nil || m.LegacyEffectError("RIBB") == nil {
					t.Fatal("节点错误未登记", err)
				}
				if _, err := NativeAnimationHandleRetained(m); err == nil {
					t.Fatal("坏节点未影响HANIM")
				}
			case "pseudo_mtls_krtx":
				if err == nil || m != nil {
					t.Fatal("材质伪轨未在解析层拒绝")
				}
			case "kmtf_typed_mode2":
				if err != nil || len(m.Materials) != 1 || len(m.Materials[0].Layers) != 1 {
					t.Fatal("材质表", err)
				}
				tr, want := m.Materials[0].Layers[0].TextureTrack, c.Structure.KMTF
				if tr == nil || tr.Interpolation != want.Mode || len(tr.Keys) != len(want.FrameValueInOut) {
					t.Fatal("KMTF原16B布局", tr)
				}
				for i, k := range want.FrameValueInOut {
					if tr.Keys[i].Frame != int32(k[0]) || uint32(tr.Keys[i].TextureID) != uint32(k[1]) {
						t.Fatal("KMTF原DWORD", i, tr.Keys[i], k)
					}
				}
				r45Compile(t, c, true)
				r45Compile(t, c, false)
			}
		}
	})

	t.Run("quote_parser_boundaries_and_shore_classification", func(t *testing.T) {
		for _, c := range cases {
			if c.Format != ClassicBinaryMDX {
				continue
			}
			r45AssertQuote(t, c, true)
			r45AssertQuote(t, c, false)
			q, err := r45Quote(t, c, true)
			shore, shoreErr := QuoteGameShoreCompile(c.SourceBase64, r45Options(c), 1<<30)
			if (err == nil) != (shoreErr == nil) || err == nil && q != shore {
				t.Fatal("普通与岸浪报价策略不同", c.ID, q, shore, err, shoreErr)
			}
			if shoreErr != nil && errors.Is(shoreErr, ErrNativeBinaryRejected) {
				t.Fatal("轨道故障被误归类为原生固定块拒绝", c.ID, shoreErr)
			}
		}
		c := r45WireFind(t, cases, "zero_count_mode3")
		for _, native := range []bool{false, true} {
			m, err := parseModelWithWire(c.SourceBase64, false, native)
			if err != nil || m.LegacyEffectError("RIBB") == nil {
				t.Fatal("零count应由RIBB解析登记", native, err)
			}
			if _, err := NativeAnimationHandleRetained(m); err == nil {
				t.Fatal("零count被HANIM忽略", native)
			}
		}
		badHeader := append([]byte(nil), c.SourceBase64...)
		badHeader[0] = 'X'
		if _, err := QuoteGameShoreCompile(badHeader, r45Options(c), 1<<30); !errors.Is(err, ErrNativeBinaryRejected) {
			t.Fatal("岸浪明确原生拒绝分类丢失", err)
		}
		if _, err := QuoteGameNativeKRTX8Compile(badHeader, r45Options(c), 1<<30); err == nil || errors.Is(err, ErrNativeBinaryRejected) {
			t.Fatal("普通Game错误边界改变", err)
		}
	})

	t.Run("same_raw_dual_interpretation_and_key", func(t *testing.T) {
		for _, id := range []string{"dual_mode2", "dual_mode3"} {
			c := r45WireFind(t, cases, id)
			for _, native := range []bool{false, true} {
				m := r45Model(t, c, native)
				want := c.Structure.KRTXTyped
				if native {
					want = c.Structure.KRTXNative
					if m.RibbonEmitters[0].HeightAboveTrack == nil || len(m.RibbonEmitters[0].HeightAboveTrack.Keys) != 1 || math.Float32bits(m.RibbonEmitters[0].HeightAboveTrack.Keys[0].Value[0]) != c.Structure.KRHANative.FrameValueBits[1] {
						t.Fatal("原生解释丢失相邻KRHA", id)
					}
				} else if m.RibbonEmitters[0].HeightAboveTrack != nil {
					t.Fatal("typed解释不应解析KRHA", id)
				}
				r45CheckTrack(t, id, m.RibbonEmitters[0].TextureSlotTrack, want)
				d, _ := r45Compile(t, c, native)
				wantSlot := c.ExpectedTyped.TextureSlotAtFrameMinus1
				if native {
					wantSlot = c.ExpectedNative.TextureSlotAtFrameMinus1
				}
				word, write := r45SelectedSlot(t, d, -1, nil, 0)
				if wantSlot == nil || !write || word != *wantSlot || r45PublishedSlot(t, d, -1) != *wantSlot {
					t.Fatal("同源双解释选值", id, native, word, write, wantSlot)
				}
			}
			old, _ := r45Compile(t, c, false)
			newer, _ := r45Compile(t, c, true)
			if old.Info().Key == newer.Info().Key || old.Info().SourceSHA != newer.Info().SourceSHA {
				t.Fatal("同源分歧物理键", id)
			}
		}
	})

	t.Run("work_quote_budget_and_layout", func(t *testing.T) {
		if unsafe.Sizeof(RibbonCompileQuote{}) != 128 || unsafe.Offsetof(RibbonCompileQuote{}.GameVersionAdmissible) != 120 || unsafe.Offsetof(RibbonCompileQuote{}.NativeKRTX8Layout) != 121 {
			t.Fatal("报价结构布局变化")
		}
		for _, id := range []string{"dual_mode2", "dual_mode3"} {
			c := r45WireFind(t, cases, id)
			d, q := r45Compile(t, c, true)
			old, err := r45Quote(t, c, false)
			if err != nil || q.ParseWorkspaceUpper-old.ParseWorkspaceUpper != 168 || q.RetainedUpper-old.RetainedUpper != 432 || q.WorkspacePeakUpper-old.WorkspacePeakUpper != 1032 || q.WorkStepsUpper-old.WorkStepsUpper != 59 {
				t.Fatal("双解释预算差", id, q, old, err)
			}
			if d.Info().RetainedBytes > q.RetainedUpper {
				t.Fatal("实际持有超过报价", id)
			}
			if _, err := QuoteGameNativeKRTX8Compile(c.SourceBase64, r45Options(c), q.WorkStepsUpper-1); !errors.Is(err, ErrRibbonBudget) {
				t.Fatal("缺少57逻辑工作或上界门", err)
			}
			if exact, err := QuoteGameNativeKRTX8Compile(c.SourceBase64, r45Options(c), q.WorkStepsUpper); err != nil || exact != q {
				t.Fatal("精确工作预算", exact, err)
			}
			b := r45Budget(q)
			b.MaxWorkspaceBytes--
			if _, err := CompileRibbonGameNativeKRTX8(c.SourceBase64, r45Options(c), b); !errors.Is(err, ErrRibbonBudget) {
				t.Fatal("峰值预算门", err)
			}
		}
		if _, ok := ribAdd(math.MaxUint64-56, 57); ok {
			t.Fatal("57字节逻辑工作溢出未拒绝")
		}
	})

	t.Run("shared_readers_retention_and_dependencies", func(t *testing.T) {
		for _, id := range []string{"mixed_fx_mode2", "mixed_geos_mode3"} {
			c := r45WireFind(t, cases, id)
			m := r45Model(t, c, true)
			if handle, err := NativeAnimationHandleRetained(m); err != nil || !handle {
				t.Fatal("共同HANIM资格", id, handle, err)
			}
			r, _ := r45Compile(t, c, true)
			p, err := CompilePRE2GameNativeKRTX8(c.SourceBase64, r45Options(c))
			if err != nil || !p.Info().Dependencies.RIBB || !p.Info().Dependencies.PRE2 || !r.Info().Dependencies.RIBB || !r.Info().Dependencies.PRE2 {
				t.Fatal("PRE2与RIBB共同依赖", id, err)
			}
			mesh, err := CompileClassicGameNodeArithmeticNativeKRTX8(c.SourceBase64, r45Options(c))
			if c.Structure.HasGeometry {
				if err != nil || !mesh.Info().Dependencies.RIBB || !mesh.Info().Dependencies.PRE2 {
					t.Fatal("混合GEOS共同依赖", id, err)
				}
			} else if !errors.Is(err, ErrNoGeometry) {
				t.Fatal("纯效果主网格边界", id, err)
			}
		}
		bad := r45WireFind(t, cases, "mixed_bad_ribb_zero_count")
		q, err := r45Quote(t, bad, true)
		if err != nil || !q.NativeKRTX8Layout {
			t.Fatal("坏RIBB只应通过结构预扫", q, err)
		}
		m, err := parseModelWithWire(bad.SourceBase64, false, true)
		if err != nil || m.LegacyEffectError("RIBB") == nil || len(m.ParticleEmitters2) != 1 {
			t.Fatal("延后RIBB错误与PRE2实际声明", err)
		}
		if _, err := NativeAnimationHandleRetained(m); err == nil || !strings.Contains(err.Error(), "RIBB") {
			t.Fatal("HANIM未传播RIBB错误", err)
		}
		if _, err := CompileClassicGameNodeArithmeticNativeKRTX8(bad.SourceBase64, r45Options(bad)); err == nil || !strings.Contains(err.Error(), "RIBB") {
			t.Fatal("Classic绕过RIBB错误", err)
		}
		if _, err := CompilePRE2GameNativeKRTX8(bad.SourceBase64, r45Options(bad)); err == nil || !strings.Contains(err.Error(), "RIBB") {
			t.Fatal("PRE2绕过RIBB错误", err)
		}
		if _, err := CompileRibbonGameNativeKRTX8(bad.SourceBase64, r45Options(bad), r45Budget(q)); err == nil {
			t.Fatal("RIBB坏源未拒绝")
		}
	})

	t.Run("legacy_game_typed_mdl_and_kmtf", func(t *testing.T) {
		for _, id := range []string{"typed_mode2", "typed_mode3"} {
			c := r45WireFind(t, cases, id)
			m := r45Model(t, c, false)
			tr, want := m.RibbonEmitters[0].TextureSlotTrack, c.Structure.KRTX
			if tr == nil || tr.Interpolation != want.Mode || len(tr.Keys) != len(want.FrameValueInOut) {
				t.Fatal("旧typed轨头", id, tr)
			}
			for i, k := range want.FrameValueInOut {
				if tr.Keys[i].Frame != int32(k[0]) || uint32(tr.Keys[i].TextureID) != uint32(k[1]) {
					t.Fatal("旧typed原整数", id, i, tr.Keys[i], k)
				}
			}
			r45Compile(t, c, false)
		}
		for _, id := range []string{"plain_mode0", "plain_mode1", "plain_no_krtx", "kmtf_typed_mode2", "mdl_hermite", "mdl_bezier"} {
			c := r45WireFind(t, cases, id)
			newer, q := r45Compile(t, c, true)
			old, oldq := r45Compile(t, c, false)
			if q.NativeKRTX8Layout || q != oldq || newer.Info().Key != old.Info().Key {
				t.Fatal("无分歧输入身份或预算变化", id, q, oldq)
			}
			if c.Format != ClassicTextMDL {
				continue
			}
			compiled, err := CompileMDL(c.SourceBase64)
			if err != nil {
				t.Fatal("真实文本编码", id, err)
			}
			want := c.Structure.KRTXInternalBridge
			var wire bytes.Buffer
			wire.WriteString("KRTX")
			for _, word := range []uint32{uint32(len(want.FrameValueInOut)), want.Mode, uint32(want.GlobalSequence)} {
				if err := binary.Write(&wire, binary.LittleEndian, word); err != nil {
					t.Fatal(err)
				}
			}
			for _, key := range want.FrameValueInOut {
				for _, word := range key {
					if err := binary.Write(&wire, binary.LittleEndian, uint32(word)); err != nil {
						t.Fatal(err)
					}
				}
			}
			if !bytes.Contains(compiled.Binary, wire.Bytes()) {
				t.Fatal("文本内部typed16桥与独立字段不符", id)
			}
			if word, write := r45SelectedSlot(t, newer, 1, nil, 0); c.ExpectedNative.TextureSlotAtFrame1 == nil || !write || word != *c.ExpectedNative.TextureSlotAtFrame1 {
				t.Fatal("真实文本Game选值", id, word, write)
			}
		}
	})

	t.Run("native8_ribbon_runtime_selected_value", func(t *testing.T) {
		for _, id := range []string{"gpu_mode2", "gpu_mode3", "adjacent_mode2", "adjacent_mode3"} {
			c := r45WireFind(t, cases, id)
			d, _ := r45Compile(t, c, true)
			word, write := r45SelectedSlot(t, d, 1, nil, 0)
			if c.ExpectedNative.TextureSlotAtFrame1 == nil || !write || word != *c.ExpectedNative.TextureSlotAtFrame1 || r45PublishedSlot(t, d, 1) != *c.ExpectedNative.TextureSlotAtFrame1 {
				t.Fatal("实际frame1选值", id, word, write)
			}
		}
		single := r45WireFind(t, cases, "native_single_mode2")
		d, _ := r45Compile(t, single, true)
		for _, s := range single.ExpectedNative.Samples {
			word, write := r45SelectedSlot(t, d, s.Frame, nil, s.F)
			if write != s.Write || write && word != s.Word {
				t.Fatal("单键F门", s, word, write)
			}
			ring := newRibbonRing(d.emitters[0].public)
			ring.slot = s.PriorWord
			controller := ribbonController{sequence: 0, frame: s.Frame, flags: s.F}
			if err := ring.publishProperties(d.emitters[0], controller, d.sequences, d.globals, RIBBVisibilityGame, RIBBScalarGame, RIBBTextureSlotGame); err != nil {
				t.Fatal("单键实际属性发布", err)
			}
			held := s.PriorWord
			if s.Write {
				held = s.Word
			}
			if ring.slot != held {
				t.Fatal("单键无写未保留原slot", s, ring.slot)
			}
		}
		global := r45WireFind(t, cases, "native_global_mode3")
		d, _ = r45Compile(t, global, true)
		word, write := r45SelectedSlot(t, d, 1, []uint32{1}, 0)
		if global.ExpectedNative.TextureSlotAtGlobalPhase1 == nil || !write || word != *global.ExpectedNative.TextureSlotAtGlobalPhase1 || !reflect.DeepEqual(d.GlobalSequences(), global.Structure.GlobalPeriods) {
			t.Fatal("实际全局序列选值", word, write)
		}
	})
}
