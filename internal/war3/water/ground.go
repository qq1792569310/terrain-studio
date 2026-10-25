package water

import (
	"encoding/binary"
	"fmt"
)

// CompileGround 保原MaxHeight初始化，绝不把初始最低层硬填15。
func CompileGround(r GroundRules) (*GroundDefinition, error) {
	if !finite(r.MaxHeight) {
		return nil, invalid("MaxHeight不是有限数")
	}
	layer, err := nativeTruncate(nativeDiv(nativeSub(native32(r.MaxHeight), nativeInt(-256)), nativeInt(128)))
	if err != nil {
		return nil, err
	}
	return &GroundDefinition{initialMinLayer: layer, compiled: true}, nil
}

func (d *GroundDefinition) check(view GroundView, index uint32) error {
	if d == nil || !d.compiled {
		return invalid("ground定义未编译")
	}
	count := uint64(view.Width) * uint64(view.Height)
	if view.Width == 0 || view.Height == 0 || count > uint64(^uint32(0)) || count != view.PointCount() || uint64(index) >= count || view.Native != nil && len(view.Patch) != 0 {
		return invalid("ground维度、正文或查询索引无效")
	}
	if view.Deformation != GroundDeformationInactive {
		return fmt.Errorf("%w：ground形变贡献未知或已有未接入的运行源", ErrUnsupported)
	}
	return nil
}

// GroundHeight 对应608930(flags7)，坐标由低18位ID得到，原点正文仍取index。
func (d *GroundDefinition) GroundHeight(view GroundView, index uint32) (float32, error) {
	if err := d.check(view, index); err != nil {
		return 0, err
	}
	k := groundKernel{view: view, minimum: int(d.initialMinLayer)}
	alias := k.alias(index)
	z := k.height(index, int(alias%view.Width), int(alias/view.Width))
	return z, k.readError
}

// WaterCorner 分别保5EF2D0与5EF710的坐标和舍入域，不由Depth反推GroundZ。
func (d *GroundDefinition) WaterCorner(view GroundView, index uint32, typeHeight float32) (CornerSample, error) {
	if err := d.check(view, index); err != nil {
		return CornerSample{}, err
	}
	if !finite(typeHeight) {
		return CornerSample{}, invalid("类型水高不是有限数")
	}
	k := groundKernel{view: view, minimum: int(d.initialMinLayer)}
	p := k.project(index, [7]byte{0, 0, 255, 63, 0x40})
	alias := k.alias(index)
	ground := k.height(index, int(alias%view.Width), int(alias/view.Width))
	direct := k.height(index, int(index%view.Width), int(index/view.Width))
	water := nativeAdd(native32(float32(binary.LittleEndian.Uint16(p[2:4])&0x3fff)*0.25-2048), native32(typeHeight))
	static := nativeStore(water)
	depth := nativeStore(nativeSub(native32(static), native32(direct)))
	if !finite(static) || !finite(depth) {
		return CornerSample{}, invalid("水高或深度float32存储溢出")
	}
	return CornerSample{GroundZ: ground, StaticZ: static, Depth: depth,
		Wet: p[4]&0x40 != 0 && nativeSub(water, native32(ground)).Sign() > 0}, k.readError
}

type groundKernel struct {
	recordRead func(uint32) (NativePointRecord, error)
	view       GroundView
	read       func(uint32) ([7]byte, error)
	readError  error
	minimum    int
	highs      map[uint32]bool
	ranks      map[uint32]int
	classes    map[uint32]byte
}

func (k *groundKernel) point(index uint32) [7]byte {
	return k.project(index, [7]byte{255, 63, 0, 0, 0x10, 0, 15})
}
func (k *groundKernel) alias(index uint32) uint32 {
	if k.recordRead != nil {
		r, e := k.recordRead(index)
		if e == nil && r.KnownMask[1]&0x3ffff != 0x3ffff {
			e = &NativePointUnknownError{index, [7]uint32{0, 0x3ffff}, r.KnownMask}
		}
		if e != nil && k.readError == nil {
			k.readError = e
		}
		return r.Words[1] & 0x3ffff
	}
	if k.view.Native != nil {
		q, e := k.view.Native.WriterID(index)
		if e != nil && k.readError == nil {
			k.readError = e
		}
		return q
	}
	return index & 0x3ffff
}
func (k *groundKernel) project(index uint32, mask [7]byte) [7]byte {
	if k.recordRead != nil {
		r, e := k.recordRead(index)
		var q [7]byte
		if e == nil {
			q, e = ProjectNativeAuthor(r, mask)
		}
		if e != nil && k.readError == nil {
			k.readError = e
		}
		return q
	}
	if k.view.Native != nil {
		v, e := k.view.Project(index, mask)
		if e != nil && k.readError == nil {
			k.readError = e
		}
		return v
	}
	if value, ok := k.view.Patch[index]; ok {
		return value
	}
	if k.read != nil {
		value, err := k.read(index)
		if err != nil && k.readError == nil {
			k.readError = err
		}
		return value
	}
	return k.view.Points[index]
}

// 作者私有COW覆盖只借record读取器，查询期间不物化整张运行图。
func (d *GroundDefinition) GroundHeightRecords(width, height, index uint32, read func(uint32) (NativePointRecord, error)) (float32, error) {
	if d == nil || !d.compiled || read == nil || width == 0 || height == 0 || uint64(index) >= uint64(width)*uint64(height) {
		return 0, invalid("原运行H7读取器无效")
	}
	k := groundKernel{view: GroundView{Width: width, Height: height, Deformation: GroundDeformationInactive}, minimum: int(d.initialMinLayer), recordRead: read}
	id := k.alias(index)
	z := k.height(index, int(id%width), int(id/width))
	return z, k.readError
}
func (k *groundKernel) valid(x, y int) bool {
	return x >= 0 && y >= 0 && uint64(x) < uint64(k.view.Width) && uint64(y) < uint64(k.view.Height)
}
func (k *groundKernel) index(x, y int) uint32 {
	return uint32(uint64(y)*uint64(k.view.Width) + uint64(x))
}
func (k *groundKernel) layer(x, y int) int { return int(k.point(k.index(x, y))[6] & 15) }
func (k *groundKernel) ramp(x, y int) bool { return k.point(k.index(x, y))[4]&0x10 != 0 }

// 静态各项均为有界整数的1/4倍，所有608880中间f32写入均精确。
// 128层高/-256偏移与128坡道步高来自目标初始化writer，不作通用float64近似。
func (k *groundKernel) height(index uint32, x, y int) float32 {
	p := k.point(index)
	quarters := int32(binary.LittleEndian.Uint16(p[0:2])&0x3fff) - 8192 + int32(p[6]&15)*512 - 1024
	if p[4]&0x10 != 0 {
		quarters += int32(k.rampOffset(x, y) * 4)
	}
	return float32(quarters) * 0.25
}

func (k *groundKernel) high(x, y int) bool {
	key := k.index(x, y)
	if value, ok := k.highs[key]; ok {
		return value
	}
	low, high := k.minimum, 0
	for _, adjacent := range [...][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		tx, ty := x-adjacent[0], y-adjacent[1]
		if tx < 0 || ty < 0 || tx >= int(k.view.Width)-1 || ty >= int(k.view.Height)-1 {
			continue
		}
		for _, corner := range [...][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			nx, ny := tx+corner[0], ty+corner[1]
			if k.ramp(nx, ny) {
				value := k.layer(nx, ny)
				low = min(low, value)
				high = max(high, value)
			}
		}
	}
	value := low != high && high == k.layer(x, y)
	if k.highs == nil {
		k.highs = make(map[uint32]bool)
	}
	k.highs[key] = value
	return value
}

func (k *groundKernel) rank(x, y int) int {
	key := k.index(x, y)
	if value, ok := k.ranks[key]; ok {
		return value
	}
	value := -1
	if k.ramp(x, y) {
		if k.high(x, y) {
			value = 0
		} else {
			all := true
			low, high, rampLow, rampHigh := k.layer(x, y), k.layer(x, y), k.layer(x, y), k.layer(x, y)
			for nx := x - 1; nx <= x+1; nx++ {
				for ny := y - 1; ny <= y+1; ny++ {
					if !k.valid(nx, ny) {
						all = false
						continue
					}
					layer := k.layer(nx, ny)
					low = min(low, layer)
					high = max(high, layer)
					if k.ramp(nx, ny) {
						rampLow = min(rampLow, layer)
						rampHigh = max(rampHigh, layer)
					} else {
						all = false
					}
				}
			}
			if !(all && low == high) && rampHigh-rampLow <= 1 {
				crossX := k.valid(x-1, y) && k.valid(x+1, y) && k.ramp(x-1, y) && k.ramp(x+1, y) && k.layer(x-1, y) != k.layer(x+1, y)
				crossY := k.valid(x, y-1) && k.valid(x, y+1) && k.ramp(x, y-1) && k.ramp(x, y+1) && k.layer(x, y-1) != k.layer(x, y+1)
				switch {
				case all && !crossX && !crossY:
					value = 2
				case crossX && crossY:
					if high-low <= 1 {
						value = 2
					}
				case crossX || crossY:
					if high-low <= 1 {
						value = 1
					}
				default:
					value = 0
				}
			}
		}
	}
	if k.ranks == nil {
		k.ranks = make(map[uint32]int)
	}
	k.ranks[key] = value
	return value
}

func (k *groundKernel) class(x, y int) byte {
	key := k.index(x, y)
	if value, ok := k.classes[key]; ok {
		return value
	}
	var value byte
	if !k.ramp(x, y) {
		value = 'A'
		if k.high(x, y) {
			value = 'B'
		}
	} else if k.high(x, y) {
		value = 'H'
	} else {
		switch k.rank(x, y) {
		case 0:
			value = 'L'
		case 1:
			value = 'R'
		case 2:
			value = 'S'
		default:
			value = '!'
		}
	}
	if k.classes == nil {
		k.classes = make(map[uint32]byte)
	}
	k.classes[key] = value
	return value
}

func (k *groundKernel) orientation(x, y int) int {
	if k.rank(x, y) != 2 {
		return -1
	}
	var matrix [3][3]byte
	for ix := 0; ix < 3; ix++ {
		for iy := 0; iy < 3; iy++ {
			nx, ny := x+ix-1, y+iy-1
			if !k.valid(nx, ny) {
				return -1
			}
			// 5A7FA0从每个邻点的原低18位ID再次求class坐标。
			alias := k.index(nx, ny) & 0x3ffff
			matrix[ix][iy] = k.class(int(alias%k.view.Width), int(alias/k.view.Width))
		}
	}
	coordinates := [...][2]int{{0, 0}, {0, 2}, {2, 0}, {2, 2}}
	low, high, lastLow, lastHigh := 0, 0, 0, 0
	for i, xy := range coordinates {
		switch matrix[xy[0]][xy[1]] {
		case 'L':
			low++
			lastLow = i
		case 'H':
			high++
			lastHigh = i
		}
	}
	if low == 1 && high == 3 {
		x, y := coordinates[lastLow][0], coordinates[lastLow][1]
		if matrix[x][1] == 'R' && matrix[1][y] == 'R' && matrix[2-x][1] == 'H' && matrix[1][2-y] == 'H' {
			return 1
		}
	}
	if low == 2 && high == 2 {
		x, y := coordinates[lastLow][0], coordinates[lastLow][1]
		if matrix[2-x][2-y] == 'L' && matrix[0][1] == 'R' && matrix[2][1] == 'R' && matrix[1][0] == 'R' && matrix[1][2] == 'R' {
			return 2
		}
	}
	if low == 3 && high == 1 {
		x, y := coordinates[lastHigh][0], coordinates[lastHigh][1]
		if matrix[x][1] == 'R' && matrix[1][y] == 'R' && matrix[2-x][1] == 'L' && matrix[1][2-y] == 'L' {
			return 0
		}
	}
	return -1
}

func (k *groundKernel) rampOffset(x, y int) int {
	switch k.class(x, y) {
	case 'R':
		return 64
	case 'S':
		switch k.orientation(x, y) {
		case 0:
			return 32
		case 1:
			return 96
		case 2:
			return 64
		}
	}
	return 0
}
