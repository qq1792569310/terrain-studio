package render

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r13Prepare(t testing.TB, r *Renderer, rt *R13TestRuntime) ModelFrameInput {
	t.Helper()
	in := rt.Input(t, r)
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal(err)
	}
	return in
}
func r13Freeze(t testing.TB, r *Renderer) rendering.SceneFramePacket {
	t.Helper()
	p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(p) != 1 {
		t.Fatal("PRE2冻结包", err, len(p))
	}
	return p[0]
}
func r13Next(t testing.TB, rt *R13TestRuntime) uint32 {
	t.Helper()
	tx, err := rt.Process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	v, err := tx.Next15()
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestR13PRE2PureAndMixedSources(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		t.Run(map[bool]string{false: "纯效果", true: "混合网格"}[mixed], func(t *testing.T) {
			s, rt := r13Fixture(t, mixed)
			r, f := r13Open(t, s)
			calls := f.geometryCalls
			if !mixed && (r.scene.models[s.Models[0].Key].geometry.Valid() || len(r.scene.models[s.Models[0].Key].data.Geosets) != 0) {
				t.Fatal("纯效果伪造主网格")
			}
			r13Prepare(t, r, rt)
			if r.modelFrame.pre2 == nil || r.Status().PRE2.LiveParticles == 0 || r.Status().PRE2.Collected != 1 || r.Status().PRE2.Accepted != 1 {
				t.Fatal("PRE2没有真实样本消费者", r.Status().PRE2)
			}
			if mixed && (len(r.modelFrame.geos) == 0 || len(r.modelFrame.q20) == 0) {
				t.Fatal("合法混合GEOS未提交")
			}
			p := r13Freeze(t, r)
			wantCalls := calls
			if mixed {
				wantCalls++
			}
			if f.geometryCalls != wantCalls || !p.Lease.(*modelPageLease).page.pre2Geometry[r.modelFrame.pre2.draws[0].hash].ref.Valid() || !r112DrawMatches(p.Lease.(*modelPageLease).page, r.modelFrame.pre2.draws[0]) {
				t.Fatal("实际资源owner没有收到PRE2 mapped流或仍创建Geometry")
			}
			if len(p.ImageReadbacks) != 0 {
				t.Fatal("无capture请求却复制图像")
			}
			completeTestFrame(r, p)
			presentTestFrame(r, p)
			p.Lease.Release()
		})
	}
	// 同TEXS可由两个emitter自身ReplaceableID得到不同实际image/source，不破坏主网格绑定。
	s := testScene(9)
	a := r13Asset(t, false)
	src := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r13.blp",}}` + r13EmitterMDL(0, "Unshaded,", "Blend", 48, 0) + r13EmitterMDL(1, "Unshaded,", "Blend", 48, 1) + `PivotPoints 2 {{0,0,0},{0,0,0},}`
	d, err := mdx.CompilePRE2([]byte(src), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	a.PRE2 = d
	s.Textures = append(s.Textures, TextureAsset{Key: AssetKey{116}, ModelSampler: true, NativeSamplerFlags: 2, Levels: s.Textures[1].Levels})
	a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: 1, Binding: ModelTextureBinding{TextureID: 0, Texture: AssetKey{116}, SourceKey: LogicalSourceKey{117}, NativeSamplerFlags: 2}})
	s.Models = []ModelAsset{a}
	s.Objects = nil
	r, _ := r13Open(t, s)
	if len(r.scene.modelSources[modelSourceID{a.Key, a.SourceKey}].pre2Textures) != 2 {
		t.Fatal("逐emitter纹理按TEXS合并")
	}
	bad := a
	bad.PRE2Textures = append([]PRE2TextureBinding(nil), a.PRE2Textures...)
	bad.PRE2Textures[1].Binding.TextureID = 1
	if _, err = ownClassicSource(bad, r.scene.models[a.Key], r.scene.textures); err == nil {
		t.Fatal("源TextureID冒替换资源索引")
	}
}

func TestR13PRE2FrameIdentityAndFailureAtomicity(t *testing.T) {
	s, rt := r13Fixture(t, false)
	r, f := r13Open(t, s)
	r13Prepare(t, r, rt)
	old := r.modelFrame
	hash := old.pre2.hash
	calls := f.geometryCalls
	beforeRandom := r13Next(t, rt)
	cost := rt.System.Cost()
	for _, mutate := range []func(*ModelFrameInput){func(in *ModelFrameInput) { in.PRE2Bindings = nil }, func(in *ModelFrameInput) { in.PRE2ObjectInstances = nil }, func(in *ModelFrameInput) { in.PRE2ObjectInstances = map[ObjectID]uint64{{1, 1}: 102} }} {
		in := rt.Input(t, r)
		mutate(&in)
		if err := r.PrepareModelFrame(in); err == nil {
			t.Fatal("失配PRE2输入仍发布")
		}
		if r.modelFrame != old || old.pre2.hash != hash || f.geometryCalls != calls {
			t.Fatal("失败改变旧帧/GPU资源")
		}
	}
	in := rt.Input(t, r)
	st := in.PRE2.Info()
	wrong := mdx.PRE2ClockStamp{DocID: st.DocID, Revision: st.Revision + 1, TerrainOrder: st.TerrainOrder, SimulationRevision: st.SimulationRevision, SampleSerial: in.SampleSerial, CameraRevision: st.CameraRevision}
	bad, err := rt.System.BeginStep(wrong)
	if err != nil {
		t.Fatal(err)
	}
	in.PRE2, err = bad.Snapshot(mdx.PRE2SnapshotInput{Stamp: wrong})
	if err != nil {
		t.Fatal(err)
	}
	if err = r.PrepareModelFrame(in); !errors.Is(err, ErrTerrainScopePending) {
		t.Fatal("新FX混旧terrain没有pending", err)
	}
	if rt.System.Cost() != cost || r13Next(t, rt) != beforeRandom {
		t.Fatal("纯Prepare重播积分/随机")
	}
	r13Prepare(t, r, rt)
}

func TestR13PRE2FlightCopyOnWriteAndReceipt(t *testing.T) {
	s, rt := r13Fixture(t, false)
	r, f := r13Open(t, s)
	input := r13Prepare(t, r, rt)
	frozen, err := input.PRE2.BorrowEmitter(0)
	if err != nil || len(frozen.Live) == 0 {
		t.Fatal("旧flight夹具没有真实冻结Live", err)
	}
	oldParticle := frozen.Live[0]
	oldHash := r.modelFrame.pre2.hash
	oldFrame := r.modelFrame
	old := r13Freeze(t, r)
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldDraw := oldFrame.pre2.draws[0]
	if len(oldDraw.source.pre2Definitions) != 1 || oldDraw.definition != &oldDraw.source.pre2Definitions[0] {
		t.Fatal("生产draw未借用源登记时的冻结定义")
	}
	oldDefinition := *oldDraw.definition
	if len(oldDraw.emitter.Live) != len(frozen.Live) || &oldDraw.emitter.Live[0] != &frozen.Live[0] {
		t.Fatal("生产消费者未借用实际冻结Live")
	}
	oldRef := old.Lease.(*modelPageLease).page.pre2Geometry[oldDraw.hash].ref
	oldPage := old.Lease.(*modelPageLease).page
	oldSource := append([]byte(nil), r112Source(oldPage, oldRef)...)
	oldRevision := oldPage.pre2Revision
	world := identity()
	world[12] = 128
	rt.Publish(t, 101, world, 0, 0)
	r13Prepare(t, r, rt)
	nextDraw := r.modelFrame.pre2.draws[0]
	if nextDraw == oldDraw || nextDraw.definition != oldDraw.definition || *oldDraw.definition != oldDefinition {
		t.Fatal("新帧复用旧draw正文或重建改写冻结定义")
	}
	nextHash := r.modelFrame.pre2.hash
	next := r13Freeze(t, r)
	if oldHash == nextHash || !bytes.Equal(oldPush, old.Passes[0].Push) || !bytes.Equal(r112Source(oldPage, oldRef), oldSource) || oldFrame.pre2.hash != oldHash {
		t.Fatal("新sample改写旧packet正文")
	}
	if frozen.Live[0] != oldParticle || oldDraw.emitter.Live[0] != oldParticle {
		t.Fatal("后继发布或准备改写旧flight的冻结Live")
	}
	if _, retired := f.retired[oldRef]; retired {
		t.Fatal("在途PRE2几何提前退休")
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if got := r.Status().LastPresented; got == nil || got.PRE2SampleHash != oldHash {
		t.Fatal("完成旧packet错误读取最新模拟/帧摘要", got)
	}
	completeTestFrame(r, next)
	presentTestFrame(r, next)
	if got := r.Status().LastPresented; got == nil || got.PRE2SampleHash != nextHash {
		t.Fatal("新packet真实完成未保自己摘要", got)
	}
	old.Lease.Release()
	next.Lease.Release()
	input.PRE2 = nil
	if oldDraw.emitter.Live[0] != oldParticle || *oldDraw.definition != oldDefinition {
		t.Fatal("输入头退出或lease归还改变仍被旧draw引用的正文或定义")
	}
	r13Prepare(t, r, rt)
	last := r13Freeze(t, r)
	completeTestFrame(r, last)
	presentTestFrame(r, last)
	last.Lease.Release()
	if _, retired := f.retired[oldRef]; retired || oldPage.pre2Revision <= oldRevision || bytes.Equal(r112Source(oldPage, oldRef), oldSource) {
		t.Fatal("完成归还后未按页更新mapped正文或误退同容量buffer")
	}
}

func TestR13PRE2DerivedRecoveryAndRetirement(t *testing.T) {
	s, rt := r13Fixture(t, true)
	s.Objects = nil
	r, _ := r13Open(t, s)
	d := DerivedModelFrame{ModelInstanceID: 101, Generation: 1, Asset: s.Models[0].Key, SourceKey: s.Models[0].SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: mdx.ClassicTime{Sequence: -1}, DrawOrdinal: 3}
	in := rt.Input(t, r)
	in.DerivedModels = []DerivedModelFrame{d}
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal(err)
	}
	if len(r.scene.objects) != 0 || len(r.scene.derived) != 1 || len(r.modelFrame.geos) == 0 || r.Status().PRE2.Draws == 0 {
		t.Fatal("shore派生模型未共同mesh/FX或侵占DOO")
	}
	old := r13Freeze(t, r)
	cp, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	warm, err := rt.System.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	random := r13Next(t, rt)
	s.ModelRecovery = cp
	s.FixedShadowState = &shadow
	next, _ := r13Open(t, s)
	rt.System = warm
	in = rt.Input(t, next)
	in.DerivedModels = []DerivedModelFrame{d}
	if err = next.PrepareModelFrame(in); err != nil {
		t.Fatal(err)
	}
	k := derivedModelKey{101, 1}
	if next.scene.derived[k].token != r.scene.derived[k].token || !reflect.DeepEqual(next.scene.derived[k].geoTokens, r.scene.derived[k].geoTokens) || r13Next(t, rt) != random {
		t.Fatal("暖恢复重分派生token/构造随机")
	}
	if err = rt.System.RetireInstance(rt.Keys[101]); err != nil {
		t.Fatal(err)
	}
	if rt.System.ModelReferences(rt.Keys[101]) == 0 {
		t.Fatal("活动有粒子实例未养尾")
	}
	in = rt.Input(t, next)
	in.PRE2DrawModels = []PRE2ModelIdentity{}
	if err = next.PrepareModelFrame(in); err != nil {
		t.Fatal(err)
	}
	if next.Status().PRE2.RetiredEmitters != 1 || next.Status().PRE2.LiveParticles == 0 || next.Status().PRE2.Draws != 0 || len(next.scene.derived) != 0 {
		t.Fatal("Retired逻辑尾与当前模型提交混淆", next.Status().PRE2)
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	old.Lease.Release()
}

func TestR13PRE2GPUPrepareRetry(t *testing.T) {
	s, rt := r13Fixture(t, false)
	r, f := r13Open(t, s)
	before := r13Next(t, rt)
	r13Prepare(t, r, rt)
	frozen := r.modelFrame
	hash := frozen.pre2.hash
	draw := frozen.pre2.draws[0]
	vertices := append([]pre2Vertex(nil), draw.vertices...)
	indices := append([]uint32(nil), draw.indices...)
	cost := rt.System.Cost()
	f.failBuffer = f.bufferCalls + 2
	if _, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); err == nil {
		t.Fatal("未命中真实资源owner stream缓冲失败")
	}
	if r.modelFrame != frozen || frozen.pre2.hash != hash || !reflect.DeepEqual(draw.vertices, vertices) || !reflect.DeepEqual(draw.indices, indices) || rt.System.Cost() != cost || r13Next(t, rt) != before {
		t.Fatal("GPU准备失败重播逻辑sample")
	}
	if status := r.Status(); status.LastError == nil || !status.LastError.RecoverRequired || status.LastPresented != nil {
		t.Fatal("真实GPU资源失败没有保持冷恢复门", status)
	}
	f.failBuffer = 0
	calls := f.geometryCalls
	if packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); err == nil || len(packets) != 0 || f.geometryCalls != calls {
		t.Fatal("移除故障注入后错误复用已失效GPU owner", err, len(packets))
	}
	// GPU失败保留CPU历史，经公开checkpoint与新资源owner恢复；不清错误冒同owner重试。
	cp, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	warm, err := rt.System.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	s.ModelRecovery = cp
	s.FixedShadowState = &shadow
	next, _ := r13Open(t, s)
	rt.System = warm
	if next.lastSampleSerial != cp.Info().LastSampleSerial || next.scene.objects[s.Objects[0].ID].token != r.scene.objects[s.Objects[0].ID].token {
		t.Fatal("恢复丢失sample边界或重分模型token")
	}
	r13Prepare(t, next, rt)
	recovered := next.modelFrame
	recoveredDraw := recovered.pre2.draws[0]
	if recovered.sample <= frozen.sample || !reflect.DeepEqual(recoveredDraw.emitter, draw.emitter) || recoveredDraw.hash != draw.hash || !reflect.DeepEqual(recoveredDraw.vertices, vertices) || !reflect.DeepEqual(recoveredDraw.indices, indices) || rt.System.Cost() != cost || r13Next(t, rt) != before {
		t.Fatal("新资源owner恢复重播逻辑状态或改变实际PRE2正文")
	}
	p := r13Freeze(t, next)
	ref := p.Lease.(*modelPageLease).page.pre2Geometry[recoveredDraw.hash].ref
	if !ref.Valid() || !r112DrawMatches(p.Lease.(*modelPageLease).page, recoveredDraw) {
		t.Fatal("恢复后的实际资源owner没有收到原冻结PRE2几何")
	}
	completeTestFrame(next, p)
	presentTestFrame(next, p)
	p.Lease.Release()
	// 完成摘要含新SampleSerial，必须绑定本次实际packet；旧冻结包只保持自身正文。
	if status := next.Status(); status.LastError != nil || status.LastPresented == nil || status.LastPresented.PRE2SampleHash != recovered.pre2.hash || status.LastPresented.Identity.SampleSerial != recovered.sample || frozen.pre2.hash != hash {
		t.Fatal("暖恢复完成票据未绑定本次实际冻结sample", status)
	}
}

func TestR13PRE2ResidentDrawDirectory(t *testing.T) {
	s := testScene(9)
	a := r13Asset(t, false)
	s.Models = []ModelAsset{a}
	s.Objects = nil
	rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a, a}, []uint64{101, 102})
	rt.Publish(t, 101, identity(), .25, 0)
	rt.Publish(t, 102, identity(), .25, 0)
	r, _ := r13Open(t, s)
	d := DerivedModelFrame{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: mdx.ClassicTime{Sequence: -1}, DrawOrdinal: 0}
	in := rt.Input(t, r)
	in.DerivedModels = []DerivedModelFrame{d}
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal(err)
	}
	if r.Status().PRE2.Emitters != 2 || r.Status().PRE2.Collected != 1 || r.Status().PRE2.Draws != 1 {
		t.Fatal("非resident活系统被全图提交", r.Status().PRE2)
	}
	old := r.modelFrame
	cost := rt.System.Cost()
	random := r13Next(t, rt)
	for _, scope := range [][]PRE2ModelIdentity{nil, {{101, 1}, {102, 1}}, {{101, 2}}} {
		in = rt.Input(t, r)
		in.DerivedModels = []DerivedModelFrame{d}
		in.PRE2DrawModels = scope
		if err := r.PrepareModelFrame(in); err == nil || r.modelFrame != old {
			t.Fatal("缺目录/声明内缺consumer/错代未原子拒绝", scope, err)
		}
	}
	in = rt.Input(t, r)
	in.PRE2DrawModels = []PRE2ModelIdentity{}
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal("非nil空的合法提交目录", err)
	}
	if r.Status().PRE2.Collected != 0 || r.Status().PRE2.LiveParticles == 0 || rt.System.Cost() != cost || r13Next(t, rt) != random {
		t.Fatal("空提交目录删系统或改随机")
	}
}
