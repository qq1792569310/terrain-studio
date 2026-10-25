//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
)

type r14GPUOracle struct {
	Schema, Width, Height                                                            int
	NativeReferenceSHA256, BeforeHex, BeforeSHA256                                   string
	TerrainFixture, TerrainFixtureSHA256, MapPath, MapSHA256, COracle, COracleSHA256 string
	CliffBefore, CliffAppend                                                         string
	WaterIndices                                                                     []uint32
	Phases                                                                           []string
	Controls                                                                         []struct {
		Name         string
		X, Y         int
		Expected     [][4]byte
		Tolerance    [4]byte
		EdgeDistance int
	}
}

func r14GPURead(t *testing.T) (r14GPUOracle, string) {
	t.Helper()
	var o r14GPUOracle
	dir, want := os.Getenv("TERRAIN_V3_R14_WATER_FIXTURE_DIR"), os.Getenv("TERRAIN_V3_R14_WATER_ORACLE_SHA256")
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(dir) || len(want) != 64 {
		t.Fatal("R14必须根事前冻结独立GPU目录/SHA")
	}
	project := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	root, err := filepath.EvalSymlinks(filepath.Join(project, "bin", "0.15.0"))
	if err != nil {
		t.Fatal(err)
	}
	path, err := filepath.EvalSymlinks(filepath.Join(dir, "r14-water-gpu-oracle-r0.json"))
	if err != nil {
		t.Fatal(err)
	}
	inside := func(p string) {
		rel, e := filepath.Rel(root, p)
		if e != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			t.Fatal("R14输入/PNG不在本项目bin/0.15.0", p)
		}
	}
	inside(path)
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) > 1<<20 || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
		t.Fatal("R14事前oracle身份不同", err)
	}
	if err = json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	if o.Schema != 1 || o.Width != 320 || o.Height != 256 || o.NativeReferenceSHA256 != "193f432ffa0631417a45eb928c8c45bf61f921c0627aa900002c5873981165cd" || o.CliffBefore != "CLdi" || o.CliffAppend != "CLgr" || len(o.Controls) != 3 || len(o.Phases) != 5 || len(o.WaterIndices) != 5 {
		t.Fatal("R14独立输入schema不符")
	}
	body, err := hex.DecodeString(o.BeforeHex)
	if err != nil || !bytes.Equal(body, bytes.Repeat([]byte{0, 32, 0, 32, 0, 7, 2}, 289)) || fmt.Sprintf("%x", sha256.Sum256(body)) != o.BeforeSHA256 {
		t.Fatal("R14冷7B独立字面身份不同", err)
	}
	for _, input := range []struct{ p, sha string }{{o.TerrainFixture, o.TerrainFixtureSHA256}, {o.MapPath, o.MapSHA256}, {o.COracle, o.COracleSHA256}} {
		inside(input.p)
		b, e := os.ReadFile(input.p)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != input.sha {
			t.Fatal("R14 C独立输入身份不同", input.p, e)
		}
	}
	for _, p := range o.Controls {
		if p.Name == "" || p.X < 4 || p.Y < 4 || p.X >= 316 || p.Y >= 252 || len(p.Expected) != 5 || p.Tolerance != ([4]byte{2, 2, 2, 1}) || p.EdgeDistance < 4 {
			t.Fatal("R14事前控点没有安全内部/完整五阶段")
		}
	}
	return o, project
}

type r14GPUSide struct {
	h        *gpuHarness
	observer *r9GPUObserver
	oracle   r14GPUOracle
	output   string
	copies   int
}

func (s *r14GPUSide) prepare(t *testing.T) {
	t.Helper()
	if err := s.h.renderer.PrepareModelFrame(v3.R14TestFrameInput(s.h.renderer)); err != nil {
		t.Fatal(err)
	}
}

func (s *r14GPUSide) capture(t *testing.T, ordinal int) v3.CaptureResult {
	t.Helper()
	name := s.oracle.Phases[ordinal]
	st := s.h.renderer.Status()
	id := "R14-" + name
	if err := s.h.renderer.RequestCapture(v3.CaptureRequest{DocID: st.DocID, ID: id, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	s.prepare(t)
	hash := v3.R14TestWaterHash(s.h.renderer)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	c, ok := s.h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil {
		t.Fatal("R14真实图像复制未完成", name, c.Error)
	}
	s.observer.verify(t, c)
	receipt := c.Receipt
	scope := s.h.renderer.Status().TerrainScope
	if receipt.Identity.Revision != st.AppliedRevision || receipt.Identity.Scene != st.Scene || receipt.Identity.AuthorKey != scope.AuthorKey || receipt.Identity.Order != scope.Order || receipt.Identity.ScheduleKey != scope.ScheduleKey || receipt.Identity.ScopeKey != scope.DesiredScopeKey || receipt.Identity.CoverageKey != scope.CoverageKey || receipt.Identity.VisibleExecutedThroughOrder < receipt.Identity.RequiredAuthorOrder || receipt.WaterSampleHash != hash || ordinal > 0 && hash == (v3.AssetKey{}) || receipt.Submission == 0 || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() || receipt.FlightCount == 0 || receipt.FlightSlot >= receipt.FlightCount {
		t.Fatal("R14完成包作者/水样本/物理配置身份不符", receipt)
	}
	packet := s.observer.packets[r3GPUIdentity(receipt.Identity)]
	v3.R14TestInspectPacket(t, s.h.renderer, packet, s.oracle.WaterIndices[ordinal])
	if c.Width != 320 || c.Height != 256 || len(c.RGBA) != 320*256*4 {
		t.Fatal("R14实际图像尺寸不符")
	}
	for _, point := range s.oracle.Controls {
		for channel, want := range point.Expected[ordinal] {
			got := c.RGBA[(point.Y*320+point.X)*4+channel]
			delta := int(got) - int(want)
			if delta < -int(point.Tolerance[channel]) || delta > int(point.Tolerance[channel]) {
				t.Errorf("R14 %s %s (%d,%d)/%d got%d want%d ±%d", name, point.Name, point.X, point.Y, channel, got, want, point.Tolerance[channel])
			}
		}
	}
	file, err := os.OpenFile(filepath.Join(s.output, name+".png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 256))
	copy(img.Pix, c.RGBA)
	err = png.Encode(file, img)
	closed := file.Close()
	if err != nil || closed != nil {
		t.Fatal(err, closed)
	}
	s.h.renderer.ReleaseCapture(id)
	s.copies++
	t.Logf("R14 copy %s scene=%d revision=%d order=%d water=%x submission=%d flight配置=%d/%d", name, receipt.Identity.Scene, receipt.Identity.Revision, receipt.Identity.Order, receipt.WaterSampleHash, receipt.Submission, receipt.FlightSlot, receipt.FlightCount)
	return c
}

func r14GPUApply(t *testing.T, h *gpuHarness, c editdoc.ChangeSet) v3.ChangeSet {
	t.Helper()
	delta := v3.R14TestBridge(t, c)
	if err := h.renderer.Apply(delta); err != nil {
		t.Fatal(err)
	}
	return delta
}

func TestR14WaterAuthorActualVulkanStagesActivationAndRecovery(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("R14唯一GPU主必须显式执行，不能skip")
	}
	o, project := r14GPURead(t)
	output := os.Getenv("TERRAIN_V3_R14_GPU_OUTPUT_DIRECTORY")
	rel, err := filepath.Rel(filepath.Join(project, "bin", "0.15.0"), output)
	if !filepath.IsAbs(output) || err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R14 PNG必须根事前创建新bin目录")
	}
	if info, e := os.Stat(output); e != nil || !info.IsDir() {
		t.Fatal("R14 PNG目录未事前创建", e)
	}
	doc, input, _ := v3.R14TestFixture(t)
	input.Environment.Terrain = v3.LightingState{Ambient: [3]float32{1, 1, 1}}
	input.Environment.Unit = input.Environment.Terrain
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 320, 256)
	h.view = v3.R14TestView(h.view.Revision + 1)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 320, 256)
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	side := &r14GPUSide{h: h, observer: r9GPUNewObserver(h.renderer), oracle: o, output: output}
	v3.R11TestMaintain(t, doc, h.renderer)
	g00 := side.capture(t, 0)
	sh, mo, cp := r10GPUCP(t, h.renderer, h.renderer.Status().TerrainScope.Order)
	side.prepare(t)
	packets, err := side.observer.CaptureSceneFrame(engine.RenderFrame{Width: 320, Height: 256})
	if err != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 0 {
		t.Fatal("R14 N00须唯一无图旧包", err)
	}
	n00 := packets[0]
	oldPush := append([]byte(nil), n00.Passes[0].Push...)
	v3.R14TestInspectPacket(t, h.renderer, n00, 0)
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: n00})
	h.host.Render()
	if err = h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	id := [4]byte{'C', 'L', 'g', 'r'}
	prefix := v3.R14TestPrefix(t, doc, id)
	var tail []v3.ChangeSet
	tail = append(tail, r14GPUApply(t, h, v3.R14TestWater(t, doc, "GPU首浅水", editdoc.BrushShallow, [2]float64{-512, 0}, prefix, id)))
	v3.R12TestPendingPacket(t, h.renderer)
	tail = append(tail, v3.R11TestMaintain(t, doc, h.renderer))
	g01 := side.capture(t, 1)
	r11GPUCompleteNoCopy(t, side.observer, n00)
	if bytes.Equal(g00.RGBA, g01.RGBA) || !bytes.Equal(oldPush, n00.Passes[0].Push) {
		t.Fatal("首水未改变实际像素或旧flight被改")
	}
	tail = append(tail, r14GPUApply(t, h, v3.R14TestWater(t, doc, "GPU另一点深水", editdoc.BrushDeep, [2]float64{512, 0}, nil, id)))
	tail = append(tail, v3.R11TestMaintain(t, doc, h.renderer))
	g02 := side.capture(t, 2)
	if len(tail) != 4 {
		t.Fatal("旧干CP的水作者/维护完整四尾不同")
	}
	fresh := v3.R14TestFresh(t, doc, h.renderer, input, sh, mo, cp, tail)
	oldObserver := side.observer
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.SetSceneFrameSource(nil)
	if err = h.renderer.Close(); err != nil {
		t.Fatal(err)
	}
	h.renderer, err = v3.New(h.device, 1404)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.host.SetSceneFrameSource(nil); _ = h.renderer.Close() })
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	if err = h.renderer.Open(fresh); err != nil {
		t.Fatal(err)
	}
	h.initial = fresh
	side.observer = r9GPUNewObserver(h.renderer)
	for _, name := range []string{"GPU暖恢复撤深水", "GPU暖恢复撤首水"} {
		c, e := doc.Undo(r9GPUMeta(doc, name))
		if e != nil {
			t.Fatal(e)
		}
		r14GPUApply(t, h, c)
		v3.R11TestMaintain(t, doc, h.renderer)
	}
	g03 := side.capture(t, 3)
	if !bytes.Equal(g00.RGBA, g03.RGBA) {
		t.Fatal("暖恢复后全干Undo实际图不同")
	}
	for _, name := range []string{"GPU暖恢复重首水", "GPU暖恢复重深水"} {
		c, e := doc.Redo(r9GPUMeta(doc, name))
		if e != nil {
			t.Fatal(e)
		}
		r14GPUApply(t, h, c)
		v3.R11TestMaintain(t, doc, h.renderer)
	}
	g04 := side.capture(t, 4)
	if !bytes.Equal(g02.RGBA, g04.RGBA) || side.copies != 5 || len(oldObserver.frames)+len(side.observer.frames) != 6 {
		t.Fatal("R14暖恢复/五copy一nocapture矩阵不同")
	}
}
