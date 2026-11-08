package app

import (
	"math"
	"testing"
	"time"

	"kaijuengine.com/platform/hid"
	"terrainstudiokaijuv3/internal/render"
)

func TestControllerNavigationIdleDoesNotPublishCamera(t *testing.T) {
	for _, orbit := range []bool{false, true} {
		name := "平移持按"
		if orbit {
			name = "环绕持按"
		}
		t.Run(name, func(t *testing.T) {
			c := viewportController()
			if err := c.HostState(HostActive, 1707, 869); err != nil {
				t.Fatal(err)
			}
			c.cameraPending = false
			before := c.camera
			mouse := hid.NewMouse()
			mouse.SetPosition(100, 100, 1707, 869)
			button := hid.MouseButtonRight
			if orbit {
				button = hid.MouseButtonLeft
			}
			mouse.SetDown(button)
			mouse.EndUpdate()
			// 重放框架仍报告Held而客户区鼠标没有移动的owner序列，不借此声称实机已采到该状态。
			for n := 0; n < 512; n++ {
				if !mouse.Held(button) {
					t.Fatal("夹具没有保留框架持按状态")
				}
				if err := c.HostState(HostActive, 1707, 869); err != nil {
					t.Fatal(err)
				}
				if err := c.Navigate(0, 0, 0, orbit); err != nil {
					t.Fatal(err)
				}
				mouse.EndUpdate()
				if c.camera != before || c.cameraPending {
					t.Fatal("零位移持按使相机正文漂移或逐帧消耗版本")
				}
			}
		})
	}
}

func TestControllerCameraSameValueDoesNotConsumeRevision(t *testing.T) {
	for _, saturated := range []bool{false, true} {
		name := "普通版本"
		if saturated {
			name = "饱和版本"
		}
		t.Run(name, func(t *testing.T) {
			c := viewportController()
			if saturated {
				c.camera.Revision = ^uint64(0)
			}
			before := c.camera
			for _, pending := range []bool{false, true} {
				c.cameraPending = pending
				candidate := before
				candidate.Revision = before.Revision ^ 17
				for n := 0; n < 64; n++ {
					if err := c.SetCamera(candidate); err != nil || c.camera != before || c.cameraPending != pending {
						t.Fatal("同值相机请求消耗版本、清掉未发布状态或相信了输入版本")
					}
				}
			}
		})
	}
}

func TestControllerNavigationRealMovementStillPublishes(t *testing.T) {
	for _, tc := range []struct {
		name          string
		dx, dy, wheel float64
		orbit         bool
	}{
		{"平移", 24, -12, 0, false},
		{"环绕", 24, -12, 0, true},
		{"滚轮", 0, 0, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := viewportController()
			before := c.camera
			if err := c.Navigate(tc.dx, tc.dy, tc.wheel, tc.orbit); err != nil {
				t.Fatal(err)
			}
			if c.camera.Revision != before.Revision+1 || !c.cameraPending || c.camera.Eye == before.Eye && c.camera.Target == before.Target || c.width != 1280 || c.height != 780 {
				t.Fatal("真实浏览输入被去重吞掉或错误修改视口")
			}
			c.cameraPending = false
			settled := c.camera
			if err := c.Navigate(0, 0, 0, tc.orbit); err != nil || c.camera != settled || c.cameraPending {
				t.Fatal("真实移动结束后相机未稳定")
			}
		})
	}
}

func TestControllerNavigationOrbitDragDirection(t *testing.T) {
	const tolerance = 1e-9
	// 夹具相机位于目标正南，右拖向西环绕，下拖升高，上拖降低。
	for _, tc := range []struct {
		name                  string
		dx, dy                float64
		movingAxis, fixedAxis int
		increases             bool
	}{
		{"向右拖拽", 24, 0, 0, 2, false},
		{"向下拖拽", 0, 24, 2, 0, true},
		{"向上拖拽", 0, -24, 2, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := viewportController()
			before := c.camera
			if err := c.Navigate(tc.dx, tc.dy, 0, true); err != nil {
				t.Fatal(err)
			}
			after := c.camera
			delta := after.Eye[tc.movingAxis] - before.Eye[tc.movingAxis]
			if tc.increases && delta <= 0 || !tc.increases && delta >= 0 || math.Abs(after.Eye[tc.fixedAxis]-before.Eye[tc.fixedAxis]) > tolerance {
				t.Fatalf("环绕方向错误，眼点从 %v 变为 %v", before.Eye, after.Eye)
			}
			if after.Target != before.Target || math.Abs(length(sub(after.Eye, after.Target))-length(sub(before.Eye, before.Target))) > tolerance {
				t.Fatalf("环绕改变了目标或半径，变更前 %+v，变更后 %+v", before, after)
			}
		})
	}
}

func TestControllerNavigationStableViewAllowsStrictFrameRecovery(t *testing.T) {
	c := viewportController()
	if err := c.HostState(HostActive, 1707, 869); err != nil {
		t.Fatal(err)
	}
	view, err := c.camera.View(c.width, c.height)
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 128; n++ {
		if err := c.Navigate(0, 0, 0, true); err != nil {
			t.Fatal(err)
		}
	}
	if c.camera.Revision != view.Revision {
		t.Fatal("静止帧永久领先已发布View")
	}
	old := &render.FrameError{Stage: "presentation", Identity: render.FrameIdentity{DocID: "doc", Scene: 1, Token: 1137, Revision: 1, View: 1, ViewEpoch: 1, CameraRevision: 2, EnvironmentRevision: 1}, Message: "宿主未成功呈现此帧"}
	original := *old
	status := render.Status{DocID: "doc", Scene: 1, AppliedRevision: 1, DesiredSimulationRevision: 1, EnvironmentRevision: 1, View: view, LastToken: 36002, LastError: old,
		LastPresented: &render.Receipt{Identity: render.FrameIdentity{DocID: "doc", Scene: 1, Token: 36002, Revision: 1, View: 1, ViewEpoch: 2, CameraRevision: view.Revision, EnvironmentRevision: 1, SimulationRevision: 1, SampleSerial: 5}, Submission: 36002, DeviceEpoch: 1, FlightCount: 3, Width: 1707, Height: 869, CompletedUTC: time.Unix(2, 0).UTC(), PresentedUTC: time.Unix(3, 0).UTC()}}
	if currentRenderError(status) != nil || status.LastError != old || *old != original {
		t.Fatal("稳定新身份的双门票据不能降级旧非致命帧错，或抹掉了原记录")
	}
	status.LastPresented.Identity.CameraRevision--
	if currentRenderError(status) == nil {
		t.Fatal("相机未匹配的旧票据被当作恢复")
	}
	status.LastPresented.Identity.CameraRevision++
	old.Identity.Token = 0
	if currentRenderError(status) == nil {
		t.Fatal("本次修复放宽了未知Token0错误")
	}
}

func TestControllerNavigationPresentedViewLatch(t *testing.T) {
	// 沿真实Navigate/HostState及owner接纳函数，只提供FrameStatus边界值，不模拟GPU呈现。
	presented := func(s render.Status) *render.Receipt {
		return &render.Receipt{Identity: render.FrameIdentity{DocID: s.DocID, Scene: s.Scene, Revision: 7, Token: 10,
			View: 1, ViewEpoch: 1, CameraRevision: s.View.Revision, SimulationRevision: 1, SampleSerial: 9},
			Submission: 10, DeviceEpoch: 1, FlightCount: 3, Width: s.View.Width, Height: s.View.Height,
			CompletedUTC: time.Unix(2, 0), PresentedUTC: time.Unix(3, 0)}
	}
	t.Run("连续输入保当前View且呈现后取最新", func(t *testing.T) {
		c := viewportController()
		view, err := c.camera.View(c.width, c.height)
		if err != nil {
			t.Fatal(err)
		}
		status := render.Status{DocID: "doc", Scene: 4, View: view}
		for n := 0; n < 32; n++ {
			if err := c.Navigate(3, 1, 0, true); err != nil {
				t.Fatal(err)
			}
			if n%8 == 0 {
				if err := c.Navigate(0, 0, 1, false); err != nil {
					t.Fatal(err)
				}
			}
			desired := c.camera
			// 前段维护刚使scope ready也不能替代本View的实际呈现。
			status.TerrainScope.ScopePending = n%2 == 0
			if _, _, _, accepted := c.takeCameraForView(status); accepted || !c.cameraPending || c.camera != desired || status.View != view {
				t.Fatal("未呈现的当前View被连续意图替换，或累计输入丢失")
			}
		}
		latest := c.camera
		status.LastPresented = presented(status)
		camera, w, h, accepted := c.takeCameraForView(status)
		if !accepted || camera != latest || c.cameraPending || w != 1280 || h != 780 {
			t.Fatal("实际呈现后没有接纳最新累计意图")
		}
		status.View, err = camera.View(w, h)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Navigate(5, -2, 0, false); err != nil {
			t.Fatal(err)
		}
		latest = c.camera
		if _, _, _, accepted := c.takeCameraForView(status); accepted || !c.cameraPending {
			t.Fatal("上个View的回执重复解锁下一View")
		}
		status.LastPresented = presented(status)
		if camera, _, _, accepted := c.takeCameraForView(status); !accepted || camera != latest || c.cameraPending {
			t.Fatal("下一次真实呈现未交付后续平移")
		}
		if c.jobs["pending"].Status != "author_committed" || c.jobs["pending"].Receipt != nil {
			t.Fatal("导航接纳冒充作者目标完成")
		}
	})
	t.Run("只认当前View的同源已呈现回执", func(t *testing.T) {
		c := viewportController()
		view, err := c.camera.View(c.width, c.height)
		if err != nil {
			t.Fatal(err)
		}
		status := render.Status{DocID: "doc", Scene: 4, View: view}
		if err := c.Navigate(3, 1, 0, true); err != nil {
			t.Fatal(err)
		}
		for _, change := range []func(*render.Receipt){
			func(r *render.Receipt) { r.Identity.DocID = "old" },
			func(r *render.Receipt) { r.Identity.Scene-- },
			func(r *render.Receipt) { r.Identity.CameraRevision-- },
			func(r *render.Receipt) { r.Width-- },
		} {
			status.LastPresented = presented(status)
			change(status.LastPresented)
			if _, _, _, accepted := c.takeCameraForView(status); accepted || !c.cameraPending {
				t.Fatal("旧来源或旧尺寸回执打开了导航门")
			}
		}
	})
	t.Run("首个View恢复同View与尺寸变化可进入", func(t *testing.T) {
		c := viewportController()
		if err := c.Navigate(2, 1, 0, true); err != nil {
			t.Fatal(err)
		}
		camera, w, h, accepted := c.takeCameraForView(render.Status{})
		if !accepted || c.cameraPending {
			t.Fatal("首个View错误等待不存在的回执")
		}
		view, err := camera.View(w, h)
		if err != nil {
			t.Fatal(err)
		}
		status := render.Status{DocID: "doc", Scene: 5, View: view}
		if err := c.HostState(HostSuspended, 0, 0); err != nil {
			t.Fatal(err)
		}
		if _, _, _, accepted := c.takeCameraForView(status); accepted || !c.cameraPending {
			t.Fatal("挂起时消费了待办相机")
		}
		if err := c.HostState(HostActive, w, h); err != nil {
			t.Fatal(err)
		}
		if camera, _, _, accepted := c.takeCameraForView(status); !accepted || camera.Revision != view.Revision || c.cameraPending {
			t.Fatal("恢复同View被空回执永久阻挡")
		}
		if err := c.Navigate(2, 1, 0, true); err != nil {
			t.Fatal(err)
		}
		if _, _, _, accepted := c.takeCameraForView(status); accepted {
			t.Fatal("同尺寸新导航未等恢复后的View呈现")
		}
		if err := c.HostState(HostActive, 1920, 1080); err != nil {
			t.Fatal(err)
		}
		camera, w, h, accepted = c.takeCameraForView(status)
		if !accepted || camera != c.camera || w != 1920 || h != 1080 || c.cameraPending {
			t.Fatal("尺寸变化被旧View未呈现阻挡")
		}
	})
}
