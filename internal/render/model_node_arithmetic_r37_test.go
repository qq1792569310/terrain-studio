package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 输入是有限作者值；桥只生成被测wire，期望为已封算式的独立字面或IEEE类别。
func r37NodeSource(bad, effects bool) string {
	end := int32(33554435)
	track := "Translation 2 { Linear, 0:{33554432,0,0},33554435:{-33554432,0,0}, }"
	if bad {
		end = 1000
		track = "Translation 2 { Hermite, 0:{3.4028234663852886e38,0,0},InTan {0,0,0},OutTan {3.4028234663852886e38,0,0},1000:{-3.4028234663852886e38,0,0},InTan {3.4028234663852886e38,0,0},OutTan {0,0,0}, }"
	}
	s := r34ScalarSource(end, "", "static Alpha 1,", "static Alpha 1,")
	s = strings.Replace(s, "Bone \"Root\" {", "Bone \"Root\" { "+track, 1)
	if effects {
		s = strings.Replace(s, "PivotPoints 1 { {0,0,0}, }", "PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }", 1)
		s += "RibbonEmitter \"R37\" {ObjectId 1,Parent 0,static HeightAbove 12,static HeightBelow 12,static Alpha 1,static Color {1,1,1},LifeSpan 2,EmissionRate 4,Rows 1,Columns 1,static TextureSlot 0,MaterialID 0,Gravity 0,}"
		s += strings.Replace(r13EmitterMDL(2, "Unshaded,", "Blend", 12, 0), "ObjectId 2,", "ObjectId 2,Parent 0,", 1)
	}
	return s
}

// 编译与原型沿公开入口；同一raw物理FX定义仍共享原Key，节点域只包装逻辑view。
func R37TestCompileAsset(t testing.TB, body []byte, key byte, mesh, pre2, ribbon bool) ModelAsset {
	t.Helper()
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: LogicalSourceKey{key, 1}, RuntimeSourceKey: LogicalSourceKey{key, 2}, NodeDomain: mdx.ClassicNodeGameArithmetic}
	var err error
	if mesh {
		a.Definition, err = mdx.CompileClassicGameNodeArithmetic(body, options)
		if err != nil {
			t.Fatal("R37合法wire未达正式Game节点入口", err)
		}
		a.SourceKey = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(a.SourceKey))
		for _, req := range a.Definition.TextureRequirements() {
			a.Textures = append(a.Textures, ModelTextureBinding{TextureID: req.TextureID, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2 | (req.Source.Flags&3)<<2})
		}
	}
	a.SourceKey = GameClassicNodeSourceKey(a.SourceKey)
	if pre2 {
		a.PRE2, err = mdx.CompilePRE2Game(body, options)
		if err != nil {
			t.Fatal(err)
		}
		for _, req := range a.PRE2.PRE2Emitters() {
			flags := uint32(2)
			for _, texture := range a.PRE2.PRE2TextureRequirements() {
				if texture.TextureID == uint32(req.TextureID) {
					flags |= (texture.RawSamplerFlags & 3) << 2
				}
			}
			a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{req.SourceOrdinal, ModelTextureBinding{TextureID: uint32(req.TextureID), Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: flags}})
		}
	}
	if ribbon {
		quote, e := mdx.QuoteRibbonCompile(body, options, 1<<26)
		if e != nil {
			t.Fatal(e)
		}
		a.Ribbon, err = mdx.CompileRibbonGame(body, options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: quote.WorkspacePeakUpper, MaxRetainedBytes: quote.RetainedUpper, MaxWorkSteps: quote.WorkStepsUpper})
		if err != nil {
			t.Fatal(err)
		}
		for _, req := range a.Ribbon.TextureRequirements() {
			a.RibbonTextures = append(a.RibbonTextures, RibbonTextureBinding{req.SourceOrdinal, req.SourceLayer, req.ReplaceableID, ModelTextureBinding{TextureID: uint32(req.TextureID), Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2 | (req.RawSamplerFlags&3)<<2}})
		}
	}
	switch {
	case a.Ribbon != nil:
		a.NodePose = a.Ribbon.NodePoseDefinition()
	case a.Definition != nil:
		a.NodePose = a.Definition.NodePoseDefinition()
	case a.PRE2 != nil:
		a.NodePose = a.PRE2.NodePoseDefinition()
	}
	return a
}

// 仅本轮台架换实际执行域；原R16 runtime的生命周期、原型、随机和Freeze能力复用。
func R37TestPublish(t testing.TB, rt *R16TestRuntime, r *Renderer, id uint64, world [16]float32, cachedMS, tick uint32, globalElapsed ...uint32) {
	r37Publish(t, rt, r, id, world, cachedMS, tick, nil, globalElapsed)
}

// 真实零倍率仍保非零PRE2 delta；不pause、不再seek，RIBB使用独立tick。
func R37TestPublishHeld(t testing.TB, rt *R16TestRuntime, r *Renderer, id uint64, world [16]float32, tick uint32, increment int32) {
	r37Publish(t, rt, r, id, world, 0, tick, &increment, nil)
}

func r37Publish(t testing.TB, rt *R16TestRuntime, r *Renderer, id uint64, world [16]float32, cachedMS, tick uint32, increment *int32, globalElapsed []uint32) {
	t.Helper()
	rt.PoseSerial++
	status := r.Status()
	stamp := mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: status.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: status.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.PoseSerial, CameraRevision: status.View.Revision}
	rt.NextStamp = stamp
	quote, err := rt.States[id].QuoteUpdate(1)
	if err != nil {
		t.Fatal(err)
	}
	rt.checkPeak(t, quote.RuntimePeakUpper, quote.FrozenPeakUpper)
	candidate, err := rt.States[id].BeginUpdate(stamp, quote, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	defer candidate.Abort()
	firstPose := rt.Publications[id] == nil
	if firstPose {
		frame := int32(cachedMS)
		if err = candidate.SetPlayback(mdx.ModelPlaybackInput{FrameMS: &frame}); err != nil {
			t.Fatal(err)
		}
	}
	if len(globalElapsed) == 1 {
		global := globalElapsed[0]
		if err = candidate.SetPlayback(mdx.ModelPlaybackInput{GlobalElapsedMS: &global}); err != nil {
			t.Fatal(err)
		}
	}
	animation := mdx.ModelAnimationInput{AnimationCurrentMS: &cachedMS}
	if firstPose {
		// 首定位不再推进同一段帧；真1ms只激活PRE2，避免零delta落Held的80门。
		speed, firstIncrement := float32(0), int32(1)
		if err = candidate.SetPlayback(mdx.ModelPlaybackInput{Speed: &speed}); err != nil {
			t.Fatal(err)
		}
		animation = mdx.ModelAnimationInput{IncrementMS: &firstIncrement}
	}
	if increment != nil {
		speed := float32(0)
		if err = candidate.SetPlayback(mdx.ModelPlaybackInput{Speed: &speed}); err != nil {
			t.Fatal(err)
		}
		animation = mdx.ModelAnimationInput{IncrementMS: increment}
	}
	if err = candidate.AdvanceAnimation(animation); err != nil {
		t.Fatal(err)
	}
	var particles *mdx.PRE2System
	if rt.PRE2 != nil {
		particles, err = rt.PRE2.BeginStep(mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: rt.PoseSerial, CameraRevision: stamp.CameraRevision})
		if err != nil {
			t.Fatal(err)
		}
	}
	hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}
	if particles != nil {
		hooks.PublishPRE2Node = func(node *mdx.ModelNodePublication) error {
			if node.Info().NodeDomain != rt.Assets[id].NodeDomain {
				t.Fatal("真实node token未绑定执行域")
			}
			return particles.PublishModelNode(mdx.PRE2ModelKey{DocID: rt.Doc, ModelInstanceID: id, Generation: 1}, node)
		}
	}
	if err = candidate.Publish(mdx.ModelPoseInput{InstanceWorld: war3World(world), Camera: r.view.NativeCamera, NodeDomain: rt.Assets[id].NodeDomain}, hooks); err != nil {
		t.Fatal(err)
	}
	rt.States[id], rt.Publications[id], err = candidate.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	if rt.Publications[id].Info().NodeDomain != rt.Assets[id].NodeDomain {
		t.Fatal("真实共同publication丢节点域")
	}
	if firstPose {
		actual := rt.Publications[id].ClassicInput(255).Time
		actualGlobal := rt.Publications[id].Info().PreviewGlobalElapsedMS
		if actual.Sequence != 0 || actual.FrameMS != int32(cachedMS) || len(globalElapsed) == 1 && actualGlobal != globalElapsed[0] {
			t.Fatal("首pose双推进或丢失已定位的Frame/Global", actual, actualGlobal)
		}
	}
	if particles != nil {
		rt.PRE2 = particles
	}
}

type r37NodePoseBinding struct {
	asset  AssetKey
	source LogicalSourceKey
	result *mdx.NodePoseResult
}

type r37NodePoseResults map[ObjectID]r37NodePoseBinding

func (m r37NodePoseResults) ResolveNodePoseResult(id ObjectID, asset AssetKey, source LogicalSourceKey) (*mdx.NodePoseResult, error) {
	b, ok := m[id]
	if !ok || b.asset != asset || b.source != source {
		return nil, ErrConflict
	}
	return b.result, nil
}

// 旧算术夹具的普通对象逐次冷定位；带状对象沿真实共同publication重封。
func R37TestFrozenInput(t testing.TB, r *Renderer, assets map[ObjectID]ModelAsset, times map[ObjectID]mdx.ClassicTime, rt *R16TestRuntime) ModelFrameInput {
	t.Helper()
	global := uint32(1000)
	for _, tm := range times {
		global = tm.GlobalElapsedMS
		break
	}
	in := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, GlobalElapsedMS: global}
	if rt != nil {
		in = rt.Input(t, r)
		if len(times) == 0 {
			for _, pub := range rt.Publications {
				global = pub.Info().PreviewGlobalElapsedMS
				break
			}
		}
		in.GlobalElapsedMS = global
	}
	bindings := r34ScalarInputs{}
	poses := r37NodePoseResults{}
	if rt != nil {
		in.PosePublishSerial = rt.PoseSerial
	} else {
		in.PosePublishSerial = in.SampleSerial
	}
	for id, a := range assets {
		if a.Definition == nil {
			continue
		}
		tm := times[id]
		var pub *mdx.ModelPublication
		if a.Ribbon != nil {
			pub = rt.Publications[rt.Objects[id]]
			tm = pub.ClassicInput(255).Time
		}
		_, result := r34ScalarPrepare(t, a.Definition, nil, tm, 255, false, pub)
		bindings[id] = r34ScalarBindingFor(a, result)
		if a.Ribbon == nil && a.NodeDomain == mdx.ClassicNodeGameArithmetic {
			state, err := a.NodePose.NewState()
			if err != nil {
				t.Fatal(err)
			}
			object := r.scene.objects[id]
			if object == nil {
				t.Fatal("普通节点夹具缺少同代对象")
			}
			stamp := mdx.RibbonFrameStamp{DocID: in.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: in.SimulationRevision, SampleSerial: in.SampleSerial, PosePublishSerial: in.PosePublishSerial, CameraRevision: r.view.Revision}
			_, pose, err := a.NodePose.Prepare(state, mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: in.DocID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}, Ordinary: true, NodeDomain: a.NodeDomain, Time: tm, InstanceWorld: war3World(object.object.World), Camera: r.view.NativeCamera})
			if err != nil {
				t.Fatal(err)
			}
			poses[id] = r37NodePoseBinding{asset: a.Key, source: a.SourceKey, result: pose}
		}
	}
	in.Times, in.ScalarResults, in.NodePoses = bindings, bindings, poses
	return in
}

type R37NodeGeosetFact struct {
	Object                          ObjectID
	NodeDomain                      mdx.ClassicNodeDomain
	Skin                            mdx.ClassicSkinMode
	Groups, Normal                  [][12]uint32
	BoundsValid, BoundsConservative bool
	UploadedGroups                  bool
}
type R37NodeFXFact struct {
	Model                                           uint64
	NodeDomain                                      mdx.ClassicNodeDomain
	Vertices                                        [][3]uint32
	Indices                                         []uint32
	ReferencedVertices, NonfiniteReferencedVertices int
}
type R37NodePacketFact struct {
	Geosets           []R37NodeGeosetFact
	PRE2, Ribbon      []R37NodeFXFact
	Stats             ModelFrameStats
	PRE2Stats         PRE2FrameStats
	RibbonStats       RibbonFrameStats
	Runs              int
	ModelStorageBytes uint64
}

func r37MatrixBits(m mdx.ClassicMatrix48) (bits [12]uint32) {
	for i, v := range m {
		bits[i] = math.Float32bits(v)
	}
	return
}
func r37FXFact(model uint64, domain mdx.ClassicNodeDomain, vertices []rendering.Vertex, indices []uint32) R37NodeFXFact {
	out := R37NodeFXFact{Model: model, NodeDomain: domain, Indices: append([]uint32(nil), indices...)}
	for _, v := range vertices {
		out.Vertices = append(out.Vertices, [3]uint32{math.Float32bits(v.Position[0]), math.Float32bits(v.Position[1]), math.Float32bits(v.Position[2])})
	}
	for _, index := range indices {
		out.ReferencedVertices++
		p := vertices[index].Position
		if !finite(p[0]) || !finite(p[1]) || !finite(p[2]) {
			out.NonfiniteReferencedVertices++
		}
	}
	return out
}

// 只读真实冻结frame与packet；全部非有限值转bits，JSON不marshal裸NaN。
func R37TestInspectNodePacket(r *Renderer, p rendering.SceneFramePacket) (R37NodePacketFact, error) {
	if r.modelFrame == nil || p.Identity.Scene != r.sceneID || len(p.Passes) != 1 {
		return R37NodePacketFact{}, ErrConflict
	}
	// 后端只携五字段身份；实际SampleSerial取该token已冻结的完整帧身份。
	r.mu.Lock()
	progress := r.progress[p.Identity.Token]
	var frozen FrameIdentity
	if progress != nil {
		frozen = progress.identity
	}
	r.mu.Unlock()
	if progress == nil || !sameIdentity(frozen, p.Identity) || frozen.SampleSerial != r.modelFrame.sample {
		return R37NodePacketFact{}, ErrConflict
	}
	out := R37NodePacketFact{Stats: r.modelFrame.stats, Runs: len(p.Passes[0].Runs)}
	storage := map[rendering.SceneResourceRef]bool{}
	for _, g := range r.modelFrame.geos {
		f := R37NodeGeosetFact{Object: g.object.object.ID, NodeDomain: g.source.asset.NodeDomain, Skin: g.state.SkinMode, BoundsValid: g.box.valid, BoundsConservative: g.box.conservative, Normal: [][12]uint32{r37MatrixBits(g.normal)}}
		for _, m := range g.groups {
			f.Groups = append(f.Groups, r37MatrixBits(m))
		}
		for _, run := range p.Passes[0].Runs {
			if run.Geometry != g.source.gpu.geosets[g.index].geometry || run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
				continue
			}
			at := uint64(binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset:])) * 4
			for _, page := range r.modelPages {
				for binding, ref := range page.bindings {
					if ref != run.Bindings {
						continue
					}
					storage[binding.data.Resource] = true
					for _, upload := range p.Uploads {
						if upload.Target.Resource != binding.data.Resource || at+uint64(len(g.groups))*48 > uint64(len(upload.Source)) {
							continue
						}
						matches := true
						for n, m := range g.groups {
							for word, v := range m {
								if binary.LittleEndian.Uint32(upload.Source[at+uint64(n)*48+uint64(word)*4:]) != math.Float32bits(v) {
									matches = false
								}
							}
						}
						f.UploadedGroups = f.UploadedGroups || matches
					}
				}
			}
		}
		out.Geosets = append(out.Geosets, f)
	}
	for _, upload := range p.Uploads {
		if storage[upload.Target.Resource] {
			out.ModelStorageBytes += uint64(len(upload.Source))
		}
	}
	if f := r.modelFrame.pre2; f != nil {
		out.PRE2Stats = f.stats
		for _, d := range f.draws {
			if d.collected {
				out.PRE2 = append(out.PRE2, r37FXFact(d.emitter.ModelInstanceID, d.emitter.NodeDomain, r117Expanded(d.vertices), d.indices))
			}
		}
	}
	if f := r.modelFrame.ribbon; f != nil {
		out.RibbonStats = f.stats
		for _, key := range f.order {
			m := f.models[key]
			if !m.collected {
				continue
			}
			for _, d := range m.draws {
				out.Ribbon = append(out.Ribbon, r37FXFact(key.id, m.value.NodeDomain, d.vertices, d.indices))
			}
		}
	}
	return out, nil
}

func r37MixedFixture(t testing.TB) (*Renderer, *R16TestRuntime, ModelAsset) {
	t.Helper()
	a := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(true, true), 800), 223, true, true, true)
	scene := r30Scene(a)
	r, _ := r13Open(t, scene)
	rt := R16TestNewRuntime(t, scene.DocID, []ModelAsset{a}, []uint64{101})
	R37TestPublish(t, rt, r, 101, identity(), 500, 3000, 900)
	R37TestAssertFirstActive(t, rt, r)
	R16TestGlobalStepDelta(t, rt, .25)
	R37TestPublishHeld(t, rt, r, 101, identity(), 3500, 500)
	actual := rt.Publications[101].ClassicInput(255).Time
	actualGlobal := rt.Publications[101].Info().PreviewGlobalElapsedMS
	if actual.Sequence != 0 || actual.FrameMS != 500 || actualGlobal != 900 || rt.States[101].Cost().LivePairs != 2 || rt.PRE2.Cost().LiveParticles != 8 {
		t.Fatal("夹具实际Frame/Global/8出生/2环点没有到达", actual, actualGlobal, rt.States[101].Cost(), rt.PRE2.Cost())
	}
	return r, rt, a
}

// 0x800由pre2_sample.publishNodeRuntime的非零delta路径置位；只读真实快照，不私改Held门。
func R37TestAssertFirstActive(t testing.TB, rt *R16TestRuntime, r *Renderer) {
	t.Helper()
	in := rt.Input(t, r)
	if in.PRE2 == nil || in.PRE2.EmitterCount() != 1 || rt.PRE2.Cost().LiveParticles != 0 {
		t.Fatal("首1ms没有保持真实单发射器/零出生", rt.PRE2.Cost())
	}
	e, err := in.PRE2.Emitter(0)
	if err != nil || e.NodeDomain != mdx.ClassicNodeGameArithmetic || e.RuntimeFlags&0x800 == 0 || len(e.Live) != 0 {
		t.Fatal("首1ms未进active，不能靠后续Step清Held门", err, e)
	}
}

func r37AssertAllBadFX(t testing.TB, facts []R37NodeFXFact) {
	t.Helper()
	if len(facts) == 0 {
		t.Fatal("未到实际非空FX消费者")
	}
	for _, f := range facts {
		if f.NodeDomain != mdx.ClassicNodeGameArithmetic || f.ReferencedVertices == 0 || f.ReferencedVertices != f.NonfiniteReferencedVertices {
			t.Fatal("全坏引用顶点／实际域未闭", f)
		}
	}
}

func TestR37GameNodeArithmeticConsumersAndIEEE(t *testing.T) {
	t.Run("ordinary_game_node_matrix_snapshot_and_ratio_proof", func(t *testing.T) {
		a := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(false, false), 800), 220, true, false, false)
		r, _ := r13Open(t, r30Scene(a))
		assets := map[ObjectID]ModelAsset{{1, 1}: a}
		times := map[ObjectID]mdx.ClassicTime{{1, 1}: {Sequence: 0, FrameMS: 16777217, GlobalElapsedMS: 1000}}
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
			t.Fatal(err)
		}
		first := r.modelSnapshots.entries[ObjectID{1, 1}]
		if len(first.groups) != 1 || math.Float32bits(first.groups[0][9]) != 0x40800000 {
			t.Fatal("实际新ratio未产生独立字面+4", first.groups)
		}
		r30FinishFrame(r, r13Freeze(t, r))
		times[ObjectID{1, 1}] = mdx.ClassicTime{Sequence: 0, FrameMS: 16777218, GlobalElapsedMS: 1000}
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
			t.Fatal(err)
		}
		second := r.modelSnapshots.entries[ObjectID{1, 1}]
		if first == second || first.proof.Equivalent(second.proof) || math.Float32bits(second.groups[0][9]) != 0 {
			t.Fatal("旧ratio碰撞仍复用错误正文", second.groups)
		}
		r30FinishFrame(r, r13Freeze(t, r))
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil || r.Status().Models.ReusedSnapshots != 1 {
			t.Fatal("相同实际proof未复用", err, r.Status().Models)
		}
		r30FinishFrame(r, r13Freeze(t, r))
	})
	t.Run("derived_and_mixed_node_domain_binding", func(t *testing.T) {
		a := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(false, false), 800), 221, true, false, false)
		s := r30Scene(a)
		s.Objects = nil
		r, _ := r13Open(t, s)
		tm := mdx.ClassicTime{Sequence: 0, FrameMS: 16777217, GlobalElapsedMS: 1000}
		_, res := r34ScalarPrepare(t, a.Definition, nil, tm, 255, false, nil)
		in := r34ScalarFrame(r, nil, 1000)
		// 派生Game网格也借真实已接纳姿态；保原时基与算术，不借普通对象的身份。
		in.PosePublishSerial = in.SampleSerial
		state, err := a.NodePose.NewState()
		if err != nil {
			t.Fatal(err)
		}
		stamp := mdx.RibbonFrameStamp{DocID: in.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: in.SimulationRevision, SampleSerial: in.SampleSerial, PosePublishSerial: in.PosePublishSerial, CameraRevision: r.view.Revision}
		_, pose, err := a.NodePose.Prepare(state, mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: in.DocID, ModelInstanceID: 501, Generation: 3}, Ordinary: false, NodeDomain: a.NodeDomain, Time: tm, InstanceWorld: war3World(identity()), Camera: r.view.NativeCamera})
		if err != nil {
			t.Fatal(err)
		}
		in.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 501, Generation: 3, Asset: a.Key, SourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: tm, ScalarResult: res, NodePose: pose}}
		if err := r.PrepareModelFrame(in); err != nil || math.Float32bits(r.modelFrame.geos[0].groups[0][9]) != 0x40800000 {
			t.Fatal("派生未用实际Game算术", err)
		}
		r30FinishFrame(r, r13Freeze(t, r))
		mixed, rt, ma := r37MixedFixture(t)
		if err := mixed.PrepareModelFrame(R37TestFrozenInput(t, mixed, map[ObjectID]ModelAsset{{1, 1}: ma}, nil, rt)); err != nil {
			t.Fatal(err)
		}
		packet := r13Freeze(t, mixed)
		fact, err := R37TestInspectNodePacket(mixed, packet)
		if err != nil || len(fact.Geosets) != 1 || fact.Geosets[0].NodeDomain != mdx.ClassicNodeGameArithmetic || rt.Publications[101].Info().NodeDomain != mdx.ClassicNodeGameArithmetic {
			t.Fatal("共同实际域未闭", err, fact)
		}
		r37AssertAllBadFX(t, fact.PRE2)
		r37AssertAllBadFX(t, fact.Ribbon)
		r30FinishFrame(mixed, packet)
		bad := ma
		bad.NodeDomain = mdx.ClassicNodeLegacy
		if _, err = validateModel(bad, map[AssetKey]rendering.SceneResourceRef{AssetKey{2}: {}}); !errors.Is(err, ErrConflict) {
			t.Fatal("caller域覆盖opaque定义", err)
		}
	})
	t.Run("ieee_snapshot_bounds_and_normal_are_not_author_inputs", func(t *testing.T) {
		a := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(true, false), 800), 222, true, false, false)
		s := r30Scene(a)
		r, _ := r13Open(t, s)
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, map[ObjectID]mdx.ClassicTime{{1, 1}: {Sequence: 0, FrameMS: 500, GlobalElapsedMS: 1000}}, nil)); err != nil {
			t.Fatal(err)
		}
		g := r.modelFrame.geos[0]
		if !g.box.valid || !g.box.conservative || !visible(g.box, identity()) {
			t.Fatal("未知盒伪装empty", g.box)
		}
		bad := false
		for _, v := range g.groups[0] {
			bad = bad || !finite(v)
		}
		if !bad {
			t.Fatal("有限源没有实际触发内部IEEE")
		}
		packet := r13Freeze(t, r)
		want := appendMatrix48(nil, g.groups[0])
		found := false
		for _, u := range packet.Uploads {
			if len(u.Source) >= 48 && bytes.Equal(u.Source[:48], want) {
				found = true
			}
		}
		if !found {
			t.Fatal("内部IEEE bits未保留到真实上传")
		}
		r30FinishFrame(r, packet)
		if visible(bounds{}, identity()) || !visible(bounds{valid: true, conservative: true}, identity()) || (bounds{valid: true}).conservative {
			t.Fatal("empty/finite/unknown真值错误")
		}
		m := mdx.ClassicMatrix48{0: 0, 4: 1, 8: 1}
		if normal, fallback := singleNormalMatrix(m); !fallback || normal != (mdx.ClassicMatrix48{}) {
			t.Fatal("finite singular原政策改变")
		}
		invalid := s.Objects[0]
		invalid.World[0] = float32(math.NaN())
		if _, err := validateObject(invalid, r.scene.models); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("外部WORLD门被放宽", err)
		}
		v := testView()
		v.Revision++
		v.NativeCamera.Eye[0] = float32(math.NaN())
		if err := r.SetView(v); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("外部Camera门被放宽", err)
		}
	})
	t.Run("pre2_ieee_depth_heap_quads_and_full_count", func(t *testing.T) {
		// 独立PRE2走PublishParams，不借共同publication证明本支路。
		a := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(true, true), 800), 224, false, true, false)
		s := r30Scene(a)
		r, _ := r13Open(t, s)
		rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
		if err := rt.System.PublishParams(rt.Keys[101], mdx.PRE2PublishInput{NodeDomain: mdx.ClassicNodeGameArithmetic, Time: mdx.ClassicTime{Sequence: 0, FrameMS: 500}, ModelWorld: identity(), Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: .25}}}); err != nil {
			t.Fatal(err)
		}
		rt.PosePublishSerial++
		rt.Step(t, .25)
		if err := rt.System.PublishParams(rt.Keys[101], mdx.PRE2PublishInput{NodeDomain: mdx.ClassicNodeGameArithmetic, Time: mdx.ClassicTime{Sequence: 0, FrameMS: 500}, ModelWorld: identity(), Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: .25}}}); err != nil {
			t.Fatal(err)
		}
		rt.PosePublishSerial++
		rt.Step(t, .125)
		if err := r.PrepareModelFrame(rt.Input(t, r)); err != nil {
			t.Fatal(err)
		}
		p := r13Freeze(t, r)
		fact, err := R37TestInspectNodePacket(r, p)
		if err != nil {
			t.Fatal(err)
		}
		r37AssertAllBadFX(t, fact.PRE2)
		if fact.PRE2Stats.LiveParticles == 0 || fact.PRE2Stats.Vertices != fact.PRE2Stats.LiveParticles*4 || fact.PRE2Stats.Indices != fact.PRE2Stats.LiveParticles*6 {
			t.Fatal("内生IEEE粒子被省略", fact.PRE2Stats)
		}
		r30FinishFrame(r, p)
		m := mdx.ClassicMatrix48{2: math.MaxFloat32, 5: -math.MaxFloat32, 8: float32(math.Inf(1))}
		if got := pre2DepthValue(m, [3]float32{math.MaxFloat32, math.MaxFloat32, 1}); !math.IsInf(float64(got), 1) {
			t.Fatal("特殊值叶误逐op落f32改变Inf分类", got)
		}
		live := []mdx.PRE2LiveParticle{{Particle: mdx.PRE2Particle{Position: [3]float32{0, 0, float32(math.NaN())}}}, {Particle: mdx.PRE2Particle{Position: [3]float32{0, 0, 1}}}, {Particle: mdx.PRE2Particle{Position: [3]float32{0, 0, 2}}}}
		if got := pre2ParticleOrder(live, matrixIdentity48(), true); !reflect.DeepEqual(got, []int{0, 2, 1}) {
			t.Fatal("unordered原heap被替换或过滤", got)
		}
		if got := pre2Distance([3]float32{float32(math.NaN()), 0, 0}, [3]float32{}); !math.IsNaN(float64(got)) {
			t.Fatal("距离NaN被清理", got)
		}
		legacy := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
		legacy.PublishAt(t, 101, identity(), .25, mdx.ClassicTime{Sequence: 0, FrameMS: 0})
		if err := r.PrepareModelFrame(legacy.Input(t, r)); !errors.Is(err, ErrConflict) {
			t.Fatal("手填Game域放过实际Legacy snapshot", err)
		}
	})
	t.Run("ribbon_ieee_ring_geometry_and_queue", func(t *testing.T) {
		r, rt, a := r37MixedFixture(t)
		in := R37TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, nil, rt)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		p := r13Freeze(t, r)
		facts, err := R37TestInspectNodePacket(r, p)
		if err != nil {
			t.Fatal(err)
		}
		r37AssertAllBadFX(t, facts.Ribbon)
		d := r.modelFrame.ribbon.models[derivedModelKey{101, 1}].draws[0]
		if len(d.vertices) != int(d.emitter.VertexCount) || len(d.indices) != int(d.emitter.IndexCount) || len(d.indices) == 0 || r.Status().Ribbon.Collected != 1 {
			t.Fatal("原完整slot/WORD/共同queue未闭", facts)
		}
		for i, index := range d.indices {
			raw, e := in.Ribbon.Index(0, uint32(i))
			if e != nil || index != uint32(raw) {
				t.Fatal("原WORD被改写", i, index, raw, e)
			}
		}
		for _, v := range d.vertices {
			if !finite(v.UV0[0]) || !finite(v.UV0[1]) {
				t.Fatal("无关UV不再受有限门保护")
			}
		}
		r30FinishFrame(r, p)
	})
	t.Run("old_flight_failed_candidate_and_warm_rebind", func(t *testing.T) {
		wire := r30Wire(t, r37NodeSource(false, false), 800)
		a := R37TestCompileAsset(t, wire, 225, true, false, false)
		s := r30Scene(a)
		second := s.Objects[0]
		second.ID = ObjectID{2, 1}
		second.World[12] = 192
		s.Objects = append(s.Objects, second)
		r, _ := r13Open(t, s)
		assets := map[ObjectID]ModelAsset{{1, 1}: a, {2, 1}: a}
		times := map[ObjectID]mdx.ClassicTime{{1, 1}: {Sequence: 0, FrameMS: 16777217, GlobalElapsedMS: 1000}, {2, 1}: {Sequence: 0, FrameMS: 16777217, GlobalElapsedMS: 1000}}
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
			t.Fatal(err)
		}
		before := r.modelFrame
		cached := r.modelSnapshots.entries[ObjectID{1, 1}]
		old := r13Freeze(t, r)
		uploads := make([][]byte, len(old.Uploads))
		for i, u := range old.Uploads {
			uploads[i] = append([]byte(nil), u.Source...)
		}
		bad := R37TestFrozenInput(t, r, assets, times, nil)
		bad.ScalarResults = r34ScalarInputs{}
		if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != before || r.modelSnapshots.entries[ObjectID{1, 1}] != cached {
			t.Fatal("失败候选提前提交", err)
		}
		for id, tm := range times {
			tm.FrameMS = 16777218
			times[id] = tm
		}
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
			t.Fatal(err)
		}
		next := r13Freeze(t, r)
		for i, u := range old.Uploads {
			if !bytes.Equal(u.Source, uploads[i]) {
				t.Fatal("旧flight正文被新样本覆盖")
			}
		}
		r30FinishFrame(r, next)
		r30FinishFrame(r, old)
		fresh := R37TestCompileAsset(t, wire, 225, true, false, false)
		s.Models = []ModelAsset{fresh}
		warm := r29Recover(t, r, s)
		if err := warm.PrepareModelFrame(R37TestFrozenInput(t, warm, map[ObjectID]ModelAsset{{1, 1}: fresh, {2, 1}: fresh}, times, nil)); err != nil {
			t.Fatal("实际同域暖重绑定失败", err)
		}
		p := r13Freeze(t, warm)
		if !reflect.DeepEqual(warm.scene.modelTokens, r.scene.modelTokens) || warm.scene.modelCatalog != r.scene.modelCatalog {
			t.Fatal("暖恢复改变逻辑域/原token")
		}
		for _, u := range p.Uploads {
			if len(u.Source) >= 48 && binary.LittleEndian.Uint32(u.Source[36:]) == 0x40800000 {
				t.Fatal("暖恢复回到旧ratio正文")
			}
		}
		r30FinishFrame(warm, p)
	})
}
