package mdx

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

const r36CursorSequences = `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`
const r36CursorGeo = `Alpha 3 { DontInterp, 0:0.5, 1000:0.75, 0:1, }`
const r36CursorLayer = `Alpha 3 { DontInterp, 0:0.04, 1000:0.02, 0:0.015625, }`

func r36CursorPrepare(t testing.TB, d *ClassicDefinition, before *ClassicScalarState, sequence, frame int32, preF bool) (*ClassicScalarState, *ClassicScalarResult, ClassicSample) {
	t.Helper()
	return r34ScalarPrepare(t, d, before, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: sequence, FrameMS: frame, GlobalElapsedMS: 1000}, Opacity: 255, PreF: preF})
}

func r36CursorHistory(t testing.TB, d *ClassicDefinition) (*ClassicScalarState, *ClassicScalarResult) {
	t.Helper()
	s, _, _ := r36CursorPrepare(t, d, nil, 0, 0, false)
	s, _, _ = r36CursorPrepare(t, d, s, 0, 1500, true)
	s, result, _ := r36CursorPrepare(t, d, s, 0, 500, true)
	return s, result
}

// 全部合法源经真实文件编译；字面位值和索引已在cpu-expected-r0.json事前独立冻结。
func TestR36ClassicGameLocalScalarCursor(t *testing.T) {
	t.Run("geoa_local_history_and_pref_reset", func(t *testing.T) {
		for _, format := range []ClassicFormat{ClassicBinaryMDX, ClassicTextMDL} {
			d, raw := r34ScalarCompile(t, r34ScalarSource(r36CursorSequences, "", r36CursorGeo, "static Alpha 1,"), format)
			frozen := append([]byte(nil), raw...)
			keys := d.geos[0].alpha.keys
			if len(keys) != 3 || keys[0].Frame != 0 || keys[1].Frame != 1000 || keys[2].Frame != 0 || d.geos[0].alpha.windows[0] != (TrackWindow{First: 0, Count: 3}) {
				t.Fatal("真实文件的非单调源顺序/window被改写", keys)
			}
			cold, err := d.NewScalarState()
			if err != nil || cold.geos[0].left != math.MaxUint32 {
				t.Fatal("冷API冒原生节点cursor初值", err)
			}
			plain, plainResult, _ := r36CursorPrepare(t, d, cold, 0, 500, false)
			r34ScalarValues(t, plainResult, 0x3f000000, 127, 0x3f800000, 255)
			warm, warmResult := r36CursorHistory(t, d)
			r34ScalarValues(t, warmResult, 0x3f800000, 255, 0x3f800000, 255)
			reset, resetResult, _ := r36CursorPrepare(t, d, warm, 0, 500, false)
			r34ScalarValues(t, resetResult, 0x3f000000, 127, 0x3f800000, 255)
			if plain.geos[0].left != 0 || warm.geos[0].left != 2 || reset.geos[0].left != 0 || cold.geos[0].left != math.MaxUint32 || warmResult.Info().BodyKey == plainResult.Info().BodyKey || !bytes.Equal(raw, frozen) {
				t.Fatal("历史/F0重选/前值/原源不符")
			}
		}
	})
	t.Run("kmta_local_history_and_no_write_cursor", func(t *testing.T) {
		d, _ := r34ScalarCompile(t, r34ScalarSource(r36CursorSequences, "", "static Alpha 1,", r36CursorLayer), ClassicBinaryMDX)
		warm, result := r36CursorHistory(t, d)
		r34ScalarValues(t, result, 0x3f800000, 255, 0x3c800000, 3)
		if warm.layers[0].left != 2 {
			t.Fatal("KMTA整项写入覆盖了前进的left", warm.layers[0])
		}
		seq := `Sequences 2 { Anim "Stand" { Interval {0,2000}, } Anim "One" { Interval {3000,4000}, } }`
		layer := `Alpha 4 { DontInterp,0:0.04,1000:0.02,0:0.015625,3000:0.25, }`
		one, _ := r34ScalarCompile(t, r34ScalarSource(seq, "", "static Alpha 1,", layer), ClassicTextMDL)
		before, previous := r36CursorHistory(t, one)
		next, noWrite, _ := r36CursorPrepare(t, one, before, 1, 3000, true)
		r34ScalarValues(t, noWrite, 0x3f800000, 255, 0x3c800000, 3)
		if next.layers[0].left != 3 || before.layers[0].left != 2 || next == before || &next.layers[0] == &before.layers[0] || &next.geos[0] != &before.geos[0] || next.bodyKey != before.bodyKey || noWrite.Info().BodyKey != previous.Info().BodyKey {
			t.Fatal("F1单键no-write误丢定位更新或覆盖before")
		}
		q, err := one.QuoteScalar()
		if err != nil {
			t.Fatal(err)
		}
		seen := map[any]bool{}
		var retained uint64
		// 此源只分离层列，两个状态的GEOS仍是同一真实分配，必须在原并集账中扣重。
		if err = VisitClassicScalarAllocations([]ClassicScalarBudgetRoot{{State: before, Result: previous}, {State: next, Result: noWrite}}, func(id any, n uint64) error {
			if !seen[id] {
				seen[id] = true
				retained += n
			}
			return nil
		}); err != nil || retained != 2*q.StateBytes+2*q.ResultBytes-uint64(unsafe.Sizeof(classicScalarGeo{})) {
			t.Fatal("单列分离的真实共享分配并集不符", retained, err)
		}
		_, written, _ := r36CursorPrepare(t, one, next, 1, 3000, false)
		r34ScalarValues(t, written, 0x3f800000, 255, 0x3e800000, 63)
	})
	t.Run("empty_single_and_missing_history", func(t *testing.T) {
		seq := `Sequences 2 { Anim "Stand" { Interval {0,100}, } Anim "Empty" { Interval {200,300}, } }`
		track := `Alpha 1 { DontInterp,0:0.25, }`
		d, _ := r34ScalarCompile(t, r34ScalarSource(seq, "", track, track), ClassicBinaryMDX)
		cold, _ := d.NewScalarState()
		one, result, _ := r36CursorPrepare(t, d, cold, 0, 0, true)
		r34ScalarValues(t, result, 0x3f800000, 255, 0x3f800000, 255)
		if one.geos[0].left != 0 || one.layers[0].left != 0 || one == cold || &one.geos[0] == &cold.geos[0] || &one.layers[0] == &cold.layers[0] || one.bodyKey != cold.bodyKey {
			t.Fatal("F1单键必须先接纳first hint")
		}
		repeated, current, _ := r36CursorPrepare(t, d, one, 0, 1, true)
		if repeated != one || current == result || current.Info().Time.FrameMS != 1 || result.Info().Time.FrameMS != 0 || current.Info().BodyKey != result.Info().BodyKey {
			t.Fatal("已建立的相同hint仍应共享状态并保本次结果头")
		}
		one, result, _ = r36CursorPrepare(t, d, one, 0, 0, false)
		r34ScalarValues(t, result, 0x3e800000, 63, 0x3e800000, 63)
		empty, result, _ := r36CursorPrepare(t, d, one, 1, 250, true)
		r34ScalarValues(t, result, 0x3e800000, 63, 0x3e800000, 63)
		if empty.geos[0].left != 0 || empty.layers[0].left != 0 {
			t.Fatal("空window不应探键或虚构seed")
		}
		empty, result, _ = r36CursorPrepare(t, d, empty, 1, 250, false)
		r34ScalarValues(t, result, 0x3f800000, 255, 0x3f800000, 255)
		if empty.geos[0].left != 0 || empty.layers[0].left != 0 || cold.geos[0].left != math.MaxUint32 {
			t.Fatal("空window或候选覆盖旧hint")
		}
		withoutText := strings.Replace(string(r34ScalarSource("", "", track, track)), `Sequences 1 { Anim "Stand" { Interval {0,1000}, } }`, "", 1)
		without, _ := r34ScalarCompile(t, []byte(withoutText), ClassicTextMDL)
		state, r, _ := r34ScalarPrepare(t, without, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: -1}, Opacity: 255, PreF: true})
		r34ScalarValues(t, r, 0x3f800000, 255, 0x3f800000, 255)
		if state.geos[0].left != math.MaxUint32 || state.layers[0].left != math.MaxUint32 {
			t.Fatal("无compiled键误建立历史")
		}
	})
	t.Run("fallback_delta_and_modes_preserved", func(t *testing.T) {
		for i, mode := range []string{"DontInterp", "Linear", "Hermite", "Bezier"} {
			tangent := ""
			if i > 1 {
				tangent = "InTan 0, OutTan 0,"
			}
			track := fmt.Sprintf("Alpha 2 { %s,100:0.25,%s900:0.75,%s }", mode, tangent, tangent)
			d, _ := r34ScalarCompile(t, r34ScalarSource("", "", track, "static Alpha 1,"), ClassicBinaryMDX)
			left := uint32(math.MaxUint32)
			a, b, ratio, count, step := d.gameScalarPair(d.geos[0].alpha, ClassicTime{Sequence: 0}, false, &left)
			if a != &d.geos[0].alpha.keys[1] || b != &d.geos[0].alpha.keys[0] || left != 1 || math.Float32bits(ratio) != 0xbf000000 || count != 2 || step {
				t.Fatal("fallback left/right或前差分子不符", left, ratio, count, step)
			}
			raw, write := d.gameScalar(d.geos[0].alpha, ClassicTime{Sequence: 0}, false, &left)
			// t=-1/2 时 Hermite 两端值权重分别为 0、1，此处切线为零。
			if !write || math.Float32bits(raw) != []uint32{0x3f400000, 0x3f800000, 0x3e800000, 0x40200000}[i] {
				t.Fatalf("mode%d 标量值不同：%08x", i, math.Float32bits(raw))
			}
			_, r, _ := r36CursorPrepare(t, d, nil, 0, 0, false)
			r34ScalarValues(t, r, []uint32{0x3f400000, 0x3f800000, 0x3e800000, 0x3f800000}[i], []byte{191, 255, 63, 255}[i], 0x3f800000, 255)
			zero := fmt.Sprintf("Alpha 2 { %s,0:0.25,%s0:0.75,%s }", mode, tangent, tangent)
			z, _ := r34ScalarCompile(t, r34ScalarSource("", "", zero, "static Alpha 1,"), ClassicTextMDL)
			_, r, _ = r36CursorPrepare(t, z, nil, 0, 0, false)
			r34ScalarValues(t, r, 0x3f400000, 191, 0x3f800000, 255)
		}
		large, _ := r34ScalarCompile(t, r34ScalarSource(`Sequences 1 { Anim "Stand" { Interval {0,33554435}, } }`, "", `Alpha 2 { Linear,0:0,33554435:0.5, }`, "static Alpha 1,"), ClassicBinaryMDX)
		left := uint32(math.MaxUint32)
		_, _, ratio, _, _ := large.gameScalarPair(large.geos[0].alpha, ClassicTime{Sequence: 0, FrameMS: 16777217}, false, &left)
		if math.Float32bits(ratio) != 0x3efffffe {
			t.Fatal("局部路径将整数分别落f32改为double商", ratio)
		}
	})
	t.Run("cold_pref_and_cross_window_compatibility_seed", func(t *testing.T) {
		track := `Alpha 4 { DontInterp,0:0.25,1000:0.75,500:0.5,900:1, }`
		d, _ := r34ScalarCompile(t, r34ScalarSource(r36CursorSequences, "", track, "static Alpha 1,"), ClassicBinaryMDX)
		seed, r, _ := r36CursorPrepare(t, d, nil, 0, 750, true)
		r34ScalarValues(t, r, 0x3f000000, 127, 0x3f800000, 255)
		if seed.geos[0].left != 2 {
			t.Fatal("冷F1未保旧binary选点并seed")
		}
		seed, r, _ = r36CursorPrepare(t, d, seed, 0, 950, true)
		r34ScalarValues(t, r, 0x3f800000, 255, 0x3f800000, 255)
		if seed.geos[0].left != 3 {
			t.Fatal("compat只应一次，后续同window应走hint")
		}
		seq := `Sequences 2 { Anim "Stand" { Interval {0,2000}, } Anim "Other" { Interval {3000,5000}, } }`
		geo := `Alpha 6 { DontInterp,0:0.5,1000:0.75,0:1,3000:0.25,4000:0.5,3000:0.75, }`
		other, _ := r34ScalarCompile(t, r34ScalarSource(seq, "", geo, "static Alpha 1,"), ClassicTextMDL)
		before, _ := r36CursorHistory(t, other)
		cross, r, _ := r36CursorPrepare(t, other, before, 1, 3500, true)
		r34ScalarValues(t, r, 0x3e800000, 63, 0x3f800000, 255)
		if cross.geos[0].left != 3 || before.geos[0].left != 2 {
			t.Fatal("跨window旧公开组合未兼容或覆盖before")
		}
		cross, _, _ = r36CursorPrepare(t, other, cross, 1, 4500, true)
		_, r, _ = r36CursorPrepare(t, other, cross, 1, 3500, true)
		r34ScalarValues(t, r, 0x3f400000, 191, 0x3f800000, 255)
	})
	t.Run("visible_body_does_not_erase_hidden_hint", func(t *testing.T) {
		track := `Alpha 4 { DontInterp,0:0.5,1000:0.25,500:0.5,900:0.75, }`
		d, _ := r34ScalarCompile(t, r34ScalarSource(r36CursorSequences, "", track, "static Alpha 1,"), ClassicBinaryMDX)
		a, ra, _ := r36CursorPrepare(t, d, nil, 0, 750, false)
		b, rb, _ := r36CursorPrepare(t, d, nil, 0, 750, true)
		if a.geos[0].left != 0 || b.geos[0].left != 2 || ra.Info().BodyKey != rb.Info().BodyKey {
			t.Fatal("相同可见正文不应合并实际不同的State或强改BodyKey")
		}
		input := r3Input(750)
		input.Time, input.Scalar = ra.Info().Time, ra
		ka, err := d.PrepareSampleKey(input)
		input.Scalar = rb
		kb, eb := d.PrepareSampleKey(input)
		if err != nil || eb != nil || !ka.Equivalent(kb) {
			t.Fatal("相同可画正文无谓破坏现renderer等价", err, eb)
		}
		_, na, _ := r36CursorPrepare(t, d, a, 0, 950, true)
		_, nb, _ := r36CursorPrepare(t, d, b, 0, 950, true)
		r34ScalarValues(t, na, 0x3f000000, 127, 0x3f800000, 255)
		r34ScalarValues(t, nb, 0x3f400000, 191, 0x3f800000, 255)
		if na.Info().BodyKey == nb.Info().BodyKey || a.geos[0].left != 0 || b.geos[0].left != 2 {
			t.Fatal("丢隐状态后未来分歧或旧根冻结不符")
		}
	})
	t.Run("immutable_quotes_and_linear_work", func(t *testing.T) {
		d, raw := r34ScalarCompile(t, r34ScalarSource(r36CursorSequences, "", r36CursorGeo, r36CursorLayer), ClassicBinaryMDX)
		q, err := d.QuoteScalar()
		// 来源为本包实际amd64私有布局：原88字节头增加32字节BodyKey，两个12字节列及Result不变。
		if err != nil || unsafe.Sizeof(classicScalarGeo{}) != 12 || unsafe.Sizeof(classicScalarLayer{}) != 12 || unsafe.Offsetof(classicScalarGeo{}.left) != 4 || unsafe.Offsetof(classicScalarGeo{}.alpha) != 8 || unsafe.Offsetof(classicScalarLayer{}.visibility) != 8 || unsafe.Sizeof(ClassicScalarState{}) != 120 || q.StateBytes != 144 || q.ResultBytes != 120 || q.WorkStepsUpper != 432 {
			t.Fatal("真实布局/逐绑定工作报价不符", q, err)
		}
		before, _ := d.NewScalarState()
		next, result, _ := r36CursorPrepare(t, d, before, 0, 1500, false)
		if before.geos[0].left != math.MaxUint32 || before.layers[0].left != math.MaxUint32 || &before.geos[0] == &next.geos[0] || cap(before.geos) != 1 || cap(next.layers) != 1 {
			t.Fatal("候选与before共享可写正文或cap扩张")
		}
		seen := map[any]bool{}
		var retained uint64
		if err = VisitClassicScalarAllocations([]ClassicScalarBudgetRoot{{State: before}, {State: next, Result: result}, {Result: result}}, func(id any, n uint64) error {
			if !seen[id] {
				seen[id] = true
				retained += n
			}
			return nil
		}); err != nil || retained != 408 {
			t.Fatal("真实cursor正文未被Visitor计入或共享next重复记账", retained, err)
		}
		frozen := append([]classicScalarGeo(nil), next.geos...)
		frozenLayers, frozenKey, frozenInfo := append([]classicScalarLayer(nil), next.layers...), next.bodyKey, result.Info()
		if n, r, e := d.PrepareScalar(next, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 99}, Opacity: 0}); e == nil || n != nil || r != nil || !reflect.DeepEqual(next.geos, frozen) || !reflect.DeepEqual(next.layers, frozenLayers) || next.bodyKey != frozenKey || result.Info() != frozenInfo {
			t.Fatal("失败候选改了已接纳hint", e)
		}
		fresh, e := CompileClassicGameScalar(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if e != nil || fresh == d || fresh.Info().Key != d.Info().Key {
			t.Fatal(e)
		}
		_, r, _ := r36CursorPrepare(t, fresh, next, 0, 500, true)
		r34ScalarValues(t, r, 0x3f800000, 255, 0x3c800000, 3)
		var text strings.Builder
		text.WriteString("Alpha 600 { DontInterp,")
		for i := 0; i < 600; i++ {
			fmt.Fprintf(&text, "%d:0.5,", 100+i)
		}
		text.WriteString("}")
		long, _ := r34ScalarCompile(t, r34ScalarSource("", "", text.String(), "static Alpha 1,"), ClassicTextMDL)
		lq, e := long.QuoteScalar()
		if e != nil || lq.WorkStepsUpper != 5184 || lq.WorkStepsUpper <= 384 || len(long.geos[0].alpha.keys) != 600 {
			t.Fatal("线性搜索仍按不随键数增长的旧工作价", lq, e)
		}
		last, _, _ := r36CursorPrepare(t, long, nil, 0, 0, false)
		if last.geos[0].left != 599 {
			t.Fatal("长键before-first回退未到末槽")
		}
		mid, _, _ := r36CursorPrepare(t, long, last, 0, 500, true)
		if mid.geos[0].left != 400 || last.geos[0].left != 599 {
			t.Fatal("长键旧hint回退或冻结不符")
		}
	})
	t.Run("global_legacy_and_publication_boundaries", func(t *testing.T) {
		seq := `Sequences 1 { Anim "Stand" { Interval {0,700}, } }`
		track := `Alpha 2 { Linear,GlobalSeqId 0,0:0,700:0.5, }`
		d, raw := r34ScalarCompile(t, r34ScalarSource(seq, "GlobalSequences 1 { Duration 1000, }", track, "static Alpha 0.04,"), ClassicBinaryMDX)
		state, r, _ := r34ScalarPrepare(t, d, nil, ClassicScalarPrepareInput{Time: ClassicTime{Sequence: 0, GlobalElapsedMS: 900}, Opacity: 255, PreF: true})
		r34ScalarValues(t, r, 0x3f000000, 127, 0x3d23d70a, 10)
		if state.geos[0].left != math.MaxUint32 || state.layers[0].left != math.MaxUint32 {
			t.Fatal("global/static误读写local cursor")
		}
		legacy, err := CompileClassicGame(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, ClassicMaterialGameD3D9)
		if err != nil || legacy.Info().ScalarDomain != ClassicScalarLegacy || legacy.Info().SharedKey != d.Info().SharedKey {
			t.Fatal(err)
		}
		if _, err = legacy.NewScalarState(); err == nil {
			t.Fatal("local修复扩大Legacy执行域")
		}
		source := []byte(strings.Replace(string(r16MixedSource(false)), "Interval {0,1000}", "Interval {0,2000}", 1) + `GeosetAnim { GeosetId 0, ` + r36CursorGeo + ` }`)
		ribbon := r16Compile(t, source)
		mixed, _ := r34ScalarCompile(t, source, ClassicTextMDL)
		model := r16New(t, ribbon)
		var scalar *ClassicScalarState
		var result *ClassicScalarResult
		var pub *ModelPublication
		var tick uint32
		for i, increment := range []int32{0, 1500, 1000} {
			c := r16Candidate(t, model, uint64(i+1), 1)
			if err = c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &increment}); err != nil {
				t.Fatal(err)
			}
			tick += uint32(increment)
			if err = c.Publish(r16Pose(0), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}); err != nil {
				t.Fatal(err)
			}
			model, pub, err = c.Freeze()
			if err != nil || pub.scalarPreF != (i != 0) {
				t.Fatal("必须消费真实pub前F", err)
			}
			scalar, result, _ = r34ScalarPrepare(t, mixed, scalar, ClassicScalarPrepareInput{Time: pub.ClassicInput(255).Time, Opacity: 255, PreF: i == 0, Publication: pub})
		}
		g, a, e := result.Geoset(0)
		if e != nil || g != 0x3f800000 || a != 255 || scalar.geos[0].left != 2 || pub.ClassicInput(255).Time.FrameMS != 500 {
			t.Fatal("mixed真实loop未保同一local历史", g, a, e)
		}
		reframe := r16Candidate(t, model, 4, 0)
		_, retry, err := reframe.Freeze()
		if err != nil || retry.Info().LastPoseStamp != pub.Info().LastPoseStamp {
			t.Fatal(err)
		}
		fresh, err := CompileClassicGameScalar(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		input := retry.ClassicInput(255)
		input.Scalar = result
		if err != nil {
			t.Fatal(err)
		}
		if _, err = fresh.NewSampler().Sample(input); err != nil || scalar.geos[0].left != 2 {
			t.Fatal("暖重封消费不能重推进或强绑旧Definition", err)
		}
	})
}
