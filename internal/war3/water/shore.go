package water

import (
	"encoding/binary"
	"math"
)

type ShoreFamily uint8

const (
	ShoreS ShoreFamily = iota
	ShoreOC
	ShoreIC
)

type ShoreRules struct {
	Enabled, CliffShore, RollingShore, TypeCreated bool
	TypeHeight, WavesDepth                         float32
	// Center是实际W3E作者原点；核内先保原packed量化，不提前换为Kaiju坐标。
	CenterX, CenterY float32
}
type ShoreCellSelection struct {
	Present      bool
	Mask         uint8
	Family       ShoreFamily
	Rotation     float32
	CellX, CellY uint32
	Position     [3]float32
}

var shoreFamily = [16]int8{-1, 2, 2, 0, 2, 0, -1, 1, 2, -1, 0, 1, 0, 1, 1, -1}
var shoreDegrees = [16]float32{0, 180, 90, 270, 270, 0, 0, 0, 0, 0, 180, 270, 90, 90, 180, 0}

// ShoreCell借原7B与overlay；四角按00/10/01/11顺序，权重2/1/8/4。
func (d *GroundDefinition) ShoreCell(view GroundView, x, y uint32, rules ShoreRules) (ShoreCellSelection, error) {
	return d.ShoreCellRead(view, x, y, rules, nil)
}

// ShoreCellRead给作者前置政策按需读取同体H7，不为单格复制整个地图。
// point只同步借用已验证的内存视图，不得在回调中执行I/O或作者变更。
func (d *GroundDefinition) ShoreCellRead(view GroundView, x, y uint32, rules ShoreRules, point func(uint32) ([7]byte, error)) (ShoreCellSelection, error) {
	out := ShoreCellSelection{CellX: x, CellY: y}
	count := uint64(view.Width) * uint64(view.Height)
	if d == nil || !d.compiled || view.Width < 2 || view.Height < 2 || count > math.MaxUint32 || x >= view.Width-1 || y >= view.Height-1 || view.Deformation != GroundDeformationInactive {
		return out, invalid("岸浪定义、单格或ground状态无效")
	}
	if point == nil && count != view.PointCount() {
		return out, invalid("岸浪ground正文长度无效")
	}
	if !finite(rules.TypeHeight) || !finite(rules.WavesDepth) || !finite(rules.CenterX) || !finite(rules.CenterY) {
		return out, invalid("岸浪受信规则非有限")
	}
	if !rules.Enabled || !rules.TypeCreated || !rules.CliffShore && !rules.RollingShore {
		return out, nil
	}
	k := groundKernel{view: view, read: point, minimum: int(d.initialMinLayer)}
	indices := [4]uint32{y*view.Width + x, y*view.Width + x + 1, (y+1)*view.Width + x, (y+1)*view.Width + x + 1}
	var pts [4][7]byte
	for i, id := range indices {
		pts[i] = k.project(id, [7]byte{0, 0, 0, 0, 0x40, 0, 15})
	}
	if k.readError != nil {
		return out, k.readError
	}
	cliff := false
	for _, p := range pts[1:] {
		cliff = cliff || p[6]&15 != pts[0][6]&15
	}
	if cliff && !rules.CliffShore || !cliff && !rules.RollingShore {
		return out, nil
	}
	var z float32
	for i, id := range indices {
		p := pts[i]
		if p[4]&0x40 == 0 {
			continue
		}
		alias := k.alias(id)
		ground := k.height(id, int(alias%view.Width), int(alias/view.Width))
		p = k.project(id, [7]byte{0, 0, 255, 63, 0x40})
		water := nativeAdd(native32(float32(binary.LittleEndian.Uint16(p[2:4])&0x3fff)*.25-2048), native32(rules.TypeHeight))
		if nativeSub(water, native32(ground)).Cmp(native32(rules.WavesDepth)) > 0 {
			out.Mask |= [4]uint8{2, 1, 8, 4}[i]
			z = nativeStore(water)
		}
	}
	if k.readError != nil {
		return out, k.readError
	}
	family := shoreFamily[out.Mask]
	if family < 0 {
		return out, nil
	}
	// 5F2100先将pi32*(1/180)存入全局，5F1039再乘表中degree并存f32。
	unit := nativeStore(nativeMul(native32(math.Float32frombits(0x40490fdb)), native32(math.Float32frombits(0x3bb60b61))))
	out.Rotation = nativeStore(nativeMul(native32(unit), native32(shoreDegrees[out.Mask])))
	out.Family = ShoreFamily(family)
	out.Present = true
	xy, err := shorePointXY(x, y, rules)
	if view.Native != nil {
		xy, err = view.Native.PackedXY(indices[0])
	}
	if err != nil {
		return ShoreCellSelection{}, err
	}
	out.Position = [3]float32{nativeStore(nativeAdd(native32(xy[0]), nativeInt(64))), nativeStore(nativeAdd(native32(xy[1]), nativeInt(64))), z}
	return out, nil
}
func shorePointXY(x, y uint32, rules ShoreRules) ([2]float32, error) {
	var packed [2]uint32
	for i, v := range [2]uint32{x, y} {
		origin := [2]float32{rules.CenterX, rules.CenterY}[i]
		q, err := nativeTruncate(nativeMul(nativeAdd(nativeAdd(nativeMul(nativeInt(int64(v)), nativeInt(128)), native32(origin)), nativeInt(32768)), native32(1.0/128)))
		if err != nil {
			return [2]float32{}, err
		}
		packed[i] = uint32(q)
	}
	p := (packed[1] | packed[0]<<9) << 14
	return [2]float32{math.Float32frombits(0x47800000|(p>>9&0x7fc000)) - 98304, math.Float32frombits(0x47800000|(p&0x7fc000)) - 98304}, nil
}

// ShorePose严格按5724D0重新选点（含+0.5、magic及低18位alias），再按5F13E0重采Z。
func (d *GroundDefinition) ShorePose(view GroundView, selection ShoreCellSelection, rules ShoreRules, phaseZ float32) ([3]float32, error) {
	if !selection.Present || !rules.TypeCreated || !finite(phaseZ) || !finite(rules.TypeHeight) || !finite(rules.CenterX) || !finite(rules.CenterY) || !finite(selection.Position[0]) || !finite(selection.Position[1]) || !finite(selection.Position[2]) {
		return [3]float32{}, invalid("岸浪warm实例或phase无效")
	}
	if err := d.check(view, 0); err != nil {
		return [3]float32{}, err
	}
	origin, err := shorePointXY(0, 0, rules)
	if err != nil {
		return [3]float32{}, err
	}
	var coords [2]int32
	for i := range coords {
		q := nativeStore(nativeAdd(nativeMul(nativeSub(native32(selection.Position[i]), native32(origin[i])), native32(1.0/128)), native32(.5)))
		sign := int32(math.Float32bits(q) >> 31)
		mag := nativeStore(nativeAdd(native32(float32(math.Abs(float64(q)))), nativeInt(65536)))
		value := int32(math.Float32bits(mag) >> 7 & 0x7fff)
		coords[i] = int32(int16((value ^ -sign) + sign))
	}
	if coords[0] < 0 || coords[1] < 0 || uint32(coords[0]) >= view.Width || uint32(coords[1]) >= view.Height {
		return [3]float32{}, invalid("岸浪warm原world选点越界")
	}
	index := (uint32(coords[1])*view.Width + uint32(coords[0])) & 0x3ffff
	k := groundKernel{view: view}
	p := k.project(index, [7]byte{0, 0, 255, 63})
	water := nativeAdd(native32(float32(binary.LittleEndian.Uint16(p[2:4])&0x3fff)*.25-2048), native32(rules.TypeHeight))
	water = nativeAdd(water, native32(phaseZ))
	water = nativeAdd(water, native32(math.Float32frombits(0x3dcccccd)))
	out := selection.Position
	out[2] = nativeStore(water)
	return out, k.readError
}
