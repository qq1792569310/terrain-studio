package render_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
)

func r99GPUSplatScene() (v3.InitialScene, []v3.GroundSplat) {
	scene := gpuScene()
	scene.DocID, scene.ModelState.DocID = "R99动态UBR局部受光", "R99动态UBR局部受光"
	scene.Objects = nil
	scene.Environment.Terrain = v3.LightingState{Ambient: [3]float32{.25, .25, .25}}
	white := v3.AssetKey{2}
	for i := range scene.Textures {
		if scene.Textures[i].Key != white {
			continue
		}
		for j := range scene.Textures[i].Levels {
			pixels := scene.Textures[i].Levels[j].Pixels
			for at := 0; at < len(pixels); at += 4 {
				copy(pixels[at:], []byte{255, 255, 255, 255})
			}
		}
	}
	color := [4]float32{1, 1, 1, 1}
	scene.GroundImages = []v3.GroundImage{{Kind: v3.GroundImageSplat, Texture: white, Min: [2]float32{256, -64}, Size: [2]float32{128, 128}, Color: color}}
	splats := []v3.GroundSplat{
		{Layer: v3.GroundSplatUber, Texture: white, Center: [2]float32{0, 0}, Half: 64, Axis: [2]float32{1, 0}, Atlas: [4]float32{0, 0, 1, 1}, Color: color},
		{Layer: v3.GroundSplatSplat, Texture: white, Center: [2]float32{-320, 0}, Half: 64, Axis: [2]float32{1, 0}, Atlas: [4]float32{.25, .5, .5, .25}, Color: color},
	}
	return v3.TakeSceneModelTextures(scene), splats
}

func TestR99DynamicUberSplatLocalLightGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根入口显式执行R99唯一实际GPU父")
	}
	output := os.Getenv("TERRAIN_V3_R99_GPU_OUTPUT_DIRECTORY")
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r99-dynamic-uber-light-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R99缺根预建的唯一版本化GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R99输出槽须由根预建", err)
	}
	scene, splats := r99GPUSplatScene()
	h := startGPUScene(t, scene)
	var first *v3.Receipt
	previousSubmission := uint64(0)
	var actual []struct {
		Name          string
		Want, Centers [3][4]byte
		Receipt       *v3.Receipt
	}
	for i, control := range []struct {
		name string
		want [3][4]byte
	}{
		{"lights-off", [3][4]byte{{64, 64, 64, 255}, {64, 64, 64, 255}, {64, 64, 64, 255}}},
		{"lights-on", [3][4]byte{{64, 191, 64, 255}, {64, 191, 64, 255}, {64, 64, 64, 255}}},
	} {
		var lights []v3.LocalLight
		if i == 1 {
			lights = []v3.LocalLight{{Vector: [3]float32{0, -1, 0}, Diffuse: [3]float32{0, .5, 0}, Intensity: 1}}
		}
		capture := r97GPUCapture(t, h, control.name, lights, previousSubmission, splats...)
		previousSubmission = capture.Receipt.Submission
		if first == nil {
			first = capture.Receipt
		} else {
			a, b := capture.Receipt.Identity, first.Identity
			if a.DocID != b.DocID || a.Scene != b.Scene || a.Revision != b.Revision || a.CameraRevision != b.CameraRevision || a.EnvironmentRevision != b.EnvironmentRevision || a.SimulationRevision != b.SimulationRevision || a.SampleSerial <= b.SampleSerial || a.Token <= b.Token {
				t.Fatal("两受光控图不是同场景状态下的新帧", a, b)
			}
		}
		r97GPUWritePNG(t, filepath.Join(output, control.name+".png"), capture)
		width, height := int(capture.Width), int(capture.Height)
		centers := [3][2]int{{3 * width / 16, height / 2}, {width / 2, height / 2}, {13 * width / 16, height / 2}}
		var samples [3][4]byte
		for region, name := range [3]string{"静态UBR", "动态UBR", "SPL负控"} {
			center := centers[region]
			for y := center[1] - 2; y <= center[1]+2; y++ {
				for x := center[0] - 2; x <= center[0]+2; x++ {
					r5GPUAssertPixel(t, control.name+name, capture, x, y, control.want[region], 2)
				}
			}
			at := (center[1]*width + center[0]) * 4
			samples[region] = [4]byte(capture.RGBA[at : at+4])
		}
		actual = append(actual, struct {
			Name          string
			Want, Centers [3][4]byte
			Receipt       *v3.Receipt
		}{control.name, control.want, samples, capture.Receipt})
	}
	// 颜色与ROI均事前固定；绿色底面不能替代缺失的白贴图，不挂额外observer。
	file, err := os.OpenFile(filepath.Join(output, "actual-r0.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(actual)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal("R99实际GPU回执保存失败", err, closeErr)
	}
}
