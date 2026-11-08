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
