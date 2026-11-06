package render

import (
	"fmt"
	"math"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type ribbonLayerKey struct{ emitter, layer uint32 }
type ribbonLayerDraw struct {
	source     mdx.RibbonLayerDefinition
	binding    RibbonTextureBinding
	descriptor nativeDescriptor
}
type ribbonDraw struct {
	emitter    mdx.RibbonEmitterSnapshot
	source     *modelSourceGPU
	layers     []ribbonLayerDraw
	vertices   []rendering.Vertex
	indices    []uint32
	token      uint32
	hash       AssetKey
	lightSlots localLightSlots
}
type ribbonModelFrame struct {
	value     mdx.RibbonModelSnapshot
	source    *modelSourceGPU
	draws     []*ribbonDraw
	collected bool
}
type ribbonFrame struct {
	info     mdx.RibbonSnapshotInfo
	models   map[derivedModelKey]*ribbonModelFrame
	order    []derivedModelKey
	eligible map[derivedModelKey]bool
	stats    RibbonFrameStats
	hash     AssetKey
}

func validateRibbonAsset(a ModelAsset) error {
	if a.RibbonTextureSlotDomain != mdx.RIBBTextureSlotLegacy && a.RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || a.RibbonTextureSlotDomain != mdx.RIBBTextureSlotLegacy && a.Ribbon == nil {
		return fmt.Errorf("%w：模型RIBB图集槽域无效或没有实际RIBB", ErrConflict)
	}
	if a.RibbonScalarDomain != mdx.RIBBScalarLegacy && a.RibbonScalarDomain != mdx.RIBBScalarGame || a.RibbonScalarDomain != mdx.RIBBScalarLegacy && a.Ribbon == nil {
		return fmt.Errorf("%w：模型RIBB三标量域无效或没有实际RIBB", ErrConflict)
	}
	if a.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy && a.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || a.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy && a.Ribbon == nil {
		return fmt.Errorf("%w：模型RIBB可见性域无效或没有实际RIBB", ErrConflict)
	}
	if a.Ribbon == nil {
		if len(a.RibbonTextures) != 0 {
			return ErrInvalidInput
		}
		return nil
	}
	i := a.Ribbon.Info()
	if i.EmitterCount == 0 || a.RuntimeSourceKey == (LogicalSourceKey{}) {
		return fmt.Errorf("%w：RIBB空定义或runtime源", ErrInvalidInput)
	}
	if a.Definition != nil {
		j := a.Definition.Info()
		if i.SourceSHA != j.SourceSHA || i.Format != j.Format || i.Target != j.Target {
			return fmt.Errorf("%w：GEOS/RIBB不是同源格式/目标", ErrConflict)
		}
	}
	if a.PRE2 != nil {
		j := a.PRE2.Info()
		if i.SourceSHA != j.SourceSHA || i.Format != j.Format || i.Target != j.Target {
			return fmt.Errorf("%w：PRE2/RIBB不是同源格式/目标", ErrConflict)
		}
	}
	return nil
}

func validateRibbonSamplers(assets []ModelAsset, textures []TextureAsset) error {
	actual := make(map[AssetKey]TextureAsset, len(textures))
	for _, t := range textures {
		actual[t.Key] = t
	}
	type runtimeDefinition struct {
		classic, pre2, ribbon          mdx.ClassicDefinitionKey
		hasClassic, hasPRE2, hasRibbon bool
	}
	runtimes := map[LogicalSourceKey]runtimeDefinition{}
	bindings := map[LogicalSourceKey]ModelTextureBinding{}
	register := func(b ModelTextureBinding) error {
		if old, ok := bindings[b.SourceKey]; ok && (old.Texture != b.Texture || old.NativeSamplerFlags != b.NativeSamplerFlags) {
			return ErrConflict
		}
		bindings[b.SourceKey] = b
		return nil
	}
	for _, a := range assets {
		for _, b := range a.Textures {
			if err := register(b); err != nil {
				return err
			}
		}
		for _, p := range a.PRE2Textures {
			if err := register(p.Binding); err != nil {
				return err
			}
		}
	}
	for _, a := range assets {
		if err := validateRibbonAsset(a); err != nil {
			return err
		}
		if a.RuntimeSourceKey != (LogicalSourceKey{}) {
			current := runtimeDefinition{hasClassic: a.Definition != nil, hasPRE2: a.PRE2 != nil, hasRibbon: a.Ribbon != nil}
			if a.Definition != nil {
				current.classic = a.Definition.Info().SharedKey
			}
			if a.PRE2 != nil {
				current.pre2 = a.PRE2.Info().Key
			}
			if a.Ribbon != nil {
				current.ribbon = a.Ribbon.Info().Key
			}
			if old, ok := runtimes[a.RuntimeSourceKey]; ok && (old.hasRibbon || current.hasRibbon) && old != current {
				return fmt.Errorf("%w：同runtime源的RIBB联合定义或存在性漂移", ErrConflict)
			}
			runtimes[a.RuntimeSourceKey] = current
		}
		if a.Ribbon == nil {
			continue
		}
		for _, p := range a.RibbonTextures {
			b := p.Binding
			t, ok := actual[b.Texture]
			if !ok || !t.ModelSampler || t.Sampling != SamplingExistingModel || t.NativeSamplerFlags != b.NativeSamplerFlags || b.SourceKey == (LogicalSourceKey{}) {
				return fmt.Errorf("%w：RIBB逐源层实际采样来源", ErrConflict)
			}
			if old, ok := bindings[b.SourceKey]; ok && (old.Texture != b.Texture || old.NativeSamplerFlags != b.NativeSamplerFlags) {
				return ErrConflict
			}
			bindings[b.SourceKey] = b
		}
	}
	return nil
}

func ownRibbonSource(s *modelSourceGPU, textures map[AssetKey]rendering.SceneResourceRef) error {
	a := s.asset
	if ribbonSourceWorkspace(a) > ribbonRenderByteLimit {
		return ErrCaptureLimit
	}
	s.ribbonTextures = make(map[ribbonLayerKey]RibbonTextureBinding, len(a.RibbonTextures))
	s.asset.RibbonTextures = append([]RibbonTextureBinding(nil), a.RibbonTextures...)
	for _, p := range a.RibbonTextures {
		k := ribbonLayerKey{p.SourceOrdinal, p.LayerOrdinal}
		if _, ok := s.ribbonTextures[k]; ok {
			return fmt.Errorf("%w：RIBB重复源层", ErrInvalidInput)
		}
		if _, ok := textures[p.Binding.Texture]; !ok || p.Binding.SourceKey == (LogicalSourceKey{}) || p.Binding.NativeSamplerFlags > 63 {
			return ErrInvalidInput
		}
		s.ribbonTextures[k] = p
	}
	if a.Ribbon == nil {
		if len(s.ribbonTextures) != 0 {
			return ErrInvalidInput
		}
		return nil
	}
	if err := validateRibbonAsset(a); err != nil {
		return err
	}
	count := 0
	for _, e := range a.Ribbon.Emitters() {
		layers, err := a.Ribbon.MaterialLayers(e.SourceOrdinal)
		if err != nil {
			return err
		}
		for _, l := range layers {
			b, ok := s.ribbonTextures[ribbonLayerKey{e.SourceOrdinal, l.SourceLayer}]
			if !ok || l.Layer.TextureID < 0 || b.Binding.TextureID != uint32(l.Layer.TextureID) || b.ReplaceableID != l.ReplaceableID || b.Binding.NativeSamplerFlags&12 != (l.RawSamplerFlags&3)<<2 {
				return fmt.Errorf("%w：RIBB原MaterialID/层/TEXS绑定", ErrConflict)
			}
			count++
		}
	}
	if count != len(s.ribbonTextures) {
		return fmt.Errorf("%w：RIBB完整层数量", ErrConflict)
	}
	return nil
}

func (t *modelTokens) ribbonSource(s *modelSourceGPU) error {
	if s.asset.Ribbon == nil {
		return nil
	}
	for _, e := range s.asset.Ribbon.Emitters() {
		layers, err := s.asset.Ribbon.MaterialLayers(e.SourceOrdinal)
		if err != nil {
			return err
		}
		for _, l := range layers {
			b, ok := s.ribbonTextures[ribbonLayerKey{e.SourceOrdinal, l.SourceLayer}]
			if !ok {
				return ErrConflict
			}
			if _, ok = t.textures[b.Binding.SourceKey]; !ok {
				n, err := t.alloc()
				if err != nil {
					return err
				}
				t.textures[b.Binding.SourceKey] = n
			}
		}
	}
	return nil
}

func (r *Renderer) ribbonHeldBytes() uint64 {
	var n uint64
	if r.modelFrame != nil && r.modelFrame.ribbon != nil {
		n = r.modelFrame.ribbon.stats.OwnedBytes
	}
	for _, p := range r.modelPages {
		n += p.ribbonBytes
	}
	return n
}

func (r *Renderer) prepareRibbonFrame(input ModelFrameInput, f *classicFrame) error {
	// 共同DerivedModels门在任何新增RIBB目录分配前执行，不能先长成无界map再在后段拒绝。
	if uint64(len(input.DerivedModels)) > pre2RenderByteLimit/(uint64(unsafe.Sizeof(objectGPU{}))+1024) {
		return ErrCaptureLimit
	}
	requested := map[derivedModelKey]modelSourceID{}
	for _, id := range r.scene.order {
		o := r.scene.objects[id]
		if o.object.ShadowOnly {
			continue
		}
		s := r.scene.modelSources[sourceID(o.object)]
		if s == nil || s.asset.Ribbon == nil {
			continue
		}
		model, ok := input.RibbonObjectInstances[id]
		if !ok || model == 0 {
			return fmt.Errorf("%w：普通RIBB缺稳定model关联", ErrConflict)
		}
		if p, ok := input.PRE2ObjectInstances[id]; s.asset.PRE2 != nil && (!ok || p != model) {
			return fmt.Errorf("%w：混合PRE2/RIBB不是同model", ErrConflict)
		}
		k := derivedModelKey{model, uint64(id.Generation)}
		if _, ok := requested[k]; ok {
			return ErrConflict
		}
		requested[k] = sourceID(o.object)
	}
	for _, d := range input.DerivedModels {
		s := r.scene.modelSources[modelSourceID{d.Asset, d.SourceKey}]
		if s == nil || s.asset.Ribbon == nil {
			continue
		}
		k := derivedModelKey{d.ModelInstanceID, d.Generation}
		if _, ok := requested[k]; ok {
			return ErrConflict
		}
		requested[k] = modelSourceID{d.Asset, d.SourceKey}
	}
	if input.Ribbon == nil {
		if len(requested) != 0 || len(input.RibbonDrawModels) != 0 {
			return fmt.Errorf("%w：RIBB缺冻结快照", ErrConflict)
		}
		return nil
	}
	i := input.Ribbon.Info()
	if i.DocID != input.DocID || i.Revision != r.scene.revision || i.TerrainOrder != r.scene.terrainBoundary.order {
		return ErrTerrainScopePending
	}
	if i.SimulationRevision != input.SimulationRevision || i.SampleSerial != input.SampleSerial || i.CameraRevision != r.view.Revision || input.RibbonBindings == nil || input.RibbonDrawModels == nil || !r.view.NativeCamera.Present {
		return fmt.Errorf("%w：RIBB完整frame/相机/目录", ErrConflict)
	}
	nm, ne := input.Ribbon.ModelCount(), input.Ribbon.EmitterCount()
	if nm < 0 || ne < 0 || uint64(nm) > ribbonRenderByteLimit/1024 || uint64(ne) > ribbonRenderByteLimit/1024 || len(input.RibbonDrawModels) > nm {
		return ErrCaptureLimit
	}
	owned := uint64(unsafe.Sizeof(ribbonFrame{})) + uint64(nm)*1024 + uint64(ne)*(uint64(unsafe.Sizeof(ribbonDraw{}))+256)
	held := r.ribbonHeldBytes()
	if err := ribbonAdd(&owned, held); err != nil {
		return err
	}
	owned -= held
	p := &ribbonFrame{info: i, models: make(map[derivedModelKey]*ribbonModelFrame, nm), eligible: make(map[derivedModelKey]bool), order: make([]derivedModelKey, 0, nm)}
	for _, d := range input.RibbonDrawModels {
		k := derivedModelKey{d.ModelInstanceID, d.Generation}
		if k.id == 0 || k.generation == 0 || p.eligible[k] {
			return ErrConflict
		}
		p.eligible[k] = true
	}
	first := uint64(0)
	for mi := 0; mi < nm; mi++ {
		m, err := input.Ribbon.Model(mi)
		if err != nil {
			return err
		}
		k := derivedModelKey{m.Key.ModelInstanceID, m.Key.Generation}
		if m.Key.DocID != input.DocID || k.id == 0 || k.generation == 0 || p.models[k] != nil || uint64(m.EmitterFirst) != first || first+uint64(m.EmitterCount) > uint64(ne) {
			return fmt.Errorf("%w：RIBB模型/源目录", ErrConflict)
		}
		a, key, err := input.RibbonBindings.ResolveRibbonBinding(k.id)
		if err != nil {
			return err
		}
		source := r.scene.modelSources[modelSourceID{a, key}]
		if source == nil || source.asset.Ribbon == nil || source.asset.Ribbon.Info().Key != m.DefinitionKey || m.EmitterCount != source.asset.Ribbon.Info().EmitterCount {
			return fmt.Errorf("%w：RIBB源/定义目录", ErrConflict)
		}
		if m.NodeDomain != source.asset.NodeDomain {
			return fmt.Errorf("%w：RIBB实际节点域与逻辑来源不同", ErrConflict)
		}
		if m.VisibilityDomain != source.asset.VisibilityDomain {
			return fmt.Errorf("%w：RIBB实际可见性域与逻辑来源不同", ErrConflict)
		}
		if m.RibbonVisibilityDomain != source.asset.RibbonVisibilityDomain {
			return fmt.Errorf("%w：RIBB实际带状可见性域与逻辑来源不同", ErrConflict)
		}
		if m.RibbonScalarDomain != source.asset.RibbonScalarDomain {
			return fmt.Errorf("%w：RIBB实际三标量域与逻辑来源不同", ErrConflict)
		}
		if m.RibbonTextureSlotDomain != source.asset.RibbonTextureSlotDomain {
			return fmt.Errorf("%w：RIBB实际图集槽域与逻辑来源不同", ErrConflict)
		}
		actual, submitted := requested[k]
		if submitted && actual != (modelSourceID{a, key}) || p.eligible[k] != (submitted && m.SubmitEnabled) {
			return fmt.Errorf("%w：RIBB实际提交目录不闭合", ErrConflict)
		}
		mf := &ribbonModelFrame{value: m, source: source}
		p.models[k] = mf
		p.order = append(p.order, k)
		for ordinal := uint32(0); ordinal < m.EmitterCount; ordinal++ {
			ei := int(first) + int(ordinal)
			e, err := input.Ribbon.Emitter(ei)
			if err != nil {
				return err
			}
			if e.DefinitionKey != m.DefinitionKey || e.ModelInstanceID != k.id || e.Generation != k.generation || e.SourceOrdinal != ordinal {
				return fmt.Errorf("%w：RIBB全source ordinal", ErrConflict)
			}
			for _, v := range e.PivotWorld {
				if !finite(v) && m.NodeDomain != mdx.ClassicNodeGameArithmetic {
					return ErrInvalidInput
				}
			}
			d := &ribbonDraw{emitter: e, source: source, token: uint32(ei + 1)}
			// 原不提交模型保小目录/身份；不为其制造可画几何或推进系统。
			if p.eligible[k] {
				layerCount := uint64(source.asset.Ribbon.Info().LayerCount)
				if err = ribbonAdd(&owned, layerCount*(uint64(unsafe.Sizeof(ribbonLayerDraw{}))+uint64(unsafe.Sizeof(mdx.RibbonLayerDefinition{})))); err != nil {
					return err
				}
				layers, e2 := source.asset.Ribbon.MaterialLayers(ordinal)
				if e2 != nil {
					return e2
				}
				for _, l := range layers {
					b, ok := source.ribbonTextures[ribbonLayerKey{ordinal, l.SourceLayer}]
					if !ok {
						return ErrConflict
					}
					// 派生首用的令牌仍在本帧候选中；全层来源先核，descriptor在最终封装时绑定。
					d.layers = append(d.layers, ribbonLayerDraw{source: l, binding: b})
				}
				if len(d.layers) != 0 && e.IndexCount != 0 {
					bytes := uint64(e.VertexCount)*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(e.IndexCount)*4
					if err = ribbonAdd(&owned, bytes); err != nil {
						return err
					}
					if owned > ribbonRenderByteLimit-held {
						return ErrCaptureLimit
					}
					d.vertices, d.indices, err = ribbonGeometryForNodeDomain(input.Ribbon, ei, e, m.NodeDomain)
					if err != nil {
						return err
					}
				}
			}
			mf.draws = append(mf.draws, d)
		}
		first += uint64(m.EmitterCount)
	}
	if first != uint64(ne) {
		return ErrConflict
	}
	for k := range requested {
		if p.models[k] == nil {
			return ErrConflict
		}
	}
	for k := range p.eligible {
		if p.models[k] == nil {
			return ErrConflict
		}
	}
	if owned > ribbonRenderByteLimit-held {
		return ErrCaptureLimit
	}
	p.stats.Models = uint64(nm)
	p.stats.Emitters = uint64(ne)
	p.stats.OwnedBytes = owned
	f.ribbon = p
	return nil
}

func (r *Renderer) ribbonInput(pub *mdx.ModelPublication, f *classicFrame, k derivedModelKey, source *modelSourceGPU, world [16]float32, opacity uint8, poseSerial uint64) (mdx.ClassicSampleInput, error) {
	if pub == nil || f.ribbon == nil {
		return mdx.ClassicSampleInput{}, ErrConflict
	}
	m := f.ribbon.models[k]
	if m == nil || m.source != source {
		return mdx.ClassicSampleInput{}, ErrConflict
	}
	i := pub.Info()
	di := source.asset.Ribbon.Info()
	if i.NodeDomain != source.asset.NodeDomain || i.NodeDomain != m.value.NodeDomain {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：共同publication节点域与真实RIBB来源不同", ErrConflict)
	}
	if i.VisibilityDomain != source.asset.VisibilityDomain || i.VisibilityDomain != m.value.VisibilityDomain {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：共同publication可见性域与真实RIBB来源不同", ErrConflict)
	}
	if i.RibbonVisibilityDomain != source.asset.RibbonVisibilityDomain || i.RibbonVisibilityDomain != m.value.RibbonVisibilityDomain {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：共同publication带状可见性域与真实RIBB来源不同", ErrConflict)
	}
	if i.RibbonScalarDomain != source.asset.RibbonScalarDomain || i.RibbonScalarDomain != m.value.RibbonScalarDomain {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：共同publication三标量域与真实RIBB来源不同", ErrConflict)
	}
	if i.RibbonTextureSlotDomain != source.asset.RibbonTextureSlotDomain || i.RibbonTextureSlotDomain != m.value.RibbonTextureSlotDomain {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：共同publication图集槽域与真实RIBB来源不同", ErrConflict)
	}
	if !pub.MatchesSource(di.SourceSHA, di.Format, di.Target) || i.RibbonDefinitionKey != di.Key || i.Key.DocID != r.scene.docID || i.Key.ModelInstanceID != k.id || i.Key.Generation != k.generation || i.Digest != m.value.PublicationDigest || i.DocID != f.ribbon.info.DocID || i.Revision != f.author || i.TerrainOrder != f.terrain.order || i.SimulationRevision != f.simulation || i.SampleSerial != f.sample || i.PosePublishSerial != f.ribbon.info.PosePublishSerial || i.CameraRevision != f.camera {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：RIBB共享publication不是同源同事件", ErrConflict)
	}
	in := pub.ClassicInput(opacity)
	expected := war3World(world)
	if !i.PosePublished || !ribbonFloatBitsEqual(in.InstanceWorld[:], expected[:]) {
		return in, ErrTerrainScopePending
	}
	dependent := di.CameraDependent
	if source.asset.Definition != nil {
		dependent = dependent || source.asset.Definition.Info().CameraDependent
	}
	if source.asset.PRE2 != nil {
		dependent = dependent || source.asset.PRE2.Info().CameraDependent
	}
	if dependent && (i.LastPoseStamp.CameraRevision != r.view.Revision || in.Camera != r.view.NativeCamera) {
		return in, ErrTerrainScopePending
	}
	if source.asset.NodeDomain == mdx.ClassicNodeGameArithmetic {
		pose := pub.NodePose()
		poseInput, err := r.nodePoseInput(pose, f, source, k, false, world, opacity, poseSerial)
		if err != nil {
			return in, err
		}
		if poseSerial != f.ribbon.info.PosePublishSerial || in.NodePose != pose || poseInput.Time.Sequence != in.Time.Sequence || poseInput.Time.FrameMS != in.Time.FrameMS {
			return in, fmt.Errorf("%w：RIBB和节点结果不是同一真实姿态", ErrConflict)
		}
	}
	return in, nil
}

func (r *Renderer) objectRibbonInput(input ModelFrameInput, f *classicFrame, id ObjectID, s *modelSourceGPU) (mdx.ClassicSampleInput, error) {
	if input.ModelPublications == nil {
		return mdx.ClassicSampleInput{}, ErrConflict
	}
	pub, err := input.ModelPublications.ResolveModelPublication(id, s.asset.Key)
	if err != nil {
		return mdx.ClassicSampleInput{}, err
	}
	o := r.scene.objects[id].object
	return r.ribbonInput(pub, f, derivedModelKey{input.RibbonObjectInstances[id], uint64(id.Generation)}, s, o.World, o.Appearance.Opacity, input.PosePublishSerial)
}

func (r *Renderer) appendRibbonModel(f *classicFrame, k derivedModelKey, source modelSourceID) error {
	if f.ribbon == nil {
		return ErrConflict
	}
	m := f.ribbon.models[k]
	if m == nil || (modelSourceID{m.source.asset.Key, m.source.asset.SourceKey}) != source || m.collected {
		return ErrConflict
	}
	if !m.value.SubmitEnabled {
		return nil
	}
	if !f.ribbon.eligible[k] {
		return ErrConflict
	}
	m.collected = true
	for _, d := range m.draws {
		f.stats.Queue24Collected++
		f.ribbon.stats.Collected++
		if !f.culled && len(f.q24) < nativeQueueLimit {
			distance := pre2Distance(d.emitter.PivotWorld, r.view.NativeCamera.Eye)
			f.q24 = append(f.q24, modelRecord24{words: [6]uint32{3, 0, math.Float32bits(distance), d.token, 0, 0}, ribbon: d})
			f.ribbon.stats.Accepted++
		}
	}
	return nil
}

func ribbonDrawHash(d *ribbonDraw, pub [32]byte, domain mdx.RIBBVisibilityDomain, scalar mdx.RIBBScalarDomain, textureSlot mdx.RIBBTextureSlotDomain) AssetKey {
	w := newSnapshotDigest("v3/ribbon-world-word16-u32/draw/1\x00")
	e := d.emitter
	w.bytes(pub[:])
	if domain == mdx.RIBBVisibilityGame {
		w.bytes([]byte("ribb-visibility/1\x00"))
		w.u32(uint32(domain))
	}
	if scalar == mdx.RIBBScalarGame {
		w.bytes([]byte("ribb-scalars/1\x00"))
		w.u32(uint32(scalar))
	}
	if textureSlot == mdx.RIBBTextureSlotGame {
		w.bytes([]byte("ribb-texture-slot/1\x00"))
		w.u32(uint32(textureSlot))
	}
	w.bytes(e.DefinitionKey[:])
	w.u64(e.ModelInstanceID)
	w.u64(e.Generation)
	for _, n := range []uint32{e.SourceOrdinal, e.NodeIndex, e.PackedARGB, e.RuntimeFlags, e.Capacity, e.Head, e.Tail, e.VertexCount, e.IndexCount} {
		w.u32(n)
	}
	w.u64(e.PublishSerial)
	for _, v := range e.PivotWorld {
		w.f32(v)
	}
	w.bytes(d.source.asset.Key[:])
	w.bytes(d.source.asset.SourceKey[:])
	w.bytes(d.source.asset.RuntimeSourceKey[:])
	for _, l := range d.layers {
		w.u32(l.source.SourceLayer)
		w.u32(l.source.Layer.Shading)
		w.u32(l.binding.ReplaceableID)
		w.bytes(l.binding.Binding.Texture[:])
		w.bytes(l.binding.Binding.SourceKey[:])
		w.u32(l.binding.Binding.TextureID)
		w.u32(l.binding.Binding.NativeSamplerFlags)
		b := l.descriptor.bytes()
		w.bytes(b[:])
	}
	for _, v := range d.vertices {
		for _, x := range v.Position {
			w.f32(x)
		}
		for _, x := range v.UV0 {
			w.f32(x)
		}
	}
	for _, n := range d.indices {
		w.u32(n)
	}
	return w.finish()
}

func (r *Renderer) finishRibbonFrame(f *classicFrame, tokens modelTokens) error {
	if f.ribbon == nil {
		return nil
	}
	p := f.ribbon
	w := newSnapshotDigest("v3/ribbon-completed-packet/word16-u32/1\x00")
	w.bytes(p.info.Digest[:])
	w.bytes(p.info.ClockDigest[:])
	w.bytes(f.uniform)
	for _, k := range p.order {
		m := p.models[k]
		if p.eligible[k] && !m.collected {
			return ErrConflict
		}
		w.u64(k.id)
		w.u64(k.generation)
		w.bytes(m.value.PublicationDigest[:])
		if m.value.NodeDomain != mdx.ClassicNodeLegacy {
			w.bytes([]byte("node-arithmetic/1"))
			w.u32(uint32(m.value.NodeDomain))
		}
		w.flag(m.collected)
		for _, d := range m.draws {
			for li := range d.layers {
				l := &d.layers[li]
				token, ok := tokens.textures[l.binding.Binding.SourceKey]
				if !ok || token == 0 {
					return fmt.Errorf("%w：RIBB完整层缺少本帧候选纹理令牌", ErrConflict)
				}
				l.descriptor = layerDescriptor(l.source.Layer, token, 255)
			}
			d.hash = ribbonDrawHash(d, m.value.PublicationDigest, m.value.RibbonVisibilityDomain, m.value.RibbonScalarDomain, m.value.RibbonTextureSlotDomain)
			w.bytes(d.hash[:])
		}
	}
	for _, q := range f.q24 {
		b := q.bytes()
		w.bytes(b[:])
		if d := q.ribbon; d != nil {
			w.bytes(d.hash[:])
			if len(d.indices) != 0 {
				p.stats.NonEmptyStrips++
				p.stats.LayerRuns += uint64(len(d.layers))
				p.stats.Vertices += uint64(len(d.vertices))
				p.stats.WordIndices += uint64(len(d.indices))
			}
		}
	}
	p.stats.Truncated = p.stats.Collected - p.stats.Accepted
	p.hash = w.finish()
	return nil
}
