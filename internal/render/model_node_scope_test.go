package render

import (
	"errors"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestRendererEffectsNodeScopePending(t *testing.T) {
	a := R37TestCompileAsset(t, R46TestNodeHintWire(t, false), 246, true, false, false)
	scene := r30Scene(a)
	r, _ := r13Open(t, scene)
	id := ObjectID{1, 1}
	state, err := a.NodePose.NewState()
	if err != nil {
		t.Fatal(err)
	}
	var last *mdx.NodePoseResult
	var serial uint64
	prepare := func(definition *mdx.NodePoseDefinition, frame int32, effectsOnly bool, mutate func(*mdx.NodePosePrepareInput)) (ModelFrameInput, *mdx.NodePoseResult) {
		t.Helper()
		serial++
		stamp := mdx.RibbonFrameStamp{DocID: scene.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: serial, CameraRevision: r.view.Revision}
		tm := mdx.ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: 900}
		object := r.scene.objects[id].object
		in := mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: scene.DocID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}, Ordinary: true, EffectsOnly: effectsOnly, NodeDomain: a.NodeDomain, Time: tm, InstanceWorld: war3World(object.World), Camera: r.view.NativeCamera, Previous: last}
		before := state
		if mutate != nil || definition != a.NodePose {
			before, err = definition.NewState()
			if err != nil {
				t.Fatal(err)
			}
			in.Previous = nil
			if mutate != nil {
				mutate(&in)
			}
		}
		next, pose, err := definition.Prepare(before, in)
		if err != nil {
			t.Fatal("合法节点输入未到renderer范围门", err)
		}
		if mutate == nil && definition == a.NodePose {
			state, last = next, pose
		}
		_, scalar := r34ScalarPrepare(t, a.Definition, nil, tm, object.Appearance.Opacity, false, nil)
		bindings := r34ScalarInputs{id: r34ScalarBindingFor(a, scalar)}
		poses := r37NodePoseResults{id: {asset: a.Key, source: a.SourceKey, result: pose}}
		return ModelFrameInput{DocID: scene.DocID, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, PosePublishSerial: stamp.PosePublishSerial, GlobalElapsedMS: 900, Times: bindings, ScalarResults: bindings, NodePoses: poses}, pose
	}
	full, _ := prepare(a.NodePose, 64, false, nil)
	if err = r.PrepareModelFrame(full); err != nil {
		t.Fatal(err)
	}
	oldFrame, oldBody := r.modelFrame, r.modelSnapshots.entries[id]
	if oldBody == nil || len(oldBody.groups) != 1 || math.Float32bits(oldBody.groups[0][9]) != 0x42800000 {
		t.Fatal("R46初始独立位移不是64", oldBody)
	}
	partial, partialPose := prepare(a.NodePose, 50, true, nil)
	partialInfo := partialPose.Info()
	if !partialInfo.EffectsOnly || !partialPose.EffectsOnly() {
		t.Fatal("公开节点入口没有产生效果范围")
	}
	if err = r.PrepareModelFrame(partial); !errors.Is(err, ErrTerrainScopePending) {
		t.Fatal("可见消费者没有要求完整节点姿态", err)
	}
	checkOld := func() {
		t.Helper()
		if r.modelFrame != oldFrame || r.modelSnapshots.entries[id] != oldBody || r.Status().ReadySampleSerial != full.SampleSerial || math.Float32bits(oldBody.groups[0][9]) != 0x42800000 {
			t.Fatal("未接纳姿态覆盖了旧帧或节点正文")
		}
	}
	checkOld()
	other := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(false, false), 800), 247, true, false, false)
	for _, test := range []struct {
		name       string
		definition *mdx.NodePoseDefinition
		mutate     func(*mdx.NodePosePrepareInput)
	}{
		{"文档", a.NodePose, func(in *mdx.NodePosePrepareInput) { in.Stamp.DocID, in.Key.DocID = "另一文档", "另一文档" }},
		{"实例", a.NodePose, func(in *mdx.NodePosePrepareInput) { in.Key.ModelInstanceID++ }},
		{"代次", a.NodePose, func(in *mdx.NodePosePrepareInput) { in.Key.Generation++ }},
		{"来源", other.NodePose, nil},
	} {
		input, _ := prepare(test.definition, 50, true, test.mutate)
		if err := r.PrepareModelFrame(input); !errors.Is(err, ErrConflict) || errors.Is(err, ErrTerrainScopePending) {
			t.Fatalf("%s错误被效果范围标志降为pending：%v", test.name, err)
		}
		checkOld()
	}
	// 沿实际效果候选按当前50ms完整准备，不重新播放隐藏期间的网格节点。
	current, pose := prepare(a.NodePose, 50, false, nil)
	if pose.EffectsOnly() || pose.Info().Time.FrameMS != 50 {
		t.Fatal("入镜完整准备丢失当前时间或覆盖范围")
	}
	if err = r.PrepareModelFrame(current); err != nil {
		t.Fatal("当前完整节点姿态不能接纳", err)
	}
	body := r.modelSnapshots.entries[id]
	if body == nil || len(body.groups) != 1 || math.Float32bits(body.groups[0][9]) != 0x42480000 || r.Status().ReadySampleSerial != current.SampleSerial {
		t.Fatal("完整重准备未发布独立预期位移50", body)
	}
	if math.Float32bits(oldBody.groups[0][9]) != 0x42800000 || partialPose.Info() != partialInfo {
		t.Fatal("范围扩大写穿旧网格正文或旧效果结果")
	}
}
