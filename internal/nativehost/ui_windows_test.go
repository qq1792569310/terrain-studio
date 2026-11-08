package nativehost

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestNativeUIOwnedPumpIsBoundedAndScoped(t *testing.T) {
	calls, delivered := 0, 0
	count := drainOwnedMessages(func() uintptr { return 42 }, func(hwnd uintptr) (windowMessage, bool) {
		if hwnd != 42 {
			t.Fatal("消息泵读取了主窗口/其它窗口")
		}
		calls++
		return windowMessage{Window: 43, Message: 0xf}, true
	}, func(message windowMessage) {
		if message.Window != 43 {
			t.Fatal("子控件消息被替换")
		}
		delivered++
	}, func(int32) { t.Fatal("普通消息产生退出") })
	if calls != 32 || delivered != 32 || count != 32 {
		t.Fatalf("无限队列没有按每次32条停止：%d/%d/%d", calls, delivered, count)
	}
}

func TestNativeUIOwnedPumpStopsAfterCloseAndPreservesQuit(t *testing.T) {
	t.Run("关闭后立即停", func(t *testing.T) {
		hwnd := uintptr(42)
		calls := 0
		count := drainOwnedMessages(func() uintptr { return hwnd }, func(uintptr) (windowMessage, bool) {
			calls++
			return windowMessage{Window: hwnd, Message: wmClose}, true
		}, func(windowMessage) { hwnd = 0 }, func(int32) { t.Fatal("错误退出") })
		if calls != 1 || count != 1 {
			t.Fatal("关闭后仍读取失效句柄")
		}
	})
	t.Run("归还WM_QUIT", func(t *testing.T) {
		calls, exit := 0, int32(-1)
		drainOwnedMessages(func() uintptr { return 42 }, func(uintptr) (windowMessage, bool) { calls++; return windowMessage{Message: wmQuit, WParam: 9}, true }, func(windowMessage) { t.Fatal("退出消息被派给控件") }, func(code int32) { exit = code })
		if calls != 1 || exit != 9 {
			t.Fatal("WM_QUIT被吞或无限重取")
		}
	})
}

func TestNativeUITitleKeepsToolStateAndFailures(t *testing.T) {
	s := app.Snapshot{Tool: "raise", Loading: true, Stage: "准备地表", Document: editdoc.State{Dirty: true, SourcePath: "map.w3x"}}
	title := windowTitle(s, nil, "", "")
	for _, part := range []string{"[升高]", "未保存", "后台准备", "map.w3x"} {
		if !strings.Contains(title, part) {
			t.Fatalf("可见标题缺少%s：%s", part, title)
		}
	}
	s.Loading = false
	s.LastError = "画面需要冷恢复：设备失败"
	failed := &app.Job{Status: "failed", Error: "作者CAS失败"}
	title = windowTitle(s, failed, "", "")
	if !strings.Contains(title, "需要冷恢复") || !strings.Contains(title, "作者CAS失败") {
		t.Fatal("GPU/作者失败被状态标题覆盖")
	}
	s.LastError = ""
	s.Tool = "place"
	s.Document.Dirty = false
	s.Stage = "已打开地图"
	title = windowTitle(s, &app.Job{Status: "completed"}, "", "")
	if strings.Contains(title, "操作失败") || strings.Contains(title, "未保存") || !strings.Contains(title, "[摆放]") {
		t.Fatal("正常状态仍冒旧错误或工具丢失")
	}
}

func TestNativeUITitleRenderFPS(t *testing.T) {
	s := app.Snapshot{Tool: "raise", Loading: true, Stage: "准备地表", Document: editdoc.State{Dirty: true, SourcePath: "map.w3x"}}
	const address = "http://127.0.0.1:49371"
	for _, tc := range []struct {
		name string
		fps  float64
		want string
	}{
		{"实际采样", 59.94, "59.9"},
		{"采样清零", 0, "0.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.Render.RenderFPS = tc.fps
			title := windowTitle(s, nil, "", address)
			prefix := "地形工作室 V3 " + app.Version + " | FPS " + tc.want + " | MCP " + address + " [升高]"
			if !strings.HasPrefix(title, prefix) || strings.Count(title, "FPS ") != 1 || strings.Count(title, "MCP ") != 1 {
				t.Fatalf("标题未保当前FPS及实际MCP地址：%s", title)
			}
			for _, part := range []string{"未保存", "后台准备：准备地表", "map.w3x"} {
				if !strings.Contains(title, part) {
					t.Fatalf("FPS标题覆盖原状态%s：%s", part, title)
				}
			}
		})
	}
	if title := windowTitle(s, nil, "", ""); strings.Contains(title, "MCP ") {
		t.Fatalf("未提供服务地址时显示了虚构端口：%s", title)
	}
}

func TestNativeUIBrushAndSuspensionRemainVisible(t *testing.T) {
	s := app.Snapshot{Tool: "smooth", Brush: app.BrushSettings{Size: 6, Shape: editdoc.BrushSquare}, HostLifecycle: app.HostSuspended, Document: editdoc.State{Dirty: true}}
	job := &app.Job{Status: "author_committed"}
	title := windowTitle(s, job, "", "")
	for _, text := range []string{"[平滑]", "方形6", "窗口暂停", "未保存", "等待画面"} {
		if !strings.Contains(title, text) {
			t.Fatalf("暂停/笔刷状态被覆盖：%s", title)
		}
	}
	s.HostLifecycle = app.HostResizing
	s.LastError = "设备失效，需要冷恢复"
	title = windowTitle(s, job, "", "")
	if !strings.Contains(title, "调整窗口") || !strings.Contains(title, "设备失效") {
		t.Fatal("交互resize掩盖了真实GPU失败")
	}
}

func TestNativeInputPreservesPointerEdgesAndQueueBound(t *testing.T) {
	// 把原始Win32捕获坐标/Shift送入生产解码；负数不能绕成图右边的大数。
	l := uintptr(uint32(0xfff6) | uint32(20)<<16)
	for n, message := range []uintptr{0x201, 0x200, 0x202} {
		x, y, pressed, held, released, shift := pointerMessage(message, 4, l)
		if x != -10 || y != 20 || !shift || pressed != (n == 0) || released != (n == 2) || held != (n != 2) {
			t.Fatal("按/移/放或有符号坐标/修饰键丢失")
		}
	}
	var input pointerInput
	input.begin(app.PointerSample{X: 0})
	input.move(app.PointerSample{X: 1}, false)
	input.finish(false, "正常松开", 0x202, 0)
	queue := input.take()
	if !queue[0].sample.Pressed || queue[1].sample.Released || !queue[2].sample.Released || queue[2].sample.Cancelled {
		t.Fatal("输入边沿顺序改变")
	}
	input.begin(app.PointerSample{X: 0})
	for len(input.queue) < 63 {
		input.move(app.PointerSample{X: float64(len(input.queue))}, false)
	}
	accepted := input.move(app.PointerSample{X: 999}, false)
	full := input.take()
	if accepted || len(full) != 64 || full[62].sample.X != 62 || !full[0].sample.Pressed || !full[63].sample.Cancelled || input.down {
		t.Fatal("积压静默丢中间输入或占用取消预留位")
	}
}
