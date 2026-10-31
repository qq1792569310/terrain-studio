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

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r73GPUClassicTimes struct {
	assets []v3.ModelAsset
	frame  int32
	global uint32
}

func (g r73GPUClassicTimes) ResolveClassicTime(id v3.ObjectID, key v3.AssetKey) (mdx.ClassicTime, error) {
	value, err := (gpuClassicTimes{assets: g.assets, frame: g.frame}).ResolveClassicTime(id, key)
	value.GlobalElapsedMS = g.global
	return value, err
}

// 每次提交都从同一真实事件准备两份DNC快照；截图沿现有请求、提交与完成门。
func r73GPUCapture(t *testing.T, h *gpuHarness, definitions [2]*mdx.DNCDefinition, states [2]*mdx.DNCState, sample v3.R73DNCSample) v3.CaptureResult {
	t.Helper()
	s := h.renderer.Status()
	id := "R73双域唯一读回"
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		current := h.renderer.Status()
		h.sample = max(h.sample, current.ReadySampleSerial) + 1
		stamp := mdx.RibbonFrameStamp{DocID: current.DocID, Revision: current.AppliedRevision, SimulationRevision: current.DesiredSimulationRevision, SampleSerial: h.sample, CameraRevision: current.View.Revision}
		next, snapshots := v3.R73TestPrepare(t, definitions, states, stamp, current.EnvironmentRevision, sample)
		input := v3.ModelFrameInput{DocID: current.DocID, SimulationRevision: current.DesiredSimulationRevision, SampleSerial: h.sample, GlobalElapsedMS: sample.GlobalElapsedMS,
			Times: r73GPUClassicTimes{assets: h.initial.Models, frame: h.frameMS, global: sample.GlobalElapsedMS}, DNC: snapshots}
		if err := h.renderer.PrepareModelFrame(input); err != nil {
			t.Fatal("R73 GPU真实采样失败", err)
		}
		states = next
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, ok := h.renderer.CaptureResult(id)
		if !ok {
			t.Fatal("R73截图请求丢失")
		}
		if capture.State == v3.CaptureFailed {
			t.Fatal("R73实际GPU截图失败", capture.Error)
		}
		if capture.State == v3.CaptureCompleted {
			if capture.Receipt == nil || capture.Receipt.Identity.DocID != s.DocID || capture.Receipt.Identity.Revision != s.AppliedRevision ||
				capture.Receipt.Identity.CameraRevision != s.View.Revision || capture.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision ||
				capture.Receipt.GlobalElapsedMS != sample.GlobalElapsedMS || capture.Receipt.Submission == 0 || capture.Receipt.DeviceEpoch == 0 ||
				capture.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || capture.Receipt.FlightSlot >= capture.Receipt.FlightCount ||
				len(capture.RGBA) != int(capture.Width*capture.Height)*4 {
				t.Fatal("R73实际GPU双门身份不完整", capture.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return capture
		}
	}
	t.Fatal("R73实际GPU未在有界轮次内完成截图", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR73DNCTimeGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根入口显式执行实际Vulkan门")
	}
	o, oraclePath := v3.R73TestReadOracle(t)
	output := os.Getenv("TERRAIN_V3_R73_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.47", "verification", "r73-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), root) {
		t.Fatal("R73缺根预建的唯一GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R73 GPU槽须由根预建", err)
	}
	definitions, states, bindings := v3.R73TestDefinitions(t, o)
	scene := gpuScene()
	coldStamp := mdx.RibbonFrameStamp{DocID: scene.DocID, Revision: scene.Revision, SimulationRevision: scene.ModelState.SimulationRevision}
	_, initial := v3.R73TestPrepare(t, definitions, states, coldStamp, 1, o.Samples.Midnight)
	scene.Environment.TimeOfDayHours = 0
	scene.Environment, err = v3.DNCEnvironment(scene.Environment, initial)
	if err != nil {
		t.Fatal(err)
	}
	scene.DNCBindings = bindings
	for i := range scene.Textures {
		if scene.Textures[i].Key != (v3.AssetKey{1}) && scene.Textures[i].Key != (v3.AssetKey{2}) {
			continue
		}
		for level := range scene.Textures[i].Levels {
			pixels := scene.Textures[i].Levels[level].Pixels
			if len(pixels)%4 != 0 {
				t.Fatal("R73白纹理像素布局无效")
			}
			for p := 0; p < len(pixels); p += 4 {
				copy(pixels[p:p+4], o.TextureRGBA[:])
			}
		}
	}
	lit := gpuClassicAsset(v3.AssetKey{3}, v3.AssetKey{2}, false, true, false, 0, 1)
	unlit := gpuClassicAsset(v3.AssetKey{4}, v3.AssetKey{2}, false, true, false, 0, 1)
	modelSource := gpuClassicSource(false, true, false, 0, 1)
	needle := "Layer { FilterMode None, TwoSided,"
	if strings.Count(modelSource, needle) != 1 {
		t.Fatal("R73原模型层不唯一")
	}
	modelSource = strings.Replace(modelSource, needle, "Layer { FilterMode None, TwoSided, Unshaded,", 1)
	unlit.Definition, err = mdx.CompileClassic([]byte(modelSource), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R73真实Unshaded模型未编译", err)
	}
	wantGeometry := v3.R73TestR70Oracle(o)
	r70CheckModelSource(t, lit, wantGeometry)
	r70CheckModelSource(t, unlit, wantGeometry)
	world1, world2 := gpuIdentity(), gpuIdentity()
	world1[12], world2[12] = o.ModelWorldX[0], o.ModelWorldX[1]
	scene.Models = []v3.ModelAsset{lit, unlit}
	scene.Objects = []v3.Object{
		{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: lit.Key, ModelSourceKey: lit.SourceKey, World: world1, Appearance: gpuAppearance()},
		{ID: v3.ObjectID{Slot: 2, Generation: 1}, Asset: unlit.Key, ModelSourceKey: unlit.SourceKey, World: world2, Appearance: gpuAppearance()},
	}
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R73TestView(o, h.view.Revision+1)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal("R73独立相机未被接纳", err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R73实际drawable尺寸不同", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R73交换链尺寸不同")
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
	observer := &r70GPUObserver{
		r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}},
		t:             t, owner: owner, oracle: wantGeometry, observations: map[rendering.SceneFrameIdentity]r70GPUObservation{}, scenes: map[uint64]bool{},
	}
	h.host.SetSceneFrameSource(observer)
	capture := r73GPUCapture(t, h, definitions, states, o.Samples.Midnight)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[identity]
	if !ok || observation.Flight.Identity != capture.Receipt.Identity || !observation.ImageReadback.Source.Valid() || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R73唯一copy或同token身份不符", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 ||
			result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != observation.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R73完成图像不是同一颜色附件")
		}
	}
	if images != 1 {
		t.Fatal("R73实际完成图像数不同", images)
	}
	type checkedControl struct {
		Case             string
		Pixel            [2]int
		Expected, Actual [4]byte
		Passed           bool
	}
	var controls []checkedControl
	passed := true
	for _, gold := range o.Controls {
		at := (gold.Pixel[1]*512 + gold.Pixel[0]) * 4
		got := [4]byte(capture.RGBA[at : at+4])
		control := checkedControl{Case: gold.Case, Pixel: gold.Pixel, Expected: gold.RGBA, Actual: got, Passed: true}
		for channel, value := range got {
			delta := int(value) - int(gold.RGBA[channel])
			if delta < 0 {
				delta = -delta
			}
			if delta > int(o.Tolerance[channel]) {
				control.Passed = false
			}
		}
		if !control.Passed {
			t.Errorf("R73控点%s%v=%v want=%v tolerance=%v", gold.Case, gold.Pixel, got, gold.RGBA, o.Tolerance)
		}
		passed = passed && control.Passed
		controls = append(controls, control)
	}
	file, err := os.OpenFile(filepath.Join(output, "dnc-time.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal("R73 PNG写入失败", encodeErr, closeErr)
	}
	receipt := struct {
		Version                                    string
		Passed, ActualGPUExecuted, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Receipts                                   []*v3.Receipt
		Observation                                r70GPUObservation
		Tolerance                                  [4]byte
		Controls                                   []checkedControl
	}{"0.17.47", passed, true, false, len(observer.scenes), observer.imageCopies, len(controls), oraclePath, []*v3.Receipt{capture.Receipt}, observation, o.Tolerance, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "dnc-time-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal("R73回执写入失败", writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；Terrain/Unit双域、Unshaded、单scene/copy、%d个独立控点，通过=%t", len(controls), passed)
}
