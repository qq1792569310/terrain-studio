// Package doo 解析 war3map.doo（装饰物摆放表）。
//
// 布局依据 formats/war3map.doo.md：
//
//	头 16 字节：'W3do' + version + subVersion + count
//	条目固定块 42 字节：typeID(4) variation(4) x/y/z(12) angle(4, 弧度)
//	                     scaleX/Y/Z(12) flags(1) life(1) itemTable(4)
//	变长部分：掉落组数 + 各组物品 + 末尾 4 字节创建编号（允许历史重复）
//	主版本 7 按 ROC 条目布局：不含 itemTable 与掉落组，每条为 38 字节公共字段 + 4 字节创建编号。
//	子版本接受 9 与 11（DotA 系地图实测 7/11 即 ROC 条目布局），写回沿原版本与原子版本。
package doo

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	FileName          = "war3map.doo"
	DefaultVersion    = int32(8)
	DefaultSubVersion = int32(11)
)

// Item keeps the widget drop order: raw item ID first, then signed chance.
// This differs from the chance/ID order in W3I random item tables.
type Item struct {
	TypeID [4]byte
	Chance int32
}

type ItemSet struct{ Items []Item }

// Entry 是一个装饰物摆放记录。
type Entry struct {
	TypeID    [4]byte
	Variation int32
	X, Y, Z   float32
	Angle     float32 // 弧度
	ScaleX    float32
	ScaleY    float32
	ScaleZ    float32
	Flags     byte
	Life      byte
	ItemTable int32
	UniqueID  int32 // Editor creation number; duplicates and -1 are preserved.
	ItemSets  []ItemSet
	raw       []byte
}

// OriginalBytes returns a copy of the parsed source record, not a serialization
// of subsequent typed edits. New records have no original bytes.
func (e Entry) OriginalBytes() []byte { return bytes.Clone(e.raw) }

func (e Entry) Clone() Entry {
	e.raw = bytes.Clone(e.raw)
	sets := e.ItemSets
	if sets != nil {
		e.ItemSets = make([]ItemSet, len(sets))
		for i, set := range sets {
			e.ItemSets[i].Items = append([]Item(nil), set.Items...)
		}
	}
	return e
}

// File 是一个已解析的 war3map.doo。
type File struct {
	Version    int32
	SubVersion int32
	Entries    []Entry
	// Special 是文件尾的特殊装饰物（doo_special），本包只记录原始块。
	Special []byte
}

// Parse 解析 war3map.doo。
func Parse(data []byte) (*File, error) {
	if len(data) < 16 {
		return nil, fmt.Errorf("doo: 文件只有 %d 字节，不足 16 字节头部", len(data))
	}
	if string(data[:4]) != "W3do" {
		return nil, fmt.Errorf("doo: 魔数不是 W3do（%q）", data[:4])
	}
	f := &File{
		Version:    int32(binary.LittleEndian.Uint32(data[4:])),
		SubVersion: int32(binary.LittleEndian.Uint32(data[8:])),
	}
	if !supportedVersion(f.Version, f.SubVersion) {
		return nil, fmt.Errorf("doo: 不支持版本 %d/%d，仅支持经典 ROC 7/9、7/11 与 TFT 8/11 无 skin 布局", f.Version, f.SubVersion)
	}
	roc := f.Version == 7
	minimum := 50
	if roc {
		minimum = 42
	}
	count := int(int32(binary.LittleEndian.Uint32(data[12:])))
	if count < 0 || count > (len(data)-16)/minimum {
		return nil, fmt.Errorf("doo: 条目数 %d 非法", count)
	}
	off := 16
	for i := 0; i < count; i++ {
		entry, next, err := parseEntry(data, off, roc)
		if err != nil {
			return nil, fmt.Errorf("doo: 第 %d 条：%w", i, err)
		}
		f.Entries = append(f.Entries, entry)
		off = next
	}
	if off < len(data) {
		// 尾部是特殊装饰物块；保留原始字节供后续使用。
		f.Special = append([]byte(nil), data[off:]...)
	}
	return f, nil
}

// 主版本 7 一律按 ROC 条目布局，子版本只决定写回的头字段。
func supportedVersion(version, subVersion int32) bool {
	return version == 7 && (subVersion == 9 || subVersion == 11) || version == DefaultVersion && subVersion == DefaultSubVersion
}

// parseEntry 解析一条记录，返回下一条的偏移。
func parseEntry(data []byte, off int, roc bool) (Entry, int, error) {
	start := off
	fixed := 42
	if roc {
		fixed = 38
	}
	if off+fixed > len(data) {
		return Entry{}, 0, fmt.Errorf("doo: 固定块越界（偏移 %d，文件 %d 字节）", off, len(data))
	}
	block := data[off : off+fixed]
	var e Entry
	copy(e.TypeID[:], block[0:4])
	e.Variation = int32(binary.LittleEndian.Uint32(block[4:]))
	e.X = math.Float32frombits(binary.LittleEndian.Uint32(block[8:]))
	e.Y = math.Float32frombits(binary.LittleEndian.Uint32(block[12:]))
	e.Z = math.Float32frombits(binary.LittleEndian.Uint32(block[16:]))
	e.Angle = math.Float32frombits(binary.LittleEndian.Uint32(block[20:]))
	e.ScaleX = math.Float32frombits(binary.LittleEndian.Uint32(block[24:]))
	e.ScaleY = math.Float32frombits(binary.LittleEndian.Uint32(block[28:]))
	e.ScaleZ = math.Float32frombits(binary.LittleEndian.Uint32(block[32:]))
	e.Flags = block[36]
	e.Life = block[37]
	// ROC 没有掉落字段；-1 表示不存在外部表，不从创建编号误读。
	e.ItemTable = -1
	if !roc {
		e.ItemTable = int32(binary.LittleEndian.Uint32(block[38:]))
	}
	off += fixed

	// 掉落物品组。
	if !roc {
		if off+4 > len(data) {
			return Entry{}, 0, fmt.Errorf("doo: 掉落组数缺失")
		}
		sets := int(int32(binary.LittleEndian.Uint32(data[off:])))
		off += 4
		if sets < 0 || sets > 1<<20 || sets > (len(data)-off)/4 {
			return Entry{}, 0, fmt.Errorf("doo: 掉落组数 %d 非法", sets)
		}
		for i := 0; i < sets; i++ {
			if off+4 > len(data) {
				return Entry{}, 0, fmt.Errorf("doo: 掉落组 %d 缺失", i)
			}
			items := int(int32(binary.LittleEndian.Uint32(data[off:])))
			off += 4
			if items < 0 || items > 1<<20 || items > (len(data)-off)/8 {
				return Entry{}, 0, fmt.Errorf("doo: 掉落组 %d 的物品数 %d 非法", i, items)
			}
			set := ItemSet{Items: make([]Item, items)}
			for j := range set.Items {
				copy(set.Items[j].TypeID[:], data[off:off+4])
				set.Items[j].Chance = int32(binary.LittleEndian.Uint32(data[off+4:]))
				off += 8
			}
			e.ItemSets = append(e.ItemSets, set)
		}
	}
	// 末尾创建编号。序列化不能擅自去重或重分配。
	if off+4 > len(data) {
		return Entry{}, 0, fmt.Errorf("doo: 创建编号缺失")
	}
	e.UniqueID = int32(binary.LittleEndian.Uint32(data[off:]))
	off += 4
	e.raw = bytes.Clone(data[start:off])
	return e, off, nil
}

// TypeIDString 把 4 字符 ID 转成可显示字符串。
func (e Entry) TypeIDString() string {
	out := make([]byte, 4)
	for i, c := range e.TypeID {
		if c >= 0x20 && c < 0x7F {
			out[i] = c
		} else {
			out[i] = '?'
		}
	}
	return string(out)
}
