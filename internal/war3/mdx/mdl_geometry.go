package mdx

import (
	"encoding/binary"
	"fmt"
)

var mdlPrimitiveTypes = map[string]uint32{"Points": 0, "Lines": 1, "LineLoop": 2, "LineStrip": 3, "Triangles": 4, "TriangleStrip": 5, "TriangleFan": 6, "Quads": 7, "QuadStrip": 8, "Polygons": 9}

// 文本数组与经典GEOS固定顺序一一对应；全部UV组、矩阵组和源包围体均保留。
func mdlEncodeGeoset(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("Vertices", "Normals", "TVertices", "VertexGroup", "Faces", "Groups", "MaterialID", "SelectionGroup", "Unselectable", "MinimumExtent", "MaximumExtent", "BoundsRadius", "Anim", "Duplicates"); err != nil {
		return nil, err
	}
	vertex, err := e.unique("Vertices")
	if err != nil {
		return nil, err
	}
	vertices, err := mdlArray(vertex, 3)
	if err != nil {
		return nil, err
	}
	normal, err := e.unique("Normals")
	if err != nil {
		return nil, err
	}
	var normals []float32
	if normal != nil {
		normals, err = mdlArray(normal, 3)
		if err != nil {
			return nil, err
		}
	}
	if len(normals) != 0 && len(normals) != len(vertices) {
		return nil, normal.errorf("法线数量与顶点不符")
	}
	if len(vertices)/3 > 65536 {
		return nil, e.errorf("顶点数量超过经典uint16索引容量")
	}
	var b mdlBinary
	writeFloats := func(tag string, values []float32, dim int) {
		b = append(b, tag...)
		b.u32(uint32(len(values) / dim))
		b.vec(values)
	}
	writeU32s := func(tag string, values []uint32) {
		b = append(b, tag...)
		b.u32(uint32(len(values)))
		for _, v := range values {
			b.u32(v)
		}
	}
	writeFloats("VRTX", vertices, 3)
	writeFloats("NRMS", normals, 3)
	face, err := e.unique("Faces")
	if err != nil {
		return nil, err
	}
	if face == nil || len(face.head) > 2 {
		return nil, e.errorf("缺少Faces或声明计数超过两项")
	}
	if err = face.allowed("Points", "Lines", "LineLoop", "LineStrip", "Triangles", "TriangleStrip", "TriangleFan", "Quads", "QuadStrip", "Polygons"); err != nil {
		return nil, err
	}
	var types, counts, indices []uint32
	for _, group := range face.children {
		for _, primitive := range group.children {
			if primitive.token.kind != 0 {
				return nil, primitive.errorf("面图元需要逐组索引向量")
			}
			values, err := mdlU32Values(primitive)
			if err != nil {
				return nil, err
			}
			kind := mdlPrimitiveTypes[group.token.text]
			valid := len(values) > 0
			switch kind {
			case 1:
				valid = len(values) >= 2 && len(values)%2 == 0
			case 2, 3:
				valid = len(values) >= 2
			case 4:
				valid = len(values) >= 3 && len(values)%3 == 0
			case 5, 6, 9:
				valid = len(values) >= 3
			case 7:
				valid = len(values) >= 4 && len(values)%4 == 0
			case 8:
				valid = len(values) >= 4 && len(values)%2 == 0
			}
			if !valid {
				return nil, primitive.errorf("图元%d的原索引数合同不符", kind)
			}
			for _, v := range values {
				if v >= uint32(len(vertices)/3) || v > 65535 {
					return nil, primitive.errorf("顶点索引越界")
				}
			}
			types = append(types, kind)
			counts = append(counts, uint32(len(values)))
			indices = append(indices, values...)
		}
	}
	if err := mdlCountPair(face, len(types), len(indices)); err != nil {
		return nil, err
	}
	writeU32s("PTYP", types)
	writeU32s("PCNT", counts)
	b = append(b, "PVTX"...)
	b.u32(uint32(len(indices)))
	for _, v := range indices {
		var pair [2]byte
		binary.LittleEndian.PutUint16(pair[:], uint16(v))
		b = append(b, pair[:]...)
	}
	groups, err := e.unique("Groups")
	if err != nil {
		return nil, err
	}
	if groups == nil || len(groups.head) > 2 {
		return nil, e.errorf("缺少Groups或声明计数超过两项")
	}
	if err = groups.allowed("Matrices", "Group"); err != nil {
		return nil, err
	}
	var groupCounts, matrices, legacyVertexCounts []uint32
	legacy := false
	for _, p := range groups.children {
		if p.token.text == "Group" {
			if !legacy && len(groupCounts) > 0 {
				return nil, p.errorf("原Groups不混用Matrices与Group样式")
			}
			legacy = true
			if err = p.allowed("VertexCount", "Matrices"); err != nil {
				return nil, err
			}
			count, err := p.intProp("VertexCount", 0)
			if err != nil || count < 0 {
				return nil, p.errorf("旧Group的VertexCount非法")
			}
			legacyVertexCounts = append(legacyVertexCounts, uint32(count))
			matrix, err := p.unique("Matrices")
			if err != nil {
				return nil, err
			}
			if matrix == nil {
				return nil, p.errorf("旧Group缺少Matrices")
			}
			values, err := mdlU32Values(matrix)
			if err != nil {
				return nil, err
			}
			groupCounts = append(groupCounts, uint32(len(values)))
			matrices = append(matrices, values...)
			continue
		}
		if legacy {
			return nil, p.errorf("原Groups不混用Group与Matrices样式")
		}
		values, err := mdlU32Values(p)
		if err != nil {
			return nil, err
		}
		groupCounts = append(groupCounts, uint32(len(values)))
		matrices = append(matrices, values...)
	}
	if err := mdlCountPair(groups, len(groupCounts), len(matrices)); err != nil {
		return nil, err
	}
	vg, err := e.unique("VertexGroup")
	if err != nil {
		return nil, err
	}
	values := make([]uint32, len(vertices)/3)
	if vg != nil {
		values, err = mdlU32Values(vg)
		if err != nil {
			return nil, err
		}
	}
	if legacy {
		lastGroupIndex, lastVGIndex := -1, -1
		for i, p := range e.children {
			if p == groups {
				lastGroupIndex = i
			}
			if p == vg {
				lastVGIndex = i
			}
		}
		if lastGroupIndex > lastVGIndex {
			values = make([]uint32, len(vertices)/3)
			if len(legacyVertexCounts) >= 2 {
				offset := 0
				for i, n := range legacyVertexCounts {
					if uint64(n) > uint64(len(values)-offset) {
						return nil, groups.errorf("旧Group占点超过实际顶点，查看器拒绝原不安全写入")
					}
					for j := 0; j < int(n); j++ {
						values[offset+j] = uint32(byte(i))
					}
					offset += int(n)
				}
			}
		}
	}
	if len(values) != len(vertices)/3 {
		return nil, e.errorf("VertexGroup数量与顶点不符")
	}
	b = append(b, "GNDX"...)
	b.u32(uint32(len(values)))
	for _, v := range values {
		if v > 255 {
			return nil, e.errorf("VertexGroup超过uint8范围")
		}
		b = append(b, byte(v))
	}
	writeU32s("MTGC", groupCounts)
	writeU32s("MATS", matrices)
	for _, name := range []string{"MaterialID", "SelectionGroup"} {
		v, err := e.intProp(name, 0)
		if err != nil {
			return nil, err
		}
		b.u32(uint32(v))
	}
	flags, err := e.flags(map[string]uint32{"Unselectable": 4})
	if err != nil {
		return nil, err
	}
	b.u32(flags)
	extent, err := mdlExtent(e)
	if err != nil {
		return nil, err
	}
	b = append(b, extent...)
	animations := e.named("Anim")
	b.u32(uint32(len(animations)))
	for _, p := range animations {
		if err = p.allowed("MinimumExtent", "MaximumExtent", "BoundsRadius"); err != nil {
			return nil, err
		}
		value, err := mdlExtent(p)
		if err != nil {
			return nil, err
		}
		b = append(b, value...)
	}
	uvSets := e.named("TVertices")
	b = append(b, "UVAS"...)
	b.u32(uint32(len(uvSets)))
	for _, p := range uvSets {
		values, err := mdlArray(p, 2)
		if err != nil {
			return nil, err
		}
		if len(values)/2 != len(vertices)/3 {
			return nil, p.errorf("UV数量与顶点不符")
		}
		writeFloats("UVBS", values, 2)
	}
	// 原Duplicates仅消费整数列表，不写几何数据；仍校验完整语法而不伪造视觉含义。
	for _, p := range e.named("Duplicates") {
		if len(p.head) > 1 {
			return nil, p.errorf("Duplicates最多一个声明计数")
		}
		if _, err := mdlU32Values(&mdlEntry{children: p.children, token: p.token}); err != nil {
			return nil, err
		}
	}
	return mdlRecord(b), nil
}

func mdlCountPair(e *mdlEntry, first, second int) error {
	for i, actual := range []int{first, second} {
		if i >= len(e.head) {
			break
		}
		value, err := mdlInteger(e.head[i])
		if err != nil {
			return err
		}
		if value >= 0 && value != int64(actual) {
			e.warnings = append(e.warnings, fmt.Sprintf("第%d行%s第%d声明%d、实际%d，遵原读取器保留实际数据", e.token.line, e.token.text, i+1, value, actual))
		}
	}
	return nil
}
