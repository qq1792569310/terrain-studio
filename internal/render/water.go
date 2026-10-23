package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/water"
)

type waterType struct {
	definition WaterDefinition
	depth      *water.DepthDefinition
}
type waterGeometry struct {
	ref      rendering.SceneResourceRef
	count    uint32
	vertices []rendering.Vertex
	indices  []uint32
	digest   AssetKey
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
func newWater(source *WaterSource, s *sceneData, textures []TextureAsset) (*waterData, error) {
	if source == nil {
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
	owned.Definitions = append([]WaterDefinition(nil), source.Definitions...)
	owned.Phase.Types = append([]WaterPhaseState(nil), source.Phase.Types...)
	w := &waterData{source: owned, catalog: catalog}
	w.ground, err = water.CompileGround(source.GroundRules)
	if err != nil {
		return nil, err
	}
	byKey := make(map[AssetKey]TextureAsset, len(textures))
	for _, t := range textures {
		byKey[t.Key] = t
	}
	for i, d := range owned.Definitions {
		d.Frames = append([]WaterTextureSlot(nil), d.Frames...)
		w.source.Definitions[i] = d
		depth, e := water.CompileDepth(waterDepthRules(d))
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
	w.chunks = make([]*waterChunk, s.terrain.columns*s.terrain.rows)
	for i := range w.chunks {
		w.chunks[i], err = w.buildChunk(s, i, nil)
		if err != nil {
			return nil, err
		}
	}
	return w, nil
}
func (w *waterData) groundView(t *terrainData, patch map[uint32][7]byte) water.GroundView {
	return water.GroundView{Width: t.source.Width, Height: t.source.Height, Points: t.source.Points, Patch: patch, Deformation: water.GroundDeformationInactive}
}
func (w *waterData) buildChunk(s *sceneData, index int, patch map[uint32][7]byte) (*waterChunk, error) {
	t := s.terrain
	view := w.groundView(t, patch)
	x0, y0 := (index%t.columns)*4, (index/t.columns)*4
	x1, y1 := min(x0+4, int(t.source.Width)-1), min(y0+4, int(t.source.Height)-1)
	c := &waterChunk{index: index, geometry: make([]waterGeometry, len(w.types))}
	c.min = [3]float32{t.source.Center[0] + float32(x0)*128 - 128, t.source.Center[1] + float32(y0)*128 - 128, float32(math.Inf(1))}
	c.max = [3]float32{t.source.Center[0] + float32(x0)*128 + 512 + 128, t.source.Center[1] + float32(y0)*128 + 512 + 128, float32(math.Inf(-1))}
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
	c.center = [3]float32{t.source.Center[0] + float32(x0)*128 + 256, t.source.Center[1] + float32(y0)*128 + 256, float32((float64(c.min[2]) + float64(c.max[2])) * .5)}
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
					color, e := waterVertexColor(typ, samples[ci].Depth, waterObjectRGB(s, t.source.Center[0]+float32(px)*128, t.source.Center[1]+float32(py)*128, patch))
					if e != nil {
						return nil, e
					}
					cell := int(typ.definition.Cells)
					inv := float32(1 / float64(cell))
					u := float32(float32(x%cell) * inv)
					v := float32(float32(y%cell) * inv)
					u = float32(u + float32(corner[0])*inv)
					v = float32(v + float32(corner[1])*inv)
					geo.vertices = append(geo.vertices, rendering.Vertex{Position: matrix.Vec3{t.source.Center[0] + float32(px)*128, samples[ci].StaticZ, t.source.Center[1] + float32(py)*128}, Normal: matrix.Vec3{0, 1, 0}, UV0: matrix.Vec2{u, v}, Color: matrix.Color{float32(color[0]) / 255, float32(color[1]) / 255, float32(color[2]) / 255, float32(color[3]) / 255}})
				}
				// 原BL/BR/TL/TR的012,213经一次XZY反射换绕序，保宿主CW约定。
				for _, i := range [6]uint32{0, 2, 1, 2, 3, 1} {
					geo.indices = append(geo.indices, base+i)
				}
			}
		}
		geo.count = uint32(len(geo.indices))
		var b bytes.Buffer
		for _, v := range geo.vertices {
			for _, n := range []float32{v.Position[0], v.Position[1], v.Position[2], v.UV0[0], v.UV0[1], v.Color[0], v.Color[1], v.Color[2], v.Color[3]} {
				waterFloat(&b, n)
			}
		}
		for _, i := range geo.indices {
			waterWord(&b, i)
		}
		geo.digest = AssetKey(sha256.Sum256(b.Bytes()))
	}
	var b bytes.Buffer
	waterWord(&b, uint32(index))
	for _, a := range [][3]float32{c.min, c.max, c.center} {
		for _, v := range a {
			if !finite(v) {
				return nil, fmt.Errorf("%w：水源chunk范围越界", ErrInvalidInput)
			}
			waterFloat(&b, v)
		}
	}
	for _, g := range c.geometry {
		waterKey(&b, g.digest)
	}
	c.digest = AssetKey(sha256.Sum256(b.Bytes()))
	return c, nil
}
func (r *Renderer) registerWaterChunk(c, old *waterChunk, refs *[]rendering.SceneResourceRef, stats *WaterFrameStats) error {
	for i := range c.geometry {
		g := &c.geometry[i]
		if old != nil && old.geometry[i].digest == g.digest {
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
		g.vertices = nil
		g.indices = nil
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
