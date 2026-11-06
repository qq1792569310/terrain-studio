package render_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r10GPUSide struct {
	h        *gpuHarness
	observer *r9GPUObserver
	geometry func(rendering.SceneFramePacket, bool)
	requests int
}

func (s *r10GPUSide) prepare(t *testing.T) {
	t.Helper()
	st := s.h.renderer.Status()
	s.h.sample = max(s.h.sample, st.ReadySampleSerial) + 1
	if e := s.h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: st.DocID, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: s.h.sample, Times: gpuClassicTimes{s.h.initial.Models, s.h.frameMS}}); e != nil {
		t.Fatal(e)
	}
}
func (s *r10GPUSide) request(t *testing.T, name string) string {
	t.Helper()
	st := s.h.renderer.Status()
	id := fmt.Sprintf("R10-%s-%d-%d", name, st.Scene, st.AppliedRevision)
	if e := s.h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: st.DocID, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	s.requests++
	return id
}
func r10GPUWait(t *testing.T, h *gpuHarness) {
	t.Helper()
	if e := h.host.SceneFrameError(); e != nil {
		t.Fatal(e)
	}
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
}
func r10GPUPixels(t *testing.T, c v3.CaptureResult, walls bool) {
	t.Helper()
	if c.Width != 256 || c.Height != 256 || len(c.RGBA) != 256*256*4 {
		t.Fatal("实际图像尺寸不同")
	}
	for _, p := range []struct {
		x, y int
		kind int
	}{{84, 138, 0}, {100, 138, 0}, {84, 122, 0}, {100, 122, 0}, {160, 160, 1}, {248, 128, 2}} {
		want := [4]byte{40, 160, 72, 255}
		if p.kind == 0 && walls {
			want = [4]byte{224, 80, 32, 255}
		}
		if p.kind == 2 {
			want = [4]byte{20, 40, 80, 255}
		}
		at := (p.y*256 + p.x) * 4
		for a := 0; a < 4; a++ {
			tol := 2
			if a == 3 {
				tol = 0
			}
			d := int(c.RGBA[at+a]) - int(want[a])
			if d < -tol || d > tol {
				t.Fatalf("事前六控点(%d,%d)通道%d=%d want%d ±%d", p.x, p.y, a, c.RGBA[at+a], want[a], tol)
			}
		}
	}
}
func (s *r10GPUSide) verify(t *testing.T, c v3.CaptureResult, rev uint64, walls bool) {
	t.Helper()
	s.observer.verify(t, c)
	r := c.Receipt
	st := s.h.renderer.Status()
	if r.Identity.DocID != st.DocID || r.Identity.Revision != rev || r.Identity.Scene != st.Scene || r.Identity.CameraRevision != st.View.Revision || r.Identity.EnvironmentRevision != st.EnvironmentRevision || r.Identity.SimulationRevision != st.DesiredSimulationRevision || r.CliffSampleHash == (v3.AssetKey{}) || r.BlightSampleHash == (v3.AssetKey{}) || r.TerrainDerivedHash == (v3.AssetKey{}) || r.FlightCount < 3 || r.FlightSlot >= r.FlightCount {
		t.Fatal("实际完成完整身份/冻结hash/flight不同", r)
	}
	packet := s.observer.packets[r3GPUIdentity(r.Identity)]
	s.geometry(packet, walls)
	r10GPUPixels(t, c, walls)
	t.Logf("R10六复制之一 %s identity=%+v submission=%d flight=%d/%d epoch=%d", c.ID, r.Identity, r.Submission, r.FlightSlot, r.FlightCount, r.DeviceEpoch)
}
func (s *r10GPUSide) capture(t *testing.T, name string, rev uint64, walls bool) v3.CaptureResult {
	t.Helper()
	id := s.request(t, name)
	s.prepare(t)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	c, ok := s.h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil {
		t.Fatal("唯一真实提交未完成图像复制", id, c.Error)
	}
	s.verify(t, c, rev, walls)
	s.h.renderer.ReleaseCapture(id)
	return c
}
func (s *r10GPUSide) noCapture(t *testing.T, name string) *v3.Receipt {
	t.Helper()
	s.prepare(t)
	before := len(s.observer.frames)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	if len(s.observer.frames) != before+1 {
		t.Fatal("无图维护必须注册一次新observer")
	}
	r := s.h.renderer.Status().LastPresented
	if r == nil || r.CompletedUTC.IsZero() || r.PresentedUTC.IsZero() || r.CliffSampleHash == (v3.AssetKey{}) || r.BlightSampleHash == (v3.AssetKey{}) || r.TerrainDerivedHash == (v3.AssetKey{}) {
		t.Fatal("无图缺真实完成呈现双门")
	}
	id := r3GPUIdentity(r.Identity)
	e := s.observer.frames[id]
	p := s.observer.packets[id]
	if e == nil || !e.seen || e.result.Status != rendering.SceneCompletionCompleted || e.result.Err != nil || e.result.Identity != id || e.result.Flight.Count < 3 || e.result.Submission != r.Submission || e.result.Flight.Submission != r.Submission || len(p.ImageReadbacks) != 0 {
		t.Fatal("维护没有自身真实fence或混入imagecopy")
	}
	s.geometry(p, false)
	out := *r
	t.Logf("R10无图observer %s identity=%+v flight=%+v", name, r.Identity, e.result.Flight)
	return &out
}
func r10GPUApply(t *testing.T, s *r10GPUSide, d *editdoc.Document, c editdoc.ChangeSet, before, after uint64, expected bool) v3.ChangeSet {
	t.Helper()
	delta := v3.R10TestBridge(t, c, before, after)
	if e := s.h.renderer.Apply(delta); e != nil {
		t.Fatal("真实作者到可信B候选失败", e)
	}
	if expected {
		view, e := d.ReadTerrain(c.Revision, [4]int{0, 0, 16, 16})
		if e != nil || !reflect.DeepEqual(view.Points, v3.R10TestExpectedRaw(t, c.Revision)) {
			t.Fatal("真实全289点不等事前阶段", c.Revision, e)
		}
		if c.Revision == 2 || c.Revision == 3 || c.Revision == 4 || c.Revision == 6 || c.Revision == 7 {
			v3.R10TestBits(t, s.h.renderer.TerrainState())
		}
	}
	return delta
}
func r10GPUView(h *gpuHarness) v3.ViewState {
	return v3.ViewState{Revision: h.view.Revision + 1, Width: 256, Height: 256, Clear: [4]float32{20.0 / 255, 40.0 / 255, 80.0 / 255, 1}, View: [16]float32{0: 1, 6: 1, 9: 1, 12: -256, 14: -2048, 15: 1}, Projection: [16]float32{0: 1.0 / 1024, 5: -1.0 / 1024, 10: -1.0 / 4096, 15: 1}, NativeCamera: mdx.ClassicCamera{Present: true, Eye: [3]float32{256, 0, 2048}, Direction: [3]float32{0, 0, -1}}}
}
func r10GPUCP(t *testing.T, r *v3.Renderer, wantOrder uint64) (v3.FixedShadowState, *v3.ModelRecoveryState, *v3.CliffRecoveryState) {
	t.Helper()
	sh, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	mo, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	cp, e := r.ExportCliffRecoveryState()
	if e != nil {
		t.Fatal(e)
	}
	order, e := v3.TerrainCheckpointOrder(&sh, mo, cp)
	if e != nil || order != wantOrder {
		t.Fatal("三CP实际边界", order, wantOrder, e)
	}
	return sh, mo, cp
}

func TestR10TerrainTopologyActualVulkanAuthorRecoveryAndLifetime(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需显式TERRAIN_V3_GPU_TEST=1执行R10实际Vulkan门")
	}
	doc, input, _ := v3.R10TestFixture(t, false, false)
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 256, 256)
	h.view = r10GPUView(h)
	if e := h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	// 只建立本测试固定交换链，不提交额外帧或追加observer计数。
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 256, 256)
	if e := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); e != nil {
		t.Fatal(e)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || len(chain.Images) < 3 || chain.Extent.Width() != 256 || chain.Extent.Height() != 256 {
		t.Fatal("固定256交换链/三flight未建立")
	}
	s := &r10GPUSide{h: h, observer: r9GPUNewObserver(h.renderer), geometry: v3.R10TestWatchGeometry(t, h.renderer)}
	h.host.SetSceneFrameSource(s.observer)
	var observers []*r9GPUObserver
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if e := h.renderer.Close(); e != nil {
			t.Error(e)
		}
	})
	t.Log("事前r1：17×17/default7f/PVTX021123/16点A独立位；六固定安全控点RGB±2/alpha0；6imagecopy＋2NoCapture=8observer；静态VB未声明fence逐位回读")
	s.capture(t, "G0冷", 1, false)
	c := v3.R10TestCliff(t, doc, "G1真实RaiseOne", false)
	r10GPUApply(t, s, doc, c, 0, 101, true)
	heldID := s.request(t, "G1持旧包")
	s.prepare(t)
	packets, e := s.observer.CaptureSceneFrame(engine.RenderFrame{Width: 256, Height: 256})
	if e != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 1 {
		t.Fatal("G1原包冻结失败", e)
	}
	held := packets[0]
	owned := true
	defer func() {
		if owned {
			held.Lease.Release()
		}
	}()
	s.geometry(held, true)
	heldDerived := v3.AssetKey(h.renderer.TerrainState().Info().DerivedKey)
	heldReceipt := v3.R10TestFrozenReceipt(t, h.renderer, held.Identity)
	oldPush := append([]byte(nil), held.Passes[0].Push...)
	oldUploads := make([][]byte, len(held.Uploads))
	oldRefs := make([]rendering.SceneBufferRange, len(held.Uploads))
	for i, u := range held.Uploads {
		oldUploads[i] = append([]byte(nil), u.Source...)
		oldRefs[i] = u.Target
	}
	c, e = doc.Apply(r9GPUMeta(doc, "G2精确远点"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 256}}})
	if e != nil {
		t.Fatal(e)
	}
	r10GPUApply(t, s, doc, c, 101, 107, true)
	s.capture(t, "G2实际CP3", 3, true)
	shadow, model, cp := r10GPUCP(t, h.renderer, 107)
	baseModel, baseCP, baseShadow := model.Info(), cp.Info(), shadow.Integrity
	if shadow.Revision != 3 || baseModel.Revision != 3 || baseCP.Revision != 3 || baseModel.LastSampleSerial == 0 {
		t.Fatal("必须实际完成CP3")
	}
	var tail []v3.ChangeSet
	before := uint64(107)
	var latest v3.CaptureResult
	for i, after := range []uint64{112, 130, 131, 144} {
		var c editdoc.ChangeSet
		var e error
		switch i {
		case 0:
			c, e = doc.Undo(r9GPUMeta(doc, "U4撤销远点"))
		case 1:
			c, e = doc.Undo(r9GPUMeta(doc, "G3撤销层"))
		case 2:
			c, e = doc.Redo(r9GPUMeta(doc, "R6重做层"))
		case 3:
			c, e = doc.Apply(r9GPUMeta(doc, "G4终远点"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 128}}})
		}
		if e != nil {
			t.Fatal(e)
		}
		tail = append(tail, r10GPUApply(t, s, doc, c, before, after, true))
		before = after
		if i == 1 {
			latest = s.capture(t, "G3删空", 5, false)
		}
		if i == 3 {
			latest = s.capture(t, "G4当前7", 7, true)
		}
	}
	if len(tail) != 4 || s.requests != 5 || reflect.DeepEqual(v3.R10TestExpectedRaw(t, 3), v3.R10TestExpectedRaw(t, 7)) {
		t.Fatal("事前CP3与7必须不同；真正四尾")
	}
	if !bytes.Equal(oldPush, held.Passes[0].Push) {
		t.Fatal("旧push被覆盖")
	}
	for i, u := range held.Uploads {
		if !bytes.Equal(oldUploads[i], u.Source) || oldRefs[i] != u.Target {
			t.Fatal("旧冻结页或完整Ref改变")
		}
	}
	current := *h.renderer.Status().LastPresented
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: held})
	h.host.Render()
	r10GPUWait(t, h)
	late, ok := h.renderer.CaptureResult(heldID)
	if !ok || late.State != v3.CaptureCompleted || late.Receipt == nil || late.Receipt.Identity.Token != held.Identity.Token || late.Receipt.Identity.Revision != 2 || late.Receipt.TerrainDerivedHash != heldDerived || late.Receipt.Submission <= latest.Receipt.Submission {
		t.Fatal("原rev2旧包真实晚提交失败")
	}
	s.verify(t, late, 2, true)
	if late.Receipt.CliffSampleHash != heldReceipt.CliffSampleHash || late.Receipt.BlightSampleHash != heldReceipt.BlightSampleHash || late.Receipt.ModelSampleHash != heldReceipt.ModelSampleHash || late.Receipt.TerrainDerivedHash != heldReceipt.TerrainDerivedHash || late.Receipt.Identity != heldReceipt.Identity {
		t.Fatal("晚完成未消费原冻结页hash/完整身份")
	}
	if got := h.renderer.Status().LastPresented; got == nil || *got != current {
		t.Fatal("晚包倒退当前7完成头")
	}
	held.Lease.Release()
	owned = false
	h.renderer.ReleaseCapture(heldID)
	warm := h.renderer.TerrainState().Info()
	warmBlight := latest.Receipt.BlightSampleHash
	runtime, e := doc.TerrainRuntime(doc.State().DocID, 7)
	if e != nil {
		t.Fatal(e)
	}
	fresh := input
	source := *input.Cliffs
	source.State = runtime.Surface
	fresh.Cliffs = &source
	blights := *input.Blight
	blights.State = runtime.Blight
	fresh.Blight = &blights
	fresh.Revision = 7
	fresh.Terrain.Points = v3.R10TestExpectedRaw(t, 7)
	fresh.FixedShadowState = &shadow
	fresh.ModelRecovery = model
	fresh.CliffRecovery = cp
	fresh.PendingCliffChanges = tail
	fresh.PendingShadowChanges = tail
	for _, badTail := range [][]v3.ChangeSet{nil, tail[3:]} {
		bad := fresh
		bad.PendingCliffChanges = badTail
		bad.PendingShadowChanges = badTail
		negative, e := v3.New(h.device, 901)
		if e != nil {
			t.Fatal(e)
		}
		if e = negative.SetView(h.view); e != nil {
			t.Fatal(e)
		}
		if e = negative.Open(bad); !errors.Is(e, v3.ErrConflict) {
			t.Fatal("无尾/仅末尾必须typed拒", e)
		}
		if e = negative.Close(); e != nil {
			t.Fatal(e)
		}
		if got := h.renderer.Status().LastPresented; got == nil || *got != current || h.renderer.TerrainState().Info() != warm {
			t.Fatal("失败候选污染旧owner")
		}
	}
	oldRenderer, oldObserver := h.renderer, s.observer
	oldPacket := oldObserver.packets[r3GPUIdentity(latest.Receipt.Identity)]
	observers = append(observers, oldObserver)
	h.host.SetSceneFrameSource(nil)
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	if e = oldRenderer.Close(); e != nil {
		t.Fatal(e)
	}
	r, e := v3.New(h.device, 901)
	if e != nil {
		t.Fatal(e)
	}
	h.renderer = r
	h.initial = fresh
	h.sample = baseModel.LastSampleSerial
	s.observer = r9GPUNewObserver(r)
	s.geometry = v3.R10TestWatchGeometry(t, r)
	if e = r.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = r.Open(fresh); e != nil {
		t.Fatal(e)
	}
	if !oldRenderer.Status().Closed || r == oldRenderer || oldObserver.renderer != oldRenderer {
		t.Fatal("fresh真实owner未切换")
	}
	if st := r.Status(); st.CliffUpdate.RestoreRevision != 3 || st.CliffUpdate.ReplayCount != 4 || st.ShadowRestoreRevision != 3 || st.ShadowReplayCount != 4 || r.TerrainState().Info() != warm {
		t.Fatal("实际恢复不是CP3四尾到7", st.CliffUpdate, st.ShadowRestoreRevision, st.ShadowReplayCount)
	}
	restored := s.capture(t, "G5完整四尾恢复", 7, true)
	newPacket := s.observer.packets[r3GPUIdentity(restored.Receipt.Identity)]
	if newPacket.PresentTarget == oldPacket.PresentTarget || newPacket.Uploads[0].Target.Resource == oldPacket.Uploads[0].Target.Resource || restored.Receipt.DeviceEpoch != latest.Receipt.DeviceEpoch || newPacket.PresentTarget.Epoch != oldPacket.PresentTarget.Epoch || restored.Receipt.CliffSampleHash != latest.Receipt.CliffSampleHash || restored.Receipt.BlightSampleHash != warmBlight || restored.Receipt.TerrainDerivedHash != latest.Receipt.TerrainDerivedHash || !bytes.Equal(restored.RGBA, latest.RGBA) {
		t.Fatal("fresh完整Ref/同device/冻结hash/图像不同")
	}
	r10GPUCP(t, r, 144)
	if cp.Info() != baseCP || model.Info() != baseModel || shadow.Integrity != baseShadow {
		t.Fatal("恢复消耗输入CP")
	}
	observers = append(observers, s.observer)
	h.host.SetSceneFrameSource(nil)
	h.device.WaitForSceneTeardown()
	if e = r.Close(); e != nil {
		t.Fatal(e)
	}
	md, ms, process := v3.R10TestFixture(t, true, false)
	mr, e := v3.New(h.device, 901)
	if e != nil {
		t.Fatal(e)
	}
	h.renderer = mr
	h.initial = ms
	h.sample = 0
	s.observer = r9GPUNewObserver(mr)
	s.geometry = v3.R10TestWatchGeometry(t, mr)
	if e = mr.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = mr.Open(ms); e != nil {
		t.Fatal(e)
	}
	for i, n := range []int32{1, -1} {
		c, e := md.Apply(r9GPUMeta(md, fmt.Sprint("维护合法热前态", i)), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: n}}})
		if e != nil {
			t.Fatal(e)
		}
		r10GPUApply(t, s, md, c, []uint64{0, 201}[i], []uint64{201, 203}[i], false)
	}
	m0 := s.noCapture(t, "M0维护前")
	r10GPUCP(t, mr, 203)
	beforeView, e := md.ReadTerrain(3, [4]int{0, 0, 8, 8})
	if e != nil {
		t.Fatal(e)
	}
	history := md.State().HistoryBytes
	c = v3.R10TestCliff(t, md, "M1同rev原维护", true)
	i := c.Terrain.Info()
	if !c.Noop || c.Revision != 3 || i.AuthorChanged || !i.NativeMaintenance || i.RandomDraws != 81 {
		t.Fatal("V05具体真实维护分型不同", i, c)
	}
	r10GPUApply(t, s, md, c, 203, 211, false)
	afterView, e := md.ReadTerrain(3, [4]int{0, 0, 8, 8})
	if e != nil || !reflect.DeepEqual(beforeView.Points, afterView.Points) || md.State().HistoryBytes != history {
		t.Fatal("真实81抽维护必须净7B0/history0", e)
	}
	var raw []byte
	for _, p := range afterView.Points {
		raw = append(raw, p[:]...)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "28b4298a60376cded755e26e145368914367b7c4e99bcd35beea300e63543bbc" {
		t.Fatal("维护事前全81点SHA不同")
	}
	m1 := s.noCapture(t, "M1维护后")
	if m1.Identity.Revision != m0.Identity.Revision || m1.Identity.Token == m0.Identity.Token || m1.Identity.SampleSerial <= m0.Identity.SampleSerial || m1.Submission <= m0.Submission {
		t.Fatal("same-rev维护缺新Token/SampleSerial真实双门")
	}
	r10GPUCP(t, mr, 211)
	tx, e := process.Begin()
	if e != nil {
		t.Fatal(e)
	}
	next, e := tx.Next15()
	tx.Abort()
	if e != nil || next != 12623 {
		t.Fatal("维护抽数不是独立第82值", next, e)
	}
	observers = append(observers, s.observer)
	completed, copies, noImages := 0, 0, 0
	copySlots := map[uint32]bool{}
	for _, o := range observers {
		for id, entry := range o.frames {
			if !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted || entry.result.Err != nil {
				t.Fatal("所有observer必须实际完成")
			}
			completed++
			f := entry.result.Flight
			if f.Count < 3 || f.Slot >= f.Count || f.DeviceEpoch != latest.Receipt.DeviceEpoch {
				t.Fatal("实际flight全身份")
			}
			p := o.packets[id]
			if len(p.ImageReadbacks) == 0 {
				noImages++
				continue
			}
			if len(p.ImageReadbacks) != 1 {
				t.Fatal("每请求唯一copy")
			}
			want := p.ImageReadbacks[0]
			actual := 0
			for _, got := range entry.result.Results {
				if got.Image.Valid() {
					if got.Image != want.Source || got.Tag != want.Tag || got.Width != 256 || got.Height != 256 || len(got.Bytes) != 256*256*4 {
						t.Fatal("图像请求与fence实际复制不同")
					}
					actual++
				}
			}
			if actual != 1 {
				t.Fatal("图像仅请求无真实copy")
			}
			copies++
			copySlots[f.Slot] = true
			t.Logf("R10真实提交 identity=%+v flight=%+v imageCopies=1", id, f)
		}
	}
	if s.requests != 6 || completed != 8 || copies != 6 || noImages != 2 || len(copySlots) < 3 {
		t.Fatal("精确6copy+2无图共8observer或三实际copy槽门未达", s.requests, completed, copies, noImages, copySlots)
	}
	t.Logf("R10唯一实际GPU完成：8observer/6copy/2NoCapture，实际copy槽=%v；CP3四尾至7，无原作者重跑；静态几何仅实际创建口CPU入参与draw Ref核独立位", copySlots)
}
