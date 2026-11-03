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

type r37GPUObject struct {
	Slot                  uint32
	Source                string
	World                 [16]float32
	Time                  mdx.ClassicTime
	ModelInstanceID       uint64
	AllBad                bool
	ExpectedGroupBits     [12]uint32
	ExpectedGroupClasses  []string
	Speed                 float32
	FirstTick, SecondTick uint32
	IncrementMS           int32
}
type r37GPUControl struct {
	Case                   string
	ControlPixel           [2]int
	RGBA                   [4]byte
	PatchRadius, Tolerance int
	PatchPixels            []struct {
		X, Y int
		RGBA [4]byte
	}
}
type r37GPUOracle struct {
	SchemaVersion int
	Frozen        bool
	Sources       []struct {
		ID                 string
		SourceBase64       []byte
		SourceBytes        int
		Mesh, PRE2, Ribbon bool
	}
	Objects []r37GPUObject
	View    struct {
		View, Projection       [16]float32
		Eye, Target, Direction [3]float32
		Clear                  [4]float32
	}
	Textures []struct {
		Width, Height, SamplerFlags int
		RGBABase64                  []byte
	}
	Controls []r37GPUControl
	Expected struct {
		SceneCount, ImageCopyCount, Width, Height, ControlPixels, Tolerance                                      int
		Queue20Collected, Queue20Accepted, Queue20Truncated, Queue24Collected, Queue24Accepted, Queue24Truncated int
		GroundRuns, ModelRuns, PRE2Runs, RibbonRuns, TotalRuns                                                   int
		PRE2Particles, PRE2Vertices, PRE2Indices, RibbonVertices, RibbonWordIndices                              int
		SourceUVBytes, DefaultUVBytes, ModelStorageBytes                                                         int
	}
}
type r37GPUObservation struct {
	Target, PresentTarget, Color, Depth                                     rendering.SceneResourceRef
	Description                                                             rendering.SceneTargetDesc
	DepthSupport                                                            rendering.SceneFormatSupport
	FrozenIdentity                                                          v3.FrameIdentity
	ImageReadback                                                           rendering.SceneImageReadback
	Nodes                                                                   v3.R37NodePacketFact
	UV                                                                      v3.R29UVPacketFact
	AllBadGEOS, AllBadPRE2, AllBadRibbon, FiniteArithmetic, FiniteNeighbour bool
}
type r37GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	oracle       *r37GPUOracle
	observations map[rendering.SceneFrameIdentity]r37GPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func r37BitsFinite(bits uint32) bool { return bits&0x7f800000 != 0x7f800000 }
func r37BitClass(bits uint32) string {
	if bits&0x7fffffff == 0 {
		return "zero"
	}
	if bits&0x7f800000 == 0x7f800000 {
		if bits&0x007fffff != 0 {
			return "nan"
		}
		if bits>>31 != 0 {
			return "negativeInfinity"
		}
		return "positiveInfinity"
	}
	return "finite"
}
func (o *r37GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, p := range packets {
		if len(p.Passes) != 1 || p.Passes[0].Target != p.PresentTarget {
			o.t.Fatal("R37实际pass与Present target不一致")
		}
		desc, err := o.owner.TargetDescription(p.PresentTarget)
		if err != nil {
			o.t.Fatal(err)
		}
		support := o.owner.FormatSupport(gpu_types.FormatD32Sfloat)
		if !support.DepthAttachment || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm {
			o.t.Fatal("R37真实UNORM/D32目标错误", desc, support)
		}
		color, err := o.owner.TargetColor(p.PresentTarget, 0)
		if err != nil {
			o.t.Fatal(err)
		}
		depth, err := o.owner.TargetDepth(p.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R37实际附件未闭", err)
		}
		fact, err := v3.R37TestInspectNodePacket(o.h.renderer, p)
		if err != nil {
			o.t.Fatal(err)
		}
		e, s := o.oracle.Expected, fact.Stats
		// 本场景未配置water/cliff；32B push只来自RIBB逐层提交。
		ribbonRuns := 0
		for _, run := range p.Passes[0].Runs {
			if run.PushBytes == 32 {
				ribbonRuns++
			}
		}
		if ribbonRuns != e.RibbonRuns {
			o.t.Fatal("R37真实RIBB未逐层提交两个32B push", ribbonRuns, e.RibbonRuns)
		}
		uv, err := v3.R29TestInspectUVPacket(o.h.renderer, p)
		if err != nil || int(uv.SourceUVBytes) != e.SourceUVBytes || int(uv.DefaultUVBytes) != e.DefaultUVBytes || uv.DefaultBuffers != 0 || len(uv.Runs) != 4 || int(fact.ModelStorageBytes) != e.ModelStorageBytes {
			o.t.Fatal("R37真实UV/模型冻结storage范围错误", err, uv, fact.ModelStorageBytes)
		}
		if int(s.Queue20Collected) != e.Queue20Collected || int(s.Queue20Accepted) != e.Queue20Accepted || int(s.Queue20Truncated) != e.Queue20Truncated || int(s.Queue24Collected) != e.Queue24Collected || int(s.Queue24Accepted) != e.Queue24Accepted || int(s.Queue24Truncated) != e.Queue24Truncated || fact.Runs != e.TotalRuns || len(fact.Geosets) != len(o.oracle.Objects) {
			o.t.Fatal("R37真实队列或run不等独立期望", fact)
		}
		if int(fact.PRE2Stats.LiveParticles) != e.PRE2Particles || int(fact.PRE2Stats.Vertices) != e.PRE2Vertices || int(fact.PRE2Stats.Indices) != e.PRE2Indices || int(fact.RibbonStats.Vertices) != e.RibbonVertices || int(fact.RibbonStats.WordIndices) != e.RibbonWordIndices {
			o.t.Fatal("R37真实FX数量不等独立期望", fact.PRE2Stats, fact.RibbonStats)
		}
		ob := r37GPUObservation{Target: p.Passes[0].Target, PresentTarget: p.PresentTarget, Color: color, Depth: depth, Description: desc, DepthSupport: support, Nodes: fact, UV: uv}
		finiteSeen, badSeen := 0, 0
		for _, g := range fact.Geosets {
			var gold *r37GPUObject
			for i := range o.oracle.Objects {
				if o.oracle.Objects[i].Slot == g.Object.Slot {
					gold = &o.oracle.Objects[i]
					break
				}
			}
			if gold == nil || g.Object.Generation != 1 || g.NodeDomain != mdx.ClassicNodeGameArithmetic || len(g.Groups) != 1 || !g.UploadedGroups {
				o.t.Fatal("R37实际GEOS域/组/真实上传不完整", g)
			}
			if gold.AllBad {
				nonfinite := false
				if len(gold.ExpectedGroupClasses) != 12 {
					o.t.Fatal("R37坏组缺独立分类")
				}
				for i, word := range g.Groups[0] {
					if r37BitClass(word) != gold.ExpectedGroupClasses[i] {
						o.t.Fatal("R37实际坏组分类不等独立字面", i, r37BitClass(word), gold.ExpectedGroupClasses[i])
					}
					nonfinite = nonfinite || !r37BitsFinite(word)
				}
				if !nonfinite || !g.BoundsValid || !g.BoundsConservative {
					o.t.Fatal("R37全坏内部GEOS被清理或unknown冒empty", g)
				}
				badSeen++
			} else {
				if g.Groups[0] != gold.ExpectedGroupBits || !g.BoundsValid || g.BoundsConservative {
					o.t.Fatal("R37有限节点组未等独立逐f32字面", g, gold)
				}
				for _, word := range g.Groups[0] {
					if !r37BitsFinite(word) {
						o.t.Fatal("R37有限控制含坏值")
					}
				}
				finiteSeen++
			}
		}
		ob.AllBadGEOS = badSeen == 1
		ob.FiniteArithmetic = finiteSeen == 3
		ob.FiniteNeighbour = finiteSeen == 3
		ob.AllBadPRE2 = len(fact.PRE2) == 1
		for _, f := range fact.PRE2 {
			ob.AllBadPRE2 = ob.AllBadPRE2 && f.NodeDomain == mdx.ClassicNodeGameArithmetic && f.ReferencedVertices > 0 && f.NonfiniteReferencedVertices == f.ReferencedVertices
		}
		ob.AllBadRibbon = len(fact.Ribbon) == 1
		for _, f := range fact.Ribbon {
			ob.AllBadRibbon = ob.AllBadRibbon && f.NodeDomain == mdx.ClassicNodeGameArithmetic && f.ReferencedVertices > 0 && f.NonfiniteReferencedVertices == f.ReferencedVertices
		}
		if !ob.AllBadGEOS || !ob.AllBadPRE2 || !ob.AllBadRibbon || !ob.FiniteArithmetic || !ob.FiniteNeighbour {
			o.t.Fatal("R37全坏三消费者/邻接有限控制未闭", ob)
		}
		status := o.h.renderer.Status()
		ob.FrozenIdentity = v3.FrameIdentity{DocID: status.DocID, Scene: p.Identity.Scene, Token: p.Identity.Token, Revision: p.Identity.Revision, View: p.Identity.View, ViewEpoch: p.Identity.ViewEpoch, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.ReadySimulationRevision, SampleSerial: status.ReadySampleSerial}
		if len(p.ImageReadbacks) > 1 {
			o.t.Fatal("R37单packet多次图像copy")
		}
		if len(p.ImageReadbacks) == 1 {
			ob.ImageReadback = p.ImageReadbacks[0]
			if ob.ImageReadback.Source != color || ob.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R37读回没有绑定同附件")
			}
		}
		o.imageCopies += len(p.ImageReadbacks)
		o.scenes[p.Identity.Scene] = true
		o.observations[p.Identity] = ob
	}
	return packets, nil
}
func r37GPUCapture(t *testing.T, h *gpuHarness, assets map[v3.ObjectID]v3.ModelAsset, times map[v3.ObjectID]mdx.ClassicTime, rt *v3.R16TestRuntime) v3.CaptureResult {
	t.Helper()
	const id = "R37唯一节点算术读回"
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R37TestFrozenInput(t, h.renderer, assets, times, rt)); err != nil {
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
			t.Fatal("R37唯一capture失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			if c.Receipt == nil || c.Receipt.Identity.DocID != s.DocID || c.Receipt.Identity.Revision != s.AppliedRevision || c.Receipt.Identity.CameraRevision != s.View.Revision || c.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != s.DesiredSimulationRevision || c.Receipt.Submission == 0 || c.Receipt.DeviceEpoch == 0 || c.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || c.Receipt.FlightSlot >= c.Receipt.FlightCount || len(c.RGBA) != 512*512*4 {
				t.Fatal("R37完成/呈现/flight强门错误", c.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R37有界capture未完成", h.renderer.Status())
	return v3.CaptureResult{}
}
func TestR37GameNodeArithmeticGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R37入口显式执行真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R37_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.16"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R37缺本版bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R37输出越界", err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R37输出须由根预建", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R37_GPU_ORACLE_PATH")
	expectedOracle, oracleErr := filepath.Abs(filepath.Join("..", "..", "tmp", "r37-game-node-arithmetic-20261029", "a", "gpu-expected-r2.json"))
	if !filepath.IsAbs(oraclePath) || oracleErr != nil || !strings.EqualFold(filepath.Clean(oraclePath), expectedOracle) {
		t.Fatal("R37缺独立oracle绝对路径")
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle r37GPUOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Sources) != 2 || len(oracle.Objects) != 4 || len(oracle.Controls) < 1 || len(oracle.Controls) > 6 || len(oracle.Textures) != 2 {
		t.Fatal("R37独立oracle形状错误", err)
	}
	e := oracle.Expected
	if e.SceneCount != 1 || e.ImageCopyCount != 1 || e.Width != 512 || e.Height != 512 || e.ControlPixels != 81*len(oracle.Controls) || e.ControlPixels > 486 || e.Tolerance != 0 || e.GroundRuns != 4 || e.ModelRuns != 4 || e.PRE2Runs != 1 || e.RibbonRuns != 2 || e.TotalRuns != 11 {
		t.Fatal("R37事前冻结规模错误", e)
	}
	view := gpuView(512, 512)
	if oracle.View.View != view.View || oracle.View.Projection != view.Projection || oracle.View.Eye != view.NativeCamera.Eye || oracle.View.Target != view.NativeCamera.Target || oracle.View.Direction != view.NativeCamera.Direction || oracle.View.Clear != view.Clear {
		t.Fatal("R37独立冻结相机与实际提交不同")
	}
	input := gpuScene()
	input.Models = nil
	input.Objects = nil
	texture := oracle.Textures[0]
	if texture.Width != 1 || texture.Height != 1 || texture.SamplerFlags != 2 || len(texture.RGBABase64) != 4 {
		t.Fatal("R37冻结单mip纹理错误")
	}
	input.Textures[1].Levels = []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), texture.RGBABase64...)}}
	if oracle.Textures[1].SamplerFlags != 10 || !bytes.Equal(oracle.Textures[1].RGBABase64, texture.RGBABase64) {
		t.Fatal("R37独立bad纹理输入错误")
	}
	textureKeys := map[uint32]v3.AssetKey{2: {2}}
	bindTexture := func(binding *v3.ModelTextureBinding) {
		flags := binding.NativeSamplerFlags
		if flags != 2 && flags != 6 && flags != 10 {
			t.Fatal("R37原TEXS采样资格漂移", flags)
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
			t.Fatal("R37独立raw/首VERS/GEOS不完整", source.ID)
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
			t.Fatal("R37正式Game节点入口策略错误")
		}
		if _, exists := bySource[source.ID]; exists {
			t.Fatal("R37源ID重复")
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
			t.Fatal("R37冻结对象序/时基错误", gold)
		}
		a, ok := bySource[gold.Source]
		if !ok {
			t.Fatal("R37对象源不在冻结目录")
		}
		id := v3.ObjectID{Slot: gold.Slot, Generation: 1}
		assets[id], times[id] = a, gold.Time
		input.Objects = append(input.Objects, v3.Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: gold.World, Appearance: gpuAppearance()})
		if a.Ribbon != nil {
			if !gold.AllBad || gold.ModelInstanceID == 0 || a.PRE2 == nil || gold.Speed != 0 || gold.IncrementMS != 500 || gold.FirstTick != 3000 || gold.SecondTick != 3500 {
				t.Fatal("R37坏mixed必须含真实三消费者")
			}
			mixedAssets = append(mixedAssets, a)
			mixedIDs = append(mixedIDs, gold.ModelInstanceID)
		} else if gold.AllBad {
			t.Fatal("R37全坏目标没有真实FX")
		}
	}
	if len(mixedAssets) != 1 {
		t.Fatal("R37必须仅一只实际坏mixed模型")
	}
	for _, control := range oracle.Controls {
		if control.PatchRadius != 4 || control.Tolerance != 0 || len(control.PatchPixels) != 81 {
			t.Fatal("R37独立81点展开错误")
		}
		for i, pixel := range control.PatchPixels {
			if pixel.X != control.ControlPixel[0]-4+i%9 || pixel.Y != control.ControlPixel[1]-4+i/9 || pixel.RGBA != control.RGBA || pixel.X < 0 || pixel.X >= 512 || pixel.Y < 0 || pixel.Y >= 512 {
				t.Fatal("R37独立控点坐标或RGBA不一致")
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
		t.Fatal("R37drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R37交换链未稳定")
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
			t.Fatal("R37真实发布时基/8出生/2环点不等独立目标", actual, actualGlobal, gold.Time, rt.PRE2.Cost(), rt.States[gold.ModelInstanceID].Cost())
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
		t.Fatal("R37唯一copy/同身份回执未闭")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R37完成读回不是同颜色附件")
		}
	}
	if images != 1 {
		t.Fatal("R37完成图像数错误")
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
					t.Errorf("R37控点%s(%d,%d)=%v want=%v，容差0", gold.Case, pixel.X, pixel.Y, got, pixel.RGBA)
				}
			}
		}
		c.Passed = c.Pixels == 81 && c.FailedPixels == 0
		passed = passed && c.Passed
		controls = append(controls, c)
	}
	if checked != e.ControlPixels {
		t.Fatal("R37控点分母错误")
	}
	file, err := os.OpenFile(filepath.Join(output, "game-node-arithmetic.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, 0, checked, "0.17.16", passed, true, false, ob.AllBadGEOS, ob.AllBadPRE2, ob.AllBadRibbon, ob.FiniteArithmetic, ob.FiniteNeighbour, oraclePath, ob, capture.Receipt, controls}
	body, err = json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal("R37回执只能含bits/分类，不得marshal裸NaN", err)
	}
	file, err = os.OpenFile(filepath.Join(output, "game-node-arithmetic-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
