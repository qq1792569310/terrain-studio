package app

import (
	"errors"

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
	assets  []playbackAsset
}

type frozenNodePoseView struct {
	index   *ordinaryResultIndex
	results []*mdx.NodePoseResult
}

func (v frozenNodePoseView) ResolveNodePoseResult(id render.ObjectID, asset render.AssetKey, source render.LogicalSourceKey) (*mdx.NodePoseResult, error) {
	if v.index != nil {
		if at, ok := v.index.objects[id]; ok && v.index.assets[at] == (playbackAsset{asset, source}) && v.results[at] != nil {
			return v.results[at], nil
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
func (d *effectDocument) prepareOrdinaryNodes(clock *playbackClock, times frozenModelTimes, stamp mdx.RibbonFrameStamp, camera mdx.ClassicCamera) (map[render.ObjectID]scalarObjectState, error) {
	// 各实例只读共享目录、只写自己的槽；目录map在串行合并时建立。槽取自帧内复用池。
	scratch := takeFrameScratch()
	defer scratch.release()
	ids := scratch.ids
	for id := range d.scalarObjects {
		ids = append(ids, id)
	}
	scratch.ids = ids
	scratch.states = frameSlots(scratch.states, len(ids))
	out := scratch.states
	err := parallelFrameRange(len(ids), func(i int) error {
		id := ids[i]
		before := d.scalarObjects[id]
		asset := d.assets[before.asset]
		definition := gameNodeDefinition(asset)
		if definition != nil && asset.Ribbon == nil {
			anchor, ok := clock.objects[id]
			if !ok || anchor.asset != before.asset {
				return errors.New("普通节点目录与同代播放来源不符")
			}
			modelTime, err := times.ResolveClassicTime(id, before.asset.key)
			if err != nil {
				return err
			}
			preF := before.nodeF && before.anchor == anchor && before.globalRevision == clock.ribbonGlobalRevision
			if before.nodeStatic && preF && before.nodeResult != nil {
				before.nodeResult, err = before.nodeResult.ReuseStatic(stamp, modelTime, camera)
			} else {
				before.nodeState, before.nodeResult, err = prepareNodePose(definition, before.nodeState, mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: d.docID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}, Ordinary: true, NodeDomain: asset.NodeDomain, Time: modelTime, InstanceWorld: before.world, Camera: camera, PreF: preF, Previous: before.nodeResult})
			}
			if err != nil {
				return err
			}
			before.nodeF = true
		}
		out[i] = before
		return nil
	})
	if err != nil {
		return nil, err
	}
	states := make(map[render.ObjectID]scalarObjectState, len(ids))
	for i, id := range ids {
		states[id] = out[i]
	}
	return states, nil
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

func (d *effectDocument) freezeOrdinaryResults(scalarReadout map[render.ObjectID]ScalarObservation) (frozenScalarView, frozenNodePoseView) {
	index := d.ordinaryIndex
	if index == nil {
		index = &ordinaryResultIndex{objects: make(map[render.ObjectID]int, len(d.scalarObjects)), assets: make([]playbackAsset, len(d.scalarObjects))}
		at := 0
		for id, state := range d.scalarObjects {
			index.objects[id], index.assets[at] = at, state.asset
			at++
		}
		d.ordinaryIndex = index
	}
	// 身份索引只在作者提交后重建；每帧两列独立冻结，不持有可写状态或彼此的结果。
	scalars := frozenScalarView{index: index, results: make([]*mdx.ClassicScalarResult, len(index.assets))}
	nodes := frozenNodePoseView{index: index, results: make([]*mdx.NodePoseResult, len(index.assets))}
	for id, at := range index.objects {
		state := d.scalarObjects[id]
		if _, published := scalarReadout[id]; published {
			scalars.results[at] = state.result
		}
		nodes.results[at] = state.nodeResult
	}
	return scalars, nodes
}

func (d *effectDocument) reframeNodePoses(objects map[render.ObjectID]effectModel, stamp mdx.RibbonFrameStamp) (frozenNodePoses, error) {
	results := make(frozenNodePoses, len(d.scalarObjects))
	for id, state := range d.scalarObjects {
		if state.nodeResult == nil {
			continue
		}
		result := state.nodeResult
		if d.assets[state.asset].Ribbon != nil {
			result = objects[id].publication.NodePose()
		} else {
			var err error
			result, err = result.Reframe(stamp)
			if err != nil {
				return nil, err
			}
		}
		results[id] = nodePoseBinding{state.asset, result}
	}
	return results, nil
}

func (d *effectDocument) nodeFrameWork() (uint64, error) {
	var work uint64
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
	for _, object := range d.scalarObjects {
		add(object.asset, object.nodeState == nil)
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
	for key, count := range counts {
		asset := d.assets[key]
		definition := gameNodeDefinition(asset)
		if definition == nil || asset.Ribbon != nil {
			continue
		}
		q, err := definition.Quote()
		if err != nil {
			return 0, err
		}
		work, err = modelWork(modelWorkPart{1, work}, modelWorkPart{count[0] + count[1], q.WorkStepsUpper}, modelWorkPart{count[1], 1 + uint64(definition.Info().Type0Count) + uint64(definition.Info().Type3Count)})
		if err != nil {
			return 0, err
		}
	}
	return work, nil
}
