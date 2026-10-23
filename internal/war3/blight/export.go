package blight

import (
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// nil是冷/低频恢复全量；非nil空集确实不导出。分配前核完整字节和键域。
func (s *State) ExportChunks(ids []cliff.ChunkID) ([]ChunkGeometry, error) {
	if s == nil || s.chunks.root == nil {
		return nil, fault(InvalidInput, "export", "状态未编译")
	}
	all := ids == nil
	count := uint64(len(ids))
	if all {
		count = s.chunkCount()
	}
	if count > s.chunkCount() {
		return nil, fault(InvalidInput, "export", "导出列表超过chunk总量")
	}
	seen := make(map[cliff.ChunkID]bool, len(ids))
	var bytes uint64
	for i := uint64(0); i < count; i++ {
		id := cliff.ChunkID(i)
		if !all {
			id = ids[i]
		}
		if uint64(id) >= s.chunkCount() || seen[id] {
			return nil, fault(InvalidInput, "export", "重复或越界chunk")
		}
		if !all {
			seen[id] = true
		}
		c := s.chunks.get(uint32(id))
		if c == nil {
			return nil, fault(IdentityMismatch, "export", "派生目录缺页")
		}
		n, e := chunkExportBytes(uint64(len(c.geometry.Records)))
		if e != nil {
			return nil, e
		}
		bytes, e = checkedAdd(bytes, n)
		if e != nil {
			return nil, e
		}
	}
	if bytes > s.exportLimit || bytes > uint64(^uint(0)>>1) {
		return nil, fault(CapacityExceeded, "export", "自有导出超过预留预算")
	}
	out := make([]ChunkGeometry, int(count))
	for i := range out {
		id := cliff.ChunkID(i)
		if !all {
			id = ids[i]
		}
		g := s.chunks.get(uint32(id)).geometry
		g.Records = append([]CellRecord(nil), g.Records...)
		g.Position = append([]cliff.Vec3(nil), g.Position...)
		g.Normal = append([]cliff.Vec3(nil), g.Normal...)
		g.UV = append([]cliff.Vec2(nil), g.UV...)
		g.Indices = append([]uint16(nil), g.Indices...)
		out[i] = g
	}
	return out, nil
}
