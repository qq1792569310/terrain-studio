package cliff

import "encoding/binary"

// rewriteRuntime按作者「修改地形设置」整表重建运行地面表；旧表前缀不再成立。
// 页为持久COW结构，清根后重建不影响前驱State。
func (s *State) rewriteRuntime(ids []FourCC) {
	s.runtimePages, s.runtimeLookup, s.runtimeCount = nil, nil, 0
	for i, id := range ids {
		s.runtimePages = pageSet(s.runtimePages, uint32(i), RuntimeGround{uint32(i), id}, runtimeBytes)
		k := binary.LittleEndian.Uint32(id[:])
		if !pageGet(s.runtimeLookup, k).found {
			s.runtimeLookup = pageSet(s.runtimeLookup, k, runtimeIndex{uint32(i), true}, runtimeIndexBytes)
		}
	}
	s.runtimeCount = uint32(len(ids))
}

// paletteRewriteChunks列出display解析到已改行的点所在块；维护时只重算这些块的display并重发地面。
func paletteRewriteChunks(before, after *State) []ChunkID {
	n := max(before.RuntimeGroundCount(), after.RuntimeGroundCount())
	changed := map[uint32]bool{}
	for i := uint32(0); i < n; i++ {
		a, ea := before.RuntimeGround(i)
		b, eb := after.RuntimeGround(i)
		if (ea == nil) != (eb == nil) || a.ID != b.ID {
			changed[i] = true
		}
	}
	if len(changed) == 0 {
		return nil
	}
	l := before.layout
	seen := map[ChunkID]bool{}
	var out []ChunkID
	count := uint64(l.info.Width) * uint64(l.info.Height)
	for q := uint64(0); q < count; q++ {
		v := pageGet(before.points, uint32(q))
		if !changed[v.surface.Display.RuntimeGroundIndex] {
			continue
		}
		for _, cell := range l.incident(PointID(q)) {
			if id := l.cellChunk(cell); !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// CliffGroundTiles返回当前目录各真实崖型行引用的GroundTile/UpperTile；它们由display追加，不能被地面表操作移走。
func (c *TopologyCatalog) CliffGroundTiles() map[FourCC]bool {
	out := map[FourCC]bool{}
	if c == nil {
		return out
	}
	for _, row := range c.rows {
		for _, tile := range []CliffTileField{row.GroundTile, row.UpperTile} {
			if tile.Kind == CliffTileID && tile.ID != (FourCC{}) {
				out[tile.ID] = true
			}
		}
	}
	return out
}
