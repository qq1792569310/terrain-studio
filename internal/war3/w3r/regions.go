// Package w3r读写war3map.w3r的版本5／7区域表，并保留未知尾部。
package w3r

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
)

// Region.Rect按文件序为{left, bottom, right, top}，即WE生成的JASS Rect(minx, miny, maxx, maxy)四参数。
type Region struct {
	Rect           [4]float32
	Name           string
	CreationNumber int32
	WeatherID      [4]byte // 全零表示该区域没有天气
	AmbientSound   string
	ColorBGRA      [4]byte
	BlockCamera    uint32
	MinimapColor   uint32
}

// File保留原版本与记录之后的正文；版本7才编码BlockCamera／MinimapColor。
type File struct {
	Version uint32
	Regions []Region
	Tail    []byte
}

// 每条最少16字节矩形＋1字节空名＋4字节序号＋4字节天气＋1字节空环境音＋4字节颜色。
const minRecordBytes = 30

// Parse保留旧入口的四字段投影；需要完整元数据和写回时使用ParseFile。
func Parse(data []byte) ([]Region, error) {
	f, err := ParseFile(data)
	if err != nil {
		return nil, err
	}
	for i := range f.Regions {
		g := &f.Regions[i]
		*g = Region{Rect: g.Rect, Name: g.Name, CreationNumber: g.CreationNumber, WeatherID: g.WeatherID}
	}
	return f.Regions, nil
}

// ParseFile按盘序读取版本5／7，不改变世界坐标、字符串字节或浮点位。
func ParseFile(data []byte) (*File, error) {
	r := bytes.NewReader(data)
	var head [2]uint32
	if err := binary.Read(r, binary.LittleEndian, &head); err != nil {
		return nil, fmt.Errorf("w3r头：%w", err)
	}
	if head[0] != 5 && head[0] != 7 {
		return nil, fmt.Errorf("w3r版本%d不支持", head[0])
	}
	minimum := minRecordBytes
	if head[0] == 7 {
		minimum += 8
	}
	if uint64(head[1]) > uint64(r.Len()/minimum) {
		return nil, fmt.Errorf("w3r区域数%d超出正文", head[1])
	}
	f := &File{Version: head[0], Regions: make([]Region, head[1])}
	for i := range f.Regions {
		g := &f.Regions[i]
		var rect [16]byte
		if _, err := io.ReadFull(r, rect[:]); err != nil {
			return nil, fmt.Errorf("w3r区域%d矩形：%w", i, err)
		}
		// 直接搬运float32位，避免经float64转换改写信号NaN。
		for j := range g.Rect {
			g.Rect[j] = math.Float32frombits(binary.LittleEndian.Uint32(rect[j*4:]))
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
		if g.AmbientSound, err = cString(r); err != nil {
			return nil, fmt.Errorf("w3r区域%d环境音：%w", i, err)
		}
		if _, err = io.ReadFull(r, g.ColorBGRA[:]); err != nil {
			return nil, fmt.Errorf("w3r区域%d颜色：%w", i, err)
		}
		if f.Version == 7 {
			var extra [2]uint32
			if err = binary.Read(r, binary.LittleEndian, &extra); err != nil {
				return nil, fmt.Errorf("w3r区域%d版本7字段：%w", i, err)
			}
			g.BlockCamera, g.MinimapColor = extra[0], extra[1]
		}
	}
	f.Tail = append([]byte(nil), data[len(data)-r.Len():]...)
	return f, nil
}

// Build按原版本写出当前条目数，未知尾部原样附在记录之后。
func (f *File) Build() ([]byte, error) {
	if f == nil {
		return nil, fmt.Errorf("w3r文件为空")
	}
	if f.Version != 5 && f.Version != 7 {
		return nil, fmt.Errorf("w3r版本%d不支持", f.Version)
	}
	if uint64(len(f.Regions)) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("w3r区域数%d超出uint32", len(f.Regions))
	}
	for i, g := range f.Regions {
		if strings.IndexByte(g.Name, 0) >= 0 || strings.IndexByte(g.AmbientSound, 0) >= 0 {
			return nil, fmt.Errorf("w3r区域%d字符串含NUL", i)
		}
	}
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, [2]uint32{f.Version, uint32(len(f.Regions))})
	for _, g := range f.Regions {
		var rect [16]byte
		for j, value := range g.Rect {
			binary.LittleEndian.PutUint32(rect[j*4:], math.Float32bits(value))
		}
		b.Write(rect[:])
		b.WriteString(g.Name)
		b.WriteByte(0)
		_ = binary.Write(&b, binary.LittleEndian, g.CreationNumber)
		b.Write(g.WeatherID[:])
		b.WriteString(g.AmbientSound)
		b.WriteByte(0)
		b.Write(g.ColorBGRA[:])
		if f.Version == 7 {
			_ = binary.Write(&b, binary.LittleEndian, [2]uint32{g.BlockCamera, g.MinimapColor})
		}
	}
	b.Write(f.Tail)
	return b.Bytes(), nil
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
