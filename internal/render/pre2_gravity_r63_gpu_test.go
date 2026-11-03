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
)

type r63GPUObservation struct {
	Color, Depth  rendering.SceneResourceRef
	ImageReadback rendering.SceneImageReadback
	Packet        v3.R41VisibilityPacketFact
}

type r63GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	runtime      *v3.R41VisibilityRuntime
	oracle       v3.R63GravityOracle
	observations map[rendering.SceneFrameIdentity]r63GPUObservation
	scenes       map[uint64]bool
	copies       int
}

func (o *r63GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget {
			o.t.Fatal("R63实际pass和present目标不同")
		}
		desc, e := o.owner.TargetDescription(packet.PresentTarget)
		if e != nil || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].LoadOp != gpu_types.AttachmentLoadOpClear || desc.Colors[0].Clear != ([4]float32{0, 0, 0, 1}) {
			o.t.Fatal("R63实际颜色／深度附件不同", e, desc)
		}
		color, e := o.owner.TargetColor(packet.PresentTarget, 0)
		if e != nil {
			o.t.Fatal(e)
		}
		depth, e := o.owner.TargetDepth(packet.PresentTarget)
		if e != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R63真实附件无效", e)
		}
		fact := v3.R63TestCheckPacket(o.t, o.h.renderer, packet, o.runtime, o.oracle)
		if len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R63同帧超过一个image copy")
		}
		observation := r63GPUObservation{Color: color, Depth: depth, Packet: fact}
		if len(packet.ImageReadbacks) == 1 {
			observation.ImageReadback = packet.ImageReadbacks[0]
			if observation.ImageReadback.Source != color || observation.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R63读回不是同一颜色附件")
			}
		}
		o.copies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = observation
	}
	return packets, nil
}

// 等待只重封同一真实FX正文，不能再次推进、发布或出生。
func r63GPUCapture(t *testing.T, h *gpuHarness, rt *v3.R41VisibilityRuntime) v3.CaptureResult {
	t.Helper()
	const id = "R63唯一双入口Gravity读回"
	status := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: status.DocID, ID: id, Revision: status.AppliedRevision, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R63TestInput(t, rt, h.renderer)); err != nil {
			t.Fatal("R63实际双入口FX重封失败", err)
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
			t.Fatal("R63唯一capture失败", capture.Error)
		}
		if capture.State == v3.CaptureCompleted {
			receipt := capture.Receipt
			if receipt == nil || receipt.Identity.DocID != status.DocID || receipt.Identity.Revision != status.AppliedRevision || receipt.Identity.CameraRevision != status.View.Revision || receipt.Identity.EnvironmentRevision != status.EnvironmentRevision || receipt.Identity.SimulationRevision != status.DesiredSimulationRevision || receipt.Submission == 0 || receipt.DeviceEpoch == 0 || receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || receipt.FlightSlot >= receipt.FlightCount || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 {
				t.Fatal("R63实际fence／present／flight身份不同", receipt)
			}
			h.renderer.ReleaseCapture(id)
			return capture
		}
	}
	t.Fatal("R63唯一capture等待超界")
	return v3.CaptureResult{}
}

func TestR63PRE2GravityGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	oracle := v3.R63TestReadOracle(t)
	path := os.Getenv("TERRAIN_V3_R63_EXPECTED_PATH")
	output := os.Getenv("TERRAIN_V3_R63_GPU_OUTPUT_DIRECTORY")
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.37", "verification", "r63-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R63缺固定的本版验证新槽", err)
	}
	if info, e := os.Stat(output); e != nil || !info.IsDir() {
		t.Fatal("R63输出目录须根预建", e)
	}
	input := gpuScene()
	input.DocID = "R63-PRE2-Gravity"
	input.ModelState.DocID = input.DocID
	input.Textures[1] = v3.TextureAsset{Key: v3.AssetKey{2}, ModelSampler: true, NativeSamplerFlags: oracle.SamplerFlags, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), oracle.TextureRGBA[:]...)}}}
	assets := v3.R63TestCompileAssets(t, oracle)
	input.Models = assets
	input.Objects = []v3.Object{{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: assets[0].Key, ModelSourceKey: assets[0].SourceKey, World: oracle.PlainWorld, Appearance: gpuAppearance()}, {ID: v3.ObjectID{Slot: 2, Generation: 1}, Asset: assets[1].Key, ModelSourceKey: assets[1].SourceKey, World: oracle.MixedWorld, Appearance: gpuAppearance()}}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R63TestView(oracle, 2)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal("R63直接renderer视角未接纳", err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R63 drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R63实际交换链不同")
	}
	rt := v3.R41TestNewRuntime(t, input.DocID, assets, v3.R63TestObjects(oracle))
	v3.R63TestWarm(t, rt, h.renderer, oracle)
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if e := owner.Destroy(); e != nil {
			t.Error(e)
		}
	})
	observer := &r63GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, oracle: oracle, observations: map[rendering.SceneFrameIdentity]r63GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r63GPUCapture(t, h, rt)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[identity]
	if !ok || observation.Packet.Identity != capture.Receipt.Identity || observation.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || observation.Packet.PRE2SampleHash != capture.Receipt.PRE2SampleHash || observation.Packet.RibbonSampleHash != capture.Receipt.RibbonSampleHash || observer.copies != oracle.ImageCopyCount || len(observer.scenes) != oracle.SceneCount || !observation.ImageReadback.Source.Valid() {
		t.Fatal("R63单copy正文与同token回执不闭")
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R63完成图像不是同附件原字节")
		}
	}
	if images != 1 {
		t.Fatal("R63实际image copy不是唯一")
	}
	checked, failed := 0, 0
	for _, control := range oracle.Controls {
		at := (control.XY[1]*512 + control.XY[0]) * 4
		for channel, want := range control.RGBA {
			delta := int(capture.RGBA[at+channel]) - int(want)
			if delta < 0 {
				delta = -delta
			}
			if delta > int(control.Tolerance[channel]) {
				failed++
				break
			}
		}
		checked++
	}
	if checked != oracle.CheckedPixels || checked != 4 {
		t.Fatal("R63控点分母不是4", checked)
	}
	pngFile, err := os.OpenFile(filepath.Join(output, "pre2-gravity.png"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(pngFile, &image.RGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := pngFile.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal(encodeErr, closeErr)
	}
	report := struct {
		SchemaVersion, Width, Height, SceneCount, ImageCopyCount, CheckedPixels, FailedPixels int
		Version, OraclePath                                                                   string
		Passed, ActualGPUExecuted, NativePixelGold                                            bool
		Receipt                                                                               *v3.Receipt
	}{1, 512, 512, len(observer.scenes), observer.copies, checked, failed, "0.17.37", path, failed == 0, true, false, capture.Receipt}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(output, "pre2-gravity-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(reportBytes)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；真实双入口单场单copy，控点=%d，失败=%d", checked, failed)
	if failed != 0 {
		t.Fatal("R63真实图像不同于事前独立控点", failed)
	}
}
