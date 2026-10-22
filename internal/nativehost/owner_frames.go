package nativehost

import "fmt"

// post必须是Host.RunNextFrame这类owner队列，不能是ConcurrentUpdater或goroutine。
// 每次回调完毕只续排一项；不依赖上一帧绘制成功，空文档/加载失败也继续泵UI。
func startOwnerFrames(post func(func()), owner uint32, threadID func() uint32, closed func() bool, tick func(), failed func(error)) {
	var frame func()
	frame = func() {
		if closed() {
			return
		}
		id := threadID()
		if owner == 0 || id != owner {
			failed(fmt.Errorf("宿主帧调度离开窗口owner线程：原%d 当前%d", owner, id))
			return
		}
		tick()
		if !closed() {
			post(frame)
		}
	}
	post(frame)
}
