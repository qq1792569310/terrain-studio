package nativehost

import (
	"fmt"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/app"
)

var isIconic = user32.NewProc("IsIconic")
var setCapture = user32.NewProc("SetCapture")
var releaseCapture = user32.NewProc("ReleaseCapture")
var getKeyState = user32.NewProc("GetKeyState")

// 原生消息保留按/移/放顺序；只在owner线程采样和入队，不在Win32回调执行作者写入。
func (u *windowUI) inputMessage(message, w, l uintptr) {
	if u.closed {
		return
	}
	switch message {
	case 0x231:
		u.resizing = true
		u.endNativePointer(true, "开始调整窗口", message, 0)
		state, width, height := u.lifecycle()
		u.c.HostState(state, width, height)
	case 0x232:
		u.resizing = false
		state, width, height := u.lifecycle()
		u.c.HostState(state, width, height)
	case wmSize:
		state, width, height := u.lifecycle()
		u.c.HostState(state, width, height)
		if state != app.HostActive {
			u.endNativePointer(true, "窗口暂停或尺寸为零", message, 0)
		}
	case 0x8, 0x1f:
		reason := "失去键盘焦点"
		if message == 0x1f {
			reason = "系统取消输入模式"
		}
		u.endNativePointer(true, reason, message, l)
	case 0x215:
		// lParam是新的capture HWND；本窗口继续持有不属于丢失捕获。
		if l != u.hwnd {
			u.endNativePointer(true, "鼠标捕获转移", message, l)
		}
	case 0x201, 0x200, 0x202:
		if u.modal || u.picker != 0 || u.inputBarrier {
			return
		}
		if message == 0x202 {
			u.endNativePointer(false, "左键正常松开", message, 0)
			return
		}
		if u.c.Tool() == "browse" {
			return
		}
		if message == 0x200 && w&1 == 0 {
			return
		}
		x, y, pressed, held, released, shift := pointerMessage(message, w, l)
		s := u.c.SamplePointer(x, y)
		s.Pressed, s.Held, s.Released, s.Shift = pressed, held, released, shift
		if message == 0x201 {
			// 先入Pressed，再调用可能同步重入WM_CAPTURECHANGED的Win32 API。
			if !u.input.begin(s) {
				u.showError(fmt.Errorf("输入积压，本笔未开始；已接纳修改仍可撤销"))
				return
			}
			u.capture(true)
		} else if !u.input.move(s, false) {
			u.showError(fmt.Errorf("输入积压，本笔已结束；已接纳修改仍可撤销"))
			u.capture(false)
		}
	case 0x204:
		u.endNativePointer(true, "右键开始导航", message, 0)
	}
}

// LPARAM是有符号客户区坐标；捕获期间允许负值，不能按无符号大数重定向落点。
func pointerMessage(message, w, l uintptr) (x, y float64, pressed, held, released, shift bool) {
	return float64(int16(l & 0xffff)), float64(int16((l >> 16) & 0xffff)), message == 0x201, message != 0x202, message == 0x202, w&4 != 0
}

func (u *windowUI) cancelPointer() {
	u.endNativePointer(true, "宿主暂停或取消", 0, 0)
}
func (u *windowUI) endNativePointer(cancelled bool, reason string, message, capture uintptr) {
	wasDown := u.input.down
	u.input.finish(cancelled, reason, message, capture)
	if wasDown {
		// 先撤销本机active，再释放捕获；正常Up引出的CaptureChanged不生成第二个取消。
		u.capture(false)
	}
}
func (u *windowUI) capture(acquire bool) {
	if acquire {
		if u.captureSet != nil {
			u.captureSet()
		} else {
			setCapture.Call(u.hwnd)
		}
	} else if u.captureRelease != nil {
		u.captureRelease()
	} else {
		releaseCapture.Call()
	}
}
func (u *windowUI) lifecycle() (app.HostLifecycle, int, int) {
	var r rect
	getClientRect.Call(u.hwnd, uintptr(unsafe.Pointer(&r)))
	minimized, _, _ := isIconic.Call(u.hwnd)
	state := app.HostActive
	if minimized != 0 || r.Right <= 0 || r.Bottom <= 0 {
		state = app.HostSuspended
	} else if u.resizing {
		state = app.HostResizing
	}
	return state, int(r.Right), int(r.Bottom)
}
func (u *windowUI) processPointers(now time.Time) {
	values := u.input.take()
	u.dispatchPointers(values)
	if len(values) != 0 {
		u.lastPointer = now
	} else if u.input.down && now.Sub(u.lastPointer) >= 20*time.Millisecond {
		// 无移动时仍连续采样；不在一次调用中递归补采样。
		var p windowPoint
		getCursorPos.Call(uintptr(unsafe.Pointer(&p)))
		screenToClient.Call(u.hwnd, uintptr(unsafe.Pointer(&p)))
		s := u.c.SamplePointer(float64(p.X), float64(p.Y))
		shift, _, _ := getKeyState.Call(0x10)
		s.Shift = uint16(shift)&0x8000 != 0
		u.input.move(s, true)
		u.dispatchPointers(u.input.take())
		u.lastPointer = now
	}
	if len(u.commands) != 0 {
		commands := u.commands
		u.commands = nil
		for _, id := range commands {
			u.command(id)
		}
	}
	u.inputBarrier = false
}
func (u *windowUI) dispatchPointers(values []pointerEvent) {
	for _, event := range values {
		sample, trace := event.sample, event.trace
		if sample.Pressed || sample.Held {
			trace.dispatched++
		}
		if err := u.c.Pointer(sample); err != nil {
			trace.failed++
			if u.input.active == sample.InputID {
				u.endNativePointer(true, "作者输入未接纳："+err.Error(), 0, 0)
			}
			u.showError(err)
		}
		if sample.Released || sample.Cancelled {
			if u.options.Logf != nil {
				u.options.Logf("GUI指针手势：输入=%d 按=%d 移=%d 放=%d 补采样=%d 候选派发=%d 失败=%d 队列峰=%d 前置空闲取消=%d 首次取消=%q 消息=%#x 新capture=%#x", trace.id, trace.down, trace.move, trace.up, trace.fallback, trace.dispatched, trace.failed, trace.peak, trace.idleCancels, trace.cancelReason, trace.cancelMessage, trace.cancelCapture)
			}
		}
	}
}

func (u *windowUI) queueCommand(id int) {
	u.endNativePointer(false, "菜单操作结束手势", wmCommand, 0)
	u.inputBarrier = true
	if len(u.commands) >= 16 {
		u.showError(fmt.Errorf("菜单操作积压，请等待当前操作"))
		return
	}
	u.commands = append(u.commands, id)
}

var getCursorPos = user32.NewProc("GetCursorPos")
var screenToClient = user32.NewProc("ScreenToClient")
