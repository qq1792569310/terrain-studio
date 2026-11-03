package render_test

import (
	"bytes"
	"encoding/binary"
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
	"terrainstudiokaijuv3/internal/app"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r55GPUOracle struct {
	v3.R55MotionOracle
	View struct {
		Eye, Target    [3]float64
		FOV, Near, Far float64
		Width, Height  int
		ViewBits       [16]uint32
		ProjectionBits [16]uint32
	}
	Expected struct {
		VerticesBits  [4][3]uint32
		Indices       [6]uint32
		Descriptor    [6]uint32
		AlphaRef      uint32
		PipelineFlags uint32
		QueueWords    [6]uint32
	}
	Controls []struct {
		XY          [2]int
		RGBA        [4]byte
		Tolerance   [4]byte
		PatchPixels [][2]int
	}
}

type r55GPUObservation struct {
	Color, Depth  rendering.SceneResourceRef
	ImageReadback rendering.SceneImageReadback
	Packet        v3.R41VisibilityPacketFact
}

type r55GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	runtime      *v3.R41VisibilityRuntime
	oracle       *r55GPUOracle
	source       v3.LogicalSourceKey
	definition   mdx.ClassicDefinitionKey
	observations map[rendering.SceneFrameIdentity]r55GPUObservation
	scenes       map[uint64]bool
	copies       int
}

func (o *r55GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget {
			o.t.Fatal("R55实际pass与present目标不同")
		}
		desc, e := o.owner.TargetDescription(packet.PresentTarget)
		if e != nil || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].LoadOp != gpu_types.AttachmentLoadOpClear || desc.Colors[0].Clear != ([4]float32{0, 0, 0, 1}) {
			o.t.Fatal("R55实际UNORM目标或D32深度附件不同", e, desc)
		}
		color, e := o.owner.TargetColor(packet.PresentTarget, 0)
		if e != nil {
			o.t.Fatal(e)
		}
		depth, e := o.owner.TargetDepth(packet.PresentTarget)
		if e != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R55实际颜色／深度附件无效", e)
		}
		fact, e := v3.R41TestInspectPacket(o.h.renderer, packet, o.runtime)
		if e != nil || len(fact.Draws) != 1 || len(fact.Sorted) != 1 || fact.Queue20 != 0 || fact.PRE2Stats.LiveParticles != 1 || fact.PRE2Stats.Vertices != 4 || fact.PRE2Stats.Indices != 6 || fact.Sorted[0].Words != o.oracle.Expected.QueueWords {
			o.t.Fatal("R55同token真实队列或完整粒子目录不同", e, fact)
		}
		draw := fact.Draws[0]
		if draw.Model != 101 || draw.Source != o.source || draw.Emitter.DefinitionKey != o.definition || draw.Binding.Texture != (v3.AssetKey{2}) || draw.Emitter.NodeDomain != mdx.ClassicNodeGameArithmetic || draw.Domain != mdx.PRE2VisibilityGame || draw.Emitter.SourceOrdinal != 0 || draw.Emitter.Generation != 1 || draw.Emitter.RuntimeFlags != o.oracle.Birth.ExpectedRuntimeFlags || len(draw.Emitter.Live) != 1 || draw.Emitter.Live[0].PoolSlot != o.oracle.Birth.ExpectedPoolSlot || v3.R55TestParticleWords(draw.Emitter.Live[0].Particle) != o.oracle.Birth.ExpectedParticleWords || draw.Descriptor != o.oracle.Expected.Descriptor || !reflect.DeepEqual(draw.Indices, o.oracle.Expected.Indices[:]) || len(draw.Vertices) != 4 || draw.Run == nil || !draw.Geometry.Valid() || !draw.Image.Valid() || len(draw.Push) != 96 {
			o.t.Fatal("R55真实particle／WORD／来源／run不同", draw)
		}
		if binary.LittleEndian.Uint32(draw.Push[64:]) != o.oracle.Expected.AlphaRef || binary.LittleEndian.Uint32(draw.Push[68:]) != o.oracle.Expected.PipelineFlags {
			o.t.Fatal("R55真实alpha阈值或pipeline flags不同")
		}
		for i, bits := range o.oracle.View.ProjectionBits {
			if binary.LittleEndian.Uint32(draw.Push[4*i:]) != bits {
				o.t.Fatal("R55实际projection上传不同", i)
			}
		}
		for i, vertex := range draw.Vertices {
			for j, value := range vertex.Position {
				if math.Float32bits(value) != o.oracle.Expected.VerticesBits[i][j] {
					o.t.Fatal("R55实际quad非独立前值", i, j, value)
				}
			}
			if [4]float32(vertex.Color) != ([4]float32{1, 1, 1, 1}) {
				o.t.Fatal("R55真实顶点颜色非不透明白", i, vertex.Color)
			}
		}
		if len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R55同帧超过一个image copy")
		}
		observation := r55GPUObservation{Color: color, Depth: depth, Packet: fact}
		if len(packet.ImageReadbacks) == 1 {
			observation.ImageReadback = packet.ImageReadbacks[0]
			if observation.ImageReadback.Source != color || observation.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R55读回不是实际颜色附件")
			}
		}
		o.copies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = observation
	}
	return packets, nil
}

func TestR55PRE2MotionGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R55_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.30", "verification"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R55缺本版验证绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R55输出越界")
	}
	if info, e := os.Stat(output); e != nil || !info.IsDir() {
		t.Fatal("R55输出须根预建", e)
	}
	path := os.Getenv("TERRAIN_V3_R55_GPU_ORACLE_PATH")
	wantPath, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r55-native-pre2-motion-20261030", "a", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), wantPath) {
		t.Fatal("R55缺唯一独立GPU预期路径", err)
	}
	body, err := os.ReadFile(path)
	var oracle r55GPUOracle
	if err != nil || json.Unmarshal(body, &oracle) != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r55-native-pre2-motion-gpu-independent-r0" {
		t.Fatal("R55独立GPU表无效", err)
	}
	cpu := v3.R55TestReadCPU(t)
	if !reflect.DeepEqual(oracle.Sources, cpu.Sources) || oracle.World != cpu.World || oracle.Birth != cpu.Birth || oracle.View.Eye != ([3]float64{0, -64, 64}) || oracle.View.Target != ([3]float64{}) || oracle.View.FOV != float64(math.Pi)/6 || oracle.View.Near != 4 || oracle.View.Far != 1024 || oracle.View.Width != 512 || oracle.View.Height != 512 || len(oracle.Controls) != 2 {
		t.Fatal("R55独立GPU源／相机前提与CPU或计划不同")
	}
	wantVertices := [4][3]uint32{{0xbf000000, 0x3f000000, 0xc2b504f3}, {0xbf000000, 0xbf000000, 0xc2b504f3}, {0x3f000000, 0x3f000000, 0xc2b504f3}, {0x3f000000, 0xbf000000, 0xc2b504f3}}
	if oracle.Expected.VerticesBits != wantVertices || oracle.Expected.Indices != ([6]uint32{0, 1, 2, 3, 2, 1}) || oracle.Expected.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || oracle.Expected.AlphaRef != 4 || oracle.Expected.PipelineFlags != 20 || oracle.Expected.QueueWords != ([6]uint32{2, 0, 0x59800010, 1, 0, 0}) {
		t.Fatal("R55事前quad／队列／材质合同不同")
	}
	for group, control := range oracle.Controls {
		wantXY, wantRGBA, startY := [2]int{256, 253}, [4]byte{220, 20, 30, 255}, 252
		if group == 1 {
			wantXY, wantRGBA, startY = [2]int{256, 263}, [4]byte{20, 180, 30, 255}, 262
		}
		if control.XY != wantXY || control.RGBA != wantRGBA || control.Tolerance != ([4]byte{1, 1, 1, 0}) || len(control.PatchPixels) != 9 {
			t.Fatal("R55事前控点目录不同", group)
		}
		for i, point := range control.PatchPixels {
			if point != ([2]int{255 + i%3, startY + i/3}) {
				t.Fatal("R55控点不能由读回调整", group, i)
			}
		}
	}
	camera := app.Camera{Revision: 1, Eye: oracle.View.Eye, Target: oracle.View.Target, FOV: oracle.View.FOV, Near: oracle.View.Near, Far: oracle.View.Far}
	view, err := camera.View(512, 512)
	if err != nil {
		t.Fatal(err)
	}
	view.Clear = [4]float32{0, 0, 0, 1}
	for i := range view.View {
		want := math.Float32frombits(oracle.View.ViewBits[i])
		// 相机等于零的分量不把正负零扩成新的产品策略。
		if view.View[i] != want || math.Float32bits(view.Projection[i]) != oracle.View.ProjectionBits[i] {
			t.Fatal("R55真实相机矩阵不是独立输入", i)
		}
	}
	input := gpuScene()
	input.DocID = "R55-PRE2-Motion"
	input.ModelState.DocID = input.DocID
	a := v3.R55TestCompileMotionAsset(t, oracle.Sources["Plain"], false, mdx.ClassicNodeGameArithmetic)
	world := gpuIdentity()
	world[13] = oracle.World[14]
	input.Models = []v3.ModelAsset{a}
	input.Objects = []v3.Object{{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: world, Appearance: gpuAppearance()}}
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
		t.Fatal("R55 drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R55实际交换链不符")
	}
	rt := v3.R41TestNewRuntime(t, input.DocID, input.Models, []v3.R41VisibilityObject{{ID: "R55", Slot: 1, ModelInstanceID: 101, World: world}})
	v3.R55TestWarmMotion(t, rt, h.renderer, false)
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if e := owner.Destroy(); e != nil {
			t.Error(e)
		}
	})
	observer := &r55GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, oracle: &oracle, source: a.SourceKey, definition: a.PRE2.Info().Key, observations: map[rendering.SceneFrameIdentity]r55GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r41GPUCapture(t, h, rt)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[id]
	if !ok || observation.Packet.Identity != capture.Receipt.Identity || observation.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || observation.Packet.PRE2SampleHash != capture.Receipt.PRE2SampleHash || observer.copies != 1 || len(observer.scenes) != 1 || !observation.ImageReadback.Source.Valid() {
		t.Fatal("R55单copy正文与同token回执不闭")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R55完成图像不是同附件原字节")
		}
	}
	if images != 1 {
		t.Fatal("R55实际image copy不是唯一")
	}
	checked, failed := 0, 0
	for _, control := range oracle.Controls {
		for _, point := range control.PatchPixels {
			at := (point[1]*512 + point[0]) * 4
			for channel, want := range control.RGBA {
				delta := int(capture.RGBA[at+channel]) - int(want)
				if delta < 0 {
					delta = -delta
				}
				if delta > int(control.Tolerance[channel]) {
					failed++
					break
				}
			}
			checked++
		}
	}
	if checked != 18 {
		t.Fatal("R55控点分母不是18")
	}
	pngFile, err := os.OpenFile(filepath.Join(output, "pre2-motion.png"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	encode := png.Encode(pngFile, &image.RGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := pngFile.Close()
	if encode != nil || closeErr != nil {
		t.Fatal(encode, closeErr)
	}
	report := struct {
		SchemaVersion, Width, Height, SceneCount, ImageCopyCount, CheckedPixels, FailedPixels int
		Version, OraclePath                                                                   string
		Passed, ActualGPUExecuted, NativePixelGold                                            bool
		Receipt                                                                               *v3.Receipt
	}{1, 512, 512, len(observer.scenes), observer.copies, checked, failed, "0.17.30", path, failed == 0, true, false, capture.Receipt}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(output, "pre2-motion-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(reportBytes)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；真实运动单场单copy，控点=%d，失败=%d", checked, failed)
	if failed != 0 {
		t.Fatal("R55真实图像不同于事前独立控点", failed)
	}
}
