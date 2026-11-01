package render

import (
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r13EmitterMDL(id int, flags, mode string, scale float32, replace uint32) string {
	return fmt.Sprintf(`ParticleEmitter2 "R13-%d" {
 ObjectId %d, %s %s, Head,
 static Speed 0, static Variation 0, static Latitude 0, static Gravity 0,
 LifeSpan 10, static EmissionRate 16, static Width 0, static Length 0,
 Rows 1, Columns 1, TailLength 2, Time 0.5,
 SegmentColor {Color {1,1,1},Color {1,1,1},Color {1,1,1},}
 Alpha {255,255,255}, ParticleScaling {%g,%g,%g},
 LifeSpanUVAnim {0,0,1},DecayUVAnim {0,0,1},TailUVAnim {0,0,1},TailDecayUVAnim {0,0,1},
 TextureID 0, PriorityPlane %d, ReplaceableId %d,
}
`, id, id, flags, mode, scale, scale, scale, id, replace)
}

func r13Asset(t testing.TB, mixed bool) ModelAsset {
	t.Helper()
	source := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r13.blp",}}`
	emitterNode := 0
	pivots := "PivotPoints 1 {{0,0,0},}"
	if mixed {
		source = classicFixtureSource(48, 1, 0, false, false)
		// PRE2保留HANIM；GEOS的MATS槽0必须指向真实BONE，发射器另占独立节点。
		source += `Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }`
		emitterNode = 1
		pivots = "PivotPoints 2 {{0,0,0},{0,0,0},}"
	}
	source += r13EmitterMDL(emitterNode, "Unshaded, ModelSpace,", "Blend", 48, 0) + pivots
	d, err := mdx.CompilePRE2([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	a := ModelAsset{Key: AssetKey{113}, SourceKey: LogicalSourceKey{114}, RuntimeSourceKey: LogicalSourceKey{118}, PRE2: d, PRE2Textures: []PRE2TextureBinding{{SourceOrdinal: 0, Binding: ModelTextureBinding{TextureID: 0, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{115}, NativeSamplerFlags: 2}}}}
	if mixed {
		a.Definition, err = mdx.CompileClassic([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		a.Textures = []ModelTextureBinding{{TextureID: 0, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2}}
	}
	return a
}

type R13TestBinding struct {
	Asset  AssetKey
	Source LogicalSourceKey
}
type R13TestRuntime struct {
	System                        *mdx.PRE2System
	Bindings                      map[uint64]R13TestBinding
	Keys                          map[uint64]mdx.PRE2ModelKey
	EmitterCounts                 map[uint64]uint32
	Process                       *kkwerand.Process
	StepSerial, PosePublishSerial uint64
	// 只由Add登记：R37起PRE2发布须带资产节点域，R41起另带显隐域，renderer按资产核发射器域（pre2_frame.go）；
	// 产品经effect_frame.go按资产填写。R13真实shore源R37起是Game节点域，经Add后按资产发布。
	// R13TestRuntimeFor建的实例仍发零值域：Legacy资产与旧发布逐字节相同，R37负例靠它核Game资产拒收Legacy发布。
	Domains map[uint64]R13TestDomains
}

type R13TestDomains struct {
	Node       mdx.ClassicNodeDomain
	Visibility mdx.PRE2VisibilityDomain
}

func (r *R13TestRuntime) ResolvePRE2Binding(id uint64) (AssetKey, LogicalSourceKey, error) {
	b, ok := r.Bindings[id]
	if !ok {
		return AssetKey{}, LogicalSourceKey{}, fmt.Errorf("R13不存在绑定%d", id)
	}
	return b.Asset, b.Source, nil
}

// 仅测试构造器，经过同一公开纯核；固定seed不进入产品API，数学金值另由原窗有理推导。
func R13TestRuntimeFor(t testing.TB, doc string, assets []ModelAsset, ids []uint64) *R13TestRuntime {
	t.Helper()
	p, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	s, err := mdx.NewPRE2System(mdx.PRE2SystemOptions{Density: 1, Budget: mdx.PRE2Budget{MaxEmitters: 10000, MaxParticles: 100000, MaxRuntimeBytes: 64 << 20, MaxSnapshotBytes: 64 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	r := &R13TestRuntime{System: s, Bindings: make(map[uint64]R13TestBinding), Keys: make(map[uint64]mdx.PRE2ModelKey), EmitterCounts: make(map[uint64]uint32), Process: p, Domains: make(map[uint64]R13TestDomains)}
	if len(assets) != len(ids) {
		t.Fatal("R13源/实例数量")
	}
	tx, err := p.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	prototypes := make(map[LogicalSourceKey]mdx.PRE2PrototypeID)
	for i, a := range assets {
		prototype, known := prototypes[a.RuntimeSourceKey]
		if !known {
			prototype = mdx.PRE2PrototypeID(i + 1)
			if err = s.RegisterPrototype(prototype, a.PRE2, tx); err != nil {
				t.Fatal(err)
			}
			prototypes[a.RuntimeSourceKey] = prototype
		}
		key := mdx.PRE2ModelKey{DocID: doc, ModelInstanceID: ids[i], Generation: 1}
		if err = s.CloneInstance(key, prototype, tx); err != nil {
			t.Fatal(err)
		}
		r.Bindings[ids[i]] = R13TestBinding{a.Key, a.SourceKey}
		r.Keys[ids[i]] = key
		r.EmitterCounts[ids[i]] = a.PRE2.Info().EmitterCount
	}
	tx.Commit()
	return r
}
func (r *R13TestRuntime) Publish(t testing.TB, id uint64, world [16]float32, seconds float32, global uint32) {
	r.PublishAt(t, id, world, seconds, mdx.ClassicTime{Sequence: -1, GlobalElapsedMS: global})
}
func (r *R13TestRuntime) PublishAt(t testing.TB, id uint64, world [16]float32, seconds float32, time mdx.ClassicTime) {
	t.Helper()
	key := r.Keys[id]
	deltas := []mdx.PRE2EmitterDelta{}
	// 测试目录允许同源多发射器；getter保持源ordinal，与node发布序由A内部排。
	for ordinal := uint32(0); ordinal < r.EmitterCounts[id]; ordinal++ {
		deltas = append(deltas, mdx.PRE2EmitterDelta{SourceOrdinal: ordinal, Seconds: seconds})
	}
	d := r.Domains[id]
	if err := r.System.PublishParams(key, mdx.PRE2PublishInput{Time: time, ModelWorld: war3World(world), Camera: classicFixtureCamera(), Deltas: deltas, NodeDomain: d.Node, VisibilityDomain: d.Visibility}); err != nil {
		t.Fatal(err)
	}
	r.PosePublishSerial++
}
func (r *R13TestRuntime) Step(t testing.TB, seconds float32) {
	t.Helper()
	if err := r.System.Step(seconds); err != nil {
		t.Fatal(err)
	}
	r.StepSerial++
}
func (r *R13TestRuntime) Add(t testing.TB, doc string, asset ModelAsset, id uint64, prototype mdx.PRE2PrototypeID) {
	t.Helper()
	tx, err := r.Process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	if err = r.System.RegisterPrototype(prototype, asset.PRE2, tx); err != nil {
		t.Fatal(err)
	}
	key := mdx.PRE2ModelKey{DocID: doc, ModelInstanceID: id, Generation: 1}
	if err = r.System.CloneInstance(key, prototype, tx); err != nil {
		t.Fatal(err)
	}
	tx.Commit()
	r.Bindings[id] = R13TestBinding{asset.Key, asset.SourceKey}
	r.Keys[id] = key
	r.EmitterCounts[id] = asset.PRE2.Info().EmitterCount
	r.Domains[id] = R13TestDomains{asset.NodeDomain, asset.VisibilityDomain}
}
func (r *R13TestRuntime) Input(t testing.TB, renderer *Renderer) ModelFrameInput {
	t.Helper()
	st := renderer.Status()
	serial := renderer.lastSampleSerial + 1
	stamp := mdx.PRE2ClockStamp{DocID: st.DocID, Revision: st.AppliedRevision, TerrainOrder: renderer.scene.terrainBoundary.order, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: serial, StepSerial: r.StepSerial, PosePublishSerial: r.PosePublishSerial, CameraRevision: st.View.Revision}
	s, err := r.System.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	r.System = s
	snapshot, err := s.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
	if err != nil {
		t.Fatal(err)
	}
	return ModelFrameInput{DocID: st.DocID, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: serial, Times: classicTestTime{}, PRE2: snapshot, PRE2Bindings: r, PRE2ObjectInstances: map[ObjectID]uint64{{Slot: 1, Generation: 1}: 101}, PRE2DrawModels: []PRE2ModelIdentity{{101, 1}}}
}
func r13Fixture(t testing.TB, mixed bool) (InitialScene, *R13TestRuntime) {
	t.Helper()
	s := testScene(9)
	a := r13Asset(t, mixed)
	s.Models = []ModelAsset{a}
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	r := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
	r.Publish(t, 101, identity(), .25, 0)
	return s, r
}
func r13Open(t testing.TB, s InitialScene) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 131)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(s); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	return r, f
}

func R13TestPRE2Hash(r *Renderer) AssetKey {
	if r.modelFrame == nil || r.modelFrame.pre2 == nil {
		return AssetKey{}
	}
	return r.modelFrame.pre2.hash
}
