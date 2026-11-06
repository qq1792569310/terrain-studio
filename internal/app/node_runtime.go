package app

import (
	"errors"
	"unsafe"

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
			before.nodeState, before.nodeResult, err = prepareNodePose(definition, before.nodeState, mdx.NodePosePrepareInput{Stamp: stamp, Key: mdx.RibbonModelKey{DocID: d.docID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}, Ordinary: true, NodeDomain: asset.NodeDomain, Time: modelTime, InstanceWorld: before.world, Camera: camera, PreF: preF, Previous: before.nodeResult})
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

func freezeOrdinaryResults(states map[render.ObjectID]scalarObjectState, scalarReadout map[render.ObjectID]ScalarObservation) (frozenScalarView, frozenNodePoseView) {
	index := &ordinaryResultIndex{objects: make(map[render.ObjectID]int, len(states)), assets: make([]playbackAsset, len(states))}
	scalars := frozenScalarView{index: index, results: make([]*mdx.ClassicScalarResult, len(states))}
	nodes := frozenNodePoseView{index: index, results: make([]*mdx.NodePoseResult, len(states))}
	at := 0
	for id, state := range states {
		index.objects[id], index.assets[at] = at, state.asset
		if _, published := scalarReadout[id]; published {
			scalars.results[at] = state.result
		}
		nodes.results[at] = state.nodeResult
		at++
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

func (d *effectDocument) nodeFrameQuote() (uint64, uint64, error) {
	// Prepare逐实例串行，临时工作区取阶段峰值，返回正文仍逐实例累加。
	var bytes, work, workspace uint64
	// warm/cold个同资产实例一次计入：报价按资产只取一次，和与逐实例累加相同（各项非负，溢出判定同）。
	addN := func(asset render.ModelAsset, warm, cold uint64) error {
		definition := gameNodeDefinition(asset)
		if definition == nil || asset.Ribbon != nil {
			return nil
		}
		q, err := definition.Quote()
		if err != nil {
			return err
		}
		workspace = max(workspace, q.WorkspacePeakUpper)
		n := warm + cold
		bytes, err = terrainMemoryBytes(terrainMemoryPart{1, bytes}, terrainMemoryPart{warm + 2*cold, q.StateBytes}, terrainMemoryPart{n, q.ResultBytes}, terrainMemoryPart{n, uint64(unsafe.Sizeof(nodePoseBinding{})) + 256})
		if err == nil {
			// R86f：冷NewState只分配清零的hint数组，按状态字节计步，不再计第二份Prepare上界。
			work, err = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{n, q.WorkStepsUpper}, terrainMemoryPart{cold, q.StateBytes})
		}
		return err
	}
	add := func(asset render.ModelAsset, cold, pose bool) error {
		if !pose {
			return nil
		}
		if cold {
			return addN(asset, 0, 1)
		}
		return addN(asset, 1, 0)
	}
	// 普通实例按资产分组计数后每资产报价一次。
	counts := make(map[playbackAsset][2]uint64)
	for _, object := range d.scalarObjects {
		c := counts[object.asset]
		if object.nodeState == nil {
			c[1]++
		} else {
			c[0]++
		}
		counts[object.asset] = c
	}
	for asset, c := range counts {
		if err := addN(d.assets[asset], c[0], c[1]); err != nil {
			return 0, 0, err
		}
	}
	for index, models := range d.chunks {
		pose := true
		if d.schedule != nil && d.schedule.Scheduled() {
			state, err := d.schedule.ScheduleChunk(cliffChunk(index))
			if err != nil {
				return 0, 0, err
			}
			pose = state.Flags&1 != 0
		}
		for _, model := range models {
			if err := add(d.assets[model.asset], model.nodeState == nil, pose); err != nil {
				return 0, 0, err
			}
		}
	}
	var err error
	for _, instance := range d.attachments {
		model := instance.model
		if e := add(d.assets[model.asset], model.nodeState == nil, true); e != nil {
			return 0, 0, e
		}
	}
	if err = d.visitDerivedChildren(true, func(m effectModel) error { return add(d.assets[m.asset], m.nodeState == nil, true) }); err != nil {
		return 0, 0, err
	}
	bytes, err = terrainMemoryBytes(terrainMemoryPart{1, bytes}, terrainMemoryPart{1, workspace})
	if err != nil {
		return 0, 0, err
	}
	return bytes, work, nil
}

func (d *effectDocument) nodeBudgetRoots(capacity int) []mdx.NodePoseBudgetRoot {
	roots := make([]mdx.NodePoseBudgetRoot, 0, capacity)
	for _, instance := range d.attachments {
		model := instance.model
		if model.ribbon == nil && (model.nodeState != nil || model.nodeResult != nil) {
			roots = append(roots, mdx.NodePoseBudgetRoot{State: model.nodeState, Result: model.nodeResult})
		}
	}
	_ = d.visitDerivedChildren(false, func(m effectModel) error {
		if m.nodeState != nil || m.nodeResult != nil {
			roots = append(roots, mdx.NodePoseBudgetRoot{State: m.nodeState, Result: m.nodeResult})
		}
		return nil
	})
	for _, value := range d.scalarObjects {
		if d.assets[value.asset].Ribbon == nil && (value.nodeState != nil || value.nodeResult != nil) {
			roots = append(roots, mdx.NodePoseBudgetRoot{State: value.nodeState, Result: value.nodeResult})
		}
	}
	for _, models := range d.chunks {
		for _, model := range models {
			if model.ribbon == nil && (model.nodeState != nil || model.nodeResult != nil) {
				roots = append(roots, mdx.NodePoseBudgetRoot{State: model.nodeState, Result: model.nodeResult})
			}
		}
	}
	if d.lastBundle != nil {
		switch directory := d.lastBundle.input.NodePoses.(type) {
		case frozenNodePoses:
			for _, value := range directory {
				if d.assets[value.asset].Ribbon == nil && value.result != nil {
					roots = append(roots, mdx.NodePoseBudgetRoot{Result: value.result})
				}
			}
		case frozenNodePoseView:
			for at, result := range directory.results {
				if result != nil && d.assets[directory.index.assets[at]].Ribbon == nil {
					roots = append(roots, mdx.NodePoseBudgetRoot{Result: result})
				}
			}
		}
		for _, model := range d.lastBundle.input.DerivedModels {
			if d.assets[playbackAsset{model.Asset, model.SourceKey}].Ribbon == nil && model.NodePose != nil {
				roots = append(roots, mdx.NodePoseBudgetRoot{Result: model.NodePose})
			}
		}
	}
	return roots
}
