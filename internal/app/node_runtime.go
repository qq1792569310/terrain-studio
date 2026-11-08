package app

import (
	"errors"
	"sort"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type nodePoseBinding struct {
	asset  playbackAsset
	result *mdx.NodePoseResult
}

type frozenNodePoses map[render.ObjectID]nodePoseBinding

// 两个只读结果视图只共享身份索引，独立结果列不会互相延长旧结果的持有期。
type ordinaryResultIndex struct {
	objects map[render.ObjectID]int
	slots   []ordinaryResultSlot
	sources []ordinaryResultSource
}

type ordinaryResultSlot struct {
	id     render.ObjectID
	source uint32
}

// 每源只借不可变定义，不持ModelAsset、实例状态或结果根。
type ordinaryResultSource struct {
	asset                 playbackAsset
	node                  *mdx.NodePoseDefinition
	scalar                *mdx.ClassicDefinition
	scalarKey             mdx.ClassicDefinitionKey
	nodeDomain            mdx.ClassicNodeDomain
	ribbon                bool
	lights                *mdx.LocalLightDefinition
	events                bool
	preview               bool
	pre2                  bool
	ribbonPreviewInterval uint32
}

func ordinarySourceFor(asset render.ModelAsset, key playbackAsset) ordinaryResultSource {
	entry := ordinaryResultSource{asset: key, node: gameNodeDefinition(asset), scalar: gameScalarDefinition(asset), nodeDomain: asset.NodeDomain, ribbon: asset.Ribbon != nil, lights: asset.Lights, events: asset.Events != nil && len(asset.EventResources) != 0, pre2: asset.PRE2 != nil}
	if entry.node != nil && entry.lights == nil && len(asset.AttachmentModels) == 0 && len(asset.PREMModels) == 0 {
		entry.preview = !entry.ribbon && !entry.events
		if entry.ribbon && len(asset.EventResources) == 0 {
			entry.ribbonPreviewInterval = ribbonPreviewInterval(asset.Ribbon)
		}
	}
	if entry.scalar != nil {
		entry.scalarKey = entry.scalar.Info().Key
	}
	return entry
}

// 只在冷构造或作者成员／来源变化时从临时目录形成冻结布局，热帧不经过map。
func (d *effectDocument) scalarTableFor(values map[render.ObjectID]scalarObjectState) scalarObjectTable {
	if len(values) == 0 {
		return scalarObjectTable{}
	}
	index := &ordinaryResultIndex{objects: make(map[render.ObjectID]int, len(values)), slots: make([]ordinaryResultSlot, len(values)), sources: make([]ordinaryResultSource, 0, min(len(values), len(d.assets)))}
	at := 0
	for id := range values {
		index.slots[at].id = id
		at++
	}
	sort.Slice(index.slots, func(i, j int) bool {
		a, b := index.slots[i].id, index.slots[j].id
		if a.Slot != b.Slot {
			return a.Slot < b.Slot
		}
		return a.Generation < b.Generation
	})
	table := scalarObjectTable{index: index, states: make([]scalarObjectState, len(values))}
	sources := make(map[playbackAsset]uint32, cap(index.sources))
	for at := range index.slots {
		slot := &index.slots[at]
		state := values[slot.id]
		source, exists := sources[state.asset]
		if !exists {
			source = uint32(len(index.sources))
			sources[state.asset] = source
			index.sources = append(index.sources, ordinarySourceFor(d.assets[state.asset], state.asset))
		}
		slot.source = source
		index.objects[slot.id], table.states[at] = at, state
	}
	return table
}

type frozenNodePoseView struct {
	index   *ordinaryResultIndex
	results []*mdx.NodePoseResult
	stamp   mdx.RibbonFrameStamp
}

func (v frozenNodePoseView) ResolveNodePoseResult(id render.ObjectID, asset render.AssetKey, source render.LogicalSourceKey) (*mdx.NodePoseResult, error) {
	if v.index != nil {
		if at, ok := v.index.objects[id]; ok && v.index.sources[v.index.slots[at].source].asset == (playbackAsset{asset, source}) && v.results[at] != nil {
			result := v.results[at]
			if result.PublishedAt(v.stamp.SampleSerial, v.stamp.PosePublishSerial) {
				return result, nil
			}
			return result.Reframe(v.stamp)
		}
	}
	return nil, errors.New("节点结果对象代次或完整来源已过期")
}

func (v frozenNodePoses) ResolveNodePoseResult(id render.ObjectID, asset render.AssetKey, source render.LogicalSourceKey) (*mdx.NodePoseResult, error) {
	b, ok := v[id]
	if !ok || b.asset != (playbackAsset{asset, source}) || b.result == nil {
		return nil, errors.New("节点结果对象代次或完整来源已过期")
	}
	return b.result, nil
}

func gameNodeDefinition(asset render.ModelAsset) *mdx.NodePoseDefinition {
	if asset.NodeDomain == mdx.ClassicNodeGameArithmetic {
		return asset.NodePose
	}
	return nil
}

func prepareNodePose(definition *mdx.NodePoseDefinition, before *mdx.NodeHintState, input mdx.NodePosePrepareInput) (*mdx.NodeHintState, *mdx.NodePoseResult, error) {
	var err error
	if before == nil {
		before, err = definition.NewState()
		if err != nil {
			return nil, nil, err
		}
	}
	return definition.Prepare(before, input)
}

// 普通无RIBB姿态在FX与Classic分流前只求一次，目录仍是原有普通实例目录。
func (d *effectDocument) prepareOrdinaryNodes(clock *playbackClock, times frozenModelTimes, bindings *ordinaryFrameBindings, stamp mdx.RibbonFrameStamp, camera mdx.ClassicCamera, absoluteMS uint32, frozen bool, culled doodadCullSelection) (scalarObjectTable, error) {
	// 候选拥有独立值列，旧列与hint只读；成功整帧接纳前不会替换活表。
	index := d.scalarObjects.index
	out := scalarObjectTable{index: index, states: make([]scalarObjectState, len(d.scalarObjects.states))}
	var batch mdx.NodePoseSampleBatch
	err := parallelFrameRange(len(out.states), func(i int) error {
		slot := index.slots[i]
		id := slot.id
		before := d.scalarObjects.states[i]
		before.deferred = false
		source := &index.sources[slot.source]
		definition := source.node
		if definition != nil && !source.ribbon {
			row := &bindings.byOrdinary[i]
			if !row.anchorMatches || !row.sourceMatches {
				return errors.New("普通节点目录与同代播放来源不符")
			}
			anchor := row.anchor
			historyAnchor := ordinaryAnchorFor(anchor)
			sameClock := before.anchor == historyAnchor && before.globalRevision == clock.ribbonGlobalRevision
			preF := before.nodeF && sameClock
			hidden := culled != nil && culled.Contains(id)
			if source.preview && preF && before.nodeResult != nil && !before.previewDirty && !frozen && hidden && !previewBucketChanged(id, absoluteMS, before.previewMS, ordinaryPreviewIntervalMS) {
				deferPose := true
				if source.pre2 {
					deferPose = false
					if row.effectSlot >= 0 {
						model := &d.objects.values[row.effectSlot]
						deferPose = model.asset == before.asset && !model.first && model.pre2VisibilityF && effectPlaybackMatches(model, anchor, clock.ribbonGlobalRevision) && !previewBucketChanged(id, absoluteMS, uint32(model.previousMS), ordinaryPreviewIntervalMS)
					}
				}
				if deferPose {
					if err := before.nodeResult.ValidateReframe(stamp); err != nil {
						return err
					}
					// 延期保实际采样结果，冻结视图按读取生成当前帧头。
					before.deferred = true
					out.states[i] = before
					return nil
				}
			}
			modelTime, err := times.resolveAnchoredTime(anchor)
			if err != nil {
				return err
			}
			if before.nodeStatic && preF && before.nodeResult != nil && before.nodeResult.EffectsOnly() == hidden {
				before.nodeResult, err = before.nodeResult.ReuseStatic(stamp, modelTime, camera)
			} else {
				before.nodeState, before.nodeResult, err = batch.Prepare(definition, before.nodeState, mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: d.docID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}, Ordinary: true, EffectsOnly: hidden, NodeDomain: source.nodeDomain, Time: modelTime, InstanceWorld: before.world, Camera: camera, PreF: preF, Previous: before.nodeResult})
			}
			if err != nil {
				return err
			}
			// 标量随后沿同一候选复用本次Time和锚判断，首帧的false不能被置为true。
			if !sameClock {
				before.plainF = false
			}
			before.anchor, before.globalRevision = historyAnchor, clock.ribbonGlobalRevision
			before.nodeF = true
			before.previewMS = absoluteMS
		}
		before.previewDirty = false
		out.states[i] = before
		return nil
	})
	if err != nil {
		return scalarObjectTable{}, err
	}
	return out, nil
}

func (d *effectDocument) prepareDerivedNodes(model *effectModel, modelTime mdx.ClassicTime, stamp mdx.RibbonFrameStamp, camera mdx.ClassicCamera, globalRevision uint64) error {
	asset := d.assets[model.asset]
	definition := gameNodeDefinition(asset)
	if definition == nil {
		return nil
	}
	if model.ribbon != nil {
		model.nodeResult = model.publication.NodePose()
		return nil
	}
	var err error
	model.nodeState, model.nodeResult, err = prepareNodePose(definition, model.nodeState, mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: model.key.DocID, ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation}, NodeDomain: asset.NodeDomain, Time: modelTime, InstanceWorld: model.world, Camera: camera, PreF: model.nodeF && model.nodeGlobalRevision == globalRevision})
	if err == nil {
		model.nodeF, model.nodeGlobalRevision = true, globalRevision
	}
	return err
}

func freezeOrdinaryResults(table scalarObjectTable, stamp mdx.RibbonFrameStamp) (frozenScalarView, frozenNodePoseView) {
	// 身份索引只在作者提交后重建；每帧两列独立冻结，不持有可写状态或彼此的结果。
	index := table.index
	scalars := frozenScalarView{index: index, results: make([]*mdx.ClassicScalarResult, len(table.states)), poseSerials: make([]uint64, len(table.states))}
	nodes := frozenNodePoseView{index: index, results: make([]*mdx.NodePoseResult, len(table.states)), stamp: stamp}
	for at, state := range table.states {
		if index.sources[index.slots[at].source].scalar != nil {
			scalars.results[at] = state.result
			scalars.poseSerials[at] = state.poseSerial
		}
		nodes.results[at] = state.nodeResult
	}
	return scalars, nodes
}

func (d *effectDocument) reframeNodePoses(objects effectObjectTable, stamp mdx.RibbonFrameStamp) (frozenNodePoseView, error) {
	index := d.scalarObjects.index
	results := frozenNodePoseView{index: index, results: make([]*mdx.NodePoseResult, len(d.scalarObjects.states)), stamp: stamp}
	for at, state := range d.scalarObjects.states {
		if state.nodeResult == nil {
			continue
		}
		result := state.nodeResult
		slot := index.slots[at]
		if index.sources[slot.source].ribbon {
			result = objects.get(slot.id).publication.NodePose()
		} else if err := result.ValidateReframe(stamp); err != nil {
			return frozenNodePoseView{}, err
		}
		results.results[at] = result
	}
	return results, nil
}

func (d *effectDocument) nodeFrameWork() (uint64, error) {
	var work uint64
	quote := func(definition *mdx.NodePoseDefinition, count [2]uint64) error {
		q, err := definition.Quote()
		if err != nil {
			return err
		}
		info := definition.Info()
		work, err = modelWork(modelWorkPart{1, work}, modelWorkPart{count[0] + count[1], q.WorkStepsUpper}, modelWorkPart{count[1], 1 + uint64(info.Type0Count) + uint64(info.Type3Count)})
		return err
	}
	counts := make(map[playbackAsset][2]uint64)
	add := func(asset playbackAsset, cold bool) {
		c := counts[asset]
		if cold {
			c[1]++
		} else {
			c[0]++
		}
		counts[asset] = c
	}
	for index, models := range d.chunks {
		if d.schedule != nil && d.schedule.Scheduled() {
			state, err := d.schedule.ScheduleChunk(cliffChunk(index))
			if err != nil {
				return 0, err
			}
			if state.Flags&1 == 0 {
				continue
			}
		}
		for _, model := range models {
			add(model.asset, model.nodeState == nil)
		}
	}
	for _, instance := range d.attachments {
		add(instance.model.asset, instance.model.nodeState == nil)
	}
	if err := d.visitDerivedChildren(true, func(m effectModel) error { add(m.asset, m.nodeState == nil); return nil }); err != nil {
		return 0, err
	}
	if index := d.scalarObjects.index; index != nil {
		ordinaryCounts := make([][2]uint64, len(index.sources))
		for at := range d.scalarObjects.states {
			count := &ordinaryCounts[index.slots[at].source]
			if d.scalarObjects.states[at].nodeState == nil {
				count[1]++
			} else {
				count[0]++
			}
		}
		for at, count := range ordinaryCounts {
			source := &index.sources[at]
			if source.node != nil && !source.ribbon {
				if err := quote(source.node, count); err != nil {
					return 0, err
				}
			}
		}
	}
	for key, count := range counts {
		asset := d.assets[key]
		definition := gameNodeDefinition(asset)
		if definition == nil || asset.Ribbon != nil {
			continue
		}
		if err := quote(definition, count); err != nil {
			return 0, err
		}
	}
	return work, nil
}
