package render_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r31AppearanceObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	DepthSupport                        rendering.SceneFormatSupport
	Capabilities                        rendering.SceneDeviceCapabilities
	FrozenIdentity                      v3.FrameIdentity
	Stats                               v3.ModelFrameStats
	Packet                              v3.R29UVPacketFact
	Sources                             []v3.R30VersionFact
	Appearance                          []v3.R31AppearanceFact
	ImageReadback                       rendering.SceneImageReadback
	RunCount, GroundRuns, ModelRuns     int
}

type r31AppearanceObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	observations map[rendering.SceneFrameIdentity]r31AppearanceObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (s *r31AppearanceObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			s.t.Fatal("R31实际pass/Present未绑定同target")
		}
		desc, err := s.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			s.t.Fatal(err)
		}
		support := s.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != p.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore {
			s.t.Fatal("R31实际512 RGBA/D32目标或能力错误", desc, support)
		}
		color, err := s.owner.TargetColor(p.PresentTarget, 0)
		if err != nil {
			s.t.Fatal(err)
		}
		depth, err := s.owner.TargetDepth(p.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			s.t.Fatal("R31实际附件无效", err)
		}
		status := s.h.renderer.Status()
		stats := status.Models
		if stats.SampledInstances != 4 || stats.VisibleGeosets != 4 || stats.Queue20Collected != 1 || stats.Queue20Accepted != 1 || stats.Queue20Truncated != 0 || stats.Queue24Collected != 3 || stats.Queue24Accepted != 3 || stats.Queue24Truncated != 0 || status.LastToken != p.Identity.Token {
			s.t.Fatal("R31真实Prepare队列/packet身份错误", stats, p.Identity)
		}
		facts, err := v3.R29TestInspectUVPacket(s.h.renderer, p)
		if err != nil {
			s.t.Fatal("R31沿R29实际绑定旁录", err)
		}
		if facts.SourceUVBytes != 96 || facts.DefaultUVBytes != 0 || facts.DefaultBuffers != 0 || len(facts.Runs) != 4 || len(p.Passes[0].Runs) != 8 {
			s.t.Fatal("R31来源S/默认D或实际run规模错误", facts, len(p.Passes[0].Runs))
		}
		for _, run := range p.Passes[0].Runs[:4] {
			if run.IndexCount != 96 || run.InstanceCount != 1 {
				s.t.Fatal("R31四地面chunk未先执行", run)
			}
		}
		for _, run := range p.Passes[0].Runs[4:] {
			if run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 {
				s.t.Fatal("R31模型run不是完整三角形", run)
			}
		}
		counts := [4]int{}
		identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
		for _, run := range facts.Runs {
			if run.Object.Generation != 1 || run.Object.Slot < 1 || run.Object.Slot > 4 {
				s.t.Fatal("R31实际run实例越界", run)
			}
			counts[run.Object.Slot-1]++
			if run.Layer != 0 || run.Default || run.Matrices != ([2]mdx.ClassicMatrix48{identity, identity}) || run.UVBytes != 24 || run.VertexCount != 3 || run.Offsets != ([2]uint32{}) || run.Packed != [4]uint32{0x04ffffff, 0x03ffffff, 0x04ffffff, 0xff04037f}[run.Object.Slot-1] {
				s.t.Fatal("R31实际源UV/ref/range/矩阵或外观push错误", run)
			}
		}
		if counts != ([4]int{1, 1, 1, 1}) {
			s.t.Fatal("R31四源实际run不完整", counts)
		}
		appearance, err := v3.R31TestInspectAppearancePacket(s.h.renderer, p)
		if err != nil || len(appearance) != 4 {
			s.t.Fatal("R31实际外观后级旁录失败", appearance, err)
		}
		for i, a := range appearance {
			ordinal := facts.Runs[i].Object.Slot - 1
			wantRef, wantBlend := uint32(4), uint32(4)
			if ordinal == 3 {
				wantRef, wantBlend = 256, 0
			}
			if a.Object != facts.Runs[i].Object || a.Definition != s.h.initial.Models[ordinal].Definition.Info().Key || a.RawAlphaBits != [4]uint32{0x3c808040, 0x3c40c040, 0x3c808081, 0x3f800000}[ordinal] || a.PackedBGRA != [4]uint32{0x04ffffff, 0x03ffffff, 0x04ffffff, 0xff04037f}[ordinal] || a.Packed != facts.Runs[i].Packed || a.LayerVisibility != 255 || a.AlphaRef != wantRef || a.Blend != wantBlend || a.Unshaded != 1 {
				s.t.Fatal("R31源量化/实例整数合色/AlphaRef/混合未到实际push", a)
			}
		}
		sources, err := v3.R30TestVersionFacts(s.h.renderer, p)
		if err != nil || len(sources) != 4 {
			s.t.Fatal("R31实际renderer来源缺失", sources, err)
		}
		for i, source := range sources {
			want := s.h.initial.Models[i]
			info := want.Definition.Info()
			if source.Object != (v3.ObjectID{Slot: uint32(i + 1), Generation: 1}) || source.Source != want.SourceKey || source.Runtime != want.RuntimeSourceKey || source.Asset != want.Key || source.Info != info || info.SourceVersion != 800 || info.Format != mdx.ClassicBinaryMDX || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.DefaultUVBytes != 0 || info.Key == (mdx.ClassicDefinitionKey{}) || info.SharedKey == (mdx.ClassicDefinitionKey{}) {
				s.t.Fatal("R31实际源版本/完整Key/SharedKey/目录错误", source, info)
			}
		}
		for i := range sources {
			for j := 0; j < i; j++ {
				if sources[i].Info.SourceSHA == sources[j].Info.SourceSHA || sources[i].Info.Key == sources[j].Info.Key || sources[i].Info.SharedKey == sources[j].Info.SharedKey {
					s.t.Fatal("R31不同受控源被归一身份")
				}
			}
		}
		ob := r31AppearanceObservation{Target: p.Passes[0].Target, PresentTarget: p.PresentTarget, Color: color, Depth: depth, Description: desc, DepthSupport: support, Capabilities: s.owner.Capabilities(), Stats: stats, Packet: facts, Sources: sources, Appearance: appearance, RunCount: 8, GroundRuns: 4, ModelRuns: 4, FrozenIdentity: v3.FrameIdentity{DocID: status.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.ReadySimulationRevision, SampleSerial: status.ReadySampleSerial}}
		if len(p.ImageReadbacks) > 1 {
			s.t.Fatal("R31单packet多次图像copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				s.t.Fatal("R31读回未绑定同target颜色附件")
			}
		}
		s.imageCopies += len(p.ImageReadbacks)
		s.scenes[p.Identity.Scene] = true
		s.observations[p.Identity] = ob
	}
	return packets, nil
}

func TestR31GameGeosetAppearanceGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R31限定入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R31_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.11"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R31缺版本bin内绝对输出路径", err)
	}
	relative, err := filepath.Rel(root, output)
	if err != nil || relative == "." || relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatal("R31输出越界", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R31输出须由根预建新槽", err)
	}
	controls := []struct {
		Case                 string
		XY                   [2]int
		Want                 [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}{
		{Case: "edge_alpha", XY: [2]int{384, 112}, Want: [4]byte{0, 0, 0, 4}},
		{Case: "low_alpha", XY: [2]int{128, 112}, Want: [4]byte{20, 180, 30, 255}},
		{Case: "safe_alpha", XY: [2]int{384, 368}, Want: [4]byte{0, 0, 0, 4}},
		{Case: "opaque_rgb", XY: [2]int{128, 368}, Want: [4]byte{4, 3, 127, 255}},
	}
	oraclePath := os.Getenv("TERRAIN_V3_R31_GPU_ORACLE_PATH")
	if !filepath.IsAbs(oraclePath) {
		t.Fatal("R31缺独立事前oracle绝对路径")
	}
	oracleBody, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		SchemaVersion int
		Frozen        bool
		Target        struct {
			Width, Height, Scenes, ImageCopies, PNGs int
			Format, DepthFormat                      string
		}
		View struct {
			View, Projection       [16]float32
			Eye, Target, Direction [3]float32
			Clear                  [4]float32
		}
		Textures []struct {
			Width, Height, SamplerFlags int
			RGBABase64                  []byte `json:"rgbaBase64"`
		}
		Cases []struct {
			Case                   string
			Ordinal                int
			World                  [16]float32
			ControlPixel           [2]int
			RGBA                   [4]byte
			PatchRadius, Tolerance int
			PatchPixels            []struct {
				X, Y int
				RGBA [4]byte
			}
			EffectiveMatrix                                                                                      mdx.ClassicMatrix48
			SourceVersion                                                                                        uint32
			SourceFormat                                                                                         mdx.ClassicFormat
			MaterialDomain                                                                                       mdx.ClassicMaterialDomain
			SourceBytes                                                                                          int
			SourceBody                                                                                           []byte `json:"sourceBase64"`
			DefaultUVBytes, SourceUVBytes, DefaultUVRefRange, DefaultUVPushOffset, SourceUVSetCount, VertexCount uint64
			TextureIndex, TextureID                                                                              int
			RawAlphaBits, PackedBGRA, LayerVisibility, AlphaRef, Blend                                           uint32
		}
		Expected struct {
			SampledInstances, VisibleGeosets, GroundRuns, ModelRuns, AllRuns, CheckedPixels, DefaultUVBytes, SourceUVBytes, DefaultUVBuffers, Tolerance int
			Queue20, Queue24                                                                                                                            struct{ Collected, Accepted, Truncated int }
		}
	}
	if err = json.Unmarshal(oracleBody, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 4 || len(oracle.Textures) != 2 {
		t.Fatal("R31事前独立oracle形状错误", err)
	}
	// D16保已封oracle的历史元信息，当前实际D32目标由observer另核。
	if oracle.Target.Width != 512 || oracle.Target.Height != 512 || oracle.Target.Scenes != 1 || oracle.Target.ImageCopies != 1 || oracle.Target.PNGs != 1 || oracle.Target.Format != "FormatR8g8b8a8Unorm" || oracle.Target.DepthFormat != "FormatD16Unorm" || oracle.Expected.SampledInstances != 4 || oracle.Expected.VisibleGeosets != 4 || oracle.Expected.GroundRuns != 4 || oracle.Expected.ModelRuns != 4 || oracle.Expected.AllRuns != 8 || oracle.Expected.CheckedPixels != 324 || oracle.Expected.DefaultUVBytes != 0 || oracle.Expected.SourceUVBytes != 96 || oracle.Expected.DefaultUVBuffers != 0 || oracle.Expected.Tolerance != 0 || oracle.Expected.Queue20.Collected != 1 || oracle.Expected.Queue20.Accepted != 1 || oracle.Expected.Queue20.Truncated != 0 || oracle.Expected.Queue24.Collected != 3 || oracle.Expected.Queue24.Accepted != 3 || oracle.Expected.Queue24.Truncated != 0 {
		t.Fatal("R31字面规模与A事前冻结不符")
	}
	view := gpuView(512, 512)
	if oracle.View.View != view.View || oracle.View.Projection != view.Projection || oracle.View.Eye != view.NativeCamera.Eye || oracle.View.Target != view.NativeCamera.Target || oracle.View.Direction != view.NativeCamera.Direction || oracle.View.Clear != view.Clear {
		t.Fatal("R31实际相机与独立oracle不符")
	}
	input := gpuScene()
	input.Models = nil
	input.Objects = nil
	textureKeys := [2]v3.AssetKey{{7}, {8}}
	for i, rgba := range [][4]byte{{0, 0, 0, 255}, {255, 255, 255, 255}} {
		texture := oracle.Textures[i]
		if texture.Width != 1 || texture.Height != 1 || texture.SamplerFlags != 2 || !bytes.Equal(texture.RGBABase64, rgba[:]) {
			t.Fatal("R31黑/白不透明单mip纹理与独立冻结不符", i)
		}
		input.Textures = append(input.Textures, v3.TextureAsset{Key: textureKeys[i], ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), rgba[:]...)}}})
	}
	for i, xy := range [][2]float32{{-256, -256}, {256, -256}, {-256, 256}, {256, 256}} {
		gold := oracle.Cases[i]
		world := gpuIdentity()
		world[12], world[14] = xy[0], xy[1]
		identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
		textureIndex, ref, blend, filter := 0, uint32(4), uint32(4), uint32(5)
		if i == 3 {
			textureIndex, ref, blend, filter = 1, 256, 0, 0
		}
		if gold.Case != controls[i].Case || gold.Ordinal != i+1 || gold.World != world || gold.ControlPixel != controls[i].XY || gold.RGBA != controls[i].Want || gold.PatchRadius != 4 || len(gold.PatchPixels) != 81 || gold.Tolerance != 0 || gold.EffectiveMatrix != identity || gold.SourceVersion != 800 || gold.SourceFormat != mdx.ClassicBinaryMDX || gold.MaterialDomain != mdx.ClassicMaterialGameD3D9 || gold.DefaultUVBytes != 0 || gold.SourceUVBytes != 24 || gold.DefaultUVRefRange != 0 || gold.DefaultUVPushOffset != 0 || gold.SourceUVSetCount != 1 || gold.VertexCount != 3 || gold.TextureIndex != textureIndex || gold.TextureID != 0 || gold.RawAlphaBits != [4]uint32{0x3c808040, 0x3c40c040, 0x3c808081, 0x3f800000}[i] || gold.PackedBGRA != [4]uint32{0x04ffffff, 0x03ffffff, 0x04ffffff, 0xff04037f}[i] || gold.LayerVisibility != 255 || gold.AlphaRef != ref || gold.Blend != blend {
			t.Fatal("R31作者/控点/外观后级与独立oracle不符", i)
		}
		for j, pixel := range gold.PatchPixels {
			if pixel.X != controls[i].XY[0]-4+j%9 || pixel.Y != controls[i].XY[1]-4+j/9 || pixel.RGBA != controls[i].Want {
				t.Fatal("R31完整独立81像素字面与受控patch不符", i, j, pixel)
			}
		}
		// GPU直接消费A事前手工序列化的完整MDX，不用被测encoder造其raw expected。
		body := gold.SourceBody
		if len(body) != gold.SourceBytes || gold.SourceBytes != 641 || string(body[:8]) != "MDLXVERS" || binary.LittleEndian.Uint32(body[8:12]) != 4 || binary.LittleEndian.Uint32(body[12:16]) != gold.SourceVersion {
			t.Fatal("R31独立MDX来源/首VERS错误", i)
		}
		d, err := mdx.CompileClassicGame(body, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, mdx.ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal("R31显式Game真实源入口", err)
		}
		info := d.Info()
		if info.SourceVersion != gold.SourceVersion || info.DefaultUVBytes != 0 || info.GeosetCount != 1 || info.LayerCount != 1 {
			t.Fatal("R31编译后的实际源信息错误", info)
		}
		geometry := d.ExportGeometry()
		if len(geometry.Geosets) != 1 || len(geometry.Geosets[0].UVSets) != 1 || len(geometry.Geosets[0].Vertices) != 9 || len(geometry.Materials) != 1 || len(geometry.Materials[0].Layers) != 1 {
			t.Fatal("R31受控源冷几何/材质不符")
		}
		layer := geometry.Materials[0].Layers[0]
		if layer.FilterMode != filter || layer.Shading != 1 || layer.CoordID != 0 || layer.TextureAnimationID != -1 || layer.TextureID != 0 || layer.StaticAlpha != 1 {
			t.Fatal("R31真实层未保普通UV/未着色/不透明纹理alpha", layer)
		}
		a := v3.ModelAsset{Key: v3.AssetKey{byte(30 + i)}, SourceKey: v3.GameClassicMaterialSourceKey(v3.LogicalSourceKey{byte(30 + i)}), RuntimeSourceKey: v3.LogicalSourceKey{byte(30 + i), 1}, Definition: d}
		for _, req := range d.TextureRequirements() {
			if req.TextureID != 0 {
				t.Fatal("R31独立源出现额外可达纹理", req)
			}
			a.Textures = append(a.Textures, v3.ModelTextureBinding{TextureID: req.TextureID, Texture: textureKeys[textureIndex], SourceKey: v3.LogicalSourceKey(textureKeys[textureIndex]), NativeSamplerFlags: 2})
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: world, Appearance: gpuAppearance()})
	}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = view
	h.view.Revision++
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	// 沿R26修后WSI前置；唯一capture不作resize预热，不增加失败重试。
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R31真实drawable尺寸错误", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R31交换链未匹配drawable")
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
	observer := &r31AppearanceObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, observations: map[rendering.SceneFrameIdentity]r31AppearanceObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := h.capture(t, "R31唯一Game GEOS外观读回")
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[identity]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R31唯一RGBAcopy/同身份回执错误", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != ob.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R31完成读回不是同颜色附件正文")
		}
	}
	if images != 1 {
		t.Fatal("R31完成图像数错误", images)
	}
	passed := true
	checked := 0
	for i := range controls {
		c := &controls[i]
		for y := c.XY[1] - 4; y <= c.XY[1]+4; y++ {
			for x := c.XY[0] - 4; x <= c.XY[0]+4; x++ {
				at := (y*512 + x) * 4
				got := [4]byte(capture.RGBA[at : at+4])
				c.Pixels++
				checked++
				if got != c.Want {
					c.FailedPixels++
					if c.FailedPixels == 1 {
						t.Errorf("R31控点%s实际(%d,%d)=%v want=%v，容差0", c.Case, x, y, got, c.Want)
					}
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
	}
	if checked != 324 {
		t.Fatal("R31控点分母错误", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "native-appearance.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
		OraclePath                                                                           string
		Observation                                                                          r31AppearanceObservation
		Receipt                                                                              *v3.Receipt
		Controls                                                                             any
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.11", passed, true, false, oraclePath, ob, capture.Receipt, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "native-appearance-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；单scene/单RGBAcopy，四对象324像素/8runs，Game GEOS外观/AlphaRef真实后级通过=%t", passed)
}
