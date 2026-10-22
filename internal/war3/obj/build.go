package obj

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

// Build preserves source block membership and order, including unusual NewID
// values and repeated IDs/modifications. Entries is the sole mutable record list;
// original records must precede custom records, as they do on disk.
func (t *Table) Build() ([]byte, error) {
	if t == nil {
		return nil, fmt.Errorf("obj: 表为空")
	}
	if t.Version != 1 && t.Version != 2 {
		return nil, fmt.Errorf("obj: 不支持版本 %d", t.Version)
	}
	if t.UnknownTail != t.originalUnknownTail {
		return nil, fmt.Errorf("obj: 不支持改变未知尾部的解释状态")
	}
	if t.UnknownTail && (t.Leveled != t.originalLeveled || !sameEntries(t.Entries, t.opaqueEntries)) {
		return nil, fmt.Errorf("obj: 不支持编辑含未知尾部的物编，只能原样保留")
	}
	if !t.UnknownTail && len(t.Tail) != 0 && !(len(t.Tail) == 4 && binary.LittleEndian.Uint32(t.Tail) == 0) {
		return nil, fmt.Errorf("obj: 存在无法识别的尾部，不能序列化编辑")
	}
	var originalCount int
	customSeen := false
	for index, entry := range t.Entries {
		switch entry.Block {
		case OriginalBlock:
			if customSeen {
				return nil, fmt.Errorf("obj: 第 %d 条原版记录位于自定义块之后，拒绝静默重排", index)
			}
			originalCount++
		case CustomBlock:
			customSeen = true
		default:
			return nil, fmt.Errorf("obj: 第 %d 条所属块无效", index)
		}
	}
	if originalCount > 1<<24 || len(t.Entries)-originalCount > 1<<24 {
		return nil, fmt.Errorf("obj: 条目数超出支持范围")
	}
	out := binary.LittleEndian.AppendUint32(nil, uint32(t.Version))
	out = binary.LittleEndian.AppendUint32(out, uint32(originalCount))
	for index, entry := range t.Entries {
		if index == originalCount {
			out = binary.LittleEndian.AppendUint32(out, uint32(len(t.Entries)-originalCount))
		}
		encoded, err := entry.build(t.Leveled)
		if err != nil {
			return nil, fmt.Errorf("obj: 第 %d 条：%w", index, err)
		}
		out = append(out, encoded...)
	}
	if originalCount == len(t.Entries) {
		out = binary.LittleEndian.AppendUint32(out, 0)
	}
	out = append(out, t.Tail...)
	if t.UnknownTail {
		if !bytes.Equal(out, t.original) {
			return nil, fmt.Errorf("obj: 不支持编辑含未知尾部的物编，只能原样保留")
		}
		return bytes.Clone(t.original), nil
	}
	return out, nil
}

func (e Entry) build(leveled bool) ([]byte, error) {
	if len(e.Mods) > 1<<20 {
		return nil, fmt.Errorf("修改数超出支持范围")
	}
	if e.raw != nil {
		_, next, err := parseEntry(e.raw, 0, e.rawLeveled)
		if err != nil || next != len(e.raw) {
			return nil, fmt.Errorf("原始条目长度无效：%v", err)
		}
	}
	out := append([]byte(nil), e.OldID[:]...)
	out = append(out, e.NewID[:]...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(e.Mods)))
	for index, mod := range e.Mods {
		out = append(out, mod.FieldID[:]...)
		out = binary.LittleEndian.AppendUint32(out, uint32(mod.Type))
		if leveled {
			out = binary.LittleEndian.AppendUint32(out, uint32(mod.Level))
			out = binary.LittleEndian.AppendUint32(out, uint32(mod.DataPtr))
		} else if mod.Level != 0 || mod.DataPtr != 0 {
			return nil, fmt.Errorf("修改 %d 含等级/数据指针，不能写入无等级布局", index)
		}
		switch mod.Type {
		case ValueInt:
			out = binary.LittleEndian.AppendUint32(out, uint32(mod.Value))
		case ValueReal, ValueUnreal:
			out = binary.LittleEndian.AppendUint32(out, math.Float32bits(mod.Real))
		case ValueString:
			if strings.IndexByte(mod.String, 0) >= 0 {
				return nil, fmt.Errorf("修改 %d 字符串含内嵌 NUL", index)
			}
			out = append(out, []byte(mod.String)...)
			out = append(out, 0)
		default:
			return nil, fmt.Errorf("修改 %d 值类型 %d 不支持", index, mod.Type)
		}
		out = append(out, mod.EndMarker[:]...)
	}
	if bytes.Equal(out, e.raw) {
		return bytes.Clone(e.raw), nil
	}
	return out, nil
}

func cloneEntries(entries []Entry) []Entry {
	if entries == nil {
		return nil
	}
	out := make([]Entry, len(entries))
	for index, entry := range entries {
		out[index] = entry.Clone()
	}
	return out
}

// Compare even inactive typed union members: an opaque source is read-only,
// rather than an opportunity to edit fields the current writer happens to omit.
func sameEntries(a, b []Entry) bool {
	if len(a) != len(b) {
		return false
	}
	for index, entry := range a {
		other := b[index]
		if entry.OldID != other.OldID || entry.NewID != other.NewID || entry.Block != other.Block || len(entry.Mods) != len(other.Mods) {
			return false
		}
		for m, value := range entry.Mods {
			v := other.Mods[m]
			if value.FieldID != v.FieldID || value.Type != v.Type || value.Level != v.Level || value.DataPtr != v.DataPtr || value.EndMarker != v.EndMarker || value.Value != v.Value || value.String != v.String || math.Float32bits(value.Real) != math.Float32bits(v.Real) {
				return false
			}
		}
	}
	return true
}

func (t *Table) Clone() *Table {
	if t == nil {
		return nil
	}
	out := *t
	out.Entries = cloneEntries(t.Entries)
	out.Tail = bytes.Clone(t.Tail)
	out.original = bytes.Clone(t.original)
	out.opaqueEntries = cloneEntries(t.opaqueEntries)
	out.Reindex()
	return &out
}
