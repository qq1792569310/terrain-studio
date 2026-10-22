package doo

import (
	"encoding/binary"
	"fmt"
	"math"
)

// SpecialDoodad uses terrain-cell coordinates, not the ordinary world XYZ
// placement. Variation retains the second raw uint32 without normalization.
type SpecialDoodad struct {
	TypeID    [4]byte
	Variation uint32
	X, Y      int32
}

func ParseSpecial(data []byte) ([]SpecialDoodad, error) {
	count, err := CountSpecial(data)
	if err != nil {
		return nil, err
	}
	entries := make([]SpecialDoodad, count)
	for i := range entries {
		offset := 8 + i*16
		copy(entries[i].TypeID[:], data[offset:offset+4])
		entries[i].Variation = binary.LittleEndian.Uint32(data[offset+4:])
		entries[i].X = int32(binary.LittleEndian.Uint32(data[offset+8:]))
		entries[i].Y = int32(binary.LittleEndian.Uint32(data[offset+12:]))
	}
	return entries, nil
}

// BuildSpecial explicitly creates a version-0 table. File.Build never calls it
// implicitly, so loading/saving an absent or opaque tail does not invent data.
func BuildSpecial(entries []SpecialDoodad) ([]byte, error) {
	if len(entries) > math.MaxInt32 || len(entries) > (int(^uint(0)>>1)-8)/16 {
		return nil, fmt.Errorf("doo: 特殊构件数量超出范围")
	}
	out := make([]byte, 8+len(entries)*16)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(entries)))
	for i, entry := range entries {
		offset := 8 + i*16
		copy(out[offset:], entry.TypeID[:])
		binary.LittleEndian.PutUint32(out[offset+4:], entry.Variation)
		binary.LittleEndian.PutUint32(out[offset+8:], uint32(entry.X))
		binary.LittleEndian.PutUint32(out[offset+12:], uint32(entry.Y))
	}
	return out, nil
}

// CountSpecial validates the version-0 special terrain doodad tail. Unlike
// ordinary placements, each special record occupies exactly 16 bytes after the
// version/count header. An absent tail is allowed for old/minimal map files.
func CountSpecial(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	if len(data) < 8 {
		return 0, fmt.Errorf("doo: 特殊构件尾部头不足 8 字节")
	}
	version := binary.LittleEndian.Uint32(data)
	if version != 0 {
		return 0, fmt.Errorf("doo: 特殊构件版本 %d 不支持", version)
	}
	count := int64(int32(binary.LittleEndian.Uint32(data[4:])))
	if count < 0 || count*16 != int64(len(data)-8) {
		return 0, fmt.Errorf("doo: 特殊构件数量与尾部长度不符（%d 条，%d 字节）", count, len(data)-8)
	}
	return int(count), nil
}
