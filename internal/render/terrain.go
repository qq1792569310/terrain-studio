package render

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sort"
	"unsafe"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

const (
	chunkTiles = 4
	// 原表项数是独立的输入预算，不是v11点的低四位寻址范围；不得截掉未寻址尾项。
	maxGroundPaletteEntries = 4096
)

var corners = [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}}

type terrainData struct {
	source           TerrainSource
	ground           []GroundTexture
	profile          GroundProfile
	columns, rows    int
	waterPreview     bool
	cliffPreview     bool
	layout           *cliff.GridLayout
	state            *cliff.State
	native           *water.NativePointView
	groundDefinition *water.GroundDefinition
	stamp            cliff.GroundStamp
	catalog          AssetKey
	cliffUniverse    AssetKey
	cliffResources   AssetKey
	runtimeGround    []GroundTexture
	runtimeObjects   []cliff.TextureObjectKey
	groundFallback   *CliffTextureBinding
	objectTokens     map[cliff.TextureObjectKey]uint32
	textures         map[AssetKey]rendering.SceneResourceRef
	sampling         map[AssetKey]TextureSampling
	topologyGround   map[uint32]TopologyGroundBinding
	rampPreview      bool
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
	err           error
}

// ordinary范围保持供原receiver使用；荒芜只扩同chunk地表提交/capture范围。
func (c terrainChunk) groundBounds(blight *blightChunkGPU) bounds {
	out := c.box
	if blight != nil && blight.box.valid {
		out.add(blight.box.min)
		out.add(blight.box.max)
	}
	return out
}

func newTerrain(s TerrainSource, mapping []GroundTexture, textures map[AssetKey]rendering.SceneResourceRef, prepared ...*cliff.State) (*terrainData, error) {
	return newTerrainWithNative(s, mapping, textures, nil, prepared...)
}

func newTerrainWithNative(s TerrainSource, mapping []GroundTexture, textures map[AssetKey]rendering.SceneResourceRef, native *water.NativePointView, prepared ...*cliff.State) (*terrainData, error) {
	scheduled := len(prepared) > 0 && prepared[0] != nil && prepared[0].Scheduled()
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
	if len(s.GroundTiles) > maxGroundPaletteEntries && !scheduled {
		return nil, fmt.Errorf("%w：原地面表%d项超过首期输入预算%d项", ErrUnsupported, len(s.GroundTiles), maxGroundPaletteEntries)
	}
	if !finite(s.Center[0]) || !finite(s.Center[1]) {
		return nil, fmt.Errorf("%w：地形中心[%g,%g]不是有限坐标", ErrInvalidInput, s.Center[0], s.Center[1])
	}
	// 原W3E地面表可重复同一TileID（CC3E37FE的Xdrt在下标6与12）；原生按下标逐项查Terrain.slk同一行，
	// 两个下标取同一纹理。映射按TileID收一份即可，下面按原表逐下标展开，重复下标各自画该纹理。
	byID := make(map[uint32]GroundTexture, len(mapping))
	for _, g := range mapping {
		if g.Columns != 4 && g.Columns != 8 {
			return nil, fmt.Errorf("%w：地面图集列数", ErrInvalidInput)
		}
		if _, ok := textures[g.Texture]; !ok {
			return nil, fmt.Errorf("%w：地面纹理未登记", ErrInvalidInput)
		}
		byID[g.TileID] = g
	}
	layout, err := cliff.CompileLayout(cliff.GridInput{Width: s.Width, Height: s.Height, AuthorOrigin: cliff.Vec2(s.Center)})
	if err != nil {
		return nil, err
	}
	// 同步Open只借输入；后续Apply写自己的7B镜像，不穿透C正文或旧恢复输入。
	if scheduled {
		bytes, e := cliffInstanceBytes(prepared[0].Cost())
		if e != nil {
			return nil, e
		}
		// 初始完整N的映射/对象键和随后palette安装的候选副本也在分配前预留。
		perPalette := uint64(8) + 2*uint64(unsafe.Sizeof(GroundTexture{})) + uint64(unsafe.Sizeof(cliff.TextureObjectKey{})) + 64
		owned := uint64(len(s.Points))*7 + uint64(len(s.GroundTiles))*perPalette
		if owned > cliff.InstanceBudgetBytes || bytes > cliff.InstanceBudgetBytes-owned {
			return nil, fmt.Errorf("%w：作者镜像与派生联合实例预算", ErrUnsupported)
		}
	}
	s.Points = append([][7]byte(nil), s.Points...)
	s.GroundTiles = append([]uint32(nil), s.GroundTiles...)
	if err := validateNativeSource(native, s); err != nil {
		return nil, err
	}
	t := &terrainData{source: s, native: native, layout: layout, columns: (int(s.Width)-2)/chunkTiles + 1, rows: (int(s.Height)-2)/chunkTiles + 1, objectTokens: make(map[cliff.TextureObjectKey]uint32), textures: textures}
	t.rampPreview = scheduled
	t.stamp = cliff.GroundStamp{DocumentID: "legacy", Revision: 1, SourceSHA: legacyGroundSHA(s)}
	if len(prepared) > 0 && prepared[0] != nil {
		t.state = prepared[0].Clone()
		t.layout = t.state.Layout()
		t.stamp = t.state.Info().GroundStamp
	}
	for _, id := range s.GroundTiles {
		g, ok := byID[id]
		if !ok {
			g.TileID = id
		}
		t.ground = append(t.ground, g)
		var object cliff.TextureObjectKey
		binary.LittleEndian.PutUint32(object[:4], id)
		object[31] = 1
		t.runtimeObjects = append(t.runtimeObjects, object)
		if _, ok = t.objectTokens[object]; !ok {
			t.objectTokens[object] = uint32(len(t.objectTokens) + 1)
		}
	}
	for i, p := range s.Points {
		if native != nil {
			// 原盘不是Native运行值；实际消费时由同根精确Known门验证地材。
			break
		}
		index := int(p[4] & 15)
		if index >= len(t.ground) && !scheduled {
			return nil, fmt.Errorf("%w：地形点%d（%d,%d）的低四位地面索引%d超出原表%d项（原byte4=%02x）", ErrInvalidInput, i, uint64(i)%uint64(s.Width), uint64(i)/uint64(s.Width), index, len(t.ground), p[4])
		}
	}
	t.runtimeGround = t.ground
	return t, nil
}

func (t *terrainData) point(x, y int, patch map[uint32][7]byte) [7]byte {
	p, err := t.pointChecked(x, y, patch)
	if err != nil {
		panic(err)
	}
	return p
}

func (t *terrainData) pointChecked(x, y int, patch map[uint32][7]byte) ([7]byte, error) {
	x = max(0, min(int(t.source.Width)-1, x))
	y = max(0, min(int(t.source.Height)-1, y))
	i := uint32(y*int(t.source.Width) + x)
	return t.pointValue(i, patch)
}
func (t *terrainData) height(x, y int, patch map[uint32][7]byte) float32 {
	p, err := cliff.PointSurface(t.layout, cliff.GroundSnapshot{Stamp: t.stamp, View: t.nativeGroundView(patch), Ground: t.groundDefinition}, cliff.PointID(y*int(t.source.Width)+x))
	if err != nil {
		return nonFiniteTerrain()
	}
	return p[2]
}

// 普通地表只消费A最终发布层；专用崖坡和水各走独立实体管线。
func (t *terrainData) layers(x, y int, patch map[uint32][7]byte) (keys [4]AssetKey, cells, cols [4]int, mask int) {
	state, err := t.surfaceForPatch(patch)
	if err != nil {
		return
	}
	p, err := state.GroundCell(cliff.CellID(y*(int(t.source.Width)-1) + x))
	if err != nil || !p.Visible {
		return
	}
	for i, layer := range p.Layers {
		if layer.PackedMaterialByte == 0xf0 {
			continue
		}
		if i >= 4 {
			return [4]AssetKey{}, [4]int{}, [4]int{}, 0
		}
		g, _, e := t.groundBinding(layer, state)
		if e != nil {
			return [4]AssetKey{}, [4]int{}, [4]int{}, 0
		}
		keys[i], cols[i] = g.Texture, int(g.Columns)
		mask |= 1 << i
		if layer.Ordinal == 0 {
			cells[i] = nativeGroundCell(int(g.Columns), int(layer.Variation))
		} else {
			cells[i] = int(layer.CornerMask/4)*int(g.Columns) + int(layer.CornerMask%4)
		}
	}
	for i := len(p.Layers); i < 4; i++ {
		keys[i], cols[i] = keys[0], cols[0]
	}
	return
}

func (t *terrainData) layerOrder(x, y int, patch map[uint32][7]byte) []int {
	state, err := t.surfaceForPatch(patch)
	if err != nil {
		return nil
	}
	p, err := state.GroundCell(cliff.CellID(y*(int(t.source.Width)-1) + x))
	if err != nil || !p.Visible {
		return nil
	}
	order := make([]int, len(p.Layers))
	for i, layer := range p.Layers {
		order[i] = int(layer.RuntimeGroundIndex)
	}
	return order
}

func (t *terrainData) buildChunk(index int, patch map[uint32][7]byte) terrainChunk {
	state, err := t.surfaceForPatch(patch)
	if err != nil {
		return terrainChunk{err: err}
	}
	return t.buildDerivedChunk(index, state)
}

type groundRecord struct {
	order                        [24]byte
	x, y, cell, columns, palette int
	texture                      AssetKey
	object                       cliff.TextureObjectKey
}

func (t *terrainData) buildDerivedChunk(index int, state *cliff.State) terrainChunk {
	x0, y0 := (index%t.columns)*chunkTiles, (index/t.columns)*chunkTiles
	var out terrainChunk
	x1, y1 := min(x0+chunkTiles, int(t.source.Width)-1), min(y0+chunkTiles, int(t.source.Height)-1)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			p, err := state.Point(cliff.PointID(y*int(t.source.Width) + x))
			if err != nil {
				out.err = err
				return out
			}
			out.box.add([3]float32{p.Position[0], p.Position[2], p.Position[1]})
		}
	}
	var records []groundRecord
	for y := y0; y < min(y0+chunkTiles, int(t.source.Height)-1); y++ {
		for x := x0; x < min(x0+chunkTiles, int(t.source.Width)-1); x++ {
			publication, err := state.GroundCell(cliff.CellID(y*(int(t.source.Width)-1) + x))
			if err != nil {
				out.err = err
				return out
			}
			if !publication.Visible {
				continue
			}
			var tile [4]rendering.Vertex
			for ci, c := range corners {
				px, py := x+c[0], y+c[1]
				p, e := state.Point(cliff.PointID(py*int(t.source.Width) + px))
				if e != nil {
					out.err = e
					return out
				}
				v := rendering.Vertex{Position: matrix.Vec3{p.Position[0], p.Position[2], p.Position[1]}, Normal: matrix.Vec3{p.Normal[0], p.Normal[2], p.Normal[1]}, Color: matrix.Color{1, 1, 1, 1}}
				tile[ci] = v
			}
			for _, layer := range publication.Layers {
				if layer.PackedMaterialByte == 0xf0 {
					continue
				}
				g, object, e := t.groundBinding(layer, state)
				if e != nil {
					out.err = e
					return out
				}
				cell := int(layer.CornerMask/4)*int(g.Columns) + int(layer.CornerMask%4)
				if layer.Ordinal == 0 {
					cell = nativeGroundCell(int(g.Columns), int(layer.Variation))
				}
				uvWord := uint32(layer.CornerMask)
				if g.Columns == 8 {
					if uvWord == 0 || uvWord == 15 {
						v := uint32(layer.Variation) % 18
						if v < 16 {
							uvWord = v | 0x300
						} else if v == 16 {
							uvWord = 0x10f
						} else {
							uvWord = 0x100
						}
					} else {
						uvWord |= 0x100
					}
				}
				palette := int(layer.RuntimeGroundIndex)
				if layer.UsesStock0 {
					palette = 255
				}
				record := groundRecord{x: x, y: y, cell: cell, columns: int(g.Columns), palette: palette, texture: g.Texture, object: object}
				binary.LittleEndian.PutUint32(record.order[:4], uint32(layer.Ordinal))
				record.order[4] = layer.PackedMaterialByte
				binary.LittleEndian.PutUint32(record.order[8:12], t.objectTokens[object])
				binary.LittleEndian.PutUint32(record.order[12:16], uint32(x))
				binary.LittleEndian.PutUint32(record.order[16:20], uint32(y))
				binary.LittleEndian.PutUint32(record.order[20:24], uvWord)
				records = append(records, record)
			}
			base := uint32(len(out.shadeVertices))
			for ci, v := range tile {
				c := corners[ci]
				uv, e := t.layout.GroundReceiverUV(cliff.ChunkID(index), cliff.PointID((y+c[1])*int(t.source.Width)+x+c[0]))
				if e != nil {
					out.err = e
					return out
				}
				v.UV0 = matrix.Vec2(uv)
				out.shadeVertices = append(out.shadeVertices, v)
			}
			for _, i := range [6]uint32{0, 2, 1, 2, 3, 1} {
				out.shadeIndices = append(out.shadeIndices, base+i)
			}
		}
	}
	sort.SliceStable(records, func(i, j int) bool { return bytes.Compare(records[i].order[:], records[j].order[:]) < 0 })
	var previous cliff.TextureObjectKey
	for i, record := range records {
		blend := BlendAlpha
		if record.order[4] == 0 {
			blend = BlendOpaque
		}
		// 原排序记录的tag决定档位；同对象也不能把异档记录并成一次draw。
		if i == 0 || previous != record.object || out.groups[len(out.groups)-1].blend != blend {
			out.groups = append(out.groups, terrainGroup{texture: record.texture, palette: record.palette, blend: blend})
			previous = record.object
		}
		g := &out.groups[len(out.groups)-1]
		base := uint32(len(g.vertices))
		for ci, c := range corners {
			p, err := state.Point(cliff.PointID((record.y+c[1])*int(t.source.Width) + record.x + c[0]))
			if err != nil {
				out.err = err
				return out
			}
			g.vertices = append(g.vertices, rendering.Vertex{Position: matrix.Vec3{p.Position[0], p.Position[2], p.Position[1]}, Normal: matrix.Vec3{p.Normal[0], p.Normal[2], p.Normal[1]}, UV0: matrix.Vec2(nativeGroundUV(record.cell, record.columns, ci, int(t.profile.UVQualityCache))), Color: matrix.Color{1, 1, 1, 1}})
		}
		for _, at := range [6]uint32{0, 2, 1, 2, 3, 1} {
			g.indices = append(g.indices, base+at)
		}
	}
	return out
}

type terrainPatchPlan struct {
	points   map[uint32][7]byte
	chunks   []int
	receiver map[int]bool
}

// 旧私有入口仍供高度合同使用，实际发布同时区分材质与receiver几何。
func (t *terrainData) planHeight(points []TerrainPointChange) (map[uint32][7]byte, []int, error) {
	if actualTerrainKind(points)&(TerrainChangeGroundMaterial|TerrainChangeTopology|TerrainChangeWaterRaw|TerrainChangeWaterFlag) != 0 {
		return nil, nil, fmt.Errorf("%w：高度私有入口不能夹带材质", ErrUnsupported)
	}
	p, err := t.planPatch(points)
	return p.points, p.chunks, err
}

func (t *terrainData) planPatch(points []TerrainPointChange, trustedTopology ...bool) (terrainPatchPlan, error) {
	return t.planPatchWithSpecial(points, nil, trustedTopology...)
}

func (t *terrainData) planPatchWithSpecial(points []TerrainPointChange, proof *terrainSpecialProof, trustedTopology ...bool) (terrainPatchPlan, error) {
	if proof != nil && !proof.matches(t) {
		return terrainPatchPlan{}, fmt.Errorf("%w：特殊点位权限不是实际已校核前驱", ErrConflict)
	}
	out := terrainPatchPlan{points: make(map[uint32][7]byte, len(points)), receiver: make(map[int]bool)}
	patch := make(map[uint32][7]byte, len(points))
	dirty := make(map[int]bool)
	for _, p := range points {
		old, err := t.pointValue(p.Index, nil)
		if err != nil {
			return out, err
		}
		if uint64(p.Index) >= t.nativeGroundView(nil).PointCount() || old != p.Before {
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
		if len(trustedTopology) != 0 && trustedTopology[0] {
			before[5], after[5], before[6], after[6] = 0, 0, 0, 0
			if t.rampPreview && len(trustedTopology) > 1 && trustedTopology[1] {
				before[4] &^= 0x90
				after[4] &^= 0x90
			}
			// 热整地只清ramp；历史沿opaque原登记恢复，均不开放shadow或水。
			if proof.allowsRampChange(t, p) {
				before[4] &^= 0x10
				after[4] &^= 0x10
			}
			if len(trustedTopology) > 2 && trustedTopology[2] {
				before[2], after[2] = 0, 0
				before[3] &= 0xc0
				after[3] &= 0xc0
				before[4] &^= 0x40
				after[4] &^= 0x40
			}
		}
		if before != after {
			return out, fmt.Errorf("%w：本批仅支持高度低十四位和原地表/变体/荒芜置清位", ErrUnsupported)
		}
		if int(p.After[4]&15) >= len(t.ground) && !(t.rampPreview && len(trustedTopology) != 0 && trustedTopology[0]) {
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
		if height && !t.cliffPreview {
			at, err := t.pointValue(p.Index, nil)
			if err != nil {
				return out, err
			}
			level := at[6] & 15
			for yy := max(0, y-2); yy <= min(int(t.source.Height)-1, y+2); yy++ {
				for xx := max(0, x-2); xx <= min(int(t.source.Width)-1, x+2); xx++ {
					index := uint32(yy*int(t.source.Width) + xx)
					old, err := t.pointValue(index, nil)
					if err != nil {
						return out, err
					}
					next, err := t.pointValue(index, patch)
					if err != nil {
						return out, err
					}
					for _, q := range [2][7]byte{old, next} {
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
	if t.cliffPreview {
		supported |= DirtyCliff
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
