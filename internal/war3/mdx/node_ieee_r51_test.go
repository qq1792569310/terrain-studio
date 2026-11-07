package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
	"unsafe"
)

func r51Camera(direction [3]float32) ClassicCamera {
	return ClassicCamera{Present: true, Eye: [3]float32{-10 * direction[0], -10 * direction[1], -10 * direction[2]}, Direction: direction}
}

func r51Input(direction [3]float32) NodePosePrepareInput {
	in := r49Input(1)
	in.Camera = r51Camera(direction)
	return in
}

func r51Near(t testing.TB, actual, expected ClassicMatrix48) {
	t.Helper()
	for i, want := range expected {
		if !classicFinite(actual[i]) || math.Abs(float64(actual[i]-want)) > 1e-6 {
			t.Fatal("独立有限列值或符号不符", i, actual, expected)
		}
	}
}

func r51PlainInput(t testing.TB, d *ClassicDefinition, pose NodePosePrepareInput) ClassicSampleInput {
	t.Helper()
	in := ClassicSampleInput{Time: pose.Time, InstanceWorld: pose.InstanceWorld, Camera: pose.Camera, Opacity: 255}
	state, err := d.NewScalarState()
	if err != nil {
		t.Fatal(err)
	}
	_, in.Scalar, err = d.PrepareScalar(state, ClassicScalarPrepareInput{Time: in.Time, Opacity: 255})
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func r51LegacyDiagnostic(t testing.TB, source []byte, input NodePosePrepareInput) {
	t.Helper()
	d, err := CompileClassicGameScalar(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.NewSampler().Sample(r51PlainInput(t, d, input)); err == nil || !strings.Contains(err.Error(), "安全归一") {
		t.Fatal("Legacy原零长诊断被扩改", err)
	}
}

func r51MixedSource(dni bool) []byte {
	s := string(r49MixedSource())
	if dni {
		s = strings.Replace(s, `Helper "h" { ObjectId 0, BillboardedLockZ, }`, `Helper "h" { ObjectId 0, Scaling 1 { DontInterp, 0:{0,1,1}, } }`, 1)
		s = strings.Replace(s, `Bone "b" { ObjectId 1, Parent 0, }`, `Bone "b" { ObjectId 1, Parent 0, DontInherit { Scaling, } }`, 1)
	} else {
		s = strings.Replace(s, "BillboardedLockZ,", "BillboardedLockX,", 1)
	}
	return []byte(s)
}

func r51MixedPose(t testing.TB, source []byte, camera ClassicCamera) (*RibbonModelState, *ModelPublication, *PRE2System) {
	t.Helper()
	state := r16New(t, r49Ribbon(t, source))
	ps := r13System(t)
	definition, err := CompilePRE2Game(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, ps, definition, key)
	var publication *ModelPublication
	// 复用R49真实候选/tick链：原literal rate8，1ms留.008，500ms截得4出生。
	for i, tick := range []uint32{3000, 3500} {
		ps = r16PRE2Candidate(t, ps, r16Stamp(uint64(i+1)))
		if err = ps.Step(.25); err != nil {
			t.Fatal(err)
		}
		candidate := r16Candidate(t, state, uint64(i+1), 1)
		frame, speed := int32(350), float32(0)
		if err = candidate.SetPlayback(ModelPlaybackInput{FrameMS: &frame, Speed: &speed}); err != nil {
			t.Fatal(err)
		}
		increment := int32(500)
		if i == 0 {
			increment = 1
		}
		if err = candidate.AdvanceAnimation(ModelAnimationInput{IncrementMS: &increment}); err != nil {
			t.Fatal(err)
		}
		pose := r16Pose(0)
		pose.Camera, pose.NodeDomain = camera, ClassicNodeGameArithmetic
		if err = candidate.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }, PublishPRE2Node: func(node *ModelNodePublication) error { return ps.PublishModelNode(key, node) }}); err != nil {
			t.Fatal("合法同祖先实际消费未到断言", err)
		}
		state, publication, err = candidate.Freeze()
		if err != nil {
			t.Fatal(err)
		}
	}
	return state, publication, ps
}

func TestR51GameNodeNormalizationAndConsumers(t *testing.T) {
	t.Run("full_copy_and_vertical", func(t *testing.T) {
		source := r46BankSource("Billboarded,", "")
		d := r37Compile(t, source)
		// C9D0复制首轴；有限非单位ref不能被预先normalize成单位向量。
		_, result := r49Prepare(t, d.nodePose, r51Input([3]float32{3, 4, 0}))
		stack, err := result.NodeStack(0)
		if err != nil {
			t.Fatal(err)
		}
		r51Near(t, stack, ClassicMatrix48{-3, -4, 0, .8, -.6, 0, 0, 0, 5, 0, 0, 0})
		for _, tc := range []struct {
			direction [3]float32
			want      string
		}{{[3]float32{0, 0, -1}, "001NNNNNN000"}, {[3]float32{}, "000NNNNNN000"}} {
			input := r51Input(tc.direction)
			_, pose := r49Prepare(t, d.nodePose, input)
			stack, _ := pose.NodeStack(0)
			world, _ := pose.NodeWorld(0)
			r49Class(t, stack, tc.want)
			r49Class(t, world, tc.want[:9]+"NNN")
			r51LegacyDiagnostic(t, source, input)
		}
	})
	t.Run("lockxy_parallel_and_zero_column", func(t *testing.T) {
		// E650/E830的独立指针列序；以下平行相机均为公开Host合法水平方向。
		for _, tc := range []struct {
			flag, want string
			direction  [3]float32
		}{{"BillboardedLockX,", "100NNNNNN000", [3]float32{-1, 0, 0}}, {"BillboardedLockY,", "NNN010NNN000", [3]float32{0, -1, 0}}} {
			source := r46BankSource(tc.flag, "")
			d := r37Compile(t, source)
			input := r51Input(tc.direction)
			_, pose := r49Prepare(t, d.nodePose, input)
			stack, _ := pose.NodeStack(0)
			child, _ := pose.NodeStack(1)
			r49Class(t, stack, tc.want)
			r49Class(t, child, tc.want[:9]+"NNN")
			r51LegacyDiagnostic(t, source, input)
		}
		zeroSource := r46BankSource(`Scaling 1 { DontInterp, 0:{0,1,1}, }`, "BillboardedLockX,")
		d := r37Compile(t, zeroSource)
		input := r49Input(1)
		_, pose := r49Prepare(t, d.nodePose, input)
		stack, _ := pose.NodeStack(1)
		world, _ := pose.NodeWorld(1)
		r49Class(t, stack, "NNNNNNNNN000")
		r49Class(t, world, "NNNNNNNNNNNN")
		r51LegacyDiagnostic(t, zeroSource, input)
		// 作者零scale也只变实际父列；Root抽取保原零列，不先产生NaN。
		source := r46BankSource("BillboardedLockX,", "")
		d = r37Compile(t, source)
		input.InstanceWorld[0] = 0
		root, err := NativeNodeRoot(nativeNodeExport(nativeNodeMatrix(input.InstanceWorld)))
		if err != nil || root.Scale[0] != 0 || root.Basis[0] != 0 {
			t.Fatal("Root原零列抽取改变", root, err)
		}
		_, pose = r49Prepare(t, d.nodePose, input)
		stack, _ = pose.NodeStack(0)
		r49Class(t, stack, "NNNNNNNNN000")
		r51LegacyDiagnostic(t, source, input)
		// 原X有限对照：u=(s,s,0)，v=+Z，w=(s,-s,0)，不是反向cross。
		input = r51Input([3]float32{-1, 0, 0})
		s := float32(math.Sqrt(.5))
		input.InstanceWorld[0], input.InstanceWorld[1], input.InstanceWorld[4], input.InstanceWorld[5] = s, s, -s, s
		_, pose = r49Prepare(t, d.nodePose, input)
		stack, _ = pose.NodeStack(0)
		r51Near(t, stack, ClassicMatrix48{s, s, 0, s, -s, 0, 0, 0, 1, 0, 0, 0})
	})
	t.Run("dni_zero_column", func(t *testing.T) {
		const parent = `Scaling 1 { DontInterp, 0:{0,1,1}, }`
		source := r46BankSource(parent, "DontInherit { Scaling, }")
		d := r37Compile(t, source)
		input := r49Input(1)
		_, pose := r49Prepare(t, d.nodePose, input)
		parentStack, _ := pose.NodeStack(0)
		stack, _ := pose.NodeStack(1)
		world, _ := pose.NodeWorld(1)
		r49Class(t, parentStack, "000010001000")
		r49Class(t, stack, "NNN010001000")
		r49Class(t, world, "NNN010001NNN")
		r51LegacyDiagnostic(t, source, input)
		if _, err := NativeResetNodeMatrix(nativeNodeExport(classicMatrix16(parentStack)), 2); err == nil {
			t.Fatal("公开Legacy reset被扩成Game")
		}
		// kind6不归一，必须保原独立reset结果，不随kind2零列补丁改变。
		both := r37Compile(t, r46BankSource(parent, "DontInherit { Scaling, Rotation, }"))
		_, pose = r49Prepare(t, both.nodePose, input)
		stack, _ = pose.NodeStack(1)
		r49Class(t, stack, "100010001000")
	})
	t.Run("shared_consumers_and_legacy", func(t *testing.T) {
		for _, tc := range []struct {
			dni  bool
			want string
		}{{false, "100NNNNNNNNN"}, {true, "NNN010001NNN"}} {
			source := r51MixedSource(tc.dni)
			d := r37Compile(t, source)
			camera := r51Camera([3]float32{-1, 0, 0})
			state, pub, ps := r51MixedPose(t, source, camera)
			pose := pub.NodePose()
			if pose == nil || pub.ClassicInput(255).NodePose != pose || d.geometry.BoneSlotToVisualNode[0] != 1 {
				t.Fatal("不是同一真实祖先与publication")
			}
			bone, _ := pose.NodeWorld(1)
			r49Class(t, bone, tc.want)
			sample, err := d.NewSampler().Sample(r46ClassicInput(t, d, pose))
			if err != nil || len(sample.Groups) != 1 {
				t.Fatal("真实GEOS组未消费", err)
			}
			r49Class(t, sample.Groups[0], tc.want)
			model := ps.getModel(PRE2ModelKey{"r16", 1, 1})
			emitter := ps.getEmitter(model.emitters[0])
			if emitter.parameters.rate != 8 || state.controller.pre2Delta != .5 || len(emitter.live) != 4 {
				t.Fatal("原rate8与delta出生方程不符", emitter.parameters.rate, state.controller.pre2Delta, len(emitter.live))
			}
			for _, id := range emitter.live {
				particle := emitter.particles[id]
				for axis := 0; axis < 3; axis++ {
					if !math.IsNaN(float64(particle.Position[axis])) || !math.IsNaN(float64(particle.Velocity[axis])) {
						t.Fatal("实际PRE2出生未消费共同IEEE", tc.dni, particle)
					}
				}
			}
			ring := state.rings[0]
			if ring.distance() == 0 {
				t.Fatal("没有真实非空RIBB环")
			}
			for _, vertex := range ring.vertices[ring.tail*2 : ring.tail*2+2] {
				for _, v := range vertex.Position {
					if !math.IsNaN(float64(v)) {
						t.Fatal("实际环顶点未消费共同IEEE", tc.dni, vertex)
					}
				}
			}
			plain := r51Input(camera.Direction)
			r51LegacyDiagnostic(t, source, plain)
		}
	})
}

func TestR51NodeNormalizationLifecycleAndIdentity(t *testing.T) {
	t.Run("abort_reframe_warm_clone", func(t *testing.T) {
		source := r16Source(`Helper "h" { ObjectId 0, BillboardedLockX, }`+r16Node(1, 0), 2)
		before := r16New(t, r49Ribbon(t, source))
		input := r16Pose(0)
		input.Camera, input.NodeDomain = r49Camera(), ClassicNodeGameArithmetic
		candidate := r16Candidate(t, before, 1, 1)
		if err := candidate.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 3000, nil }}); err != nil {
			t.Fatal(err)
		}
		before, old, err := candidate.Freeze()
		if err != nil || !nativeNodeFinite(old.stacks[0][:]...) {
			t.Fatal("有限旧pose未形成", err)
		}
		oldBody, oldKey, oldRing := old.nodePose.body, old.nodePose.Info().BodyKey, before.rings[0]
		quote, _ := before.QuoteUpdate(1)
		stamp := r16Stamp(2)
		stamp.CameraRevision = 2
		candidate, err = before.BeginUpdate(stamp, quote, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		input.Camera = r51Camera([3]float32{-1, 0, 0})
		failure := errors.New("R51后段tick失败")
		if err = candidate.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, failure }}); !errors.Is(err, failure) {
			t.Fatal("退化新pose未到实际后段", err)
		}
		if _, _, err = candidate.Freeze(); !errors.Is(err, failure) {
			t.Fatal("失败候选仍可接纳", err)
		}
		candidate.Abort()
		if before.publication.nodePose.body != oldBody || before.publication.nodePose.Info().BodyKey != oldKey || before.rings[0] != oldRing || !nativeNodeFinite(old.stacks[0][:]...) {
			t.Fatal("Abort改写有限旧根")
		}
		candidate, err = before.BeginUpdate(stamp, quote, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		if err = candidate.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 3500, nil }}); err != nil {
			t.Fatal(err)
		}
		accepted, pub, err := candidate.Freeze()
		if err != nil || pub.nodePose.Info().BodyKey == oldKey || pub.nodePose.body == oldBody || !nativeNodeFinite(old.stacks[0][:]...) {
			t.Fatal("新IEEE接纳或旧flight正文不符", err)
		}
		stack, _ := pub.nodePose.NodeStack(0)
		r49Class(t, stack, "100NNNNNN000")
		if accepted.WarmClone() != accepted {
			t.Fatal("暖恢复没有保真实根")
		}
		stamp = r16Stamp(3)
		stamp.CameraRevision, stamp.PosePublishSerial = 2, 2
		q0, _ := accepted.QuoteUpdate(0)
		candidate, err = accepted.BeginUpdate(stamp, q0, r16Budget())
		if err != nil {
			t.Fatal(err)
		}
		warm, reframed, err := candidate.Freeze()
		if err != nil || reframed.nodePose.body != pub.nodePose.body || reframed.nodePose.info.LastPoseStamp != pub.nodePose.info.LastPoseStamp || reframed.nodePose.info.SampleSerial != 3 || warm.rings[0] != accepted.rings[0] {
			t.Fatal("重封推进了IEEE姿态或环", err)
		}
		clone, err := warm.CloneNative(RibbonModelKey{"r16", 2, 1}, 3600, r16Budget())
		if err != nil || clone.nodeHints == warm.nodeHints || clone.controller.flags&1 != 0 || clone.publication.nodePose.Info().BodyKey != pub.nodePose.Info().BodyKey {
			t.Fatal("native clone改变正文或丢原F语义", err)
		}
	})
	t.Run("strategy_key_and_budget", func(t *testing.T) {
		source := r46BankSource("BillboardedLockX,", "")
		d := r37Compile(t, source)
		base, err := CompileClassicGameScalar(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.New()
		h.Write([]byte("classic-game-node-arithmetic-definition-v7"))
		h.Write([]byte{0, 1})
		h.Write(base.info.Key[:])
		var fullKey ClassicDefinitionKey
		copy(fullKey[:], h.Sum(nil))
		if d.info.Key != fullKey || d.info.SharedKey != base.info.SharedKey {
			t.Fatal("当前完整定义v7或物理共享不符")
		}
		h.Reset()
		h.Write([]byte("classic-game-node-hint-bone-help-three-left-v3"))
		h.Write(d.info.SourceSHA[:])
		var protocol [8]byte
		binary.LittleEndian.PutUint32(protocol[:4], uint32(ClassicTextMDL))
		binary.LittleEndian.PutUint32(protocol[4:], uint32(ClassicKKWEEditorD3D8))
		h.Write(protocol[:])
		var planKey ClassicDefinitionKey
		copy(planKey[:], h.Sum(nil))
		if d.nodePose.info.Key != planKey {
			t.Fatal("共同计划没有隔离v3策略")
		}
		state, result := r49Prepare(t, d.nodePose, r51Input([3]float32{-1, 0, 0}))
		quote, err := d.nodePose.Quote()
		control := r37Compile(t, r46BankSource("Billboarded,", ""))
		controlQuote, controlErr := control.nodePose.Quote()
		if err != nil || controlErr != nil || quote != controlQuote || quote.WorkStepsUpper != 384 || quote.StateBytes != uint64(unsafe.Sizeof(NodeHintState{}))+24 || unsafe.Sizeof(nodeHint{}) != 12 {
			t.Fatal("私有域参数不应增加布局或工作报价", quote, controlQuote, err, controlErr)
		}
		var bytes uint64
		// 第十六批未请求摘要时，Quote额外预留的32字节尚未实际存在。
		if err = VisitNodePoseAllocations([]NodePoseBudgetRoot{{State: state, Result: result}}, func(_ any, n uint64) error { bytes += n; return nil }); err != nil || bytes+32 != quote.StateBytes+quote.ResultBytes {
			t.Fatal("IEEE正文分配超出原报价", bytes, quote, err)
		}
		bad := r51Input([3]float32{-1, 0, 0})
		bad.InstanceWorld[0] = float32(math.Inf(1))
		if _, _, err = d.nodePose.Prepare(state, bad); err == nil {
			t.Fatal("外部Root有限门被Game内部IEEE扩改")
		}
		// CameraAnchored仍保持本轮未授的distance0诊断，不借私有domain透传改变。
		anchor := r37Compile(t, r46BankSource(`CameraAnchored, Translation 1 { DontInterp, 0:{0,0,0}, }`, ""))
		cold, _ := anchor.nodePose.NewState()
		bad = r49Input(1)
		bad.Camera.Eye = [3]float32{}
		if _, _, err = anchor.nodePose.Prepare(cold, bad); err == nil || !strings.Contains(err.Error(), "CameraAnchored") {
			t.Fatal("CameraAnchored分域被扩大", err)
		}
	})
}
