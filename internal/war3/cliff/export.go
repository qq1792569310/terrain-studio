package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

func clonePrimitives(src []PrimitiveGeometry) []PrimitiveGeometry {
	out := append([]PrimitiveGeometry(nil), src...)
	for i := range out {
		out[i].Indices = append([]uint16(nil), out[i].Indices...)
	}
	return out
}
func cloneNode(src NodeGeometry) NodeGeometry {
	n := src
	n.Position = append([]Vec3(nil), src.Position...)
	n.Normal = append([]Vec3(nil), src.Normal...)
	n.ShadeUV = append([]Vec2(nil), src.ShadeUV...)
	n.Primitives = clonePrimitives(src.Primitives)
	n.Materials = append([]MaterialGeometry(nil), src.Materials...)
	for i := range n.Materials {
		n.Materials[i].UV = append([]Vec2(nil), n.Materials[i].UV...)
		n.Materials[i].Primitives = clonePrimitives(n.Materials[i].Primitives)
	}
	if src.NormalLines != nil {
		l := *src.NormalLines
		l.Position = append([]Vec3(nil), l.Position...)
		l.Indices = append([]uint16(nil), l.Indices...)
		n.NormalLines = &l
	}
	return n
}
func cloneSlot(src SlotGeometry) SlotGeometry {
	s := src
	s.Nodes = make([]NodeGeometry, len(src.Nodes))
	for i, n := range src.Nodes {
		s.Nodes[i] = cloneNode(n)
	}
	return s
}
func (s *State) ExportChunks(ids []ChunkID) ([]ChunkGeometry, error) {
	if s == nil {
		return nil, fault(InvalidInput, "export", "状态为空")
	}
	if ids == nil {
		ids = s.layout.ColdChunkOrder()
	}
	seen := map[ChunkID]bool{}
	var bytes uint64
	for _, id := range ids {
		if _, _, e := s.layout.chunk(id); e != nil {
			return nil, e
		}
		if seen[id] {
			return nil, fault(InvalidInput, "export", "重复chunk")
		}
		seen[id] = true
		if c := pageGet(s.chunks, uint32(id)); c != nil {
			var e error
			bytes, e = checkedAdd(bytes, geometryCost(c).ExportBytes)
			if e != nil {
				return nil, e
			}
		}
	}
	if bytes > s.exportLimit {
		return nil, fault(CapacityExceeded, "export", "导出超过已绑定预算")
	}
	out := make([]ChunkGeometry, 0, len(ids))
	for _, id := range ids {
		c := pageGet(s.chunks, uint32(id))
		if c == nil {
			base, _ := s.layout.NativeChunkBase(id)
			out = append(out, ChunkGeometry{Chunk: id, NativeBase: base})
			continue
		}
		g := c.geometry
		g.Slots = make([]SlotGeometry, len(c.slots))
		for i, slot := range c.slots {
			g.Slots[i] = cloneSlot(slot.geometry)
		}
		out = append(out, g)
	}
	return out, nil
}
func refreshChunk(c *chunkState, s *State) {
	c.geometry.Slots = nil
	first := true
	h := sha256.New()
	u := func(v uint32) { h.Write(binary.LittleEndian.AppendUint32(nil, v)) }
	f := func(v float32) { u(math.Float32bits(v)) }
	u(uint32(c.geometry.Chunk))
	for _, slot := range c.slots {
		c.geometry.Slots = append(c.geometry.Slots, slot.geometry)
		u(slot.geometry.SlotID)
		for _, v := range slot.geometry.Range {
			u(v)
		}
		for _, n := range slot.geometry.Nodes {
			u(n.NodeID)
			u(uint32(n.SourceModel))
			u(n.SourceGEOS)
			for i, p := range n.Position {
				for a, v := range p {
					f(v)
					if first {
						c.geometry.GeometryBounds.Min = p
						c.geometry.GeometryBounds.Max = p
					} else {
						c.geometry.GeometryBounds.Min[a] = min(c.geometry.GeometryBounds.Min[a], v)
						c.geometry.GeometryBounds.Max[a] = max(c.geometry.GeometryBounds.Max[a], v)
					}
				}
				first = false
				for _, v := range n.Normal[i] {
					f(v)
				}
			}
			for _, p := range n.Primitives {
				u(p.SourceType)
				u(p.NativeTopology)
				for _, v := range p.Indices {
					u(uint32(v))
				}
			}
			for _, uv := range n.ShadeUV {
				f(uv[0])
				f(uv[1])
			}
			for _, m := range n.Materials {
				u(m.SourceMaterial)
				u(m.SourceLayer)
				u(m.TextureID)
				u(m.CoordID)
				h.Write(m.TextureObject[:])
				for _, uv := range m.UV {
					f(uv[0])
					f(uv[1])
				}
			}
			if n.NormalLines != nil {
				h.Write(n.NormalLines.TextureObject[:])
				for _, p := range n.NormalLines.Position {
					for _, v := range p {
						f(v)
					}
				}
			}
		}
	}
	cx, cy, _ := s.layout.chunk(c.geometry.Chunk)
	lo, hi := float32(math.Inf(1)), float32(math.Inf(-1))
	for y := cy * 4; y <= min(cy*4+4, s.layout.info.Height-1); y++ {
		for x := cx * 4; x <= min(cx*4+4, s.layout.info.Width-1); x++ {
			z := pageGet(s.points, y*s.layout.info.Width+x).surface.Position[2]
			lo = min(lo, z)
			hi = max(hi, z)
		}
	}
	c.geometry.GroundZMin = lo
	c.geometry.GroundZMax = hi
	f(lo)
	f(hi)
	copy(c.geometry.Key[:], h.Sum(nil))
}
