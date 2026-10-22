package nativehost

import "testing"

func TestNativeUIFailureLogIsBoundedByIdentityAndState(t *testing.T) {
	var state uiErrorState
	fresh := 0
	for n := 0; n < 10000; n++ {
		if state.set(uiFrameError, "doc/scene/camera", 3, "等待恢复") {
			fresh++
		}
	}
	if fresh != 1 || state.notices[uiFrameError].suppressed != 9999 {
		t.Fatal("同一失败每帧刷日志或无界保留")
	}
	if !state.set(uiFrameError, "doc/scene/camera", 3, "另一个错误") || !state.set(uiFrameError, "newdoc/scene/camera", 3, "另一个错误") {
		t.Fatal("新错误或身份变化也被错误抑制")
	}
	state.clear(uiFrameError)
	if !state.set(uiFrameError, "newdoc/scene/camera", 3, "另一个错误") {
		t.Fatal("恢复后同名新失败未记录")
	}
}
func TestNativeUIHistoricalLocalErrorDoesNotHideCurrentRecovery(t *testing.T) {
	var state uiErrorState
	state.set(uiLocalError, "scope", 4, "旧profile错误")
	state.reconcile("scope", 4, "")
	if state.message() == "" {
		t.Fatal("未有后续成功就自动隐藏本地失败")
	}
	state.reconcile("scope", 5, "")
	if state.message() != "" {
		t.Fatal("后续成功后标题永久留着旧错误")
	}
	state.set(uiLocalError, "scope", 6, "旧本地错误")
	state.set(uiFrameError, "scope", 6, "当前需要恢复")
	state.reconcile("scope", 7, "当前需要恢复")
	if state.message() != "当前需要恢复" {
		t.Fatal("历史错误遮住了当前恢复状态")
	}
}
