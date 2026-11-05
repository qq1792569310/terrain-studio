package render

import (
	"errors"
	"math"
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
