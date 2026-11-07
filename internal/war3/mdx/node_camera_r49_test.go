package mdx

import (
	"crypto/sha256"
	"errors"
	"math"
	"strings"
	"testing"
	"unsafe"
)

// 分类expected事前冻结于R49 r1；261实际指针经253装配为两NaN列和001列，不固定payload。
// R88c起Game锁Z按V3政策走绕Z柱面公告板，两NaN列只剩相机水平投影为零的退化输入。
func r49Class(t testing.TB, matrix ClassicMatrix48, want string) {
	t.Helper()
	if len(want) != 12 {
		t.Fatal("独立矩阵分类长度")
	}
	for i, c := range want {
		v := matrix[i]
		if c == 'N' {
			if !math.IsNaN(float64(v)) {
				t.Fatalf("矩阵分量%d应为NaN，实际%08x", i, math.Float32bits(v))
			}
		} else if v != float32(c-'0') {
			t.Fatalf("矩阵分量%d应为%c，实际%08x", i, c, math.Float32bits(v))
		}
	}
}

func r49Camera() ClassicCamera {
	return ClassicCamera{Present: true, Eye: [3]float32{0, -3, 4}, Target: [3]float32{}, Direction: [3]float32{0, .6, -.8}}
}

func r49Input(sample uint64) NodePosePrepareInput {
	in := r46Input(50, false, sample)
	in.Camera = r49Camera()
	return in
}

func r49Prepare(t testing.TB, d *NodePoseDefinition, input NodePosePrepareInput) (*NodeHintState, *NodePoseResult) {
	t.Helper()
	before, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	next, result, err := d.Prepare(before, input)
	if err != nil {
		t.Fatal("合法公开节点输入未到断言", err)
	}
	return next, result
}

func r49MixedSource() []byte {
	s := string(r16MixedSource(true))
	s = strings.Replace(s, `Bone "b" { ObjectId 0, }`, `Helper "h" { ObjectId 0, BillboardedLockZ, } Bone "b" { ObjectId 1, Parent 0, }`, 1)
	s = strings.Replace(s, r16Node(1, 0), r16Node(2, 1), 1)
	s = strings.Replace(s, "ObjectId 2, Parent 0,", "ObjectId 3, Parent 1,", 1)
	s = strings.Replace(s, "PivotPoints 3 {", "PivotPoints 4 { {0,0,0},", 1)
	return []byte(s)
}

func r49Ribbon(t testing.TB, source []byte) *RibbonDefinition {
	t.Helper()
	o := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
	q, err := QuoteRibbonCompile(source, o, 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	d, err := CompileRibbonGame(source, o, RibbonCompileBudget{q.WorkStepsUpper})
	if err != nil {
		t.Fatal("合法混合源未到Game定义", err)
	}
	return d
}

func r49MixedPose(t testing.TB, source []byte, camera ClassicCamera) (*RibbonModelState, *ModelPublication, *PRE2System) {
	t.Helper()
	s := r16New(t, r49Ribbon(t, source))
	ps := r13System(t)
	pd, err := CompilePRE2Game(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, ps, pd, key)
	var pub *ModelPublication
	for i, tick := range []uint32{3000, 3500} {
		ps = r16PRE2Candidate(t, ps, r16Stamp(uint64(i+1)))
		if err = ps.Step(.25); err != nil {
			t.Fatal(err)
		}
		c := r16Candidate(t, s, uint64(i+1), 1)
		frame, speed := int32(350), float32(0)
		if err = c.SetPlayback(ModelPlaybackInput{FrameMS: &frame, Speed: &speed}); err != nil {
			t.Fatal(err)
		}
		increment := int32(500)
		if i == 0 {
			// 原rate8：首个1ms留约.008累积，第二次500ms精确截得4次出生。
			increment = 1
		}
		if err = c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &increment}); err != nil {
			t.Fatal(err)
		}
		input := r16Pose(0)
		input.Camera, input.NodeDomain = camera, ClassicNodeGameArithmetic
		if err = c.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }, PublishPRE2Node: func(node *ModelNodePublication) error { return ps.PublishModelNode(key, node) }}); err != nil {
			t.Fatal("真实混合消费未到断言", err)
		}
		s, pub, err = c.Freeze()
		if err != nil {
			t.Fatal(err)
		}
	}
	return s, pub, ps
}

func TestR49GameNodeLockZAndConsumers(t *testing.T) {
	t.Run("literal_columns_and_legacy", func(t *testing.T) {
		source := r46BankSource("BillboardedLockZ,", "")
		d := r37Compile(t, source)
		_, pose := r49Prepare(t, d.nodePose, r49Input(1))
		stack, err := pose.NodeStack(0)
		if err != nil {
			t.Fatal(err)
		}
		// R88c V3政策：Game锁Z与Legacy同为绕Z柱面公告板，零pivot下栈与world相同。
		want := ClassicMatrix48{0, -1, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0}
		world, err := pose.NodeWorld(0)
		if err != nil || stack != want || world != want {
			t.Fatal("Game锁Z未走柱面公告板", stack, world, err)
		}
		legacy, err := CompileClassicGameScalar(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		input := pose.ClassicInput(255)
		input.NodePose = nil
		scalar, _ := legacy.NewScalarState()
		_, input.Scalar, err = legacy.PrepareScalar(scalar, ClassicScalarPrepareInput{Time: input.Time, Opacity: 255})
		if err != nil {
			t.Fatal(err)
		}
		sampler := legacy.NewSampler()
		if _, err = sampler.Sample(input); err != nil {
			t.Fatal("Legacy有限锁Z未到消费", err)
		}
		for i, value := range classicMatrix48(sampler.stacks[0]) {
			if value != want[i] {
				t.Fatal("Legacy路径改变", i, value, want[i])
			}
		}
	})
	t.Run("flag_priority_and_zero_direction", func(t *testing.T) {
		for _, flags := range []string{"Billboarded, BillboardedLockZ,", "BillboardedLockX, BillboardedLockZ,", "BillboardedLockY, BillboardedLockZ,"} {
			d := r37Compile(t, r46BankSource(flags, ""))
			_, result := r49Prepare(t, d.nodePose, r49Input(1))
			stack, err := result.NodeStack(0)
			if err != nil || !nativeNodeFinite(stack[:]...) {
				t.Fatal("更高模式优先级被锁Z覆盖", flags, stack, err)
			}
		}
		d := r37Compile(t, r46BankSource("BillboardedLockZ,", ""))
		input := r49Input(1)
		input.Camera.Direction = [3]float32{}
		_, result := r49Prepare(t, d.nodePose, input)
		stack, _ := result.NodeStack(0)
		// 水平投影为零时Game不设回退，零长倒数按IEEE得两NaN列。
		r49Class(t, stack, "NNNNNN001000")
	})
	t.Run("missing_empty_and_identity_rotation_gate", func(t *testing.T) {
		const single = `Rotation 1 { DontInterp, 0:{0,0,0,1}, }`
		const empty = `Rotation 1 { DontInterp, 300:{0,0,0,1}, }`
		const mode3 = `Rotation 2 { Bezier, 0:{0,0,0,1}, InTan{0,0,0,1}, OutTan{0,0,0,1}, 200:{0,0,0,1}, InTan{0,0,0,1}, OutTan{0,0,0,1}, }`
		for _, tc := range []struct {
			name, track, want string
			zeroSequences     bool
		}{{"缺轨", "", "NNNNNN001NNN", false}, {"空窗", empty, "NNNNNN001NNN", false}, {"compiled零", single, "NNNNNN001NNN", true}, {"identity有写", single, "NNNNNNNNNNNN", false}, {"mode3有pair", mode3, "NNNNNNNNNNNN", false}} {
			source := r46BankSource("BillboardedLockZ,", tc.track)
			input := r49Input(1)
			// R88c后有限相机下锁Z父已有限；零方向保NaN父，才能区分写门与identity乘法。
			input.Camera.Direction = [3]float32{}
			if tc.zeroSequences {
				source = []byte(strings.Replace(string(source), `Sequences 1 { Anim "Stand" { Interval {0,200}, } }`, `Sequences 0 { }`, 1))
				input.Time = ClassicTime{Sequence: -1}
			}
			d := r37Compile(t, source)
			_, result := r49Prepare(t, d.nodePose, input)
			stack, err := result.NodeStack(1)
			if err != nil {
				t.Fatal(tc.name, err)
			}
			r49Class(t, stack, tc.want)
			// 直接Classic fallback也用同次pair写门，不能只有共同结果绕过错误乘法。
			in := r46ClassicInput(t, d, result)
			in.NodePose = nil
			sampler := d.NewSampler()
			if _, err = sampler.Sample(in); err != nil {
				t.Fatal(tc.name, err)
			}
			r49Class(t, classicMatrix48(sampler.stacks[1]), tc.want)
		}
		// 77B560的DNI restore先于无输出门；无KGRT不能把整个rotate closure跳掉。
		d := r37Compile(t, r46BankSource(`Rotation 1 { DontInterp, 0:{0,0,0.70710677,0.70710677}, }`, "DontInherit { Rotation, }"))
		_, result := r49Prepare(t, d.nodePose, r49Input(1))
		parent, _ := result.NodeStack(0)
		child, _ := result.NodeStack(1)
		if math.Abs(float64(parent[1])) < .9 || child[1] != 0 || child[3] != 0 || child[0] < .9 || child[4] < .9 {
			t.Fatal("无输出门跳过了独立DNI restore", parent, child)
		}
	})
	t.Run("shared_ancestor_actual_consumers", func(t *testing.T) {
		source := r49MixedSource()
		d := r37Compile(t, source)
		// 零方向相机保留锁Z祖先的NaN标记，用来证明各消费者读同一祖先；有限相机见R88c。
		camera := r49Camera()
		camera.Direction = [3]float32{}
		state, pub, ps := r49MixedPose(t, source, camera)
		pose := pub.NodePose()
		if pose == nil || pub.ClassicInput(255).NodePose != pose || d.geometry.BoneSlotToVisualNode[0] != 1 {
			t.Fatal("未连接同一实际祖先结果")
		}
		bone, _ := pose.NodeStack(1)
		r49Class(t, bone, "NNNNNN001NNN")
		sample, err := d.NewSampler().Sample(r46ClassicInput(t, d, pose))
		if err != nil || len(sample.Groups) != 1 {
			t.Fatal("实际GEOS组没有消费", err)
		}
		r49Class(t, sample.Groups[0], "NNNNNN001NNN")
		model := ps.getModel(PRE2ModelKey{"r16", 1, 1})
		emitter := ps.getEmitter(model.emitters[0])
		if emitter.parameters.rate != 8 || state.controller.pre2Delta != .5 {
			t.Fatal("夹具原发射率或实际delta漂移", emitter.parameters.rate, state.controller.pre2Delta)
		}
		if len(emitter.live) != 4 {
			t.Fatal("原rate8与累积方程应有四次PRE2出生", len(emitter.live))
		}
		for _, id := range emitter.live {
			particle := emitter.particles[id]
			for axis := 0; axis < 3; axis++ {
				if !math.IsNaN(float64(particle.Position[axis])) || !math.IsNaN(float64(particle.Velocity[axis])) {
					t.Fatal("PRE2真实spawn未消费祖先IEEE", particle)
				}
			}
		}
		ring := state.rings[0]
		if ring.distance() == 0 {
			t.Fatal("没有真实非空RIBB环")
		}
		for _, v := range ring.vertices[ring.tail*2 : ring.tail*2+2] {
			for _, axis := range v.Position {
				if !math.IsNaN(float64(axis)) {
					t.Fatal("实际RIBB顶点未消费祖先IEEE", v)
				}
			}
		}
		pre2 := model.definition
		in := PRE2PublishInput{Time: pose.info.Time, ModelWorld: pose.body.instanceWorld, Camera: pose.info.Camera, NodeDomain: ClassicNodeGameArithmetic}
		for _, common := range []*NodePoseResult{nil, pose} {
			in.NodePose = common
			stacks, err := pre2.sampleNodes(in)
			if err != nil {
				t.Fatal("PRE2直接与共同节点路径", err)
			}
			r49Class(t, classicMatrix48(stacks.stack(pre2.plan.groups[0][0])), "NNNNNN001NNN")
		}
	})
}

func TestR49NodeLockZLifecycleAndIdentity(t *testing.T) {
	t.Run("abort_reframe_warm_clone", func(t *testing.T) {
		source := r16Source(`Helper "h" { ObjectId 0, BillboardedLockZ, }`+r16Node(1, 0), 2)
		before := r16New(t, r49Ribbon(t, source))
		input := r16Pose(0)
		input.Camera, input.NodeDomain = r49Camera(), ClassicNodeGameArithmetic
		c := r16Candidate(t, before, 1, 1)
		if err := c.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 3000, nil }}); err != nil {
			t.Fatal(err)
		}
		before, pub, err := c.Freeze()
		if err != nil {
			t.Fatal(err)
		}
		body, key, ring := pub.nodePose.body, pub.nodePose.Info().BodyKey, before.rings[0]
		c = r16Candidate(t, before, 2, 1)
		failure := errors.New("R49后段tick失败")
		if err = c.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, failure }}); !errors.Is(err, failure) {
			t.Fatal("真实后段失败未发生", err)
		}
		if c.next.nodeHints == before.nodeHints {
			t.Fatal("候选未独立拥有普通hint")
		}
		if _, _, err = c.Freeze(); !errors.Is(err, failure) {
			t.Fatal("失败候选仍可Freeze", err)
		}
		c.Abort()
		if before.rings[0] != ring || before.publication.nodePose.body != body || before.publication.nodePose.Info().BodyKey != key || before.WarmClone() != before {
			t.Fatal("Abort／暖恢复写了旧正文")
		}
		c = r16Candidate(t, before, 3, 0)
		warm, reframed, err := c.Freeze()
		if err != nil || warm.rings[0] != ring || reframed.nodePose.body != body || reframed.nodePose.info.LastPoseStamp != pub.nodePose.info.LastPoseStamp || reframed.nodePose.info.SampleSerial != 3 {
			t.Fatal("pose=false重封改变真实姿态", err)
		}
		clone, err := warm.CloneNative(RibbonModelKey{"r16", 2, 1}, 3300, r16Budget())
		if err != nil || clone.nodeHints == warm.nodeHints || clone.controller.flags&1 != 0 || clone.publication.nodePose.Info().BodyKey != key {
			t.Fatal("native clone丢正文或混入新状态", err)
		}
		c = r16Candidate(t, before, 2, 1)
		if err = c.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 3500, nil }}); err != nil {
			t.Fatal("失败后真实重试", err)
		}
		accepted, _, err := c.Freeze()
		if err != nil || accepted.rings[0] == ring || before.publication.nodePose.body != body {
			t.Fatal("重试写了before", err)
		}
	})
	t.Run("identity_and_budget_unchanged_layout", func(t *testing.T) {
		source := r46BankSource("BillboardedLockZ,", "")
		d := r37Compile(t, source)
		base, err := CompileClassicGameScalar(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.New()
		h.Write([]byte("classic-game-node-arithmetic-definition-v7"))
		h.Write([]byte{0, 1})
		h.Write(base.info.Key[:])
		var expected ClassicDefinitionKey
		copy(expected[:], h.Sum(nil))
		if d.info.Key != expected || d.info.SharedKey != base.info.SharedKey {
			t.Fatal("当前完整定义v7或物理共享不符")
		}
		p := d.nodePose
		state, result := r49Prepare(t, p, r49Input(1))
		q, err := p.Quote()
		finite := r37Compile(t, r46BankSource("Billboarded,", ""))
		oldLayout, otherErr := finite.nodePose.Quote()
		if err != nil || otherErr != nil || q != oldLayout || q.WorkStepsUpper != 384 || q.StateBytes != uint64(unsafe.Sizeof(NodeHintState{}))+24 || unsafe.Sizeof(nodeHint{}) != 12 {
			t.Fatal("即时bool不应增加布局或原工作上界", q, oldLayout, err, otherErr)
		}
		var bytes uint64
		// 第十六批未请求摘要时，Quote额外预留的32字节尚未实际存在。
		if err = VisitNodePoseAllocations([]NodePoseBudgetRoot{{State: state, Result: result}}, func(_ any, n uint64) error { bytes += n; return nil }); err != nil || bytes+32 != q.StateBytes+q.ResultBytes {
			t.Fatal("实际分配与原报价不符", bytes, q, err)
		}
		bad := *result
		badDefinition := *result.definition
		badDefinition.info.Key[0] ^= 1
		bad.definition = &badDefinition
		if _, err = d.NewSampler().Sample(r46ClassicInput(t, d, &bad)); err == nil {
			t.Fatal("不同策略来源被接纳")
		}
	})
}
