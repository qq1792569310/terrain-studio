package render

import (
	"encoding/binary"
	"fmt"
	"sort"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

const (
	chunkTiles = 4
	// 原表项数是独立的输入预算，不是v11点的低四位寻址范围；不得截掉未寻址尾项。
	maxGroundPaletteEntries = 4096
)

var corners = [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}}

type terrainData struct {
	source        TerrainSource
	ground        []GroundTexture
	profile       GroundProfile
	columns, rows int
	waterPreview  bool
}
type terrainGroup struct {
	texture    AssetKey
	blend      BlendMode
	palette    int
	vertices   []rendering.Vertex
	indices    []uint32
	geometry   rendering.SceneResourceRef
	indexCount uint32
}
type terrainChunk struct {
	groups        []terrainGroup
	shadeVertices []rendering.Vertex
	shadeIndices  []uint32
	shadeGeometry rendering.SceneResourceRef
	shadeCount    uint32
	box           bounds
}

func newTerrain(s TerrainSource, mapping []GroundTexture, textures map[AssetKey]rendering.SceneResourceRef) (*terrainData, error) {
	if s.Width < 2 || s.Height < 2 {
		return nil, fmt.Errorf("%w：地形尺寸%d×%d，至少需要2×2格点", ErrInvalidInput, s.Width, s.Height)
	}
	pointCount := uint64(s.Width) * uint64(s.Height)
	if uint64(len(s.Points)) != pointCount {
		return nil, fmt.Errorf("%w：地形点正文%d点与尺寸%d×%d所需%d点不符", ErrInvalidInput, len(s.Points), s.Width, s.Height, pointCount)
	}
	if len(s.GroundTiles) == 0 {
		return nil, fmt.Errorf("%w：原地面表项数为0", ErrInvalidInput)
	}
	if len(s.GroundTiles) > maxGroundPaletteEntries {
		return nil, fmt.Errorf("%w：原地面表%d项超过首期输入预算%d项", ErrUnsupported, len(s.GroundTiles), maxGroundPaletteEntries)
	}
	if !finite(s.Center[0]) || !finite(s.Center[1]) {
		return nil, fmt.Errorf("%w：地形中心[%g,%g]不是有限坐标", ErrInvalidInput, s.Center[0], s.Center[1])
	}
	byID := make(map[uint32]GroundTexture, len(mapping))
	for _, g := range mapping {
		if _, ok := byID[g.TileID]; ok {
			return nil, fmt.Errorf("%w：重复地面纹理映射", ErrInvalidInput)
		}
		if g.Columns != 4 && g.Columns != 8 {
			return nil, fmt.Errorf("%w：地面图集列数", ErrInvalidInput)
		}
		if _, ok := textures[g.Texture]; !ok {
			return nil, fmt.Errorf("%w：地面纹理未登记", ErrInvalidInput)
		}
		byID[g.TileID] = g
	}
	t := &terrainData{source: s, columns: (int(s.Width)-2)/chunkTiles + 1, rows: (int(s.Height)-2)/chunkTiles + 1}
	for i, id := range s.GroundTiles {
		g, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("%w：原地面表第%d项缺少fourcc %08x映射", ErrInvalidInput, i, id)
		}
		t.ground = append(t.ground, g)
	}
	for i, p := range s.Points {
		index := int(p[4] & 15)
		if index >= len(t.ground) {
			return nil, fmt.Errorf("%w：地形点%d（%d,%d）的低四位地面索引%d超出原表%d项（原byte4=%02x）", ErrInvalidInput, i, uint64(i)%uint64(s.Width), uint64(i)/uint64(s.Width), index, len(t.ground), p[4])
		}
	}
	return t, nil
}

func (t *terrainData) point(x, y int, patch map[uint32][7]byte) [7]byte {
	x = max(0, min(int(t.source.Width)-1, x))
	y = max(0, min(int(t.source.Height)-1, y))
	i := uint32(y*int(t.source.Width) + x)
	if p, ok := patch[i]; ok {
		return p
	}
	return t.source.Points[i]
}
func (t *terrainData) height(x, y int, patch map[uint32][7]byte) float32 {
	p := t.point(x, y, patch)
	return (float32(binary.LittleEndian.Uint16(p[:2])&0x3fff)-8192)/4 + (float32(p[6]&15)-2)*128
}

// 普通地表的角掩码与变体来自原层记录；每层独立执行原alpha/深度状态。
// 专用悬崖、坡道拓扑、水面和荒芜替换尚未在此路径实现。
func (t *terrainData) layers(x, y int, patch map[uint32][7]byte) (keys [4]AssetKey, cells, cols [4]int, mask int) {
	var slots [4]int
	var order []int
	for i, c := range corners {
		p := t.point(x+c[0], y+c[1], patch)
		slots[i] = int(p[4] & 15)
		found := false
		for _, v := range order {
			found = found || v == slots[i]
		}
		if !found {
			order = append(order, slots[i])
		}
	}
	sort.Ints(order)
	for i, s := range order {
		g := t.ground[s]
		keys[i] = g.Texture
		cols[i] = int(g.Columns)
		mask |= 1 << i
		if i == 0 {
			p := t.point(x, y, patch)
			v := int(p[5] & 31)
			cells[i] = nativeGroundCell(int(g.Columns), v)
			if s != 0 {
				mask |= 16
			}
		} else {
			bits := 0
			for c, b := range [4]int{2, 1, 8, 4} {
				if slots[c] == s {
					bits |= b
				}
			}
			cells[i] = (bits/4)*cols[i] + bits%4
		}
	}
	for i := len(order); i < 4; i++ {
		keys[i] = keys[0]
		cols[i] = cols[0]
	}
	return
}

func (t *terrainData) layerOrder(x, y int, patch map[uint32][7]byte) []int {
	var order []int
	for _, c := range corners {
		p := t.point(x+c[0], y+c[1], patch)
		s := int(p[4] & 15)
		found := false
		for _, v := range order {
			found = found || v == s
		}
		if !found {
			order = append(order, s)
		}
	}
	sort.Ints(order)
	return order
}

func (t *terrainData) buildChunk(index int, patch map[uint32][7]byte) terrainChunk {
	x0, y0 := (index%t.columns)*chunkTiles, (index/t.columns)*chunkTiles
	var out terrainChunk
	type groupKey struct {
		key     AssetKey
		palette int
	}
	groups := make(map[groupKey]int)
	for y := y0; y < min(y0+chunkTiles, int(t.source.Height)-1); y++ {
		for x := x0; x < min(x0+chunkTiles, int(t.source.Width)-1); x++ {
			keys, cells, cols, mask := t.layers(x, y, patch)
			order := t.layerOrder(x, y, patch)
			var tile [4]rendering.Vertex
			for ci, c := range corners {
				px, py := x+c[0], y+c[1]
				v := rendering.Vertex{Position: matrix.Vec3{t.source.Center[0] + float32(px)*128, t.height(px, py, patch), t.source.Center[1] + float32(py)*128}, Normal: t.normal(px, py, patch), Color: matrix.Color{1, 1, 1, 1}}
				tile[ci] = v
				out.box.add([3]float32(v.Position))
			}
			for layer := 0; layer < 4; layer++ {
				if mask&(1<<layer) == 0 {
					continue
				}
				// 相同像素身份可被多个原表项引用，仍保留原表项的mode0/mode2边界。
				palette := order[layer]
				k := groupKey{keys[layer], palette}
				at, ok := groups[k]
				if !ok {
					at = len(out.groups)
					groups[k] = at
					b := BlendAlpha
					if palette == 0 {
						b = BlendOpaque
					}
					out.groups = append(out.groups, terrainGroup{texture: keys[layer], palette: palette, blend: b})
				}
				g := &out.groups[at]
				base := uint32(len(g.vertices))
				for ci, v := range tile {
					v.UV0 = matrix.Vec2(nativeGroundUV(cells[layer], cols[layer], ci, int(t.profile.UVQualityCache)))
					g.vertices = append(g.vertices, v)
				}
				for _, i := range [6]uint32{0, 2, 1, 2, 3, 1} {
					g.indices = append(g.indices, base+i)
				}
			}
			base := uint32(len(out.shadeVertices))
			for _, v := range tile {
				v.UV0 = matrix.Vec2{((v.Position[0]-t.source.Center[0])/128-float32(x0))/4*.9375 + .0390625, ((v.Position[2]-t.source.Center[1])/128-float32(y0))/4*.9375 + .0390625}
				out.shadeVertices = append(out.shadeVertices, v)
			}
			for _, i := range [6]uint32{0, 2, 1, 2, 3, 1} {
				out.shadeIndices = append(out.shadeIndices, base+i)
			}
		}
	}
	sort.SliceStable(out.groups, func(i, j int) bool { return out.groups[i].palette < out.groups[j].palette })
	return out
}

type terrainPatchPlan struct {
	points   map[uint32][7]byte
	chunks   []int
	receiver map[int]bool
}

// 旧私有入口仍供高度合同使用，实际发布同时区分材质与receiver几何。
func (t *terrainData) planHeight(points []TerrainPointChange) (map[uint32][7]byte, []int, error) {
	p, err := t.planPatch(points)
	return p.points, p.chunks, err
}

func (t *terrainData) planPatch(points []TerrainPointChange) (terrainPatchPlan, error) {
	out := terrainPatchPlan{points: make(map[uint32][7]byte, len(points)), receiver: make(map[int]bool)}
	patch := make(map[uint32][7]byte, len(points))
	dirty := make(map[int]bool)
	for _, p := range points {
		if uint64(p.Index) >= uint64(len(t.source.Points)) || t.source.Points[p.Index] != p.Before {
			return out, fmt.Errorf("%w：地形旧7B点不匹配", ErrConflict)
		}
		if _, ok := patch[p.Index]; ok {
			return out, fmt.Errorf("%w：重复地形点", ErrInvalidInput)
		}
		before, after := p.Before, p.After
		before[0], before[1] = 0, before[1]&0xc0
		after[0], after[1] = 0, after[1]&0xc0
		before[4], after[4] = before[4]&0xd0, after[4]&0xd0
		before[5], after[5] = before[5]&0xe0, after[5]&0xe0
		if before != after {
			return out, fmt.Errorf("%w：本批仅支持高度低十四位和原地表/变体/荒芜清理位", ErrUnsupported)
		}
		if int(p.After[4]&15) >= len(t.ground) {
			return out, fmt.Errorf("%w：新地表低四位索引超出冷原表", ErrInvalidInput)
		}
		patch[p.Index] = p.After
	}
	// 全量校验前后正文后才计算闭包，不能因输入点次序漏掉邻点的候选值。
	for _, p := range points {
		if p.Before == p.After {
			continue
		}
		x, y := int(p.Index%t.source.Width), int(p.Index/t.source.Width)
		height := binary.LittleEndian.Uint16(p.Before[:2]) != binary.LittleEndian.Uint16(p.After[:2])
		if height {
			level := t.point(x, y, nil)[6] & 15
			for yy := max(0, y-2); yy <= min(int(t.source.Height)-1, y+2); yy++ {
				for xx := max(0, x-2); xx <= min(int(t.source.Width)-1, x+2); xx++ {
					for _, q := range [2][7]byte{t.point(xx, yy, nil), t.point(xx, yy, patch)} {
						unsupported := byte(0x70)
						if t.waterPreview {
							unsupported &^= 0x40
						}
						if q[4]&unsupported != 0 || q[6]&15 != level {
							return out, fmt.Errorf("%w：高度闭包触及未实现的荒芜/水/坡道/悬崖域", ErrUnsupported)
						}
					}
				}
			}
		}
		lo, hi := 1, 0
		if height {
			lo, hi = 2, 1
		}
		for yy := max(0, y-lo); yy <= min(int(t.source.Height)-2, y+hi); yy++ {
			for xx := max(0, x-lo); xx <= min(int(t.source.Width)-2, x+hi); xx++ {
				index := (yy/chunkTiles)*t.columns + xx/chunkTiles
				dirty[index] = true
				if height {
					out.receiver[index] = true
				}
			}
		}
	}
	for i := range dirty {
		out.chunks = append(out.chunks, i)
	}
	sort.Ints(out.chunks)
	out.points = patch
	return out, nil
}

func (t *terrainData) validateDirty(dirty []DirtyChunk) error {
	supported := DirtyGeometry | DirtyGroundMaterial | DirtyNormals | DirtyShoreline | DirtyBounds | DirtyGroundedObjects | DirtyShadeReceiver
	if t.waterPreview {
		supported |= DirtyWater
	}
	seen := make(map[[2]uint32]bool, len(dirty))
	for _, d := range dirty {
		k := [2]uint32{d.X, d.Y}
		if d.X >= uint32(t.columns) || d.Y >= uint32(t.rows) || d.Mask == 0 || d.Mask&^supported != 0 || seen[k] {
			return fmt.Errorf("%w：dirty块范围、原因或重复", ErrUnsupported)
		}
		seen[k] = true
	}
	return nil
}
