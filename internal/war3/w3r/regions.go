// Package w3r只读war3map.w3r区域表的最小子集：矩形、名字、创建序号与天气id。
// 环境音、颜色、阻挡相机等字段只跳过，留给R93编辑阶段再扩。
package w3r

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

// Region.Rect按文件序为{left, bottom, right, top}，即WE生成的JASS Rect(minx, miny, maxx, maxy)四参数。
type Region struct {
	Rect           [4]float32
	Name           string
	CreationNumber int32
	WeatherID      [4]byte // 全零表示该区域没有天气
}

// 每条最少16字节矩形＋1字节空名＋4字节序号＋4字节天气＋1字节空环境音＋4字节颜色。
const minRecordBytes = 30

// Parse按版本5／7读区域表（与HiveWE regions.ixx同布局）。版本7每条末尾另有阻挡相机与小地图颜色两个uint32。
func Parse(data []byte) ([]Region, error) {
	r := bytes.NewReader(data)
	var head [2]uint32
	if err := binary.Read(r, binary.LittleEndian, &head); err != nil {
		return nil, fmt.Errorf("w3r头：%w", err)
	}
	if head[0] != 5 && head[0] != 7 {
		return nil, fmt.Errorf("w3r版本%d不支持", head[0])
	}
	if uint64(head[1]) > uint64(len(data))/minRecordBytes {
		return nil, fmt.Errorf("w3r区域数%d超出正文", head[1])
	}
	out := make([]Region, head[1])
	for i := range out {
		g := &out[i]
		if err := binary.Read(r, binary.LittleEndian, &g.Rect); err != nil {
			return nil, fmt.Errorf("w3r区域%d矩形：%w", i, err)
		}
		name, err := cString(r)
		if err != nil {
			return nil, fmt.Errorf("w3r区域%d名字：%w", i, err)
		}
		g.Name = name
		if err = binary.Read(r, binary.LittleEndian, &g.CreationNumber); err != nil {
			return nil, fmt.Errorf("w3r区域%d序号：%w", i, err)
		}
		if _, err = io.ReadFull(r, g.WeatherID[:]); err != nil {
			return nil, fmt.Errorf("w3r区域%d天气：%w", i, err)
		}
		if _, err = cString(r); err != nil {
			return nil, fmt.Errorf("w3r区域%d环境音：%w", i, err)
		}
		skip := 4
		if head[0] == 7 {
			skip += 8
		}
		if r.Len() < skip {
			return nil, fmt.Errorf("w3r区域%d尾字段截断", i)
		}
		if _, err = r.Seek(int64(skip), io.SeekCurrent); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func cString(r *bytes.Reader) (string, error) {
	var b []byte
	for {
		c, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		if c == 0 {
			return string(b), nil
		}
		b = append(b, c)
	}
}
