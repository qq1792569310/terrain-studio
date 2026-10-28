package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 本轮只组装独立冻结旋转输入，真实observer、packet旁录和完成门复用R37最终台架。
func TestR38GameNodeRotationGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R38入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R38_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.17"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R38缺本版bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R38输出越界", err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R38输出须由根预建", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R38_GPU_ORACLE_PATH")
	expectedOracle, oracleErr := filepath.Abs(filepath.Join("..", "..", "tmp", "r38-game-node-rotation-20261029", "a", "gpu-expected-r0.json"))
	if !filepath.IsAbs(oraclePath) || oracleErr != nil || !strings.EqualFold(filepath.Clean(oraclePath), expectedOracle) {
		t.Fatal("R38缺独立oracle绝对路径")
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle r37GPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Sources) != 2 || len(oracle.Objects) != 4 || len(oracle.Controls) < 1 || len(oracle.Controls) > 6 || len(oracle.Textures) != 2 {
		t.Fatal("R38独立oracle形状错误", err)
	}
	e := oracle.Expected
	if e.SceneCount != 1 || e.ImageCopyCount != 1 || e.Width != 512 || e.Height != 512 || e.ControlPixels != 81*len(oracle.Controls) || e.ControlPixels > 486 || e.Tolerance != 0 || e.GroundRuns != 4 || e.ModelRuns != 4 || e.PRE2Runs != 1 || e.RibbonRuns != 2 || e.TotalRuns != 11 {
		t.Fatal("R38事前冻结规模错误", e)
	}
	view := gpuView(512, 512)
	if oracle.View.View != view.View || oracle.View.Projection != view.Projection || oracle.View.Eye != view.NativeCamera.Eye || oracle.View.Target != view.NativeCamera.Target || oracle.View.Direction != view.NativeCamera.Direction || oracle.View.Clear != view.Clear {
		t.Fatal("R38独立冻结相机与实际提交不同")
	}
	input := gpuScene()
	input.Models = nil
	input.Objects = nil
	texture := oracle.Textures[0]
	if texture.Width != 1 || texture.Height != 1 || texture.SamplerFlags != 2 || len(texture.RGBABase64) != 4 {
		t.Fatal("R38冻结单mip纹理错误")
	}
	input.Textures[1].Levels = []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), texture.RGBABase64...)}}
	if oracle.Textures[1].SamplerFlags != 10 || !bytes.Equal(oracle.Textures[1].RGBABase64, texture.RGBABase64) {
		t.Fatal("R38独立bad纹理输入错误")
	}
	textureKeys := map[uint32]v3.AssetKey{2: {2}}
	bindTexture := func(binding *v3.ModelTextureBinding) {
		flags := binding.NativeSamplerFlags
		if flags != 2 && flags != 6 && flags != 10 {
			t.Fatal("R38原TEXS采样资格漂移", flags)
		}
		key, exists := textureKeys[flags]
		if !exists {
			key = v3.AssetKey{byte(100 + flags)}
			textureKeys[flags] = key
			input.Textures = append(input.Textures, v3.TextureAsset{Key: key, ModelSampler: true, NativeSamplerFlags: flags, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), texture.RGBABase64...)}}})
		}
		binding.Texture, binding.SourceKey = key, v3.LogicalSourceKey(key)
	}
	bySource := map[string]v3.ModelAsset{}
	for i, source := range oracle.Sources {
		if source.SourceBytes != len(source.SourceBase64) || len(source.SourceBase64) < 16 || string(source.SourceBase64[:8]) != "MDLXVERS" || !source.Mesh || source.ID == "" {
			t.Fatal("R38独立raw/首VERS/GEOS不完整", source.ID)
		}
		a := v3.R37TestCompileAsset(t, source.SourceBase64, byte(40+i), source.Mesh, source.PRE2, source.Ribbon)
		for i := range a.Textures {
			bindTexture(&a.Textures[i])
		}
		for i := range a.PRE2Textures {
			bindTexture(&a.PRE2Textures[i].Binding)
		}
		for i := range a.RibbonTextures {
			bindTexture(&a.RibbonTextures[i].Binding)
		}
		if a.Definition.Info().NodeDomain != mdx.ClassicNodeGameArithmetic || a.Definition.Info().ScalarDomain != mdx.ClassicScalarGame || a.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 {
			t.Fatal("R38正式Game节点入口策略错误")
		}
		if _, exists := bySource[source.ID]; exists {
			t.Fatal("R38源ID重复")
		}
		bySource[source.ID] = a
		input.Models = append(input.Models, a)
	}
	assets := map[v3.ObjectID]v3.ModelAsset{}
	times := map[v3.ObjectID]mdx.ClassicTime{}
	var mixedAssets []v3.ModelAsset
	var mixedIDs []uint64
	for i, gold := range oracle.Objects {
		if gold.Slot != uint32(i) || gold.Time.Sequence != 0 || gold.Time.GlobalElapsedMS != 900 {
			t.Fatal("R38冻结对象序/时基错误", gold)
		}
		a, ok := bySource[gold.Source]
		if !ok {
			t.Fatal("R38对象源不在冻结目录")
		}
		id := v3.ObjectID{Slot: gold.Slot, Generation: 1}
		assets[id], times[id] = a, gold.Time
		input.Objects = append(input.Objects, v3.Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: gold.World, Appearance: gpuAppearance()})
		if a.Ribbon != nil {
			if !gold.AllBad || gold.ModelInstanceID == 0 || a.PRE2 == nil || gold.Speed != 0 || gold.IncrementMS != 500 || gold.FirstTick != 3000 || gold.SecondTick != 3500 {
				t.Fatal("R38坏mixed必须含真实三消费者")
			}
			mixedAssets = append(mixedAssets, a)
			mixedIDs = append(mixedIDs, gold.ModelInstanceID)
		} else if gold.AllBad {
			t.Fatal("R38全坏目标没有真实FX")
		}
	}
	if len(mixedAssets) != 1 {
		t.Fatal("R38必须仅一只实际坏mixed模型")
	}
	for _, control := range oracle.Controls {
		if control.PatchRadius != 4 || control.Tolerance != 0 || len(control.PatchPixels) != 81 {
			t.Fatal("R38独立81点展开错误")
		}
		for i, pixel := range control.PatchPixels {
			if pixel.X != control.ControlPixel[0]-4+i%9 || pixel.Y != control.ControlPixel[1]-4+i/9 || pixel.RGBA != control.RGBA || pixel.X < 0 || pixel.X >= 512 || pixel.Y < 0 || pixel.Y >= 512 {
				t.Fatal("R38独立控点坐标或RGBA不一致")
			}
		}
	}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = view
	h.view.Revision++
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R38drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R38交换链未稳定")
	}
	rt := v3.R16TestNewRuntime(t, input.DocID, mixedAssets, mixedIDs)
	rt.Objects = map[v3.ObjectID]uint64{}
	for _, gold := range oracle.Objects {
		if gold.ModelInstanceID != 0 {
			rt.Objects[v3.ObjectID{Slot: gold.Slot, Generation: 1}] = gold.ModelInstanceID
		}
	}
	for _, gold := range oracle.Objects {
		if gold.ModelInstanceID == 0 {
			continue
		}
		v3.R37TestPublish(t, rt, h.renderer, gold.ModelInstanceID, gold.World, uint32(gold.Time.FrameMS), gold.FirstTick, gold.Time.GlobalElapsedMS)
		v3.R37TestAssertFirstActive(t, rt, h.renderer)
		v3.R16TestGlobalStepDelta(t, rt, .25)
		v3.R37TestPublishHeld(t, rt, h.renderer, gold.ModelInstanceID, gold.World, gold.SecondTick, gold.IncrementMS)
		actual := rt.Publications[gold.ModelInstanceID].ClassicInput(255).Time
		actualGlobal := rt.Publications[gold.ModelInstanceID].Info().PreviewGlobalElapsedMS
		if actual.Sequence != gold.Time.Sequence || actual.FrameMS != gold.Time.FrameMS || actualGlobal != gold.Time.GlobalElapsedMS || rt.PRE2.Cost().LiveParticles != uint64(e.PRE2Particles) || rt.States[gold.ModelInstanceID].Cost().LivePairs != 2 {
			t.Fatal("R38真实发布时基/8出生/2环点不等独立目标", actual, actualGlobal, gold.Time, rt.PRE2.Cost(), rt.States[gold.ModelInstanceID].Cost())
		}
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
	observer := &r37GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, oracle: &oracle, observations: map[rendering.SceneFrameIdentity]r37GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r37GPUCapture(t, h, assets, times, rt)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R38唯一copy/同身份回执未闭")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R38完成读回不是同颜色附件")
		}
	}
	if images != 1 {
		t.Fatal("R38完成图像数错误")
	}
	type checkedControl struct {
		Case                 string
		XY                   [2]int
		Want                 [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}
	var controls []checkedControl
	passed, checked := true, 0
	for _, gold := range oracle.Controls {
		c := checkedControl{Case: gold.Case, XY: gold.ControlPixel, Want: gold.RGBA}
		for _, pixel := range gold.PatchPixels {
			at := (pixel.Y*512 + pixel.X) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			c.Pixels++
			checked++
			if got != pixel.RGBA {
				c.FailedPixels++
				if c.FailedPixels == 1 {
					t.Errorf("R38控点%s(%d,%d)=%v want=%v，容差0", gold.Case, pixel.X, pixel.Y, got, pixel.RGBA)
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
		controls = append(controls, c)
	}
	if checked != e.ControlPixels {
		t.Fatal("R38控点分母错误")
	}
	file, err := os.OpenFile(filepath.Join(output, "game-node-rotation.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal(encodeErr, closeErr)
	}
	receipt := struct {
		Schema, Width, Height, SceneCount, ImageCopyCount, ComponentTolerance, CheckedPixels int
		Version                                                                              string
		Passed, ActualGPUExecuted, NativePixelGold                                           bool
		AllBadGEOS, AllBadPRE2, AllBadRibbon, FiniteArithmetic, FiniteNeighbour              bool
		OraclePath                                                                           string
		Observation                                                                          r37GPUObservation
		Receipt                                                                              *v3.Receipt
		Controls                                                                             []checkedControl
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.17", passed, true, false, ob.AllBadGEOS, ob.AllBadPRE2, ob.AllBadRibbon, ob.FiniteArithmetic, ob.FiniteNeighbour, oraclePath, ob, capture.Receipt, controls}
	body, err = json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal("R38回执只能含bits/分类，不得marshal裸NaN", err)
	}
	file, err = os.OpenFile(filepath.Join(output, "game-node-rotation-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；有限Game节点与全坏GEOS/PRE2/RIBB，单scene/copy/%d控点，通过=%t", checked, passed)
}
