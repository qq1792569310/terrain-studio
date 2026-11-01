package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R42VisibilitySource struct {
	ID                   string
	SourceBase64         []byte
	Format               mdx.ClassicFormat
	Bytes                int
	HasGeometry, HasPRE2 bool
}
type R42VisibilityObject struct {
	ID, Raw                string
	Slot                   uint32
	ModelInstanceID        uint64
	Generation             uint64
	NodeDomain             mdx.ClassicNodeDomain
	RibbonVisibilityDomain mdx.RIBBVisibilityDomain
	World                  [16]float32
	Poses                  []R42VisibilityPose
	Expected               r42RingExpected
}
type R42VisibilityPose struct {
	TickMS           uint32
	IncrementMS      int32
	World, WorldWar3 [16]float32
}
type r42RingExpected struct {
	Visible                                           bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags uint32
	WORD                                              []uint16
	Vertices                                          []mdx.RibbonVertex
}
type R42VisibilityRow struct {
	ID    string
	Words [6]uint32
}
type R42VisibilityControl struct {
	ID           string
	ControlPixel [2]int
	ExpectedRGBA [4]byte
	PatchPixels  [][2]int
	Tolerance    int
}
type R42VisibilityGPUOracle struct {
	SchemaVersion int
	Policy        string
	Sources       map[string]R42VisibilitySource
	Objects       []R42VisibilityObject
	Textures      []struct {
		Path               string
		Width, Height      int
		Pixels             [4]byte
		NativeSamplerFlags uint32
	}
	View struct {
		View, Projection       [16]float32
		Eye, Target, Direction [3]float32
		Clear                  [4]float32
	}
	Time          mdx.ClassicTime
	Width, Height int
	Expected      struct {
		FullRows                                                                                         []R42VisibilityRow
		QueuePrefix, QueueSorted                                                                         []string
		Q20, Q24, Vertices, Indices, RibbonRuns, GroundRuns, TotalRuns, ModelStorageBytes, ControlPoints int
		WORD                                                                                             []uint16
		PushWords                                                                                        [8]uint32
		NondegenerateTriangles, DegenerateTriangles                                                      int
	}
	Controls []R42VisibilityControl
}
type r42VisibilityCase struct {
	ID                   string
	SourceBase64         []byte
	Format               mdx.ClassicFormat
	HasGeometry, HasPRE2 bool
	Time                 mdx.ClassicTime
	Steps                []struct {
		TickMS                       uint32
		IncrementMS, FrameMS         int32
		World, WorldWar3             [16]float32
		ExpectedGame, ExpectedLegacy r42RingExpected
	}
}
type r42VisibilityCPUOracle struct {
	SchemaVersion int
	ConsumerCases []r42VisibilityCase
	Cases         []struct {
		ID           string
		SourceBase64 []byte
		Format       mdx.ClassicFormat
		Steps        []struct{ Time mdx.ClassicTime }
		ExpectedGame []struct {
			Visible    bool
			ValueClass string
		}
	}
}

func r42ReadCPUOracle(t testing.TB) r42VisibilityCPUOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R42_CPU_ORACLE_PATH")
	if path == "" {
		path = filepath.Join("..", "..", "tmp", "r42-game-ribb-visibility-20261029", "a", "cpu-expected-r0.json")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R42缺A事前独立CPU期望", err)
	}
	var out r42VisibilityCPUOracle
	if err = json.Unmarshal(body, &out); err != nil || out.SchemaVersion != 1 || len(out.ConsumerCases) != 14 {
		t.Fatal("R42独立CPU目录无效", err)
	}
	return out
}
func r42Source(c r42VisibilityCase) R42VisibilitySource {
	return R42VisibilitySource{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: len(c.SourceBase64), HasGeometry: c.HasGeometry, HasPRE2: c.HasPRE2}
}

// 两种真实公开编译和独立执行域分开；GPU的Node0/RV1不借节点域选择KRVS。
func R42TestCompileAsset(t testing.TB, source R42VisibilitySource, domain mdx.RIBBVisibilityDomain, key byte, formal bool) ModelAsset {
	t.Helper()
	if source.Bytes != 0 && source.Bytes != len(source.SourceBase64) {
		t.Fatal("R42冻结raw长度不同", source.ID)
	}
	options := mdx.ClassicCompileOptions{Format: source.Format, Target: mdx.ClassicKKWEEditorD3D8}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: LogicalSourceKey{key, 1}, RuntimeSourceKey: LogicalSourceKey{key, 2}, RibbonVisibilityDomain: domain}
	var err error
	if domain == mdx.RIBBVisibilityGame {
		q, e := mdx.QuoteRibbonCompile(source.SourceBase64, options, 1<<26)
		if e != nil {
			t.Fatal(e)
		}
		a.Ribbon, err = mdx.CompileRibbonGame(source.SourceBase64, options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	} else {
		a.Ribbon = r16Compile(t, source.SourceBase64, source.Format)
	}
	if err != nil || a.Ribbon == nil || a.Ribbon.Info().EmitterCount != 1 {
		t.Fatal("R42真实RIBB编译失败", source.ID, err)
	}
	if source.HasGeometry {
		if formal {
			a.Definition, err = mdx.CompileClassicGameNodeArithmetic(source.SourceBase64, options)
			a.NodeDomain = mdx.ClassicNodeGameArithmetic
			a.SourceKey = GameClassicNodeSourceKey(GameClassicScalarSourceKey(GameClassicMaterialSourceKey(a.SourceKey)))
		} else {
			a.Definition, err = mdx.CompileClassic(source.SourceBase64, options)
		}
		if err != nil {
			t.Fatal("R42合法GEOS未达真实公开compile", err)
		}
		if a.Definition.Info().NodeDomain != a.NodeDomain {
			t.Fatal("R42实际Info节点域不同")
		}
		for _, q := range a.Definition.TextureRequirements() {
			a.Textures = append(a.Textures, r42TextureBinding(q.TextureID, q.Source.Flags))
		}
	} else {
		if _, e := mdx.CompileClassic(source.SourceBase64, options); !errors.Is(e, mdx.ErrNoGeometry) {
			t.Fatal("R42纯FX被伪造成GEOS", e)
		}
		if formal {
			a.NodeDomain = mdx.ClassicNodeGameArithmetic
			a.SourceKey = GameClassicNodeSourceKey(a.SourceKey)
		}
	}
	if source.HasPRE2 {
		if formal {
			a.PRE2, err = mdx.CompilePRE2Game(source.SourceBase64, options)
			a.VisibilityDomain = mdx.PRE2VisibilityGame
			a.SourceKey = GamePRE2VisibilitySourceKey(a.SourceKey)
		} else {
			a.PRE2, err = mdx.CompilePRE2(source.SourceBase64, options)
		}
		if err != nil {
			t.Fatal("R42真实PRE2编译失败", err)
		}
		flags := map[uint32]uint32{}
		for _, q := range a.PRE2.PRE2TextureRequirements() {
			flags[q.TextureID] = q.RawSamplerFlags
		}
		for _, q := range a.PRE2.PRE2Emitters() {
			a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: q.SourceOrdinal, Binding: r42TextureBinding(uint32(q.TextureID), flags[uint32(q.TextureID)])})
		}
	}
	for _, q := range a.Ribbon.TextureRequirements() {
		a.RibbonTextures = append(a.RibbonTextures, RibbonTextureBinding{SourceOrdinal: q.SourceOrdinal, LayerOrdinal: q.SourceLayer, ReplaceableID: q.ReplaceableID, Binding: r42TextureBinding(uint32(q.TextureID), q.RawSamplerFlags)})
	}
	if domain == mdx.RIBBVisibilityGame {
		a.SourceKey = GameRIBBVisibilitySourceKey(a.SourceKey)
	}
	if formal {
		// R46起Game节点域要求同源共同姿态；按validateModelSamplers的取法以RIBB为准。
		a.NodePose = a.Ribbon.NodePoseDefinition()
	}
	return a
}
func r42TextureBinding(id, raw uint32) ModelTextureBinding {
	return ModelTextureBinding{TextureID: id, Texture: AssetKey{200}, SourceKey: LogicalSourceKey{200}, NativeSamplerFlags: 2 | (raw&3)<<2}
}
func R42TestTexture() TextureAsset { return R41TestTexture() }

type R42VisibilityRuntime struct {
	*R16TestRuntime
	Order          []uint64
	Worlds         map[uint64][16]float32
	Labels         map[uint64]string
	PrototypeCount int
	prototypes     map[LogicalSourceKey]*mdx.RibbonModelState
}

// 每个物理runtime只建一个Ribbon/PRE2原型，逻辑view各自Clone并保独立绑定。
func R42TestNewRuntime(t testing.TB, doc string, assets []ModelAsset, objects []R42VisibilityObject) *R42VisibilityRuntime {
	t.Helper()
	if len(assets) == 0 || len(assets) != len(objects) {
		t.Fatal("R42源/实例目录不同")
	}
	base := &R16TestRuntime{Doc: doc, Assets: map[uint64]ModelAsset{}, States: map[uint64]*mdx.RibbonModelState{}, Publications: map[uint64]*mdx.ModelPublication{}, Objects: map[ObjectID]uint64{}, PoseSerial: 1, StepSerial: 1}
	rt := &R42VisibilityRuntime{R16TestRuntime: base, Worlds: map[uint64][16]float32{}, Labels: map[uint64]string{}}
	var err error
	rt.Random, err = kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	ribbonPrototypes := map[LogicalSourceKey]*mdx.RibbonModelState{}
	pre2Prototypes := map[LogicalSourceKey]mdx.PRE2PrototypeID{}
	for i, o := range objects {
		a := assets[i]
		if o.Slot == 0 || o.ModelInstanceID == 0 || rt.Assets[o.ModelInstanceID].Ribbon != nil {
			t.Fatal("R42冷目录重复或空")
		}
		rt.Assets[o.ModelInstanceID] = a
		rt.Objects[ObjectID{o.Slot, 1}] = o.ModelInstanceID
		rt.Order = append(rt.Order, o.ModelInstanceID)
		rt.Worlds[o.ModelInstanceID] = o.World
		rt.Labels[o.ModelInstanceID] = o.ID
		proto := ribbonPrototypes[a.RuntimeSourceKey]
		if proto == nil {
			proto, err = mdx.NewRibbonModel(a.Ribbon, mdx.RibbonModelCreateInput{Key: mdx.RibbonModelKey{ModelInstanceID: o.ModelInstanceID, Generation: 1}, Budget: r16Budget()})
			if err != nil {
				t.Fatal(err)
			}
			ribbonPrototypes[a.RuntimeSourceKey] = proto
		}
		rt.States[o.ModelInstanceID], err = proto.CloneNative(mdx.RibbonModelKey{DocID: doc, ModelInstanceID: o.ModelInstanceID, Generation: 1}, 0, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		if a.PRE2 == nil {
			continue
		}
		if rt.PRE2 == nil {
			rt.PRE2, err = mdx.NewPRE2System(mdx.PRE2SystemOptions{Density: 1, Budget: mdx.PRE2Budget{MaxEmitters: 20000, MaxParticles: 100000, MaxRuntimeBytes: 64 << 20, MaxSnapshotBytes: 64 << 20}})
			if err != nil {
				t.Fatal(err)
			}
		}
		tx, e := rt.Random.Begin()
		if e != nil {
			t.Fatal(e)
		}
		pid, ok := pre2Prototypes[a.RuntimeSourceKey]
		if !ok {
			pid = mdx.PRE2PrototypeID(o.ModelInstanceID)
			if e = rt.PRE2.RegisterPrototype(pid, a.PRE2, tx); e != nil {
				tx.Abort()
				t.Fatal(e)
			}
			pre2Prototypes[a.RuntimeSourceKey] = pid
		}
		e = rt.PRE2.CloneInstance(mdx.PRE2ModelKey{DocID: doc, ModelInstanceID: o.ModelInstanceID, Generation: 1}, pid, tx)
		if e == nil {
			tx.Commit()
		}
		tx.Abort()
		if e != nil {
			t.Fatal(e)
		}
	}
	rt.PrototypeCount = len(ribbonPrototypes)
	rt.prototypes = ribbonPrototypes
	return rt
}

func (rt *R42VisibilityRuntime) checkPeak(t testing.TB, runtimePeak, frozenPeak uint64) {
	t.Helper()
	var roots []mdx.RibbonBudgetRoot
	for _, state := range rt.prototypes {
		roots = append(roots, mdx.RibbonBudgetRoot{Model: state})
	}
	for id, state := range rt.States {
		roots = append(roots, mdx.RibbonBudgetRoot{Model: state, Publication: rt.Publications[id]})
	}
	owned, e := mdx.RibbonRootsOwnedBytes(roots)
	if e != nil {
		t.Fatal(e)
	}
	pre2 := uint64(0)
	if rt.PRE2 != nil {
		pre2 = rt.PRE2.Cost().RuntimeBytes
	}
	b := r16Budget()
	if owned.ModelBytes+pre2+runtimePeak > b.MaxRuntimeBytes || owned.PublicationBytes+owned.SnapshotBytes+frozenPeak > b.MaxSnapshotBytes {
		t.Fatal("R42原型/旧根并集与本事件峰值超联合银行", owned, pre2)
	}
}

func R42TestPublish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool) {
	t.Helper()
	for _, id := range rt.Order {
		rt.PoseSerial++
		st := r.Status()
		stamp := mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: st.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.PoseSerial, CameraRevision: st.View.Revision}
		a := rt.Assets[id]
		q, e := rt.States[id].QuoteUpdate(1)
		if e != nil {
			t.Fatal(e)
		}
		rt.checkPeak(t, q.RuntimePeakUpper, q.FrozenPeakUpper)
		c, e := rt.States[id].BeginUpdate(stamp, q, r16Budget())
		if e != nil {
			t.Fatal(e)
		}
		speed, paused := float32(0), false
		play := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
		if reset || rt.Publications[id] == nil {
			play.Sequence = &tm.Sequence
			play.FrameMS = &tm.FrameMS
			play.GlobalElapsedMS = &tm.GlobalElapsedMS
		}
		if e = c.SetPlayback(play); e != nil {
			c.Abort()
			t.Fatal(e)
		}
		if e = c.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); e != nil {
			c.Abort()
			t.Fatal(e)
		}
		hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}
		var particles *mdx.PRE2System
		if rt.PRE2 != nil {
			ps := mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
			particles, e = rt.PRE2.BeginStep(ps)
			if e != nil {
				c.Abort()
				t.Fatal(e)
			}
			if a.PRE2 != nil {
				hooks.PublishPRE2Node = func(n *mdx.ModelNodePublication) error {
					return particles.PublishModelNode(mdx.PRE2ModelKey{DocID: rt.Doc, ModelInstanceID: id, Generation: 1}, n)
				}
			}
		}
		e = c.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, RibbonVisibilityDomain: a.RibbonVisibilityDomain, InstanceWorld: war3World(rt.Worlds[id]), Camera: r.view.NativeCamera}, hooks)
		if e != nil {
			c.Abort()
			t.Fatal("R42真实三域Publish失败", e)
		}
		state, pub, e := c.Freeze()
		if e != nil {
			t.Fatal(e)
		}
		rt.States[id], rt.Publications[id] = state, pub
		if particles != nil {
			rt.PRE2 = particles
		}
	}
}

// 原完整FX事件重封保Step/Pose/Camera；Game标量只走真实public Prepare，Legacy只给Time。
func R42TestInput(t testing.TB, rt *R42VisibilityRuntime, r *Renderer) ModelFrameInput {
	t.Helper()
	in := rt.R16TestRuntime.Input(t, r)
	if rt.PRE2 != nil {
		st := in.PRE2.Info()
		var e error
		in.PRE2, e = rt.PRE2.SnapshotForRender(mdx.PRE2SnapshotInput{Stamp: mdx.PRE2ClockStamp{DocID: st.DocID, Revision: st.Revision, TerrainOrder: st.TerrainOrder, SimulationRevision: st.SimulationRevision, SampleSerial: st.SampleSerial, StepSerial: st.StepSerial, PosePublishSerial: st.PosePublishSerial, CameraRevision: st.CameraRevision}})
		if e != nil {
			t.Fatal(e)
		}
	}
	bindings := r34ScalarInputs{}
	for oid, id := range rt.Objects {
		a := rt.Assets[id]
		pub := rt.Publications[id]
		if pub == nil {
			continue
		}
		in.GlobalElapsedMS = pub.Info().PreviewGlobalElapsedMS
		if a.Definition == nil {
			continue
		}
		tm := pub.ClassicInput(255).Time
		b := r34ScalarBinding{asset: a.Key, source: a.SourceKey, time: tm}
		if a.Definition.Info().ScalarDomain == mdx.ClassicScalarGame {
			_, result := r34ScalarPrepare(t, a.Definition, nil, tm, 255, false, pub)
			b = r34ScalarBindingFor(a, result)
		}
		bindings[oid] = b
	}
	in.Times, in.ScalarResults = bindings, bindings
	return in
}

type R42VisibilityDrawFact struct {
	ID                              string
	Model                           uint64
	Domain                          mdx.RIBBVisibilityDomain
	Source                          LogicalSourceKey
	Emitter                         mdx.RibbonEmitterSnapshot
	Vertices                        []rendering.Vertex
	Indices                         []uint32
	Hash                            AssetKey
	Geometry, Image                 rendering.SceneResourceRef
	Runs                            []rendering.SceneDrawRun
	Push                            [][]byte
	TriangleStrip, PrimitiveRestart bool
	UploadedVertices                []rendering.Vertex
	UploadedIndices                 []uint32
}

type r42GeometryUpload struct {
	vertices []rendering.Vertex
	indices  []uint32
}
type r42ResourceObserver struct {
	*r29BindingObserver
	pipelines map[rendering.SceneResourceRef]rendering.SceneGraphicsPipelineDesc
	geometry  map[rendering.SceneResourceRef]r42GeometryUpload
}

func (o *r42ResourceObserver) CreateGraphicsPipeline(d rendering.SceneGraphicsPipelineDesc) (rendering.SceneResourceRef, error) {
	r, e := o.resourceOwner.CreateGraphicsPipeline(d)
	if e == nil {
		o.pipelines[r] = d
	}
	return r, e
}
func (o *r42ResourceObserver) CreateGeometry(name string, v []rendering.Vertex, i []uint32) (rendering.SceneResourceRef, error) {
	r, e := o.resourceOwner.CreateGeometry(name, v, i)
	if e == nil {
		o.geometry[r] = r42GeometryUpload{append([]rendering.Vertex(nil), v...), append([]uint32(nil), i...)}
	}
	return r, e
}

// 只旁录原样转发的创建请求，将真实上传与冻结packet Ref关联。
func R42TestObserve(r *Renderer) {
	if _, ok := r.resources.(*r42ResourceObserver); ok {
		return
	}
	r.resources = &r42ResourceObserver{r29BindingObserver: &r29BindingObserver{resourceOwner: r.resources, bindings: map[rendering.SceneResourceRef]rendering.SceneBindingsDesc{}}, pipelines: map[rendering.SceneResourceRef]rendering.SceneGraphicsPipelineDesc{}, geometry: map[rendering.SceneResourceRef]r42GeometryUpload{}}
}

type R42VisibilityPacketFact struct {
	Identity                                          FrameIdentity
	ModelSampleHash, PRE2SampleHash, RibbonSampleHash AssetKey
	// Prefix按本帧真实Ribbon快照模型目录重组排后完整行，不是原始排序前旁录。
	Prefix                                      []R42VisibilityRow
	Sorted                                      []R42VisibilityRow
	ModelDirectory, OrdinaryInputDirectory      []R42VisibilityInputModel
	Draws                                       []R42VisibilityDrawFact
	Stats                                       RibbonFrameStats
	Queue20, TotalRuns                          int
	ModelStorageBytes                           uint64
	NondegenerateTriangles, DegenerateTriangles int
}

type R42VisibilityInputModel struct {
	ID                         string
	Model, Generation          uint64
	Asset                      AssetKey
	Source                     LogicalSourceKey
	EmitterFirst, EmitterCount uint32
}

func R42TestInspectPacket(r *Renderer, p rendering.SceneFramePacket, rt *R42VisibilityRuntime) (R42VisibilityPacketFact, error) {
	var out R42VisibilityPacketFact
	f := r.modelFrame
	if f == nil || f.ribbon == nil || len(p.Passes) != 1 {
		return out, ErrConflict
	}
	r.mu.Lock()
	progress := r.progress[p.Identity.Token]
	if progress != nil {
		out.Identity = progress.identity
		out.ModelSampleHash = progress.receipt.ModelSampleHash
		out.PRE2SampleHash = progress.receipt.PRE2SampleHash
		out.RibbonSampleHash = progress.receipt.RibbonSampleHash
	}
	r.mu.Unlock()
	if progress == nil || !sameIdentity(out.Identity, p.Identity) || out.Identity.SampleSerial != f.sample || out.ModelSampleHash != f.hash || out.RibbonSampleHash != f.ribbon.hash {
		return out, ErrConflict
	}
	out.Stats = f.ribbon.stats
	out.Queue20 = len(f.q20)
	out.TotalRuns = len(p.Passes[0].Runs)
	page, ok := p.Lease.(*modelPageLease)
	if !ok {
		return out, ErrConflict
	}
	for _, s := range page.page.storage {
		out.ModelStorageBytes += s.bytes
	}
	byLabel := map[string]R42VisibilityRow{}
	for _, q := range f.q24 {
		if q.ribbon == nil {
			continue
		}
		label := rt.Labels[q.ribbon.emitter.ModelInstanceID]
		if label == "" {
			return out, ErrConflict
		}
		row := R42VisibilityRow{label, q.words}
		byLabel[label] = row
		out.Sorted = append(out.Sorted, row)
	}
	for _, objectID := range r.scene.order {
		o := r.scene.objects[objectID]
		if o.object.ShadowOnly {
			continue
		}
		s := r.scene.modelSources[sourceID(o.object)]
		if s == nil || s.asset.Ribbon == nil {
			continue
		}
		id, ok := rt.Objects[objectID]
		if !ok {
			return out, ErrConflict
		}
		m := f.ribbon.models[derivedModelKey{id, uint64(objectID.Generation)}]
		if m == nil || m.source != s {
			return out, ErrConflict
		}
		out.OrdinaryInputDirectory = append(out.OrdinaryInputDirectory, R42VisibilityInputModel{ID: rt.Labels[id], Model: id, Generation: uint64(objectID.Generation), Asset: s.asset.Key, Source: s.asset.SourceKey, EmitterFirst: m.value.EmitterFirst, EmitterCount: m.value.EmitterCount})
	}
	for _, key := range f.ribbon.order {
		id := key.id
		label := rt.Labels[id]
		m := f.ribbon.models[key]
		if m == nil || label == "" {
			return out, ErrConflict
		}
		out.ModelDirectory = append(out.ModelDirectory, R42VisibilityInputModel{ID: label, Model: id, Generation: key.generation, Asset: m.source.asset.Key, Source: m.source.asset.SourceKey, EmitterFirst: m.value.EmitterFirst, EmitterCount: m.value.EmitterCount})
		if row, ok := byLabel[label]; ok {
			out.Prefix = append(out.Prefix, row)
		}
		for _, d := range m.draws {
			v := R42VisibilityDrawFact{ID: label, Model: id, Domain: m.value.RibbonVisibilityDomain, Source: d.source.asset.SourceKey, Emitter: d.emitter, Vertices: append([]rendering.Vertex(nil), d.vertices...), Indices: append([]uint32(nil), d.indices...), Hash: d.hash}
			if len(d.indices) > 0 {
				g, ok := page.page.ribbonGeometry[d.hash]
				if !ok || !g.ref.Valid() {
					return out, ErrConflict
				}
				v.Geometry = g.ref
				for _, run := range p.Passes[0].Runs {
					// R86c：同页strip共用一份几何，按Ref与页内首索引定位本strip的run。
					if run.Geometry == g.ref && run.FirstIndex == g.first {
						if run.IndexCount != uint32(len(d.indices)) || run.PushBytes != 32 || int(run.PushOffset+run.PushBytes) > len(p.Passes[0].Push) {
							return out, ErrConflict
						}
						v.Runs = append(v.Runs, run)
						v.Push = append(v.Push, append([]byte(nil), p.Passes[0].Push[run.PushOffset:run.PushOffset+run.PushBytes]...))
					}
				}
				if len(v.Runs) != len(d.layers) {
					return out, ErrConflict
				}
				observer, ok := r.resources.(*r42ResourceObserver)
				if !ok {
					return out, ErrConflict
				}
				upload, ok := observer.geometry[g.ref]
				if !ok || !pagedDrawMatches(upload.vertices, upload.indices, g.first, g.count, d.vertices, d.indices) {
					return out, ErrConflict
				}
				// 页内段已逐项核等于本strip正文；事实沿strip局部顶点/索引记，三角只在本strip内取。
				v.UploadedVertices = append([]rendering.Vertex(nil), d.vertices...)
				v.UploadedIndices = append([]uint32(nil), d.indices...)
				for tri := 0; tri+2 < len(v.UploadedIndices); tri++ {
					a, b, c := v.UploadedVertices[v.UploadedIndices[tri]].Position, v.UploadedVertices[v.UploadedIndices[tri+1]].Position, v.UploadedVertices[v.UploadedIndices[tri+2]].Position
					// 本轮有限水平带以Kaiju X/Z即War3 X/Y核面积；位置和索引仍逐槽对独立gold。
					area := (float64(b[0])-float64(a[0]))*(float64(c[2])-float64(a[2])) - (float64(b[2])-float64(a[2]))*(float64(c[0])-float64(a[0]))
					if math.IsNaN(area) || math.IsInf(area, 0) {
						return out, ErrConflict
					}
					if area == 0 {
						out.DegenerateTriangles++
					} else {
						out.NondegenerateTriangles++
					}
				}
				for i, run := range v.Runs {
					pipeline, ok := observer.pipelines[run.Pipeline]
					if !ok {
						return out, ErrConflict
					}
					v.TriangleStrip = pipeline.Pipeline.InputAssembly.Topology == gpu_enums.PrimitiveTopologyTriangleStrip
					v.PrimitiveRestart = pipeline.Pipeline.InputAssembly.PrimitiveRestart
					if !v.TriangleStrip || v.PrimitiveRestart || pipeline.PushBytes != 32 {
						return out, ErrConflict
					}
					b, ok := observer.bindings[run.Bindings]
					if !ok {
						return out, ErrConflict
					}
					images := 0
					for _, image := range b.Images {
						if image.Binding == 1 {
							images++
							v.Image = image.Image
						}
					}
					if images != 1 || v.Image != r.scene.textures[d.layers[i].binding.Binding.Texture] {
						return out, ErrConflict
					}
				}
			}
			out.Draws = append(out.Draws, v)
		}
	}
	return out, nil
}

func r42Case(t testing.TB, o r42VisibilityCPUOracle, id string) r42VisibilityCase {
	t.Helper()
	for _, c := range o.ConsumerCases {
		if c.ID == id {
			if len(c.SourceBase64) == 0 || len(c.Steps) < 3 {
				t.Fatal("R42合法事前消费源不完整", id)
			}
			return c
		}
	}
	t.Fatal("R42独立CPU期望缺具名case", id)
	return r42VisibilityCase{}
}
func r42CheckRing(t testing.TB, snapshot *mdx.RibbonRenderSnapshot, want r42RingExpected) {
	t.Helper()
	e, err := snapshot.Emitter(0)
	if err != nil || e.Head != want.Head || e.Tail != want.Tail || e.IndexCount != want.IndexCount || e.VertexCount != want.VertexCount || e.RuntimeFlags != want.RuntimeFlags || (e.RuntimeFlags&1 != 0) != want.Visible {
		t.Fatal("R42原环目录/可见门不等独立期望", err, e, want.Head, want.Tail, want.IndexCount)
	}
	if len(want.Vertices) != int(e.VertexCount) || len(want.WORD) != int(e.IndexCount) {
		t.Fatal("R42独立全slot/WORD目录不完整")
	}
	for i, w := range want.Vertices {
		v, e := snapshot.Vertex(0, uint32(i))
		if e != nil {
			t.Fatal(e)
		}
		for j, x := range w.Position {
			if math.Float32bits(v.Position[j]) != math.Float32bits(x) {
				t.Fatal("R42原完整slot位置不同", i, j, v, w)
			}
		}
		for j, x := range w.UV {
			if math.Float32bits(v.UV[j]) != math.Float32bits(x) {
				t.Fatal("R42原完整slot UV不同", i, j, v, w)
			}
		}
	}
	for i, w := range want.WORD {
		v, e := snapshot.Index(0, uint32(i))
		if e != nil || v != w {
			t.Fatal("R42原WORD实际片段不同", i, e, v, w)
		}
	}
}

func r42RunConsumer(t testing.TB, c r42VisibilityCase, domain mdx.RIBBVisibilityDomain, formal, derived, hold bool) (*Renderer, InitialScene, *R42VisibilityRuntime, rendering.SceneFramePacket) {
	t.Helper()
	a := R42TestCompileAsset(t, r42Source(c), domain, 60, formal)
	scene := r30Scene(a)
	scene.Textures = append(scene.Textures[:1:1], R42TestTexture())
	scene.Objects[0].World = c.Steps[0].World
	if derived {
		scene.Objects = nil
	}
	r, _ := r13Open(t, scene)
	R42TestObserve(r)
	rt := R42TestNewRuntime(t, scene.DocID, []ModelAsset{a}, []R42VisibilityObject{{ID: "X", Slot: 1, ModelInstanceID: 101, World: c.Steps[0].World}})
	var packet rendering.SceneFramePacket
	frame := c.Time.FrameMS
	for si, step := range c.Steps {
		if !derived {
			before := r.scene.objects[ObjectID{1, 1}].object
			if !ribbonFloatBitsEqual(before.World[:], step.World[:]) {
				after := before
				after.World = step.World
				rev := r.Status().AppliedRevision
				if e := r.Apply(ChangeSet{DocID: scene.DocID, BaseRevision: rev, Revision: rev + 1, Updated: []ObjectUpdate{{Before: before, After: after, ChangeMask: ObjectChangePosition}}}); e != nil {
					t.Fatal(e)
				}
			}
		}
		rt.Worlds[101] = step.World
		tm := c.Time
		tm.FrameMS = step.FrameMS
		R42TestPublish(t, rt, r, tm, step.IncrementMS, step.TickMS, si == 0 || frame != step.FrameMS)
		frame = step.FrameMS
		in := R42TestInput(t, rt, r)
		if derived {
			pub := rt.Publications[101]
			d := DerivedModelFrame{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: step.World, Appearance: classicFixtureAppearance(), Time: pub.ClassicInput(255).Time, Publication: pub, DrawOrdinal: 1}
			if a.Definition != nil && a.Definition.Info().ScalarDomain == mdx.ClassicScalarGame {
				_, d.ScalarResult = r34ScalarPrepare(t, a.Definition, nil, d.Time, 255, false, pub)
			}
			in.DerivedModels = []DerivedModelFrame{d}
			in.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
			if a.PRE2 != nil {
				in.PRE2DrawModels = []PRE2ModelIdentity{{101, 1}}
			}
		}
		want := step.ExpectedLegacy
		if domain == mdx.RIBBVisibilityGame {
			want = step.ExpectedGame
		}
		r42CheckRing(t, in.Ribbon, want)
		m, e := in.Ribbon.Model(0)
		if e != nil || m.RibbonVisibilityDomain != domain || rt.Publications[101].Info().RibbonVisibilityDomain != domain {
			t.Fatal("R42真实三载体不同域", e)
		}
		if e = r.PrepareModelFrame(in); e != nil {
			t.Fatal("R42真实普通/派生消费被拒", c.ID, si, domain, e)
		}
		found := 0
		for _, q := range r.modelFrame.q24 {
			if q.ribbon != nil {
				found++
				if q.words[0] != 3 || q.words[1] != 0 || q.words[3] != 1 || q.words[4] != 0 || q.words[5] != 0 {
					t.Fatal("R42原kind3完整空/非空行身份不同", q.words)
				}
				if len(q.ribbon.indices) != len(want.WORD) || (len(q.ribbon.vertices) != 0) != (want.IndexCount != 0) {
					t.Fatal("R42空strip/全slot消费不同")
				}
			}
		}
		if found != 1 || (a.PRE2 != nil && (r.modelFrame.pre2 == nil || len(r.modelFrame.pre2.draws) != int(a.PRE2.Info().EmitterCount))) {
			t.Fatal("R42混合源目录丢失")
		}
		packet = r13Freeze(t, r)
		fact, err := R42TestInspectPacket(r, packet, rt)
		if err != nil || len(fact.Draws) != 1 || len(fact.Draws[0].Runs) != map[bool]int{false: 0, true: 1}[want.IndexCount != 0] {
			t.Fatal("R42真实run/ref/上传未闭", err)
		}
		if !hold || si != len(c.Steps)-1 {
			r30FinishFrame(r, packet)
		}
	}
	scene.Revision = r.Status().AppliedRevision
	scene.ModelState = r.modelState
	if !derived {
		scene.Objects = []Object{r.scene.objects[ObjectID{1, 1}].object}
	}
	return r, scene, rt, packet
}

// 期望完整row来自A冻结原算式；真实run同时核全部slot、WORD零扩和32B push。
func R42TestCheckGPUOracle(t testing.TB, o R42VisibilityGPUOracle, f R42VisibilityPacketFact, rt *R42VisibilityRuntime) {
	t.Helper()
	e := o.Expected
	if o.Width != 512 || o.Height != 512 || e.Q20 != 0 || e.Q24 != 3 || e.Vertices != 40 || e.Indices != 12 || e.RibbonRuns != 2 || e.GroundRuns != 4 || e.TotalRuns != 6 || e.ModelStorageBytes != 0 || e.ControlPoints != 243 || e.NondegenerateTriangles != 4 || e.DegenerateTriangles != 4 {
		t.Fatal("R42独立GPU规模不等审定合同")
	}
	if !reflect.DeepEqual(e.QueuePrefix, []string{"HG", "HL", "N"}) || !reflect.DeepEqual(e.QueueSorted, []string{"N", "HG", "HL"}) || len(e.FullRows) != 3 || !reflect.DeepEqual(f.Prefix, e.FullRows) || len(f.Sorted) != 3 {
		t.Fatal("R42独立三表/按真实输入目录重组的排后完整行不同", f.Prefix)
	}
	if len(f.ModelDirectory) != 3 || len(f.OrdinaryInputDirectory) != 3 {
		t.Fatal("R42实际快照/普通输入模型目录不完整")
	}
	for i, ob := range o.Objects {
		want := R42VisibilityInputModel{ID: ob.ID, Model: ob.ModelInstanceID, Generation: 1, Asset: rt.Assets[ob.ModelInstanceID].Key, Source: rt.Assets[ob.ModelInstanceID].SourceKey, EmitterFirst: uint32(i), EmitterCount: 1}
		if f.ModelDirectory[i] != want || f.OrdinaryInputDirectory[i] != want {
			t.Fatal("R42实际输入/快照目录不等冻结HG/HL/N", i, f.ModelDirectory[i], f.OrdinaryInputDirectory[i])
		}
	}
	for i, row := range e.FullRows {
		want := [6]uint32{3, 0, 0x4909b400, uint32(i + 1), 0, 0}
		if i == 1 {
			want[2] = 0x49082400
		}
		if row.ID != e.QueuePrefix[i] || row.Words != want {
			t.Fatal("R42事前完整row与独立手算不符", row)
		}
	}
	byID := map[string]R42VisibilityRow{}
	for _, row := range e.FullRows {
		byID[row.ID] = row
	}
	for i, row := range f.Sorted {
		if row != byID[e.QueueSorted[i]] {
			t.Fatal("R42原shortsort完整行不同", i, row)
		}
	}
	if f.Queue20 != e.Q20 || f.TotalRuns != e.TotalRuns || f.ModelStorageBytes != 0 || len(f.Draws) != 3 || f.Stats.Collected != 3 || f.Stats.Accepted != 3 || f.Stats.NonEmptyStrips != 2 || f.Stats.LayerRuns != 2 || f.Stats.Vertices != 40 || f.Stats.WordIndices != 12 || rt.PrototypeCount != 2 || rt.PRE2 != nil {
		t.Fatal("R42实际draw/物理槽/完整目录错误", f.Stats)
	}
	if f.NondegenerateTriangles != e.NondegenerateTriangles || f.DegenerateTriangles != e.DegenerateTriangles {
		t.Fatal("R42实际TriangleStrip有效/退化三角不等事前期望", f.NondegenerateTriangles, f.DegenerateTriangles)
	}
	if e.PushWords != ([8]uint32{0xffffffff, 4, 5, 1, 1, 0, 0, 0}) || !reflect.DeepEqual(e.WORD, []uint16{0, 1, 2, 3, 4, 5}) {
		t.Fatal("R42独立WORD/push输入不同")
	}
	for i, d := range f.Draws {
		ob := o.Objects[i]
		w := ob.Expected
		if d.ID != ob.ID || d.Model != ob.ModelInstanceID || d.Source != rt.Assets[d.Model].SourceKey || d.Domain != ob.RibbonVisibilityDomain || d.Emitter.NodeIndex != 0 || d.Emitter.SourceOrdinal != 0 || d.Emitter.Generation != 1 || d.Emitter.Head != w.Head || d.Emitter.Tail != w.Tail || d.Emitter.IndexCount != w.IndexCount || d.Emitter.RuntimeFlags != w.RuntimeFlags || d.Emitter.PackedARGB != 0xffffffff {
			t.Fatal("R42真实源/域/完整emitter不同", d.ID)
		}
		if w.IndexCount == 0 {
			if len(d.Vertices) != 0 || len(d.Indices) != 0 || len(d.Runs) != 0 || d.Geometry.Valid() {
				t.Fatal("R42空HL制造几何或run")
			}
			continue
		}
		if len(d.Vertices) != len(w.Vertices) || len(d.Indices) != len(w.WORD) || len(d.Runs) != 1 || !d.Geometry.Valid() || !d.Image.Valid() || !d.TriangleStrip || d.PrimitiveRestart || len(d.Push) != 1 || len(d.Push[0]) != 32 {
			t.Fatal("R42完整上传/run身份不同")
		}
		for j, vertex := range w.Vertices {
			v := d.UploadedVertices[j]
			want := [3]float32{vertex.Position[0], vertex.Position[2], vertex.Position[1]}
			for k, x := range want {
				if math.Float32bits(v.Position[k]) != math.Float32bits(x) {
					t.Fatal("R42真实上传一次XZY/全slot位置不同", d.ID, j, k)
				}
			}
			if [2]float32(v.UV0) != vertex.UV {
				t.Fatal("R42实际UV未保完整物理槽")
			}
		}
		for j, x := range w.WORD {
			if d.UploadedIndices[j] != uint32(x) {
				t.Fatal("R42实际WORD未零扩保留退化项")
			}
		}
		for j, x := range e.PushWords {
			if binary.LittleEndian.Uint32(d.Push[0][4*j:]) != x {
				t.Fatal("R42实际32B push不同", d.ID, j)
			}
		}
	}
}

func TestR42GameRIBBVisibilityConsumersAndIdentity(t *testing.T) {
	oracle := r42ReadCPUOracle(t)
	t.Run("visibility_domain_source_and_physical_sharing", func(t *testing.T) {
		c := r42Case(t, oracle, "plain_hermite")
		legacy := R42TestCompileAsset(t, r42Source(c), mdx.RIBBVisibilityLegacy, 60, false)
		game := R42TestCompileAsset(t, r42Source(c), mdx.RIBBVisibilityGame, 60, false)
		h := sha256.New()
		h.Write([]byte("game-ribb-visibility-source-v1\x00\x01"))
		h.Write(legacy.SourceKey[:])
		var key LogicalSourceKey
		copy(key[:], h.Sum(nil))
		if game.SourceKey != key || game.Ribbon.Info() != legacy.Ribbon.Info() {
			t.Fatal("R42独立source协议或物理typed定义漂移")
		}
		for _, order := range [][]ModelAsset{{legacy, game}, {game, legacy}} {
			s := r30Scene(order[0])
			s.Models = order
			s.Objects = nil
			s.Textures = append(s.Textures[:1:1], R42TestTexture())
			r, _ := r13Open(t, s)
			a := r.scene.modelSources[modelSourceID{game.Key, game.SourceKey}]
			b := r.scene.modelSources[modelSourceID{legacy.Key, legacy.SourceKey}]
			if len(r.scene.models) != 1 || len(r.scene.modelSources) != 2 || a.gpu != b.gpu || a.asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || b.asset.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || len(a.gpu.data.Geosets) != 0 {
				t.Fatal("R42两登记顺序污染物理或nil-Definition逻辑域")
			}
		}
		for _, id := range []string{"geos_hermite", "geos_mixed_hermite"} {
			c := r42Case(t, oracle, id)
			a := R42TestCompileAsset(t, r42Source(c), 1, 60, true)
			b := R42TestCompileAsset(t, r42Source(c), 0, 60, false)
			a.Key = AssetKey{61}
			if !pairedClassicSourceKeys(a, b) || !pairedClassicSourceKeys(b, a) {
				t.Fatal("R42具名RV/PV/N/S/M完整正边失败", id)
			}
			bad := a
			bad.SourceKey = GameRIBBVisibilitySourceKey(a.SourceKey)
			if pairedClassicSourceKeys(bad, b) {
				t.Fatal("R42额外未知壳获得alias")
			}
			bad = a
			bad.RuntimeSourceKey[0]++
			if pairedClassicSourceKeys(bad, b) {
				t.Fatal("R42不同Runtime获得alias")
			}
			s := r30Scene(a)
			s.Models = []ModelAsset{a, b}
			s.Objects = nil
			s.Textures = append(s.Textures[:1:1], R42TestTexture())
			r, _ := r13Open(t, s)
			if !reflect.DeepEqual(r.scene.modelTokens.geos[a.SourceKey], r.scene.modelTokens.geos[b.SourceKey]) {
				t.Fatal("R42具名完整来源未保GEOS token")
			}
			// 其它域固定时，仅运行RV差仍是同完整物理定义，两个登记顺序均共享。
			same := R42TestCompileAsset(t, r42Source(c), 0, 60, true)
			view := a
			view.Key = same.Key
			for _, order := range [][]ModelAsset{{same, view}, {view, same}} {
				s := r30Scene(order[0])
				s.Models = order
				s.Objects = nil
				s.Textures = append(s.Textures[:1:1], R42TestTexture())
				r, _ := r13Open(t, s)
				if len(r.scene.models) != 1 || !pairedClassicSourceKeys(view, same) || !reflect.DeepEqual(r.scene.modelTokens.geos[view.SourceKey], r.scene.modelTokens.geos[same.SourceKey]) {
					t.Fatal("R42同完整Info的双顺序RV物理共享/alias失败", id)
				}
			}
		}
		mixed := r42Case(t, oracle, "mixed_hermite")
		for _, domain := range []mdx.RIBBVisibilityDomain{0, 1} {
			a := R42TestCompileAsset(t, r42Source(mixed), domain, 64, false)
			b := a
			b.RibbonVisibilityDomain = 1 - domain
			b.SourceKey = LogicalSourceKey{64, 1}
			if b.RibbonVisibilityDomain == 1 {
				b.SourceKey = GameRIBBVisibilitySourceKey(b.SourceKey)
			}
			s := r30Scene(a)
			s.Models = []ModelAsset{a, b}
			s.Objects = nil
			s.Textures = append(s.Textures[:1:1], R42TestTexture())
			r, _ := r13Open(t, s)
			if len(r.scene.models) != 1 || len(r.scene.modelSources) != 2 || a.Definition != nil || a.PRE2 == nil {
				t.Fatal("R42 pure PRE2+RIBB双顺序物理共享失败")
			}
		}
		a := game
		b := game
		b.RibbonVisibilityDomain = 0
		if modelCatalogHash([]ModelAsset{a}) == modelCatalogHash([]ModelAsset{b}) {
			t.Fatal("R42实际域未入原catalog")
		}
	})
	t.Run("three_pose_word_indices_and_runs", func(t *testing.T) {
		for _, domain := range []mdx.RIBBVisibilityDomain{0, 1} {
			r42RunConsumer(t, r42Case(t, oracle, "plain_hermite"), domain, false, false, false)
		}
	})
	t.Run("hidden_tail_and_empty_row_directory", func(t *testing.T) {
		for _, id := range []string{"plain_hide_tail", "plain_single_zero"} {
			for _, d := range []mdx.RIBBVisibilityDomain{0, 1} {
				r42RunConsumer(t, r42Case(t, oracle, id), d, false, false, false)
			}
		}
	})
	t.Run("snapshot_domain_and_atomic_rejection", func(t *testing.T) {
		c := r42Case(t, oracle, "plain_default")
		r, _, rt, packet := r42RunConsumer(t, c, 1, false, false, true)
		frame, hash := r.modelFrame, r.modelFrame.ribbon.hash
		legacy := R42TestCompileAsset(t, r42Source(c), 0, 60, false)
		ls := R42TestNewRuntime(t, rt.Doc, []ModelAsset{legacy}, []R42VisibilityObject{{ID: "L", Slot: 1, ModelInstanceID: 101, World: rt.Worlds[101]}})
		R42TestPublish(t, ls, r, c.Time, 0, 0, true)
		wrong := R42TestInput(t, ls, r)
		wrong.RibbonBindings = rt
		if err := r.PrepareModelFrame(wrong); !errors.Is(err, ErrConflict) || r.modelFrame != frame || frame.ribbon.hash != hash {
			t.Fatal("R42错误实际snapshot域未原子拒绝", err)
		}
		bad := rt.Assets[101]
		bad.RibbonVisibilityDomain = 2
		if validateRibbonAsset(bad) == nil {
			t.Fatal("R42坏enum未拒")
		}
		bad.RibbonVisibilityDomain = 1
		bad.Ribbon = nil
		if validateRibbonAsset(bad) == nil {
			t.Fatal("R42无RIBB Game域未拒")
		}
		r30FinishFrame(r, packet)

		mixed := r42Case(t, oracle, "mixed_default")
		a := R42TestCompileAsset(t, r42Source(mixed), 1, 62, true)
		scene := r30Scene(a)
		scene.Objects = nil
		scene.Textures = append(scene.Textures[:1:1], R42TestTexture())
		cr, _ := r13Open(t, scene)
		runtime := R42TestNewRuntime(t, scene.DocID, []ModelAsset{a}, []R42VisibilityObject{{ID: "C", Slot: 1, ModelInstanceID: 101, World: mixed.Steps[0].World}})
		in := R42TestInput(t, runtime, cr)
		in.Ribbon = nil
		if in.PRE2.EmitterCount() != 0 {
			t.Fatal("R42 pristine冷mixed未被窄snapshot省略")
		}
		full, e := runtime.PRE2.Snapshot(mdx.PRE2SnapshotInput{Stamp: mdx.PRE2ClockStamp{DocID: in.PRE2.Info().DocID, Revision: in.PRE2.Info().Revision, TerrainOrder: in.PRE2.Info().TerrainOrder, SimulationRevision: in.SimulationRevision, SampleSerial: in.SampleSerial, StepSerial: runtime.StepSerial, PosePublishSerial: runtime.PoseSerial, CameraRevision: cr.view.Revision}})
		if e != nil || full.EmitterCount() != 1 || full.Info().Digest == in.PRE2.Info().Digest {
			t.Fatal("R42窄正文未绑定原Info.Digest或默认Snapshot被改", e)
		}
		if e = cr.PrepareModelFrame(in); e != nil {
			t.Fatal("R42未submitted的合法冷010目录被拒", e)
		}
		accepted := cr.modelFrame
		wrong = in
		wrong.PRE2 = full
		if e = cr.PrepareModelFrame(wrong); !errors.Is(e, ErrConflict) || cr.modelFrame != accepted {
			t.Fatal("R42全量未绑定冷域被renderer放宽", e)
		}
		wrong = in
		wrong.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: runtime.Worlds[101], Appearance: classicFixtureAppearance(), Publication: runtime.Publications[101], DrawOrdinal: 1}}
		wrong.PRE2DrawModels = []PRE2ModelIdentity{{101, 1}}
		wrong.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
		if e = cr.PrepareModelFrame(wrong); e == nil || cr.modelFrame != accepted {
			t.Fatal("R42错误遗漏eligible实例未拒", e)
		}
		R42TestPublish(t, runtime, cr, mixed.Time, 250, 250, true)
		bound := R42TestInput(t, runtime, cr)
		if bound.PRE2.EmitterCount() != 1 || bound.Ribbon.ModelCount() != 1 {
			t.Fatal("R42已发布/已bound不能被当冷项省略")
		}
		if e = runtime.PRE2.RetireInstance(mdx.PRE2ModelKey{DocID: scene.DocID, ModelInstanceID: 101, Generation: 1}); e != nil {
			t.Fatal(e)
		}
		retired := R42TestInput(t, runtime, cr)
		em, e := retired.PRE2.Emitter(0)
		if e != nil || !em.Retired || retired.PRE2.EmitterCount() != 1 {
			t.Fatal("R42退休尾被冷资格省略", e)
		}
		ieeeCases := 0
		for _, cc := range oracle.Cases {
			if cc.ID != "ieee_positive" && cc.ID != "ieee_negative" && cc.ID != "ieee_nan" {
				continue
			}
			ieeeCases++
			if len(cc.Steps) == 0 || len(cc.ExpectedGame) == 0 || len(cc.SourceBase64) == 0 {
				t.Fatal("R42独立IEEE合法源缺项", cc.ID)
			}
			a := R42TestCompileAsset(t, R42VisibilitySource{ID: cc.ID, SourceBase64: cc.SourceBase64, Format: cc.Format}, 1, 63, false)
			s := r30Scene(a)
			s.Textures = append(s.Textures[:1:1], R42TestTexture())
			rr, _ := r13Open(t, s)
			R42TestObserve(rr)
			runtime := R42TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R42VisibilityObject{{ID: "IEEE", Slot: 1, ModelInstanceID: 101, World: identity()}})
			for step := 0; step < 2; step++ {
				inc := int32(0)
				if step != 0 {
					inc = 250
				}
				R42TestPublish(t, runtime, rr, cc.Steps[0].Time, inc, uint32(step*250), step == 0)
				in := R42TestInput(t, runtime, rr)
				em, e := in.Ribbon.Emitter(0)
				if e != nil || (em.RuntimeFlags&1 != 0) != cc.ExpectedGame[0].Visible {
					t.Fatal("R42内部IEEE未直接到原>0门", cc.ID, cc.ExpectedGame[0].ValueClass, e)
				}
				if e = rr.PrepareModelFrame(in); e != nil || len(rr.modelFrame.q24) != 1 || rr.modelFrame.q24[0].words[0] != 3 {
					t.Fatal("R42内部IEEE误删模型/空row或全帧失败", cc.ID, e)
				}
				p := r13Freeze(t, rr)
				fact, e := R42TestInspectPacket(rr, p, runtime)
				if e != nil || len(fact.Draws) != 1 || (len(fact.Draws[0].Runs) > 0) != (step > 0 && cc.ExpectedGame[0].Visible) {
					t.Fatal("R42 IEEE布尔门未到实际run", cc.ID, e)
				}
				r30FinishFrame(rr, p)
			}
		}
		if ieeeCases != 3 {
			t.Fatal("R42缺三类独立IEEE原件")
		}
	})
	t.Run("ordinary_derived_and_mixed_publication", func(t *testing.T) {
		for _, shape := range []string{"plain_", "mixed_", "geos_", "geos_mixed_"} {
			for _, kind := range []string{"hermite", "single", "default"} {
				for _, d := range []mdx.RIBBVisibilityDomain{0, 1} {
					r42RunConsumer(t, r42Case(t, oracle, shape+kind), d, d == mdx.RIBBVisibilityGame, false, false)
					r42RunConsumer(t, r42Case(t, oracle, shape+kind), d, d == mdx.RIBBVisibilityGame, true, false)
				}
			}
		}
	})
	t.Run("warm_old_flight_and_packet_receipt", func(t *testing.T) {
		c := r42Case(t, oracle, "plain_default")
		r, scene, rt, old := r42RunConsumer(t, c, 1, false, false, true)
		fact, e := R42TestInspectPacket(r, old, rt)
		if e != nil {
			t.Fatal(e)
		}
		push := append([]byte(nil), old.Passes[0].Push...)
		vertices := append([]rendering.Vertex(nil), fact.Draws[0].Vertices...)
		cp, e := r.ExportModelState()
		if e != nil {
			t.Fatal(e)
		}
		shadow, e := r.ExportFixedShadowState()
		if e != nil {
			t.Fatal(e)
		}
		scene.ModelRecovery = cp
		scene.FixedShadowState = &shadow
		view := r.view
		next, _ := r13Open(t, scene)
		R42TestObserve(next)
		if e = next.SetView(view); e != nil {
			t.Fatal(e)
		}
		for id, state := range rt.States {
			rt.States[id] = state.WarmClone()
		}
		if e = next.PrepareModelFrame(R42TestInput(t, rt, next)); e != nil {
			t.Fatal("R42同Doc暖重绑失败", e)
		}
		p := r13Freeze(t, next)
		after, e := R42TestInspectPacket(next, p, rt)
		if e != nil || after.Draws[0].Domain != mdx.RIBBVisibilityGame || !reflect.DeepEqual(after.Sorted, fact.Sorted) || !reflect.DeepEqual(after.Draws[0].Vertices, vertices) || !bytes.Equal(old.Passes[0].Push, push) {
			t.Fatal("R42暖恢复丢完整view/words/旧包正文", e)
		}
		r30FinishFrame(next, p)
		completeTestFrame(r, old)
		presentTestFrame(r, old)
		receipt := r.Status().LastPresented
		if receipt == nil || receipt.Identity != fact.Identity || receipt.RibbonSampleHash != fact.RibbonSampleHash || receipt.ModelSampleHash != fact.ModelSampleHash {
			t.Fatal("R42旧flight回执身份不同")
		}
		old.Lease.Release()
	})
}
