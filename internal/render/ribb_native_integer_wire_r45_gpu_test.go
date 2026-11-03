package render_test

import (
	"bytes"
	"encoding/binary"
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

type r45GPUObservation struct {
	Target, Color, Depth rendering.SceneResourceRef
	Description          rendering.SceneTargetDesc
	ImageReadback        rendering.SceneImageReadback
	Packet               v3.R44TextureSlotPacketFact
	TextureSampler       rendering.TextureSamplerOptions
	TextureCreation      v3.R45TextureCreation
}

type r45GPUObserver struct {
	*r3GPUObserver
	t               *testing.T
	owner           *rendering.SceneResourceOwner
	runtime         *v3.R42VisibilityRuntime
	oracle          v3.R45NativeGPUFixture
	textureCreation v3.R45TextureCreation
	observations    map[rendering.SceneFrameIdentity]r45GPUObservation
	scenes          map[uint64]bool
	copies          int
}

// 只旁录真实提交包，顶点与材质同事前夹具比较。
func (o *r45GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			o.t.Fatal("R45实际pass/目标不同")
		}
		desc, err := o.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			o.t.Fatal(err)
		}
		if !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].Clear != ([4]float32{0, 0, 0, 1}) || desc.Colors[0].LoadOp != gpu_types.AttachmentLoadOpClear {
			o.t.Fatal("R45实际颜色/深度附件不同", desc)
		}
		color, err := o.owner.TargetColor(p.PresentTarget, 0)
		if err != nil {
			o.t.Fatal(err)
		}
		depth, err := o.owner.TargetDepth(p.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R45实际附件不完整", err)
		}
		fact, err := v3.R44TestInspectPacket(o.h.renderer, p, o.runtime)
		if err != nil {
			o.t.Fatal("R45实际token/几何/材质旁录失败", err)
		}
		v3.R45TestCheckPacket(o.t, o.oracle, fact, o.runtime)
		if fact.TextureImage != o.textureCreation.Ref {
			o.t.Fatal("R45实际packet图集不同于FW创建返回的ref")
		}
		for _, draw := range fact.Draws {
			if draw.Image != o.textureCreation.Ref {
				o.t.Fatal("R45实际draw未绑定FW创建的图集", draw.ID)
			}
		}
		ob := r45GPUObservation{Target: p.PresentTarget, Color: color, Depth: depth, Description: desc, Packet: fact, TextureSampler: o.textureCreation.Sampler, TextureCreation: o.textureCreation}
		if len(p.ImageReadbacks) > 1 {
			o.t.Fatal("R45出现多个image copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R45读回不是实际同颜色附件")
			}
		}
		o.copies += len(p.ImageReadbacks)
		o.scenes[p.Identity.Scene] = true
		o.observations[p.Identity] = ob
	}
	return packets, nil
}

func TestR45GameRIBBNativeIntegerWireGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	oraclePath := os.Getenv("TERRAIN_V3_R45_GPU_ORACLE_PATH")
	wantOracle, err := filepath.Abs(filepath.Join("..", "war3", "mdx", "testdata", "r45_krtx_native8_reference.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), wantOracle) {
		t.Fatal("R45缺已审持久独立夹具绝对路径", err)
	}
	output := os.Getenv("TERRAIN_V3_R45_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.24", "verification"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R45缺本版verification绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R45输出越界")
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R45输出目录须由根预建", err)
	}
	f := v3.R45TestReadFixture(t, oraclePath)
	g := f.GPU
	if g.Width != 512 || g.Height != 512 || g.SceneCount != 1 || g.ImageCopyCount != 1 || g.RawCount != 2 || g.PrototypeCount != 2 || len(g.Objects) != 2 || len(g.Controls) != 2 || g.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 1}) {
		t.Fatal("R45事前双源/单scene/copy合同不同")
	}
	if g.Atlas.Path != "R44\\atlas.tga" || g.Atlas.Width != 4 || g.Atlas.Height != 4 || len(g.Atlas.RGBA64) != 64 {
		t.Fatal("R45事前图集尺寸或来源不同")
	}
	for row, want := range [][4]byte{{255, 0, 0, 255}, {0, 0, 255, 255}, {0, 0, 255, 255}, {255, 0, 0, 255}} {
		for col := 0; col < 4; col++ {
			at := (row*4 + col) * 4
			if !bytes.Equal(g.Atlas.RGBA64[at:at+4], want[:]) {
				t.Fatal("R45事前红蓝蓝红atlas不同", row, col)
			}
		}
	}
	if g.View.Eye != ([3]float32{0, 0, 1000}) || g.View.Target != ([3]float32{0, 0, 256}) || g.View.Direction != ([3]float32{0, 0, -1}) || g.View.Clear != ([4]float32{0, 0, 0, 1}) || g.View.View != ([16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}) || g.View.Projection != ([16]float32{0: 1.0 / 128, 5: -1.0 / 128, 10: -1.0 / 2000, 15: 1}) {
		t.Fatal("R45事前相机不同")
	}
	cases := []v3.R45NativeCase{v3.R45TestCase(t, f, "gpu_mode2"), v3.R45TestCase(t, f, "gpu_mode3")}
	for i, c := range cases {
		if c.SourceBytes != 1080 || c.Structure.HasGeometry || c.Structure.HasPRE2 || binary.LittleEndian.Uint32(c.SourceBase64[1036:1040]) != uint32(2+i) {
			t.Fatal("R45 native8真实raw形状不同", c.ID)
		}
	}
	if !bytes.Equal(cases[0].SourceBase64[:1036], cases[1].SourceBase64[:1036]) || !bytes.Equal(cases[0].SourceBase64[1040:], cases[1].SourceBase64[1040:]) {
		t.Fatal("R45双raw除mode外并非同一母本")
	}
	input := gpuScene()
	input.DocID = "R45-RIBB-NATIVE8"
	input.ModelState.DocID = input.DocID
	input.Models, input.Objects = nil, nil
	for i := 0; i < len(input.Textures[0].Levels[0].Pixels); i += 4 {
		copy(input.Textures[0].Levels[0].Pixels[i:], []byte{0, 0, 0, 255})
	}
	input.Textures = append(input.Textures[:1:1], v3.R44TestTexture(g.Atlas.RGBA64))
	for i, o := range g.Objects {
		world := gpuIdentity()
		world[12], world[13], world[14] = 64, 256, []float32{-80, 48}[i]
		if o.ID != []string{"G", "L"}[i] || o.Raw != cases[i].ID || o.Slot != uint32(i+1) || o.ModelInstanceID != uint64(101+i) || o.Generation != 1 || o.NodeDomain != 0 || o.VisibilityDomain != 0 || o.RibbonVisibilityDomain != 1 || o.RibbonScalarDomain != 1 || o.RibbonTextureSlotDomain != 1 || o.World != world || len(o.Poses) != 3 {
			t.Fatal("R45事前对象、物理源或五域不同", o.ID)
		}
		a := v3.R45TestCompileAsset(t, cases[i], byte(40+i), false)
		if a.Definition != nil || a.PRE2 != nil || a.Key != (v3.AssetKey{byte(40 + i)}) || a.RuntimeSourceKey != (v3.LogicalSourceKey{byte(40 + i), 2}) {
			t.Fatal("R45双raw未形成独立纯RIBB源", o.ID)
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: o.Slot, Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: o.World, Appearance: gpuAppearance()})
	}
	if input.Models[0].RuntimeSourceKey == input.Models[1].RuntimeSourceKey || input.Models[0].Ribbon.Info().Key == input.Models[1].Ribbon.Info().Key {
		t.Fatal("R45两个真实输入未建立两个物理定义/原型身份")
	}
	for i, c := range g.Controls {
		if c.ID != []string{"G_slot1_blue", "L_slot1_blue"}[i] || c.Center != [][2]int{{160, 96}, {160, 352}}[i] || c.Radius != 4 || c.RGBA != ([4]byte{0, 0, 255, 255}) || c.Tolerance != 0 {
			t.Fatal("R45事前蓝色控块不同", c.ID)
		}
	}
	planSampler := v3.R44TestTextureSampler(t, input.Textures[len(input.Textures)-1])
	if planSampler.MinFilter != gpu_types.FilterLinear || planSampler.MagFilter != gpu_types.FilterLinear || planSampler.RepeatU || planSampler.RepeatV || planSampler.MipmapLinear {
		t.Fatal("R45单mip采样计划不同", planSampler)
	}
	var textureObserver *v3.R45TextureObserver
	h := startGPUScene(t, input, func(r *v3.Renderer) {
		textureObserver = v3.R45TestObserveTexture(r)
	})
	textureCreation := textureObserver.AtlasRequest(t)
	if textureCreation.Sampler != planSampler || textureCreation.Sampler.MinFilter != gpu_types.FilterLinear || textureCreation.Sampler.MagFilter != gpu_types.FilterLinear || textureCreation.Sampler.RepeatU || textureCreation.Sampler.RepeatV || textureCreation.Sampler.MipmapLinear || len(textureCreation.Levels) != 1 || textureCreation.Levels[0].Width != uint32(g.Atlas.Width) || textureCreation.Levels[0].Height != uint32(g.Atlas.Height) || !bytes.Equal(textureCreation.Levels[0].Pixels, g.Atlas.RGBA64) {
		t.Fatal("R45实际FW单mip图集创建请求与事前输入不同", textureCreation)
	}
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R45TestView(g)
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
		t.Fatal("R45 drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R45实际交换链不同")
	}
	rt := v3.R44TestNewRuntime(t, input.DocID, input.Models, v3.R45TestRuntimeObjects(g.Objects))
	if rt.PrototypeCount != 2 {
		t.Fatal("R45两个runtime源未建立两个Ribbon原型")
	}
	for pose := 0; pose < 3; pose++ {
		for i, o := range g.Objects {
			step := o.Poses[pose]
			world := o.World
			world[12] = []float32{0, 32, 64}[pose]
			worldWar3 := gpuIdentity()
			worldWar3[12], worldWar3[13], worldWar3[14] = world[12], world[14], world[13]
			if step.TickMS != []uint32{0, 250, 500}[pose] || step.IncrementMS != []int32{0, 250, 250}[pose] || step.FrameMS != 1 || step.World != world || step.WorldWar3 != worldWar3 {
				t.Fatal("R45事前三pose时间/World不同", o.ID, pose)
			}
			rt.Worlds[uint64(101+i)] = step.World
		}
		step := g.Objects[0].Poses[pose]
		v3.R44TestPublish(t, rt, h.renderer, g.Time, step.IncrementMS, step.TickMS, pose == 0)
		actual := v3.R44TestInput(t, rt, h.renderer)
		v3.R45TestSnapshot(t, actual.Ribbon, rt, g.Objects, pose)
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
	observer := &r45GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, oracle: g, textureCreation: textureCreation, observations: map[rendering.SceneFrameIdentity]r45GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r44GPUCapture(t, h, rt)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.Packet.Identity != capture.Receipt.Identity || ob.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || ob.Packet.PRE2SampleHash != capture.Receipt.PRE2SampleHash || ob.Packet.RibbonSampleHash != capture.Receipt.RibbonSampleHash || observer.copies != g.ImageCopyCount || len(observer.scenes) != g.SceneCount || !ob.ImageReadback.Source.Valid() {
		t.Fatal("R45真实packet/同附件copy/receipt身份不闭")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if result.Image.Valid() {
			images++
			if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
				t.Fatal("R45完成图像不是同附件原字节")
			}
		}
	}
	if images != 1 {
		t.Fatal("R45实际图像结果不是唯一")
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
	for _, gold := range g.Controls {
		c := checkedControl{ID: gold.ID, XY: gold.Center, Want: gold.RGBA, Tolerance: gold.Tolerance, Passed: true}
		for y := gold.Center[1] - gold.Radius; y <= gold.Center[1]+gold.Radius; y++ {
			for x := gold.Center[0] - gold.Radius; x <= gold.Center[0]+gold.Radius; x++ {
				at := (y*512 + x) * 4
				failed := false
				for channel := 0; channel < 4; channel++ {
					diff := int(capture.RGBA[at+channel]) - int(gold.RGBA[channel])
					if diff < 0 {
						diff = -diff
					}
					if diff > gold.Tolerance {
						failed = true
					}
				}
				checked++
				c.Pixels++
				if failed {
					c.FailedPixels++
					c.Passed = false
				}
			}
		}
		passed = passed && c.Passed
		controls = append(controls, c)
	}
	if checked != g.Expected.CheckedPixels || checked != 162 {
		t.Fatal("R45控点分母不同", checked)
	}
	pngFile, err := os.OpenFile(filepath.Join(output, "ribb-native-integer-wire.png"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(pngFile, &image.RGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := pngFile.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal(encodeErr, closeErr)
	}
	report := struct {
		SchemaVersion, Width, Height, SceneCount, ImageCopyCount, CheckedPixels, SpecialNoRGBAPatches int
		Version, OraclePath                                                                           string
		Passed, ActualGPUExecuted, NativePixelGold                                                    bool
		TextureCreationRequestObserved, DriverSamplerStateReadback                                    bool
		Observation                                                                                   r45GPUObservation
		Receipt                                                                                       *v3.Receipt
		Controls                                                                                      []checkedControl
	}{1, 512, 512, len(observer.scenes), observer.copies, checked, 0, "0.17.24", oraclePath, passed, true, false, true, false, ob, capture.Receipt, controls}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	receiptFile, err := os.OpenFile(filepath.Join(output, "ribb-native-integer-wire-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := receiptFile.Write(reportBytes)
	closeErr = receiptFile.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；原生mode2/3双源三pose，单scene/copy，162控点，通过=%t", passed)
	if !passed {
		t.Fatal("R45实际图像与事前蓝色控点不同", controls)
	}
}
