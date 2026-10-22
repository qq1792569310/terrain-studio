package nativehost

import "terrainstudiokaijuv3/internal/app"

type pointerTrace struct {
	id                                           uint64
	down, move, up, fallback, dispatched, failed int
	peak, idleCancels                            int
	cancelReason                                 string
	cancelMessage, cancelCapture                 uintptr
}
type pointerEvent struct {
	sample app.PointerSample
	trace  *pointerTrace
}

// 此队列只归窗口owner。终止事件占预留位，绝不在Win32回调越过既有输入调用作者End。
type pointerInput struct {
	nextID, active uint64
	down           bool
	trace          *pointerTrace
	queue          []pointerEvent
	idleCancels    int
}

func (p *pointerInput) append(s app.PointerSample, terminal bool) bool {
	limit := 63
	if terminal {
		limit = 64
	}
	if len(p.queue) >= limit {
		return false
	}
	s.InputID = p.active
	p.queue = append(p.queue, pointerEvent{s, p.trace})
	if p.trace != nil {
		p.trace.peak = max(p.trace.peak, len(p.queue))
	}
	return true
}
func (p *pointerInput) begin(s app.PointerSample) bool {
	if p.active != 0 {
		p.finish(true, "新按下替代未结束手势", 0x201, 0)
	}
	if len(p.queue) >= 63 || p.nextID == ^uint64(0) {
		return false
	}
	p.nextID++
	p.active, p.down = p.nextID, true
	p.trace = &pointerTrace{id: p.active, down: 1, idleCancels: p.idleCancels}
	p.idleCancels = 0
	s.Pressed, s.Held = true, true
	return p.append(s, false)
}
func (p *pointerInput) move(s app.PointerSample, fallback bool) bool {
	if !p.down || p.active == 0 {
		return true
	}
	if fallback {
		p.trace.fallback++
	} else {
		p.trace.move++
	}
	s.Held = true
	if !p.append(s, false) {
		p.finish(true, "输入队列达到上限", 0x200, 0)
		return false
	}
	return true
}
func (p *pointerInput) finish(cancelled bool, reason string, message, capture uintptr) bool {
	if p.active == 0 {
		if cancelled {
			p.idleCancels = min(p.idleCancels+1, 1<<20)
		}
		return false
	}
	if cancelled {
		if p.trace.cancelReason == "" {
			p.trace.cancelReason, p.trace.cancelMessage, p.trace.cancelCapture = reason, message, capture
		}
	} else {
		p.trace.up++
	}
	accepted := p.append(app.PointerSample{Released: !cancelled, Cancelled: cancelled}, true)
	p.active, p.down, p.trace = 0, false, nil
	return accepted
}
func (p *pointerInput) take() []pointerEvent {
	queue := p.queue
	p.queue = nil
	return queue
}
