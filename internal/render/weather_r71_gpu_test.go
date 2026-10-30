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
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
)

func r71Capture(t *testing.T, h *gpuHarness, fix *v3.R71WeatherFixture, id string) v3.CaptureResult {
	t.Helper()
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: s.DocID, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		v3.R71TestPrepare(t, h.renderer, fix)
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, ok := h.renderer.CaptureResult(id)
		if !ok || capture.State == v3.CaptureFailed {
			t.Fatal("天气截图失败", capture.Error)
		}
		if capture.State == v3.CaptureCompleted {
			if capture.Receipt == nil || capture.Receipt.WeatherSampleHash == (v3.AssetKey{}) || capture.Width != 512 || capture.Height != 512 {
				t.Fatal("天气截图缺同帧票据", capture.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return capture
		}
	}
	t.Fatal("天气截图未完成")
	return v3.CaptureResult{}
}
func r71CheckPixels(t *testing.T, c v3.CaptureResult, controls []v3.R71WeatherControl, tolerance [4]byte) int {
	t.Helper()
	for _, control := range controls {
		at := (control.XY[1]*512 + control.XY[0]) * 4
		for i := 0; i < 4; i++ {
			delta := int(c.RGBA[at+i]) - int(control.RGBA[i])
			if delta < 0 {
				delta = -delta
			}
			if delta > int(tolerance[i]) {
				t.Errorf("天气控点%s不同 got=%v want=%v", control.Case, c.RGBA[at:at+4], control.RGBA)
				break
			}
		}
	}
	return len(controls)
}
func r71WritePNG(t *testing.T, path string, c v3.CaptureResult) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, &image.RGBA{Pix: c.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}
func r71VerifyImage(t *testing.T, obs *r3GPUObserver, c v3.CaptureResult) {
	t.Helper()
	obs.verify(t, c)
	id := r3GPUIdentity(c.Receipt.Identity)
	packet, ok := obs.packets[id]
	entry := obs.frames[id]
	if !ok || entry == nil || len(packet.ImageReadbacks) != 1 {
		t.Fatal("天气图像缺同包真实copy")
	}
	read := packet.ImageReadbacks[0]
	count := 0
	for _, result := range entry.result.Results {
		if result.Image.Valid() {
			count++
			if result.Image != read.Source || result.Tag != read.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, c.RGBA) {
				t.Fatal("天气图像与同票据copy不同")
			}
		}
	}
	if count != 1 {
		t.Fatal("天气copy数不同", count)
	}
}

func TestR71WeatherActualVulkanConsumers(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	o := v3.R71TestReadOracle(t)
	output := os.Getenv("TERRAIN_V3_R71_GPU_OUTPUT_DIRECTORY")
	want, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.45", "verification", "r71-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), want) {
		t.Fatal("R71缺固定输出槽", err)
	}
	scene := v3.R71TestScene(t, o)
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R71TestView(o)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("真实drawable尺寸不同")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	oldRenderer := h.renderer
	fix := v3.R71TestBuildWeather(t, oldRenderer, o)
	defer fix.System.Close()
	doc := v3.R71TestOpenAuthor(t, scene.DocID)
	defer doc.Close()
	obs := &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}
	h.host.SetSceneFrameSource(obs)
	s := oldRenderer.Status()
	if err = oldRenderer.RequestCapture(v3.CaptureRequest{ID: "r71-old", DocID: s.DocID, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	v3.R71TestPrepare(t, oldRenderer, fix)
	packets, err := obs.CaptureSceneFrame(engine.RenderFrame{Width: 512, Height: 512})
	if err != nil || len(packets) != 1 {
		t.Fatal("旧天气包未冻结", err)
	}
	old := packets[0]
	defer old.Lease.Release()
	change, err := doc.Apply(editdoc.Meta{CommandID: "R71真实高度", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{2, 2, 2, 2}, DeltaRaw: 100}}})
	if err != nil || len(change.Points) != 1 {
		t.Fatal("实际高度作者事务", err)
	}
	v3.R71TestApplyAuthor(t, oldRenderer, fix, change)
	height := r71Capture(t, h, fix, "r71-height")
	r71VerifyImage(t, obs, height)
	v3.R71TestRemoveRain(t, oldRenderer, fix)
	v3.R71TestPrepare(t, oldRenderer, fix)
	pending, err := oldRenderer.CaptureSceneFrame(engine.RenderFrame{Width: 512, Height: 512})
	if err != nil || len(pending) != 1 {
		t.Fatal("退休天气包", err)
	}
	oldRenderer.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: pending[0].Identity, Status: rendering.SceneCompletionCancelled})
	pending[0].Lease.Release()
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: oldRenderer, packet: old})
	h.host.Render()
	if err = h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	oldImage, ok := oldRenderer.CaptureResult("r71-old")
	if !ok || oldImage.State != v3.CaptureCompleted || oldImage.Receipt == nil || oldImage.Receipt.Identity.Token != old.Identity.Token || oldImage.Receipt.Submission <= height.Receipt.Submission {
		t.Fatal("旧flight未真实迟交", oldImage.Error, oldImage.Receipt)
	}
	r71VerifyImage(t, obs, oldImage)
	oldRenderer.ReleaseCapture("r71-old")
	if latest := oldRenderer.Status().LastPresented; latest == nil || latest.Identity.Token != height.Receipt.Identity.Token {
		t.Fatal("迟到旧包重标当前票据", latest)
	}
	clone := fix.System.Clone()
	defer clone.Close()
	warmFix := &v3.R71WeatherFixture{System: clone, Handles: fix.Handles, Order: fix.Order, Bindings: fix.Bindings}
	warmScene := scene
	warmScene.Revision = change.Revision
	warmScene.Terrain.Points = append([][7]byte(nil), scene.Terrain.Points...)
	for _, point := range change.Points {
		warmScene.Terrain.Points[point.Y*9+point.X] = point.After
	}
	warm, err := v3.New(h.device, 902)
	if err != nil {
		t.Fatal(err)
	}
	defer warm.Close()
	if err = warm.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	if err = warm.Open(warmScene); err != nil {
		t.Fatal(err)
	}
	v3.R71TestRestoreBindings(t, warm, warmFix)
	h.renderer = warm
	h.initial = warmScene
	h.host.SetSceneFrameSource(obs)
	warmImage := r71Capture(t, h, warmFix, "r71-warm")
	r71VerifyImage(t, obs, warmImage)
	if warmImage.Receipt.Identity.Scene == height.Receipt.Identity.Scene || warmImage.Receipt.Identity.Revision != change.Revision {
		t.Fatal("暖场景或作者身份不同", warmImage.Receipt)
	}
	images := []v3.CaptureResult{height, oldImage, warmImage}
	names := []string{"weather-height.png", "weather-old-flight.png", "weather-warm.png"}
	checked := 0
	for i, capture := range images {
		checked += r71CheckPixels(t, capture, o.Capture[i].Controls, o.Tolerance)
		r71WritePNG(t, filepath.Join(output, names[i]), capture)
	}
	scenes := make(map[uint64]bool)
	copies := 0
	for id, packet := range obs.packets {
		scenes[id.Scene] = true
		copies += len(packet.ImageReadbacks)
	}
	if checked != 13 || len(scenes) != 2 || copies != 3 {
		t.Fatal("实际天气场景、复制或控点数不同", len(scenes), copies, checked)
	}
	receipt := struct {
		Version                                    string
		ActualGPUExecuted, Passed, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Receipts                                   []*v3.Receipt
	}{"0.17.45", true, !t.Failed(), false, len(scenes), copies, checked, os.Getenv("TERRAIN_V3_R71_EXPECTED_PATH"), []*v3.Receipt{height.Receipt, oldImage.Receipt, warmImage.Receipt}}
	file, err := os.OpenFile(filepath.Join(output, "weather-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(receipt)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	t.Log("actualGPUExecuted=true")
}
