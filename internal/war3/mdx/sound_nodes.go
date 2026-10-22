package mdx

import (
	"encoding/binary"
	"fmt"
	"math"
)

// SoundKey保留原KSEK定宽整数，不经float32转换而丢失高位。
type SoundKey struct {
	Frame int32
	Value uint32
}

// SoundTrack保留原头字段；原KSEK每键恒为8字节，不因插值模式追加切线。
type SoundTrack struct {
	Interpolation  uint32
	GlobalSequence int32
	Keys           []SoundKey
}

// SoundDescriptor只保存文件事实；音频播放不属于地形视觉渲染范围。
type SoundDescriptor struct {
	Path            string
	MaximumDistance float32
	MinimumDistance float32
	Flags           uint32
}

// ParseSoundTrackBytes从包含KSEK tag的数据读取一个轨道，剩余数据可能是下一节点。
// consumed在错误时保留已消费边界；空KSEK是原读取失败，文本空轨道应省略整个块。
func ParseSoundTrackBytes(data []byte) (*SoundTrack, int, error) {
	if len(data) < 4 || string(data[:4]) != "KSEK" {
		return nil, 0, fmt.Errorf("mdx: 声音轨道缺少KSEK头")
	}
	// 原83C930在count读取前要求至少8个剩余字节；不能把8B总长视为有效空轨道。
	if len(data) < 12 {
		return nil, 4, fmt.Errorf("mdx: KSEK头截断")
	}
	count := uint64(binary.LittleEndian.Uint32(data[4:]))
	if count == 0 {
		return nil, 8, fmt.Errorf("mdx: 原读取器拒绝空KSEK，需省略轨道块")
	}
	if len(data) < 16 || count > uint64((len(data)-16)/8) {
		return nil, 8, fmt.Errorf("mdx: KSEK键数量%d越界", count)
	}
	out := &SoundTrack{Interpolation: binary.LittleEndian.Uint32(data[8:]), GlobalSequence: int32(binary.LittleEndian.Uint32(data[12:])), Keys: make([]SoundKey, int(count))}
	for i := range out.Keys {
		offset := 16 + i*8
		out.Keys[i] = SoundKey{Frame: int32(binary.LittleEndian.Uint32(data[offset:])), Value: binary.LittleEndian.Uint32(data[offset+4:])}
	}
	return out, 16 + int(count)*8, nil
}

// ParseSoundDescriptors遵原SNDS的272字节定长记录，不按字符串或模式猜其他格式。
func ParseSoundDescriptors(data []byte) ([]SoundDescriptor, error) {
	if len(data)%272 != 0 {
		return nil, fmt.Errorf("mdx: SNDS字节数%d不是272的整数倍", len(data))
	}
	result := make([]SoundDescriptor, len(data)/272)
	for i := range result {
		body := data[i*272 : (i+1)*272]
		result[i] = SoundDescriptor{Path: cString(body[:260]), MaximumDistance: math.Float32frombits(binary.LittleEndian.Uint32(body[260:])), MinimumDistance: math.Float32frombits(binary.LittleEndian.Uint32(body[264:])), Flags: binary.LittleEndian.Uint32(body[268:])}
	}
	return result, nil
}
