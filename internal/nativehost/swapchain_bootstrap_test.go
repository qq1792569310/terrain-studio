package nativehost

import (
	"errors"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/app"
)

func TestNativeUIBootstrapDoesNotRebuildMinimizedOrSpinOnEmptyChain(t *testing.T) {
	var gate swapchainBootstrap
	now := time.Unix(100, 0)
	calls := 0
	valid := false
	remake := func() error { calls++; return nil }
	if gate.step(now, false, func() bool { return valid }, remake) != nil || calls != 0 {
		t.Fatal("最小化时仍重建交换链")
	}
	if gate.step(now, true, func() bool { return valid }, remake) == nil || !gate.Pending || calls != 1 {
		t.Fatal("FW返回nil但图像仍空被当成恢复")
	}
	for n := 0; n < 1000; n++ {
		gate.step(now.Add(time.Millisecond), true, func() bool { return valid }, remake)
	}
	if calls != 1 {
		t.Fatal("失败每owner帧重新创建，没有退避")
	}
	valid = true
	gate.step(now.Add(2*time.Millisecond), true, func() bool { return valid }, remake)
	if gate.Pending || calls != 1 {
		t.Fatal("外部真正恢复后仍等待或重建健康交换链")
	}
}

func TestNativeUIIdleWaitOnlyDuringPausedOrPendingFrames(t *testing.T) {
	if ownerIdleDelay(app.HostActive, false) != 0 {
		t.Fatal("普通可呈现帧被额外限制")
	}
	for _, state := range []app.HostLifecycle{app.HostSuspended, app.HostResizing, app.HostActive} {
		delay := ownerIdleDelay(state, state == app.HostActive)
		if delay < time.Millisecond || delay > 16*time.Millisecond {
			t.Fatal("空链/暂停路径未等待或阻塞窗口过久")
		}
	}
}
func TestNativeUIBootstrapRetriesActualFailureAndChecksPostcondition(t *testing.T) {
	var gate swapchainBootstrap
	now := time.Unix(200, 0)
	valid, calls := false, 0
	remake := func() error {
		calls++
		if calls == 1 {
			return errors.New("真实创建失败")
		}
		valid = true
		return nil
	}
	if gate.step(now, true, func() bool { return valid }, remake) == nil {
		t.Fatal("真实错误被隐藏")
	}
	if err := gate.step(now.Add(time.Second), true, func() bool { return valid }, remake); err != nil || !valid || gate.Pending || calls != 2 {
		t.Fatal("恢复后没有核真实valid/图像后置条件", err)
	}
}
