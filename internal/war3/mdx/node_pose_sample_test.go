package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

// 参照冻结自f5bc349的逐44B小端记录，独立于产品的缓冲写法。
func nodeSampleOldRecordKey(samples []nodePoseSample) [32]byte {
	h := sha256.New()
	var b [44]byte
	for _, sample := range samples {
		for i, v := range sample.translation {
			binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(v))
		}
		for i, v := range sample.scale {
			binary.LittleEndian.PutUint32(b[12+i*4:], math.Float32bits(v))
		}
		for i, v := range sample.rotation {
			binary.LittleEndian.PutUint32(b[24+i*4:], math.Float32bits(v))
		}
		write := uint32(0)
		if sample.rotationWrite {
			write = 1
		}
		binary.LittleEndian.PutUint32(b[40:], write)
		h.Write(b[:])
	}
	var key [32]byte
	h.Sum(key[:0])
	return key
}

// 私有观察来源为node_pose.go的冻结body和node_pose_sample.go的本次采样槽；
// expected始终使用同一before和输入、Previous=nil的完整求值，不从复用结果回填。
func nodeSampleCompareFull(t testing.TB, d *NodePoseDefinition, before *NodeHintState, input NodePosePrepareInput, reuse bool) (*NodeHintState, *NodePoseResult) {
	t.Helper()
	fullInput := input
	fullInput.Previous = nil
	wantState, want := r86axPrepareNode(t, d, before, fullInput)
	next, got := r86axPrepareNode(t, d, before, input)
	if !slices.Equal(next.type0, wantState.type0) || !slices.Equal(next.type3, wantState.type3) || next.definition != wantState.definition {
		t.Fatal("复用路径改变了本次hint历史")
	}
	if got.Info() != want.Info() || !slices.Equal(got.body.globals, want.body.globals) {
		t.Fatal("复用路径的输出身份、发布头或GLBS与完整求值不符", got.Info(), want.Info())
	}
	for _, pair := range [][2][]nativeNodeMatrix{{got.body.stacks, want.body.stacks}, {got.body.worlds, want.body.worlds}} {
		if len(pair[0]) != len(pair[1]) {
			t.Fatal("矩阵目录长度改变")
		}
		for i := range pair[0] {
			if !classicSampleFloatBits(pair[0][i][:], pair[1][i][:]) {
				t.Fatal("复用矩阵位型与完整求值不同", i, pair[0][i], pair[1][i])
			}
		}
	}
	if old := input.Previous; old != nil {
		if (unsafe.SliceData(got.body.stacks) == unsafe.SliceData(old.body.stacks)) != reuse || (unsafe.SliceData(got.body.worlds) == unsafe.SliceData(old.body.worlds)) != reuse {
			t.Fatal("实际矩阵backing复用与预期不符", reuse)
		}
		if got == old || got.body == old.body {
			t.Fatal("动态复用借用了旧发布头或GLBS外壳")
		}
	}
	// 第十二批只在实际left变化时分离；原数值和未来历史比较仍在上方及调用者保留。
	changed0, changed3 := !slices.Equal(next.type0, before.type0), !slices.Equal(next.type3, before.type3)
	if (next != before) != (changed0 || changed3) || (unsafe.SliceData(next.type0) != unsafe.SliceData(before.type0)) != changed0 || (unsafe.SliceData(next.type3) != unsafe.SliceData(before.type3)) != changed3 {
		t.Fatal("本次hint未按真实变化共享或分离")
	}
	return next, got
}

func TestNodePoseSampleInputReuseTRSAndHistory(t *testing.T) {
	t.Run("constant_and_changed_trs", func(t *testing.T) {
		for _, tc := range []struct {
			name, track string
			reuse       bool
		}{
			{"constant_translation", `Translation 1 { DontInterp, 0:{3,4,5}, }`, true},
			{"constant_scale", `Scaling 1 { DontInterp, 0:{2,3,4}, }`, true},
			{"constant_rotation", `Rotation 1 { DontInterp, 0:{0,0,1,0}, }`, true},
			{"multiple_equal_keys", `Translation 3 { Linear, 0:{3,4,5},100:{3,4,5},200:{3,4,5}, }`, true},
			{"changed_translation", `Translation 2 { Linear, 0:{0,0,0},200:{200,0,0}, }`, false},
			{"changed_scale", `Scaling 2 { Linear, 0:{1,1,1},200:{3,3,3}, }`, false},
			{"changed_rotation", `Rotation 3 { DontInterp, 0:{0,0,0,1},100:{0,0,1,0},200:{0,0,1,0}, }`, false},
			{"translation_negative_zero", `Translation 3 { DontInterp, 0:{0,0,0},100:{-0,0,0},200:{-0,0,0}, }`, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				d := r37Compile(t, r46BankSource(tc.track, `Scaling 1 { DontInterp, 0:{2,2,2}, }`)).nodePose
				if d.StaticBody() {
					t.Fatal("动态夹具错误进入旧静态快路")
				}
				cold, err := d.NewState()
				if err != nil {
					t.Fatal(err)
				}
				before, old := r86axPrepareNode(t, d, cold, r86axNodeInput(0, 1))
				in := r86axNodeInput(100, 2)
				in.Previous = old
				nodeSampleCompareFull(t, d, before, in, tc.reuse)
			})
		}
	})
	t.Run("same_output_distinct_history_and_old_result", func(t *testing.T) {
		d := r37Compile(t, r37Source(r46Translation, 200, false)).nodePose
		cold, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		a, first := r46Prepare(t, d, cold, 64, false, 1)
		oldInfo, oldHints := first.Info(), slices.Clone(a.type3)
		oldStacks, oldWorlds := slices.Clone(first.body.stacks), slices.Clone(first.body.worlds)
		in := r46Input(150, true, 2)
		in.Previous = first
		b, second := nodeSampleCompareFull(t, d, a, in, true)
		if a.type3[0].left[0] != 0 || b.type3[0].left[0] != 2 {
			t.Fatal("相同输出没有保持不同hint历史")
		}
		in = r46Input(50, true, 3)
		in.Previous = second
		_, warm := nodeSampleCompareFull(t, d, b, in, true)
		in.PreF = false
		_, fresh := nodeSampleCompareFull(t, d, cold, in, false)
		warmWorld, _ := warm.NodeWorld(0)
		freshWorld, _ := fresh.NodeWorld(0)
		if warmWorld[9] != 64 || freshWorld[9] != 50 || warm.Info().BodyKey == fresh.Info().BodyKey {
			t.Fatal("独立hint没有保留未来分叉", warmWorld, freshWorld)
		}
		if first.Info() != oldInfo || !slices.Equal(a.type3, oldHints) || !slices.Equal(first.body.stacks, oldStacks) || !slices.Equal(first.body.worlds, oldWorlds) {
			t.Fatal("后续采样覆盖了旧结果、旧hint或旧矩阵")
		}
	})
}

func TestNodePoseSampleInputReuseGlobalsAndAllocations(t *testing.T) {
	source := strings.Replace(r86axStaticNodeSource, `Helper "middle" { ObjectId 1, Parent 0, }`, `Helper "middle" { ObjectId 1, Parent 0, Translation 3 { DontInterp, GlobalSeqId 0, 0:{3,4,5},100:{3,4,5},200:{3,4,5}, } }`, 1) + `GlobalSequences 1 { Duration 200, }`
	definitions, _ := r77CompileAttachments(t, []byte(source), ClassicTextMDL)
	d := definitions.NodePose
	cold, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	before, old := r86axPrepareNode(t, d, cold, r86axNodeInput(0, 1))
	oldInfo := old.Info()
	in := r86axNodeInput(100, 2)
	in.Previous = old
	next, current := nodeSampleCompareFull(t, d, before, in, true)
	if current.Info().InstanceWorld != in.InstanceWorld || current.Info().BodyKey != r115NodePoseOldWordKey(current) || old.Info() != oldInfo || old.body.instanceWorld != oldInfo.InstanceWorld || old.Info().BodyKey != oldInfo.BodyKey {
		t.Fatal("动态复用未保本次World和原摘要或改写旧正文")
	}
	if oldFrame, _ := old.GlobalFrame(0); oldFrame != 0 {
		t.Fatal("旧GLBS被新时间覆盖", oldFrame)
	}
	if frame, _ := current.GlobalFrame(0); frame != 100 || before.type0[0].left[0] != 0 || next.type0[0].left[0] != 1 {
		t.Fatal("矩阵复用冻结了GLBS或global轨道hint", frame, before.type0, next.type0)
	}
	measure := func(roots []NodePoseBudgetRoot) uint64 {
		var total uint64
		if err := VisitNodePoseAllocations(roots, func(_ any, size uint64) error { total += size; return nil }); err != nil {
			t.Fatal(err)
		}
		return total
	}
	quote, err := d.Quote()
	if err != nil {
		t.Fatal(err)
	}
	one := measure([]NodePoseBudgetRoot{{State: before, Result: old}})
	two := measure([]NodePoseBudgetRoot{{State: before, Result: old}, {State: next, Result: current}})
	// 三个实际采样节点借四槽容量；新body保本次GLBS，矩阵和未变type3银行按身份只计一次。
	workspace := uint64(4096 + unsafe.Sizeof([]nodePoseSample{}) + 4*unsafe.Sizeof(nodePoseSample{}))
	wantNew := uint64(unsafe.Sizeof(NodeHintState{})+unsafe.Sizeof(nodeHint{})+unsafe.Sizeof(NodePoseResult{})+unsafe.Sizeof(nodePoseBody{})) + 4
	if d.Info().SampleNodeCount != 3 || quote.WorkspacePeakUpper != workspace || one != quote.StateBytes+quote.ResultBytes || two-one != wantNew {
		t.Fatal("私有字段、池容量或共享矩阵统计不真实", quote, one, two, wantNew, workspace)
	}
	var upper uint64
	if err := VisitNodePoseAllocationsUpper([]NodePoseBudgetRoot{{State: before, Result: old}, {State: next, Result: current}}, func(size uint64) error { upper += size; return nil }); err != nil || upper < two {
		t.Fatal("上界访问漏计共享矩阵或新头", upper, two, err)
	}
	in = r86axNodeInput(150, 3)
	in.Previous, in.GlobalFrames = current, []uint32{175}
	_, explicit := nodeSampleCompareFull(t, d, next, in, true)
	in.GlobalFrames[0] = 17
	if frame, _ := explicit.GlobalFrame(0); frame != 175 {
		t.Fatal("显式GlobalFrames未发布或保留了外部可写切片", frame)
	}
	if frame, _ := current.GlobalFrame(0); frame != 100 {
		t.Fatal("显式global推进写了旧结果", frame)
	}
}

func TestNodePoseSampleInputReuseBoundaries(t *testing.T) {
	t.Run("sample_key_byte_stream", func(t *testing.T) {
		bits := [...]uint32{0, 0x80000000, 0x7fc01234, 0x7fa00001, 0xffc05678, 0x7f800000, 0xff800000, 1, 0x00800000, 0x7f7fffff}
		// gold在产品修改前独立按T／S／Q／rotationWrite的44B小端记录生成。
		// 128条恰好填满11个512B块，129条再保留44B尾块。
		for _, tc := range []struct {
			name, gold string
			count      int
		}{
			{"empty", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", 0},
			{"one_record", "e1cbae87e6bf747e7d004f0f97ee2c833a27610bdd8b54cdd396fdd8022903af", 1},
			{"before_buffer_boundary", "55ec05e6ba6fb7f966ef37dd07047e85ba2c504061e7a406d5046d1e1172aa31", 11},
			{"cross_buffer_boundary", "e2f99c7c24687ee55f1bed462a38fdd64df2fd538bdc52c5fdbd736283e9f353", 12},
			{"full_buffers", "0792cce4908b6b076d6a07e37fa35c6207b3775e077378d70c94d5921e9829dd", 128},
			{"full_buffers_and_tail", "c88cbb3022f80e70acdf78f5a408f2a6e58affa362ea2966c00377d04e18c0c2", 129},
		} {
			t.Run(tc.name, func(t *testing.T) {
				samples := make([]nodePoseSample, tc.count)
				for i := range samples {
					for j := range samples[i].translation {
						samples[i].translation[j] = math.Float32frombits(bits[(i+j)%len(bits)])
					}
					for j := range samples[i].scale {
						samples[i].scale[j] = math.Float32frombits(bits[(i+3+j)%len(bits)])
					}
					for j := range samples[i].rotation {
						samples[i].rotation[j] = math.Float32frombits(bits[(i+6+j)%len(bits)])
					}
					samples[i].rotationWrite = i%2 != 0
				}
				want := nodeSampleOldRecordKey(samples)
				if hex.EncodeToString(want[:]) != tc.gold {
					t.Fatal("旧44B记录偏离事前冻结gold", hex.EncodeToString(want[:]), tc.gold)
				}
				if got := nodePoseSampleKey(samples); got != want {
					t.Fatal("缓冲写改变T／S／Q／rotationWrite字节流", got, want)
				}
			})
		}
	})
	source := r46BankSource(`Translation 1 { DontInterp, 0:{3,4,5}, }`, "")
	d := r37Compile(t, source).nodePose
	cold, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	first := r49Input(1)
	before, old := r86axPrepareNode(t, d, cold, first)
	negativeZero := math.Float32frombits(0x80000000)
	for _, tc := range []struct {
		name   string
		change func(*NodePosePrepareInput)
	}{
		{"world", func(in *NodePosePrepareInput) { in.InstanceWorld[12]++ }},
		{"world_negative_zero", func(in *NodePosePrepareInput) { in.InstanceWorld[1] = negativeZero }},
		{"camera_present", func(in *NodePosePrepareInput) { in.Camera.Present = false }},
		{"camera_eye", func(in *NodePosePrepareInput) { in.Camera.Eye[0]++ }},
		{"camera_target", func(in *NodePosePrepareInput) { in.Camera.Target[0]++ }},
		{"camera_direction", func(in *NodePosePrepareInput) { in.Camera.Direction[0]++ }},
		{"camera_eye_negative_zero", func(in *NodePosePrepareInput) { in.Camera.Eye[0] = negativeZero }},
		{"camera_target_negative_zero", func(in *NodePosePrepareInput) { in.Camera.Target[0] = negativeZero }},
		{"camera_direction_negative_zero", func(in *NodePosePrepareInput) { in.Camera.Direction[0] = negativeZero }},
		{"nonordinary", func(in *NodePosePrepareInput) { in.Ordinary = false }},
		{"first_without_previous", func(in *NodePosePrepareInput) { in.Previous = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := r49Input(2)
			in.Previous = old
			tc.change(&in)
			nodeSampleCompareFull(t, d, before, in, false)
		})
	}
	t.Run("different_definition_and_unsampled_previous", func(t *testing.T) {
		other := r37Compile(t, source).nodePose
		in := r49Input(2)
		in.Previous = old
		nodeSampleCompareFull(t, other, before, in, false)
		plain := first
		plain.Ordinary = false
		_, previous := r86axPrepareNode(t, d, cold, plain)
		if previous.body.hasInputKey {
			t.Fatal("非Ordinary路径增加了采样摘要")
		}
		in.Previous = previous
		nodeSampleCompareFull(t, d, before, in, false)
	})
	t.Run("camera_dependency_and_original_errors", func(t *testing.T) {
		cameraDefinition := r37Compile(t, r46BankSource("BillboardedLockZ,", "")).nodePose
		cold, err := cameraDefinition.NewState()
		if err != nil {
			t.Fatal(err)
		}
		before, old := r86axPrepareNode(t, cameraDefinition, cold, first)
		in := r49Input(2)
		in.Previous = old
		nodeSampleCompareFull(t, cameraDefinition, before, in, true)
		in.Camera.Direction = [3]float32{1, 0, 0}
		nodeSampleCompareFull(t, cameraDefinition, before, in, false)
		for _, change := range []func(*NodePosePrepareInput){
			func(in *NodePosePrepareInput) { in.Camera.Present = false },
			func(in *NodePosePrepareInput) { in.Camera.Eye[0] = float32(math.NaN()) },
			func(in *NodePosePrepareInput) { in.InstanceWorld[0] = float32(math.NaN()) },
		} {
			in := r49Input(3)
			change(&in)
			_, _, fullErr := cameraDefinition.Prepare(before, in)
			in.Previous = old
			next, got, err := cameraDefinition.Prepare(before, in)
			if fullErr == nil || err == nil || fullErr.Error() != err.Error() || next != nil || got != nil {
				t.Fatal("复用路径改变原错误或发布了失败结果", fullErr, err)
			}
		}
	})
}

func TestNodePoseSampleInputReuseRotationWrite(t *testing.T) {
	source := r46BankSource("BillboardedLockZ,", `Rotation 1 { DontInterp, 0:{0,0,0,1}, }`)
	source = []byte(strings.Replace(string(source), `Sequences 1 { Anim "Stand" { Interval {0,200}, } }`, `Sequences 2 { Anim "Stand" { Interval {0,200}, } Anim "Empty" { Interval {300,400}, } }`, 1))
	d := r37Compile(t, source).nodePose
	cold, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	first := r49Input(1)
	first.Time.Sequence, first.Time.FrameMS, first.Camera.Direction = 1, 350, [3]float32{}
	before, old := r86axPrepareNode(t, d, cold, first)
	oldStack, _ := old.NodeStack(1)
	r49Class(t, oldStack, "NNNNNN001NNN")
	in := first
	in.Stamp, in.Time.Sequence, in.Time.FrameMS, in.Previous = r16Stamp(2), 0, 50, old
	next, current := nodeSampleCompareFull(t, d, before, in, false)
	stack, _ := current.NodeStack(1)
	r49Class(t, stack, "NNNNNNNNNNNN")
	if old.body.inputKey == current.body.inputKey || old.Info().BodyKey == current.Info().BodyKey {
		t.Fatal("identity四元数相同掩盖了rotationWrite的变化")
	}
	in.Stamp, in.Previous = r16Stamp(3), current
	nodeSampleCompareFull(t, d, next, in, true)
	in.Stamp, in.Time.Sequence, in.Time.FrameMS = r16Stamp(4), 1, 350
	nodeSampleCompareFull(t, d, next, in, false)
}
