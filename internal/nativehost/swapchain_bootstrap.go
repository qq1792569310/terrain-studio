package nativehost

import (
	"errors"
	"time"

	"terrainstudiokaijuv3/internal/app"
)

// 重建只从owner帧调用；无drawable不尝试，空链不依靠无ScenePacket的Render早退恢复。
type swapchainBootstrap struct {
	next     time.Time
	attempts uint32
	Pending  bool
}

// 无包时FW可能提前返回且不节流；只在暂停/恢复空链路径约束owner轮询。
// 先服务本轮消息和作者队列，不持任何文档/GPU锁，最长16ms后再泵窗口。
func ownerIdleDelay(state app.HostLifecycle, presentationPending bool) time.Duration {
	if state != app.HostActive || presentationPending {
		return 16 * time.Millisecond
	}
	return 0
}

func (b *swapchainBootstrap) step(now time.Time, active bool, valid func() bool, remake func() error) error {
	if !active {
		return nil
	}
	if valid() {
		b.next, b.attempts, b.Pending = time.Time{}, 0, false
		return nil
	}
	b.Pending = true
	if now.Before(b.next) {
		return nil
	}
	b.attempts = min(b.attempts+1, 4)
	b.next = now.Add(time.Duration(1<<b.attempts) * 125 * time.Millisecond)
	if err := remake(); err != nil {
		return err
	}
	// FW可能吞底层CreateSwapChain错误；返回nil不能冒称已有交换链。
	if !valid() {
		return errors.New("交换链图像尚未就绪，已保留修改并等待下一次恢复")
	}
	b.next, b.attempts, b.Pending = time.Time{}, 0, false
	return nil
}
