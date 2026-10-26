//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
)

type r15GPUOracle struct {
	Schema, Width, Height, CopyCount, OldActualNoCaptureCount, TailLimit int
	Version, Kind, InputPath, InputSHA256, GeneratorSHA256               string
	Phases, Tail                                                         []string
	SHDDesign                                                            struct {
		Schema              int
		Rect                [4]int
		MinimumMarginPixels float64
	}
	FacingReference struct {
		Schema, FramebufferFrontAreaSign, TriangleCount, NonTriangleGEOSCount int
		FrontFace, CullMode                                                   string
		ProjectedXYDeterminant                                                float64
		OldIndices, Indices                                                   []uint16
		ValidatedStages, ValidatedModels                                      []string
		Records                                                               []struct {
			Phase, Model                      string
			InstanceOrdinal, GEOS, SourceType int
			World                             [][3]float64
			Projected                         [][2]float64
			Indices                           []uint16
			TriangleArea2, OldTriangleArea2   []float64
			CompleteLinePrimitiveCount        int
		}
	}
	Controls []struct {
		ID, Kind, Phase, Purpose                                                  string
		ExpectedShadow                                                            string
		GeometryMarginPixels, SHDConstantMarginPixels, GroundTriangleMarginPixels float64
		XY                                                                        [2]int
		RGBA                                                                      [4]byte
		Tolerance                                                                 int
		Expected                                                                  []struct {
			TypeID       string
			Origin       [2]int
			RuntimeIndex uint32
		}
	}
}

func r15GPUInputs(t *testing.T) (v3.R15TestInput, r15GPUOracle, string) {
	t.Helper()
	var in v3.R15TestInput
	var o r15GPUOracle
	dir, want := os.Getenv("TERRAIN_V3_R15_SPECIAL_FIXTURE_DIR"), os.Getenv("TERRAIN_V3_R15_SPECIAL_ORACLE_SHA256")
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(dir) || len(want) != 64 {
		t.Fatal("R15缺事前冻结独立输入目录/SHA")
	}
	project := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	root, e := filepath.EvalSymlinks(filepath.Join(project, "bin", "0.16.0"))
	if e != nil {
		t.Fatal(e)
	}
	inside := func(p string) {
		t.Helper()
		actual, e := filepath.EvalSymlinks(p)
		if e != nil {
			t.Fatal(e)
		}
		rel, e := filepath.Rel(root, actual)
		if e != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			t.Fatal("R15输入越出新版本bin", p)
		}
	}
	path := filepath.Join(dir, "r15-special-gpu-oracle-r1.json")
	inside(path)
	raw, e := os.ReadFile(path)
	if e != nil || len(raw) > 1<<20 || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
		t.Fatal("R15事前oracle字节不同", e)
	}
	if e = json.Unmarshal(raw, &o); e != nil {
		t.Fatal(e)
	}
	if o.Schema != 2 || o.Version != "0.16.0" || o.Kind != "r15-special-gpu" || o.Width != 512 || o.Height != 384 || o.CopyCount != 6 || o.OldActualNoCaptureCount != 1 || o.TailLimit != 4 || len(o.Phases) != 6 || len(o.Controls) != 10 || !reflect.DeepEqual(o.Tail, []string{"delete.author", "delete.maintenance", "undo.author", "undo.maintenance"}) {
		t.Fatal("R15独立oracle/schema不完整")
	}
	inside(o.InputPath)
	raw, e = os.ReadFile(o.InputPath)
	if e != nil || len(raw) > 8<<20 || fmt.Sprintf("%x", sha256.Sum256(raw)) != o.InputSHA256 {
		t.Fatal("R15实际源输入身份不同", e)
	}
	if e = json.Unmarshal(raw, &in); e != nil {
		t.Fatal(e)
	}
	if in.Schema != 2 || in.Version != o.Version || len(in.Models) != 4 || len(in.Points) != 289 {
		t.Fatal("R15独立源schema不符")
	}
	facing := o.FacingReference
	if facing.Schema != 1 || facing.FrontFace != "CounterClockwise" || facing.CullMode != "Back" || facing.FramebufferFrontAreaSign != -1 || facing.ProjectedXYDeterminant != -.032 || !reflect.DeepEqual(facing.OldIndices, []uint16{0, 2, 1, 0, 3, 2}) || !reflect.DeepEqual(facing.Indices, []uint16{0, 1, 2, 0, 2, 3}) || !reflect.DeepEqual(facing.ValidatedStages, []string{"Cold", "Place-before-far-height", "G00", "G01", "G02", "G03", "G04", "G05"}) || !reflect.DeepEqual(facing.ValidatedModels, []string{"A", "B", "Cold", "Last"}) || len(facing.Records) != 44 || facing.TriangleCount != 56 || facing.NonTriangleGEOSCount != 16 {
		t.Fatal("R15全部受控源与各声明阶段缺独立正面绕序证明")
	}
	triangles, nontriangles := 0, 0
	facingSeen := map[string]bool{}
	for _, record := range facing.Records {
		key := fmt.Sprintf("%s/%d/%s/%d", record.Phase, record.InstanceOrdinal, record.Model, record.GEOS)
		if facingSeen[key] || len(record.World) != len(record.Projected) || len(record.World) == 0 {
			t.Fatal("R15绕序证明重复或顶点不完整", key)
		}
		facingSeen[key] = true
		for i, world := range record.World {
			for _, n := range []float64{world[0], world[1], world[2], record.Projected[i][0], record.Projected[i][1]} {
				if math.IsNaN(n) || math.IsInf(n, 0) {
					t.Fatal("R15声明阶段顶点非有限", key)
				}
			}
		}
		if record.SourceType == 4 {
			if !reflect.DeepEqual(record.Indices, facing.Indices) || len(record.TriangleArea2) != 2 || len(record.OldTriangleArea2) != 2 || len(record.World) != 4 {
				t.Fatal("R15三角源原索引或各期面积不完整", key)
			}
			for i, area := range record.TriangleArea2 {
				if !(area < -1) || !(record.OldTriangleArea2[i] > 1) {
					t.Fatal("R15新源正面/原错误背面反例不符", key)
				}
				triangles++
			}
		} else {
			if record.SourceType != 1 || !reflect.DeepEqual(record.Indices, []uint16{0}) || len(record.TriangleArea2) != 0 || len(record.OldTriangleArea2) != 0 || len(record.World) != 1 || record.CompleteLinePrimitiveCount != 0 {
				t.Fatal("R15单索引非三角退化源被冒成可栅格面", key)
			}
			nontriangles++
		}
	}
	if triangles != facing.TriangleCount || nontriangles != facing.NonTriangleGEOSCount {
		t.Fatal("R15逐GEOS绕序记录计数不完整")
	}
	if o.SHDDesign.Schema != 1 || o.SHDDesign.Rect != ([4]int{42, 16, 47, 31}) || o.SHDDesign.Rect != in.SavedSHD.Rect || o.SHDDesign.MinimumMarginPixels < 3 {
		t.Fatal("R15 ID11/receiver未由独立SHD半body输入隔离")
	}
	for _, m := range in.Models {
		body, e := base64.StdEncoding.DecodeString(m.MDXBase64)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != m.MDXSHA256 {
			t.Fatal("独立MDX冻结身份不同", e)
		}
	}
	seen := map[string]bool{}
	splitCount := 0
	var sourceXY, receiverXY [2]int
	for _, c := range o.Controls {
		if c.ID == "" || seen[c.ID] {
			t.Fatal("独立控点缺失/重复")
		}
		seen[c.ID] = true
		if c.Kind == "OrderedCaptureSources" {
			if len(c.Expected) != 2 {
				t.Fatal("真实draw源序期望不完整")
			}
			continue
		}
		if c.XY[0] < 2 || c.XY[1] < 2 || c.XY[0] >= 510 || c.XY[1] >= 382 || c.Tolerance < 0 || c.Tolerance > 2 {
			t.Fatal("独立像素不在事前安全域")
		}
		// 四点都独立避开几何边界及完整线性过滤过渡带，不用同RGBA的两坐标冒隔离。
		if c.ID == "C06" || c.ID == "C07" || c.ID == "C08" || c.ID == "C09" {
			splitCount++
			if c.GeometryMarginPixels < 3 || c.SHDConstantMarginPixels < 3 {
				t.Fatal("SHD分域独立安全距离不足", c.ID)
			}
			want := [4]byte{10, 90, 30, 191}
			class := "full"
			if c.ID == "C06" {
				want = [4]byte{20, 180, 60, 255}
				class = "none"
				sourceXY = c.XY
			}
			if c.ID == "C09" {
				receiverXY = c.XY
			}
			if c.ID == "C08" {
				want = [4]byte{45, 45, 45, 191}
			}
			if c.ID == "C07" || c.ID == "C08" {
				if c.GroundTriangleMarginPixels < 3 {
					t.Fatal("目标轮廓/删后ground同pixel三角形边界不足", c.ID)
				}
			}
			if c.ExpectedShadow != class || c.RGBA != want {
				t.Fatal("ID11/receiver或目标/ground事前分域不符", c.ID)
			}
		}
	}
	if splitCount != 4 || sourceXY == receiverXY {
		t.Fatal("ID11未乘色与receiver乘色控制没有独立分开")
	}
	return in, o, project
}

type r15GPUSide struct {
	h        *gpuHarness
	observer *r9GPUObserver
	oracle   r15GPUOracle
	output   string
	copies   int
}

func (s *r15GPUSide) prepare(t *testing.T) {
	t.Helper()
	if e := s.h.renderer.PrepareModelFrame(v3.R14TestFrameInput(s.h.renderer)); e != nil {
		t.Fatal(e)
	}
}
func (s *r15GPUSide) capture(t *testing.T, n int) v3.CaptureResult {
	t.Helper()
	name := s.oracle.Phases[n]
	st := s.h.renderer.Status()
	id := "R15-" + name
	if e := s.h.renderer.RequestCapture(v3.CaptureRequest{DocID: st.DocID, ID: id, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	s.prepare(t)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	c, ok := s.h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil {
		t.Fatal("R15真实图像copy未完成", name, c.Error)
	}
	s.observer.verify(t, c)
	receipt := c.Receipt
	scope := s.h.renderer.Status().TerrainScope
	if receipt.Identity.DocID != st.DocID || receipt.Identity.Revision != st.AppliedRevision || receipt.Identity.Order != scope.Order || receipt.Identity.ScopeKey != scope.DesiredScopeKey || receipt.Identity.AuthorKey != scope.AuthorKey || receipt.Identity.VisibleExecutedThroughOrder < receipt.Identity.RequiredAuthorOrder || receipt.CliffSampleHash == (v3.AssetKey{}) || receipt.TerrainDerivedHash == (v3.AssetKey{}) || receipt.Submission == 0 || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() || receipt.FlightCount == 0 || receipt.FlightSlot >= receipt.FlightCount {
		t.Fatal("R15实际完成包身份/维护前缀缺失", receipt)
	}
	packet := s.observer.packets[r3GPUIdentity(receipt.Identity)]
	sources := v3.R15TestPacketSources(t, s.h.renderer, packet)
	if c.Width != 512 || c.Height != 384 || len(c.RGBA) != 512*384*4 {
		t.Fatal("R15实际图像尺寸不符")
	}
	controls := 0
	for _, point := range s.oracle.Controls {
		if point.Kind == "OrderedCaptureSources" {
			if n == 2 || n == 4 || n == 5 {
				var expected []string
				for _, v := range point.Expected {
					expected = append(expected, fmt.Sprintf("%s/%d/%d/runtime=%d", v.TypeID, v.Origin[0], v.Origin[1], v.RuntimeIndex))
				}
				if !reflect.DeepEqual(sources, expected) {
					t.Error("实际完成包特殊draw源序不等独立原序", name, sources, expected)
				}
				controls++
			}
			continue
		}
		if point.Phase != name && !(n >= 4 && point.Phase == "G02") {
			continue
		}
		controls++
		for channel, want := range point.RGBA {
			got := c.RGBA[(point.XY[1]*512+point.XY[0])*4+channel]
			delta := int(got) - int(want)
			if delta < -point.Tolerance || delta > point.Tolerance {
				t.Errorf("R15 %s %s (%d,%d) channel%d got%d want%d ±%d", name, point.ID, point.XY[0], point.XY[1], channel, got, want, point.Tolerance)
			}
		}
	}
	if controls == 0 {
		t.Fatal("该图没有事前独立控点", name)
	}
	f, e := os.OpenFile(filepath.Join(s.output, name+".png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		t.Fatal(e)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 512, 384))
	copy(img.Pix, c.RGBA)
	e = png.Encode(f, img)
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		t.Fatal(e, closeErr)
	}
	s.h.renderer.ReleaseCapture(id)
	s.copies++
	t.Logf("R15 copy %s revision%d order%d hash%x submission%d flight配置%d/%d 独立控点%d", name, receipt.Identity.Revision, receipt.Identity.Order, receipt.CliffSampleHash, receipt.Submission, receipt.FlightSlot, receipt.FlightCount, controls)
	return c
}
func r15GPUApply(t *testing.T, h *gpuHarness, c editdoc.ChangeSet) v3.ChangeSet {
	t.Helper()
	delta := v3.R14TestBridge(t, c)
	if e := h.renderer.Apply(delta); e != nil {
		t.Fatal(e)
	}
	return delta
}
func r15GPUMaintain(t *testing.T, h *gpuHarness, d *editdoc.Document) v3.ChangeSet {
	t.Helper()
	return r15GPUApply(t, h, v3.R11TestPlanMaintenance(t, d, h.renderer, nil))
}

func TestR15SpecialAuthorActualVulkanLifecycleAndRecovery(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("R15唯一GPU主必须显式执行，不能skip")
	}
	in, o, project := r15GPUInputs(t)
	output := os.Getenv("TERRAIN_V3_R15_GPU_OUTPUT_DIRECTORY")
	rel, e := filepath.Rel(filepath.Join(project, "bin", "0.16.0"), output)
	if !filepath.IsAbs(output) || e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R15 PNG必须新版本bin子目录")
	}
	if st, e := os.Stat(output); e != nil || !st.IsDir() {
		t.Fatal("R15 PNG输出未事前创建", e)
	}
	d, input, _ := v3.R15TestFixture(t, in)
	h := startGPUScene(t, input)
	viewHistory := []v3.ViewState{h.view}
	r6GPUResize(t, h, 512, 384)
	h.view = v3.R15TestView(in, h.view.Revision+1)
	if e = h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	viewHistory = append(viewHistory, h.view)
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 384)
	if e = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); e != nil {
		t.Fatal(e)
	}
	side := &r15GPUSide{h: h, observer: r9GPUNewObserver(h.renderer), oracle: o, output: output}
	v3.R11TestMaintain(t, d, h.renderer)
	r15GPUApply(t, h, v3.R15TestSpecial(t, d, "GPU热Place", editdoc.SpecialStep{Place: &in.Place}))
	r15GPUMaintain(t, h, d)
	st := d.State()
	rt, e := d.TerrainRuntime(st.DocID, st.Revision)
	if e != nil {
		t.Fatal(e)
	}
	far, e := d.Apply(editdoc.Meta{CommandID: "GPU真实远端低14", ExpectedRevision: st.Revision, TerrainOrder: rt.Schedule.Order + 1}, editdoc.Edit{Height: []editdoc.HeightEdit{in.FarHeight}})
	if e != nil {
		t.Fatal(e)
	}
	r15GPUApply(t, h, far)
	r15GPUMaintain(t, h, d)
	g00 := side.capture(t, 0)
	side.prepare(t)
	packets, e := side.observer.CaptureSceneFrame(engine.RenderFrame{Width: 512, Height: 384})
	if e != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 0 {
		t.Fatal("N00必须唯一冻结无imagecopy旧packet", e)
	}
	n00 := packets[0]
	oldPush := append([]byte(nil), n00.Passes[0].Push...)
	oldSources := v3.R15TestPacketSources(t, h.renderer, n00)
	handle := v3.R15TestHandle(t, d, in.Place.TypeID)
	r15GPUApply(t, h, v3.R15TestReset(t, d, "GPU原子位移", handle, in.Move.TargetTypeID, in.Move.World))
	r15GPUMaintain(t, h, d)
	// 已更新逻辑候选仍先提交冻结旧包；第一张新图在N00实际complete之后。
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: n00})
	h.host.Render()
	if e = h.host.SceneFrameError(); e != nil {
		t.Fatal(e)
	}
	r10GPUWait(t, h)
	entry := side.observer.frames[n00.Identity]
	if entry == nil || !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted || entry.result.Err != nil || entry.result.Identity != n00.Identity || entry.result.Submission == 0 || entry.result.Flight.Count == 0 || entry.result.Flight.Submission != entry.result.Submission || !bytes.Equal(oldPush, n00.Passes[0].Push) || len(oldSources) == 0 {
		t.Fatal("N00没有自身真正提交/完成或旧页被改")
	}
	seen := map[uint64]bool{}
	for _, r := range entry.result.Results {
		if want, ok := entry.expected[r.Tag]; ok {
			if seen[r.Tag] || r.Source != entry.ranges[r.Tag] || !bytes.Equal(r.Bytes, want) {
				t.Fatal("N00真实上传fence读回不同", r.Tag)
			}
			seen[r.Tag] = true
		}
	}
	if len(seen) != len(entry.expected) {
		t.Fatal("N00真实上传观测结果不完整")
	}
	g01 := side.capture(t, 1)
	if bytes.Equal(g00.RGBA, g01.RGBA) {
		t.Fatal("原子位移没有真实图像变化")
	}
	r15GPUApply(t, h, v3.R15TestReset(t, d, "GPU显式目标方向", handle, in.Reset.TargetTypeID, in.Reset.World))
	r15GPUMaintain(t, h, d)
	g02 := side.capture(t, 2)
	sh, mo, cp := r10GPUCP(t, h.renderer, h.renderer.Status().TerrainScope.Order)
	var tail []v3.ChangeSet
	tail = append(tail, r15GPUApply(t, h, v3.R15TestSpecial(t, d, "GPU删除", editdoc.SpecialStep{Remove: &editdoc.SpecialRemove{Handle: handle}})))
	tail = append(tail, r15GPUMaintain(t, h, d))
	side.capture(t, 3)
	tail = append(tail, r15GPUApply(t, h, v3.R15TestUndo(t, d, "GPU撤删除")))
	tail = append(tail, r15GPUMaintain(t, h, d))
	g04 := side.capture(t, 4)
	if len(tail) != 4 {
		t.Fatal("真实作者/维护恢复尾不是四条")
	}
	fresh := v3.R14TestFresh(t, d, h.renderer, input, sh, mo, cp, tail)
	warmScope, e := h.renderer.FreezeTerrainSchedule()
	if e != nil {
		t.Fatal(e)
	}
	previousObserver := side.observer
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.SetSceneFrameSource(nil)
	if e = h.renderer.Close(); e != nil {
		t.Fatal(e)
	}
	h.renderer, e = v3.New(h.device, 1505)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { h.host.SetSceneFrameSource(nil); _ = h.renderer.Close() })
	// 新目标先走同一公开SetView前驱序，保CP真实ViewEpoch；不伪造scope或追加第五条尾。
	for _, view := range viewHistory {
		if e = h.renderer.SetView(view); e != nil {
			t.Fatal(e)
		}
	}
	if e = h.renderer.Open(fresh); e != nil {
		t.Fatal(e)
	}
	recoveredScope, e := h.renderer.FreezeTerrainSchedule()
	if e != nil || recoveredScope.Camera != warmScope.Camera || recoveredScope.Policy != warmScope.Policy || !h.renderer.TerrainScopeReady() {
		t.Fatal("暖端未保同一公开视口前驱与真实scope", e, recoveredScope.Camera, warmScope.Camera, h.renderer.Status().TerrainScope)
	}
	h.initial = fresh
	side.observer = r9GPUNewObserver(h.renderer)
	g05 := side.capture(t, 5)
	if !bytes.Equal(g02.RGBA, g04.RGBA) || !bytes.Equal(g04.RGBA, g05.RGBA) || side.copies != 6 || len(previousObserver.frames)+len(side.observer.frames) != 7 {
		t.Fatal("六copy/一实际旧无图/四尾暖恢复不同")
	}
}
