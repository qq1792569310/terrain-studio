package editdoc

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"terrainstudiokaijuv3/internal/war3/w3s"
)

// regionSounds是冷Open时只读的war3map.w3s声音名；区域AmbientSound只能引用这些名字，否则KKWE生成的脚本引用未声明变量。
type regionSounds struct {
	names []string
	err   error
}

func (d *Document) loadRegionSounds() {
	raw, err := d.reader.read("war3map.w3s")
	if errors.Is(err, ErrMemberNotFound) {
		d.regionSounds = regionSounds{}
		return
	}
	var names []string
	if err == nil {
		names, err = w3s.Names(raw)
	}
	d.regionSounds = regionSounds{names: names, err: err}
}

// check只校验作者新给的环境音；空串表示无环境音。
func (s regionSounds) check(name string) error {
	if name == "" || s.err == nil && slices.Contains(s.names, name) {
		return nil
	}
	if s.err != nil {
		return fmt.Errorf("%w：区域环境音%q无法核对，war3map.w3s不可读：%v", ErrUnsupported, name, s.err)
	}
	if len(s.names) == 0 {
		return fmt.Errorf("%w：区域环境音%q不存在，图中无声音，只能为空", ErrUnsupported, name)
	}
	shown := s.names[:min(len(s.names), 32)]
	more := ""
	if len(s.names) > len(shown) {
		more = fmt.Sprintf(" 等共%d个", len(s.names))
	}
	return fmt.Errorf("%w：区域环境音%q不在war3map.w3s，可用：%s%s", ErrUnsupported, name, strings.Join(shown, ", "), more)
}
