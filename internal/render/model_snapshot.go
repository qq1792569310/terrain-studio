package render

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

const modelSnapshotByteLimit uint64 = 64 << 20
const modelSnapshotEntryLimit = 65536

type snapshotTextureIdentity struct {
	binding ModelTextureBinding
	token   uint32
}

// key和正文一起拥有；只读source目录不是sampler scratch，也不含逐帧GPU绑定。
type modelSnapshot struct {
	proof             mdx.ClassicSampleKey
	source            *modelSourceGPU
	definition        mdx.ClassicDefinitionKey
	abi               uint32
	object            objectGPU
	lut               [3]byte
	modelToken        uint32
	sourceGeos        []uint32
	sourceDescriptors []uint32
	textures          []snapshotTextureIdentity
	groups            []mdx.ClassicMatrix48
	geos              []*sampledGeoset
	digest            AssetKey
	paletteBytes      uint64
	normalFallbacks   uint64
	bytes             uint64
	cacheable         bool
}

type modelSnapshotUpdate struct {
	id   ObjectID
	body *modelSnapshot
}

type modelSnapshotCache struct {
	entries    map[ObjectID]*modelSnapshot
	bytes      uint64
	maxBytes   uint64
	maxEntries int
}

func newModelSnapshotCache(bytes uint64, entries int) *modelSnapshotCache {
	return &modelSnapshotCache{entries: make(map[ObjectID]*modelSnapshot), maxBytes: bytes, maxEntries: entries}
}

func sameSnapshotObject(a, b Object) bool {
	if a.ID != b.ID || a.Asset != b.Asset || a.ModelSourceKey != b.ModelSourceKey || a.DoodadVisibility != b.DoodadVisibility || a.ShadowOnly != b.ShadowOnly || a.ShadowMask != b.ShadowMask || a.Appearance.DefinitionRGB != b.Appearance.DefinitionRGB || a.Appearance.Opacity != b.Appearance.Opacity {
		return false
	}
	for i, v := range a.World {
		if math.Float32bits(v) != math.Float32bits(b.World[i]) {
			return false
		}
	}
	for i, v := range a.Appearance.EffectiveScale {
		if math.Float32bits(v) != math.Float32bits(b.Appearance.EffectiveScale[i]) {
			return false
		}
	}
	return true
}

func sameSnapshotTokens(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}

func (c *modelSnapshotCache) lookup(o *objectGPU, source *modelSourceGPU, tokens modelTokens, lut [3]byte, proof mdx.ClassicSampleKey) *modelSnapshot {
	if c == nil {
		return nil
	}
	b := c.entries[o.object.ID]
	if b == nil || !b.cacheable || b.source != source || b.definition != source.asset.Definition.Info().Key || b.abi != source.asset.Definition.Info().CompilerABI || !sameSnapshotObject(b.object.object, o.object) || b.object.token != o.token || b.lut != lut || !sameSnapshotTokens(b.object.geoTokens, o.geoTokens) || !sameSnapshotTokens(b.object.descTokens, o.descTokens) {
		return nil
	}
	model, ok := tokens.models[source.asset.SourceKey]
	if !ok || model != b.modelToken || !sameSnapshotTokens(b.sourceGeos, tokens.geos[source.asset.SourceKey]) || !sameSnapshotTokens(b.sourceDescriptors, tokens.descriptors[source.asset.SourceKey]) || len(b.textures) != len(source.asset.Textures) {
		return nil
	}
	for i, t := range b.textures {
		binding := source.asset.Textures[i]
		token, exists := tokens.textures[binding.SourceKey]
		if !exists || binding != t.binding || token != t.token {
			return nil
		}
	}
	if !b.proof.Equivalent(proof) {
		return nil
	}
	return b
}

func (c *modelSnapshotCache) remove(id ObjectID) {
	if c != nil {
		if old := c.entries[id]; old != nil {
			c.bytes -= old.bytes
			delete(c.entries, id)
		}
	}
}

func (c *modelSnapshotCache) discard(events []plannedObjectEvent) {
	for _, event := range events {
		if event.before != nil {
			c.remove(event.before.object.ID)
		}
		if event.after != nil {
			c.remove(event.after.object.ID)
		}
	}
}

// 调用点已经完成整frame；以下仅无错目录发布，预算不足也不拒绝实际绘制。
func (c *modelSnapshotCache) commit(updates []modelSnapshotUpdate, stats *ModelFrameStats) {
	for _, update := range updates {
		c.remove(update.id)
		b := update.body
		if b == nil || !b.cacheable {
			continue
		}
		if c == nil || c.maxEntries <= 0 || len(c.entries) >= c.maxEntries || b.bytes > c.maxBytes || c.bytes > c.maxBytes-b.bytes {
			stats.SnapshotBudgetBypasses++
			continue
		}
		c.entries[update.id] = b
		c.bytes += b.bytes
	}
	if c != nil {
		stats.SnapshotCacheEntries, stats.SnapshotCacheBytes = uint64(len(c.entries)), c.bytes
	}
}

func prepareModelSnapshot(o *objectGPU, source *modelSourceGPU, tokens modelTokens, lut [3]byte, proof mdx.ClassicSampleKey, sample mdx.ClassicSample) (*modelSnapshot, error) {
	info := source.asset.Definition.Info()
	b := &modelSnapshot{proof: proof, source: source, definition: info.Key, abi: info.CompilerABI, object: *o, lut: lut}
	b.object.sampler = nil
	b.object.geoTokens = append([]uint32(nil), o.geoTokens...)
	b.object.descTokens = append([]uint32(nil), o.descTokens...)
	b.sourceGeos = append([]uint32(nil), tokens.geos[source.asset.SourceKey]...)
	b.sourceDescriptors = append([]uint32(nil), tokens.descriptors[source.asset.SourceKey]...)
	var known bool
	b.modelToken, known = tokens.models[source.asset.SourceKey]
	b.cacheable = known && proof.Equivalent(proof)
	for _, binding := range source.asset.Textures {
		token, exists := tokens.textures[binding.SourceKey]
		b.cacheable = b.cacheable && exists
		b.textures = append(b.textures, snapshotTextureIdentity{binding, token})
	}
	// 此次完整Sample的所有可变正文都复制；cap计入预算，不把旧借用延长到下一attempt。
	b.groups = append([]mdx.ClassicMatrix48(nil), sample.Groups...)
	b.paletteBytes = uint64(len(b.groups)) * 48
	for _, matrix := range b.groups {
		for _, v := range matrix {
			if !finite(v) && info.NodeDomain != mdx.ClassicNodeGameArithmetic {
				return nil, fmt.Errorf("%w：采样矩阵非有限", ErrInvalidInput)
			}
		}
	}
	var textureState nativeTextureState
	for i, state := range sample.Geosets {
		geo := source.gpu.data.Geosets[i]
		if state.GeosetID != geo.ID || state.GroupCount == 0 || uint64(state.FirstGroup)+uint64(state.GroupCount) > uint64(len(b.groups)) {
			return nil, fmt.Errorf("%w：GEOS矩阵范围/身份", ErrInvalidInput)
		}
		box, err := classicBoundsForNodeDomain(geo, state, b.groups, info.NodeDomain)
		if err != nil {
			return nil, err
		}
		var material *mdx.ClassicMaterial
		for j := range source.gpu.data.Materials {
			if source.gpu.data.Materials[j].ID == geo.MaterialID {
				material = &source.gpu.data.Materials[j]
				break
			}
		}
		if material == nil {
			return nil, fmt.Errorf("%w：原材质ID未找到", ErrInvalidInput)
		}
		end := state.FirstGroup + state.GroupCount
		g := &sampledGeoset{object: &b.object, source: source, index: i, state: state, material: *material, groups: b.groups[state.FirstGroup:end:end], normalize: normalizedHint(o.object.Appearance.EffectiveScale), box: box, sourceGeo: tokens.geos[source.asset.SourceKey][i]}
		internalIEEE := info.NodeDomain == mdx.ClassicNodeGameArithmetic && state.SkinMode != mdx.ClassicNoAnimationTree
		if state.SkinMode != mdx.ClassicVertexGroups {
			nonfinite := false
			for _, v := range g.groups[0] {
				nonfinite = nonfinite || !finite(v)
			}
			if internalIEEE && nonfinite {
				g.normal = singleNormalMatrixIEEE(g.groups[0])
			} else {
				var fallback bool
				g.normal, fallback = singleNormalMatrix(g.groups[0])
				if fallback {
					b.normalFallbacks++
				}
			}
		}
		gpuGeo := source.gpu.geosets[i]
		matrices := g.groups
		if state.SkinMode != mdx.ClassicVertexGroups {
			matrices = []mdx.ClassicMatrix48{g.normal}
		}
		for _, matrix := range matrices {
			for axis := 0; axis < 3; axis++ {
				bound := float64(0)
				for c := 0; c < 3; c++ {
					bound += math.Abs(float64(matrix[c*3+axis])) * gpuGeo.normalMax[c]
				}
				if bound > math.MaxFloat32/4 && !internalIEEE {
					return nil, fmt.Errorf("%w：GEOS%d normal乘加超出有限f32域", ErrInvalidInput, geo.ID)
				}
			}
		}
		for _, layer := range material.Layers {
			if uint64(layer.ID) >= uint64(len(sample.Layers)) {
				return nil, fmt.Errorf("%w：层采样范围", ErrInvalidInput)
			}
			ls := sample.Layers[layer.ID]
			if ls.LayerID != layer.ID {
				return nil, fmt.Errorf("%w：层身份", ErrInvalidInput)
			}
			if !defaultClassicUV(source.asset, layer) && uint64(layer.CoordID) >= uint64(len(geo.UVSets)) {
				return nil, fmt.Errorf("%w：UV套%d越界", ErrUnsupported, layer.CoordID)
			}
			draw, err := nativeLayerDraw(source, layer, ls, state.PackedBGRA, o.object, lut, tokens, &textureState, sample)
			if err != nil {
				return nil, err
			}
			for stage, matrix := range draw.matrix {
				var uv [2]float64
				if draw.coord[stage] != math.MaxUint32 {
					uv = gpuGeo.uvMax[draw.coord[stage]]
				}
				for axis := 0; axis < 3; axis++ {
					bound := math.Abs(float64(matrix[axis]))*uv[0] + math.Abs(float64(matrix[3+axis]))*uv[1] + math.Abs(float64(matrix[9+axis]))
					// Game私有TXAN保留有限源派生的IEEE结果；原始UV和外部输入资格仍由原门检查。
					if bound > math.MaxFloat32/4 && !gameClassicMaterial(source.asset) {
						return nil, fmt.Errorf("%w：GEOS%d TXAN乘加超出有限f32域", ErrInvalidInput, geo.ID)
					}
				}
			}
			g.layers = append(g.layers, sampledLayer{draw: draw, visibility: ls.Visibility})
		}
		for _, layer := range g.layers {
			if layer.visibility != 0 {
				if layer.draw.descriptor[5] >= 2 && !geo.HasSortCenter {
					return nil, fmt.Errorf("%w：透明GEOS%d缺少有限作者排序中心", ErrInvalidInput, geo.ID)
				}
				break
			}
		}
		b.geos = append(b.geos, g)
	}
	b.bytes = b.ownedBytes()
	b.digest = b.contentDigest()
	return b, nil
}

// Sizeof只作固定布局逻辑计账；不解引用unsafe指针，不冒allocator/map桶或显存实际测量。
func (b *modelSnapshot) ownedBytes() uint64 {
	n := uint64(unsafe.Sizeof(*b)) + uint64(unsafe.Sizeof(ObjectID{})) + uint64(unsafe.Sizeof(b))
	n += uint64(cap(b.groups)) * uint64(unsafe.Sizeof(mdx.ClassicMatrix48{}))
	n += uint64(cap(b.geos)) * uint64(unsafe.Sizeof((*sampledGeoset)(nil)))
	n += uint64(cap(b.object.geoTokens)+cap(b.object.descTokens)+cap(b.sourceGeos)+cap(b.sourceDescriptors)) * 4
	n += uint64(cap(b.textures)) * uint64(unsafe.Sizeof(snapshotTextureIdentity{}))
	for _, g := range b.geos {
		n += uint64(unsafe.Sizeof(*g)) + uint64(cap(g.layers))*uint64(unsafe.Sizeof(sampledLayer{}))
	}
	return n
}

type snapshotDigestWriter struct {
	hash hash.Hash
	// 数值写入同步复用自有正文，不再为每个矩阵或tokens调用分配临时块。
	word [48]byte
}

func newSnapshotDigest(domain string) *snapshotDigestWriter {
	w := &snapshotDigestWriter{hash: sha256.New()}
	w.hash.Write([]byte(domain))
	return w
}
func (w *snapshotDigestWriter) u64(v uint64) {
	binary.LittleEndian.PutUint64(w.word[:8], v)
	w.hash.Write(w.word[:8])
}
func (w *snapshotDigestWriter) u32(v uint32) {
	binary.LittleEndian.PutUint32(w.word[:4], v)
	w.hash.Write(w.word[:4])
}
func (w *snapshotDigestWriter) f32(v float32) { w.u32(math.Float32bits(v)) }
func (w *snapshotDigestWriter) flag(v bool) {
	if v {
		w.u32(1)
	} else {
		w.u32(0)
	}
}
func (w *snapshotDigestWriter) bytes(v []byte) {
	w.u64(uint64(len(v)))
	w.hash.Write(v)
}
func (w *snapshotDigestWriter) tokens(v []uint32) {
	w.u64(uint64(len(v)))
	for len(v) != 0 {
		n := min(len(v), len(w.word)/4)
		for i, value := range v[:n] {
			binary.LittleEndian.PutUint32(w.word[i*4:], value)
		}
		w.hash.Write(w.word[:n*4])
		v = v[n:]
	}
}
func (w *snapshotDigestWriter) matrix(v mdx.ClassicMatrix48) {
	for i, n := range v {
		binary.LittleEndian.PutUint32(w.word[i*4:], math.Float32bits(n))
	}
	w.hash.Write(w.word[:])
}
func (w *snapshotDigestWriter) finish() (out AssetKey) {
	w.hash.Sum(out[:0])
	return
}

func (b *modelSnapshot) contentDigest() AssetKey {
	w := newSnapshotDigest("v3/instance-body/v2\x00")
	gameNode := b.source.asset.Definition.Info().NodeDomain == mdx.ClassicNodeGameArithmetic
	if gameNode {
		w.bytes([]byte("game-node-arithmetic/1"))
		w.u32(uint32(b.source.asset.NodeDomain))
	}
	w.hash.Write(b.definition[:])
	w.u32(b.abi)
	o := b.object.object
	w.hash.Write(o.Asset[:])
	w.hash.Write(o.ModelSourceKey[:])
	w.u32(o.ID.Slot)
	w.u32(o.ID.Generation)
	w.flag(o.ShadowOnly)
	w.hash.Write(o.ShadowMask[:])
	for _, n := range o.World {
		w.f32(n)
	}
	w.hash.Write(o.Appearance.DefinitionRGB[:])
	w.u32(uint32(o.Appearance.Opacity))
	for _, n := range o.Appearance.EffectiveScale {
		w.f32(n)
	}
	w.hash.Write(b.lut[:])
	w.u32(b.object.token)
	w.u32(b.modelToken)
	w.tokens(b.object.geoTokens)
	w.tokens(b.object.descTokens)
	w.tokens(b.sourceGeos)
	w.tokens(b.sourceDescriptors)
	w.u64(uint64(len(b.textures)))
	for _, t := range b.textures {
		w.u32(t.binding.TextureID)
		w.hash.Write(t.binding.Texture[:])
		w.u32(t.binding.NativeSamplerFlags)
		w.hash.Write(t.binding.SourceKey[:])
		w.u32(t.token)
	}
	w.u64(uint64(len(b.groups)))
	for _, m := range b.groups {
		w.matrix(m)
	}
	w.u64(uint64(len(b.geos)))
	for _, g := range b.geos {
		w.u32(uint32(g.index))
		w.u32(g.state.GeosetID)
		w.u32(uint32(g.state.SkinMode))
		w.u32(g.state.FirstGroup)
		w.u32(g.state.GroupCount)
		w.u32(g.state.PackedBGRA)
		w.f32(g.state.RawAlpha)
		w.flag(g.state.Visible)
		w.u32(g.material.ID)
		w.u32(uint32(g.material.PriorityPlane))
		w.u32(g.material.RenderMode)
		w.matrix(g.normal)
		w.flag(g.normalize)
		w.u32(g.sourceGeo)
		w.flag(g.box.valid)
		if gameNode {
			w.flag(g.box.conservative)
		}
		for _, n := range g.box.min {
			w.f32(n)
		}
		for _, n := range g.box.max {
			w.f32(n)
		}
		w.u64(uint64(len(g.layers)))
		for _, layer := range g.layers {
			d := layer.draw
			w.u32(uint32(layer.visibility))
			for _, n := range []uint32{d.source.ID, d.source.MaterialID, d.source.SourceLayer, d.source.FilterMode, d.source.Shading, d.source.CoordID, uint32(d.source.TextureID), uint32(d.source.TextureAnimationID)} {
				w.u32(n)
			}
			w.f32(d.source.StaticAlpha)
			for _, n := range d.descriptor {
				w.u32(n)
			}
			w.u32(d.packed)
			for _, key := range d.texture {
				w.hash.Write(key[:])
			}
			for _, n := range d.coord {
				w.u32(n)
			}
			for _, m := range d.matrix {
				w.matrix(m)
			}
		}
	}
	return w.finish()
}

type modelFrameDigest struct {
	*snapshotDigestWriter
	count uint64
}

func newModelFrameDigest(r *Renderer, f *classicFrame) *modelFrameDigest {
	w := &modelFrameDigest{snapshotDigestWriter: newSnapshotDigest("v3/model-frame/v2\x00")}
	w.bytes([]byte(r.scene.docID))
	for _, n := range []uint64{r.sceneID, f.author, f.camera, f.environment, f.viewEpoch, f.simulation, f.sample, uint64(f.timeline), uint64(f.global)} {
		w.u64(n)
	}
	w.bytes(f.uniform)
	return w
}

func (w *modelFrameDigest) instance(id ObjectID, time mdx.ClassicTime, body AssetKey) {
	w.u32(id.Slot)
	w.u32(id.Generation)
	w.u32(uint32(time.Sequence))
	w.u32(uint32(time.FrameMS))
	w.u32(time.GlobalElapsedMS)
	w.hash.Write(body[:])
	w.count++
}
func (w *modelFrameDigest) doodadVisibility(id ObjectID, visible bool) {
	w.bytes([]byte("doodad-declared-visibility/1\x00"))
	w.u32(id.Slot)
	w.u32(id.Generation)
	w.flag(visible)
}
func (w *modelFrameDigest) finish() AssetKey {
	w.u64(w.count)
	return w.snapshotDigestWriter.finish()
}
