package mdx

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

// 合法源和矩阵期望在首次执行前固定：实例T(10,20,30)·S(2,3,4)，三个pivot依次为
// (1,2,3)、(2,3,5)、(4,6,8)，无TRS时world均为实例矩阵，末栈平移为(18,38,62)。
const r86axNodeSequences = `Sequences 1 { Anim "Stand" { Interval {0,200}, } }`
const r86axStaticNodeSource = `Version { FormatVersion 800, }
` + r86axNodeSequences + `
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Helper "middle" { ObjectId 1, Parent 0, }
Attachment "child" { ObjectId 2, Parent 1, Path "", AttachmentID 7,
 Visibility 2 { Linear, 0:1, 200:0, }
}
PivotPoints 3 { {1,2,3},{2,3,5},{4,6,8}, }
`

func r86axNodeInput(frame int32, sample uint64) NodePosePrepareInput {
	in := r46Input(frame, sample != 1, sample)
	in.InstanceWorld = [16]float32{0: 2, 5: 3, 10: 4, 15: 1, 12: 10, 13: 20, 14: 30}
	return in
}

func r86axPrepareNode(t testing.TB, d *NodePoseDefinition, before *NodeHintState, in NodePosePrepareInput) (*NodeHintState, *NodePoseResult) {
	t.Helper()
	next, pose, err := d.Prepare(before, in)
	if err != nil {
		t.Fatal("合法Prepare未到目标断言", err)
	}
	return next, pose
}

func TestR86axStaticNodeBodyReuseAndConsumers(t *testing.T) {
	t.Run("zero_result_reads", func(t *testing.T) {
		var absent *NodePoseResult
		empty := &NodePoseResult{}
		if absent.Info() != (NodePoseResultInfo{}) || empty.Info() != (NodePoseResultInfo{}) || absent.ClassicInput(73) != (ClassicSampleInput{Opacity: 73}) || empty.ClassicInput(73) != (ClassicSampleInput{Opacity: 73, NodePose: empty}) {
			t.Fatal("空结果或零值读面改变")
		}
	})
	t.Run("current_time_immutable_flight_and_allocation_roots", func(t *testing.T) {
		definitions, _ := r77CompileAttachments(t, []byte(r86axStaticNodeSource), ClassicTextMDL)
		d := definitions.NodePose
		if !d.StaticBody() {
			t.Fatal("附件可见性错误影响静态节点资格")
		}
		cold, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		before, old := r86axPrepareNode(t, d, cold, r86axNodeInput(0, 1))
		oldInfo := old.Info()
		// 内部观察来自node_pose.go的不可变body、第十二批未变NodeHintState共享及visitor合同；
		// type0/type3来源与三left布局沿node_hint.go和compileNodePoseRoots，不改源键或合成结果。
		oldGlobals, oldStacks, oldWorlds := slices.Clone(old.body.globals), slices.Clone(old.body.stacks), slices.Clone(old.body.worlds)
		oldType0, oldType3 := slices.Clone(before.type0), slices.Clone(before.type3)
		in := r86axNodeInput(50, 2)
		in.Previous, in.Camera = old, r49Camera()
		next, current := r86axPrepareNode(t, d, before, in)
		info := current.Info()
		if current == old || current.body != old.body || info.BodyKey != oldInfo.BodyKey || info.RibbonFrameStamp != in.Stamp || info.LastPoseStamp != in.Stamp || info.Time != in.Time || info.Camera != in.Camera || info.InstanceWorld != in.InstanceWorld || info.PreF != in.PreF || info.Key != in.Key || !info.Ordinary || !info.Published {
			t.Fatal("静态正文未共享或新逻辑外头不完整", info)
		}
		// 第十四批公开DTO从结果头、定义与body组装；期望沿真实输入和原逐word摘要独立填写。
		definitionInfo := d.Info()
		wantInfo := NodePoseResultInfo{RibbonFrameStamp: in.Stamp, Key: in.Key, Ordinary: true, DefinitionKey: definitionInfo.Key, SourceSHA: definitionInfo.SourceSHA, Format: definitionInfo.Format, Target: definitionInfo.Target, NodeDomain: in.NodeDomain, LastPoseStamp: in.Stamp, Time: in.Time, InstanceWorld: in.InstanceWorld, Camera: in.Camera, PreF: in.PreF, Published: true, BodyKey: r115NodePoseOldWordKey(current)}
		if info != wantInfo || current.ClassicInput(73) != (ClassicSampleInput{Time: in.Time, InstanceWorld: in.InstanceWorld, Camera: in.Camera, Opacity: 73, NodePose: current}) {
			t.Fatal("完整Info或ClassicInput漏字段", info, wantInfo)
		}
		if next != before || !slices.Equal(next.type0, oldType0) || !slices.Equal(next.type3, oldType3) {
			t.Fatal("无轨历史未共享原根或错误推进")
		}
		wantWorld := ClassicMatrix48{0: 2, 4: 3, 8: 4, 9: 10, 10: 20, 11: 30}
		wantStack := ClassicMatrix48{0: 2, 4: 3, 8: 4, 9: 18, 10: 38, 11: 62}
		for node := uint32(0); node < 3; node++ {
			world, err := current.NodeWorld(node)
			if err != nil || world != wantWorld {
				t.Fatal("非零pivot父链的独立world期望不符", node, world, err)
			}
		}
		stack, err := current.NodeStack(2)
		if err != nil || stack != wantStack {
			t.Fatal("非零pivot末栈期望不符", stack, err)
		}
		for _, tc := range []struct {
			pose       *NodePoseResult
			visibility float32
		}{{old, 1}, {current, .75}} {
			attachments, err := definitions.Attachments.Sample(tc.pose)
			if err != nil || len(attachments) != 1 || attachments[0].World != wantStack || attachments[0].Visibility != tc.visibility {
				t.Fatal("附件未消费同正文的新逻辑时间", attachments, err)
			}
		}
		badBody := *current
		badBody.body = nil
		if _, err := definitions.Attachments.Sample(&badBody); err == nil || err.Error() != "ATCH共同pose：节点pose来源或执行域不符" {
			t.Fatal("缺正文结果绕过原来源错误边界", err)
		}
		measure := func(roots []NodePoseBudgetRoot) uint64 {
			var bytes uint64
			if err := VisitNodePoseAllocations(roots, func(_ any, size uint64) error { bytes += size; return nil }); err != nil {
				t.Fatal(err)
			}
			return bytes
		}
		one := measure([]NodePoseBudgetRoot{{State: before, Result: old}})
		two := measure([]NodePoseBudgetRoot{{State: before, Result: old}, {State: next, Result: current}})
		quote, err := d.Quote()
		if err != nil || two-one != uint64(unsafe.Sizeof(NodePoseResult{})) {
			t.Fatal("共享正文或hint被重复归账或新结果头漏账", one, two, quote, err)
		}
		staticStamp, staticTime, staticCamera := r16Stamp(3), ClassicTime{Sequence: 0, FrameMS: 75, GlobalElapsedMS: 75}, r49Camera()
		staticCamera.Eye[0]++
		var reused *NodePoseResult
		if allocations := testing.AllocsPerRun(10, func() {
			reused, err = current.ReuseStatic(staticStamp, staticTime, staticCamera)
		}); err != nil || allocations != 1 {
			t.Fatal("静态重封没有只分配独立结果头", allocations, err)
		}
		wantStatic := wantInfo
		wantStatic.RibbonFrameStamp, wantStatic.LastPoseStamp = staticStamp, staticStamp
		wantStatic.Time, wantStatic.Camera, wantStatic.PreF = staticTime, staticCamera, true
		if reused == current || reused.body != current.body || reused.Info() != wantStatic || current.Info() != wantInfo || old.Info() != oldInfo {
			t.Fatal("静态重封漏更新本头或改写旧World、摘要及头")
		}

		started, stop, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
		go func() {
			close(started)
			for {
				select {
				case <-stop:
					done <- nil
					return
				default:
				}
				for node := uint32(0); node < 3; node++ {
					world, err := old.NodeWorld(node)
					if err != nil || world != wantWorld {
						done <- fmt.Errorf("旧flight的world改变：节点%d，%v，%v", node, world, err)
						return
					}
					if _, err := old.NodeStack(node); err != nil {
						done <- err
						return
					}
				}
				if old.Info() != oldInfo || !slices.Equal(before.type0, oldType0) || !slices.Equal(before.type3, oldType3) {
					done <- fmt.Errorf("旧flight外头或hint改变")
					return
				}
			}
		}()
		<-started
		for i := uint64(3); i < 67; i++ {
			in = r86axNodeInput(int32(i*3%201), i)
			in.Previous, in.PreF = current, i%2 == 0
			next, current, err = d.Prepare(next, in)
			if err != nil {
				break
			}
			runtime.Gosched()
		}
		close(stop)
		readErr := <-done
		if err != nil || readErr != nil {
			t.Fatal("连续发布或旧flight并发只读失败", err, readErr)
		}
		if current.body != old.body || old.Info() != oldInfo || !slices.Equal(old.body.globals, oldGlobals) || !slices.Equal(old.body.stacks, oldStacks) || !slices.Equal(old.body.worlds, oldWorlds) {
			t.Fatal("连续新外头改变了旧正文或失去共享")
		}
	})
	t.Run("zero_sequences_and_unneeded_tracks", func(t *testing.T) {
		for _, zeroSequences := range []bool{false, true} {
			source := r86axStaticNodeSource
			if zeroSequences {
				source = strings.Replace(source, r86axNodeSequences, "", 1)
				source = strings.Replace(source, `Helper "middle" { ObjectId 1, Parent 0, }`, `Helper "middle" { ObjectId 1, Parent 0, Translation 1 { DontInterp, 0:{99,0,0}, } }`, 1)
			} else {
				source = strings.Replace(source, "PivotPoints 3 {", `Helper "unused" { ObjectId 3, Billboarded, Translation 1 { DontInterp, 0:{99,0,0}, } } PivotPoints 4 { {0,0,0},`, 1)
			}
			definitions, _ := r77CompileAttachments(t, []byte(source), ClassicTextMDL)
			d := definitions.NodePose
			cold, err := d.NewState()
			if err != nil {
				t.Fatal(err)
			}
			in := r86axNodeInput(0, 1)
			if zeroSequences {
				in.Time.Sequence = -1
			}
			before, old := r86axPrepareNode(t, d, cold, in)
			in.Stamp, in.Time.FrameMS, in.Previous = r16Stamp(2), 100, old
			_, current := r86axPrepareNode(t, d, before, in)
			world, err := current.NodeWorld(2)
			if err != nil || current.body != old.body || world != (ClassicMatrix48{0: 2, 4: 3, 8: 4, 9: 10, 10: 20, 11: 30}) {
				t.Fatal("以raw键或未参与order节点代替了实际编译资格", zeroSequences, world, err)
			}
		}
	})
}

func TestR86axStaticNodeBodyFallback(t *testing.T) {
	type fallbackCase struct {
		name, nodeFields string
		globals          bool
		reuseMatrices    bool
		change           func(*NodePosePrepareInput)
	}
	cases := []fallbackCase{
		{name: "first_without_previous", change: func(in *NodePosePrepareInput) { in.Previous = nil }},
		{name: "nonordinary", change: func(in *NodePosePrepareInput) { in.Ordinary = false }},
		{name: "world_translation", change: func(in *NodePosePrepareInput) { in.InstanceWorld[12] = 11 }},
		{name: "world_negative_zero", change: func(in *NodePosePrepareInput) { in.InstanceWorld[1] = math.Float32frombits(0x80000000) }},
		{name: "different_definition"},
		{name: "ancestor_translation", nodeFields: `Translation 2 { Linear, 0:{0,0,0}, 200:{200,0,0}, }`},
		{name: "constant_scaling", nodeFields: `Scaling 1 { DontInterp, 0:{1,1,1}, }`, reuseMatrices: true},
		{name: "constant_rotation", nodeFields: `Rotation 1 { DontInterp, 0:{0,0,0,1}, }`, reuseMatrices: true},
		{name: "globals_without_node_tracks", globals: true, reuseMatrices: true},
	}
	for _, flag := range []string{"Billboarded", "BillboardedLockX", "BillboardedLockY", "BillboardedLockZ", "CameraAnchored"} {
		cases = append(cases, fallbackCase{name: flag, nodeFields: flag + ",", reuseMatrices: true})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := strings.Replace(r86axStaticNodeSource, `Helper "middle" { ObjectId 1, Parent 0, }`, `Helper "middle" { ObjectId 1, Parent 0, `+tc.nodeFields+` }`, 1)
			if tc.globals {
				source += "GlobalSequences 1 { Duration 200, }"
			}
			definitions, _ := r77CompileAttachments(t, []byte(source), ClassicTextMDL)
			d := definitions.NodePose
			if d.StaticBody() != (tc.nodeFields == "" && !tc.globals) {
				t.Fatal("静态资格未反映实际节点轨道、相机或全局依赖")
			}
			cold, err := d.NewState()
			if err != nil {
				t.Fatal(err)
			}
			first := r86axNodeInput(0, 1)
			first.Camera = r49Camera()
			before, old := r86axPrepareNode(t, d, cold, first)
			in := r86axNodeInput(100, 2)
			in.Previous, in.Camera = old, first.Camera
			if tc.change != nil {
				tc.change(&in)
			}
			if tc.name == "different_definition" {
				other, _ := r77CompileAttachments(t, []byte(strings.Replace(source, "AttachmentID 7", "AttachmentID 8", 1)), ClassicTextMDL)
				d = other.NodePose
				before, err = d.NewState()
				if err != nil {
					t.Fatal(err)
				}
			}
			_, current := r86axPrepareNode(t, d, before, in)
			if current.body == old.body {
				t.Fatal("动态发布或完整回退错误借用了旧GLBS外壳")
			}
			if (unsafe.SliceData(current.body.stacks) == unsafe.SliceData(old.body.stacks)) != tc.reuseMatrices || (unsafe.SliceData(current.body.worlds) == unsafe.SliceData(old.body.worlds)) != tc.reuseMatrices {
				t.Fatal("实际采样输入未按新合同决定矩阵复用", tc.reuseMatrices)
			}
			if tc.name == "ancestor_translation" || tc.name == "world_translation" {
				wantX := float32(210)
				if tc.name == "world_translation" {
					wantX = 11
				}
				world, err := current.NodeWorld(2)
				if err != nil || world[9] != wantX {
					t.Fatal("fallback没有真实求新矩阵", world, err)
				}
			}
			if tc.globals {
				oldFrame, oldErr := old.GlobalFrame(0)
				frame, err := current.GlobalFrame(0)
				if oldErr != nil || err != nil || oldFrame != 0 || frame != 100 || current.Info().BodyKey != old.Info().BodyKey {
					t.Fatal("相同矩阵BodyKey掩盖了GLBS推进", oldFrame, frame, oldErr, err)
				}
			}
			if tc.name == "world_negative_zero" && current.Info().BodyKey == old.Info().BodyKey {
				t.Fatal("World正负零未保原位型身份")
			}
		})
	}
	t.Run("original_validation_and_failure_atomicity", func(t *testing.T) {
		definitions, _ := r77CompileAttachments(t, []byte(r86axStaticNodeSource), ClassicTextMDL)
		d := definitions.NodePose
		cold, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		before, old := r86axPrepareNode(t, d, cold, r86axNodeInput(0, 1))
		info := old.Info()
		stacks, worlds := slices.Clone(old.body.stacks), slices.Clone(old.body.worlds)
		type0, type3 := slices.Clone(before.type0), slices.Clone(before.type3)
		other, _ := r77CompileAttachments(t, []byte(strings.Replace(r86axStaticNodeSource, "AttachmentID 7", "AttachmentID 8", 1)), ClassicTextMDL)
		wrongState, err := other.NodePose.NewState()
		if err != nil {
			t.Fatal(err)
		}
		invalid := []struct {
			name   string
			change func(*NodePosePrepareInput)
			state  *NodeHintState
		}{
			{"domain", func(in *NodePosePrepareInput) { in.NodeDomain = ClassicNodeLegacy }, before},
			{"nil_state", func(_ *NodePosePrepareInput) {}, nil},
			{"state_definition", func(_ *NodePosePrepareInput) {}, wrongState},
			{"sequence", func(in *NodePosePrepareInput) { in.Time.Sequence = 1 }, before},
			{"frame", func(in *NodePosePrepareInput) { in.Time.FrameMS = 201 }, before},
			{"global_directory", func(in *NodePosePrepareInput) { in.GlobalFrames = []uint32{0} }, before},
			{"world", func(in *NodePosePrepareInput) { in.InstanceWorld[0] = float32(math.NaN()) }, before},
			{"camera", func(in *NodePosePrepareInput) { in.Camera = r49Camera(); in.Camera.Eye[0] = float32(math.NaN()) }, before},
		}
		for _, tc := range invalid {
			t.Run(tc.name, func(t *testing.T) {
				in := r86axNodeInput(100, 2)
				tc.change(&in)
				_, _, originalErr := d.Prepare(tc.state, in)
				in.Previous = old
				next, result, err := d.Prepare(tc.state, in)
				if originalErr == nil || err == nil || err.Error() != originalErr.Error() || next != nil || result != nil {
					t.Fatal("静态复用改变原错误或发布了半结果", originalErr, err)
				}
				if old.Info() != info || !slices.Equal(old.body.stacks, stacks) || !slices.Equal(old.body.worlds, worlds) || !slices.Equal(before.type0, type0) || !slices.Equal(before.type3, type3) {
					t.Fatal("非法输入修改了before或旧flight")
				}
			})
		}
	})
}
