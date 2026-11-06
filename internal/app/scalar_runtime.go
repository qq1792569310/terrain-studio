package app

import (
	"errors"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 运行正文只由逻辑候选持有；查询副本和renderer都不能推进它。
type scalarObjectState struct {
	asset          playbackAsset
	fullKey        mdx.ClassicDefinitionKey
	state          *mdx.ClassicScalarState
	result         *mdx.ClassicScalarResult
	opacity        uint8
	plainF         bool
	anchor         playbackAnchor
	globalRevision uint64
	poseSerial     uint64
	world          [16]float32
	nodeState      *mdx.NodeHintState
	nodeResult     *mdx.NodePoseResult
	nodeF          bool
}

type scalarResultBinding struct {
	asset  playbackAsset
	result *mdx.ClassicScalarResult
}
type frozenScalarResults map[render.ObjectID]scalarResultBinding

type frozenScalarView struct {
	index   *ordinaryResultIndex
	results []*mdx.ClassicScalarResult
}

func (s frozenScalarView) ResolveClassicScalarResult(id render.ObjectID, asset render.AssetKey, source render.LogicalSourceKey) (*mdx.ClassicScalarResult, error) {
	if s.index != nil {
		if at, ok := s.index.objects[id]; ok && s.index.assets[at] == (playbackAsset{asset, source}) && s.results[at] != nil {
			return s.results[at], nil
		}
	}
	return nil, errors.New("标量对象代次或完整来源已过期")
}

func (s frozenScalarResults) ResolveClassicScalarResult(id render.ObjectID, asset render.AssetKey, source render.LogicalSourceKey) (*mdx.ClassicScalarResult, error) {
	v, ok := s[id]
	if !ok || v.asset != (playbackAsset{asset, source}) || v.result == nil {
		return nil, errors.New("标量对象代次或完整来源已过期")
	}
	return v.result, nil
}

func gameScalarDefinition(asset render.ModelAsset) *mdx.ClassicDefinition {
	if asset.Definition != nil && asset.Definition.Info().ScalarDomain == mdx.ClassicScalarGame {
		return asset.Definition
	}
	return nil
}

func (d *effectDocument) hasPreparedModels() bool {
	if len(d.attachments) != 0 || len(d.prem) != 0 || d.events != nil && len(d.events.spawns) != 0 {
		return true
	}
	if len(d.scalarObjects) != 0 {
		return true
	}
	for _, models := range d.chunks {
		for _, model := range models {
			if gameScalarDefinition(d.assets[model.asset]) != nil || gameNodeDefinition(d.assets[model.asset]) != nil {
				return true
			}
		}
	}
	return false
}

func scalarObjectFor(asset render.ModelAsset, object render.Object, before scalarObjectState) (scalarObjectState, bool) {
	definition := gameScalarDefinition(asset)
	if object.ShadowOnly || definition == nil && gameNodeDefinition(asset) == nil {
		return scalarObjectState{}, false
	}
	key := playbackAsset{object.Asset, object.ModelSourceKey}
	var fullKey mdx.ClassicDefinitionKey
	if definition != nil {
		fullKey = definition.Info().Key
	}
	if before.asset != key || before.fullKey != fullKey {
		before = scalarObjectState{asset: key, fullKey: fullKey}
	}
	before.opacity = object.Appearance.Opacity
	before.world = war3ModelWorld(object.World)
	return before, true
}

func (d *effectDocument) scalarChanges(change render.ChangeSet) map[render.ObjectID]scalarObjectState {
	out := make(map[render.ObjectID]scalarObjectState, len(d.scalarObjects)+len(change.Upsert))
	for id, value := range d.scalarObjects {
		out[id] = value
	}
	for _, id := range change.Remove {
		delete(out, id)
	}
	apply := func(object render.Object) {
		asset := d.assets[playbackAsset{object.Asset, object.ModelSourceKey}]
		value, ok := scalarObjectFor(asset, object, out[object.ID])
		if ok {
			out[object.ID] = value
		} else {
			delete(out, object.ID)
		}
	}
	for _, object := range change.Upsert {
		apply(object)
	}
	for _, update := range change.Updated {
		apply(update.After)
	}
	return out
}

// 首次pose才分配冷carry；分配前已预留冷值与next并存的峰值。
func prepareScalar(definition *mdx.ClassicDefinition, before *mdx.ClassicScalarState, input mdx.ClassicScalarPrepareInput) (*mdx.ClassicScalarState, *mdx.ClassicScalarResult, error) {
	var err error
	if before == nil {
		before, err = definition.NewScalarState()
		if err != nil {
			return nil, nil, err
		}
	}
	return definition.PrepareScalar(before, input)
}

func (d *effectDocument) scalarFrameQuote() (uint64, uint64, error) {
	if !d.hasPreparedModels() {
		return 0, 0, nil
	}
	// 根访问者及只读目录临时表在首分配前一起报价。
	total, err := d.scalarRootWorkspace()
	if err != nil {
		return 0, 0, err
	}
	// Prepare逐实例串行，临时工作区取阶段峰值，返回正文仍逐实例累加。
	var work, workspace uint64
	// warm/cold个同资产实例一次计入：报价按资产只取一次，和与逐实例累加相同（各项非负，溢出判定同）。
	addN := func(asset render.ModelAsset, warm, cold uint64) error {
		definition := gameScalarDefinition(asset)
		if definition == nil {
			return nil
		}
		q, err := definition.QuoteScalar()
		if err != nil {
			return err
		}
		workspace = max(workspace, q.WorkspacePeakUpper)
		n := warm + cold
		total, err = terrainMemoryBytes(terrainMemoryPart{1, total}, terrainMemoryPart{warm + 2*cold, q.StateBytes}, terrainMemoryPart{n, q.ResultBytes}, terrainMemoryPart{n, uint64(unsafe.Sizeof(ScalarObservation{})) + uint64(unsafe.Sizeof(scalarResultBinding{})) + 256})
		if err == nil {
			// 冷构造与本次Prepare分别占有界逻辑步，不借GPU成功抵扣。
			// R86f：NewScalarState只分配并按静态alpha逐项填一次，不探键、不求值；
			// 原按第二份WorkStepsUpper计，全冷首帧多计一倍。冷构造按状态字节计步。
			work, err = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{n, q.WorkStepsUpper}, terrainMemoryPart{cold, q.StateBytes})
		}
		return err
	}
	add := func(asset render.ModelAsset, cold bool) error {
		if cold {
			return addN(asset, 0, 1)
		}
		return addN(asset, 1, 0)
	}
	// 普通实例按资产分组计数后每资产报价一次（大图上万实例只有数百资产）。
	counts := make(map[playbackAsset][2]uint64)
	for _, object := range d.scalarObjects {
		c := counts[object.asset]
		if object.state == nil {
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
	for _, models := range d.chunks {
		for _, model := range models {
			if err := add(d.assets[model.asset], model.scalarState == nil); err != nil {
				return 0, 0, err
			}
		}
	}
	for _, instance := range d.attachments {
		model := instance.model
		if e := add(d.assets[model.asset], model.scalarState == nil); e != nil {
			return 0, 0, e
		}
	}
	if e := d.visitDerivedChildren(true, func(m effectModel) error { return add(d.assets[m.asset], m.scalarState == nil) }); e != nil {
		return 0, 0, e
	}
	attachmentBytes, attachmentWork, err := d.attachmentSampleQuote()
	if err != nil {
		return 0, 0, err
	}
	lightBytes, lightWork, err := d.localLightSampleQuote()
	if err != nil {
		return 0, 0, err
	}
	total, err = terrainMemoryBytes(terrainMemoryPart{1, total}, terrainMemoryPart{1, attachmentBytes}, terrainMemoryPart{1, lightBytes})
	if err != nil {
		return 0, 0, err
	}
	work, err = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{1, attachmentWork}, terrainMemoryPart{1, lightWork})
	if err != nil {
		return 0, 0, err
	}
	nodeBytes, nodeWork, err := d.nodeFrameQuote()
	if err != nil {
		return 0, 0, err
	}
	total, err = terrainMemoryBytes(terrainMemoryPart{1, total}, terrainMemoryPart{1, workspace}, terrainMemoryPart{1, nodeBytes})
	if err == nil {
		work, err = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{1, nodeWork})
	}
	if err != nil {
		return 0, 0, err
	}
	return total, work, nil
}

func (d *effectDocument) scalarRootCount() (uint64, error) {
	var count uint64
	for _, instance := range d.attachments {
		model := instance.model
		if model.scalarState != nil || model.scalarResult != nil || model.ribbon == nil && (model.nodeState != nil || model.nodeResult != nil) {
			count++
		}
	}
	_ = d.visitDerivedChildren(false, func(m effectModel) error {
		if m.scalarState != nil || m.scalarResult != nil || m.nodeState != nil || m.nodeResult != nil {
			count++
		}
		return nil
	})
	for _, value := range d.scalarObjects {
		if value.state != nil || value.result != nil || d.assets[value.asset].Ribbon == nil && (value.nodeState != nil || value.nodeResult != nil) {
			count++
		}
	}
	for _, models := range d.chunks {
		for _, model := range models {
			if model.scalarState != nil || model.scalarResult != nil || model.ribbon == nil && (model.nodeState != nil || model.nodeResult != nil) {
				count++
			}
		}
	}
	if d.lastBundle != nil {
		for _, model := range d.lastBundle.input.DerivedModels {
			if model.ScalarResult != nil || d.assets[playbackAsset{model.Asset, model.SourceKey}].Ribbon == nil && model.NodePose != nil {
				count++
			}
		}
		switch directory := d.lastBundle.input.ScalarResults.(type) {
		case frozenScalarResults:
			for _, value := range directory {
				if value.result != nil {
					count++
				}
			}
		case frozenScalarView:
			for _, result := range directory.results {
				if result != nil {
					count++
				}
			}
		}
		switch directory := d.lastBundle.input.NodePoses.(type) {
		case frozenNodePoses:
			for _, value := range directory {
				if d.assets[value.asset].Ribbon == nil && value.result != nil {
					count++
				}
			}
		case frozenNodePoseView:
			for at, result := range directory.results {
				if result != nil && d.assets[directory.index.assets[at]].Ribbon == nil {
					count++
				}
			}
		}
	}
	return count, nil
}

func (d *effectDocument) scalarRootWorkspace() (uint64, error) {
	count, err := d.scalarRootCount()
	if err != nil {
		return 0, err
	}
	return scalarRootWorkspace(count)
}

func scalarRootWorkspace(count uint64) (uint64, error) {
	return terrainMemoryBytes(terrainMemoryPart{count, 1024}, terrainMemoryPart{1, 4096})
}

func (r *ProcessRuntime) measureScalarBytes(d *effectDocument) (uint64, error) {
	count, err := d.scalarRootCount()
	if err != nil || count == 0 {
		return 0, err
	}
	work, err := scalarRootWorkspace(count)
	if err != nil {
		return 0, err
	}
	release, err := r.holdEffectWorkspace(work)
	if err != nil {
		return 0, err
	}
	defer release()
	return d.scalarOwnedBytesForCount(count)
}

func (d *effectDocument) scalarOwnedBytes() (uint64, error) {
	count, err := d.scalarRootCount()
	if err != nil {
		return 0, mdx.ErrPRE2Budget
	}
	return d.scalarOwnedBytesForCount(count)
}

var scalarIdentitySlot reuseSlot[map[any]struct{}]

// 调用者在同次不变候选中已计数；根仍按原完整访问者与强身份去重。
func (d *effectDocument) scalarOwnedBytesForCount(count uint64) (uint64, error) {
	return d.scalarBytesForCount(count, true)
}

// 每帧发布用的上界：根与遍历同精确量测，但两访问者都不去重（每个身份都当首见），总量不低于精确去重值；
// 不建去重表、不占工作区。maintainEffects、reframeEffects等检查点仍用measureScalarBytes精确重算，状态值在那里收敛。
func (d *effectDocument) scalarUpperBytes() (uint64, error) {
	count, err := d.scalarRootCount()
	if err != nil || count == 0 {
		return 0, err
	}
	return d.scalarBytesForCount(count, false)
}

func (d *effectDocument) scalarBytesForCount(count uint64, exact bool) (uint64, error) {
	if count > uint64(^uint(0)>>1)/4 {
		return 0, mdx.ErrPRE2Budget
	}
	roots := make([]mdx.ClassicScalarBudgetRoot, 0, int(count))
	for _, instance := range d.attachments {
		model := instance.model
		if model.scalarState != nil || model.scalarResult != nil {
			roots = append(roots, mdx.ClassicScalarBudgetRoot{State: model.scalarState, Result: model.scalarResult})
		}
	}
	_ = d.visitDerivedChildren(false, func(m effectModel) error {
		if m.scalarState != nil || m.scalarResult != nil {
			roots = append(roots, mdx.ClassicScalarBudgetRoot{State: m.scalarState, Result: m.scalarResult})
		}
		return nil
	})
	for _, value := range d.scalarObjects {
		if value.state != nil || value.result != nil {
			roots = append(roots, mdx.ClassicScalarBudgetRoot{State: value.state, Result: value.result})
		}
	}
	for _, models := range d.chunks {
		for _, model := range models {
			if model.scalarState != nil || model.scalarResult != nil {
				roots = append(roots, mdx.ClassicScalarBudgetRoot{State: model.scalarState, Result: model.scalarResult})
			}
		}
	}
	if d.lastBundle != nil {
		switch directory := d.lastBundle.input.ScalarResults.(type) {
		case frozenScalarResults:
			for _, value := range directory {
				if value.result != nil {
					roots = append(roots, mdx.ClassicScalarBudgetRoot{Result: value.result})
				}
			}
		case frozenScalarView:
			for _, result := range directory.results {
				if result != nil {
					roots = append(roots, mdx.ClassicScalarBudgetRoot{Result: result})
				}
			}
		}
		for _, model := range d.lastBundle.input.DerivedModels {
			if model.ScalarResult != nil {
				roots = append(roots, mdx.ClassicScalarBudgetRoot{Result: model.ScalarResult})
			}
		}
	}
	var total uint64
	sum := func(bytes uint64) error {
		var err error
		total, err = terrainMemoryBytes(terrainMemoryPart{1, total}, terrainMemoryPart{1, bytes})
		return err
	}
	if !exact {
		err := mdx.VisitClassicScalarAllocations(roots, func(_ any, bytes uint64) error { return sum(bytes) })
		if err == nil {
			err = mdx.VisitNodePoseAllocationsUpper(d.nodeBudgetRoots(int(count)), sum)
		}
		return total, err
	}
	// 只记录强身份是否出现；不存恒true值，原预留和收费保持。
	// 去重表取自单槽复用：只活在本次量测内，返回前清空再放回。
	slot := scalarIdentitySlot.take(func() map[any]struct{} { return make(map[any]struct{}, int(count)*4) })
	seen := *slot
	defer func() { clear(seen); scalarIdentitySlot.put(slot) }()
	visit := func(identity any, bytes uint64) error {
		if _, present := seen[identity]; present {
			return nil
		}
		seen[identity] = struct{}{}
		return sum(bytes)
	}
	err := mdx.VisitClassicScalarAllocations(roots, visit)
	if err == nil {
		// Node访问者已完整去重，且其动态指针类型与Scalar域不相交。
		err = mdx.VisitNodePoseAllocations(d.nodeBudgetRoots(int(count)), func(_ any, bytes uint64) error {
			return sum(bytes)
		})
	}
	return total, err
}

func scalarObservation(result *mdx.ClassicScalarResult, definition *mdx.ClassicDefinition, stamp mdx.RibbonFrameStamp, pose uint64) (ScalarObservation, error) {
	if result == nil || definition == nil {
		return ScalarObservation{}, errors.New("标量观察缺少同完整定义的冻结结果")
	}
	info, source := result.Info(), definition.Info()
	if info.DefinitionKey != source.Key {
		return ScalarObservation{}, errors.New("标量观察缺少同完整定义的冻结结果")
	}
	out := ScalarObservation{Frame: stamp, LogicalPoseSerial: pose, Result: info}
	var err error
	if source.GeosetCount != 0 {
		out.HasGeoset = true
		out.GeosetRawBits, out.GeosetAlpha, err = result.Geoset(0)
		if err != nil {
			return ScalarObservation{}, err
		}
	}
	if source.LayerCount != 0 {
		out.HasLayer = true
		out.LayerRawBits, out.LayerAlpha, err = result.Layer(0)
	}
	return out, err
}

func (d *effectDocument) prepareOrdinaryScalars(clock *playbackClock, times frozenModelTimes, objects map[render.ObjectID]effectModel, stamp mdx.RibbonFrameStamp, states map[render.ObjectID]scalarObjectState) (map[render.ObjectID]scalarObjectState, map[render.ObjectID]ScalarObservation, error) {
	if len(states) == 0 {
		return nil, nil, nil
	}
	// 各实例只读共享目录与本帧publication、只写自己的槽；states与readout在串行合并时写回。
	// 槽取自帧内复用池，published未写的槽为零值false。
	scratch := takeFrameScratch()
	defer scratch.release()
	ids := scratch.ids
	for id := range states {
		ids = append(ids, id)
	}
	scratch.ids = ids
	scratch.states = frameSlots(scratch.states, len(ids))
	scratch.observed = frameSlots(scratch.observed, len(ids))
	scratch.published = frameSlots(scratch.published, len(ids))
	out, observed, published := scratch.states, scratch.observed, scratch.published
	err := parallelFrameRange(len(ids), func(i int) error {
		id := ids[i]
		before := states[id]
		anchor, exists := clock.objects[id]
		if !exists || anchor.asset != before.asset {
			return errors.New("普通标量目录与同代clock来源不符")
		}
		asset := d.assets[before.asset]
		definition := gameScalarDefinition(asset)
		if definition != nil && definition.Info().Key != before.fullKey {
			return errors.New("普通标量完整源策略改变")
		}
		modelTime, err := times.ResolveClassicTime(id, before.asset.key)
		if err != nil {
			return err
		}
		pub := objects[id].publication
		if asset.Ribbon != nil && pub == nil {
			return errors.New("混合标量缺少本次实际publication")
		}
		if pub != nil {
			modelTime = pub.ClassicInput(before.opacity).Time
			if gameNodeDefinition(asset) != nil {
				before.nodeResult = pub.NodePose()
				if before.nodeResult == nil {
					return errors.New("混合模型缺少本次共同节点结果")
				}
			}
		} else if before.anchor != anchor || before.globalRevision != clock.ribbonGlobalRevision {
			before.plainF = false
		}
		before.anchor, before.globalRevision = anchor, clock.ribbonGlobalRevision
		if definition == nil {
			out[i] = before
			return nil
		}
		before.state, before.result, err = prepareScalar(definition, before.state, mdx.ClassicScalarPrepareInput{Time: modelTime, Opacity: before.opacity, PreF: before.plainF, Publication: pub})
		if err != nil {
			return err
		}
		if pub == nil {
			before.plainF = true
		}
		before.poseSerial = stamp.PosePublishSerial
		observation, err := scalarObservation(before.result, definition, stamp, before.poseSerial)
		if err != nil {
			return err
		}
		out[i], observed[i], published[i] = before, observation, true
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	readout := make(map[render.ObjectID]ScalarObservation, len(ids))
	for i, id := range ids {
		states[id] = out[i]
		if published[i] {
			readout[id] = observed[i]
		}
	}
	return states, readout, nil
}

func (d *effectDocument) prepareDerivedScalar(model *effectModel, modelTime mdx.ClassicTime, pose uint64, opacity uint8) error {
	definition := gameScalarDefinition(d.assets[model.asset])
	if definition == nil {
		return nil
	}
	var err error
	model.scalarState, model.scalarResult, err = prepareScalar(definition, model.scalarState, mdx.ClassicScalarPrepareInput{Time: modelTime, Opacity: opacity, PreF: model.scalarF, Publication: model.publication})
	if err == nil {
		model.scalarF, model.scalarPoseSerial = true, pose
	}
	return err
}

func (d *effectDocument) shoreScalarReadout(chunks map[uint32][]effectModel, stamp mdx.RibbonFrameStamp) ([3]*ShoreScalarObservation, error) {
	var out [3]*ShoreScalarObservation
	for _, index := range orderedShoreChunks(chunks) {
		for _, model := range chunks[index] {
			family := int(model.selection.Family)
			if family < 0 || family >= len(out) || out[family] != nil || model.scalarResult == nil {
				continue
			}
			observation, err := scalarObservation(model.scalarResult, d.assets[model.asset].Definition, stamp, model.scalarPoseSerial)
			if err != nil {
				return out, err
			}
			out[family] = &ShoreScalarObservation{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation, Asset: model.asset.key, SourceKey: model.asset.source, Scalar: observation}
		}
	}
	return out, nil
}

// 重送只为新attempt重封头；原pose的preF、carry、时间和数值均不再求值。
func (r *ProcessRuntime) reframeEffects(d *effectDocument, clock *playbackClock, view render.ViewState) (render.ModelFrameInput, EffectSnapshot, error) {
	b := d.lastBundle
	owned, err := d.metadataBytes()
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	if _, err = r.metadataQuote(d, owned); err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	nextClock := *b.clock
	nextClock.lastSerial = max(clock.lastSerial, b.input.SampleSerial)
	if nextClock.lastSerial == math.MaxUint64 {
		return render.ModelFrameInput{}, EffectSnapshot{}, errors.New("标量重送attempt序号已用尽")
	}
	stamp := mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, SimulationRevision: nextClock.revision, SampleSerial: nextClock.lastSerial + 1, StepSerial: r.stepSerial, PosePublishSerial: b.input.PosePublishSerial, CameraRevision: view.Revision}
	plan, reserveRuntime, reserveFrozen, err := r.planRibbonFrame(d, &nextClock, ribbonStamp(stamp), false)
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	pre2Quote, err := effectFrozenQuote(r.system.Cost())
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	reserve, err := terrainMemoryBytes(terrainMemoryPart{1, reserveFrozen}, terrainMemoryPart{1, pre2Quote})
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	candidate, err := r.beginEffects(stamp, reserveRuntime, reserve)
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	plan.system = candidate
	objects := cloneEffectObjects(d.objects)
	chunks := make(map[uint32][]effectModel, len(d.chunks))
	for id, model := range objects {
		if err = plan.publish(&model, view.NativeCamera, false); err != nil {
			return render.ModelFrameInput{}, EffectSnapshot{}, err
		}
		objects[id] = model
	}
	publicationsByID := make(map[uint64]*mdx.ModelPublication)
	nodesByID := make(map[uint64]*mdx.NodePoseResult)
	for index, old := range d.chunks {
		models := append([]effectModel(nil), old...)
		for i := range models {
			if err = plan.publish(&models[i], view.NativeCamera, false); err != nil {
				return render.ModelFrameInput{}, EffectSnapshot{}, err
			}
			if models[i].ribbon != nil {
				models[i].nodeResult = models[i].publication.NodePose()
			} else if models[i].nodeResult != nil {
				models[i].nodeResult, err = models[i].nodeResult.Reframe(ribbonStamp(stamp))
				if err != nil {
					return render.ModelFrameInput{}, EffectSnapshot{}, err
				}
			}
			publicationsByID[models[i].key.ModelInstanceID] = models[i].publication
			nodesByID[models[i].key.ModelInstanceID] = models[i].nodeResult
		}
		chunks[index] = models
	}
	attachments := make(map[attachmentKey]attachmentInstance, len(d.attachments))
	for _, key := range orderedAttachmentKeys(d.attachments) {
		instance := d.attachments[key]
		model := instance.model
		if instance.prem && !instance.drawn {
			attachments[key] = instance
			continue
		}
		if err = plan.publish(&model, view.NativeCamera, false); err != nil {
			return render.ModelFrameInput{}, EffectSnapshot{}, err
		}
		if model.ribbon != nil {
			model.nodeResult = model.publication.NodePose()
		} else if model.nodeResult != nil {
			model.nodeResult, err = model.nodeResult.Reframe(ribbonStamp(stamp))
			if err != nil {
				return render.ModelFrameInput{}, EffectSnapshot{}, err
			}
		}
		instance.model = model
		attachments[key] = instance
		publicationsByID[model.key.ModelInstanceID] = model.publication
		nodesByID[model.key.ModelInstanceID] = model.nodeResult
	}
	prem, err := d.reframePREM(plan, view.NativeCamera, ribbonStamp(stamp), nodesByID, publicationsByID)
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	events, err := d.reframeEvents(plan, view.NativeCamera, ribbonStamp(stamp), nodesByID, publicationsByID)
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	derivedRibbon := append(eventRibbonModels(events), premRibbonModels(prem)...)
	ribbon, publications, ribbonIDs, ribbonDraw, err := plan.snapshot(objects, chunks, attachments, derivedRibbon...)
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	snapshot, err := candidate.SnapshotForRender(mdx.PRE2SnapshotInput{Stamp: stamp})
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	input, status := b.input, b.status
	input.SampleSerial, input.PRE2, input.Ribbon = stamp.SampleSerial, snapshot, ribbon
	input.Weather = freezeWeather(d, stamp)
	status.Weather = weatherSummary(d)
	if status.Weather.Initialized {
		status.Weather.SampleSerial = stamp.SampleSerial
	}
	input.NodePoses, err = d.reframeNodePoses(objects, ribbonStamp(stamp))
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	input.ModelPublications, input.RibbonObjectInstances, input.RibbonDrawModels = publications, ribbonIDs, ribbonDraw
	input.DerivedModels = append([]render.DerivedModelFrame(nil), input.DerivedModels...)
	for i := range input.DerivedModels {
		model := &input.DerivedModels[i]
		model.Publication = publicationsByID[model.ModelInstanceID]
		model.NodePose = nodesByID[model.ModelInstanceID]
		if d.assets[playbackAsset{model.Asset, model.SourceKey}].Ribbon != nil {
			input.RibbonDrawModels = append(input.RibbonDrawModels, render.RibbonModelIdentity{ModelInstanceID: model.ModelInstanceID, Generation: model.Generation})
		}
	}
	nextClock.lastSerial = input.SampleSerial
	nextClock.ribbonPublished = ribbonPlaybackReadout(objects)
	nextClock.scalarPublished = make(map[render.ObjectID]ScalarObservation, len(b.clock.scalarPublished))
	for id, value := range b.clock.scalarPublished {
		value.Frame = ribbonStamp(stamp)
		nextClock.scalarPublished[id] = value
	}
	status.ShoreScalars, err = d.shoreScalarReadout(chunks, ribbonStamp(stamp))
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	if ribbon != nil {
		status.Ribbon.Digest, status.Ribbon.ClockDigest = ribbon.Info().Digest, ribbon.Info().ClockDigest
	}
	info := snapshot.Info()
	status.SystemDigest, status.StepSerial, status.PosePublishSerial = info.Digest, info.StepSerial, info.PosePublishSerial
	saved := nextClock
	bundle := &effectFrameBundle{input: input, status: status, camera: view.Revision, revision: d.revision, order: d.terrainOrder, clock: &saved, pending: true}
	scalarBytes := b.reframeScalarBytes
	if !b.reframeScalarBytesKnown {
		// 首次重送按原头与重封头的真实并集计量，之后同pose的正文和头数量不变。
		proposed := *d
		proposed.chunks, proposed.lastBundle = chunks, bundle
		proposed.attachments, proposed.events, proposed.prem = attachments, events, prem
		scalarBytes, err = r.measureScalarBytes(&proposed)
		if err != nil {
			return render.ModelFrameInput{}, EffectSnapshot{}, err
		}
	}
	bundle.reframeScalarBytes, bundle.reframeScalarBytesKnown = scalarBytes, true
	r.system, d.objects, d.chunks = candidate, objects, chunks
	d.attachments, d.events, d.prem = attachments, events, prem
	d.lastSnapshot, d.lastRibbonSnapshot = snapshot, ribbon
	d.reframe = false
	d.lastBundle, d.scalarBytes = bundle, scalarBytes
	*clock = nextClock
	return input, status, nil
}
