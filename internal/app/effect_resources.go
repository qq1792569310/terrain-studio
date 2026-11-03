package app

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 进程级冷账与sceneimport.ModelColdLimitBytes同额联动；R81b起同提到1GiB。
const effectColdLimit uint64 = 1 << 30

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

// 物理仍持有的同内容副本按指针分别计；内容hash相同不能掩盖跨Doc重复分配。
type effectColdCounter struct {
	bytes       uint64
	allocations map[any]uint64
}

func (c *effectColdCounter) add(n uint64) error {
	if n > effectColdLimit || c.bytes > effectColdLimit-n {
		return mdx.ErrPRE2Budget
	}
	c.bytes += n
	return nil
}
func (c *effectColdCounter) own(id any, n uint64) error {
	if id == nil || !reflect.TypeOf(id).Comparable() || n == 0 {
		return errors.New("冷分配身份无效")
	}
	if c.allocations == nil {
		c.allocations = map[any]uint64{}
	}
	if old, present := c.allocations[id]; present {
		if old != n {
			return &sceneimport.ModelPreparationBudgetError{Stage: "同一冷分配身份尺寸漂移", Required: n, Limit: old}
		}
		return nil
	}
	if err := c.add(n); err != nil {
		return err
	}
	c.allocations[id] = n
	return nil
}
func (c *effectColdCounter) definition(d *mdx.PRE2Definition) error {
	if d == nil {
		return nil
	}
	return c.own(d, d.Info().RetainedBytes)
}
func (c *effectColdCounter) record(record effectColdRecord) error {
	asset := record.asset
	if asset.Definition != nil {
		if err := c.own(asset.Definition, asset.Definition.Info().RetainedBytes); err != nil {
			return err
		}
	}
	if err := c.definition(asset.PRE2); err != nil {
		return err
	}
	if err := c.definition(record.runtimeDefinition); err != nil {
		return err
	}
	if asset.Ribbon != nil {
		if err := c.own(asset.Ribbon, asset.Ribbon.Info().RetainedBytes); err != nil {
			return err
		}
	}
	if asset.Attachments != nil {
		if err := c.own(asset.Attachments, asset.Attachments.Info().RetainedBytes); err != nil {
			return err
		}
	}
	if asset.Lights != nil {
		if err := c.own(asset.Lights, asset.Lights.Info().RetainedBytes); err != nil {
			return err
		}
	}
	if pointer := unsafe.SliceData(asset.AttachmentModels); pointer != nil && cap(asset.AttachmentModels) != 0 {
		if err := c.own(pointer, uint64(cap(asset.AttachmentModels))*uint64(unsafe.Sizeof(render.AttachmentModelBinding{}))); err != nil {
			return err
		}
	}
	if asset.PREM != nil {
		if err := c.own(asset.PREM, asset.PREM.Info().RetainedBytes); err != nil {
			return err
		}
	}
	if pointer := unsafe.SliceData(asset.PREMModels); pointer != nil && cap(asset.PREMModels) != 0 {
		if err := c.own(pointer, uint64(cap(asset.PREMModels))*uint64(unsafe.Sizeof(render.PREMModelBinding{}))); err != nil {
			return err
		}
	}
	if asset.Events != nil {
		if err := c.own(asset.Events, asset.Events.Info().RetainedBytes); err != nil {
			return err
		}
	}
	if pointer := unsafe.SliceData(asset.EventResources); pointer != nil && cap(asset.EventResources) != 0 {
		if err := c.own(pointer, uint64(cap(asset.EventResources))*uint64(unsafe.Sizeof(render.EventResourceBinding{}))); err != nil {
			return err
		}
	}
	for _, texture := range record.textures {
		if id, bytes := texture.ModelBLP1Allocation(); id != nil {
			if err := c.own(id, bytes); err != nil {
				return err
			}
			if p := unsafe.SliceData(texture.Levels); p != nil && cap(texture.Levels) != 0 {
				if err := c.own(p, uint64(cap(texture.Levels))*uint64(unsafe.Sizeof(texture.Levels[0]))); err != nil {
					return err
				}
			}
		}
		for _, level := range texture.Levels {
			pointer := unsafe.SliceData(level.Pixels)
			if pointer != nil && cap(level.Pixels) != 0 {
				if err := c.own(pointer, uint64(cap(level.Pixels))); err != nil {
					return err
				}
			}
		}
	}
	if p := unsafe.SliceData(record.textures); p != nil && cap(record.textures) != 0 {
		return c.own(p, uint64(cap(record.textures))*uint64(unsafe.Sizeof(render.TextureAsset{})))
	}
	return nil
}

func (c *effectColdCounter) asset(asset render.ModelAsset, definition *mdx.PRE2Definition, textures map[render.AssetKey]render.TextureAsset) error {
	if e := c.record(effectColdRecord{asset: asset, runtimeDefinition: definition}); e != nil {
		return e
	}
	visit := func(key render.AssetKey) error {
		texture, ok := textures[key]
		if !ok {
			return errors.New("冷模型绑定缺少实际纹理正文")
		}
		if id, bytes := texture.ModelBLP1Allocation(); id != nil {
			if e := c.own(id, bytes); e != nil {
				return e
			}
		}
		if p := unsafe.SliceData(texture.Levels); p != nil && cap(texture.Levels) != 0 {
			if e := c.own(p, uint64(cap(texture.Levels))*uint64(unsafe.Sizeof(texture.Levels[0]))); e != nil {
				return e
			}
		}
		for _, l := range texture.Levels {
			if p := unsafe.SliceData(l.Pixels); p != nil && cap(l.Pixels) != 0 {
				if e := c.own(p, uint64(cap(l.Pixels))); e != nil {
					return e
				}
			}
		}
		return nil
	}
	for _, v := range asset.Textures {
		if e := visit(v.Texture); e != nil {
			return e
		}
	}
	for _, v := range asset.PRE2Textures {
		if e := visit(v.Binding.Texture); e != nil {
			return e
		}
	}
	for _, v := range asset.RibbonTextures {
		if e := visit(v.Binding.Texture); e != nil {
			return e
		}
	}
	if p := unsafe.SliceData(asset.Textures); p != nil && cap(asset.Textures) != 0 {
		if e := c.own(p, uint64(cap(asset.Textures))*uint64(unsafe.Sizeof(render.ModelTextureBinding{}))); e != nil {
			return e
		}
	}
	if p := unsafe.SliceData(asset.PRE2Textures); p != nil && cap(asset.PRE2Textures) != 0 {
		if e := c.own(p, uint64(cap(asset.PRE2Textures))*uint64(unsafe.Sizeof(render.PRE2TextureBinding{}))); e != nil {
			return e
		}
	}
	if p := unsafe.SliceData(asset.RibbonTextures); p != nil && cap(asset.RibbonTextures) != 0 {
		if e := c.own(p, uint64(cap(asset.RibbonTextures))*uint64(unsafe.Sizeof(render.RibbonTextureBinding{}))); e != nil {
			return e
		}
	}
	return nil
}

func (r *ProcessRuntime) currentColdCounter() (*effectColdCounter, error) {
	entries := uint64(0)
	for _, rows := range r.sceneCold {
		entries += uint64(len(rows))
	}
	for _, d := range r.documents {
		entries += uint64(len(d.bindings)) * 4
		for _, t := range d.textures {
			entries += uint64(len(t.Levels))
		}
	}
	if entries > effectMetadataLimit/128 {
		return nil, mdx.ErrPRE2Budget
	}
	if _, e := r.metadataQuote(nil, entries*128+4096); e != nil {
		return nil, e
	}
	c := &effectColdCounter{allocations: make(map[any]uint64, int(entries))}
	for credit, rows := range r.sceneCold {
		if err := c.add(credit.renderWorkspace); err != nil {
			return nil, err
		}
		for _, v := range rows {
			if err := c.own(v.identity, v.bytes); err != nil {
				return nil, err
			}
		}
	}
	for _, doc := range r.documents {
		for _, binding := range doc.bindings {
			if err := c.asset(doc.assets[binding.asset], binding.definition, doc.textures); err != nil {
				return nil, err
			}
		}
	}
	for _, record := range r.retained {
		if err := c.record(record); err != nil {
			return nil, err
		}
	}
	for _, prototype := range r.prototypes {
		if err := c.definition(prototype.Definition); err != nil {
			return nil, err
		}
		if prototype.RibbonDefinition != nil {
			if err := c.own(prototype.RibbonDefinition, prototype.RibbonDefinition.Info().RetainedBytes); err != nil {
				return nil, err
			}
		}
	}
	return c, nil
}
func (r *ProcessRuntime) coldQuote(additional *sceneimport.Prepared) (uint64, error) {
	c, err := r.currentColdCounter()
	if err != nil {
		return 0, err
	}
	if additional != nil {
		if e := additional.VisitModelColdAllocations(c.own); e != nil {
			return 0, e
		}
		textures := map[render.AssetKey]render.TextureAsset{}
		for _, texture := range additional.Scene.Textures {
			textures[texture.Key] = texture
		}
		wanted, err := preparedEffectModels(additional)
		if err != nil {
			return 0, err
		}
		for _, asset := range additional.Scene.Models {
			if !wanted[playbackAsset{asset.Key, asset.SourceKey}] {
				continue
			}
			if err := c.asset(asset, nil, textures); err != nil {
				return 0, err
			}
		}
	}
	return c.bytes, nil
}

// 新FX门只预扣当前真实模型/shore所需候选；无关Classic及未消费潜在岸浪沿原Prepared冷账。
func preparedEffectModels(p *sceneimport.Prepared) (map[playbackAsset]bool, error) {
	wanted := map[playbackAsset]bool{}
	byAsset := map[playbackAsset]render.ModelAsset{}
	for _, asset := range p.Scene.Models {
		byAsset[playbackAsset{asset.Key, asset.SourceKey}] = asset
	}
	for _, object := range p.Scene.Objects {
		key := playbackAsset{object.Asset, object.ModelSourceKey}
		if (byAsset[key].PRE2 != nil || byAsset[key].Ribbon != nil || byAsset[key].Attachments != nil || byAsset[key].PREM != nil) && !object.ShadowOnly {
			wanted[key] = true
		}
	}
	s := p.Shore
	if p.Scene.Water != nil && s != nil && s.Rules.TypeCreated && s.Rules.Enabled && (s.Rules.CliffShore || s.Rules.RollingShore) {
		if !s.BaseReady() {
			return nil, errors.New("当前实际水岸门缺少完整基础资源")
		}
		view := water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Deformation: water.GroundDeformationInactive}
		for y := uint32(0); y < view.Height-1; y++ {
			for x := uint32(0); x < view.Width-1; x++ {
				selection, err := s.Ground.ShoreCell(view, x, y, s.Rules)
				if err != nil {
					return nil, err
				}
				if selection.Present {
					family := int(selection.Family)
					if family < 0 || family >= len(s.Families) || !s.Families[family].Complete() {
						return nil, errors.New("当前实际岸浪所需族未准备")
					}
					for _, slot := range s.Families[family].Slots {
						if slot.State == sceneimport.ShoreSlotReady {
							wanted[playbackAsset{slot.Asset.Key, slot.Asset.SourceKey}] = true
						}
					}
				}
			}
		}
	}
	var roots []playbackAsset
	for key := range wanted {
		roots = append(roots, key)
	}
	var children func(playbackAsset)
	children = func(key playbackAsset) {
		for _, binding := range byAsset[key].AttachmentModels {
			child := playbackAsset{binding.Asset, binding.SourceKey}
			if !wanted[child] {
				wanted[child] = true
				children(child)
			}
		}
		for _, binding := range byAsset[key].PREMModels {
			child := playbackAsset{binding.Asset, binding.SourceKey}
			if !wanted[child] {
				wanted[child] = true
				children(child)
			}
		}
		for _, binding := range byAsset[key].EventResources {
			child := playbackAsset{binding.Asset, binding.SourceKey}
			if binding.Kind == mdx.EventSpawn && !wanted[child] {
				wanted[child] = true
				children(child)
			}
		}
	}
	for _, key := range roots {
		children(key)
	}
	return wanted, nil
}

func (r *ProcessRuntime) checkPlannedCold(d *effectDocument, plans map[uint32][]plannedShore, objects []render.Object) error {
	quoted, err := r.currentColdCounter()
	if err != nil {
		return err
	}
	seen := map[playbackAsset]bool{}
	var add func(render.ModelAsset) error
	add = func(asset render.ModelAsset) error {
		key := playbackAsset{asset.Key, asset.SourceKey}
		if seen[key] {
			return nil
		}
		seen[key] = true
		if err := quoted.asset(asset, nil, d.textures); err != nil {
			return err
		}
		for _, binding := range asset.AttachmentModels {
			if err := add(d.assets[playbackAsset{binding.Asset, binding.SourceKey}]); err != nil {
				return err
			}
		}
		for _, binding := range asset.PREMModels {
			if err := add(d.assets[playbackAsset{binding.Asset, binding.SourceKey}]); err != nil {
				return err
			}
		}
		for _, binding := range asset.EventResources {
			if binding.Kind == mdx.EventSpawn {
				if err := add(d.assets[playbackAsset{binding.Asset, binding.SourceKey}]); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, plan := range plans {
		for _, cell := range plan {
			for _, slot := range cell.family {
				if slot.State == sceneimport.ShoreSlotReady {
					if err = add(slot.Asset); err != nil {
						return err
					}
				}
			}
		}
	}
	for _, object := range objects {
		asset := d.assets[playbackAsset{object.Asset, object.ModelSourceKey}]
		if asset.PRE2 != nil || asset.Ribbon != nil || asset.Attachments != nil || asset.PREM != nil {
			if err = add(asset); err != nil {
				return err
			}
		}
	}
	return nil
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
		candidate, err := r.beginEffects(mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, StepSerial: r.stepSerial, PosePublishSerial: r.poseSerial}, 0, 0)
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
