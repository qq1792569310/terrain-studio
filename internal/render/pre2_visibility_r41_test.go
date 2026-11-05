package render

import (
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R41VisibilityObject struct {
	ID, Raw          string
	Slot             uint32
	ModelInstanceID  uint64
	VisibilityDomain mdx.PRE2VisibilityDomain
	World            [16]float32
	ExpectedLive     int
}
type R41VisibilityRow struct {
	ID    string
	Words [6]uint32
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
		v := R41VisibilityDrawFact{ID: rt.labels[d.emitter.ModelInstanceID], Model: d.emitter.ModelInstanceID, Domain: d.emitter.VisibilityDomain, Source: d.source.asset.SourceKey, Definition: d.emitter.DefinitionKey, Emitter: d.emitter, Vertices: r117Expanded(d.vertices), Indices: append([]uint32(nil), d.indices...), Hash: d.hash, Binding: d.binding, Descriptor: [6]uint32(d.descriptor)}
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
