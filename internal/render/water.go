package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"unsafe"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

type waterType struct {
	definition WaterDefinition
	depth      *water.DepthDefinition
}
type waterGeometry struct {
	ref        rendering.SceneResourceRef
	count      uint32
	vertices   []rendering.Vertex
	baseColors [][4]byte // 与顶点一一对应；第一次Depth×Global后的不可变基色。
	indices    []uint32
	digest     AssetKey
}
type waterChunk struct {
	index            int
	min, max, center [3]float32 // 原WC3范围和距离点，不随相位波动。
	geometry         []waterGeometry
	digest           AssetKey
}
type waterData struct {
	source     WaterSource
	catalog    AssetKey
	ground     *water.GroundDefinition
	types      []waterType
	chunks     []*waterChunk
	lastPhase  []WaterPhaseState
	lastUpdate WaterFrameStats
	resources  *TerrainWaterBinding
}
type waterPatch struct {
	chunks map[int]*waterChunk
	stats  WaterFrameStats
	retire []rendering.SceneResourceRef
}

func waterWord(b *bytes.Buffer, v uint32)   { _ = binary.Write(b, binary.LittleEndian, v) }
func waterFloat(b *bytes.Buffer, v float32) { waterWord(b, math.Float32bits(v)) }
func waterKey(b *bytes.Buffer, v AssetKey)  { b.Write(v[:]) }

// WaterCatalogHash排除相位和传入hash；定义身份由资源层发布，实际字段仍完整编码。
func WaterCatalogHash(source WaterSource) (AssetKey, error) {
	var b bytes.Buffer
	b.WriteString("v3-water-catalog-v1\x00")
	if source.Deformation != WaterDeformationNoneInPreview || len(source.Definitions) == 0 || !finite(source.GroundRules.MaxHeight) {
		return AssetKey{}, fmt.Errorf("%w：水目录或运行形变域未明确", ErrUnsupported)
	}
	waterWord(&b, uint32(source.Deformation))
	waterFloat(&b, source.GroundRules.MaxHeight)
	waterWord(&b, uint32(len(source.Definitions)))
	seen := make(map[AssetKey]bool)
	for i, d := range source.Definitions {
		if d.Key == (AssetKey{}) || seen[d.Key] || d.TypeIndex != uint32(i) || d.RowID == "" || len(d.Frames) == 0 || uint64(len(d.Frames)) > math.MaxInt32 || d.Cells == 0 || d.Cells > math.MaxInt32 || d.FilterMode > 5 || d.NativeSamplerFlags != 14 || !finite(d.HeightOffset) {
			return AssetKey{}, fmt.Errorf("%w：水定义%d的身份/槽/尺寸/材质", ErrInvalidInput, i)
		}
		seen[d.Key] = true
		if _, err := water.CompilePhase(water.PhaseRules{Cells: int32(d.Cells), Min: d.Motion.Min, Max: d.Motion.Max, Rate: d.Motion.Rate, Reverse: d.Motion.ReverseUV, TextureCount: int32(len(d.Frames)), TextureOffset: d.TextureOffset, TextureRate: d.TextureRate}); err != nil {
			return AssetKey{}, err
		}
		if _, err := water.CompileDepth(waterDepthRules(d)); err != nil {
			return AssetKey{}, err
		}
		waterKey(&b, d.Key)
		waterWord(&b, d.TypeIndex)
		waterWord(&b, uint32(len(d.RowID)))
		b.WriteString(d.RowID)
		waterFloat(&b, d.HeightOffset)
		waterWord(&b, d.Cells)
		waterFloat(&b, d.TextureRate)
		waterWord(&b, uint32(d.TextureOffset))
		for _, a := range [][3]float32{d.Motion.Min, d.Motion.Max, d.Motion.Rate} {
			for _, n := range a {
				waterFloat(&b, n)
			}
		}
		for _, v := range d.Motion.ReverseUV {
			if v {
				waterWord(&b, 1)
			} else {
				waterWord(&b, 0)
			}
		}
		for _, n := range []float32{d.MinDepth, d.MaxDepth, d.DeepLevel} {
			waterFloat(&b, n)
		}
		for _, c := range d.DepthRGBA {
			b.Write(c[:])
		}
		b.Write(d.GlobalRGBA[:])
		if d.Lighting {
			waterWord(&b, 1)
		} else {
			waterWord(&b, 0)
		}
		waterWord(&b, d.FilterMode)
		waterWord(&b, d.NativeSamplerFlags)
		waterWord(&b, uint32(len(d.Frames)))
		for _, slot := range d.Frames {
			if slot.Texture == (AssetKey{}) || (slot.Profile != WaterSlotOrdinary && slot.Profile != WaterSlotNullFallbackV2) {
				return AssetKey{}, fmt.Errorf("%w：水槽身份/profile", ErrInvalidInput)
			}
			waterKey(&b, slot.Texture)
			waterWord(&b, uint32(slot.Profile))
		}
	}
	return AssetKey(sha256.Sum256(b.Bytes())), nil
}
func waterDepthRules(d WaterDefinition) water.DepthRules {
	return water.DepthRules{MinDepth: d.MinDepth, MaxDepth: d.MaxDepth, DeepLevel: d.DeepLevel, SMin: d.DepthRGBA[0], SMax: d.DepthRGBA[1], DMin: d.DepthRGBA[2], DMax: d.DepthRGBA[3]}
}
func newWater(source *WaterSource, s *sceneData, textures []TextureAsset, recovery ...InitialScene) (*waterData, error) {
	if source == nil {
		if len(recovery) == 1 && recovery[0].CliffRecovery != nil {
			created := recovery[0].CliffRecovery.info.WaterCreated
			for _, delta := range recovery[0].PendingCliffChanges {
				var err error
				created, err = planWaterCreated(delta.TerrainPlan, created)
				if err != nil {
					return nil, err
				}
			}
			if created {
				return nil, fmt.Errorf("%w：暖Created不能按最终无旗丢掉水输入", ErrConflict)
			}
		}
		return nil, nil
	}
	catalog, err := WaterCatalogHash(*source)
	if err != nil {
		return nil, err
	}
	if source.Phase.CatalogHash != catalog {
		return nil, fmt.Errorf("%w：水目录hash不匹配", ErrConflict)
	}
	owned := *source
	if s.waterResources != nil && s.waterResources.info.CatalogHash == catalog {
		owned.Definitions = s.waterResources.source.Definitions
	} else {
		owned.Definitions = append([]WaterDefinition(nil), source.Definitions...)
	}
	owned.Phase.Types = append([]WaterPhaseState(nil), source.Phase.Types...)
	w := &waterData{source: owned, catalog: catalog, resources: s.waterResources}
	w.ground, err = water.CompileGround(source.GroundRules)
	if err != nil {
		return nil, err
	}
	byKey := make(map[AssetKey]TextureAsset, len(textures))
	for _, t := range textures {
		byKey[t.Key] = t
	}
	for i, d := range owned.Definitions {
		if w.resources == nil {
			d.Frames = append([]WaterTextureSlot(nil), d.Frames...)
			w.source.Definitions[i] = d
		}
		var depth *water.DepthDefinition
		var e error
		if w.resources != nil {
			depth = w.resources.depth[i]
		} else {
			depth, e = water.CompileDepth(waterDepthRules(d))
		}
		if e != nil {
			return nil, e
		}
		for _, slot := range d.Frames {
			t, ok := byKey[slot.Texture]
			if !ok || t.Sampling != SamplingNativeWater || t.ModelSampler {
				return nil, fmt.Errorf("%w：水槽缺真实水采样资产", ErrInvalidInput)
			}
			flags := uint32(14)
			if slot.Profile == WaterSlotNullFallbackV2 {
				flags = 1
			}
			if t.NativeSamplerFlags != flags {
				return nil, fmt.Errorf("%w：水槽实际flags与来源profile不同", ErrConflict)
			}
			if slot.Profile == WaterSlotNullFallbackV2 {
				if len(t.Levels) != 1 || t.Levels[0].Width != 8 || t.Levels[0].Height != 8 || len(t.Levels[0].Pixels) != 256 {
					return nil, fmt.Errorf("%w：V2 NULL槽尺寸/mip", ErrInvalidInput)
				}
				for p := 0; p < len(t.Levels[0].Pixels); p += 4 {
					if !bytes.Equal(t.Levels[0].Pixels[p:p+4], []byte{0, 0, 192, 64}) {
						return nil, fmt.Errorf("%w：V2 NULL槽原常量像素", ErrInvalidInput)
					}
				}
			}
		}
		w.types = append(w.types, waterType{d, depth})
	}
	if _, err = w.validatePhase(&source.Phase); err != nil {
		return nil, err
	}
	w.lastPhase = append([]WaterPhaseState(nil), source.Phase.Types...)
	if s.terrainMaterials != nil {
		total := s.terrain.state.Cost().OwnedBytes
		for _, n := range []uint64{uint64(s.terrain.columns) * uint64(s.terrain.rows) * (uint64(unsafe.Sizeof(waterChunk{})) + uint64(len(w.types))*uint64(unsafe.Sizeof(waterGeometry{})) + 8), func() uint64 {
			if s.blight != nil {
				return s.blight.source.State.Cost().OwnedBytes
			}
			return 0
		}()} {
			if n > cliff.InstanceBudgetBytes || total > cliff.InstanceBudgetBytes-n {
				return nil, ErrUnsupported
			}
			total += n
		}
	}
	w.chunks = make([]*waterChunk, s.terrain.columns*s.terrain.rows)
	if s.terrainMaterials != nil {
		if len(recovery) != 1 {
			return nil, ErrConflict
		}
		return w.restoreScheduledWater(s, recovery[0])
	}
	for i := range w.chunks {
		w.chunks[i], err = w.buildChunk(s, i, nil)
		if err != nil {
			return nil, err
		}
	}
	return w, nil
}
func (w *waterData) groundView(t *terrainData, patch map[uint32][7]byte) water.GroundView {
	return t.nativeGroundView(patch)
}
func (w *waterData) buildChunk(s *sceneData, index int, patch map[uint32][7]byte) (*waterChunk, error) {
	t := s.terrain
	view := w.groundView(t, patch)
	x0, y0 := (index%t.columns)*4, (index/t.columns)*4
	x1, y1 := min(x0+4, int(t.source.Width)-1), min(y0+4, int(t.source.Height)-1)
	c := &waterChunk{index: index, geometry: make([]waterGeometry, len(w.types))}
	base, err := t.layout.NativeChunkBase(cliff.ChunkID(index))
	if err != nil {
		return nil, err
	}
	c.min = [3]float32{base[0] - 128, base[1] - 128, float32(math.Inf(1))}
	c.max = [3]float32{base[0] + 640, base[1] + 640, float32(math.Inf(-1))}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			at := uint32(y)*t.source.Width + uint32(x)
			g, e := w.ground.GroundHeight(view, at)
			if e != nil {
				return nil, e
			}
			c.min[2] = min(c.min[2], g)
			c.max[2] = max(c.max[2], g)
			v, e := w.ground.WaterCorner(view, at, w.types[0].definition.HeightOffset)
			if e != nil {
				return nil, e
			}
			if v.Wet {
				c.min[2] = min(c.min[2], v.StaticZ)
				c.max[2] = max(c.max[2], v.StaticZ)
			}
		}
	}
	c.center = [3]float32{base[0] + 256, base[1] + 256, float32((float64(c.min[2]) + float64(c.max[2])) * .5)}
	for ti, typ := range w.types {
		geo := &c.geometry[ti]
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				var samples [4]water.CornerSample
				wet := false
				for ci, corner := range corners {
					at := uint32(y+corner[1])*t.source.Width + uint32(x+corner[0])
					v, e := w.ground.WaterCorner(view, at, typ.definition.HeightOffset)
					if e != nil {
						return nil, e
					}
					samples[ci] = v
					wet = wet || v.Wet
				}
				if !wet {
					continue
				}
				base := uint32(len(geo.vertices))
				for ci, corner := range corners {
					px, py := x+corner[0], y+corner[1]
					xy, e := t.layout.PointXY(cliff.PointID(py*int(t.source.Width) + px))
					if t.native != nil {
						nativeXY, err := t.native.PackedXY(uint32(py*int(t.source.Width) + px))
						xy, e = cliff.Vec2(nativeXY), err
					}
					if e != nil {
						return nil, e
					}
					object, e := s.shade.objectRGBForViewChecked(t, view, [2]float32(xy))
					if e != nil {
						return nil, e
					}
					baseColor, color, e := waterVertexColor(typ, samples[ci].Depth, object)
					if e != nil {
						return nil, e
					}
					cell := int(typ.definition.Cells)
					inv := float32(1 / float64(cell))
					u := float32(float32(x%cell) * inv)
					v := float32(float32(y%cell) * inv)
					u = float32(u + float32(corner[0])*inv)
					v = float32(v + float32(corner[1])*inv)
					geo.vertices = append(geo.vertices, rendering.Vertex{Position: matrix.Vec3{xy[0], samples[ci].StaticZ, xy[1]}, Normal: matrix.Vec3{0, 1, 0}, UV0: matrix.Vec2{u, v}, Color: matrix.Color{float32(color[0]) / 255, float32(color[1]) / 255, float32(color[2]) / 255, float32(color[3]) / 255}})
					geo.baseColors = append(geo.baseColors, baseColor)
				}
				// 原BL/BR/TL/TR的012,213经一次XZY反射换绕序，保宿主CW约定。
				for _, i := range [6]uint32{0, 2, 1, 2, 3, 1} {
					geo.indices = append(geo.indices, base+i)
				}
			}
		}
		geo.count = uint32(len(geo.indices))
	}
	if err := c.seal(); err != nil {
		return nil, err
	}
	return c, nil
}

// 构造和恢复重乘共享内容身份；基色同样是实际缓存正文，不能只签最终显示色。
func (c *waterChunk) seal() error {
	for i := range c.geometry {
		geo := &c.geometry[i]
		var b bytes.Buffer
		for _, v := range geo.vertices {
			for _, n := range []float32{v.Position[0], v.Position[1], v.Position[2], v.UV0[0], v.UV0[1], v.Color[0], v.Color[1], v.Color[2], v.Color[3]} {
				waterFloat(&b, n)
			}
		}
		waterWord(&b, uint32(len(geo.baseColors)))
		for _, color := range geo.baseColors {
			b.Write(color[:])
		}
		for _, i := range geo.indices {
			waterWord(&b, i)
		}
		geo.digest = AssetKey(sha256.Sum256(b.Bytes()))
	}
	var b bytes.Buffer
	waterWord(&b, uint32(c.index))
	for _, a := range [][3]float32{c.min, c.max, c.center} {
		for _, v := range a {
			if !finite(v) {
				return fmt.Errorf("%w：水源chunk范围越界", ErrInvalidInput)
			}
			waterFloat(&b, v)
		}
	}
	for _, g := range c.geometry {
		waterKey(&b, g.digest)
	}
	c.digest = AssetKey(sha256.Sum256(b.Bytes()))
	return nil
}
func (r *Renderer) registerWaterChunk(c, old *waterChunk, refs *[]rendering.SceneResourceRef, stats *WaterFrameStats, retainCPU ...bool) error {
	for i := range c.geometry {
		g := &c.geometry[i]
		if old != nil && old.geometry[i].digest == g.digest && old.geometry[i].ref.Valid() {
			g.ref = old.geometry[i].ref
		} else if g.count != 0 {
			ref, e := r.resources.CreateGeometry(fmt.Sprintf("v3/%d/water/%d/%d/%d", r.sceneID, c.index, i, r.nextGeometry), g.vertices, g.indices)
			if e != nil {
				return e
			}
			r.nextGeometry++
			g.ref = ref
			*refs = append(*refs, ref)
			stats.GeometryCreated++
		}
		if len(retainCPU) == 0 || !retainCPU[0] {
			g.vertices = nil
			g.baseColors = nil
			g.indices = nil
		}
	}
	return nil
}
func (w *waterData) planPatch(r *Renderer, s *sceneData, points map[uint32][7]byte, refs *[]rendering.SceneResourceRef) (*waterPatch, error) {
	p := &waterPatch{chunks: make(map[int]*waterChunk)}
	if len(points) == 0 {
		return p, nil
	}
	ordered := waterAffectedChunks(s.terrain, points)
	for _, i := range ordered {
		c, e := w.buildChunk(s, i, points)
		if e != nil {
			return nil, e
		}
		old := w.chunks[i]
		if old.digest == c.digest {
			continue
		}
		if e = r.registerWaterChunk(c, old, refs, &p.stats); e != nil {
			return nil, e
		}
		for gi, g := range old.geometry {
			if g.ref.Valid() && g.ref != c.geometry[gi].ref {
				p.retire = append(p.retire, g.ref)
				p.stats.GeometryRetired++
			}
		}
		p.chunks[i] = c
		p.stats.ChangedChunks++
	}
	return p, nil
}
func waterAffectedChunks(t *terrainData, points map[uint32][7]byte) []int {
	indices := make(map[int]bool)
	if len(t.source.Points) > 1<<18 {
		for i := 0; i < t.columns*t.rows; i++ {
			indices[i] = true
		}
	} else {
		for at := range points {
			x, y := int(at%t.source.Width), int(at/t.source.Width)
			for yy := max(0, y-3); yy <= min(int(t.source.Height)-2, y+2); yy++ {
				for xx := max(0, x-3); xx <= min(int(t.source.Width)-2, x+2); xx++ {
					indices[(yy/4)*t.columns+xx/4] = true
				}
			}
		}
	}
	ordered := make([]int, 0, len(indices))
	for i := range indices {
		ordered = append(ordered, i)
	}
	sort.Ints(ordered)
	return ordered
}
func (p *waterPatch) commit(w *waterData) {
	for i, c := range p.chunks {
		w.chunks[i] = c
	}
	w.lastUpdate = p.stats
}

func copyWaterChunk(c *waterChunk, own, clear bool) *waterChunk {
	if c == nil {
		return nil
	}
	out := *c
	out.geometry = append([]waterGeometry(nil), c.geometry...)
	for i := range out.geometry {
		g := &out.geometry[i]
		if clear {
			g.ref = rendering.SceneResourceRef{}
		}
		if own {
			g.vertices = append([]rendering.Vertex(nil), g.vertices...)
			g.baseColors = append([][4]byte(nil), g.baseColors...)
			g.indices = append([]uint32(nil), g.indices...)
		}
	}
	return &out
}

func waterBodyBytes(c *waterChunk) uint64 {
	if c == nil {
		return 0
	}
	n := uint64(unsafe.Sizeof(*c)) + uint64(len(c.geometry))*uint64(unsafe.Sizeof(waterGeometry{}))
	for _, g := range c.geometry {
		n += uint64(len(g.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(g.baseColors))*4 + uint64(len(g.indices))*4
	}
	return n
}

// checkpoint封CPU执行体，绝不序列化设备Ref或用最终作者7B重造旧缓存。
func waterRecoveryBytes(b *bytes.Buffer, c *waterChunk) {
	if c == nil {
		waterWord(b, 0)
		return
	}
	waterWord(b, 1)
	waterWord(b, uint32(c.index))
	waterKey(b, c.digest)
	for _, v := range [][3]float32{c.min, c.max, c.center} {
		for _, n := range v {
			waterFloat(b, n)
		}
	}
	waterWord(b, uint32(len(c.geometry)))
	for _, g := range c.geometry {
		waterWord(b, g.count)
		waterKey(b, g.digest)
		waterWord(b, uint32(len(g.vertices)))
		_ = binary.Write(b, binary.LittleEndian, g.vertices)
		waterWord(b, uint32(len(g.baseColors)))
		for _, color := range g.baseColors {
			b.Write(color[:])
		}
		waterWord(b, uint32(len(g.indices)))
		for _, i := range g.indices {
			waterWord(b, i)
		}
	}
}

func (w *waterData) restoreScheduledWater(s *sceneData, input InitialScene) (*waterData, error) {
	for i := range w.chunks {
		w.chunks[i] = &waterChunk{index: i, geometry: make([]waterGeometry, len(w.types))}
	}
	cp := input.CliffRecovery
	if cp == nil {
		return w, nil
	}
	if cp.info.Integrity != cliffRecoveryIntegrity(cp) || cp.materials == nil || cp.info.WaterCreated && cp.waterCatalog != w.catalog || !cp.info.WaterCreated && cp.waterCatalog != (AssetKey{}) || cp.info.WaterPreparedCatalog != (AssetKey{}) && cp.info.WaterPreparedCatalog != w.catalog || len(cp.waterBody) != 0 && len(cp.waterBody) != len(w.chunks) {
		return nil, ErrConflict
	}
	if len(cp.waterBody) == 0 {
		if cp.info.WaterCreated {
			for _, c := range cp.state.ScheduleChunks() {
				if c.Flags&2 != 0 || c.CachePresent {
					return nil, fmt.Errorf("%w：已执行checkpoint缺水缓存正文", ErrConflict)
				}
			}
		}
	} else {
		if e := checkCliffCheckpointBudget(cp.state, cp.blight, len(cp.points), cp.materials, cp.waterBody); e != nil {
			return nil, e
		}
		total := uint64(0)
		for i, c := range cp.waterBody {
			if c == nil || c.index != i || len(c.geometry) != len(w.types) {
				return nil, ErrConflict
			}
			n := waterBodyBytes(c)
			if n > cliff.InstanceBudgetBytes || total > cliff.InstanceBudgetBytes-n {
				return nil, ErrUnsupported
			}
			total += n
			for _, g := range c.geometry {
				if len(g.indices) != int(g.count) || len(g.baseColors) != len(g.vertices) || g.count != 0 && len(g.vertices) == 0 {
					return nil, ErrConflict
				}
				for _, at := range g.indices {
					if int(at) >= len(g.vertices) {
						return nil, ErrConflict
					}
				}
			}
		}
		for i, c := range cp.waterBody {
			w.chunks[i] = copyWaterChunk(c, true, true)
		}
	}
	points := append([][7]byte(nil), cp.points...)
	native := cp.nativePoints
	// CP持有真实旧水几何；只重乘新Object色，不从最终作者深度重建延期缓存。
	baseTerrain := *s.terrain
	baseTerrain.source.Points, baseTerrain.state, baseTerrain.native = points, cp.state, native
	view := w.groundView(&baseTerrain, nil)
	for _, c := range w.chunks {
		populated := false
		for gi := range c.geometry {
			g := &c.geometry[gi]
			for vi := range g.vertices {
				v := &g.vertices[vi]
				object, e := s.shade.objectRGBForViewChecked(&baseTerrain, view, [2]float32{v.Position[0], v.Position[2]})
				if e != nil {
					return nil, e
				}
				color := waterObjectColor(g.baseColors[vi], object)
				v.Color = matrix.Color{float32(color[0]) / 255, float32(color[1]) / 255, float32(color[2]) / 255, float32(color[3]) / 255}
				populated = true
			}
		}
		if populated {
			if e := c.seal(); e != nil {
				return nil, e
			}
		}
	}
	created := cp.info.WaterCreated
	for _, delta := range input.PendingCliffChanges {
		if delta.TerrainPlan == nil {
			return nil, ErrConflict
		}
		afterNative, e := nativeAfterChange(delta, native)
		if e != nil {
			return nil, e
		}
		if e = validateNativeNet(delta.Terrain, native, afterNative); e != nil {
			return nil, e
		}
		created, e = planWaterCreated(delta.TerrainPlan, created)
		if e != nil {
			return nil, e
		}
		patch := make(map[uint32][7]byte, len(delta.Terrain))
		for _, p := range delta.Terrain {
			if uint64(p.Index) >= uint64(len(points)) || native == nil && points[p.Index] != p.Before {
				return nil, ErrConflict
			}
			patch[p.Index] = p.After
		}
		sp := delta.TerrainPlan.SchedulePatch()
		if !created {
			for at, point := range patch {
				points[at] = point
			}
			native = afterNative
			continue
		}
		build := map[int]bool{}
		for _, a := range sp.Actions {
			if a.Kind == cliff.ScheduleBuild || a.Kind == cliff.ScheduleWater {
				build[int(a.Chunk)] = true
			}
		}
		for _, id := range sp.Rebuilt {
			build[int(id)] = true
		}
		t := *s.terrain
		t.source = s.terrain.source
		t.source.Points = points
		t.state = sp.Next
		t.native = afterNative
		prefix := *s
		prefix.terrain = &t
		if e := w.checkScheduledWaterBudget(nil, &prefix, patch, build, delta.TerrainPlan.Info().SurfaceCost, delta.TerrainPlan.Info().BlightCost); e != nil {
			return nil, e
		}
		ids := make([]int, 0, len(build))
		for id := range build {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		for _, id := range ids {
			if id < 0 || id >= len(w.chunks) {
				return nil, ErrConflict
			}
			c, e := w.buildChunk(&prefix, id, patch)
			if e != nil {
				return nil, e
			}
			w.chunks[id] = c
		}
		for _, id := range sp.Destroyed {
			if !build[int(id)] {
				if int(id) >= len(w.chunks) {
					return nil, ErrConflict
				}
				old := w.chunks[id]
				w.chunks[id] = &waterChunk{index: int(id), min: old.min, max: old.max, center: old.center, geometry: make([]waterGeometry, len(w.types))}
			}
		}
		for id, p := range patch {
			points[id] = p
		}
		native = afterNative
	}
	if !created || nativePointsKey(native) != nativePointsKey(input.NativePoints) {
		return nil, fmt.Errorf("%w：水恢复的Created/Native终点不同", ErrConflict)
	}
	if len(points) != len(input.Terrain.Points) {
		return nil, ErrConflict
	}
	for i, p := range points {
		if native != nil {
			break
		}
		if p != input.Terrain.Points[i] {
			return nil, ErrConflict
		}
	}
	return w, nil
}

// 在候选实际顶点分配前计算真实湿格数；不把当前作者全图冒已执行water缓存。
func (w *waterData) checkScheduledWaterBudget(r *Renderer, s *sceneData, points map[uint32][7]byte, ids map[int]bool, cost cliff.Cost, extra blight.Cost) error {
	total := uint64(0)
	add := func(n uint64) error {
		if n > cliff.InstanceBudgetBytes || total > cliff.InstanceBudgetBytes-n {
			return fmt.Errorf("%w：水执行缓存/旧prepared/候选联合实例预算", ErrUnsupported)
		}
		total += n
		return nil
	}
	joint, e := jointTerrainInstanceBytes(cost, extra)
	if e != nil {
		return e
	}
	if e = add(joint); e != nil {
		return e
	}
	if e = add(uint64(len(s.terrain.source.Points)) * 7); e != nil {
		return e
	}
	if s.terrainMaterials != nil {
		if e = add(s.terrainMaterials.candidateBytes(len(s.terrainMaterials.state.GroundIDs), true)); e != nil {
			return e
		}
	}
	seen := map[*waterChunk]bool{}
	for _, c := range w.chunks {
		if c != nil {
			seen[c] = true
			if e := add(waterBodyBytes(c)); e != nil {
				return e
			}
		}
	}
	if r != nil && r.modelFrame != nil && r.modelFrame.water != nil {
		for _, c := range r.modelFrame.water.active {
			if !seen[c] {
				seen[c] = true
				if e := add(waterBodyBytes(c)); e != nil {
					return e
				}
			}
		}
	}
	view := w.groundView(s.terrain, points)
	for id := range ids {
		if id < 0 || id >= len(w.chunks) {
			return ErrConflict
		}
		x0, y0 := id%s.terrain.columns*4, id/s.terrain.columns*4
		quads := uint64(0)
		for y := y0; y < min(y0+4, int(s.terrain.source.Height)-1); y++ {
			for x := x0; x < min(x0+4, int(s.terrain.source.Width)-1); x++ {
				wet := false
				for _, corner := range corners {
					v, e := w.ground.WaterCorner(view, uint32(y+corner[1])*s.terrain.source.Width+uint32(x+corner[0]), w.types[0].definition.HeightOffset)
					if e != nil {
						return e
					}
					wet = wet || v.Wet
				}
				if wet {
					quads++
				}
			}
		}
		n := uint64(unsafe.Sizeof(waterChunk{})) + uint64(len(w.types))*uint64(unsafe.Sizeof(waterGeometry{})) + quads*uint64(len(w.types))*(4*(uint64(unsafe.Sizeof(rendering.Vertex{}))+4)+6*4)
		if e := add(n); e != nil {
			return e
		}
	}
	return nil
}

func (w *waterData) planScheduled(r *Renderer, s *sceneData, points map[uint32][7]byte, sp cliff.SchedulePatch, cache []bool, refs *[]rendering.SceneResourceRef, cost cliff.Cost, extra blight.Cost) (*waterPatch, error) {
	out := &waterPatch{chunks: make(map[int]*waterChunk)}
	build, all, destroyed := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for _, id := range sp.Destroyed {
		destroyed[int(id)] = true
		all[int(id)] = true
	}
	for _, a := range sp.Actions {
		if a.Kind == cliff.ScheduleBuild || a.Kind == cliff.ScheduleWater {
			build[int(a.Chunk)] = true
			all[int(a.Chunk)] = true
		}
	}
	for _, id := range sp.Rebuilt {
		build[int(id)] = true
		all[int(id)] = true
	}
	for _, id := range sp.CacheCreated {
		all[int(id)] = true
	}
	for _, id := range sp.CacheRetired {
		all[int(id)] = true
	}
	if e := w.checkScheduledWaterBudget(r, s, points, build, cost, extra); e != nil {
		return nil, e
	}
	order := make([]int, 0, len(all))
	for i := range all {
		order = append(order, i)
	}
	sort.Ints(order)
	for _, i := range order {
		if i < 0 || i >= len(w.chunks) || i >= len(cache) {
			return nil, ErrConflict
		}
		old := w.chunks[i]
		c := copyWaterChunk(old, false, false)
		if destroyed[i] && !build[i] {
			c = &waterChunk{index: i, min: old.min, max: old.max, center: old.center, geometry: make([]waterGeometry, len(w.types))}
		}
		var e error
		if build[i] {
			c, e = w.buildChunk(s, i, points)
			if e != nil {
				return nil, e
			}
		}
		if c == nil {
			return nil, ErrConflict
		}
		if cache[i] {
			if e = r.registerWaterChunk(c, old, refs, &out.stats, true); e != nil {
				return nil, e
			}
		} else {
			for j := range c.geometry {
				c.geometry[j].ref = rendering.SceneResourceRef{}
			}
		}
		for j, g := range old.geometry {
			if g.ref.Valid() && g.ref != c.geometry[j].ref {
				out.retire = append(out.retire, g.ref)
				out.stats.GeometryRetired++
			}
		}
		out.chunks[i] = c
		out.stats.ChangedChunks++
	}
	return out, nil
}

// R11实体只按已接纳的原resident/cache集合组包，仍保水相位和原24B排序前缀。
func (r *Renderer) filterScheduledWaterFrame(f *classicFrame) error {
	if r.scene.terrainMaterials == nil || f.water == nil {
		return nil
	}
	w, wf := r.scene.water, f.water
	f.stats.Queue24Collected -= wf.stats.QueueCollected
	f.q24 = nil
	wf.active = nil
	wf.stats.QueueCollected, wf.stats.QueueAccepted, wf.stats.Quads = 0, 0, 0
	for _, c := range w.chunks {
		if r.terrainResident(c.index) && r.scene.terrainMaterials.cache[c.index] {
			wf.active = append(wf.active, c)
		}
	}
	wf.stats.ActiveChunks = uint64(len(wf.active))
	eye := r.view.NativeCamera.Eye
	for ti := len(w.types) - 1; ti >= 0; ti-- {
		for _, c := range wf.active {
			wf.stats.QueueCollected++
			f.stats.Queue24Collected++
			x, y, z := float64(c.center[0])-float64(eye[0]), float64(c.center[1])-float64(eye[1]), float64(c.center[2])-float64(eye[2])
			distance := float32(z*z + x*x + y*y)
			if !finite(distance) {
				return ErrInvalidInput
			}
			wf.stats.Quads += uint64(c.geometry[ti].count / 6)
			if len(f.q24) >= nativeQueueLimit {
				continue
			}
			p := wf.phase[ti]
			d := &waterDraw{chunk: c, typ: &w.types[ti], phase: p, texture: w.types[ti].definition.Frames[p.TextureIndex].Texture}
			f.q24 = append(f.q24, modelRecord24{words: [6]uint32{5, 0xffffff9c, math.Float32bits(distance), 0x57415452, uint32(c.index + 1), uint32(ti)}, water: d})
			wf.stats.QueueAccepted++
		}
	}
	var hash bytes.Buffer
	hash.WriteString("v3/scheduled-water-frame/1\x00")
	hash.Write(w.catalog[:])
	writeTerrainBoundary(&hash, r.scene.terrainBoundary)
	for _, p := range wf.phase {
		encodeWaterPhase(&hash, p)
	}
	for _, c := range wf.active {
		waterWord(&hash, uint32(c.index))
		hash.Write(c.digest[:])
	}
	for _, record := range f.q24 {
		for _, word := range record.words {
			waterWord(&hash, word)
		}
	}
	wf.hash = AssetKey(sha256.Sum256(hash.Bytes()))
	return nil
}
