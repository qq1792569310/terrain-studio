package render

import (
	"errors"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

// 冷开首帧宿主未呈现：同Scene更晚的帧完成并呈现后，Status不再报这条非致命错误；更早的帧不清，冷恢复原因保留。
func TestPresentationFailureClearedByLaterPresentedFrame(t *testing.T) {
	r, _ := testRenderer(t, 5)
	defer r.Close()
	frames := make([]rendering.SceneFramePacket, 5)
	for n := range frames {
		frames[n] = testFrame(t, r)
		defer frames[n].Lease.Release()
		completeTestFrame(r, frames[n])
	}
	present := func(p rendering.SceneFramePacket, ok bool, err error) {
		r.SceneFramePresented(engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{p}, SceneError: err}, ok)
	}
	present(frames[1], false, nil)
	if e := r.Status().LastError; e == nil || e.Stage != "presentation" || e.RecoverRequired || e.Identity.Token != frames[1].Identity.Token {
		t.Fatal("未呈现没有记录", e)
	}
	present(frames[0], true, nil)
	if r.Status().LastError == nil {
		t.Fatal("更早的帧呈现清了后来的失败")
	}
	present(frames[2], true, nil)
	if s := r.Status(); s.LastError != nil || s.LastPresented == nil || s.LastPresented.Identity.Token != frames[2].Identity.Token {
		t.Fatal("后续帧成功呈现后仍报未呈现", s.LastError)
	}
	present(frames[3], true, errors.New("录制失败"))
	present(frames[4], true, nil)
	if e := r.Status().LastError; e == nil || !e.RecoverRequired || e.Identity.Token != frames[3].Identity.Token {
		t.Fatal("冷恢复原因被后续成功帧清除", e)
	}
}
