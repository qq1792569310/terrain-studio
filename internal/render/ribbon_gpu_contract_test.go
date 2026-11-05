package render

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

func TestR16RibbonFlightsCompletionAndWarmRecovery(t *testing.T) {
	s, rt := r16Fixture(t, true, false)
	r, f := r13Open(t, s)
	if e := r.PrepareModelFrame(rt.Input(t, r)); e != nil {
		t.Fatal(e)
	}
	old := r13Freeze(t, r)
	oldHash := r.modelFrame.ribbon.hash
	oldPage := old.Lease.(*modelPageLease).page
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldRefs := map[AssetKey]ribbonGeometryRef{}
	oldGeometry := map[rendering.SceneResourceRef]fakeGeometry{}
	for k, g := range oldPage.ribbonGeometry {
		oldRefs[k] = g
		body := f.geometry[g.ref]
		oldGeometry[g.ref] = fakeGeometry{append([]rendering.Vertex(nil), body.vertices...), append([]uint32(nil), body.indices...)}
	}
	obj := s.Objects[0]
	moved := obj
	moved.World[12] += 64
	if e := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Updated: []ObjectUpdate{{Before: obj, After: moved, ChangeMask: ObjectChangePosition}}}); e != nil {
		t.Fatal(e)
	}
	R16TestPublishFor(t, rt, r, 101, moved.World, 2500, 4500)
	if e := r.PrepareModelFrame(rt.Input(t, r)); e != nil {
		t.Fatal(e)
	}
	current := r13Freeze(t, r)
	if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRefs, oldPage.ribbonGeometry) {
		t.Fatal("新事件改旧packet/Ref")
	}
	for ref, g := range oldGeometry {
		if !reflect.DeepEqual(g, f.geometry[ref]) {
			t.Fatal("旧实际VB/IB被覆写")
		}
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if r.Status().LastPresented.RibbonSampleHash != oldHash {
		t.Fatal("完成借最新模拟摘要")
	}
	old.Lease.Release()
	completeTestFrame(r, current)
	presentTestFrame(r, current)
	current.Lease.Release()
	cp, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	state := rt.States[101]
	if state.WarmClone() != state {
		t.Fatal("WarmClone误作NativeClone")
	}
	clock := rt.Publications[101].Info().ClockDigest
	s.Revision = 2
	s.Objects[0] = moved
	s.ModelRecovery = cp
	s.FixedShadowState = &shadow
	next, _ := r13Open(t, s)
	if e = next.PrepareModelFrame(rt.Input(t, next)); e != nil {
		t.Fatal(e)
	}
	if rt.Publications[101].Info().ClockDigest != clock || next.scene.objects[obj.ID].token != r.scene.objects[obj.ID].token {
		t.Fatal("恢复重建逻辑时钟/token")
	}
	p := r13Freeze(t, next)
	completeTestFrame(next, p)
	presentTestFrame(next, p)
	p.Lease.Release()
	if next.Status().LastPresented.RibbonSampleHash != next.modelFrame.ribbon.hash || next.Status().LastPresented.Identity.SampleSerial <= cp.Info().LastSampleSerial {
		t.Fatal("暖完成身份丢失")
	}
	// 派生shore走同一GEOS/Ribbon消费者，不侵入DOO作者目录。
	ds, drt := r16Fixture(t, true, false)
	dw := ds.Objects[0].World
	ds.Objects = nil
	derived, _ := r13Open(t, ds)
	derivedInput := func() ModelFrameInput {
		in := drt.Input(t, derived)
		in.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: ds.Models[0].Key, SourceKey: ds.Models[0].SourceKey, World: dw, Appearance: classicFixtureAppearance(), DrawOrdinal: 3, Publication: drt.Publications[101]}}
		in.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
		return in
	}
	beforeTokens := derived.scene.modelTokens.clone()
	if len(beforeTokens.models) != 0 || len(beforeTokens.textures) != 0 {
		t.Fatal("派生首用台架预先登记了普通实例令牌")
	}
	bad := derivedInput()
	bad.DerivedModels[0].World[12]++
	if e = derived.PrepareModelFrame(bad); !errors.Is(e, ErrTerrainScopePending) {
		t.Fatal("派生首用无新pose仍冒当前World", e)
	}
	if !reflect.DeepEqual(derived.scene.modelTokens, beforeTokens) || len(derived.scene.derived) != 0 || derived.modelFrame != nil || derived.Status().ReadySampleSerial != 0 {
		t.Fatal("失败派生候选泄漏令牌/目录/完成身份")
	}
	in := derivedInput()
	if e = derived.PrepareModelFrame(in); e != nil {
		t.Fatal(e)
	}
	if len(derived.scene.objects) != 0 || len(derived.scene.derived) != 1 || len(derived.modelFrame.geos) == 0 || derived.Status().Ribbon.LayerRuns != 2 {
		t.Fatal("派生消费者不完整")
	}
	for _, layer := range derived.modelFrame.ribbon.models[derivedModelKey{101, 1}].draws[0].layers {
		token, ok := derived.scene.modelTokens.textures[layer.binding.Binding.SourceKey]
		if !ok || token == 0 || layer.descriptor[3] != token {
			t.Fatal("派生全层descriptor未绑定同帧候选来源令牌")
		}
	}
	packet := r13Freeze(t, derived)
	R16TestInspectPacket(t, derived, packet)
	completeTestFrame(derived, packet)
	presentTestFrame(derived, packet)
	packet.Lease.Release()
}

func TestR16RibbonBudgetAndGPUPrepareFailure(t *testing.T) {
	s, rt := r16Fixture(t, false, false)
	r, f := r13Open(t, s)
	r.modelPages = append(r.modelPages, &modelPacketPage{busy: true, ribbonBytes: ribbonRenderByteLimit})
	calls := f.geometryCalls
	if e := r.PrepareModelFrame(rt.Input(t, r)); e == nil || r.modelFrame != nil || calls != f.geometryCalls {
		t.Fatal("旧flight峰值未前置拒绝", e)
	}
	r.modelPages = nil
	if e := r.PrepareModelFrame(rt.Input(t, r)); e != nil {
		t.Fatal(e)
	}
	needed := r.modelFrame.ribbon.stats.OwnedBytes
	for _, extra := range []uint64{0, 1} {
		t.Run(fmt.Sprintf("完整候选限额加%d", extra), func(t *testing.T) {
			bs, brt := r16Fixture(t, false, false)
			bounded, owner := r13Open(t, bs)
			bounded.modelPages = append(bounded.modelPages, &modelPacketPage{busy: true, ribbonBytes: ribbonRenderByteLimit - needed + extra})
			before := owner.geometryCalls
			err := bounded.PrepareModelFrame(brt.Input(t, bounded))
			if extra == 0 && err != nil || extra == 1 && err == nil || owner.geometryCalls != before {
				t.Fatal("实际完整候选恰好/差一与GPU前拒绝", err, needed, extra)
			}
			if extra != 0 && bounded.modelFrame != nil {
				t.Fatal("差一失败发布了半个frame")
			}
		})
	}
	frozen := r.modelFrame
	hash := frozen.ribbon.hash
	clock := rt.Publications[101].Info().ClockDigest
	f.failGeometry = f.geometryCalls + 1
	if _, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); e == nil {
		t.Fatal("未命中实际owner失败")
	}
	if r.modelFrame != frozen || frozen.ribbon.hash != hash || rt.Publications[101].Info().ClockDigest != clock {
		t.Fatal("GPU失败重播逻辑")
	}
	if e := r.Status().LastError; e == nil || !e.RecoverRequired {
		t.Fatal("实际GPU故障恢复协议丢失", e)
	}
	f.failGeometry = 0
	if _, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); e == nil {
		t.Fatal("已失效owner被无恢复重试")
	}
	cp, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	s.ModelRecovery = cp
	s.FixedShadowState = &shadow
	next, resources := r13Open(t, s)
	if e = next.PrepareModelFrame(rt.Input(t, next)); e != nil {
		t.Fatal(e)
	}
	p := r13Freeze(t, next)
	d := next.modelFrame.ribbon.models[derivedModelKey{101, 1}].draws[0]
	g := p.Lease.(*modelPageLease).page.ribbonGeometry[d.hash]
	if !reflect.DeepEqual(resources.geometry[g.ref].vertices, d.vertices) || !reflect.DeepEqual(resources.geometry[g.ref].indices, d.indices) {
		t.Fatal("恢复owner未收到原完整slot/索引")
	}
	completeTestFrame(next, p)
	presentTestFrame(next, p)
	p.Lease.Release()
}

// 实际GPU主在已冻结packet上核真实ref/run，不借CPU计数冒像素通过。
func R16TestInspectPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket) {
	t.Helper()
	if r.modelFrame == nil || r.modelFrame.ribbon == nil || len(p.Passes) != 1 {
		t.Fatal("RIBB冻结包无组件")
	}
	page := p.Lease.(*modelPageLease).page
	for _, q := range r.modelFrame.q24 {
		d := q.ribbon
		if d == nil || len(d.indices) == 0 || len(d.layers) == 0 {
			continue
		}
		g, ok := page.ribbonGeometry[d.hash]
		if !ok || !g.ref.Valid() {
			t.Fatal("RIBB实际geometry Ref缺失")
		}
		runs := 0
		for _, run := range p.Passes[0].Runs {
			// R86c：同页strip共用一份几何，按Ref与页内首索引定位本strip的run。
			if run.Geometry == g.ref && run.FirstIndex == g.first {
				runs++
				if run.IndexCount != uint32(len(d.indices)) || run.PushBytes != 48 {
					t.Fatal("RIBB实际run不完整")
				}
			}
		}
		if runs != len(d.layers) {
			t.Fatal("RIBB全层实际run缺失", runs, len(d.layers))
		}
	}
}

// 混合夹具须在实际包中提交指定模型的非空粒子；公共检查再核该几何与对应 Run。
func R16TestInspectPRE2(t testing.TB, r *Renderer, p rendering.SceneFramePacket, model uint64) {
	t.Helper()
	R13TestInspectPacket(t, r, p, 0)
	for _, q := range r.modelFrame.q24 {
		if d := q.pre2; d != nil && d.emitter.ModelInstanceID == model && len(d.emitter.Live) != 0 && len(d.indices) != 0 {
			return
		}
	}
	t.Fatal("混合模型没有实际提交非空PRE2", model)
}

// 保留真正旧包的几何/页/推常量，核新frame有独立CPU正文且不能改旧Ref。
func R16TestRetainFrameCheck(t testing.TB, r *Renderer, p rendering.SceneFramePacket) func(testing.TB) {
	t.Helper()
	old := r.modelFrame
	page := p.Lease.(*modelPageLease).page
	refs := make(map[AssetKey]ribbonGeometryRef, len(page.ribbonGeometry))
	for k, v := range page.ribbonGeometry {
		refs[k] = v
	}
	push := append([]byte(nil), p.Passes[0].Push...)
	return func(t testing.TB) {
		t.Helper()
		if old == nil || old.ribbon == nil || r.modelFrame == old || r.modelFrame.ribbon == nil || r.modelFrame.ribbon.hash == old.ribbon.hash || !reflect.DeepEqual(refs, page.ribbonGeometry) || !bytes.Equal(push, p.Passes[0].Push) {
			t.Fatal("N00旧包与G01新frame没有真实分离或旧页被修改")
		}
		for key, before := range old.ribbon.models {
			after := r.modelFrame.ribbon.models[key]
			if after == nil {
				continue
			}
			for i, d := range before.draws {
				if len(d.vertices) != 0 && len(after.draws[i].vertices) != 0 && &d.vertices[0] == &after.draws[i].vertices[0] {
					t.Fatal("N00与G01借同一可变顶点正文", key, i)
				}
			}
		}
	}
}
