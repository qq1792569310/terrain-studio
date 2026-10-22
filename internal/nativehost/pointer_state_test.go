package nativehost

import (
	"testing"

	"terrainstudiokaijuv3/internal/app"
)

func TestNativeInputIdleCancelCannotEndLaterPressed(t *testing.T) {
	var input pointerInput
	input.finish(true, "按下前失焦", 0x8, 0)
	if len(input.queue) != 0 {
		t.Fatal("无手势取消被存成未来会消费的Cancel")
	}
	input.begin(app.PointerSample{X: 10})
	input.move(app.PointerSample{X: 20}, false)
	input.finish(false, "正常松开", 0x202, 0)
	input.finish(true, "正常ReleaseCapture后的通知", 0x215, 0)
	input.begin(app.PointerSample{X: 30})
	events := input.take()
	if len(events) != 4 || events[2].sample.Cancelled || !events[2].sample.Released || events[0].sample.InputID != events[2].sample.InputID || events[3].sample.InputID == events[2].sample.InputID || !input.down {
		t.Fatal("旧取消污染了正常Up或后来的Pressed")
	}
}
func TestNativeInputCancelKeepsPressMoveEndOrderAndReason(t *testing.T) {
	var input pointerInput
	input.begin(app.PointerSample{X: 1})
	input.move(app.PointerSample{X: 2}, false)
	input.finish(true, "真实捕获转移", 0x215, 99)
	input.finish(true, "后续失焦不覆盖首次原因", 0x8, 0)
	input.begin(app.PointerSample{X: 3})
	events := input.take()
	trace := events[0].trace
	if len(events) != 4 || !events[0].sample.Pressed || !events[1].sample.Held || !events[2].sample.Cancelled || !events[3].sample.Pressed || trace.cancelReason != "真实捕获转移" || trace.cancelMessage != 0x215 || trace.cancelCapture != 99 {
		t.Fatal("取消越过按/移、首个原因丢失或新手势没有独立身份")
	}
	if trace.down != 1 || trace.move != 1 || trace.up != 0 || trace.peak != 3 {
		t.Fatal("每手势有界诊断与真实队列不符")
	}
}
func TestNativeInputStationaryFallbackKeepsExistingGesture(t *testing.T) {
	var input pointerInput
	input.begin(app.PointerSample{})
	first := input.take()[0]
	for n := 0; n < 3; n++ {
		input.move(app.PointerSample{X: 10}, true)
		event := input.take()[0]
		if event.sample.Pressed || !event.sample.Held || event.sample.InputID != first.sample.InputID {
			t.Fatal("驻点补采样新造了Pressed或新手势")
		}
	}
	input.finish(false, "正常松开", 0x202, 0)
	end := input.take()[0]
	if end.trace.fallback != 3 || !end.sample.Released || end.sample.Cancelled {
		t.Fatal("补采样计数或正常结束语义丢失")
	}
}
