package editdoc

import (
	"fmt"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/war3/w3e"
)

func (d *Document) pointValue(index int) (value [7]byte) { copy(value[:], d.point(index)); return }

// pointPlan只保存局部覆盖，不写作者页。核与递归松弛均读取此覆盖后的当前值。
type pointPlan struct {
	d      *Document
	values map[int][7]byte
}

func (p *pointPlan) point(index int) [7]byte {
	if value, ok := p.values[index]; ok {
		return value
	}
	return p.d.pointValue(index)
}

// 临时覆盖也服从局部历史预算；同值访问仍由调用者完成随机消费。
func (p *pointPlan) setValue(index int, value [7]byte) error {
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
	p.values[index] = next
	return true, nil
}
func (p *pointPlan) changes() []TerrainPointChange {
	indices := make([]int, 0, len(p.values))
	for index, after := range p.values {
		if p.d.pointValue(index) != after {
			indices = append(indices, index)
		}
	}
	sort.Ints(indices)
	out := make([]TerrainPointChange, 0, len(indices))
	w := int(p.d.terrain.Width)
	for _, index := range indices {
		out = append(out, TerrainPointChange{index % w, index / w, p.d.pointValue(index), p.values[index]})
	}
	return out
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
