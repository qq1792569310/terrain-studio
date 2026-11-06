package app

import (
	"context"
	"sort"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type effectColdRecord struct {
	asset             render.ModelAsset
	runtimeDefinition *mdx.PRE2Definition
	textures          []render.TextureAsset
}

func preparedEffectCatalog(p *sceneimport.Prepared) (map[playbackAsset]render.ModelAsset, map[render.AssetKey]render.TextureAsset) {
	assets := make(map[playbackAsset]render.ModelAsset, len(p.Scene.Models))
	textures := map[render.AssetKey]render.TextureAsset{}
	needed := map[render.AssetKey]bool{}
	for _, asset := range p.Scene.Models {
		assets[playbackAsset{asset.Key, asset.SourceKey}] = asset
		for key := range modelTextureKeys(asset) {
			needed[key] = true
		}
	}
	for _, texture := range p.Scene.Textures {
		if needed[texture.Key] {
			textures[texture.Key] = texture
		}
	}
	return assets, textures
}

func modelTextureKeys(asset render.ModelAsset) map[render.AssetKey]bool {
	keys := map[render.AssetKey]bool{}
	for _, binding := range asset.Textures {
		keys[binding.Texture] = true
	}
	for _, binding := range asset.PRE2Textures {
		keys[binding.Binding.Texture] = true
	}
	for _, binding := range asset.RibbonTextures {
		keys[binding.Binding.Texture] = true
	}
	return keys
}

func (d *effectDocument) coldRecord(binding effectBinding) effectColdRecord {
	asset := d.assets[binding.asset]
	record := effectColdRecord{asset: asset, runtimeDefinition: binding.definition}
	for key := range modelTextureKeys(asset) {
		if texture, ok := d.textures[key]; ok {
			record.textures = append(record.textures, texture)
		}
	}
	return record
}

// 这是受信V3有限owner缓存政策，不把实际源归一键/最后释放冒成尚未闭的KKWE原cache。
func (r *ProcessRuntime) releaseUnusedPrototypes(system *mdx.PRE2System, directory map[render.LogicalSourceKey]effectPrototype, additional, removed *effectDocument) error {
	keep := map[render.LogicalSourceKey]bool{}
	add := func(d *effectDocument) {
		if d != nil {
			for _, asset := range d.assets {
				if asset.PRE2 != nil || asset.Ribbon != nil {
					keep[asset.RuntimeSourceKey] = true
				}
			}
		}
	}
	for _, doc := range r.documents {
		if doc != removed {
			add(doc)
		}
	}
	add(additional)
	type entry struct {
		key       render.LogicalSourceKey
		prototype effectPrototype
	}
	var expired []entry
	for key, prototype := range directory {
		if !keep[key] {
			expired = append(expired, entry{key, prototype})
		}
	}
	sort.Slice(expired, func(i, j int) bool { return expired[i].prototype.ID < expired[j].prototype.ID })
	for _, old := range expired {
		if old.prototype.ID != 0 {
			if err := system.ReleasePrototype(old.prototype.ID); err != nil {
				return err
			}
		}
		delete(directory, old.key)
	}
	return nil
}

func (r *ProcessRuntime) retainClosing(system *mdx.PRE2System, d *effectDocument) {
	for id, binding := range d.bindings {
		key := mdx.PRE2ModelKey{DocID: d.docID, ModelInstanceID: id, Generation: binding.generation}
		if system.ModelReferences(key) > 0 {
			r.retained[key] = d.coldRecord(binding)
		}
	}
}
func (r *ProcessRuntime) pruneCold(system *mdx.PRE2System) {
	for key := range r.retained {
		if system.ModelReferences(key) == 0 {
			delete(r.retained, key)
		}
	}
}

func (r *ProcessRuntime) retireEffects(ctx context.Context, d *effectDocument) error {
	if d == nil {
		return nil
	}
	return r.run(ctx, func() error {
		if r.documents[d.docID] != d {
			return nil
		}
		candidate, err := r.beginEffects(mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, StepSerial: r.stepSerial, PosePublishSerial: r.poseSerial})
		if err != nil {
			return err
		}
		for _, key := range orderedAttachmentKeys(d.attachments) {
			model := d.attachments[key].model
			if model.definition != nil {
				if err = candidate.RetireInstance(model.key); err != nil {
					return err
				}
			}
		}
		if err = d.retireEventSpawns(candidate); err != nil {
			return err
		}
		if err = d.visitPREMModels(false, func(m effectModel) error {
			if m.definition != nil {
				return candidate.RetireInstance(m.key)
			}
			return nil
		}); err != nil {
			return err
		}
		for _, id := range orderedEffectObjects(d.objects) {
			model := d.objects[id]
			if d.assets[model.asset].PRE2 != nil {
				if err = candidate.RetireInstance(model.key); err != nil {
					return err
				}
			}
		}
		for _, index := range orderedShoreChunks(d.chunks) {
			for _, model := range d.chunks[index] {
				if d.assets[model.asset].PRE2 != nil {
					if err = candidate.RetireInstance(model.key); err != nil {
						return err
					}
				}
			}
		}
		directory := clonePrototypes(r.prototypes)
		if err = r.releaseUnusedPrototypes(candidate, directory, nil, d); err != nil {
			return err
		}
		r.retainClosing(candidate, d)
		delete(r.documents, d.docID)
		r.system, r.prototypes = candidate, directory
		r.pruneCold(candidate)
		return nil
	})
}
