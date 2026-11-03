package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r70GPUObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	ImageReadback                       rendering.SceneImageReadback
	Flight                              v3.R70DNCFlightFact
}
type r70GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	oracle       v3.R70DNCOracle
	observations map[rendering.SceneFrameIdentity]r70GPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

// 继承现有实际buffer观察，不给地表camera追加TransferSource。
func (o *r70GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget {
			o.t.Fatal("R70实际pass与Present目标不同")
		}
		desc, err := o.owner.TargetDescription(packet.PresentTarget)
		if err != nil || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != packet.Identity.ViewEpoch ||
			len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm ||
			desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 ||
			desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore {
			o.t.Fatal("R70真实RGBA/D32目标不符", desc, err)
		}
		color, err := o.owner.TargetColor(packet.PresentTarget, 0)
		if err != nil || !color.Valid() {
			o.t.Fatal("R70缺颜色附件", err)
		}
		depth, err := o.owner.TargetDepth(packet.PresentTarget)
		if err != nil || !depth.Valid() || depth == color {
			o.t.Fatal("R70缺深度附件", err)
		}
		fact := v3.R70TestInspectPacket(o.t, o.h.renderer, packet, o.oracle, true)
		observation := r70GPUObservation{Target: packet.Passes[0].Target, PresentTarget: packet.PresentTarget, Color: color, Depth: depth, Description: desc, Flight: fact}
		seenModel := false
		entry := o.frames[packet.Identity]
		if entry == nil {
			o.t.Fatal("R70缺同token buffer观察")
		}
		for i, upload := range packet.Uploads {
			if upload.Target.Resource != fact.ModelUniform {
				continue
			}
			if i == 0 {
				o.t.Fatal("R70模型页不能冒作camera")
			}
			tag := uint64(0x52330000 + i)
			if _, ok := entry.expected[tag]; !ok || entry.ranges[tag] != upload.Target {
				o.t.Fatal("R70模型页未进入实际读回范围", tag)
			}
			seenModel = true
		}
		if !seenModel {
			o.t.Fatal("R70缺实际模型uniform读回")
		}
		if len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R70单packet出现多次图像copy")
		}
		if len(packet.ImageReadbacks) == 1 {
			observation.ImageReadback = packet.ImageReadbacks[0]
			if observation.ImageReadback.Source != color || observation.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R70图像copy不是同一颜色附件")
			}
		}
		o.imageCopies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = observation
	}
	return packets, nil
}

func r70CheckModelSource(t *testing.T, asset v3.ModelAsset, o v3.R70DNCOracle) {
	t.Helper()
	geo := asset.Definition.ExportGeometry()
	if len(geo.Geosets) != 1 || len(geo.Geosets[0].Vertices) != 9 || len(geo.Geosets[0].Normals) != 9 ||
		len(geo.Geosets[0].Draws) != 1 || !reflect.DeepEqual(geo.Geosets[0].Draws[0].Indices, o.SourceIndices[:]) {
		t.Fatal("R70真实模型源几何或WORD不同", geo)
	}
	for i := 0; i < 3; i++ {
		for axis := 0; axis < 3; axis++ {
			if math.Float32bits(geo.Geosets[0].Vertices[3*i+axis]) != math.Float32bits(o.ModelVertices[i][axis]) ||
				math.Float32bits(geo.Geosets[0].Normals[3*i+axis]) != math.Float32bits(o.ModelNormals[i][axis]) {
				t.Fatal("R70真实模型顶点或法线不同", i, axis)
			}
		}
	}
}

func TestR70DNCColorGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R70入口显式执行实际Vulkan门")
	}
	o, oraclePath := v3.R70TestReadOracle(t)
	output := os.Getenv("TERRAIN_V3_R70_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.44", "verification", "r70-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), root) {
		t.Fatal("R70缺根预建的唯一GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R70 GPU槽须由根预建", err)
	}
	scene := gpuScene()
	scene.Environment = v3.R70TestSampleEnvironment(t, o)
	for i := range scene.Textures {
		if scene.Textures[i].Key != (v3.AssetKey{1}) && scene.Textures[i].Key != (v3.AssetKey{2}) {
			continue
		}
		for level := range scene.Textures[i].Levels {
			pixels := scene.Textures[i].Levels[level].Pixels
			if len(pixels)%4 != 0 {
				t.Fatal("R70白纹理像素布局无效")
			}
			for p := 0; p < len(pixels); p += 4 {
				copy(pixels[p:p+4], o.TextureRGBA[:])
			}
		}
	}
	lit := gpuClassicAsset(v3.AssetKey{3}, v3.AssetKey{2}, false, true, false, 0, 1)
	unlit := gpuClassicAsset(v3.AssetKey{4}, v3.AssetKey{2}, false, true, false, 0, 1)
	modelSource := gpuClassicSource(false, true, false, 0, 1)
	needle := "Layer { FilterMode None, TwoSided,"
	if strings.Count(modelSource, needle) != 1 {
		t.Fatal("R70原模型层不唯一")
	}
	modelSource = strings.Replace(modelSource, needle, "Layer { FilterMode None, TwoSided, Unshaded,", 1)
	unlit.Definition, err = mdx.CompileClassic([]byte(modelSource), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R70真实Unshaded模型未编译", err)
	}
	r70CheckModelSource(t, lit, o)
	r70CheckModelSource(t, unlit, o)
	world1, world2 := gpuIdentity(), gpuIdentity()
	world1[12], world2[12] = o.ModelWorldX[0], o.ModelWorldX[1]
	scene.Models = []v3.ModelAsset{lit, unlit}
	scene.Objects = []v3.Object{
		{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: lit.Key, ModelSourceKey: lit.SourceKey, World: world1, Appearance: gpuAppearance()},
		{ID: v3.ObjectID{Slot: 2, Generation: 1}, Asset: unlit.Key, ModelSourceKey: unlit.SourceKey, World: world2, Appearance: gpuAppearance()},
	}
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R70TestView(o, h.view.Revision+1)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal("R70独立相机未被接纳", err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R70实际drawable尺寸不同", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R70交换链尺寸不同")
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
	observer := &r70GPUObserver{
		r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}},
		t:             t, owner: owner, oracle: o, observations: map[rendering.SceneFrameIdentity]r70GPUObservation{}, scenes: map[uint64]bool{},
	}
	h.host.SetSceneFrameSource(observer)
	capture := h.capture(t, "R70双域唯一读回")
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[identity]
	if !ok || observation.Flight.Identity != capture.Receipt.Identity || !observation.ImageReadback.Source.Valid() || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R70唯一copy或同token身份不符", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 ||
			result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != observation.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R70完成图像不是同一颜色附件")
		}
	}
	if images != 1 {
		t.Fatal("R70实际完成图像数不同", images)
	}
	type checkedControl struct {
		Case                 string
		Expected             [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}
	var controls []checkedControl
	checked, passed := 0, true
	for _, gold := range o.Controls {
		control := checkedControl{Case: gold.Case, Expected: gold.RGBA}
		for _, point := range gold.Pixels {
			at := (point[1]*512 + point[0]) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			checked++
			control.Pixels++
			matches := true
			for channel, value := range got {
				delta := int(value) - int(gold.RGBA[channel])
				if delta < 0 {
					delta = -delta
				}
				matches = matches && delta <= int(o.Tolerance[channel])
			}
			if !matches {
				control.FailedPixels++
				if control.FailedPixels == 1 {
					t.Errorf("R70控点%s(%d,%d)=%v want=%v tolerance=%v", gold.Case, point[0], point[1], got, gold.RGBA, o.Tolerance)
				}
			}
		}
		control.Passed = control.FailedPixels == 0 && control.Pixels == len(gold.Pixels)
		passed = passed && control.Passed
		controls = append(controls, control)
	}
	if checked != 3 {
		t.Fatal("R70独立控点分母不同", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "dnc-color.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal("R70 PNG写入失败", encodeErr, closeErr)
	}
	receipt := struct {
		Version                                    string
		Passed, ActualGPUExecuted, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Receipt                                    *v3.Receipt
		Observation                                r70GPUObservation
		Tolerance                                  [4]byte
		Controls                                   []checkedControl
	}{"0.17.44", passed, true, false, len(observer.scenes), observer.imageCopies, checked, oraclePath, capture.Receipt, observation, o.Tolerance, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "dnc-color-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal("R70回执写入失败", writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；Terrain/Unit双域、Unshaded、单scene/copy、%d个独立控点，通过=%t", checked, passed)
}
