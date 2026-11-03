package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r47GPUOracle struct {
	SchemaVersion int
	Policy        string
	Version       string
	Width, Height int
	Frames        [3]int32
	PreF          [3]bool
	Ticks         [3]uint32
	PackedARGB    map[string]uint32
	Controls      []struct {
		Name, ID     string
		X, Y, Radius int
		RGBA         [4]byte
		Tolerance    int
	}
}

type r47GPUObservation struct {
	Color         rendering.SceneResourceRef
	ImageReadback rendering.SceneImageReadback
	Packet        v3.R43ScalarPacketFact
}

// 复用原GPU完成与上传旁录，只增加本帧RIBB packet颜色观察。
type r47GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	runtime      *v3.R42VisibilityRuntime
	want         map[string]uint32
	observations map[rendering.SceneFrameIdentity]r47GPUObservation
	scenes       map[uint64]bool
	copies       int
}

func (o *r47GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget || len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R47实际pass或图像copy不同")
		}
		desc, e := o.owner.TargetDescription(packet.PresentTarget)
		if e != nil || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].Clear != ([4]float32{0, 0, 0, 1}) {
			o.t.Fatal("R47实际目标或背景不同", desc, e)
		}
		color, e := o.owner.TargetColor(packet.PresentTarget, 0)
		if e != nil || !color.Valid() {
			o.t.Fatal("R47颜色附件无效", e)
		}
		fact, e := v3.R43TestInspectPacket(o.h.renderer, packet, o.runtime)
		if e != nil {
			o.t.Fatal("R47真实packet检查失败", e)
		}
		v3.R47TestCheckColorPacket(o.t, fact, o.want)
		ob := r47GPUObservation{Color: color, Packet: fact}
		if len(packet.ImageReadbacks) == 1 {
			ob.ImageReadback = packet.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R47图像copy不是当前颜色附件")
			}
		}
		o.copies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = ob
	}
	return packets, nil
}

func TestR47KRCOGameLocalHintGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行R47真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R47_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.26"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R47缺本版输出槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R47输出槽不在本版内", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R47_GPU_ORACLE_PATH")
	expectedPath, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r47-game-ribb-color-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), expectedPath) {
		t.Fatal("R47缺独立预期", err)
	}
	data, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle r47GPUOracle
	if err = json.Unmarshal(data, &oracle); err != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r47-ribb-krco-local-f0-independent-r0" || oracle.Version != "0.17.26" || oracle.Width != 512 || oracle.Height != 512 || oracle.Frames != ([3]int32{150, 150, 50}) || oracle.PreF != ([3]bool{false, true, false}) || oracle.Ticks != ([3]uint32{0, 250, 500}) || !reflect.DeepEqual(oracle.PackedARGB, map[string]uint32{"G": 0x800000ff, "L": 0x8000ff00}) || len(oracle.Controls) != 2 {
		t.Fatal("R47独立输入或颜色预期不同", err)
	}

	assets := v3.R47TestColorAssets(t)
	input := gpuScene()
	input.DocID = "R47-KRCO-Local-F0"
	input.ModelState.DocID = input.DocID
	input.Models = assets
	input.Objects = nil
	for i := 0; i < len(input.Textures[0].Levels[0].Pixels); i += 4 {
		copy(input.Textures[0].Levels[0].Pixels[i:], []byte{0, 0, 0, 255})
	}
	input.Textures = append(input.Textures[:1:1], v3.R42TestTexture())
	for i, asset := range assets {
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: v3.R47TestColorWorld(i, 2), Appearance: gpuAppearance()})
	}
	h := startGPUScene(t, input)
	v3.R42TestObserve(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.ViewState{Revision: 2, Width: 512, Height: 512, Clear: [4]float32{0, 0, 0, 1}, View: [16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}, Projection: [16]float32{0: 1.0 / 128, 5: -1.0 / 128, 10: -1.0 / 2000, 15: 1}, NativeCamera: mdx.ClassicCamera{Present: true, Eye: [3]float32{0, 0, 1000}, Target: [3]float32{0, 0, 256}, Direction: [3]float32{0, 0, -1}}}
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
	rt := v3.R43TestNewRuntime(t, input.DocID, assets, v3.R47TestColorObjects())
	if rt.PrototypeCount != 1 {
		t.Fatal("R47两视图拆开了物理原型")
	}
	for pose := range oracle.Frames {
		v3.R47TestColorPublish(t, rt, h.renderer, pose)
	}
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if e := owner.Destroy(); e != nil {
			t.Error(e)
		}
	})
	observer := &r47GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, want: oracle.PackedARGB, observations: map[rendering.SceneFrameIdentity]r47GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r43GPUCapture(t, h, rt)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[identity]
	if !ok || ob.Packet.Identity != capture.Receipt.Identity || ob.Packet.RibbonSampleHash != capture.Receipt.RibbonSampleHash || observer.copies != 1 || len(observer.scenes) != 1 || !ob.ImageReadback.Source.Valid() {
		t.Fatal("R47实际packet、receipt或单次copy不同")
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R47完成图像与实际附件不同")
		}
	}
	if images != 1 {
		t.Fatal("R47实际完成图像不是唯一", images)
	}
	checked := 0
	for _, control := range oracle.Controls {
		if control.Radius != 2 || control.Tolerance != 1 || control.X < 2 || control.X >= 510 || control.Y < 2 || control.Y >= 510 {
			t.Fatal("R47独立控区不符", control)
		}
		for y := control.Y - control.Radius; y <= control.Y+control.Radius; y++ {
			for x := control.X - control.Radius; x <= control.X+control.Radius; x++ {
				at := (y*512 + x) * 4
				got := [4]byte(capture.RGBA[at : at+4])
				for channel, actual := range got {
					difference := int(actual) - int(control.RGBA[channel])
					if difference < -control.Tolerance || difference > control.Tolerance {
						t.Fatalf("R47控点%s(%d,%d)=%v want=%v", control.Name, x, y, got, control.RGBA)
					}
				}
				checked++
			}
		}
	}
	if checked != 50 {
		t.Fatal("R47控点数不同", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "ribb-color-hint.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	report := struct {
		Version                                    string
		Passed, ActualGPUExecuted, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Packet                                     v3.R43ScalarPacketFact
		Receipt                                    *v3.Receipt
	}{"0.17.26", true, true, false, len(observer.scenes), observer.copies, checked, oraclePath, ob.Packet, capture.Receipt}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "ribb-color-hint-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write(encoded)
	closeErr = file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	t.Logf("actualGPUExecuted=true；KRCO双视图、同一实际帧与%d个独立控点", checked)
}
