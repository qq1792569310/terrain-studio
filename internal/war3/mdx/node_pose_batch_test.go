package mdx

import (
	"math"
	"slices"
	"sync"
	"testing"
	"unsafe"
)

// 私有观察来自node_pose.go的不可变银行/矩阵及node_pose_batch.go的帧内条目；
// 参照始终从调用前的同一历史或独立NewState调用原Prepare，不从批次输出回填。
func TestNodePoseSampleBatchSharingAndIsolation(t *testing.T) {
	source := append(r46BankSource(r46Translation+"BillboardedLockZ,", `Translation 3 { Linear, GlobalSeqId 0, 0:{0,0,0},100:{10,0,0},200:{20,0,0}, }`), []byte(`GlobalSequences 1 { Duration 200, }`)...)
	d := r37Compile(t, source).nodePose
	type outcome struct {
		next *NodeHintState
		pose *NodePoseResult
		err  error
	}
	compare := func(t *testing.T, d *NodePoseDefinition, before *NodeHintState, in NodePosePrepareInput, got outcome) {
		t.Helper()
		if before == nil {
			var err error
			before, err = d.NewState()
			if err != nil {
				t.Fatal("合法参照冷起失败", err)
			}
		}
		wantState, want, err := d.Prepare(before, in)
		if err != nil {
			if got.err == nil || got.err.Error() != err.Error() || got.next != nil || got.pose != nil {
				t.Fatal("批次改变原错误或发布了失败结果", got.err, err)
			}
			return
		}
		if got.err != nil || got.next == nil || got.pose == nil {
			t.Fatal("合法批次未到目标断言", got.err)
		}
		if got.next.definition != wantState.definition || !slices.Equal(got.next.type0, wantState.type0) || !slices.Equal(got.next.type3, wantState.type3) {
			t.Fatal("批次改变原hint历史")
		}
		if got.pose.Info() != want.Info() || !slices.Equal(got.pose.body.globals, want.body.globals) || got.pose.body.hasInputKey != want.body.hasInputKey || got.pose.body.inputKey != want.body.inputKey {
			t.Fatal("批次改变完整发布头、GLBS或采样键", got.pose.Info(), want.Info())
		}
		for _, pair := range [][2][]nativeNodeMatrix{{got.pose.body.stacks, want.body.stacks}, {got.pose.body.worlds, want.body.worlds}} {
			if len(pair[0]) != len(pair[1]) {
				t.Fatal("矩阵目录长度改变")
			}
			for i := range pair[0] {
				if !classicSampleFloatBits(pair[0][i][:], pair[1][i][:]) {
					t.Fatal("批次矩阵位型与原Prepare不同", i)
				}
			}
		}
	}
	parallel := func(t *testing.T, batch *NodePoseSampleBatch, before *NodeHintState, inputs []NodePosePrepareInput) []outcome {
		t.Helper()
		out := make([]outcome, len(inputs))
		start := make(chan struct{})
		var wait sync.WaitGroup
		for i, in := range inputs {
			wait.Add(1)
			go func() {
				defer wait.Done()
				<-start
				out[i].next, out[i].pose, out[i].err = batch.Prepare(d, before, in)
			}()
		}
		close(start)
		wait.Wait()
		for i := range out {
			compare(t, d, before, inputs[i], out[i])
		}
		return out
	}
	input := r46Input(150, false, 1)
	input.Camera = r49Camera()

	t.Run("concurrent_cold_and_warm_instances", func(t *testing.T) {
		inputs := make([]NodePosePrepareInput, 8)
		for i := range inputs {
			in := input
			in.Stamp = RibbonFrameStamp{DocID: "batch", Revision: uint64(i + 1), TerrainOrder: 2, SimulationRevision: 3, SampleSerial: uint64(i + 4), PosePublishSerial: 5, CameraRevision: uint64(i + 6)}
			in.Key = RibbonModelKey{DocID: "batch", ModelInstanceID: uint64(i + 1), Generation: uint64(i + 2)}
			in.InstanceWorld[12], in.Camera.Direction[0] = float32(i*5), float32(i)*.1
			inputs[i] = in
		}
		var coldBatch NodePoseSampleBatch
		cold := parallel(t, &coldBatch, nil, inputs)
		if len(coldBatch.entries) != 1 || cold[0].next.type0[0].left[0] != 2 || cold[0].next.type3[0].left[0] != 1 {
			t.Fatal("并发nil冷起未形成唯一共享取样及真实历史")
		}
		for i, got := range cold {
			if got.next != cold[0].next || unsafe.SliceData(got.pose.body.globals) != unsafe.SliceData(cold[0].pose.body.globals) {
				t.Fatal("同键冷起未共享同一次hint或GLBS", i)
			}
			if i != 0 && (got.pose == cold[0].pose || got.pose.body == cold[0].pose.body || unsafe.SliceData(got.pose.body.worlds) == unsafe.SliceData(cold[0].pose.body.worlds)) {
				t.Fatal("不同实例错误共用发布头或矩阵", i)
			}
			inputs[i].Previous, inputs[i].PreF = got.pose, true
			inputs[i].Time.GlobalElapsedMS += 200
			inputs[i].Stamp.SampleSerial += 20
		}
		var warmBatch NodePoseSampleBatch
		warm := parallel(t, &warmBatch, cold[0].next, inputs)
		if len(warmBatch.entries) != 1 {
			t.Fatal("同根暖态没有共用一次取样")
		}
		for i, got := range warm {
			if got.next != cold[0].next || unsafe.SliceData(got.pose.body.globals) != unsafe.SliceData(warm[0].pose.body.globals) || got.pose.body == cold[i].pose.body {
				t.Fatal("暖态未保原hint根、本次共享GLBS或独立正文头", i)
			}
			if unsafe.SliceData(got.pose.body.stacks) != unsafe.SliceData(cold[i].pose.body.stacks) || unsafe.SliceData(got.pose.body.worlds) != unsafe.SliceData(cold[i].pose.body.worlds) {
				t.Fatal("相同采样未沿实例自己的Previous复用矩阵", i)
			}
		}
	})

	t.Run("complete_time_pref_definition_and_before_keys", func(t *testing.T) {
		before, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		inputs := []NodePosePrepareInput{input, input, input, input, input}
		inputs[1].Time.FrameMS++
		inputs[2].Time.GlobalElapsedMS++
		inputs[3].Time.Sequence = -1
		inputs[4].PreF = true
		var batch NodePoseSampleBatch
		out := parallel(t, &batch, before, inputs)
		if len(batch.entries) != len(inputs) {
			t.Fatal("完整Time或PreF被省出取样键")
		}
		other := r37Compile(t, source).nodePose
		for _, tc := range []struct {
			definition *NodePoseDefinition
			before     *NodeHintState
		}{{d, nil}, {d, cloneNodeHintState(before)}, {other, before}} {
			next, pose, err := batch.Prepare(tc.definition, tc.before, input)
			got := outcome{next, pose, err}
			compare(t, tc.definition, tc.before, input, got)
			out = append(out, got)
			if len(batch.entries) != len(out) {
				t.Fatal("nil、不同before指针或完整definition指针被合并")
			}
		}
		for i, got := range out {
			for _, old := range out[:i] {
				if unsafe.SliceData(got.pose.body.globals) == unsafe.SliceData(old.pose.body.globals) {
					t.Fatal("不同取样键复用了条目", i)
				}
			}
		}
		if out[0].next == out[6].next || !slices.Equal(out[0].next.type0, out[6].next.type0) || !slices.Equal(out[0].next.type3, out[6].next.type3) {
			t.Fatal("值相等的不同before未保持独立后继根")
		}
	})

	t.Run("successor_cow_and_nonmonotonic_history", func(t *testing.T) {
		d := r37Compile(t, r46BankSource(r46Translation, "")).nodePose
		var firstBatch NodePoseSampleBatch
		firstInput := r46Input(50, false, 1)
		before, first, err := firstBatch.Prepare(d, nil, firstInput)
		compare(t, d, nil, firstInput, outcome{before, first, err})
		oldInfo, old0, old3 := first.Info(), slices.Clone(before.type0), slices.Clone(before.type3)
		var nextBatch NodePoseSampleBatch
		nextInput := r46Input(150, true, 2)
		nextInput.Previous = first
		next, second, err := nextBatch.Prepare(d, before, nextInput)
		compare(t, d, before, nextInput, outcome{next, second, err})
		if next == before || unsafe.SliceData(next.type0) == unsafe.SliceData(before.type0) || unsafe.SliceData(next.type3) != unsafe.SliceData(before.type3) || next.type0[0].left[0] != 2 {
			t.Fatal("后继left变化未按单银行COW")
		}
		var forkBatch NodePoseSampleBatch
		forkInput := r46Input(50, true, 3)
		warm, warmPose, err := forkBatch.Prepare(d, next, forkInput)
		compare(t, d, next, forkInput, outcome{warm, warmPose, err})
		fresh, freshPose, err := forkBatch.Prepare(d, before, forkInput)
		compare(t, d, before, forkInput, outcome{fresh, freshPose, err})
		warmWorld, _ := warmPose.NodeWorld(0)
		freshWorld, _ := freshPose.NodeWorld(0)
		if warm != next || fresh != before || warmWorld[9] != 64 || freshWorld[9] != 50 || len(forkBatch.entries) != 2 {
			t.Fatal("非单调源键丢失旧left分叉", warmWorld, freshWorld)
		}
		if first.Info() != oldInfo || !slices.Equal(before.type0, old0) || !slices.Equal(before.type3, old3) {
			t.Fatal("共享后继写坏保留的旧结果或历史根")
		}
	})

	t.Run("explicit_globals_nonordinary_and_static_fallback", func(t *testing.T) {
		static := r37Compile(t, r46BankSource("", "")).nodePose
		if !static.StaticBody() {
			t.Fatal("静态夹具未到目标路径")
		}
		for _, name := range []string{"explicit_globals", "nonordinary", "static"} {
			t.Run(name, func(t *testing.T) {
				definition, in := d, input
				switch name {
				case "explicit_globals":
					in.GlobalFrames = []uint32{175}
				case "nonordinary":
					in.Ordinary = false
				case "static":
					definition = static
				}
				var batch NodePoseSampleBatch
				next, pose, err := batch.Prepare(definition, nil, in)
				compare(t, definition, nil, in, outcome{next, pose, err})
				other, second, err := batch.Prepare(definition, nil, in)
				compare(t, definition, nil, in, outcome{other, second, err})
				if len(batch.entries) != 0 || next == other {
					t.Fatal("原路径被新增共享或nil冷起被全局化")
				}
				if in.GlobalFrames != nil {
					in.GlobalFrames[0] = 17
					if frame, _ := pose.GlobalFrame(0); frame != 175 || unsafe.SliceData(pose.body.globals) == unsafe.SliceData(second.body.globals) {
						t.Fatal("显式global外部切片泄漏或被批次合并")
					}
				}
			})
		}
	})

	t.Run("original_validation_on_cache_hits", func(t *testing.T) {
		before, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		var batch NodePoseSampleBatch
		next, pose, err := batch.Prepare(d, before, input)
		compare(t, d, before, input, outcome{next, pose, err})
		for _, change := range []func(*NodePosePrepareInput){
			func(in *NodePosePrepareInput) { in.Camera.Present = false },
			func(in *NodePosePrepareInput) { in.Camera.Eye[0] = float32(math.NaN()) },
			func(in *NodePosePrepareInput) { in.InstanceWorld[0] = float32(math.NaN()) },
			func(in *NodePosePrepareInput) { in.NodeDomain = ClassicNodeLegacy },
			func(in *NodePosePrepareInput) { in.Time.Sequence = -2 },
			func(in *NodePosePrepareInput) { in.Time.Sequence = 1 },
			func(in *NodePosePrepareInput) { in.Time.FrameMS = 201 },
			func(in *NodePosePrepareInput) { in.GlobalFrames = []uint32{} },
		} {
			in := input
			in.Previous = pose
			change(&in)
			next, result, err := batch.Prepare(d, before, in)
			compare(t, d, before, in, outcome{next, result, err})
			if err == nil {
				t.Fatal("坏输入未到原错误路径")
			}
		}
		for _, change := range []func(*NodeHintState){
			func(state *NodeHintState) { state.definition[0] ^= 1 },
			func(state *NodeHintState) { state.type0 = state.type0[:0] },
			func(state *NodeHintState) { state.type3 = state.type3[:0] },
		} {
			bad := cloneNodeHintState(before)
			change(bad)
			next, result, err := batch.Prepare(d, bad, input)
			compare(t, d, bad, input, outcome{next, result, err})
			if err == nil {
				t.Fatal("坏历史未到原来源检查")
			}
		}
		if len(batch.entries) != 1 {
			t.Fatal("失败验证新增了无效共享项")
		}
		if _, _, err := d.Prepare(nil, input); err == nil {
			t.Fatal("原Prepare入口错误接受nil历史")
		}
		if next, pose, err := batch.Prepare(nil, nil, input); err != ErrClassicUnsupported || next != nil || pose != nil {
			t.Fatal("空定义改变原NewState错误", err)
		}
	})
}
