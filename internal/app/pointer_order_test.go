package app

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func pointerController() *Controller {
	return &Controller{ctx: context.Background(), generation: 1, queue: make(chan work, 64), jobs: map[string]Job{}, goals: map[string]frameGoal{}, lifecycle: HostActive, tool: "raise", camera: Camera{Revision: 9}, brush: BrushSettings{Size: 2, Shape: editdoc.BrushCircle}, prepared: &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc"}, Rules: editdoc.BrushRules{ID: "rules"}}}
}
func TestControllerPointerQueueKeepsStampBeforeNormalEnd(t *testing.T) {
	c := pointerController()
	for n := 0; n < 3; n++ {
		s := PointerSample{InputID: 7, DocID: "doc", CameraRevision: 9, Pressed: n == 0, Held: true, hit: true, tool: "raise", world: [3]float64{float64(n), 4, 0}}
		if err := c.Pointer(s); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Pointer(PointerSample{InputID: 6, Cancelled: true}); err != nil || c.gesture == nil {
		t.Fatal("旧手势取消结束了新手势")
	}
	if err := c.Pointer(PointerSample{InputID: 7, Released: true}); err != nil {
		t.Fatal(err)
	}
	if len(c.queue) != 5 || c.gesture != nil {
		t.Fatal("正常放开丢序号或没有结束")
	}
	for n, action := range []string{"brush.begin", "brush.stamp", "brush.stamp", "brush.stamp", "brush.end"} {
		w := <-c.queue
		if w.command.Action != action || w.command.pointerInput != 7 {
			t.Fatal("作者队列顺序或本机手势身份丢失")
		}
		if action == "brush.stamp" && w.command.BrushStamp.Sequence != uint64(n) {
			t.Fatal("连续stamp序号不连续")
		}
		if action == "brush.end" && (w.command.BrushEnd.Cancelled || w.command.BrushEnd.LastSequence != 3) {
			t.Fatal("正常Up变成取消，或End超越已有stamp")
		}
	}
}
func TestControllerPointerRealCancelKeepsQueuedEditsAndRejectsLateEnd(t *testing.T) {
	c := pointerController()
	first := PointerSample{InputID: 1, DocID: "doc", CameraRevision: 9, Pressed: true, Held: true, hit: true, tool: "raise"}
	if err := c.Pointer(first); err != nil {
		t.Fatal(err)
	}
	if err := c.Pointer(PointerSample{InputID: 1, Cancelled: true}); err != nil {
		t.Fatal(err)
	}
	first.InputID = 2
	if err := c.Pointer(first); err != nil {
		t.Fatal(err)
	}
	if err := c.Pointer(PointerSample{InputID: 1, Released: true}); err != nil || c.gesture == nil || c.gesture.InputID != 2 {
		t.Fatal("迟到旧Up结束了新按下")
	}
	for n, action := range []string{"brush.begin", "brush.stamp", "brush.end", "brush.begin", "brush.stamp"} {
		w := <-c.queue
		if w.command.Action != action || n == 2 && !w.command.BrushEnd.Cancelled {
			t.Fatal("真实取消丢失或撤掉了已经排队的作者修改")
		}
	}
}
