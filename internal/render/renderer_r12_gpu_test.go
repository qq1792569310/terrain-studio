//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
)

type r12Oracle struct {
	Schema                                           int
	NativeReferenceSHA256, BeforeSHA256, AfterSHA256 string
	BeforeHex, AfterHex                              string
	Width, Height                                    int
	Controls                                         []struct {
		X, Y                     int
		Before, After, Tolerance [4]byte
		Primitive                string
		EdgeDistance             float64
		CloserCount              int
	}
}

func r12ReadOracle(t *testing.T) r12Oracle {
	t.Helper()
	dir, want := os.Getenv("TERRAIN_V3_R12_FIXTURE_DIR"), os.Getenv("TERRAIN_V3_R12_ORACLE_SHA256")
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(dir) || len(want) != 64 {
		t.Fatal("R12首次GPU前必须根冻结独立oracle")
	}
	root, e := filepath.EvalSymlinks(filepath.Join(filepath.Dir(file), "..", "..", "bin", "0.13.0"))
	if e != nil {
		t.Fatal(e)
	}
	path, e := filepath.EvalSymlinks(filepath.Join(dir, "r12-oracle-r0.json"))
	if e != nil {
		t.Fatal(e)
	}
	rel, e := filepath.Rel(root, path)
	if e != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R12 oracle不在本项目新bin")
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 1<<20 {
		t.Fatal("R12 oracle类型或长度无效", e)
	}
	raw, e := os.ReadFile(path)
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
		t.Fatal("R12独立oracle不是根冻结字节", e)
	}
	var o r12Oracle
	if e = json.Unmarshal(raw, &o); e != nil {
		t.Fatal(e)
	}
	b, e1 := hex.DecodeString(o.BeforeHex)
	a, e2 := hex.DecodeString(o.AfterHex)
	if e1 != nil || e2 != nil || o.Schema != 1 || o.Width != 256 || o.Height != 256 || o.NativeReferenceSHA256 != "9fe6b2b8f954d62ca7df7ef9f727e1e6c4f7c2689d7ca6c8385d89bf50eb5053" || !bytes.Equal(b, v3.R12TestExpectedBody(false)) || !bytes.Equal(a, v3.R12TestExpectedBody(true)) || fmt.Sprintf("%x", sha256.Sum256(b)) != o.BeforeSHA256 || fmt.Sprintf("%x", sha256.Sum256(a)) != o.AfterSHA256 || len(o.Controls) < 4 {
		t.Fatal("R12原指令参考／完整7B／像素输入不同体")
	}
	for _, p := range o.Controls {
		if p.X < 0 || p.Y < 0 || p.X >= 256 || p.Y >= 256 || p.Primitive == "" || p.EdgeDistance < 2 || p.CloserCount != 0 || p.Tolerance != ([4]byte{2, 2, 2, 0}) {
			t.Fatal("R12独立像素没有安全primitive和严格alpha")
		}
	}
	return o
}

type r12GPUSide struct {
	h        *gpuHarness
	observer *r9GPUObserver
	watch    func(rendering.SceneFramePacket, bool)
	oracle   r12Oracle
	copies   int
}

func (s *r12GPUSide) prepare(t *testing.T) {
	t.Helper()
	st := s.h.renderer.Status()
	s.h.sample = max(s.h.sample, st.ReadySampleSerial) + 1
	if e := s.h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: st.DocID, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: s.h.sample, Times: gpuClassicTimes{s.h.initial.Models, s.h.frameMS}}); e != nil {
		t.Fatal(e)
	}
}

func (s *r12GPUSide) capture(t *testing.T, name string, after bool) v3.CaptureResult {
	t.Helper()
	st := s.h.renderer.Status()
	if !s.h.renderer.TerrainScopeReady() {
		t.Fatal("R12新作者没有真实维护覆盖")
	}
	id := fmt.Sprintf("R12-%s-%d-%d", name, st.Scene, st.AppliedRevision)
	if e := s.h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: st.DocID, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	s.prepare(t)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	c, ok := s.h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil {
		t.Fatal("R12实际图像复制没有完成", id, c.Error)
	}
	s.observer.verify(t, c)
	receipt := c.Receipt
	scope := s.h.renderer.Status().TerrainScope
	if receipt.Identity.DocID != st.DocID || receipt.Identity.Revision != st.AppliedRevision || receipt.Identity.Scene != st.Scene || receipt.Identity.AuthorKey != scope.AuthorKey || receipt.Identity.PaletteKey != scope.PaletteKey || receipt.Identity.ScheduleKey != scope.ScheduleKey || receipt.Identity.DerivedKey != scope.DerivedKey || receipt.Identity.ScopeKey != scope.DesiredScopeKey || receipt.Identity.CoverageKey != scope.CoverageKey || receipt.Identity.VisibleExecutedThroughOrder < receipt.Identity.RequiredAuthorOrder || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() || receipt.FlightCount < 3 || receipt.Submission == 0 {
		t.Fatal("R12 completion/present缺同体身份或真实flight", receipt)
	}
	if c.Width != 256 || c.Height != 256 || len(c.RGBA) != 256*256*4 {
		t.Fatal("R12实际图像复制尺寸不同")
	}
	s.watch(s.observer.packets[r3GPUIdentity(receipt.Identity)], after)
	for _, p := range s.oracle.Controls {
		want := p.Before
		if after {
			want = p.After
		}
		at := (p.Y*256 + p.X) * 4
		for a, v := range want {
			d := int(c.RGBA[at+a]) - int(v)
			if d < -int(p.Tolerance[a]) || d > int(p.Tolerance[a]) {
				t.Errorf("R12 %s独立像素%s (%d,%d)通道%d got%d want%d ±%d", name, p.Primitive, p.X, p.Y, a, c.RGBA[at+a], v, p.Tolerance[a])
			}
		}
	}
	s.h.renderer.ReleaseCapture(id)
	s.copies++
	t.Logf("R12 copy %s scene=%d revision=%d order=%d submission=%d flight=%d/%d", name, receipt.Identity.Scene, receipt.Identity.Revision, receipt.Identity.Order, receipt.Submission, receipt.FlightSlot, receipt.FlightCount)
	return c
}

func r12GPUApply(t *testing.T, h *gpuHarness, c editdoc.ChangeSet) v3.ChangeSet {
	t.Helper()
	delta := v3.R11TestBridge(t, c)
	if e := h.renderer.Apply(delta); e != nil {
		t.Fatal(e)
	}
	return delta
}

func TestR12NoiseActualVulkanAuthorDerivedRecoveryAndLifetime(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("R12唯一Vulkan主必须显式启用，不能skip")
	}
	oracle := r12ReadOracle(t)
	doc, input, _ := v3.R12TestFixture(t)
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 256, 256)
	h.view = v3.R12TestView(h.view.Revision + 1)
	if e := h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 256, 256)
	if e := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); e != nil {
		t.Fatal(e)
	}
	if len(h.device.LogicalDevice.SwapChain.Images) < 3 {
		t.Fatal("R12必须真实三flight")
	}
	side := &r12GPUSide{h: h, observer: r9GPUNewObserver(h.renderer), watch: v3.R12TestWatchGeometry(t, h.renderer), oracle: oracle}
	if p, e := h.renderer.CaptureSceneFrame(engine.RenderFrame{Width: 256, Height: 256}); e != nil || len(p) != 0 {
		t.Fatal("logical cold未维护却出帧", e)
	}
	v3.R11TestMaintain(t, doc, h.renderer)
	g00 := side.capture(t, "G00", false)
	side.prepare(t)
	packets, e := side.observer.CaptureSceneFrame(engine.RenderFrame{Width: 256, Height: 256})
	if e != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 0 {
		t.Fatal("N00必须唯一无图旧packet", e)
	}
	n00 := packets[0]
	oldPush := append([]byte(nil), n00.Passes[0].Push...)
	side.watch(n00, false)
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: n00})
	h.host.Render()
	if e = h.host.SceneFrameError(); e != nil {
		t.Fatal(e)
	}
	r12GPUApply(t, h, v3.R12TestNoise(t, doc, "GPU原Noise"))
	v3.R12TestPendingPacket(t, h.renderer)
	v3.R11TestMaintain(t, doc, h.renderer)
	g01 := side.capture(t, "G01", true)
	r11GPUCompleteNoCopy(t, side.observer, n00)
	if !bytes.Equal(oldPush, n00.Passes[0].Push) || bytes.Equal(g00.RGBA, g01.RGBA) {
		t.Fatal("旧包被改或Noise新几何没有产生真实图像变化")
	}
	sh, mo, cp := r10GPUCP(t, h.renderer, h.renderer.Status().TerrainScope.Order)
	var tail []v3.ChangeSet
	change, e := doc.Undo(r9GPUMeta(doc, "GPU撤销Noise"))
	if e != nil {
		t.Fatal(e)
	}
	tail = append(tail, r12GPUApply(t, h, change))
	tail = append(tail, v3.R11TestMaintain(t, doc, h.renderer))
	g02 := side.capture(t, "G02", false)
	if !bytes.Equal(v3.R11TestRaw(t, doc), v3.R12TestExpectedBody(false)) || !bytes.Equal(g00.RGBA, g02.RGBA) {
		t.Fatal("Undo独立基线／新图没有精确返回")
	}
	change, e = doc.Redo(r9GPUMeta(doc, "GPU重做Noise"))
	if e != nil {
		t.Fatal(e)
	}
	tail = append(tail, r12GPUApply(t, h, change))
	tail = append(tail, v3.R11TestMaintain(t, doc, h.renderer))
	g03 := side.capture(t, "G03", true)
	if len(tail) != 4 || !bytes.Equal(v3.R11TestRaw(t, doc), v3.R12TestExpectedBody(true)) || !bytes.Equal(g01.RGBA, g03.RGBA) {
		t.Fatal("Redo没有保独立Noise／完整四尾")
	}
	oldObserver := side.observer
	fresh := v3.R11TestFresh(t, doc, input, sh, mo, cp, tail)
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.SetSceneFrameSource(nil)
	if e = h.renderer.Close(); e != nil {
		t.Fatal(e)
	}
	h.renderer, e = v3.New(h.device, 1204)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { h.host.SetSceneFrameSource(nil); _ = h.renderer.Close() })
	side.observer = r9GPUNewObserver(h.renderer)
	side.watch = v3.R12TestWatchGeometry(t, h.renderer)
	if e = h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = h.renderer.Open(fresh); e != nil {
		t.Fatal(e)
	}
	h.initial = fresh
	v3.R11TestMaintain(t, doc, h.renderer)
	g04 := side.capture(t, "G04", true)
	if !bytes.Equal(g03.RGBA, g04.RGBA) || side.copies != 5 || len(oldObserver.frames)+len(side.observer.frames) != 6 {
		t.Fatal("恢复图／五copy加一nocapture实际矩阵不符", side.copies, len(oldObserver.frames), len(side.observer.frames))
	}
}
