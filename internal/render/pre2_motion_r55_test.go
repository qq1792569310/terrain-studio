package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 独立表由A在执行前冻结；测试只读取原wire和预先计算的粒子正文。
type R55MotionOracle struct {
	SchemaVersion int
	Policy        string
	Sources       map[string]R41VisibilitySource
	World         [16]float32
	Birth         struct {
		DeltaSeconds          float32
		Gravity               float32
		ExpectedParticleWords [8]uint32
		ExpectedPool          int
		ExpectedLive          int
		ExpectedFree          int
		ExpectedPoolSlot      uint32
		ExpectedRuntimeFlags  uint32
		WarmFrames            [3]int32
		WarmDeltas            [3]float32
		AfterNextWords        [8]uint32
	}
}

func R55TestReadCPU(t testing.TB) R55MotionOracle {
	t.Helper()
	path := os.Getenv("R55_MOTION_EXPECTED")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r55-native-pre2-motion-20261030", "a", "cpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R55缺唯一独立CPU预期路径", err)
	}
	body, err := os.ReadFile(path)
	var oracle R55MotionOracle
	if err != nil || json.Unmarshal(body, &oracle) != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r55-native-pre2-motion-independent-r0" {
		t.Fatal("R55独立CPU表无效", err)
	}
	for _, name := range []string{"Plain", "Mixed"} {
		source, ok := oracle.Sources[name]
		if !ok || source.Format != mdx.ClassicBinaryMDX || source.Bytes != len(source.SourceBase64) || !bytes.HasPrefix(source.SourceBase64, []byte("MDLX")) {
			t.Fatal("R55独立wire来源无效", name)
		}
	}
	if len(oracle.Sources) != 2 || oracle.Birth.DeltaSeconds != .5 || oracle.Birth.Gravity != 8 || oracle.Birth.ExpectedParticleWords != ([8]uint32{0, 0, 0, 0, 0, 0, 0x4d000000, 0x3f000000}) || oracle.Birth.AfterNextWords != ([8]uint32{0, 0, 0x4c800000, 0, 0, 0, 0x4d000000, 0x3f800000}) || oracle.Birth.ExpectedPool != 4 || oracle.Birth.ExpectedLive != 1 || oracle.Birth.ExpectedFree != 3 || oracle.Birth.ExpectedPoolSlot != 3 || oracle.Birth.ExpectedRuntimeFlags != 0x846 || oracle.Birth.WarmFrames != ([3]int32{0, 1, 501}) || oracle.Birth.WarmDeltas != ([3]float32{0, .001, .5}) || oracle.World != ([16]float32{0: 1, 5: 1, 10: 1, 14: -67108864, 15: 1}) {
		t.Fatal("R55独立出生条件不符", oracle.Birth, oracle.World)
	}
	return oracle
}

func R55TestParticleWords(p mdx.PRE2Particle) [8]uint32 {
	return [8]uint32{math.Float32bits(p.Position[0]), math.Float32bits(p.Position[1]), math.Float32bits(p.Position[2]), p.Stage, math.Float32bits(p.Velocity[0]), math.Float32bits(p.Velocity[1]), math.Float32bits(p.Velocity[2]), math.Float32bits(p.Age)}
}

// 真实Game节点与PV1按正式顺序包装；物理源和原型仍按现有目录共享。
func R55TestCompileMotionAsset(t testing.TB, source R41VisibilitySource, mixed bool, domain mdx.ClassicNodeDomain) ModelAsset {
	t.Helper()
	var a ModelAsset
	if domain == mdx.ClassicNodeGameArithmetic {
		a = R37TestCompileAsset(t, source.SourceBase64, 155, false, true, mixed)
	} else {
		a = r30Asset(t, source.SourceBase64, 155, false, true, mixed)
	}
	a.VisibilityDomain = mdx.PRE2VisibilityGame
	a.SourceKey = GamePRE2VisibilitySourceKey(a.SourceKey)
	return a
}

// 外部GPU测试只借原R41系统做一次全局Step，不暴露产品写粒子入口。
func R55TestGlobalStep(t testing.TB, rt *R41VisibilityRuntime, seconds float32) {
	t.Helper()
	rt.particles.Step(t, seconds)
}

// 在首个全局Step前后按实际计数封印；不能套用R41固定StepSerial=1的演示头。
func r55BeginParticles(t testing.TB, rt *R41VisibilityRuntime, r *Renderer) (*mdx.PRE2System, mdx.PRE2ClockStamp) {
	t.Helper()
	stamp := r41ParticleStamp(rt.stamp(r))
	stamp.StepSerial = rt.particles.StepSerial
	particles, err := rt.particles.System.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	return particles, stamp
}

func r55PublishPlain(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, time mdx.ClassicTime, delta float32, preF bool) {
	t.Helper()
	id := rt.order[0]
	rt.pose++
	particles, _ := r55BeginParticles(t, rt, r)
	a := rt.assets[id]
	if err := particles.PublishParams(rt.particles.Keys[id], mdx.PRE2PublishInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, VisibilityPreF: preF, Time: time, ModelWorld: war3World(rt.worlds[id]), Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: delta}}}); err != nil {
		t.Fatal("R55纯效果真实发布失败", err)
	}
	rt.particles.System, rt.global = particles, time.GlobalElapsedMS
}

// mixed使用真实候选、正播放倍率和opaque node回调；不手填node token。
func r55PublishMixed(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, increment int32) {
	t.Helper()
	id := rt.order[0]
	rt.pose++
	stamp := rt.stamp(r)
	particles, _ := r55BeginParticles(t, rt, r)
	quote, err := rt.states[id].QuoteUpdate(1)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := rt.states[id].BeginUpdate(stamp, quote, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	defer candidate.Abort()
	speed, paused := float32(1), false
	play := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
	if rt.publications[id] == nil {
		sequence, frame, global := int32(0), int32(0), uint32(0)
		play.Sequence, play.FrameMS, play.GlobalElapsedMS = &sequence, &frame, &global
	}
	if err = candidate.SetPlayback(play); err != nil {
		t.Fatal(err)
	}
	if err = candidate.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); err != nil {
		t.Fatal(err)
	}
	a := rt.assets[id]
	hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }, PublishPRE2Node: func(node *mdx.ModelNodePublication) error {
		return particles.PublishModelNode(rt.particles.Keys[id], node)
	}}
	if err = candidate.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, InstanceWorld: war3World(rt.worlds[id]), Camera: r.view.NativeCamera}, hooks); err != nil {
		t.Fatal(err)
	}
	state, publication, err := candidate.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	if publication.Info().Speed != 1 || publication.Info().NodeDomain != a.NodeDomain || publication.Info().VisibilityDomain != a.VisibilityDomain {
		t.Fatal("R55共同publication丢失实际倍率或域")
	}
	rt.states[id], rt.publications[id], rt.particles.System = state, publication, particles
	rt.global = publication.Info().PreviewGlobalElapsedMS
}

// 首次零发布、正发布、全局清门、目标正发布各恰一次。
func R55TestWarmMotion(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, mixed bool) {
	t.Helper()
	check := func(mask, want uint32) {
		particles, stamp := r55BeginParticles(t, rt, r)
		rt.particles.System = particles
		snapshot, err := particles.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
		if err != nil {
			t.Fatal(err)
		}
		emitter, err := snapshot.Emitter(0)
		if err != nil || emitter.RuntimeFlags&mask != want || len(emitter.Live) != 0 {
			t.Fatal("R55冷门顺序或预热出生错误", err, emitter.RuntimeFlags, len(emitter.Live))
		}
	}
	if mixed {
		r55PublishMixed(t, rt, r, 0)
		check(0x880, 0x80)
		r55PublishMixed(t, rt, r, 1)
		check(0x8c0, 0x8c0)
		R55TestGlobalStep(t, rt, .001)
		check(0x8c0, 0x800)
		r55PublishMixed(t, rt, r, 500)
	} else {
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 0}, 0, false)
		check(0x880, 0x80)
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1, GlobalElapsedMS: 1}, .001, true)
		check(0x8c0, 0x8c0)
		R55TestGlobalStep(t, rt, .001)
		check(0x8c0, 0x800)
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 501, GlobalElapsedMS: 501}, .5, true)
	}
}

func r55Fixture(t testing.TB, oracle R55MotionOracle, mixed bool, domain mdx.ClassicNodeDomain) (*Renderer, *fakeResources, InitialScene, *R41VisibilityRuntime) {
	t.Helper()
	name := "Plain"
	if mixed {
		name = "Mixed"
	}
	a := R55TestCompileMotionAsset(t, oracle.Sources[name], mixed, domain)
	s := r30Scene(a)
	s.Objects[0].World = war3World(oracle.World)
	r, f := r13Open(t, s)
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R41VisibilityObject{{ID: "R55", Slot: 1, ModelInstanceID: 101, World: s.Objects[0].World}})
	R55TestWarmMotion(t, rt, r, mixed)
	return r, f, s, rt
}

func r55PreparePacket(t testing.TB, r *Renderer, rt *R41VisibilityRuntime, oracle R55MotionOracle) (rendering.SceneFramePacket, R41VisibilityPacketFact) {
	t.Helper()
	in := R41TestInput(t, rt, r)
	// R41旧夹具只封粒子／带状stamp；Game共同姿态还须将同一发布序交给renderer。
	in.PosePublishSerial = rt.pose
	a := rt.assets[101]
	if a.Ribbon != nil && a.NodeDomain == mdx.ClassicNodeGameArithmetic {
		pub := rt.publications[101]
		if pub == nil || pub.NodePose() == nil || a.NodePose == nil || in.Ribbon == nil || in.PRE2 == nil {
			t.Fatal("R55混合Game缺真实共同姿态或冻结快照")
		}
		pose, ribbon, particles := pub.NodePose().Info(), in.Ribbon.Info(), in.PRE2.Info()
		if !pose.Published || pose.DefinitionKey != a.NodePose.Info().Key || pose.SourceSHA != a.NodePose.Info().SourceSHA || pose.NodeDomain != a.NodeDomain || pose.Key.DocID != in.DocID || pose.Key.ModelInstanceID != 101 || pose.Key.Generation != 1 || pose.PosePublishSerial != in.PosePublishSerial || ribbon.PosePublishSerial != in.PosePublishSerial || particles.PosePublishSerial != in.PosePublishSerial || pose.SampleSerial != in.SampleSerial || ribbon.SampleSerial != in.SampleSerial || particles.SampleSerial != in.SampleSerial {
			t.Fatal("R55混合Game姿态／粒子／带状不是同源同事件")
		}
	}
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal("R55真实系统快照未被接纳", err)
	}
	p := r13Freeze(t, r)
	fact, err := R41TestInspectPacket(r, p, rt)
	if err != nil || len(fact.Draws) != 1 {
		t.Fatal("R55实际packet身份或发射器目录", err, fact)
	}
	draw := fact.Draws[0]
	if draw.Model != 101 || draw.Emitter.SourceOrdinal != 0 || draw.Emitter.Generation != 1 || draw.Source != rt.assets[101].SourceKey || draw.Emitter.RuntimeFlags != oracle.Birth.ExpectedRuntimeFlags || len(draw.Emitter.Live) != 1 || draw.Emitter.Live[0].PoolSlot != oracle.Birth.ExpectedPoolSlot || R55TestParticleWords(draw.Emitter.Live[0].Particle) != oracle.Birth.ExpectedParticleWords || len(draw.Vertices) != 4 || !reflect.DeepEqual(draw.Indices, []uint32{0, 1, 2, 3, 2, 1}) || draw.Run == nil || !draw.Geometry.Valid() || fact.PRE2Stats.LiveParticles != 1 {
		t.Fatal("R55实际粒子／完整quad／run不符", draw, fact.PRE2Stats)
	}
	if rt.particles.System.Cost().AllocatedParticles != uint64(oracle.Birth.ExpectedPool) || rt.particles.System.Cost().LiveParticles != uint64(oracle.Birth.ExpectedLive) {
		t.Fatal("R55实际池容量或存活数量不符", rt.particles.System.Cost())
	}
	want := [4][3]float32{{-.5, .5, -1000}, {-.5, -.5, -1000}, {.5, .5, -1000}, {.5, -.5, -1000}}
	for i, v := range draw.Vertices {
		if [3]float32(v.Position) != want[i] || [4]float32(v.Color) != ([4]float32{1, 1, 1, 1}) {
			t.Fatal("R55独立固定视角quad不同", i, v)
		}
	}
	return p, fact
}

type r55WrongBinding struct{}

func (r55WrongBinding) ResolvePRE2Binding(uint64) (AssetKey, LogicalSourceKey, error) {
	return AssetKey{255}, LogicalSourceKey{255}, nil
}

func TestR55PRE2MotionConsumersAndIdentity(t *testing.T) {
	oracle := R55TestReadCPU(t)
	t.Run("actual_birth_to_packet_plain_and_mixed", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			for _, domain := range []mdx.ClassicNodeDomain{mdx.ClassicNodeLegacy, mdx.ClassicNodeGameArithmetic} {
				t.Logf("R55真实通路 mixed=%t nodeDomain=%d", mixed, domain)
				r, _, _, rt := r55Fixture(t, oracle, mixed, domain)
				p, fact := r55PreparePacket(t, r, rt, oracle)
				if fact.Draws[0].Emitter.NodeDomain != domain || fact.Draws[0].Domain != mdx.PRE2VisibilityGame {
					t.Fatal("R55运动结果借用了节点或可见性策略", domain)
				}
				if mixed && (rt.publications[101] == nil || rt.publications[101].Info().VisualFrameMS != 501) {
					t.Fatal("R55混合链缺真实正倍率publication")
				}
				r30FinishFrame(r, p)
				if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity != fact.Identity || receipt.PRE2SampleHash != fact.PRE2SampleHash {
					t.Fatal("R55完成回执不是同一个粒子packet")
				}
			}
		}
	})
	t.Run("legacy_motion_ieee_and_input_separation", func(t *testing.T) {
		source := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r55.blp",}}` + r13EmitterMDL(0, "Unshaded,", "Blend", 1, 0) + `PivotPoints 1 {{0,0,0},}`
		source = strings.Replace(source, "static Speed 0, static Variation 0, static Latitude 0, static Gravity 0,", "static Speed 3.4028234663852886e38, static Variation 0, static Latitude 0, static Gravity 3.4028234663852886e38,", 1)
		source = strings.Replace(source, "LifeSpan 10, static EmissionRate 16,", "LifeSpan 2, static EmissionRate 2,", 1)
		d, err := mdx.CompilePRE2([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		a := ModelAsset{Key: AssetKey{156}, SourceKey: LogicalSourceKey{156, 1}, RuntimeSourceKey: LogicalSourceKey{156, 2}, PRE2: d, PRE2Textures: []PRE2TextureBinding{{SourceOrdinal: 0, Binding: ModelTextureBinding{TextureID: 0, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2}}}}
		s := r30Scene(a)
		s.Objects[0].World = war3World([16]float32{0: -1, 5: 1, 10: -1, 15: 1})
		r, _ := r13Open(t, s)
		rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
		rt.Publish(t, 101, s.Objects[0].World, 0, 0)
		rt.Publish(t, 101, s.Objects[0].World, .001, 1)
		rt.Step(t, .001)
		rt.Publish(t, 101, s.Objects[0].World, .5, 501)
		in := rt.Input(t, r)
		e, err := in.PRE2.Emitter(0)
		if err != nil || e.NodeDomain != mdx.ClassicNodeLegacy || len(e.Live) != 1 || !math.IsInf(float64(e.Live[0].Particle.Velocity[2]), -1) || !finite(e.Live[0].Particle.Position[2]) || !finite(e.Live[0].Particle.Age) {
			t.Fatal("有限源未产生可消费的Legacy运动IEEE", err, e)
		}
		e.Live[0].Particle.Age = float32(math.NaN())
		copyAgain, err := in.PRE2.Emitter(0)
		if err != nil || !finite(copyAgain.Live[0].Particle.Age) {
			t.Fatal("getter副本写回opaque快照", err)
		}
		if err = r.PrepareModelFrame(in); err != nil {
			t.Fatal("Legacy可信速度IEEE错误拒绝", err)
		}
		p := r13Freeze(t, r)
		if len(r.modelFrame.pre2.draws) != 1 || len(r.modelFrame.pre2.draws[0].vertices) != 4 || len(r.modelFrame.q24) != 1 {
			t.Fatal("IEEE粒子未到完整packet")
		}
		r30FinishFrame(r, p)
		badWorld := [16]float32{0: 1, 5: 1, 10: 1, 15: 1}
		badWorld[0] = float32(math.NaN())
		if err = rt.System.PublishParams(rt.Keys[101], mdx.PRE2PublishInput{ModelWorld: badWorld, Camera: classicFixtureCamera(), Time: mdx.ClassicTime{Sequence: -1}, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: .5}}}); err == nil {
			t.Fatal("运动IEEE错误放宽外部WORLD")
		}
		badView := testView()
		badView.Revision++
		badView.NativeCamera.Eye[0] = float32(math.NaN())
		if err = r.SetView(badView); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("运动IEEE错误放宽外部相机", err)
		}
	})
	t.Run("old_flight_warm_and_budget", func(t *testing.T) {
		r, f, _, rt := r55Fixture(t, oracle, false, mdx.ClassicNodeGameArithmetic)
		old, fact := r55PreparePacket(t, r, rt, oracle)
		oldFrame, oldDraw := r.modelFrame, fact.Draws[0]
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		oldVertices := append([]rendering.Vertex(nil), f.geometry[oldDraw.Geometry].vertices...)
		cost := rt.particles.System.Cost()
		warm, err := rt.particles.System.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		rt.particles.System = warm
		if err = r.PrepareModelFrame(R41TestInput(t, rt, r)); err != nil || rt.particles.System.Cost() != cost || !reflect.DeepEqual(r.modelFrame.pre2.draws[0].emitter.Live, oldDraw.Emitter.Live) {
			t.Fatal("暖重封改变已出生粒子或预算", err)
		}
		R41TestPublish(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1001, GlobalElapsedMS: 1001}, .5, true)
		if err = r.PrepareModelFrame(R41TestInput(t, rt, r)); err != nil {
			t.Fatal(err)
		}
		if live := r.modelFrame.pre2.draws[0].emitter.Live; len(live) != 1 || R55TestParticleWords(live[0].Particle) != oracle.Birth.AfterNextWords {
			t.Fatal("旧flight之后的真实存量粒子运动不符", live)
		}
		next := r13Freeze(t, r)
		if r.modelFrame.pre2.hash == oldFrame.pre2.hash || !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldVertices, f.geometry[oldDraw.Geometry].vertices) {
			t.Fatal("新运动样本覆盖旧flight")
		}
		if _, retired := f.retired[oldDraw.Geometry]; retired {
			t.Fatal("旧flight未完成就退休")
		}
		before := r.modelFrame
		r.modelPages = append(r.modelPages, &modelPacketPage{busy: true, pre2Bytes: pre2PayloadByteLimit})
		if err = r.PrepareModelFrame(R41TestInput(t, rt, r)); err == nil || r.modelFrame != before {
			t.Fatal("旧flight预算拒绝未保持原帧", err)
		}
		r.modelPages = r.modelPages[:len(r.modelPages)-1]
		completeTestFrame(r, old)
		presentTestFrame(r, old)
		if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity != fact.Identity || receipt.PRE2SampleHash != fact.PRE2SampleHash {
			t.Fatal("旧flight完成票据错认新样本")
		}
		old.Lease.Release()
		r30FinishFrame(r, next)
	})
	t.Run("failed_source_identity_and_atomicity", func(t *testing.T) {
		r, _, _, rt := r55Fixture(t, oracle, false, mdx.ClassicNodeGameArithmetic)
		old, _ := r55PreparePacket(t, r, rt, oracle)
		frame, digest, cost := r.modelFrame, r.modelFrame.pre2.hash, rt.particles.System.Cost()
		for _, mutate := range []func(*ModelFrameInput){
			func(in *ModelFrameInput) { in.PRE2Bindings = r55WrongBinding{} },
			func(in *ModelFrameInput) { in.PRE2ObjectInstances = map[ObjectID]uint64{{1, 1}: 102} },
			func(in *ModelFrameInput) { in.PRE2DrawModels = []PRE2ModelIdentity{{101, 2}} },
		} {
			bad := R41TestInput(t, rt, r)
			mutate(&bad)
			if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != frame || frame.pre2.hash != digest || rt.particles.System.Cost() != cost {
				t.Fatal("错误来源／代未原子拒绝", err)
			}
		}
		r30FinishFrame(r, old)
	})
}
