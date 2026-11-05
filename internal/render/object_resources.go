package render

import (
	"fmt"
	"maps"

	"kaijuengine.com/rendering"
)

// PrepareObjectResources 只暖追加同文档当前版本的完整资源目录。
// 调用方须在同一GPU owner入口内完成commit或abort，再接纳其它作者／资源变更。
func (r *Renderer) PrepareObjectResources(input InitialScene) (commit func(), abort func(), err error) {
	if err = r.ownerReady(); err != nil {
		return nil, nil, err
	}
	s := r.scene
	if s == nil {
		return nil, nil, ErrNotOpen
	}
	if input.DocID != s.docID || input.Revision != s.revision {
		return nil, nil, fmt.Errorf("%w：对象资源追加的文档／版本不同", ErrConflict)
	}
	if err = validateModelSamplers(input.Models, input.Textures); err != nil {
		return nil, nil, err
	}
	// 只复制目录头；旧正文、延迟纹理来源和GPU引用保持原持有关系。
	textures := maps.Clone(s.textures)
	sourceTextures := maps.Clone(s.sourceTextures)
	sampling := maps.Clone(s.sampling)
	models := maps.Clone(s.models)
	sources := maps.Clone(s.modelSources)
	var refs []rendering.SceneResourceRef
	cleanup := func() {
		r.pendingRetire = append(r.pendingRetire, refs...)
		refs = nil
	}
	defer func() {
		if err != nil {
			cleanup()
		}
	}()
	for _, t := range input.Textures {
		if _, exists := s.textures[t.Key]; exists {
			continue
		}
		if t.Key == (AssetKey{}) {
			return nil, nil, fmt.Errorf("%w：纹理内容身份为空", ErrInvalidInput)
		}
		if _, exists := textures[t.Key]; exists {
			return nil, nil, fmt.Errorf("%w：重复新增纹理身份", ErrInvalidInput)
		}
		levels := t.Levels
		options, e := textureSampler(t)
		if t.ModelSampler {
			levels, options, e = modelTextureOptions(t)
		}
		if e != nil {
			return nil, nil, e
		}
		if input.modelTexturesTaken && t.Sampling == SamplingExistingModel && t.ModelSampler {
			if e = validateModelTextureLevels(levels, options, t.modelBLP1 != nil); e != nil {
				return nil, nil, e
			}
			textures[t.Key] = rendering.SceneResourceRef{}
			sourceTextures[t.Key] = t
		} else {
			levels, e = decodeModelBLP1Levels(t, levels)
			if e != nil {
				return nil, nil, e
			}
			ref, e := r.resources.CreateTexture(fmt.Sprintf("v3/texture/%x", t.Key), levels, options)
			if e != nil {
				return nil, nil, e
			}
			refs = append(refs, ref)
			textures[t.Key] = ref
			sourceTextures[t.Key] = TextureAsset{}
		}
		sampling[t.Key] = t.Sampling
	}
	createdGeometry := uint64(0)
	unsupported := append([]UnsupportedFeature(nil), input.Unsupported...)
	for _, a := range input.Models {
		unsupported = append(unsupported, a.Unsupported...)
		id := modelSourceID{a.Key, a.SourceKey}
		if s.modelSources[id] != nil {
			continue
		}
		if sources[id] != nil {
			return nil, nil, fmt.Errorf("%w：重复新增模型来源", ErrInvalidInput)
		}
		gpu := models[a.Key]
		if gpu != nil && !sameModelDefinitions(gpu, a) {
			return nil, nil, fmt.Errorf("%w：相同模型内容Key对应不同定义", ErrConflict)
		}
		if gpu == nil {
			gpu, err = r.registerClassicGeometry(a, textures, &refs)
			if err != nil {
				return nil, nil, err
			}
			models[a.Key] = gpu
			createdGeometry += uint64(len(gpu.geosets))
		}
		sources[id], err = ownClassicSource(a, gpu, textures)
		if err != nil {
			return nil, nil, err
		}
	}
	var newMasks []FixedShadowMask
	for _, mask := range input.ShadowMasks {
		if _, exists := s.shade.masks[mask.Key]; !exists {
			newMasks = append(newMasks, mask)
		}
	}
	ownedMasks, err := ownShadowMasks(newMasks)
	if err != nil {
		return nil, nil, err
	}
	masks := maps.Clone(s.shade.masks)
	maps.Copy(masks, ownedMasks)
	catalogHash := modelCatalogHash(input.Models)
	definitionHash := shadowDefinitionHash(masks)
	finished := false
	abort = func() {
		if !finished {
			finished = true
			cleanup()
		}
	}
	commit = func() {
		if finished {
			return
		}
		finished = true
		s.textures, s.sourceTextures, s.sampling = textures, sourceTextures, sampling
		s.terrain.textures, s.terrain.sampling = textures, sampling
		s.models, s.modelSources, s.modelCatalog = models, sources, catalogHash
		s.shade.masks, s.shade.definitionHash = masks, definitionHash
		refs = nil
		r.mu.Lock()
		r.status.Unsupported = unsupported
		r.status.Stats.ModelAssets = uint64(len(models))
		r.status.Stats.TextureAssets = uint64(len(textures) + len(s.weather.images))
		r.status.Stats.GeometryCreated += createdGeometry
		r.mu.Unlock()
	}
	return commit, abort, nil
}
