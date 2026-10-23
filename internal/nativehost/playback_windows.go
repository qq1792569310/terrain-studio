package nativehost

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"strings"
	"terrainstudiokaijuv3/internal/app"
	"unsafe"
)

const (
	menuPlaybackPause = 2100 + iota
	menuPlaybackSequence
	menuPlaybackSeek
)
const menuPlaybackSpeedBase = 2120

var playbackSpeeds = [...]float64{.25, .5, 1, 2, 4, 8}

func playbackMenuItems() []struct {
	id   int
	text string
} {
	items := []struct {
		id   int
		text string
	}{{menuPlaybackPause, "暂停 / 继续预览"}, {menuPlaybackSequence, "所选对象动作…"}, {menuPlaybackSeek, "所选动作定位毫秒（并暂停）…"}}
	for n, v := range playbackSpeeds {
		items = append(items, struct {
			id   int
			text string
		}{menuPlaybackSpeedBase + n, fmt.Sprintf("速度 ×%g", v)})
	}
	return items
}
func (u *windowUI) playbackCommand(id int) bool {
	var p app.PlaybackControl
	switch {
	case id == menuPlaybackPause:
		v := !u.c.State().Playback.Paused
		p.Paused = &v
	case id == menuPlaybackSequence || id == menuPlaybackSeek:
		mode := "sequence"
		if id == menuPlaybackSeek {
			mode = "seek"
		}
		if err := u.openPickerFor(mode); err != nil {
			u.showError(err)
		}
		return true
	case id >= menuPlaybackSpeedBase && id < menuPlaybackSpeedBase+len(playbackSpeeds):
		v := playbackSpeeds[id-menuPlaybackSpeedBase]
		p.Speed = &v
	default:
		return false
	}
	if _, err := u.c.MenuPlayback(p); err != nil {
		u.showError(err)
	}
	return true
}
func (u *windowUI) preparePlaybackPicker(mode string) error {
	object, sequences, err := u.c.SelectedPlayback()
	if err != nil {
		return err
	}
	u.playbackObject = object
	u.playbackSequences = sequences
	if mode == "seek" {
		for _, s := range sequences {
			if int64(s.Index) == int64(object.Sequence) && s.Compiled {
				return nil
			}
		}
		return errors.New("所选对象没有可定位动作")
	}
	for _, s := range sequences {
		if s.Compiled {
			return nil
		}
	}
	return errors.New("该模型没有编译有效动作")
}
func (u *windowUI) fillPlaybackPicker(query string) error {
	if u.pickerMode == "seek" {
		for _, s := range u.playbackSequences {
			if int64(s.Index) == int64(u.playbackObject.Sequence) {
				label := playbackSequenceLabel(s) + "；在上方输入毫秒并按Enter确认"
				sendMessage.Call(u.list, 0x180, 0, uintptr(unsafe.Pointer(wide(label))))
				return nil
			}
		}
		return errors.New("动作信息已失效")
	}
	for n, s := range u.playbackSequences {
		label := playbackSequenceLabel(s)
		if !s.Compiled || !strings.Contains(strings.ToLower(label), query) {
			continue
		}
		result, _, _ := sendMessage.Call(u.list, 0x180, 0, uintptr(unsafe.Pointer(wide(label))))
		if result == ^uintptr(0) || result == ^uintptr(1) {
			return errors.New("添加动作选择项失败")
		}
		u.indices = append(u.indices, n)
	}
	return nil
}
func (u *windowUI) acceptPlaybackPicker() error {
	if u.c.State().Document.DocID != u.pickerDocID {
		return errors.New("当前地图已改变，请重新选择动作")
	}
	control := app.PlaybackControl{}
	object := app.ObjectPlaybackControl{Handle: u.playbackObject.Handle, Asset: u.playbackObject.Asset}
	if u.pickerMode == "seek" {
		var text [128]uint16
		getWindowText.Call(u.search, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
		found := false
		for _, s := range u.playbackSequences {
			if int64(s.Index) != int64(u.playbackObject.Sequence) {
				continue
			}
			v, err := playbackSeekValue(windows.UTF16ToString(text[:]), s)
			if err != nil {
				return err
			}
			sequence := u.playbackObject.Sequence
			object.Sequence = &sequence
			object.FrameMS = &v
			found = true
			break
		}
		if !found {
			return errors.New("动作已失效")
		}
		paused := true
		control.Paused = &paused
	} else {
		row, _, _ := sendMessage.Call(u.list, 0x188, 0, 0)
		if int(row) < 0 || int(row) >= len(u.indices) {
			return errors.New("请先选择一个动作")
		}
		s := u.playbackSequences[u.indices[int(row)]]
		v := int32(s.Index)
		object.Sequence = &v
	}
	control.Objects = []app.ObjectPlaybackControl{object}
	_, err := u.c.MenuPlayback(control)
	return err
}
