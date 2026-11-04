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
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r41VisibilityCase struct {
	ID                                      string
	SourceBase64                            []byte
	Format                                  mdx.ClassicFormat
	HasGeometry, HasPRE2, HasRibbon         bool
	FrameMS, Sequence                       int32
	GlobalElapsedMS                         uint32
	VisibilityBits                          uint32
	GameVisible, LegacyVisible, LegacyError bool
}
type r41VisibilityCPUOracle struct {
	SchemaVersion int
	Policy        string
	ConsumerCases []r41VisibilityCase
}
type R41VisibilitySource struct {
	ID           string
	SourceBase64 []byte
	Format       mdx.ClassicFormat
	Bytes        int
}
type R41VisibilityObject struct {
	ID, Raw          string
	Slot             uint32
	ModelInstanceID  uint64
	VisibilityDomain mdx.PRE2VisibilityDomain
	World            [16]float32
	ExpectedLive     int
}
type R41VisibilityControl struct {
	ID           string
	ControlPixel [2]int
	RGBA         [4]byte `json:"ExpectedRGBA"`
	PatchPixels  [][2]int
	Tolerance    int
}
type R41VisibilityRow struct {
	ID    string
	Words [6]uint32
}
type R41VisibilityGPUOracle struct {
	SchemaVersion int
	Policy        string
	Sources       map[string]R41VisibilitySource
	Objects       []R41VisibilityObject
	Textures      []json.RawMessage
	View          struct {
		View, Projection       [16]float32
		Eye, Target, Direction [3]float32
		Clear                  [4]float32
	}
	Time          mdx.ClassicTime
	DeltaSeconds  float32
	Width, Height int
	Expected      struct {
		FullRows                                                                                             []R41VisibilityRow
		QueuePrefix, QueueSorted                                                                             []string
		Q20, Q24, Live, Vertices, Indices, PRE2Runs, GroundRuns, TotalRuns, ModelStorageBytes, ControlPoints int
	}
	Controls []R41VisibilityControl
}

func r41ReadCPUOracle(t testing.TB) r41VisibilityCPUOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R41_CPU_ORACLE_PATH")
	if path == "" {
		path = filepath.Join("..", "..", "tmp", "r41-game-pre2-visibility-20261029", "a", "cpu-expected-r0.json")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R41缺A独立CPU期望", err)
	}
	var oracle r41VisibilityCPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || len(oracle.ConsumerCases) != 13 {
		t.Fatal("R41 CPU期望形状错误", err)
	}
	return oracle
}
func r41Case(t testing.TB, oracle r41VisibilityCPUOracle, id string) r41VisibilityCase {
	t.Helper()
	for _, c := range oracle.ConsumerCases {
		if c.ID == id {
			if !c.HasPRE2 || c.HasGeometry || len(c.SourceBase64) < 4 {
				t.Fatal("R41消费者源必须是真正FX", id)
			}
			return c
		}
	}
	t.Fatal("R41独立期望缺具名消费者", id)
	return r41VisibilityCase{}
}

// 两域分别走真实公开编译；物理定义相同，逻辑策略显式设置，不借Node域选择。
func R41TestCompileAsset(t testing.TB, source R41VisibilitySource, domain mdx.PRE2VisibilityDomain, key byte) ModelAsset {
	t.Helper()
	if source.Bytes != 0 && source.Bytes != len(source.SourceBase64) {
		t.Fatal("R41 raw长度变化", source.ID)
	}
	options := mdx.ClassicCompileOptions{Format: source.Format, Target: mdx.ClassicKKWEEditorD3D8}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: LogicalSourceKey{key, 1}, RuntimeSourceKey: LogicalSourceKey{key, 2}, VisibilityDomain: domain}
	var err error
	if domain == mdx.PRE2VisibilityGame {
		a.PRE2, err = mdx.CompilePRE2Game(source.SourceBase64, options)
		a.SourceKey = GamePRE2VisibilitySourceKey(a.SourceKey)
	} else {
		a.PRE2, err = mdx.CompilePRE2(source.SourceBase64, options)
	}
	if err != nil || a.PRE2 == nil || a.PRE2.Info().EmitterCount != 1 || a.PRE2.Info().CompilerABI != mdx.PRE2CompilerABI {
		t.Fatal("R41实际PRE2编译失败", source.ID, err)
	}
	for _, req := range a.PRE2.PRE2TextureRequirements() {
		if req.TextureID != 0 || req.RawSamplerFlags != 0 {
			t.Fatal("R41独立白纹理原TEXS资格不同", source.ID)
		}
	}
	_, classicErr := mdx.CompileClassic(source.SourceBase64, options)
	if !errors.Is(classicErr, mdx.ErrNoGeometry) {
		t.Fatal("R41纯效果源不得伪造GEOS", classicErr)
	}
	for _, d := range a.PRE2.PRE2Emitters() {
		a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: d.SourceOrdinal, Binding: r41TextureBinding(uint32(d.TextureID))})
	}
	quote, err := mdx.QuoteRibbonCompile(source.SourceBase64, options, 1<<26)
	if err != nil {
		t.Fatal(err)
	}
	if quote.EmitterUpper == 0 {
		return a
	}
	budget := mdx.RibbonCompileBudget{MaxWorkspaceBytes: quote.WorkspacePeakUpper, MaxRetainedBytes: quote.RetainedUpper, MaxWorkSteps: quote.WorkStepsUpper}
	if domain == mdx.PRE2VisibilityGame {
		a.Ribbon, err = mdx.CompileRibbonGame(source.SourceBase64, options, budget)
	} else {
		a.Ribbon, err = mdx.CompileRibbon(source.SourceBase64, options, budget)
	}
	if err != nil {
		t.Fatal("R41实际RIBB编译失败", source.ID, err)
	}
	if a.Ribbon != nil {
		for _, req := range a.Ribbon.TextureRequirements() {
			if req.TextureID != 0 || req.RawSamplerFlags != 0 {
				t.Fatal("R41 RIBB实际纹理源不同")
			}
			a.RibbonTextures = append(a.RibbonTextures, RibbonTextureBinding{SourceOrdinal: req.SourceOrdinal, LayerOrdinal: req.SourceLayer, ReplaceableID: req.ReplaceableID, Binding: r41TextureBinding(uint32(req.TextureID))})
		}
	}
	return a
}
func r41TextureBinding(id uint32) ModelTextureBinding {
	return ModelTextureBinding{TextureID: id, Texture: AssetKey{200}, SourceKey: LogicalSourceKey{200}, NativeSamplerFlags: 2}
}
func R41TestTexture() TextureAsset {
	return TextureAsset{Key: AssetKey{200}, ModelSampler: true, Sampling: SamplingExistingModel, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}}}}
}

// 单System去重物理原型；两个RIBB实例只拥有自己的状态，plain不制造RIBB。
type R41VisibilityRuntime struct {
	particles    *R13TestRuntime
	assets       map[uint64]ModelAsset
	objects      map[ObjectID]uint64
	states       map[uint64]*mdx.RibbonModelState
	publications map[uint64]*mdx.ModelPublication
	order        []uint64
	worlds       map[uint64][16]float32
	labels       map[uint64]string
	doc          string
	pose         uint64
	global       uint32
}

func R41TestNewRuntime(t testing.TB, doc string, assets []ModelAsset, objects []R41VisibilityObject) *R41VisibilityRuntime {
	t.Helper()
	if len(assets) != len(objects) || len(assets) == 0 {
		t.Fatal("R41真实源/对象目录错误")
	}
	ids := make([]uint64, len(objects))
	for i, o := range objects {
		ids[i] = o.ModelInstanceID
		if o.Slot == 0 || o.ModelInstanceID == 0 {
			t.Fatal("R41固定冷目录为空")
		}
	}
	rt := &R41VisibilityRuntime{particles: R13TestRuntimeFor(t, doc, assets, ids), assets: map[uint64]ModelAsset{}, objects: map[ObjectID]uint64{}, states: map[uint64]*mdx.RibbonModelState{}, publications: map[uint64]*mdx.ModelPublication{}, worlds: map[uint64][16]float32{}, labels: map[uint64]string{}, doc: doc, pose: 1}
	prototypes := map[LogicalSourceKey]*mdx.RibbonModelState{}
	for i, o := range objects {
		a := assets[i]
		rt.assets[o.ModelInstanceID] = a
		rt.objects[ObjectID{o.Slot, 1}] = o.ModelInstanceID
		rt.order = append(rt.order, o.ModelInstanceID)
		rt.worlds[o.ModelInstanceID] = o.World
		rt.labels[o.ModelInstanceID] = o.ID
		if a.Ribbon == nil {
			continue
		}
		prototype := prototypes[a.RuntimeSourceKey]
		var err error
		if prototype == nil {
			prototype, err = mdx.NewRibbonModel(a.Ribbon, mdx.RibbonModelCreateInput{Key: mdx.RibbonModelKey{ModelInstanceID: o.ModelInstanceID, Generation: 1}, Budget: r16Budget()})
			if err != nil {
				t.Fatal(err)
			}
			prototypes[a.RuntimeSourceKey] = prototype
		}
		rt.states[o.ModelInstanceID], err = prototype.CloneNative(mdx.RibbonModelKey{DocID: doc, ModelInstanceID: o.ModelInstanceID, Generation: 1}, 0, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
	}
	return rt
}
func (rt *R41VisibilityRuntime) ResolvePRE2Binding(id uint64) (AssetKey, LogicalSourceKey, error) {
	a, ok := rt.assets[id]
	if !ok {
		return AssetKey{}, LogicalSourceKey{}, ErrConflict
	}
	return a.Key, a.SourceKey, nil
}
func (rt *R41VisibilityRuntime) ResolveRibbonBinding(id uint64) (AssetKey, LogicalSourceKey, error) {
	return rt.ResolvePRE2Binding(id)
}
func (rt *R41VisibilityRuntime) ResolveModelPublication(id ObjectID, asset AssetKey) (*mdx.ModelPublication, error) {
	n, ok := rt.objects[id]
	if !ok || rt.assets[n].Key != asset {
		return nil, ErrConflict
	}
	return rt.publications[n], nil
}
func (rt *R41VisibilityRuntime) stamp(r *Renderer) mdx.RibbonFrameStamp {
	s := r.Status()
	return mdx.RibbonFrameStamp{DocID: rt.doc, Revision: s.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: s.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.pose, CameraRevision: s.View.Revision}
}
func r41ParticleStamp(s mdx.RibbonFrameStamp) mdx.PRE2ClockStamp {
	return mdx.PRE2ClockStamp{DocID: s.DocID, Revision: s.Revision, TerrainOrder: s.TerrainOrder, SimulationRevision: s.SimulationRevision, SampleSerial: s.SampleSerial, StepSerial: 1, PosePublishSerial: s.PosePublishSerial, CameraRevision: s.CameraRevision}
}

// 帧固定Speed0只属低层合法公开接口；真实正delta仍由AdvanceAnimation产生。
func (rt *R41VisibilityRuntime) publishOne(t testing.TB, r *Renderer, id uint64, time mdx.ClassicTime, delta float32, preF bool) error {
	t.Helper()
	rt.pose++
	stamp := rt.stamp(r)
	particles, err := rt.particles.System.BeginStep(r41ParticleStamp(stamp))
	if err != nil {
		return err
	}
	a := rt.assets[id]
	if a.Ribbon == nil {
		err = particles.PublishParams(rt.particles.Keys[id], mdx.PRE2PublishInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, VisibilityPreF: preF, Time: time, ModelWorld: war3World(rt.worlds[id]), Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: delta}}})
	} else {
		q, e := rt.states[id].QuoteUpdate(1)
		if e != nil {
			return e
		}
		c, e := rt.states[id].BeginUpdate(stamp, q, r16Budget())
		if e != nil {
			return e
		}
		defer c.Abort()
		speed, paused := float32(0), false
		play := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
		if rt.publications[id] == nil || !preF {
			sequence, frame, global := time.Sequence, time.FrameMS, time.GlobalElapsedMS
			play.Sequence = &sequence
			play.FrameMS = &frame
			play.GlobalElapsedMS = &global
		}
		if e = c.SetPlayback(play); e != nil {
			return e
		}
		increment := int32(delta * 1000)
		if e = c.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); e != nil {
			return e
		}
		hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }, PublishPRE2Node: func(node *mdx.ModelNodePublication) error {
			if node.Info().VisibilityDomain != a.VisibilityDomain {
				return ErrConflict
			}
			return particles.PublishModelNode(rt.particles.Keys[id], node)
		}}
		if e = c.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, InstanceWorld: war3World(rt.worlds[id]), Camera: r.view.NativeCamera}, hooks); e != nil {
			return e
		}
		state, pub, e := c.Freeze()
		if e != nil {
			return e
		}
		if pub.Info().VisibilityDomain != a.VisibilityDomain {
			return ErrConflict
		}
		rt.states[id], rt.publications[id] = state, pub
	}
	if err == nil {
		rt.particles.System = particles
		rt.global = time.GlobalElapsedMS
	}
	return err
}
func R41TestPublish(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, time mdx.ClassicTime, delta float32, preF bool) {
	t.Helper()
	for _, id := range rt.order {
		if err := rt.publishOne(t, r, id, time, delta, preF); err != nil {
			t.Fatal("R41真实发布被拒", rt.labels[id], err)
		}
	}
}

// 只重封FX事件头和完整目录，不推进pose、tick、随机或出生。
func R41TestInput(t testing.TB, rt *R41VisibilityRuntime, r *Renderer) ModelFrameInput {
	t.Helper()
	stamp := rt.stamp(r)
	in := ModelFrameInput{DocID: rt.doc, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, GlobalElapsedMS: rt.global, Times: classicTestTime{}, PRE2Bindings: rt, PRE2ObjectInstances: map[ObjectID]uint64{}, PRE2DrawModels: []PRE2ModelIdentity{}, RibbonBindings: rt, ModelPublications: rt, RibbonObjectInstances: map[ObjectID]uint64{}, RibbonDrawModels: []RibbonModelIdentity{}}
	var states []*mdx.RibbonModelState
	for _, id := range rt.order {
		if s := rt.states[id]; s != nil {
			q, e := s.QuoteUpdate(0)
			if e != nil {
				t.Fatal(e)
			}
			c, e := s.BeginUpdate(stamp, q, r16Budget())
			if e != nil {
				t.Fatal(e)
			}
			state, pub, e := c.Freeze()
			if e != nil {
				t.Fatal(e)
			}
			rt.states[id], rt.publications[id] = state, pub
			states = append(states, state)
		}
	}
	if len(states) > 0 {
		q, e := mdx.QuoteRibbonSnapshot(mdx.RibbonSnapshotInput{Stamp: stamp}, states)
		if e != nil {
			t.Fatal(e)
		}
		in.Ribbon, e = mdx.SnapshotRibbon(mdx.RibbonSnapshotInput{Stamp: stamp}, states, q, r16Budget())
		if e != nil {
			t.Fatal(e)
		}
	}
	var err error
	rt.particles.System, err = rt.particles.System.BeginStep(r41ParticleStamp(stamp))
	if err != nil {
		t.Fatal(err)
	}
	in.PRE2, err = rt.particles.System.Snapshot(mdx.PRE2SnapshotInput{Stamp: r41ParticleStamp(stamp)})
	if err != nil {
		t.Fatal(err)
	}
	for _, oid := range r.scene.order {
		if r.scene.objects[oid].object.ShadowOnly {
			continue
		}
		id, ok := rt.objects[oid]
		if !ok {
			continue
		}
		in.PRE2ObjectInstances[oid] = id
		in.PRE2DrawModels = append(in.PRE2DrawModels, PRE2ModelIdentity{id, uint64(oid.Generation)})
		if rt.assets[id].Ribbon != nil {
			in.RibbonObjectInstances[oid] = id
			in.RibbonDrawModels = append(in.RibbonDrawModels, RibbonModelIdentity{id, uint64(oid.Generation)})
		}
	}
	return in
}

type R41VisibilityDrawFact struct {
	ID         string
	Model      uint64
	Domain     mdx.PRE2VisibilityDomain
	Source     LogicalSourceKey
	Definition mdx.ClassicDefinitionKey
	Emitter    mdx.PRE2EmitterSnapshot
	Vertices   []rendering.Vertex
	Indices    []uint32
	Hash       AssetKey
	Geometry   rendering.SceneResourceRef
	Image      rendering.SceneResourceRef
	Binding    ModelTextureBinding
	Descriptor [6]uint32
	Run        *rendering.SceneDrawRun
	Push       []byte
}
type R41VisibilityPacketFact struct {
	Identity                                          FrameIdentity
	ModelSampleHash, PRE2SampleHash, RibbonSampleHash AssetKey
	Prefix, Sorted                                    []R41VisibilityRow
	Draws                                             []R41VisibilityDrawFact
	PRE2Stats                                         PRE2FrameStats
	RibbonStats                                       RibbonFrameStats
	Queue20, TotalRuns                                int
	ModelStorageBytes                                 uint64
}

// 实际token冻结正文与真实geometry/run关联；不读取之后的Ready状态。
func R41TestInspectPacket(r *Renderer, p rendering.SceneFramePacket, rt *R41VisibilityRuntime) (R41VisibilityPacketFact, error) {
	var out R41VisibilityPacketFact
	f := r.modelFrame
	if f == nil || f.pre2 == nil || len(p.Passes) != 1 {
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
	if progress == nil || !sameIdentity(out.Identity, p.Identity) || out.Identity.SampleSerial != f.sample || out.PRE2SampleHash != f.pre2.hash || out.ModelSampleHash != f.hash {
		return out, ErrConflict
	}
	out.PRE2Stats = f.pre2.stats
	out.Queue20 = len(f.q20)
	out.TotalRuns = len(p.Passes[0].Runs)
	if f.ribbon != nil {
		out.RibbonStats = f.ribbon.stats
		if out.RibbonSampleHash != f.ribbon.hash {
			return out, ErrConflict
		}
	}
	byLabel := map[string]R41VisibilityRow{}
	for _, q := range f.q24 {
		id := ""
		if q.pre2 != nil {
			id = rt.labels[q.pre2.emitter.ModelInstanceID]
		} else if q.ribbon != nil {
			id = "R" + rt.labels[q.ribbon.emitter.ModelInstanceID]
		} else {
			return out, ErrConflict
		}
		if id == "" {
			return out, ErrConflict
		}
		row := R41VisibilityRow{ID: id, Words: q.words}
		byLabel[id] = row
		out.Sorted = append(out.Sorted, row)
	}
	for _, id := range rt.order {
		label := rt.labels[id]
		if row, ok := byLabel[label]; ok {
			out.Prefix = append(out.Prefix, row)
		}
		if row, ok := byLabel["R"+label]; ok {
			out.Prefix = append(out.Prefix, row)
		}
	}
	page, ok := p.Lease.(*modelPageLease)
	if !ok {
		return out, ErrConflict
	}
	for _, storage := range page.page.storage {
		out.ModelStorageBytes += storage.bytes
	}
	for _, d := range f.pre2.draws {
		if !d.collected {
			continue
		}
		v := R41VisibilityDrawFact{ID: rt.labels[d.emitter.ModelInstanceID], Model: d.emitter.ModelInstanceID, Domain: d.emitter.VisibilityDomain, Source: d.source.asset.SourceKey, Definition: d.emitter.DefinitionKey, Emitter: d.emitter, Vertices: append([]rendering.Vertex(nil), d.vertices...), Indices: append([]uint32(nil), d.indices...), Hash: d.hash, Binding: d.binding, Descriptor: [6]uint32(d.descriptor)}
		if len(d.indices) > 0 {
			g, found := page.page.pre2Geometry[d.hash]
			if !found || !g.ref.Valid() {
				return out, ErrConflict
			}
			v.Geometry = g.ref
			for _, run := range p.Passes[0].Runs {
				if r112RunMatches(page.page, run, g.ref, g.first, g.count) {
					if v.Run != nil {
						return out, ErrConflict
					}
					copyRun := run
					v.Run = &copyRun
					if run.VertexCount != uint32(len(d.indices)) || run.PushBytes != 112 || int(run.PushOffset+run.PushBytes) > len(p.Passes[0].Push) {
						return out, ErrConflict
					}
					v.Push = append([]byte(nil), p.Passes[0].Push[run.PushOffset:run.PushOffset+run.PushBytes]...)
				}
			}
			if v.Run == nil {
				return out, ErrConflict
			}
			observer, known := r.resources.(*r29BindingObserver)
			if !known {
				return out, ErrConflict
			}
			binding, known := observer.bindings[v.Run.Bindings]
			if !known {
				return out, ErrConflict
			}
			images := 0
			for _, image := range binding.Images {
				if image.Binding == 1 {
					images++
					v.Image = image.Image
				}
			}
			if images != 1 || v.Image != r.scene.textures[d.binding.Texture] {
				return out, ErrConflict
			}
		}
		out.Draws = append(out.Draws, v)
	}
	return out, nil
}

// 事前独立七表与真正geometry/run全量相等，不以只检查kind代替完整words。
func R41TestCheckGPUOracle(t testing.TB, oracle R41VisibilityGPUOracle, fact R41VisibilityPacketFact, rt *R41VisibilityRuntime) {
	t.Helper()
	e := oracle.Expected
	if oracle.Width != 512 || oracle.Height != 512 || e.Q20 != 0 || e.Q24 != 7 || e.Live != 6 || e.Vertices != 24 || e.Indices != 36 || e.PRE2Runs != 3 || e.GroundRuns != 4 || e.TotalRuns != 7 || e.ModelStorageBytes != 0 || e.ControlPoints != 405 {
		t.Fatal("R41独立期望规模不同")
	}
	prefix := []string{"HG", "HL", "MG", "RMG", "ML", "RML", "N"}
	sorted := []string{"RML", "MG", "RMG", "ML", "HG", "HL", "N"}
	expected := []R41VisibilityRow{{"HG", [6]uint32{2, 0, 0x48400000, 1, 0, 0}}, {"HL", [6]uint32{2, 0, 0x48000000, 2, 0, 0}}, {"MG", [6]uint32{2, 0, 0x48400000, 3, 0, 0}}, {"RMG", [6]uint32{3, 0, 0x48400000, 1, 0, 0}}, {"ML", [6]uint32{2, 0, 0x48400000, 4, 0, 0}}, {"RML", [6]uint32{3, 0, 0x48400000, 2, 0, 0}}, {"N", [6]uint32{2, 1, 0x48000000, 5, 0, 0}}}
	if !reflect.DeepEqual(oracle.Expected.QueuePrefix, prefix) || !reflect.DeepEqual(oracle.Expected.QueueSorted, sorted) || !reflect.DeepEqual(oracle.Expected.FullRows, expected) || !reflect.DeepEqual(fact.Prefix, expected) || len(fact.Sorted) != 7 {
		t.Fatal("R41完整七表/事前独立期望不同", fact.Prefix)
	}
	byID := map[string]R41VisibilityRow{}
	for _, row := range expected {
		byID[row.ID] = row
	}
	for i, row := range fact.Sorted {
		if row != byID[sorted[i]] {
			t.Fatal("R41原shortsort完整行不同", i, row)
		}
	}
	if fact.Queue20 != 0 || fact.TotalRuns != 7 || fact.ModelStorageBytes != 0 || len(fact.Draws) != 5 || fact.PRE2Stats.LiveParticles != 6 || fact.PRE2Stats.Draws != 3 || fact.PRE2Stats.Vertices != 24 || fact.PRE2Stats.Indices != 36 || fact.PRE2Stats.Collected != 5 || fact.PRE2Stats.Accepted != 5 || fact.RibbonStats.Collected != 2 || fact.RibbonStats.Accepted != 2 || fact.RibbonStats.LayerRuns != 0 || fact.RibbonStats.WordIndices != 0 {
		t.Fatal("R41完整包规模错误", fact.PRE2Stats, fact.RibbonStats, fact.TotalRuns, fact.ModelStorageBytes)
	}
	if cost := rt.particles.System.Cost(); cost.PrototypeCount != 3 || cost.ModelCount != 5 || cost.LiveParticles != 6 {
		t.Fatal("R41五view重复物理槽或出生错误", cost)
	}
	objects := map[string]R41VisibilityObject{}
	for _, o := range oracle.Objects {
		objects[o.ID] = o
	}
	runs := 0
	for _, draw := range fact.Draws {
		o, ok := objects[draw.ID]
		if !ok || draw.Domain != o.VisibilityDomain || draw.Emitter.NodeDomain != mdx.ClassicNodeLegacy || len(draw.Emitter.Live) != o.ExpectedLive || draw.Emitter.SourceOrdinal != 0 || draw.Emitter.Generation != 1 || draw.Model != o.ModelInstanceID || draw.Source != rt.assets[draw.Model].SourceKey {
			t.Fatal("R41实际源/域/Live目录不符", draw.ID)
		}
		if len(draw.Vertices) != o.ExpectedLive*4 || len(draw.Indices) != o.ExpectedLive*6 || draw.Emitter.RuntimeFlags&12 != 4 || draw.Binding != r41TextureBinding(0) {
			t.Fatal("R41完整head/纹理数量不符", draw.ID)
		}
		if o.ExpectedLive == 0 {
			if draw.Run != nil || draw.Geometry.Valid() || len(draw.Push) != 0 {
				t.Fatal("R41空Live制造实际run")
			}
			continue
		}
		runs++
		if draw.Run == nil || draw.Run.PushBytes != 112 || len(draw.Push) != 112 || binary.LittleEndian.Uint32(draw.Push[64:]) != 4 || binary.LittleEndian.Uint32(draw.Push[68:]) != 20 {
			t.Fatal("R41实际push/原alpha与flags错误", draw.ID)
		}
		for i, v := range oracle.View.Projection {
			if binary.LittleEndian.Uint32(draw.Push[4*i:]) != math.Float32bits(v) {
				t.Fatal("R41原projection未实际上传")
			}
		}
		for i, l := range draw.Emitter.Live {
			if l.PoolSlot != uint32(8-i) || l.Particle.Stage != 0 || l.Particle.Age < .5 || l.Particle.Age >= 1 {
				t.Fatal("R41原slot/独立age界错误", draw.ID, l)
			}
		}
		for i, v := range draw.Vertices {
			corner := [4][2]float32{{-1, 1}, {-1, -1}, {1, 1}, {1, -1}}[i%4]
			want := [3]float32{o.World[12] + 48*corner[0], o.World[13] + 48*corner[1], -o.World[14]}
			if [3]float32(v.Position) != want || [4]float32(v.Color) != ([4]float32{1, 1, 1, 1}) {
				t.Fatal("R41实际有限quad正文不是事前独立值", draw.ID, i, v.Position, want)
			}
		}
	}
	if runs != 3 {
		t.Fatal("R41实际PRE2 run数量不同", runs)
	}
}

func r41PrepareCase(t testing.TB, c r41VisibilityCase, domain mdx.PRE2VisibilityDomain) (*Renderer, InitialScene, *R41VisibilityRuntime) {
	t.Helper()
	a := R41TestCompileAsset(t, R41VisibilitySource{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: len(c.SourceBase64)}, domain, 50)
	if (a.Ribbon != nil) != c.HasRibbon {
		t.Fatal("R41 raw实际RIBB presence与独立声明不同", c.ID)
	}
	scene := r30Scene(a)
	scene.Textures = append(scene.Textures[:1:1], R41TestTexture())
	r, _ := r13Open(t, scene)
	rt := R41TestNewRuntime(t, scene.DocID, []ModelAsset{a}, []R41VisibilityObject{{ID: "X", Slot: 1, ModelInstanceID: 101, World: identity()}})
	R41TestPublish(t, rt, r, mdx.ClassicTime{Sequence: c.Sequence, FrameMS: c.FrameMS, GlobalElapsedMS: c.GlobalElapsedMS}, .5, false)
	return r, scene, rt
}
func r41CheckLive(t testing.TB, r *Renderer, rt *R41VisibilityRuntime, want int) rendering.SceneFramePacket {
	t.Helper()
	R29TestObserveUVBindings(r)
	in := R41TestInput(t, rt, r)
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal("R41冻结实际FX未被消费", err)
	}
	if r.modelFrame.pre2.stats.LiveParticles != uint64(want) || len(r.modelFrame.pre2.draws) != 1 || len(r.modelFrame.q24) != 1+len(rt.states) {
		t.Fatal("R41完整Live/空记录目录错误", r.modelFrame.pre2.stats, len(r.modelFrame.q24))
	}
	p := r13Freeze(t, r)
	fact, err := R41TestInspectPacket(r, p, rt)
	if err != nil || len(fact.Draws) != 1 || len(fact.Draws[0].Vertices) != want*4 || len(fact.Draws[0].Indices) != want*6 || (fact.Draws[0].Run == nil) != (want == 0) {
		t.Fatal("R41实际head四边形/run未闭合", err, fact.PRE2Stats)
	}
	for i, index := range fact.Draws[0].Indices {
		if index != uint32(i/6*4)+[6]uint32{0, 1, 2, 3, 2, 1}[i%6] {
			t.Fatal("R41原WORD索引被缩改")
		}
	}
	return p
}

func TestR41GamePRE2VisibilityConsumersAndIdentity(t *testing.T) {
	oracle := r41ReadCPUOracle(t)
	t.Run("pure_and_mixed_births_to_quads", func(t *testing.T) {
		for _, id := range []string{"plain_hermite", "mixed_hermite"} {
			c := r41Case(t, oracle, id)
			for _, domain := range []mdx.PRE2VisibilityDomain{mdx.PRE2VisibilityGame, mdx.PRE2VisibilityLegacy} {
				r, _, rt := r41PrepareCase(t, c, domain)
				visible := c.GameVisible
				if domain == mdx.PRE2VisibilityLegacy {
					visible = c.LegacyVisible
				}
				want := 0
				if visible {
					want = 2
				}
				r30FinishFrame(r, r41CheckLive(t, r, rt, want))
			}
		}
	})
	t.Run("single_key_f_reset_and_existing_live_draw", func(t *testing.T) {
		for _, id := range []string{"plain_single", "mixed_single"} {
			c := r41Case(t, oracle, id)
			for _, domain := range []mdx.PRE2VisibilityDomain{mdx.PRE2VisibilityGame, mdx.PRE2VisibilityLegacy} {
				r, _, rt := r41PrepareCase(t, c, domain)
				r30FinishFrame(r, r41CheckLive(t, r, rt, 2))
				R41TestPublish(t, rt, r, mdx.ClassicTime{Sequence: c.Sequence, FrameMS: c.FrameMS, GlobalElapsedMS: c.GlobalElapsedMS}, .5, true)
				want := 4
				if domain == mdx.PRE2VisibilityLegacy && c.HasRibbon {
					want = 2
				}
				r30FinishFrame(r, r41CheckLive(t, r, rt, want))
			}
		}
		for _, id := range []string{"plain_hermite", "mixed_hermite"} {
			c := r41Case(t, oracle, id)
			r, _, rt := r41PrepareCase(t, c, mdx.PRE2VisibilityGame)
			r30FinishFrame(r, r41CheckLive(t, r, rt, 2))
			R41TestPublish(t, rt, r, mdx.ClassicTime{Sequence: c.Sequence, FrameMS: 2, GlobalElapsedMS: c.GlobalElapsedMS}, .25, false)
			r30FinishFrame(r, r41CheckLive(t, r, rt, 2))
		}
	})
	t.Run("visibility_domain_source_and_physical_sharing", func(t *testing.T) {
		c := r41Case(t, oracle, "plain_hermite")
		source := R41VisibilitySource{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format}
		legacy := R41TestCompileAsset(t, source, mdx.PRE2VisibilityLegacy, 50)
		game := R41TestCompileAsset(t, source, mdx.PRE2VisibilityGame, 50)
		var sourceHash LogicalSourceKey
		h := sha256.New()
		h.Write([]byte("game-pre2-visibility-source-v1\x00\x01"))
		h.Write(legacy.SourceKey[:])
		copy(sourceHash[:], h.Sum(nil))
		if legacy.PRE2.Info() != game.PRE2.Info() || legacy.RuntimeSourceKey != game.RuntimeSourceKey || game.SourceKey != sourceHash || legacy.Key != game.Key {
			t.Fatal("R41逻辑策略拆了物理源或PV1协议错误")
		}
		for _, views := range [][]ModelAsset{{legacy, game}, {game, legacy}} {
			s := testScene(9)
			s.Textures = append(s.Textures[:1:1], R41TestTexture())
			s.Models = views
			s.Objects = nil
			r, _ := r13Open(t, s)
			if len(r.scene.models) != 1 || len(r.scene.modelSources) != 2 {
				t.Fatal("R41同raw双域未共享物理槽")
			}
			rt := R41TestNewRuntime(t, s.DocID, views, []R41VisibilityObject{{ID: "A", Slot: 1, ModelInstanceID: 101, World: identity()}, {ID: "B", Slot: 2, ModelInstanceID: 102, World: identity()}})
			if rt.particles.System.Cost().PrototypeCount != 1 || rt.particles.System.Cost().ModelCount != 2 {
				t.Fatal("R41两个view重复物理原型")
			}
		}
		if modelCatalogHash([]ModelAsset{legacy}) == modelCatalogHash([]ModelAsset{game}) {
			t.Fatal("R41策略catalog未分域")
		}
		// 用A独立合法GEOS+PRE2源核PV1只位于原M/S/N最外，物理Shared强门保持。
		var geos r41VisibilityCase
		for _, candidate := range oracle.ConsumerCases {
			if candidate.ID == "geos_hermite" {
				geos = candidate
			}
		}
		if !geos.HasGeometry || !geos.HasPRE2 || len(geos.SourceBase64) == 0 {
			t.Fatal("R41缺实际GEOS配对源")
		}
		o := mdx.ClassicCompileOptions{Format: geos.Format, Target: mdx.ClassicKKWEEditorD3D8}
		full, err := mdx.CompileClassicGameNodeArithmetic(geos.SourceBase64, o)
		if err != nil {
			t.Fatal(err)
		}
		base := LogicalSourceKey{53, 1}
		physical := LogicalSourceKey{53, 2}
		inner := GameClassicNodeSourceKey(GameClassicScalarSourceKey(GameClassicMaterialSourceKey(base)))
		v1 := ModelAsset{Definition: full, PRE2: game.PRE2, RuntimeSourceKey: physical, NodeDomain: mdx.ClassicNodeGameArithmetic, VisibilityDomain: mdx.PRE2VisibilityGame, SourceKey: GamePRE2VisibilitySourceKey(inner)}
		// 配对必须引用同一raw的PRE2，而不能借另一个KP2V样本冒相同物理源。
		v1.PRE2, err = mdx.CompilePRE2Game(geos.SourceBase64, o)
		if err != nil {
			t.Fatal(err)
		}
		compile := []func([]byte, mdx.ClassicCompileOptions) (*mdx.ClassicDefinition, error){func(b []byte, options mdx.ClassicCompileOptions) (*mdx.ClassicDefinition, error) {
			return mdx.CompileClassic(b, options)
		}, func(b []byte, options mdx.ClassicCompileOptions) (*mdx.ClassicDefinition, error) {
			return mdx.CompileClassicGame(b, options, mdx.ClassicMaterialGameD3D9)
		}, mdx.CompileClassicGameScalar}
		for i, fn := range compile {
			d, e := fn(geos.SourceBase64, o)
			if e != nil {
				t.Fatal(e)
			}
			key := base
			if i >= 1 {
				key = GameClassicMaterialSourceKey(key)
			}
			if i >= 2 {
				key = GameClassicScalarSourceKey(key)
			}
			pv0 := ModelAsset{Definition: d, PRE2: v1.PRE2, RuntimeSourceKey: physical, SourceKey: key}
			if d.Info().SharedKey != full.Info().SharedKey || !pairedClassicSourceKeys(v1, pv0) || !pairedClassicSourceKeys(pv0, v1) {
				t.Fatal("R41合法PV1跨域具名边丢失", i)
			}
			wrong := pv0
			wrong.SourceKey[31] ^= 1
			if pairedClassicSourceKeys(v1, wrong) {
				t.Fatal("R41接受任意PV1来源别名")
			}
		}
		same := v1
		same.VisibilityDomain = mdx.PRE2VisibilityLegacy
		same.SourceKey = inner
		if !pairedClassicSourceKeys(v1, same) || !pairedClassicSourceKeys(same, v1) {
			t.Fatal("R41同完整Info直接PV1边丢失")
		}
		twice := v1
		twice.SourceKey = GamePRE2VisibilitySourceKey(v1.SourceKey)
		if pairedClassicSourceKeys(v1, twice) {
			t.Fatal("R41接受重复PV1包装")
		}
		for _, pair := range []struct {
			node       mdx.ClassicNodeDomain
			visibility mdx.PRE2VisibilityDomain
		}{{mdx.ClassicNodeLegacy, mdx.PRE2VisibilityGame}, {mdx.ClassicNodeGameArithmetic, mdx.PRE2VisibilityLegacy}} {
			a := legacy
			a.NodeDomain = pair.node
			a.VisibilityDomain = pair.visibility
			if pair.node == mdx.ClassicNodeGameArithmetic {
				a.SourceKey = GameClassicNodeSourceKey(a.SourceKey)
				// R46起Game节点域要求同源共同姿态；按validateModelSamplers的取法，RIBB优先于PRE2。
				a.NodePose = a.PRE2.NodePoseDefinition()
				if a.Ribbon != nil {
					a.NodePose = a.Ribbon.NodePoseDefinition()
				}
			}
			if pair.visibility == mdx.PRE2VisibilityGame {
				a.SourceKey = GamePRE2VisibilitySourceKey(a.SourceKey)
			}
			s := r30Scene(a)
			s.Textures = append(s.Textures[:1:1], R41TestTexture())
			r, _ := r13Open(t, s)
			rt := R41TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R41VisibilityObject{{ID: "X", Slot: 1, ModelInstanceID: 101, World: identity()}})
			R41TestPublish(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1}, .5, false)
			want := 0
			if pair.visibility == mdx.PRE2VisibilityGame {
				want = 2
			}
			r30FinishFrame(r, r41CheckLive(t, r, rt, want))
		}
	})
	t.Run("snapshot_domain_and_atomic_rejection", func(t *testing.T) {
		c := r41Case(t, oracle, "plain_hermite")
		r, _, rt := r41PrepareCase(t, c, mdx.PRE2VisibilityGame)
		old := r41CheckLive(t, r, rt, 2)
		frame, hash, cost := r.modelFrame, r.modelFrame.pre2.hash, rt.particles.System.Cost()
		// 真实Legacy快照配到实际Game来源，不能靠修改冻结asset或getter副本造失配。
		legacy := R41TestCompileAsset(t, R41VisibilitySource{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format}, mdx.PRE2VisibilityLegacy, 50)
		legacyRT := R41TestNewRuntime(t, r.scene.docID, []ModelAsset{legacy}, []R41VisibilityObject{{ID: "L", Slot: 1, ModelInstanceID: 101, World: identity()}})
		R41TestPublish(t, legacyRT, r, mdx.ClassicTime{Sequence: c.Sequence, FrameMS: c.FrameMS, GlobalElapsedMS: c.GlobalElapsedMS}, .5, false)
		wrong := R41TestInput(t, legacyRT, r)
		wrong.PRE2Bindings = rt
		if err := r.PrepareModelFrame(wrong); !errors.Is(err, ErrConflict) || r.modelFrame != frame || frame.pre2.hash != hash {
			t.Fatal("R41域失配未原子拒绝", err)
		}
		a := rt.assets[101]
		a.VisibilityDomain = mdx.PRE2VisibilityDomain(2)
		if validateModelVisibilityDomain(a) == nil {
			t.Fatal("R41无效enum未拒")
		}
		a.VisibilityDomain = mdx.PRE2VisibilityGame
		a.PRE2 = nil
		if validateModelVisibilityDomain(a) == nil {
			t.Fatal("R41无PRE2错误接纳策略")
		}
		if rt.particles.System.Cost() != cost {
			t.Fatal("R41只重封失败输入改变运行池")
		}
		r30FinishFrame(r, old)
		for _, name := range []string{"ieee_positive", "ieee_nan", "ieee_negative"} {
			cc := r41Case(t, oracle, name)
			rr, _, runtime := r41PrepareCase(t, cc, mdx.PRE2VisibilityGame)
			want := 0
			if cc.GameVisible {
				want = 2
			}
			r30FinishFrame(rr, r41CheckLive(t, rr, runtime, want))
			if !cc.LegacyError {
				lr, _, legacyRT := r41PrepareCase(t, cc, mdx.PRE2VisibilityLegacy)
				legacyWant := 0
				if cc.LegacyVisible {
					legacyWant = 2
				}
				r30FinishFrame(lr, r41CheckLive(t, lr, legacyRT, legacyWant))
				continue
			}
			a := R41TestCompileAsset(t, R41VisibilitySource{ID: cc.ID, SourceBase64: cc.SourceBase64, Format: cc.Format}, mdx.PRE2VisibilityLegacy, 51)
			s := r30Scene(a)
			s.Textures = append(s.Textures[:1:1], R41TestTexture())
			lr, _ := r13Open(t, s)
			legacyRT := R41TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R41VisibilityObject{{ID: "L", Slot: 1, ModelInstanceID: 101, World: identity()}})
			before := legacyRT.particles.System.Cost()
			beforeFrame := lr.modelFrame
			if e := legacyRT.publishOne(t, lr, 101, mdx.ClassicTime{Sequence: cc.Sequence, FrameMS: cc.FrameMS, GlobalElapsedMS: cc.GlobalElapsedMS}, .5, false); e == nil || legacyRT.particles.System.Cost() != before || lr.modelFrame != beforeFrame {
				t.Fatal("R41 Legacy原非finite结果门丢失或污染候选", e)
			}
		}
	})
	t.Run("ordinary_derived_and_offscreen_directory", func(t *testing.T) {
		for _, id := range []string{"plain_default", "mixed_default"} {
			c := r41Case(t, oracle, id)
			r, scene, rt := r41PrepareCase(t, c, mdx.PRE2VisibilityGame)
			r30FinishFrame(r, r41CheckLive(t, r, rt, 2))
			scene.Objects = nil
			derived, _ := r13Open(t, scene)
			in := R41TestInput(t, rt, derived)
			a := rt.assets[101]
			in.PRE2DrawModels = []PRE2ModelIdentity{{101, 1}}
			if a.Ribbon != nil {
				in.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
			}
			in.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: mdx.ClassicTime{Sequence: c.Sequence, FrameMS: c.FrameMS, GlobalElapsedMS: c.GlobalElapsedMS}, Publication: rt.publications[101], DrawOrdinal: 1}}
			if err := derived.PrepareModelFrame(in); err != nil {
				t.Fatal("R41真实派生入口未消费FX", err)
			}
			p := r13Freeze(t, derived)
			if len(derived.scene.derived) != 1 || derived.Status().PRE2.LiveParticles != 2 || len(derived.scene.objects) != 0 {
				t.Fatal("R41派生源侵占普通目录")
			}
			r30FinishFrame(derived, p)
			world := identity()
			world[12] = 100000
			before := r.scene.objects[ObjectID{1, 1}].object
			after := before
			after.World = world
			revision := r.Status().AppliedRevision
			if err := r.Apply(ChangeSet{DocID: scene.DocID, BaseRevision: revision, Revision: revision + 1, Updated: []ObjectUpdate{{Before: before, After: after, ChangeMask: ObjectChangePosition}}}); err != nil {
				t.Fatal(err)
			}
			rt.worlds[101] = world
			R41TestPublish(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1}, 0, true)
			in = R41TestInput(t, rt, r)
			if err := r.PrepareModelFrame(in); err != nil {
				t.Fatal(err)
			}
			if len(r.modelFrame.q24) != 1+len(rt.states) {
				t.Fatal("R41屏外错误删除原前缀")
			}
			r30FinishFrame(r, r13Freeze(t, r))
			if err := rt.particles.System.RetireInstance(rt.particles.Keys[101]); err != nil {
				t.Fatal(err)
			}
			retired := R41TestInput(t, rt, derived)
			emitter, err := retired.PRE2.Emitter(0)
			if err != nil || !emitter.Retired || emitter.VisibilityDomain != mdx.PRE2VisibilityGame || len(emitter.Live) != 2 {
				t.Fatal("R41退休丢冻结策略或实际养尾", err)
			}
			if err = derived.PrepareModelFrame(retired); err != nil {
				t.Fatal("R41退休尾错误要求当前提交", err)
			}
			if derived.Status().PRE2.RetiredEmitters != 1 || derived.Status().PRE2.LiveParticles != 2 || derived.Status().PRE2.Draws != 0 || len(derived.scene.derived) != 0 {
				t.Fatal("R41退休逻辑尾冒当前绘制")
			}
			r30FinishFrame(derived, r13Freeze(t, derived))
		}
	})
	t.Run("warm_old_flight_and_packet_receipt", func(t *testing.T) {
		c := r41Case(t, oracle, "plain_default")
		r, scene, rt := r41PrepareCase(t, c, mdx.PRE2VisibilityGame)
		old := r41CheckLive(t, r, rt, 2)
		fact, err := R41TestInspectPacket(r, old, rt)
		if err != nil {
			t.Fatal(err)
		}
		push := append([]byte(nil), old.Passes[0].Push...)
		draw := fact.Draws[0]
		frozenLive := append([]mdx.PRE2LiveParticle(nil), draw.Emitter.Live...)
		recovery, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		view := r.view
		scene.ModelRecovery = recovery
		scene.FixedShadowState = &shadow
		next, _ := r13Open(t, scene)
		R29TestObserveUVBindings(next)
		if err = next.SetView(view); err != nil {
			t.Fatal(err)
		}
		rt.particles.System, err = rt.particles.System.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		if err = next.PrepareModelFrame(R41TestInput(t, rt, next)); err != nil {
			t.Fatal("R41同策略暖恢复失败", err)
		}
		p := r13Freeze(t, next)
		after, e := R41TestInspectPacket(next, p, rt)
		if e != nil || after.Draws[0].Domain != draw.Domain || !reflect.DeepEqual(after.Draws[0].Emitter.Live, frozenLive) || !reflect.DeepEqual(after.Sorted, fact.Sorted) || !bytes.Equal(push, old.Passes[0].Push) {
			t.Fatal("R41暖恢复丢view/完整字/旧包正文", e)
		}
		r30FinishFrame(next, p)
		completeTestFrame(r, old)
		presentTestFrame(r, old)
		receipt := r.Status().LastPresented
		if receipt == nil || receipt.Identity != fact.Identity || receipt.PRE2SampleHash != fact.PRE2SampleHash || receipt.ModelSampleHash != fact.ModelSampleHash {
			t.Fatal("R41旧完成回执冒新快照")
		}
		old.Lease.Release()
		bad := scene
		bad.Models = append([]ModelAsset(nil), scene.Models...)
		bad.Models[0].VisibilityDomain = mdx.PRE2VisibilityLegacy
		bad.Models[0].SourceKey = LogicalSourceKey{50, 1}
		f := newFakeResources()
		reject := newRenderer(f, 4141)
		reject.camera = f.ref()
		if err = reject.SetView(view); err != nil {
			t.Fatal(err)
		}
		if err = reject.Open(bad); !errors.Is(err, ErrConflict) {
			t.Fatal("R41跨策略catalog错误暖迁移", err)
		}
		if err = reject.Close(); err != nil {
			t.Fatal(err)
		}
	})
}
