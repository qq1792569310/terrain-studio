package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/app"
	v3 "terrainstudiokaijuv3/internal/render"
)

type r67GPUObserver struct {
	*r3GPUObserver
	t      *testing.T
	rt     *v3.R42VisibilityRuntime
	owner  *rendering.SceneResourceOwner
	scenes map[uint64]bool
	copies int
	colors map[rendering.SceneFrameIdentity]rendering.SceneResourceRef
	reads  map[rendering.SceneFrameIdentity]rendering.SceneImageReadback
}

func (o *r67GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			o.t.Fatal("R67实际pass与present目标不同")
		}
		desc, e := o.owner.TargetDescription(p.PresentTarget)
		if e != nil || !desc.PerFlight || desc.Width != 1024 || desc.Height != 256 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm {
			o.t.Fatal("R67实际颜色／深度附件不同", e, desc)
		}
		color, e := o.owner.TargetColor(p.PresentTarget, 0)
		if e != nil || !color.Valid() {
			o.t.Fatal("R67缺真实颜色附件", e)
		}
		selector := uint32(0)
		if o.h.renderer.Status().EnvironmentRevision == 2 {
			selector = 1
		}
		if o.h.renderer.Status().EnvironmentRevision == 3 {
			selector = 2
		}
		v3.R67TestInspectPacket(o.t, o.h.renderer, p, selector)
		if len(p.ImageReadbacks) > 1 {
			o.t.Fatal("R67单帧超过一次颜色复制")
		}
		if len(p.ImageReadbacks) == 1 {
			read := p.ImageReadbacks[0]
			if read.Source != color || read.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R67图像不是同一颜色附件")
			}
			o.reads[p.Identity] = read
		}
		o.copies += len(p.ImageReadbacks)
		o.colors[p.Identity] = color
		o.scenes[p.Identity.Scene] = true
	}
	return packets, nil
}

func r67GPURequest(t *testing.T, h *gpuHarness, id string) v3.Status {
	t.Helper()
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: s.DocID, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	return s
}

func r67GPUCapture(t *testing.T, h *gpuHarness, rt *v3.R42VisibilityRuntime, phase v3.WaterFrameInput, id string) v3.CaptureResult {
	t.Helper()
	want := r67GPURequest(t, h, id)
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R67TestInput(t, rt, h.renderer, phase)); err != nil {
			t.Fatal(err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		c, ok := h.renderer.CaptureResult(id)
		if !ok || c.State == v3.CaptureFailed {
			t.Fatal("R67 capture失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			if c.Receipt == nil || c.Receipt.Identity.DocID != want.DocID || c.Receipt.Identity.EnvironmentRevision != want.EnvironmentRevision || c.Receipt.Identity.CameraRevision != want.View.Revision || c.Width != 1024 || c.Height != 256 || len(c.RGBA) != 1024*256*4 {
				t.Fatal("R67完成票据或图像尺寸不同", c.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R67图像等待超出固定次数")
	return v3.CaptureResult{}
}

func r67VerifyImage(t *testing.T, o *r67GPUObserver, c v3.CaptureResult) {
	t.Helper()
	o.verify(t, c)
	id := r3GPUIdentity(c.Receipt.Identity)
	read, ok := o.reads[id]
	if !ok || read.Source != o.colors[id] {
		t.Fatal("R67回执未绑定本帧颜色copy")
	}
	images := 0
	for _, result := range o.frames[id].result.Results {
		if result.Image.Valid() {
			images++
			if result.Image != read.Source || result.Tag != read.Tag || result.Width != 1024 || result.Height != 256 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, c.RGBA) {
				t.Fatal("R67实际图像与回执非同一附件")
			}
		}
	}
	if images != 1 {
		t.Fatal("R67本次capture不是一次颜色copy", images)
	}
}

func r67CheckPixels(t *testing.T, c v3.CaptureResult, controls []v3.R67FogControl, table bool) int {
	t.Helper()
	for _, control := range controls {
		want := control.Vertex
		if table {
			want = control.Table
		}
		if control.XY[0] < 0 || control.XY[0] >= 1024 || control.XY[1] < 0 || control.XY[1] >= 256 {
			t.Fatal("R67独立控点越界", control.Name)
		}
		at := (control.XY[1]*1024 + control.XY[0]) * 4
		for i := 0; i < 4; i++ {
			diff := int(c.RGBA[at+i]) - int(want[i])
			if diff < 0 {
				diff = -diff
			}
			if diff > int(control.Tolerance[i]) {
				t.Errorf("R67独立控点%s通道%d不同 got=%v want=%v", control.Name, i, c.RGBA[at:at+4], want)
				break
			}
		}
	}
	return len(controls)
}

func r67WritePNG(t *testing.T, path string, c v3.CaptureResult) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	e := png.Encode(f, &image.RGBA{Pix: c.RGBA, Stride: 1024 * 4, Rect: image.Rect(0, 0, 1024, 256)})
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		t.Fatal(e, closeErr)
	}
}

func TestR67FogEvaluationGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	oracle := v3.R67TestReadExpected(t)
	output := os.Getenv("TERRAIN_V3_R67_GPU_OUTPUT_DIRECTORY")
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.41", "verification", "r67-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R67缺固定输出槽", err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R67输出须根预建", err)
	}
	scene := v3.R67TestScene(t, oracle)
	h := startGPUScene(t, scene, func(r *v3.Renderer) { v3.R42TestObserve(r) })
	r6GPUResize(t, h, 1024, 256)
	camera := app.Camera{Revision: 2, Eye: [3]float64{0, 24.96, 66.72}, Target: [3]float64{0, -23.04, 30.72}, FOV: 2 * math.Pi / 3, Near: 4, Far: 2000}
	h.view, err = camera.View(1024, 256)
	if err != nil {
		t.Fatal(err)
	}
	h.view.Clear = [4]float32{0, 0, 0, 1}
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 1024, 256)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 1024 || dh != 256 {
		t.Fatal("R67真实drawable尺寸不同")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R67交换链尺寸不同")
	}
	rt := v3.R67TestNewFX(t, h.renderer, scene)
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.Destroy(); err != nil {
			t.Error(err)
		}
	})
	obs := &r67GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, rt: rt, owner: owner, scenes: map[uint64]bool{}, colors: map[rendering.SceneFrameIdentity]rendering.SceneResourceRef{}, reads: map[rendering.SceneFrameIdentity]rendering.SceneImageReadback{}}
	h.host.SetSceneFrameSource(obs)
	phase := scene.Water.Phase
	r67GPURequest(t, h, "R67-旧Vertex")
	if err := h.renderer.PrepareModelFrame(v3.R67TestInput(t, rt, h.renderer, phase)); err != nil {
		t.Fatal(err)
	}
	oldPackets, err := obs.CaptureSceneFrame(engine.RenderFrame{Width: 1024, Height: 256})
	if err != nil || len(oldPackets) != 1 {
		t.Fatal("R67旧包未冻结", err, len(oldPackets))
	}
	old := oldPackets[0]
	defer old.Lease.Release()
	env := scene.Environment
	env.Revision = 2
	env.Fog.Evaluation = v3.FogEvaluationTable
	if err := h.renderer.SetEnvironment(env); err != nil {
		t.Fatal(err)
	}
	w := r67GPUCapture(t, h, rt, phase, "R67-透视TableW")
	r67VerifyImage(t, obs, w)
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	latest := h.renderer.Status().LastPresented
	if latest == nil || latest.Identity.Token <= old.Identity.Token {
		t.Fatal("R67新帧票据未先完成")
	}
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: old})
	h.host.Render()
	if err := h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	v, ok := h.renderer.CaptureResult("R67-旧Vertex")
	if !ok || v.State != v3.CaptureCompleted || v.Receipt == nil || v.Receipt.Identity.Token != old.Identity.Token || v.Receipt.Identity.EnvironmentRevision != 1 || v.Receipt.Submission <= w.Receipt.Submission {
		t.Fatal("R67迟交旧包未按原环境完成", v.Error, v.Receipt)
	}
	r67VerifyImage(t, obs, v)
	if got := h.renderer.Status().LastPresented; got == nil || *got != *latest {
		t.Fatal("R67迟到旧帧倒退最新票据")
	}
	h.renderer.ReleaseCapture("R67-旧Vertex")
	h.host.SetSceneFrameSource(obs)
	view := h.view
	view.Revision++
	view.Projection = [16]float32{0: 1.0 / 512, 5: -1.0 / 128, 10: -1.0 / 200, 15: 1}
	if err := h.renderer.SetView(view); err != nil {
		t.Fatal(err)
	}
	h.view = view
	env.Revision = 3
	env.Fog.Density = 1
	if err := h.renderer.SetEnvironment(env); err != nil {
		t.Fatal(err)
	}
	z := r67GPUCapture(t, h, rt, phase, "R67-正交TableZ")
	r67VerifyImage(t, obs, z)
	if z.Receipt.Submission <= v.Receipt.Submission {
		t.Fatal("R67第三次提交未晚于旧包")
	}
	checked := r67CheckPixels(t, v, oracle.Perspective, false) + r67CheckPixels(t, w, oracle.Perspective, true) + r67CheckPixels(t, z, oracle.Orthographic, true)
	if checked != 20 || obs.copies != 3 || len(obs.scenes) != 1 {
		t.Fatal("R67图像或控点预算不同", checked, obs.copies, len(obs.scenes))
	}
	r67WritePNG(t, filepath.Join(output, "fog-vertex.png"), v)
	r67WritePNG(t, filepath.Join(output, "fog-table-w.png"), w)
	r67WritePNG(t, filepath.Join(output, "fog-table-z.png"), z)
	report := struct {
		SchemaVersion, Width, Height, SceneCount, ImageCopyCount, CheckedPixels int
		Version, OraclePath                                                     string
		ActualGPUExecuted, Passed, NativePixelGold                              bool
		Receipts                                                                []*v3.Receipt
		SubmissionOrder                                                         []string
	}{1, 1024, 256, len(obs.scenes), obs.copies, checked, "0.17.41", os.Getenv("TERRAIN_V3_R67_EXPECTED_PATH"), true, !t.Failed(), false, []*v3.Receipt{v.Receipt, w.Receipt, z.Receipt}, []string{"TableW", "Vertex", "TableZ"}}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(output, "fog-evaluation-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, e := f.Write(raw)
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		t.Fatal(e, closeErr)
	}
	t.Logf("actualGPUExecuted=true；同场三次copy，独立点=%d，passed=%t", checked, !t.Failed())
}
