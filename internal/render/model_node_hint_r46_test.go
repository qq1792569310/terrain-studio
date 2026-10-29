package render

import (
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 固定源序与独立预期来自R46计划，不从采样结果生成期望。
func R46TestNodeHintWire(t testing.TB, mixed bool) []byte {
	t.Helper()
	source := r34ScalarSource(200, "", "static Alpha 1,", "static Alpha 1,")
	source = strings.Replace(source, ", NonLooping,", ",", 1)
	track := `Translation 4 { Linear, 0:{0,0,0}, 128:{128,0,0}, 32:{64,0,0}, 160:{64,0,0}, }`
	source = strings.Replace(source, `Bone "Root" {`, `Bone "Root" { `+track, 1)
	if mixed {
		source = strings.Replace(source, "PivotPoints 1 { {0,0,0}, }", "PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }", 1)
		source += `RibbonEmitter "R46" { ObjectId 1, Parent 0, static HeightAbove 12, static HeightBelow 12, static Alpha 1, static Color {1,1,1}, LifeSpan 2, EmissionRate 4, Rows 1, Columns 1, static TextureSlot 0, MaterialID 0, Gravity 0, }`
		source += strings.Replace(r13EmitterMDL(2, "Unshaded,", "Blend", 12, 0), "ObjectId 2,", "ObjectId 2, Parent 0,", 1)
	}
	raw := r30Wire(t, source, 800)
	parsed, err := mdx.ParseSource(raw)
	if err != nil || len(parsed.Nodes) == 0 || parsed.Nodes[0].Translation == nil {
		t.Fatal("R46合法源缺少普通平移轨", err)
	}
	keys := parsed.Nodes[0].Translation.Keys
	if len(keys) != 4 || keys[0].Frame != 0 || keys[1].Frame != 128 || keys[2].Frame != 32 || keys[3].Frame != 160 || keys[0].Value[0] != 0 || keys[1].Value[0] != 128 || keys[2].Value[0] != 64 || keys[3].Value[0] != 64 {
		t.Fatal("R46实际源序不等事前冻结输入", keys)
	}
	return raw
}

func TestR46NodePoseSnapshotHistoryAndRetry(t *testing.T) {
	a := R37TestCompileAsset(t, R46TestNodeHintWire(t, false), 246, true, false, false)
	scene := r30Scene(a)
	second := scene.Objects[0]
	second.ID = ObjectID{2, 1}
	scene.Objects = append(scene.Objects, second)
	r, _ := r13Open(t, scene)
	ids := [2]ObjectID{{1, 1}, {2, 1}}
	var states [2]*mdx.NodeHintState
	for i := range states {
		var err error
		states[i], err = a.NodePose.NewState()
		if err != nil {
			t.Fatal(err)
		}
	}
	var last [2]*mdx.NodePoseResult
	var bindings r34ScalarInputs
	serial := uint64(0)
	prepare := func(frames [2]int32, pref [2]bool) ModelFrameInput {
		t.Helper()
		serial++
		stamp := mdx.RibbonFrameStamp{DocID: scene.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: serial, CameraRevision: r.view.Revision}
		poses := r37NodePoseResults{}
		bindings = r34ScalarInputs{}
		for i, id := range ids {
			tm := mdx.ClassicTime{Sequence: 0, FrameMS: frames[i], GlobalElapsedMS: 900}
			object := r.scene.objects[id].object
			next, pose, err := a.NodePose.Prepare(states[i], mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: scene.DocID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}, Ordinary: true, NodeDomain: a.NodeDomain, Time: tm, InstanceWorld: war3World(object.World), Camera: r.view.NativeCamera, PreF: pref[i]})
			if err != nil {
				t.Fatal("实际节点候选准备失败", err)
			}
			states[i], last[i] = next, pose
			poses[id] = r37NodePoseBinding{asset: a.Key, source: a.SourceKey, result: pose}
			_, scalar := r34ScalarPrepare(t, a.Definition, nil, tm, object.Appearance.Opacity, false, nil)
			bindings[id] = r34ScalarBindingFor(a, scalar)
		}
		return ModelFrameInput{DocID: scene.DocID, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, PosePublishSerial: stamp.PosePublishSerial, GlobalElapsedMS: 900, Times: bindings, ScalarResults: bindings, NodePoses: poses}
	}
	checkX := func(id ObjectID, bits uint32) {
		t.Helper()
		body := r.modelSnapshots.entries[id]
		if body == nil || len(body.groups) != 1 || math.Float32bits(body.groups[0][9]) != bits {
			t.Fatalf("实际节点组不等独立x：%v got=%v want=%08x", id, body, bits)
		}
	}
	if err := r.PrepareModelFrame(prepare([2]int32{64, 0}, [2]bool{false, false})); err != nil {
		t.Fatal(err)
	}
	checkX(ids[0], 0x42800000)
	oldBody := r.modelSnapshots.entries[ids[0]]
	if err := r.PrepareModelFrame(prepare([2]int32{150, 86}, [2]bool{true, true})); err != nil {
		t.Fatal(err)
	}
	if r.Status().Models.ReusedSnapshots != 1 || r.modelSnapshots.entries[ids[0]] != oldBody {
		t.Fatal("相同可见姿态没有命中原正文", r.Status().Models)
	}
	checkX(ids[0], 0x42800000)
	if err := r.PrepareModelFrame(prepare([2]int32{50, 50}, [2]bool{true, false})); err != nil {
		t.Fatal(err)
	}
	checkX(ids[0], 0x42800000)
	checkX(ids[1], 0x42480000)
	if last[0].Info().Time.FrameMS != 50 || last[1].Info().Time.FrameMS != 50 || !last[0].Info().PreF || last[1].Info().PreF {
		t.Fatal("同帧两个实例没有保持各自真实历史")
	}

	// renderer失败发生在逻辑next已接纳之后；重送只换attempt，不重新Prepare。
	beforeFrame, beforeBody := r.modelFrame, r.modelSnapshots.entries[ids[0]]
	poseStamp := last[0].Info().LastPoseStamp
	reframe := func() ModelFrameInput {
		t.Helper()
		stamp := mdx.RibbonFrameStamp{DocID: scene.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: serial, CameraRevision: r.view.Revision}
		poses := r37NodePoseResults{}
		for i, id := range ids {
			pose, err := last[i].Reframe(stamp)
			if err != nil {
				t.Fatal(err)
			}
			poses[id] = r37NodePoseBinding{asset: a.Key, source: a.SourceKey, result: pose}
		}
		return ModelFrameInput{DocID: scene.DocID, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, PosePublishSerial: serial, GlobalElapsedMS: 900, Times: bindings, ScalarResults: bindings, NodePoses: poses}
	}
	bad := reframe()
	badPoses := bad.NodePoses.(r37NodePoseResults)
	badPoses[ids[0]] = r37NodePoseBinding{asset: a.Key, source: a.SourceKey, result: badPoses[ids[1]].result}
	if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != beforeFrame || r.modelSnapshots.entries[ids[0]] != beforeBody {
		t.Fatal("错误实例姿态覆盖了已完成frame或缓存", err)
	}
	retry := reframe()
	if retry.SampleSerial <= bad.SampleSerial || last[0].Info().LastPoseStamp != poseStamp {
		t.Fatal("重送改变真实pose或没有分配新attempt")
	}
	if err := r.PrepareModelFrame(retry); err != nil {
		t.Fatal("已接纳节点姿态不能重送", err)
	}
	checkX(ids[0], 0x42800000)
	checkX(ids[1], 0x42480000)
}

// 同源双实例从同一个PRE2原型克隆；两个Ribbon实例各持自己的状态。
func R46TestMixedRuntime(t testing.TB, doc string, asset ModelAsset, ids [2]uint64) *R16TestRuntime {
	t.Helper()
	rt := R16TestNewRuntime(t, doc, []ModelAsset{asset}, []uint64{ids[0]})
	rt.Assets[ids[1]] = asset
	rt.Objects[ObjectID{2, 1}] = ids[1]
	quote, err := rt.States[ids[0]].QuoteNativeClone()
	if err != nil {
		t.Fatal(err)
	}
	rt.checkPeak(t, quote.RuntimePeakUpper, quote.FrozenPeakUpper)
	rt.States[ids[1]], err = rt.States[ids[0]].CloneNative(mdx.RibbonModelKey{DocID: doc, ModelInstanceID: ids[1], Generation: 1}, 0, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	tx, err := rt.Random.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	if err = rt.PRE2.CloneInstance(mdx.PRE2ModelKey{DocID: doc, ModelInstanceID: ids[1], Generation: 1}, mdx.PRE2PrototypeID(ids[0]), tx); err != nil {
		t.Fatal(err)
	}
	tx.Commit()
	return rt
}

type R46TestPoseStep struct {
	ID          uint64
	World       [16]float32
	SetFrame    bool
	Frame       int32
	Paused      bool
	Speed       float32
	IncrementMS int32
}

// 一个事件只分配一个pose序号与PRE2候选，两个对象按该事件逐个真实发布。
func R46TestPublishBatch(t testing.TB, rt *R16TestRuntime, r *Renderer, steps [2]R46TestPoseStep, tick uint32) {
	t.Helper()
	rt.PoseSerial++
	status := r.Status()
	stamp := mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: status.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: status.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.PoseSerial, CameraRevision: status.View.Revision}
	rt.NextStamp = stamp
	particles, err := rt.PRE2.BeginStep(mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision})
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range steps {
		quote, e := rt.States[step.ID].QuoteUpdate(1)
		if e != nil {
			t.Fatal(e)
		}
		rt.checkPeak(t, quote.RuntimePeakUpper, quote.FrozenPeakUpper)
		candidate, e := rt.States[step.ID].BeginUpdate(stamp, quote, r16Budget())
		if e != nil {
			t.Fatal(e)
		}
		sequence := int32(0)
		control := mdx.ModelPlaybackInput{Sequence: &sequence, Speed: &step.Speed, Paused: &step.Paused}
		if step.SetFrame {
			control.FrameMS = &step.Frame
		}
		if e = candidate.SetPlayback(control); e == nil {
			e = candidate.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &step.IncrementMS})
		}
		if e == nil {
			hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }, PublishPRE2Node: func(node *mdx.ModelNodePublication) error {
				return particles.PublishModelNode(mdx.PRE2ModelKey{DocID: rt.Doc, ModelInstanceID: step.ID, Generation: 1}, node)
			}}
			e = candidate.Publish(mdx.ModelPoseInput{InstanceWorld: war3World(step.World), Camera: r.view.NativeCamera, NodeDomain: rt.Assets[step.ID].NodeDomain}, hooks)
		}
		if e == nil {
			rt.States[step.ID], rt.Publications[step.ID], e = candidate.Freeze()
		}
		candidate.Abort()
		if e != nil {
			t.Fatal("同事件节点候选发布失败", e)
		}
	}
	rt.PRE2 = particles
}
