package blight

import (
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"math"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func snapshotShape(layout cliff.GridInfo, ground cliff.GroundSnapshot) error {
	if layout.Width < 2 || layout.Height < 2 || ground.View.Width != layout.Width || ground.View.Height != layout.Height || ground.View.PointCount() != uint64(layout.Width)*uint64(layout.Height) {
		return fault(InvalidInput, "snapshot", "canonical形状与R6布局不一致")
	}
	if ground.View.Deformation != water.GroundDeformationInactive {
		return fault(UnsupportedDomain, "snapshot", "未接入运行形变")
	}
	return nil
}
func validateCold(in ColdInput) (cliff.GridInfo, error) {
	if !validDefinition(in.Definition) {
		return cliff.GridInfo{}, fault(InvalidInput, "cold", "定义未编译")
	}
	if in.Surface == nil || in.Surface.Layout() == nil {
		return cliff.GridInfo{}, fault(InvalidInput, "cold", "R6全点态未编译")
	}
	si := in.Surface.Info()
	layout := in.Surface.Layout().Info()
	if si.Key == (cliff.Key{}) || layout.Key == (cliff.Key{}) || si.LayoutKey != layout.Key || si.GroundStamp != in.Ground.Stamp {
		return cliff.GridInfo{}, fault(IdentityMismatch, "cold", "R6身份/布局与canonical不一致")
	}
	if e := snapshotShape(layout, in.Ground); e != nil {
		return cliff.GridInfo{}, e
	}
	if len(in.Ground.View.Patch) != 0 {
		return cliff.GridInfo{}, fault(InvalidInput, "cold", "冷输入不接受overlay")
	}
	if in.Ground.View.Native != nil {
		for id := uint32(0); uint64(id) < in.Ground.View.PointCount(); id++ {
			if _, e := in.Ground.View.Project(id, [7]byte{0, 0, 0, 0, 0x20, 31}); e != nil {
				return cliff.GridInfo{}, e
			}
		}
	}
	return layout, nil
}
func pointMetadata(p [7]byte) pointMeta { return pointMeta{p[4] & 0x20, p[5] & 31} }
func cellPoints(layout cliff.GridInfo, id cliff.CellID) [4]cliff.PointID {
	x, y := uint32(id)%layout.CellWidth, uint32(id)/layout.CellWidth
	p := cliff.PointID(y*layout.Width + x)
	return [4]cliff.PointID{p, p + 1, p + cliff.PointID(layout.Width), p + cliff.PointID(layout.Width) + 1}
}
func rawMask(layout cliff.GridInfo, id cliff.CellID, get func(uint32) pointMeta) uint8 {
	var mask uint8
	for i, p := range cellPoints(layout, id) {
		if get(uint32(p)).blight != 0 {
			mask |= [4]uint8{2, 1, 8, 4}[i]
		}
	}
	return mask
}
func chunkRange(layout cliff.GridInfo, id cliff.ChunkID) (x0, y0, spanX, spanY uint32) {
	x0, y0 = (uint32(id)%layout.ChunkWidth)*4, (uint32(id)/layout.ChunkWidth)*4
	return x0, y0, min(uint32(4), layout.CellWidth-x0), min(uint32(4), layout.CellHeight-y0)
}
func collectRecords(layout cliff.GridInfo, id cliff.ChunkID, d *Definition, get func(uint32) pointMeta) ([16]CellRecord, [16]uint8, int) {
	x0, y0, sx, sy := chunkRange(layout, id)
	var records [16]CellRecord
	var tile [16]uint8
	n := 0
	for x := x0; x < x0+sx; x++ {
		for y := y0; y < y0+sy; y++ {
			cell := cliff.CellID(y*layout.CellWidth + x)
			mask := rawMask(layout, cell, get)
			if mask == 0 {
				continue
			}
			v := get(y*layout.Width + x).variation
			t := (x - x0) + sx*(y-y0)
			records[n] = CellRecord{Cell: cell, LocalTileIndex: t, RawMask: mask, Variation: v, PackedUV: packedUV(mask, v, d.info.Extended)}
			tile[t] = uint8(n + 1)
			n++
		}
	}
	return records, tile, n
}
func EstimateCold(in ColdInput) (Cost, error) {
	layout, e := validateCold(in)
	if e != nil {
		return Cost{}, e
	}
	minimum, e := fullCost(layout, 0, uint64(len(in.Ground.Stamp.DocumentID)))
	if e != nil {
		return Cost{}, e
	}
	if e = within(minimum, in.Ground.View.PointCount(), in.Limits); e != nil {
		return Cost{}, e
	}
	get := func(id uint32) pointMeta { return nativePointMetadata(in.Ground.View, id) }
	var quads uint64
	for y := uint32(0); y < layout.CellHeight; y++ {
		for x := uint32(0); x < layout.CellWidth; x++ {
			if rawMask(layout, cliff.CellID(y*layout.CellWidth+x), get) != 0 {
				quads++
			}
		}
	}
	cost, e := fullCost(layout, quads, uint64(len(in.Ground.Stamp.DocumentID)))
	if e != nil {
		return Cost{}, e
	}
	if e = within(cost, in.Ground.View.PointCount(), in.Limits); e != nil {
		return Cost{}, e
	}
	return cost, nil
}
func CompileCold(in ColdInput) (*State, error) {
	cost, e := EstimateCold(in)
	if e != nil {
		return nil, e
	}
	layout := in.Surface.Layout().Info()
	s := &State{definition: in.Definition, surface: in.Surface.Clone(), layout: layout, stamp: in.Ground.Stamp, cost: cost, exportLimit: in.Limits.MaxExportBytes}
	s.meta = newTable(in.Ground.View.PointCount(), func(id uint32) pointMeta { return nativePointMetadata(in.Ground.View, id) }, encodeMeta)
	var buildErr error
	s.chunks = newTable(s.chunkCount(), func(id uint32) *chunkData {
		if buildErr != nil {
			return nil
		}
		r, t, n := collectRecords(layout, cliff.ChunkID(id), s.definition, s.meta.get)
		c, err := materializeChunk(s.definition, layout, cliff.ChunkID(id), r[:n], t, s.surface)
		if err != nil {
			buildErr = err
			return nil
		}
		return c
	}, encodeChunk)
	if buildErr != nil {
		return nil, buildErr
	}
	s.seal()
	return s, nil
}
func cellGeometry(surface *cliff.State, layout cliff.GridInfo, cell cliff.CellID, p uint32, quality uint8) ([4]cliff.Vec3, [4]cliff.Vec3, [4]cliff.Vec2, error) {
	var positions, normals [4]cliff.Vec3
	for i, q := range cellPoints(layout, cell) {
		v, e := surface.Point(q)
		if e != nil {
			return positions, normals, [4]cliff.Vec2{}, e
		}
		for _, vector := range []cliff.Vec3{v.Position, v.Normal} {
			for _, f := range vector {
				if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
					return positions, normals, [4]cliff.Vec2{}, fault(UnsupportedDomain, "geometry", "R6点值非有限")
				}
			}
		}
		positions[i], normals[i] = v.Position, v.Normal
	}
	return positions, normals, quadUV(p, quality), nil
}
func materializeChunk(d *Definition, layout cliff.GridInfo, id cliff.ChunkID, records []CellRecord, tile [16]uint8, surface *cliff.State) (*chunkData, error) {
	q := len(records)
	c := &chunkData{tile: tile, geometry: ChunkGeometry{Chunk: id, DefinitionKey: d.info.Key, NativeClass: 0xf0}}
	g := &c.geometry
	if q > 0 {
		g.HasGeometry = true
		g.NativeClass = 0xfe
		g.Records = append([]CellRecord(nil), records...)
		g.Position = make([]cliff.Vec3, 4*q)
		g.Normal = make([]cliff.Vec3, 4*q)
		g.UV = make([]cliff.Vec2, 4*q)
		g.Indices = make([]uint16, 6*q)
		for i, r := range records {
			p, n, uv, e := cellGeometry(surface, layout, r.Cell, r.PackedUV, d.info.UVQualityCache)
			if e != nil {
				return nil, e
			}
			copy(g.Position[i*4:], p[:])
			copy(g.Normal[i*4:], n[:])
			copy(g.UV[i*4:], uv[:])
			for j, index := range [6]uint16{0, 1, 2, 2, 1, 3} {
				g.Indices[i*6+j] = uint16(i*4) + index
			}
			for j, v := range p {
				if i == 0 && j == 0 {
					g.Bounds = Bounds{Min: v, Max: v}
					continue
				}
				for a := range v {
					if v[a] < g.Bounds.Min[a] {
						g.Bounds.Min[a] = v[a]
					}
					if v[a] > g.Bounds.Max[a] {
						g.Bounds.Max[a] = v[a]
					}
				}
			}
		}
	}
	sealChunk(c)
	return c, nil
}
func hashU32(h hash.Hash, v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	h.Write(b[:])
}
func sealChunk(c *chunkData) {
	g := &c.geometry
	h := sha256.New()
	h.Write([]byte("R7/BlightDraw/1"))
	h.Write(g.DefinitionKey[:])
	hashU32(h, uint32(g.Chunk))
	hashU32(h, uint32(len(g.Records)))
	h.Write([]byte{g.NativeClass})
	// 仅记录成员/顺序进入draw身份；诊断raw mask/variation不混成GPU变化。
	for _, r := range g.Records {
		hashU32(h, uint32(r.Cell))
		hashU32(h, r.LocalTileIndex)
	}
	for _, array := range [][]cliff.Vec3{g.Position, g.Normal} {
		for _, v := range array {
			for _, f := range v {
				hashU32(h, math.Float32bits(f))
			}
		}
	}
	for _, v := range g.UV {
		for _, f := range v {
			hashU32(h, math.Float32bits(f))
		}
	}
	for _, i := range g.Indices {
		var b [2]byte
		binary.LittleEndian.PutUint16(b[:], i)
		h.Write(b[:])
	}
	copy(g.Key[:], h.Sum(nil))
	h = sha256.New()
	h.Write([]byte("R7/BlightRecords/1"))
	h.Write(g.Key[:])
	for _, r := range g.Records {
		hashU32(h, uint32(r.Cell))
		hashU32(h, r.LocalTileIndex)
		h.Write([]byte{r.RawMask, r.Variation})
		hashU32(h, r.PackedUV)
	}
	copy(c.identity[:], h.Sum(nil))
}

// 冷元数据只消费荒芜旗和低5变体，完整Before另由作者净证检查。
func nativePointMetadata(view water.GroundView, id uint32) pointMeta {
	p, _ := view.Project(id, [7]byte{0, 0, 0, 0, 0x20, 31})
	return pointMetadata(p)
}
