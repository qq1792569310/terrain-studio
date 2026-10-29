package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

type r44TValue struct {
	Hint, Count        int
	Write              bool
	Word, HeldWord     uint32
	Delta, Denominator int32
	RatioBits          uint32
}
type r44TRing struct {
	r43SRing
	TextureSlot uint32
	TrackCache  [6]int
}
type r44TStep struct {
	Time                                            ClassicTime
	GlobalPhases                                    []uint32
	TextureSlotPreF                                 bool
	TickMS                                          uint32
	IncrementMS, FrameMS                            int32
	WorldWar3, World                                [16]float32
	ExpectedGame, ExpectedLegacy, ExpectedNode1Game r44TRing
}
type r44TC struct {
	ID, SourceBase64                                           string
	Format                                                     ClassicFormat
	Bytes                                                      int
	HasGeometry, HasPRE2, HasRibbon                            bool
	CompareLegacy                                              bool
	Keys                                                       [][4]float64
	Sequences                                                  [][2]int32
	Periods                                                    []uint32
	Interpolation                                              uint32
	GlobalSequence                                             int32
	InitialHint                                                int
	InitialWord                                                uint32
	InternalArithmeticOnly, PrivateLookupOnly, CompileRejected bool
	Steps                                                      []r44TStep
	ExpectedGame, ExpectedLegacy                               []r44TValue
	Rows, Columns                                              uint32
	Life                                                       float32
}
type r44TUV struct {
	ID                   string
	Rows, Columns, Slot  uint32
	Life, Age            float32
	GameBits, LegacyBits [3]uint32
}
type r44TOracle struct {
	SchemaVersion, Revision int
	Policy                  string
	Cases, ConsumerCases    []r44TC
	UVCases                 []r44TUV
	SnapshotCases           r42SnapshotCase
	HashContract            struct {
		Tag, SourcePrefix                                                            string
		TagBytes, SourcePrefixBytes                                                  int
		StateSegmentBytes, VisualSegmentBytes, CatalogSegmentBytes, DrawSegmentBytes int
	}
}

func r44TInput(t testing.TB) r44TOracle {
	t.Helper()
	p := filepath.Join("..", "..", "..", "tmp", "r44-game-ribb-krtx-20261029", "a", "cpu-expected-r1.json")
	st, err := os.Stat(p)
	if err != nil || st.Size() != 1552209 || st.ModTime().UnixNano() != 1793279290783732400 {
		t.Fatal("R44独立CPU来源", err)
	}
	b, err := os.ReadFile(p)
	var o r44TOracle
	if err != nil || json.Unmarshal(b, &o) != nil || o.SchemaVersion != 1 || o.Revision != 1 || o.Policy != "r44-game-ribb-texture-slot-independent-r0" || len(o.Cases) != 21 || len(o.ConsumerCases) != 12 || len(o.UVCases) != 8 {
		t.Fatal("R44独立CPU表格式", err)
	}
	return o
}
func r44TFind(t testing.TB, cs []r44TC, id string) r44TC {
	t.Helper()
	for _, c := range cs {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("冻结KRTX表缺项", id)
	return r44TC{}
}
func r44TRaw(t testing.TB, c r44TC) []byte {
	t.Helper()
	return r42VRaw(t, r42VC{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: c.Bytes})
}
func r44TCompile(t testing.TB, c r44TC) (*RibbonDefinition, []byte) {
	t.Helper()
	return r42VCompile(t, r42VC{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: c.Bytes})
}
func r44TMath(t testing.TB, c r44TC) {
	t.Helper()
	var tr *classicTrack
	var seqs []ClassicSequenceInfo
	periods := c.Periods
	if c.InternalArithmeticOnly {
		// signed极值仅核已交选点算术，不扩公开raw准入。
		tr = &classicTrack{global: c.GlobalSequence, interpolation: c.Interpolation, dimensions: 1, integer: true, compiledCount: len(c.Keys)}
		for _, k := range c.Keys {
			tr.keys = append(tr.keys, TrackKey{Frame: int32(k[0]), TextureID: int32(uint32(k[1]))})
		}
		for _, sq := range c.Sequences {
			seqs = append(seqs, ClassicSequenceInfo{Start: sq[0], End: sq[1], Compiled: true})
			tr.windows = append(tr.windows, TrackWindow{Count: len(tr.keys)})
		}
	} else {
		d, _ := r44TCompile(t, c)
		tr, seqs, periods = d.emitters[0].tracks[3], d.sequences, d.globals
	}
	hint, held := c.InitialHint, c.InitialWord
	oldHint, oldHeld := hint, held
	for i, st := range c.Steps {
		cc := ribbonController{sequence: st.Time.Sequence, frame: st.Time.FrameMS, globals: st.GlobalPhases, previewGlobal: math.MaxUint32}
		if st.TextureSlotPreF {
			cc.flags = 1
		}
		want := c.ExpectedGame[i]
		if tr != nil && tr.compiledCount != 0 {
			probe := hint
			_, _, ratio, count, _ := ribbonGameScalarPair(tr, cc, seqs, periods, &probe)
			if probe != want.Hint || count != want.Count || math.Float32bits(ratio) != want.RatioBits {
				t.Fatal("独立KRTX选点/实际global槽", c.ID, i, probe, count, math.Float32bits(ratio), want)
			}
		}
		word, write := ribbonGameTextureSlot(tr, cc, seqs, periods, &hint)
		if hint != want.Hint || write != want.Write || write && word != want.Word {
			t.Fatal("原DWORD/effective0/lookup/F", c.ID, i, hint, write, word, want)
		}
		if write {
			held = word
		}
		if held != want.HeldWord {
			t.Fatal("KRTX no-write未保前值", c.ID, i, held, want)
		}
		_, oldWord, oldWrite := ribbonSample(tr, cc.sequence, cc.frame, cc.globals, periods, seqs, st.TextureSlotPreF, true, &oldHint)
		old := c.ExpectedLegacy[i]
		if oldWrite {
			oldHeld = oldWord
		}
		if oldWrite != old.Write || oldHint != old.Hint || oldHeld != old.HeldWord {
			t.Fatal("Legacy整数caller变化", c.ID, i, oldWrite, oldHint, oldHeld, old)
		}
	}
}
func r44TExpected(t testing.TB, s *RibbonModelState, w r44TRing) {
	t.Helper()
	r43SExpected(t, s, w.r43SRing)
	if s.rings[0].slot != w.TextureSlot || s.rings[0].trackCache != w.TrackCache {
		t.Fatal("完整DWORD与六cache", s.rings[0].slot, s.rings[0].trackCache, w.TextureSlot, w.TrackCache)
	}
}
func r44TPublish(t testing.TB, c r44TC, domain RIBBTextureSlotDomain, node ClassicNodeDomain) *RibbonModelState {
	t.Helper()
	d, raw := r44TCompile(t, c)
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
			seq, frame, speed := int32(0), st.FrameMS, float32(0)
			if err := candidate.SetPlayback(ModelPlaybackInput{Sequence: &seq, FrameMS: &frame, Speed: &speed}); err != nil {
				t.Fatal(err)
			}
		}
		if err := candidate.AdvanceAnimation(ModelAnimationInput{IncrementMS: &st.IncrementMS}); err != nil {
			t.Fatal(err)
		}
		if (candidate.next.controller.flags&1 != 0) != st.TextureSlotPreF {
			t.Fatal("实际preF与冻结KRTX输入不同", c.ID, i)
		}
		ticks := 0
		hooks := ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { ticks++; return st.TickMS, nil }}
		if particles != nil {
			stamp := r16Stamp(uint64(i + 1))
			var err error
			particles, err = particles.BeginStep(PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: uint64(i + 1), PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision})
			if err != nil {
				t.Fatal(err)
			}
			if err = particles.Step(float32(st.IncrementMS) * .001); err != nil {
				t.Fatal(err)
			}
			hooks.PublishPRE2Node = func(n *ModelNodePublication) error { return particles.PublishModelNode(PRE2ModelKey{"r16", 1, 1}, n) }
		}
		in := ModelPoseInput{InstanceWorld: st.WorldWar3, NodeDomain: node, RibbonVisibilityDomain: RIBBVisibilityGame, RibbonScalarDomain: RIBBScalarGame, RibbonTextureSlotDomain: domain}
		if err := candidate.Publish(in, hooks); err != nil || ticks != 1 {
			t.Fatal("真实KRTX发布", c.ID, i, err, ticks)
		}
		var pub *ModelPublication
		var err error
		s, pub, err = candidate.Freeze()
		if err != nil || pub.Info().RibbonTextureSlotDomain != domain || pub.Info().RibbonScalarDomain != RIBBScalarGame || pub.Info().RibbonVisibilityDomain != RIBBVisibilityGame {
			t.Fatal("publication独立域丢失", err)
		}
		if c.HasGeometry {
			var mesh *ClassicDefinition
			options := ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}
			if node == ClassicNodeGameArithmetic {
				mesh, err = CompileClassicGameNodeArithmetic(raw, options)
			} else {
				mesh, err = CompileClassic(raw, options)
			}
			if err != nil {
				t.Fatal(err)
			}
			if mesh.Info().NodeDomain != node {
				t.Fatal("GEOS定义未匹配本次publication节点域")
			}
			// 沿R37真实Game标量前置与同一opaque publication采样，不构造跨域替身。
			r37Sample(t, mesh, pub.ClassicInput(255).Time, pub)
		}
		want := st.ExpectedLegacy
		if domain == RIBBTextureSlotGame {
			want = st.ExpectedGame
			if node == ClassicNodeGameArithmetic {
				want = st.ExpectedNode1Game
			}
		}
		r44TExpected(t, s, want)
	}
	return s
}
func r44TBound(s *RibbonModelState) bool {
	return s.nodeDomainBound || s.visibilityDomainBound || s.ribbonVisibilityDomainBound || s.ribbonScalarDomainBound || s.ribbonTextureSlotDomainBound
}

func TestR44GameRIBBTextureSlotExecutionAndClosure(t *testing.T) {
	o := r44TInput(t)
	mathCases := func(ids ...string) {
		for _, id := range ids {
			r44TMath(t, r44TFind(t, o.Cases, id))
		}
	}
	t.Run("explicit_texture_slot_policy_source_kind_and_domain_independence", func(t *testing.T) {
		if (ModelPoseInput{}).RibbonTextureSlotDomain != RIBBTextureSlotLegacy || !validRIBBTextureSlotDomain(RIBBTextureSlotGame) || validRIBBTextureSlotDomain(2) {
			t.Fatal("显式纹理槽域枚举")
		}
		for _, id := range []string{"plain_mode1", "geos_mode1", "mixed_mode1", "geos_mixed_mode1"} {
			c := r44TFind(t, o.ConsumerCases, id)
			d, raw := r44TCompile(t, c)
			q, err := QuoteRibbonCompile(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}, 1<<28)
			if err != nil {
				t.Fatal(err)
			}
			old, err := CompileRibbon(raw, ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
			if err != nil || old.Info() != d.Info() {
				t.Fatal("执行域拆分了物理typed/Key/ABI", id, err)
			}
		}
		c := r44TFind(t, o.ConsumerCases, "plain_mode1")
		r44TPublish(t, c, RIBBTextureSlotGame, ClassicNodeLegacy)
		r44TPublish(t, c, RIBBTextureSlotGame, ClassicNodeGameArithmetic)
	})
	t.Run("raw01_direct_and_typed23_compiled0_qualification", func(t *testing.T) {
		mathCases("mode0", "mode1", "typed_mode2", "typed_mode3")
		for _, id := range []string{"mode0", "mode1", "typed_mode2", "typed_mode3"} {
			c := r44TFind(t, o.Cases, id)
			d, _ := r44TCompile(t, c)
			tr := d.emitters[0].tracks[3]
			if tr == nil || !tr.integer || tr.interpolation != c.Interpolation || tr.compiledCount != len(c.Keys) {
				t.Fatal("effective0改写了共享rawmode或typed结构", id)
			}
			for i, k := range c.Keys {
				if uint32(tr.keys[i].TextureID) != uint32(k[1]) {
					t.Fatal("typed整数reader丢原bits", id, i)
				}
			}
		}
		// raw2/3只验证现现代16B typed执行；不冒原生reader资格已闭。
	})
	t.Run("missing_compiled_zero_local_empty_and_default_zero", func(t *testing.T) {
		mathCases("missing", "no_sequences", "no_sequences_global", "local_empty")
		c := r44TFind(t, o.Cases, "zero_wire")
		raw := r44TRaw(t, c)
		opt := ClassicCompileOptions{c.Format, ClassicKKWEEditorD3D8}
		q, err := QuoteRibbonCompile(raw, opt, 1<<28)
		if err == nil {
			_, err = CompileRibbonGame(raw, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		}
		if err == nil || !strings.Contains(err.Error(), "KRTX") {
			t.Fatal("公开零键应保持原parser边界", err)
		}
		for _, id := range []string{"no_sequences", "no_sequences_global"} {
			d, _ := r44TCompile(t, r44TFind(t, o.Cases, id))
			s := r16New(t, d)
			for i := 0; i < 2; i++ {
				candidate := r16Candidate(t, s, uint64(i+1), 1)
				in := r16Pose(float32(i * 32))
				in.RibbonTextureSlotDomain = RIBBTextureSlotGame
				if err := candidate.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return uint32(i * 250), nil }}); err != nil {
					t.Fatal(err)
				}
				var err error
				s, _, err = candidate.Freeze()
				if err != nil || s.rings[0].slot != 0 || s.rings[0].trackCache != ([6]int{}) {
					t.Fatal("compiled0不得lookup或覆盖静态槽", err)
				}
			}
		}
	})
	t.Run("single_key_lookup_before_f_no_write", func(t *testing.T) {
		mathCases("single", "single_nonzero_first", "single_lookup_f1")
		c := r44TFind(t, o.Cases, "single_lookup_f1")
		d, _ := r44TCompile(t, c)
		r := newRibbonRing(d.emitters[0].public)
		r.slot, r.trackCache[3] = 0xdeadc0de, 7
		if err := r.publishProperties(d.emitters[0], ribbonController{sequence: 1, frame: 3, flags: 1}, d.sequences, d.globals, RIBBVisibilityGame, RIBBScalarGame, RIBBTextureSlotGame); err != nil || r.slot != 0xdeadc0de || r.trackCache[3] != 1 {
			t.Fatal("单键必须先lookup再F1无写", err, r.slot, r.trackCache)
		}
	})
	t.Run("local_hint_history_and_pref_reset", func(t *testing.T) {
		mathCases("local_history")
		c := r44TFind(t, o.Cases, "local_history")
		d, _ := r44TCompile(t, c)
		s := r16New(t, d)
		for i, at := range []int32{1500, 500} {
			candidate := r16Candidate(t, s, uint64(i+1), 1)
			if err := candidate.SetPlayback(ModelPlaybackInput{FrameMS: &at}); err != nil {
				t.Fatal(err)
			}
			in := r16Pose(float32(i * 32))
			in.RibbonTextureSlotDomain = RIBBTextureSlotGame
			if err := candidate.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return uint32(i * 250), nil }}); err != nil {
				t.Fatal(err)
			}
			var err error
			s, _, err = candidate.Freeze()
			want := c.ExpectedGame[0]
			if i == 1 {
				want = c.ExpectedGame[2]
			}
			if err != nil || s.rings[0].slot != want.HeldWord || s.rings[0].trackCache[3] != want.Hint {
				t.Fatal("公开seek清F后未重置local hint", err, s.rings[0].slot, want)
			}
		}
	})
	t.Run("global_actual_phase_history_ignores_pref", func(t *testing.T) {
		mathCases("global_history")
		c := r44TFind(t, o.Cases, "global_history")
		d, _ := r44TCompile(t, c)
		s := r16New(t, d)
		candidate := r16Candidate(t, s, 1, 1)
		elapsed := uint32(1500)
		if err := candidate.SetPlayback(ModelPlaybackInput{GlobalElapsedMS: &elapsed}); err != nil {
			t.Fatal(err)
		}
		in := r16Pose(0)
		in.RibbonTextureSlotDomain = RIBBTextureSlotGame
		if candidate.next.controller.globals[1] != 1500 {
			t.Fatal("未建立真实global slot")
		}
		if err := candidate.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }}); err != nil || candidate.next.rings[0].slot != c.ExpectedGame[0].HeldWord || candidate.next.rings[0].trackCache[3] != c.ExpectedGame[0].Hint {
			t.Fatal("caller未消费真实global而误用preview/local", err)
		}
		candidate.Abort()
	})
	t.Run("fallback_left_signed_wrap_and_den_zero", func(t *testing.T) {
		mathCases("before_first", "signed_wrap", "den_zero")
	})
	t.Run("raw_dword_high_bits_and_no_numeric_conversion", func(t *testing.T) {
		mathCases("word_high", "word_all", "word_nan_bits", "word_zero")
	})
	t.Run("unit_rect_f32_division_uint_cast_and_age_sse", func(t *testing.T) {
		for _, c := range o.UVCases {
			r := newRibbonRing(RibbonEmitterDefinition{Capacity: 2, Rows: c.Rows, Columns: c.Columns, TextureSlot: c.Slot, LifeSpan: c.Life})
			for _, domain := range []RIBBTextureSlotDomain{RIBBTextureSlotGame, RIBBTextureSlotLegacy} {
				a, b, v := r.uv(c.Age, domain)
				got := [3]uint32{math.Float32bits(a), math.Float32bits(b), math.Float32bits(v)}
				want := c.GameBits
				if domain == RIBBTextureSlotLegacy {
					want = c.LegacyBits
				}
				if got != want {
					t.Fatal("独立单位矩形uint/倒数/SSE落点", c.ID, domain, got, want)
				}
			}
		}
	})
	t.Run("three_pose_texture_slot_full_geometry_and_cache_publication", func(t *testing.T) {
		for _, c := range o.ConsumerCases {
			r44TPublish(t, c, RIBBTextureSlotGame, ClassicNodeLegacy)
			r44TPublish(t, c, RIBBTextureSlotLegacy, ClassicNodeLegacy)
		}
		r44TPublish(t, r44TFind(t, o.ConsumerCases, "geos_mixed_mode1"), RIBBTextureSlotGame, ClassicNodeGameArithmetic)
	})
	t.Run("binding_before_side_effects_cow_abort_and_prototype", func(t *testing.T) {
		d, _ := r44TCompile(t, r44TFind(t, o.ConsumerCases, "plain_mode1"))
		prototype := r16New(t, d)
		for bad := 0; bad < 5; bad++ {
			c := r16Candidate(t, prototype, 1, 1)
			in := r16Pose(0)
			in.RibbonTextureSlotDomain = RIBBTextureSlotGame
			switch bad {
			case 0:
				in.NodeDomain = 2
			case 1:
				in.VisibilityDomain = 2
			case 2:
				in.RibbonVisibilityDomain = 2
			case 3:
				in.RibbonScalarDomain = 2
			case 4:
				in.RibbonTextureSlotDomain = 2
			}
			calls := 0
			if err := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls++; return 0, nil }}); err == nil || calls != 0 || c.calls != 0 || c.ringsOwned || r44TBound(&c.next) || r44TBound(prototype) {
				t.Fatal("五域未全部核完就产生副作用", bad, err)
			}
			c.Abort()
		}
		s := r44TPublish(t, r44TFind(t, o.ConsumerCases, "plain_mode1"), RIBBTextureSlotGame, ClassicNodeLegacy)
		old, oldRing := s.digest, s.rings[0]
		for conflict := 0; conflict < 5; conflict++ {
			c := r16Candidate(t, s, 9, 1)
			in := ModelPoseInput{InstanceWorld: r16Pose(0).InstanceWorld, RibbonVisibilityDomain: RIBBVisibilityGame, RibbonScalarDomain: RIBBScalarGame, RibbonTextureSlotDomain: RIBBTextureSlotGame}
			switch conflict {
			case 0:
				in.NodeDomain = ClassicNodeGameArithmetic
			case 1:
				in.VisibilityDomain = PRE2VisibilityGame
			case 2:
				in.RibbonVisibilityDomain = RIBBVisibilityLegacy
			case 3:
				in.RibbonScalarDomain = RIBBScalarLegacy
			case 4:
				in.RibbonTextureSlotDomain = RIBBTextureSlotLegacy
			}
			if err := c.Publish(in, ModelPublishHooks{}); err == nil || c.calls != 0 || c.ringsOwned {
				t.Fatal("已绑定域冲突晚拒", conflict, err)
			}
			c.Abort()
		}
		c := r16Candidate(t, s, 10, 1)
		sentinel := errors.New("受控KRTX tick失败")
		in := ModelPoseInput{InstanceWorld: r16Pose(0).InstanceWorld, RibbonVisibilityDomain: RIBBVisibilityGame, RibbonScalarDomain: RIBBScalarGame, RibbonTextureSlotDomain: RIBBTextureSlotGame}
		if err := c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, sentinel }}); !errors.Is(err, sentinel) {
			t.Fatal(err)
		}
		if _, _, err := c.Freeze(); !errors.Is(err, sentinel) {
			t.Fatal("失败候选可冻结", err)
		}
		c.Abort()
		if s.digest != old || s.rings[0] != oldRing || r44TBound(prototype) {
			t.Fatal("Abort回写旧root/prototype")
		}
	})
	t.Run("native_clone_zero_hints_warm_and_no_pose_freeze", func(t *testing.T) {
		s := r44TPublish(t, r44TFind(t, o.ConsumerCases, "plain_single"), RIBBTextureSlotGame, ClassicNodeLegacy)
		source := *s
		source.rings = ribbonCopy(s.rings)
		source.rings[0] = s.rings[0].clone()
		source.rings[0].trackCache = [6]int{1, 2, 3, 4, 5, 6}
		source.digest = source.hash()
		clone, err := source.CloneNative(RibbonModelKey{"r16", 9, 2}, 1000, r16Budget())
		if err != nil || clone.ribbonTextureSlotDomain != RIBBTextureSlotGame || !clone.ribbonTextureSlotDomainBound || clone.rings[0].trackCache != ([6]int{}) || clone.controller.flags&1 != 0 || s.WarmClone() != s {
			t.Fatal("原NativeClone清F/六hint与继承绑定", err)
		}
		before, ring, pub := s.digest, s.rings[0], s.publication.Info()
		q, _ := s.QuoteUpdate(0)
		c, err := s.BeginUpdate(r16Stamp(9), q, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		warm, p, err := c.Freeze()
		if err != nil || warm.rings[0] != ring || p.Info().RibbonTextureSlotDomain != RIBBTextureSlotGame || p.Info().VisualKey != pub.VisualKey || s.digest != before {
			t.Fatal("无pose Freeze改变冻结UV/域/旧根", err)
		}
		d, _ := r44TCompile(t, r44TFind(t, o.ConsumerCases, "plain_default"))
		cold := r16New(t, d)
		q, _ = cold.QuoteUpdate(0)
		c, err = cold.BeginUpdate(r16Stamp(1), q, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		frozen, p, err := c.Freeze()
		if err != nil || r44TBound(frozen) || p.Info().PosePublished || p.Info().RibbonTextureSlotDomain != RIBBTextureSlotLegacy || frozen.rings[0] != cold.rings[0] || frozen.controller.flags&1 != 0 {
			t.Fatal("冷无pose提前绑定或重算", err)
		}
	})
	t.Run("logical_source_publication_snapshot_and_cold010", func(t *testing.T) {
		if ribbTextureSlotTag != o.HashContract.Tag || len(ribbTextureSlotTag) != 20 || len(o.HashContract.SourcePrefix) != 34 || o.HashContract.StateSegmentBytes != 22 || o.HashContract.VisualSegmentBytes != 28 || o.HashContract.CatalogSegmentBytes != 28 || o.HashContract.DrawSegmentBytes != 32 {
			t.Fatal("RT1字宽合同")
		}
		p := &ModelPublication{world: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}
		p.info.NodeDomain, p.info.VisibilityDomain, p.info.RibbonVisibilityDomain, p.info.RibbonScalarDomain = ClassicNodeGameArithmetic, PRE2VisibilityGame, RIBBVisibilityGame, RIBBScalarGame
		var stream bytes.Buffer
		put := func(v uint64) { _ = binary.Write(&stream, binary.LittleEndian, v) }
		put(1)
		for _, tag := range []string{"pre2-visibility/1\x00", "ribb-visibility/1\x00", "ribb-scalars/1\x00"} {
			stream.WriteString(tag)
			put(1)
		}
		prefix := append([]byte(nil), stream.Bytes()...)
		for _, rt := range []RIBBTextureSlotDomain{RIBBTextureSlotLegacy, RIBBTextureSlotGame, RIBBTextureSlotLegacy} {
			stream.Reset()
			stream.Write(prefix)
			if rt == RIBBTextureSlotGame {
				stream.WriteString("ribb-texture-slot/1\x00")
				put(1)
			}
			put(0)
			put(0)
			for _, v := range [16]float32{0: 1, 5: 1, 10: 1, 15: 1} {
				put(uint64(math.Float32bits(v)))
			}
			want := sha256.Sum256(stream.Bytes())
			p.info.RibbonTextureSlotDomain = rt
			p.rehash()
			if p.info.VisualKey != want {
				t.Fatal("RT段位置/四旧域完整字流/Legacy零旁路", rt)
			}
		}
		// 受控纯值state验证新增22B的准确位置；摘要用于协议身份，不作文件hash。
		state := &RibbonModelState{definition: &RibbonDefinition{}, key: RibbonModelKey{"r44", 1, 1}, nodeDomain: ClassicNodeGameArithmetic, nodeDomainBound: true,
			visibilityDomain: PRE2VisibilityGame, visibilityDomainBound: true, ribbonVisibilityDomain: RIBBVisibilityGame, ribbonVisibilityDomainBound: true,
			ribbonScalarDomain: RIBBScalarGame, ribbonScalarDomainBound: true, ribbonTextureSlotDomain: RIBBTextureSlotGame, ribbonTextureSlotDomainBound: true}
		state.definition.info.Key[0] = 17
		stream.Reset()
		stream.Write(state.definition.info.Key[:])
		stream.Write(make([]byte, 4))
		stream.Write([]byte{1, 1})
		for _, tag := range []string{"pre2-visibility/1\x00", "ribb-visibility/1\x00", "ribb-scalars/1\x00"} {
			stream.WriteString(tag)
			stream.Write([]byte{1, 1})
		}
		prefix = append([]byte(nil), stream.Bytes()...)
		clock := sha256.Sum256(make([]byte, 24))
		for _, rt := range []RIBBTextureSlotDomain{RIBBTextureSlotLegacy, RIBBTextureSlotGame} {
			stream.Reset()
			stream.Write(prefix)
			if rt == RIBBTextureSlotGame {
				stream.WriteString("ribb-texture-slot/1\x00")
				stream.Write([]byte{1, 1})
			}
			stream.WriteString("r44")
			for _, v := range []uint64{1, 1, 0, 0, 0, 0, 0, 0} {
				put(v)
			}
			stream.Write(clock[:])
			want := sha256.Sum256(stream.Bytes())
			state.ribbonTextureSlotDomain = rt
			if state.hash() != want || state.clockHash() != clock {
				t.Fatal("state22B位置或clock被扩域", rt)
			}
		}
		d, _ := r44TCompile(t, r44TFind(t, o.ConsumerCases, "plain_default"))
		cold := r16New(t, d)
		key := cold.key
		c := r16Candidate(t, cold, 1, 0)
		frozen, p, err := c.Freeze()
		if err != nil || p.Info().PosePublished || frozen.ribbonTextureSlotDomainBound {
			t.Fatal("冷010", err)
		}
		c = r16Candidate(t, frozen, 2, 1)
		in := r16Pose(0)
		in.RibbonTextureSlotDomain = RIBBTextureSlotGame
		if err = c.Publish(in, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }}); err != nil {
			t.Fatal(err)
		}
		live, p, err := c.Freeze()
		if err != nil || live.key != key || !p.Info().PosePublished || !live.ribbonTextureSlotDomainBound || live.controller.flags&1 == 0 {
			t.Fatal("同ID冷010到首次111", err)
		}
		m, err := r16Snapshot(t, live).Model(0)
		if err != nil || m.RibbonTextureSlotDomain != RIBBTextureSlotGame {
			t.Fatal("snapshot未携域", err)
		}
	})
	t.Run("actual_layout_quotes_and_linear_work", func(t *testing.T) {
		for _, x := range []struct {
			id   string
			work uint64
		}{{"missing", 256}, {"single", 264}, {"mode1", 272}, {"no_sequences", 256}} {
			d, _ := r44TCompile(t, r44TFind(t, o.Cases, x.id))
			if q, err := d.QuoteTextureSlotWork(RIBBTextureSlotGame); err != nil || q != x.work {
				t.Fatal("逐emitter compiled K报价", x.id, q, err)
			}
			if q, err := d.QuoteTextureSlotWork(RIBBTextureSlotLegacy); err != nil || q != 0 {
				t.Fatal("Legacy应零", q, err)
			}
			if _, err := d.QuoteTextureSlotWork(2); err == nil {
				t.Fatal("报价坏域")
			}
		}
		var nilDefinition *RibbonDefinition
		if _, err := nilDefinition.QuoteTextureSlotWork(RIBBTextureSlotGame); err == nil {
			t.Fatal("nil定义报价")
		}
		d, _ := r44TCompile(t, r44TFind(t, o.Cases, "mode1"))
		d.emitters = append(d.emitters, d.emitters[0])
		if q, err := d.QuoteTextureSlotWork(RIBBTextureSlotGame); err != nil || q != 416 {
			t.Fatal("相同track指针不得去重", q, err)
		}
		d.emitters[0].tracks[3].compiledCount = math.MaxInt
		if _, err := d.QuoteTextureSlotWork(RIBBTextureSlotGame); !errors.Is(err, ErrRibbonBudget) {
			t.Fatal("checked溢出", err)
		}
		if unsafe.Sizeof(RibbonModelState{}) != 288 || unsafe.Sizeof(ModelPublicationInfo{}) != 368 || unsafe.Sizeof(ModelPublication{}) != 552 || unsafe.Sizeof(ModelPoseInput{}) != 112 || unsafe.Sizeof(RibbonModelSnapshot{}) != 160 || unsafe.Sizeof(ribbonRing{}) != 280 {
			t.Fatal("实际RT layout")
		}
		if unsafe.Offsetof(RibbonModelState{}.ribbonTextureSlotDomain) != 284 || unsafe.Offsetof(RibbonModelState{}.ribbonTextureSlotDomainBound) != 285 || unsafe.Offsetof(ModelPublicationInfo{}.RibbonTextureSlotDomain) != 166 || unsafe.Offsetof(ModelPublicationInfo{}.Sequence) != 168 || unsafe.Offsetof(ModelPoseInput{}.RibbonTextureSlotDomain) != 108 || unsafe.Offsetof(ModelPoseInput{}.InstanceWorld) != 4 || unsafe.Offsetof(ModelPoseInput{}.Camera) != 68 || unsafe.Offsetof(RibbonModelSnapshot{}.RibbonTextureSlotDomain) != 157 || unsafe.Offsetof(RibbonModelSnapshot{}.EmitterFirst) != 68 {
			t.Fatal("RT未落既定padding/尾append")
		}
		t.Logf("实际sizeof state=%d/info=%d/publication=%d/pose=%d/snapshot=%d/ring=%d", unsafe.Sizeof(RibbonModelState{}), unsafe.Sizeof(ModelPublicationInfo{}), unsafe.Sizeof(ModelPublication{}), unsafe.Sizeof(ModelPoseInput{}), unsafe.Sizeof(RibbonModelSnapshot{}), unsafe.Sizeof(ribbonRing{}))
		// 原COW/保旧根与完整峰值由根唯一选择内R16八个完整slash leaf承证，不缩预算。
	})
}
