package nativehost

import "kaijuengine.com/platform/hid"

// historyShortcuts保留同轮Ctrl按放；Z/Y只认按下边沿，持续按住不重复操作。
func historyShortcuts(k *hid.Keyboard) (undo, redo bool) {
	ctrl := k.KeyHeld(hid.KeyboardKeyLeftCtrl) || k.KeyHeld(hid.KeyboardKeyRightCtrl) ||
		k.KeyPressed(hid.KeyboardKeyLeftCtrl) || k.KeyPressed(hid.KeyboardKeyRightCtrl)
	return ctrl && k.KeyPressed(hid.KeyboardKeyZ), ctrl && k.KeyPressed(hid.KeyboardKeyY)
}
