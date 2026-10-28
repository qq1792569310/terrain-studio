package render

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 输入经过已有MDL作者桥和正式Game入口；非单调键保持源顺序，不改采样器scratch。
func r36CursorSource(equalBody bool) string {
	geo, layer := "0:0.5, 1000:0.75, 0:1,", "0:0.04, 1000:0.02, 0:0.015625,"
	if equalBody {
		geo, layer = "0:0.5, 1000:0.75, 0:0.5,", "0:0.04, 1000:0.02, 0:0.04,"
	}
	s := r34ScalarSource(2000, "", "Alpha 3 { DontInterp, "+geo+" }", "Alpha 3 { DontInterp, "+layer+" }")
	return strings.Replace(s, "NonLooping,", "", 1)
}

func r36CursorResult(t testing.TB, d *mdx.ClassicDefinition, history bool, global uint32) (*mdx.ClassicScalarState, *mdx.ClassicScalarResult) {
	t.Helper()
	if !history {
		return r34ScalarPrepare(t, d, nil, mdx.ClassicTime{Sequence: 0, FrameMS: 500, GlobalElapsedMS: global}, 255, false, nil)
	}
	var state *mdx.ClassicScalarState
	var result *mdx.ClassicScalarResult
	for i, frame := range []int32{0, 1500, 500} {
		state, result = r34ScalarPrepare(t, d, state, mdx.ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: global}, 255, i != 0, nil)
	}
	return state, result
}

func r36AssertResult(t testing.TB, result *mdx.ClassicScalarResult, geoBits uint32, geoByte byte, layerBits uint32, layerByte byte) {
	t.Helper()
	g, a, err := result.Geoset(0)
	if err != nil || g != geoBits || a != geoByte {
		t.Fatal("R36实际GEOS结果不符独立字面", g, a, err)
	}
	l, a, err := result.Layer(0)
	if err != nil || l != layerBits || a != layerByte {
		t.Fatal("R36实际KMTA结果不符独立字面", l, a, err)
	}
}

func r36AssertFrame(t *testing.T, r *Renderer, history bool) rendering.SceneFramePacket {
	t.Helper()
	geo, packed, layer := uint32(0x7fffffff), uint32(0x04ffffff), byte(10)
	if history {
		geo, packed, layer = 0xffffffff, 0x03ffffff, 3
	}
	return r31AssertPacket(t, r, geo, packed, layer, 256, 0)
}

func TestR36LocalScalarHistoryFrameConsumersAndRecovery(t *testing.T) {
	t.Run("ordinary_history_body_and_snapshot_reuse", func(t *testing.T) {
		a := r34ScalarAsset(t, r30Wire(t, r36CursorSource(false), 800), 210)
		r, _ := r13Open(t, r30Scene(a))
		_, cold := r36CursorResult(t, a.Definition, false, 1000)
		_, history := r36CursorResult(t, a.Definition, true, 1000)
		r36AssertResult(t, cold, 0x3f000000, 127, 0x3d23d70a, 10)
		r36AssertResult(t, history, 0x3f800000, 255, 0x3c800000, 3)
		if cold.Info().Time != history.Info().Time || cold.Info().BodyKey == history.Info().BodyKey {
			t.Fatal("同Time两段真实历史没有形成不同可见正文")
		}
		input := r34ScalarInputs{{1, 1}: r34ScalarBindingFor(a, cold)}
		if err := r.PrepareModelFrame(r34ScalarFrame(r, input, 1000)); err != nil {
			t.Fatal(err)
		}
		p := r36AssertFrame(t, r, false)
		r30FinishFrame(r, p)
		old := r.modelSnapshots.entries[ObjectID{1, 1}]
		input[ObjectID{1, 1}] = r34ScalarBindingFor(a, history)
		if err := r.PrepareModelFrame(r34ScalarFrame(r, input, 1000)); err != nil || r.Status().Models.SamplerCalls != 1 || r.Status().Models.ReusedSnapshots != 0 || r.modelSnapshots.entries[ObjectID{1, 1}] == old {
			t.Fatal("BodyKey差异未使真实Sample/快照更新", err, r.Status().Models)
		}
		p = r36AssertFrame(t, r, true)
		r30FinishFrame(r, p)
		if err := r.PrepareModelFrame(r34ScalarFrame(r, input, 1000)); err != nil || r.Status().Models.SamplerCalls != 0 || r.Status().Models.ReusedSnapshots != 1 {
			t.Fatal("同一冻结正文重送未走真实只读复用", err, r.Status().Models)
		}
		p = r36AssertFrame(t, r, true)
		r30FinishFrame(r, p)

		// 两条路径的隐含left不同，但实际raw/byte相同；缓存不负责保存宿主nextState。
		equal := r34ScalarAsset(t, r30Wire(t, r36CursorSource(true), 800), 211)
		er, _ := r13Open(t, r30Scene(equal))
		coldState, ec := r36CursorResult(t, equal.Definition, false, 1000)
		historyState, eh := r36CursorResult(t, equal.Definition, true, 1000)
		if coldState == historyState || ec == eh || ec.Info().BodyKey != eh.Info().BodyKey || ec.Info().Time != eh.Info().Time {
			t.Fatal("两份真实不可变历史未形成同可见正文")
		}
		ei := r34ScalarInputs{{1, 1}: r34ScalarBindingFor(equal, ec)}
		if err := er.PrepareModelFrame(r34ScalarFrame(er, ei, 1000)); err != nil {
			t.Fatal(err)
		}
		r30FinishFrame(er, r36AssertFrame(t, er, false))
		cached := er.modelSnapshots.entries[ObjectID{1, 1}]
		ei[ObjectID{1, 1}] = r34ScalarBindingFor(equal, eh)
		if err := er.PrepareModelFrame(r34ScalarFrame(er, ei, 1000)); err != nil || er.Status().Models.ReusedSnapshots != 1 || er.modelSnapshots.entries[ObjectID{1, 1}] != cached {
			t.Fatal("仅私有历史不同错误废弃同正文快照", err)
		}
		r30FinishFrame(er, r36AssertFrame(t, er, false))
	})
	t.Run("derived_and_mixed_history_binding", func(t *testing.T) {
		a := r34ScalarAsset(t, r30Wire(t, r36CursorSource(false), 800), 212)
		s := r30Scene(a)
		s.Objects = nil
		r, _ := r13Open(t, s)
		_, history := r36CursorResult(t, a.Definition, true, 299)
		d := DerivedModelFrame{ModelInstanceID: 501, Generation: 3, Asset: a.Key, SourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: history.Info().Time, ScalarResult: history}
		in := r34ScalarFrame(r, nil, 300)
		in.DerivedModels = []DerivedModelFrame{d}
		if err := r.PrepareModelFrame(in); err != nil || r.Status().Models.SampledInstances != 1 {
			t.Fatal("派生自己的local/global历史未达真实消费者", err)
		}
		r30FinishFrame(r, r36AssertFrame(t, r, true))
		old := r.modelFrame
		for _, bad := range []DerivedModelFrame{func() DerivedModelFrame { q := d; q.Time.FrameMS++; return q }(), func() DerivedModelFrame { q := d; q.SourceKey = LogicalSourceKey{99}; return q }(), func() DerivedModelFrame { q := d; q.Generation = 0; return q }()} {
			in = r34ScalarFrame(r, nil, 300)
			in.DerivedModels = []DerivedModelFrame{bad}
			if err := r.PrepareModelFrame(in); err == nil || r.modelFrame != old {
				t.Fatal("派生Time/来源/代门放宽或污染旧frame", err)
			}
		}

		// mixed走既有真实Ribbon构造、Advance/Publish/Freeze，不伪造publication或强写preF。
		mixedSource := r16Source(true, false, 1) + `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }
GeosetAnim { GeosetId 0, static Color {1,1,1}, Alpha 3 { DontInterp, 0:0.5, 1000:0.75, 0:1, } }`
		body := r30Wire(t, mixedSource, 800)
		m := r30Asset(t, body, 213, true, false, true)
		m.Definition = r34ScalarAsset(t, body, 213).Definition
		m.SourceKey = GameClassicScalarSourceKey(m.SourceKey)
		ms := r30Scene(m)
		mr, _ := r13Open(t, ms)
		rt := R16TestNewRuntime(t, ms.DocID, ms.Models, []uint64{101})
		var state *mdx.ClassicScalarState
		var result *mdx.ClassicScalarResult
		world := identity()
		for i, frame := range []uint32{0, 1500, 500} {
			world[12] = float32(i*32 - 64)
			R16TestPublishFor(t, rt, mr, 101, world, frame, uint32(3000+i*500))
			pub := rt.Publications[101]
			state, result = r34ScalarPrepare(t, m.Definition, state, pub.ClassicInput(255).Time, 255, false, pub)
		}
		if result.Info().Time.FrameMS != 500 || !result.Info().PreF || !result.Info().HasPublication || result.Info().PoseKey == ([32]byte{}) {
			t.Fatal("真实共同时钟未形成预期local历史", result.Info())
		}
		g, alpha, err := result.Geoset(0)
		if err != nil || g != 0x3f800000 || alpha != 255 {
			t.Fatal("mixed没有沿真实历史保slot2", g, alpha, err)
		}
		if world != ms.Objects[0].World {
			t.Fatal("mixed最终真实world未回到作者姿态")
		}
		mi := rt.Input(t, mr)
		mi.ScalarResults = r34ScalarInputs{{1, 1}: r34ScalarBindingFor(m, result)}
		if err := mr.PrepareModelFrame(mi); err != nil || mr.Status().Ribbon.Collected != 1 {
			t.Fatal("mixed冻结结果没有通过原pub/source门", err)
		}
		mp := r13Freeze(t, mr)
		R16TestInspectPacket(t, mr, mp)
		facts, err := R31TestInspectAppearancePacket(mr, mp)
		if err != nil || len(facts) != 1 || facts[0].RawAlphaBits != 0x3f800000 || facts[0].PackedBGRA != 0xffffffff || facts[0].LayerVisibility != 255 {
			t.Fatal("mixed真实packet未消费冻结scalar", facts, err)
		}
		r30FinishFrame(mr, mp)
		mi = rt.Input(t, mr)
		_, plain := r34ScalarPrepare(t, m.Definition, nil, result.Info().Time, 255, false, nil)
		mi.ScalarResults = r34ScalarInputs{{1, 1}: r34ScalarBindingFor(m, plain)}
		if err := mr.PrepareModelFrame(mi); err == nil {
			t.Fatal("plain结果绕过mixed PoseKey/preF验证")
		}
	})
	t.Run("failed_candidate_old_flight_and_warm_rebind", func(t *testing.T) {
		body := r30Wire(t, r36CursorSource(false), 800)
		a := r34ScalarAsset(t, body, 214)
		s := r30Scene(a)
		second := s.Objects[0]
		second.ID, second.World[12] = ObjectID{2, 1}, 192
		s.Objects = append(s.Objects, second)
		r, _ := r13Open(t, s)
		_, cold := r36CursorResult(t, a.Definition, false, 1000)
		_, history := r36CursorResult(t, a.Definition, true, 1000)
		inputs := r34ScalarInputs{{1, 1}: r34ScalarBindingFor(a, cold), {2, 1}: r34ScalarBindingFor(a, cold)}
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 1000)); err != nil {
			t.Fatal(err)
		}
		oldFrame, oldCache := r.modelFrame, r.modelSnapshots.entries[ObjectID{1, 1}]
		old := r13Freeze(t, r)
		push := append([]byte(nil), old.Passes[0].Push...)
		var uploads [][]byte
		for _, u := range old.Uploads {
			uploads = append(uploads, append([]byte(nil), u.Source...))
		}
		inputs[ObjectID{1, 1}] = r34ScalarBindingFor(a, history)
		delete(inputs, ObjectID{2, 1})
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 1000)); err == nil || r.modelFrame != oldFrame || r.modelSnapshots.entries[ObjectID{1, 1}] != oldCache {
			t.Fatal("后对象失败提前提交候选缓存/frame", err)
		}
		inputs[ObjectID{2, 1}] = r34ScalarBindingFor(a, history)
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 1000)); err != nil {
			t.Fatal(err)
		}
		next := r13Freeze(t, r)
		if bytes.Equal(next.Passes[0].Push, push) || !bytes.Equal(old.Passes[0].Push, push) || oldFrame.geos[0].state.PackedBGRA != 0x7fffffff {
			t.Fatal("真实新push未变或旧不可变flight已改")
		}
		for i, u := range old.Uploads {
			if !bytes.Equal(u.Source, uploads[i]) {
				t.Fatal("旧上传被新历史改写")
			}
		}
		completeTestFrame(r, next)
		presentTestFrame(r, next)
		latest := *r.Status().LastPresented
		presentTestFrame(r, old)
		completeTestFrame(r, old)
		if *r.Status().LastPresented != latest {
			t.Fatal("旧回调使呈现票据倒退")
		}
		old.Lease.Release()
		next.Lease.Release()
		fresh := r34ScalarAsset(t, body, 214)
		if fresh.Definition == a.Definition || fresh.Definition.Info().Key != a.Definition.Info().Key {
			t.Fatal("暖输入未真实重编译为相同完整键")
		}
		s.Models = []ModelAsset{fresh}
		warm := r29Recover(t, r, s)
		if err := warm.PrepareModelFrame(r34ScalarFrame(warm, inputs, 1000)); err != nil {
			t.Fatal("暖Scene不能只读绑定已接纳历史结果", err)
		}
		p := r13Freeze(t, warm)
		facts, err := R31TestInspectAppearancePacket(warm, p)
		if err != nil || len(facts) != 2 {
			t.Fatal("暖packet不存在两个实例", facts, err)
		}
		for _, f := range facts {
			if f.RawAlphaBits != 0x3f800000 || f.Packed != 0x03ffffff || f.LayerVisibility != 3 {
				t.Fatal("暖绑定重算/丢失历史正文", f)
			}
		}
		r30FinishFrame(warm, p)
		if !reflect.DeepEqual(warm.scene.modelTokens, r.scene.modelTokens) {
			t.Fatal("暖恢复改变源几何/材质token")
		}
	})
	t.Run("unchanged_source_keys_and_strict_result_guards", func(t *testing.T) {
		body := r30Wire(t, r36CursorSource(false), 800)
		a := r34ScalarAsset(t, body, 215)
		info, source, runtime := a.Definition.Info(), a.SourceKey, a.RuntimeSourceKey
		_, history := r36CursorResult(t, a.Definition, true, 1000)
		if a.Definition.Info() != info || a.SourceKey != source || a.RuntimeSourceKey != runtime {
			t.Fatal("local历史改变完整定义或源身份")
		}
		r, _ := r13Open(t, r30Scene(a))
		good := r34ScalarInputs{{1, 1}: r34ScalarBindingFor(a, history)}
		if err := r.PrepareModelFrame(r34ScalarFrame(r, good, 1000)); err != nil {
			t.Fatal(err)
		}
		r30FinishFrame(r, r36AssertFrame(t, r, true))
		old := r.modelFrame
		other := r34ScalarAsset(t, r30Wire(t, strings.Replace(r36CursorSource(false), "Interval {0,2000}", "Interval {0,2001}", 1), 800), 216)
		_, foreign := r36CursorResult(t, other.Definition, true, 1000)
		for _, kind := range []string{"time", "source", "definition", "object_generation", "global", "attempt", "doc", "camera"} {
			inputs := r34ScalarInputs{{1, 1}: r34ScalarBindingFor(a, history)}
			in := r34ScalarFrame(r, inputs, 1000)
			binding := inputs[ObjectID{1, 1}]
			view := r.view
			switch kind {
			case "time":
				binding.time.FrameMS++
			case "source":
				binding.source = LogicalSourceKey{99}
			case "definition":
				binding.result = foreign
			case "object_generation":
				delete(inputs, ObjectID{1, 1})
				inputs[ObjectID{1, 2}] = binding
			case "global":
				in.GlobalElapsedMS++
			case "attempt":
				in.SampleSerial = r.lastSampleSerial
			case "doc":
				in.DocID += "-other"
			case "camera":
				r.view.NativeCamera.Present = false
			}
			if kind != "object_generation" {
				inputs[ObjectID{1, 1}] = binding
			}
			err := r.PrepareModelFrame(in)
			r.view = view
			if err == nil || r.modelFrame != old {
				t.Fatal("原强门被local历史路径放宽", kind, err)
			}
		}
		wrong := classicFixtureAppearance()
		wrong.Opacity = 127
		r31Update(t, r, wrong)
		if err := r.PrepareModelFrame(r34ScalarFrame(r, good, 1000)); err == nil {
			t.Fatal("旧opacity结果被新appearance借用")
		}
		if _, err := a.Definition.PrepareSampleKey(mdx.ClassicSampleInput{Time: history.Info().Time, InstanceWorld: war3World(identity()), Camera: classicFixtureCamera(), Opacity: 255}); err == nil {
			t.Fatal("Game定义缺少冻结Result仍被接纳")
		}
		legacy, err := mdx.CompileClassic(body, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = legacy.PrepareSampleKey(mdx.ClassicSampleInput{Time: history.Info().Time, InstanceWorld: war3World(identity()), Camera: classicFixtureCamera(), Opacity: 255, Scalar: history}); err == nil {
			t.Fatal("Legacy资格被新Game结果放宽", err)
		}
	})
}
