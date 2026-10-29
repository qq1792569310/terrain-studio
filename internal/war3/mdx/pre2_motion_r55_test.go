package mdx

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
)

type r55MotionSource struct {
	SourceBase64 []byte
	Format       ClassicFormat
	Bytes        int
}

type r55MotionCase struct {
	Group, ID               string
	BeforeWords, AfterWords [8]uint32
	GravityBits, DeltaBits  uint32
	Classes                 [8]string
}

type r55MotionOracle struct {
	SchemaVersion int
	Policy        string
	Sources       map[string]r55MotionSource
	World         [16]float32
	CoreCases     []r55MotionCase
	Birth         struct {
		DeltaSeconds, Gravity                                      float32
		SourceSpeedBits, WorldZZBits, ExpectedPoolSlot             uint32
		ExpectedParticleWords                                      [8]uint32
		ExpectedPool, ExpectedCapacity, ExpectedLive, ExpectedFree int
		ExpectedFreeSlots                                          []uint32
		ExpectedRuntimeFlags                                       uint32
		WarmFrames                                                 [3]int32
		WarmDeltas                                                 [3]float32
	}
	Lifecycle struct {
		AfterSkippedGlobalWords, AfterNextWords, AfterRetiredWords [8]uint32
	}
}

func r55MotionExpected(t testing.TB) r55MotionOracle {
	t.Helper()
	body, err := os.ReadFile(os.Getenv("R55_MOTION_EXPECTED"))
	var o r55MotionOracle
	if err != nil || json.Unmarshal(body, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r55-native-pre2-motion-independent-r0" || len(o.Sources) != 2 || len(o.CoreCases) != 8 || o.Birth.WarmFrames != ([3]int32{0, 1, 501}) || o.Birth.WarmDeltas != ([3]float32{0, .001, .5}) {
		t.Fatal("R55事前独立表缺失或形状不符", err)
	}
	return o
}

// 原19DDE0的32B记录：XYZ、stage、Vxyz、age；期望来自独立表，不调用运动核生成。
func r55MotionWords(p PRE2Particle) [8]uint32 {
	return [8]uint32{math.Float32bits(p.Position[0]), math.Float32bits(p.Position[1]), math.Float32bits(p.Position[2]), p.Stage, math.Float32bits(p.Velocity[0]), math.Float32bits(p.Velocity[1]), math.Float32bits(p.Velocity[2]), math.Float32bits(p.Age)}
}

func r55MotionParticle(w [8]uint32) PRE2Particle {
	return PRE2Particle{Position: [3]float32{math.Float32frombits(w[0]), math.Float32frombits(w[1]), math.Float32frombits(w[2])}, Stage: w[3], Velocity: [3]float32{math.Float32frombits(w[4]), math.Float32frombits(w[5]), math.Float32frombits(w[6])}, Age: math.Float32frombits(w[7])}
}

func r55MotionCheck(t testing.TB, id string, p PRE2Particle, words [8]uint32, classes [8]string) {
	t.Helper()
	got := r55MotionWords(p)
	for i, want := range words {
		if classes[i] == "nan" {
			if !math.IsNaN(float64(math.Float32frombits(got[i]))) {
				t.Fatal("R55应传播NaN类别", id, i, got)
			}
			continue
		}
		if got[i] != want {
			t.Fatal("R55原逐f32记录位型不同", id, i, got, words)
		}
	}
}

func TestR55PRE2NativeMotionCore(t *testing.T) {
	o := r55MotionExpected(t)
	run := func(t *testing.T, group string, count int) {
		found := 0
		for _, c := range o.CoreCases {
			if c.Group != group {
				continue
			}
			p := r55MotionParticle(c.BeforeWords)
			p.integrate(math.Float32frombits(c.GravityBits), math.Float32frombits(c.DeltaBits))
			r55MotionCheck(t, c.ID, p, c.AfterWords, c.Classes)
			found++
		}
		if found != count {
			t.Fatal("R55独立case数量不同", group, found, count)
		}
	}
	t.Run("finite_xy_and_gravity_cancellation", func(t *testing.T) { run(t, "Finite", 3) })
	t.Run("native_write_set_and_zero_delta", func(t *testing.T) { run(t, "Zero", 2) })
	t.Run("existing_ieee_operand_classes", func(t *testing.T) { run(t, "IEEE", 3) })
}

func r55MotionSnapshot(t testing.TB, s *PRE2System) (*PRE2RenderSnapshot, PRE2EmitterSnapshot) {
	t.Helper()
	snapshot, err := s.Snapshot(PRE2SnapshotInput{Stamp: s.stamp})
	if err != nil || snapshot.EmitterCount() != 1 {
		t.Fatal("R55正常系统快照目录不同", err)
	}
	emitter, err := snapshot.Emitter(0)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot, emitter
}

func r55MotionBirth(t testing.TB, o r55MotionOracle, mixed bool, domain ClassicNodeDomain) (*PRE2System, PRE2ModelKey) {
	t.Helper()
	name := "Plain"
	if mixed {
		name = "Mixed"
	}
	source := o.Sources[name]
	if source.Format != ClassicBinaryMDX || len(source.SourceBase64) != source.Bytes || !bytes.HasPrefix(source.SourceBase64, []byte("MDLX")) {
		t.Fatal("R55冻结wire来源不符", name)
	}
	opt := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	d, err := CompilePRE2Game(source.SourceBase64, opt)
	if err != nil || d.Info().EmitterCount != 1 {
		t.Fatal("R55合法源未到PRE2", name, err)
	}
	s := r13System(t)
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, s, d, key)
	var ribbon *RibbonModelState
	if mixed {
		q, e := QuoteRibbonCompile(source.SourceBase64, opt, 1<<30)
		if e != nil {
			t.Fatal(e)
		}
		rd, e := CompileRibbonGame(source.SourceBase64, opt, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
		if e != nil {
			t.Fatal(e)
		}
		ribbon = r16New(t, rd)
	}
	for i, frame := range o.Birth.WarmFrames {
		s = r16PRE2Candidate(t, s, r16Stamp(uint64(i+1)))
		if i > 0 {
			if err = s.Step(0); err != nil {
				t.Fatal("R55全局预热清40/80失败", err)
			}
		}
		if mixed {
			c := r16Candidate(t, ribbon, uint64(i+1), 1)
			if i > 0 {
				increment := frame - o.Birth.WarmFrames[i-1]
				if err = c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &increment}); err != nil {
					t.Fatal(err)
				}
			}
			pose := ModelPoseInput{InstanceWorld: o.World, NodeDomain: domain, VisibilityDomain: PRE2VisibilityGame}
			if err = c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return uint32(frame), nil }, PublishPRE2Node: func(n *ModelNodePublication) error { return s.PublishModelNode(key, n) }}); err != nil {
				t.Fatal("R55真实opaque发布失败", err)
			}
			var pub *ModelPublication
			ribbon, pub, err = c.Freeze()
			if err != nil || pub.Info().FrameMS != frame || ribbon.controller.pre2Delta != o.Birth.WarmDeltas[i] {
				t.Fatal("R55真实正倍率帧或delta不同", err, frame)
			}
		} else {
			input := PRE2PublishInput{Time: ClassicTime{Sequence: 0, FrameMS: frame}, ModelWorld: o.World, NodeDomain: domain, VisibilityDomain: PRE2VisibilityGame, VisibilityPreF: i > 0, Deltas: []PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: o.Birth.WarmDeltas[i]}}}
			if err = s.PublishParams(key, input); err != nil {
				t.Fatal("R55真实plain发布失败", err)
			}
		}
		_, emitter := r55MotionSnapshot(t, s)
		if emitter.DefinitionKey != d.Info().Key || emitter.NodeDomain != domain || emitter.SourceOrdinal != 0 || emitter.ModelInstanceID != key.ModelInstanceID {
			t.Fatal("R55发布源/实例/域不同", emitter)
		}
		if i < 2 && len(emitter.Live) != 0 || i == 0 && (emitter.RuntimeFlags&0x80 == 0 || emitter.RuntimeFlags&0x800 != 0) || i == 1 && emitter.RuntimeFlags&0x8c0 != 0x8c0 {
			t.Fatal("R55未走真实Held80预热", i, emitter)
		}
	}
	_, emitter := r55MotionSnapshot(t, s)
	e := s.emitters[s.models[key].emitters[0]]
	if len(emitter.Live) != o.Birth.ExpectedLive || len(e.particles) != o.Birth.ExpectedPool || cap(e.particles) != o.Birth.ExpectedCapacity || len(e.free) != o.Birth.ExpectedFree || !reflect.DeepEqual(e.free, o.Birth.ExpectedFreeSlots) || emitter.RuntimeFlags != o.Birth.ExpectedRuntimeFlags || emitter.Live[0].PoolSlot != o.Birth.ExpectedPoolSlot {
		t.Fatal("R55真实出生/pool/free/flags不同", emitter, e.free, len(e.particles), cap(e.particles))
	}
	if math.Float32bits(e.world[8]) != o.Birth.WorldZZBits || e.world[11] != o.World[14] || math.Float32bits(d.emitters[0].properties.Speed) != o.Birth.SourceSpeedBits || e.parameters.gravity != o.Birth.Gravity || e.parameters.rate != 1 || e.parameters.life != 4 {
		t.Fatal("R55独立出生前态来源不同", e.world, e.parameters)
	}
	r55MotionCheck(t, name, emitter.Live[0].Particle, o.Birth.ExpectedParticleWords, [8]string{})
	return s, key
}

func TestR55PRE2NativeMotionPublicationClosure(t *testing.T) {
	o := r55MotionExpected(t)
	t.Run("plain_public_squirt_birth", func(t *testing.T) {
		for _, domain := range [...]ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
			r55MotionBirth(t, o, false, domain)
		}
	})
	t.Run("mixed_public_squirt_birth", func(t *testing.T) {
		for _, domain := range [...]ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
			r55MotionBirth(t, o, true, domain)
		}
	})
	t.Run("candidate_warm_and_frozen_tail", func(t *testing.T) {
		before, key := r55MotionBirth(t, o, false, ClassicNodeLegacy)
		frozen, oldEmitter := r55MotionSnapshot(t, before)
		oldInfo := frozen.Info()
		beforeRandom := before.emitters[before.models[key].emitters[0]].random
		warm, err := before.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		warmSnapshot, warmEmitter := r55MotionSnapshot(t, warm)
		if warmSnapshot.Info() != oldInfo || !reflect.DeepEqual(warmEmitter, oldEmitter) {
			t.Fatal("R55暖clone改写既有运动态")
		}
		next := r16PRE2Candidate(t, warm, r16Stamp(4))
		if err = next.Step(.5); err != nil {
			t.Fatal(err)
		}
		_, skipped := r55MotionSnapshot(t, next)
		r55MotionCheck(t, "原40只清门", skipped.Live[0].Particle, o.Lifecycle.AfterSkippedGlobalWords, [8]string{})
		if err = next.Step(.5); err != nil {
			t.Fatal(err)
		}
		advancedSnapshot, advanced := r55MotionSnapshot(t, next)
		r55MotionCheck(t, "既有live全局推进", advanced.Live[0].Particle, o.Lifecycle.AfterNextWords, [8]string{})
		if advancedSnapshot.Info().Digest == oldInfo.Digest || next.emitters[next.models[key].emitters[0]].random != beforeRandom {
			t.Fatal("R55运动未进原摘要或错误抽局部随机")
		}
		if err = next.RetireInstance(key); err != nil || next.ModelReferences(key) != 1 {
			t.Fatal("R55退休错误释放live根", err)
		}
		if err = next.Step(.5); err != nil {
			t.Fatal(err)
		}
		_, retired := r55MotionSnapshot(t, next)
		if !retired.Retired || len(retired.Live) != 1 {
			t.Fatal("R55退休运动目录丢失", retired)
		}
		r55MotionCheck(t, "退休尾继续运动", retired.Live[0].Particle, o.Lifecycle.AfterRetiredWords, [8]string{})
		// PRE2候选按值丢弃；不把next接纳回before，旧根和旧flight正文必须不变。
		unchanged, oldAgain := r55MotionSnapshot(t, before)
		frozenAgain, err := frozen.Emitter(0)
		if err != nil || unchanged.Info() != oldInfo || frozen.Info() != oldInfo || !reflect.DeepEqual(oldAgain, oldEmitter) || !reflect.DeepEqual(frozenAgain, oldEmitter) {
			t.Fatal("R55丢弃候选污染旧根/冻结快照", err)
		}
	})
}
