package nativehost

import (
	"testing"

	"kaijuengine.com/platform/hid"
)

func TestNativeUIHistoryShortcutsKeepSamePollPressAndRelease(t *testing.T) {
	for _, test := range []struct {
		name      string
		ctrl, key hid.KeyboardKey
		undo      bool
	}{
		{"左Ctrl撤销", hid.KeyboardKeyLeftCtrl, hid.KeyboardKeyZ, true},
		{"右Ctrl撤销", hid.KeyboardKeyRightCtrl, hid.KeyboardKeyZ, true},
		{"左Ctrl重做", hid.KeyboardKeyLeftCtrl, hid.KeyboardKeyY, false},
		{"右Ctrl重做", hid.KeyboardKeyRightCtrl, hid.KeyboardKeyY, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			keyboard := hid.NewKeyboard()
			keyboard.SetKeyDown(test.ctrl)
			keyboard.SetKeyDown(test.key)
			keyboard.SetKeyUp(test.key)
			keyboard.SetKeyUp(test.ctrl)
			if keyboard.KeyHeld(test.ctrl) || keyboard.KeyDown(test.ctrl) || !keyboard.KeyPressed(test.ctrl) {
				t.Fatal("夹具没有形成同轮按放后仅剩按下边沿的真实HID状态")
			}
			undo, redo := historyShortcuts(&keyboard)
			if undo != test.undo || redo == test.undo {
				t.Fatalf("同轮短按漏失或混淆：undo=%v redo=%v", undo, redo)
			}
			keyboard.EndUpdate()
			if undo, redo := historyShortcuts(&keyboard); undo || redo {
				t.Fatal("下一轮重复执行已释放的快捷键")
			}
		})
	}
}

func TestNativeUIHistoryShortcutsDoNotRepeatHeldKeys(t *testing.T) {
	for _, key := range []hid.KeyboardKey{hid.KeyboardKeyZ, hid.KeyboardKeyY} {
		keyboard := hid.NewKeyboard()
		keyboard.SetKeyDown(hid.KeyboardKeyLeftCtrl)
		keyboard.SetKeyDown(key)
		if undo, redo := historyShortcuts(&keyboard); !undo && !redo {
			t.Fatal("首次真实按下没有触发历史操作")
		}
		keyboard.EndUpdate()
		keyboard.SetKeyDown(key)
		if undo, redo := historyShortcuts(&keyboard); undo || redo {
			t.Fatal("系统长按重复消息被当成新的按下边沿")
		}
		keyboard.SetKeyUp(key)
		keyboard.EndUpdate()
		keyboard.SetKeyDown(key)
		if undo, redo := historyShortcuts(&keyboard); !undo && !redo {
			t.Fatal("Ctrl保持时新的Z/Y边沿没有触发")
		}
	}
}

func TestNativeUIHistoryShortcutsNeedSamePollModifier(t *testing.T) {
	keyboard := hid.NewKeyboard()
	keyboard.SetKeyDown(hid.KeyboardKeyZ)
	if undo, redo := historyShortcuts(&keyboard); undo || redo {
		t.Fatal("无Ctrl的普通字母被当成历史操作")
	}
	keyboard.EndUpdate()
	keyboard.SetKeyDown(hid.KeyboardKeyLeftCtrl)
	if undo, redo := historyShortcuts(&keyboard); undo || redo {
		t.Fatal("仅补按Ctrl时重复触发仍按住的Z")
	}
	keyboard.SetKeyUp(hid.KeyboardKeyZ)
	keyboard.SetKeyUp(hid.KeyboardKeyLeftCtrl)
	keyboard.EndUpdate()
	keyboard.SetKeyDown(hid.KeyboardKeyY)
	if undo, redo := historyShortcuts(&keyboard); undo || redo {
		t.Fatal("前轮Ctrl边沿泄漏到本轮普通Y")
	}
}
