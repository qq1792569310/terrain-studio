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
	// 此host沿内存/嵌入AssetDatabase初始化，不调用app配置加载；相机和环境两图不变。
	h := startGPUScene(t, r98GPUWaterScene())
	var results []struct {
		Name         string
		Want, Center [4]byte
		Receipt      *v3.Receipt
	}
	previousSubmission := uint64(0)
	for i, control := range []struct {
		name     string
		revision uint64
		want     [4]byte
	}{
		{"object-row3", 1, [4]byte{79, 78, 8, 142}},
		{"object-row2-after-apply", 2, [4]byte{174, 99, 41, 142}},
	} {
		if i == 1 {
			delta := v3.ChangeSet{DocID: h.initial.DocID, BaseRevision: 1, Revision: 2}
			for at, before := range h.initial.Terrain.Points {
				after := before
				after[4] &^= 0x80
				delta.Terrain = append(delta.Terrain, v3.TerrainPointChange{Index: uint32(at), Before: before, After: after})
			}
			if err := h.renderer.Apply(delta); err != nil {
				t.Fatal("R98公开边界Apply失败", err)
			}
		}
		capture := r97GPUCapture(t, h, control.name, nil, previousSubmission)
		previousSubmission = capture.Receipt.Submission
		if capture.Receipt.Identity.Revision != control.revision {
			t.Fatal("R98捕获不是该次Apply版本", capture.Receipt)
		}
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
