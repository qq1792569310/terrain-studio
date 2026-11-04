//go:build windows

package render_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const r101GPUWidth, r101GPUHeight = 320, 240

// 只用既有真实编译与联合运行态；两源各含一个PRE2和一个RIBB，不注入手写quad。
func r101GPUScene(t *testing.T) (v3.InitialScene, *v3.R16TestRuntime) {
	t.Helper()
	scene := gpuScene()
	scene.DocID, scene.ModelState.DocID = "R101两族效果局部灯", "R101两族效果局部灯"
	scene.Models, scene.Objects = nil, nil
	scene.Environment.Unit = v3.LightingState{Ambient: [3]float32{.125, .125, .125}}
	for i := range scene.Textures {
		if scene.Textures[i].Key == (v3.AssetKey{2}) {
			scene.Textures[i].Levels[0].Pixels = []byte{255, 255, 255, 255}
		}
	}
	for i, unshaded := range []string{"", "Unshaded,"} {
		// 通用节点位移使用常量单键轨道；显式SEQS使键进入编译窗，保原几何偏移和像素期望。
		body := fmt.Sprintf(`Version {FormatVersion 800,}
Sequences 1 {Anim "Stand" {Interval {0,10000},}}
Textures 1 {Bitmap {Image "r101-white.blp",}}
Materials 1 {Material {Layer {FilterMode None, TwoSided, %s static TextureID 0, static Alpha 1,}}}
RibbonEmitter "R101-ribbon" {
 ObjectId 0, Translation 1 {DontInterp, 0:{-20,0,0},}
 static HeightAbove 6, static HeightBelow 6, static Alpha 1, static Color {1,1,1},
 LifeSpan 20, EmissionRate 4, Rows 1, Columns 1, static TextureSlot 0, MaterialID 0, Gravity 0,
}
ParticleEmitter2 "R101-pre2" {
 ObjectId 1, Translation 1 {DontInterp, 0:{4,0,0},} %s ModelSpace, Blend, Head,
 static Speed 0, static Variation 0, static Latitude 0, static Gravity 0,
 LifeSpan 10, static EmissionRate 16, static Width 0, static Length 0,
 Rows 1, Columns 1, TailLength 0, Time 0.5,
 SegmentColor {Color {1,1,1},Color {1,1,1},Color {1,1,1},}
 Alpha {255,255,255}, ParticleScaling {6,6,6},
 LifeSpanUVAnim {0,0,1},DecayUVAnim {0,0,1},TailUVAnim {0,0,1},TailDecayUVAnim {0,0,1},
 TextureID 0, PriorityPlane 0, ReplaceableId 0,
}
PivotPoints 2 {{0,0,0},{0,0,0},}`, unshaded, unshaded)
		asset := v3.R16TestAsset(t, []byte(body), mdx.ClassicTextMDL, byte(201+i), false, true)
		scene.Models = append(scene.Models, asset)
		scene.Objects = append(scene.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: r101GPUWorld(i, 3), Appearance: gpuAppearance()})
	}
	rt := v3.R16TestNewRuntime(t, scene.DocID, scene.Models, []uint64{101, 102})
	view := r101GPUView()
	for step := 0; step < 4; step++ {
		v3.R16TestGlobalStepDelta(t, rt, .5)
		for i, id := range []uint64{101, 102} {
			rt.Publish(t, id, r101GPUWorld(i, step), view.NativeCamera, view.Revision, uint32((step+1)*500), uint32(3000+step*500))
		}
	}
	return v3.TakeSceneModelTextures(scene), rt
}

func r101GPUWorld(column, step int) [16]float32 {
	// 正旋转把RIBB的原up轴转进屏幕；历史沿X移动，两个节点的静态偏移形成分离的上下两区。
	world := [16]float32{0: 1, 6: 1, 9: -1, 12: float32(35 - 4*step), 13: float32(-39 + 32*column), 14: 31, 15: 1}
	return world
}

func r101GPUView() v3.ViewState {
	// origin由View求得(17,-23,131)；Eye刻意不同，仅保留原排序输入语义。
	return v3.ViewState{Revision: 2, Width: r101GPUWidth, Height: r101GPUHeight,
		Clear:        [4]float32{8.0 / 255, 12.0 / 255, 20.0 / 255, 1},
		View:         [16]float32{1: -1, 4: 1, 10: 1, 12: 23, 13: 17, 14: -131, 15: 1},
		Projection:   [16]float32{0: 1.0 / 32, 5: -1.0 / 24, 10: -1.0 / 200, 15: 1},
		NativeCamera: mdx.ClassicCamera{Present: true, Eye: [3]float32{99, 88, 77}, Target: [3]float32{99, 88, 76}, Direction: [3]float32{0, 0, -1}},
	}
}

// 沿既有RequestCapture、同身份新sample和真实complete/present双门；等待时不再推进逻辑效果。
func r101GPUCapture(t *testing.T, h *gpuHarness, rt *v3.R16TestRuntime, id string, lights []v3.LocalLight, previous uint64) v3.CaptureResult {
	t.Helper()
	before := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: before.DocID, Revision: before.AppliedRevision, CameraRevision: before.View.Revision, EnvironmentRevision: before.EnvironmentRevision, SimulationRevision: before.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for range 64 {
		input := rt.Input(t, h.renderer)
		input.LocalLights = lights
		if err := h.renderer.PrepareModelFrame(input); err != nil {
			t.Fatal("R101合法真实两族输入未到捕获", err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, ok := h.renderer.CaptureResult(id)
		if !ok || capture.State == v3.CaptureFailed {
			t.Fatal("R101真实截图丢失或失败", capture.Error)
		}
		if capture.State != v3.CaptureCompleted {
			continue
		}
		receipt := capture.Receipt
		if receipt == nil || receipt.Identity.DocID != before.DocID || receipt.Identity.Scene != before.Scene || receipt.Identity.Revision != before.AppliedRevision || receipt.Identity.CameraRevision != before.View.Revision || receipt.Identity.EnvironmentRevision != before.EnvironmentRevision || receipt.Identity.SimulationRevision != before.DesiredSimulationRevision || receipt.Identity.SampleSerial <= before.ReadySampleSerial || receipt.Identity.Token <= before.LastToken || receipt.Identity.View != 1 || receipt.Identity.ViewEpoch == 0 || receipt.Submission <= previous || receipt.DeviceEpoch == 0 || receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || receipt.FlightCount == 0 || receipt.FlightSlot >= receipt.FlightCount || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() || receipt.PRE2SampleHash == (v3.AssetKey{}) || receipt.RibbonSampleHash == (v3.AssetKey{}) || receipt.Width != r101GPUWidth || receipt.Height != r101GPUHeight || capture.Width != r101GPUWidth || capture.Height != r101GPUHeight || len(capture.RGBA) != r101GPUWidth*r101GPUHeight*4 {
			t.Fatal("R101同身份新帧、两族摘要或真实完成双门不闭", receipt)
		}
		h.renderer.ReleaseCapture(id)
		return capture
	}
	t.Fatal("R101截图超过既有64次等待界", h.renderer.Status())
	return v3.CaptureResult{}
}

func r101GPUControl(t *testing.T, capture v3.CaptureResult, name string, xy [2]int, want [4]byte) [4]byte {
	t.Helper()
	for y := xy[1] - 2; y <= xy[1]+2; y++ {
		for x := xy[0] - 2; x <= xy[0]+2; x++ {
			at := (y*r101GPUWidth + x) * 4
			for channel, expected := range want {
				delta := int(capture.RGBA[at+channel]) - int(expected)
				if delta < 0 {
					delta = -delta
				}
				if delta > 2 || channel == 3 && delta != 0 {
					t.Errorf("%s %s像素(%d,%d) got=%v want=%v，RGB容差2、alpha严格", capture.ID, name, x, y, capture.RGBA[at:at+4], want)
					return [4]byte(capture.RGBA[(xy[1]*r101GPUWidth+xy[0])*4:][:4])
				}
			}
		}
	}
	return [4]byte(capture.RGBA[(xy[1]*r101GPUWidth+xy[0])*4:][:4])
}

func TestR101FXLocalLightGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行R101唯一实际GPU父")
	}
	output := os.Getenv("TERRAIN_V3_R101_GPU_OUTPUT_DIRECTORY")
	wantOutput, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.52", "acceptance", "r101-fx-local-lights-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), wantOutput) {
		t.Fatal("R101缺根预建的唯一版本化GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R101输出槽须由根预建", err)
	}
	scene, rt := r101GPUScene(t)
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, r101GPUWidth, r101GPUHeight)
	h.view = r101GPUView()
	if err := h.renderer.SetView(h.view); err != nil {
		t.Fatal("R101已正交非零平移View未接纳", err)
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
	// 原q=0x3a03126f；每个顶点距点光约5000，6250.5/(1+q*d*d)约为0.5。
	// 先逐顶点受光、乘白色并clamp，再插值。实际索引引用顶点的C±24盒给绿色字节界[158.15,160.61]，故159±2。
	lights := []v3.LocalLight{{Point: true, Vector: [3]float32{17, -23, 5031}, Ambient: [3]float32{0, 6250.5, 0}, Intensity: 1, AmbientIntensity: 6250.5}}
	regions := [5]struct {
		Name string
		XY   [2]int
	}{{"PRE2受光", [2]int{80, 170}}, {"PRE2不受光", [2]int{240, 170}}, {"RIBB受光", [2]int{80, 70}}, {"RIBB不受光", [2]int{240, 70}}, {"背景防丢画", [2]int{160, 120}}}
	var actual []struct {
		Name              string
		Expected, Centers [5][4]byte
		Receipt           *v3.Receipt
	}
	previous := uint64(0)
	for phase, control := range []struct {
		Name   string
		Shaded [4]byte
	}{{"local-off", [4]byte{32, 32, 32, 255}}, {"local-on", [4]byte{32, 159, 32, 255}}, {"global-off", [4]byte{255, 255, 255, 255}}} {
		var frameLights []v3.LocalLight
		if phase != 0 {
			frameLights = lights
		}
		if phase == 2 {
			environment := scene.Environment
			environment.Revision++
			environment.LightingEnabled = false
			if err := h.renderer.SetEnvironment(environment); err != nil {
				t.Fatal(err)
			}
		}
		capture := r101GPUCapture(t, h, rt, control.Name, frameLights, previous)
		previous = capture.Receipt.Submission
		want := [5][4]byte{control.Shaded, {255, 255, 255, 255}, control.Shaded, {255, 255, 255, 255}, {8, 12, 20, 255}}
		var centers [5][4]byte
		for i, region := range regions {
			centers[i] = r101GPUControl(t, capture, region.Name, region.XY, want[i])
		}
		r97GPUWritePNG(t, filepath.Join(output, control.Name+".png"), capture)
		actual = append(actual, struct {
			Name              string
			Expected, Centers [5][4]byte
			Receipt           *v3.Receipt
		}{control.Name, want, centers, capture.Receipt})
	}
	file, err := os.OpenFile(filepath.Join(output, "actual-r0.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = json.NewEncoder(file).Encode(actual)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal("R101三图实际回执保存失败", err, closeErr)
	}
}
