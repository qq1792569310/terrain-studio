// Package w3s只读war3map.w3s声音表的声音名（WE生成脚本的gg_snd_变量名），不写回。
package w3s

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// 版本1每条：名字、文件、EAX三个C串，再接flags到cone朝向共17个4字节字段。
const fixedRecordBytes = 17 * 4

// Names按盘序返回版本1声音表的声音名；1.27地图只见版本1，其它版本报不支持。
func Names(data []byte) ([]string, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("w3s头不足8字节")
	}
	version, count := binary.LittleEndian.Uint32(data), binary.LittleEndian.Uint32(data[4:])
	if version != 1 {
		return nil, fmt.Errorf("w3s版本%d不支持", version)
	}
	// 每条至少三个空串加固定字段。
	if uint64(count) > uint64(len(data)-8)/(3+fixedRecordBytes) {
		return nil, fmt.Errorf("w3s声音数%d超出正文", count)
	}
	names := make([]string, count)
	p := 8
	for i := range names {
		for field := 0; field < 3; field++ {
			end := bytes.IndexByte(data[p:], 0)
			if end < 0 {
				return nil, fmt.Errorf("w3s声音%d字符串未终止", i)
			}
			if field == 0 {
				names[i] = string(data[p : p+end])
			}
			p += end + 1
		}
		if len(data)-p < fixedRecordBytes {
			return nil, fmt.Errorf("w3s声音%d固定字段截断", i)
		}
		p += fixedRecordBytes
	}
	return names, nil
}
