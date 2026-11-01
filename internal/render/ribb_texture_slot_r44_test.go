package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 数值正文来自A独立冻结；复用旧全槽DTO，不增加生产证明接口。
type R44TextureSlotExpected struct {
	r43ScalarExpected
	TextureSlot uint32
	TrackCache  [6]int
}
type r44SlotStep struct {
	TickMS                                          uint32
	IncrementMS, FrameMS                            int32
	World, WorldWar3                                [16]float32
	ExpectedGame, ExpectedLegacy, ExpectedNode1Game R44TextureSlotExpected
}
type r44SlotCase struct {
	ID                   string
	SourceBase64         []byte
	Format               mdx.ClassicFormat
	Bytes                int
	HasGeometry, HasPRE2 bool
	Time                 mdx.ClassicTime
	Rows, Columns        uint32
	Life                 float32
	Steps                []r44SlotStep
}
type r44SlotCPUOracle struct {
	SchemaVersion, Revision int
	Policy                  string
	ConsumerCases           []r44SlotCase
}
type R44TextureSlotObject struct {
	ID, Raw                     string
	Slot                        uint32
	ModelInstanceID, Generation uint64
	NodeDomain                  mdx.ClassicNodeDomain
	VisibilityDomain            mdx.PRE2VisibilityDomain
	RibbonVisibilityDomain      mdx.RIBBVisibilityDomain
	RibbonScalarDomain          mdx.RIBBScalarDomain
	RibbonTextureSlotDomain     mdx.RIBBTextureSlotDomain
	World                       [16]float32
	Poses                       []R42VisibilityPose
	Expected                    R44TextureSlotExpected
	PushWords                   [8]uint32
}
type R44TextureAtlas struct {
	Path          string
	Width, Height int
	RGBA64        []byte
}
type R44TextureSlotGPUOracle struct {
	SchemaVersion, Width, Height int
	Policy                       string
	Sources                      map[string]R42VisibilitySource
	Objects                      []R44TextureSlotObject
	Atlas                        R44TextureAtlas
	View                         struct {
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

func r44ReadCPU(t testing.TB) r44SlotCPUOracle {
	t.Helper()
	p := os.Getenv("TERRAIN_V3_R44_CPU_ORACLE_PATH")
	if p == "" {
		p = filepath.Join("..", "..", "tmp", "r44-game-ribb-krtx-20261029", "a", "cpu-expected-r1.json")
	}
	st, err := os.Stat(p)
	if err != nil || st.Size() != 1552209 || st.ModTime().UnixNano() != 1793279290783732400 {
		t.Fatal("R44独立CPU-r1来源不同", err)
	}
	b, err := os.ReadFile(p)
	var o r44SlotCPUOracle
	if err != nil || json.Unmarshal(b, &o) != nil || o.SchemaVersion != 1 || o.Revision != 1 || o.Policy != "r44-game-ribb-texture-slot-independent-r0" || len(o.ConsumerCases) != 12 {
		t.Fatal("R44独立12项消费者不同", err)
	}
	return o
}
func r44Case(t testing.TB, o r44SlotCPUOracle, id string) r44SlotCase {
	t.Helper()
	for _, c := range o.ConsumerCases {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("R44冻结消费者缺项", id)
	return r44SlotCase{}
}
func r44Source(c r44SlotCase) R42VisibilitySource {
	return R42VisibilitySource{ID: c.ID, SourceBase64: c.SourceBase64, Format: c.Format, Bytes: c.Bytes, HasGeometry: c.HasGeometry, HasPRE2: c.HasPRE2}
}

// 此函数只构造审定夹具输入；不能拿它计算纹理或UV期望。
func r44AtlasPixels() []byte {
	out := make([]byte, 0, 64)
	for _, row := range [][4]byte{{255, 0, 0, 255}, {0, 0, 255, 255}, {0, 0, 255, 255}, {255, 0, 0, 255}} {
		for col := 0; col < 4; col++ {
			out = append(out, row[:]...)
		}
	}
	return out
}
func R44TestTexture(rgba []byte) TextureAsset {
	a := R42TestTexture()
	a.Levels = append(a.Levels[:0:0], a.Levels...)
	a.Levels[0].Width, a.Levels[0].Height = 4, 4
	a.Levels[0].Pixels = append([]byte(nil), rgba...)
	return a
}
func R44TestTextureSampler(t testing.TB, a TextureAsset) rendering.TextureSamplerOptions {
	t.Helper()
	levels, options, err := modelTextureOptions(a)
	if err != nil || len(levels) != 1 || levels[0].Width != 4 || levels[0].Height != 4 || !bytes.Equal(levels[0].Pixels, a.Levels[0].Pixels) {
		t.Fatal("R44实际纹理采样输入不同", err)
	}
	return options
}
func R44TestCompileAsset(t testing.TB, s R42VisibilitySource, domain mdx.RIBBTextureSlotDomain, key byte, formal bool) ModelAsset {
	t.Helper()
	a := R43TestCompileAsset(t, s, mdx.RIBBScalarGame, key, formal)
	a.RibbonTextureSlotDomain = domain
	if domain == mdx.RIBBTextureSlotGame {
		a.SourceKey = GameRIBBTextureSlotSourceKey(a.SourceKey)
	}
	for _, r := range a.Ribbon.TextureRequirements() {
		if r.Source.Path != "R44\\atlas.tga" || r.RawSamplerFlags != 0 {
			t.Fatal("R44实际raw TEXS不同", r.Source.Path, r.RawSamplerFlags)
		}
	}
	return a
}
func R44TestNewRuntime(t testing.TB, doc string, assets []ModelAsset, objects []R44TextureSlotObject) *R42VisibilityRuntime {
	t.Helper()
	list := make([]R42VisibilityObject, len(objects))
	for i, o := range objects {
		list[i] = R42VisibilityObject{ID: o.ID, Raw: o.Raw, Slot: o.Slot, ModelInstanceID: o.ModelInstanceID, Generation: o.Generation, NodeDomain: o.NodeDomain, RibbonVisibilityDomain: o.RibbonVisibilityDomain, World: o.World, Poses: o.Poses}
	}
	return R42TestNewRuntime(t, doc, assets, list)
}

// 只适配本轮第五域，保原候选、PRE2 opaque hook、真实钟和完整FX重封。
func r44Publish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool, readTick func() (uint32, error)) error {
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
		err = c.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, RibbonVisibilityDomain: a.RibbonVisibilityDomain, RibbonScalarDomain: a.RibbonScalarDomain, RibbonTextureSlotDomain: a.RibbonTextureSlotDomain, InstanceWorld: war3World(rt.Worlds[id]), Camera: r.view.NativeCamera}, hooks)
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
func R44TestPublish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool) {
	t.Helper()
	if err := r44Publish(t, rt, r, tm, increment, tick, reset, nil); err != nil {
		t.Fatal("R44真实五域Publish", err)
	}
}
func R44TestInput(t testing.TB, rt *R42VisibilityRuntime, r *Renderer) ModelFrameInput {
	return R42TestInput(t, rt, r)
}

func r44RunConsumer(t testing.TB, c r44SlotCase, domain mdx.RIBBTextureSlotDomain, formal, derived, hold bool) (*Renderer, InitialScene, *R42VisibilityRuntime, rendering.SceneFramePacket) {
	t.Helper()
	a := R44TestCompileAsset(t, r44Source(c), domain, 60, formal)
	scene := r30Scene(a)
	scene.Textures = append(scene.Textures[:1:1], R44TestTexture(r44AtlasPixels()))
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
		R44TestPublish(t, rt, r, tm, step.IncrementMS, step.TickMS, si == 0 || frame != step.FrameMS)
		frame = step.FrameMS
		in := R44TestInput(t, rt, r)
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
		if domain == mdx.RIBBTextureSlotGame {
			want = step.ExpectedGame
		}
		r43CheckRing(t, in.Ribbon, want.r43ScalarExpected, 0)
		m, e := in.Ribbon.Model(0)
		if e != nil || m.RibbonTextureSlotDomain != domain || rt.Publications[101].Info().RibbonTextureSlotDomain != domain {
			t.Fatal("R44真实三载体不同图集槽域", e)
		}
		if e = r.PrepareModelFrame(in); e != nil {
			t.Fatal("R44真实普通/派生消费被拒", c.ID, si, domain, e)
		}
		found := 0
		for _, q := range r.modelFrame.q24 {
			if q.ribbon != nil {
				found++
				if q.words[0] != 3 || q.words[1] != 0 || q.words[3] != 1 || q.words[4] != 0 || q.words[5] != 0 {
					t.Fatal("R44原kind3完整空/非空行身份不同", q.words)
				}
				if len(q.ribbon.indices) != len(want.WORD) || (len(q.ribbon.vertices) != 0) != (want.IndexCount != 0) {
					t.Fatal("R44空strip/全slot消费不同")
				}
			}
		}
		if found != 1 || (a.PRE2 != nil && (r.modelFrame.pre2 == nil || len(r.modelFrame.pre2.draws) != int(a.PRE2.Info().EmitterCount))) {
			t.Fatal("R44混合源目录丢失")
		}
		packet = r13Freeze(t, r)
		fact, err := R44TestInspectPacket(r, packet, rt)
		if err != nil || len(fact.Draws) != 1 || len(fact.Draws[0].Runs) != map[bool]int{false: 0, true: 1}[want.IndexCount != 0] {
			t.Fatal("R44真实run/ref/上传未闭", err)
		}
		r43CheckUploaded(t, fact.Draws[0], want.r43ScalarExpected)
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

// Prefix仅按实际输入目录重组排后完整行；不假称pre-sort旁录。
type R44TextureSlotPacketFact struct {
	R43ScalarPacketFact
	TextureSlotDomains []mdx.RIBBTextureSlotDomain
	TextureTokens      []uint32
	TextureImage       rendering.SceneResourceRef
	ShaderCodeOmitted  bool
}

func R44TestInspectPacket(r *Renderer, p rendering.SceneFramePacket, rt *R42VisibilityRuntime) (R44TextureSlotPacketFact, error) {
	base, err := R43TestInspectPacket(r, p, rt)
	out := R44TextureSlotPacketFact{R43ScalarPacketFact: base, TextureImage: r.scene.textures[AssetKey{200}], ShaderCodeOmitted: true}
	if err != nil {
		return out, err
	}
	out.Pipelines = append([]rendering.SceneGraphicsPipelineDesc(nil), base.Pipelines...)
	for i := range out.Pipelines {
		out.Pipelines[i].VertexSPV = nil
		out.Pipelines[i].FragmentSPV = nil
	}
	for _, d := range base.Draws {
		m := r.modelFrame.ribbon.models[derivedModelKey{d.Model, d.Emitter.Generation}]
		if m == nil || m.value.RibbonTextureSlotDomain != m.source.asset.RibbonTextureSlotDomain || d.Image.Valid() && d.Image != out.TextureImage {
			return out, ErrConflict
		}
		out.TextureSlotDomains = append(out.TextureSlotDomains, m.value.RibbonTextureSlotDomain)
		if len(m.source.asset.RibbonTextures) != 1 {
			return out, ErrConflict
		}
		token, ok := r.scene.modelTokens.textures[m.source.asset.RibbonTextures[0].Binding.SourceKey]
		if !ok || token == 0 {
			return out, ErrConflict
		}
		out.TextureTokens = append(out.TextureTokens, token)
	}
	return out, nil
}
func TestR44GameRIBBTextureSlotConsumersAndIdentity(t *testing.T) {
	oracle := r44ReadCPU(t)
	t.Run("texture_slot_domain_source_and_physical_sharing", func(t *testing.T) {
		// 只锁R44两轴落在Definition前的原padding；总尺寸随后续轮次加字段而变，不再锁定。
		if unsafe.Offsetof(ModelAsset{}.NodeDomain) != 99 || unsafe.Offsetof(ModelAsset{}.RibbonTextureSlotDomain) != 100 || unsafe.Offsetof(ModelAsset{}.Definition) != 104 {
			t.Fatal("R44 ModelAsset新轴没有使用原padding")
		}
		for _, id := range []string{"plain_mode1", "mixed_mode1", "geos_mode1", "geos_mixed_mode1"} {
			c := r44Case(t, oracle, id)
			a := R44TestCompileAsset(t, r44Source(c), 1, 60, c.HasGeometry)
			b := R44TestCompileAsset(t, r44Source(c), 0, 60, c.HasGeometry)
			h := sha256.New()
			h.Write([]byte("game-ribb-texture-slot-source-v1\x00\x01"))
			h.Write(b.SourceKey[:])
			var want LogicalSourceKey
			copy(want[:], h.Sum(nil))
			if a.SourceKey != want || a.Ribbon.Info() != b.Ribbon.Info() || a.RuntimeSourceKey != b.RuntimeSourceKey || a.NodeDomain != b.NodeDomain || a.RibbonVisibilityDomain != b.RibbonVisibilityDomain {
				t.Fatal("R44独立RT1协议或同raw物理轴不同", id)
			}
			for _, order := range [][]ModelAsset{{a, b}, {b, a}} {
				s := r30Scene(order[0])
				s.Models = order
				s.Objects = nil
				s.Textures = append(s.Textures[:1:1], R44TestTexture(r44AtlasPixels()))
				r, _ := r13Open(t, s)
				x := r.scene.modelSources[modelSourceID{a.Key, a.SourceKey}]
				y := r.scene.modelSources[modelSourceID{b.Key, b.SourceKey}]
				if x == nil || y == nil || x.gpu != y.gpu || len(r.scene.models) != 1 || len(r.scene.modelSources) != 2 || x.asset.RibbonTextureSlotDomain != 1 || y.asset.RibbonTextureSlotDomain != 0 {
					t.Fatal("R44双顺序物理复用污染逻辑RT轴", id)
				}
				rt := R42TestNewRuntime(t, s.DocID, order, []R42VisibilityObject{{ID: "A", Slot: 1, ModelInstanceID: 101, World: c.Steps[0].World}, {ID: "B", Slot: 2, ModelInstanceID: 102, World: c.Steps[0].World}})
				if rt.PrototypeCount != 1 {
					t.Fatal("R44仅逻辑域不同却拆原型")
				}
				if c.HasGeometry && (!pairedClassicSourceKeys(a, b) || !pairedClassicSourceKeys(b, a) || !reflect.DeepEqual(r.scene.modelTokens.geos[a.SourceKey], r.scene.modelTokens.geos[b.SourceKey])) {
					t.Fatal("R44具名RT边未保原GEOS token")
				}
				if !c.HasGeometry && pairedClassicSourceKeys(a, b) {
					t.Fatal("R44 nil Definition获得GEOS alias")
				}
			}
			if modelCatalogHash([]ModelAsset{a}) == modelCatalogHash([]ModelAsset{b}) {
				t.Fatal("R44RT实际域未入原catalog")
			}
			// 只隔离既有hasher的新属性，不冒无外壳来源的公开登记。
			fieldOnly := b
			fieldOnly.RibbonTextureSlotDomain = mdx.RIBBTextureSlotGame
			if modelCatalogHash([]ModelAsset{fieldOnly}) == modelCatalogHash([]ModelAsset{b}) {
				t.Fatal("R44 catalog仅靠SourceKey变化而漏实际RT段")
			}
			if !c.HasGeometry {
				continue
			}
			legacy := R42TestCompileAsset(t, r44Source(c), 0, 60, false)
			if legacy.RuntimeSourceKey != a.RuntimeSourceKey || legacy.SourceKey != (LogicalSourceKey{60, 1}) {
				t.Fatal("R44具名Legacy比较未沿同一known base", id, legacy.RuntimeSourceKey, legacy.SourceKey)
			}
			if !pairedClassicSourceKeys(a, legacy) || !pairedClassicSourceKeys(legacy, a) {
				t.Fatal("R44正式RT/RS/RV/PV/N/S/M具名边断开", id)
			}
			if !c.HasPRE2 {
				badA, badB := a, b
				badA.VisibilityDomain, badB.VisibilityDomain = mdx.PRE2VisibilityGame, mdx.PRE2VisibilityGame
				badA.SourceKey = GameRIBBTextureSlotSourceKey(badB.SourceKey)
				if pairedClassicSourceKeys(badA, badB) || pairedClassicSourceKeys(badB, badA) {
					t.Fatal("R44无实际PRE2的伪PV元数据得到RT alias")
				}
			}
			for _, mutate := range []func(*ModelAsset){func(x *ModelAsset) { x.SourceKey = GameRIBBTextureSlotSourceKey(x.SourceKey) }, func(x *ModelAsset) { x.RuntimeSourceKey[0]++ }, func(x *ModelAsset) { x.RibbonTextureSlotDomain = 2 }, func(x *ModelAsset) { x.RibbonScalarDomain = 2 }, func(x *ModelAsset) { x.Definition = nil }, func(x *ModelAsset) { x.NodeDomain = 0 }} {
				wrong := a
				mutate(&wrong)
				if pairedClassicSourceKeys(wrong, b) || pairedClassicSourceKeys(wrong, legacy) {
					t.Fatal("R44错误身份/额外壳得到alias")
				}
			}
			other := R44TestCompileAsset(t, r44Source(r44Case(t, oracle, "geos_default")), 0, 62, true)
			wrong := a
			wrong.Definition = other.Definition
			wrong.SourceKey = GameRIBBTextureSlotSourceKey(b.SourceKey)
			if pairedClassicSourceKeys(wrong, b) {
				t.Fatal("R44不同Shared得到alias")
			}
			if c.HasPRE2 {
				wrong = a
				wrong.VisibilityDomain = 0
				wrong.SourceKey = GameRIBBTextureSlotSourceKey(GamePRE2VisibilitySourceKey(b.SourceKey))
				if pairedClassicSourceKeys(wrong, b) {
					t.Fatal("R44未知已包RV内插PV得到alias")
				}
			}
		}
	})
	t.Run("mode1_dword_to_uv_full_slots_and_real_runs", func(t *testing.T) {
		c := r44Case(t, oracle, "plain_mode1")
		for _, domain := range []mdx.RIBBTextureSlotDomain{0, 1} {
			r, _, rt, p := r44RunConsumer(t, c, domain, false, false, true)
			f, err := R44TestInspectPacket(r, p, rt)
			if err != nil || len(f.Draws) != 1 || len(f.TextureSlotDomains) != 1 || f.TextureSlotDomains[0] != domain || f.ScalarDomains[0] != mdx.RIBBScalarGame || f.Queue20 != 0 || len(f.Sorted) != 1 || f.Sorted[0].Words[0] != 3 || f.NondegenerateTriangles != 2 || f.DegenerateTriangles != 2 {
				t.Fatal("R44真实DWORD/全slot/strip消费不同", err)
			}
			w := c.Steps[len(c.Steps)-1].ExpectedLegacy
			if domain == 1 {
				w = c.Steps[len(c.Steps)-1].ExpectedGame
			}
			r43CheckUploaded(t, f.Draws[0], w.r43ScalarExpected)
			draw := r.modelFrame.q24[0].ribbon
			pub := rt.Publications[101].Info().Digest
			if ribbonDrawHash(draw, pub, mdx.RIBBVisibilityGame, mdx.RIBBScalarGame, mdx.RIBBTextureSlotGame) == ribbonDrawHash(draw, pub, mdx.RIBBVisibilityGame, mdx.RIBBScalarGame, mdx.RIBBTextureSlotLegacy) {
				t.Fatal("R44 draw遗漏仅Game的新RT段")
			}
			r30FinishFrame(r, p)
		}
	})
	t.Run("presence_pref_hints_and_unsigned_grid_boundaries", func(t *testing.T) {
		for _, id := range []string{"plain_single", "plain_default"} {
			c := r44Case(t, oracle, id)
			if id == "plain_single" && (c.Rows != 3 || c.Columns != 1 || c.Steps[0].ExpectedGame.TextureSlot != 0x01000001) {
				t.Fatal("R44独立r1公开大q/non-dyadic夹具不同")
			}
			for _, domain := range []mdx.RIBBTextureSlotDomain{0, 1} {
				r44RunConsumer(t, c, domain, false, false, false)
			}
		}
		c := r44Case(t, oracle, "plain_single")
		if reflect.DeepEqual(c.Steps[2].ExpectedGame.Vertices[0].UVBits, c.Steps[2].ExpectedLegacy.Vertices[0].UVBits) {
			t.Fatal("R44事前大q两域应有已冻UV差异")
		}
	})
	t.Run("snapshot_domain_and_atomic_source_rejection", func(t *testing.T) {
		c := r44Case(t, oracle, "plain_default")
		r, _, rt, p := r44RunConsumer(t, c, 1, false, false, true)
		accepted := r.modelFrame
		legacy := R44TestCompileAsset(t, r44Source(c), 0, 60, false)
		ls := R42TestNewRuntime(t, rt.Doc, []ModelAsset{legacy}, []R42VisibilityObject{{ID: "L", Slot: 1, ModelInstanceID: 101, World: rt.Worlds[101]}})
		R44TestPublish(t, ls, r, c.Time, 0, 0, true)
		wrong := R44TestInput(t, ls, r)
		wrong.RibbonBindings = rt
		wrong.RibbonDrawModels = []RibbonModelIdentity{}
		if err := r.PrepareModelFrame(wrong); !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), "实际图集槽域") || r.modelFrame != accepted {
			t.Fatal("R44不eligible实际错轴未提前原子拒", err)
		}
		wrongPub := R44TestInput(t, rt, r)
		wrongPub.ModelPublications = ls
		if err := r.PrepareModelFrame(wrongPub); !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), "共同publication图集槽域") || r.modelFrame != accepted {
			t.Fatal("R44实际publication错轴未原子拒", err)
		}
		bad := rt.Assets[101]
		bad.RibbonTextureSlotDomain = 2
		if validateRibbonAsset(bad) == nil {
			t.Fatal("R44坏RT枚举未早拒")
		}
		bad.RibbonTextureSlotDomain = 1
		bad.Ribbon = nil
		if validateRibbonAsset(bad) == nil {
			t.Fatal("R44无RIBB新RT未早拒")
		}
		r30FinishFrame(r, p)
	})
	t.Run("ordinary_derived_mixed_and_cold_publications", func(t *testing.T) {
		for _, shape := range []string{"plain_", "geos_", "mixed_", "geos_mixed_"} {
			for _, kind := range []string{"mode1", "single", "default"} {
				for _, domain := range []mdx.RIBBTextureSlotDomain{0, 1} {
					c := r44Case(t, oracle, shape+kind)
					r44RunConsumer(t, c, domain, domain == 1, false, false)
					r44RunConsumer(t, c, domain, domain == 1, true, false)
				}
			}
		}
		c := r44Case(t, oracle, "mixed_default")
		a := R44TestCompileAsset(t, r44Source(c), 1, 64, true)
		s := r30Scene(a)
		s.Objects = nil
		s.Textures = append(s.Textures[:1:1], R44TestTexture(r44AtlasPixels()))
		r, _ := r13Open(t, s)
		rt := R42TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R42VisibilityObject{{ID: "C", Slot: 1, ModelInstanceID: 101, World: c.Steps[0].World}})
		in := R44TestInput(t, rt, r)
		in.Ribbon = nil
		if in.PRE2.EmitterCount() != 0 {
			t.Fatal("R44冷mixed未沿原窄省")
		}
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R44合法冷010误拒", err)
		}
		accepted := r.modelFrame
		wrong := in
		wrong.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: rt.Worlds[101], Appearance: classicFixtureAppearance(), Publication: rt.Publications[101], DrawOrdinal: 1}}
		wrong.PRE2DrawModels = []PRE2ModelIdentity{{101, 1}}
		wrong.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
		if err := r.PrepareModelFrame(wrong); err == nil || r.modelFrame != accepted {
			t.Fatal("R44未pose冷项被冒submitted")
		}
		R44TestPublish(t, rt, r, c.Time, 250, 250, true)
		bound := R44TestInput(t, rt, r)
		m, err := bound.Ribbon.Model(0)
		if err != nil || m.RibbonTextureSlotDomain != 1 || !rt.Publications[101].Info().PosePublished || bound.PRE2.EmitterCount() != 1 {
			t.Fatal("R44首次真实pose五域绑定缺失", err)
		}
	})
	t.Run("warm_old_flight_and_full_receipt", func(t *testing.T) {
		c := r44Case(t, oracle, "plain_mode1")
		r, s, rt, old := r44RunConsumer(t, c, 1, false, false, true)
		fact, err := R44TestInspectPacket(r, old, rt)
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
			t.Fatalf("R44 WarmClone替换原state：before=%p after=%p", stateBefore, rt.States[101])
		}
		if rt.Publications[101] != pubBefore {
			t.Fatalf("R44 WarmClone替换原publication：before=%p after=%p", pubBefore, rt.Publications[101])
		}
		// 旧Input以零pose Freeze重封共同头；包装可变，原视觉、clock与最后pose必须保留。
		warmInput := R44TestInput(t, rt, next)
		reframedState, reframedPub := rt.States[101], rt.Publications[101]
		if err = next.PrepareModelFrame(warmInput); err != nil {
			t.Fatal("R44暖重封失败", err)
		}
		p := r13Freeze(t, next)
		after, err := R44TestInspectPacket(next, p, rt)
		if err != nil {
			t.Fatal("R44暖包实际目录旁录失败", err)
		}
		if len(after.Draws) != 1 || len(after.TextureSlotDomains) != 1 {
			t.Fatalf("R44暖包目录数量：draws=%d domains=%v", len(after.Draws), after.TextureSlotDomains)
		}
		infoAfter := rt.Publications[101].Info()
		if rt.PoseSerial != serial {
			t.Errorf("R44暖恢复重做pose：before=%d after=%d", serial, rt.PoseSerial)
		}
		if rt.States[101] != reframedState {
			t.Errorf("R44 Prepare/Freeze替换零pose重封state：before=%p after=%p", reframedState, rt.States[101])
		}
		if rt.Publications[101] != reframedPub {
			t.Errorf("R44 Prepare/Freeze替换零pose重封publication：before=%p after=%p", reframedPub, rt.Publications[101])
		}
		if infoAfter.VisualKey != infoBefore.VisualKey {
			t.Errorf("R44暖恢复视觉键不同：before=%x after=%x", infoBefore.VisualKey, infoAfter.VisualKey)
		}
		if infoAfter.ClockDigest != infoBefore.ClockDigest {
			t.Errorf("R44暖恢复推进时钟：before=%x after=%x", infoBefore.ClockDigest, infoAfter.ClockDigest)
		}
		if infoAfter.LastPoseStamp != infoBefore.LastPoseStamp {
			t.Errorf("R44暖恢复改写最后pose：before=%+v after=%+v", infoBefore.LastPoseStamp, infoAfter.LastPoseStamp)
		}
		if infoAfter.RibbonTextureSlotDomain != infoBefore.RibbonTextureSlotDomain || infoAfter.NodeDomain != infoBefore.NodeDomain || infoAfter.VisibilityDomain != infoBefore.VisibilityDomain || infoAfter.RibbonVisibilityDomain != infoBefore.RibbonVisibilityDomain || infoAfter.RibbonScalarDomain != infoBefore.RibbonScalarDomain {
			t.Errorf("R44暖恢复发布执行域不同：before=%+v after=%+v", infoBefore, infoAfter)
		}
		if infoAfter.Sequence != infoBefore.Sequence || infoAfter.FrameMS != infoBefore.FrameMS || infoAfter.VisualSequence != infoBefore.VisualSequence || infoAfter.VisualFrameMS != infoBefore.VisualFrameMS || infoAfter.Speed != infoBefore.Speed || infoAfter.Paused != infoBefore.Paused || infoAfter.PreviewGlobalElapsedMS != infoBefore.PreviewGlobalElapsedMS || infoAfter.FullControllerMode != infoBefore.FullControllerMode || infoAfter.PosePublished != infoBefore.PosePublished {
			t.Errorf("R44暖恢复controller/visual字段不同：before=%+v after=%+v", infoBefore, infoAfter)
		}
		if !reflect.DeepEqual(after.Sorted, fact.Sorted) {
			t.Errorf("R44暖恢复完整排序词不同：before=%+v after=%+v", fact.Sorted, after.Sorted)
		}
		if !reflect.DeepEqual(after.Draws[0].Vertices, oldVertices) {
			t.Errorf("R44暖恢复全部顶点不同：before=%+v after=%+v", oldVertices, after.Draws[0].Vertices)
		}
		if !reflect.DeepEqual(after.Draws[0].Push, fact.Draws[0].Push) {
			t.Errorf("R44暖恢复实际run push不同：before=%x after=%x", fact.Draws[0].Push, after.Draws[0].Push)
		}
		if !bytes.Equal(old.Passes[0].Push, oldPush) {
			t.Errorf("R44旧flight完整push被改写：before=%x after=%x", oldPush, old.Passes[0].Push)
		}
		if after.TextureSlotDomains[0] != mdx.RIBBTextureSlotGame {
			t.Errorf("R44暖恢复实际图集槽域不同：before=%v after=%v", fact.TextureSlotDomains, after.TextureSlotDomains)
		}
		if t.Failed() {
			t.Logf("R44暖恢复实际帧身份：before=%+v after=%+v；state=%p→%p→%p；publication=%p→%p→%p；infoBefore=%+v infoAfter=%+v", fact.Identity, after.Identity, stateBefore, reframedState, rt.States[101], pubBefore, reframedPub, rt.Publications[101], infoBefore, infoAfter)
			t.FailNow()
		}
		r30FinishFrame(next, p)
		completeTestFrame(r, old)
		presentTestFrame(r, old)
		receipt := r.Status().LastPresented
		if receipt == nil || receipt.Identity != fact.Identity || receipt.RibbonSampleHash != fact.RibbonSampleHash || receipt.ModelSampleHash != fact.ModelSampleHash {
			t.Fatal("R44真实完成/Present票据不同")
		}
		old.Lease.Release()
	})
}
func R44TestCheckGPUOracle(t testing.TB, o R44TextureSlotGPUOracle, f R44TextureSlotPacketFact, rt *R42VisibilityRuntime) {
	t.Helper()
	e := o.Expected
	if o.Width != 512 || o.Height != 512 || len(o.Sources) != 1 || len(o.Objects) != 2 || len(o.Controls) != 2 || e.Q20 != 0 || e.Q24 != 2 || e.Vertices != 40 || e.Indices != 12 || e.RibbonRuns != 2 || e.GroundRuns != 4 || e.TotalRuns != 6 || e.ModelStorageBytes != 0 || e.ControlPoints != 162 || e.NondegenerateTriangles != 4 || e.DegenerateTriangles != 4 {
		t.Fatal("R44独立GPU规模不同")
	}
	labels := []string{"G", "L"}
	if !reflect.DeepEqual(e.QueuePrefix, labels) || !reflect.DeepEqual(e.QueueSorted, labels) || len(e.FullRows) != 2 || !reflect.DeepEqual(f.Prefix, e.FullRows) || !reflect.DeepEqual(f.Sorted, e.FullRows) {
		t.Fatal("R44排后完整6词或按实际输入重组目录不同")
	}
	if f.Queue20 != 0 || f.TotalRuns != 6 || f.ModelStorageBytes != 0 || len(f.Draws) != 2 || len(f.ScalarDomains) != 2 || len(f.TextureSlotDomains) != 2 || len(f.Pipelines) != 2 || len(f.MaterialDescriptors) != 2 || f.Stats.Collected != 2 || f.Stats.Accepted != 2 || f.Stats.NonEmptyStrips != 2 || f.Stats.LayerRuns != 2 || f.Stats.Vertices != 40 || f.Stats.WordIndices != 12 || rt.PrototypeCount != 1 || rt.PRE2 != nil {
		t.Fatal("R44实际队列/共享原型/全几何目录不同", f.Stats)
	}
	if f.NondegenerateTriangles != 4 || f.DegenerateTriangles != 4 || len(f.ModelDirectory) != 2 || len(f.OrdinaryInputDirectory) != 2 {
		t.Fatal("R44有限面积或两个实际输入目录不完整")
	}
	if !reflect.DeepEqual(e.WORD, []uint16{0, 1, 2, 3, 4, 5}) || len(e.PushWords) != 2 {
		t.Fatal("R44独立WORD/push原件不同")
	}
	for i, ob := range o.Objects {
		want := [6]uint32{3, 0, 0x4909b400, uint32(i + 1), 0, 0}
		if i == 1 {
			want[2] = 0x4908b400
		}
		if e.FullRows[i].ID != labels[i] || e.FullRows[i].Words != want {
			t.Fatal("R44独立排序词不等事前整数距离算式")
		}
		id := R42VisibilityInputModel{ID: ob.ID, Model: ob.ModelInstanceID, Generation: 1, Asset: rt.Assets[ob.ModelInstanceID].Key, Source: rt.Assets[ob.ModelInstanceID].SourceKey, EmitterFirst: uint32(i), EmitterCount: 1}
		if f.ModelDirectory[i] != id || f.OrdinaryInputDirectory[i] != id {
			t.Fatal("R44快照/普通实际输入目录不同", i)
		}
		d := f.Draws[i]
		w := ob.Expected
		if d.ID != ob.ID || d.Model != ob.ModelInstanceID || d.Source != id.Source || f.ScalarDomains[i] != ob.RibbonScalarDomain || f.TextureSlotDomains[i] != ob.RibbonTextureSlotDomain || d.Domain != 1 || d.Emitter.NodeIndex != 0 || d.Emitter.SourceOrdinal != 0 || d.Emitter.Head != w.Head || d.Emitter.Tail != w.Tail || d.Emitter.IndexCount != w.IndexCount || d.Emitter.PackedARGB != w.PackedARGB || d.Emitter.RuntimeFlags != w.RuntimeFlags || len(d.Runs) != 1 || !d.TriangleStrip || d.PrimitiveRestart || !d.Image.Valid() {
			t.Fatal("R44实际五域/发射器/有限run身份不同", d.ID)
		}
		r43CheckUploaded(t, d, w.r43ScalarExpected)
		push := [8]uint32{0xffffffff, 256, 13, 1, 1, 0, 0, 0}
		if ob.PushWords != push || e.PushWords[ob.ID] != push {
			t.Fatal("R44事前每view32B push不同")
		}
		for k, v := range push {
			if binary.LittleEndian.Uint32(d.Push[0][4*k:]) != v {
				t.Fatal("R44真实完整64B push不同", ob.ID, k)
			}
		}
		p := f.Pipelines[i]
		if len(p.Pipeline.ColorBlendAttachments) != 1 || p.PushBytes != 32 || !p.Pipeline.DepthStencil.DepthWriteEnable || p.Pipeline.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || p.Pipeline.Rasterization.CullMode != gpu_enums.CullModeNone {
			t.Fatal("R44实际GX深度/剔除/push管线不同")
		}
		b := p.Pipeline.ColorBlendAttachments[0]
		if b.BlendEnable || b.SrcColorBlendFactor != gpu_enums.BlendFactorOne || b.DstColorBlendFactor != gpu_enums.BlendFactorZero || b.SrcAlphaBlendFactor != gpu_enums.BlendFactorOne || b.DstAlphaBlendFactor != gpu_enums.BlendFactorZero || b.ColorBlendOp != gpu_enums.BlendOpAdd || b.AlphaBlendOp != gpu_enums.BlendOpAdd || b.ColorWriteMask != gpu_enums.ColorComponentRBit|gpu_enums.ColorComponentGBit|gpu_enums.ColorComponentBBit|gpu_enums.ColorComponentABit {
			t.Fatal("R44实际opaque双通道因子不同")
		}
		descriptor := f.MaterialDescriptors[i]
		if len(f.TextureTokens) != 2 || len(descriptor) != 24 || binary.LittleEndian.Uint32(descriptor[12:]) != f.TextureTokens[i] || binary.LittleEndian.Uint32(descriptor[0:]) != 18 || binary.LittleEndian.Uint32(descriptor[4:]) != 1 || binary.LittleEndian.Uint32(descriptor[8:]) != 0 || binary.LittleEndian.Uint32(descriptor[16:]) != 0 || binary.LittleEndian.Uint32(descriptor[20:]) != 0 {
			t.Fatal("R44实际shading0x31/Filter0描述符不同")
		}
	}
}
