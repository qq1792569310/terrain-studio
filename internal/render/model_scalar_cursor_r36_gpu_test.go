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
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r36ScalarGPUCase struct {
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
	Time                                                              mdx.ClassicTime
	Opacity                                                           uint8
	PreF                                                              bool
	GeoRawAlphaBits, GeoAlphaByte, LayerRawAlphaBits, LayerVisibility uint32
	PackedBGRA, Packed, AlphaRef, Blend                               uint32
	ExpectedRun                                                       bool
	History                                                           []struct {
		Time mdx.ClassicTime
		PreF bool
	}
}
type r36GPUScalarInputs struct {
	assets  []v3.ModelAsset
	cases   []r36ScalarGPUCase
	results []*mdx.ClassicScalarResult
}

func (s *r36GPUScalarInputs) ResolveClassicTime(id v3.ObjectID, asset v3.AssetKey) (mdx.ClassicTime, error) {
	i := int(id.Slot) - 1
	if id.Generation != 1 || i < 0 || i >= len(s.assets) || s.assets[i].Key != asset {
		return mdx.ClassicTime{}, v3.ErrConflict
	}
	return s.cases[i].Time, nil
}
func (s *r36GPUScalarInputs) ResolveClassicScalarResult(id v3.ObjectID, asset v3.AssetKey, source v3.LogicalSourceKey) (*mdx.ClassicScalarResult, error) {
	i := int(id.Slot) - 1
	if id.Generation != 1 || i < 0 || i >= len(s.assets) || s.assets[i].Key != asset || s.assets[i].SourceKey != source {
		return nil, v3.ErrConflict
	}
	return s.results[i], nil
}

type r36CursorGPUGroup struct {
	Object v3.ObjectID
	Range  rendering.SceneBufferRange
	Offset uint32
	Matrix mdx.ClassicMatrix48
}

type r36ScalarGPUObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	DepthSupport                        rendering.SceneFormatSupport
	Capabilities                        rendering.SceneDeviceCapabilities
	FrozenIdentity                      v3.FrameIdentity
	Stats                               v3.ModelFrameStats
	Packet                              v3.R29UVPacketFact
	Scalars                             v3.R34ScalarPacketFact
	Appearance                          []v3.R31AppearanceFact
	Groups                              []r36CursorGPUGroup
	ImageReadback                       rendering.SceneImageReadback
	RunCount, GroundRuns, ModelRuns     int
}
type r36ScalarGPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	inputs       *r36GPUScalarInputs
	observations map[rendering.SceneFrameIdentity]r36ScalarGPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (s *r36ScalarGPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			s.t.Fatal("R36真实pass/Present target不同")
		}
		desc, err := s.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			s.t.Fatal(err)
		}
		support := s.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != p.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore {
			s.t.Fatal("R36实际RGBA8/D32能力或target错误", desc, support)
		}
		color, err := s.owner.TargetColor(p.PresentTarget, 0)
		if err != nil {
			s.t.Fatal(err)
		}
		depth, err := s.owner.TargetDepth(p.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			s.t.Fatal("R36真实附件无效", err)
		}
		st := s.h.renderer.Status()
		stats := st.Models
		if stats.SampledInstances != 2 || stats.VisibleGeosets != 2 || stats.Queue20Collected != 0 || stats.Queue20Accepted != 0 || stats.Queue20Truncated != 0 || stats.Queue24Collected != 2 || stats.Queue24Accepted != 2 || stats.Queue24Truncated != 0 || st.LastToken != p.Identity.Token {
			s.t.Fatal("R36实际Game标量队列不符", stats)
		}
		uv, err := v3.R29TestInspectUVPacket(s.h.renderer, p)
		if err != nil {
			s.t.Fatal(err)
		}
		if uv.SourceUVBytes != 24 || uv.DefaultUVBytes != 0 || uv.DefaultBuffers != 0 || len(uv.Runs) != 2 || len(p.Passes[0].Runs) != 6 {
			s.t.Fatal("R36真实S24D0/6runs不符", uv, len(p.Passes[0].Runs))
		}
		for _, run := range p.Passes[0].Runs[:4] {
			if run.IndexCount != 96 || run.InstanceCount != 1 {
				s.t.Fatal("R36四地面chunk前缀错误", run)
			}
		}
		for _, run := range p.Passes[0].Runs[4:] {
			if run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 {
				s.t.Fatal("R36真实模型run错误", run)
			}
		}
		identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
		var data *rendering.SceneUpload
		for i := range p.Uploads {
			u := &p.Uploads[i]
			if len(u.Source) == 2*192 {
				if data != nil || u.Target.Bytes != 2*192 || !u.Target.Resource.Valid() {
					s.t.Fatal("R36模型冻结页不唯一/范围错误")
				}
				data = u
			}
		}
		if data == nil {
			s.t.Fatal("R36缺实际384B模型冻结上传")
		}
		var groups []r36CursorGPUGroup
		counts := [2]int{}
		for n, run := range uv.Runs {
			i := int(run.Object.Slot) - 1
			if run.Object.Generation != 1 || i < 0 || i >= 2 {
				s.t.Fatal("R36 run实例错误", run)
			}
			gold := s.inputs.cases[i]
			counts[i]++
			if !gold.ExpectedRun || run.Layer != 0 || run.Default || run.UVBytes != 24 || run.VertexCount != 3 || run.Offsets != ([2]uint32{}) || run.Matrices != ([2]mdx.ClassicMatrix48{identity, identity}) || run.Packed != gold.Packed || run.Geometry != uv.Runs[0].Geometry || run.UV != uv.Runs[0].UV {
				s.t.Fatal("R36实际UV/矩阵/packed错误", run, gold.Case)
			}
			draw := p.Passes[0].Runs[n+4]
			if uint64(draw.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
				s.t.Fatal("R36push范围错误")
			}
			push := p.Passes[0].Push[draw.PushOffset : draw.PushOffset+96]
			if binary.LittleEndian.Uint32(push[32:]) != uint32(mdx.ClassicRigidWorld) || binary.LittleEndian.Uint32(push[36:]) != 1 {
				s.t.Fatal("R36实际HANIM单WORLD/一组未到push")
			}
			at := binary.LittleEndian.Uint32(push) * 4
			if uint64(at)+48 > uint64(len(data.Source)) {
				s.t.Fatal("R36实际group越上传范围")
			}
			g := r36CursorGPUGroup{Object: run.Object, Range: data.Target, Offset: at}
			for j := range g.Matrix {
				g.Matrix[j] = math.Float32frombits(binary.LittleEndian.Uint32(data.Source[int(at)+j*4:]))
			}
			want := identity
			want[9] = gold.World[12]
			if g.Matrix != want {
				s.t.Fatal("R36冻结单WORLD与独立world不同", g, gold.World)
			}
			groups = append(groups, g)
		}
		if counts != ([2]int{1, 1}) {
			s.t.Fatal("R36同源两实例run资格错误", counts)
		}
		scalars, err := v3.R34TestInspectScalarPacket(s.h.renderer, p)
		if err != nil || len(scalars.Geosets) != 2 || len(scalars.Sources) != 2 {
			s.t.Fatal("R36两实例实际scalar旁录错误", err, scalars)
		}
		for _, g := range scalars.Geosets {
			i := int(g.Object.Slot) - 1
			if i < 0 || i >= 2 || g.Object.Generation != 1 {
				s.t.Fatal("R36 GEOS实例越界", g)
			}
			gold := s.inputs.cases[i]
			if g.Definition != s.inputs.assets[i].Definition.Info().Key || g.RawAlphaBits != gold.GeoRawAlphaBits || g.PackedBGRA != gold.PackedBGRA || uint32(g.LayerVisibility) != gold.LayerVisibility || g.Packed != gold.Packed || g.Blend != gold.Blend || g.Unshaded != 1 {
				s.t.Fatal("R36冻结结果未到真实GEOS/层消费", g, gold.Case)
			}
		}
		for i, src := range scalars.Sources {
			a := s.inputs.assets[i]
			info := a.Definition.Info()
			if src.Object != (v3.ObjectID{Slot: uint32(i + 1), Generation: 1}) || src.Asset != a.Key || src.Source != a.SourceKey || src.Runtime != a.RuntimeSourceKey || src.Info != info || info.ScalarDomain != mdx.ClassicScalarGame || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.Format != mdx.ClassicBinaryMDX || info.SourceVersion != 800 || info.DefaultUVBytes != 0 {
				s.t.Fatal("R36真实FullKey/来源策略不符", src)
			}
		}
		appearance, err := v3.R31TestInspectAppearancePacket(s.h.renderer, p)
		if err != nil || len(appearance) != 2 {
			s.t.Fatal("R36实际push旁录错误", err)
		}
		for _, a := range appearance {
			gold := s.inputs.cases[a.Object.Slot-1]
			if a.AlphaRef != gold.AlphaRef || a.Blend != gold.Blend || a.Packed != gold.Packed || a.Unshaded != 1 {
				s.t.Fatal("R36真实AlphaRef/Blend未消费标量", a)
			}
		}
		ob := r36ScalarGPUObservation{Target: p.Passes[0].Target, PresentTarget: p.PresentTarget, Color: color, Depth: depth, Description: desc, DepthSupport: support, Capabilities: s.owner.Capabilities(), Stats: stats, Packet: uv, Scalars: scalars, Appearance: appearance, Groups: groups, RunCount: 6, GroundRuns: 4, ModelRuns: 2, FrozenIdentity: v3.FrameIdentity{DocID: st.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.ReadySimulationRevision, SampleSerial: st.ReadySampleSerial}}
		if len(p.ImageReadbacks) > 1 {
			s.t.Fatal("R36单packet多次图像copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				s.t.Fatal("R36读回未绑同颜色附件")
			}
		}
		s.imageCopies += len(p.ImageReadbacks)
		s.scenes[p.Identity.Scene] = true
		s.observations[p.Identity] = ob
	}
	return packets, nil
}

// 只重封渲染attempt；两份scalar在capture之前经各自真实历史Prepare，此循环不推进carry/F。
func r36GPUCaptureFrozen(t *testing.T, h *gpuHarness, inputs *r36GPUScalarInputs) v3.CaptureResult {
	t.Helper()
	const id = "R36唯一Game标量读回"
	st := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: st.DocID, ID: id, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		s := h.renderer.Status()
		h.sample = max(h.sample, s.ReadySampleSerial) + 1
		if err := h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: s.DocID, SimulationRevision: s.DesiredSimulationRevision, SampleSerial: h.sample, GlobalElapsedMS: 1000, Times: inputs, ScalarResults: inputs}); err != nil {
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
			t.Fatal("R36唯一capture实际失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			if c.Receipt == nil || c.Receipt.Identity.DocID != st.DocID || c.Receipt.Identity.Revision != st.AppliedRevision || c.Receipt.Identity.CameraRevision != st.View.Revision || c.Receipt.Identity.EnvironmentRevision != st.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != st.DesiredSimulationRevision || c.Receipt.Submission == 0 || c.Receipt.DeviceEpoch == 0 || c.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || c.Receipt.FlightSlot >= c.Receipt.FlightCount || len(c.RGBA) != int(c.Width*c.Height)*4 {
				t.Fatal("R36真实完成/呈现双门身份错误", c.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R36唯一capture未在有界轮次完成", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR36LocalScalarHistoryGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R36入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R36_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.15"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R36缺版本bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R36输出越界", output, err)
	}
	if i, err := os.Stat(output); err != nil || !i.IsDir() {
		t.Fatal("R36输出须由根预建", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R36_GPU_ORACLE_PATH")
	if !filepath.IsAbs(oraclePath) {
		t.Fatal("R36缺独立oracle绝对路径")
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		SchemaVersion  int
		Frozen         bool
		SourceBody     []byte `json:"sourceBase64"`
		SourceBytes    int
		SourceVersion  uint32
		SourceFormat   mdx.ClassicFormat
		MaterialDomain mdx.ClassicMaterialDomain
		ScalarDomain   mdx.ClassicScalarDomain

		View struct {
			View, Projection       [16]float32
			Eye, Target, Direction [3]float32
			Clear                  [4]float32
		}
		Textures []struct {
			Width, Height, SamplerFlags int
			Pixels                      []byte `json:"rgbaBase64"`
		}
		Cases    []r36ScalarGPUCase
		Expected struct {
			TestMains, TestSubtests, Scenes, RGBACopies, Width, Height, ControlPixels, Tolerance                     int
			Queue20Collected, Queue20Accepted, Queue20Truncated, Queue24Collected, Queue24Accepted, Queue24Truncated int
			GroundRuns, ModelRuns, Runs, SourceUVBytes, DefaultUVBytes                                               int
			DepthFormat                                                                                              string
			Present                                                                                                  bool
		}
	}
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 2 || len(oracle.Textures) != 1 {
		t.Fatal("R36独立oracle形状错误", err)
	}
	e := oracle.Expected
	// D16保已封oracle的历史元信息，当前实际D32目标由observer另核。
	if e.TestMains != 1 || e.TestSubtests != 0 || e.Scenes != 1 || e.RGBACopies != 1 || e.Width != 512 || e.Height != 512 || e.ControlPixels != 162 || e.Tolerance != 0 || e.Queue20Collected != 0 || e.Queue20Accepted != 0 || e.Queue20Truncated != 0 || e.Queue24Collected != 2 || e.Queue24Accepted != 2 || e.Queue24Truncated != 0 || e.GroundRuns != 4 || e.ModelRuns != 2 || e.Runs != 6 || e.SourceUVBytes != 24 || e.DefaultUVBytes != 0 || e.DepthFormat != "D16Unorm" || !e.Present {
		t.Fatal("R36事前冻结规模不符")
	}
	view := gpuView(512, 512)
	if oracle.View.View != view.View || oracle.View.Projection != view.Projection || oracle.View.Eye != view.NativeCamera.Eye || oracle.View.Target != view.NativeCamera.Target || oracle.View.Direction != view.NativeCamera.Direction || oracle.View.Clear != view.Clear {
		t.Fatal("R36冻结相机不符")
	}
	input := gpuScene()
	input.Models = nil
	input.Objects = nil
	texture := v3.AssetKey{7}
	for _, tex := range oracle.Textures {
		if tex.Width != 1 || tex.Height != 1 || tex.SamplerFlags != 2 || !bytes.Equal(tex.Pixels, []byte{0, 0, 0, 255}) {
			t.Fatal("R36冻结黑单mip纹理不符")
		}
	}
	input.Textures = append(input.Textures, v3.TextureAsset{Key: texture, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 255}}}})
	// A事前独立冻结raw；这里只解码该外部输入，不经被测MDL编码器重造期望。
	wire := oracle.SourceBody
	if len(wire) != oracle.SourceBytes || oracle.SourceBytes != 1005 || len(wire) < 16 || string(wire[:8]) != "MDLXVERS" || binary.LittleEndian.Uint32(wire[8:12]) != 4 || binary.LittleEndian.Uint32(wire[12:16]) != 800 || oracle.SourceFormat != mdx.ClassicBinaryMDX || oracle.SourceVersion != 800 || oracle.MaterialDomain != mdx.ClassicMaterialGameD3D9 || oracle.ScalarDomain != mdx.ClassicScalarGame {
		t.Fatal("R36独立单源/首VERS/策略错误")
	}
	d, err := mdx.CompileClassicGameScalar(wire, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R36独立raw未达正式Game完整入口", err)
	}
	info := d.Info()
	if info.GeosetCount != 1 || info.LayerCount != 1 || info.DefaultUVBytes != 0 || info.ScalarDomain != mdx.ClassicScalarGame || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 {
		t.Fatal("R36定义规模/策略错误", info)
	}
	a := v3.ModelAsset{Key: v3.AssetKey{40}, SourceKey: v3.GameClassicScalarSourceKey(v3.GameClassicMaterialSourceKey(v3.LogicalSourceKey{40})), RuntimeSourceKey: v3.LogicalSourceKey{40, 1}, Definition: d}
	for _, req := range d.TextureRequirements() {
		if req.TextureID != 0 {
			t.Fatal("R36源出现额外纹理")
		}
		a.Textures = append(a.Textures, v3.ModelTextureBinding{TextureID: 0, Texture: texture, SourceKey: v3.LogicalSourceKey(texture), NativeSamplerFlags: 2})
	}
	input.Models = []v3.ModelAsset{a}
	values := &r36GPUScalarInputs{cases: oracle.Cases}
	controls := []struct {
		Case                 string
		XY                   [2]int
		Want                 [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}{}
	for i, gold := range oracle.Cases {
		world := gpuIdentity()
		world[12] = []float32{-256, 256}[i]
		if gold.Ordinal != i+1 || gold.Case != []string{"cold_f0_local_slot0", "history_f1_local_slot2"}[i] || gold.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 500, GlobalElapsedMS: 1000}) || gold.Opacity != 255 || gold.PreF != (i == 1) || gold.World != world || gold.ControlPixel != [][2]int{{384, 240}, {128, 240}}[i] || gold.PatchRadius != 4 || gold.Tolerance != 0 || len(gold.PatchPixels) != 81 || gold.GeoRawAlphaBits != []uint32{0x3f000000, 0x3f800000}[i] || gold.GeoAlphaByte != []uint32{127, 255}[i] || gold.LayerRawAlphaBits != []uint32{0x3d23d70a, 0x3c800000}[i] || gold.LayerVisibility != []uint32{10, 3}[i] || gold.PackedBGRA != []uint32{0x7fffffff, 0xffffffff}[i] || gold.Packed != []uint32{0x04ffffff, 0x03ffffff}[i] || !gold.ExpectedRun || gold.AlphaRef != 4 || gold.Blend != 4 {
			t.Fatal("R36两历史字面/Time/world与oracle不符", i)
		}
		want := [][4]byte{{0, 0, 0, 4}, {20, 180, 30, 255}}[i]
		if gold.RGBA != want {
			t.Fatal("R36独立RGBA与受控材质不符", i)
		}
		for j, pixel := range gold.PatchPixels {
			if pixel.X != gold.ControlPixel[0]-4+j%9 || pixel.Y != gold.ControlPixel[1]-4+j/9 || pixel.RGBA != gold.RGBA {
				t.Fatal("R36独立81点展开错误", i, j)
			}
		}
		frames := []int32{500}
		if i == 1 {
			frames = []int32{0, 1500, 500}
		}
		if len(gold.History) != len(frames) {
			t.Fatal("R36历史步数不同", i)
		}
		state, err := d.NewScalarState()
		if err != nil {
			t.Fatal(err)
		}
		var result *mdx.ClassicScalarResult
		for j, frame := range frames {
			tm := mdx.ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: 1000}
			preF := j != 0
			if gold.History[j].Time != tm || gold.History[j].PreF != preF {
				t.Fatal("R36独立历史字面错误", i, j)
			}
			state, result, err = d.PrepareScalar(state, mdx.ClassicScalarPrepareInput{Time: tm, Opacity: 255, PreF: preF})
			if err != nil {
				t.Fatal("R36真实历史Prepare失败", i, j, err)
			}
		}
		raw, alpha, err := result.Geoset(0)
		if err != nil || raw != gold.GeoRawAlphaBits || uint32(alpha) != gold.GeoAlphaByte {
			t.Fatal("R36实际GEOS结果不等独立字面", raw, alpha, err)
		}
		raw, alpha, err = result.Layer(0)
		if err != nil || raw != gold.LayerRawAlphaBits || uint32(alpha) != gold.LayerVisibility || result.Info().Time != gold.Time || result.Info().PreF != gold.PreF {
			t.Fatal("R36实际层/最终Time不等独立字面", raw, alpha, err)
		}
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
	if values.results[0].Info().Time != values.results[1].Info().Time || values.results[0].Info().BodyKey == values.results[1].Info().BodyKey {
		t.Fatal("R36同Time两真实历史没有不同BodyKey")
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
		t.Fatal("R36 drawable错误", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R36交换链未稳定")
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
	observer := &r36ScalarGPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, inputs: values, observations: map[rendering.SceneFrameIdentity]r36ScalarGPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r36GPUCaptureFrozen(t, h, values)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R36唯一copy/强回执不符", capture.Receipt)
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != ob.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R36完成读回未绑同附件")
		}
	}
	if images != 1 {
		t.Fatal("R36完成图像数错误")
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
						t.Errorf("R36控点%s(%d,%d)=%v want=%v，容差0", c.Case, x, y, got, c.Want)
					}
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
	}
	if checked != 162 {
		t.Fatal("R36控点分母错误", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "local-scalar-history.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
		Observation                                                                          r36ScalarGPUObservation
		Receipt                                                                              *v3.Receipt
		Controls                                                                             any
		Results                                                                              []mdx.ClassicScalarResultInfo
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.15", passed, true, false, oraclePath, ob, capture.Receipt, controls, infos}
	body, err = json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "local-scalar-history-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；同源两历史Game标量/单scene/单RGBAcopy/162像素/6runs，通过=%t", passed)
}
