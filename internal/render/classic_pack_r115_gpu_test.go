//go:build windows

package render_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR115ClassicCapturePackingGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行实际GPU门")
	}
	output := os.Getenv("TERRAIN_V3_R115_GPU_OUTPUT_DIRECTORY")
	if output == "" {
		t.Skip("未提供根预建R115输出槽")
	}
	wantPath, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r115-classic-pack-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantPath) {
		t.Fatal("R115输出不是冻结版槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R115输出目录须根预建", err)
	}
	a := v3.R115TestPackAsset(t)
	scene := gpuScene()
	scene.DocID, scene.ModelState.DocID = "R115经典冻结矩阵共享", "R115经典冻结矩阵共享"
	scene.Models = []v3.ModelAsset{a}
	scene.Objects = nil
	for i := range scene.Textures {
		if scene.Textures[i].Key == (v3.AssetKey{2}) {
			scene.Textures[i].Levels = []rendering.TextureMipRGBA{{Width: 2, Height: 2, Pixels: []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255}}}
		}
	}
	assets := map[v3.ObjectID]v3.ModelAsset{}
	times := map[v3.ObjectID]mdx.ClassicTime{}
	for i := 0; i < 2; i++ {
		id := v3.ObjectID{Slot: uint32(i + 1), Generation: 1}
		world := gpuIdentity()
		world[12] = float32(-160 + 320*i)
		appearance := gpuAppearance()
		if i == 1 {
			appearance.DefinitionRGB = [3]byte{255, 128, 255}
		}
		scene.Objects = append(scene.Objects, v3.Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: world, Appearance: appearance})
		assets[id] = a
		times[id] = mdx.ClassicTime{Sequence: 0, FrameMS: int32(i * 500), GlobalElapsedMS: 1000}
	}
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, 512, 512)
	h.view = gpuView(512, 512)
	h.view.Revision = h.renderer.Status().View.Revision + 1
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	before := h.renderer.Status()
	capture := r37GPUCapture(t, h, assets, times, nil)
	if capture.Width != 512 || capture.Height != 512 || capture.Receipt == nil || capture.Receipt.Identity.SampleSerial <= before.ReadySampleSerial || capture.Receipt.ModelSampleHash == (v3.AssetKey{}) {
		t.Fatal("R115未取得同身份完成新帧", capture.Receipt)
	}
	// 每实例两triangle各一个内部控点；所有顶点UV固定在texel中心，无插值校准。
	controls := []struct {
		Name  string
		Pixel [2]int
		RGBA  [4]byte
	}{
		{"首实例triangle0／红", [2]int{320, 240}, [4]byte{255, 0, 0, 255}},
		{"首实例triangle1／红", [2]int{352, 272}, [4]byte{255, 0, 0, 255}},
		{"次实例triangle0／TXAN绿乘128", [2]int{160, 240}, [4]byte{0, 128, 0, 255}},
		{"次实例triangle1／TXAN绿乘128", [2]int{192, 272}, [4]byte{0, 128, 0, 255}},
		{"两实例间地表", [2]int{256, 256}, [4]byte{20, 180, 30, 255}},
	}
	for _, control := range controls {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				at := ((control.Pixel[1]+dy)*512 + control.Pixel[0] + dx) * 4
				for channel, want := range control.RGBA {
					got := capture.RGBA[at+channel]
					delta := int(got) - int(want)
					if delta < 0 {
						delta = -delta
					}
					if (channel == 3 && delta != 0) || (channel < 3 && delta > 2) {
						t.Fatalf("%s控点(%d,%d)通道%d=%d，独立预期%d", control.Name, control.Pixel[0]+dx, control.Pixel[1]+dy, channel, got, want)
					}
				}
			}
		}
	}
	r97GPUWritePNG(t, filepath.Join(output, "classic-pack.png"), capture)
	file, err := os.OpenFile(filepath.Join(output, "actual-r0.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(struct {
		Receipt  *v3.Receipt
		Controls any
		Note     string
	}{capture.Receipt, controls, "一host一PNG；两对象各两primitive三层，控点由源、相机和texel中心事前冻结，未改shader"})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}
