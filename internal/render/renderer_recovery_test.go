package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"
	"unsafe"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

// 这些Go自有句柄只进入捕获前的只读就绪门，不交给Vulkan，也不代表实际设备。
func recoveryDeviceShape(valid bool, formats ...gpu_types.Format) *rendering.GPUDevice {
	d := &rendering.GPUDevice{}
	d.LogicalDevice.Handle = unsafe.Pointer(new(byte))
	if valid {
		d.LogicalDevice.SwapChain.Handle = unsafe.Pointer(new(byte))
	}
	for _, format := range formats {
		d.LogicalDevice.SwapChain.Images = append(d.LogicalDevice.SwapChain.Images, rendering.TextureId{Format: format})
	}
	return d
}

func recoveryRequest(r *Renderer, id string) CaptureRequest {
	s := r.Status()
	return CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}
}

func TestRendererPresentationPendingKeepsFrozenState(t *testing.T) {
	for _, tc := range []struct {
		name    string
		valid   bool
		formats []gpu_types.Format
		frame   engine.RenderFrame
	}{
		{"无交换链", false, nil, engine.RenderFrame{Width: 64, Height: 64}},
		{"有句柄无图像", true, nil, engine.RenderFrame{Width: 64, Height: 64}},
		{"旧图像但句柄无效", false, []gpu_types.Format{gpu_types.FormatR8g8b8a8Unorm}, engine.RenderFrame{Width: 64, Height: 64}},
		{"宽度暂为零", true, []gpu_types.Format{gpu_types.FormatR8g8b8a8Unorm}, engine.RenderFrame{Width: 0, Height: 64}},
		{"高度暂为零", true, []gpu_types.Format{gpu_types.FormatB8g8r8a8Unorm}, engine.RenderFrame{Width: 64, Height: 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, resources := testRenderer(t, 17)
			t.Cleanup(func() {
				r.device = nil
				if err := r.Close(); err != nil {
					t.Error(err)
				}
			})
			baseline := testFrame(t, r)
			completeTestFrame(r, baseline)
			presentTestFrame(r, baseline)
			if r.Status().LastPresented == nil {
				t.Fatal("夹具缺少原成功呈现")
			}
			if err := r.RequestCapture(recoveryRequest(r, "旧冻结截图")); err != nil {
				t.Fatal(err)
			}
			old := testFrame(t, r)
			oldPush := append([]byte(nil), old.Passes[0].Push...)
			oldUpload := append([]byte(nil), old.Uploads[0].Source...)
			oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
			before := r.scene.terrain.source.Points[8*17+8]
			after := before
			binary.LittleEndian.PutUint16(after[:2], 8704)
			if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 8*17 + 8, Before: before, After: after}}}); err != nil {
				t.Fatal(err)
			}
			if err := r.RequestCapture(recoveryRequest(r, "新作者待呈现")); err != nil {
				t.Fatal(err)
			}
			retire := append([]rendering.SceneResourceRef(nil), r.pendingRetire...)
			if len(retire) == 0 {
				t.Fatal("夹具未产生旧局部几何退休请求")
			}
			token := r.token
			r.device = recoveryDeviceShape(tc.valid, tc.formats...)
			for i := 0; i < 3; i++ {
				if packets, err := r.CaptureSceneFrame(tc.frame); err != nil || len(packets) != 0 {
					t.Fatal("暂待被当作永久错误或产生了占位packet", err, len(packets))
				}
				if r.token != token || len(r.progress) != 0 || !reflect.DeepEqual(r.pendingRetire, retire) || len(resources.retired) != 0 {
					t.Fatal("暂待推进token、绑定旧帧或提前执行资源退休", r.token, token, len(r.progress), len(resources.retired))
				}
				if s := r.Status(); !s.PresentationPending || s.Suspended || s.LastError != nil || s.LastPresented != nil || s.AppliedRevision != 2 || s.LastToken != token {
					t.Fatal("暂待状态混淆了作者、显式暂停或成功呈现", s)
				}
				if c, ok := r.CaptureResult("新作者待呈现"); !ok || c.State != CapturePending || c.Receipt != nil || r.captures[c.ID].token != 0 {
					t.Fatal("新作者截图没有保留未绑定等待态", c)
				}
			}
			if c, ok := r.CaptureResult("旧冻结截图"); !ok || c.State != CaptureFailed || c.Error == nil || c.Error.RecoverRequired {
				t.Fatal("失去交换链时旧冻结截图未撤销呈现资格", c)
			}
			completeTestFrame(r, old)
			presentTestFrame(r, old)
			if r.Status().LastPresented != nil || r.Status().LastError != nil {
				t.Fatal("迟到旧完成覆盖暂待或冒充新作者画面")
			}
			if r.scene.terrain.source.Points[8*17+8] != after || !bytes.Equal(oldPush, old.Passes[0].Push) || !bytes.Equal(oldUpload, old.Uploads[0].Source) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) {
				t.Fatal("暂待改写作者点或旧冻结正文")
			}
		})
	}
}

func TestRendererPresentationRecoveryRetainsAuthorAndDoubleGate(t *testing.T) {
	r, resources := testRenderer(t, 17)
	t.Cleanup(func() {
		r.device = nil
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	old := testFrame(t, r)
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	oldID := r.Status().LastPresented.Identity
	late := testFrame(t, r)
	if err := r.SetSuspended(true); err != nil {
		t.Fatal(err)
	}
	before := r.scene.terrain.source.Points[8*17+8]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8704)
	if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 8*17 + 8, Before: before, After: after}}}); err != nil {
		t.Fatal(err)
	}
	if packets, err := r.CaptureSceneFrame(engine.RenderFrame{}); err != nil || len(packets) != 0 || r.Status().PresentationPending {
		t.Fatal("显式暂停和正视口等待态没有分开", err)
	}
	if err := r.SetSuspended(false); err != nil {
		t.Fatal(err)
	}
	r.device = recoveryDeviceShape(false)
	view := r.view
	view.Revision++
	view.Width, view.Height = 80, 48
	if err := r.SetView(view); err != nil {
		t.Fatal(err)
	}
	req := recoveryRequest(r, "恢复后新版本")
	if err := r.RequestCapture(req); err != nil {
		t.Fatal(err)
	}
	stale := req
	stale.ID, stale.Revision = "旧作者截图", 1
	if err := r.RequestCapture(stale); !errors.Is(err, ErrConflict) {
		t.Fatal("恢复等待期间接纳了旧作者截图", err)
	}
	frame := engine.RenderFrame{Width: 80, Height: 48}
	for i := 0; i < 3; i++ {
		if packets, err := r.CaptureSceneFrame(frame); err != nil || len(packets) != 0 || r.token != late.Identity.Token {
			t.Fatal("无交换链消耗了恢复帧身份", err, r.token)
		}
	}
	completeTestFrame(r, late)
	presentTestFrame(r, late)
	if r.Status().LastPresented != nil || r.Status().LastError != nil {
		t.Fatal("最小化前旧回调伪装恢复成功")
	}
	if ready, err := presentationDeviceReady(recoveryDeviceShape(true, gpu_types.FormatR8g8b8a8Unorm, gpu_types.FormatB8g8r8a8Unorm)); err != nil || !ready {
		t.Fatal("实际图像格式门未接纳两种原数值UNORM", ready, err)
	}
	// 回到假资源消费入口，以下只证明目录/票据状态机；真正交换链重建另由真实窗口门验证。
	r.device = nil
	prepareTestModel(t, r)
	packets, err := r.CaptureSceneFrame(frame)
	if err != nil || len(packets) != 1 {
		t.Fatal("恢复后不能冻结当前作者包", err, len(packets))
	}
	fresh := packets[0]
	if fresh.Identity.Token <= late.Identity.Token || fresh.Identity.Revision != 2 || fresh.Identity.ViewEpoch != 2 || r.Status().PresentationPending || len(r.pendingRetire) != 0 || len(resources.retired) == 0 || r.captures[req.ID].token != fresh.Identity.Token {
		t.Fatal("恢复帧未绑定新token、作者、视口或正确退休边界", fresh.Identity, r.Status())
	}
	presentTestFrame(r, fresh)
	if s := r.Status(); s.LastPresented != nil || s.LastError != nil {
		t.Fatal("只有呈现门就提前发布恢复成功", s)
	}
	if c, _ := r.CaptureResult(req.ID); c.State != CapturePending || c.Receipt != nil {
		t.Fatal("没有真实完成门却发布了截图", c)
	}
	pixels := make([]byte, 80*48*4)
	pixels[0] = 123
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: fresh.Identity, Submission: 91, Flight: rendering.SceneFlightIdentity{DeviceEpoch: 77, Count: 3, Slot: 2, Submission: 91}, Results: []rendering.SceneReadbackResult{{Image: r.target.color, Width: 80, Height: 48, Tag: captureTag, Format: gpu_types.FormatR8g8b8a8Unorm, Bytes: pixels}}})
	s := r.Status()
	if s.LastPresented == nil || s.LastPresented.Identity.DocID != req.DocID || s.LastPresented.Identity.Scene != oldID.Scene || s.LastPresented.Identity.Token != fresh.Identity.Token || s.LastPresented.Identity.Revision != 2 || s.LastPresented.Identity.CameraRevision != 2 || s.LastPresented.Identity.EnvironmentRevision != req.EnvironmentRevision || s.LastPresented.Width != 80 || s.LastPresented.Height != 48 || s.LastPresented.Submission != 91 || s.LastPresented.DeviceEpoch != 77 || s.LastPresented.CompletedUTC.IsZero() || s.LastPresented.PresentedUTC.IsZero() {
		t.Fatal("恢复双门没有保留完整当前身份", s)
	}
	c, ok := r.CaptureResult(req.ID)
	if !ok || c.State != CaptureCompleted || c.Receipt == nil || *c.Receipt != *s.LastPresented || len(c.RGBA) != len(pixels) || c.RGBA[0] != 123 {
		t.Fatal("恢复读回没有绑定同一完整呈现票据", c)
	}
	pixels[0] = 0
	completeTestFrame(r, late)
	presentTestFrame(r, late)
	if again, _ := r.CaptureResult(req.ID); again.RGBA[0] != 123 || r.Status().LastPresented.Identity != s.LastPresented.Identity {
		t.Fatal("旧回调或外部读回源改写了恢复成功结果")
	}
}

func TestRendererPresentationReadinessKeepsRealErrors(t *testing.T) {
	for _, device := range []*rendering.GPUDevice{nil, {}} {
		if r, err := New(device, 11); !errors.Is(err, ErrInvalidInput) || r != nil {
			t.Fatal("没有真实逻辑设备仍接纳初始化", r, err)
		}
	}
	for _, tc := range []struct {
		name   string
		device *rendering.GPUDevice
		want   error
	}{
		{"逻辑设备丢失", &rendering.GPUDevice{}, ErrInvalidInput},
		{"重建后是sRGB图像", recoveryDeviceShape(true, gpu_types.FormatR8g8b8a8Srgb), ErrUnsupported},
		{"后续图像格式错误", recoveryDeviceShape(true, gpu_types.FormatR8g8b8a8Unorm, gpu_types.FormatR8g8b8a8Srgb), ErrUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := testRenderer(t, 9)
			r.device = tc.device
			if packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); !errors.Is(err, tc.want) || len(packets) != 0 || r.token != 0 || len(r.progress) != 0 {
				t.Fatal("真实错误被暂待吞掉或已冻结错误格式", err, len(packets), r.token)
			}
			s := r.Status()
			if s.LastError == nil || !s.LastError.RecoverRequired || s.LastError.Identity.DocID != "文档一" || s.LastError.Identity.Revision != 1 || s.LastPresented != nil || s.PresentationPending {
				t.Fatal("真实错误没有保留来源和冷恢复要求", s)
			}
			// 模拟就绪门之前刚收到的真实完成错误，暂待更新不能清掉它。
			r.setPresentationPending(true)
			if next := r.Status(); next.LastError == nil || *next.LastError != *s.LastError {
				t.Fatal("暂待覆盖了已有真实错误", next)
			}
			if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: 1, Revision: 2}); err == nil {
				t.Fatal("真实硬错误被当作可继续发布的暂待")
			}
			r.device = nil
			if err := r.Close(); err != nil || r.Status().PresentationPending || !r.Status().Closed {
				t.Fatal("关闭后仍保留待呈现状态", err, r.Status())
			}
		})
	}
	r, _ := testRenderer(t, 9)
	if packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 65, Height: 64}); !errors.Is(err, ErrConflict) || len(packets) != 0 || r.token != 0 || r.Status().PresentationPending {
		t.Fatal("正drawable与视口不匹配被错误吞为暂待", err, len(packets))
	}
}
