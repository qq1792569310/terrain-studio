package app

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

const maxShoreMaintenance = 256

// 只记录成功逻辑维护的真实调用输入；不含种子、随机值或可写控制。
type ShoreMaintenanceEvent struct {
	Order         uint64
	ActionOrdinal uint32
	Kind          cliff.ScheduleActionKind
	Chunk         uint32
	Created       bool
	Cells         uint32
}

type EffectSnapshot struct {
	PREMEmitters, PREMLiveParticles, PREMDrawnParticles   uint64
	EventSpawns, EventSplats                              uint64
	EventCounters                                         EventCounters
	AttachmentInstances, DrawnAttachmentInstances         uint64
	AttachmentSampleCount                                 uint32
	AttachmentSamples                                     [8]AttachmentObservation
	AttachmentSamplesTruncated                            bool
	Weather                                               WeatherSnapshot
	Ribbon                                                RibbonRuntimeSnapshot
	Present                                               bool
	SystemDigest                                          [32]byte
	Revision, TerrainOrder, StepSerial, PosePublishSerial uint64
	ModelCount, ShoreInstances                            uint64
	DrawnShoreInstances                                   uint64
	ShoreFamilyCounts                                     [3]uint64
	ShoreMaskHash, ShoreInstanceHash                      [32]byte
	Runtime                                               mdx.PRE2Cost
	ShoreMaintenance                                      []ShoreMaintenanceEvent
	ShoreMaintenanceTruncated                             bool
	ShoreScalars                                          [3]*ShoreScalarObservation
}

// bootstrap加载等待只重基owner私有clock；旧frozen input与已接纳类型相位不变。
func (r *ProcessRuntime) rebaseBootstrapClock(ctx context.Context, d *effectDocument, now time.Time) error {
	return r.run(ctx, func() error {
		if b := d.lastBundle; b != nil {
			b.clock.installed(now)
		}
		return nil
	})
}

// 只在完整事件成功后发布；renderer重试只借这个不可变输入，不重进系统。
func (r *ProcessRuntime) publishEffects(ctx context.Context, d *effectDocument, clock *playbackClock, view render.ViewState, now time.Time, extra ...dncFrameWork) (render.ModelFrameInput, EffectSnapshot, error) {
	input, status, _, err := r.publishEffectsForScope(ctx, d, clock, view, now, true, nil, extra...)
	return input, status, err
}

type doodadCullSelection interface {
	Contains(render.ObjectID) bool
	Count() int
}

// 只冻结实际提交的PRE2正文；完整运行态仍由发布候选管理。
func snapshotEffectsForRender(system *mdx.PRE2System, stamp mdx.PRE2ClockStamp, drawModels []render.PRE2ModelIdentity, culled doodadCullSelection) (*mdx.PRE2RenderSnapshot, error) {
	input := mdx.PRE2SnapshotInput{Stamp: stamp}
	if culled == nil || culled.Count() == 0 {
		return system.SnapshotForRender(input)
	}
	models := make([]mdx.PRE2ModelKey, len(drawModels))
	for i, model := range drawModels {
		models[i] = mdx.PRE2ModelKey{DocID: stamp.DocID, ModelInstanceID: model.ModelInstanceID, Generation: model.Generation}
	}
	return system.SnapshotForRenderModels(input, models)
}

// scope只来自同owner的renderer；延期不接纳候选，也不代替第一次真实发布。
func (r *ProcessRuntime) publishEffectsForScope(ctx context.Context, d *effectDocument, clock *playbackClock, view render.ViewState, now time.Time, scopeReady bool, culled doodadCullSelection, extra ...dncFrameWork) (render.ModelFrameInput, EffectSnapshot, bool, error) {
	return r.prepareEffectsForScope(ctx, d, clock, view, now, scopeReady, culled, nil, extra...)
}

// 同步发布和后台候选共用完整准备核；decide只在最终无失败交换之前调用。
func (r *ProcessRuntime) prepareEffectsForScope(ctx context.Context, d *effectDocument, clock *playbackClock, view render.ViewState, now time.Time, scopeReady bool, culled doodadCullSelection, decide func(render.ModelFrameInput, EffectSnapshot) bool, extra ...dncFrameWork) (render.ModelFrameInput, EffectSnapshot, bool, error) {
	var input render.ModelFrameInput
	var status EffectSnapshot
	deferred := false
	var dncWork dncFrameWork
	if len(extra) > 1 {
		return input, status, false, errors.New("本帧DNC工作量只能提供一次")
	}
	if len(extra) == 1 {
		dncWork = extra[0]
	}
	if d == nil || clock == nil {
		return input, status, false, errors.New("逻辑效果/模型时钟未完整安装")
	}
	// 只有异步候选在大段计算之间响应抢占；同步发布保原错误次序和完整计算。
	checkCandidate := func() error {
		if decide != nil && ctx != nil {
			return ctx.Err()
		}
		return nil
	}
	err := r.run(ctx, func() error {
		if d.docID != clock.docID || view.Revision == 0 {
			return errors.New("效果发布Doc/相机身份无效")
		}
		// 同次B准备失败只重送已接纳正文；真实下一pose不以帧号去重。
		if b := d.lastBundle; b != nil && (b.pending || d.reframe) && b.revision == d.revision && b.order == d.terrainOrder && b.camera == view.Revision && b.input.SimulationRevision == clock.revision && weatherBundleCurrent(d, b.input) {
			if !scopeReady || decide != nil {
				deferred = true
				return nil
			}
			// 重送沿真实旧clock，FX不重做pose；仅新增DNC输入才占同一工作上限。
			dncSteps := dncWork.forGlobal(b.input.GlobalElapsedMS)
			if !modelPublishWorkAllowed(0, 0, dncSteps) {
				return fmt.Errorf("效果重送工作量：scalar=0 ribbon=0 dnc=%d limit=%d：%w", dncSteps, modelPublishMaxWorkSteps, mdx.ErrPRE2Budget)
			}
			if !d.hasPreparedModels() && d.weather == nil && b.input.PRE2Resident == nil {
				input, status = b.input, b.status
				*clock = *b.clock
				return nil
			}
			var err error
			input, status, err = r.reframeEffects(d, clock, view, culled)
			return err
		}
		if r.poseSerial == math.MaxUint64 || clock.lastSerial == math.MaxUint64 {
			return errors.New("效果发布序号已用尽")
		}
		scalarWork, e := d.scalarFrameWork()
		if e != nil {
			return e
		}
		stamp := mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: r.stepSerial, PosePublishSerial: r.poseSerial + 1, CameraRevision: view.Revision}
		plan, e := r.planRibbonFrame(d, clock, ribbonStamp(stamp), true)
		if e != nil {
			return e
		}
		dncSteps := dncWork.forGlobal(clock.globalMS())
		if !modelPublishWorkAllowed(scalarWork, plan.work, dncSteps) {
			return fmt.Errorf("效果新发布工作量：scalar=%d ribbon=%d dnc=%d limit=%d：%w", scalarWork, plan.work, dncSteps, modelPublishMaxWorkSteps, mdx.ErrPRE2Budget)
		}
		candidate, e := r.beginEffects(stamp)
		if e != nil {
			return e
		}
		plan.system = candidate
		objects := d.borrowFrameObjects()
		objectSpare := objects.values
		defer func() { d.objectSpare = objectSpare }()
		chunks := make(map[uint32][]effectModel, len(d.chunks))
		frozenClock := *clock
		frozenClock.water = nil
		frozenClock.ribbonPublished = nil
		frozenClock.scalarPublished = scalarObservations{}
		frozenClock.ordinaryBindings = nil
		times := frozenModelTimes{clock: &frozenClock, timeline: clock.timelineMS(), global: clock.globalMS()}
		anchor := d.nativeAnchor
		if anchor.IsZero() {
			anchor = now
		}
		if now.Before(anchor) {
			return errors.New("模型整数毫秒时基倒退")
		}
		absolute := uint32(now.Sub(anchor) / time.Millisecond)
		frozen := clock.paused || clock.suspended || d.poseSuspended
		ordinaryBindings := clock.bindOrdinaryFrame(d.scalarObjects, objects.index)
		ordinaryStates := d.borrowFrameScalars()
		scalarSpare := ordinaryStates.states
		defer func() { d.scalarSpare = scalarSpare }()
		if e = checkCandidate(); e != nil {
			return e
		}
		if e = d.prepareOrdinaryNodes(clock, times, ordinaryBindings, ribbonStamp(stamp), view.NativeCamera, absolute, frozen, culled, ordinaryStates); e != nil {
			return e
		}
		if e = checkCandidate(); e != nil {
			return e
		}
		waterIncrement := int32(0)
		phaseZ := float32(0)
		if clock.water != nil && len(clock.water.states) != 0 {
			phaseZ = clock.water.states[0].Offset[2]
			value := float64(water.SecondsFromMilliseconds(clock.water.lastDeltaMS)) * 1000
			if value < math.MinInt32 || value > math.MaxInt32 {
				return errors.New("岸浪控制器增量超原int32域")
			}
			waterIncrement = int32(math.Trunc(value))
		}
		plan.waterIncrement = r.hostIncrementMS
		derived := make([]render.DerivedModelFrame, 0)
		ordinal := uint32(0)
		for _, index := range orderedShoreChunks(d.chunks) {
			pose, visible := true, true
			if d.schedule != nil && d.schedule.Scheduled() {
				state, e := d.schedule.ScheduleChunk(cliff.ChunkID(index))
				if e != nil {
					return e
				}
				pose = state.Flags&1 != 0
				visible = pose && state.CachePresent
			}
			models := append([]effectModel(nil), d.chunks[index]...)
			for n := range models {
				model := models[n]
				asset := d.assets[model.asset]
				if !pose {
					if e = plan.publish(&model, view.NativeCamera, false); e != nil {
						return e
					}
					models[n] = model
					continue
				}
				position, e := d.shore.Ground.ShorePose(d.groundView(), model.selection, d.shore.Rules, phaseZ)
				if e != nil {
					return e
				}
				// 原槽的旋转与basis只读；ShorePose仍逐帧核当前水位和phaseZ。
				if math.Float32bits(position[0]) != math.Float32bits(model.world[12]) || math.Float32bits(position[1]) != math.Float32bits(model.world[13]) || math.Float32bits(position[2]) != math.Float32bits(model.world[14]) {
					model.world, e = mdx.RepositionShoreModelWorld(model.world, position, model.selection.Rotation)
					if e != nil {
						return e
					}
				}
				modelTime := mdx.ClassicTime{}
				if model.ribbon != nil {
					if e = plan.publish(&model, view.NativeCamera, true); e != nil {
						return e
					}
					modelTime = model.publication.ClassicInput(255).Time
				} else {
					model.currentMS = int32(uint32(model.currentMS) + uint32(waterIncrement))
					if !frozen {
						model.sequenceElapsed += int64(waterIncrement)
					}
					def, _, e := modelPlaybackDefinition(asset)
					if e != nil {
						return e
					}
					modelTime, e = resolveAnchor(playbackAnchor{asset: model.asset, sequence: model.sequence, frame: model.sequenceStart}, def, model.sequenceElapsed, uint32(model.sequenceElapsed))
					if e != nil {
						return e
					}
				}
				if e = d.prepareDerivedNodes(&model, modelTime, ribbonStamp(stamp), view.NativeCamera, clock.ribbonGlobalRevision); e != nil {
					return e
				}
				if model.ribbon == nil {
					if e = publishEffectModel(candidate, &model, asset, modelTime, view.NativeCamera, frozen); e != nil {
						return e
					}
				}
				if e = d.prepareDerivedScalar(&model, modelTime, stamp.PosePublishSerial, 255); e != nil {
					return e
				}
				models[n] = model
				if visible {
					derived = append(derived, render.DerivedModelFrame{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation, Asset: model.asset.key, SourceKey: model.asset.source, World: war3ModelWorld(model.world), Appearance: render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}, Time: modelTime, DrawOrdinal: ordinal, Publication: model.publication, ScalarResult: model.scalarResult, NodePose: model.nodeResult})
					ordinal++
				}
			}
			chunks[index] = models
		}
		if e = checkCandidate(); e != nil {
			return e
		}
		ids := make(map[render.ObjectID]uint64, len(objects.values))
		drawModels := make([]render.PRE2ModelIdentity, 0, len(objects.values)+len(derived))
		forceRibbonPose := frozen
		if b := d.lastBundle; b != nil {
			forceRibbonPose = forceRibbonPose || clock.speed != b.clock.speed || clock.paused != b.clock.paused
		}
		for at, model := range objects.values {
			id := objects.index.ids[at]
			if model.ribbon != nil {
				var preview *scalarObjectState
				if ordinary := ordinaryBindings.effectToOrdinary[at]; ordinary >= 0 {
					state := &ordinaryStates.states[ordinary]
					source := &ordinaryStates.index.sources[ordinaryStates.index.slots[ordinary].source]
					if interval := source.ribbonPreviewInterval; interval != 0 && state.asset == model.asset {
						preview = state
						// 节点候选已清作者dirty，延期须检查上一实际准备留下的作者状态。
						before := &d.scalarObjects.states[ordinary]
						row := &ordinaryBindings.byOrdinary[ordinary]
						if !forceRibbonPose && culled != nil && culled.Contains(id) &&
							!before.previewDirty && before.nodeResult != nil && row.anchorMatches && row.sourceMatches &&
							effectPlaybackMatches(&model, row.anchor, clock.ribbonGlobalRevision) &&
							!previewBucketChanged(id, absolute, uint32(model.previousMS), interval) &&
							model.publication != nil {
							info := model.publication.Info()
							// 渲染仍收集屏外RIBB，相机换代须准备实际姿态。
							state.deferred = info.PosePublished && info.LastPoseStamp.CameraRevision == view.Revision
						}
					}
				}
				pose := preview == nil || !preview.deferred
				if e = plan.publish(&model, view.NativeCamera, pose); e != nil {
					return e
				}
				if preview != nil {
					if pose {
						model.previousMS = int32(absolute)
					} else if model.definition != nil {
						if e = candidate.DeferModelUpdate(model.key); e != nil {
							return e
						}
					}
				}
			} else {
				model.nodeResult = nil
				model.currentMS = int32(absolute)
				var modelTime mdx.ClassicTime
				var anchor playbackAnchor
				var anchored, sharedPreview, deferPose bool
				if ordinary := ordinaryBindings.effectToOrdinary[at]; ordinary >= 0 {
					state := &ordinaryStates.states[ordinary]
					source := &ordinaryStates.index.sources[ordinaryStates.index.slots[ordinary].source]
					model.nodeResult = state.nodeResult
					if source.node != nil && !source.ribbon && state.nodeResult != nil {
						if state.asset != model.asset {
							return errors.New("普通效果与本次节点完整来源不符")
						}
						saved := state.anchor
						anchor = playbackAnchor{asset: state.asset, sequence: saved.sequence, frame: saved.frame, timeline: saved.timeline, hold: saved.hold, previewLoop: saved.previewLoop}
						anchored, sharedPreview, deferPose = true, source.preview, state.deferred
						if !deferPose {
							modelTime = state.nodeResult.ClassicInput(state.opacity).Time
						}
					}
				}
				if !anchored {
					modelTime, e = times.ResolveClassicTime(id, model.asset.key)
					if e != nil {
						return e
					}
					anchor, anchored = clock.objects[id]
				}
				asset := d.assets[model.asset]
				if asset.PRE2 != nil {
					if !anchored {
						return errors.New("PRE2普通对象没有同代播放锚")
					}
					if !effectPlaybackMatches(&model, anchor, clock.ribbonGlobalRevision) {
						model.pre2VisibilityF = false
					}
					if !sharedPreview {
						deferPose = !ordinaryPRE2UpdateDue(id, &model, frozen, culled)
					}
					if deferPose {
						e = candidate.DeferModelUpdate(model.key)
					} else {
						e = publishEffectModel(candidate, &model, asset, modelTime, view.NativeCamera, frozen)
					}
					if e != nil {
						return e
					}
					model.ribbonAnchor, model.ribbonAnchored = anchor, true
					model.ribbonGlobalRevision = clock.ribbonGlobalRevision
				}
			}
			objects.values[at] = model
			if model.definition != nil {
				ids[id] = model.key.ModelInstanceID
				if culled == nil || !culled.Contains(id) {
					drawModels = append(drawModels, render.PRE2ModelIdentity{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation})
				}
			}
		}
		for _, model := range derived {
			if d.assets[playbackAsset{model.Asset, model.SourceKey}].PRE2 != nil {
				drawModels = append(drawModels, render.PRE2ModelIdentity{ModelInstanceID: model.ModelInstanceID, Generation: model.Generation})
			}
		}
		if e = checkCandidate(); e != nil {
			return e
		}
		shoreDrawn := len(derived)
		attachmentFrame, e := d.prepareAttachments(candidate, plan, clock, objects, chunks, derived, ribbonStamp(stamp), view.NativeCamera, frozen)
		if e != nil {
			return e
		}
		var attachments map[attachmentKey]attachmentInstance
		var attachmentSamples []AttachmentObservation
		if attachmentFrame != nil {
			attachments, derived, attachmentSamples = attachmentFrame.instances, attachmentFrame.derived, attachmentFrame.samples
		}
		for _, instance := range attachments {
			model := instance.model
			if instance.drawn && model.definition != nil {
				drawModels = append(drawModels, render.PRE2ModelIdentity{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation})
			}
		}
		if e = checkCandidate(); e != nil {
			return e
		}
		// 只前移候选初始化；普通scalar与EVTS越键仍在PREM之后原位置执行。
		eventFrame, e := r.newEventFrame(d, clock, candidate, plan, attachmentFrame, derived, modelPublishMaxWorkSteps-scalarWork-plan.work-dncSteps, ribbonStamp(stamp), view.NativeCamera, absolute, frozen)
		if e != nil {
			return e
		}
		premFrame, e := r.preparePREM(d, clock, objects, chunks, attachments, eventFrame, ribbonStamp(stamp), view.NativeCamera, absolute, frozen)
		if e != nil {
			return e
		}
		defer premFrame.abort()
		if e = checkCandidate(); e != nil {
			return e
		}
		derived = premFrame.derived
		scalarObjects := ordinaryStates
		e = d.prepareOrdinaryScalars(clock, times, objects, ordinaryBindings, ribbonStamp(stamp), scalarObjects)
		if e != nil {
			return e
		}
		// R84：EVTS越键只在全部父姿态之后；SPN子实例同为派生模型，局部灯随后一并采样。
		if e = checkCandidate(); e != nil {
			return e
		}
		if e = eventFrame.prepareEvents(scalarObjects, chunks, shoreDrawn); e != nil {
			return e
		}
		derived = eventFrame.derived
		if eventFrame.attachments != nil {
			attachments, attachmentSamples = eventFrame.attachments.instances, eventFrame.attachments.samples
		}
		if e = d.finishAttachments(candidate, attachments); e != nil {
			return e
		}
		if e = d.finishPREM(candidate, premFrame.emitters); e != nil {
			return e
		}
		if e = checkCandidate(); e != nil {
			return e
		}
		drawModels = append(drawModels, eventFrame.drawModels...)
		localLights, e := d.sampleLocalLights(scalarObjects, derived)
		if e != nil {
			return e
		}
		shoreScalars, e := d.shoreScalarReadout(chunks, ribbonStamp(stamp))
		if e != nil {
			return e
		}
		bindings := make(frozenEffectBindings, len(d.bindings))
		currentModels := map[uint64]bool{}
		for _, models := range chunks {
			for _, model := range models {
				currentModels[model.key.ModelInstanceID] = true
			}
		}
		for _, instance := range attachments {
			currentModels[instance.model.key.ModelInstanceID] = true
		}
		for _, emitter := range premFrame.emitters {
			for _, slot := range emitter.slots {
				currentModels[slot.model.key.ModelInstanceID] = true
			}
		}
		for id, binding := range d.bindings {
			key := mdx.PRE2ModelKey{DocID: d.docID, ModelInstanceID: id, Generation: binding.generation}
			if objects.hasModel(id) || currentModels[id] || candidate.ModelReferences(key) > 0 {
				bindings[id] = binding
			}
		}
		for id, binding := range eventFrame.bindings {
			bindings[id] = binding
		}
		// 晚生但尚未pose的FX也真实驻留，不能等draw才建立冻结的可信目录。
		for _, instance := range attachments {
			m := instance.model
			if m.definition != nil || m.ribbon != nil {
				bindings[m.key.ModelInstanceID] = effectBinding{m.asset, m.key.Generation, m.definition}
			}
		}
		for _, spawn := range eventFrame.state.spawns {
			m := spawn.model
			if m.definition != nil || m.ribbon != nil {
				bindings[m.key.ModelInstanceID] = effectBinding{m.asset, m.key.Generation, m.definition}
			}
		}
		ribbon, publications, ribbonIDs, ribbonDraw, e := plan.snapshot(objects, chunks, attachments, eventFrame.ribbonModels()...)
		if e != nil {
			return e
		}
		for _, model := range derived {
			if d.assets[playbackAsset{model.Asset, model.SourceKey}].Ribbon != nil {
				ribbonDraw = append(ribbonDraw, render.RibbonModelIdentity{ModelInstanceID: model.ModelInstanceID, Generation: model.Generation})
			}
		}
		snapshot, e := snapshotEffectsForRender(candidate, stamp, drawModels, culled)
		if e != nil {
			return e
		}
		var resident *mdx.PRE2ResidentFrame
		if d.residentPRE2 {
			resident, e = candidate.SnapshotResident(mdx.PRE2SnapshotInput{Stamp: stamp})
			if e != nil {
				return e
			}
		}
		info := snapshot.Info()
		ribbonStatus := RibbonRuntimeSnapshot{}
		if ribbon != nil {
			ribbonInfo := ribbon.Info()
			ribbonStatus.Present = true
			ribbonStatus.Digest, ribbonStatus.ClockDigest = ribbonInfo.Digest, ribbonInfo.ClockDigest
			add := func(m effectModel) {
				if m.ribbon != nil {
					v := m.ribbon.Cost()
					ribbonStatus.Runtime.ModelCount += v.ModelCount
					ribbonStatus.Runtime.EmitterCount += v.EmitterCount
					ribbonStatus.Runtime.PointCapacity += v.PointCapacity
					ribbonStatus.Runtime.LivePairs += v.LivePairs

				}
			}
			for _, m := range objects.values {
				add(m)
			}
			for _, models := range chunks {
				for _, m := range models {
					add(m)
				}
			}
			for _, instance := range attachments {
				add(instance.model)
			}
			for _, m := range eventRibbonModels(&eventFrame.state) {
				add(m)
			}
			// 死槽仍是拥有状态，运行态收据不能只计本帧可画的PREM模型。
			for _, emitter := range premFrame.emitters {
				for _, slot := range emitter.slots {
					add(slot.model)
				}
			}
		}
		// 所有候选、目录和快照完整成功后，先冻结输入和私有clock。
		scalarResults, nodeResults := freezeOrdinaryResults(scalarObjects, ribbonStamp(stamp))
		clock.lastSerial = stamp.SampleSerial
		clock.ribbonPublished = ribbonPlaybackReadout(objects)
		clock.scalarPublished = scalarObservations{scalars: scalarResults, frame: ribbonStamp(stamp)}
		input = render.ModelFrameInput{DocID: clock.docID, SimulationRevision: clock.revision, SampleSerial: stamp.SampleSerial, TimelineMS: clock.timelineMS(), GlobalElapsedMS: clock.globalMS(), Times: times, Water: clock.water.input(), PRE2: snapshot, PRE2Resident: resident, PRE2Bindings: bindings, PRE2ObjectInstances: ids, DerivedModels: derived, PRE2DrawModels: drawModels, Ribbon: ribbon, RibbonBindings: bindings, RibbonObjectInstances: ribbonIDs, RibbonDrawModels: ribbonDraw, ModelPublications: publications}
		input.ScalarResults, input.NodePoses = scalarResults, nodeResults
		input.Weather = freezeWeather(d, stamp)
		input.PosePublishSerial = stamp.PosePublishSerial
		input.LocalLights = localLights
		input.GroundSplats = eventFrame.splats
		status = EffectSnapshot{Present: true, SystemDigest: info.Digest, Revision: info.Revision, TerrainOrder: info.TerrainOrder, StepSerial: info.StepSerial, PosePublishSerial: info.PosePublishSerial, ModelCount: uint64(len(objects.values)), DrawnShoreInstances: uint64(shoreDrawn), Runtime: candidate.Cost(), Ribbon: ribbonStatus}
		attachmentSnapshot(&status, attachments, attachmentSamples)
		premSnapshot(&status, premFrame.emitters, premFrame.drawn)
		eventSnapshot(&status, eventFrame)
		status.ShoreInstances, status.ShoreFamilyCounts, status.ShoreMaskHash, status.ShoreInstanceHash = shoreIdentity(chunks)
		status.ShoreMaintenance = append([]ShoreMaintenanceEvent(nil), d.shoreMaintenance...)
		status.ShoreMaintenanceTruncated = d.shoreMaintenanceTruncated
		status.ShoreScalars = shoreScalars
		status.Weather = weatherSummary(d)
		if status.Weather.Initialized {
			status.Weather.SampleSerial = stamp.SampleSerial
		}
		savedClock := *clock
		if e = checkCandidate(); e != nil {
			return e
		}
		if decide != nil && !decide(input, status) {
			return errEffectsCandidateAborted
		}
		// owner已决定接纳；此后只做原无失败交换，不能再由ctx取消撤回GPU输入。
		r.system = candidate
		r.poseSerial++
		objectSpare = d.objects.values
		d.objects, d.chunks, d.bindings, d.nativeAnchor = objects, chunks, bindings, anchor
		d.attachments = attachments
		d.prem, r.nextModel = premFrame.emitters, premFrame.nextModel
		eventFrame.commit()
		premFrame.commit()
		scalarSpare = d.scalarObjects.states
		d.scalarObjects, d.reframe = scalarObjects, false
		d.poseSuspended = false
		d.lastSnapshot, d.lastRibbonSnapshot = snapshot, ribbon
		d.lastBundle = &effectFrameBundle{input: input, status: status, camera: view.Revision, revision: d.revision, order: d.terrainOrder, clock: &savedClock}
		return nil
	})
	return input, status, deferred, err
}

func modelPublishWorkAllowed(scalar, ribbon, dnc uint64) bool {
	return dnc <= modelPublishMaxWorkSteps && scalar <= modelPublishMaxWorkSteps-dnc && ribbon <= modelPublishMaxWorkSteps-dnc-scalar
}

func shoreIdentity(chunks map[uint32][]effectModel) (uint64, [3]uint64, [32]byte, [32]byte) {
	mask, instances := sha256.New(), sha256.New()
	mask.Write([]byte("R13-shore-mask-v1\x00"))
	instances.Write([]byte("R13-shore-instance-v1\x00"))
	var count uint64
	var families [3]uint64
	// 每个模型共用前24字节的掩码字段，实例摘要再纳入其余身份和序列字段。
	var encoded [108]byte
	for _, index := range orderedShoreChunks(chunks) {
		for _, model := range chunks[index] {
			count++
			families[model.selection.Family]++
			binary.LittleEndian.PutUint32(encoded[:4], index)
			binary.LittleEndian.PutUint32(encoded[4:8], model.selection.CellX)
			binary.LittleEndian.PutUint32(encoded[8:12], model.selection.CellY)
			binary.LittleEndian.PutUint32(encoded[12:16], uint32(model.selection.Mask))
			binary.LittleEndian.PutUint32(encoded[16:20], uint32(model.selection.Family))
			binary.LittleEndian.PutUint32(encoded[20:24], math.Float32bits(model.selection.Rotation))
			binary.LittleEndian.PutUint64(encoded[24:32], model.key.ModelInstanceID)
			binary.LittleEndian.PutUint64(encoded[32:40], model.key.Generation)
			copy(encoded[40:72], model.asset.key[:])
			copy(encoded[72:104], model.asset.source[:])
			binary.LittleEndian.PutUint32(encoded[104:108], uint32(model.sequence))
			mask.Write(encoded[:24])
			instances.Write(encoded[:])
		}
	}
	var maskRoot, instanceRoot [32]byte
	mask.Sum(maskRoot[:0])
	instances.Sum(instanceRoot[:0])
	return count, families, maskRoot, instanceRoot
}

func ordinaryPRE2UpdateDue(id render.ObjectID, model *effectModel, frozen bool, culled doodadCullSelection) bool {
	if model.first || frozen || !model.pre2VisibilityF || culled == nil || !culled.Contains(id) {
		return true
	}
	return previewBucketChanged(id, uint32(model.currentMS), uint32(model.previousMS), ordinaryPreviewIntervalMS)
}

func effectPlaybackMatches(model *effectModel, anchor playbackAnchor, globalRevision uint64) bool {
	return model.ribbonAnchored && model.ribbonAnchor == anchor && model.ribbonGlobalRevision == globalRevision
}

func publishEffectModel(system *mdx.PRE2System, model *effectModel, asset render.ModelAsset, modelTime mdx.ClassicTime, camera mdx.ClassicCamera, paused bool) error {
	if asset.PRE2 == nil {
		return nil
	}
	delta := mdx.PRE2PublishDelta(model.currentMS, model.previousMS, model.first, paused)
	model.previousMS, model.first = model.currentMS, false
	// NativeAnimationHandleRetained包含静态PRE2，不用SEQS有无省掉可信FX尾写。
	// 本版没有外部sequence终止回调；若以后接回调，应保原中止时不覆盖缓存的分支。
	if err := system.PublishParamsUniformDelta(model.key, mdx.PRE2PublishInput{Time: modelTime, ModelWorld: model.world, Camera: camera, NodeDomain: asset.NodeDomain, VisibilityDomain: asset.VisibilityDomain, VisibilityPreF: model.pre2VisibilityF, NodePose: model.nodeResult}, delta); err != nil {
		return err
	}
	model.pre2VisibilityF = true
	return nil
}
