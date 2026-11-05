package editdoc

import (
	"fmt"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

func (d *Document) pointValue(index int) (value [7]byte) { copy(value[:], d.point(index)); return }

// pointPlan只保存局部覆盖，不写作者页。核与递归松弛均读取此覆盖后的当前值。
type pointPlan struct {
	before       *water.NativePointView
	d            *Document
	values       map[int][7]byte
	native       *water.NativePointView
	records      map[int]water.NativePointRecord
	err          error
	nativeWrites uint64
	// frozen中的点不被任何工具或松弛改写，仍作为邻点参与核与坡度约束（全图工具的跳过点）。
	frozen map[int]bool
}

func (p *pointPlan) point(index int) [7]byte {
	return p.project(index, [7]byte{255, 255, 255, 255, 255, 255, 255})
}
func (p *pointPlan) nativeBase() *water.NativePointView {
	if p.native != nil {
		return p.native
	}
	if p.d.pendingInputNative != nil {
		return p.d.pendingInputNative
	}
	return p.d.nativePoints
}
func (p *pointPlan) record(index int) (water.NativePointRecord, error) {
	if q, ok := p.records[index]; ok {
		return q, nil
	}
	return p.nativeBase().Record(uint32(index))
}
func (p *pointPlan) project(index int, mask [7]byte) [7]byte {
	if p.nativeBase() != nil {
		r, e := p.record(index)
		if e != nil {
			p.err = e
			return [7]byte{}
		}
		q, e := water.ProjectNativeAuthor(r, mask)
		if e != nil {
			p.err = e
		}
		return q
	}
	if value, ok := p.values[index]; ok {
		return value
	}
	return p.d.pointValue(index)
}

// 临时覆盖也服从局部历史预算；同值访问仍由调用者完成随机消费。
func (p *pointPlan) setValue(index int, value [7]byte) error {
	if p.err != nil {
		return p.err
	}
	if p.nativeBase() != nil {
		source, e := p.record(index)
		if e != nil {
			return e
		}
		if source.KnownMask[1]&0x3ffff != 0x3ffff {
			return &water.NativePointUnknownError{Slot: uint32(index), Required: [7]uint32{0, 0x3ffff}, KnownMask: source.KnownMask}
		}
		target := int(source.Words[1] & 0x3ffff)
		old, e := p.record(target)
		if e != nil {
			return e
		}
		_, e = water.ProjectNativeAuthor(old, [7]byte{255, 255, 255, 255, 255, 255, 255})
		if e != nil {
			return e
		}
		candidate := water.EncodeNativeAuthor(source, value)
		equal, e := water.NativeSemanticEqual(old, candidate)
		if e != nil {
			return e
		}
		if equal {
			return nil
		}
		if int64(len(p.records)+1) > p.d.historyLimit/128 {
			return ErrHistoryBudget
		}
		after := water.EncodeNativeAuthor(source, value)
		after.Slot = uint32(target)
		after.Words[2] = after.Words[2]&0x00ffffff | old.Words[2]&0xff000000
		after.KnownMask[2] = after.KnownMask[2]&0x00ffffff | old.KnownMask[2]&0xff000000
		if e := p.d.captureCompositePoint(water.NativePointWrite{SourceSlot: uint32(index), TargetSlot: uint32(target), Before: old, After: after}); e != nil {
			return e
		}
		if p.records == nil {
			p.records = map[int]water.NativePointRecord{}
		}
		if p.values == nil {
			p.values = map[int][7]byte{}
		}
		p.nativeWrites++
		if e := p.d.captureSpecialPoint(water.NativePointWrite{SourceSlot: uint32(index), TargetSlot: uint32(target), Before: old, After: after}); e != nil {
			return e
		}
		p.records[target] = after
		p.values[target] = value
		return nil
	}
	if p.point(index) == value {
		return nil
	}
	if _, ok := p.values[index]; !ok && int64(len(p.values)+1) > p.d.historyLimit/32 {
		return ErrHistoryBudget
	}
	p.values[index] = value
	return nil
}
func (p *pointPlan) setHeight(index int, height float64) (bool, error) {
	if p.frozen[index] {
		return false, nil
	}
	raw := math.Trunc((height + 2048) * 4)
	if math.IsNaN(raw) || math.IsInf(raw, 0) || raw < 0 || raw > 16383 {
		return false, fmt.Errorf("%w：量化高度超出0..16383", ErrInvalidEdit)
	}
	old := p.point(index)
	next := old
	w3e.SetGroundHeight(next[:], uint16(raw))
	if next == old {
		return false, nil
	}
	if _, ok := p.values[index]; !ok && int64(len(p.values)+1) > p.d.historyLimit/32 {
		return false, ErrHistoryBudget
	}
	if e := p.setValue(index, next); e != nil {
		return false, e
	}
	return true, p.err
}
func (p *pointPlan) changes() []TerrainPointChange {
	if p.nativeBase() != nil {
		v, e := p.nativeAfter()
		p.d.pendingNative, p.d.pendingNativeErr = v, e
		if e != nil {
			p.err = e
			return nil
		}
	}
	indices := make([]int, 0, len(p.values))
	for index, after := range p.values {
		before, e := p.beforePoint(index)
		if e != nil {
			p.err = e
			return nil
		}
		if before != after {
			indices = append(indices, index)
		}
	}
	sort.Ints(indices)
	out := make([]TerrainPointChange, 0, len(indices))
	w := int(p.d.terrain.Width)
	for _, index := range indices {
		before, e := p.beforePoint(index)
		if e != nil {
			p.err = e
			return nil
		}
		out = append(out, TerrainPointChange{index % w, index / w, before, p.values[index]})
	}
	return out
}
func (p *pointPlan) beforePoint(index int) ([7]byte, error) {
	if p.before != nil {
		return p.before.AuthorPoint(uint32(index))
	}
	if p.nativeBase() != nil {
		return p.nativeBase().AuthorPoint(uint32(index))
	}
	return p.d.pointValue(index), nil
}
func (p *pointPlan) nativeAfter() (*water.NativePointView, error) {
	base := p.nativeBase()
	if base == nil {
		return nil, p.err
	}
	if p.err != nil {
		return nil, p.err
	}
	indices := make([]int, 0, len(p.records))
	for i := range p.records {
		indices = append(indices, i)
	}
	sort.Ints(indices)
	writes := make([]water.NativePointWrite, 0, len(indices))
	for _, i := range indices {
		before, e := base.Record(uint32(i))
		if e != nil {
			return nil, e
		}
		after := p.records[i]
		if before != after {
			writes = append(writes, water.NativePointWrite{SourceSlot: uint32(i), TargetSlot: uint32(i), Before: before, After: after})
		}
	}
	l := p.d.nativeLimitsFor(base)
	q, e := base.Apply(writes, l)
	return q.Next, e
}
func (p *pointPlan) setStamp(index int, value byte) {
	if p.nativeBase() == nil {
		return
	}
	r, e := p.record(index)
	if e != nil {
		p.err = e
		return
	}
	r.Words[2] = r.Words[2]&0x00ffffff | uint32(value)<<24
	r.KnownMask[2] |= 0xff000000
	if p.records == nil {
		p.records = map[int]water.NativePointRecord{}
	}
	p.records[index] = r
}

// 政策必须在实际松弛点、纹理完整chunk尾点和法线/派生halo全部可见后执行。
// 不能删掉未支持域的实际点来通过政策；失败不动作者、贡献页或历史游标。
func (d *Document) checkPolicies(points []TerrainPointChange, dirty []DirtyChunk, added, removed []Placement, updated []PlacementChange) error {
	if len(points) != 0 || len(dirty) != 0 {
		if d.terrainPolicy == nil {
			return fmt.Errorf("%w：地形能力清单未就绪", ErrUnsupported)
		}
		if err := d.checkTerrainPolicy(points, dirty); err != nil {
			return err
		}
	}
	if len(added)+len(removed)+len(updated) != 0 && d.placementPolicy == nil {
		return fmt.Errorf("%w：对象能力清单未就绪", ErrUnsupported)
	}
	for _, p := range added {
		if err := d.placementPolicy(PlacementIntent{After: p, AfterPresent: true}); err != nil {
			return err
		}
	}
	for _, p := range removed {
		if err := d.placementPolicy(PlacementIntent{Before: p, BeforePresent: true}); err != nil {
			return err
		}
	}
	for _, p := range updated {
		if err := d.placementPolicy(PlacementIntent{Before: p.Before, After: p.After, BeforePresent: true, AfterPresent: true}); err != nil {
			return err
		}
	}
	return nil
}
