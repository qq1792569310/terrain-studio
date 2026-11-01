//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
)

type r11PixelProof struct {
	Schema                                                        int
	ExpectedSHA256, CatalogSHA256, CaseSHA256, NativeSourceSHA256 string
	VisibilitySHA256, OriginalPixelSHA256                         string
	Cases                                                         []struct {
		ID            string
		Width, Height int
		Controls      []struct {
			X, Y                   int
			RGBA, Tolerance        [4]byte
			Primitive, InputSHA256 string
			EdgeDistance           float64
		}
	}
}

func r11ReadPixels(t *testing.T) r11PixelProof {
	t.Helper()
	dir, want := os.Getenv("TERRAIN_V3_R11_PIXEL_DIR"), os.Getenv("TERRAIN_V3_R11_PIXEL_SHA256")
	visibilitySHA := os.Getenv("TERRAIN_V3_R11_VISIBILITY_SHA256")
	if dir == "" || !filepath.IsAbs(dir) || len(want) != 64 || len(visibilitySHA) != 64 {
		t.Fatal("第一次产品GPU前必须独立生成并经根冻结pixel oracle")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "gpu-pixel-oracle-r1.json"))
	if e != nil || len(raw) > 32<<20 || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
		t.Fatal("事前像素原件身份不同", e)
	}
	var v r11PixelProof
	if e = json.Unmarshal(raw, &v); e != nil || v.Schema != 2 || v.ExpectedSHA256 != "d7d44dfc85f0dd6eae94bbdab91bfcf1eb1571244f4a7eb5a91f7581e7de304d" || v.CatalogSHA256 != "714e91f37eef452651e37b9b07cf68d53315c9d35d2455fc92c52440c2ced7bf" || v.CaseSHA256 != "0715bba89d976db556bbd4d62b7ef62618119196ade4b792a4220102adf1de82" || v.NativeSourceSHA256 != os.Getenv("TERRAIN_V3_R11_NATIVE_SHA256") || v.VisibilitySHA256 != visibilitySHA || v.OriginalPixelSHA256 != "4cbcf44e41a3ba179be571ae5e044ecccc8d6141649b2351304cc005e93e8a4a" || len(v.Cases) != 20 {
		t.Fatal("像素/原模型/独立输入不是同一事前冻结体", e)
	}
	proofRaw, e := os.ReadFile(filepath.Join(dir, "visibility-proof-r1.json"))
	if e != nil || len(proofRaw) > 32<<20 || fmt.Sprintf("%x", sha256.Sum256(proofRaw)) != visibilitySHA {
		t.Fatal("独立可见性证明身份不同", e)
	}
	var proof struct {
		Schema, Controls, PreservedControls, ReplacedControls                              int
		ExpectedSHA256, CatalogSHA256, CaseSHA256, NativeSourceSHA256, OriginalPixelSHA256 string
		Cases                                                                              []struct {
			ID       string
			Controls []struct {
				X, Y, CloserCount int
				Primitive         string
				Visible           bool
			}
		}
	}
	if e = json.Unmarshal(proofRaw, &proof); e != nil || proof.Schema != 1 || proof.Controls != 52 || proof.PreservedControls != 50 || proof.ReplacedControls != 2 || len(proof.Cases) != 20 || proof.ExpectedSHA256 != v.ExpectedSHA256 || proof.CatalogSHA256 != v.CatalogSHA256 || proof.CaseSHA256 != v.CaseSHA256 || proof.NativeSourceSHA256 != v.NativeSourceSHA256 || proof.OriginalPixelSHA256 != v.OriginalPixelSHA256 {
		t.Fatal("全部52点可见性证明不齐或不同体", e)
	}
	controlCount := 0
	for i, c := range v.Cases {
		if c.ID != fmt.Sprintf("G%02d", i) || len(c.Controls) < 2 || proof.Cases[i].ID != c.ID || len(proof.Cases[i].Controls) != len(c.Controls) {
			t.Fatal("事前20case像素不齐")
		}
		for j, p := range c.Controls {
			check := proof.Cases[i].Controls[j]
			if !check.Visible || check.CloserCount != 0 || check.X != p.X || check.Y != p.Y || check.Primitive != p.Primitive {
				t.Fatal("该像素没有同体最近可见primitive证", c.ID, p.Primitive)
			}
			controlCount++
			if p.EdgeDistance < 2 || p.Primitive == "" || len(p.InputSHA256) != 64 || p.Tolerance != ([4]byte{2, 2, 2, 0}) {
				t.Fatal("像素无独立primitive/安全边界/严格alpha")
			}
		}
	}
	if controlCount != 52 {
		t.Fatal("独立像素数必须52", controlCount)
	}
	return v
}

type r11GPUSide struct {
	h               *gpuHarness
	observer        *r9GPUObserver
	watch           func(rendering.SceneFramePacket, string) []rendering.SceneResourceRef
	proof           *r11PixelProof
	copies          int
	pixelMismatches int
}

func (s *r11GPUSide) prepare(t *testing.T) {
	t.Helper()
	st := s.h.renderer.Status()
	s.h.sample = max(s.h.sample, st.ReadySampleSerial) + 1
	input := v3.ModelFrameInput{DocID: st.DocID, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: s.h.sample, Times: gpuClassicTimes{s.h.initial.Models, s.h.frameMS}}
	if w := s.h.initial.Water; w != nil {
		phase := w.Phase
		phase.Types = append([]v3.WaterPhaseState(nil), phase.Types...)
		input.Water = &phase
	}
	if e := s.h.renderer.PrepareModelFrame(input); e != nil {
		t.Fatal("实际调度覆盖后才能准备新样本", e)
	}
}

func (s *r11GPUSide) capture(t *testing.T, index int, stage string) v3.CaptureResult {
	t.Helper()
	c := s.proof.Cases[index]
	st := s.h.renderer.Status()
	if st.TerrainScope.ScopePending {
		t.Fatal("不允许用旧scope请求本阶段图")
	}
	id := fmt.Sprintf("R11-%s-%d-%d", c.ID, st.Scene, st.TerrainScope.Order)
	if e := s.h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: st.DocID, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	s.prepare(t)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	got, ok := s.h.renderer.CaptureResult(id)
	if !ok || got.State != v3.CaptureCompleted || got.Receipt == nil {
		t.Fatal("本case没有自身真实完成/呈现/图像复制", id, got.Error)
	}
	s.observer.verify(t, got)
	r := got.Receipt
	scope := s.h.renderer.Status().TerrainScope
	if r.Identity.DocID != st.DocID || r.Identity.Revision != st.AppliedRevision || r.Identity.Order != scope.Order || r.Identity.AuthorKey != scope.AuthorKey || r.Identity.PaletteKey != scope.PaletteKey || r.Identity.MaterialUniverseKey != scope.MaterialUniverseKey || r.Identity.ScheduleKey != scope.ScheduleKey || r.Identity.DerivedKey != scope.DerivedKey || r.Identity.ScopeKey != scope.AcceptedScopeKey || r.Identity.ScopeKey != scope.DesiredScopeKey || r.Identity.CoverageKey != scope.CoverageKey || r.Identity.RequiredAuthorOrder != scope.RequiredAuthorOrder || r.Identity.VisibleExecutedThroughOrder != scope.VisibleExecutedThroughOrder || r.Identity.VisibleExecutedThroughOrder < r.Identity.RequiredAuthorOrder || r.Identity.SampleSerial == 0 || r.CliffSampleHash == (v3.AssetKey{}) || r.WaterSampleHash == (v3.AssetKey{}) || r.BlightSampleHash == (v3.AssetKey{}) {
		t.Fatal("实际frame不等同体作者/维护/资源/覆盖身份", r.Identity, scope)
	}
	packet := s.observer.packets[r3GPUIdentity(r.Identity)]
	s.watch(packet, stage)
	if int(got.Width) != c.Width || int(got.Height) != c.Height || len(got.RGBA) != c.Width*c.Height*4 {
		t.Fatal("实际复制尺寸不是事前case")
	}
	for _, p := range c.Controls {
		if p.X < 0 || p.Y < 0 || p.X >= c.Width || p.Y >= c.Height {
			t.Fatal("事前像素越界")
		}
		at := (p.Y*c.Width + p.X) * 4
		mismatch := false
		for a, want := range p.RGBA {
			d := int(got.RGBA[at+a]) - int(want)
			if d < -int(p.Tolerance[a]) || d > int(p.Tolerance[a]) {
				mismatch = true
			}
		}
		if mismatch {
			s.pixelMismatches++
			t.Errorf("事前安全primitive像素不同 %s %s (%d,%d) got=%v want=%v tolerance=%v", c.ID, p.Primitive, p.X, p.Y, got.RGBA[at:at+4], p.RGBA, p.Tolerance)
		}
	}
	s.h.renderer.ReleaseCapture(id)
	s.copies++
	t.Logf("R11 copy %s scene=%d author=%d order=%d required=%d visible=%d sample=%d flight=%d/%d submission=%d", c.ID, r.Identity.Scene, r.Identity.Revision, r.Identity.Order, r.Identity.RequiredAuthorOrder, r.Identity.VisibleExecutedThroughOrder, r.Identity.SampleSerial, r.FlightSlot, r.FlightCount, r.Submission)
	return got
}

func (s *r11GPUSide) freezeNoCapture(t *testing.T, name string) rendering.SceneFramePacket {
	t.Helper()
	s.prepare(t)
	packets, e := s.observer.CaptureSceneFrame(engine.RenderFrame{Width: int32(s.h.view.Width), Height: int32(s.h.view.Height)})
	if e != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 0 {
		t.Fatal("无图必须只冻结自己一个packet", name, e)
	}
	s.watch(packets[0], "")
	return packets[0]
}

func (s *r11GPUSide) submitFrozen(t *testing.T, p rendering.SceneFramePacket) {
	t.Helper()
	s.h.host.SetSceneFrameSource(&oldPacketSource{renderer: s.h.renderer, packet: p})
	s.h.host.Render()
	if e := s.h.host.SceneFrameError(); e != nil {
		t.Fatal(e)
	}
}

func r11GPUCompleteNoCopy(t *testing.T, o *r9GPUObserver, p rendering.SceneFramePacket) {
	t.Helper()
	entry := o.frames[p.Identity]
	if entry == nil || !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted || entry.result.Err != nil || entry.result.Submission == 0 || entry.result.Flight.Count < 3 || entry.result.Flight.Submission != entry.result.Submission || len(p.ImageReadbacks) != 0 {
		t.Fatal("无图必须自身实际fence完成", p.Identity)
	}
	seen := map[uint64]bool{}
	for _, r := range entry.result.Results {
		if want, ok := entry.expected[r.Tag]; ok {
			if seen[r.Tag] || r.Source != entry.ranges[r.Tag] || !bytes.Equal(r.Bytes, want) {
				t.Fatal("无图真实fence上传读回不等冻结页", r.Tag)
			}
			seen[r.Tag] = true
		}
	}
	if len(seen) != len(entry.expected) {
		t.Fatal("无图实际上传观测缺失")
	}
	t.Logf("R11 no-copy identity=%+v flight=%+v", p.Identity, entry.result.Flight)
}

func r11GPUApply(t *testing.T, r *v3.Renderer, c editdoc.ChangeSet) v3.ChangeSet {
	t.Helper()
	delta := v3.R11TestBridge(t, c)
	if e := r.Apply(delta); e != nil {
		t.Fatal(e)
	}
	return delta
}

func r11GPUView(t *testing.T, h *gpuHarness, revision uint64, width, height int, local bool) {
	t.Helper()
	if h.host.Window.Width() != width || h.host.Window.Height() != height {
		r6GPUResize(t, h, width, height)
		if e := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); e != nil {
			t.Fatal(e)
		}
	}
	h.view = v3.R11TestView(t, revision, uint32(width), uint32(height), local)
	if e := h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
}

func r11GPUSwitch(t *testing.T, s *r11GPUSide, input v3.InitialScene, scene uint64) {
	t.Helper()
	h := s.h
	h.host.SetSceneFrameSource(nil)
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	if e := h.renderer.Close(); e != nil {
		t.Fatal(e)
	}
	r, e := v3.New(h.device, scene)
	if e != nil {
		t.Fatal(e)
	}
	h.renderer = r
	h.initial = input
	h.sample = 0
	if input.ModelRecovery != nil {
		h.sample = input.ModelRecovery.Info().LastSampleSerial
	}
	s.observer = r9GPUNewObserver(r)
	s.watch = v3.R11TestWatchGeometry(t, r)
	if e = r.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = r.Open(input); e != nil {
		t.Fatal(e)
	}
}

func TestR11TerrainRampActualVulkanGeometryPaletteScheduleAndLifetime(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("R11唯一实际Vulkan主必须显式启用，不能skip")
	}
	proof := r11ReadPixels(t)
	doc, input, _ := v3.R11TestFixture(t, 1, nil)
	h := startGPUScene(t, input)
	r11GPUView(t, h, 2, 1280, 780, false)
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 1280, 780)
	if e := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); e != nil {
		t.Fatal(e)
	}
	if len(h.device.LogicalDevice.SwapChain.Images) < 3 {
		t.Fatal("真实三flight交换链未建立")
	}
	s := &r11GPUSide{h: h, observer: r9GPUNewObserver(h.renderer), watch: v3.R11TestWatchGeometry(t, h.renderer), proof: &proof}
	var observers []*r9GPUObserver
	t.Cleanup(func() { h.host.SetSceneFrameSource(nil); _ = h.renderer.Close() })
	// 首维护前零packet，不额外注册observer；首张必须是实际首维护完成。
	if p, e := h.renderer.CaptureSceneFrame(engine.RenderFrame{Width: 1280, Height: 780}); e != nil || len(p) != 0 {
		t.Fatal("Open空scene被当完成帧", e)
	}
	v3.R11TestMaintain(t, doc, h.renderer)
	s.capture(t, 0, "coldBefore")
	for i := 0; i < 8; i++ {
		observers = append(observers, s.observer)
		_, after := v3.R11TestAuthorCase(t, i)
		d, in, _ := v3.R11TestDirectionalFixture(t, i)
		r11GPUSwitch(t, s, in, uint64(1200+i))
		v3.R11TestMaintain(t, d, h.renderer)
		change := v3.R11TestRampAt(t, d, fmt.Sprintf("方向%d", i), editdoc.RampKeep, false, false, v3.R11TestAuthorWorld(t, i))
		r11GPUApply(t, h.renderer, change)
		if !bytes.Equal(v3.R11TestRaw(t, d), after) {
			t.Fatal("真实方向作者不等独立全289点", i)
		}
		v3.R11TestMaintain(t, d, h.renderer)
		s.capture(t, i+1, "")
	}
	observers = append(observers, s.observer)
	doc, input, _ = v3.R11TestFixture(t, 1, nil)
	r11GPUSwitch(t, s, input, 1309)
	v3.R11TestMaintain(t, doc, h.renderer)
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "造后清", editdoc.RampKeep, false, false))
	v3.R11TestMaintain(t, doc, h.renderer)
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "真实清ramp", editdoc.RampKeep, false, true))
	v3.R11TestMaintain(t, doc, h.renderer)
	s.capture(t, 9, "")
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "湿域special完整尾", editdoc.RampKeep, false, false))
	v3.R11TestMaintain(t, doc, h.renderer)
	s.capture(t, 10, "hotAfterSeam")
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "清后native0", editdoc.RampKeep, false, true))
	v3.R11TestMaintain(t, doc, h.renderer)
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "原独立0负1", editdoc.RampKeep, true, false))
	v3.R11TestMaintain(t, doc, h.renderer)
	s.capture(t, 11, "hotAfterSeam")
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "清后ground", editdoc.RampKeep, false, true))
	v3.R11TestMaintain(t, doc, h.renderer)
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "新ID真实授信", editdoc.RampGround, false, false))
	v3.R11TestMaintain(t, doc, h.renderer)
	s.capture(t, 12, "hotAfterSeam")
	observers = append(observers, s.observer)
	doc, input, _ = v3.R11TestFixture(t, 15, v3.R11TestPurePaletteBody(t))
	r11GPUSwitch(t, s, input, 1313)
	v3.R11TestMaintain(t, doc, h.renderer)
	n00 := s.freezeNoCapture(t, "N00纯表前真实旧flight")
	oldPush := append([]byte(nil), n00.Passes[0].Push...)
	s.submitFrozen(t, n00)
	c13 := v3.R11TestRamp(t, doc, "纯palette第16项", editdoc.RampGround, false, false)
	if len(c13.Points) != 0 || !c13.Terrain.Info().AuthorChanged {
		t.Fatal("纯palette输入必须无净点且新作者版本")
	}
	r11GPUApply(t, h.renderer, c13)
	v3.R11TestMaintain(t, doc, h.renderer)
	if !bytes.Equal(oldPush, n00.Passes[0].Push) {
		t.Fatal("未完成旧flight固定push被纯表维护改写")
	}
	s.capture(t, 13, "")
	r11GPUCompleteNoCopy(t, s.observer, n00)
	r11GPUView(t, h, h.view.Revision+1, 1280, 780, true)
	v3.R11TestMaintain(t, doc, h.renderer)
	n01 := s.freezeNoCapture(t, "N01实际候选失败前缀")
	s.submitFrozen(t, n01)
	r11GPUApply(t, h.renderer, v3.R11TestRamp(t, doc, "离屏清旧ramp", editdoc.RampKeep, false, true))
	height, e := doc.Apply(r9GPUMeta(doc, "可见局部高度dirty"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 4}}})
	if e != nil {
		t.Fatal(e)
	}
	r11GPUApply(t, h.renderer, height)
	m14 := v3.R11TestBridge(t, v3.R11TestPlanMaintenance(t, doc, h.renderer, nil))
	beforeFailure := h.renderer.Status().TerrainScope
	arm := v3.R11TestFailGeometry(h.renderer)
	arm(true)
	if e = h.renderer.Apply(m14); e == nil {
		t.Fatal("真实候选失败门未触发")
	}
	if h.renderer.Status().TerrainScope != beforeFailure {
		t.Fatal("失败撕裂旧执行前缀")
	}
	arm(false)
	if e = h.renderer.Apply(m14); e != nil {
		t.Fatal("同已提交候选完整重试失败", e)
	}
	s.capture(t, 14, "")
	r11GPUCompleteNoCopy(t, s.observer, n01)
	r11GPUView(t, h, h.view.Revision+1, 1280, 780, false)
	height, e = doc.Apply(r9GPUMeta(doc, "远F真正dirty后重建"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 4}}})
	if e != nil {
		t.Fatal(e)
	}
	r11GPUApply(t, h.renderer, height)
	// 此完整前缀已接纳作者height，执行缓存仍合法为旧体；三CP同封这一pending边界。
	boundary := doc.State()
	boundRuntime, e := doc.TerrainRuntime(boundary.DocID, boundary.Revision)
	if e != nil {
		t.Fatal(e)
	}
	accepted := h.renderer.TerrainState()
	if h.renderer.Status().AppliedRevision != boundary.Revision || accepted.Info().Key != boundRuntime.Surface.Info().Key || accepted.AuthorKey() != boundRuntime.Surface.AuthorKey() || accepted.PaletteKey() != boundRuntime.Surface.PaletteKey() || accepted.ScheduleInfo().Order != height.Terrain.Info().AfterOrder {
		t.Fatal("远height作者与Renderer已接纳根不在同一前缀")
	}
	cpCell, e := accepted.GroundCell(200)
	if e != nil || len(cpCell.Layers) == 0 || !cpCell.Layers[0].UsesStock0 || cpCell.Layers[0].PackedMaterialByte != 0xff || accepted.ScheduleInfo().VisibleExecutedThroughOrder >= height.Terrain.Info().AfterOrder {
		t.Fatal("三CP前应保旧FF/stock执行缓存及真实pending height", cpCell, e)
	}
	shadow, model, cp := r10GPUCP(t, h.renderer, h.renderer.Status().TerrainScope.Order)
	cpBefore, modelBefore, shadowBefore := cp.Info(), model.Info(), shadow.Integrity
	if cpBefore.StateKey != v3.AssetKey(accepted.Info().Key) || cpBefore.Revision != boundary.Revision || modelBefore.Revision != boundary.Revision || shadow.Revision != boundary.Revision {
		t.Fatal("三CP没有冻结height后的完整已接纳作者/执行前缀")
	}
	var tail []v3.ChangeSet
	material := v3.R11TestRebuildRemoteMaterial(t, doc, "GPU远F真实材质重造")
	tail = append(tail, r11GPUApply(t, h.renderer, material))
	m15 := v3.R11TestMaintain(t, doc, h.renderer)
	tail = append(tail, m15)
	remoteRef := v3.R11TestRemoteMaterialRef(t, h.renderer, m15)
	g15Author := v3.R11TestRaw(t, doc)
	if binary.LittleEndian.Uint16(g15Author[230*7:])&0x3fff != 8196 || g15Author[212*7+4]&15 != 15 || g15Author[212*7+5]&31 != 0 || g15Author[230*7+5]&31 != 7 {
		t.Fatal("G15必须保230远height并由212真实7到0材质事件触发重造")
	}
	g15 := s.capture(t, 15, "")
	remoteDraw := false
	for _, pass := range s.observer.packets[r3GPUIdentity(g15.Receipt.Identity)].Passes {
		for _, run := range pass.Runs {
			// R86起地表网格拼进共享页，capture后run是页Ref；还原为登记虚Ref再比。
			remoteDraw = remoteDraw || v3.R86TestLogicalRun(t, h.renderer, run).Geometry == remoteRef
		}
	}
	if !remoteDraw {
		t.Fatal("G15实际draw未使用entry15真实CreateGeometry返回Ref")
	}
	request, e := h.renderer.FreezeTerrainSchedule()
	if e != nil {
		t.Fatal(e)
	}
	oldScopePlan := v3.R11TestPlanMaintenance(t, doc, h.renderer, &request)
	n02 := s.freezeNoCapture(t, "N02已提交旧scope迟到")
	n02Receipt := v3.R10TestFrozenReceipt(t, h.renderer, n02.Identity)
	r11GPUView(t, h, h.view.Revision+1, 1024, 768, false)
	tail = append(tail, r11GPUApply(t, h.renderer, oldScopePlan))
	serial := h.renderer.Status().ReadySampleSerial
	if e = h.renderer.PrepareModelFrame(v3.ModelFrameInput{}); !errors.Is(e, v3.ErrTerrainScopePending) || h.renderer.Status().ReadySampleSerial != serial {
		t.Fatal("旧scope合法前缀不能满足新scope帧", e)
	}
	tail = append(tail, v3.R11TestMaintain(t, doc, h.renderer))
	last := s.capture(t, 16, "")
	latest := *h.renderer.Status().LastPresented
	s.submitFrozen(t, n02)
	r10GPUWait(t, h)
	r11GPUCompleteNoCopy(t, s.observer, n02)
	if entry := s.observer.frames[n02.Identity]; entry.result.Identity != r3GPUIdentity(n02Receipt.Identity) {
		t.Fatal("旧scope冻结身份被新帧更名")
	}
	if *h.renderer.Status().LastPresented != latest {
		t.Fatal("迟到旧scope倒退完成头")
	}
	if len(tail) != 4 {
		t.Fatal("GPU恢复必须完整有序四尾")
	}
	fresh := v3.R11TestFresh(t, doc, input, shadow, model, cp, tail)
	observers = append(observers, s.observer)
	r11GPUSwitch(t, s, fresh, 1417)
	v3.R11TestMaintain(t, doc, h.renderer)
	restored := s.capture(t, 17, "")
	if !bytes.Equal(last.RGBA, restored.RGBA) || cp.Info() != cpBefore || model.Info() != modelBefore || shadow.Integrity != shadowBefore {
		t.Fatal("warm执行恢复图像或原三CP被改变")
	}
	n03 := s.freezeNoCapture(t, "N03恢复新owner无图")
	s.submitFrozen(t, n03)
	r10GPUWait(t, h)
	r11GPUCompleteNoCopy(t, s.observer, n03)
	u, e := doc.Undo(r9GPUMeta(doc, "GPU先撤真实材质variation"))
	if e != nil {
		t.Fatal(e)
	}
	r11GPUApply(t, h.renderer, u)
	u, e = doc.Undo(r9GPUMeta(doc, "GPU再撤远height保palette"))
	if e != nil {
		t.Fatal(e)
	}
	r11GPUApply(t, h.renderer, u)
	v3.R11TestMaintain(t, doc, h.renderer)
	g18Author := v3.R11TestRaw(t, doc)
	g18Expected := append([]byte(nil), g15Author...)
	binary.LittleEndian.PutUint16(g18Expected[230*7:], 8192)
	g18Expected[212*7+5] = g18Expected[212*7+5]&0xe0 | 7
	if !bytes.Equal(g18Author, g18Expected) {
		t.Fatal("G18没有依序只撤材质variation和远height")
	}
	s.capture(t, 18, "")
	paletteBefore, e := doc.ReadTerrainPalette(doc.State().Revision)
	if e != nil || len(paletteBefore.GroundIDs) != 16 {
		t.Fatal("Undo删完整表", e)
	}
	u, e = doc.Redo(r9GPUMeta(doc, "GPU先重做远height"))
	if e != nil {
		t.Fatal(e)
	}
	r11GPUApply(t, h.renderer, u)
	u, e = doc.Redo(r9GPUMeta(doc, "GPU再重做真实材质variation"))
	if e != nil {
		t.Fatal(e)
	}
	r11GPUApply(t, h.renderer, u)
	v3.R11TestMaintain(t, doc, h.renderer)
	if !bytes.Equal(v3.R11TestRaw(t, doc), g15Author) {
		t.Fatal("G19没有依序恢复原远height和真实材质variation")
	}
	redo := s.capture(t, 19, "")
	if !bytes.Equal(restored.RGBA, redo.RGBA) {
		t.Fatal("Redo未回原已知暖图")
	}
	observers = append(observers, s.observer)
	copies, without, total := 0, 0, 0
	flights := map[uint32]bool{}
	for _, o := range observers {
		for id, entry := range o.frames {
			if !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted || entry.result.Err != nil {
				t.Fatal("observer缺实际完成", id)
			}
			p := o.packets[id]
			total++
			if len(p.ImageReadbacks) == 1 {
				copies++
				flights[entry.result.Flight.Slot] = true
			} else if len(p.ImageReadbacks) == 0 {
				without++
			} else {
				t.Fatal("observer复制预算不同")
			}
		}
	}
	if copies != 20 || without != 4 || total != 24 || len(flights) < 3 || s.copies != 20 {
		t.Fatal("唯一GPU必须20copy+4nocapture=24且覆盖三flight", copies, without, total, flights, s.copies)
	}
	if reflect.DeepEqual(modelBefore, v3.ModelRecoveryInfo{}) {
		t.Fatal("GPU恢复未保存真实模型边界")
	}
	t.Logf("R11唯一GPU实际完成 copy=%d nocapture=%d observer=%d 独立像素不符=%d；像素Errorf保持整主失败；静态VB未冒公开读回", copies, without, total, s.pixelMismatches)
}
