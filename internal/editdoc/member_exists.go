package editdoc

import (
	"fmt"
	"terrainstudiokaijuv3/internal/mpq"
)

// has不扩originalReader必需合同；旧假读器仍可只提供read/close。
func (r archiveReader) has(name string) (bool, error) { return mpq.HasNamedMember(r.archive, name) }

// HasOriginalMember只查原始存在性，不读正文、改cache或授予作者写权限。
func (d *Document) HasOriginalMember(name string) (bool, error) {
	key, err := memberName(name)
	if err != nil {
		return false, err
	}
	d.readMu.Lock()
	defer d.readMu.Unlock()
	if d.dead.Load() {
		return false, ErrClosed
	}
	switch key {
	case "war3map.w3e":
		return true, nil
	case "war3map.doo":
		return d.dooPresent, nil
	}
	r, ok := d.reader.(interface{ has(string) (bool, error) })
	if !ok {
		return false, fmt.Errorf("%w：原归档没有独立成员存在查询", ErrUnsupported)
	}
	return r.has(key)
}
