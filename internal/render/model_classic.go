package render

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type modelSourceID struct {
	asset  AssetKey
	source LogicalSourceKey
}
type classicPrimitiveGPU struct {
	first, count uint32
	topology     mdx.PrimitiveTopology
}
type classicGeometryGPU struct {
	geometry, uv rendering.SceneResourceRef
	uvBytes      uint64
	vertexCount  uint32
	draws        []classicPrimitiveGPU
	normalMax    [3]float64
	uvMax        [][2]float64
}
type modelSourceGPU struct {
	asset    ModelAsset
	gpu      *modelGPU
	textures map[uint32]ModelTextureBinding
}

func validateModelSamplers(assets []ModelAsset, textures []TextureAsset) error {
	actual := make(map[AssetKey]TextureAsset, len(textures))
	models := make(map[LogicalSourceKey]AssetKey)
	type textureSource struct {
		key   AssetKey
		flags uint32
	}
	sources := make(map[LogicalSourceKey]textureSource)
	for _, t := range textures {
		actual[t.Key] = t
	}
	for _, a := range assets {
		if key, ok := models[a.SourceKey]; ok && key != a.Key {
			return fmt.Errorf("%w：同一模型逻辑来源对应不同内容", ErrConflict)
		}
		models[a.SourceKey] = a.Key
		for _, binding := range a.Textures {
			t, ok := actual[binding.Texture]
			if !ok || !t.ModelSampler || t.NativeSamplerFlags != binding.NativeSamplerFlags || t.Sampling != SamplingExistingModel {
				return fmt.Errorf("%w：模型TextureID%d绑定的实际Gx采样身份不同", ErrConflict, binding.TextureID)
			}
			source := textureSource{binding.Texture, binding.NativeSamplerFlags}
			if old, ok := sources[binding.SourceKey]; ok && old != source {
				return fmt.Errorf("%w：同一贴图逻辑来源对应不同内容或采样", ErrConflict)
			}
			sources[binding.SourceKey] = source
		}
	}
	return nil
}

// token仅依owner登记序分配；GPU内容去重不改变来源等价类。
type modelTokens struct {
	next              uint32
	models, textures  map[LogicalSourceKey]uint32
	geos, descriptors map[LogicalSourceKey][]uint32
}

func newModelTokens() modelTokens {
	return modelTokens{models: make(map[LogicalSourceKey]uint32), textures: make(map[LogicalSourceKey]uint32), geos: make(map[LogicalSourceKey][]uint32), descriptors: make(map[LogicalSourceKey][]uint32)}
}
func (t *modelTokens) alloc() (uint32, error) {
	if t.next == math.MaxUint32 {
		return 0, fmt.Errorf("%w：模型逻辑token耗尽", ErrInvalidInput)
	}
	t.next++
	return t.next, nil
}
func (t modelTokens) clone() modelTokens {
	out := newModelTokens()
	out.next = t.next
	for k, v := range t.models {
		out.models[k] = v
	}
	for k, v := range t.textures {
		out.textures[k] = v
	}
	for k, v := range t.geos {
		out.geos[k] = v
	}
	for k, v := range t.descriptors {
		out.descriptors[k] = v
	}
	return out
}
func (t *modelTokens) source(s *modelSourceGPU) error {
	if _, ok := t.models[s.asset.SourceKey]; ok {
		return nil
	}
	n, e := t.alloc()
	if e != nil {
		return e
	}
	t.models[s.asset.SourceKey] = n
	// 原TEXS序，不按GPU内容Key或并发解析完成序。
	for _, req := range s.asset.Definition.TextureRequirements() {
		b, ok := s.textures[req.TextureID]
		if !ok {
			return fmt.Errorf("%w：原TextureID %d缺少绑定", ErrInvalidInput, req.TextureID)
		}
		if _, ok = t.textures[b.SourceKey]; !ok {
			n, e = t.alloc()
			if e != nil {
				return e
			}
			t.textures[b.SourceKey] = n
		}
	}
	geos := make([]uint32, len(s.gpu.data.Geosets))
	for i := range geos {
		geos[i], e = t.alloc()
		if e != nil {
			return e
		}
	}
	t.geos[s.asset.SourceKey] = geos
	descriptors := make([]uint32, s.asset.Definition.Info().LayerCount)
	for i := range descriptors {
		descriptors[i], e = t.alloc()
		if e != nil {
			return e
		}
	}
	t.descriptors[s.asset.SourceKey] = descriptors
	return nil
}
func sourceID(o Object) modelSourceID { return modelSourceID{o.Asset, o.ModelSourceKey} }

func ownClassicSource(a ModelAsset, gpu *modelGPU, textures map[AssetKey]rendering.SceneResourceRef) (*modelSourceGPU, error) {
	if _, err := validateModel(a, textures); err != nil {
		return nil, err
	}
	out := &modelSourceGPU{asset: a, gpu: gpu, textures: make(map[uint32]ModelTextureBinding)}
	out.asset.Textures = append([]ModelTextureBinding(nil), a.Textures...)
	out.asset.Unsupported = append([]UnsupportedFeature(nil), a.Unsupported...)
	for _, b := range a.Textures {
		if _, ok := out.textures[b.TextureID]; ok {
			return nil, fmt.Errorf("%w：重复原TextureID", ErrInvalidInput)
		}
		out.textures[b.TextureID] = b
	}
	for _, req := range a.Definition.TextureRequirements() {
		if _, ok := out.textures[req.TextureID]; !ok {
			return nil, fmt.Errorf("%w：原TextureID %d缺失", ErrInvalidInput, req.TextureID)
		}
	}
	return out, nil
}

func (r *Renderer) registerClassicModels(s *sceneData, assets []ModelAsset, refs *[]rendering.SceneResourceRef) error {
	s.modelSources = make(map[modelSourceID]*modelSourceGPU, len(assets))
	s.modelTokens = newModelTokens()
	for _, a := range assets {
		id := modelSourceID{a.Key, a.SourceKey}
		if _, ok := s.modelSources[id]; ok {
			return fmt.Errorf("%w：重复模型来源", ErrInvalidInput)
		}
		gpu := s.models[a.Key]
		if gpu != nil && (a.Definition == nil || gpu.definition.Info().Key != a.Definition.Info().Key) {
			return fmt.Errorf("%w：相同模型内容Key对应不同定义", ErrConflict)
		}
		if gpu == nil {
			var err error
			gpu, err = r.registerClassicGeometry(a, s.textures, refs)
			if err != nil {
				return err
			}
			s.models[a.Key] = gpu
		}
		source, err := ownClassicSource(a, gpu, s.textures)
		if err != nil {
			return err
		}
		s.modelSources[id] = source
	}
	return nil
}

func (r *Renderer) registerClassicGeometry(a ModelAsset, textures map[AssetKey]rendering.SceneResourceRef, refs *[]rendering.SceneResourceRef) (*modelGPU, error) {
	b, err := validateModel(a, textures)
	if err != nil {
		return nil, err
	}
	g := a.Definition.ExportGeometry()
	for _, material := range g.Materials {
		if material.RenderMode != 0 {
			return nil, fmt.Errorf("%w：模型RenderMode %#x未闭合", ErrUnsupported, material.RenderMode)
		}
		for _, layer := range material.Layers {
			if layer.Shading&2 != 0 {
				return nil, fmt.Errorf("%w：模型sphere层%d", ErrUnsupported, layer.ID)
			}
		}
	}
	out := &modelGPU{definition: a.Definition, data: g, box: b}
	for _, geo := range g.Geosets {
		if len(geo.Vertices) == 0 || len(geo.Vertices)%3 != 0 || len(geo.Normals) != len(geo.Vertices) {
			return nil, fmt.Errorf("%w：GEOS %d顶点/normal正文", ErrInvalidInput, geo.ID)
		}
		count := len(geo.Vertices) / 3
		var normalMax [3]float64
		for i, n := range geo.Normals {
			normalMax[i%3] = max(normalMax[i%3], math.Abs(float64(n)))
		}
		verts := make([]rendering.Vertex, count)
		for i := range verts {
			verts[i].Position = matrix.Vec3{geo.Vertices[3*i], geo.Vertices[3*i+1], geo.Vertices[3*i+2]}
			verts[i].Normal = matrix.Vec3{geo.Normals[3*i], geo.Normals[3*i+1], geo.Normals[3*i+2]}
			if len(geo.GNDX) != 0 {
				if len(geo.GNDX) != count {
					return nil, fmt.Errorf("%w：GNDX正文", ErrInvalidInput)
				}
				verts[i].JointIds[0] = int32(geo.GNDX[i])
			}
		}
		var uv []byte
		uvMax := make([][2]float64, len(geo.UVSets))
		for setIndex, set := range geo.UVSets {
			if len(set) != 2*count {
				return nil, fmt.Errorf("%w：原UV套正文", ErrInvalidInput)
			}
			for j, v := range set {
				if !finite(v) {
					return nil, ErrInvalidInput
				}
				var word [4]byte
				binary.LittleEndian.PutUint32(word[:], math.Float32bits(v))
				uv = append(uv, word[:]...)
				uvMax[setIndex][j%2] = max(uvMax[setIndex][j%2], math.Abs(float64(v)))
			}
		}
		if len(uv) == 0 {
			uv = make([]byte, 4)
		}
		var indices []uint32
		draws := make([]classicPrimitiveGPU, 0, len(geo.Draws))
		for _, draw := range geo.Draws {
			first := uint32(len(indices))
			for _, i := range draw.Indices {
				if int(i) >= count {
					return nil, fmt.Errorf("%w：原GEOS索引", ErrInvalidInput)
				}
				indices = append(indices, uint32(i))
			}
			if draw.Topology == mdx.PrimitiveTriangles {
				for at := first; int(at)+2 < len(indices); at += 3 {
					indices[at+1], indices[at+2] = indices[at+2], indices[at+1]
				}
			}
			draws = append(draws, classicPrimitiveGPU{first, uint32(len(draw.Indices)), draw.Topology})
		}
		ref, e := r.resources.CreateGeometry(fmt.Sprintf("v3/classic/%x/geo/%d", a.Key, geo.ID), verts, indices)
		if e != nil {
			return nil, e
		}
		*refs = append(*refs, ref)
		uvRef, e := r.resources.CreateBufferInitialized(rendering.SceneBufferDesc{Bytes: uint64(len(uv)), Usage: rendering.SceneBufferStorage | rendering.SceneBufferTransferTarget}, uv)
		if e != nil {
			return nil, e
		}
		*refs = append(*refs, uvRef)
		if out.geometry == (rendering.SceneResourceRef{}) {
			out.geometry = ref
		}
		out.geosets = append(out.geosets, classicGeometryGPU{geometry: ref, uv: uvRef, uvBytes: uint64(len(uv)), vertexCount: uint32(count), draws: draws, normalMax: normalMax, uvMax: uvMax})
	}
	return out, nil
}

func (s *sceneData) stageModelInstances(events []plannedObjectEvent) (modelTokens, error) {
	tokens := s.modelTokens.clone()
	for _, event := range events {
		if event.after == nil || event.after.object.ShadowOnly {
			continue
		}
		next := event.after
		source := s.modelSources[sourceID(next.object)]
		if source == nil {
			return modelTokens{}, fmt.Errorf("%w：对象来源未登记", ErrUnsupported)
		}
		if event.before != nil && sourceID(event.before.object) == sourceID(next.object) && !event.before.object.ShadowOnly {
			next.sampler, next.token = event.before.sampler, event.before.token
			next.geoTokens = event.before.geoTokens
			next.descTokens = event.before.descTokens
			if next.object.Appearance.Opacity != event.before.object.Appearance.Opacity {
				next.descTokens = append([]uint32(nil), tokens.descriptors[source.asset.SourceKey]...)
				if next.object.Appearance.Opacity > 0 && next.object.Appearance.Opacity < 255 {
					for i := range next.descTokens {
						var e error
						next.descTokens[i], e = tokens.alloc()
						if e != nil {
							return modelTokens{}, e
						}
					}
				}
			}
			continue
		}
		if err := tokens.source(source); err != nil {
			return modelTokens{}, err
		}
		var err error
		next.token, err = tokens.alloc()
		if err != nil {
			return modelTokens{}, err
		}
		next.geoTokens = make([]uint32, len(source.gpu.data.Geosets))
		for i := range next.geoTokens {
			next.geoTokens[i], err = tokens.alloc()
			if err != nil {
				return modelTokens{}, err
			}
		}
		next.sampler = source.asset.Definition.NewSampler()
		next.descTokens = append([]uint32(nil), tokens.descriptors[source.asset.SourceKey]...)
		if next.object.Appearance.Opacity > 0 && next.object.Appearance.Opacity < 255 {
			for i := range next.descTokens {
				next.descTokens[i], err = tokens.alloc()
				if err != nil {
					return modelTokens{}, err
				}
			}
		}
	}
	return tokens, nil
}

func sameSourceDefinition(a, b ModelAsset) bool {
	return a.Definition != nil && b.Definition != nil && a.Definition.Info().Key == b.Definition.Info().Key && bytes.Equal(a.Key[:], b.Key[:])
}
