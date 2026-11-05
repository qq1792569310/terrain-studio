package cliff

import (
	"reflect"
	"sort"
	"unsafe"
)

// CompileCliffRewrite编出作者「修改地形设置」崖表整表替换/删除的过渡；旧头不再是新头前缀，
// 只要求同一universe、布局、Profile、Height、special与法线来源不变。前缀追加仍走CompileCliffPrefix。
func CompileCliffRewrite(in CliffPrefixInput) (*CliffPrefixTransition, error) {
	b, a := in.Before, in.After
	if b == nil || a == nil || in.UniverseKey == (Key{}) || b.info.UniverseKey != in.UniverseKey || a.info.UniverseKey != in.UniverseKey || in.MaxOwnedBytes == 0 || in.MaxExportBytes == 0 || len(in.AfterIDs) == 0 || uint64(len(in.AfterIDs))*4 > CatalogBudgetBytes {
		return nil, fault(IdentityMismatch, "cliff-rewrite", "目录或完整头来源无效")
	}
	bytes := uint64(unsafe.Sizeof(CliffPrefixTransition{})) + uint64(len(in.AfterIDs)+len(in.BeforeIDs))*4
	if bytes > in.MaxOwnedBytes || uint64(len(in.AfterIDs))*4 > in.MaxExportBytes {
		return nil, fault(CapacityExceeded, "cliff-rewrite", "整表过渡预扣不足")
	}
	if !reflect.DeepEqual(in.BeforeIDs, b.cliff) || !reflect.DeepEqual(in.AfterIDs, a.cliff) || !b.RewriteCompatible(a) {
		return nil, fault(IdentityMismatch, "cliff-rewrite", "旧头、规则或布局改义")
	}
	p := &CliffPrefixTransition{before: b, after: a, ids: append([]FourCC(nil), in.AfterIDs...), rewrite: true}
	p.info = CliffPrefixInfo{in.UniverseKey, CliffPaletteKey(in.BeforeIDs), CliffPaletteKey(in.AfterIDs), b.info.Key, a.info.Key, uint32(len(in.BeforeIDs)), uint32(len(in.AfterIDs)), bytes, uint64(len(in.AfterIDs)) * 4}
	return p, nil
}

// Rewrite为真表示整表替换/删除过渡，消费者按完整前驱头而非After前缀核对。
func (p *CliffPrefixTransition) Rewrite() bool { return p != nil && p.rewrite }

// BeforeCliffIDs返回过渡前驱目录的完整逻辑头。
func (p *CliffPrefixTransition) BeforeCliffIDs() []FourCC {
	if p == nil {
		return nil
	}
	return p.before.CliffIDs()
}

// RewriteCompatible：同一真实universe的两版目录只在崖表头与其派生行/模型上不同。
func (c *TopologyCatalog) RewriteCompatible(other *TopologyCatalog) bool {
	if c == nil || other == nil {
		return false
	}
	return c.info.UniverseKey != (Key{}) && c.info.UniverseKey == other.info.UniverseKey && c.layout.info.Key == other.layout.info.Key && c.profile == other.profile && c.height.Info().Key == other.height.Info().Key && c.special == other.special && c.line == other.line
}

// RewriteInput为整表改写准备同次冷输入：沿当前目录完整模型请求，丢弃改义类型的旧请求、
// 把删除行之后的类型下标前移并重排稠密ModelID；被丢弃类型由目录枚举按新行重新补齐。
func (c *TopologyCatalog) RewriteInput(ids []FourCC) (TopologyCatalogInput, error) {
	if c == nil || c.prefixInput == nil {
		return TopologyCatalogInput{}, fault(MissingResource, "cliff-rewrite", "缺同次冷输入")
	}
	at := map[FourCC]uint32{}
	for i, id := range ids {
		at[id] = uint32(i)
	}
	q := *c.prefixInput
	q.Initial.CliffIDs = append([]FourCC(nil), ids...)
	q.rewrite = true
	moved := map[ModelID]ModelID{}
	q.prefixModels = nil
	for _, m := range c.prefixInput.prefixModels {
		if int(m.CliffTypeIndex) < len(c.cliff) {
			t, ok := at[c.cliff[m.CliffTypeIndex]]
			if !ok {
				continue
			}
			m.CliffTypeIndex = t
		}
		moved[m.ID] = ModelID(len(q.prefixModels))
		m.ID = moved[m.ID]
		q.prefixModels = append(q.prefixModels, m)
	}
	q.prefixSpecialModels = nil
	for _, id := range c.prefixInput.prefixSpecialModels {
		if n, ok := moved[id]; ok {
			q.prefixSpecialModels = append(q.prefixSpecialModels, n)
		}
	}
	return q, nil
}

// cliffRewriteChunks列出崖型下标含义改变（替换、删除前移、新增使旧越界值生效）的点周围块；
// 字节未变的点没有作者逐点标记，这里补维护重建，半径覆盖ordinaryType/rampType的邻域读取。
func cliffRewriteChunks(before, after *State, s GroundSnapshot) []ChunkID {
	b, a := before.catalog.cliff, after.catalog.cliff
	var changed [16]bool
	found := false
	for t := 0; t < 15; t++ {
		ob, oa := t < len(b), t < len(a)
		changed[t] = ob != oa || ob && b[t] != a[t]
		found = found || changed[t]
	}
	if !found {
		return nil
	}
	l := after.layout
	w, h := int(l.info.Width), int(l.info.Height)
	cw, ch := int(l.info.CellWidth), int(l.info.CellHeight)
	seen := make([]bool, int(l.info.ChunkWidth)*int(l.info.ChunkHeight))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if !changed[rawPoint(s, PointID(y*w+x))[6]>>4] {
				continue
			}
			// 格坐标邻域[x-3,x+2]×[y-3,y+2]按4格块折算。
			for cy := max(0, y-3) / 4; cy <= min(ch-1, y+2)/4; cy++ {
				for cx := max(0, x-3) / 4; cx <= min(cw-1, x+2)/4; cx++ {
					seen[cy*int(l.info.ChunkWidth)+cx] = true
				}
			}
		}
	}
	var out []ChunkID
	for id, v := range seen {
		if v {
			out = append(out, ChunkID(id))
		}
	}
	return out
}

// PaletteOnlyChange：点只改地面表下标（raw[4]低4位）与/或崖型下标（raw[6]高4位），
// 高度、层级、坡道/水/荒芜标志与变体都不变；用于整表操作的作者期上界。
func PaletteOnlyChange(c PointChange) bool {
	a, b := c.Before, c.After
	return a[0] == b[0] && a[1] == b[1] && a[2] == b[2] && a[3] == b[3] && (a[4]^b[4])&0xf0 == 0 && a[5] == b[5] && (a[6]^b[6])&15 == 0
}

// PaletteChangeUpperBytes：递延作者期每个纯下标改动的分配上界（原byte页项、4个incident候选格、
// 变化格与点副本）；高度/拓扑改动仍按8KiB。
const PaletteChangeUpperBytes uint64 = 1024

// appendCliffDisplayTiles：崖表作者把维护期display将追加的GroundTile/UpperTile提前追加进同一作者Plan的
// 运行地面表，使表头追加与崖表操作同一revision、同一历史；与topology display同序（块升序、块内点序），
// 维护重建时已在表内，不再另起追加。chunks为本作者标了display重算（0x8000/0x0004）的块。
func (s *State) appendCliffDisplayTiles(c *TopologyCatalog, g GroundSnapshot, chunks []ChunkID) error {
	sort.Slice(chunks, func(i, j int) bool { return chunks[i] < chunks[j] })
	for _, id := range chunks {
		for _, q := range s.layout.chunkPoints(id) {
			pd, e := c.displayPlan(g, q)
			if e != nil {
				return e
			}
			if pd.typ < 0 || int(pd.typ) >= len(c.cliff) {
				continue
			}
			row, ok := c.rows[uint32(pd.typ)]
			if !ok {
				return fault(MissingResource, "topology-display", "实际类型行缺失")
			}
			tile := row.GroundTile
			if pd.upper {
				tile = row.UpperTile
			}
			if tile.Kind == CliffTileNothing || tile.Kind == CliffTileID && tile.ID == (FourCC{}) {
				continue
			}
			if tile.Kind != CliffTileID {
				return fault(MalformedResource, "topology-display", "tile分型不符")
			}
			if !c.groundSet[tile.ID] {
				return fault(MissingResource, "topology-display", "真实Ground池缺项")
			}
			if e := s.appendRuntime(tile.ID); e != nil {
				return e
			}
		}
	}
	return nil
}
