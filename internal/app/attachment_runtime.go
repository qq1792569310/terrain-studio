package app

import (
	"errors"
	"math"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type attachmentParent struct {
	ordinary          bool
	object            render.ObjectID
	model, generation uint64
}
type attachmentKey struct {
	parent  attachmentParent
	ordinal uint32
}
type attachmentInstance struct {
	model      effectModel
	anchor     playbackAnchor
	appearance render.ModelAppearance
	time       mdx.ClassicTime
	visibility float32
	drawn      bool
}

// 固定值页只观察已接纳的真实实例，不授作者控制或GPU呈现资格。
type AttachmentObservation struct {
	ParentKind                              string
	ParentHandle                            editdoc.Handle
	ParentModelInstanceID, ParentGeneration uint64
	SourceOrdinal                           uint32
	ModelInstanceID, Generation             uint64
	Asset                                   render.AssetKey
	SourceKey                               render.LogicalSourceKey
	World                                   [16]float32
	Sequence, FrameMS                       int32
	GlobalElapsedMS                         uint32
	Visibility                              float32
	Opacity                                 uint8
	Drawn                                   bool
}

func orderedAttachmentKeys(instances map[attachmentKey]attachmentInstance) []attachmentKey {
	keys := make([]attachmentKey, 0, len(instances))
	for key := range instances {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(a, b int) bool {
		return instances[keys[a]].model.key.ModelInstanceID < instances[keys[b]].model.key.ModelInstanceID
	})
	return keys
}

func derivedAttachmentParent(model effectModel) attachmentParent {
	return attachmentParent{model: model.key.ModelInstanceID, generation: model.key.Generation}
}

func (r *ProcessRuntime) attachmentConstructionAssets(d *effectDocument, roots []render.ModelAsset) ([]render.ModelAsset, func(), error) {
	var count uint64
	var walk func(render.ModelAsset) error
	walk = func(asset render.ModelAsset) error {
		for _, binding := range asset.AttachmentModels {
			child, err := d.modelAsset(playbackAsset{binding.Asset, binding.SourceKey})
			if err != nil {
				return err
			}
			count, err = terrainMemoryBytes(terrainMemoryPart{1, count}, terrainMemoryPart{1, 1})
			if err != nil {
				return err
			}
			if err = walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	for _, root := range roots {
		if err := walk(root); err != nil {
			return nil, nil, err
		}
	}
	if count == 0 {
		return roots, func() {}, nil
	}
	bytes, err := terrainMemoryBytes(terrainMemoryPart{uint64(len(roots)) + count, uint64(unsafe.Sizeof(render.ModelAsset{})) + 256})
	if err != nil {
		return nil, nil, err
	}
	release, err := r.holdEffectWorkspace(bytes)
	if err != nil {
		return nil, nil, err
	}
	out := make([]render.ModelAsset, len(roots), len(roots)+int(count))
	copy(out, roots)
	var appendChildren func(render.ModelAsset)
	appendChildren = func(asset render.ModelAsset) {
		for _, binding := range asset.AttachmentModels {
			child := d.assets[playbackAsset{binding.Asset, binding.SourceKey}]
			out = append(out, child)
			appendChildren(child)
		}
	}
	for _, root := range roots {
		appendChildren(root)
	}
	return out, release, nil
}

// 子树构造在原CRT事务中，旧无附件根的构造与随机顺序完全先行。
func (r *ProcessRuntime) syncAttachments(system *mdx.PRE2System, directory map[render.LogicalSourceKey]effectPrototype, nextPrototype, nextModel *uint64, d *effectDocument, objects map[render.ObjectID]effectModel, chunks map[uint32][]effectModel, tx *kkwerand.Transaction) (map[attachmentKey]attachmentInstance, error) {
	var count uint64
	var countChildren func(playbackAsset) error
	countChildren = func(key playbackAsset) error {
		for _, binding := range d.assets[key].AttachmentModels {
			var err error
			count, err = terrainMemoryBytes(terrainMemoryPart{1, count}, terrainMemoryPart{1, 1})
			if err != nil {
				return err
			}
			if err = countChildren(playbackAsset{binding.Asset, binding.SourceKey}); err != nil {
				return err
			}
		}
		return nil
	}
	for _, m := range objects {
		if err := countChildren(m.asset); err != nil {
			return nil, err
		}
	}
	for _, list := range chunks {
		for _, m := range list {
			if err := countChildren(m.asset); err != nil {
				return nil, err
			}
		}
	}
	if count == 0 && len(d.attachments) == 0 {
		return nil, nil
	}
	bytes, err := terrainMemoryBytes(terrainMemoryPart{count, uint64(unsafe.Sizeof(attachmentKey{})) + uint64(unsafe.Sizeof(attachmentInstance{})) + 256})
	if err != nil {
		return nil, err
	}
	if _, err = r.metadataQuote(d, bytes); err != nil {
		return nil, err
	}
	next := make(map[attachmentKey]attachmentInstance, int(count))
	var build func(attachmentParent, effectModel) error
	build = func(parent attachmentParent, root effectModel) error {
		for _, binding := range d.assets[root.asset].AttachmentModels {
			key := attachmentKey{parent, binding.SourceOrdinal}
			assetKey := playbackAsset{binding.Asset, binding.SourceKey}
			instance, exists := d.attachments[key]
			if !exists || instance.model.asset != assetKey {
				asset, err := d.modelAsset(assetKey)
				if err != nil {
					return err
				}
				model, err := r.construct(system, directory, nextPrototype, nextModel, d.docID, 1, asset, root.world, tx)
				if err != nil {
					return err
				}
				metadata, _, err := modelPlaybackDefinition(asset)
				if err != nil {
					return err
				}
				sequence, err := sequenceByID(metadata, metadata.defaultSequence)
				if err != nil {
					return err
				}
				model.sequence, model.sequenceStart = metadata.defaultSequence, sequence.Start
				instance = attachmentInstance{model: model}
			}
			next[key] = instance
			if err := build(derivedAttachmentParent(instance.model), instance.model); err != nil {
				return err
			}
		}
		return nil
	}
	for _, id := range orderedEffectObjects(objects) {
		if err = build(attachmentParent{ordinary: true, object: id}, objects[id]); err != nil {
			return nil, err
		}
	}
	for _, index := range orderedShoreChunks(chunks) {
		for _, root := range chunks[index] {
			if err = build(derivedAttachmentParent(root), root); err != nil {
				return nil, err
			}
		}
	}
	for _, key := range orderedAttachmentKeys(d.attachments) {
		old := d.attachments[key]
		current, exists := next[key]
		if (!exists || current.model.key != old.model.key) && old.model.definition != nil {
			if err = system.RetireInstance(old.model.key); err != nil {
				return nil, err
			}
		}
	}
	return next, nil
}

func (d *effectDocument) attachmentSampleQuote() (uint64, uint64, error) {
	var bytes, workspace, work uint64
	add := func(asset render.ModelAsset) error {
		if asset.Attachments == nil {
			return nil
		}
		result, scratch, steps, err := asset.Attachments.SampleQuote()
		if err != nil {
			return err
		}
		workspace = max(workspace, scratch)
		bytes, err = terrainMemoryBytes(terrainMemoryPart{1, bytes}, terrainMemoryPart{1, result})
		if err == nil {
			work, err = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{1, steps})
		}
		return err
	}
	for _, root := range d.objects {
		if err := add(d.assets[root.asset]); err != nil {
			return 0, 0, err
		}
	}
	for _, roots := range d.chunks {
		for _, root := range roots {
			if err := add(d.assets[root.asset]); err != nil {
				return 0, 0, err
			}
		}
	}
	for _, instance := range d.attachments {
		if err := add(d.assets[instance.model.asset]); err != nil {
			return 0, 0, err
		}
	}
	bytes, err := terrainMemoryBytes(terrainMemoryPart{1, bytes}, terrainMemoryPart{1, workspace}, terrainMemoryPart{uint64(len(d.attachments)), uint64(unsafe.Sizeof(attachmentKey{})) + uint64(unsafe.Sizeof(attachmentInstance{})) + uint64(unsafe.Sizeof(render.DerivedModelFrame{})) + 256})
	return bytes, work, err
}

func attachmentWorld(source mdx.ClassicMatrix48) [16]float32 {
	return [16]float32{source[0], source[1], source[2], 0, source[3], source[4], source[5], 0, source[6], source[7], source[8], 0, source[9], source[10], source[11], 1}
}

func attachmentAppearance(parent render.ModelAppearance, world [16]float32, visibility float32) (render.ModelAppearance, error) {
	if math.IsNaN(float64(visibility)) || math.IsInf(float64(visibility), 0) {
		return render.ModelAppearance{}, errors.New("附件KATV实际采样非有限")
	}
	parent.Opacity = byte(float32(parent.Opacity) * max(float32(0), min(float32(1), visibility)))
	for n := range 3 {
		base := n * 4
		parent.EffectiveScale[n] = float32(math.Sqrt(float64(world[base]*world[base] + world[base+1]*world[base+1] + world[base+2]*world[base+2])))
	}
	return parent, nil
}

// 父结果已由旧两循环准备；只在其后追加附件DFS，不改变旧发布/RNG顺序。
func (d *effectDocument) prepareAttachments(system *mdx.PRE2System, plan *ribbonFrameContext, clock *playbackClock, objects map[render.ObjectID]effectModel, chunks map[uint32][]effectModel, derived []render.DerivedModelFrame, stamp mdx.RibbonFrameStamp, camera mdx.ClassicCamera, frozen bool) (map[attachmentKey]attachmentInstance, []render.DerivedModelFrame, []AttachmentObservation, error) {
	if len(d.attachments) == 0 {
		return nil, derived, nil, nil
	}
	next := make(map[attachmentKey]attachmentInstance, len(d.attachments))
	observations := make([]AttachmentObservation, 0, min(8, len(d.attachments)))
	var walk func(attachmentParent, effectModel, bool, bool) error
	walk = func(parent attachmentParent, root effectModel, visible, pose bool) error {
		asset := d.assets[root.asset]
		if asset.Attachments == nil {
			return nil
		}
		var samples []mdx.AttachmentSample
		if pose {
			// 带RIBB的父姿态由本帧ribbon发布产生，与prepareDerivedNodes同源。
			result := root.nodeResult
			if root.ribbon != nil {
				result = root.publication.NodePose()
			}
			var err error
			samples, err = asset.Attachments.Sample(result)
			if err != nil {
				return err
			}
		}
		for _, binding := range asset.AttachmentModels {
			key := attachmentKey{parent, binding.SourceOrdinal}
			instance, ok := d.attachments[key]
			if !ok {
				return errors.New("附件冷绑定缺少同代运行实例")
			}
			model := instance.model
			childAsset := d.assets[model.asset]
			if pose {
				if int(binding.SourceOrdinal) >= len(samples) || samples[binding.SourceOrdinal].Ordinal != binding.SourceOrdinal {
					return errors.New("附件源ordinal与采样目录不符")
				}
				sample := samples[binding.SourceOrdinal]
				model.world = attachmentWorld(sample.World)
				appearance, err := attachmentAppearance(root.appearance, war3ModelWorld(model.world), sample.Visibility)
				if err != nil {
					return err
				}
				if appearance.Opacity != instance.appearance.Opacity {
					model.scalarF = false
				}
				model.appearance, instance.appearance, instance.visibility = appearance, appearance, sample.Visibility
				instance.drawn = visible && root.appearance.Opacity != 0 && appearance.Opacity != 0 && sample.Visibility > 0
				if instance.anchor.asset == (playbackAsset{}) {
					instance.anchor = playbackAnchor{asset: model.asset, sequence: model.sequence, frame: model.sequenceStart, timeline: clock.timelineMS()}
				}
				modelTime, err := resolveAnchor(instance.anchor, clock.assets[model.asset], clock.timelineMS(), clock.globalMS())
				if err != nil {
					return err
				}
				if model.ribbon != nil {
					if err = plan.publish(&model, camera, true); err != nil {
						return err
					}
					modelTime = model.publication.ClassicInput(appearance.Opacity).Time
				}
				if err = d.prepareDerivedNodes(&model, modelTime, stamp, camera, clock.ribbonGlobalRevision); err != nil {
					return err
				}
				if model.ribbon == nil {
					if err = publishEffectModel(system, &model, childAsset, modelTime, camera, frozen); err != nil {
						return err
					}
				}
				if err = d.prepareDerivedScalar(&model, modelTime, stamp.PosePublishSerial, appearance.Opacity); err != nil {
					return err
				}
				instance.time = modelTime
			} else {
				instance.drawn = false
				if err := plan.publish(&model, camera, false); err != nil {
					return err
				}
			}
			instance.model = model
			next[key] = instance
			if instance.drawn {
				derived = append(derived, render.DerivedModelFrame{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation, Asset: model.asset.key, SourceKey: model.asset.source, World: war3ModelWorld(model.world), Appearance: instance.appearance, Time: instance.time, DrawOrdinal: uint32(len(derived)), Publication: model.publication, ScalarResult: model.scalarResult, NodePose: model.nodeResult})
			}
			if len(observations) < 8 {
				observation := attachmentObservation(key, instance)
				observations = append(observations, observation)
			}
			if err := walk(derivedAttachmentParent(model), model, instance.drawn, pose); err != nil {
				return err
			}
		}
		return nil
	}
	for _, id := range orderedEffectObjects(objects) {
		root := objects[id]
		if err := walk(attachmentParent{ordinary: true, object: id}, root, root.appearance.Opacity != 0, true); err != nil {
			return nil, nil, nil, err
		}
	}
	visibleRoots := make(map[uint64]bool, len(derived))
	for _, model := range derived {
		visibleRoots[model.ModelInstanceID] = true
	}
	for _, index := range orderedShoreChunks(chunks) {
		pose := true
		if d.schedule != nil && d.schedule.Scheduled() {
			state, err := d.schedule.ScheduleChunk(cliffChunk(index))
			if err != nil {
				return nil, nil, nil, err
			}
			pose = state.Flags&1 != 0
		}
		for _, root := range chunks[index] {
			if err := walk(derivedAttachmentParent(root), root, visibleRoots[root.key.ModelInstanceID], pose); err != nil {
				return nil, nil, nil, err
			}
		}
	}
	return next, derived, observations, nil
}

func attachmentObservation(key attachmentKey, instance attachmentInstance) AttachmentObservation {
	model := instance.model
	out := AttachmentObservation{ParentKind: "derived", ParentModelInstanceID: key.parent.model, ParentGeneration: key.parent.generation, SourceOrdinal: key.ordinal, ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation, Asset: model.asset.key, SourceKey: model.asset.source, World: war3ModelWorld(model.world), Sequence: instance.time.Sequence, FrameMS: instance.time.FrameMS, GlobalElapsedMS: instance.time.GlobalElapsedMS, Visibility: instance.visibility, Opacity: instance.appearance.Opacity, Drawn: instance.drawn}
	if key.parent.ordinary {
		out.ParentKind = "ordinary"
		out.ParentHandle = editdoc.Handle{Slot: key.parent.object.Slot, Generation: key.parent.object.Generation}
	}
	return out
}

func attachmentSnapshot(status *EffectSnapshot, instances map[attachmentKey]attachmentInstance, samples []AttachmentObservation) {
	status.AttachmentInstances = uint64(len(instances))
	status.DrawnAttachmentInstances = 0
	status.AttachmentSamples = [8]AttachmentObservation{}
	status.AttachmentSampleCount = uint32(len(samples))
	status.AttachmentSamplesTruncated = len(instances) > len(samples)
	copy(status.AttachmentSamples[:], samples)
	for _, instance := range instances {
		if instance.drawn {
			status.DrawnAttachmentInstances++
		}
	}
}
