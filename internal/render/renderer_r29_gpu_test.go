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

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r29UVObservation struct {
	Target, PresentTarget, Color    rendering.SceneResourceRef
	Description                     rendering.SceneTargetDesc
	FrozenIdentity                  v3.FrameIdentity
	Stats                           v3.ModelFrameStats
	Packet                          v3.R29UVPacketFact
	ImageReadback                   rendering.SceneImageReadback
	RunCount, GroundRuns, ModelRuns int
}

type r29UVObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	observations map[rendering.SceneFrameIdentity]r29UVObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (s *r29UVObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := s.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			s.t.Fatal("R29实际pass/Present不是同target")
		}
		desc, err := s.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			s.t.Fatal(err)
		}
		if !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != p.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat {
			s.t.Fatal("R29当前实际目标不是512 RGBA/D32", desc)
		}
		color, err := s.owner.TargetColor(p.PresentTarget, 0)
		if err != nil || !color.Valid() {
			s.t.Fatal(err)
		}
		status := s.h.renderer.Status()
		stats := status.Models
		if stats.SampledInstances != 7 || stats.VisibleGeosets != 7 || stats.Queue20Collected != 7 || stats.Queue20Accepted != 7 || stats.Queue20Truncated != 0 || stats.Queue24Collected != 1 || stats.Queue24Accepted != 1 || stats.Queue24Truncated != 0 || status.LastToken != p.Identity.Token {
			s.t.Fatal("R29真实Prepare/实际packet队列身份不符", stats, p.Identity)
		}
		facts, err := v3.R29TestInspectUVPacket(s.h.renderer, p)
		if err != nil {
			s.t.Fatal("R29实际绑定/冻结矩阵旁录不完整", err)
		}
		if facts.SourceUVBytes != 168 || facts.DefaultUVBytes != 168 || facts.DefaultBuffers != 7 || len(facts.Runs) != 12 || len(p.Passes[0].Runs) != 16 {
			s.t.Fatal("R29实际资源/运行规模不符", facts, len(p.Passes[0].Runs))
		}
		for _, run := range p.Passes[0].Runs[:4] {
			if run.IndexCount != 96 || run.InstanceCount != 1 {
				s.t.Fatal("R29四个地面chunk未先执行", run)
			}
		}
		for _, run := range p.Passes[0].Runs[4:] {
			if run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 {
				s.t.Fatal("R29实际模型run不是完整三角形", run)
			}
		}
		// 这些矩阵/层数来自实施前原生entry合同，独立于屏幕got。
		counts := [7]int{}
		for _, run := range facts.Runs {
			if run.Object.Generation != 1 || run.Object.Slot < 1 || run.Object.Slot > 7 {
				s.t.Fatal("R29实际run实例不是七作者", run)
			}
			slot := int(run.Object.Slot)
			counts[slot-1]++
			last := uint32(1)
			if slot <= 2 {
				last = 0
			}
			if slot == 6 {
				last = 2
			}
			want := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1, 9: .75}
			if slot <= 2 || (slot == 3 && run.Layer == last) {
				want[9] = 0
			}
			if run.Layer > last || (slot == 6 && run.Layer == 1) || run.Matrices[0] != want || run.Matrices[1] != (mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}) || run.Default != (run.Layer == last) || run.UVBytes != 24 || run.VertexCount != 3 || run.Offsets != ([2]uint32{}) || run.Packed != 0xffffffff {
				s.t.Fatal("R29实际push/默认ref或有效entry矩阵不同", run, want)
			}
		}
		if counts != ([7]int{1, 1, 2, 2, 2, 2, 2}) {
			s.t.Fatal("R29七来源实际层数不符", counts)
		}
		ob := r29UVObservation{Target: p.Passes[0].Target, PresentTarget: p.PresentTarget, Color: color, Description: desc, Stats: stats, Packet: facts, RunCount: 16, GroundRuns: 4, ModelRuns: 12, FrozenIdentity: v3.FrameIdentity{DocID: status.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.ReadySimulationRevision, SampleSerial: status.ReadySampleSerial}}
		if len(p.ImageReadbacks) > 1 {
			s.t.Fatal("R29单packet出现多次图像copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				s.t.Fatal("R29读回未绑定同target颜色")
			}
		}
		s.imageCopies += len(p.ImageReadbacks)
		s.scenes[p.Identity.Scene] = true
		s.observations[p.Identity] = ob
	}
	return packets, nil
}

func TestR29GameDefaultUVTextureMatrixGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需由R29限定入口显式执行实际Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R29_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.9"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R29缺版本bin绝对输出路径", err)
	}
	relative, err := filepath.Rel(root, output)
	if err != nil || relative == "." || relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatal("R29输出越界", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R29输出须由根预建新槽", err)
	}
	// 字面控点和颜色先形成，再与A已封独立oracle核对，绝不从got回填。
	controls := []struct {
		Case                 string
		XY                   [2]int
		Want                 [4]byte
		Pixels, FailedPixels int
		Passed               bool
	}{
		{Case: "sphere_single", XY: [2]int{416, 80}, Want: [4]byte{220, 20, 30, 255}},
		{Case: "plain_null_single", XY: [2]int{256, 80}, Want: [4]byte{220, 20, 30, 255}},
		{Case: "rigid_entries", XY: [2]int{96, 80}, Want: [4]byte{220, 20, 30, 255}},
		{Case: "groups_entry", XY: [2]int{416, 240}, Want: [4]byte{20, 30, 220, 255}},
		{Case: "transparent_entry", XY: [2]int{256, 240}, Want: [4]byte{20, 30, 220, 255}},
		{Case: "hidden_identity", XY: [2]int{96, 240}, Want: [4]byte{20, 30, 220, 255}},
		{Case: "groups_plain_null", XY: [2]int{416, 400}, Want: [4]byte{20, 30, 220, 255}},
	}
	oraclePath := os.Getenv("TERRAIN_V3_R29_GPU_ORACLE_PATH")
	if !filepath.IsAbs(oraclePath) {
		t.Fatal("R29缺事前独立oracle绝对路径")
	}
	oracleBody, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		SchemaVersion int
		Frozen        bool
		Cases         []struct {
			Case                                string
			Ordinal                             int
			World                               [16]float32
			ControlPixel                        [2]int
			RGBA                                [4]byte
			PatchRadius, PatchPixels, Tolerance int
		}
	}
	if err = json.Unmarshal(oracleBody, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 7 {
		t.Fatal("R29事前oracle形状不符", err)
	}
	input := gpuScene()
	input.Models = nil
	input.Objects = nil
	pattern := v3.AssetKey{7}
	writer := v3.AssetKey{8}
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
	input.Textures = append(input.Textures, v3.TextureAsset{Key: pattern, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 128, Height: 128, Pixels: pixels}}}, v3.TextureAsset{Key: writer, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{20, 180, 30, 255}}}})
	for i, position := range [][2]float32{{-320, -320}, {0, -320}, {320, -320}, {-320, 0}, {0, 0}, {320, 0}, {-320, 320}} {
		body := v3.R29TestDefaultUVSource(i + 1)
		d, err := mdx.CompileClassic([]byte(body), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}, mdx.ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal(err)
		}
		a := v3.ModelAsset{Key: v3.AssetKey{byte(30 + i)}, SourceKey: v3.GameClassicMaterialSourceKey(v3.LogicalSourceKey{byte(30 + i)}), RuntimeSourceKey: v3.LogicalSourceKey{byte(30 + i), 1}, Definition: d}
		for _, req := range d.TextureRequirements() {
			tex := pattern
			if req.TextureID == 1 {
				tex = writer
			}
			a.Textures = append(a.Textures, v3.ModelTextureBinding{TextureID: req.TextureID, Texture: tex, SourceKey: v3.LogicalSourceKey(tex), NativeSamplerFlags: 2})
		}
		world := gpuIdentity()
		world[12], world[14] = position[0], position[1]
		gold := oracle.Cases[i]
		if gold.Case != controls[i].Case || gold.Ordinal != i+1 || gold.World != world || gold.ControlPixel != controls[i].XY || gold.RGBA != controls[i].Want || gold.PatchRadius != 4 || gold.PatchPixels != 81 || gold.Tolerance != 0 {
			t.Fatal("R29作者/控点与独立oracle不符", i)
		}
		input.Models = append(input.Models, a)
		input.Objects = append(input.Objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: world, Appearance: gpuAppearance()})
	}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = gpuView(512, 512)
	h.view.Revision++
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	// 沿R26/R28先排空并重建真实WSI，唯一capture不承担resize预热。
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R29真实drawable尺寸", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R29交换链未匹配drawable")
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
	observer := &r29UVObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, observations: map[rendering.SceneFrameIdentity]r29UVObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := h.capture(t, "R29唯一默认UV与entry矩阵读回")
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[identity]
	if !ok || ob.FrozenIdentity != capture.Receipt.Identity || !ob.ImageReadback.Source.Valid() || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R29唯一RGBAcopy/同身份回执不符", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || result.SourceFormat != ob.Description.Colors[0].Format || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R29实际完成不是同颜色附件正文")
		}
	}
	if images != 1 {
		t.Fatal("R29完成读回图像数", images)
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
						t.Errorf("R29控点%s实际像素(%d,%d)=%v want=%v，容差0", c.Case, x, y, got, c.Want)
					}
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
	}
	if checked != 567 {
		t.Fatal("R29控点分母不符", checked)
	}
	file, err := os.OpenFile(filepath.Join(output, "native-default-uv.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
		Observation                                                                          r29UVObservation
		Receipt                                                                              *v3.Receipt
		Controls                                                                             any
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.9", passed, true, false, oraclePath, ob, capture.Receipt, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "native-default-uv-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；单scene/单RGBAcopy，七对象567像素/16runs，默认UV及entry矩阵通过=%t", passed)
}
