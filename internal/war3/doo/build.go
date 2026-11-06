package doo

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// Build serializes typed records without normalizing IDs, float bits or drop
// groups. Special stays opaque: absent, known and unknown tails are all retained.
// Preserving an unknown tail does not claim to interpret its editor semantics.
func (f *File) Build() ([]byte, error) {
	if f == nil {
		return nil, fmt.Errorf("doo: 文件为空")
	}
	if !supportedVersion(f.Version, f.SubVersion) {
		return nil, fmt.Errorf("doo: 不支持版本 %d/%d，仅支持经典 ROC 7/9、7/11 与 TFT 8/11 无 skin 布局", f.Version, f.SubVersion)
	}
	if len(f.Entries) > math.MaxInt32 {
		return nil, fmt.Errorf("doo: 条目数超过有符号计数范围")
	}
	out := append([]byte(nil), []byte("W3do")...)
	out = binary.LittleEndian.AppendUint32(out, uint32(f.Version))
	out = binary.LittleEndian.AppendUint32(out, uint32(f.SubVersion))
	out = binary.LittleEndian.AppendUint32(out, uint32(len(f.Entries)))
	for index, entry := range f.Entries {
		encoded, err := entry.build(f.Version == 7)
		if err != nil {
			return nil, fmt.Errorf("doo: 第 %d 条：%w", index, err)
		}
		out = append(out, encoded...)
	}
	return append(out, f.Special...), nil
}

func (e Entry) build(roc bool) ([]byte, error) {
	// 不能为了写回旧版而悄悄丢弃调用方新增的 TFT 掉落字段。
	if roc && (e.ItemTable != -1 || len(e.ItemSets) != 0) {
		return nil, fmt.Errorf("ROC 主版本 7 不支持掉落表或掉落组")
	}
	if len(e.ItemSets) > 1<<20 {
		return nil, fmt.Errorf("掉落组数超出支持范围")
	}
	if e.raw != nil {
		_, next, err := parseEntry(e.raw, 0, roc)
		if err != nil || next != len(e.raw) {
			return nil, fmt.Errorf("原始条目长度无效：%v", err)
		}
	}
	out := append([]byte(nil), e.TypeID[:]...)
	out = binary.LittleEndian.AppendUint32(out, uint32(e.Variation))
	for _, value := range []float32{e.X, e.Y, e.Z, e.Angle, e.ScaleX, e.ScaleY, e.ScaleZ} {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(value))
	}
	out = append(out, e.Flags, e.Life)
	if !roc {
		out = binary.LittleEndian.AppendUint32(out, uint32(e.ItemTable))
		out = binary.LittleEndian.AppendUint32(out, uint32(len(e.ItemSets)))
		for _, set := range e.ItemSets {
			if len(set.Items) > 1<<20 {
				return nil, fmt.Errorf("掉落物品数超出支持范围")
			}
			out = binary.LittleEndian.AppendUint32(out, uint32(len(set.Items)))
			for _, item := range set.Items {
				out = append(out, item.TypeID[:]...)
				out = binary.LittleEndian.AppendUint32(out, uint32(item.Chance))
			}
		}
	}
	out = binary.LittleEndian.AppendUint32(out, uint32(e.UniqueID))
	// Unedited records retain the exact original byte representation. Typed
	// edits are authoritative; a raw snapshot must never silently discard them.
	if bytes.Equal(out, e.raw) {
		return bytes.Clone(e.raw), nil
	}
	return out, nil
}

func (f *File) Clone() *File {
	if f == nil {
		return nil
	}
	copy := *f
	copy.Special = bytes.Clone(f.Special)
	if f.Entries != nil {
		copy.Entries = make([]Entry, len(f.Entries))
		for index, entry := range f.Entries {
			copy.Entries[index] = entry.Clone()
		}
	}
	return &copy
}
