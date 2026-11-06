package app

import (
	"errors"
	"math"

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
	scalarStatic   bool
	nodeStatic     bool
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
	nodeDefinition := gameNodeDefinition(asset)
	if object.ShadowOnly || definition == nil && nodeDefinition == nil {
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
	// RIBB借共同publication；其余效果不改变独立节点或标量正文的静态资格。
	scalarStatic := asset.Ribbon == nil && definition != nil && definition.StaticPose()
	nodeStatic := asset.Ribbon == nil && nodeDefinition.StaticBody()
	world := war3ModelWorld(object.World)
	if scalarStatic || nodeStatic {
		changed := before.opacity != object.Appearance.Opacity
		for i, value := range world {
			changed = changed || math.Float32bits(value) != math.Float32bits(before.world[i])
		}
		if changed {
			before.plainF, before.nodeF = false, false
		}
	}
	before.scalarStatic, before.nodeStatic = scalarStatic, nodeStatic
	before.opacity = object.Appearance.Opacity
	before.world = world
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

// 首次pose才分配冷carry，后续候选保留旧冻结结果。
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

// 只累计现有工作量策略，不再建立标量或节点内存根目录。
func (d *effectDocument) scalarFrameWork() (uint64, error) {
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
		add(object.asset, object.state == nil)
	}
	for _, models := range d.chunks {
		for _, model := range models {
			add(model.asset, model.scalarState == nil)
		}
	}
	for _, instance := range d.attachments {
		add(instance.model.asset, instance.model.scalarState == nil)
	}
	if err := d.visitDerivedChildren(true, func(m effectModel) error { add(m.asset, m.scalarState == nil); return nil }); err != nil {
		return 0, err
	}
	for asset, count := range counts {
		definition := gameScalarDefinition(d.assets[asset])
		if definition == nil {
			continue
		}
		q, err := definition.QuoteScalar()
		if err != nil {
			return 0, err
		}
		work, err = modelWork(modelWorkPart{1, work}, modelWorkPart{count[0] + count[1], q.WorkStepsUpper}, modelWorkPart{count[1], 1 + uint64(definition.Info().GeosetCount) + uint64(definition.Info().LayerCount)})
		if err != nil {
			return 0, err
		}
	}
	attachmentWork, err := d.attachmentSampleWork()
	if err != nil {
		return 0, err
	}
	lightWork, err := d.localLightSampleWork()
	if err != nil {
		return 0, err
	}
	nodeWork, err := d.nodeFrameWork()
	if err != nil {
		return 0, err
	}
	return modelWork(modelWorkPart{1, work}, modelWorkPart{1, attachmentWork}, modelWorkPart{1, lightWork}, modelWorkPart{1, nodeWork})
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
		if before.scalarStatic && before.plainF && before.result != nil {
			before.result, err = definition.ReuseStaticScalar(before.result, modelTime)
		} else {
			before.state, before.result, err = prepareScalar(definition, before.state, mdx.ClassicScalarPrepareInput{Time: modelTime, Opacity: before.opacity, PreF: before.plainF, Publication: pub})
		}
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
func (r *ProcessRuntime) reframeEffects(d *effectDocument, clock *playbackClock, view render.ViewState, culled map[render.ObjectID]bool) (render.ModelFrameInput, EffectSnapshot, error) {
	b := d.lastBundle
	nextClock := *b.clock
	nextClock.lastSerial = max(clock.lastSerial, b.input.SampleSerial)
	if nextClock.lastSerial == math.MaxUint64 {
		return render.ModelFrameInput{}, EffectSnapshot{}, errors.New("标量重送attempt序号已用尽")
	}
	stamp := mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, SimulationRevision: nextClock.revision, SampleSerial: nextClock.lastSerial + 1, StepSerial: r.stepSerial, PosePublishSerial: b.input.PosePublishSerial, CameraRevision: view.Revision}
	plan, err := r.planRibbonFrame(d, &nextClock, ribbonStamp(stamp), false)
	if err != nil {
		return render.ModelFrameInput{}, EffectSnapshot{}, err
	}
	candidate, err := r.beginEffects(stamp)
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
	snapshot, err := snapshotEffectsForRender(candidate, stamp, b.input.PRE2DrawModels, culled)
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
	r.system, d.objects, d.chunks = candidate, objects, chunks
	d.attachments, d.events, d.prem = attachments, events, prem
	d.lastSnapshot, d.lastRibbonSnapshot = snapshot, ribbon
	d.reframe = false
	d.lastBundle = bundle
	*clock = nextClock
	return input, status, nil
}
