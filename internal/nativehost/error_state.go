package nativehost

// 三个固定错误槽分别属于本地操作、当前owner帧和交换链引导，禁止无界保留每帧错误。
const (
	uiLocalError = iota
	uiFrameError
	uiSwapchainError
)

type uiNotice struct {
	message, scope string
	order          uint64
	suppressed     uint64
}
type uiErrorState struct{ notices [3]uiNotice }

func (s *uiErrorState) set(kind int, scope string, order uint64, message string) bool {
	old := &s.notices[kind]
	if old.message == message && old.scope == scope && (kind != uiLocalError || old.order == order) {
		if old.suppressed != ^uint64(0) {
			old.suppressed++
		}
		return false
	}
	*old = uiNotice{message: message, scope: scope, order: order}
	return true
}
func (s *uiErrorState) clear(kind int) uiNotice {
	old := s.notices[kind]
	s.notices[kind] = uiNotice{}
	return old
}
func (s *uiErrorState) reconcile(scope string, success uint64, authoritative string) {
	for kind, notice := range s.notices {
		if notice.message != "" && notice.scope != scope {
			s.clear(kind)
		}
	}
	local := s.notices[uiLocalError]
	if authoritative == "" && success > local.order {
		s.clear(uiLocalError)
	}
}
func (s *uiErrorState) message() string {
	// 当前帧/交换链优先，避免历史本地错误淹没真正需要恢复的状态。
	for _, kind := range []int{uiSwapchainError, uiFrameError, uiLocalError} {
		if message := s.notices[kind].message; message != "" {
			return message
		}
	}
	return ""
}
