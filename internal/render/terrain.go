package render

import (
	"encoding/binary"
	"fmt"
	"math"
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
	columns, rows int
}
type terrainGroup struct {
	textures [4]AssetKey
	vertices []rendering.Vertex
	indices  []uint32
	geometry rendering.SceneResourceRef
}
type terrainChunk struct {
	groups []terrainGroup
	box    bounds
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
func (t *terrainData) normal(x, y int, patch map[uint32][7]byte) matrix.Vec3 {
	x0, x1 := max(x-1, 0), min(x+1, int(t.source.Width)-1)
	y0, y1 := max(y-1, 0), min(y+1, int(t.source.Height)-1)
	dx := (t.height(x1, y, patch) - t.height(x0, y, patch)) / float32((x1-x0)*128)
	dz := (t.height(x, y1, patch) - t.height(x, y0, patch)) / float32((y1-y0)*128)
	n := float32(math.Sqrt(float64(dx*dx + 1 + dz*dz)))
	return matrix.Vec3{-dx / n, 1 / n, -dz / n}
}

// 普通地表的角掩码、完整变化和 1/64 内缩复用已验证的几何/UV语义。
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
			if g.Columns == 8 {
				v %= 18
				if v < 16 {
					cells[i] = (v/4)*8 + 4 + v%4
				} else if v == 16 {
					cells[i] = 27
				}
			} else if v&1 != 0 {
				cells[i] = 15
			}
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

func (t *terrainData) buildChunk(index int, patch map[uint32][7]byte) terrainChunk {
	x0, y0 := (index%t.columns)*chunkTiles, (index/t.columns)*chunkTiles
	var out terrainChunk
	groups := make(map[[4]AssetKey]int)
	for y := y0; y < min(y0+chunkTiles, int(t.source.Height)-1); y++ {
		for x := x0; x < min(x0+chunkTiles, int(t.source.Width)-1); x++ {
			keys, cells, cols, mask := t.layers(x, y, patch)
			at, ok := groups[keys]
			if !ok {
				at = len(out.groups)
				groups[keys] = at
				out.groups = append(out.groups, terrainGroup{textures: keys})
			}
			g := &out.groups[at]
			base := uint32(len(g.vertices))
			for _, c := range corners {
				px, py := x+c[0], y+c[1]
				v := rendering.Vertex{Position: matrix.Vec3{t.source.Center[0] + float32(px)*128, t.height(px, py, patch), t.source.Center[1] + float32(py)*128}, Normal: t.normal(px, py, patch), Color: matrix.Color{1, 1, 1, 1}}
				v.JointIds[0] = int32(mask)
				var uv [4]matrix.Vec2
				for i := 0; i < 4; i++ {
					u := (1 + float32(c[0])*62) / 64
					vv := (1 + float32(1-c[1])*62) / 64
					uv[i] = matrix.Vec2{(u + float32(cells[i]%cols[i])) / float32(cols[i]), (vv + float32(cells[i]/cols[i])) / 4}
				}
				v.UV0 = uv[0]
				v.Tangent = matrix.Vec4{uv[1][0], uv[1][1], uv[2][0], uv[2][1]}
				v.JointWeights = matrix.Vec4{uv[3][0], uv[3][1]}
				g.vertices = append(g.vertices, v)
				out.box.add([3]float32(v.Position))
			}
			// XZY 换轴是反射，翻转三角索引使普通地表正面与 +Y 法线一致。
			for _, i := range [6]uint32{0, 2, 1, 2, 3, 1} {
				g.indices = append(g.indices, base+i)
			}
		}
	}
	return out
}

func (t *terrainData) planHeight(points []HeightPoint) (map[uint32][7]byte, []int, error) {
	patch := make(map[uint32][7]byte, len(points))
	dirty := make(map[int]bool)
	for _, p := range points {
		if uint64(p.Index) >= uint64(len(t.source.Points)) || t.source.Points[p.Index] != p.Before {
			return nil, nil, fmt.Errorf("%w：高度旧点不匹配", ErrConflict)
		}
		if _, ok := patch[p.Index]; ok {
			return nil, nil, fmt.Errorf("%w：重复高度点", ErrInvalidInput)
		}
		before, after := p.Before, p.After
		before[0], before[1] = 0, before[1]&0xc0
		after[0], after[1] = 0, after[1]&0xc0
		if before != after {
			return nil, nil, fmt.Errorf("%w：只允许编辑高度低十四位", ErrUnsupported)
		}
		patch[p.Index] = p.After
		x, y := int(p.Index%t.source.Width), int(p.Index/t.source.Width)
		// 一阶法线使用左右/前后邻点，因此脏点外扩一顶点，再覆盖其相邻tile。
		for yy := max(0, y-2); yy <= min(int(t.source.Height)-2, y+1); yy++ {
			for xx := max(0, x-2); xx <= min(int(t.source.Width)-2, x+1); xx++ {
				dirty[(yy/chunkTiles)*t.columns+xx/chunkTiles] = true
			}
		}
	}
	indices := make([]int, 0, len(dirty))
	for i := range dirty {
		indices = append(indices, i)
	}
	sort.Ints(indices)
	return patch, indices, nil
}
