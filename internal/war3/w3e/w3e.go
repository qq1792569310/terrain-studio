// Package w3e 处理 war3map.w3e 地形（地形顶点）文件：
// 文件头 + 7 字节/点的 地形顶点 数组（formats/war3map.w3e.md）。
package w3e

import (
	"encoding/binary"
	"fmt"
	"math"
)

// TPBytes 是每个 地形顶点 的字节数。
const TPBytes = 7

// 头部固定部分长度（魔数4 + 版本4 + 底图1 + 自定义标志4 + 两个计数8）。
const fixedHeaderSize = 21

// TailSize 是头尾宽高中心 4 个字段的长度。
const TailSize = 16

// magic 为 W3E! 魔数。
var magic = [4]byte{'W', '3', 'E', '!'}

// 地形顶点 字段位掩码（byte2-3 水字 / byte4 / byte5 / byte6）。
const (
	GroundHeightMask uint16 = 0x3FFF // 原引擎地面高度只消费低14位，高两位保留为源字节。
	WaterMask        uint16 = 0x3FFF // 水面高度（低 14 位）
	BoundaryFlag     uint16 = 0x4000 // 边界地形格 标志（水字 bit14）
	RampFlag         byte   = 0x10   // 斜坡（byte4 bit4）
	BlightFlag       byte   = 0x20   // 腐地（byte4 bit5）
	WaterFlag        byte   = 0x40   // 有水（byte4 bit6）
	BoundaryTileFlag byte   = 0x80   // 编辑器边界（byte4 bit7），并非悬崖标志
	GroundIdxMask    byte   = 0x0F   // 地面纹理索引（byte4 低 4 位）
	CliffIdxMask     byte   = 0x0F   // 悬崖纹理索引（byte6 高 4 位）
	NoCliffIndex     int    = 15     // 悬崖索引 15 表示该点无悬崖纹理
	ZeroHeight       uint16 = 0x2000 // 高度零点（8192）
	LayerHeight      int    = 512    // 一个悬崖层的 原始高度
)

// CliffOverlayF 为保持源码兼容而保留。该位表示边界，
// 不表示悬崖覆盖。Deprecated: 请使用 BoundaryTileFlag。
const CliffOverlayF = BoundaryTileFlag

// Terrain 表示一个已解析的 w3e。
type Terrain struct {
	Version     int32     // 当前支持经典 v11；v12 使用不同的 8 字节布局
	MainTileset byte      // 底图字符（L/F/W/...）
	Custom      int32     // 自定义地形标志（0=按 main_tileset 回退）
	GroundIDs   [][4]byte // 地面纹理 ID；文件可超过 16 项，v11 索引只能寻址前 16 项
	CliffIDs    [][4]byte // 悬崖纹理 ID；v11 索引 15 保留
	Width       int32     // X 方向 地形顶点 数，不强制编辑器的地图尺寸步长
	Height      int32     // Y 方向 地形顶点 数
	CenterX     float32   // 中心 X 世界偏移（地形顶点 (0,0) 的世界 X）
	CenterY     float32   // 中心 Y 世界偏移
	Points      []byte    // Width*Height*7 字节，行主序
}

// Parse 解析 war3map.w3e。
// 文件头的悬崖计数位于地面 ID 表之后（偏移 17+4G），
// 头总长为 21+4G+4C+16。版本与位布局的联网/实图依据见 formats/audit-terrain.md。
func Parse(data []byte) (*Terrain, error) {
	if len(data) < fixedHeaderSize || string(data[:4]) != string(magic[:]) {
		return nil, fmt.Errorf("w3e: 魔数不是 W3E!（%d 字节）", len(data))
	}
	t := &Terrain{
		Version:     int32(binary.LittleEndian.Uint32(data[4:])),
		MainTileset: data[8],
		Custom:      int32(binary.LittleEndian.Uint32(data[9:])),
	}
	if t.Version != 11 {
		return nil, fmt.Errorf("w3e: 不支持版本 %d；当前支持 v11 的 7 字节 地形顶点，v12 为不同的 8 字节布局", t.Version)
	}
	numGround := int(int32(binary.LittleEndian.Uint32(data[13:])))
	if numGround < 0 || numGround > (len(data)-fixedHeaderSize)/4 {
		return nil, fmt.Errorf("w3e: 地面调色板计数非法（计数=%d，文件 %d 字节）", numGround, len(data))
	}
	off := 17
	for i := 0; i < numGround; i++ {
		var id [4]byte
		copy(id[:], data[off:])
		t.GroundIDs = append(t.GroundIDs, id)
		off += 4
	}
	numCliff := int(int32(binary.LittleEndian.Uint32(data[off:])))
	off += 4
	if numCliff < 0 || len(data)-off < TailSize || numCliff > (len(data)-off-TailSize)/4 {
		return nil, fmt.Errorf("w3e: 悬崖调色板计数非法（计数=%d，文件 %d 字节）", numCliff, len(data))
	}
	for i := 0; i < numCliff; i++ {
		var id [4]byte
		copy(id[:], data[off:])
		t.CliffIDs = append(t.CliffIDs, id)
		off += 4
	}
	t.Width = int32(binary.LittleEndian.Uint32(data[off:]))
	off += 4
	t.Height = int32(binary.LittleEndian.Uint32(data[off:]))
	off += 4
	t.CenterX = math.Float32frombits(binary.LittleEndian.Uint32(data[off:]))
	off += 4
	t.CenterY = math.Float32frombits(binary.LittleEndian.Uint32(data[off:]))
	off += 4
	if t.Width <= 0 || t.Height <= 0 {
		return nil, fmt.Errorf("w3e: 非法尺寸 %dx%d", t.Width, t.Height)
	}
	// 在乘以 7 或转换为 int 之前先比较点数：
	// 即使宽高均为正 int32，计算字节数也可能溢出 64 位整数。
	pointCount := int64(t.Width) * int64(t.Height)
	if pointCount > int64((len(data)-off)/TPBytes) {
		return nil, fmt.Errorf("w3e: 地形顶点 数据区不足（需要 %d 个点，实际 %d 字节）", pointCount, len(data)-off)
	}
	need := int(pointCount) * TPBytes
	if len(data)-off != need {
		return nil, fmt.Errorf("w3e: 地形顶点 数据后存在 %d 字节未知尾部，不支持此布局", len(data)-off-need)
	}
	t.Points = make([]byte, need)
	copy(t.Points, data[off:off+need])
	return t, nil
}

// Build 序列化（与 Parse 字节级可逆）。
func (t *Terrain) Build() []byte {
	out := make([]byte, 0, fixedHeaderSize+4*(len(t.GroundIDs)+len(t.CliffIDs))+TailSize+len(t.Points))
	out = append(out, magic[:]...)
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], uint32(t.Version))
	out = append(out, tmp[:]...)
	out = append(out, t.MainTileset)
	binary.LittleEndian.PutUint32(tmp[:], uint32(t.Custom))
	out = append(out, tmp[:]...)
	binary.LittleEndian.PutUint32(tmp[:], uint32(len(t.GroundIDs)))
	out = append(out, tmp[:]...)
	for _, id := range t.GroundIDs {
		out = append(out, id[:]...)
	}
	binary.LittleEndian.PutUint32(tmp[:], uint32(len(t.CliffIDs)))
	out = append(out, tmp[:]...)
	for _, id := range t.CliffIDs {
		out = append(out, id[:]...)
	}
	binary.LittleEndian.PutUint32(tmp[:], uint32(t.Width))
	out = append(out, tmp[:]...)
	binary.LittleEndian.PutUint32(tmp[:], uint32(t.Height))
	out = append(out, tmp[:]...)
	binary.LittleEndian.PutUint32(tmp[:], math.Float32bits(t.CenterX))
	out = append(out, tmp[:]...)
	binary.LittleEndian.PutUint32(tmp[:], math.Float32bits(t.CenterY))
	out = append(out, tmp[:]...)
	out = append(out, t.Points...)
	return out
}

// Clone 深拷贝（含 地形顶点 数据）。
func (t *Terrain) Clone() *Terrain {
	c := *t
	c.GroundIDs = append([][4]byte(nil), t.GroundIDs...)
	c.CliffIDs = append([][4]byte(nil), t.CliffIDs...)
	c.Points = append([]byte(nil), t.Points...)
	return &c
}

// tpOffset 返回 (col,row) 的 地形顶点 字节偏移（越界 panic，调用方须先校验）。
func (t *Terrain) tpOffset(col, row int) int {
	if col < 0 || row < 0 || col >= int(t.Width) || row >= int(t.Height) {
		panic(fmt.Sprintf("w3e: 地形顶点 (%d,%d) 越界（尺寸 %dx%d）", col, row, t.Width, t.Height))
	}
	return (row*int(t.Width) + col) * TPBytes
}

// GetTP 返回 (col,row) 的 7 字节 地形顶点 切片（直接引用内部数据，勿越界写）。
func (t *Terrain) GetTP(col, row int) []byte {
	off := t.tpOffset(col, row)
	return t.Points[off : off+TPBytes]
}

// SetTP 覆盖 (col,row) 的 7 字节 地形顶点。
func (t *Terrain) SetTP(col, row int, tp []byte) {
	off := t.tpOffset(col, row)
	copy(t.Points[off:off+TPBytes], tp[:TPBytes])
}

// TilesetName 返回底图字符的中文描述（查不到返回"未知"）。
func (t *Terrain) TilesetID() string {
	return string(t.MainTileset)
}

// ---- 地形顶点 字段读写（作用于 7 字节切片） ----

// Height 返回地面高度 原始值（0-1 字节 uint16）。
func Height(tp []byte) uint16 { return binary.LittleEndian.Uint16(tp[0:]) }

// SetHeight 写入地面高度 原始值。
func SetHeight(tp []byte, h uint16) { binary.LittleEndian.PutUint16(tp[0:], h) }

// GroundHeight 返回合法地面高度字段；Height仍读取完整原word，不改变事实接口。
func GroundHeight(tp []byte) uint16 { return Height(tp) & GroundHeightMask }

// SetGroundHeight 只替换低14位；越界时返回false且不改原字节。
func SetGroundHeight(tp []byte, h uint16) bool {
	if h > GroundHeightMask {
		return false
	}
	SetHeight(tp, Height(tp)&^GroundHeightMask|h)
	return true
}

// WaterWord 返回水面字（2-3 字节）。
func WaterWord(tp []byte) uint16 { return binary.LittleEndian.Uint16(tp[2:]) }

// SetWaterWord 写入水面字。
func SetWaterWord(tp []byte, w uint16) { binary.LittleEndian.PutUint16(tp[2:], w) }

// WaterLevel 返回水面高度（水字低 14 位）。
func WaterLevel(tp []byte) uint16 { return WaterWord(tp) & WaterMask }

// IsBoundary 返回是否边界地形格（水字 bit14）。
func IsBoundary(tp []byte) bool { return WaterWord(tp)&BoundaryFlag != 0 }

// GroundIndex 返回地面纹理索引（byte4 低 4 位）。
func GroundIndex(tp []byte) int { return int(tp[4] & GroundIdxMask) }

// SetGroundIndex 写入地面纹理索引。
func SetGroundIndex(tp []byte, idx int) {
	tp[4] = tp[4]&^GroundIdxMask | byte(idx)&GroundIdxMask
}

// HasRamp 返回斜坡标志（byte4 bit4）。
func HasRamp(tp []byte) bool { return tp[4]&RampFlag != 0 }

// HasWater 返回有水标志（byte4 bit6）。
func HasWater(tp []byte) bool { return tp[4]&WaterFlag != 0 }

// SetWaterFlag 写入有水标志。
func SetWaterFlag(tp []byte, on bool) {
	if on {
		tp[4] |= WaterFlag
	} else {
		tp[4] &^= WaterFlag
	}
}

// HasBlight 返回腐地标志（byte4 bit5）。
func HasBlight(tp []byte) bool { return tp[4]&BlightFlag != 0 }

// HasBoundary 返回编辑器边界工具标志（byte4 bit7），不同于水字内的地图边缘标志。
func HasBoundary(tp []byte) bool { return tp[4]&BoundaryTileFlag != 0 }

// HasCliffOverlay 为保持源码兼容而保留。Deprecated: 请使用
// HasBoundary；此字段从未表示是否存在悬崖。
func HasCliffOverlay(tp []byte) bool { return HasBoundary(tp) }

// GroundVariation 返回地面纹理变体（byte5 低 5 位）。
func GroundVariation(tp []byte) int { return int(tp[5] & 0x1F) }

// CliffVariation 返回悬崖变体（byte5 高 3 位）。
func CliffVariation(tp []byte) int { return int(tp[5] >> 5 & 0x07) }

// CliffIndex 返回悬崖纹理索引（byte6 高 4 位；15 = 无悬崖）。
func CliffIndex(tp []byte) int { return int(tp[6] >> 4 & CliffIdxMask) }

// SetCliffIndex 写入悬崖纹理索引。
func SetCliffIndex(tp []byte, idx int) {
	tp[6] = tp[6]&^byte(CliffIdxMask<<4) | byte(idx&0x0F)<<4
}

// CliffLayer 返回悬崖层级（byte6 低 4 位）。
func CliffLayer(tp []byte) int { return int(tp[6] & 0x0F) }

// VisualHeight 返回地面视觉高度（游戏单位）：(gh - 0x2000 + (layer-2)*0x200) / 4。
func VisualHeight(tp []byte) float64 {
	return float64(int(GroundHeight(tp))-int(ZeroHeight)+(CliffLayer(tp)-2)*LayerHeight) / 4
}

// IDString 把 4 字符纹理 ID 转为可显示字符串（不可打印字节以 '?' 代替）。
func IDString(id [4]byte) string {
	out := make([]byte, 4)
	for i, c := range id {
		if c >= 0x20 && c < 0x7F {
			out[i] = c
		} else {
			out[i] = '?'
		}
	}
	return string(out)
}
