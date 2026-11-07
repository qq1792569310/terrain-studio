package mdx

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// 事前expected见本轮implementation-design-r0；键按源序冻结，不从采样结果回填。
const r46Translation = `Translation 4 { Linear, 0:{0,0,0},128:{128,0,0},32:{64,0,0},160:{64,0,0}, }`

func r46Input(frame int32, preF bool, sample uint64) NodePosePrepareInput {
	return NodePosePrepareInput{Stamp: r16Stamp(sample), Key: RibbonModelKey{"r16", 1, 1}, Ordinary: true, NodeDomain: ClassicNodeGameArithmetic, Time: ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: uint32(frame)}, InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, PreF: preF}
}
func r46Prepare(t testing.TB, d *NodePoseDefinition, before *NodeHintState, frame int32, preF bool, sample uint64) (*NodeHintState, *NodePoseResult) {
	t.Helper()
	next, result, err := d.Prepare(before, r46Input(frame, preF, sample))
	if err != nil {
		t.Fatal("合法共同pose未到断言", err)
	}
	return next, result
}
func r46ClassicInput(t testing.TB, d *ClassicDefinition, result *NodePoseResult) ClassicSampleInput {
	t.Helper()
	in := result.ClassicInput(255)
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
func r46BankSource(helperTrack, boneTrack string) []byte {
	source := string(r31AppearanceSource("static Alpha 1,", "", "static Alpha 1,"))
	source = strings.Replace(source, `Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }`, `Helper "h" { ObjectId 0, `+helperTrack+` } Bone "b" { ObjectId 1, Parent 0, GeosetId Multiple, GeosetAnimId None, `+boneTrack+` }`, 1)
	source = strings.Replace(source, `PivotPoints 1 { {0,0,0}, }`, `PivotPoints 2 { {0,0,0},{0,0,0}, }`, 1)
	return []byte(strings.Replace(source, "Interval {0,1000}", "Interval {0,200}", 1))
}

func TestR46NodeHintSourceOrderTRSAndBanks(t *testing.T) {
	// 内部bank来源为work15源resolver→docs184/185组→docs215类型，不用flags猜类型。
	t.Run("two_type_banks_and_source_ordinals", func(t *testing.T) {
		d := r37Compile(t, r46BankSource(r46Translation, `Translation 2 { Linear,0:{0,0,0},200:{200,0,0}, }`))
		p := d.NodePoseDefinition()
		state, err := p.NewState()
		if err != nil || p.Info().Type0Count != 1 || p.Info().Type3Count != 1 || unsafe.Sizeof(nodeHint{}) != 12 {
			t.Fatal("两容器或12B表示", p.Info(), err)
		}
		state, _ = r46Prepare(t, p, state, 150, false, 1)
		if state.type0[0].left[0] != 2 || state.type3[0].left[0] != 0 || &state.type0[0] == &state.type3[0] {
			t.Fatal("同ordinal跨类型串写", state)
		}
		cold, _ := p.NewState()
		_, r := r46Prepare(t, p, cold, 50, false, 2)
		world, err := r.NodeWorld(0)
		if err != nil || world[9] != 50 || state.type0[0].left[0] != 2 {
			t.Fatal("同定义另一实例串写", world, err)
		}
	})
	t.Run("scaling_history", func(t *testing.T) {
		d := r37Compile(t, r46BankSource(`Scaling 4 { Linear,0:{1,1,1},128:{3,3,3},32:{2,2,2},160:{2,2,2}, }`, ""))
		p := d.NodePoseDefinition()
		cold, _ := p.NewState()
		warm, _ := r46Prepare(t, p, cold, 150, false, 1)
		_, old := r46Prepare(t, p, warm, 50, true, 2)
		_, fresh := r46Prepare(t, p, cold, 50, false, 2)
		a, _ := old.NodeStack(0)
		b, _ := fresh.NodeStack(0)
		if a[0] != 2 || b[0] != 1.78125 || warm.type0[0].left[2] != 2 {
			t.Fatal("S没有独立持久left", a, b)
		}
	})
	t.Run("rotation_history", func(t *testing.T) {
		d := r37Compile(t, r46BankSource(`Rotation 4 { DontInterp,0:{0,0,0,1},128:{0,0,0,1},32:{0,0,1,0},160:{0,0,1,0}, }`, ""))
		p := d.NodePoseDefinition()
		cold, _ := p.NewState()
		warm, _ := r46Prepare(t, p, cold, 150, false, 1)
		_, old := r46Prepare(t, p, warm, 50, true, 2)
		_, fresh := r46Prepare(t, p, cold, 50, false, 2)
		a, _ := old.NodeStack(0)
		b, _ := fresh.NodeStack(0)
		if a[0] != -1 || a[4] != -1 || b[0] != 1 || warm.type0[0].left[1] != 2 {
			t.Fatal("R没有独立持久left", a, b)
		}
	})
	t.Run("unchanged_and_one_bank_detachment", func(t *testing.T) {
		// 第十二批私有观察：NodeHintState根和两银行按实际left变化分离，矩阵及未来历史仍取原源键。
		for _, changedBank := range []uint8{1, 2} {
			helper, bone := r46Translation, ""
			if changedBank == 2 {
				helper, bone = "", r46Translation
			}
			p := r37Compile(t, r46BankSource(helper, bone)).nodePose
			cold, err := p.NewState()
			if err != nil {
				t.Fatal(err)
			}
			before, first := r46Prepare(t, p, cold, 50, false, 1)
			world, err := first.NodeWorld(1)
			if err != nil || before != cold || world[9] != 50 {
				t.Fatal("left未变时未保原根或跳过真实取样", changedBank, world, err)
			}
			next, warm := r46Prepare(t, p, before, 150, true, 2)
			shared0 := unsafe.SliceData(next.type0) == unsafe.SliceData(before.type0)
			shared3 := unsafe.SliceData(next.type3) == unsafe.SliceData(before.type3)
			want0, want3 := nodeHint{}, nodeHint{}
			if changedBank == 1 {
				want0.left[0] = 2
			} else {
				want3.left[0] = 2
			}
			if next == before || shared0 != (changedBank == 2) || shared3 != (changedBank == 1) || next.type0[0] != want0 || next.type3[0] != want3 || before.type0[0] != (nodeHint{}) || before.type3[0] != (nodeHint{}) {
				t.Fatal("单银行变化未独立分离或改写旧根", changedBank, next, before)
			}
			in := r46Input(50, true, 3)
			in.Previous = warm
			stable, repeated, err := p.Prepare(next, in)
			if err != nil {
				t.Fatal(err)
			}
			world, err = repeated.NodeWorld(1)
			if err != nil || stable != next || world[9] != 64 || repeated.Info().Time != in.Time || repeated.Info().RibbonFrameStamp != in.Stamp {
				t.Fatal("left未变的暖历史或本次发布头丢失", changedBank, world, err)
			}
			reset, fresh := r46Prepare(t, p, stable, 50, false, 4)
			world, err = fresh.NodeWorld(1)
			if err != nil || reset == stable || world[9] != 50 || reset.type0[0] != (nodeHint{}) || reset.type3[0] != (nodeHint{}) || stable.type0[0] != want0 || stable.type3[0] != want3 {
				t.Fatal("真实F0重置未分离或覆盖暖根", changedBank, world, err)
			}
			cloned := cloneNodeHintState(stable)
			if cloned == stable || unsafe.SliceData(cloned.type0) == unsafe.SliceData(stable.type0) || unsafe.SliceData(cloned.type3) == unsafe.SliceData(stable.type3) || cloned.type0[0] != want0 || cloned.type3[0] != want3 {
				t.Fatal("显式Clone没有深克隆两银行", changedBank)
			}
		}
	})
}

func TestR46NodeHintReaderBoundaries(t *testing.T) {
	t.Run("source_order_forward_and_back", func(t *testing.T) {
		d := r37Compile(t, r37Source(r46Translation, 200, false))
		tr := d.nodes[0].trs.translation
		left := uint32(0)
		for _, c := range []struct {
			frame       int32
			preF        bool
			left, right uint32
			ratio       float32
		}{{64, false, 0, 1, .5}, {150, true, 2, 3, .921875}, {50, true, 2, 3, .140625}, {16, true, 0, 1, .125}} {
			a, b, r, count, step := tr.hintPair(ClassicTime{Sequence: 0, FrameMS: c.frame}, d.sequences, d.globals, c.preF, &left)
			if count != 4 || step || left != c.left || a != &tr.keys[c.left] || b != &tr.keys[c.right] || r != c.ratio {
				t.Fatal("原序定位/回退/比例", c, left, r, count, step)
			}
		}
	})
	t.Run("before_first_single_empty_and_zero_sequences", func(t *testing.T) {
		seq := []Sequence{{Start: 0, End: 200}}
		infos := []ClassicSequenceInfo{{Start: 0, End: 200}}
		track := &Track{Dimensions: 3, GlobalSequence: -1, Interpolation: 1, Keys: []TrackKey{{Frame: 32, Value: [4]float32{32}}, {Frame: 128, Value: [4]float32{128}}}}
		tr, err := compileClassicTrack(track, seq, nil, 3, false)
		if err != nil {
			t.Fatal(err)
		}
		left := uint32(0)
		a, b, r, count, step := tr.hintPair(ClassicTime{Sequence: 0}, infos, nil, false, &left)
		if count != 2 || step || left != 1 || a != &tr.keys[1] || b != &tr.keys[0] || r != float32(float32(-32)/float32(104)) {
			t.Fatal("before-first丢首次delta", left, r)
		}
		track.Keys = track.Keys[:1]
		tr, _ = compileClassicTrack(track, seq, nil, 3, false)
		_, _, _, count, step = tr.hintPair(ClassicTime{Sequence: 0, FrameMS: 64}, infos, nil, false, &left)
		if left != 0 || count != 1 || !step {
			t.Fatal("单键未写left")
		}
		tr, _ = compileClassicTrack(track, []Sequence{{Start: 150, End: 200}}, nil, 3, false)
		left = 7
		_, _, _, count, _ = tr.hintPair(ClassicTime{Sequence: 0, FrameMS: 160}, infos, nil, false, &left)
		if count != 0 || left != 7 {
			t.Fatal("空窗刷新了历史")
		}
		tr, _ = compileClassicTrack(track, nil, nil, 3, false)
		_, _, _, count, _ = tr.hintPair(ClassicTime{Sequence: -1}, nil, nil, true, &left)
		if tr.compiledCount != 0 || count != 0 || left != 7 {
			t.Fatal("零SEQS误消费旧tuple")
		}
	})
	t.Run("global_F0_keeps_left_and_no_current_sequence", func(t *testing.T) {
		keys := []TrackKey{{Frame: 0, Value: [4]float32{0}}, {Frame: 128, Value: [4]float32{128}}, {Frame: 32, Value: [4]float32{64}}, {Frame: 160, Value: [4]float32{64}}}
		tr, err := compileClassicTrack(&Track{Dimensions: 3, GlobalSequence: 0, Interpolation: 1, Keys: keys}, []Sequence{{End: 200}}, []uint32{200}, 3, false)
		if err != nil {
			t.Fatal(err)
		}
		left := uint32(0)
		tr.hintPair(ClassicTime{Sequence: 0, GlobalElapsedMS: 150}, []ClassicSequenceInfo{{End: 200}}, []uint32{200}, false, &left)
		value := tr.hintVector(ClassicTime{Sequence: -1, GlobalElapsedMS: 50}, []ClassicSequenceInfo{{End: 200}}, []uint32{200}, [3]float32{}, false, &left)
		if left != 2 || value[0] != 64 {
			t.Fatal("global被F0或-1清历史", left, value)
		}
	})
}

func TestR46NodePoseHistoryCloneWarmAndFailure(t *testing.T) {
	t.Run("failed_prepare_keeps_old_banks", func(t *testing.T) {
		for _, ordinary := range []bool{true, false} {
			bone := r46Translation
			if !ordinary {
				bone = "Billboarded, " + bone
			}
			p := r37Compile(t, r46BankSource(r46Translation, bone)).nodePose
			before, err := p.NewState()
			if err != nil {
				t.Fatal(err)
			}
			type0, type3 := unsafe.SliceData(before.type0), unsafe.SliceData(before.type3)
			in := r46Input(150, false, 1)
			in.Ordinary = ordinary
			in.Camera = r49Camera()
			control, _, err := p.Prepare(before, in)
			if err != nil || control.type0[0].left[0] != 2 || control.type3[0].left[0] != 2 {
				t.Fatal("失败夹具未先到两银行真实变化", ordinary, err)
			}
			if ordinary {
				in.InstanceWorld[0] = float32(math.NaN())
			} else {
				in.Camera.Present = false
			}
			next, result, err := p.Prepare(before, in)
			if err == nil || next != nil || result != nil || before.type0[0] != (nodeHint{}) || before.type3[0] != (nodeHint{}) || unsafe.SliceData(before.type0) != type0 || unsafe.SliceData(before.type3) != type3 {
				t.Fatal("取样后失败泄露候选或改写旧银行", ordinary, err)
			}
		}
	})
	global := strings.Replace(r46Translation, "Linear,", "Linear, GlobalSeqId 0,", 1) + `Rotation 4 { DontInterp,GlobalSeqId 0,0:{0,0,0,1},128:{0,0,0,1},32:{0,0,0,1},160:{0,0,0,1}, } Scaling 4 { Linear,GlobalSeqId 0,0:{1,1,1},128:{1,1,1},32:{1,1,1},160:{1,1,1}, }`
	source := strings.Replace(string(r16MixedSource(false)), `Bone "b" { ObjectId 0, }`, `Bone "b" { ObjectId 0, `+global+` }`, 1)
	source = strings.Replace(source, "Interval {0,1000}", "Interval {0,200}", 1)
	source = strings.Replace(source, "Duration 1000", "Duration 200", 1)
	s := r16New(t, r16Compile(t, []byte(source)))
	c := r16Candidate(t, s, 1, 1)
	frame := int32(150)
	glob := uint32(150)
	if err := c.SetPlayback(ModelPlaybackInput{FrameMS: &frame, GlobalElapsedMS: &glob}); err != nil {
		t.Fatal(err)
	}
	pose := r16Pose(0)
	pose.NodeDomain = ClassicNodeGameArithmetic
	if err := c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 1, nil }}); err != nil {
		t.Fatal(err)
	}
	s, pub, err := c.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	if s.nodeHints.type3[0].left != [3]uint32{2, 2, 2} || s.WarmClone() != s {
		t.Fatal("三left或暖根", s.nodeHints)
	}
	clone, err := s.CloneNative(RibbonModelKey{"r16", 2, 1}, 100, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	if clone.controller.flags&0x41 != 0 || clone.nodeHints.type3[0].left != [3]uint32{2, 2, 2} || &clone.nodeHints.type3[0] == &s.nodeHints.type3[0] {
		t.Fatal("native clone错误清普通hint")
	}
	c = r16Candidate(t, clone, 2, 1)
	glob = 50
	if err = c.SetPlayback(ModelPlaybackInput{GlobalElapsedMS: &glob}); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("本轮后段失败")
	if err = c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, failure }}); !errors.Is(err, failure) {
		t.Fatal("失败未到真实hook", err)
	}
	c.Abort()
	if clone.nodeHints.type3[0].left != [3]uint32{2, 2, 2} || pub.NodePose().info.Key.ModelInstanceID != 1 {
		t.Fatal("abort写了before或旧只读头")
	}
	c = r16Candidate(t, clone, 2, 1)
	if err = c.SetPlayback(ModelPlaybackInput{GlobalElapsedMS: &glob}); err != nil {
		t.Fatal(err)
	}
	if err = c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 2, nil }}); err != nil {
		t.Fatal(err)
	}
	_, p, err := c.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	w, _ := p.NodePose().NodeWorld(0)
	if w[9] != 64 || p.NodePose().info.PreF {
		t.Fatal("clone F0 global继承不可见", w, p.NodePose().Info())
	}
}

func TestR46NodePoseCommonConsumersAndReframe(t *testing.T) {
	source := r37Source(r46Translation, 200, true)
	classic := r37Compile(t, source)
	ribbon := r16Compile(t, source)
	pre2 := r16PRE2Definition(t, source)
	if classic.nodePose.info.Key != ribbon.nodePose.info.Key || classic.nodePose.info.Key != pre2.nodePose.info.Key {
		t.Fatal("三冷编译没有同一计划身份")
	}
	s := r16New(t, ribbon)
	c := r16Candidate(t, s, 1, 1)
	frame := int32(64)
	if err := c.SetPlayback(ModelPlaybackInput{FrameMS: &frame}); err != nil {
		t.Fatal(err)
	}
	ps := r13System(t)
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, ps, pre2, key)
	ps = r16PRE2Candidate(t, ps, r16Stamp(1))
	pose := r16Pose(0)
	pose.NodeDomain = ClassicNodeGameArithmetic
	if err := c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 1, nil }, PublishPRE2Node: func(n *ModelNodePublication) error { return ps.PublishModelNode(key, n) }}); err != nil {
		t.Fatal("真实混合链未到断言", err)
	}
	s, pub, err := c.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	result := pub.NodePose()
	if result == nil || pub.ClassicInput(255).NodePose != result {
		t.Fatal("publication没有借共同结果")
	}
	originalInfo := result.Info()
	before := ribbonCopy(s.nodeHints.type3)
	beforeStacks := append([]nativeNodeMatrix(nil), result.body.stacks...)
	for i := 0; i < 2; i++ {
		input := PRE2PublishInput{NodeDomain: ClassicNodeGameArithmetic, Time: result.info.Time, ModelWorld: result.body.instanceWorld, Camera: result.info.Camera, NodePose: result}
		stacks, err := pre2.sampleNodes(input)
		if err != nil {
			t.Fatal(err)
		}
		if stacks.plan != pre2.plan || unsafe.SliceData(stacks.stacks) != unsafe.SliceData(result.body.stacks) {
			t.Fatal("PRE2视图没有直接借用已冻结的共同矩阵")
		}
		for j, node := range pre2.plan.nodes {
			if stacks.stack(j) != result.body.stacks[node.index] {
				t.Fatal("压缩槽误当visual ID", j, node.index)
			}
		}
		in := r46ClassicInput(t, classic, result)
		sample, err := classic.NewSampler().Sample(in)
		if err != nil || sample.Groups[0][9] != 64 {
			t.Fatal("Classic未消费实际共同矩阵", err, sample.Groups)
		}
	}
	if !reflect.DeepEqual(before, s.nodeHints.type3) || !reflect.DeepEqual(beforeStacks, result.body.stacks) {
		t.Fatal("多消费者重复推进carry或改写旧矩阵")
	}
	stamp := r16Stamp(2)
	stamp.PosePublishSerial = 4
	reframed, err := result.Reframe(stamp)
	if err != nil || reframed.body != result.body || reframed.info.LastPoseStamp != result.info.LastPoseStamp || reframed.info.PosePublishSerial != 4 || result.info.SampleSerial != 1 {
		t.Fatal("pose=false新事件或重封串写", err)
	}
	wantReframed := originalInfo
	wantReframed.RibbonFrameStamp = stamp
	if reframed.Info() != wantReframed {
		t.Fatal("重封改变了stamp以外的公开字段", reframed.Info(), wantReframed)
	}
	cloneKey := RibbonModelKey{"r16", 2, 1}
	clone, err := s.CloneNative(cloneKey, 100, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	clonedPose := clone.publication.NodePose()
	wantClone := originalInfo
	wantClone.Key, wantClone.DocID = cloneKey, cloneKey.DocID
	if clonedPose.Info() != wantClone || clonedPose.body == result.body || unsafe.SliceData(clonedPose.body.stacks) == unsafe.SliceData(result.body.stacks) || unsafe.SliceData(clonedPose.body.worlds) == unsafe.SliceData(result.body.worlds) {
		t.Fatal("显式Clone丢失World、摘要或实例头隔离", clonedPose.Info(), wantClone)
	}
	bad := *result
	// 第十四批定义元数据归既有definition；坏来源只改独立头，不能污染真实共享定义。
	badDefinition := *result.definition
	badDefinition.info.Key[0] ^= 1
	bad.definition = &badDefinition
	if _, err = classic.NewSampler().Sample(r46ClassicInput(t, classic, &bad)); err == nil {
		t.Fatal("不同计划结果被接纳")
	}
	if _, err = pre2.sampleNodes(PRE2PublishInput{NodeDomain: ClassicNodeGameArithmetic, Time: bad.info.Time, ModelWorld: bad.body.instanceWorld, Camera: bad.info.Camera, NodePose: &bad}); err == nil {
		t.Fatal("PRE2将坏共同姿态回退为本地重采样")
	}
	for _, change := range []func(*NodePoseResult){
		func(p *NodePoseResult) { p.definition = nil },
		func(p *NodePoseResult) { p.definition.info.SourceSHA[0] ^= 1 },
		func(p *NodePoseResult) { p.definition.info.Format++ },
		func(p *NodePoseResult) { p.definition.info.Target++ },
		func(p *NodePoseResult) { p.body = nil },
	} {
		broken, definition := *result, *result.definition
		broken.definition = &definition
		change(&broken)
		if err := validateNodePose(&broken, result.definition, result.info.NodeDomain, result.info.Time, result.body.instanceWorld, result.info.Camera); err == nil || err.Error() != "节点pose来源或执行域不符" {
			t.Fatal("定义元数据迁移丢失完整来源门", err)
		}
	}
	brokenWorld := *result
	// 第十六批body含原子缓存，坏World夹具独立构造未请求摘要的正文，不复制atomic。
	brokenWorld.body = &nodePoseBody{globals: result.body.globals, stacks: result.body.stacks, worlds: result.body.worlds, instanceWorld: result.body.instanceWorld, inputKey: result.body.inputKey, hasInputKey: result.body.hasInputKey}
	brokenWorld.body.instanceWorld[12]++
	if err := validateNodePose(&brokenWorld, result.definition, result.info.NodeDomain, result.info.Time, result.body.instanceWorld, result.info.Camera); err == nil || err.Error() != "节点pose不是本次真实输入" || result.Info() != originalInfo {
		t.Fatal("World迁移丢失真实输入门或污染旧正文", err)
	}
}

func TestR46NodePoseBudgetAndAllocationOwnership(t *testing.T) {
	t.Run("matrix_columns_capacity_and_ownership", func(t *testing.T) {
		definitions, _ := r77CompileAttachments(t, []byte(r86axStaticNodeSource), ClassicTextMDL)
		p := definitions.NodePose
		cold, err := p.NewState()
		if err != nil {
			t.Fatal(err)
		}
		state, old := r46Prepare(t, p, cold, 0, false, 1)
		// 第十七批布局观察来自node_pose.go矩阵构造：两视图完整cap隔离，真实Prepare只写本次块。
		if len(old.body.stacks) != 3 || cap(old.body.stacks) != 3 || len(old.body.worlds) != 3 || cap(old.body.worlds) != 3 {
			t.Fatal("两矩阵视图没有保完整长度和容量")
		}
		for i := range old.body.stacks[:cap(old.body.stacks)] {
			for j := range old.body.worlds[:cap(old.body.worlds)] {
				if &old.body.stacks[i] == &old.body.worlds[j] {
					t.Fatal("两列完整容量发生重叠", i, j)
				}
			}
		}
		oldStacks, oldWorlds := append([]nativeNodeMatrix(nil), old.body.stacks...), append([]nativeNodeMatrix(nil), old.body.worlds...)
		in := r46Input(50, true, 2)
		in.Previous, in.InstanceWorld[12] = old, 5
		_, current, err := p.Prepare(state, in)
		if err != nil {
			t.Fatal(err)
		}
		for _, previous := range [][]nativeNodeMatrix{old.body.stacks, old.body.worlds} {
			for _, next := range [][]nativeNodeMatrix{current.body.stacks, current.body.worlds} {
				for i := range previous {
					for j := range next {
						if &previous[i] == &next[j] {
							t.Fatal("非复用Prepare覆盖了旧矩阵块", i, j)
						}
					}
				}
			}
		}
		world, err := current.NodeWorld(1)
		if err != nil || world[9] != 5 || !reflect.DeepEqual(old.body.stacks, oldStacks) || !reflect.DeepEqual(old.body.worlds, oldWorlds) {
			t.Fatal("新World求值或旧正文隔离改变", world, err)
		}
	})
	t.Run("zero_node_columns_remain_non_nil", func(t *testing.T) {
		model, err := ParseMDLSource([]byte(`Version { FormatVersion 800, }`))
		if err != nil {
			t.Fatal(err)
		}
		// 零节点计划沿node_pose.go既有冷编译入口取得，不伪造已发布结果。
		p, err := compileNodePoseDefinition(model, ClassicDefinitionKey{}, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}, nil, nil, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		cold, err := p.NewState()
		if err != nil {
			t.Fatal(err)
		}
		in := r46Input(0, false, 1)
		in.Time.Sequence = -1
		_, result, err := p.Prepare(cold, in)
		if err != nil || result.body.stacks == nil || result.body.worlds == nil || len(result.body.stacks) != 0 || cap(result.body.stacks) != 0 || len(result.body.worlds) != 0 || cap(result.body.worlds) != 0 {
			t.Fatal("零节点矩阵列失去原非nil空语义", err)
		}
	})
	d := r37Compile(t, r37Source(r46Translation, 200, false))
	p := d.nodePose
	cold, _ := p.NewState()
	next, result := r46Prepare(t, p, cold, 64, false, 1)
	q, err := p.Quote()
	if err != nil {
		t.Fatal(err)
	}
	measure := func(roots []NodePoseBudgetRoot) uint64 {
		var n uint64
		err := VisitNodePoseAllocations(roots, func(_ any, b uint64) error { n += b; return nil })
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	one := measure([]NodePoseBudgetRoot{{State: next, Result: result}})
	// 第十六批Prepare尚未请求摘要，实际分配严格少于Quote的32字节摘要预留。
	if one+32 != q.StateBytes+q.ResultBytes || q.WorkStepsUpper < 128+4*8 || q.StateBytes < uint64(unsafe.Sizeof(NodeHintState{}))+12 || unsafe.Sizeof(NodePoseResult{}) >= unsafe.Sizeof(NodePoseResultInfo{}) {
		t.Fatal("实际布局超报价", one, q)
	}
	var upper uint64
	if err = VisitNodePoseAllocationsUpper([]NodePoseBudgetRoot{{State: next, Result: result}}, func(bytes uint64) error { upper += bytes; return nil }); err != nil || upper != one {
		t.Fatal("单根上界遗漏或重复计算移入body的字段", upper, one, err)
	}
	stamp := r16Stamp(2)
	stamp.PosePublishSerial = 1
	retry, err := result.Reframe(stamp)
	if err != nil {
		t.Fatal(err)
	}
	two := measure([]NodePoseBudgetRoot{{State: next, Result: result}, {State: next, Result: retry}})
	if two-one != uint64(unsafe.Sizeof(NodePoseResult{})) {
		t.Fatal("共用body被重复物理归账", one, two)
	}
	ribbon := r16Compile(t, r37Source(r46Translation, 200, true))
	quote, err := QuoteNewRibbonModel(ribbon)
	if err != nil {
		t.Fatal(err)
	}
	budget := r16Budget()
	budget.MaxWorkSteps = quote.WorkStepsUpper - 1
	if _, err = NewRibbonModel(ribbon, RibbonModelCreateInput{Key: RibbonModelKey{"r16", 1, 1}, Budget: budget}); !errors.Is(err, ErrRibbonBudget) {
		t.Fatal("紧预算未先拒", err)
	}
	bad := r46Input(64, false, 2)
	bad.InstanceWorld[0] = float32(math.NaN())
	if _, _, err = p.Prepare(next, bad); err == nil || next.type3[0].left[0] != 0 {
		t.Fatal("失败写了before", err)
	}
}

func TestR46NodePoseOutputCacheKeepsDistinctHistory(t *testing.T) {
	d := r37Compile(t, r37Source(r46Translation, 200, false))
	p := d.nodePose
	cold, _ := p.NewState()
	a, ra := r46Prepare(t, p, cold, 64, false, 1)
	b, rb := r46Prepare(t, p, a, 150, true, 2)
	ka, err := d.PrepareSampleKey(r46ClassicInput(t, d, ra))
	if err != nil {
		t.Fatal(err)
	}
	kb, err := d.PrepareSampleKey(r46ClassicInput(t, d, rb))
	if err != nil {
		t.Fatal(err)
	}
	if a.type3[0].left[0] != 0 || b.type3[0].left[0] != 2 || ra.Info().BodyKey != rb.Info().BodyKey || !ka.Equivalent(kb) {
		t.Fatal("同正文未保独立历史或未命中证明")
	}
	_, history := r46Prepare(t, p, b, 50, true, 3)
	_, fresh := r46Prepare(t, p, cold, 50, false, 3)
	hw, _ := history.NodeWorld(0)
	fw, _ := fresh.NodeWorld(0)
	if hw[9] != 64 || fw[9] != 50 || history.Info().BodyKey == fresh.Info().BodyKey {
		t.Fatal("下一历史未分叉", hw, fw)
	}
	if ra.info.Time.FrameMS != 64 || rb.info.Time.FrameMS != 150 || a.type3[0].left[0] != 0 {
		t.Fatal("旧result或旧carry串写")
	}
}
