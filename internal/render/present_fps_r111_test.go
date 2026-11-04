package render

import (
	"errors"
	"math"
	"testing"
	"time"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

func TestR111RendererPresentedFPS(t *testing.T) {
	t.Run("每宿主一次且独立完成与姿态", func(t *testing.T) {
		r, _ := testRenderer(t, 5)
		defer r.Close()
		p, q := testFrame(t, r), testFrame(t, r)
		defer p.Lease.Release()
		defer q.Lease.Release()
		completeTestFrame(r, p)
		completeTestFrame(r, q)
		if r.Status().PresentedFrames != 0 {
			t.Fatal("GPU完成被冒作成功Present")
		}
		host := engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{p, q}}
		r.SceneFramePresented(host, true)
		if s := r.Status(); s.PresentedFrames != 1 || s.RenderFPS != 0 || s.LastPresented == nil || s.LastPresented.Identity.Token != q.Identity.Token || s.LastPresented.CompletedUTC.IsZero() || s.LastPresented.PresentedUTC.IsZero() || len(r.progress) != 0 {
			t.Fatal("多packet重复计帧／首样本非零或原双门回执改变", s)
		}
		// 同姿态且progress已经消费；另一次真实宿主成功回调仍必须计帧。
		r.SceneFramePresented(host, true)
		if s := r.Status(); s.PresentedFrames != 2 || s.LastPresented.Identity.Token != q.Identity.Token {
			t.Fatal("按token／姿态／回执finish去重了真实Present", s)
		}
		foreign := p
		foreign.Identity.Scene++
		for _, c := range []struct {
			frame engine.RenderFrame
			ok    bool
		}{
			{host, false},
			{engine.RenderFrame{ScenePackets: host.ScenePackets, SceneError: errors.New("本次录制失败")}, true},
			{engine.RenderFrame{}, true},
			{engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{foreign}}, true},
		} {
			r.SceneFramePresented(c.frame, c.ok)
		}
		completeTestFrame(r, p)
		if s := r.Status(); s.PresentedFrames != 2 || s.LastPresented.Identity.Token != q.Identity.Token {
			t.Fatal("失败／无本scene包／完成回调推进了计数或旧回执", s)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		r.SceneFramePresented(host, true)
		if s := r.Status(); s.PresentedFrames != 2 || s.RenderFPS != 0 {
			t.Fatal("Close清累计或迟到回调继续计帧", s)
		}
	})

	t.Run("真实单调区间查询不推进与恢复", func(t *testing.T) {
		r, _ := testRenderer(t, 5)
		defer r.Close()
		p := testFrame(t, r)
		defer p.Lease.Release()
		host := engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{p}}
		r.SceneFramePresented(host, true)
		// 仅沿已有私有时间正文放置已过间隔；回调仍读真实单调时钟，不sleep或注入clock。
		start := time.Now().Add(-2 * time.Second)
		r.presentSampleAt, r.presentSampleBase = start, 0
		before := time.Now()
		r.SceneFramePresented(host, true)
		after := time.Now()
		fps := r.status.RenderFPS
		low, high := 2/after.Sub(start).Seconds(), 2/before.Sub(start).Seconds()
		if r.status.PresentedFrames != 2 || fps < low || fps > high || math.IsNaN(fps) || math.IsInf(fps, 0) || r.presentSampleBase != 2 {
			t.Fatal("未按真实间隔内的累计差采样", fps, low, high, r.status.PresentedFrames)
		}
		at, base, last := r.presentSampleAt, r.presentSampleBase, r.lastPresentAt
		for range 3 {
			r.Status()
			r.FrameStatus()
		}
		if r.status.PresentedFrames != 2 || r.presentSampleAt != at || r.presentSampleBase != base || r.lastPresentAt != last || r.status.RenderFPS != fps {
			t.Fatal("Status查询改变累计、采样或末次Present")
		}
		r.lastPresentAt = time.Now().Add(-2 * time.Second)
		if s, f := r.Status(), r.FrameStatus(); s.RenderFPS != 0 || f.RenderFPS != 0 || s.PresentedFrames != 2 || r.status.RenderFPS != fps || r.presentSampleAt != at || r.presentSampleBase != base {
			t.Fatal("停绘值未过期或查询清了真实正文", s.RenderFPS, f.RenderFPS)
		}
		if err := r.SetSuspended(true); err != nil {
			t.Fatal(err)
		}
		if s := r.Status(); s.RenderFPS != 0 || s.PresentedFrames != 2 {
			t.Fatal("暂停未归零或清累计", s)
		}
		if err := r.SetSuspended(false); err != nil {
			t.Fatal(err)
		}
		r.SceneFramePresented(host, true)
		if s := r.Status(); s.RenderFPS != 0 || s.PresentedFrames != 3 || r.presentSampleBase != 3 {
			t.Fatal("恢复首帧挂停绘前FPS或累计重置", s)
		}
		r.setPresentationPending(true)
		if s := r.Status(); s.RenderFPS != 0 || s.PresentedFrames != 3 {
			t.Fatal("交换链待就绪未归零或清累计", s)
		}
		r.setPresentationPending(false)
		r.SceneFramePresented(host, true)
		if s := r.Status(); s.RenderFPS != 0 || s.PresentedFrames != 4 || r.presentSampleBase != 4 {
			t.Fatal("交换链恢复首样本不独立", s)
		}
		fresh := newRenderer(newFakeResources(), r.sceneID+1)
		defer fresh.Close()
		if s := fresh.Status(); s.RenderFPS != 0 || s.PresentedFrames != 0 || s.Scene == r.Status().Scene {
			t.Fatal("新renderer／Scene继承旧累计", s)
		}
	})
}
