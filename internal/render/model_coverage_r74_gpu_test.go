package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r74GPUObservation struct {
	Target, Color, Depth rendering.SceneResourceRef
	Description          rendering.SceneTargetDesc
	ImageReadback        rendering.SceneImageReadback
	Packet               v3.R39GEOSPacketFact
}

type r74GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	oracle       v3.R74CoverageOracle
	observations map[rendering.SceneFrameIdentity]r74GPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

// 同token旁录现有真实提交，不给相机buffer增加观察用途。
func (o *r74GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget {
			o.t.Fatal("R74实际pass和Present目标不同")
		}
		desc, err := o.owner.TargetDescription(packet.PresentTarget)
		if err != nil || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != packet.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear {
			o.t.Fatal("R74实际RGBA/D32附件不同", desc, err)
		}
		color, err := o.owner.TargetColor(packet.PresentTarget, 0)
		if err != nil || !color.Valid() {
			o.t.Fatal("R74缺实际颜色附件", err)
		}
		depth, err := o.owner.TargetDepth(packet.PresentTarget)
		if err != nil || !depth.Valid() || depth == color {
			o.t.Fatal("R74缺实际深度附件", err)
		}
		fact := v3.R74TestCheckPacket(o.t, o.h.renderer, packet, o.oracle)
		observation := r74GPUObservation{Target: packet.PresentTarget, Color: color, Depth: depth, Description: desc, Packet: fact}
		if len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R74单packet出现多次图像copy")
		}
		if len(packet.ImageReadbacks) == 1 {
			observation.ImageReadback = packet.ImageReadbacks[0]
			if observation.ImageReadback.Source != color || observation.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R74图像copy不是同一颜色附件")
			}
		}
		o.imageCopies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = observation
	}
	return packets, nil
}

func r74GPUCapture(t *testing.T, h *gpuHarness, assets map[v3.ObjectID]v3.ModelAsset, times map[v3.ObjectID]mdx.ClassicTime) v3.CaptureResult {
	t.Helper()
	const id = "R74父材质覆盖唯一读回"
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		input := v3.R37TestFrozenInput(t, h.renderer, assets, times, nil)
		if err := h.renderer.PrepareModelFrame(input); err != nil {
			t.Fatal("R74真实Game普通实例准备失败", err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, ok := h.renderer.CaptureResult(id)
		if !ok || capture.State == v3.CaptureFailed {
			t.Fatal("R74唯一capture失败", capture.Error)
		}
		if capture.State == v3.CaptureCompleted {
			if capture.Receipt == nil || capture.Receipt.Identity.DocID != s.DocID || capture.Receipt.Identity.Revision != s.AppliedRevision || capture.Receipt.Identity.CameraRevision != s.View.Revision || capture.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || capture.Receipt.Identity.SimulationRevision != s.DesiredSimulationRevision || capture.Receipt.Submission == 0 || capture.Receipt.DeviceEpoch == 0 || capture.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || capture.Receipt.FlightSlot >= capture.Receipt.FlightCount || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 {
				t.Fatal("R74完成/呈现/flight身份不符", capture.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return capture
		}
	}
	t.Fatal("R74唯一capture未在有界次数内完成", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR74GameModelCoverageGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R74入口显式执行实际Vulkan门")
	}
	o, oraclePath := v3.R74TestReadOracle(t)
	output := os.Getenv("TERRAIN_V3_R74_GPU_OUTPUT_DIRECTORY")
	expected, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.48", "verification", "r74-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), expected) {
		t.Fatal("R74缺根预建的唯一GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R74 GPU槽须由根预建", err)
	}
	assets, objects, byID, times := v3.R74TestSources(t, o)
	scene := gpuScene()
	scene.Models, scene.Objects = assets, objects
	scene.Environment = v3.R74TestEnvironment(o)
	pixels := v3.R74TestTexture(t, o)
	for i := range scene.Textures {
		if scene.Textures[i].Key == (v3.AssetKey{2}) {
			scene.Textures[i].Levels[0].Pixels = append([]byte(nil), pixels...)
		}
	}
	h := startGPUScene(t, scene)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R74TestView(o, h.view.Revision+1)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal("R74独立相机未被接纳", err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R74实际drawable尺寸不同", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R74交换链尺寸不同")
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
	observer := &r74GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, oracle: o, observations: map[rendering.SceneFrameIdentity]r74GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r74GPUCapture(t, h, byID, times)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[identity]
	if !ok || observation.Packet.Identity != capture.Receipt.Identity || !observation.ImageReadback.Source.Valid() || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R74唯一copy或同token身份不同", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R74实际完成图像不是同一颜色附件")
		}
	}
	if images != 1 {
		t.Fatal("R74实际完成图像数不同", images)
	}
	type checkedControl struct {
		Case          string
		Pixel         [2]int
		Expected, Got [4]byte
		Passed        bool
	}
	controls := make([]checkedControl, 0, len(o.Controls))
	passed := true
	for _, gold := range o.Controls {
		at := (gold.Pixel[1]*512 + gold.Pixel[0]) * 4
		got := [4]byte(capture.RGBA[at : at+4])
		ok := true
		for channel, value := range got {
			delta := int(value) - int(gold.RGBA[channel])
			if delta < 0 {
				delta = -delta
			}
			ok = ok && delta <= int(o.Tolerance[channel])
		}
		if !ok {
			t.Errorf("R74控点%s%v=%v want=%v tolerance=%v", gold.Case, gold.Pixel, got, gold.RGBA, o.Tolerance)
		}
		passed = passed && ok
		controls = append(controls, checkedControl{gold.Case, gold.Pixel, gold.RGBA, got, ok})
	}
	if len(controls) != 5 {
		t.Fatal("R74独立控点分母不同", len(controls))
	}
	file, err := os.OpenFile(filepath.Join(output, "model-coverage.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal("R74 PNG写入失败", encodeErr, closeErr)
	}
	receipt := struct {
		Version                                    string
		ActualGPUExecuted, Passed, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Receipts                                   []*v3.Receipt
		Observation                                r74GPUObservation
		Tolerance                                  [4]byte
		Controls                                   []checkedControl
	}{"0.17.48", true, passed, false, len(observer.scenes), observer.imageCopies, len(controls), oraclePath, []*v3.Receipt{capture.Receipt}, observation, o.Tolerance, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "model-coverage-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal("R74回执写入失败", writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；单scene/copy、%d个独立控点，通过=%t", len(controls), passed)
}
