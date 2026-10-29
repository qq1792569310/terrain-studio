package render

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r16Budget() mdx.RibbonBudget {
	return mdx.RibbonBudget{MaxModels: 20000, MaxEmitters: 20000, MaxPointCapacity: 1 << 22, MaxWorkSteps: 1 << 24, MaxRuntimeBytes: 128 << 20, MaxSnapshotBytes: 64 << 20}
}

func r16Compile(t testing.TB, body []byte, format mdx.ClassicFormat) *mdx.RibbonDefinition {
	t.Helper()
	o := mdx.ClassicCompileOptions{Format: format, Target: mdx.ClassicKKWEEditorD3D8}
	q, e := mdx.QuoteRibbonCompile(body, o, 1<<26)
	if e != nil {
		t.Fatal(e)
	}
	d, e := mdx.CompileRibbon(body, o, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	if e != nil {
		t.Fatal(e)
	}
	return d
}

// 源是事前MDL作者值；完整BONE资格与latent消费者分开，不借空GEOS过门。
func r16Source(mixed, pre2 bool, layers int) string {
	base := `Version { FormatVersion 800, } Textures 1 {Bitmap {Image "r16.blp",}} Materials 1 {Material {`
	for i := 0; i < layers; i++ {
		base += `Layer {FilterMode Blend, Unshaded, TwoSided, static TextureID 0, static Alpha 1,}`
	}
	base += `}}`
	n := 0
	if mixed {
		base = strings.Replace(classicFixtureSource(32, layers, 2, true, false), "Geoset {", "Geoset { MinimumExtent {-32,-32,128}, MaximumExtent {32,32,128}, BoundsRadius 64,", 1) + `Bone "Root" {ObjectId 0,GeosetId Multiple,GeosetAnimId None,}`
		n = 1
	}
	base += fmt.Sprintf(`RibbonEmitter "R16" {ObjectId %d,static HeightAbove 12,static HeightBelow 12,static Alpha 0.5,static Color {1,0.5,0.25},LifeSpan 2,EmissionRate 4,Rows 2,Columns 3,static TextureSlot 0,MaterialID 0,Gravity 0,}`, n)
	n++
	if pre2 {
		base += r13EmitterMDL(n, "Unshaded, ModelSpace,", "Blend", 4, 0)
		n++
	}
	base += fmt.Sprintf("PivotPoints %d {", n) + strings.Repeat("{0,0,0},", n) + "}"
	return base
}

func R16TestAsset(t testing.TB, body []byte, format mdx.ClassicFormat, key byte, mixed, pre2 bool) ModelAsset {
	t.Helper()
	a := ModelAsset{Key: AssetKey{key}, SourceKey: LogicalSourceKey{key, 1}, RuntimeSourceKey: LogicalSourceKey{key, 2}, Ribbon: r16Compile(t, body, format)}
	o := mdx.ClassicCompileOptions{Format: format, Target: mdx.ClassicKKWEEditorD3D8}
	var e error
	if mixed {
		a.Definition, e = mdx.CompileClassic(body, o)
		if e != nil {
			t.Fatal(e)
		}
		for _, q := range a.Definition.TextureRequirements() {
			a.Textures = append(a.Textures, ModelTextureBinding{TextureID: q.TextureID, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2})
		}
	}
	if pre2 {
		a.PRE2, e = mdx.CompilePRE2(body, o)
		if e != nil {
			t.Fatal(e)
		}
		for _, p := range a.PRE2.PRE2Emitters() {
			a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{p.SourceOrdinal, ModelTextureBinding{TextureID: uint32(p.TextureID), Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2}})
		}
	}
	for _, q := range a.Ribbon.TextureRequirements() {
		a.RibbonTextures = append(a.RibbonTextures, RibbonTextureBinding{q.SourceOrdinal, q.SourceLayer, q.ReplaceableID, ModelTextureBinding{TextureID: uint32(q.TextureID), Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2 | (q.RawSamplerFlags&3)<<2}})
	}
	return a
}

type R16TestRuntime struct {
	Doc                    string
	Assets                 map[uint64]ModelAsset
	States                 map[uint64]*mdx.RibbonModelState
	Publications           map[uint64]*mdx.ModelPublication
	Objects                map[ObjectID]uint64
	PRE2                   *mdx.PRE2System
	Random                 *kkwerand.Process
	PoseSerial, StepSerial uint64
	NextStamp              mdx.RibbonFrameStamp
}

func (r *R16TestRuntime) ResolveRibbonBinding(id uint64) (AssetKey, LogicalSourceKey, error) {
	a, ok := r.Assets[id]
	if !ok {
		return AssetKey{}, LogicalSourceKey{}, ErrConflict
	}
	return a.Key, a.SourceKey, nil
}
func (r *R16TestRuntime) ResolvePRE2Binding(id uint64) (AssetKey, LogicalSourceKey, error) {
	return r.ResolveRibbonBinding(id)
}
func (r *R16TestRuntime) ResolveModelPublication(id ObjectID, asset AssetKey) (*mdx.ModelPublication, error) {
	n, ok := r.Objects[id]
	if !ok || r.Assets[n].Key != asset {
		return nil, ErrConflict
	}
	return r.Publications[n], nil
}

func R16TestNewRuntime(t testing.TB, doc string, assets []ModelAsset, ids []uint64) *R16TestRuntime {
	t.Helper()
	r := &R16TestRuntime{Doc: doc, Assets: map[uint64]ModelAsset{}, States: map[uint64]*mdx.RibbonModelState{}, Publications: map[uint64]*mdx.ModelPublication{}, Objects: map[ObjectID]uint64{}, PoseSerial: 1, StepSerial: 1}
	var e error
	r.Random, e = kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if e != nil {
		t.Fatal(e)
	}
	for i, a := range assets {
		id := ids[i]
		r.Assets[id] = a
		r.Objects[ObjectID{uint32(i + 1), 1}] = id
		quote, e := mdx.QuoteNewRibbonModel(a.Ribbon)
		if e != nil {
			t.Fatal(e)
		}
		r.checkPeak(t, quote.RuntimePeakUpper, quote.FrozenPeakUpper)
		proto, e := mdx.NewRibbonModel(a.Ribbon, mdx.RibbonModelCreateInput{Key: mdx.RibbonModelKey{ModelInstanceID: id, Generation: 1}, Budget: r16Budget()})
		if e != nil {
			t.Fatal(e)
		}
		quote, e = proto.QuoteNativeClone()
		if e != nil {
			t.Fatal(e)
		}
		r.checkPeak(t, quote.RuntimePeakUpper, quote.FrozenPeakUpper)
		r.States[id], e = proto.CloneNative(mdx.RibbonModelKey{DocID: doc, ModelInstanceID: id, Generation: 1}, 0, r16Budget())
		if e != nil {
			t.Fatal(e)
		}
		if a.PRE2 != nil {
			if r.PRE2 == nil {
				r.PRE2, e = mdx.NewPRE2System(mdx.PRE2SystemOptions{Density: 1, Budget: mdx.PRE2Budget{MaxEmitters: 20000, MaxParticles: 100000, MaxRuntimeBytes: 64 << 20, MaxSnapshotBytes: 64 << 20}})
				if e != nil {
					t.Fatal(e)
				}
			}
			tx, e := r.Random.Begin()
			if e != nil {
				t.Fatal(e)
			}
			pid := mdx.PRE2PrototypeID(id)
			if e = r.PRE2.RegisterPrototype(pid, a.PRE2, tx); e == nil {
				e = r.PRE2.CloneInstance(mdx.PRE2ModelKey{DocID: doc, ModelInstanceID: id, Generation: 1}, pid, tx)
			}
			if e == nil {
				tx.Commit()
			}
			tx.Abort()
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	return r
}

// 台架也按实际旧根并集加完整本事件峰值，不让每模型各领取一整份银行。
func (r *R16TestRuntime) checkPeak(t testing.TB, runtimePeak, frozenPeak uint64) {
	t.Helper()
	var roots []mdx.RibbonBudgetRoot
	for id, state := range r.States {
		roots = append(roots, mdx.RibbonBudgetRoot{Model: state, Publication: r.Publications[id]})
	}
	cost, e := mdx.RibbonRootsOwnedBytes(roots)
	if e != nil {
		t.Fatal(e)
	}
	pre2 := uint64(0)
	if r.PRE2 != nil {
		pre2 = r.PRE2.Cost().RuntimeBytes
	}
	b := r16Budget()
	if cost.ModelBytes+pre2+runtimePeak > b.MaxRuntimeBytes || cost.PublicationBytes+cost.SnapshotBytes+frozenPeak > b.MaxSnapshotBytes {
		t.Fatal("台架旧根并集与候选峰值超联合银行", cost, pre2, runtimePeak, frozenPeak)
	}
}

func (r *R16TestRuntime) Publish(t testing.TB, id uint64, world [16]float32, camera mdx.ClassicCamera, cameraRev uint64, cachedMS, tick uint32) {
	t.Helper()
	r.PoseSerial++
	stamp := mdx.RibbonFrameStamp{DocID: r.Doc, Revision: 1, SimulationRevision: 1, SampleSerial: 1, PosePublishSerial: r.PoseSerial, CameraRevision: cameraRev}
	if r.NextStamp.DocID != "" {
		stamp = r.NextStamp
		stamp.PosePublishSerial = r.PoseSerial
		stamp.CameraRevision = cameraRev
	}
	q, e := r.States[id].QuoteUpdate(1)
	if e != nil {
		t.Fatal(e)
	}
	r.checkPeak(t, q.RuntimePeakUpper, q.FrozenPeakUpper)
	c, e := r.States[id].BeginUpdate(stamp, q, r16Budget())
	if e != nil {
		t.Fatal(e)
	}
	defer c.Abort()
	if e = c.AdvanceAnimation(mdx.ModelAnimationInput{AnimationCurrentMS: &cachedMS}); e != nil {
		t.Fatal(e)
	}
	var candidate *mdx.PRE2System
	if r.PRE2 != nil {
		candidate, e = r.PRE2.BeginStep(mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: r.StepSerial, PosePublishSerial: r.PoseSerial, CameraRevision: stamp.CameraRevision})
		if e != nil {
			t.Fatal(e)
		}
	}
	hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}
	if candidate != nil {
		hooks.PublishPRE2Node = func(n *mdx.ModelNodePublication) error {
			return candidate.PublishModelNode(mdx.PRE2ModelKey{DocID: r.Doc, ModelInstanceID: id, Generation: 1}, n)
		}
	}
	if e = c.Publish(mdx.ModelPoseInput{InstanceWorld: war3World(world), Camera: camera}, hooks); e != nil {
		t.Fatal(e)
	}
	r.States[id], r.Publications[id], e = c.Freeze()
	if e != nil {
		t.Fatal(e)
	}
	if candidate != nil {
		r.PRE2 = candidate
	}
}

func R16TestPublishFor(t testing.TB, rt *R16TestRuntime, r *Renderer, id uint64, world [16]float32, cachedMS, tick uint32) {
	t.Helper()
	s := r.Status()
	rt.NextStamp = mdx.RibbonFrameStamp{DocID: s.DocID, Revision: s.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: s.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, CameraRevision: s.View.Revision}
	rt.Publish(t, id, world, r.view.NativeCamera, s.View.Revision, cachedMS, tick)
}

// 一次全局FX事件在本轮所有model pose之前，绝不按model数重复Step。
func R16TestGlobalStep(t testing.TB, rt *R16TestRuntime) {
	R16TestGlobalStepDelta(t, rt, 0)
}

func R16TestGlobalStepDelta(t testing.TB, rt *R16TestRuntime, seconds float32) {
	t.Helper()
	if rt.PRE2 == nil {
		return
	}
	rt.StepSerial++
	s := rt.NextStamp
	if s.DocID == "" {
		s = mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: 1, SimulationRevision: 1, SampleSerial: 1, CameraRevision: 1}
	}
	p, e := rt.PRE2.BeginStep(mdx.PRE2ClockStamp{DocID: s.DocID, Revision: s.Revision, TerrainOrder: s.TerrainOrder, SimulationRevision: s.SimulationRevision, SampleSerial: s.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: rt.PoseSerial, CameraRevision: s.CameraRevision})
	if e != nil {
		t.Fatal(e)
	}
	if e = p.Step(seconds); e != nil {
		t.Fatal(e)
	}
	rt.PRE2 = p
}

// 只换共同头，不推进pose、tick或CRT，允许真实GPU等待重试复用同一逻辑视觉。
func (rt *R16TestRuntime) Input(t testing.TB, r *Renderer) ModelFrameInput {
	t.Helper()
	s := r.Status()
	stamp := mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: s.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: s.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.PoseSerial, CameraRevision: s.View.Revision}
	var models []*mdx.RibbonModelState
	ids := make([]uint64, 0, len(rt.States))
	for id := range rt.States {
		ids = append(ids, id)
	}
	sortUint64(ids)
	for _, id := range ids {
		q, e := rt.States[id].QuoteUpdate(0)
		if e != nil {
			t.Fatal(e)
		}
		rt.checkPeak(t, q.RuntimePeakUpper, q.FrozenPeakUpper)
		c, e := rt.States[id].BeginUpdate(stamp, q, r16Budget())
		if e != nil {
			t.Fatal(e)
		}
		state, p, e := c.Freeze()
		if e != nil {
			t.Fatal(e)
		}
		rt.States[id], rt.Publications[id] = state, p
		models = append(models, state)
	}
	q, e := mdx.QuoteRibbonSnapshot(mdx.RibbonSnapshotInput{Stamp: stamp}, models)
	if e != nil {
		t.Fatal(e)
	}
	rt.checkPeak(t, q.RuntimePeakUpper, q.FrozenPeakUpper)
	snapshot, e := mdx.SnapshotRibbon(mdx.RibbonSnapshotInput{Stamp: stamp}, models, q, r16Budget())
	if e != nil {
		t.Fatal(e)
	}
	in := ModelFrameInput{DocID: rt.Doc, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, PosePublishSerial: stamp.PosePublishSerial, Times: classicTestTime{}, Ribbon: snapshot, RibbonBindings: rt, ModelPublications: rt, RibbonObjectInstances: map[ObjectID]uint64{}, RibbonDrawModels: []RibbonModelIdentity{}}
	for _, oid := range r.scene.order {
		o := r.scene.objects[oid]
		if o.object.ShadowOnly {
			continue
		}
		id, ok := rt.Objects[oid]
		if !ok {
			continue
		}
		in.RibbonObjectInstances[oid] = id
		in.RibbonDrawModels = append(in.RibbonDrawModels, RibbonModelIdentity{id, uint64(oid.Generation)})
	}
	if rt.PRE2 != nil {
		ps := mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
		rt.PRE2, e = rt.PRE2.BeginStep(ps)
		if e != nil {
			t.Fatal(e)
		}
		in.PRE2, e = rt.PRE2.Snapshot(mdx.PRE2SnapshotInput{Stamp: ps})
		if e != nil {
			t.Fatal(e)
		}
		in.PRE2Bindings = rt
		in.PRE2ObjectInstances = map[ObjectID]uint64{}
		in.PRE2DrawModels = []PRE2ModelIdentity{}
		for oid, id := range in.RibbonObjectInstances {
			if rt.Assets[id].PRE2 != nil {
				in.PRE2ObjectInstances[oid] = id
				in.PRE2DrawModels = append(in.PRE2DrawModels, PRE2ModelIdentity{id, uint64(oid.Generation)})
			}
		}
	}
	return in
}

func sortUint64(v []uint64) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

func r16Fixture(t testing.TB, mixed, pre2 bool) (InitialScene, *R16TestRuntime) {
	t.Helper()
	s := testScene(9)
	a := R16TestAsset(t, []byte(r16Source(mixed, pre2, 2)), mdx.ClassicTextMDL, 160, mixed, pre2)
	s.Models = []ModelAsset{a}
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	rt := R16TestNewRuntime(t, s.DocID, []ModelAsset{a}, []uint64{101})
	w := identity()
	w[12] = -96
	rt.Publish(t, 101, w, classicFixtureCamera(), 1, 1000, 3000)
	w[12] = -32
	rt.Publish(t, 101, w, classicFixtureCamera(), 1, 1500, 3500)
	w[12] = 32
	rt.Publish(t, 101, w, classicFixtureCamera(), 1, 2000, 4000)
	s.Objects[0].World = w
	return s, rt
}

func TestR16RibbonPureMixedSourcesAndStaticLayerBindings(t *testing.T) {
	for _, tc := range []struct{ mesh, pre2 bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			s, rt := r16Fixture(t, tc.mesh, tc.pre2)
			r, f := r13Open(t, s)
			if e := r.PrepareModelFrame(rt.Input(t, r)); e != nil {
				t.Fatal(e)
			}
			p := r13Freeze(t, r)
			if r.Status().Ribbon.Collected != 1 || r.Status().Ribbon.LayerRuns != 2 {
				t.Fatal("纯/混合RIBB消费者未闭", r.Status().Ribbon)
			}
			if tc.mesh && len(r.modelFrame.geos) == 0 {
				t.Fatal("混合GEOS丢失")
			}
			if !tc.mesh && len(r.scene.models[s.Models[0].Key].data.Geosets) != 0 {
				t.Fatal("伪造GEOS")
			}
			if tc.pre2 && r.Status().PRE2.Collected != 1 {
				t.Fatal("共同PRE2丢失")
			}
			if len(f.geometry) == 0 {
				t.Fatal("未走真实资源owner")
			}
			completeTestFrame(r, p)
			presentTestFrame(r, p)
			p.Lease.Release()
			bad := s.Models[0]
			bad.RibbonTextures = append([]RibbonTextureBinding(nil), bad.RibbonTextures...)
			bad.RibbonTextures[0].Binding.TextureID++
			if _, e := ownClassicSource(bad, r.scene.models[bad.Key], r.scene.textures); e == nil {
				t.Fatal("源TextureID强门丢失")
			}
			missing := s.Models[0]
			missing.Key = AssetKey{161}
			missing.SourceKey = LogicalSourceKey{161, 1}
			missing.Ribbon, missing.RibbonTextures = nil, nil
			if e := validateRibbonSamplers([]ModelAsset{s.Models[0], missing}, s.Textures); e == nil {
				t.Fatal("同runtime源丢失RIBB定义仍被接受")
			}
		})
	}
}

func TestR16RibbonFrameBundleIdentityAndAtomicity(t *testing.T) {
	s, rt := r16Fixture(t, true, false)
	r, _ := r13Open(t, s)
	in := rt.Input(t, r)
	if e := r.PrepareModelFrame(in); e != nil {
		t.Fatal(e)
	}
	old := r.modelFrame
	stats := r.Status().Ribbon
	for _, change := range []func(*ModelFrameInput){func(x *ModelFrameInput) { x.DocID = "wrong" }, func(x *ModelFrameInput) { x.RibbonDrawModels = nil }, func(x *ModelFrameInput) { x.RibbonObjectInstances = map[ObjectID]uint64{{1, 1}: 999} }, func(x *ModelFrameInput) { x.ModelPublications = nil }} {
		bad := rt.Input(t, r)
		change(&bad)
		if e := r.PrepareModelFrame(bad); e == nil {
			t.Fatal("错bundle被接纳")
		}
		if r.modelFrame != old || r.Status().Ribbon != stats {
			t.Fatal("失败半发布")
		}
	}
	before := r.modelFrame.geos[0]
	in = rt.Input(t, r)
	if e := r.PrepareModelFrame(in); e != nil {
		t.Fatal(e)
	}
	if r.modelFrame.geos[0] != before || r.Status().Models.ReusedSnapshots != 1 {
		t.Fatal("仅header变化无条件重建GEOS")
	}
	view := r.view
	view.Revision++
	if e := r.SetView(view); e != nil {
		t.Fatal(e)
	}
	in = rt.Input(t, r)
	if e := r.PrepareModelFrame(in); e != nil {
		t.Fatal("相机无依赖的相同World不应伪补pose", e)
	}
	obj := s.Objects[0]
	moved := obj
	moved.World[12] += 64
	if e := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Updated: []ObjectUpdate{{Before: obj, After: moved, ChangeMask: ObjectChangePosition}}}); e != nil {
		t.Fatal(e)
	}
	in = rt.Input(t, r)
	if e := r.PrepareModelFrame(in); !errors.Is(e, ErrTerrainScopePending) {
		t.Fatal("新World仅header冒新pose", e)
	}
}
