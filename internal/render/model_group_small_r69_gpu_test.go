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

type r69GPUObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	DepthSupport                        rendering.SceneFormatSupport
	FrozenIdentity                      v3.FrameIdentity
	ImageReadback                       rendering.SceneImageReadback
	Nodes                               v3.R37NodePacketFact
}

type r69GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	id           v3.ObjectID
	asset        v3.ModelAsset
	oracle       v3.R69GroupOracle
	observations map[rendering.SceneFrameIdentity]r69GPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (o *r69GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget {
			o.t.Fatal("R69实际pass与Present不是同一目标")
		}
		desc, err := o.owner.TargetDescription(packet.PresentTarget)
		if err != nil {
			o.t.Fatal(err)
		}
		support := o.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != packet.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore {
			o.t.Fatal("R69真实RGBA/D32目标不符", desc, support)
		}
		color, err := o.owner.TargetColor(packet.PresentTarget, 0)
		if err != nil || !color.Valid() {
			o.t.Fatal("R69缺真实颜色附件", err)
		}
		depth, err := o.owner.TargetDepth(packet.PresentTarget)
		if err != nil || !depth.Valid() || depth == color {
			o.t.Fatal("R69缺真实深度附件", err)
		}
		nodes := v3.R69TestCheckPacket(o.t, o.h.renderer, packet, o.id, o.asset, o.oracle, false)
		status := o.h.renderer.Status()
		ob := r69GPUObservation{Target: packet.Passes[0].Target, PresentTarget: packet.PresentTarget, Color: color, Depth: depth, Description: desc, DepthSupport: support, Nodes: nodes, FrozenIdentity: v3.FrameIdentity{DocID: status.DocID, Scene: packet.Identity.Scene, Token: packet.Identity.Token, Revision: packet.Identity.Revision, View: packet.Identity.View, ViewEpoch: packet.Identity.ViewEpoch, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.ReadySimulationRevision, SampleSerial: status.ReadySampleSerial}}
		if len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R69单packet出现多次图像copy")
		}
		if len(packet.ImageReadbacks) == 1 {
			ob.ImageReadback = packet.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R69图像copy不是同一颜色附件")
			}
		}
		o.imageCopies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = ob
	}
	return packets, nil
}

func r69GPUCapture(t *testing.T, h *gpuHarness, id v3.ObjectID, asset v3.ModelAsset, o v3.R69GroupOracle) v3.CaptureResult {
	t.Helper()
	const requestID = "R69组平均唯一读回"
	status := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: status.DocID, ID: requestID, Revision: status.AppliedRevision, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	assets := map[v3.ObjectID]v3.ModelAsset{id: asset}
	times := map[v3.ObjectID]mdx.ClassicTime{id: o.Time}
	for i := 0; i < 64; i++ {
		input := v3.R37TestFrozenInput(t, h.renderer, assets, times, nil)
		v3.R69TestCheckPose(t, input, id, asset, o, h.view.Revision, false, false)
		if err := h.renderer.PrepareModelFrame(input); err != nil {
			t.Fatal("R69普通实例未进入真实采样", err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, ok := h.renderer.CaptureResult(requestID)
		if !ok || capture.State == v3.CaptureFailed {
			t.Fatal("R69唯一capture失败", capture.Error)
		}
		if capture.State == v3.CaptureCompleted {
			if capture.Receipt == nil || capture.Receipt.Identity.DocID != status.DocID || capture.Receipt.Identity.Revision != status.AppliedRevision || capture.Receipt.Identity.CameraRevision != status.View.Revision || capture.Receipt.Identity.EnvironmentRevision != status.EnvironmentRevision || capture.Receipt.Identity.SimulationRevision != status.DesiredSimulationRevision || capture.Receipt.Submission == 0 || capture.Receipt.DeviceEpoch == 0 || capture.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || capture.Receipt.FlightSlot >= capture.Receipt.FlightCount || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 {
				t.Fatal("R69完成、呈现或flight身份不符", capture.Receipt)
			}
			h.renderer.ReleaseCapture(requestID)
			return capture
		}
	}
	t.Fatal("R69有界capture未完成", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR69GameSmallGroupGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R69入口显式执行实际Vulkan门")
	}
	o, oraclePath := v3.R69TestReadOracle(t)
	output := os.Getenv("TERRAIN_V3_R69_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.43", "verification", "r69-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), root) {
		t.Fatal("R69缺根预建的唯一GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R69 GPU槽须由根预建", err)
	}
	a := v3.R69TestCompileAsset(t, o, false)
	input := gpuScene()
	id := v3.ObjectID{Slot: 1, Generation: 1}
	input.Models = []v3.ModelAsset{a}
	input.Objects = []v3.Object{{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: o.World, Appearance: gpuAppearance()}}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R69TestView(o, h.view.Revision+1)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal("R69独立相机未被renderer接纳", err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R69真实drawable尺寸不符", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R69交换链没有匹配真实drawable")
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
	observer := &r69GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, id: id, asset: a, oracle: o, observations: map[rendering.SceneFrameIdentity]r69GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r69GPUCapture(t, h, id, a, o)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[identity]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R69唯一copy或同token身份不符", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != ob.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R69实际完成读回不是同一颜色附件")
		}
	}
	if images != 1 {
		t.Fatal("R69实际完成图像数不符", images)
	}
	type checkedControl struct {
		Case                 string
		Expected             [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}
	var controls []checkedControl
	checked, passed := 0, true
	for _, gold := range o.Controls {
		control := checkedControl{Case: gold.Case, Expected: gold.RGBA}
		for _, point := range gold.Pixels {
			at := (point[1]*512 + point[0]) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			control.Pixels++
			checked++
			matches := true
			for channel, value := range got {
				delta := int(value) - int(gold.RGBA[channel])
				if delta < 0 {
					delta = -delta
				}
				matches = matches && delta <= int(o.Tolerance[channel])
			}
			if !matches {
				control.FailedPixels++
				if control.FailedPixels == 1 {
					t.Errorf("R69控点%s(%d,%d)=%v want=%v tolerance=%v", gold.Case, point[0], point[1], got, gold.RGBA, o.Tolerance)
				}
			}
		}
		control.Passed = control.FailedPixels == 0 && control.Pixels == len(gold.Pixels)
		passed = passed && control.Passed
		controls = append(controls, control)
	}
	if checked != 6 {
		t.Fatal("R69独立控点分母不符", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "group-small.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal("R69 PNG写入失败", encodeErr, closeErr)
	}
	receipt := struct {
		Version                                    string
		Passed, ActualGPUExecuted, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Receipt                                    *v3.Receipt
		Observation                                r69GPUObservation
		Tolerance                                  [4]byte
		Controls                                   []checkedControl
	}{"0.17.43", passed, true, false, len(observer.scenes), observer.imageCopies, checked, oraclePath, capture.Receipt, ob, o.Tolerance, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal("R69回执编码失败", err)
	}
	file, err = os.OpenFile(filepath.Join(output, "group-small-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal("R69回执写入失败", writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；同源单组和多组、单scene/copy、%d个独立控点，通过=%t", checked, passed)
}
