package mdx

// DrawableIndexCount计算完整已发布点、线和三角图元，不能用三角Indices判断纯线点模型。
func (geo Geoset) DrawableIndexCount() int {
	if geo.PrimitivePlan == nil {
		return len(geo.Indices)
	}
	count := 0
	for _, draw := range geo.PrimitivePlan.Draws {
		count += len(draw.Indices)
	}
	return count
}

// DrawGeosets借用同一GEOS顶点/父链/包围中心，为每个原绘制组发布一份拓扑载荷。
// 调用者在材质层内部依源顺序消费，不连接独立strip或fan，也不复制动画节点。
func (geo Geoset) DrawGeosets() []Geoset {
	if geo.PrimitivePlan == nil {
		return []Geoset{geo}
	}
	result := make([]Geoset, 0, len(geo.PrimitivePlan.Draws))
	for _, draw := range geo.PrimitivePlan.Draws {
		if draw.PrimitiveCount == 0 {
			continue
		}
		part := geo
		part.PrimitivePlan = nil
		part.PrimitiveGroups = nil
		topology := draw.Topology
		part.Topology = &topology
		part.Indices = draw.Indices
		if topology == PrimitiveLines {
			part.Indices = part.Indices[:int(draw.PrimitiveCount)*2]
		} else if topology == PrimitiveTriangles {
			part.Indices = part.Indices[:int(draw.PrimitiveCount)*3]
		}
		result = append(result, part)
	}
	return result
}

// DrawTopology兼容此前手工三角夹具；解析后的每份绘制拓扑均明确发布。
func (geo Geoset) DrawTopology() PrimitiveTopology {
	if geo.Topology == nil {
		return PrimitiveTriangles
	}
	return *geo.Topology
}
