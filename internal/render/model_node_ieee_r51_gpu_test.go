package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/app"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r51GPUOracle struct {
	SchemaVersion   int
	Policy, Version string
	Width, Height   int
	FOV, Near, Far  float64
	Clear           [4]float32
	Views           []struct {
		Eye, Target [3]float64
		Direction   [3]float32
		View        [16]float32
	}
	Projection [16]float32
	Source     struct {
		Vertices [3][3]float32
		Normals  [3][3]float32
		TwoSided bool
	}
	Instances []struct {
		ModelInstanceID uint64
		World           [16]float32
	}
	Controls []struct {
		Name         string
		X, Y, Radius int
		RGBA         [4]byte
	}
	CheckedPixels, SceneCount, ImageCopyCount int
	NativePixelGold                           bool
}

func TestR51GameNodeNormalizationGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行R51真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R51_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.28"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R51缺少本版绝对输出槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R51输出不在本版内", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R51_GPU_ORACLE_PATH")
	expectedPath, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r51-game-node-ieee-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), expectedPath) {
		t.Fatal("R51缺少本轮独立预期", err)
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle r51GPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r51-game-node-normalization-independent-r0" || oracle.Version != "0.17.28" || oracle.Width != 512 || oracle.Height != 512 || oracle.FOV != math.Pi/2 || oracle.Near != 1 || oracle.Far != 2000 || oracle.Clear != ([4]float32{0, 0, 0, 1}) || len(oracle.Views) != 2 || len(oracle.Instances) != 2 || len(oracle.Controls) != 2 || oracle.CheckedPixels != 162 || oracle.SceneCount != 1 || oracle.ImageCopyCount != 1 || oracle.NativePixelGold {
		t.Fatal("R51独立输入或控点合同不同", err)
	}
	a := v3.R51TestNodeNormalizationAsset(t)
	geometry := a.Definition.ExportGeometry()
	if len(geometry.Geosets) != 1 || len(geometry.Geosets[0].Vertices) != 9 || len(geometry.Geosets[0].Normals) != 9 || !oracle.Source.TwoSided {
		t.Fatal("R51实际源缺少独立三角")
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if geometry.Geosets[0].Vertices[i*3+j] != oracle.Source.Vertices[i][j] || geometry.Geosets[0].Normals[i*3+j] != oracle.Source.Normals[i][j] {
				t.Fatal("实际源几何不同于独立输入", i, j)
			}
		}
	}
	worlds := v3.R51TestNodeWorlds()
	for i := range worlds {
		if oracle.Instances[i].ModelInstanceID != uint64(101+i) || oracle.Instances[i].World != worlds[i] {
			t.Fatal("实际两个同源World不同于独立输入", i)
		}
	}
	input := gpuScene()
	input.Models = []v3.ModelAsset{a}
	ids := [2]v3.ObjectID{{Slot: 1, Generation: 1}, {Slot: 2, Generation: 1}}
	input.Objects = []v3.Object{
		{ID: ids[0], Asset: a.Key, ModelSourceKey: a.SourceKey, World: worlds[0], Appearance: gpuAppearance()},
		{ID: ids[1], Asset: a.Key, ModelSourceKey: a.SourceKey, World: worlds[1], Appearance: gpuAppearance()},
	}
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 512, 512)
	views := [2]v3.ViewState{}
	for i, declared := range oracle.Views {
		camera := app.Camera{Revision: uint64(i + 2), Eye: declared.Eye, Target: declared.Target, FOV: oracle.FOV, Near: oracle.Near, Far: oracle.Far}
		views[i], err = camera.View(oracle.Width, oracle.Height)
		if err != nil || views[i].View != declared.View || views[i].Projection != oracle.Projection || views[i].NativeCamera.Direction != declared.Direction {
			t.Fatal("真实Camera.View不同于独立有限相机", i, views[i], err)
		}
		views[i].Clear = oracle.Clear
	}
	h.view = views[0]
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
	rt := v3.R46TestMixedRuntime(t, input.DocID, a, [2]uint64{101, 102})
	assets := map[v3.ObjectID]v3.ModelAsset{ids[0]: a, ids[1]: a}
	steps := [2]v3.R46TestPoseStep{{ID: 101, World: worlds[0], Speed: 1, IncrementMS: 1}, {ID: 102, World: worlds[1], Speed: 1, IncrementMS: 1}}
	v3.R46TestPublishBatch(t, rt, h.renderer, steps, 3000)
	v3.R16TestGlobalStepDelta(t, rt, .25)
	steps[0].IncrementMS, steps[1].IncrementMS = 250, 250
	v3.R46TestPublishBatch(t, rt, h.renderer, steps, 3500)
	old := v3.R37TestFrozenInput(t, h.renderer, assets, nil, rt)
	if err = h.renderer.PrepareModelFrame(old); err != nil {
		t.Fatal("旧有限pose没有准备", err)
	}
	h.view = views[1]
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal("合法水平Camera.View没有接纳", err)
	}
	v3.R46TestPublishBatch(t, rt, h.renderer, steps, 4000)
	middle := v3.R37TestFrozenInput(t, h.renderer, assets, nil, rt)
	v3.R51TestCheckNodePoses(t, rt.Publications[101].NodePose(), rt.Publications[102].NodePose())
	if err = h.renderer.PrepareModelFrame(middle); err != nil {
		t.Fatal("新相机pose没有接纳独立sample", err)
	}
	v3.R16TestGlobalStepDelta(t, rt, .25)
	v3.R46TestPublishBatch(t, rt, h.renderer, steps, 4250)
	next := v3.R37TestFrozenInput(t, h.renderer, assets, nil, rt)
	if next.SampleSerial <= middle.SampleSerial || next.PosePublishSerial <= middle.PosePublishSerial {
		t.Fatal("后续出生没有独立真实事件")
	}
	v3.R51TestCheckOldAndNewEffects(t, old, next)
	if err = h.renderer.PrepareModelFrame(next); err != nil {
		t.Fatal("实际新旧效果没有进入renderer", err)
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
	observer := &r46GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, facts: map[rendering.SceneFrameIdentity]v3.R37NodePacketFact{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r37GPUCapture(t, h, assets, nil, rt)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	packet := observer.packets[identity]
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if len(packet.ImageReadbacks) != 1 || result.Image != packet.ImageReadbacks[0].Source || result.Tag != packet.ImageReadbacks[0].Tag || result.Width != 512 || result.Height != 512 || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("完成图像与同packet颜色附件不同")
		}
	}
	fact, ok := observer.facts[identity]
	if !ok || images != 1 || len(observer.scenes) != oracle.SceneCount || observer.imageCopies != oracle.ImageCopyCount || len(fact.Geosets) != 2 || len(fact.PRE2) != 2 || len(fact.Ribbon) != 2 || fact.PRE2Stats.LiveParticles == 0 || fact.RibbonStats.WordIndices == 0 {
		t.Fatal("同帧缺双实例GEOS、真实出生、非空Ribbon或唯一图像", fact)
	}
	for _, geo := range fact.Geosets {
		if len(geo.Groups) != 1 || !geo.UploadedGroups || geo.Object.Generation != 1 || geo.NodeDomain != mdx.ClassicNodeGameArithmetic {
			t.Fatal("实际GEOS组或上传不符", geo)
		}
		switch geo.Object.Slot {
		case 1:
			if geo.Groups[0][0] != 0x3f800000 || math.Float32frombits(geo.Groups[0][1]) != 0 || math.Float32frombits(geo.Groups[0][2]) != 0 {
				t.Fatal("锁X平行未保第一列", geo)
			}
			for i := 3; i < 12; i++ {
				if !math.IsNaN(float64(math.Float32frombits(geo.Groups[0][i]))) {
					t.Fatal("实际上传缺原NaN类别", geo)
				}
			}
		case 2:
			for _, word := range geo.Groups[0] {
				if !r37BitsFinite(word) {
					t.Fatal("同源邻居不是有限节点组", geo)
				}
			}
		default:
			t.Fatal("出现非预期对象", geo.Object)
		}
	}
	for _, fx := range append(append([]v3.R37NodeFXFact{}, fact.PRE2...), fact.Ribbon...) {
		if fx.ReferencedVertices == 0 || fx.NodeDomain != mdx.ClassicNodeGameArithmetic {
			t.Fatal("特效没有实际Game引用顶点", fx)
		}
		switch fx.Model {
		case 101:
			if fx.NonfiniteReferencedVertices == 0 || fx.NonfiniteReferencedVertices == fx.ReferencedVertices {
				t.Fatal("平行实例未保有限旧尾与新非有限顶点", fx)
			}
		case 102:
			if fx.NonfiniteReferencedVertices != 0 {
				t.Fatal("有限邻居特效被污染", fx)
			}
		default:
			t.Fatal("出现非预期特效实例", fx.Model)
		}
	}
	checked := 0
	for _, control := range oracle.Controls {
		if control.Radius != 4 || control.X < 4 || control.X >= 508 || control.Y < 4 || control.Y >= 508 {
			t.Fatal("独立控区越界", control)
		}
		for y := control.Y - control.Radius; y <= control.Y+control.Radius; y++ {
			for x := control.X - control.Radius; x <= control.X+control.Radius; x++ {
				at := (y*512 + x) * 4
				if got := [4]byte(capture.RGBA[at : at+4]); got != control.RGBA {
					t.Fatalf("独立控点%s(%d,%d)=%v want=%v", control.Name, x, y, got, control.RGBA)
				}
				checked++
			}
		}
	}
	if checked != oracle.CheckedPixels {
		t.Fatal("实际控点数不符", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "node-ieee.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	result := struct {
		Version                                    string
		Passed, ActualGPUExecuted, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Packet                                     v3.R37NodePacketFact
		Receipt                                    *v3.Receipt
	}{"0.17.28", true, true, false, len(observer.scenes), observer.imageCopies, checked, oraclePath, fact, capture.Receipt}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "node-ieee-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write(encoded)
	closeErr = file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	t.Logf("actualGPUExecuted=true；同源双实例GEOS/PRE2/RIBB、同一完成回执、%d控点", checked)
}
