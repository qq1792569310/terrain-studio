package render

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type cliffDraw struct {
	geometry               rendering.SceneResourceRef
	first, count, topology uint32
	texture                AssetKey
	object                 cliff.TextureObjectKey
	normal                 bool
	// 所属地表chunk序（与s.chunks同号），帧准备时写入，只用于按chunk选局部灯；占原尾部填充，不改结构大小。
	chunk uint16
}
type cliffGeometry struct {
	ref    rendering.SceneResourceRef
	digest AssetKey
}
type cliffSlotGPU struct {
	entities, normals []cliffDraw
	nodes, layers     uint64
}
type cliffChunkGPU struct {
	index      int
	digest     AssetKey
	slots      []cliffSlotGPU
	receivers  []cliffDraw
	geometries map[AssetKey]cliffGeometry
	active     waterChunk
}
type cliffData struct {
	profile       CliffProfile
	bindings      map[cliff.TextureObjectKey]CliffTextureBinding
	chunks        []*cliffChunkGPU
	instanceBytes uint64
	catalogBytes  uint64
	lastUpdate    CliffUpdateStats
}
type cliffPatch struct {
	chunks        map[int]*cliffChunkGPU
	retire        []rendering.SceneResourceRef
	stats         CliffUpdateStats
	instanceBytes uint64
}

func newCliffs(source *CliffSource, s *sceneData, textures []TextureAsset) (*cliffData, error) {
	c := &cliffData{profile: DefaultCliffProfile(), bindings: make(map[cliff.TextureObjectKey]CliffTextureBinding), chunks: make([]*cliffChunkGPU, s.terrain.columns*s.terrain.rows)}
	if source == nil {
		return c, nil
	}
	c.profile = source.Profile
	c.catalogBytes = source.ColdCatalogBytes
	assets := make(map[AssetKey]TextureAsset, len(textures))
	for _, t := range textures {
		assets[t.Key] = t
	}
	for _, b := range source.Textures {
		asset, ok := assets[b.Texture]
		if b.ObjectKey == (cliff.TextureObjectKey{}) || b.Texture == (AssetKey{}) || !ok || asset.Sampling != SamplingNativeCliff || asset.ModelSampler || asset.NativeSamplerFlags != b.NativeSamplerFlags {
			return nil, fmt.Errorf("%w：崖坡逻辑对象/真实纹理/完整采样flags", ErrInvalidInput)
		}
		if old, ok := c.bindings[b.ObjectKey]; ok {
			if old != b {
				return nil, fmt.Errorf("%w：同崖坡对象key异正文", ErrConflict)
			}
			continue
		}
		if b.NativeSamplerFlags == 0xffff0001 {
			if err := validateCliffStock(asset, [4]byte{255, 0, 0, 255}); err != nil {
				return nil, err
			}
		}
		if b.NativeSamplerFlags == 0xff8080c1 {
			if err := validateCliffStock(asset, [4]byte{128, 128, 255, 255}); err != nil {
				return nil, err
			}
		}
		c.bindings[b.ObjectKey] = b
	}
	if source.GroundFallback != nil {
		asset, ok := assets[source.GroundFallback.Texture]
		if !ok || asset.Sampling != SamplingNativeGroundSingleLevel || source.GroundFallback.NativeSamplerFlags != 0xff000001 {
			return nil, fmt.Errorf("%w：ground stock0来源/采样域", ErrInvalidInput)
		}
		if err := validateCliffStock(asset, [4]byte{0, 0, 0, 255}); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func validateCliffStock(asset TextureAsset, color [4]byte) error {
	if len(asset.Levels) != 1 || asset.Levels[0].Width != 8 || asset.Levels[0].Height != 8 || len(asset.Levels[0].Pixels) != 256 {
		return fmt.Errorf("%w：原stock图必须真实8×8单级", ErrInvalidInput)
	}
	p := asset.Levels[0].Pixels
	for i := 0; i < len(p); i += 4 {
		if !bytes.Equal(p[i:i+4], color[:]) {
			return fmt.Errorf("%w：原stock常量像素", ErrInvalidInput)
		}
	}
	return nil
}

func (c *cliffData) texture(key cliff.TextureObjectKey) (AssetKey, error) {
	b, ok := c.bindings[key]
	if !ok {
		return AssetKey{}, fmt.Errorf("%w：实际崖坡消费者缺逻辑纹理对象 %x", ErrInvalidInput, key)
	}
	return b.Texture, nil
}

func cliffVertex(p, n cliff.Vec3, uv cliff.Vec2) (rendering.Vertex, error) {
	for _, v := range []float32{p[0], p[1], p[2], n[0], n[1], n[2], uv[0], uv[1]} {
		if !finite(v) {
			return rendering.Vertex{}, fmt.Errorf("%w：崖坡最终顶点非有限", ErrInvalidInput)
		}
	}
	return rendering.Vertex{Position: matrix.Vec3{p[0], p[2], p[1]}, Normal: matrix.Vec3{n[0], n[2], n[1]}, UV0: matrix.Vec2(uv), Color: matrix.Color{1, 1, 1, 1}}, nil
}

// 每层/receiver独立interleaved；不转换源primitive或strip，不在这里重做数学。
func (r *Renderer) makeCliffGeometry(c *cliffChunkGPU, old *cliffChunkGPU, source []uint32, object cliff.TextureObjectKey, positions, normals []cliff.Vec3, uv []cliff.Vec2, primitives []cliff.PrimitiveGeometry, refs *[]rendering.SceneResourceRef, stats *CliffUpdateStats) ([]cliffDraw, error) {
	if len(positions) != len(normals) || len(positions) != len(uv) {
		return nil, fmt.Errorf("%w：崖坡position/normal/UV不同长", ErrInvalidInput)
	}
	vertices := make([]rendering.Vertex, len(positions))
	var b bytes.Buffer
	b.WriteString("v3/cliff-geometry/v1\x00")
	b.Write(object[:])
	for _, v := range source {
		waterWord(&b, v)
	}
	for i, p := range positions {
		v, err := cliffVertex(p, normals[i], uv[i])
		if err != nil {
			return nil, err
		}
		vertices[i] = v
		for _, f := range []float32{p[0], p[1], p[2], normals[i][0], normals[i][1], normals[i][2], uv[i][0], uv[i][1]} {
			waterFloat(&b, f)
		}
	}
	var indices []uint32
	draws := make([]cliffDraw, 0, len(primitives))
	for _, p := range primitives {
		if p.NativeTopology != 0 && p.NativeTopology != 1 && p.NativeTopology != 3 && p.NativeTopology != 4 {
			return nil, fmt.Errorf("%w：崖坡native topology %d", ErrUnsupported, p.NativeTopology)
		}
		waterWord(&b, p.SourcePrimitive)
		waterWord(&b, p.SourceType)
		waterWord(&b, p.NativeTopology)
		waterWord(&b, uint32(len(p.Indices)))
		d := cliffDraw{first: uint32(len(indices)), count: uint32(len(p.Indices)), topology: p.NativeTopology, object: object}
		for _, at := range p.Indices {
			if int(at) >= len(vertices) {
				return nil, fmt.Errorf("%w：崖坡原primitive索引越界", ErrInvalidInput)
			}
			indices = append(indices, uint32(at))
			waterWord(&b, uint32(at))
		}
		if d.count != 0 {
			draws = append(draws, d)
		}
	}
	if len(indices) == 0 {
		return draws, nil
	}
	digest := AssetKey(sha256.Sum256(b.Bytes()))
	geometry, found := c.geometries[digest]
	if !found && old != nil {
		geometry, found = old.geometries[digest]
	}
	if found {
		stats.GeometryReused++
	} else {
		ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/%d/cliff/%d/%d", r.sceneID, c.index, r.nextGeometry), vertices, indices)
		if err != nil {
			return nil, err
		}
		r.nextGeometry++
		geometry = cliffGeometry{ref: ref, digest: digest}
		*refs = append(*refs, ref)
		stats.GeometryCreated++
	}
	c.geometries[digest] = geometry
	for i := range draws {
		draws[i].geometry = geometry.ref
	}
	return draws, nil
}

func (r *Renderer) buildCliffChunk(data *cliffData, geometry cliff.ChunkGeometry, old *cliffChunkGPU, refs *[]rendering.SceneResourceRef, stats *CliffUpdateStats, shade bool) (*cliffChunkGPU, error) {
	c := &cliffChunkGPU{index: int(geometry.Chunk), digest: AssetKey(geometry.Key), geometries: make(map[AssetKey]cliffGeometry)}
	base := geometry.NativeBase
	c.active = waterChunk{index: c.index, min: [3]float32{base[0] - 128, base[1] - 128, geometry.GroundZMin}, max: [3]float32{base[0] + 640, base[1] + 640, geometry.GroundZMax}, center: [3]float32{base[0] + 256, base[1] + 256, float32((float64(geometry.GroundZMin) + float64(geometry.GroundZMax)) * .5)}}
	for _, v := range []float32{geometry.GroundZMin, geometry.GroundZMax, base[0], base[1]} {
		if !finite(v) {
			return nil, fmt.Errorf("%w：崖坡连续active范围", ErrInvalidInput)
		}
	}
	if old != nil && old.digest == c.digest {
		c.slots, c.receivers, c.geometries = old.slots, old.receivers, old.geometries
		stats.GeometryReused += uint64(len(old.geometries))
		return c, nil
	}
	for _, slot := range geometry.Slots {
		sg := cliffSlotGPU{}
		for _, node := range slot.Nodes {
			sg.nodes++
			for _, m := range node.Materials {
				texture, err := data.texture(m.TextureObject)
				if err != nil {
					return nil, err
				}
				source := []uint32{slot.SlotID, node.NodeID, uint32(node.SourceModel), node.SourceGEOS, m.SourceMaterial, m.SourceLayer, m.TextureID, m.CoordID, 0}
				draws, err := r.makeCliffGeometry(c, old, source, m.TextureObject, node.Position, node.Normal, m.UV, m.Primitives, refs, stats)
				if err != nil {
					return nil, err
				}
				for i := range draws {
					draws[i].texture = texture
				}
				sg.entities = append(sg.entities, draws...)
				sg.layers++
			}
			if shade {
				source := []uint32{slot.SlotID, node.NodeID, uint32(node.SourceModel), node.SourceGEOS, 0, 0, 0, 0, 1}
				draws, err := r.makeCliffGeometry(c, old, source, cliff.TextureObjectKey{}, node.Position, node.Normal, node.ShadeUV, node.Primitives, refs, stats)
				if err != nil {
					return nil, err
				}
				c.receivers = append(c.receivers, draws...)
			}
			if normal := node.NormalLines; normal != nil {
				texture, err := data.texture(normal.TextureObject)
				if err != nil {
					return nil, err
				}
				normals := make([]cliff.Vec3, len(normal.Position))
				uv := make([]cliff.Vec2, len(normal.Position))
				for i := range normals {
					normals[i] = normal.Normal
					uv[i] = normal.UV
				}
				source := []uint32{slot.SlotID, node.NodeID, uint32(node.SourceModel), node.SourceGEOS, 0, 0, 0, 0, 2}
				draws, err := r.makeCliffGeometry(c, old, source, normal.TextureObject, normal.Position, normals, uv, []cliff.PrimitiveGeometry{{NativeTopology: normal.NativeTopology, Indices: normal.Indices}}, refs, stats)
				if err != nil {
					return nil, err
				}
				for i := range draws {
					draws[i].texture = texture
					draws[i].normal = true
				}
				sg.normals = append(sg.normals, draws...)
			}
		}
		c.slots = append(c.slots, sg)
	}
	return c, nil
}

func (r *Renderer) prepareCliffChunks(data *cliffData, state *cliff.State, ids []cliff.ChunkID, cost cliff.Cost, refs *[]rendering.SceneResourceRef, shade bool) (*cliffPatch, error) {
	bytes, err := cliffInstanceBytes(cost)
	if err != nil {
		return nil, err
	}
	chunks, err := state.ExportChunks(ids)
	if err != nil {
		return nil, err
	}
	p := &cliffPatch{chunks: make(map[int]*cliffChunkGPU, len(chunks)), instanceBytes: bytes}
	for _, geometry := range chunks {
		i := int(geometry.Chunk)
		if i < 0 || i >= len(data.chunks) {
			return nil, fmt.Errorf("%w：cliff导出chunk范围", ErrInvalidInput)
		}
		old := data.chunks[i]
		c, e := r.buildCliffChunk(data, geometry, old, refs, &p.stats, shade)
		if e != nil {
			return nil, e
		}
		if old != nil {
			for key, g := range old.geometries {
				if _, ok := c.geometries[key]; !ok {
					p.retire = append(p.retire, g.ref)
					p.stats.GeometryRetired++
				}
			}
		}
		p.chunks[i] = c
	}
	p.stats.TouchedChunks = uint64(len(chunks))
	return p, nil
}

func (p *cliffPatch) commit(data *cliffData) {
	for i, c := range p.chunks {
		data.chunks[i] = c
	}
	data.instanceBytes = p.instanceBytes
	data.lastUpdate = p.stats
}

func (c *cliffData) geometryCount() uint64 {
	var n uint64
	for _, chunk := range c.chunks {
		if chunk != nil {
			n += uint64(len(chunk.geometries))
		}
	}
	return n
}

// 浮点字节只在已有最终表达式的上传边界规范编码，不重新推导A的geometry key。
func cliffBits(v float32) uint32 { return math.Float32bits(v) }
