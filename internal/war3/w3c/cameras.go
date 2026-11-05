// Package w3c读写经典版本0的war3map.w3c，并保留未知尾部。
package w3c

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
)

// Camera按盘序保留十个浮点字段，Target使用War3世界坐标。
type Camera struct {
	Target        [2]float32
	ZOffset       float32
	Rotation      float32
	AngleOfAttack float32
	Distance      float32
	Roll          float32
	FOV           float32
	FarZ          float32
	NearZ         float32
	Name          string
}

// File保留原版本与记录之后的正文，不推测其它版本的额外字段。
type File struct {
	Version uint32
	Cameras []Camera
	Tail    []byte
}

// 每条最少十个float32和一个空名字终止符。
const minRecordBytes = 41

// Parse只读取经典版本0，字符串与浮点字段不做规范化。
func Parse(data []byte) (*File, error) {
	r := bytes.NewReader(data)
	var head [2]uint32
	if err := binary.Read(r, binary.LittleEndian, &head); err != nil {
		return nil, fmt.Errorf("w3c头：%w", err)
	}
	if head[0] != 0 {
		return nil, fmt.Errorf("w3c版本%d不支持", head[0])
	}
	if uint64(head[1]) > uint64(r.Len()/minRecordBytes) {
		return nil, fmt.Errorf("w3c镜头数%d超出正文", head[1])
	}
	f := &File{Version: head[0], Cameras: make([]Camera, head[1])}
	for i := range f.Cameras {
		var raw [40]byte
		if _, err := io.ReadFull(r, raw[:]); err != nil {
			return nil, fmt.Errorf("w3c镜头%d数值：%w", i, err)
		}
		// 直接搬运float32位，避免经float64转换改写信号NaN。
		var values [10]float32
		for j := range values {
			values[j] = math.Float32frombits(binary.LittleEndian.Uint32(raw[j*4:]))
		}
		var name []byte
		for {
			c, err := r.ReadByte()
			if err != nil {
				return nil, fmt.Errorf("w3c镜头%d名字：%w", i, err)
			}
			if c == 0 {
				break
			}
			name = append(name, c)
		}
		f.Cameras[i] = Camera{
			Target:  [2]float32{values[0], values[1]},
			ZOffset: values[2], Rotation: values[3], AngleOfAttack: values[4], Distance: values[5],
			Roll: values[6], FOV: values[7], FarZ: values[8], NearZ: values[9], Name: string(name),
		}
	}
	f.Tail = append([]byte(nil), data[len(data)-r.Len():]...)
	return f, nil
}

// Build写出经典版本0和当前条目数，未知尾部原样附在记录之后。
func (f *File) Build() ([]byte, error) {
	if f == nil {
		return nil, fmt.Errorf("w3c文件为空")
	}
	if f.Version != 0 {
		return nil, fmt.Errorf("w3c版本%d不支持", f.Version)
	}
	if uint64(len(f.Cameras)) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("w3c镜头数%d超出uint32", len(f.Cameras))
	}
	for i, c := range f.Cameras {
		if strings.IndexByte(c.Name, 0) >= 0 {
			return nil, fmt.Errorf("w3c镜头%d名字含NUL", i)
		}
	}
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, [2]uint32{f.Version, uint32(len(f.Cameras))})
	for _, c := range f.Cameras {
		values := [10]float32{
			c.Target[0], c.Target[1], c.ZOffset, c.Rotation, c.AngleOfAttack,
			c.Distance, c.Roll, c.FOV, c.FarZ, c.NearZ,
		}
		var raw [40]byte
		for j, value := range values {
			binary.LittleEndian.PutUint32(raw[j*4:], math.Float32bits(value))
		}
		b.Write(raw[:])
		b.WriteString(c.Name)
		b.WriteByte(0)
	}
	b.Write(f.Tail)
	return b.Bytes(), nil
}
