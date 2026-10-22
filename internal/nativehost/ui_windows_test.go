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
	title := windowTitle(s, nil, "")
	for _, part := range []string{"[升高]", "未保存", "后台准备", "map.w3x"} {
		if !strings.Contains(title, part) {
			t.Fatalf("可见标题缺少%s：%s", part, title)
		}
	}
	s.Loading = false
	s.LastError = "画面需要冷恢复：设备失败"
	failed := &app.Job{Status: "failed", Error: "作者CAS失败"}
	title = windowTitle(s, failed, "")
	if !strings.Contains(title, "需要冷恢复") || !strings.Contains(title, "作者CAS失败") {
		t.Fatal("GPU/作者失败被状态标题覆盖")
	}
	s.LastError = ""
	s.Tool = "place"
	s.Document.Dirty = false
	s.Stage = "已打开地图"
	title = windowTitle(s, &app.Job{Status: "completed"}, "")
	if strings.Contains(title, "操作失败") || strings.Contains(title, "未保存") || !strings.Contains(title, "[摆放]") {
		t.Fatal("正常状态仍冒旧错误或工具丢失")
	}
}
