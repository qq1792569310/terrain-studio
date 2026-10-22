package mdx

import (
	"errors"
	"fmt"
)

// PrimitiveGroup保留PTYP/PCNT/PVTX的源分组，不能把不同strip或fan直接连接。
type PrimitiveGroup struct {
	Type    uint32
	Indices []uint16
}

// PrimitiveTopology对应原Gx的前四个可直接绘制拓扑；strip/fan转为逐三角列表。
type PrimitiveTopology uint32

const (
	PrimitivePoints PrimitiveTopology = iota
	PrimitiveLines
	PrimitiveLineStrip
	PrimitiveTriangles
)

// PrimitiveDraw保持原组的绘制次序和来源；PrimitiveCount不把线、点计为三角形。
type PrimitiveDraw struct {
	Type           uint32
	Topology       PrimitiveTopology
	Indices        []uint16
	SourceGroups   []int
	PrimitiveCount uint32
}

type GeosetPrimitivePlan struct {
	Draws         []PrimitiveDraw
	PointCount    uint32
	LineCount     uint32
	TriangleCount uint32
}

// ErrUnpublishedGeoset表示原发布器拒绝该完整GEOS；调用者应保留模型的其它GEOS。
var ErrUnpublishedGeoset = errors.New("mdx: 原引擎不发布该几何体")

type PrimitivePublicationError struct {
	Group       int
	Type        uint32
	VertexCount int
}

func (e *PrimitivePublicationError) Error() string {
	if e.VertexCount > 65535 {
		return fmt.Sprintf("%v：顶点数%d超过原发布上限65535", ErrUnpublishedGeoset, e.VertexCount)
	}
	return fmt.Sprintf("%v：第%d组图元类型%d", ErrUnpublishedGeoset, e.Group, e.Type)
}

func (e *PrimitivePublicationError) Unwrap() error { return ErrUnpublishedGeoset }

// NativePrimitiveType遵原13C200映射；环/quad/quadstrip/多边形不进入绘制。
func NativePrimitiveType(sourceType uint32) (uint32, bool) {
	switch sourceType {
	case 0:
		return 0, true
	case 1:
		return 1, true
	case 3:
		return 2, true
	case 4:
		return 3, true
	case 5:
		return 4, true
	case 6:
		return 5, true
	default:
		return 6, false
	}
}

// NativePrimitiveCount保留原0E5B70的uint32除法/减法，包含不安全小计数下溢。
// 实际绘制计划另检查strip/fan最小数量，不能把下溢作为海量GPU命令提交。
func NativePrimitiveCount(gxType, indexCount uint32) (uint32, bool) {
	switch gxType {
	case 0:
		return indexCount, true
	case 1:
		return indexCount / 2, true
	case 2:
		return indexCount - 1, true
	case 3:
		return indexCount / 3, true
	case 4, 5:
		return indexCount - 2, true
	default:
		return 0, false
	}
}

// BuildGeosetPrimitives执行原发布分组合同，随后仅作WebGPU所需的精确strip/fan展开。
// 相邻同类型0/1/4按原13B940合并；源剩余不足一个list图元的索引保留，由拓扑舍弃。
func BuildGeosetPrimitives(vertexCount int, groups []PrimitiveGroup) (*GeosetPrimitivePlan, error) {
	if vertexCount < 0 {
		return nil, fmt.Errorf("mdx: 几何体顶点数量%d非法", vertexCount)
	}
	if vertexCount > 65535 {
		return nil, &PrimitivePublicationError{Group: -1, VertexCount: vertexCount}
	}
	plan := &GeosetPrimitivePlan{}
	for i, group := range groups {
		gx, supported := NativePrimitiveType(group.Type)
		if !supported {
			return nil, &PrimitivePublicationError{Group: i, Type: group.Type, VertexCount: vertexCount}
		}
		for j, index := range group.Indices {
			if int(index) >= vertexCount {
				return nil, fmt.Errorf("mdx: 图元组%d索引%d的顶点%d越界，实际顶点%d", i, j, index, vertexCount)
			}
		}
		if i > 0 && len(plan.Draws) > 0 && groups[i-1].Type == group.Type && (group.Type == 0 || group.Type == 1 || group.Type == 4) {
			draw := &plan.Draws[len(plan.Draws)-1]
			draw.Indices = append(draw.Indices, group.Indices...)
			draw.SourceGroups = append(draw.SourceGroups, i)
			continue
		}
		plan.Draws = append(plan.Draws, PrimitiveDraw{Type: group.Type, Topology: PrimitiveTopology(gx), Indices: append([]uint16(nil), group.Indices...), SourceGroups: []int{i}})
	}
	for i := range plan.Draws {
		draw := &plan.Draws[i]
		gx, _ := NativePrimitiveType(draw.Type)
		count := uint32(len(draw.Indices))
		minimum := uint32(0)
		if gx == 2 {
			minimum = 1
		} else if gx == 4 || gx == 5 {
			minimum = 2
		}
		if count < minimum {
			return nil, fmt.Errorf("mdx: 图元组%v类型%d索引数%d导致原计数下溢，拒绝不安全绘制", draw.SourceGroups, draw.Type, count)
		}
		draw.PrimitiveCount, _ = NativePrimitiveCount(gx, count)
		if gx == 4 || gx == 5 {
			indices := make([]uint16, 0, int(draw.PrimitiveCount)*3)
			for j := 2; j < len(draw.Indices); j++ {
				if gx == 5 {
					indices = append(indices, draw.Indices[0], draw.Indices[j-1], draw.Indices[j])
				} else if j%2 == 0 {
					indices = append(indices, draw.Indices[j-2], draw.Indices[j-1], draw.Indices[j])
				} else {
					indices = append(indices, draw.Indices[j-1], draw.Indices[j-2], draw.Indices[j])
				}
			}
			draw.Topology = PrimitiveTriangles
			draw.Indices = indices
		}
		switch draw.Topology {
		case PrimitivePoints:
			plan.PointCount += draw.PrimitiveCount
		case PrimitiveLines, PrimitiveLineStrip:
			plan.LineCount += draw.PrimitiveCount
		case PrimitiveTriangles:
			plan.TriangleCount += draw.PrimitiveCount
		}
	}
	return plan, nil
}
