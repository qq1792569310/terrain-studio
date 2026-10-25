package doo

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

// SpecialRecordReader只借不可变运行原序；编码器不解释第二uint或决定保存模式。
type SpecialRecordReader func(uint32) (SpecialDoodad, error)

type SpecialProjectionInfo struct {
	Count  uint32
	Bytes  uint64
	SHA256 [32]byte
}

func specialProjectionSize(count uint32, at SpecialRecordReader, maxBytes uint64) (uint64, error) {
	n := uint64(8) + uint64(count)*16
	if count > math.MaxInt32 || n > uint64(int(^uint(0)>>1)) || n > maxBytes || maxBytes == 0 {
		return 0, fmt.Errorf("doo: 特殊尾数量、长度或编码信用越界（%d条/%d字节，上限%d）", count, n, maxBytes)
	}
	if count != 0 && at == nil {
		return 0, fmt.Errorf("doo: 特殊尾缺少不可变记录读取器")
	}
	return n, nil
}

func encodeSpecialRecord(out []byte, record SpecialDoodad) {
	copy(out[:4], record.TypeID[:])
	binary.LittleEndian.PutUint32(out[4:8], record.Variation)
	binary.LittleEndian.PutUint32(out[8:12], uint32(record.X))
	binary.LittleEndian.PutUint32(out[12:16], uint32(record.Y))
}

// MeasureSpecialProjection流式计算实际version0尾键，不分配整尾或重激活原raw。
func MeasureSpecialProjection(count uint32, at SpecialRecordReader, maxBytes uint64) (SpecialProjectionInfo, error) {
	n, err := specialProjectionSize(count, at, maxBytes)
	if err != nil {
		return SpecialProjectionInfo{}, err
	}
	h := sha256.New()
	var header [8]byte
	binary.LittleEndian.PutUint32(header[4:], count)
	h.Write(header[:])
	var block [16]byte
	for i := uint32(0); i < count; i++ {
		record, err := at(i)
		if err != nil {
			return SpecialProjectionInfo{}, err
		}
		encodeSpecialRecord(block[:], record)
		h.Write(block[:])
	}
	info := SpecialProjectionInfo{Count: count, Bytes: n}
	copy(info.SHA256[:], h.Sum(nil))
	return info, nil
}

// EncodeSpecialProjection在任何记录读取和大分配前核完整长度；失败不返回半尾。
func EncodeSpecialProjection(count uint32, at SpecialRecordReader, maxBytes uint64) ([]byte, error) {
	n, err := specialProjectionSize(count, at, maxBytes)
	if err != nil {
		return nil, err
	}
	out := make([]byte, int(n))
	binary.LittleEndian.PutUint32(out[4:8], count)
	for i := uint32(0); i < count; i++ {
		record, err := at(i)
		if err != nil {
			return nil, err
		}
		encodeSpecialRecord(out[8+int(i)*16:8+int(i+1)*16], record)
	}
	return out, nil
}
