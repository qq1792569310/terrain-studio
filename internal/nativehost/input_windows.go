package nativehost

import (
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
		u.cancelPointer()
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
			u.cancelPointer()
		}
	case 0x8, 0x1f:
		u.cancelPointer()
	case 0x215:
		if u.pointerDown {
			u.cancelPointer()
		}
	case 0x201, 0x200, 0x202:
		if u.modal || u.picker != 0 {
			return
		}
		if u.c.Tool() == "browse" {
			if message == 0x202 {
				u.pointerDown = false
				releaseCapture.Call()
			}
			return
		}
		if message == 0x200 && w&1 == 0 {
			return
		}
		x, y, pressed, held, released, shift := pointerMessage(message, w, l)
		s := u.c.SamplePointer(x, y)
		s.Pressed, s.Held, s.Released, s.Shift = pressed, held, released, shift
		if message == 0x201 {
			u.pointerDown = true
			setCapture.Call(u.hwnd)
		}
		if message == 0x202 {
			u.pointerDown = false
			releaseCapture.Call()
		}
		var accepted bool
		u.pointers, accepted = enqueuePointer(u.pointers, s)
		if !accepted {
			u.cancelPointer()
			u.lastFailure = "输入积压，本笔已结束；已接纳修改仍可撤销"
			return
		}
	case 0x204:
		u.cancelPointer()
	}
}

// LPARAM是有符号客户区坐标；捕获期间允许负值，不能按无符号大数重定向落点。
func pointerMessage(message, w, l uintptr) (x, y float64, pressed, held, released, shift bool) {
	return float64(int16(l & 0xffff)), float64(int16((l >> 16) & 0xffff)), message == 0x201, message != 0x202, message == 0x202, w&4 != 0
}

// 留一项给取消边沿。积压时拒绝新事件，由宿主显式End，不能偷偷丢中间序号。
func enqueuePointer(queue []app.PointerSample, sample app.PointerSample) ([]app.PointerSample, bool) {
	if len(queue) >= 63 {
		return queue, false
	}
	return append(queue, sample), true
}
func (u *windowUI) cancelPointer() {
	wasDown := u.pointerDown
	u.pointerDown = false
	if wasDown {
		releaseCapture.Call()
	}
	// 只提交有界End事件，不在消息回调中运行作者核；即使OS模态resize泵阻塞绘制也可结束手势。
	if err := u.c.EndPointer(true); err != nil {
		u.lastFailure = err.Error()
	}
	if len(u.pointers) < 64 {
		u.pointers = append(u.pointers, app.PointerSample{Cancelled: true})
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
	values := u.pointers
	u.pointers = nil
	for _, sample := range values {
		if err := u.c.Pointer(sample); err != nil {
			u.showError(err)
		}
	}
	if len(values) != 0 {
		u.lastPointer = now
		return
	}
	if u.pointerDown && now.Sub(u.lastPointer) >= 20*time.Millisecond {
		// 无移动时仍连续采样；频率有界，截屏/重试不额外盖章。
		var p windowPoint
		getCursorPos.Call(uintptr(unsafe.Pointer(&p)))
		screenToClient.Call(u.hwnd, uintptr(unsafe.Pointer(&p)))
		s := u.c.SamplePointer(float64(p.X), float64(p.Y))
		s.Held = true
		shift, _, _ := getKeyState.Call(0x10)
		s.Shift = uint16(shift)&0x8000 != 0
		if err := u.c.Pointer(s); err != nil {
			u.showError(err)
		}
		u.lastPointer = now
	}
}

var getCursorPos = user32.NewProc("GetCursorPos")
var screenToClient = user32.NewProc("ScreenToClient")
