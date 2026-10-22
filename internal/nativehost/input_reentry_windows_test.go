package nativehost

import (
	"testing"

	"terrainstudiokaijuv3/internal/app"
)

func TestNativeInputCaptureReentryCannotOvertakePressOrNormalUp(t *testing.T) {
	u := &windowUI{c: &app.Controller{}, hwnd: 7}
	u.captureSet = func() {}
	u.captureRelease = func() { u.inputMessage(0x215, 0, 0) }
	u.inputMessage(0x201, 1, 10)
	u.inputMessage(0x200, 1, 20)
	u.inputMessage(0x202, 0, 20)
	u.inputMessage(0x8, 0, 0)
	events := u.input.take()
	if len(events) != 3 || !events[0].sample.Pressed || !events[2].sample.Released || events[2].sample.Cancelled || events[2].trace.cancelReason != "" {
		t.Fatal("正常Up中的同步CaptureChanged或后来失焦污染了旧队列")
	}
	// 真实capture丢失允许同步发生在SetCapture中，先前Pressed仍必须排在Cancel之前。
	u.captureSet = func() { u.inputMessage(0x215, 0, 99) }
	u.inputMessage(0x201, 1, 30)
	events = u.input.take()
	if len(events) != 2 || !events[0].sample.Pressed || !events[1].sample.Cancelled || events[1].trace.cancelCapture != 99 || u.input.down {
		t.Fatal("capture重入直接End或忽略了真实取消")
	}
}
func TestNativeInputMenuBarrierPreservesAlreadyQueuedPointer(t *testing.T) {
	u := &windowUI{c: &app.Controller{}, hwnd: 7, captureSet: func() {}, captureRelease: func() {}}
	u.inputMessage(0x201, 1, 10)
	u.queueCommand(menuUndo)
	u.inputMessage(0x201, 1, 20)
	queue := u.input.take()
	if len(queue) != 2 || !queue[0].sample.Pressed || !queue[1].sample.Released || queue[1].sample.Cancelled || len(u.commands) != 1 || !u.inputBarrier {
		t.Fatal("菜单越过旧Pressed执行End，或屏障后输入被套用旧工具")
	}
}
