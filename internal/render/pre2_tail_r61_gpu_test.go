package render_test

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/app"
	v3 "terrainstudiokaijuv3/internal/render"
)

type r61GPUOracle struct {
	SchemaVersion int
	Policy        string
	Source        string
	SourceBytes   int
	WorldWar3     [16]float32
	Birth         struct {
		ExpectedRuntimeFlags, ExpectedPoolSlot, ExpectedAgeBits, ExpectedStage uint32
		WarmFrames                                                             [3]int32
		WarmDeltas                                                             [3]float32
	}
	View struct {
		Eye, Target                    [3]float64
		FOV, Near, Far                 float64
		Width, Height                  int
		ViewBits, ProjectionBits       [16]uint32
		ZeroSignsNumericallyEquivalent bool
	}
	Texture struct {
		Width, Height      int
		RGBA               [4]byte
		NativeSamplerFlags uint32
	}
	Expected struct {
		VerticesBits                    [4][3]uint32
		UV                              [4][2]float32
		Indices, Descriptor, QueueWords [6]uint32
		AlphaRef, PipelineFlags         uint32
		PushHex                         string
	}
	Controls []struct {
		XY              [2]int
		RGBA, Tolerance [4]byte
		PatchPixels     [][2]int
	}
}

func TestR61PRE2TailGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式唯一Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R61_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.35", "verification"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R61缺验证绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R61输出越界")
	}
	if info, e := os.Stat(output); e != nil || !info.IsDir() {
		t.Fatal("R61输出须根预建", e)
	}
	path := os.Getenv("TERRAIN_V3_R61_GPU_ORACLE_PATH")
	wantPath, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r61-native-pre2-tail-20261030", "a", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), wantPath) {
		t.Fatal("R61缺唯一独立GPU预期路径", err)
	}
	body, err := os.ReadFile(path)
	var oracle r61GPUOracle
	if err != nil || json.Unmarshal(body, &oracle) != nil || oracle.SchemaVersion != 1 || oracle.Policy != "r61-native-pre2-tail-gpu-independent-r0" {
		t.Fatal("R61独立GPU表无效", err)
	}
	a, b := math.Float32frombits(0x3f800002), math.Float32frombits(0x39800001)
	if oracle.Source != v3.R61TestGPUSource || oracle.SourceBytes != len(oracle.Source) || oracle.WorldWar3 != ([16]float32{0, 1, 0, 0, b, 0, -a, 0, -a, 0, -b, 0, 4096, 0, -16777215, 1}) || oracle.View.Eye != ([3]float64{0, -64, 0}) || oracle.View.Target != ([3]float64{}) || oracle.View.FOV != float64(math.Pi)/6 || oracle.View.Near != 4 || oracle.View.Far != 1024 || oracle.View.Width != 512 || oracle.View.Height != 512 || !oracle.View.ZeroSignsNumericallyEquivalent || oracle.Birth.ExpectedRuntimeFlags != 0xa4a || oracle.Birth.ExpectedPoolSlot != 0 || oracle.Birth.ExpectedAgeBits != 0 || oracle.Birth.ExpectedStage != 0 || oracle.Birth.WarmFrames != ([3]int32{0, 1, 501}) || oracle.Birth.WarmDeltas != ([3]float32{0, .001, -.001}) {
		t.Fatal("R61独立源/世界/时钟/相机前提不同")
	}
	vertices := [4][3]uint32{{0x3a000000, 0x3f800000, 0xc2800000}, {0x45ffffff, 0xcc000000, 0xc2800000}, {0x3f801000, 0x3f800000, 0xc2800000}, {0x46000400, 0xcc000000, 0xc2800000}}
	if oracle.Expected.VerticesBits != vertices || oracle.Expected.UV != ([4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}) || oracle.Expected.Indices != ([6]uint32{0, 1, 2, 3, 2, 1}) || oracle.Expected.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || oracle.Expected.QueueWords != ([6]uint32{2, 0, 0x577fffff, 1, 0, 0}) || oracle.Expected.AlphaRef != 4 || oracle.Expected.PipelineFlags != 20 || len(oracle.Controls) != 3 {
		t.Fatal("R61独立quad/UV/WORD/队列不同")
	}
	wantPixels := [4]byte{220, 20, 30, 255}
	if oracle.Texture.Width != 1 || oracle.Texture.Height != 1 || oracle.Texture.NativeSamplerFlags != 2 || oracle.Texture.RGBA != wantPixels {
		t.Fatal("R61独立纹理尺寸、采样或原字节不同")
	}
	push, err := hex.DecodeString(oracle.Expected.PushHex)
	if err != nil || len(push) != 96 {
		t.Fatal("R61独立push不是96B", err)
	}
	for i, bits := range oracle.View.ProjectionBits {
		if binary.LittleEndian.Uint32(push[i*4:]) != bits {
			t.Fatal("R61独立push投影不自洽", i)
		}
	}
	if binary.LittleEndian.Uint32(push[64:]) != 4 || binary.LittleEndian.Uint32(push[68:]) != 20 {
		t.Fatal("R61独立push材质不自洽")
	}
	for group, control := range oracle.Controls {
		wantXY, wantRGBA, wantCount := [2]int{261, 247}, [4]byte{220, 20, 30, 255}, 9
		if group == 1 {
			wantXY, wantCount = [2]int{261, 263}, 1
		}
		if group == 2 {
			wantXY, wantRGBA, wantCount = [2]int{240, 247}, [4]byte{0, 0, 0, 255}, 1
		}
		if control.XY != wantXY || control.RGBA != wantRGBA || control.Tolerance != ([4]byte{1, 1, 1, 0}) || len(control.PatchPixels) != wantCount {
			t.Fatal("R61独立控点目录不同", group)
		}
		for i, point := range control.PatchPixels {
			expected := wantXY
			if group == 0 {
				expected = [2]int{260 + i%3, 246 + i/3}
			}
			if point != expected {
				t.Fatal("R61控点不得按读回更改", group, i)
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
		if view.View[i] != math.Float32frombits(oracle.View.ViewBits[i]) || math.Float32bits(view.Projection[i]) != oracle.View.ProjectionBits[i] {
			t.Fatal("R61真实Camera矩阵不同", i)
		}
	}
	input := gpuScene()
	input.Textures[1] = v3.TextureAsset{Key: v3.AssetKey{2}, ModelSampler: true, NativeSamplerFlags: oracle.Texture.NativeSamplerFlags, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), oracle.Texture.RGBA[:]...)}}}
	input.DocID = "R61-PRE2-Tail"
	input.ModelState.DocID = input.DocID
	asset := v3.R58TestCompileDrawAsset(t, oracle.Source)
	emitters := asset.PRE2.PRE2Emitters()
	if len(emitters) != 1 || emitters[0].Head || !emitters[0].Tail || emitters[0].Rows != 1 || emitters[0].Columns != 1 || math.Float32bits(emitters[0].TailLength) != 0x3f800000 || emitters[0].Stages[0].Words[18] != 0x4b800000 {
		t.Fatal("R61 GPU实际Tail源前态不同", emitters)
	}
	world := v3.R61TestHostWorld()
	axes := [4]int{0, 2, 1, 3}
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			if world[c*4+r] != oracle.WorldWar3[axes[c]*4+axes[r]] {
				t.Fatal("R61 scene与War3 World不一致", c, r)
			}
		}
	}

	input.Models = []v3.ModelAsset{asset}
	input.Objects = []v3.Object{{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: world, Appearance: gpuAppearance()}}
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
		t.Fatal("R61 drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R61实际交换链不同")
	}
	rt := v3.R41TestNewRuntime(t, input.DocID, input.Models, []v3.R41VisibilityObject{{ID: "R61", Slot: 1, ModelInstanceID: 101, World: world}})
	v3.R59TestWarmZero(t, rt, h.renderer)
	cost := v3.R60TestParticleCost(rt)
	if cost.AllocatedParticles != 1 || cost.LiveParticles != 1 {
		t.Fatal("R61真实池容量或存活数不同", cost)
	}
	// 重封不推进时钟；先核数值资格，输入原位型仅用于同token正文身份核对。
	frozenInput := v3.R41TestInput(t, rt, h.renderer)
	if frozenInput.PRE2 == nil || frozenInput.PRE2.EmitterCount() != 1 {
		t.Fatal("R61真实输入缺唯一发射器")
	}
	stamp := frozenInput.PRE2.Info()
	emitter, err := frozenInput.PRE2.Emitter(0)
	if err != nil || stamp.DocID != input.DocID || stamp.SampleSerial != frozenInput.SampleSerial || stamp.CameraRevision != h.view.Revision || stamp.StepSerial != 1 || emitter.DefinitionKey != asset.PRE2.Info().Key || emitter.ModelInstanceID != 101 || emitter.EmitterInstanceID == 0 || emitter.Generation != 1 || emitter.SourceOrdinal != 0 || emitter.NodeDomain != asset.NodeDomain || emitter.VisibilityDomain != asset.VisibilityDomain || emitter.RuntimeFlags != oracle.Birth.ExpectedRuntimeFlags || len(emitter.Live) != 1 || emitter.Live[0].PoolSlot != oracle.Birth.ExpectedPoolSlot {
		t.Fatal("R61真实输入身份或出生目录不同", err, stamp, emitter)
	}
	if math.Float32bits(emitter.NodeWorld[6]) != 0xbf800001 || emitter.NodeWorld[7] != 0 || math.Float32bits(emitter.NodeWorld[8]) != 0xb9800000 || emitter.NodeWorld[9] != 4096 || emitter.NodeWorld[10] != 0 || emitter.NodeWorld[11] != -16777215 {
		t.Fatal("R61真实节点Z列或平移不同", emitter.NodeWorld)
	}
	particle := emitter.Live[0].Particle
	if particle.Position != ([3]float32{}) || particle.Velocity != ([3]float32{0, 0, 1}) || particle.Stage != oracle.Birth.ExpectedStage || math.Float32bits(particle.Age) != oracle.Birth.ExpectedAgeBits {
		t.Fatal("R61真实输入位置、速度、阶段或年龄不同", particle)
	}
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if e := owner.Destroy(); e != nil {
			t.Error(e)
		}
	})
	// 复用R55观察器；粒子位型只核输入与packet一致，几何及像素仍来自事前表。
	checked := r55GPUOracle{}
	checked.Birth.ExpectedRuntimeFlags = oracle.Birth.ExpectedRuntimeFlags
	checked.Birth.ExpectedPoolSlot = oracle.Birth.ExpectedPoolSlot
	checked.Birth.ExpectedParticleWords = v3.R55TestParticleWords(particle)
	checked.View.ProjectionBits = oracle.View.ProjectionBits
	checked.Expected.VerticesBits, checked.Expected.Indices = oracle.Expected.VerticesBits, oracle.Expected.Indices
	checked.Expected.Descriptor, checked.Expected.QueueWords = oracle.Expected.Descriptor, oracle.Expected.QueueWords
	checked.Expected.AlphaRef, checked.Expected.PipelineFlags = oracle.Expected.AlphaRef, oracle.Expected.PipelineFlags
	observer := &r55GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, runtime: rt, oracle: &checked, source: asset.SourceKey, definition: asset.PRE2.Info().Key, observations: map[rendering.SceneFrameIdentity]r55GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r41GPUCapture(t, h, rt)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[id]
	if !ok || observation.Packet.Identity != capture.Receipt.Identity || observation.Packet.Identity.SampleSerial != stamp.SampleSerial || observation.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || observation.Packet.PRE2SampleHash != capture.Receipt.PRE2SampleHash || observer.copies != 1 || len(observer.scenes) != 1 || !observation.ImageReadback.Source.Valid() {
		t.Fatal("R61单copy与同token回执不闭")
	}
	draw := observation.Packet.Draws[0]
	for i, vertex := range draw.Vertices {
		if [2]float32(vertex.UV0) != oracle.Expected.UV[i] || [3]float32(vertex.Normal) != ([3]float32{0, 0, 1}) {
			t.Fatal("R61实际UV/normal不同", i, vertex)
		}
	}
	if len(draw.Push) != len(push) || !bytes.Equal(draw.Push[:80], push[:80]) || !bytes.Equal(draw.Push[92:], push[92:]) {
		t.Fatal("R61实际96B push不同于独立合同", draw.Push)
	}
	// 轴向相机的三个normalWorld均按数值核；零符号不替换独立表。
	for off := 80; off < 92; off += 4 {
		if math.Float32frombits(binary.LittleEndian.Uint32(draw.Push[off:off+4])) != math.Float32frombits(binary.LittleEndian.Uint32(push[off:off+4])) {
			t.Fatal("R61实际normalWorld不同", off)
		}
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R61完成图像不是同附件原字节")
		}
	}
	if images != 1 {
		t.Fatal("R61实际image copy不是唯一")
	}
	count, failed := 0, 0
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
			count++
		}
	}
	if count != 11 {
		t.Fatal("R61控点分母不是11")
	}
	pngFile, err := os.OpenFile(filepath.Join(output, "pre2-tail.png"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(pngFile, &image.RGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := pngFile.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal(encodeErr, closeErr)
	}
	report := struct {
		SchemaVersion, Width, Height, SceneCount, ImageCopyCount, CheckedPixels, FailedPixels int
		Version, OraclePath                                                                   string
		Passed, ActualGPUExecuted, NativePixelGold                                            bool
		Receipt                                                                               *v3.Receipt
	}{1, 512, 512, len(observer.scenes), observer.copies, count, failed, "0.17.35", path, failed == 0, true, false, capture.Receipt}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(output, "pre2-tail-receipt.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(reportBytes)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；真实绘制单场单copy，控点=%d，失败=%d", count, failed)
	if failed != 0 {
		t.Fatal("R61真实图像不同于事前独立控点", failed)
	}
}
