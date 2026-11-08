package nativehost

import (
	"runtime"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"terrainstudiokaijuv3/internal/app"
)

func TestNativeUIOwnerFramesStaySerialAfterLoadFailure(t *testing.T) {
	queue := []func(){}
	closed, ticks, depth, deepest := false, 0, 0, 0
	state := app.Snapshot{Stage: "等待打开地图", Tool: "browse"}
	titles := []string{}
	startOwnerFrames(func(next func()) { queue = append(queue, next) }, 7, func() uint32 { return 7 }, func() bool { return closed }, func() {
		depth++
		deepest = max(deepest, depth)
		ticks++
		titles = append(titles, windowTitle(state, nil, "", ""))
		depth--
	}, func(err error) { t.Fatal(err) })
	if ticks != 0 || len(queue) != 1 {
		t.Fatal("注册调度时内联跑了窗口/GPU工作")
	}
	for n := 0; n < 3; n++ {
		if len(queue) != 1 {
			t.Fatal("每帧重复排了多个owner入口")
		}
		next := queue[0]
		queue = queue[1:]
		if n == 1 {
			state.Stage, state.LastError = "打开失败", "原纹理解码失败"
		}
		next()
	}
	if ticks != 3 || deepest != 1 || !strings.Contains(titles[1], "原纹理解码失败") || !strings.Contains(titles[2], "原纹理解码失败") {
		t.Fatal("空文档加载失败停止了UI刷新，或owner回调发生递归")
	}
	closed = true
	next := queue[0]
	queue = queue[1:]
	next()
	if ticks != 3 || len(queue) != 0 {
		t.Fatal("关闭后仍续排或访问窗口")
	}
}

func TestNativeUIOwnerFramesRejectRealWorkerThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	owner := windows.GetCurrentThreadId()
	for _, warm := range []bool{false, true} {
		queue := []func(){}
		ticks := 0
		errors := make(chan error, 1)
		startOwnerFrames(func(next func()) { queue = append(queue, next) }, owner, windows.GetCurrentThreadId, func() bool { return false }, func() {
			if windows.GetCurrentThreadId() != owner {
				t.Error("Win32/GPU工作进入后台worker")
			}
			ticks++
		}, func(err error) { errors <- err })
		expected := 0
		if warm {
			first := queue[0]
			queue = queue[1:]
			first()
			expected = 1
			if ticks != 1 || len(queue) != 1 {
				t.Fatal("真实owner首调度失败")
			}
		}
		wrong := queue[0]
		queue = queue[1:]
		done := make(chan struct{})
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			defer close(done)
			if windows.GetCurrentThreadId() == owner {
				t.Error("夹具没有独立OS线程")
				return
			}
			wrong()
		}()
		<-done
		select {
		case err := <-errors:
			if !strings.Contains(err.Error(), "owner线程") {
				t.Fatal(err)
			}
		default:
			t.Fatal("错误worker未被owner门拒绝")
		}
		if ticks != expected || len(queue) != 0 {
			t.Fatal("拒绝后仍执行UI/GPU或续排回调")
		}
	}
}
