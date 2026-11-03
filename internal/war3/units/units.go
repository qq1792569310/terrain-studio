// Package units 只读解析经典ROC 7/9及TFT 8/11、无skin扩展的单位／物品摆放表。
// 变长扫描沿 TerrainCopy internal/war3/units/units.go，格式见其 formats/war3map.units.md。
package units

import (
	"encoding/binary"
	"fmt"
	"math"
)

const FileName = "war3mapUnits.doo"

const headerSize = 16

// File 拥有按原记录顺序排列的值目录，不借用输入缓冲。
type File struct {
	Version    int32
	SubVersion int32
	Placements []Placement
}

// Placement 保存显示所需的原字段；Ordinal 是零基原序号，创建号不保证唯一。
type Placement struct {
	Ordinal        uint32
	TypeID         [4]byte
	Variation      int32
	X, Y, Z        float32
	Rotation       float32
	Scale          [3]float32
	Flags          byte
	Owner          int32
	HitPoints      int32
	CustomColor    int32
	CreationNumber int32
	RandomMode     int32
}

// Parse 在唯一外部字节边界校验布局，成功后调用者可释放或改写 data。
func Parse(data []byte) (*File, error) {
	if len(data) < headerSize {
		return nil, fmt.Errorf("units: 文件只有%d字节，不足16字节头部", len(data))
	}
	if string(data[:4]) != "W3do" {
		return nil, fmt.Errorf("units: 魔数不是W3do")
	}
	f := &File{
		Version:    int32(binary.LittleEndian.Uint32(data[4:])),
		SubVersion: int32(binary.LittleEndian.Uint32(data[8:])),
	}
	minimumPlacementSize := 107
	switch {
	case f.Version == 7 && f.SubVersion == 9:
		minimumPlacementSize = 91
	case f.Version == 8 && f.SubVersion == 11:
	default:
		return nil, fmt.Errorf("units: 不支持版本%d/%d，仅支持经典7/9或8/11无skin布局", f.Version, f.SubVersion)
	}
	count := int(int32(binary.LittleEndian.Uint32(data[12:])))
	if count < 0 || count > (len(data)-headerSize)/minimumPlacementSize {
		return nil, fmt.Errorf("units: 条目数%d非法", count)
	}
	if count != 0 {
		f.Placements = make([]Placement, count)
	}
	off := headerSize
	for ordinal := range f.Placements {
		placement, next, err := parsePlacement(data, off, uint32(ordinal))
		if err != nil {
			return nil, fmt.Errorf("units: 条目%d: %w", ordinal, err)
		}
		f.Placements[ordinal], off = placement, next
	}
	if off != len(data) {
		return nil, fmt.Errorf("units: 条目后存在%d字节未知尾部（偏移%d）", len(data)-off, off)
	}
	return f, nil
}

func parsePlacement(data []byte, off int, ordinal uint32) (Placement, int, error) {
	// Parse已核精确pair；此处只按原subversion选择固定段与掉落后扩展，不重建布局政策。
	fixedBlockSize, extendedBlockSize := 55, 24
	if binary.LittleEndian.Uint32(data[8:]) == 9 {
		fixedBlockSize, extendedBlockSize = 51, 12
	}
	start := off
	if len(data)-off < fixedBlockSize {
		return Placement{}, 0, fmt.Errorf("固定块越界（偏移%d）", off)
	}
	fixed := data[off : off+fixedBlockSize]
	off += fixedBlockSize
	if len(data)-off < 4 {
		return Placement{}, 0, fmt.Errorf("掉落组计数越界（偏移%d）", off)
	}
	nDrop := int(int32(binary.LittleEndian.Uint32(data[off:])))
	off += 4
	if nDrop < 0 || nDrop > (len(data)-off)/4 {
		return Placement{}, 0, fmt.Errorf("掉落组数%d非法（偏移%d）", nDrop, off-4)
	}
	for group := 0; group < nDrop; group++ {
		if len(data)-off < 4 {
			return Placement{}, 0, fmt.Errorf("掉落组%d计数越界（偏移%d）", group, off)
		}
		nItems := int(int32(binary.LittleEndian.Uint32(data[off:])))
		off += 4
		if nItems < 0 || nItems > (len(data)-off)/8 {
			return Placement{}, 0, fmt.Errorf("掉落组%d记录越界（偏移%d，%d条）", group, off, nItems)
		}
		off += nItems * 8
	}
	if len(data)-off < extendedBlockSize {
		return Placement{}, 0, fmt.Errorf("扩展块越界（偏移%d）", off)
	}
	off += extendedBlockSize
	if len(data)-off < 4 {
		return Placement{}, 0, fmt.Errorf("库存计数越界（偏移%d）", off)
	}
	nInv := int(int32(binary.LittleEndian.Uint32(data[off:])))
	off += 4
	if nInv < 0 || nInv > (len(data)-off)/8 {
		return Placement{}, 0, fmt.Errorf("库存记录越界（偏移%d，%d条）", off, nInv)
	}
	off += nInv * 8
	if len(data)-off < 4 {
		return Placement{}, 0, fmt.Errorf("技能计数越界（偏移%d）", off)
	}
	nAb := int(int32(binary.LittleEndian.Uint32(data[off:])))
	off += 4
	if nAb < 0 || nAb > (len(data)-off)/12 {
		return Placement{}, 0, fmt.Errorf("技能记录越界（偏移%d，%d条）", off, nAb)
	}
	off += nAb * 12
	if len(data)-off < 4 {
		return Placement{}, 0, fmt.Errorf("随机模式越界（偏移%d）", off)
	}
	mode := int32(binary.LittleEndian.Uint32(data[off:]))
	off += 4
	switch mode {
	case -1:
	case 0:
		// 经典来源的此分支恰有4字节，不尝试其它长度。
		if len(data)-off < 4 {
			return Placement{}, 0, fmt.Errorf("随机模式0正文越界（偏移%d）", off)
		}
		off += 4
	case 1:
		if len(data)-off < 8 {
			return Placement{}, 0, fmt.Errorf("随机模式1正文越界（偏移%d）", off)
		}
		off += 8
	case 2:
		if len(data)-off < 4 {
			return Placement{}, 0, fmt.Errorf("随机表计数越界（偏移%d）", off)
		}
		nRandom := int(int32(binary.LittleEndian.Uint32(data[off:])))
		off += 4
		if nRandom < 0 || nRandom > (len(data)-off)/8 {
			return Placement{}, 0, fmt.Errorf("随机表记录越界（偏移%d，%d条）", off, nRandom)
		}
		off += nRandom * 8
	default:
		return Placement{}, 0, fmt.Errorf("未知随机模式%d（偏移%d）", mode, off-4)
	}
	if len(data)-off < 12 {
		return Placement{}, 0, fmt.Errorf("尾块越界（偏移%d）", off)
	}
	p := Placement{
		Ordinal:        ordinal,
		Variation:      int32(binary.LittleEndian.Uint32(fixed[4:])),
		X:              math.Float32frombits(binary.LittleEndian.Uint32(fixed[8:])),
		Y:              math.Float32frombits(binary.LittleEndian.Uint32(fixed[12:])),
		Z:              math.Float32frombits(binary.LittleEndian.Uint32(fixed[16:])),
		Rotation:       math.Float32frombits(binary.LittleEndian.Uint32(fixed[20:])),
		Scale:          [3]float32{math.Float32frombits(binary.LittleEndian.Uint32(fixed[24:])), math.Float32frombits(binary.LittleEndian.Uint32(fixed[28:])), math.Float32frombits(binary.LittleEndian.Uint32(fixed[32:]))},
		Flags:          fixed[36],
		Owner:          int32(binary.LittleEndian.Uint32(fixed[37:])),
		HitPoints:      int32(binary.LittleEndian.Uint32(fixed[43:])),
		CustomColor:    int32(binary.LittleEndian.Uint32(data[off:])),
		CreationNumber: int32(binary.LittleEndian.Uint32(data[off+8:])),
		RandomMode:     mode,
	}
	copy(p.TypeID[:], fixed[:4])
	for field, value := range [...]float32{p.X, p.Y, p.Z, p.Rotation, p.Scale[0], p.Scale[1], p.Scale[2]} {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return Placement{}, 0, fmt.Errorf("变换含非有限值（偏移%d）", start+8+field*4)
		}
	}
	return p, off + 12, nil
}
