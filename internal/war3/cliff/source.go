package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type resourceSet struct {
	models   map[ModelID]mdx.TerrainSource
	textures map[[2]uint32]TextureObjectKey
	line     TextureObjectKey
	key      Key
}

func prepareSources(in ColdInput) (resourceSet, error) {
	r := resourceSet{models: map[ModelID]mdx.TerrainSource{}, textures: map[[2]uint32]TextureObjectKey{}, line: in.Resources.NormalLineTexture}
	var reserve uint64
	for _, m := range in.Resources.Models {
		if m.Source == nil {
			return r, fault(MissingResource, "source", "模型定义为空")
		}
		if _, ok := r.models[m.ID]; ok {
			return r, fault(InvalidInput, "source", "重复ModelID")
		}
		info := m.Source.Info()
		var e error
		reserve, e = checkedAdd(reserve, info.RetainedBytes)
		if e != nil {
			return r, e
		}
		if reserve > CatalogBudgetBytes {
			return r, fault(CapacityExceeded, "source", "源导出预留超过目录预算")
		}
		r.models[m.ID] = mdx.TerrainSource{Info: info}
	}
	h := sha256.New()
	for _, m := range in.Resources.Models {
		r.models[m.ID] = m.Source.Export()
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(m.ID)))
		info := m.Source.Info()
		h.Write(info.Key[:])
	}
	for _, b := range in.Resources.Textures {
		k := [2]uint32{uint32(b.Model), b.TextureID}
		if _, ok := r.textures[k]; ok {
			return r, fault(InvalidInput, "texture", "重复模型纹理绑定")
		}
		r.textures[k] = b.Object
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(b.Model)))
		h.Write(binary.LittleEndian.AppendUint32(nil, b.TextureID))
		h.Write(b.Object[:])
	}
	h.Write(r.line[:])
	copy(r.key[:], h.Sum(nil))
	return r, nil
}
func instanceNodes(plan slotPlan, r resourceSet) ([]NodeGeometry, [][]Vec3, error) {
	src, ok := r.models[plan.model]
	if !ok {
		return nil, nil, fault(MissingResource, "instance", "选中模型未准备")
	}
	nodes := make([]NodeGeometry, 0, len(src.Geosets))
	base := make([][]Vec3, 0, len(src.Geosets))
	for ordinal, g := range src.Geosets {
		n := NodeGeometry{NodeID: uint32(ordinal), SourceModel: plan.model, SourceGEOS: g.ID, Position: make([]Vec3, len(g.Position)), Normal: make([]Vec3, len(g.Normal))}
		b := make([]Vec3, len(g.Position))
		for i, p := range g.Position {
			var e error
			b[i], e = specialBase(Vec3(p), plan)
			if e != nil {
				return nil, nil, e
			}
		}
		for i, p := range g.Normal {
			n.Normal[i] = Vec3(p)
		}
		for _, p := range g.Primitives {
			top := uint32(0)
			if p.Type == 4 {
				top = 3
			} else if p.Type == 5 {
				top = 4
			}
			n.Primitives = append(n.Primitives, PrimitiveGeometry{p.Ordinal, p.Type, top, append([]uint16(nil), p.Indices...)})
		}
		for _, layer := range src.Materials[g.MaterialID].Layers {
			key, ok := r.textures[[2]uint32{uint32(plan.model), uint32(layer.TextureID)}]
			if !ok || key == (TextureObjectKey{}) {
				return nil, nil, fault(MissingResource, "texture", "实际layer缺绑定")
			}
			m := MaterialGeometry{SourceMaterial: g.MaterialID, SourceLayer: layer.Ordinal, TextureID: uint32(layer.TextureID), CoordID: layer.CoordID, TextureObject: key, UV: make([]Vec2, len(g.Position)), Primitives: clonePrimitives(n.Primitives)}
			for i, uv := range g.UVSets[layer.CoordID] {
				m.UV[i] = Vec2(uv)
			}
			n.Materials = append(n.Materials, m)
		}
		nodes = append(nodes, n)
		base = append(base, b)
	}
	return nodes, base, nil
}

// 只导出本次真正新造槽读取的源；完整不可变定义仍由唯一冷目录持有。
func (c *TopologyCatalog) instanceSources(ids []ModelID) (resourceSet, error) {
	r := resourceSet{models: map[ModelID]mdx.TerrainSource{}, textures: c.textures, line: c.line, key: c.info.ResourceKey}
	var upper uint64
	for _, id := range ids {
		if _, ok := r.models[id]; ok {
			continue
		}
		m, ok := c.models[id]
		if !ok || m.Source == nil {
			return r, fault(MissingResource, "topology-source", "本笔实际ModelID没有准备")
		}
		var e error
		upper, e = checkedAdd(upper, m.Source.Info().RetainedBytes)
		if e != nil {
			return r, e
		}
		if upper > CatalogBudgetBytes {
			return r, fault(CapacityExceeded, "topology-source", "本笔源导出超额")
		}
		r.models[id] = mdx.TerrainSource{Info: m.Source.Info()}
	}
	for id := range r.models {
		r.models[id] = c.models[id].Source.Export()
	}
	return r, nil
}
