//go:build windows

package render_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 两个合法固定atlas源避免靠运行后选择年龄；RIBB放屏外，只沿既有R101联合台架取真实完成帧。
func r112GPUScene(t *testing.T) (v3.InitialScene, *v3.R16TestRuntime) {
	t.Helper()
	scene := gpuScene()
	scene.DocID = "R112紧凑PRE2流"
	scene.ModelState.DocID = scene.DocID
	scene.Models, scene.Objects = nil, nil
	scene.Textures[1].Levels = []rendering.TextureMipRGBA{{Width: 2, Height: 2, Pixels: []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255}}}
	var worlds [][16]float32
	for cell := 0; cell < 2; cell++ {
		// MDL边界按BGR换到文件RGB；此合法作者输入独立得到顶点RGB(128,64,192)。
		body := []byte(fmt.Sprintf(`Version {FormatVersion 800,}
Sequences 1 {Anim "Stand" {Interval {0,10000},}}
Textures 1 {Bitmap {Image "r112-colors.blp",}}
Materials 1 {Material {Layer {FilterMode None, TwoSided, Unshaded, static TextureID 0, static Alpha 1,}}}
RibbonEmitter "R112-outside" {
 ObjectId 0, Translation 1 {DontInterp,0:{1000,0,0},}
 static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {1,1,1},
 LifeSpan 20, EmissionRate 4, Rows 1, Columns 1, static TextureSlot 0, MaterialID 0, Gravity 0,
}
ParticleEmitter2 "R112-pre2" {
 ObjectId 1, Translation 1 {DontInterp,0:{0,0,0},} Unshaded, ModelSpace, Blend, Head,
 static Speed 0, static Variation 0, static Latitude 0, static Gravity 0,
 LifeSpan 10, static EmissionRate 16, static Width 0, static Length 0,
 Rows 2, Columns 2, TailLength 0, Time 0.5,
 SegmentColor {Color {0.7529411764705882,0.25098039215686274,0.5019607843137255},Color {0.7529411764705882,0.25098039215686274,0.5019607843137255},Color {0.7529411764705882,0.25098039215686274,0.5019607843137255},}
 Alpha {255,255,255}, ParticleScaling {6,6,6},
 LifeSpanUVAnim {%d,%d,1},DecayUVAnim {%d,%d,1},TailUVAnim {0,0,1},TailDecayUVAnim {0,0,1},
 TextureID 0, PriorityPlane 0, ReplaceableId 0,
}
PivotPoints 2 {{0,0,0},{0,0,0},}`, cell, cell, cell, cell))
		asset := v3.R16TestAsset(t, body, mdx.ClassicTextMDL, byte(212+cell), false, true)
		scene.Models = append(scene.Models, asset)
		// View映射得像素中心(80.5,120.5)/(240.5,120.5)；其atlas中心分别(.25,.25)/(.75,.25)。
		world := [16]float32{0: 1, 6: 1, 9: -1, 12: 17.1, 13: float32(-38.9 + 32*float64(cell)), 14: 31, 15: 1}
		worlds = append(worlds, world)
		scene.Objects = append(scene.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(cell + 1), Generation: 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: world, Appearance: gpuAppearance()})
	}
	rt := v3.R16TestNewRuntime(t, scene.DocID, scene.Models, []uint64{101, 102})
	view := r101GPUView()
	for step := 0; step < 2; step++ {
		v3.R16TestGlobalStepDelta(t, rt, .5)
		for i, id := range []uint64{101, 102} {
			rt.Publish(t, id, worlds[i], view.NativeCamera, view.Revision, uint32((step+1)*500), uint32(3000+step*500))
		}
	}
	return v3.TakeSceneModelTextures(scene), rt
}
func TestR112PRE2VertexPullingGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行R112实际GPU父")
	}
	output := os.Getenv("TERRAIN_V3_R112_GPU_OUTPUT_DIRECTORY")
	want, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r112-pre2-stream-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), want) {
		t.Fatal("R112缺唯一根预建版本槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R112输出槽须由根预建", err)
	}
	scene, rt := r112GPUScene(t)
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, r101GPUWidth, r101GPUHeight)
	h.view = r101GPUView()
	if err := h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, r101GPUWidth, r101GPUHeight)
	if err := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	capture := r101GPUCapture(t, h, rt, "two-cells", nil, 0)
	regions := []struct {
		Name string
		XY   [2]int
		Want [4]byte
	}{
		{"左cell0/首段", [2]int{80, 120}, [4]byte{128, 0, 0, 255}},
		{"右cell1/后段", [2]int{240, 120}, [4]byte{0, 64, 0, 255}},
		{"背景防漏画", [2]int{20, 20}, [4]byte{8, 12, 20, 255}},
	}
	var centers [][4]byte
	for _, region := range regions {
		var actual [4]byte
		copy(actual[:], capture.RGBA[(region.XY[1]*r101GPUWidth+region.XY[0])*4:])
		for c, v := range region.Want {
			delta := int(actual[c]) - int(v)
			if delta < 0 {
				delta = -delta
			}
			if delta > 2 || c == 3 && delta != 0 {
				t.Errorf("%s像素%v got=%v want=%v，RGB容差2/alpha严格", region.Name, region.XY, actual, region.Want)
			}
		}
		centers = append(centers, actual)
	}
	r97GPUWritePNG(t, filepath.Join(output, "two-cells.png"), capture)
	file, err := os.OpenFile(filepath.Join(output, "actual-r0.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(struct {
		Regions any
		Centers [][4]byte
		Receipt *v3.Receipt
	}{regions, centers, capture.Receipt})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal("R112实际图回执保存失败", err, closeErr)
	}
}
