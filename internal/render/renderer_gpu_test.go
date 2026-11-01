package render_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/systems/logging"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/nativehost"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func gpuScene() v3.InitialScene {
	ground, red := v3.AssetKey{1}, v3.AssetKey{2}
	s := v3.InitialScene{DocID: "GPU独立文档", Revision: 1, Terrain: v3.TerrainSource{Width: 9, Height: 9, Center: [2]float32{-512, -512}, GroundTiles: []uint32{0x4c647274}}}
	s.GroundProfile = v3.DefaultGroundProfile()
	s.Environment = v3.EnvironmentState{Revision: 1, TimeOfDayHours: 12, LightingEnabled: true, Terrain: v3.LightingState{Ambient: [3]float32{1, 1, 1}}, Unit: v3.LightingState{Ambient: [3]float32{1, 1, 1}}}
	for row := 2; row < 4; row++ {
		for i := 0; i < 256; i++ {
			s.Shade.LUT[row][i] = [4]byte{255, 255, 255, 255}
		}
	}
	s.Terrain.Points = make([][7]byte, 81)
	for i := range s.Terrain.Points {
		binary.LittleEndian.PutUint16(s.Terrain.Points[i][:2], 8192)
		s.Terrain.Points[i][6] = 2
	}
	green := make([]byte, 256*256*4)
	for i := 0; i < len(green); i += 4 {
		copy(green[i:], []byte{20, 180, 30, 255})
	}
	s.Textures = []v3.TextureAsset{{Key: ground, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 256, Height: 256, Pixels: green}}}, {Key: red, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{220, 20, 30, 255}}}}}
	s.Ground = []v3.GroundTexture{{TileID: 0x4c647274, Texture: ground, Columns: 4}}
	s.ModelState = v3.ModelState{DocID: s.DocID, SimulationRevision: 1}
	for i := byte(3); i <= 5; i++ {
		s.Models = append(s.Models, gpuClassicAsset(v3.AssetKey{i}, red, i == 4, i == 5, false, 0, 1))
	}
	s.Objects = []v3.Object{{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: v3.AssetKey{3}, ModelSourceKey: v3.LogicalSourceKey{3}, World: gpuIdentity(), Appearance: gpuAppearance()}}
	return s
}
func gpuIdentity() [16]float32 { return [16]float32{0: 1, 5: 1, 10: 1, 15: 1} }
func gpuView(w, h uint32) v3.ViewState {
	// 真实提交的控例相机也翻right基，不只改CPU的预期FrontFace。
	return v3.ViewState{NativeCamera: mdx.ClassicCamera{Present: true, Eye: [3]float32{0, 0, 1000}, Direction: [3]float32{0, 0, -1}}, Revision: 1, Width: w, Height: h, Clear: [4]float32{.1, .1, .1, 1}, View: [16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}, Projection: [16]float32{0: 1.0 / 512, 5: -1.0 / 512, 10: -1.0 / 2000, 15: 1}}
}

type gpuHarness struct {
	host     *engine.Host
	renderer *v3.Renderer
	device   *rendering.GPUDevice
	view     v3.ViewState
	sample   uint64
	frameMS  int32
	initial  v3.InitialScene
}

func startGPU(t *testing.T) *gpuHarness {
	return startGPUScene(t, gpuScene())
}

func startGPUScene(t *testing.T, scene v3.InitialScene, beforeOpen ...func(*v3.Renderer)) *gpuHarness {
	t.Helper()
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需显式TERRAIN_V3_GPU_TEST=1执行V3实际Vulkan门")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	if err := nativehost.PrepareRuntime(); err != nil {
		t.Fatal(err)
	}
	db := nativehost.NewAssetDatabase()
	host := engine.NewHost("V3常驻渲染合同", &logging.LogStream{}, db)
	if err := host.Initialize(96, 64, 0, 0, nil); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(host.Teardown)
	if err := host.InitializeRenderer(); err != nil {
		t.Fatal(err)
	}
	device := host.Window.GpuInstance.PrimaryDevice()
	r, err := v3.New(device, 901)
	if err != nil {
		t.Fatal(err)
	}
	h := &gpuHarness{host: host, renderer: r, device: device, view: gpuView(uint32(host.Window.Width()), uint32(host.Window.Height())), initial: scene}
	if err = r.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	for _, observe := range beforeOpen {
		observe(r)
	}
	if err = r.Open(h.initial); err != nil {
		t.Fatal(err)
	}
	host.SetSceneFrameSource(r)
	t.Cleanup(func() {
		host.SetSceneFrameSource(nil)
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	t.Logf("实际交换链flight=%d；目录登记不等GPU已热", len(device.LogicalDevice.SwapChain.Images))
	for i, img := range device.LogicalDevice.SwapChain.Images {
		t.Logf("实际交换链图像%d格式=%d；地表/SHD/离屏目标为原数值UNORM", i, img.Format)
	}
	return h
}
func (h *gpuHarness) capture(t *testing.T, id string) v3.CaptureResult {
	t.Helper()
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		h.prepare(t)
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		c, ok := h.renderer.CaptureResult(id)
		if !ok {
			t.Fatal("截图请求丢失")
		}
		if c.State == v3.CaptureFailed {
			t.Fatal("实际GPU截图失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			if c.Receipt == nil || c.Receipt.Identity.DocID != s.DocID || c.Receipt.Identity.Revision != s.AppliedRevision || c.Receipt.Identity.CameraRevision != s.View.Revision || c.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || c.Receipt.Submission == 0 || c.Receipt.DeviceEpoch == 0 || c.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || c.Receipt.FlightSlot >= c.Receipt.FlightCount || len(c.RGBA) != int(c.Width*c.Height)*4 {
				t.Fatal("实际GPU双门身份不完整", c.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("实际GPU未在有界轮次内完成截图", h.renderer.Status())
	return v3.CaptureResult{}
}
func redPixels(p []byte) int {
	n := 0
	for i := 0; i < len(p); i += 4 {
		if int(p[i]) > int(p[i+1])*2 && p[i] > 120 {
			n++
		}
	}
	return n
}
func (h *gpuHarness) upsert(t *testing.T, o v3.Object) {
	t.Helper()
	s := h.renderer.Status()
	for _, m := range h.initial.Models {
		if m.Key == o.Asset {
			o.ModelSourceKey = m.SourceKey
			break
		}
	}
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Upsert: []v3.Object{o}}); err != nil {
		t.Fatal(err)
	}
}

func TestRendererActualVulkanPersistentEditsFacesAndCompletion(t *testing.T) {
	h := startGPU(t)
	front := h.capture(t, "正面")
	if redPixels(front.RGBA) < 8 {
		t.Fatal("单面正常朝向的实际模型未绘出", redPixels(front.RGBA))
	}
	stats := h.renderer.Status().Stats
	o := h.initial.Objects[0]
	o.Asset = v3.AssetKey{4}
	h.upsert(t, o)
	back := h.capture(t, "反面")
	if redPixels(back.RGBA) != 0 {
		t.Fatal("单面模型反面未被实际剔除", redPixels(back.RGBA))
	}
	o.Asset = v3.AssetKey{5}
	h.upsert(t, o)
	two := h.capture(t, "双面")
	if redPixels(two.RGBA) < 8 {
		t.Fatal("源TwoSided没有被实际消费")
	}
	o.Asset = v3.AssetKey{3}
	o.World[0] = -1
	h.upsert(t, o)
	mirror := h.capture(t, "镜像")
	if redPixels(mirror.RGBA) != 0 {
		t.Fatal("负scale没有保原固定cull")
	}
	if s := h.renderer.Status().Stats; s.GeometryCreated != stats.GeometryCreated || s.TextureAssets != stats.TextureAssets || s.ModelAssets != stats.ModelAssets {
		t.Fatal("对象目录更新重登共享资产", stats, s)
	}
	// R3（计划08e38e0，实现1d67957）起负World det不再自动翻frontFace，上面镜像态的单面模型已整体剔除，
	// 抬高地表没有可遮挡的模型。高度门靠真实遮挡证明消费，先把同一对象暖恢复为正scale，在模型可见的图上比较。
	o.World[0] = 1
	h.upsert(t, o)
	visible := h.capture(t, "镜像后恢复")
	before := h.initial.Terrain.Points[40]
	after := before
	// 固定白环境下以真实遮挡证明高度消费，不能再靠旧自有Lambert的颜色差。
	binary.LittleEndian.PutUint16(after[:2], 9216)
	s := h.renderer.Status()
	for _, m := range h.initial.Models {
		if m.Key == o.Asset {
			o.ModelSourceKey = m.SourceKey
			break
		}
	}
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Terrain: []v3.TerrainPointChange{{Index: 40, Before: before, After: after}}}); err != nil {
		t.Fatal(err)
	}
	height := h.capture(t, "局部高度")
	if bytes.Equal(height.RGBA, visible.RGBA) || h.renderer.Status().Stats.ChangedChunks != 4 {
		t.Fatal("高度变化未进入实际图像或错误扩大dirty")
	}
	o2 := o
	o2.World[0] = 1
	o2.ID = v3.ObjectID{Slot: 2, Generation: 1}
	o2.World[12] = 256
	h.upsert(t, o2)
	added := h.capture(t, "暖追加")
	if redPixels(added.RGBA) <= redPixels(height.RGBA) {
		t.Fatal("暖对象追加没有产生新的实际主网格")
	}
	s = h.renderer.Status()
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Remove: []v3.ObjectID{o2.ID}}); err != nil {
		t.Fatal(err)
	}
	removed := h.capture(t, "移除")
	if redPixels(removed.RGBA) >= redPixels(added.RGBA) {
		t.Fatal("对象移除未进入实际图像")
	}
	h.upsert(t, o2)
	redo := h.capture(t, "恢复")
	if !bytes.Equal(added.RGBA, redo.RGBA) {
		t.Fatal("静态暖资产恢复未恢复同一图像")
	}
	if s := h.renderer.Status().Stats; s.GeometryCreated != stats.GeometryCreated+4 || s.TextureAssets != stats.TextureAssets {
		t.Fatal("暖追加/撤销/恢复发生无关geometry/texture登记", s)
	}
	assertDelayedOldPacket(t, h, redo)
}

// 真实冻结旧包后先发布新点/新target并执行退休监督，再录制旧包，核旧lease与旧图仍可用。
func assertDelayedOldPacket(t *testing.T, h *gpuHarness, previous v3.CaptureResult) {
	t.Helper()
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: "延迟旧包", Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	frame := engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)}
	h.prepare(t)
	packets, err := h.renderer.CaptureSceneFrame(frame)
	if err != nil || len(packets) != 1 {
		t.Fatal(err)
	}
	old := packets[0]
	defer old.Lease.Release()
	before := h.initial.Terrain.Points[0]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 9216)
	if err = h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Terrain: []v3.TerrainPointChange{{Index: 0, Before: before, After: after}}}); err != nil {
		t.Fatal(err)
	}
	v := h.view
	v.Revision++
	v.Clear = [4]float32{.2, .2, .2, 1}
	v.View[12] += 50
	if err = h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	e := h.initial.Environment
	e.Revision = s.EnvironmentRevision + 1
	e.Terrain.Ambient = [3]float32{.3, .4, .5}
	if err = h.renderer.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	// 此次新capture执行旧块/target退休；只取消新包，不重复任何作者操作。
	h.prepare(t)
	fresh, err := h.renderer.CaptureSceneFrame(frame)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range fresh {
		p.Lease.Release()
		h.renderer.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Status: rendering.SceneCompletionCancelled})
	}
	source := &oldPacketSource{renderer: h.renderer, packet: old}
	h.host.SetSceneFrameSource(source)
	h.host.Render()
	if err = h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	c, ok := h.renderer.CaptureResult("延迟旧包")
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil {
		t.Fatal("旧未提交包在退休后不能真实完成", c.State, c.Error)
	}
	if c.Receipt.Identity.Revision != s.AppliedRevision || c.Receipt.Identity.CameraRevision != s.View.Revision || c.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || !bytes.Equal(c.RGBA, previous.RGBA) {
		t.Fatal("旧冻结包正文/图像被新场景或新视角覆写", c.Receipt)
	}
	if h.renderer.Status().AppliedRevision == c.Receipt.Identity.Revision {
		t.Fatal("旧帧被冒用为新应用版本")
	}
	h.renderer.ReleaseCapture("延迟旧包")
	h.view = v
	h.host.SetSceneFrameSource(h.renderer)
	_ = h.capture(t, fmt.Sprintf("新target-%d", v.Revision))
}

type oldPacketSource struct {
	renderer *v3.Renderer
	packet   rendering.SceneFramePacket
	used     bool
}

func (s *oldPacketSource) CaptureSceneFrame(engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	if s.used {
		return nil, nil
	}
	s.used = true
	return []rendering.SceneFramePacket{s.packet}, nil
}
func (s *oldPacketSource) SceneFramePresented(f engine.RenderFrame, ok bool) {
	s.renderer.SceneFramePresented(f, ok)
}
