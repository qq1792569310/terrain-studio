//go:build windows

package render_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR116PRE2FinalDrawQualificationGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行实际GPU门")
	}
	output := os.Getenv("TERRAIN_V3_R116_GPU_OUTPUT_DIRECTORY")
	if output == "" {
		t.Skip("未提供根预建R116输出槽")
	}
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r116-pre2-qualification-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R116输出不是冻结版槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("输出目录须根预建", err)
	}
	// 沿R101已画出的两族几何／寿命／相机，只补真实MODL及普通来源tag；不注入quad。
	const source = `Version {FormatVersion 800,}
Model "R116" {MinimumExtent {1024,-1,-1},MaximumExtent {1026,1,1},BoundsRadius 2,}
Sequences 1 {Anim "Stand" {Interval {0,10000},}}
Textures 1 {Bitmap {Image "r116-white.blp",}}
Materials 1 {Material {Layer {FilterMode None,TwoSided,Unshaded,static TextureID 0,static Alpha 1,}}}
RibbonEmitter "R116-ribbon" {
 ObjectId 0,Translation 1 {DontInterp,0:{-20,0,0},}
 static HeightAbove 6,static HeightBelow 6,static Alpha 1,static Color {1,1,1},
 LifeSpan 20,EmissionRate 4,Rows 1,Columns 1,static TextureSlot 0,MaterialID 0,Gravity 0,
}
ParticleEmitter2 "R116-pre2" {
 ObjectId 1,Translation 1 {DontInterp,0:{4,0,0},} Unshaded,ModelSpace,Blend,Head,
 static Speed 0,static Variation 0,static Latitude 0,static Gravity 0,
 LifeSpan 10,static EmissionRate 16,static Width 0,static Length 0,
 Rows 1,Columns 1,TailLength 0,Time 0.5,
 SegmentColor {Color {1,1,1},Color {1,1,1},Color {1,1,1},}
 Alpha {255,255,255},ParticleScaling {6,6,6},
 LifeSpanUVAnim {0,0,1},DecayUVAnim {0,0,1},TailUVAnim {0,0,1},TailDecayUVAnim {0,0,1},
 TextureID 0,PriorityPlane 0,ReplaceableId 0,
}
PivotPoints 2 {{0,0,0},{0,0,0},}`
	a := v3.R16TestAsset(t, []byte(source), mdx.ClassicTextMDL, 216, false, true)
	a.HasRootExtent = true
	a.RootExtent = mdx.ModelExtent{Radius: 2, Minimum: [3]float32{1024, -1, -1}, Maximum: [3]float32{1026, 1, 1}}
	scene := gpuScene()
	scene.DocID, scene.ModelState.DocID = "R116普通自身最终资格", "R116普通自身最终资格"
	scene.Models = []v3.ModelAsset{a}
	scene.Objects = nil
	scene.Environment.Unit = v3.LightingState{Ambient: [3]float32{.125, .125, .125}}
	for i := range scene.Textures {
		if scene.Textures[i].Key == (v3.AssetKey{2}) {
			scene.Textures[i].Levels[0].Pixels = []byte{255, 255, 255, 255}
		}
	}
	for i := 0; i < 2; i++ {
		scene.Objects = append(scene.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: r101GPUWorld(i, 3), Appearance: gpuAppearance(), DoodadVisibility: i == 0})
	}
	rt := v3.R16TestNewRuntime(t, scene.DocID, []v3.ModelAsset{a, a}, []uint64{101, 102})
	view := r101GPUView()
	for step := 0; step < 4; step++ {
		v3.R16TestGlobalStepDelta(t, rt, .5)
		for i, id := range []uint64{101, 102} {
			rt.Publish(t, id, r101GPUWorld(i, step), view.NativeCamera, view.Revision, uint32((step+1)*500), uint32(3000+step*500))
		}
	}
	h := startGPUScene(t, v3.TakeSceneModelTextures(scene))
	r6GPUResize(t, h, r101GPUWidth, r101GPUHeight)
	h.view = view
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
	lights := []v3.LocalLight{{Point: true, Vector: [3]float32{17, -23, 5031}, Ambient: [3]float32{0, 6250.5, 0}, Intensity: 1, AmbientIntensity: 6250.5}}
	capture := r101GPUCapture(t, h, rt, "final-qualification", lights, 0)
	controls := []struct {
		Name  string
		Pixel [2]int
		RGBA  [4]byte
	}{
		{"普通自身P2应空", [2]int{80, 170}, [4]byte{8, 12, 20, 255}},
		{"同源非普通P2保画", [2]int{240, 170}, [4]byte{255, 255, 255, 255}},
		{"普通自身RIBB仍同门", [2]int{80, 70}, [4]byte{8, 12, 20, 255}},
		{"同源非普通RIBB保画", [2]int{240, 70}, [4]byte{255, 255, 255, 255}},
		{"背景", [2]int{160, 120}, [4]byte{8, 12, 20, 255}},
	}
	for _, control := range controls {
		r101GPUControl(t, capture, control.Name, control.Pixel, control.RGBA)
	}
	stats := h.renderer.Status().PRE2
	if stats.Emitters != 2 || stats.Collected != 2 || stats.Accepted != 1 || stats.Draws != 1 || stats.LiveParticles == 0 {
		t.Fatal("完整逻辑目录／最终实际draw不同", stats)
	}
	r97GPUWritePNG(t, filepath.Join(output, "qualification.png"), capture)
	file, err := os.OpenFile(filepath.Join(output, "actual-r0.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(struct {
		Receipt  *v3.Receipt
		PRE2     v3.PRE2FrameStats
		Controls any
	}{capture.Receipt, stats, controls})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}
