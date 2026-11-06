package editdoc

import "bytes"

// dropUnchangedWrites只保留字节确实不同于原包成员的写入：净零编辑（如cliff后Undo、地面/崖表纯重映射）
// 重生成的WPM等与原包逐字节相同时不写、不报；checkpoint仍按序列化正文推进。
// 整图重排后的文档基底仍是旧布局原包，重排成员必须照写，不做此比较。
func (d *Document) dropUnchangedWrites(data *saveData) {
	if d.resize != nil {
		return
	}
	for name, body := range data.writes {
		if original, err := d.ReadOriginalMember(name); err == nil && bytes.Equal(body, original) {
			delete(data.writes, name)
		}
	}
}
