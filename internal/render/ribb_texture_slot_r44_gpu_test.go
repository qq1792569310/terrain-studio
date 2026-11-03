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

type r44GPUObservation struct {
	Target, Color, Depth rendering.SceneResourceRef
	Description          rendering.SceneTargetDesc
	ImageReadback        rendering.SceneImageReadback
	Packet               v3.R44TextureSlotPacketFact
	TextureSampler       rendering.TextureSamplerOptions
}
type r44GPUObserver struct {
	*r3GPUObserver
	t              *testing.T
	owner          *rendering.SceneResourceOwner
	runtime        *v3.R42VisibilityRuntime
	oracle         *v3.R44TextureSlotGPUOracle
	observations   map[rendering.SceneFrameIdentity]r44GPUObservation
	scenes         map[uint64]bool
	copies         int
	textureSampler rendering.TextureSamplerOptions
}

func (o *r44GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			o.t.Fatal("R44实际pass/目标错误")
		}
		desc, e := o.owner.TargetDescription(p.PresentTarget)
		if e != nil {
			o.t.Fatal(e)
		}
		if !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].Clear != ([4]float32{0, 0, 0, 1}) || desc.Colors[0].LoadOp != gpu_types.AttachmentLoadOpClear {
			o.t.Fatal("R44实际有限黑背景/UNORM/深度附件错误", desc)
		}
		color, e := o.owner.TargetColor(p.PresentTarget, 0)
		if e != nil {
			o.t.Fatal(e)
		}
		depth, e := o.owner.TargetDepth(p.PresentTarget)
		if e != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R44实际附件不完整", e)
		}
		fact, e := v3.R44TestInspectPacket(o.h.renderer, p, o.runtime)
		if e != nil {
			o.t.Fatal("R44实际token/geometry/run冻结失败", e)
		}
		v3.R44TestCheckGPUOracle(o.t, *o.oracle, fact, o.runtime)
		ob := r44GPUObservation{Target: p.PresentTarget, Color: color, Depth: depth, Description: desc, Packet: fact, TextureSampler: o.textureSampler}
		if len(p.ImageReadbacks) > 1 {
			o.t.Fatal("R44多image copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R44copy不是实际同颜色附件")
			}
		}
		o.copies += len(p.ImageReadbacks)
		o.scenes[p.Identity.Scene] = true
		o.observations[p.Identity] = ob
	}
	return packets, nil
}

// 仅FX共同头重封；三次真实pose在capture前已发布，有界等待不得再出生。
func r44GPUCapture(t *testing.T, h *gpuHarness, rt *v3.R42VisibilityRuntime) v3.CaptureResult {
	t.Helper()
	const id = "R44唯一图集槽读回"
	status := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: status.DocID, ID: id, Revision: status.AppliedRevision, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R44TestInput(t, rt, h.renderer)); err != nil {
			t.Fatal("R44重封实际FX失败", err)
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
			t.Fatal("R44唯一capture失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			r := c.Receipt
			if r == nil || r.Identity.DocID != status.DocID || r.Identity.Revision != status.AppliedRevision || r.Identity.CameraRevision != status.View.Revision || r.Identity.EnvironmentRevision != status.EnvironmentRevision || r.Identity.SimulationRevision != status.DesiredSimulationRevision || r.Submission == 0 || r.DeviceEpoch == 0 || r.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || r.FlightSlot >= r.FlightCount || c.Width != 512 || c.Height != 512 || len(c.RGBA) != 512*512*4 {
				t.Fatal("R44实际fence/present/flight身份不符", r)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R44唯一capture等待超界")
	return v3.CaptureResult{}
}

func TestR44GameRIBBTextureSlotGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R44_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.23"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R44缺本版bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R44输出越界")
	}
	if info, e := os.Stat(output); e != nil || !info.IsDir() {
		t.Fatal("R44输出须根预建", e)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R44_GPU_ORACLE_PATH")
	wantOracle, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r44-game-ribb-krtx-20261029", "a", "gpu-expected-r1.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), wantOracle) {
		t.Fatal("R44缺A固定独立oracle绝对路径")
	}
	oracleInfo, err := os.Stat(oraclePath)
	if err != nil || oracleInfo.Size() != 409697 || oracleInfo.ModTime().UnixNano() != 1793281664074405300 {
		t.Fatal("R44独立GPU-r1元信息不同", err)
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle v3.R44TextureSlotGPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r44-game-ribb-texture-slot-gpu-independent-r0" || len(oracle.Sources) != 1 || len(oracle.Objects) != 2 || len(oracle.Controls) != 2 {
		t.Fatal("R44独立raw/view/控块形状错误", err)
	}
	if oracle.Atlas.Path != "R44\\atlas.tga" || oracle.Atlas.Width != 4 || oracle.Atlas.Height != 4 || len(oracle.Atlas.RGBA64) != 64 {
		t.Fatal("R44独立实际4乘4atlas目录不同")
	}
	for row, want := range [][4]byte{{255, 0, 0, 255}, {0, 0, 255, 255}, {0, 0, 255, 255}, {255, 0, 0, 255}} {
		for col := 0; col < 4; col++ {
			at := (row*4 + col) * 4
			if !bytes.Equal(oracle.Atlas.RGBA64[at:at+4], want[:]) {
				t.Fatal("R44独立atlas不等事前红蓝蓝红输入", row, col)
			}
		}
	}
	if oracle.View.Eye != ([3]float32{0, 0, 1000}) || oracle.View.Target != ([3]float32{0, 0, 256}) || oracle.View.Direction != ([3]float32{0, 0, -1}) || oracle.View.Clear != ([4]float32{0, 0, 0, 1}) || oracle.View.View != ([16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}) || oracle.View.Projection != ([16]float32{0: 1.0 / 128, 5: -1.0 / 128, 10: -1.0 / 2000, 15: 1}) {
		t.Fatal("R44独立非edge-on相机与审定输入不同")
	}
	view := v3.ViewState{Revision: 1, Width: 512, Height: 512, Clear: oracle.View.Clear, View: oracle.View.View, Projection: oracle.View.Projection, NativeCamera: mdx.ClassicCamera{Present: true, Eye: oracle.View.Eye, Target: oracle.View.Target, Direction: oracle.View.Direction}}
	input := gpuScene()
	input.DocID = "R44-RIBB-KRTX"
	input.ModelState.DocID = input.DocID
	input.Models = nil
	input.Objects = nil
	// 地表仍是合法256平方atlas/四列及四chunk，只把完整正文事前置黑。
	for i := 0; i < len(input.Textures[0].Levels[0].Pixels); i += 4 {
		copy(input.Textures[0].Levels[0].Pixels[i:], []byte{0, 0, 0, 255})
	}
	input.Textures = append(input.Textures[:1:1], v3.R44TestTexture(oracle.Atlas.RGBA64))
	ids := []string{"G", "L"}
	for i, o := range oracle.Objects {
		world := gpuIdentity()
		world[12], world[13], world[14] = 64, 256, []float32{-80, 48}[i]
		if o.ID != ids[i] || o.Raw != "H" || o.Slot != uint32(i+1) || o.ModelInstanceID != uint64(101+i) || o.Generation != 1 || o.NodeDomain != 0 || o.VisibilityDomain != 0 || o.RibbonVisibilityDomain != 1 || o.RibbonScalarDomain != mdx.RIBBScalarGame || o.RibbonTextureSlotDomain != mdx.RIBBTextureSlotDomain(1-i) || o.World != world || len(o.Poses) != 3 {
			t.Fatal("R44同raw仅RT轴的实际目录不同", o.ID)
		}
		source := oracle.Sources[o.Raw]
		if source.Bytes != len(source.SourceBase64) || source.Format != mdx.ClassicBinaryMDX || source.HasGeometry || source.HasPRE2 {
			t.Fatal("R44唯一纯Ribbon源资格不同")
		}
		a := v3.R44TestCompileAsset(t, source, o.RibbonTextureSlotDomain, 40, false)
		if a.Definition != nil || a.PRE2 != nil || a.NodeDomain != 0 || a.VisibilityDomain != 0 || a.RibbonVisibilityDomain != 1 {
			t.Fatal("R44固定Node0/PV0/RV1被偷换")
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: o.Slot, Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: o.World, Appearance: gpuAppearance()})
	}
	centers := [][2]int{{160, 96}, {160, 352}}
	controlIDs := []string{"G_slot1_blue", "L_slot0_red"}
	colors := [][4]byte{{0, 0, 255, 255}, {255, 0, 0, 255}}
	for i, c := range oracle.Controls {
		if c.ID != controlIDs[i] || c.ControlPixel != centers[i] || c.ExpectedRGBA != colors[i] || c.Tolerance != 0 || len(c.PatchPixels) != 81 {
			t.Fatal("R44事前162点/两patch纯色容差不同", c.ID)
		}
		for j, xy := range c.PatchPixels {
			if xy != ([2]int{c.ControlPixel[0] - 4 + j%9, c.ControlPixel[1] - 4 + j/9}) {
				t.Fatal("R44完整控点目录不同", j)
			}
		}
	}
	sampler := v3.R44TestTextureSampler(t, input.Textures[len(input.Textures)-1])
	if sampler.MinFilter != gpu_types.FilterLinear || sampler.MagFilter != gpu_types.FilterLinear || sampler.RepeatU || sampler.RepeatV || sampler.MipmapLinear {
		t.Fatal("R44实际单mip采样计划不同", sampler)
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
		t.Fatal("R44drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R44实际交换链不符")
	}
	rt := v3.R44TestNewRuntime(t, input.DocID, input.Models, oracle.Objects)
	if oracle.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 1}) {
		t.Fatal("R44冻结Time不同")
	}
	for pose := 0; pose < 3; pose++ {
		for i, o := range oracle.Objects {
			s := o.Poses[pose]
			world := o.World
			world[12] = []float32{0, 32, 64}[pose]
			if s.TickMS != []uint32{0, 250, 500}[pose] || s.IncrementMS != []int32{0, 250, 250}[pose] || s.World != world {
				t.Fatal("R44事前三pose时钟/World不同", o.ID, pose)
			}
			rt.Worlds[uint64(101+i)] = s.World
		}
		step := oracle.Objects[0].Poses[pose]
		v3.R44TestPublish(t, rt, h.renderer, oracle.Time, step.IncrementMS, step.TickMS, pose == 0)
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
	observer := &r44GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, oracle: &oracle, textureSampler: sampler, observations: map[rendering.SceneFrameIdentity]r44GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r44GPUCapture(t, h, rt)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.Packet.Identity != capture.Receipt.Identity || ob.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || ob.Packet.PRE2SampleHash != capture.Receipt.PRE2SampleHash || ob.Packet.RibbonSampleHash != capture.Receipt.RibbonSampleHash || observer.copies != 1 || len(observer.scenes) != 1 || !ob.ImageReadback.Source.Valid() {
		t.Fatal("R44冻结正文/同附件copy/receipt身份不闭")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if result.Image.Valid() {
			images++
			if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
				t.Fatal("R44完成图像不是同附件原字节")
			}
		}
	}
	if images != 1 {
		t.Fatal("R44实际图像结果不是唯一")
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
		c := checkedControl{ID: gold.ID, XY: gold.ControlPixel, Want: gold.ExpectedRGBA, Tolerance: gold.Tolerance, Passed: true}
		for _, xy := range gold.PatchPixels {
			at := (xy[1]*512 + xy[0]) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			checked++
			c.Pixels++
			pixelFailed := false
			for channel := range got {
				diff := int(got[channel]) - int(gold.ExpectedRGBA[channel])
				if diff < 0 {
					diff = -diff
				}
				if diff > gold.Tolerance {
					pixelFailed = true
				}
			}
			if pixelFailed {
				c.FailedPixels++
				c.Passed = false
			}
		}
		passed = passed && c.Passed
		controls = append(controls, c)
	}
	if checked != 162 || !reflect.DeepEqual(oracle.Expected.QueuePrefix, []string{"G", "L"}) {
		t.Fatal("R44确定点分母/前缀不同")
	}
	pngFile, err := os.OpenFile(filepath.Join(output, "ribb-texture-slot.png"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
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
		Observation                                                                                   r44GPUObservation
		Receipt                                                                                       *v3.Receipt
		Controls                                                                                      []checkedControl
	}{1, 512, 512, len(observer.scenes), observer.copies, checked, 0, "0.17.23", oraclePath, passed, true, false, ob, capture.Receipt, controls}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(output, "ribb-texture-slot-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(reportBytes)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；真实KRTX DWORD/UV三pose/双view，单scene/copy，162控点，通过=%t", passed)
	if !passed {
		t.Fatal("R44实际有限strip与事前独立162点不同", controls)
	}
}
