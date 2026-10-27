package render_test

import (
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
)

type r26GPUObserver struct {
	*r3GPUObserver
	t      *testing.T
	stats  map[rendering.SceneFrameIdentity]v3.ModelFrameStats
	copies int
}

func (s *r26GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		s.stats[p.Identity] = v3.R26TestInspectPrefixPacket(s.t, s.h.renderer, p)
		s.copies += len(p.ImageReadbacks)
	}
	return packets, nil
}

func TestR26RendererGEOSPrefixActualVulkan(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需由R26精确入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R26_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.6"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R26缺版本bin内绝对输出路径", err)
	}
	relative, err := filepath.Rel(root, output)
	if err != nil || relative == "." || relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatal("R26输出越出本版本bin", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R26输出须由根预建新槽", err)
	}
	input := gpuScene()
	blue := v3.AssetKey{7}
	input.Textures = append(input.Textures, v3.TextureAsset{Key: blue, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{20, 30, 220, 255}}}})
	input.Models = []v3.ModelAsset{
		gpuClassicAsset(v3.AssetKey{3}, v3.AssetKey{2}, false, false, false, 0, 1),
		gpuClassicAsset(v3.AssetKey{4}, blue, false, false, false, 0, 1),
		gpuClassicAsset(v3.AssetKey{5}, v3.AssetKey{2}, false, false, false, 2, 1),
		gpuClassicAsset(v3.AssetKey{6}, blue, false, false, false, 2, 1),
	}
	input.Objects = nil
	for group := 0; group < 2; group++ {
		for ordinal := 1; ordinal <= 10001; ordinal++ {
			key := v3.AssetKey{byte(3 + group*2)}
			world := gpuIdentity()
			world[12] = 10000
			if ordinal >= 10000 {
				world[12], world[14] = -192, -192
				if group == 1 {
					world[14] = 192
				}
				if ordinal == 10001 {
					key[0]++
					world[12] = 192
				}
			}
			input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(group*10001 + ordinal), Generation: 1}, Asset: key, ModelSourceKey: v3.LogicalSourceKey(key), World: world, Appearance: gpuAppearance()})
		}
	}
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 512, 512)
	h.view = gpuView(512, 512)
	h.view.Revision++
	if err := h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	// 沿R16在唯一截图前准备新客户区WSI，不用失败capture消化resize。
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R26截图前真实drawable不是512×512", dw, dh)
	}
	if err := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R26截图前交换链未匹配新drawable", chain.IsValid(), chain.Extent, dw, dh)
	}
	observer := &r26GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, stats: map[rendering.SceneFrameIdentity]v3.ModelFrameStats{}}
	h.host.SetSceneFrameSource(observer)
	capture := h.capture(t, "R26唯一GEOS原前缀读回")
	observer.verify(t, capture)
	if capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.copies != 1 {
		t.Fatal("R26唯一copy或实际尺寸不同", capture.Width, capture.Height, observer.copies)
	}
	stats, ok := observer.stats[r3GPUIdentity(capture.Receipt.Identity)]
	if !ok {
		t.Fatal("R26完成回执未绑定其实际冻结队列")
	}
	// 字面值在A独立oracle形成时已冻结；不从当前队列或图像回填。
	controls := []struct {
		ID       string
		XY       [2]int
		Expected [4]byte
		Got      [4]byte
		Passed   bool
	}{
		{ID: "O10000红接纳", XY: [2]int{352, 144}, Expected: [4]byte{220, 20, 30, 255}},
		{ID: "O10001蓝截断", XY: [2]int{160, 144}, Expected: [4]byte{20, 180, 30, 255}},
		{ID: "T10000红接纳", XY: [2]int{352, 336}, Expected: [4]byte{220, 20, 30, 255}},
		{ID: "T10001蓝截断", XY: [2]int{160, 336}, Expected: [4]byte{20, 180, 30, 255}},
	}
	passed := true
	for i := range controls {
		c := &controls[i]
		at := (c.XY[1]*512 + c.XY[0]) * 4
		copy(c.Got[:], capture.RGBA[at:at+4])
		c.Passed = c.Got == c.Expected
		if !c.Passed {
			passed = false
			t.Errorf("独立零容差控点%s不同：got=%v expected=%v", c.ID, c.Got, c.Expected)
		}
	}
	file, err := os.OpenFile(filepath.Join(output, "geos-prefix.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal("R26真实PNG写入失败", encodeErr, closeErr)
	}
	receipt := struct {
		Schema, Width, Height, SceneCount, CopyCount, ComponentTolerance int
		Version                                                          string
		Passed, ActualGPUExecuted                                        bool
		Stats                                                            v3.ModelFrameStats
		Receipt                                                          *v3.Receipt
		Controls                                                         any
	}{1, 512, 512, 1, 1, 0, "0.17.6", passed, true, stats, capture.Receipt, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "geos-prefix-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal("R26真实回执写入失败", writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；单场景单copy，20B/24B各10001→10000，四个独立零容差控点通过=%t", passed)
}
