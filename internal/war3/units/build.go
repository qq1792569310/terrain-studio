package units

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// Record 保存一条原记录的完整盘字节（含掉落、扩展、库存、技能、随机块）与已解定长值。
// Raw只读共享；Build只在其副本上按原位置重编码定长字段，变长块与未知字节保持原样。
type Record struct {
	Placement
	Raw []byte
}

// Table 是可保存的单位表；版本与子版本沿原文件，缺失文件新建取8/11。
type Table struct {
	Version    int32
	SubVersion int32
	Records    []Record
}

// ParseTable 与Parse共用同一扫描与格式边界；Raw借用一次性复制的私有正文，不借用调用方缓冲。
func ParseTable(data []byte) (*Table, error) {
	file, err := Parse(data)
	if err != nil {
		return nil, err
	}
	data = bytes.Clone(data)
	t := &Table{Version: file.Version, SubVersion: file.SubVersion, Records: make([]Record, len(file.Placements))}
	off := headerSize
	for n := range file.Placements {
		_, next, err := parsePlacement(data, off, uint32(n))
		if err != nil {
			return nil, err
		}
		t.Records[n] = Record{Placement: file.Placements[n], Raw: data[off:next:next]}
		off = next
	}
	return t, nil
}

// encodeFixed 只写Placement持有的定长字段；MP、物品表指针、变长块和随机模式不在此改写。
func encodeFixed(raw []byte, p Placement) {
	copy(raw[:4], p.TypeID[:])
	binary.LittleEndian.PutUint32(raw[4:], uint32(p.Variation))
	for n, v := range [...]float32{p.X, p.Y, p.Z, p.Rotation, p.Scale[0], p.Scale[1], p.Scale[2]} {
		binary.LittleEndian.PutUint32(raw[8+n*4:], math.Float32bits(v))
	}
	raw[36] = p.Flags
	binary.LittleEndian.PutUint32(raw[37:], uint32(p.Owner))
	binary.LittleEndian.PutUint32(raw[43:], uint32(p.HitPoints))
	tail := len(raw) - 12
	binary.LittleEndian.PutUint32(raw[tail:], uint32(p.CustomColor))
	binary.LittleEndian.PutUint32(raw[tail+8:], uint32(p.CreationNumber))
}

// Build 按记录顺序写出；未改记录重编码得到与原字节相同的结果。
func (t *Table) Build() ([]byte, error) {
	if !(t.Version == 7 && t.SubVersion == 9 || t.Version == 8 && t.SubVersion == 11) {
		return nil, fmt.Errorf("units: 不支持写出版本%d/%d", t.Version, t.SubVersion)
	}
	size := headerSize
	for _, r := range t.Records {
		size += len(r.Raw)
	}
	out := make([]byte, headerSize, size)
	copy(out, "W3do")
	binary.LittleEndian.PutUint32(out[4:], uint32(t.Version))
	binary.LittleEndian.PutUint32(out[8:], uint32(t.SubVersion))
	binary.LittleEndian.PutUint32(out[12:], uint32(len(t.Records)))
	for _, r := range t.Records {
		start := len(out)
		out = append(out, r.Raw...)
		encodeFixed(out[start:], r.Placement)
	}
	return out, nil
}

// NewRecord 新建一条放置记录：有同类型模板时复制其变长块（掉落、扩展、库存、技能、随机块），
// 否则取经典空默认（无掉落／库存／技能，随机模式-1，金币12500，警戒-1，英雄等级1）。
// 新实例的HP%、MP%、自定义色与传送门目标恒为-1；定长字段按p写入。V3政策，待原生证。
func NewRecord(subVersion int32, template *Record, p Placement) Record {
	var raw []byte
	p.RandomMode = -1
	if template != nil {
		raw = bytes.Clone(template.Raw)
		p.RandomMode = template.RandomMode
	} else {
		le := binary.LittleEndian
		fixed := 51
		if subVersion == 11 {
			fixed = 55
		}
		raw = make([]byte, fixed, fixed+56)
		if subVersion == 11 {
			le.PutUint32(raw[51:], math.MaxUint32) // 物品表指针-1
		}
		raw = le.AppendUint32(raw, 0)                    // 掉落组数
		raw = le.AppendUint32(raw, 12500)                // 金币
		raw = le.AppendUint32(raw, math.Float32bits(-1)) // 警戒范围
		raw = le.AppendUint32(raw, 1)                    // 英雄等级
		if subVersion == 11 {
			raw = append(raw, make([]byte, 12)...) // 力量／敏捷／智力
		}
		raw = le.AppendUint32(raw, 0)              // 库存数
		raw = le.AppendUint32(raw, 0)              // 技能数
		raw = le.AppendUint32(raw, math.MaxUint32) // 随机模式-1
		raw = append(raw, make([]byte, 12)...)     // 自定义色／传送门／创建号由下方写入
	}
	p.HitPoints, p.CustomColor = -1, -1
	binary.LittleEndian.PutUint32(raw[47:], math.MaxUint32)
	binary.LittleEndian.PutUint32(raw[len(raw)-8:], math.MaxUint32)
	encodeFixed(raw, p)
	return Record{Placement: p, Raw: raw}
}
