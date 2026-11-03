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

type r41GPUObservation struct {
	Target, Color, Depth rendering.SceneResourceRef
	Description          rendering.SceneTargetDesc
	ImageReadback        rendering.SceneImageReadback
	Packet               v3.R41VisibilityPacketFact
}
type r41GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	runtime      *v3.R41VisibilityRuntime
	oracle       *v3.R41VisibilityGPUOracle
	observations map[rendering.SceneFrameIdentity]r41GPUObservation
	scenes       map[uint64]bool
	copies       int
}

func (o *r41GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			o.t.Fatal("R41实际pass/目标错误")
		}
		desc, e := o.owner.TargetDescription(p.PresentTarget)
		if e != nil {
			o.t.Fatal(e)
		}
		if !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].Clear != ([4]float32{0, 0, 0, 1}) || desc.Colors[0].LoadOp != gpu_types.AttachmentLoadOpClear {
			o.t.Fatal("R41实际有限黑背景/UNORM/深度附件错误", desc)
		}
		color, e := o.owner.TargetColor(p.PresentTarget, 0)
		if e != nil {
			o.t.Fatal(e)
		}
		depth, e := o.owner.TargetDepth(p.PresentTarget)
		if e != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R41实际附件不完整", e)
		}
		fact, e := v3.R41TestInspectPacket(o.h.renderer, p, o.runtime)
		if e != nil {
			o.t.Fatal("R41实际token/geometry/run冻结失败", e)
		}
		v3.R41TestCheckGPUOracle(o.t, *o.oracle, fact, o.runtime)
		ob := r41GPUObservation{Target: p.PresentTarget, Color: color, Depth: depth, Description: desc, Packet: fact}
		if len(p.ImageReadbacks) > 1 {
			o.t.Fatal("R41多image copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R41copy不是实际同颜色附件")
			}
		}
		o.copies += len(p.ImageReadbacks)
		o.scenes[p.Identity.Scene] = true
		o.observations[p.Identity] = ob
	}
	return packets, nil
}

// 仅FX共同头重封；真实正delta在capture前已发布一次，有界等待不得再出生。
func r41GPUCapture(t *testing.T, h *gpuHarness, rt *v3.R41VisibilityRuntime) v3.CaptureResult {
	t.Helper()
	const id = "R41唯一发射可见性读回"
	status := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: status.DocID, ID: id, Revision: status.AppliedRevision, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R41TestInput(t, rt, h.renderer)); err != nil {
			t.Fatal("R41重封实际FX失败", err)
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
			t.Fatal("R41唯一capture失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			r := c.Receipt
			if r == nil || r.Identity.DocID != status.DocID || r.Identity.Revision != status.AppliedRevision || r.Identity.CameraRevision != status.View.Revision || r.Identity.EnvironmentRevision != status.EnvironmentRevision || r.Identity.SimulationRevision != status.DesiredSimulationRevision || r.Submission == 0 || r.DeviceEpoch == 0 || r.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || r.FlightSlot >= r.FlightCount || c.Width != 512 || c.Height != 512 || len(c.RGBA) != 512*512*4 {
				t.Fatal("R41实际fence/present/flight身份不符", r)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R41唯一capture等待超界")
	return v3.CaptureResult{}
}

func TestR41GamePRE2VisibilityGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R41_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.20"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R41缺本版bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R41输出越界")
	}
	if info, e := os.Stat(output); e != nil || !info.IsDir() {
		t.Fatal("R41输出须根预建", e)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R41_GPU_ORACLE_PATH")
	wantOracle, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r41-game-pre2-visibility-20261029", "a", "gpu-expected-r1.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), wantOracle) {
		t.Fatal("R41缺A固定独立oracle绝对路径")
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle v3.R41VisibilityGPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || len(oracle.Sources) != 3 || len(oracle.Objects) != 5 || len(oracle.Controls) != 5 {
		t.Fatal("R41独立源/对象/控点形状错误", err)
	}
	if len(oracle.Textures) != 1 {
		t.Fatal("R41独立纹理目录不完整")
	}
	var texture struct {
		Path          string
		Width, Height int
		Pixels        [4]byte
	}
	if err = json.Unmarshal(oracle.Textures[0], &texture); err != nil || texture.Path != `R41\white.tga` || texture.Width != 1 || texture.Height != 1 || texture.Pixels != ([4]byte{255, 255, 255, 255}) {
		t.Fatal("R41独立白纹理正文不同", err)
	}
	if oracle.View.Eye != ([3]float32{}) || oracle.View.Target != ([3]float32{0, 1, 0}) || oracle.View.Direction != ([3]float32{0, 1, 0}) || oracle.View.Clear != ([4]float32{0, 0, 0, 1}) || oracle.View.View != ([16]float32{0: 1, 5: 1, 10: -1, 15: 1}) || oracle.View.Projection != ([16]float32{0: 1.0 / 512, 5: -1.0 / 512, 10: -1.0 / 2000, 15: 1}) {
		t.Fatal("R41独立相机不等审定输入")
	}
	view := v3.ViewState{Revision: 1, Width: 512, Height: 512, Clear: oracle.View.Clear, View: oracle.View.View, Projection: oracle.View.Projection, NativeCamera: mdx.ClassicCamera{Present: true, Eye: oracle.View.Eye, Target: oracle.View.Target, Direction: oracle.View.Direction}}
	input := gpuScene()
	input.DocID = "R41-PRE2-Visibility"
	input.ModelState.DocID = input.DocID
	input.Models = nil
	input.Objects = nil
	input.Textures = append(input.Textures[:1:1], v3.R41TestTexture())
	sources := map[string]v3.R41VisibilitySource{}
	for _, id := range []string{"H", "M", "N"} {
		s, ok := oracle.Sources[id]
		if !ok || s.Bytes != len(s.SourceBase64) || s.Format != mdx.ClassicBinaryMDX {
			t.Fatal("R41独立raw目录错误", id)
		}
		s.ID = id
		sources[id] = s
	}
	expectedIDs := []string{"HG", "HL", "MG", "ML", "N"}
	expectedRaw := []string{"H", "H", "M", "M", "N"}
	expectedDomains := []mdx.PRE2VisibilityDomain{1, 0, 1, 0, 1}
	expectedLive := []int{2, 0, 2, 0, 2}
	// 表中为War3中心；Object.World按XZY存放，公开publish再转回War3。
	war3Centers := [][3]float32{{-256, 256, 256}, {0, 256, 256}, {256, 256, 256}, {-256, 256, -256}, {0, 256, -256}}
	for i, o := range oracle.Objects {
		world := gpuIdentity()
		world[12], world[13], world[14] = war3Centers[i][0], war3Centers[i][2], war3Centers[i][1]
		if o.ID != expectedIDs[i] || o.Raw != expectedRaw[i] || o.Slot != uint32(i+1) || o.ModelInstanceID != uint64(101+i) || o.VisibilityDomain != expectedDomains[i] || o.ExpectedLive != expectedLive[i] || o.World != world {
			t.Fatal("R41五view/World XZY/事前Live目录不同", o)
		}
		source := sources[o.Raw]
		key := byte(40)
		if o.Raw == "M" {
			key = 41
		} else if o.Raw == "N" {
			key = 42
		}
		a := v3.R41TestCompileAsset(t, source, o.VisibilityDomain, key)
		if (a.Ribbon != nil) != (o.Raw == "M") || a.Definition != nil || a.NodeDomain != mdx.ClassicNodeLegacy {
			t.Fatal("R41真实pureFX定义/域错误")
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: o.Slot, Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: o.World, Appearance: gpuAppearance()})
	}
	controlCenters := [][2]int{{128, 128}, {256, 128}, {384, 128}, {128, 384}, {256, 384}}
	for i, c := range oracle.Controls {
		rgba := [4]byte{255, 255, 255, 255}
		if i == 1 || i == 3 {
			rgba = [4]byte{0, 0, 0, 255}
		}
		if c.ID != expectedIDs[i] || c.ControlPixel != controlCenters[i] || c.RGBA != rgba || c.Tolerance != 0 || len(c.PatchPixels) != 81 {
			t.Fatal("R41事前控点定义不同", c)
		}
		for j, pixel := range c.PatchPixels {
			if pixel != ([2]int{c.ControlPixel[0] - 4 + j%9, c.ControlPixel[1] - 4 + j/9}) {
				t.Fatal("R41事前405点完整目录不同", c.ID, j)
			}
		}
	}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = view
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
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R41drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R41实际交换链不符")
	}
	rt := v3.R41TestNewRuntime(t, input.DocID, input.Models, oracle.Objects)
	if oracle.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 1}) || oracle.DeltaSeconds != .5 {
		t.Fatal("R41冻结Time/delta不符")
	}
	v3.R41TestPublish(t, rt, h.renderer, oracle.Time, oracle.DeltaSeconds, false)
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if e := owner.Destroy(); e != nil {
			t.Error(e)
		}
	})
	observer := &r41GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, oracle: &oracle, observations: map[rendering.SceneFrameIdentity]r41GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r41GPUCapture(t, h, rt)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.Packet.Identity != capture.Receipt.Identity || ob.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || ob.Packet.PRE2SampleHash != capture.Receipt.PRE2SampleHash || ob.Packet.RibbonSampleHash != capture.Receipt.RibbonSampleHash || observer.copies != 1 || len(observer.scenes) != 1 || !ob.ImageReadback.Source.Valid() {
		t.Fatal("R41单copy冻结正文与同token receipt不闭")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R41完成图像不是同附件原字节")
		}
	}
	if images != 1 {
		t.Fatal("R41实际图像结果不是唯一")
	}
	type checkedControl struct {
		ID                              string
		XY                              [2]int
		Want                            [4]byte
		Tolerance, Pixels, FailedPixels int
		Passed                          bool
	}
	var controls []checkedControl
	checked, passed := 0, true
	for _, gold := range oracle.Controls {
		c := checkedControl{ID: gold.ID, XY: gold.ControlPixel, Want: gold.RGBA, Passed: true}
		for _, pixel := range gold.PatchPixels {
			x, y := pixel[0], pixel[1]
			at := (y*512 + x) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			c.Pixels++
			checked++
			if got != gold.RGBA {
				c.FailedPixels++
				c.Passed = false
			}
		}
		passed = passed && c.Passed
		controls = append(controls, c)
	}
	if checked != 405 || !reflect.DeepEqual(oracle.Expected.QueuePrefix, []string{"HG", "HL", "MG", "RMG", "ML", "RML", "N"}) {
		t.Fatal("R41确定点分母/前缀错误")
	}
	pngFile, err := os.OpenFile(filepath.Join(output, "pre2-visibility.png"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	encode := png.Encode(pngFile, &image.RGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := pngFile.Close()
	if encode != nil || closeErr != nil {
		t.Fatal(encode, closeErr)
	}
	report := struct {
		SchemaVersion, Width, Height, SceneCount, ImageCopyCount, CheckedPixels, SpecialNoRGBAPatches int
		Version, OraclePath                                                                           string
		Passed, ActualGPUExecuted, NativePixelGold                                                    bool
		Observation                                                                                   r41GPUObservation
		Receipt                                                                                       *v3.Receipt
		Controls                                                                                      []checkedControl
	}{1, 512, 512, len(observer.scenes), observer.copies, checked, 0, "0.17.20", oraclePath, passed, true, false, ob, capture.Receipt, controls}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(output, "pre2-visibility-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(reportBytes)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；真实KP2V两入口/五view，单scene/copy，405控点，通过=%t", passed)
	if !passed {
		t.Fatal("R41真实可见性图像与事前独立405点不同", controls)
	}
}
