package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type recoveredModelInstance struct {
	object            Object
	token             uint32
	geos, descriptors []uint32
}
type recoveredDerivedModel struct {
	key      derivedModelKey
	instance recoveredModelInstance
}

// 正文私有、独立拥有；导出只用于低频恢复，Open不消费输入，失败可以重试。
type ModelRecoveryState struct {
	info            ModelRecoveryInfo
	tokens          modelTokens
	instances       []recoveredModelInstance
	derived         []recoveredDerivedModel
	terrainBoundary terrainBoundary
}

func (s *ModelRecoveryState) Info() ModelRecoveryInfo {
	if s == nil {
		return ModelRecoveryInfo{}
	}
	return s.info
}

func modelCatalogHash(assets []ModelAsset) (out AssetKey) {
	h := sha256.New()
	h.Write([]byte("v3/classic-catalog/v1\x00"))
	var word [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(word[:], v); h.Write(word[:]) }
	for _, a := range assets {
		h.Write(a.Key[:])
		h.Write(a.SourceKey[:])
		if a.HasRootExtent {
			h.Write([]byte("doodad-root-extent/1\x00"))
			for _, bits := range rootExtentWords(a.RootExtent) {
				put(uint64(bits))
			}
		}
		if a.NodeDomain != 0 {
			h.Write([]byte("node-arithmetic/1\x00"))
			put(uint64(a.NodeDomain))
		}
		if a.NodeDomain == mdx.ClassicNodeGameArithmetic && a.NodePose != nil {
			info := a.NodePose.Info()
			h.Write([]byte("node-pose/1\x00"))
			h.Write(info.Key[:])
		}
		if a.VisibilityDomain != 0 {
			h.Write([]byte("pre2-visibility/1\x00"))
			put(uint64(a.VisibilityDomain))
		}
		if a.RibbonVisibilityDomain == mdx.RIBBVisibilityGame {
			h.Write([]byte("ribb-visibility/1\x00"))
			put(uint64(a.RibbonVisibilityDomain))
		}
		if a.RibbonScalarDomain == mdx.RIBBScalarGame {
			h.Write([]byte("ribb-scalars/1\x00"))
			put(uint64(a.RibbonScalarDomain))
		}
		if a.RibbonTextureSlotDomain == mdx.RIBBTextureSlotGame {
			h.Write([]byte("ribb-texture-slot/1\x00"))
			put(uint64(a.RibbonTextureSlotDomain))
		}
		if a.Definition != nil {
			info := a.Definition.Info()
			h.Write(info.Key[:])
			put(uint64(info.CompilerABI))
		}
		if a.PRE2 != nil {
			info := a.PRE2.Info()
			h.Write([]byte("pre2/1\x00"))
			h.Write(info.Key[:])
			put(uint64(info.CompilerABI))
			h.Write(a.RuntimeSourceKey[:])
		}
		for _, b := range a.Textures {
			put(uint64(b.TextureID))
			h.Write(b.Texture[:])
			h.Write(b.SourceKey[:])
			put(uint64(b.NativeSamplerFlags))
		}
		if a.Ribbon != nil {
			i := a.Ribbon.Info()
			h.Write([]byte("ribbon-world-word16-u32/1\x00"))
			h.Write(i.Key[:])
			put(uint64(i.CompilerABI))
			h.Write(a.RuntimeSourceKey[:])
		}
		if a.Attachments != nil {
			i := a.Attachments.Info()
			h.Write([]byte("attachments/1\x00"))
			h.Write(i.Key[:])
			put(uint64(i.CompilerABI))
			put(uint64(len(a.AttachmentModels)))
			for _, binding := range a.AttachmentModels {
				put(uint64(binding.SourceOrdinal))
				h.Write(binding.Asset[:])
				h.Write(binding.SourceKey[:])
			}
		}
		if a.Lights != nil {
			i := a.Lights.Info()
			h.Write([]byte("local-lights/1\x00"))
			h.Write(i.Key[:])
			put(uint64(i.CompilerABI))
		}
		if a.PREM != nil {
			i := a.PREM.Info()
			h.Write([]byte("prem/1\x00"))
			h.Write(i.Key[:])
			put(uint64(i.CompilerABI))
			put(uint64(len(a.PREMModels)))
			for _, binding := range a.PREMModels {
				put(uint64(binding.SourceOrdinal))
				h.Write(binding.Asset[:])
				h.Write(binding.SourceKey[:])
			}
		}
		if a.Events != nil {
			i := a.Events.Info()
			h.Write([]byte("events/1\x00"))
			h.Write(i.Key[:])
			put(uint64(i.CompilerABI))
			put(uint64(len(a.EventResources)))
			for _, binding := range a.EventResources {
				put(uint64(binding.SourceOrdinal))
				put(uint64(binding.Kind))
				h.Write(binding.Asset[:])
				h.Write(binding.SourceKey[:])
				h.Write(binding.Texture[:])
			}
		}
		for _, p := range a.RibbonTextures {
			put(uint64(p.SourceOrdinal))
			put(uint64(p.LayerOrdinal))
			put(uint64(p.ReplaceableID))
			b := p.Binding
			put(uint64(b.TextureID))
			h.Write(b.Texture[:])
			h.Write(b.SourceKey[:])
			put(uint64(b.NativeSamplerFlags))
		}
		for _, p := range a.PRE2Textures {
			put(uint64(p.SourceOrdinal))
			b := p.Binding
			put(uint64(b.TextureID))
			h.Write(b.Texture[:])
			h.Write(b.SourceKey[:])
			put(uint64(b.NativeSamplerFlags))
		}
	}
	copy(out[:], h.Sum(nil))
	return
}
func (s *sceneData) catalogHash() AssetKey {
	return s.modelCatalog
}
func modelRecoveryIntegrity(s *ModelRecoveryState) (out AssetKey) {
	h := sha256.New()
	h.Write([]byte("v3/classic-recovery/v1\x00"))
	h.Write([]byte(s.info.DocID))
	h.Write(s.info.CatalogHash[:])
	var word [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(word[:], v); h.Write(word[:]) }
	if s.terrainBoundary != (terrainBoundary{}) {
		h.Write([]byte("terrain-order/1"))
		put(s.terrainBoundary.mode)
		put(s.terrainBoundary.order)
	}
	var terrain bytes.Buffer
	writeTerrainBoundary(&terrain, s.terrainBoundary)
	h.Write(terrain.Bytes())
	put(s.info.Revision)
	put(s.info.SimulationRevision)
	put(s.info.LastSampleSerial)
	put(uint64(s.tokens.next))
	for _, table := range []map[LogicalSourceKey]uint32{s.tokens.models, s.tokens.textures} {
		keys := make([]LogicalSourceKey, 0, len(table))
		for k := range table {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
		put(uint64(len(keys)))
		for _, k := range keys {
			h.Write(k[:])
			put(uint64(table[k]))
		}
	}
	for _, table := range []map[LogicalSourceKey][]uint32{s.tokens.geos, s.tokens.descriptors} {
		keys := make([]LogicalSourceKey, 0, len(table))
		for k := range table {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
		put(uint64(len(keys)))
		for _, k := range keys {
			h.Write(k[:])
			put(uint64(len(table[k])))
			for _, v := range table[k] {
				put(uint64(v))
			}
		}
	}
	put(uint64(len(s.instances)))
	for _, instance := range s.instances {
		// 共同Object值的完整字段沿影子checkpoint同一精确编码，不引第二种颜色/World语义。
		v := shadowStateIntegrity(FixedShadowState{Objects: []Object{instance.object}})
		h.Write(v[:])
		put(uint64(instance.token))
		for _, list := range [][]uint32{instance.geos, instance.descriptors} {
			put(uint64(len(list)))
			for _, n := range list {
				put(uint64(n))
			}
		}
	}
	if len(s.derived) != 0 {
		h.Write([]byte("derived-models/1\x00"))
		put(uint64(len(s.derived)))
		for _, d := range s.derived {
			put(d.key.id)
			put(d.key.generation)
			v := shadowStateIntegrity(FixedShadowState{Objects: []Object{d.instance.object}})
			h.Write(v[:])
			put(uint64(d.instance.token))
			for _, list := range [][]uint32{d.instance.geos, d.instance.descriptors} {
				put(uint64(len(list)))
				for _, n := range list {
					put(uint64(n))
				}
			}
		}
	}
	copy(out[:], h.Sum(nil))
	return
}
func snapshotModelRecovery(s *sceneData, state ModelState, serial uint64) *ModelRecoveryState {
	out := &ModelRecoveryState{info: ModelRecoveryInfo{DocID: s.docID, Revision: s.revision, SimulationRevision: state.SimulationRevision, LastSampleSerial: serial, CatalogHash: s.catalogHash()}, tokens: s.modelTokens.clone(), terrainBoundary: s.terrainBoundary}
	// clone中的正文也独立，不能借活目录的切片给恢复调用方。
	for k, v := range out.tokens.geos {
		out.tokens.geos[k] = append([]uint32(nil), v...)
	}
	for k, v := range out.tokens.descriptors {
		out.tokens.descriptors[k] = append([]uint32(nil), v...)
	}
	for _, id := range s.order {
		o := s.objects[id]
		out.instances = append(out.instances, recoveredModelInstance{o.object, o.token, append([]uint32(nil), o.geoTokens...), append([]uint32(nil), o.descTokens...)})
	}
	keys := make([]derivedModelKey, 0, len(s.derived))
	for k := range s.derived {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].id != keys[j].id {
			return keys[i].id < keys[j].id
		}
		return keys[i].generation < keys[j].generation
	})
	for _, k := range keys {
		o := s.derived[k]
		out.derived = append(out.derived, recoveredDerivedModel{k, recoveredModelInstance{o.object, o.token, append([]uint32(nil), o.geoTokens...), append([]uint32(nil), o.descTokens...)}})
	}
	out.info.Integrity = modelRecoveryIntegrity(out)
	return out
}
func (r *Renderer) ExportModelState() (*ModelRecoveryState, error) {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if closed {
		return nil, ErrClosed
	}
	if r.scene == nil {
		return nil, ErrNotOpen
	}
	return snapshotModelRecovery(r.scene, r.modelState, r.lastSampleSerial), nil
}

func coldModelCPU(input InitialScene) (*sceneData, error) {
	if input.DocID == "" || input.Revision == 0 || input.ModelState.DocID != input.DocID || input.ModelState.SimulationRevision == 0 {
		return nil, ErrInvalidInput
	}
	if err := validateModelSamplers(input.Models, input.Textures); err != nil {
		return nil, err
	}
	s := &sceneData{docID: input.DocID, revision: input.Revision, models: make(map[AssetKey]*modelGPU), modelSources: make(map[modelSourceID]*modelSourceGPU), objects: make(map[ObjectID]*objectGPU), slots: make(map[uint32]ObjectID), indices: make(map[ObjectID]int), modelTokens: newModelTokens(), modelCatalog: modelCatalogHash(input.Models)}
	var boundaryErr error
	s.terrainBoundary, boundaryErr = terrainRecoveryFinal(input)
	if boundaryErr != nil {
		return nil, boundaryErr
	}
	textures := make(map[AssetKey]rendering.SceneResourceRef)
	for _, t := range input.Textures {
		textures[t.Key] = rendering.SceneResourceRef{}
	}
	for _, a := range input.Models {
		gpu := s.models[a.Key]
		if gpu != nil && !sameModelDefinitions(gpu, a) {
			return nil, ErrConflict
		}
		if gpu == nil {
			b, err := validateModel(a, textures)
			if err != nil {
				return nil, err
			}
			gpu = &modelGPU{definition: a.Definition, pre2: a.PRE2, ribbon: a.Ribbon, attachments: a.Attachments, prem: a.PREM, data: modelGeometry(a), box: b}
			s.models[a.Key] = gpu
		}
		source, err := ownClassicSource(a, gpu, textures)
		if err != nil {
			return nil, err
		}
		id := modelSourceID{a.Key, a.SourceKey}
		if _, ok := s.modelSources[id]; ok {
			return nil, ErrInvalidInput
		}
		s.modelSources[id] = source
	}
	for _, o := range input.Objects {
		if _, ok := s.slots[o.ID.Slot]; ok {
			return nil, ErrInvalidInput
		}
		v, err := validateObject(o, s.models)
		if err != nil {
			return nil, err
		}
		s.objects[o.ID] = v
		s.slots[o.ID.Slot] = o.ID
		s.indices[o.ID] = len(s.order)
		s.order = append(s.order, o.ID)
	}
	return s, nil
}
func NewModelRecoveryState(input InitialScene) (*ModelRecoveryState, error) {
	if input.ModelRecovery != nil || len(input.PendingShadowChanges) != 0 {
		return nil, fmt.Errorf("%w：模型冷base不能从恢复tail重新归一", ErrConflict)
	}
	s, err := coldModelCPU(input)
	if err != nil {
		return nil, err
	}
	if _, err = s.restoreModels(input); err != nil {
		return nil, err
	}
	return snapshotModelRecovery(s, input.ModelState, 0), nil
}

func (s *sceneData) restoreModels(input InitialScene) (uint64, error) {
	if input.ModelState.DocID != input.DocID || input.ModelState.SimulationRevision == 0 {
		return 0, fmt.Errorf("%w：冷模型desired头", ErrInvalidInput)
	}
	s.modelCatalog = modelCatalogHash(input.Models)
	cp := input.ModelRecovery
	if cp == nil {
		if len(input.PendingShadowChanges) != 0 {
			return 0, fmt.Errorf("%w：模型恢复缺少冷base", ErrConflict)
		}
		var events []plannedObjectEvent
		for _, id := range s.order {
			events = append(events, plannedObjectEvent{kind: ObjectEventAdd, after: s.objects[id]})
		}
		tokens, err := s.stageModelInstances(events)
		if err != nil {
			return 0, err
		}
		s.modelTokens = tokens
		return 0, nil
	}
	info := cp.info
	if info.DocID != input.DocID || info.Revision == 0 || info.Revision > input.Revision || info.SimulationRevision > input.ModelState.SimulationRevision || info.CatalogHash != s.modelCatalog || info.Integrity != modelRecoveryIntegrity(cp) {
		return 0, fmt.Errorf("%w：模型checkpoint文档/版本/catalog/完整性", ErrConflict)
	}
	if input.FixedShadowState == nil || input.FixedShadowState.Revision != info.Revision || len(input.FixedShadowState.Objects) != len(cp.instances) {
		return 0, fmt.Errorf("%w：模型/影子checkpoint端点不同", ErrConflict)
	}
	work := &sceneData{models: s.models, modelSources: s.modelSources, modelTokens: cp.tokens.clone(), objects: make(map[ObjectID]*objectGPU), slots: make(map[uint32]ObjectID), indices: make(map[ObjectID]int)}
	work.derived = make(map[derivedModelKey]*objectGPU, len(cp.derived))
	for _, d := range cp.derived {
		if d.key.id == 0 || d.key.generation == 0 || work.derived[d.key] != nil {
			return 0, ErrConflict
		}
		v, err := validateObject(d.instance.object, work.models)
		if err != nil {
			return 0, err
		}
		source := work.modelSources[sourceID(v.object)]
		if source == nil || len(d.instance.geos) != len(source.gpu.data.Geosets) || len(d.instance.descriptors) != int(modelLayerCount(source.asset)) {
			return 0, ErrConflict
		}
		v.token = d.instance.token
		v.geoTokens = append([]uint32(nil), d.instance.geos...)
		v.descTokens = append([]uint32(nil), d.instance.descriptors...)
		for _, list := range [][]uint32{{v.token}, v.geoTokens, v.descTokens} {
			for _, n := range list {
				if n == 0 || n > work.modelTokens.next {
					return 0, ErrConflict
				}
			}
		}
		if source.asset.Definition != nil {
			v.sampler = source.asset.Definition.NewSampler()
		}
		work.derived[d.key] = v
	}
	for i, instance := range cp.instances {
		if instance.object != input.FixedShadowState.Objects[i] {
			return 0, fmt.Errorf("%w：模型/影子冷base对象不同", ErrConflict)
		}
		o := instance.object
		if _, ok := work.slots[o.ID.Slot]; ok {
			return 0, ErrInvalidInput
		}
		v, err := validateObject(o, work.models)
		if err != nil {
			return 0, err
		}
		v.token = instance.token
		v.geoTokens = append([]uint32(nil), instance.geos...)
		v.descTokens = append([]uint32(nil), instance.descriptors...)
		if !o.ShadowOnly {
			source := work.modelSources[sourceID(o)]
			if source == nil || len(v.geoTokens) != len(source.gpu.data.Geosets) || len(v.descTokens) != int(modelLayerCount(source.asset)) {
				return 0, ErrConflict
			}
			for _, list := range [][]uint32{{v.token}, v.geoTokens, v.descTokens} {
				for _, n := range list {
					if n == 0 || n > work.modelTokens.next {
						return 0, ErrInvalidInput
					}
				}
			}
			if source.asset.Definition != nil {
				v.sampler = source.asset.Definition.NewSampler()
			}
		}
		work.objects[o.ID] = v
		work.slots[o.ID.Slot] = o.ID
		work.indices[o.ID] = len(work.order)
		work.order = append(work.order, o.ID)
	}
	revision := info.Revision
	boundary, err := terrainRecoveryBase(input)
	if err != nil {
		return 0, err
	}
	for _, delta := range input.PendingShadowChanges {
		boundary, err = validateTerrainEvent(delta, input.DocID, revision, boundary)
		if err != nil {
			return 0, fmt.Errorf("模型tail遗漏/重复/乱序：%w", err)
		}
		changes, err := planObjects(delta, work.objects, work.slots, work.models)
		if err != nil {
			return 0, err
		}
		events, err := planObjectEvents(delta, work.objects, changes)
		if err != nil {
			return 0, err
		}
		tokens, err := work.stageModelInstances(events)
		if err != nil {
			return 0, err
		}
		work.publishObjectEvents(events)
		work.modelTokens = tokens
		revision = delta.Revision
	}
	if revision != input.Revision || len(work.objects) != len(s.objects) {
		return 0, ErrConflict
	}
	for id, v := range s.objects {
		other, ok := work.objects[id]
		if !ok || v.object != other.object {
			return 0, fmt.Errorf("%w：模型tail最终目录不同", ErrConflict)
		}
	}
	s.objects, s.slots, s.order, s.indices, s.modelTokens = work.objects, work.slots, work.order, work.indices, work.modelTokens
	s.derived = work.derived
	return info.LastSampleSerial, nil
}
