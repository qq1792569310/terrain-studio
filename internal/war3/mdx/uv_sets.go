package mdx

import (
	"fmt"
	"math"
)

// 这些是预览器的资源边界，不是 MDX 格式或原生引擎的通用限制。
const (
	maxGeosetUVSets = 64
	maxModelUVBytes = 64 << 20
)

// UVSet 返回材质层指定的集合。旧合成几何仅有 UVs 时只能提供 UV0。
func (g Geoset) UVSet(coordID uint32) ([]float32, error) {
	var uv []float32
	if len(g.UVSets) != 0 {
		if uint64(coordID) >= uint64(len(g.UVSets)) {
			return nil, fmt.Errorf("几何体 %d 缺少 UV 集 %d（只有 %d 套）", g.ID, coordID, len(g.UVSets))
		}
		uv = g.UVSets[coordID]
	} else if coordID == 0 {
		uv = g.UVs
	} else {
		return nil, fmt.Errorf("几何体 %d 缺少 UV 集 %d（旧几何只提供 UV0）", g.ID, coordID)
	}
	if len(uv)%2 != 0 || len(uv)/2 != g.VertexCount {
		return nil, fmt.Errorf("几何体 %d 的 UV 集 %d 数量与 %d 个顶点不一致", g.ID, coordID, g.VertexCount)
	}
	for i, value := range uv {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return nil, fmt.Errorf("几何体 %d 的 UV 集 %d 第 %d 个值非有限", g.ID, coordID, i)
		}
	}
	return uv, nil
}
