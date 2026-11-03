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

type r30VersionObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	DepthSupport                        rendering.SceneFormatSupport
	Capabilities                        rendering.SceneDeviceCapabilities
	FrozenIdentity                      v3.FrameIdentity
	Stats                               v3.ModelFrameStats
	Packet                              v3.R29UVPacketFact
	Sources                             []v3.R30VersionFact
	ImageReadback                       rendering.SceneImageReadback
	RunCount, GroundRuns, ModelRuns     int
}

type r30VersionObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	observations map[rendering.SceneFrameIdentity]r30VersionObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (s *r30VersionObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			s.t.Fatal("R30实际pass/Present未绑定同target")
		}
		desc, err := s.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			s.t.Fatal(err)
		}
		support := s.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != p.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore {
			s.t.Fatal("R30实际512 RGBA/D32目标或能力错误", desc, support)
		}
		color, err := s.owner.TargetColor(p.PresentTarget, 0)
		if err != nil {
			s.t.Fatal(err)
		}
		depth, err := s.owner.TargetDepth(p.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			s.t.Fatal("R30实际附件无效", err)
		}
		status := s.h.renderer.Status()
		stats := status.Models
		if stats.SampledInstances != 2 || stats.VisibleGeosets != 2 || stats.Queue20Collected != 2 || stats.Queue20Accepted != 2 || stats.Queue20Truncated != 0 || stats.Queue24Collected != 0 || stats.Queue24Accepted != 0 || stats.Queue24Truncated != 0 || status.LastToken != p.Identity.Token {
			s.t.Fatal("R30真实Prepare队列/packet身份错误", stats, p.Identity)
		}
		facts, err := v3.R29TestInspectUVPacket(s.h.renderer, p)
		if err != nil {
			s.t.Fatal("R30沿R29实际绑定旁录", err)
		}
		if facts.SourceUVBytes != 48 || facts.DefaultUVBytes != 48 || facts.DefaultBuffers != 2 || len(facts.Runs) != 2 || len(p.Passes[0].Runs) != 6 {
			s.t.Fatal("R30来源S/默认D或实际run规模错误", facts, len(p.Passes[0].Runs))
		}
		for _, run := range p.Passes[0].Runs[:4] {
			if run.IndexCount != 96 || run.InstanceCount != 1 {
				s.t.Fatal("R30四地面chunk未先执行", run)
			}
		}
		for _, run := range p.Passes[0].Runs[4:] {
			if run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 {
				s.t.Fatal("R30模型run不是完整三角形", run)
			}
		}
		counts := [2]int{}
		identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
		for _, run := range facts.Runs {
			if run.Object.Generation != 1 || run.Object.Slot < 1 || run.Object.Slot > 2 {
				s.t.Fatal("R30实际run实例越界", run)
			}
			counts[run.Object.Slot-1]++
			if run.Layer != 0 || !run.Default || run.Matrices != ([2]mdx.ClassicMatrix48{identity, identity}) || run.UVBytes != 24 || run.VertexCount != 3 || run.Offsets != ([2]uint32{}) || run.Packed != 0xffffffff {
				s.t.Fatal("R30默认ref/range/实际矩阵不是沿用R29合同", run)
			}
		}
		if counts != ([2]int{1, 1}) || facts.Runs[0].UV == facts.Runs[1].UV {
			s.t.Fatal("R30两源默认buffer未独立", counts)
		}
		sources, err := v3.R30TestVersionFacts(s.h.renderer, p)
		if err != nil || len(sources) != 2 {
			s.t.Fatal("R30实际renderer来源缺失", sources, err)
		}
		for i, source := range sources {
			want := s.h.initial.Models[i]
			info := want.Definition.Info()
			if source.Object != (v3.ObjectID{Slot: uint32(i + 1), Generation: 1}) || source.Source != want.SourceKey || source.Runtime != want.RuntimeSourceKey || source.Asset != want.Key || source.Info != info || info.SourceVersion != []uint32{800, 9999}[i] || info.Format != mdx.ClassicBinaryMDX || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.DefaultUVBytes != 24 || info.Key == (mdx.ClassicDefinitionKey{}) || info.SharedKey == (mdx.ClassicDefinitionKey{}) {
				s.t.Fatal("R30实际源版本/完整Key/SharedKey/目录错误", source, info)
			}
		}
		if sources[0].Info.SourceSHA == sources[1].Info.SourceSHA || sources[0].Info.Key == sources[1].Info.Key || sources[0].Info.SharedKey == sources[1].Info.SharedKey {
			s.t.Fatal("R30不同VERS原字节被归一身份")
		}
		ob := r30VersionObservation{Target: p.Passes[0].Target, PresentTarget: p.PresentTarget, Color: color, Depth: depth, Description: desc, DepthSupport: support, Capabilities: s.owner.Capabilities(), Stats: stats, Packet: facts, Sources: sources, RunCount: 6, GroundRuns: 4, ModelRuns: 2, FrozenIdentity: v3.FrameIdentity{DocID: status.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.ReadySimulationRevision, SampleSerial: status.ReadySampleSerial}}
		if len(p.ImageReadbacks) > 1 {
			s.t.Fatal("R30单packet多次图像copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				s.t.Fatal("R30读回未绑定同target颜色附件")
			}
		}
		s.imageCopies += len(p.ImageReadbacks)
		s.scenes[p.Identity.Scene] = true
		s.observations[p.Identity] = ob
	}
	return packets, nil
}

func TestR30GameSourceVersionGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R30限定入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R30_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.10"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R30缺版本bin内绝对输出路径", err)
	}
	relative, err := filepath.Rel(root, output)
	if err != nil || relative == "." || relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatal("R30输出越界", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R30输出须由根预建新槽", err)
	}
	controls := []struct {
		Case                 string
		XY                   [2]int
		Want                 [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}{
		{Case: "explicit_800_classic", XY: [2]int{352, 240}, Want: [4]byte{220, 20, 30, 255}},
		{Case: "explicit_9999_classic", XY: [2]int{160, 240}, Want: [4]byte{220, 20, 30, 255}},
	}
	oraclePath := os.Getenv("TERRAIN_V3_R30_GPU_ORACLE_PATH")
	if !filepath.IsAbs(oraclePath) {
		t.Fatal("R30缺独立事前oracle绝对路径")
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
			Case                                                                                                 string
			Ordinal                                                                                              int
			World                                                                                                [16]float32
			ControlPixel                                                                                         [2]int
			RGBA                                                                                                 [4]byte
			PatchRadius, PatchPixels, Tolerance                                                                  int
			EffectiveMatrix                                                                                      mdx.ClassicMatrix48
			SourceVersion                                                                                        uint32
			SourceFormat                                                                                         mdx.ClassicFormat
			MaterialDomain                                                                                       mdx.ClassicMaterialDomain
			SourceBytes                                                                                          int
			SourceBody                                                                                           []byte `json:"sourceBase64"`
			DefaultUVBytes, SourceUVBytes, DefaultUVRefRange, DefaultUVPushOffset, SourceUVSetCount, VertexCount uint64
		}
		Expected struct {
			SampledInstances, VisibleGeosets, GroundRuns, ModelRuns, AllRuns, CheckedPixels, DefaultUVBytes, SourceUVBytes, DefaultUVBuffers, Tolerance int
			Queue20, Queue24                                                                                                                            struct{ Collected, Accepted, Truncated int }
		}
	}
	if err = json.Unmarshal(oracleBody, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 2 || len(oracle.Textures) != 1 {
		t.Fatal("R30事前独立oracle形状错误", err)
	}
	// D16保已封oracle的历史元信息，当前实际D32目标由observer另核。
	if oracle.Target.Width != 512 || oracle.Target.Height != 512 || oracle.Target.Scenes != 1 || oracle.Target.ImageCopies != 1 || oracle.Target.PNGs != 1 || oracle.Target.Format != "FormatR8g8b8a8Unorm" || oracle.Target.DepthFormat != "FormatD16Unorm" || oracle.Expected.SampledInstances != 2 || oracle.Expected.VisibleGeosets != 2 || oracle.Expected.GroundRuns != 4 || oracle.Expected.ModelRuns != 2 || oracle.Expected.AllRuns != 6 || oracle.Expected.CheckedPixels != 162 || oracle.Expected.DefaultUVBytes != 48 || oracle.Expected.SourceUVBytes != 48 || oracle.Expected.DefaultUVBuffers != 2 || oracle.Expected.Tolerance != 0 || oracle.Expected.Queue20.Collected != 2 || oracle.Expected.Queue20.Accepted != 2 || oracle.Expected.Queue20.Truncated != 0 || oracle.Expected.Queue24.Collected != 0 || oracle.Expected.Queue24.Accepted != 0 || oracle.Expected.Queue24.Truncated != 0 {
		t.Fatal("R30字面规模与A事前冻结不符")
	}
	view := gpuView(512, 512)
	if oracle.View.View != view.View || oracle.View.Projection != view.Projection || oracle.View.Eye != view.NativeCamera.Eye || oracle.View.Target != view.NativeCamera.Target || oracle.View.Direction != view.NativeCamera.Direction || oracle.View.Clear != view.Clear {
		t.Fatal("R30实际相机与独立oracle不符")
	}
	input := gpuScene()
	input.Models = nil
	input.Objects = nil
	pattern := v3.AssetKey{7}
	pixels := make([]byte, 128*128*4)
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			rgba := [4]byte{220, 20, 30, 255}
			if x >= 64 {
				rgba = [4]byte{20, 30, 220, 255}
			}
			copy(pixels[(y*128+x)*4:], rgba[:])
		}
	}
	if oracle.Textures[0].Width != 128 || oracle.Textures[0].Height != 128 || oracle.Textures[0].SamplerFlags != 2 || !bytes.Equal(oracle.Textures[0].RGBABase64, pixels) {
		t.Fatal("R30完整纹理不是独立冻结左红右蓝")
	}
	input.Textures = append(input.Textures, v3.TextureAsset{Key: pattern, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 128, Height: 128, Pixels: pixels}}})
	var sources [2][]byte
	for i, x := range []float32{-192, 192} {
		gold := oracle.Cases[i]
		world := gpuIdentity()
		world[12] = x
		identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
		if gold.Case != controls[i].Case || gold.Ordinal != i+1 || gold.World != world || gold.ControlPixel != controls[i].XY || gold.RGBA != controls[i].Want || gold.PatchRadius != 4 || gold.PatchPixels != 81 || gold.Tolerance != 0 || gold.EffectiveMatrix != identity || gold.SourceVersion != []uint32{800, 9999}[i] || gold.SourceFormat != mdx.ClassicBinaryMDX || gold.MaterialDomain != mdx.ClassicMaterialGameD3D9 || gold.DefaultUVBytes != 24 || gold.SourceUVBytes != 24 || gold.DefaultUVRefRange != 24 || gold.DefaultUVPushOffset != 0 || gold.SourceUVSetCount != 1 || gold.VertexCount != 3 {
			t.Fatal("R30作者/控点/默认UV与独立oracle不符", i)
		}
		// GPU直接消费A事前手工序列化的完整MDX，不用被测encoder造其raw expected。
		body := gold.SourceBody
		if len(body) != gold.SourceBytes || len(body) < 16 || string(body[:8]) != "MDLXVERS" || binary.LittleEndian.Uint32(body[8:12]) != 4 || binary.LittleEndian.Uint32(body[12:16]) != gold.SourceVersion {
			t.Fatal("R30独立MDX来源/首VERS错误", i)
		}
		sources[i] = body
		d, err := mdx.CompileClassicGame(body, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, mdx.ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal("R30显式Game真实源入口", err)
		}
		info := d.Info()
		if info.SourceVersion != gold.SourceVersion || info.DefaultUVBytes != 24 || info.GeosetCount != 1 || info.LayerCount != 1 {
			t.Fatal("R30编译后的实际源信息错误", info)
		}
		a := v3.ModelAsset{Key: v3.AssetKey{byte(30 + i)}, SourceKey: v3.GameClassicMaterialSourceKey(v3.LogicalSourceKey{byte(30 + i)}), RuntimeSourceKey: v3.LogicalSourceKey{byte(30 + i), 1}, Definition: d}
		for _, req := range d.TextureRequirements() {
			if req.TextureID != 0 {
				t.Fatal("R30独立源出现额外可达纹理", req)
			}
			a.Textures = append(a.Textures, v3.ModelTextureBinding{TextureID: req.TextureID, Texture: pattern, SourceKey: v3.LogicalSourceKey(pattern), NativeSamplerFlags: 2})
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: world, Appearance: gpuAppearance()})
	}
	if len(sources[0]) != len(sources[1]) || !bytes.Equal(sources[0][:12], sources[1][:12]) || !bytes.Equal(sources[0][16:], sources[1][16:]) {
		t.Fatal("R30版本对照改变了VERS以外正文")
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
		t.Fatal("R30真实drawable尺寸错误", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R30交换链未匹配drawable")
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
	observer := &r30VersionObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, observations: map[rendering.SceneFrameIdentity]r30VersionObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := h.capture(t, "R30唯一Game源版本读回")
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[identity]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R30唯一RGBAcopy/同身份回执错误", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != ob.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R30完成读回不是同颜色附件正文")
		}
	}
	if images != 1 {
		t.Fatal("R30完成图像数错误", images)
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
						t.Errorf("R30控点%s实际(%d,%d)=%v want=%v，容差0", c.Case, x, y, got, c.Want)
					}
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
	}
	if checked != 162 {
		t.Fatal("R30控点分母错误", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "native-source-version.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
		Observation                                                                          r30VersionObservation
		Receipt                                                                              *v3.Receipt
		Controls                                                                             any
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.10", passed, true, false, oraclePath, ob, capture.Receipt, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "native-source-version-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；单scene/单RGBAcopy，800/9999两对象162像素/6runs，真实来源与R29默认UV通过=%t", passed)
}
