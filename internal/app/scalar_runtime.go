package app

import (
	"errors"
	"math"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 作者头仅在冷构造或属性实际变化时新建；热候选只读共享，不进入结果索引。
type scalarObjectAuthor struct {
	asset        playbackAsset
	fullKey      mdx.ClassicDefinitionKey
	world        [16]float32
	opacity      uint8
	scalarStatic bool
	nodeStatic   bool
}

// 当前clock仍验证完整来源；本状态的历史锚只需保留实际播放字段。
type ordinaryPlaybackAnchor struct {
	sequence    int32
	frame       int32
	timeline    int64
	hold        bool
	previewLoop bool
}

func ordinaryAnchorFor(anchor playbackAnchor) ordinaryPlaybackAnchor {
	return ordinaryPlaybackAnchor{sequence: anchor.sequence, frame: anchor.frame, timeline: anchor.timeline, hold: anchor.hold, previewLoop: anchor.previewLoop}
}

// 运行正文只由逻辑候选持有；查询副本和renderer都不能推进它。
type scalarObjectState struct {
	*scalarObjectAuthor
	state          *mdx.ClassicScalarState
	result         *mdx.ClassicScalarResult
	anchor         ordinaryPlaybackAnchor
	globalRevision uint64
	poseSerial     uint64
	nodeState      *mdx.NodeHintState
	nodeResult     *mdx.NodePoseResult
	previewMS      uint32
	plainF         bool
	nodeF          bool
	previewDirty   bool
	deferred       bool
}

// 身份布局冻结，值列只供同步作者事务或帧候选。长期读者持另行冻结的结果。
type scalarObjectTable struct {
	index  *ordinaryResultIndex
	states []scalarObjectState
}

// 借出帧备用列。节点准备成功时逐槽写入，因此无需预复制活列。
func (d *effectDocument) borrowFrameScalars() scalarObjectTable {
	states := d.scalarSpare
	d.scalarSpare = nil
	count := len(d.scalarObjects.states)
	if cap(states) < count {
		states = make([]scalarObjectState, count)
	} else {
		if count < len(states) {
			clear(states[count:])
		}
		states = states[:count]
	}
	return scalarObjectTable{index: d.scalarObjects.index, states: states}
}

func (t scalarObjectTable) slot(id render.ObjectID) (int, bool) {
	if t.index == nil {
		return 0, false
	}
	at, ok := t.index.objects[id]
	return at, ok
}

func (t scalarObjectTable) get(id render.ObjectID) scalarObjectState {
	if at, ok := t.slot(id); ok {
		return t.states[at]
	}
	return scalarObjectState{}
}

// 查询头只共享冻结标量结果列；完整观测按请求构造，不持运行状态、节点结果或hint根。
type scalarObservations struct {
	scalars frozenScalarView
	frame   mdx.RibbonFrameStamp
}

func (s scalarObservations) lookup(id render.ObjectID) (ScalarObservation, bool, error) {
	if index := s.scalars.index; index != nil {
		if at, ok := index.objects[id]; ok && s.scalars.results[at] != nil {
			value, err := scalarObservation(s.scalars.results[at], index.sources[index.slots[at].source].scalar, s.frame, s.scalars.poseSerials[at])
			if err != nil {
				return ScalarObservation{}, false, err
			}
			return value, true, nil
		}
	}
	return ScalarObservation{}, false, nil
}

func (s scalarObservations) reframe(stamp mdx.RibbonFrameStamp) scalarObservations {
	s.frame = stamp
	return s
}

type scalarResultBinding struct {
	asset  playbackAsset
	result *mdx.ClassicScalarResult
}
type frozenScalarResults map[render.ObjectID]scalarResultBinding

type frozenScalarView struct {
	index       *ordinaryResultIndex
	results     []*mdx.ClassicScalarResult
	poseSerials []uint64
}

func (s frozenScalarView) ResolveClassicScalarResult(id render.ObjectID, asset render.AssetKey, source render.LogicalSourceKey) (*mdx.ClassicScalarResult, error) {
	if s.index != nil {
		if at, ok := s.index.objects[id]; ok && s.index.sources[s.index.slots[at].source].asset == (playbackAsset{asset, source}) && s.results[at] != nil {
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
	if len(d.scalarObjects.states) != 0 {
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
	if before.scalarObjectAuthor == nil || before.asset != key || before.fullKey != fullKey {
		before = scalarObjectState{}
	}
	// RIBB借共同publication；其余效果不改变独立节点或标量正文的静态资格。
	scalarStatic := asset.Ribbon == nil && definition != nil && definition.StaticPose()
	nodeStatic := asset.Ribbon == nil && nodeDefinition.StaticBody()
	world := war3ModelWorld(object.World)
	author := before.scalarObjectAuthor
	changed := author == nil
	if author != nil {
		changed = author.opacity != object.Appearance.Opacity
		for i, value := range world {
			changed = changed || math.Float32bits(value) != math.Float32bits(author.world[i])
		}
	}
	if changed {
		before.previewDirty = true
		if scalarStatic || nodeStatic {
			before.plainF, before.nodeF = false, false
		}
	}
	if changed || author.scalarStatic != scalarStatic || author.nodeStatic != nodeStatic {
		before.scalarObjectAuthor = &scalarObjectAuthor{asset: key, fullKey: fullKey, world: world, opacity: object.Appearance.Opacity, scalarStatic: scalarStatic, nodeStatic: nodeStatic}
	}
	return before, true
}

func (d *effectDocument) scalarChanges(change render.ChangeSet) scalarObjectTable {
	if len(change.Remove)+len(change.Upsert)+len(change.Updated) == 0 {
		return d.scalarObjects
	}
	out := scalarObjectTable{index: d.scalarObjects.index, states: append([]scalarObjectState(nil), d.scalarObjects.states...)}
	var directory map[render.ObjectID]scalarObjectState
	// 只有成员或只读来源变化才借临时map重建布局，纯值更新保原槽序。
	rebuild := func() {
		if directory != nil {
			return
		}
		directory = make(map[render.ObjectID]scalarObjectState, len(out.states)+len(change.Upsert))
		for at, state := range out.states {
			directory[out.index.slots[at].id] = state
		}
	}
	for _, id := range change.Remove {
		if _, exists := out.slot(id); exists {
			rebuild()
			delete(directory, id)
		}
	}
	apply := func(object render.Object) {
		asset := d.assets[playbackAsset{object.Asset, object.ModelSourceKey}]
		at, exists := out.slot(object.ID)
		before := out.get(object.ID)
		if directory != nil {
			before = directory[object.ID]
		}
		value, ok := scalarObjectFor(asset, object, before)
		if directory == nil && (ok != exists || ok && out.index.sources[out.index.slots[at].source] != ordinarySourceFor(asset, value.asset)) {
			rebuild()
		}
		if directory != nil {
			if ok {
				directory[object.ID] = value
			} else {
				delete(directory, object.ID)
			}
		} else if ok {
			out.states[at] = value
		}
	}
	for _, object := range change.Upsert {
		apply(object)
	}
	for _, update := range change.Updated {
		apply(update.After)
	}
	if directory != nil {
		return d.scalarTableFor(directory)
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
	quote := func(definition *mdx.ClassicDefinition, count [2]uint64) error {
		q, err := definition.QuoteScalar()
		if err != nil {
			return err
		}
		info := definition.Info()
		work, err = modelWork(modelWorkPart{1, work}, modelWorkPart{count[0] + count[1], q.WorkStepsUpper}, modelWorkPart{count[1], 1 + uint64(info.GeosetCount) + uint64(info.LayerCount)})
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
	if index := d.scalarObjects.index; index != nil {
		ordinaryCounts := make([][2]uint64, len(index.sources))
		for at := range d.scalarObjects.states {
			count := &ordinaryCounts[index.slots[at].source]
			if d.scalarObjects.states[at].state == nil {
				count[1]++
			} else {
				count[0]++
			}
		}
		for at, count := range ordinaryCounts {
			if definition := index.sources[at].scalar; definition != nil {
				if err := quote(definition, count); err != nil {
					return 0, err
				}
			}
		}
	}
	for asset, count := range counts {
		definition := gameScalarDefinition(d.assets[asset])
		if definition == nil {
			continue
		}
		if err := quote(definition, count); err != nil {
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

func (d *effectDocument) prepareOrdinaryScalars(clock *playbackClock, times frozenModelTimes, objects effectObjectTable, bindings *ordinaryFrameBindings, stamp mdx.RibbonFrameStamp, table scalarObjectTable) error {
	if len(table.states) == 0 {
		return nil
	}
	// 节点准备已建立本帧独占候选列；标量直接续写各自槽，查询头在完整帧冻结后接纳。
	index := table.index
	slots := index.slots
	return parallelFrameRange(len(slots), func(i int) error {
		slot := slots[i]
		before := &table.states[i]
		source := &index.sources[slot.source]
		row := &bindings.byOrdinary[i]
		preparedNode := source.node != nil && !source.ribbon
		var anchor playbackAnchor
		if !preparedNode {
			if !row.anchorMatches {
				return errors.New("普通标量目录与同代clock来源不符")
			}
			anchor = row.anchor
		}
		definition := source.scalar
		if definition != nil && source.scalarKey != before.fullKey {
			return errors.New("普通标量完整源策略改变")
		}
		if before.deferred {
			return nil
		}
		var modelTime mdx.ClassicTime
		var historyAnchor ordinaryPlaybackAnchor
		var err error
		if preparedNode {
			// 本槽来自本阶段成功的Prepare或ReuseStatic；完整clock来源及锚变化已在节点阶段处理。
			modelTime = before.nodeResult.ClassicInput(before.opacity).Time
		} else {
			modelTime, err = times.resolveAnchoredTime(anchor)
			if err != nil {
				return err
			}
			historyAnchor = ordinaryAnchorFor(anchor)
		}
		var pub *mdx.ModelPublication
		if row.effectSlot >= 0 {
			pub = objects.values[row.effectSlot].publication
		}
		if source.ribbon && pub == nil {
			return errors.New("混合标量缺少本次实际publication")
		}
		if pub != nil {
			modelTime = pub.ClassicInput(before.opacity).Time
			if source.node != nil {
				before.nodeResult = pub.NodePose()
				if before.nodeResult == nil {
					return errors.New("混合模型缺少本次共同节点结果")
				}
			}
		} else if !preparedNode && (before.anchor != historyAnchor || before.globalRevision != clock.ribbonGlobalRevision) {
			before.plainF = false
		}
		if !preparedNode {
			before.anchor, before.globalRevision = historyAnchor, clock.ribbonGlobalRevision
		}
		if definition == nil {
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
		return nil
	})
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
func (r *ProcessRuntime) reframeEffects(d *effectDocument, clock *playbackClock, view render.ViewState, culled doodadCullSelection) (render.ModelFrameInput, EffectSnapshot, error) {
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
	objects := d.borrowFrameObjects()
	spare := objects.values
	defer func() { d.objectSpare = spare }()
	chunks := make(map[uint32][]effectModel, len(d.chunks))
	for at, model := range objects.values {
		if err = plan.publish(&model, view.NativeCamera, false); err != nil {
			return render.ModelFrameInput{}, EffectSnapshot{}, err
		}
		objects.values[at] = model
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
	if input.PRE2Resident != nil {
		input.PRE2Resident, err = input.PRE2Resident.Reframe(stamp)
		if err != nil {
			return render.ModelFrameInput{}, EffectSnapshot{}, err
		}
	}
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
	nextClock.scalarPublished = b.clock.scalarPublished.reframe(ribbonStamp(stamp))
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
	spare = d.objects.values
	r.system, d.objects, d.chunks = candidate, objects, chunks
	d.attachments, d.events, d.prem = attachments, events, prem
	d.lastSnapshot, d.lastRibbonSnapshot = snapshot, ribbon
	d.reframe = false
	d.lastBundle = bundle
	*clock = nextClock
	return input, status, nil
}
