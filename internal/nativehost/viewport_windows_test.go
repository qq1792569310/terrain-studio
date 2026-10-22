package nativehost

import (
	"testing"

	"terrainstudiokaijuv3/internal/app"
)

func TestNativeInputResizeCallbacksDeferViewportPublication(t *testing.T) {
	c := &app.Controller{}
	if err := c.SetCamera(app.Camera{Eye: [3]float64{0, -512, 512}, Target: [3]float64{0, 0, 0}, FOV: .8, Near: 1, Far: 12000}); err != nil {
		t.Fatal(err)
	}
	if err := c.HostState(app.HostActive, 1280, 780); err != nil {
		t.Fatal(err)
	}
	before := c.State()
	// 空HWND不会创建窗口；回调即使无法读取客户区，也不能发布第二套尺寸或生命周期。
	u := &windowUI{c: c}
	u.inputMessage(0x231, 0, 0)
	u.inputMessage(wmSize, 0, 0)
	u.inputMessage(0x232, 0, 0)
	after := c.State()
	if u.resizing || after.Camera != before.Camera || after.HostLifecycle != before.HostLifecycle {
		t.Fatal("原生消息回调越过owner帧发布了客户区状态")
	}
	state, width, height := ownerViewport(app.HostActive, 1707, 869)
	if err := c.HostState(state, width, height); err != nil {
		t.Fatal(err)
	}
	if got := c.State(); got.Camera.Revision != before.Camera.Revision+1 {
		t.Fatal("统一drawable发布未推进一代")
	}
	for n := 0; n < 128; n++ {
		// 原生客户区回调和稳定drawable交替出现，也只消费一次新投影版本。
		u.inputMessage(wmSize, 0, 0)
		state, width, height = ownerViewport(app.HostActive, 1707, 869)
		if err := c.HostState(state, width, height); err != nil {
			t.Fatal(err)
		}
	}
	if got := c.State(); got.Camera.Revision != before.Camera.Revision+1 {
		t.Fatal("两个尺寸来源交替回写造成相机循环")
	}
}

func TestNativeUIOwnerViewportUsesDrawableAndLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name   string
		state  app.HostLifecycle
		w, h   int32
		result app.HostLifecycle
	}{
		{"正尺寸", app.HostActive, 1707, 869, app.HostActive},
		{"调整中保真实尺寸", app.HostResizing, 1707, 869, app.HostResizing},
		{"最小化仍留正缓存", app.HostSuspended, 1280, 780, app.HostSuspended},
		{"零尺寸", app.HostActive, 0, 0, app.HostSuspended},
		{"单轴零尺寸", app.HostResizing, 1707, 0, app.HostSuspended},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state, width, height := ownerViewport(tc.state, tc.w, tc.h)
			if state != tc.result || width != int(tc.w) || height != int(tc.h) {
				t.Fatal("未使用真实drawable或错误恢复了暂停状态")
			}
		})
	}
}
