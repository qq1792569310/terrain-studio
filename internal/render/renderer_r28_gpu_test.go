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
)

type r28DepthObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	DepthSupport                        rendering.SceneFormatSupport
	Capabilities                        rendering.SceneDeviceCapabilities
	FrozenIdentity                      v3.FrameIdentity
	Stats                               v3.ModelFrameStats
	ImageReadback                       rendering.SceneImageReadback
	RunCount, GroundRuns, ModelRuns     int
}

type r28DepthObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	observations map[rendering.SceneFrameIdentity]r28DepthObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (s *r28DepthObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			s.t.Fatal("R28实际pass与呈现目标未绑定同一target", p.Identity)
		}
		target := p.Passes[0].Target
		desc, err := s.owner.TargetDescription(target)
		if err != nil {
			s.t.Fatal("R28实际target描述不可读", err)
		}
		support := s.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != p.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm {
			s.t.Fatal("R28真实target、D32能力或附件合同不符", target, desc, support)
		}
		color, err := s.owner.TargetColor(target, 0)
		if err != nil {
			s.t.Fatal(err)
		}
		depth, err := s.owner.TargetDepth(target)
		if err != nil || !depth.Valid() || !color.Valid() || depth == color {
			s.t.Fatal("R28实际深度/颜色附件无效", depth, color, err)
		}
		status := s.h.renderer.Status()
		stats := status.Models
		if stats.SampledInstances != 3 || stats.VisibleGeosets != 3 || stats.Queue20Collected != 3 || stats.Queue20Accepted != 3 || stats.Queue20Truncated != 0 || stats.Queue24Collected != 0 || stats.Queue24Accepted != 0 || stats.Queue24Truncated != 0 || status.LastToken != p.Identity.Token {
			s.t.Fatal("R28正式Prepare的三个GEOS未全部进入该实际packet", stats, p.Identity)
		}
		// 9×9地表按4格chunk形成四个地面run，之后才是同源三个GEOS。
		runs := p.Passes[0].Runs
		if len(runs) != 7 {
			s.t.Fatal("R28实际run未保先地面后三模型", len(runs))
		}
		for _, run := range runs[:4] {
			if run.Geometry == runs[4].Geometry || run.IndexCount != 96 || run.InstanceCount != 1 {
				s.t.Fatal("R28先画地面run不是四个4×4格chunk", run)
			}
		}
		for _, run := range runs[4:] {
			if run.Geometry != runs[4].Geometry || run.Pipeline != runs[4].Pipeline || run.IndexCount != 3 || run.InstanceCount != 1 {
				s.t.Fatal("R28实际三模型run不是同源独立三角形", run)
			}
		}
		observation := r28DepthObservation{
			Target: target, PresentTarget: p.PresentTarget, Color: color, Depth: depth,
			Description: desc, DepthSupport: support, Capabilities: s.owner.Capabilities(), Stats: stats,
			FrozenIdentity: v3.FrameIdentity{DocID: status.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.ReadySimulationRevision, SampleSerial: status.ReadySampleSerial},
			RunCount:       len(runs), GroundRuns: 4, ModelRuns: len(runs) - 4,
		}
		if len(p.ImageReadbacks) > 1 {
			s.t.Fatal("R28单packet出现额外图像copy", len(p.ImageReadbacks))
		}
		if len(p.ImageReadbacks) == 1 {
			observation.ImageReadback = p.ImageReadbacks[0]
			if observation.ImageReadback.Source != color || observation.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				s.t.Fatal("R28图像读回没有绑定同target颜色附件", observation.ImageReadback, color)
			}
		}
		s.imageCopies += len(p.ImageReadbacks)
		s.scenes[p.Identity.Scene] = true
		s.observations[p.Identity] = observation
	}
	return packets, nil
}

func TestR28NativeDepthTargetGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需由R28精确入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R28_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.8"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R28缺版本bin内绝对输出路径", err)
	}
	relative, err := filepath.Rel(root, output)
	if err != nil || relative == "." || relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatal("R28输出越出本版本bin", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R28输出须由根预建新槽", err)
	}
	input := gpuScene()
	for i := range input.Terrain.Points {
		binary.LittleEndian.PutUint16(input.Terrain.Points[i][:2], 10240)
	}
	blue := v3.AssetKey{7}
	input.Textures = append(input.Textures, v3.TextureAsset{Key: blue, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{20, 30, 220, 255}}}})
	key := v3.AssetKey{3}
	input.Models = []v3.ModelAsset{gpuClassicAsset(key, blue, false, false, false, 0, 1)}
	input.Objects = nil
	// 独立oracle已冻结三组WORLD；近格结果只在蓝/绿允许集内记录，不反推原机精度。
	for i, position := range [][2]float32{{-256, 383.998046875}, {0, 640}, {256, 128}} {
		world := gpuIdentity()
		world[12], world[13] = position[0], position[1]
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: key, ModelSourceKey: v3.LogicalSourceKey(key), World: world, Appearance: gpuAppearance()})
	}
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 512, 512)
	h.view = gpuView(512, 512)
	h.view.Revision++
	h.view.NativeCamera.Eye[2], h.view.View[14], h.view.Projection[10] = 1024, -1024, -1.0/2048
	if err := h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	// 沿R26已修前置准备真实WSI，不用失败capture消化resize。
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R28截图前真实drawable不是512×512", dw, dh)
	}
	if err := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R28截图前交换链未匹配新drawable", chain.IsValid(), chain.Extent, dw, dh)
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
	observer := &r28DepthObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, observations: map[rendering.SceneFrameIdentity]r28DepthObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	// R28原输入与控点保持历史来源，当前执行单独核D32共同目标。
	capture := h.capture(t, "R28唯一D32共同target读回")
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[identity]
	if !ok || observation.FrozenIdentity != capture.Receipt.Identity || !observation.ImageReadback.Source.Valid() || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R28唯一图像copy、同样本目标或实际尺寸不同", capture.Receipt, observation, observer.imageCopies, len(observer.scenes))
	}
	imageResults := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		imageResults++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != observation.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R28真实完成读回不是同target的唯一RGBA正文", result.Image, result.Tag)
		}
	}
	if imageResults != 1 {
		t.Fatal("R28真实完成图像结果数量不同", imageResults)
	}
	// 三点及允许集独立形成于实施前；近格不承担跨设备量化或原D3D9像素硬gold。
	controls := []struct {
		ID             string
		XY             [2]int
		Diagnostic     bool
		Allowed        [][4]byte
		Got            [4]byte
		Classification string
		Passed         bool
	}{
		{ID: "近格现场诊断", XY: [2]int{384, 240}, Diagnostic: true, Allowed: [][4]byte{{20, 30, 220, 255}, {20, 180, 30, 255}}},
		{ID: "前方蓝模型", XY: [2]int{256, 240}, Allowed: [][4]byte{{20, 30, 220, 255}}},
		{ID: "后方被地面遮挡", XY: [2]int{128, 240}, Allowed: [][4]byte{{20, 180, 30, 255}}},
	}
	passed := true
	for i := range controls {
		c := &controls[i]
		at := (c.XY[1]*512 + c.XY[0]) * 4
		copy(c.Got[:], capture.RGBA[at:at+4])
		for _, allowed := range c.Allowed {
			c.Passed = c.Passed || c.Got == allowed
		}
		if c.Diagnostic && c.Passed {
			c.Classification = "绿色地面保留"
			if c.Got == ([4]byte{20, 30, 220, 255}) {
				c.Classification = "蓝色模型通过"
			}
		}
		if !c.Passed {
			passed = false
			t.Errorf("R28独立零容差控点%s不同：got=%v allowed=%v", c.ID, c.Got, c.Allowed)
		}
	}
	file, err := os.OpenFile(filepath.Join(output, "native-depth.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal("R28真实PNG写入失败", encodeErr, closeErr)
	}
	receipt := struct {
		Schema, Width, Height, SceneCount, ImageCopyCount, ComponentTolerance int
		Version                                                               string
		Passed, ActualGPUExecuted, NativePixelGold                            bool
		Observation                                                           r28DepthObservation
		Receipt                                                               *v3.Receipt
		Controls                                                              any
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, "0.17.8", passed, true, false, observation, capture.Receipt, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "native-depth-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal("R28真实回执写入失败", writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；单场景单RGBA图像copy，D32请求/同源target/前后硬色通过=%t；近格=%s", passed, controls[0].Classification)
}
