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
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r49GPUOracle struct {
	SchemaVersion            int
	Policy                   string
	Version                  string
	Width, Height            int
	Eye, Target, Direction   [3]float32
	GameWorldX, LegacyWorldX float32
	Controls                 []struct {
		Name         string
		X, Y, Radius int
		RGBA         [4]byte
	}
	CheckedPixels   int
	NativePixelGold bool
}

func TestR49GameNodeLockZGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行R49真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R49_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.27"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R49缺少本版绝对输出槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R49输出不在本版内", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R49_GPU_ORACLE_PATH")
	expectedPath, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r49-game-node-camera-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), expectedPath) {
		t.Fatal("R49缺少本轮独立预期", err)
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle r49GPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r49-game-lockz-independent-r0" || oracle.Version != "0.17.27" || oracle.Width != 512 || oracle.Height != 512 || oracle.Eye != ([3]float32{0, -600, 800}) || oracle.Target != ([3]float32{}) || oracle.Direction != ([3]float32{0, .6, -.8}) || oracle.GameWorldX != -192 || oracle.LegacyWorldX != 192 || len(oracle.Controls) != 2 || oracle.CheckedPixels != 162 || oracle.NativePixelGold {
		t.Fatal("R49独立输入或控点合同不同", err)
	}
	game, legacy := v3.R49TestNodeLockZAssets(t)
	input := gpuScene()
	input.Models = []v3.ModelAsset{game, legacy}
	worldGame, worldLegacy := gpuIdentity(), gpuIdentity()
	worldGame[12], worldLegacy[12] = oracle.GameWorldX, oracle.LegacyWorldX
	ids := [2]v3.ObjectID{{Slot: 1, Generation: 1}, {Slot: 2, Generation: 1}}
	input.Objects = []v3.Object{
		{ID: ids[0], Asset: game.Key, ModelSourceKey: game.SourceKey, World: worldGame, Appearance: gpuAppearance()},
		{ID: ids[1], Asset: legacy.Key, ModelSourceKey: legacy.SourceKey, World: worldLegacy, Appearance: gpuAppearance()},
	}
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 512, 512)
	h.view = gpuView(512, 512)
	h.view.Revision++
	h.view.View = [16]float32{0: -1, 5: -.6, 6: .8, 9: -.8, 10: -.6, 14: -1000, 15: 1}
	h.view.NativeCamera = mdx.ClassicCamera{Present: true, Eye: oracle.Eye, Target: oracle.Target, Direction: oracle.Direction}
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
	rt := v3.R46TestMixedRuntime(t, input.DocID, game, [2]uint64{101, 102})
	rt.Assets[102] = legacy
	assets := map[v3.ObjectID]v3.ModelAsset{ids[0]: game, ids[1]: legacy}
	steps := [2]v3.R46TestPoseStep{{ID: 101, World: worldGame, Speed: 1, IncrementMS: 1}, {ID: 102, World: worldLegacy, Speed: 1, IncrementMS: 1}}
	v3.R46TestPublishBatch(t, rt, h.renderer, steps, 3000)
	v3.R16TestGlobalStepDelta(t, rt, .25)
	steps[0].IncrementMS, steps[1].IncrementMS = 250, 250
	v3.R46TestPublishBatch(t, rt, h.renderer, steps, 3500)
	v3.R49TestCheckNodePose(t, rt.Publications[101].NodePose())
	if rt.Publications[101].ClassicInput(255).NodePose != rt.Publications[101].NodePose() || rt.Publications[102].Info().NodeDomain != mdx.ClassicNodeLegacy {
		t.Fatal("双域publication不是各自真实姿态")
	}
	if err = h.renderer.PrepareModelFrame(v3.R37TestFrozenInput(t, h.renderer, assets, nil, rt)); err != nil {
		t.Fatal("双域实际节点结果未进入renderer", err)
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
	if !ok || images != 1 || len(observer.scenes) != 1 || observer.imageCopies != 1 || len(fact.Geosets) != 2 || len(fact.PRE2) != 2 || len(fact.Ribbon) != 2 || fact.PRE2Stats.LiveParticles == 0 || fact.RibbonStats.WordIndices == 0 {
		t.Fatal("同帧缺双域GEOS、真实出生、非空Ribbon或唯一图像", fact)
	}
	for _, geo := range fact.Geosets {
		if len(geo.Groups) != 1 || !geo.UploadedGroups || geo.Object.Generation != 1 {
			t.Fatal("实际GEOS组或上传不符", geo)
		}
		switch geo.Object.Slot {
		case 1:
			if geo.NodeDomain != mdx.ClassicNodeGameArithmetic || math.Float32frombits(geo.Groups[0][6]) != 0 || math.Float32frombits(geo.Groups[0][7]) != 0 || geo.Groups[0][8] != 0x3f800000 {
				t.Fatal("Game无轨后继第三列不符", geo)
			}
			for _, i := range []int{0, 1, 2, 3, 4, 5, 9, 10, 11} {
				if !math.IsNaN(float64(math.Float32frombits(geo.Groups[0][i]))) {
					t.Fatal("Game实际上传缺NaN类别", geo)
				}
			}
		case 2:
			if geo.NodeDomain != mdx.ClassicNodeLegacy {
				t.Fatal("有限对照节点域不符", geo)
			}
			for _, bits := range geo.Groups[0] {
				if !r37BitsFinite(bits) {
					t.Fatal("Legacy节点组不是有限对照", geo)
				}
			}
		default:
			t.Fatal("出现非预期对象", geo.Object)
		}
	}
	for _, fx := range append(append([]v3.R37NodeFXFact{}, fact.PRE2...), fact.Ribbon...) {
		if fx.ReferencedVertices == 0 {
			t.Fatal("特效没有实际引用顶点", fx)
		}
		switch fx.Model {
		case 101:
			if fx.NodeDomain != mdx.ClassicNodeGameArithmetic || fx.NonfiniteReferencedVertices != fx.ReferencedVertices {
				t.Fatal("Game特效没有传播实际非有限位置", fx)
			}
		case 102:
			if fx.NodeDomain != mdx.ClassicNodeLegacy || fx.NonfiniteReferencedVertices != 0 {
				t.Fatal("Legacy特效不是有限对照", fx)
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
	file, err := os.OpenFile(filepath.Join(output, "node-lockz.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
	}{"0.17.27", true, true, false, len(observer.scenes), observer.imageCopies, checked, oraclePath, fact, capture.Receipt}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "node-lockz-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write(encoded)
	closeErr = file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	t.Logf("actualGPUExecuted=true；同源双域GEOS/PRE2/RIBB、同一完成回执、%d控点", checked)
}
