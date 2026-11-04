package render_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
)

// 沿R5合法平水和R97严格完成入口；只隔离水顶点Object调制，不挂逐上传observer。
func r98GPUWaterScene() v3.InitialScene {
	// 原helper按源像素生成两个不同的资产key，保255/254来源后再统一实际白像素。
	scene := r5GPUInput(0, 255, 254)
	scene.DocID, scene.ModelState.DocID = "R98水面Object调制", "R98水面Object调制"
	scene.Environment.LightingEnabled = false
	scene.Shade.ShadowEnabled = true
	for i := range scene.Terrain.Points {
		scene.Terrain.Points[i][4] |= 0x80
	}
	for i := range scene.Shade.LUT[3] {
		scene.Shade.LUT[2][i] = [4]byte{255, 255, 255, 255}
		scene.Shade.LUT[3][i] = [4]byte{117, 203, 51, 0}
	}
	definition := &scene.Water.Definitions[0]
	definition.GlobalRGBA = [4]byte{193, 147, 109, 181}
	definition.Lighting = false
	for i := range definition.DepthRGBA {
		definition.DepthRGBA[i] = [4]byte{231, 173, 97, 201}
	}
	for i := range scene.Textures {
		if scene.Textures[i].Sampling != v3.SamplingNativeWater {
			continue
		}
		for j := range scene.Textures[i].Levels {
			pixels := scene.Textures[i].Levels[j].Pixels
			for at := 0; at < len(pixels); at += 4 {
				copy(pixels[at:], []byte{255, 255, 255, 255})
			}
		}
	}
	var err error
	scene.Water.Phase.CatalogHash, err = v3.WaterCatalogHash(*scene.Water)
	if err != nil {
		panic(err)
	}
	return v3.TakeSceneModelTextures(scene)
}

func r98GPUWaterControl(t *testing.T, name string, capture v3.CaptureResult, want [4]byte) [4]byte {
	t.Helper()
	x, y := int(capture.Width)/2, int(capture.Height)/2
	var maxDelta [4]int
	for py := y - 2; py <= y+2; py++ {
		for px := x - 2; px <= x+2; px++ {
			at := (py*int(capture.Width) + px) * 4
			for ch := range want {
				delta := int(capture.RGBA[at+ch]) - int(want[ch])
				if delta < 0 {
					delta = -delta
				}
				maxDelta[ch] = max(maxDelta[ch], delta)
			}
		}
	}
	for _, delta := range maxDelta {
		if delta > 2 {
			t.Errorf("%s事前中心5x5不符：want=%v maxDelta=%v", name, want, maxDelta)
			break
		}
	}
	at := (y*int(capture.Width) + x) * 4
	return [4]byte(capture.RGBA[at : at+4])
}

func TestR98WaterObjectPaletteGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根入口显式执行R98唯一实际GPU父")
	}
	output := os.Getenv("TERRAIN_V3_R98_GPU_OUTPUT_DIRECTORY")
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r98-water-object-lut-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R98缺根预建的唯一版本化GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R98输出槽须由根预建", err)
	}
	// 此host沿内存/嵌入AssetDatabase初始化；两次冷Open只承源行选择，不冒暖边界编辑。
	h := startGPUScene(t, r98GPUWaterScene())
	firstScene := h.renderer.Status().Scene
	var results []struct {
		Name         string
		Want, Center [4]byte
		Receipt      *v3.Receipt
	}
	previousSubmission := uint64(0)
	previousSample := uint64(0)
	for i, control := range []struct {
		name string
		want [4]byte
	}{
		{"object-row3", [4]byte{79, 78, 8, 142}},
		{"object-row2-after-reopen", [4]byte{174, 99, 41, 142}},
	} {
		if i == 1 {
			next := r98GPUWaterScene()
			for at := range next.Terrain.Points {
				next.Terrain.Points[at][4] &^= 0x80
			}
			// 沿R5合法换scene路径等待旧提交；不用旧observer，也不修改作者编辑位白名单。
			h.device.WaitForSceneTeardown()
			if err := h.device.PollSceneCompletions(); err != nil {
				t.Fatal(err)
			}
			h.host.SetSceneFrameSource(nil)
			if err := h.renderer.Close(); err != nil {
				t.Fatal(err)
			}
			replacement, err := v3.New(h.device, firstScene+1)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				h.host.SetSceneFrameSource(nil)
				if err := replacement.Close(); err != nil {
					t.Error(err)
				}
			})
			h.renderer, h.initial = replacement, next
			// 保同相机和累计样本号；新Renderer仍以Revision1冷Open，Scene代次递增。
			if err := replacement.SetView(h.view); err != nil {
				t.Fatal(err)
			}
			if err := replacement.Open(next); err != nil {
				t.Fatal("R98第二冷源Open失败", err)
			}
			h.host.SetSceneFrameSource(replacement)
		}
		capture := r97GPUCapture(t, h, control.name, nil, previousSubmission)
		previousSubmission = capture.Receipt.Submission
		if capture.Receipt.Identity.Revision != 1 || capture.Receipt.Identity.Scene != firstScene+uint64(i) || capture.Receipt.Identity.SampleSerial <= previousSample {
			t.Fatal("R98冷源捕获的Scene/版本/新样本不符", capture.Receipt)
		}
		previousSample = capture.Receipt.Identity.SampleSerial
		r97GPUWritePNG(t, filepath.Join(output, control.name+".png"), capture)
		center := r98GPUWaterControl(t, control.name, capture, control.want)
		results = append(results, struct {
			Name         string
			Want, Center [4]byte
			Receipt      *v3.Receipt
		}{control.name, control.want, center, capture.Receipt})
	}
	// ±2只承实际颜色/alpha；一字节截断差异由CPU零容差父独立承证。
	file, err := os.OpenFile(filepath.Join(output, "actual-r0.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(results)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal("R98实际GPU回执保存失败", err, closeErr)
	}
}
