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

type r42GPUObservation struct {
	Target, Color, Depth rendering.SceneResourceRef
	Description          rendering.SceneTargetDesc
	ImageReadback        rendering.SceneImageReadback
	Packet               v3.R42VisibilityPacketFact
}
type r42GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	runtime      *v3.R42VisibilityRuntime
	oracle       *v3.R42VisibilityGPUOracle
	observations map[rendering.SceneFrameIdentity]r42GPUObservation
	scenes       map[uint64]bool
	copies       int
}

func (o *r42GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			o.t.Fatal("R42实际pass/目标错误")
		}
		desc, e := o.owner.TargetDescription(p.PresentTarget)
		if e != nil {
			o.t.Fatal(e)
		}
		if !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].Clear != ([4]float32{0, 0, 0, 1}) || desc.Colors[0].LoadOp != gpu_types.AttachmentLoadOpClear {
			o.t.Fatal("R42实际有限黑背景/UNORM/深度附件错误", desc)
		}
		color, e := o.owner.TargetColor(p.PresentTarget, 0)
		if e != nil {
			o.t.Fatal(e)
		}
		depth, e := o.owner.TargetDepth(p.PresentTarget)
		if e != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R42实际附件不完整", e)
		}
		fact, e := v3.R42TestInspectPacket(o.h.renderer, p, o.runtime)
		if e != nil {
			o.t.Fatal("R42实际token/geometry/run冻结失败", e)
		}
		v3.R42TestCheckGPUOracle(o.t, *o.oracle, fact, o.runtime)
		ob := r42GPUObservation{Target: p.PresentTarget, Color: color, Depth: depth, Description: desc, Packet: fact}
		if len(p.ImageReadbacks) > 1 {
			o.t.Fatal("R42多image copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R42copy不是实际同颜色附件")
			}
		}
		o.copies += len(p.ImageReadbacks)
		o.scenes[p.Identity.Scene] = true
		o.observations[p.Identity] = ob
	}
	return packets, nil
}

// 仅FX共同头重封；三次真实pose在capture前已发布，有界等待不得再出生。
func r42GPUCapture(t *testing.T, h *gpuHarness, rt *v3.R42VisibilityRuntime) v3.CaptureResult {
	t.Helper()
	const id = "R42唯一发射可见性读回"
	status := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: status.DocID, ID: id, Revision: status.AppliedRevision, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R42TestInput(t, rt, h.renderer)); err != nil {
			t.Fatal("R42重封实际FX失败", err)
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
			t.Fatal("R42唯一capture失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			r := c.Receipt
			if r == nil || r.Identity.DocID != status.DocID || r.Identity.Revision != status.AppliedRevision || r.Identity.CameraRevision != status.View.Revision || r.Identity.EnvironmentRevision != status.EnvironmentRevision || r.Identity.SimulationRevision != status.DesiredSimulationRevision || r.Submission == 0 || r.DeviceEpoch == 0 || r.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || r.FlightSlot >= r.FlightCount || c.Width != 512 || c.Height != 512 || len(c.RGBA) != 512*512*4 {
				t.Fatal("R42实际fence/present/flight身份不符", r)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R42唯一capture等待超界")
	return v3.CaptureResult{}
}

func TestR42GameRIBBVisibilityGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R42_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.21"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R42缺本版bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R42输出越界")
	}
	if info, e := os.Stat(output); e != nil || !info.IsDir() {
		t.Fatal("R42输出须根预建", e)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R42_GPU_ORACLE_PATH")
	wantOracle, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r42-game-ribb-visibility-20261029", "a", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), wantOracle) {
		t.Fatal("R42缺A固定独立oracle绝对路径")
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle v3.R42VisibilityGPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || len(oracle.Sources) != 2 || len(oracle.Objects) != 3 || len(oracle.Controls) != 3 {
		t.Fatal("R42独立raw/view/控块形状错误", err)
	}
	if len(oracle.Textures) != 1 || oracle.Textures[0].Path != "R42\\white.tga" || oracle.Textures[0].Width != 1 || oracle.Textures[0].Height != 1 || oracle.Textures[0].NativeSamplerFlags != 2 || oracle.Textures[0].Pixels != ([4]byte{255, 255, 255, 255}) {
		t.Fatal("R42独立真实纹理目录不同")
	}
	if oracle.View.Eye != ([3]float32{0, 0, 1000}) || oracle.View.Target != ([3]float32{0, 0, 256}) || oracle.View.Direction != ([3]float32{0, 0, -1}) || oracle.View.Clear != ([4]float32{0, 0, 0, 1}) || oracle.View.View != ([16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}) || oracle.View.Projection != ([16]float32{0: 1.0 / 128, 5: -1.0 / 128, 10: -1.0 / 2000, 15: 1}) {
		t.Fatal("R42独立非edge-on相机与审定输入不同")
	}
	view := v3.ViewState{Revision: 1, Width: 512, Height: 512, Clear: oracle.View.Clear, View: oracle.View.View, Projection: oracle.View.Projection, NativeCamera: mdx.ClassicCamera{Present: true, Eye: oracle.View.Eye, Target: oracle.View.Target, Direction: oracle.View.Direction}}
	input := gpuScene()
	input.DocID = "R42-RIBB-Visibility"
	input.ModelState.DocID = input.DocID
	input.Models = nil
	input.Objects = nil
	// 地表仍是合法256平方atlas/四列及四chunk，只把完整正文事前置黑。
	for i := 0; i < len(input.Textures[0].Levels[0].Pixels); i += 4 {
		copy(input.Textures[0].Levels[0].Pixels[i:], []byte{0, 0, 0, 255})
	}
	input.Textures = append(input.Textures[:1:1], v3.R42TestTexture())
	ids := []string{"HG", "HL", "N"}
	raws := []string{"H", "H", "N"}
	domains := []mdx.RIBBVisibilityDomain{1, 0, 1}
	for i, o := range oracle.Objects {
		world := gpuIdentity()
		world[12], world[13], world[14] = 64, 256, []float32{-80, 0, 80}[i]
		if o.ID != ids[i] || o.Raw != raws[i] || o.Slot != uint32(i+1) || o.ModelInstanceID != uint64(101+i) || o.Generation != 1 || o.NodeDomain != mdx.ClassicNodeLegacy || o.RibbonVisibilityDomain != domains[i] || o.World != world || len(o.Poses) != 3 {
			t.Fatal("R42三view/真实XZY目录不同", o.ID)
		}
		source, ok := oracle.Sources[o.Raw]
		if !ok || source.Bytes != len(source.SourceBase64) || source.Format != mdx.ClassicBinaryMDX || source.HasGeometry || source.HasPRE2 {
			t.Fatal("R42两个纯Ribbon raw资格不同")
		}
		key := byte(40)
		if o.Raw == "N" {
			key = 41
		}
		a := v3.R42TestCompileAsset(t, source, o.RibbonVisibilityDomain, key, false)
		if a.Definition != nil || a.PRE2 != nil || a.NodeDomain != mdx.ClassicNodeLegacy || a.VisibilityDomain != mdx.PRE2VisibilityLegacy {
			t.Fatal("R42正交Node0/RV域被偷换")
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: o.Slot, Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: o.World, Appearance: gpuAppearance()})
	}
	centers := [][2]int{{160, 96}, {160, 256}, {160, 416}}
	for i, c := range oracle.Controls {
		want := [4]byte{255, 255, 255, 255}
		if i == 1 {
			want = [4]byte{0, 0, 0, 255}
		}
		if c.ID != ids[i] || c.ControlPixel != centers[i] || c.ExpectedRGBA != want || c.Tolerance != 0 || len(c.PatchPixels) != 81 {
			t.Fatal("R42事前243点控块不同", c.ID)
		}
		for j, xy := range c.PatchPixels {
			if xy != ([2]int{c.ControlPixel[0] - 4 + j%9, c.ControlPixel[1] - 4 + j/9}) {
				t.Fatal("R42完整控点目录不同", j)
			}
		}
	}
	h := startGPUScene(t, input)
	v3.R42TestObserve(h.renderer)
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
		t.Fatal("R42drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R42实际交换链不符")
	}
	rt := v3.R42TestNewRuntime(t, input.DocID, input.Models, oracle.Objects)
	if oracle.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 1}) {
		t.Fatal("R42冻结Time不同")
	}
	for pose := 0; pose < 3; pose++ {
		for i, o := range oracle.Objects {
			s := o.Poses[pose]
			world := o.World
			world[12] = []float32{0, 32, 64}[pose]
			if s.TickMS != []uint32{0, 250, 500}[pose] || s.IncrementMS != []int32{0, 250, 250}[pose] || s.World != world {
				t.Fatal("R42事前三pose时钟/World不同", o.ID, pose)
			}
			rt.Worlds[uint64(101+i)] = s.World
		}
		step := oracle.Objects[0].Poses[pose]
		v3.R42TestPublish(t, rt, h.renderer, oracle.Time, step.IncrementMS, step.TickMS, pose == 0)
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
	observer := &r42GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, oracle: &oracle, observations: map[rendering.SceneFrameIdentity]r42GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r42GPUCapture(t, h, rt)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.Packet.Identity != capture.Receipt.Identity || ob.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || ob.Packet.PRE2SampleHash != capture.Receipt.PRE2SampleHash || ob.Packet.RibbonSampleHash != capture.Receipt.RibbonSampleHash || observer.copies != 1 || len(observer.scenes) != 1 || !ob.ImageReadback.Source.Valid() {
		t.Fatal("R42冻结正文/同附件copy/receipt身份不闭")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if result.Image.Valid() {
			images++
			if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
				t.Fatal("R42完成图像不是同附件原字节")
			}
		}
	}
	if images != 1 {
		t.Fatal("R42实际图像结果不是唯一")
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
		c := checkedControl{ID: gold.ID, XY: gold.ControlPixel, Want: gold.ExpectedRGBA, Passed: true}
		for _, xy := range gold.PatchPixels {
			at := (xy[1]*512 + xy[0]) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			checked++
			c.Pixels++
			if got != gold.ExpectedRGBA {
				c.FailedPixels++
				c.Passed = false
			}
		}
		passed = passed && c.Passed
		controls = append(controls, c)
	}
	if checked != 243 || !reflect.DeepEqual(oracle.Expected.QueuePrefix, []string{"HG", "HL", "N"}) {
		t.Fatal("R42确定点分母/前缀不同")
	}
	pngFile, err := os.OpenFile(filepath.Join(output, "ribb-visibility.png"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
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
		Observation                                                                                   r42GPUObservation
		Receipt                                                                                       *v3.Receipt
		Controls                                                                                      []checkedControl
	}{1, 512, 512, len(observer.scenes), observer.copies, checked, 0, "0.17.21", oraclePath, passed, true, false, ob, capture.Receipt, controls}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(output, "ribb-visibility-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(reportBytes)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；真实KRVS三pose/三view，单scene/copy，243控点，通过=%t", passed)
	if !passed {
		t.Fatal("R42实际有限strip与事前独立243点不同", controls)
	}
}
