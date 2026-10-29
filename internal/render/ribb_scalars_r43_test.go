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
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 原始字和分类来自A事前独立参考；非有限JSON的null不能当float零值。
type r43ScalarVertex struct {
	Position        [3]float32
	PositionBits    [3]*uint32
	PositionClasses [3]string
	UV              [2]float32
	UVBits          [2]uint32
}
type r43ScalarExpected struct {
	Error                                                         string
	Accepted, BeforeTick, Visible, Ready                          bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags, PackedARGB uint32
	WORD                                                          []uint16
	Vertices                                                      []r43ScalarVertex
}
type r43ScalarStep struct {
	TickMS                                          uint32
	IncrementMS, FrameMS                            int32
	World, WorldWar3                                [16]float32
	ExpectedGame, ExpectedLegacy, ExpectedNode1Game r43ScalarExpected
}
type r43ScalarCase struct {
	ID                   string
	SourceBase64         []byte
	Format               mdx.ClassicFormat
	Bytes                int
	HasGeometry, HasPRE2 bool
	Time                 mdx.ClassicTime
	Steps                []r43ScalarStep
}
type r43ScalarCPUOracle struct {
	SchemaVersion int
	ConsumerCases []r43ScalarCase
}
type R43ScalarObject struct {
	ID, Raw                     string
	Slot                        uint32
	ModelInstanceID, Generation uint64
	NodeDomain                  mdx.ClassicNodeDomain
	VisibilityDomain            mdx.PRE2VisibilityDomain
	RibbonVisibilityDomain      mdx.RIBBVisibilityDomain
	RibbonScalarDomain          mdx.RIBBScalarDomain
	World                       [16]float32
	Poses                       []R42VisibilityPose
	Expected                    r43ScalarExpected
	PushWords                   [8]uint32
}
type R43ScalarGPUOracle struct {
	SchemaVersion, Width, Height int
	Policy                       string
	Sources                      map[string]R42VisibilitySource
	Objects                      []R43ScalarObject
	Textures                     []struct {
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
	Time     mdx.ClassicTime
	Expected struct {
		FullRows                                                                                         []R42VisibilityRow
		QueuePrefix, QueueSorted                                                                         []string
		Q20, Q24, Vertices, Indices, RibbonRuns, GroundRuns, TotalRuns, ModelStorageBytes, ControlPoints int
		NondegenerateTriangles, DegenerateTriangles                                                      int
		WORD                                                                                             []uint16
		PushWords                                                                                        map[string][8]uint32
	}
	Controls []R42VisibilityControl
}

func r43ReadCPU(t testing.TB) r43ScalarCPUOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R43_CPU_ORACLE_PATH")
	if path == "" {
		path = filepath.Join("..", "..", "tmp", "r43-game-ribb-scalars-20261029", "a", "cpu-expected-r1.json")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R43缺独立CPU原件", err)
	}
	var o r43ScalarCPUOracle
	if err = json.Unmarshal(raw, &o); err != nil || o.SchemaVersion != 1 || len(o.ConsumerCases) != 16 {
		t.Fatal("R43消费者目录不同", err)
	}
	return o
}
func r43Case(t testing.TB, o r43ScalarCPUOracle, id string) r43ScalarCase {
	t.Helper()
	for _, c := range o.ConsumerCases {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("R43缺具名消费者", id)
	return r43ScalarCase{}
}
func r43Source(c r43ScalarCase) R42VisibilitySource {
	return R42VisibilitySource{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: c.Bytes, HasGeometry: c.HasGeometry, HasPRE2: c.HasPRE2}
}

// RV固定Game；只新增RS执行轴。正式GEOS仍走真实111编译与实际ScalarResult。
func R43TestCompileAsset(t testing.TB, source R42VisibilitySource, scalar mdx.RIBBScalarDomain, key byte, formal bool) ModelAsset {
	t.Helper()
	a := R42TestCompileAsset(t, source, mdx.RIBBVisibilityGame, key, formal)
	a.RibbonScalarDomain = scalar
	if scalar == mdx.RIBBScalarGame {
		a.SourceKey = GameRIBBScalarSourceKey(a.SourceKey)
	}
	return a
}
func R43TestNewRuntime(t testing.TB, doc string, assets []ModelAsset, objects []R43ScalarObject) *R42VisibilityRuntime {
	t.Helper()
	directory := make([]R42VisibilityObject, len(objects))
	for i, o := range objects {
		directory[i] = R42VisibilityObject{ID: o.ID, Raw: o.Raw, Slot: o.Slot, ModelInstanceID: o.ModelInstanceID, Generation: o.Generation, NodeDomain: o.NodeDomain, RibbonVisibilityDomain: o.RibbonVisibilityDomain, World: o.World, Poses: o.Poses}
	}
	return R42TestNewRuntime(t, doc, assets, directory)
}

// 只适配本轮第四域，保原候选、PRE2 opaque hook、真实钟和完整FX重封。
func r43Publish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool, readTick func() (uint32, error)) error {
	t.Helper()
	for _, id := range rt.Order {
		rt.PoseSerial++
		st := r.Status()
		stamp := mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: st.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.PoseSerial, CameraRevision: st.View.Revision}
		a := rt.Assets[id]
		q, err := rt.States[id].QuoteUpdate(1)
		if err != nil {
			return err
		}
		rt.checkPeak(t, q.RuntimePeakUpper, q.FrozenPeakUpper)
		c, err := rt.States[id].BeginUpdate(stamp, q, r16Budget())
		if err != nil {
			return err
		}
		speed, paused := float32(0), false
		play := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
		if reset || rt.Publications[id] == nil {
			play.Sequence = &tm.Sequence
			play.FrameMS = &tm.FrameMS
			play.GlobalElapsedMS = &tm.GlobalElapsedMS
		}
		if err = c.SetPlayback(play); err != nil {
			c.Abort()
			return err
		}
		if err = c.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); err != nil {
			c.Abort()
			return err
		}
		hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}
		if readTick != nil {
			hooks.ReadRibbonTick = readTick
		}
		var particles *mdx.PRE2System
		if rt.PRE2 != nil {
			ps := mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
			particles, err = rt.PRE2.BeginStep(ps)
			if err != nil {
				c.Abort()
				return err
			}
			if a.PRE2 != nil {
				hooks.PublishPRE2Node = func(n *mdx.ModelNodePublication) error {
					return particles.PublishModelNode(mdx.PRE2ModelKey{DocID: rt.Doc, ModelInstanceID: id, Generation: 1}, n)
				}
			}
		}
		err = c.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, RibbonVisibilityDomain: a.RibbonVisibilityDomain, RibbonScalarDomain: a.RibbonScalarDomain, InstanceWorld: war3World(rt.Worlds[id]), Camera: r.view.NativeCamera}, hooks)
		if err != nil {
			c.Abort()
			return err
		}
		state, pub, err := c.Freeze()
		if err != nil {
			c.Abort()
			return err
		}
		rt.States[id], rt.Publications[id] = state, pub
		if particles != nil {
			rt.PRE2 = particles
		}
	}
	return nil
}
func R43TestPublish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool) {
	t.Helper()
	if err := r43Publish(t, rt, r, tm, increment, tick, reset, nil); err != nil {
		t.Fatal("R43真实四域Publish", err)
	}
}
func R43TestInput(t testing.TB, rt *R42VisibilityRuntime, r *Renderer) ModelFrameInput {
	return R42TestInput(t, rt, r)
}

func r43Float(t testing.TB, got float32, bits *uint32, class string) {
	t.Helper()
	switch class {
	case "NaN":
		if !math.IsNaN(float64(got)) {
			t.Fatal("R43预期NaN分类", got)
		}
	case "+Inf":
		if !math.IsInf(float64(got), 1) {
			t.Fatal("R43预期正Inf", got)
		}
	case "-Inf":
		if !math.IsInf(float64(got), -1) {
			t.Fatal("R43预期负Inf", got)
		}
	case "finite":
		if bits == nil || math.Float32bits(got) != *bits {
			t.Fatal("R43有限原字不同", got, bits)
		}
	default:
		t.Fatal("R43原件缺分量分类", class)
	}
}
func r43CheckRing(t testing.TB, s *mdx.RibbonRenderSnapshot, w r43ScalarExpected, emitter int) {
	t.Helper()
	e, err := s.Emitter(emitter)
	if err != nil || e.Head != w.Head || e.Tail != w.Tail || e.IndexCount != w.IndexCount || e.VertexCount != w.VertexCount || e.RuntimeFlags != w.RuntimeFlags || e.PackedARGB != w.PackedARGB || (e.RuntimeFlags&1 != 0) != w.Visible {
		t.Fatal("R43环/ARGB完整目录不同", err, e, w)
	}
	if len(w.Vertices) != int(e.VertexCount) || len(w.WORD) != int(e.IndexCount) {
		t.Fatal("R43独立槽/WORD缺项")
	}
	for i, v := range w.Vertices {
		got, err := s.Vertex(emitter, uint32(i))
		if err != nil {
			t.Fatal(err)
		}
		for k := range got.Position {
			r43Float(t, got.Position[k], v.PositionBits[k], v.PositionClasses[k])
		}
		for k := range got.UV {
			if math.Float32bits(got.UV[k]) != v.UVBits[k] {
				t.Fatal("R43全槽UV原字不同", i, k)
			}
		}
	}
	for i, v := range w.WORD {
		got, err := s.Index(emitter, uint32(i))
		if err != nil || got != v {
			t.Fatal("R43完整WORD片段不同", i, err)
		}
	}
}

type R43ScalarPacketFact struct {
	R42VisibilityPacketFact
	ScalarDomains       []mdx.RIBBScalarDomain
	Pipelines           []rendering.SceneGraphicsPipelineDesc
	MaterialDescriptors [][]byte
}

// Prefix沿R42明确边界：按真实输入目录重组排后的完整行，不是原始pre-sort旁录。
func R43TestInspectPacket(r *Renderer, p rendering.SceneFramePacket, rt *R42VisibilityRuntime) (R43ScalarPacketFact, error) {
	base, err := R42TestInspectPacket(r, p, rt)
	out := R43ScalarPacketFact{R42VisibilityPacketFact: base}
	if err != nil {
		return out, err
	}
	observer, ok := r.resources.(*r42ResourceObserver)
	if !ok {
		return out, ErrConflict
	}
	for _, d := range base.Draws {
		m := r.modelFrame.ribbon.models[derivedModelKey{d.Model, d.Emitter.Generation}]
		if m == nil || m.value.RibbonScalarDomain != m.source.asset.RibbonScalarDomain {
			return out, ErrConflict
		}
		out.ScalarDomains = append(out.ScalarDomains, m.value.RibbonScalarDomain)
		for _, run := range d.Runs {
			p, ok := observer.pipelines[run.Pipeline]
			if !ok {
				return out, ErrConflict
			}
			out.Pipelines = append(out.Pipelines, p)
		}
		for _, draw := range m.draws {
			for _, l := range draw.layers {
				b := l.descriptor.bytes()
				out.MaterialDescriptors = append(out.MaterialDescriptors, append([]byte(nil), b[:]...))
			}
		}
	}
	return out, nil
}
func r43RunConsumer(t testing.TB, c r43ScalarCase, domain mdx.RIBBScalarDomain, formal, derived, hold bool) (*Renderer, InitialScene, *R42VisibilityRuntime, rendering.SceneFramePacket) {
	t.Helper()
	a := R43TestCompileAsset(t, r43Source(c), domain, 60, formal)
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
		R43TestPublish(t, rt, r, tm, step.IncrementMS, step.TickMS, si == 0 || frame != step.FrameMS)
		frame = step.FrameMS
		in := R43TestInput(t, rt, r)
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
		if domain == mdx.RIBBScalarGame {
			want = step.ExpectedGame
		}
		r43CheckRing(t, in.Ribbon, want, 0)
		m, e := in.Ribbon.Model(0)
		if e != nil || m.RibbonScalarDomain != domain || rt.Publications[101].Info().RibbonScalarDomain != domain {
			t.Fatal("R43真实三载体不同标量域", e)
		}
		if e = r.PrepareModelFrame(in); e != nil {
			t.Fatal("R43真实普通/派生消费被拒", c.ID, si, domain, e)
		}
		found := 0
		for _, q := range r.modelFrame.q24 {
			if q.ribbon != nil {
				found++
				if q.words[0] != 3 || q.words[1] != 0 || q.words[3] != 1 || q.words[4] != 0 || q.words[5] != 0 {
					t.Fatal("R43原kind3完整空/非空行身份不同", q.words)
				}
				if len(q.ribbon.indices) != len(want.WORD) || (len(q.ribbon.vertices) != 0) != (want.IndexCount != 0) {
					t.Fatal("R43空strip/全slot消费不同")
				}
			}
		}
		if found != 1 || (a.PRE2 != nil && (r.modelFrame.pre2 == nil || len(r.modelFrame.pre2.draws) != int(a.PRE2.Info().EmitterCount))) {
			t.Fatal("R43混合源目录丢失")
		}
		packet = r13Freeze(t, r)
		fact, err := R43TestInspectPacket(r, packet, rt)
		if err != nil || len(fact.Draws) != 1 || len(fact.Draws[0].Runs) != map[bool]int{false: 0, true: 1}[want.IndexCount != 0] {
			t.Fatal("R43真实run/ref/上传未闭", err)
		}
		r43CheckUploaded(t, fact.Draws[0], want)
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

func r43CheckUploaded(t testing.TB, d R42VisibilityDrawFact, w r43ScalarExpected) {
	t.Helper()
	if w.IndexCount == 0 {
		if len(d.Vertices) != 0 || len(d.Indices) != 0 || len(d.Runs) != 0 || d.Geometry.Valid() {
			t.Fatal("R43空strip制造正文")
		}
		return
	}
	if len(d.UploadedVertices) != len(w.Vertices) || len(d.UploadedIndices) != len(w.WORD) || len(d.Push) != 1 || len(d.Push[0]) != 32 {
		t.Fatal("R43真实全槽/索引/push目录不同")
	}
	order := [3]int{0, 2, 1}
	for i, wv := range w.Vertices {
		v := d.UploadedVertices[i]
		for k, axis := range order {
			r43Float(t, v.Position[k], wv.PositionBits[axis], wv.PositionClasses[axis])
		}
		if [3]float32(v.Normal) != ([3]float32{0, 0, 1}) {
			t.Fatal("R43既有物理槽normal不同", i)
		}
		for k := range wv.UV {
			if math.Float32bits(v.UV0[k]) != wv.UVBits[k] {
				t.Fatal("R43上传UV不同", i, k)
			}
		}
	}
	for i, v := range w.WORD {
		if d.UploadedIndices[i] != uint32(v) {
			t.Fatal("R43WORD零扩或退化项不同", i)
		}
	}
	if binary.LittleEndian.Uint32(d.Push[0]) != w.PackedARGB {
		t.Fatal("R43实际ARGB未到32B push")
	}
}

func TestR43GameRIBBScalarsConsumersAndIdentity(t *testing.T) {
	oracle := r43ReadCPU(t)
	t.Run("scalar_domain_source_and_physical_sharing", func(t *testing.T) {
		for _, id := range []string{"plain_hermite", "mixed_hermite", "geos_hermite", "geos_mixed_hermite"} {
			c := r43Case(t, oracle, id)
			a := R43TestCompileAsset(t, r43Source(c), 1, 60, c.HasGeometry)
			b := R43TestCompileAsset(t, r43Source(c), 0, 60, c.HasGeometry)
			h := sha256.New()
			h.Write([]byte("game-ribb-scalars-source-v3\x00\x01"))
			h.Write(b.SourceKey[:])
			var want LogicalSourceKey
			copy(want[:], h.Sum(nil))
			if a.SourceKey != want || a.Ribbon.Info() != b.Ribbon.Info() || a.RuntimeSourceKey != b.RuntimeSourceKey || a.NodeDomain != b.NodeDomain || a.RibbonVisibilityDomain != b.RibbonVisibilityDomain {
				t.Fatal("R43独立RS1协议或同raw物理轴不同", id)
			}
			for _, order := range [][]ModelAsset{{a, b}, {b, a}} {
				s := r30Scene(order[0])
				s.Models = order
				s.Objects = nil
				s.Textures = append(s.Textures[:1:1], R42TestTexture())
				r, _ := r13Open(t, s)
				x := r.scene.modelSources[modelSourceID{a.Key, a.SourceKey}]
				y := r.scene.modelSources[modelSourceID{b.Key, b.SourceKey}]
				if x == nil || y == nil || x.gpu != y.gpu || len(r.scene.models) != 1 || len(r.scene.modelSources) != 2 || x.asset.RibbonScalarDomain != 1 || y.asset.RibbonScalarDomain != 0 {
					t.Fatal("R43双顺序物理复用污染逻辑RS轴", id)
				}
				rt := R42TestNewRuntime(t, s.DocID, order, []R42VisibilityObject{{ID: "A", Slot: 1, ModelInstanceID: 101, World: c.Steps[0].World}, {ID: "B", Slot: 2, ModelInstanceID: 102, World: c.Steps[0].World}})
				if rt.PrototypeCount != 1 {
					t.Fatal("R43仅逻辑域不同却拆原型")
				}
				if c.HasGeometry && (!pairedClassicSourceKeys(a, b) || !pairedClassicSourceKeys(b, a) || !reflect.DeepEqual(r.scene.modelTokens.geos[a.SourceKey], r.scene.modelTokens.geos[b.SourceKey])) {
					t.Fatal("R43具名RS边未保原GEOS token")
				}
				if !c.HasGeometry && pairedClassicSourceKeys(a, b) {
					t.Fatal("R43 nil Definition获得GEOS alias")
				}
			}
			if modelCatalogHash([]ModelAsset{a}) == modelCatalogHash([]ModelAsset{b}) {
				t.Fatal("R43RS实际域未入原catalog")
			}
			if !c.HasGeometry {
				continue
			}
			legacy := R42TestCompileAsset(t, r43Source(c), 0, 60, false)
			if legacy.RuntimeSourceKey != a.RuntimeSourceKey || legacy.SourceKey != (LogicalSourceKey{60, 1}) {
				t.Fatal("R43具名Legacy比较未沿同一known base", id, legacy.RuntimeSourceKey, legacy.SourceKey)
			}
			if !pairedClassicSourceKeys(a, legacy) || !pairedClassicSourceKeys(legacy, a) {
				t.Fatal("R43正式RS/RV/PV/N/S/M具名边断开", id)
			}
			for _, mutate := range []func(*ModelAsset){func(x *ModelAsset) { x.SourceKey = GameRIBBScalarSourceKey(x.SourceKey) }, func(x *ModelAsset) { x.RuntimeSourceKey[0]++ }, func(x *ModelAsset) { x.RibbonScalarDomain = 2 }, func(x *ModelAsset) { x.Definition = nil }, func(x *ModelAsset) { x.NodeDomain = 0 }} {
				wrong := a
				mutate(&wrong)
				if pairedClassicSourceKeys(wrong, b) || pairedClassicSourceKeys(wrong, legacy) {
					t.Fatal("R43错误身份/额外壳得到alias")
				}
			}
			other := R43TestCompileAsset(t, r43Source(r43Case(t, oracle, "geos_default")), 0, 62, true)
			wrong := a
			wrong.Definition = other.Definition
			wrong.SourceKey = GameRIBBScalarSourceKey(b.SourceKey)
			if pairedClassicSourceKeys(wrong, b) {
				t.Fatal("R43不同Shared得到alias")
			}
			if c.HasPRE2 {
				wrong = a
				wrong.VisibilityDomain = 0
				wrong.SourceKey = GameRIBBScalarSourceKey(GamePRE2VisibilitySourceKey(b.SourceKey))
				if pairedClassicSourceKeys(wrong, b) {
					t.Fatal("R43未知已包RV内插PV得到alias")
				}
			}
		}
	})
	t.Run("height_edges_alpha_full_slots_and_real_runs", func(t *testing.T) {
		c := r43Case(t, oracle, "plain_hermite")
		for _, domain := range []mdx.RIBBScalarDomain{0, 1} {
			r, _, rt, p := r43RunConsumer(t, c, domain, false, false, true)
			f, err := R43TestInspectPacket(r, p, rt)
			if err != nil || len(f.Draws) != 1 {
				t.Fatal(err)
			}
			w := c.Steps[len(c.Steps)-1].ExpectedLegacy
			if domain == 1 {
				w = c.Steps[len(c.Steps)-1].ExpectedGame
			}
			r43CheckUploaded(t, f.Draws[0], w)
			if f.Queue20 != 0 || len(f.Sorted) != 1 || f.Sorted[0].Words[0] != 3 || f.NondegenerateTriangles != 2 || f.DegenerateTriangles != 2 || len(f.ScalarDomains) != 1 || f.ScalarDomains[0] != domain {
				t.Fatal("R43有限面积/完整row/域不同", f.Stats)
			}
			r30FinishFrame(r, p)
		}
	})
	t.Run("presence_pref_and_unchanged_color_slot_visibility", func(t *testing.T) {
		for _, id := range []string{"plain_single", "plain_default"} {
			for _, domain := range []mdx.RIBBScalarDomain{0, 1} {
				r43RunConsumer(t, r43Case(t, oracle, id), domain, false, false, false)
			}
		}
		c := r43Case(t, oracle, "height_hidden_old_tail")
		r, _, rt, p := r43RunConsumer(t, c, 1, false, false, true)
		em, err := R43TestInput(t, rt, r).Ribbon.Emitter(0)
		if err != nil || em.RuntimeFlags&1 != 0 || em.IndexCount != 0 || em.PackedARGB != c.Steps[len(c.Steps)-1].ExpectedGame.PackedARGB || len(r.modelFrame.q24) != 1 {
			t.Fatal("R43隐藏旧尾被误拒或空row消失", err)
		}
		r30FinishFrame(r, p)
	})
	t.Run("snapshot_domains_and_atomic_consumer_boundaries", func(t *testing.T) {
		overrides := r53RenderOracle(t).R43Overrides
		c := r43Case(t, oracle, "plain_default")
		r, _, rt, p := r43RunConsumer(t, c, 1, false, false, true)
		accepted := r.modelFrame
		legacy := R43TestCompileAsset(t, r43Source(c), 0, 60, false)
		ls := R42TestNewRuntime(t, rt.Doc, []ModelAsset{legacy}, []R42VisibilityObject{{ID: "L", Slot: 1, ModelInstanceID: 101, World: rt.Worlds[101]}})
		R43TestPublish(t, ls, r, c.Time, 0, 0, true)
		wrong := R43TestInput(t, ls, r)
		wrong.RibbonBindings = rt
		if err := r.PrepareModelFrame(wrong); !errors.Is(err, ErrConflict) || r.modelFrame != accepted {
			t.Fatal("R43错实际snapshot域未原子拒绝", err)
		}
		bad := rt.Assets[101]
		bad.RibbonScalarDomain = 2
		if validateRibbonAsset(bad) == nil {
			t.Fatal("R43未知RS enum未拒")
		}
		bad.RibbonScalarDomain = 1
		bad.Ribbon = nil
		if validateRibbonAsset(bad) == nil {
			t.Fatal("R43无RIBB新域未拒")
		}
		r30FinishFrame(r, p)
		for _, id := range []string{"plain_alpha_write_error", "mixed_alpha_write_error", "height_ieee"} {
			cc := r43Case(t, oracle, id)
			for _, nodeGame := range []bool{false, true} {
				a := R43TestCompileAsset(t, r43Source(cc), 1, 63, nodeGame)
				if nodeGame {
					a.NodePose = a.Ribbon.NodePoseDefinition()
				}
				s := r30Scene(a)
				s.Textures = append(s.Textures[:1:1], R42TestTexture())
				rr, _ := r13Open(t, s)
				R42TestObserve(rr)
				state := R42TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R42VisibilityObject{{ID: "E", Slot: 1, ModelInstanceID: 101, World: cc.Steps[0].World}})
				oldFrame := cc.Time.FrameMS
				for i, step := range cc.Steps {
					s0 := rr.scene.objects[ObjectID{1, 1}].object
					if !ribbonFloatBitsEqual(s0.World[:], step.World[:]) {
						after := s0
						after.World = step.World
						rev := rr.Status().AppliedRevision
						if e := rr.Apply(ChangeSet{DocID: s.DocID, BaseRevision: rev, Revision: rev + 1, Updated: []ObjectUpdate{{Before: s0, After: after, ChangeMask: ObjectChangePosition}}}); e != nil {
							t.Fatal(e)
						}
					}
					state.Worlds[101] = step.World
					tm := cc.Time
					tm.FrameMS = step.FrameMS
					before, pub, particles := state.States[101], state.Publications[101], state.PRE2
					tickCalls := 0
					err := r43Publish(t, state, rr, tm, step.IncrementMS, step.TickMS, i == 0 || oldFrame != step.FrameMS, func() (uint32, error) { tickCalls++; return step.TickMS, nil })
					oldFrame = step.FrameMS
					w := step.ExpectedGame
					if nodeGame {
						w = step.ExpectedNode1Game
					}
					if current, ok := overrides[id]; ok && i == current.StepIndex {
						if err != nil || tickCalls != current.TickCalls {
							t.Fatal("R53旧源合法alpha写入未继续实际Tick", id, nodeGame, err, tickCalls)
						}
						in := R43TestInput(t, state, rr)
						r53CheckRenderOverride(t, in.Ribbon, current)
						if err = rr.PrepareModelFrame(in); err != nil {
							t.Fatal("R53旧源新环未到真实渲染消费", id, nodeGame, err)
						}
						packet := r13Freeze(t, rr)
						fact, err := R43TestInspectPacket(rr, packet, state)
						if err != nil || len(fact.Draws) != 1 || len(fact.Draws[0].Push) != 1 || len(fact.Draws[0].Push[0]) != 32 || binary.LittleEndian.Uint32(fact.Draws[0].Push[0]) != current.PackedARGB {
							t.Fatal("R53旧源新alpha未到真实packet", id, nodeGame, err)
						}
						r30FinishFrame(rr, packet)
						continue
					}
					if w.Error != "" {
						if !errors.Is(err, mdx.ErrRibbonUnsupported) || !w.BeforeTick || tickCalls != 0 || state.States[101] != before || state.Publications[101] != pub || state.PRE2 != particles {
							t.Fatal("R43受控失败丢旧根/提早Tick/被误接纳", id, nodeGame, i, err, tickCalls)
						}
						// 首失败候选已Abort；不从这份未接纳状态伪造后续F1。
						break
					}
					if err != nil || tickCalls != 1 || !w.Accepted {
						t.Fatal("R43合法RS/Node边界被拒", id, nodeGame, i, err)
					}
					in := R43TestInput(t, state, rr)
					r43CheckRing(t, in.Ribbon, w, 0)
					// 坏几何仅沿既有Node1资格上传；不套仅用于有限面积的R42观察器。
					if id == "height_ieee" && nodeGame {
						if e := rr.PrepareModelFrame(in); e != nil || len(rr.modelFrame.q24) != 1 || rr.modelFrame.q24[0].words[0] != 3 {
							t.Fatal("R43 Node1内部IEEE误删row或拒帧", e)
						}
						packet := r13Freeze(t, rr)
						page := packet.Lease.(*modelPageLease)
						draw := rr.modelFrame.q24[0].ribbon
						if w.IndexCount > 0 {
							up := rr.resources.(*r42ResourceObserver).geometry[page.page.ribbonGeometry[draw.hash].ref]
							fact := R42VisibilityDrawFact{UploadedVertices: up.vertices, UploadedIndices: up.indices}
							// 实际run由完整geometry ref定位，不能假定它在所有ground后的固定槽。
							fact.Push = nil
							for _, run := range packet.Passes[0].Runs {
								if run.Geometry == page.page.ribbonGeometry[draw.hash].ref {
									fact.Push = append(fact.Push, packet.Passes[0].Push[run.PushOffset:run.PushOffset+run.PushBytes])
								}
							}
							r43CheckUploaded(t, fact, w)
						}
						r30FinishFrame(rr, packet)
					}
				}
			}
		}
	})
	t.Run("ordinary_derived_mixed_and_cold_publications", func(t *testing.T) {
		for _, shape := range []string{"plain_", "mixed_", "geos_", "geos_mixed_"} {
			for _, kind := range []string{"hermite", "single", "default"} {
				for _, domain := range []mdx.RIBBScalarDomain{0, 1} {
					c := r43Case(t, oracle, shape+kind)
					r43RunConsumer(t, c, domain, domain == 1, false, false)
					r43RunConsumer(t, c, domain, domain == 1, true, false)
				}
			}
		}
		c := r43Case(t, oracle, "mixed_default")
		a := R43TestCompileAsset(t, r43Source(c), 1, 64, true)
		s := r30Scene(a)
		s.Objects = nil
		s.Textures = append(s.Textures[:1:1], R42TestTexture())
		r, _ := r13Open(t, s)
		rt := R42TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R42VisibilityObject{{ID: "C", Slot: 1, ModelInstanceID: 101, World: c.Steps[0].World}})
		in := R43TestInput(t, rt, r)
		in.Ribbon = nil
		if in.PRE2.EmitterCount() != 0 {
			t.Fatal("R43 pristine冷mixed没有窄省略")
		}
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R43合法未submitted冷010被拒", err)
		}
		accepted := r.modelFrame
		wrong := in
		wrong.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: rt.Worlds[101], Appearance: classicFixtureAppearance(), Publication: rt.Publications[101], DrawOrdinal: 1}}
		wrong.PRE2DrawModels = []PRE2ModelIdentity{{101, 1}}
		wrong.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
		if err := r.PrepareModelFrame(wrong); err == nil || r.modelFrame != accepted {
			t.Fatal("R43缺实际pose却submitted未拒", err)
		}
		R43TestPublish(t, rt, r, c.Time, 250, 250, true)
		bound := R43TestInput(t, rt, r)
		m, err := bound.Ribbon.Model(0)
		if err != nil || m.RibbonScalarDomain != 1 || !rt.Publications[101].Info().PosePublished || bound.PRE2.EmitterCount() != 1 {
			t.Fatal("R43首次真实pose共同绑定不完整", err)
		}
	})
	t.Run("warm_old_flight_and_full_receipt", func(t *testing.T) {
		c := r43Case(t, oracle, "plain_hermite")
		r, s, rt, old := r43RunConsumer(t, c, 1, false, false, true)
		fact, err := R43TestInspectPacket(r, old, rt)
		if err != nil {
			t.Fatal(err)
		}
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		oldVertices := append([]rendering.Vertex(nil), fact.Draws[0].Vertices...)
		recovery, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		s.ModelRecovery = recovery
		s.FixedShadowState = &shadow
		view := r.view
		next, _ := r13Open(t, s)
		R42TestObserve(next)
		if err = next.SetView(view); err != nil {
			t.Fatal(err)
		}
		serial := rt.PoseSerial
		stateBefore := rt.States[101]
		pubBefore := rt.Publications[101]
		infoBefore := pubBefore.Info()
		for id, state := range rt.States {
			rt.States[id] = state.WarmClone()
		}
		if rt.States[101] != stateBefore {
			t.Fatalf("R43 WarmClone替换原state：before=%p after=%p", stateBefore, rt.States[101])
		}
		if rt.Publications[101] != pubBefore {
			t.Fatalf("R43 WarmClone替换原publication：before=%p after=%p", pubBefore, rt.Publications[101])
		}
		// 旧Input以零pose Freeze重封共同头；包装可变，原视觉、clock与最后pose必须保留。
		warmInput := R43TestInput(t, rt, next)
		reframedState, reframedPub := rt.States[101], rt.Publications[101]
		if err = next.PrepareModelFrame(warmInput); err != nil {
			t.Fatal("R43暖重封失败", err)
		}
		p := r13Freeze(t, next)
		after, err := R43TestInspectPacket(next, p, rt)
		if err != nil {
			t.Fatal("R43暖包实际目录旁录失败", err)
		}
		if len(after.Draws) != 1 || len(after.ScalarDomains) != 1 {
			t.Fatalf("R43暖包目录数量：draws=%d domains=%v", len(after.Draws), after.ScalarDomains)
		}
		infoAfter := rt.Publications[101].Info()
		if rt.PoseSerial != serial {
			t.Errorf("R43暖恢复重做pose：before=%d after=%d", serial, rt.PoseSerial)
		}
		if rt.States[101] != reframedState {
			t.Errorf("R43 Prepare/Freeze替换零pose重封state：before=%p after=%p", reframedState, rt.States[101])
		}
		if rt.Publications[101] != reframedPub {
			t.Errorf("R43 Prepare/Freeze替换零pose重封publication：before=%p after=%p", reframedPub, rt.Publications[101])
		}
		if infoAfter.VisualKey != infoBefore.VisualKey {
			t.Errorf("R43暖恢复视觉键不同：before=%x after=%x", infoBefore.VisualKey, infoAfter.VisualKey)
		}
		if infoAfter.ClockDigest != infoBefore.ClockDigest {
			t.Errorf("R43暖恢复推进时钟：before=%x after=%x", infoBefore.ClockDigest, infoAfter.ClockDigest)
		}
		if infoAfter.LastPoseStamp != infoBefore.LastPoseStamp {
			t.Errorf("R43暖恢复改写最后pose：before=%+v after=%+v", infoBefore.LastPoseStamp, infoAfter.LastPoseStamp)
		}
		if infoAfter.NodeDomain != infoBefore.NodeDomain || infoAfter.VisibilityDomain != infoBefore.VisibilityDomain || infoAfter.RibbonVisibilityDomain != infoBefore.RibbonVisibilityDomain || infoAfter.RibbonScalarDomain != infoBefore.RibbonScalarDomain {
			t.Errorf("R43暖恢复发布执行域不同：before=%+v after=%+v", infoBefore, infoAfter)
		}
		if infoAfter.Sequence != infoBefore.Sequence || infoAfter.FrameMS != infoBefore.FrameMS || infoAfter.VisualSequence != infoBefore.VisualSequence || infoAfter.VisualFrameMS != infoBefore.VisualFrameMS || infoAfter.Speed != infoBefore.Speed || infoAfter.Paused != infoBefore.Paused || infoAfter.PreviewGlobalElapsedMS != infoBefore.PreviewGlobalElapsedMS || infoAfter.FullControllerMode != infoBefore.FullControllerMode || infoAfter.PosePublished != infoBefore.PosePublished {
			t.Errorf("R43暖恢复controller/visual字段不同：before=%+v after=%+v", infoBefore, infoAfter)
		}
		if !reflect.DeepEqual(after.Sorted, fact.Sorted) {
			t.Errorf("R43暖恢复完整排序词不同：before=%+v after=%+v", fact.Sorted, after.Sorted)
		}
		if !reflect.DeepEqual(after.Draws[0].Vertices, oldVertices) {
			t.Errorf("R43暖恢复全部顶点不同：before=%+v after=%+v", oldVertices, after.Draws[0].Vertices)
		}
		if !reflect.DeepEqual(after.Draws[0].Push, fact.Draws[0].Push) {
			t.Errorf("R43暖恢复实际run push不同：before=%x after=%x", fact.Draws[0].Push, after.Draws[0].Push)
		}
		if !bytes.Equal(old.Passes[0].Push, oldPush) {
			t.Errorf("R43旧flight完整push被改写：before=%x after=%x", oldPush, old.Passes[0].Push)
		}
		if after.ScalarDomains[0] != mdx.RIBBScalarGame {
			t.Errorf("R43暖恢复实际标量域不同：before=%v after=%v", fact.ScalarDomains, after.ScalarDomains)
		}
		if t.Failed() {
			t.Logf("R43暖恢复实际帧身份：before=%+v after=%+v；state=%p→%p→%p；publication=%p→%p→%p；infoBefore=%+v infoAfter=%+v", fact.Identity, after.Identity, stateBefore, reframedState, rt.States[101], pubBefore, reframedPub, rt.Publications[101], infoBefore, infoAfter)
			t.FailNow()
		}
		r30FinishFrame(next, p)
		completeTestFrame(r, old)
		presentTestFrame(r, old)
		receipt := r.Status().LastPresented
		if receipt == nil || receipt.Identity != fact.Identity || receipt.RibbonSampleHash != fact.RibbonSampleHash || receipt.ModelSampleHash != fact.ModelSampleHash {
			t.Fatal("R43真实完成/Present票据不同")
		}
		old.Lease.Release()
	})
}

// 完整九项/三项旧台架不借用；本轮两项完整行及64B push均只对A冻结原算式。
func R43TestCheckGPUOracle(t testing.TB, o R43ScalarGPUOracle, f R43ScalarPacketFact, rt *R42VisibilityRuntime) {
	t.Helper()
	e := o.Expected
	if o.Width != 512 || o.Height != 512 || len(o.Sources) != 1 || len(o.Objects) != 2 || len(o.Controls) != 6 || e.Q20 != 0 || e.Q24 != 2 || e.Vertices != 40 || e.Indices != 12 || e.RibbonRuns != 2 || e.GroundRuns != 4 || e.TotalRuns != 6 || e.ModelStorageBytes != 0 || e.ControlPoints != 486 || e.NondegenerateTriangles != 4 || e.DegenerateTriangles != 4 {
		t.Fatal("R43独立GPU规模不同")
	}
	labels := []string{"G", "L"}
	if !reflect.DeepEqual(e.QueuePrefix, labels) || !reflect.DeepEqual(e.QueueSorted, labels) || len(e.FullRows) != 2 || !reflect.DeepEqual(f.Prefix, e.FullRows) || !reflect.DeepEqual(f.Sorted, e.FullRows) {
		t.Fatal("R43排后完整6词或按实际输入重组目录不同")
	}
	if f.Queue20 != 0 || f.TotalRuns != 6 || f.ModelStorageBytes != 0 || len(f.Draws) != 2 || len(f.ScalarDomains) != 2 || len(f.Pipelines) != 2 || len(f.MaterialDescriptors) != 2 || f.Stats.Collected != 2 || f.Stats.Accepted != 2 || f.Stats.NonEmptyStrips != 2 || f.Stats.LayerRuns != 2 || f.Stats.Vertices != 40 || f.Stats.WordIndices != 12 || rt.PrototypeCount != 1 || rt.PRE2 != nil {
		t.Fatal("R43实际队列/共享原型/全几何目录不同", f.Stats)
	}
	if f.NondegenerateTriangles != 4 || f.DegenerateTriangles != 4 || len(f.ModelDirectory) != 2 || len(f.OrdinaryInputDirectory) != 2 {
		t.Fatal("R43有限面积或两个实际输入目录不完整")
	}
	if !reflect.DeepEqual(e.WORD, []uint16{0, 1, 2, 3, 4, 5}) || len(e.PushWords) != 2 {
		t.Fatal("R43独立WORD/push原件不同")
	}
	for i, ob := range o.Objects {
		want := [6]uint32{3, 0, 0x4909b400, uint32(i + 1), 0, 0}
		if i == 1 {
			want[2] = 0x4908b400
		}
		if e.FullRows[i].ID != labels[i] || e.FullRows[i].Words != want {
			t.Fatal("R43独立排序词不等事前整数距离算式")
		}
		id := R42VisibilityInputModel{ID: ob.ID, Model: ob.ModelInstanceID, Generation: 1, Asset: rt.Assets[ob.ModelInstanceID].Key, Source: rt.Assets[ob.ModelInstanceID].SourceKey, EmitterFirst: uint32(i), EmitterCount: 1}
		if f.ModelDirectory[i] != id || f.OrdinaryInputDirectory[i] != id {
			t.Fatal("R43快照/普通实际输入目录不同", i)
		}
		d := f.Draws[i]
		w := ob.Expected
		if d.ID != ob.ID || d.Model != ob.ModelInstanceID || d.Source != id.Source || f.ScalarDomains[i] != ob.RibbonScalarDomain || d.Domain != 1 || d.Emitter.NodeIndex != 0 || d.Emitter.SourceOrdinal != 0 || d.Emitter.Head != w.Head || d.Emitter.Tail != w.Tail || d.Emitter.IndexCount != w.IndexCount || d.Emitter.PackedARGB != w.PackedARGB || d.Emitter.RuntimeFlags != w.RuntimeFlags || len(d.Runs) != 1 || !d.TriangleStrip || d.PrimitiveRestart || !d.Image.Valid() {
			t.Fatal("R43实际四域/发射器/有限run身份不同", d.ID)
		}
		r43CheckUploaded(t, d, w)
		push := [8]uint32{0x60ffffff, 4, 5, 1, 1, 0, 0, 0}
		if i == 1 {
			push[0] = 0xffffffff
		}
		if ob.PushWords != push || e.PushWords[ob.ID] != push {
			t.Fatal("R43事前每view32B push不同")
		}
		for k, v := range push {
			if binary.LittleEndian.Uint32(d.Push[0][4*k:]) != v {
				t.Fatal("R43真实完整64B push不同", ob.ID, k)
			}
		}
		p := f.Pipelines[i]
		if len(p.Pipeline.ColorBlendAttachments) != 1 || p.PushBytes != 32 || p.Pipeline.DepthStencil.DepthWriteEnable || p.Pipeline.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || p.Pipeline.Rasterization.CullMode != gpu_enums.CullModeNone {
			t.Fatal("R43实际GX深度/剔除/push管线不同")
		}
		b := p.Pipeline.ColorBlendAttachments[0]
		if !b.BlendEnable || b.SrcColorBlendFactor != gpu_enums.BlendFactorSrcAlpha || b.DstColorBlendFactor != gpu_enums.BlendFactorOneMinusSrcAlpha || b.SrcAlphaBlendFactor != gpu_enums.BlendFactorSrcAlpha || b.DstAlphaBlendFactor != gpu_enums.BlendFactorOneMinusSrcAlpha || b.ColorBlendOp != gpu_enums.BlendOpAdd || b.AlphaBlendOp != gpu_enums.BlendOpAdd || b.ColorWriteMask != gpu_enums.ColorComponentRBit|gpu_enums.ColorComponentGBit|gpu_enums.ColorComponentBBit|gpu_enums.ColorComponentABit {
			t.Fatal("R43实际双通道alpha混合因子不同")
		}
		descriptor := f.MaterialDescriptors[i]
		if len(descriptor) != 24 || binary.LittleEndian.Uint32(descriptor[0:]) != 26 || binary.LittleEndian.Uint32(descriptor[4:]) != 1 || binary.LittleEndian.Uint32(descriptor[8:]) != 0 || binary.LittleEndian.Uint32(descriptor[16:]) != 0 || binary.LittleEndian.Uint32(descriptor[20:]) != 2 {
			t.Fatal("R43实际shading0x31/Filter2描述符不同")
		}
	}
}
