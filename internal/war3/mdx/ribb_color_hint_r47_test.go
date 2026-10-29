package mdx

import (
	"errors"
	"strings"
	"testing"
)

// expected事前冻结于R47计划；只用0/1端点和alpha80，不依赖未闭的19C140精度。
const r47ColorTrack = `Color 4 { DontInterp, 0:{1,0,0},128:{1,0,0},32:{0,1,0},160:{0,1,0}, }`

func r47ColorSource(track string) []byte {
	node := strings.Replace(r16Node(0, -1), "static Alpha 1,", "static Alpha 0.5,", 1)
	if track != "" {
		node = strings.Replace(node, "static Color {1,1,1},", track, 1)
	}
	return []byte(strings.Replace(string(r16Source(node, 1)), "Interval {0,1000}", "Interval {0,200}", 1))
}

func r47ColorCompile(t testing.TB, source []byte) *RibbonDefinition {
	t.Helper()
	options := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
	q, err := QuoteRibbonCompile(source, options, 1<<30)
	if err != nil {
		t.Fatal("合法源未到编译", err)
	}
	d, err := CompileRibbonGame(source, options, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
	if err != nil {
		t.Fatal("合法KRCO未到实际定义", err)
	}
	return d
}

func r47ColorPublish(t testing.TB, state *RibbonModelState, sample uint64, playback ModelPlaybackInput, increment *int32, domain RIBBScalarDomain) *RibbonModelState {
	t.Helper()
	c := r16Candidate(t, state, sample, 1)
	if err := c.SetPlayback(playback); err != nil {
		t.Fatal(err)
	}
	if increment != nil {
		if err := c.AdvanceAnimation(ModelAnimationInput{IncrementMS: increment}); err != nil {
			t.Fatal(err)
		}
	}
	input := r16Pose(float32(sample) * 32)
	input.RibbonScalarDomain = domain
	if err := c.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 3000 + uint32(sample)*250, nil }}); err != nil {
		t.Fatal("真实属性路径未到断言", err)
	}
	next, _, err := c.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func TestR47KRCOGameLocalF0Hint(t *testing.T) {
	// cache4来源为77F810/77A9E0的KRCO状态槽；只观察现有环，不改变采样语义。
	t.Run("actual_seek_reset", func(t *testing.T) {
		d := r47ColorCompile(t, r47ColorSource(r47ColorTrack))
		if d.emitters[0].tracks[4].keys[2].Frame != 32 {
			t.Fatal("非单调源序被改写")
		}
		frame := int32(150)
		first := r47ColorPublish(t, r16New(t, d), 1, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarGame)
		if first.rings[0].trackCache[4] != 2 || first.rings[0].argb != 0x8000ff00 {
			t.Fatal("首次F0没有到绿色left2", first.rings[0].trackCache, first.rings[0].argb)
		}
		frame = 50
		next := r47ColorPublish(t, first, 2, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarGame)
		if next.rings[0].trackCache[4] != 0 || next.rings[0].argb != 0x800000ff || first.rings[0].trackCache[4] != 2 || first.rings[0].argb != 0x8000ff00 {
			t.Fatal("seek未重选蓝色或写了旧根", next.rings[0].trackCache, next.rings[0].argb)
		}
		if next.rings[0].distance() == 0 {
			t.Fatal("真实递增tick没有形成非空环")
		}
	})
	t.Run("f1_global_and_local_window_boundaries", func(t *testing.T) {
		d := r47ColorCompile(t, r47ColorSource(r47ColorTrack))
		frame := int32(150)
		first := r47ColorPublish(t, r16New(t, d), 1, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarGame)
		increment := int32(100)
		f1 := r47ColorPublish(t, first, 2, ModelPlaybackInput{}, &increment, RIBBScalarGame)
		if f1.controller.frame != 50 || f1.rings[0].trackCache[4] != 2 || f1.rings[0].argb != 0x8000ff00 {
			t.Fatal("F1自然回环误重置", f1.controller, f1.rings[0].trackCache)
		}
		globalTrack := strings.Replace(r47ColorTrack, "DontInterp,", "DontInterp, GlobalSeqId 0,", 1)
		global := r47ColorCompile(t, r47ColorSource(globalTrack))
		elapsed := uint32(150)
		g1 := r47ColorPublish(t, r16New(t, global), 1, ModelPlaybackInput{GlobalElapsedMS: &elapsed}, nil, RIBBScalarGame)
		elapsed = 50
		g2 := r47ColorPublish(t, g1, 2, ModelPlaybackInput{GlobalElapsedMS: &elapsed}, nil, RIBBScalarGame)
		if g2.rings[0].trackCache[4] != 2 || g2.rings[0].argb != 0x8000ff00 {
			t.Fatal("global被F0重置", g2.rings[0].trackCache, g2.rings[0].argb)
		}
		const originalSequence = `Sequences 1 { Anim "Stand" { Interval {0,200}, } }`
		emptySource := strings.Replace(string(r47ColorSource(r47ColorTrack)), originalSequence, `Sequences 2 { Anim "Stand" { Interval {0,200}, } Anim "Empty" { Interval {300,400}, } }`, 1)
		empty := r47ColorCompile(t, []byte(emptySource))
		e1 := r47ColorPublish(t, r16New(t, empty), 1, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarGame)
		sequence, emptyFrame := int32(1), int32(350)
		e2 := r47ColorPublish(t, e1, 2, ModelPlaybackInput{Sequence: &sequence, FrameMS: &emptyFrame}, nil, RIBBScalarGame)
		if e2.rings[0].trackCache[4] != 2 || e2.rings[0].argb != 0x80000000 {
			t.Fatal("空窗新增reset或改变原零向量写入", e2.rings[0].trackCache, e2.rings[0].argb)
		}
		singleSource := strings.Replace(string(r47ColorSource(`Color 2 { DontInterp,0:{1,0,0},320:{0,1,0}, }`)), originalSequence, `Sequences 2 { Anim "Stand" { Interval {0,200}, } Anim "Single" { Interval {300,400}, } }`, 1)
		single := r47ColorCompile(t, []byte(singleSource))
		s1 := r47ColorPublish(t, r16New(t, single), 1, ModelPlaybackInput{Sequence: &sequence, FrameMS: &emptyFrame}, nil, RIBBScalarGame)
		if s1.rings[0].trackCache[4] != 1 || s1.rings[0].argb != 0x8000ff00 {
			t.Fatal("单键F0未设非零First或改变原颜色", s1.rings[0].trackCache, s1.rings[0].argb)
		}
		increment = 1
		s2 := r47ColorPublish(t, s1, 2, ModelPlaybackInput{}, &increment, RIBBScalarGame)
		if s2.rings[0].argb != s1.rings[0].argb || s2.rings[0].trackCache != s1.rings[0].trackCache {
			t.Fatal("单键F1兼容行为被扩改")
		}
		zeroSource := strings.Replace(string(r47ColorSource(r47ColorTrack)), originalSequence, `Sequences 0 { }`, 1)
		zero := r47ColorCompile(t, []byte(zeroSource))
		cold := r16New(t, zero)
		z := r47ColorPublish(t, cold, 1, ModelPlaybackInput{}, nil, RIBBScalarGame)
		if zero.emitters[0].tracks[4].compiledCount != 0 || z.rings[0].argb != cold.rings[0].argb || z.rings[0].trackCache != cold.rings[0].trackCache {
			t.Fatal("零SEQS改变原compiled0保持门")
		}
	})
	t.Run("legacy_unchanged", func(t *testing.T) {
		d := r47ColorCompile(t, r47ColorSource(r47ColorTrack))
		frame := int32(150)
		first := r47ColorPublish(t, r16New(t, d), 1, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarLegacy)
		frame = 50
		next := r47ColorPublish(t, first, 2, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarLegacy)
		if next.rings[0].trackCache[4] != 2 || next.rings[0].argb != 0x8000ff00 {
			t.Fatal("Legacy旧绿未保持", next.rings[0].trackCache, next.rings[0].argb)
		}
	})
}

func TestR47KRCOHintLifecycleAndBudget(t *testing.T) {
	t.Run("abort_clone_warm_and_reframe", func(t *testing.T) {
		d := r47ColorCompile(t, r47ColorSource(r47ColorTrack))
		frame := int32(150)
		before := r47ColorPublish(t, r16New(t, d), 1, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarGame)
		ring, body := before.rings[0], before.rings[0].hash()
		c := r16Candidate(t, before, 2, 1)
		frame = 50
		if err := c.SetPlayback(ModelPlaybackInput{FrameMS: &frame}); err != nil {
			t.Fatal(err)
		}
		input := r16Pose(64)
		input.RibbonScalarDomain = RIBBScalarGame
		failure := errors.New("R47后段tick失败")
		if err := c.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, failure }}); !errors.Is(err, failure) {
			t.Fatal("实际后段失败未触发", err)
		}
		if c.next.rings[0].trackCache[4] != 0 || c.next.rings[0].argb != 0x800000ff {
			t.Fatal("失败前没有到目标KRCO分支")
		}
		if _, _, err := c.Freeze(); !errors.Is(err, failure) {
			t.Fatal("失败候选仍可接纳", err)
		}
		c.Abort()
		if before.rings[0] != ring || ring.hash() != body || ring.trackCache[4] != 2 || ring.argb != 0x8000ff00 {
			t.Fatal("Abort写了旧环")
		}
		if before.WarmClone() != before || before.WarmClone().rings[0].trackCache[4] != 2 {
			t.Fatal("暖恢复没有保留真实hint")
		}
		clone, err := before.CloneNative(RibbonModelKey{"r16", 2, 1}, 3000, r16Budget())
		if err != nil || clone.controller.flags&1 != 0 || clone.rings[0].trackCache != ([6]int{}) || clone.rings[0].argb != 0x8000ff00 {
			t.Fatal("native clone六hint/F0/旧颜色合同", err)
		}
		c = r16Candidate(t, before, 3, 0)
		reframed, pub, err := c.Freeze()
		if err != nil || reframed.rings[0] != ring || reframed.rings[0].hash() != body || pub.Info().LastPoseStamp != before.publication.Info().LastPoseStamp || pub.Info().SampleSerial != 3 {
			t.Fatal("pose=false重封推进了KRCO", err)
		}
		accepted := r47ColorPublish(t, before, 2, ModelPlaybackInput{FrameMS: &frame}, nil, RIBBScalarGame)
		if accepted.rings[0].argb != 0x800000ff || before.rings[0].hash() != body {
			t.Fatal("失败后重试或旧只读环不符")
		}
	})
	t.Run("quote_local_bindings", func(t *testing.T) {
		const originalSequence = `Sequences 1 { Anim "Stand" { Interval {0,200}, } }`
		zero := strings.Replace(string(r47ColorSource(r47ColorTrack)), originalSequence, `Sequences 0 { }`, 1)
		global := strings.Replace(r47ColorTrack, "DontInterp,", "DontInterp, GlobalSeqId 0,", 1)
		for _, tc := range []struct {
			name   string
			source []byte
			want   uint64
		}{{"无KRCO", r47ColorSource(""), 512}, {"local四键", r47ColorSource(r47ColorTrack), 672}, {"global四键", r47ColorSource(global), 512}, {"compiled零", []byte(zero), 512}} {
			d := r47ColorCompile(t, tc.source)
			work, err := d.QuoteScalarWork(RIBBScalarGame)
			if err != nil || work != tc.want {
				t.Fatal(tc.name, work, tc.want, err)
			}
			if legacy, err := d.QuoteScalarWork(RIBBScalarLegacy); err != nil || legacy != 0 {
				t.Fatal("Legacy报价改变", tc.name, legacy, err)
			}
		}
		nodes := strings.ReplaceAll(r16Node(0, -1)+r16Node(1, -1), "static Color {1,1,1},", r47ColorTrack)
		two := r47ColorCompile(t, []byte(strings.Replace(string(r16Source(nodes, 2)), "Interval {0,1000}", "Interval {0,200}", 1)))
		if work, err := two.QuoteScalarWork(RIBBScalarGame); err != nil || work != 1216 {
			t.Fatal("两个实际绑定未分别计Ec/Kc", work, err)
		}
	})
}
