// Package imp 解析和保全经典地图的导入文件表。
package imp

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const MemberName = "war3map.imp"

type Entry struct {
	Flags byte
	Path  string
}

func (e Entry) StoragePath() string {
	switch e.Flags {
	case 0, 5, 8:
		return "war3mapImported\\" + e.Path
	default:
		return e.Path
	}
}

// File 保留原标志、路径和顺序，包括当前不解释的标志。
type File struct {
	Entries []Entry
}

func Parse(data []byte) (*File, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("imp: 文件头截断")
	}
	if version := binary.LittleEndian.Uint32(data); version != 1 {
		return nil, fmt.Errorf("imp: 不支持版本%d", version)
	}
	count := binary.LittleEndian.Uint32(data[4:])
	body := data[8:]
	if uint64(count) > uint64(len(body)/2) {
		return nil, fmt.Errorf("imp: 条目数%d越界", count)
	}
	out := &File{Entries: make([]Entry, 0, count)}
	for i := uint32(0); i < count; i++ {
		if len(body) < 2 {
			return nil, fmt.Errorf("imp: 第%d条截断", i)
		}
		end := bytes.IndexByte(body[1:], 0)
		if end < 0 {
			return nil, fmt.Errorf("imp: 第%d条路径缺少NUL", i)
		}
		out.Entries = append(out.Entries, Entry{Flags: body[0], Path: string(body[1 : end+1])})
		body = body[end+2:]
	}
	if len(body) != 0 {
		return nil, fmt.Errorf("imp: 存在%d字节未知尾部", len(body))
	}
	return out, nil
}

func (f *File) Build() []byte {
	out := binary.LittleEndian.AppendUint32(nil, 1)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(f.Entries)))
	for _, entry := range f.Entries {
		out = append(out, entry.Flags)
		out = append(out, entry.Path...)
		out = append(out, 0)
	}
	return out
}
