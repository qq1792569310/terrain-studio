package render_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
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
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r33StandChoice struct {
	Selector     string
	Seed         uint32
	Index        int32
	Draws        uint64
	SeedCalls    int
	ResolveCalls int
	Metadata     mdx.ClassicSequenceInfo
	Time         mdx.ClassicTime
}

type r33StandTimes struct {
	asset      v3.AssetKey
	definition *mdx.ClassicDefinition
	choices    []r33StandChoice
}

func (s *r33StandTimes) ResolveClassicTime(id v3.ObjectID, key v3.AssetKey) (mdx.ClassicTime, error) {
	if key != s.asset || id.Generation != 1 || id.Slot < 1 || int(id.Slot) > len(s.choices) {
		return mdx.ClassicTime{}, fmt.Errorf("R33选择时基的实际实例/资产未知")
	}
	c := &s.choices[id.Slot-1]
	// 只能用真实选择返回值查询同一定义；不借oracle的index或Start造采样输入。
	sequences := s.definition.Sequences()
	if c.Index < 0 || int(c.Index) >= len(sequences) || sequences[c.Index].Index != uint32(c.Index) || !sequences[c.Index].Compiled || sequences[c.Index] != c.Metadata {
		return mdx.ClassicTime{}, fmt.Errorf("R33选择索引与实际编译目录不匹配")
	}
	c.Time = mdx.ClassicTime{Sequence: c.Index, FrameMS: sequences[c.Index].Start, GlobalElapsedMS: 0}
	c.ResolveCalls++
	return c.Time, nil
}

func r33ChooseStand(t *testing.T, d *mdx.ClassicDefinition, game bool) r33StandChoice {
	t.Helper()
	c := r33StandChoice{Selector: "Legacy", Seed: 20, Index: -1}
	process, err := kkwerand.NewProcess(func() (uint32, error) { c.SeedCalls++; return c.Seed, nil })
	if err != nil {
		t.Fatal(err)
	}
	tx, err := process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	if game {
		c.Selector = "Game"
		c.Index, err = mdx.SelectClassicStandGame(d.Sequences(), tx)
	} else {
		c.Index, err = mdx.SelectClassicStand(d.Sequences(), tx)
	}
	if err != nil {
		t.Fatal("R33真实选择失败", err)
	}
	c.Draws = tx.Draws()
	tx.Commit()
	sequences := d.Sequences()
	if c.Index < 0 || int(c.Index) >= len(sequences) || sequences[c.Index].Index != uint32(c.Index) || !sequences[c.Index].Compiled || c.Draws != 1 || c.SeedCalls != 1 {
		t.Fatal("R33真实选择/事务/元数据不完整", c)
	}
	c.Metadata = sequences[c.Index]
	return c
}

type r33StandGroup struct {
	Object v3.ObjectID
	Layer  uint32
	Range  rendering.SceneBufferRange
	Offset uint32
	Matrix mdx.ClassicMatrix48
}

type r33StandObservation struct {
	Target, PresentTarget, Color, Depth rendering.SceneResourceRef
	Description                         rendering.SceneTargetDesc
	DepthSupport                        rendering.SceneFormatSupport
	Capabilities                        rendering.SceneDeviceCapabilities
	FrozenIdentity                      v3.FrameIdentity
	Stats                               v3.ModelFrameStats
	Packet                              v3.R29UVPacketFact
	Sources                             []v3.R30VersionFact
	Groups                              []r33StandGroup
	ImageReadback                       rendering.SceneImageReadback
	RunCount, GroundRuns, ModelRuns     int
}

type r33StandObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	times        *r33StandTimes
	observations map[rendering.SceneFrameIdentity]r33StandObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (s *r33StandObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			s.t.Fatal("R33实际pass/Present未绑定同target")
		}
		desc, err := s.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			s.t.Fatal(err)
		}
		support := s.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != p.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore {
			s.t.Fatal("R33实际512 RGBA/D32目标或能力错误", desc, support)
		}
		color, err := s.owner.TargetColor(p.PresentTarget, 0)
		if err != nil {
			s.t.Fatal(err)
		}
		depth, err := s.owner.TargetDepth(p.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			s.t.Fatal("R33实际附件无效", err)
		}
		status := s.h.renderer.Status()
		stats := status.Models
		if stats.SampledInstances != 2 || stats.VisibleGeosets != 2 || stats.Queue20Collected != 0 || stats.Queue20Accepted != 0 || stats.Queue20Truncated != 0 || stats.Queue24Collected != 2 || stats.Queue24Accepted != 2 || stats.Queue24Truncated != 0 || status.LastToken != p.Identity.Token {
			s.t.Fatal("R33真实Prepare队列/packet身份错误", stats, p.Identity)
		}
		facts, err := v3.R29TestInspectUVPacket(s.h.renderer, p)
		if err != nil || facts.SourceUVBytes != 24 || facts.DefaultUVBytes != 0 || facts.DefaultBuffers != 0 || len(facts.Runs) != 4 || len(p.Passes[0].Runs) != 8 {
			s.t.Fatal("R33实际S24/D0/ref/run不完整", facts, err)
		}
		for _, run := range p.Passes[0].Runs[:4] {
			if run.IndexCount != 96 || run.InstanceCount != 1 {
				s.t.Fatal("R33四地面chunk未先执行", run)
			}
		}
		// model_pages.go每run写一组48B、normal48B及两stage各48B；本夹具4run共一个768B冻结页。
		var data *rendering.SceneUpload
		for i := range p.Uploads {
			u := &p.Uploads[i]
			if len(u.Source) == 4*192 {
				if data != nil || u.Target.Bytes != 4*192 || !u.Target.Resource.Valid() {
					s.t.Fatal("R33实际模型冻结页不唯一/范围错误")
				}
				data = u
			}
		}
		if data == nil {
			s.t.Fatal("R33缺实际768B模型冻结上传")
		}
		identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
		counts := [2][2]int{}
		var groups []r33StandGroup
		for i, fact := range facts.Runs {
			if fact.Object.Generation != 1 || fact.Object.Slot < 1 || fact.Object.Slot > 2 || fact.Layer > 1 || fact.Default || fact.UVBytes != 24 || fact.VertexCount != 3 || fact.Offsets != ([2]uint32{}) || fact.Matrices != ([2]mdx.ClassicMatrix48{identity, identity}) || fact.Packed != 0xffffffff || fact.Geometry != facts.Runs[0].Geometry || fact.UV != facts.Runs[0].UV {
				s.t.Fatal("R33同源几何/普通UV/实际run实例不符", fact)
			}
			counts[fact.Object.Slot-1][fact.Layer]++
			run := p.Passes[0].Runs[i+4]
			if run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
				s.t.Fatal("R33模型run不是完整冻结三角形", run)
			}
			push := p.Passes[0].Push[run.PushOffset : run.PushOffset+96]
			if binary.LittleEndian.Uint32(push[32:]) != uint32(mdx.ClassicRigidWorld) || binary.LittleEndian.Uint32(push[36:]) != 1 || binary.LittleEndian.Uint32(push[64:]) != 1 {
				s.t.Fatal("R33实际HANIM单WORLD/一组/Unshaded未到push")
			}
			at := binary.LittleEndian.Uint32(push) * 4
			if uint64(at)+48 > uint64(len(data.Source)) {
				s.t.Fatal("R33实际group越上传范围", at)
			}
			g := r33StandGroup{Object: fact.Object, Layer: fact.Layer, Range: data.Target, Offset: at}
			for j := range g.Matrix {
				g.Matrix[j] = math.Float32frombits(binary.LittleEndian.Uint32(data.Source[int(at)+j*4:]))
			}
			want := identity
			if fact.Object.Slot == 2 {
				want[9], want[10], want[11] = 128, 48, 32
			}
			choice := s.times.choices[fact.Object.Slot-1]
			if choice.ResolveCalls == 0 || choice.Time.Sequence != choice.Index || choice.Time.FrameMS != choice.Metadata.Start || g.Matrix != want {
				s.t.Fatal("R33真实选择→metadata→Time→冻结group链不符", choice, g)
			}
			groups = append(groups, g)
		}
		if counts != ([2][2]int{{1, 1}, {1, 1}}) {
			s.t.Fatal("R33两实例各两原材质层不完整", counts)
		}
		sources, err := v3.R30TestVersionFacts(s.h.renderer, p)
		if err != nil || len(sources) != 2 {
			s.t.Fatal("R33实际renderer来源缺失", err)
		}
		want := s.h.initial.Models[0]
		for i, source := range sources {
			info := want.Definition.Info()
			if source.Object != (v3.ObjectID{Slot: uint32(i + 1), Generation: 1}) || source.Source != want.SourceKey || source.Runtime != want.RuntimeSourceKey || source.Asset != want.Key || source.Info != info || info.SourceVersion != 800 || info.Format != mdx.ClassicBinaryMDX || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.DefaultUVBytes != 0 || info.Key == (mdx.ClassicDefinitionKey{}) || info.SharedKey == (mdx.ClassicDefinitionKey{}) {
				s.t.Fatal("R33同一Definition/FullKey/SharedKey/物理来源被拆分", source)
			}
		}
		ob := r33StandObservation{Target: p.Passes[0].Target, PresentTarget: p.PresentTarget, Color: color, Depth: depth, Description: desc, DepthSupport: support, Capabilities: s.owner.Capabilities(), Stats: stats, Packet: facts, Sources: sources, Groups: groups, RunCount: 8, GroundRuns: 4, ModelRuns: 4, FrozenIdentity: v3.FrameIdentity{DocID: status.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.ReadySimulationRevision, SampleSerial: status.ReadySampleSerial}}
		if len(p.ImageReadbacks) > 1 {
			s.t.Fatal("R33单packet多次图像copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				s.t.Fatal("R33读回未绑定同target颜色附件")
			}
		}
		s.imageCopies += len(p.ImageReadbacks)
		s.scenes[p.Identity.Scene] = true
		s.observations[p.Identity] = ob
	}
	return packets, nil
}

// 仅本次选择见证替换默认时基入口；沿旧有界capture双门，不改旧helper，不重抽或重试失败截图。
func r33CaptureSelected(t *testing.T, h *gpuHarness, times *r33StandTimes) v3.CaptureResult {
	t.Helper()
	const id = "R33唯一Stand选择读回"
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		current := h.renderer.Status()
		h.sample = max(h.sample, current.ReadySampleSerial) + 1
		if err := h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: current.DocID, SimulationRevision: current.DesiredSimulationRevision, SampleSerial: h.sample, TimelineMS: 0, GlobalElapsedMS: 0, Times: times}); err != nil {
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
			t.Fatal("R33唯一截图丢失或实际失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			if c.Receipt == nil || c.Receipt.Identity.DocID != s.DocID || c.Receipt.Identity.Revision != s.AppliedRevision || c.Receipt.Identity.CameraRevision != s.View.Revision || c.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != s.DesiredSimulationRevision || c.Receipt.Submission == 0 || c.Receipt.DeviceEpoch == 0 || c.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || c.Receipt.FlightSlot >= c.Receipt.FlightCount || len(c.RGBA) != int(c.Width*c.Height)*4 {
				t.Fatal("R33实际GPU双门身份不完整", c.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R33未在有界轮次完成唯一截图", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR33GameStandSelectionGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R33限定入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R33_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.13"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R33缺版本bin内绝对输出路径", err)
	}
	relative, err := filepath.Rel(root, output)
	if err != nil || relative == "." || relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatal("R33输出越界", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R33输出须由根预建新槽", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R33_GPU_ORACLE_PATH")
	if !filepath.IsAbs(oraclePath) {
		t.Fatal("R33缺独立事前oracle绝对路径")
	}
	oracleBody, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		SchemaVersion  int
		Frozen         bool
		SourceBytes    int
		SourceBody     []byte `json:"sourceBase64"`
		SourceVersion  uint32
		SourceFormat   mdx.ClassicFormat
		MaterialDomain mdx.ClassicMaterialDomain
		Target         struct {
			Width, Height, Scenes, ImageCopies, PNGs int
			Format, DepthFormat                      string
		}
		View struct {
			View, Projection       [16]float32
			Eye, Target, Direction [3]float32
			Clear                  [4]float32
		}
		Textures []struct {
			ID, Width, Height, SamplerFlags int
			RGBABase64                      []byte `json:"rgbaBase64"`
		}
		Cases []struct {
			Case, Label, Selector        string
			Ordinal                      int
			Seed                         uint32
			SelectionDraws               uint64
			SelectedIndex, SelectedStart int32
			World                        [16]float32
			GroupMatrix                  mdx.ClassicMatrix48
			Translation                  [3]float32
			ControlPixel                 [2]int
			RGBA                         [4]byte
			PatchRadius, Tolerance       int
			PatchPixels                  []struct {
				X, Y int
				RGBA [4]byte
			}
		}
		Expected struct {
			SampledInstances, VisibleGeosets, GroundRuns, ModelRuns, AllRuns, CheckedPixels, DefaultUVBytes, SourceUVBytes, DefaultUVBuffers, Tolerance int
			Queue20, Queue24                                                                                                                            struct{ Collected, Accepted, Truncated int }
		}
	}
	if err = json.Unmarshal(oracleBody, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 2 || len(oracle.Textures) != 2 {
		t.Fatal("R33独立oracle形状错误", err)
	}
	// D16保已封oracle的历史元信息，当前实际D32目标由observer另核。
	if oracle.Target.Width != 512 || oracle.Target.Height != 512 || oracle.Target.Scenes != 1 || oracle.Target.ImageCopies != 1 || oracle.Target.PNGs != 1 || oracle.Target.Format != "FormatR8g8b8a8Unorm" || oracle.Target.DepthFormat != "FormatD16Unorm" || oracle.Expected.SampledInstances != 2 || oracle.Expected.VisibleGeosets != 2 || oracle.Expected.GroundRuns != 4 || oracle.Expected.ModelRuns != 4 || oracle.Expected.AllRuns != 8 || oracle.Expected.CheckedPixels != 162 || oracle.Expected.DefaultUVBytes != 0 || oracle.Expected.SourceUVBytes != 24 || oracle.Expected.DefaultUVBuffers != 0 || oracle.Expected.Tolerance != 0 || oracle.Expected.Queue20.Collected != 0 || oracle.Expected.Queue20.Accepted != 0 || oracle.Expected.Queue20.Truncated != 0 || oracle.Expected.Queue24.Collected != 2 || oracle.Expected.Queue24.Accepted != 2 || oracle.Expected.Queue24.Truncated != 0 {
		t.Fatal("R33字面规模与A事前冻结不符")
	}
	view := gpuView(512, 512)
	if oracle.View.View != view.View || oracle.View.Projection != view.Projection || oracle.View.Eye != view.NativeCamera.Eye || oracle.View.Target != view.NativeCamera.Target || oracle.View.Direction != view.NativeCamera.Direction || oracle.View.Clear != view.Clear {
		t.Fatal("R33实际相机与独立oracle不符")
	}
	body := oracle.SourceBody
	if len(body) != 1369 || oracle.SourceBytes != len(body) || string(body[:8]) != "MDLXVERS" || binary.LittleEndian.Uint32(body[8:12]) != 4 || binary.LittleEndian.Uint32(body[12:16]) != 800 || oracle.SourceVersion != 800 || oracle.SourceFormat != mdx.ClassicBinaryMDX || oracle.MaterialDomain != mdx.ClassicMaterialGameD3D9 {
		t.Fatal("R33独立raw来源/版本错误")
	}
	// 唯一一次编译、一个定义和一份资产；选择器域不能拆原物理源/FullKey/SharedKey。
	d, err := mdx.CompileClassicGame(body, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, mdx.ClassicMaterialGameD3D9)
	if err != nil {
		t.Fatal(err)
	}
	info, geometry, sequences := d.Info(), d.ExportGeometry(), d.Sequences()
	if info.GeosetCount != 1 || info.LayerCount != 2 || info.SequenceCount != 2 || info.CompiledSequenceCount != 2 || info.DefaultUVBytes != 0 || len(geometry.Geosets) != 1 || len(geometry.Materials) != 1 || len(geometry.Materials[0].Layers) != 2 || len(sequences) != 2 {
		t.Fatal("R33冷定义不是完整双SEQS/双层单GEOS", info)
	}
	geo := geometry.Geosets[0]
	if geo.SkinMode != mdx.ClassicRigidWorld || len(geo.Vertices) != 9 || [9]float32(geo.Vertices) != ([9]float32{0, 0, 0, 96, 0, 0, 0, 64, 48}) || len(geo.UVSets) != 1 || len(geo.UVSets[0]) != 6 || [6]float32(geo.UVSets[0]) != ([6]float32{0, 0, 1, 0, 0, 1}) || len(geo.MTGC) != 1 || geo.MTGC[0] != 1 || len(geo.MATS) != 1 || geo.MATS[0] != 0 {
		t.Fatal("R33原始三角形/UVAS/HANIM消费不符")
	}
	for i, seq := range sequences {
		if seq.Index != uint32(i) || !seq.Compiled || seq.Name != [2]string{"Stand Edge", "Stand Main"}[i] || seq.Start != int32(i*1000) || seq.End != int32(i*1000+999) || math.Float32bits(seq.Rarity) != [2]uint32{0x40a1e275, 0}[i] {
			t.Fatal("R33实际双Stand目录与事前输入不符", seq)
		}
	}
	input := gpuScene()
	input.Models, input.Objects = nil, nil
	input.Textures = input.Textures[:1]
	textureKeys := [2]v3.AssetKey{{7}, {8}}
	red := [4]byte{220, 20, 30, 255}
	for i, flags := range []uint32{6, 10} {
		texture := oracle.Textures[i]
		layer := geometry.Materials[0].Layers[i]
		if texture.ID != i || texture.Width != 1 || texture.Height != 1 || texture.SamplerFlags != int(flags) || !bytes.Equal(texture.RGBABase64, red[:]) || layer.FilterMode != 2 || layer.Shading != 1 || layer.CoordID != 0 || layer.TextureAnimationID != -1 || layer.TextureID != int32(i) || layer.StaticAlpha != 1 {
			t.Fatal("R33原两层及flags6/10双红纹理与独立输入不符", i)
		}
		input.Textures = append(input.Textures, v3.TextureAsset{Key: textureKeys[i], ModelSampler: true, NativeSamplerFlags: flags, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), red[:]...)}}})
	}
	a := v3.ModelAsset{Key: v3.AssetKey{33}, SourceKey: v3.GameClassicMaterialSourceKey(v3.LogicalSourceKey{33}), RuntimeSourceKey: v3.LogicalSourceKey{33, 1}, Definition: d}
	for _, req := range d.TextureRequirements() {
		if req.TextureID > 1 {
			t.Fatal("R33额外可达纹理", req)
		}
		a.Textures = append(a.Textures, v3.ModelTextureBinding{TextureID: req.TextureID, Texture: textureKeys[req.TextureID], SourceKey: v3.LogicalSourceKey(textureKeys[req.TextureID]), NativeSamplerFlags: []uint32{6, 10}[req.TextureID]})
	}
	if len(a.Textures) != 2 {
		t.Fatal("R33真实纹理需求未到两层")
	}
	input.Models = []v3.ModelAsset{a}
	times := &r33StandTimes{asset: a.Key, definition: d, choices: []r33StandChoice{r33ChooseStand(t, d, true), r33ChooseStand(t, d, false)}}
	controls := []struct {
		Case                 string
		XY                   [2]int
		Want                 [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}{{Case: "Game", XY: [2]int{244, 264}, Want: red}, {Case: "Legacy", XY: [2]int{180, 288}, Want: red}}
	for i, c := range times.choices {
		gold := oracle.Cases[i]
		translation := [3]float32{}
		if i == 1 {
			translation = [3]float32{128, 48, 32}
		}
		matrix := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1, 9: translation[0], 10: translation[1], 11: translation[2]}
		if gold.Case != [2]string{"game_actual_stand_selection", "legacy_actual_stand_selection"}[i] || !strings.EqualFold(gold.Label, c.Selector) || gold.Ordinal != i || !strings.EqualFold(gold.Selector, c.Selector) || gold.Seed != 20 || gold.SelectionDraws != c.Draws || gold.SelectedIndex != c.Index || c.Index != int32(i) || gold.SelectedStart != c.Metadata.Start || gold.World != gpuIdentity() || gold.GroupMatrix != matrix || gold.Translation != translation || gold.ControlPixel != controls[i].XY || gold.RGBA != red || gold.PatchRadius != 4 || gold.Tolerance != 0 || len(gold.PatchPixels) != 81 {
			t.Fatal("R33真实选择/元数据/控区与独立oracle不符", i, c)
		}
		for j, pixel := range gold.PatchPixels {
			if pixel.X != controls[i].XY[0]-4+j%9 || pixel.Y != controls[i].XY[1]-4+j/9 || pixel.RGBA != red {
				t.Fatal("R33独立81点字面不符", i, j, pixel)
			}
		}
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: gpuIdentity(), Appearance: gpuAppearance()})
	}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = view
	h.view.Revision++
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	// 沿R26修后WSI前置；唯一capture不承担resize预热，也不放宽Present。
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R33实际drawable尺寸错误", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R33交换链未匹配drawable")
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
	observer := &r33StandObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, times: times, observations: map[rendering.SceneFrameIdentity]r33StandObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r33CaptureSelected(t, h, times)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[identity]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R33唯一RGBAcopy/同身份回执错误", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != ob.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R33完成读回不是同颜色附件正文")
		}
	}
	if images != 1 {
		t.Fatal("R33完成图像数错误", images)
	}
	passed, checked := true, 0
	for i := range controls {
		c := &controls[i]
		for _, pixel := range oracle.Cases[i].PatchPixels {
			at := (pixel.Y*512 + pixel.X) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			c.Pixels++
			checked++
			if got != pixel.RGBA {
				c.FailedPixels++
				if c.FailedPixels == 1 {
					t.Errorf("R33控点%s实际(%d,%d)=%v want=%v，容差0", c.Case, pixel.X, pixel.Y, got, pixel.RGBA)
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
	}
	if checked != 162 {
		t.Fatal("R33控点分母错误", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "native-stand.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
		Choices                                                                              []r33StandChoice
		Observation                                                                          r33StandObservation
		Receipt                                                                              *v3.Receipt
		Controls                                                                             any
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.13", passed, true, false, oraclePath, times.choices, ob, capture.Receipt, controls}
	encoded, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "native-stand-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(encoded)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；同1369B源/一次Definition/两真实Stand选择，单scene单RGBAcopy，162像素/8runs通过=%t", passed)
}
