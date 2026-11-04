package render_test

import (
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
)

func r97GPUDNC(count int) v3.LightingState {
	state := v3.LightingState{Directional: make([]v3.DirectionalLight, count)}
	for i := range state.Directional {
		state.Directional[i].Direction = [3]float32{0, -1, 0}
	}
	return state
}

func r97GPULights() []v3.LocalLight {
	lights := make([]v3.LocalLight, 8)
	for i := range lights {
		lights[i] = v3.LocalLight{Vector: [3]float32{0, -1, 0}, Diffuse: [3]float32{1.0 / 32, 1.0 / 32, 1.0 / 32}, Intensity: 1}
	}
	lights[6].Diffuse, lights[7].Diffuse = [3]float32{0, .5, 0}, [3]float32{0, 0, .5}
	return lights
}

// 沿R5合法水源，只保白地面和半幅白水；原R5夹具与历史gold不修改。
func r97GPUScene() v3.InitialScene {
	scene := r5GPUInput(0, 255, 254)
	scene.DocID = "R97水面独立八槽"
	scene.ModelState.DocID = scene.DocID
	scene.Models, scene.Objects = nil, nil
	scene.Environment.Terrain, scene.Environment.Unit = r97GPUDNC(2), r97GPUDNC(1)
	for i := range scene.Terrain.Points {
		scene.Terrain.Points[i][4] &^= 0x40
		if i%9 <= 3 {
			scene.Terrain.Points[i][4] |= 0x40
		}
	}
	for i := range scene.Textures {
		for j := range scene.Textures[i].Levels {
			pixels := scene.Textures[i].Levels[j].Pixels
			for at := 0; at < len(pixels); at += 4 {
				copy(pixels[at:], []byte{255, 255, 255, 255})
			}
		}
	}
	return v3.TakeSceneModelTextures(scene)
}

// 只复用公开场景捕获与完成门；不挂逐上传读回observer或更改buffer用途。
func r97GPUCapture(t *testing.T, h *gpuHarness, id string, lights []v3.LocalLight, previousSubmission uint64, splats ...v3.GroundSplat) v3.CaptureResult {
	t.Helper()
	before := h.renderer.Status()
	var water *v3.WaterFrameInput
	if h.initial.Water != nil {
		water = &h.initial.Water.Phase
	}
	if err := h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: before.DocID, Revision: before.AppliedRevision, CameraRevision: before.View.Revision, EnvironmentRevision: before.EnvironmentRevision, SimulationRevision: before.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for range 64 {
		current := h.renderer.Status()
		h.sample = max(h.sample, current.ReadySampleSerial) + 1
		if err := h.renderer.PrepareModelFrame(v3.ModelFrameInput{
			DocID: current.DocID, SimulationRevision: current.DesiredSimulationRevision, SampleSerial: h.sample,
			Times: gpuClassicTimes{assets: h.initial.Models, frame: 0}, Water: water, LocalLights: lights, GroundSplats: splats,
		}); err != nil {
			t.Fatal("R97合法水面与局部灯准备失败", err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, exists := h.renderer.CaptureResult(id)
		if !exists || capture.State == v3.CaptureFailed {
			t.Fatal("R97实际截图丢失或失败", capture.Error)
		}
		if capture.State != v3.CaptureCompleted {
			continue
		}
		receipt := capture.Receipt
		if receipt == nil || receipt.Identity.DocID != before.DocID || receipt.Identity.Scene != before.Scene || receipt.Identity.Revision != before.AppliedRevision || receipt.Identity.CameraRevision != before.View.Revision || receipt.Identity.EnvironmentRevision != before.EnvironmentRevision || receipt.Identity.SimulationRevision != before.DesiredSimulationRevision || receipt.Identity.SampleSerial <= before.ReadySampleSerial || receipt.Identity.Token <= before.LastToken || receipt.Identity.View != 1 || receipt.Identity.ViewEpoch == 0 || receipt.Submission <= previousSubmission || receipt.DeviceEpoch == 0 || receipt.FlightCount == 0 || receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || receipt.FlightSlot >= receipt.FlightCount || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() || water != nil && receipt.WaterSampleHash == (v3.AssetKey{}) || receipt.Width != h.view.Width || receipt.Height != h.view.Height || capture.Width != h.view.Width || capture.Height != h.view.Height || len(capture.RGBA) != int(capture.Width*capture.Height)*4 {
			t.Fatal("R97捕获没有经过同身份严格新样本与真实完成双门", receipt)
		}
		h.renderer.ReleaseCapture(id)
		return capture
	}
	t.Fatal("R97实际捕获超过原有界轮次", h.renderer.Status())
	return v3.CaptureResult{}
}

func r97GPUControl(t *testing.T, name string, capture v3.CaptureResult, x, y int, want [4]byte) [4]byte {
	t.Helper()
	width, height := int(capture.Width), int(capture.Height)
	if x-2 < 2 || y-2 < 2 || x+2 >= width-2 || y+2 >= height-2 {
		t.Fatal("固定R97区域落入图像边带", x, y, width, height)
	}
	var maxDelta [4]int
	minG, maxG, maxR, maxB := byte(255), byte(0), byte(0), byte(0)
	for py := y - 2; py <= y+2; py++ {
		for px := x - 2; px <= x+2; px++ {
			at := (py*width + px) * 4
			p := capture.RGBA[at : at+4]
			minG, maxG, maxR, maxB = min(minG, p[1]), max(maxG, p[1]), max(maxR, p[0]), max(maxB, p[2])
			for ch := range want {
				delta := int(p[ch]) - int(want[ch])
				if delta < 0 {
					delta = -delta
				}
				maxDelta[ch] = max(maxDelta[ch], delta)
			}
		}
	}
	// 事前固定：六盏白灯合6/32；第七绿灯加1/2，UNORM分别为48与175，容差2。
	present := want[1] == 175
	if maxDelta[0] > 2 || maxDelta[1] > 2 || maxDelta[2] > 2 || maxDelta[3] != 0 || maxR > 64 || maxB > 64 || present && minG < 160 || !present && maxG > 64 {
		t.Errorf("%s固定5x5区域不符：want=%v maxDelta=%v G=[%d,%d] maxR/B=%d/%d", name, want, maxDelta, minG, maxG, maxR, maxB)
	}
	at := (y*width + x) * 4
	return [4]byte(capture.RGBA[at : at+4])
}

func r97GPUWritePNG(t *testing.T, path string, capture v3.CaptureResult) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: int(capture.Width) * 4, Rect: image.Rect(0, 0, int(capture.Width), int(capture.Height))})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal("R97冻结PNG失败", err, closeErr)
	}
}

func TestR97WaterLocalLightDNCBudgetGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根入口显式执行R97唯一实际GPU父")
	}
	output := os.Getenv("TERRAIN_V3_R97_GPU_OUTPUT_DIRECTORY")
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r97-water-slots-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R97缺根预建的唯一版本化GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R97输出槽须由根预建", err)
	}
	// startGPUScene直接用内存／嵌入AssetDatabase建host，不调用app配置加载入口。
	h := startGPUScene(t, r97GPUScene())
	lights := r97GPULights()
	var results []struct {
		Name                   string
		TerrainDNC, UnitDNC    int
		WaterRGBA, TerrainRGBA [4]byte
		Receipt                *v3.Receipt
	}
	previousSubmission := uint64(0)
	for _, control := range []struct {
		name                   string
		terrainDNC, unitDNC    int
		waterRGBA, terrainRGBA [4]byte
	}{
		{"terrain2-unit1", 2, 1, [4]byte{48, 175, 48, 255}, [4]byte{48, 48, 48, 255}},
		{"terrain1-unit2", 1, 2, [4]byte{48, 48, 48, 255}, [4]byte{48, 175, 48, 255}},
	} {
		if control.unitDNC == 2 {
			environment := h.initial.Environment
			environment.Revision = 2
			environment.Terrain, environment.Unit = r97GPUDNC(control.terrainDNC), r97GPUDNC(control.unitDNC)
			if err := h.renderer.SetEnvironment(environment); err != nil {
				t.Fatal(err)
			}
		}
		capture := r97GPUCapture(t, h, control.name, lights, previousSubmission)
		previousSubmission = capture.Receipt.Submission
		r97GPUWritePNG(t, filepath.Join(output, control.name+".png"), capture)
		water := r97GPUControl(t, control.name+"水", capture, int(h.view.Width)*3/4, int(h.view.Height)/2, control.waterRGBA)
		terrain := r97GPUControl(t, control.name+"地", capture, int(h.view.Width)/4, int(h.view.Height)/2, control.terrainRGBA)
		results = append(results, struct {
			Name                   string
			TerrainDNC, UnitDNC    int
			WaterRGBA, TerrainRGBA [4]byte
			Receipt                *v3.Receipt
		}{control.name, control.terrainDNC, control.unitDNC, water, terrain, capture.Receipt})
	}
	file, err := os.OpenFile(filepath.Join(output, "actual-r0.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(results)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal("R97实际双capture记录失败", err, closeErr)
	}
}
