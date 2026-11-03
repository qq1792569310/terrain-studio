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

type r34ScalarGPUCase struct {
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
	SourceBody                                                        []byte `json:"sourceBase64"`
	SourceBytes                                                       int
	SourceVersion                                                     uint32
	SourceFormat                                                      mdx.ClassicFormat
	MaterialDomain                                                    mdx.ClassicMaterialDomain
	ScalarDomain                                                      mdx.ClassicScalarDomain
	Time                                                              mdx.ClassicTime
	Opacity                                                           uint8
	PreF                                                              bool
	GeoRawAlphaBits, GeoAlphaByte, LayerRawAlphaBits, LayerVisibility uint32
	PackedBGRA, Packed, AlphaRef, Blend                               uint32
	ExpectedRun                                                       bool
}
type r34GPUScalarInputs struct {
	assets  []v3.ModelAsset
	cases   []r34ScalarGPUCase
	results []*mdx.ClassicScalarResult
}

func (s *r34GPUScalarInputs) ResolveClassicTime(id v3.ObjectID, asset v3.AssetKey) (mdx.ClassicTime, error) {
	i := int(id.Slot) - 1
	if id.Generation != 1 || i < 0 || i >= len(s.assets) || s.assets[i].Key != asset {
		return mdx.ClassicTime{}, v3.ErrConflict
	}
	return s.cases[i].Time, nil
}
func (s *r34GPUScalarInputs) ResolveClassicScalarResult(id v3.ObjectID, asset v3.AssetKey, source v3.LogicalSourceKey) (*mdx.ClassicScalarResult, error) {
	i := int(id.Slot) - 1
	if id.Generation != 1 || i < 0 || i >= len(s.assets) || s.assets[i].Key != asset || s.assets[i].SourceKey != source {
		return nil, v3.ErrConflict
	}
	return s.results[i], nil
}

type r34ScalarGPUObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	DepthSupport                        rendering.SceneFormatSupport
	Capabilities                        rendering.SceneDeviceCapabilities
	FrozenIdentity                      v3.FrameIdentity
	Stats                               v3.ModelFrameStats
	Packet                              v3.R29UVPacketFact
	Scalars                             v3.R34ScalarPacketFact
	Appearance                          []v3.R31AppearanceFact
	ImageReadback                       rendering.SceneImageReadback
	RunCount, GroundRuns, ModelRuns     int
}
type r34ScalarGPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	inputs       *r34GPUScalarInputs
	observations map[rendering.SceneFrameIdentity]r34ScalarGPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (s *r34ScalarGPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			s.t.Fatal("R34真实pass/Present target不同")
		}
		desc, err := s.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			s.t.Fatal(err)
		}
		support := s.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != p.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore {
			s.t.Fatal("R34实际RGBA8/D32能力或target错误", desc, support)
		}
		color, err := s.owner.TargetColor(p.PresentTarget, 0)
		if err != nil {
			s.t.Fatal(err)
		}
		depth, err := s.owner.TargetDepth(p.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			s.t.Fatal("R34真实附件无效", err)
		}
		st := s.h.renderer.Status()
		stats := st.Models
		if stats.SampledInstances != 4 || stats.VisibleGeosets != 3 || stats.Queue20Collected != 0 || stats.Queue20Accepted != 0 || stats.Queue20Truncated != 0 || stats.Queue24Collected != 3 || stats.Queue24Accepted != 3 || stats.Queue24Truncated != 0 || st.LastToken != p.Identity.Token {
			s.t.Fatal("R34实际Game标量队列不符", stats)
		}
		uv, err := v3.R29TestInspectUVPacket(s.h.renderer, p)
		if err != nil {
			s.t.Fatal(err)
		}
		if uv.SourceUVBytes != 96 || uv.DefaultUVBytes != 0 || uv.DefaultBuffers != 0 || len(uv.Runs) != 3 || len(p.Passes[0].Runs) != 7 {
			s.t.Fatal("R34真实S96D0/7runs不符", uv, len(p.Passes[0].Runs))
		}
		for _, run := range p.Passes[0].Runs[:4] {
			if run.IndexCount != 96 || run.InstanceCount != 1 {
				s.t.Fatal("R34四地面chunk前缀错误", run)
			}
		}
		for _, run := range p.Passes[0].Runs[4:] {
			if run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 {
				s.t.Fatal("R34真实模型run错误", run)
			}
		}
		identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
		counts := [4]int{}
		for _, run := range uv.Runs {
			i := int(run.Object.Slot) - 1
			if run.Object.Generation != 1 || i < 0 || i >= 4 {
				s.t.Fatal("R34 run实例错误", run)
			}
			gold := s.inputs.cases[i]
			counts[i]++
			if !gold.ExpectedRun || run.Layer != 0 || run.Default || run.UVBytes != 24 || run.VertexCount != 3 || run.Offsets != ([2]uint32{}) || run.Matrices != ([2]mdx.ClassicMatrix48{identity, identity}) || run.Packed != gold.Packed {
				s.t.Fatal("R34实际UV/矩阵/packed错误", run, gold.Case)
			}
		}
		if counts != ([4]int{1, 0, 1, 1}) {
			s.t.Fatal("R34零alpha与非零GEOS run资格错误", counts)
		}
		scalars, err := v3.R34TestInspectScalarPacket(s.h.renderer, p)
		if err != nil || len(scalars.Geosets) != 4 || len(scalars.Sources) != 4 {
			s.t.Fatal("R34四源实际scalar旁录错误", err, scalars)
		}
		for _, g := range scalars.Geosets {
			i := int(g.Object.Slot) - 1
			if i < 0 || i >= 4 || g.Object.Generation != 1 {
				s.t.Fatal("R34 GEOS实例越界", g)
			}
			gold := s.inputs.cases[i]
			if g.Definition != s.inputs.assets[i].Definition.Info().Key || g.RawAlphaBits != gold.GeoRawAlphaBits || g.PackedBGRA != gold.PackedBGRA || uint32(g.LayerVisibility) != gold.LayerVisibility || g.Packed != gold.Packed || g.Blend != gold.Blend || g.Unshaded != 1 {
				s.t.Fatal("R34冻结结果未到真实GEOS/层消费", g, gold.Case)
			}
		}
		for i, src := range scalars.Sources {
			a := s.inputs.assets[i]
			info := a.Definition.Info()
			if src.Object != (v3.ObjectID{Slot: uint32(i + 1), Generation: 1}) || src.Asset != a.Key || src.Source != a.SourceKey || src.Runtime != a.RuntimeSourceKey || src.Info != info || info.ScalarDomain != mdx.ClassicScalarGame || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.Format != mdx.ClassicBinaryMDX || info.SourceVersion != 800 || info.DefaultUVBytes != 0 {
				s.t.Fatal("R34真实FullKey/来源策略不符", src)
			}
		}
		appearance, err := v3.R31TestInspectAppearancePacket(s.h.renderer, p)
		if err != nil || len(appearance) != 3 {
			s.t.Fatal("R34实际push旁录错误", err)
		}
		for _, a := range appearance {
			gold := s.inputs.cases[a.Object.Slot-1]
			if a.AlphaRef != gold.AlphaRef || a.Blend != gold.Blend || a.Packed != gold.Packed || a.Unshaded != 1 {
				s.t.Fatal("R34真实AlphaRef/Blend未消费标量", a)
			}
		}
		ob := r34ScalarGPUObservation{Target: p.Passes[0].Target, PresentTarget: p.PresentTarget, Color: color, Depth: depth, Description: desc, DepthSupport: support, Capabilities: s.owner.Capabilities(), Stats: stats, Packet: uv, Scalars: scalars, Appearance: appearance, RunCount: 7, GroundRuns: 4, ModelRuns: 3, FrozenIdentity: v3.FrameIdentity{DocID: st.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.ReadySimulationRevision, SampleSerial: st.ReadySampleSerial}}
		if len(p.ImageReadbacks) > 1 {
			s.t.Fatal("R34单packet多次图像copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				s.t.Fatal("R34读回未绑同颜色附件")
			}
		}
		s.imageCopies += len(p.ImageReadbacks)
		s.scenes[p.Identity.Scene] = true
		s.observations[p.Identity] = ob
	}
	return packets, nil
}

// 只重封渲染attempt；四份scalar在capture之前真实Prepare一次，此循环不推进carry/F。
func r34GPUCaptureFrozen(t *testing.T, h *gpuHarness, inputs *r34GPUScalarInputs) v3.CaptureResult {
	t.Helper()
	const id = "R34唯一Game标量读回"
	st := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: st.DocID, ID: id, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		s := h.renderer.Status()
		h.sample = max(h.sample, s.ReadySampleSerial) + 1
		if err := h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: s.DocID, SimulationRevision: s.DesiredSimulationRevision, SampleSerial: h.sample, GlobalElapsedMS: 900, Times: inputs, ScalarResults: inputs}); err != nil {
			t.Fatal(err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		c, ok := h.renderer.CaptureResult(id)
		if !ok || c.State == v3.CaptureFailed {
			t.Fatal("R34唯一capture实际失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			if c.Receipt == nil || c.Receipt.Identity.DocID != st.DocID || c.Receipt.Identity.Revision != st.AppliedRevision || c.Receipt.Identity.CameraRevision != st.View.Revision || c.Receipt.Identity.EnvironmentRevision != st.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != st.DesiredSimulationRevision || c.Receipt.Submission == 0 || c.Receipt.DeviceEpoch == 0 || c.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || c.Receipt.FlightSlot >= c.Receipt.FlightCount || len(c.RGBA) != int(c.Width*c.Height)*4 {
				t.Fatal("R34真实完成/呈现双门身份错误", c.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R34唯一capture未在有界轮次完成", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR34GameScalarAppearanceGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R34入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R34_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.14"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R34缺版本bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R34输出越界", output, err)
	}
	if i, err := os.Stat(output); err != nil || !i.IsDir() {
		t.Fatal("R34输出须由根预建", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R34_GPU_ORACLE_PATH")
	if !filepath.IsAbs(oraclePath) {
		t.Fatal("R34缺独立oracle绝对路径")
	}
	body, err := os.ReadFile(oraclePath)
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
			Pixels                      []byte `json:"rgbaBase64"`
		}
		Cases    []r34ScalarGPUCase
		Expected struct {
			SampledInstances, VisibleGeosets, GroundRuns, ModelRuns, AllRuns, CheckedPixels, DefaultUVBytes, SourceUVBytes, DefaultUVBuffers, Tolerance int
			Queue20, Queue24                                                                                                                            struct{ Collected, Accepted, Truncated int }
		}
	}
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 4 || len(oracle.Textures) != 1 {
		t.Fatal("R34独立oracle形状错误", err)
	}
	e := oracle.Expected
	// D16保已封oracle的历史元信息，当前实际D32目标由observer另核。
	if oracle.Target.Width != 512 || oracle.Target.Height != 512 || oracle.Target.Scenes != 1 || oracle.Target.ImageCopies != 1 || oracle.Target.PNGs != 1 || oracle.Target.Format != "FormatR8g8b8a8Unorm" || oracle.Target.DepthFormat != "FormatD16Unorm" || e.SampledInstances != 4 || e.VisibleGeosets != 3 || e.GroundRuns != 4 || e.ModelRuns != 3 || e.AllRuns != 7 || e.CheckedPixels != 324 || e.SourceUVBytes != 96 || e.DefaultUVBytes != 0 || e.DefaultUVBuffers != 0 || e.Tolerance != 0 || e.Queue20.Collected != 0 || e.Queue20.Accepted != 0 || e.Queue20.Truncated != 0 || e.Queue24.Collected != 3 || e.Queue24.Accepted != 3 || e.Queue24.Truncated != 0 {
		t.Fatal("R34事前冻结规模不符")
	}
	view := gpuView(512, 512)
	if oracle.View.View != view.View || oracle.View.Projection != view.Projection || oracle.View.Eye != view.NativeCamera.Eye || oracle.View.Target != view.NativeCamera.Target || oracle.View.Direction != view.NativeCamera.Direction || oracle.View.Clear != view.Clear {
		t.Fatal("R34冻结相机不符")
	}
	input := gpuScene()
	input.Models = nil
	input.Objects = nil
	texture := v3.AssetKey{7}
	for _, tex := range oracle.Textures {
		if tex.Width != 1 || tex.Height != 1 || tex.SamplerFlags != 2 || !bytes.Equal(tex.Pixels, []byte{0, 0, 0, 255}) {
			t.Fatal("R34冻结黑单mip纹理不符")
		}
	}
	input.Textures = append(input.Textures, v3.TextureAsset{Key: texture, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 255}}}})
	values := &r34GPUScalarInputs{cases: oracle.Cases}
	labels := []string{"global_current_seq_zero_den", "hermite_right_slot_quirk", "linear_integer_f32_ratio", "static_safe_control"}
	frames := []int32{0, 350, 16777217, 0}
	sourceBytes := []int{957, 961, 945, 913}
	centers := [][2]int{{384, 112}, {128, 112}, {384, 368}, {128, 368}}
	translations := [][2]float32{{-256, -256}, {256, -256}, {-256, 256}, {256, 256}}
	controls := []struct {
		Case                 string
		XY                   [2]int
		Want                 [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}{}
	for i, gold := range oracle.Cases {
		world := [16]float32{0: 1, 5: 1, 10: 1, 15: 1, 12: translations[i][0], 14: translations[i][1]}
		if gold.Ordinal != i+1 || gold.Case != labels[i] || gold.SourceBytes != sourceBytes[i] || gold.SourceFormat != mdx.ClassicBinaryMDX || gold.SourceVersion != 800 || gold.MaterialDomain != mdx.ClassicMaterialGameD3D9 || gold.ScalarDomain != mdx.ClassicScalarGame || gold.Time.Sequence != 0 || gold.Time.FrameMS != frames[i] || gold.Time.GlobalElapsedMS != 900 || gold.Opacity != 255 || gold.PreF || gold.World != world || gold.ControlPixel != centers[i] || gold.PatchRadius != 4 || gold.Tolerance != 0 || len(gold.PatchPixels) != 81 || gold.GeoRawAlphaBits != []uint32{0x3f000000, 0, 0x3c80803f, 0x3f000000}[i] || gold.GeoAlphaByte != []uint32{127, 0, 3, 127}[i] || gold.LayerRawAlphaBits != []uint32{0x3d23d70a, 0x3f800000, 0x3f800000, 0x3d23d70a}[i] || gold.LayerVisibility != []uint32{10, 255, 255, 10}[i] || gold.PackedBGRA != []uint32{0x7fffffff, 0x00ffffff, 0x03ffffff, 0x7fffffff}[i] || gold.Packed != []uint32{0x04ffffff, 0x00ffffff, 0x03ffffff, 0x04ffffff}[i] || gold.ExpectedRun != (i != 1) || gold.AlphaRef != 4 || gold.Blend != 4 {
			t.Fatal("R34四例字面/Time/域与oracle不符", i)
		}
		want := [4]byte{20, 180, 30, 255}
		if i == 0 || i == 3 {
			want = [4]byte{0, 0, 0, 4}
		}
		if gold.RGBA != want {
			t.Fatal("R34独立RGBA与受控材质不符")
		}
		for j, p := range gold.PatchPixels {
			if p.X != gold.ControlPixel[0]-4+j%9 || p.Y != gold.ControlPixel[1]-4+j/9 || p.RGBA != gold.RGBA {
				t.Fatal("R34独立81点展开错误", i, j)
			}
		}
		wire := gold.SourceBody
		if len(wire) != gold.SourceBytes || len(wire) < 16 || string(wire[:8]) != "MDLXVERS" || binary.LittleEndian.Uint32(wire[8:12]) != 4 || binary.LittleEndian.Uint32(wire[12:16]) != 800 {
			t.Fatal("R34独立MDX首VERS错误", i)
		}
		d, err := mdx.CompileClassicGameScalar(wire, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal("R34独立输入未达Game完整入口", err)
		}
		info := d.Info()
		if info.ScalarDomain != mdx.ClassicScalarGame || info.GeosetCount != 1 || info.LayerCount != 1 || info.DefaultUVBytes != 0 {
			t.Fatal("R34定义规模/策略错误", info)
		}
		state, err := d.NewScalarState()
		if err != nil {
			t.Fatal(err)
		}
		_, result, err := d.PrepareScalar(state, mdx.ClassicScalarPrepareInput{Time: gold.Time, Opacity: gold.Opacity, PreF: gold.PreF})
		if err != nil {
			t.Fatal("R34真实候选标量求值", err)
		}
		raw, alpha, err := result.Geoset(0)
		if err != nil || raw != gold.GeoRawAlphaBits || uint32(alpha) != gold.GeoAlphaByte {
			t.Fatal("R34实际GEOS结果不等独立字面", raw, alpha, err)
		}
		raw, alpha, err = result.Layer(0)
		if err != nil || raw != gold.LayerRawAlphaBits || uint32(alpha) != gold.LayerVisibility {
			t.Fatal("R34实际层结果不等独立字面", raw, alpha, err)
		}
		a := v3.ModelAsset{Key: v3.AssetKey{byte(40 + i)}, SourceKey: v3.GameClassicScalarSourceKey(v3.GameClassicMaterialSourceKey(v3.LogicalSourceKey{byte(40 + i)})), RuntimeSourceKey: v3.LogicalSourceKey{byte(40 + i), 1}, Definition: d}
		for _, req := range d.TextureRequirements() {
			if req.TextureID != 0 {
				t.Fatal("R34源出现额外texture")
			}
			a.Textures = append(a.Textures, v3.ModelTextureBinding{TextureID: 0, Texture: texture, SourceKey: v3.LogicalSourceKey(texture), NativeSamplerFlags: 2})
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: gold.World, Appearance: gpuAppearance()})
		values.assets = append(values.assets, a)
		values.results = append(values.results, result)
		controls = append(controls, struct {
			Case                 string
			XY                   [2]int
			Want                 [4]byte
			Pixels, FailedPixels int
			Passed               bool
		}{Case: gold.Case, XY: gold.ControlPixel, Want: gold.RGBA})
	}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = view
	h.view.Revision++
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	// 沿R26已修的WSI前置；不把唯一capture当resize预热，不重试失败截图。
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R34 drawable错误", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R34交换链未稳定")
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
	observer := &r34ScalarGPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, inputs: values, observations: map[rendering.SceneFrameIdentity]r34ScalarGPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r34GPUCaptureFrozen(t, h, values)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R34唯一copy/强回执不符", capture.Receipt)
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != ob.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R34完成读回未绑同附件")
		}
	}
	if images != 1 {
		t.Fatal("R34完成图像数错误")
	}
	passed, checked := true, 0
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
						t.Errorf("R34控点%s(%d,%d)=%v want=%v，容差0", c.Case, x, y, got, c.Want)
					}
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
	}
	if checked != 324 {
		t.Fatal("R34控点分母错误", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "native-scalar.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal(encodeErr, closeErr)
	}
	infos := make([]mdx.ClassicScalarResultInfo, len(values.results))
	for i, r := range values.results {
		infos[i] = r.Info()
	}
	receipt := struct {
		Schema, Width, Height, SceneCount, ImageCopyCount, ComponentTolerance, CheckedPixels int
		Version                                                                              string
		Passed, ActualGPUExecuted, NativePixelGold                                           bool
		OraclePath                                                                           string
		Observation                                                                          r34ScalarGPUObservation
		Receipt                                                                              *v3.Receipt
		Controls                                                                             any
		Results                                                                              []mdx.ClassicScalarResultInfo
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.14", passed, true, false, oraclePath, ob, capture.Receipt, controls, infos}
	body, err = json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "native-scalar-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；四源Game标量/单scene/单RGBAcopy/324像素/7runs，通过=%t", passed)
}
