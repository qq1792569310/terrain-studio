package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r46GPUOracle struct {
	SchemaVersion int
	Version       string
	Frames        [4]int32
	ValuesX       [4]float32
	Events        []struct {
		AFrame int32
		APreF  bool
		AXBits string
		BFrame int32
		BPreF  bool
		BXBits string
	}
	AWorldYBits, BWorldYBits string
	Width, Height            int
	ProjectionX              float32
	Controls                 []struct {
		Name         string
		X, Y, Radius int
		RGBA         [4]byte
	}
}

type r46GPUObserver struct {
	*r3GPUObserver
	t           *testing.T
	owner       *rendering.SceneResourceOwner
	facts       map[rendering.SceneFrameIdentity]v3.R37NodePacketFact
	scenes      map[uint64]bool
	imageCopies int
}

func (o *r46GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		fact, e := v3.R37TestInspectNodePacket(o.h.renderer, packet)
		if e != nil {
			o.t.Fatal("R46真实packet身份不符", e)
		}
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget || len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R46实际目标或图像copy不符")
		}
		if len(packet.ImageReadbacks) == 1 {
			color, e := o.owner.TargetColor(packet.PresentTarget, 0)
			if e != nil || packet.ImageReadbacks[0].Source != color {
				o.t.Fatal("R46图像copy不是当前颜色附件", e)
			}
		}
		o.imageCopies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.facts[packet.Identity] = fact
	}
	return packets, nil
}

func TestR46GameNodeHintGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行R46真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R46_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.25"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R46缺少本版绝对输出槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R46输出槽不在本版内", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R46_GPU_ORACLE_PATH")
	if !filepath.IsAbs(oraclePath) {
		t.Fatal("R46缺少独立预期绝对路径")
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle r46GPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || oracle.Version != "0.17.25" || oracle.Frames != ([4]int32{0, 128, 32, 160}) || oracle.ValuesX != ([4]float32{0, 128, 64, 64}) || oracle.Width != 512 || oracle.Height != 512 || oracle.ProjectionX != 1.0/128 || len(oracle.Events) != 4 || len(oracle.Controls) != 2 {
		t.Fatal("R46独立输入／控点形状不符", err)
	}
	bits := func(value string) uint32 {
		t.Helper()
		n, e := strconv.ParseUint(value, 16, 32)
		if e != nil {
			t.Fatal("独立位值无效", value, e)
		}
		return uint32(n)
	}
	wantX := [2]uint32{bits(oracle.Events[3].AXBits), bits(oracle.Events[3].BXBits)}
	wantY := [2]uint32{bits(oracle.AWorldYBits), bits(oracle.BWorldYBits)}
	asset := v3.R37TestCompileAsset(t, v3.R46TestNodeHintWire(t, true), 246, true, true, true)
	input := gpuScene()
	input.Models = []v3.ModelAsset{asset}
	worldA, worldB := gpuIdentity(), gpuIdentity()
	worldA[14], worldB[14] = -256, 256
	ids := [2]v3.ObjectID{{Slot: 1, Generation: 1}, {Slot: 2, Generation: 1}}
	input.Objects = []v3.Object{
		{ID: ids[0], Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: worldA, Appearance: gpuAppearance()},
		{ID: ids[1], Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: worldB, Appearance: gpuAppearance()},
	}
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 512, 512)
	h.view = gpuView(512, 512)
	h.view.Projection[0] = oracle.ProjectionX
	h.view.Revision++
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	rt := v3.R46TestMixedRuntime(t, input.DocID, asset, [2]uint64{101, 102})
	assets := map[v3.ObjectID]v3.ModelAsset{ids[0]: asset, ids[1]: asset}
	publish := func(a, b v3.R46TestPoseStep, tick uint32) {
		t.Helper()
		v3.R46TestPublishBatch(t, rt, h.renderer, [2]v3.R46TestPoseStep{a, b}, tick)
		if err := h.renderer.PrepareModelFrame(v3.R37TestFrozenInput(t, h.renderer, assets, nil, rt)); err != nil {
			t.Fatal("真实共同姿态未进入renderer", err)
		}
	}
	checkA := func(index int) {
		t.Helper()
		pose := rt.Publications[101].NodePose()
		world, e := pose.NodeWorld(0)
		want := oracle.Events[index]
		if e != nil || pose.Info().Time.FrameMS != want.AFrame || pose.Info().PreF != want.APreF || math.Float32bits(world[9]) != bits(want.AXBits) || math.Float32bits(world[10]) != wantY[0] {
			t.Fatal("真实A轨迹不等独立预期", index, pose.Info(), world, e)
		}
	}
	publish(v3.R46TestPoseStep{ID: 101, World: worldA, SetFrame: true, Frame: 64, Speed: 0, IncrementMS: 1}, v3.R46TestPoseStep{ID: 102, World: worldB, SetFrame: true, Frame: 0, Speed: 0, IncrementMS: 1}, 3000)
	checkA(0)
	v3.R16TestGlobalStepDelta(t, rt, .25)
	publish(v3.R46TestPoseStep{ID: 101, World: worldA, Speed: 1, IncrementMS: 86}, v3.R46TestPoseStep{ID: 102, World: worldB, Speed: 1, IncrementMS: 86}, 3500)
	checkA(1)
	if h.renderer.Status().Models.ReusedSnapshots != 1 {
		t.Fatal("相同正文的A实例没有复用快照", h.renderer.Status().Models)
	}
	v3.R16TestGlobalStepDelta(t, rt, .25)
	publish(v3.R46TestPoseStep{ID: 101, World: worldA, Speed: 1, IncrementMS: 100}, v3.R46TestPoseStep{ID: 102, World: worldB, Speed: 1, IncrementMS: 100}, 4000)
	checkA(2)
	v3.R16TestGlobalStepDelta(t, rt, .25)
	publish(v3.R46TestPoseStep{ID: 101, World: worldA, Paused: true, Speed: 1}, v3.R46TestPoseStep{ID: 102, World: worldB, SetFrame: true, Frame: 50, Paused: true, Speed: 1}, 4500)
	checkA(3)
	for i, id := range []uint64{101, 102} {
		pub := rt.Publications[id]
		if pub == nil || pub.NodePose() == nil {
			t.Fatal("真实RIBB缺少共享节点结果", id)
		}
		info := pub.NodePose().Info()
		world, e := pub.NodePose().NodeWorld(0)
		wantFrame, wantPreF := oracle.Events[3].AFrame, oracle.Events[3].APreF
		if i == 1 {
			wantFrame, wantPreF = oracle.Events[3].BFrame, oracle.Events[3].BPreF
		}
		if e != nil || info.Time.FrameMS != wantFrame || info.PreF != wantPreF || math.Float32bits(world[9]) != wantX[i] || math.Float32bits(world[10]) != wantY[i] {
			t.Fatal("真实同帧历史结果不等独立期望", id, info, world, e)
		}
	}
	frozen := rt.Input(t, h.renderer)
	if frozen.PRE2 == nil || frozen.PRE2.EmitterCount() != 2 {
		t.Fatal("同事件缺少两个真实PRE2发射器")
	}
	for i := 0; i < frozen.PRE2.EmitterCount(); i++ {
		emitter, e := frozen.PRE2.Emitter(i)
		if e != nil || emitter.ModelInstanceID < 101 || emitter.ModelInstanceID > 102 {
			t.Fatal("PRE2实例身份不符", emitter, e)
		}
		index := int(emitter.ModelInstanceID - 101)
		if math.Float32bits(emitter.NodeWorld[9]) != wantX[index] || math.Float32bits(emitter.NodeWorld[10]) != wantY[index] {
			t.Fatal("PRE2没有消费同一节点姿态", emitter.NodeWorld)
		}
	}
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.Destroy(); err != nil {
			t.Error(err)
		}
	})
	observer := &r46GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, facts: map[rendering.SceneFrameIdentity]v3.R37NodePacketFact{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r37GPUCapture(t, h, assets, nil, rt)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	packet := observer.packets[identity]
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if len(packet.ImageReadbacks) != 1 || result.Image != packet.ImageReadbacks[0].Source || result.Tag != packet.ImageReadbacks[0].Tag || result.Width != 512 || result.Height != 512 || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("完成图像与同packet颜色附件不同")
		}
	}
	if images != 1 {
		t.Fatal("同packet实际完成图像数不符", images)
	}
	fact, ok := observer.facts[identity]
	if !ok || len(observer.scenes) != 1 || observer.imageCopies != 1 || len(fact.Geosets) != 2 || len(fact.PRE2) != 2 || len(fact.Ribbon) != 2 {
		t.Fatal("真实packet缺双实例GEOS/PRE2/RIBB或唯一图像copy", fact)
	}
	for _, geo := range fact.Geosets {
		if geo.Object.Generation != 1 || geo.Object.Slot < 1 || geo.Object.Slot > 2 || geo.NodeDomain != mdx.ClassicNodeGameArithmetic || len(geo.Groups) != 1 || !geo.UploadedGroups {
			t.Fatal("真实GEOS组或上传不符", geo)
		}
		index := int(geo.Object.Slot - 1)
		if geo.Groups[0][9] != wantX[index] || geo.Groups[0][10] != wantY[index] {
			t.Fatal("真实上传节点组不等独立预期", geo)
		}
	}
	for _, fx := range append(append([]v3.R37NodeFXFact{}, fact.PRE2...), fact.Ribbon...) {
		if fx.Model < 101 || fx.Model > 102 || fx.NodeDomain != mdx.ClassicNodeGameArithmetic || fx.ReferencedVertices == 0 || fx.NonfiniteReferencedVertices != 0 {
			t.Fatal("真实FX没有提交有限引用顶点", fx)
		}
	}
	checked := 0
	for _, control := range oracle.Controls {
		if control.Radius != 4 || control.X < 4 || control.X >= 508 || control.Y < 4 || control.Y >= 508 {
			t.Fatal("独立控区越界", control)
		}
		for y := control.Y - control.Radius; y <= control.Y+control.Radius; y++ {
			for x := control.X - control.Radius; x <= control.X+control.Radius; x++ {
				at := (y*512 + x) * 4
				if got := [4]byte(capture.RGBA[at : at+4]); got != control.RGBA {
					t.Fatalf("独立控点%s(%d,%d)=%v want=%v", control.Name, x, y, got, control.RGBA)
				}
				checked++
			}
		}
	}
	if checked != 162 {
		t.Fatal("R46实际控点数不符", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "node-hint.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	result := struct {
		Version                                    string
		Passed, ActualGPUExecuted, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Packet                                     v3.R37NodePacketFact
		Receipt                                    *v3.Receipt
	}{"0.17.25", true, true, false, len(observer.scenes), observer.imageCopies, checked, oraclePath, fact, capture.Receipt}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "node-hint-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write(encoded)
	closeErr = file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	t.Logf("actualGPUExecuted=true；同源双实例GEOS/PRE2/RIBB、同一完成回执、%d控点", checked)
}
