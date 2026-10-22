// Package obj preserves classic v1/v2 object tables and supplies the existing
// typed display lookup. Original/custom membership, data pointers, end markers,
// numeric bit patterns and known padding survive parsing and serialization.
//
// 布局依据 formats/object-binary-w3u-family.md 与上游实现：
//
//	header: version(i32)，随后依次为原版/自定义块，各为 count(i32) + Entry[]
//	entry:  oldID(4) newID(4) modCount(i32) + modCount × mod
//	mod:    fieldID(4) vtype(i32) [level(i32) + dataPtr(i32)，仅 w3d/w3a/w3q 这类"带等级"表]
//	        + 值（vtype 3 = NUL 结尾字符串；0/1/2 = 4 字节）+ 结束标记(4)
package obj

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// 值类型。
const (
	ValueInt    = 0
	ValueReal   = 1
	ValueUnreal = 2
	ValueString = 3
)

// Modification 是一条物编修改。
type Modification struct {
	FieldID   [4]byte
	Value     int32
	Real      float32
	String    string
	Type      int32
	Level     int32
	DataPtr   int32
	EndMarker [4]byte
}

// Block records the actual on-disk table. Never infer it from NewID: third-party
// maps can put nonzero NewID in the original block or zero in the custom block.
type Block uint8

const (
	OriginalBlock Block = iota
	CustomBlock
)

// FieldString 返回 4 字符字段名。
func (m Modification) FieldString() string { return string(m.FieldID[:]) }

// Entry 是一条物编条目。
type Entry struct {
	OldID      [4]byte // 基础（父）ID
	NewID      [4]byte // 本条目 ID
	Mods       []Modification
	Block      Block
	raw        []byte
	rawLeveled bool
}

func (e Entry) OriginalBytes() []byte { return bytes.Clone(e.raw) }
func (e Entry) Clone() Entry {
	e.raw = bytes.Clone(e.raw)
	if e.Mods != nil {
		e.Mods = append([]Modification{}, e.Mods...)
	}
	return e
}

// Table 是一张物编表。
type Table struct {
	Version             int32
	Entries             []Entry
	Leveled             bool
	Tail                []byte
	UnknownTail         bool // Preserved but uneditable through the typed codec.
	byID                map[[4]byte]*Entry
	original            []byte
	originalUnknownTail bool
	originalLeveled     bool
	opaqueEntries       []Entry
}

// Find 按 ID 查找条目。
func (t *Table) Find(id [4]byte) (*Entry, bool) {
	if t == nil {
		return nil, false
	}
	entry, ok := t.byID[id]
	return entry, ok
}

// Parse 解析物编表（leveled 为 true 表示 w3d/w3a/w3q 这类带等级的表）。
func Parse(data []byte, leveled bool) (*Table, error) {
	return parse(data, leveled, false)
}

// ParsePreservingTail retains an unrecognized trailing block without claiming
// to understand it. Such a table can only be built unchanged; typed edits fail.
func ParsePreservingTail(data []byte, leveled bool) (*Table, error) {
	return parse(data, leveled, true)
}

func parse(data []byte, leveled, preserveTail bool) (*Table, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("obj: 文件只有 %d 字节", len(data))
	}
	t := &Table{Version: int32(binary.LittleEndian.Uint32(data[:4])), Leveled: leveled}
	if t.Version != 1 && t.Version != 2 {
		return nil, fmt.Errorf("obj: 不支持版本 %d（仅支持经典版本 1/2）", t.Version)
	}
	off := 4
	readBlock := func() (int, error) {
		if off+4 > len(data) {
			return 0, fmt.Errorf("obj: 计数越界")
		}
		count := int(int32(binary.LittleEndian.Uint32(data[off:])))
		off += 4
		if count < 0 || count > 1<<24 || count > (len(data)-off)/12 {
			return 0, fmt.Errorf("obj: 条目数 %d 非法", count)
		}
		// 注意：版本 1/2 的头部布局相同（version + 两个块的 count），
		// 上游格式文档（object-binary-w3u-family.md §2）与实测文件一致：
		// 每个块是「count + 条目」，没有额外的扩展计数。
		return count, nil
	}
	for block := 0; block < 2; block++ {
		count, err := readBlock()
		if err != nil {
			return nil, err
		}
		for i := 0; i < count; i++ {
			entry, next, err := parseEntry(data, off, leveled)
			if err != nil {
				return nil, fmt.Errorf("obj: 第 %d 块第 %d 条：%w", block, i, err)
			}
			entry.Block = Block(block)
			t.Entries = append(t.Entries, entry)
			off = next
		}
	}
	// 部分经典编辑器附带四个零字节；其它尾部不应被静默当作解析成功。
	if off != len(data) && !(len(data)-off == 4 && binary.LittleEndian.Uint32(data[off:]) == 0) {
		if !preserveTail {
			return nil, fmt.Errorf("obj: 存在无法识别的尾部（%d 字节）", len(data)-off)
		}
		t.UnknownTail = true
	}
	t.Tail = bytes.Clone(data[off:])
	t.originalUnknownTail = t.UnknownTail
	t.originalLeveled = leveled
	t.original = bytes.Clone(data)
	if t.UnknownTail {
		t.opaqueEntries = cloneEntries(t.Entries)
	}
	t.Reindex()
	return t, nil
}

func parseEntry(data []byte, off int, leveled bool) (Entry, int, error) {
	start := off
	var e Entry
	if off+12 > len(data) {
		return e, 0, fmt.Errorf("条目头越界")
	}
	copy(e.OldID[:], data[off:off+4])
	copy(e.NewID[:], data[off+4:off+8])
	nMods := int(int32(binary.LittleEndian.Uint32(data[off+8:])))
	off += 12
	minimum := 12
	if leveled {
		minimum += 8
	}
	if nMods < 0 || nMods > 1<<20 || nMods > (len(data)-off)/minimum {
		return e, 0, fmt.Errorf("修改数 %d 非法", nMods)
	}
	for m := 0; m < nMods; m++ {
		var mod Modification
		if off+9 > len(data) {
			return e, 0, fmt.Errorf("修改头越界")
		}
		copy(mod.FieldID[:], data[off:off+4])
		mod.Type = int32(binary.LittleEndian.Uint32(data[off+4:]))
		off += 8
		if leveled {
			if off+8 > len(data) {
				return e, 0, fmt.Errorf("等级字段越界")
			}
			mod.Level = int32(binary.LittleEndian.Uint32(data[off:]))
			mod.DataPtr = int32(binary.LittleEndian.Uint32(data[off+4:]))
			off += 8
		}
		switch mod.Type {
		case ValueString:
			end := -1
			for j := off; j < len(data); j++ {
				if data[j] == 0 {
					end = j
					break
				}
			}
			if end < 0 {
				return e, 0, fmt.Errorf("字符串值缺少 NUL")
			}
			mod.String = string(data[off:end])
			off = end + 1
		case ValueInt:
			if off+4 > len(data) {
				return e, 0, fmt.Errorf("整数值越界")
			}
			mod.Value = int32(binary.LittleEndian.Uint32(data[off:]))
			off += 4
		case ValueReal, ValueUnreal:
			if off+4 > len(data) {
				return e, 0, fmt.Errorf("实数值越界")
			}
			mod.Real = float32frombits(binary.LittleEndian.Uint32(data[off:]))
			off += 4
		default:
			return e, 0, fmt.Errorf("不支持的值类型 %d", mod.Type)
		}
		if off+4 > len(data) {
			return e, 0, fmt.Errorf("修改结束标记越界")
		}
		copy(mod.EndMarker[:], data[off:off+4])
		off += 4
		e.Mods = append(e.Mods, mod)
	}
	e.raw = bytes.Clone(data[start:off])
	e.rawLeveled = leveled
	return e, off, nil
}

// Reindex refreshes the legacy display lookup after explicit structural edits.
// Duplicate IDs intentionally retain the previous last-entry-wins behavior.
func (t *Table) Reindex() {
	if t == nil {
		return
	}
	t.byID = make(map[[4]byte]*Entry, len(t.Entries))
	for i := range t.Entries {
		entry := &t.Entries[i]
		id := entry.NewID
		if isZeroID(id) {
			id = entry.OldID
		}
		t.byID[id] = entry
	}
}

// Resolve 沿父链查找字段值：先在 id 自己的修改里找，再依次向上查找。
// 返回找到的值与一个 bool；字符串用 StringValue，整数用 IntValue。
func (t *Table) ResolveString(id [4]byte, field string) (string, bool) {
	seen := map[[4]byte]bool{}
	for {
		if seen[id] {
			return "", false
		}
		seen[id] = true
		entry, ok := t.Find(id)
		if !ok {
			return "", false
		}
		for _, mod := range entry.Mods {
			if mod.FieldString() == field && mod.Type == ValueString {
				return mod.String, true
			}
		}
		if entry.OldID == id || isZeroID(entry.OldID) {
			return "", false
		}
		id = entry.OldID
	}
}

// ResolveInt 沿父链查找整数字段（如 dvar 的变化数）。
func (t *Table) ResolveInt(id [4]byte, field string) (int32, bool) {
	seen := map[[4]byte]bool{}
	for {
		if seen[id] {
			return 0, false
		}
		seen[id] = true
		entry, ok := t.Find(id)
		if !ok {
			return 0, false
		}
		for _, mod := range entry.Mods {
			if mod.FieldString() == field && mod.Type == ValueInt {
				return mod.Value, true
			}
		}
		if entry.OldID == id || isZeroID(entry.OldID) {
			return 0, false
		}
		id = entry.OldID
	}
}

// BaseID 沿父链找到第一个"非本表自定义"的 ID（即标准 ID）。
func (t *Table) BaseID(id [4]byte) [4]byte {
	seen := map[[4]byte]bool{}
	current := id
	for {
		if seen[current] {
			return current
		}
		seen[current] = true
		entry, ok := t.Find(current)
		if !ok {
			return current
		}
		if entry.OldID == current || isZeroID(entry.OldID) {
			return current
		}
		current = entry.OldID
	}
}

func isZeroID(id [4]byte) bool {
	return id[0] == 0 && id[1] == 0 && id[2] == 0 && id[3] == 0
}

func float32frombits(v uint32) float32 { return math.Float32frombits(v) }
