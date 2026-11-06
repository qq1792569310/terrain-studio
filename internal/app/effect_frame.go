package app

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 字节数只受表示范围约束，不再设置固定内存配额。
const effectMetadataLimit uint64 = math.MaxUint64
const effectFrozenLimit uint64 = 64 << 20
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
	MetadataBytes, FrozenBytes                            uint64
	ColdRetainedBytes                                     uint64
	ShoreMaintenance                                      []ShoreMaintenanceEvent
	ShoreMaintenanceTruncated                             bool
	ShoreScalars                                          [3]*ShoreScalarObservation
}

// 上界只读小型计数，不枚举粒子getter或为预算先复制整个运行目录。
func effectFrozenQuote(cost mdx.PRE2Cost) (uint64, error) {
	return terrainMemoryBytes(terrainMemoryPart{1, 4096}, terrainMemoryPart{cost.EmitterCount, 256}, terrainMemoryPart{cost.LiveParticles, 40})
}

func (d *effectDocument) metadataBytes() (uint64, error) {
	if d == nil {
		return 0, nil
	}
	parts := []terrainMemoryPart{{1, uint64(unsafe.Sizeof(*d)) + 4096}, {uint64(cap(d.points)), 7}, {uint64(len(d.assets)), uint64(unsafe.Sizeof(render.ModelAsset{})) + 128}, {uint64(len(d.objects)), uint64(unsafe.Sizeof(effectModel{})) + 128}, {uint64(len(d.bindings)), uint64(unsafe.Sizeof(effectBinding{})) + 96}, {uint64(len(d.chunks)), 128}}
	parts = append(parts, terrainMemoryPart{uint64(cap(d.shoreMaintenance)), uint64(unsafe.Sizeof(ShoreMaintenanceEvent{}))})
	// 普通结果的一份共享索引与两列独立指针仍由原逐实例保守上界覆盖，不混入MDX正文并集。
	parts = append(parts, terrainMemoryPart{uint64(len(d.scalarObjects)), uint64(unsafe.Sizeof(scalarObjectState{})) + uint64(unsafe.Sizeof(ScalarObservation{})) + uint64(unsafe.Sizeof(scalarResultBinding{})) + 384}, terrainMemoryPart{3, uint64(unsafe.Sizeof(ShoreScalarObservation{}))})
	// 当前readonly controller页和bundle目录只保存小值；最多当前/旧候选同时持有。
	parts = append(parts, terrainMemoryPart{uint64(len(d.objects)), uint64(unsafe.Sizeof(mdx.ModelPublicationInfo{})) + uint64(unsafe.Sizeof(render.ObjectID{})) + 128}, terrainMemoryPart{1, uint64(unsafe.Sizeof(effectFrameBundle{}))})
	for _, m := range d.objects {
		parts = append(parts, terrainMemoryPart{uint64(cap(m.deltas)), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
	}
	parts = append(parts, terrainMemoryPart{uint64(len(d.attachments)), uint64(unsafe.Sizeof(attachmentKey{})) + uint64(unsafe.Sizeof(attachmentInstance{})) + 128})
	for _, instance := range d.attachments {
		parts = append(parts, terrainMemoryPart{uint64(cap(instance.model.deltas)), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
	}
	parts = append(parts, d.premMetadataParts()...)
	parts = append(parts, d.eventMetadataParts()...)
	for _, models := range d.chunks {
		parts = append(parts, terrainMemoryPart{uint64(cap(models)), uint64(unsafe.Sizeof(effectModel{}))})
		for _, m := range models {
			parts = append(parts, terrainMemoryPart{uint64(cap(m.deltas)), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
		}
	}
	return terrainMemoryBytes(append(parts, terrainMemoryPart{1, d.scalarBytes})...)
}

func (r *ProcessRuntime) metadataQuote(replacement *effectDocument, extra uint64) (uint64, error) {
	total, sumErr := terrainMemoryBytes(terrainMemoryPart{1, extra}, terrainMemoryPart{1, r.ownerWorkspace})
	if sumErr != nil {
		return 0, fmt.Errorf("效果元数据字节数无法表示：%w：%w", mdx.ErrPRE2Budget, sumErr)
	}
	total, sumErr = terrainMemoryBytes(terrainMemoryPart{1, total}, terrainMemoryPart{uint64(len(r.coldCredits) + len(r.sceneCold)), uint64(unsafe.Sizeof(modelColdCredit{})) + 128}, terrainMemoryPart{uint64(len(r.prototypes)), uint64(unsafe.Sizeof(effectPrototype{})) + 128}, terrainMemoryPart{uint64(len(r.retained)), uint64(unsafe.Sizeof(effectColdRecord{})) + 128})
	if sumErr != nil {
		return 0, fmt.Errorf("效果元数据字节数无法表示：%w：%w", mdx.ErrPRE2Budget, sumErr)
	}
	for id, d := range r.documents {
		if replacement != nil && id == replacement.docID {
			continue
		}
		n, err := d.metadataBytes()
		if err != nil {
			return 0, err
		}
		if total > effectMetadataLimit || n > effectMetadataLimit-total {
			return 0, fmt.Errorf("效果元数据旧文档窗口：total=%d n=%d extra=%d ownerWorkspace=%d limit=%d：%w", total, n, extra, r.ownerWorkspace, effectMetadataLimit, mdx.ErrPRE2Budget)
		}
		total += n
	}
	if replacement != nil {
		n, err := replacement.metadataBytes()
		if err != nil || n > effectMetadataLimit || total > effectMetadataLimit-n {
			return 0, fmt.Errorf("效果元数据 replacement 窗口：total=%d n=%d extra=%d ownerWorkspace=%d limit=%d：%w", total, n, extra, r.ownerWorkspace, effectMetadataLimit, mdx.ErrPRE2Budget)
		}
		total += n
	}
	if total > effectMetadataLimit {
		return 0, fmt.Errorf("效果元数据末尾窗口：total=%d n=0 extra=%d ownerWorkspace=%d limit=%d：%w", total, extra, r.ownerWorkspace, effectMetadataLimit, mdx.ErrPRE2Budget)
	}
	return total, nil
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
	input, status, _, err := r.publishEffectsForScope(ctx, d, clock, view, now, true, extra...)
	return input, status, err
}

// scope只来自同owner的renderer；延期不接纳候选，也不代替第一次真实发布。
func (r *ProcessRuntime) publishEffectsForScope(ctx context.Context, d *effectDocument, clock *playbackClock, view render.ViewState, now time.Time, scopeReady bool, extra ...dncFrameWork) (render.ModelFrameInput, EffectSnapshot, bool, error) {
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
	err := r.run(ctx, func() error {
		if d.docID != clock.docID || view.Revision == 0 {
			return errors.New("效果发布Doc/相机身份无效")
		}
		// 同次B准备失败只重送已接纳正文；真实下一pose不以帧号去重。
		if b := d.lastBundle; b != nil && (b.pending || d.reframe) && b.revision == d.revision && b.order == d.terrainOrder && b.camera == view.Revision && b.input.SimulationRevision == clock.revision && weatherBundleCurrent(d, b.input) {
			if !scopeReady {
				deferred = true
				return nil
			}
			// 重送沿真实旧clock，FX不重做pose；仅新增DNC输入才占同一工作上限。
			dncSteps := dncWork.forGlobal(b.input.GlobalElapsedMS)
			if !modelPublishWorkAllowed(0, 0, dncSteps) {
				return fmt.Errorf("效果重送工作量：scalar=0 ribbon=0 dnc=%d limit=%d：%w", dncSteps, modelPublishMaxWorkSteps, mdx.ErrPRE2Budget)
			}
			if !d.hasPreparedModels() && d.weather == nil {
				input, status = b.input, b.status
				*clock = *b.clock
				return nil
			}
			var err error
			input, status, err = r.reframeEffects(d, clock, view)
			return err
		}
		if r.poseSerial == math.MaxUint64 || clock.lastSerial == math.MaxUint64 {
			return errors.New("效果发布序号已用尽")
		}
		owned, e := d.metadataBytes()
		if e != nil {
			return e
		}
		scalarQuote, scalarWork, e := d.scalarFrameQuote()
		if e != nil {
			return e
		}
		peak, e := terrainMemoryBytes(terrainMemoryPart{1, owned}, terrainMemoryPart{1, scalarQuote})
		if e != nil {
			return e
		}
		metadata, e := r.metadataQuote(d, peak)
		if e != nil {
			return e
		}
		cold, e := r.coldQuote(nil)
		if e != nil {
			return e
		}
		stamp := mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: r.stepSerial, PosePublishSerial: r.poseSerial + 1, CameraRevision: view.Revision}
		plan, reserveRuntime, reserveFrozen, e := r.planRibbonFrame(d, clock, ribbonStamp(stamp), true)
		if e != nil {
			return e
		}
		dncSteps := dncWork.forGlobal(clock.globalMS())
		if !modelPublishWorkAllowed(scalarWork, plan.work, dncSteps) {
			return fmt.Errorf("效果新发布工作量：scalar=%d ribbon=%d dnc=%d limit=%d metadata=%d metadataLimit=%d：%w", scalarWork, plan.work, dncSteps, modelPublishMaxWorkSteps, metadata, effectMetadataLimit, mdx.ErrPRE2Budget)
		}
		// PRE2本事件仅发布属性，不增长粒子；先为其新冻结副本与C目录预留。
		pre2Quote, e := effectFrozenQuote(r.system.Cost())
		if e != nil {
			return e
		}
		pre2Initial := pre2Quote
		pre2Quote, e = terrainMemoryBytes(terrainMemoryPart{1, pre2Quote}, terrainMemoryPart{uint64(len(d.shoreMaintenance)), uint64(unsafe.Sizeof(ShoreMaintenanceEvent{}))}, terrainMemoryPart{uint64(len(d.objects)), 256}, terrainMemoryPart{uint64(len(d.bindings)), 128})
		if e != nil {
			return e
		}
		totalReserve, e := terrainMemoryBytes(terrainMemoryPart{1, reserveFrozen}, terrainMemoryPart{1, pre2Quote})
		if e != nil {
			return e
		}
		candidate, e := r.beginEffects(stamp, reserveRuntime, totalReserve)
		if e != nil {
			return e
		}
		plan.system = candidate
		objects := cloneEffectObjects(d.objects)
		chunks := make(map[uint32][]effectModel, len(d.chunks))
		frozenClock := *clock
		frozenClock.water = nil
		frozenClock.ribbonPublished = nil
		frozenClock.scalarPublished = nil
		times := frozenModelTimes{clock: &frozenClock, timeline: clock.timelineMS(), global: clock.globalMS()}
		ordinaryStates, e := d.prepareOrdinaryNodes(clock, times, ribbonStamp(stamp), view.NativeCamera)
		if e != nil {
			return e
		}
		anchor := d.nativeAnchor
		if anchor.IsZero() {
			anchor = now
		}
		if now.Before(anchor) {
			return errors.New("模型整数毫秒时基倒退")
		}
		absolute := uint32(now.Sub(anchor) / time.Millisecond)
		frozen := clock.paused || clock.suspended || d.poseSuspended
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
		ids := make(map[render.ObjectID]uint64, len(objects))
		drawModels := make([]render.PRE2ModelIdentity, 0, len(objects)+len(derived))
		for _, id := range orderedEffectObjects(objects) {
			model := objects[id]
			if model.ribbon != nil {
				if e = plan.publish(&model, view.NativeCamera, true); e != nil {
					return e
				}
			} else {
				model.nodeResult = ordinaryStates[id].nodeResult
				model.currentMS = int32(absolute)
				modelTime, e := times.ResolveClassicTime(id, model.asset.key)
				if e != nil {
					return e
				}
				asset := d.assets[model.asset]
				anchor, anchored := clock.objects[id]
				if asset.PRE2 != nil {
					if !anchored {
						return errors.New("PRE2普通对象没有同代播放锚")
					}
					if !model.ribbonAnchored || model.ribbonAnchor != anchor || model.ribbonGlobalRevision != clock.ribbonGlobalRevision {
						model.pre2VisibilityF = false
					}
				}
				if e = publishEffectModel(candidate, &model, asset, modelTime, view.NativeCamera, frozen); e != nil {
					return e
				}
				if asset.PRE2 != nil {
					model.ribbonAnchor, model.ribbonAnchored = anchor, true
					model.ribbonGlobalRevision = clock.ribbonGlobalRevision
				}
			}
			objects[id] = model
			if model.definition != nil {
				ids[id] = model.key.ModelInstanceID
				drawModels = append(drawModels, render.PRE2ModelIdentity{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation})
			}
		}
		for _, model := range derived {
			if d.assets[playbackAsset{model.Asset, model.SourceKey}].PRE2 != nil {
				drawModels = append(drawModels, render.PRE2ModelIdentity{ModelInstanceID: model.ModelInstanceID, Generation: model.Generation})
			}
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
		// 只前移候选初始化；普通scalar与EVTS越键仍在PREM之后原位置执行。
		eventFrame, e := r.newEventFrame(d, clock, candidate, plan, attachmentFrame, derived, modelPublishMaxWorkSteps-scalarWork-plan.work-dncSteps, pre2Quote-pre2Initial-uint64(len(d.bindings))*128, ribbonStamp(stamp), view.NativeCamera, absolute, frozen)
		if e != nil {
			return e
		}
		premFrame, e := r.preparePREM(d, clock, objects, chunks, attachments, eventFrame, ribbonStamp(stamp), view.NativeCamera, absolute, frozen)
		if e != nil {
			return e
		}
		defer premFrame.abort()
		derived = premFrame.derived
		scalarObjects, scalarReadout, e := d.prepareOrdinaryScalars(clock, times, objects, ribbonStamp(stamp), ordinaryStates)
		if e != nil {
			return e
		}
		// R84：EVTS越键只在全部父姿态之后；SPN子实例同为派生模型，局部灯随后一并采样。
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
		for _, model := range objects {
			currentModels[model.key.ModelInstanceID] = true
		}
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
			if currentModels[id] || candidate.ModelReferences(key) > 0 {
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
		if e = eventFrame.refreshFrozenReserve(bindings); e != nil {
			return e
		}
		pre2Quote = eventFrame.pre2Reserve
		if len(premFrame.emitters) != 0 || eventFrame.born != 0 || eventFrame.attachments != nil && len(eventFrame.attachments.prepared) != 0 {
			if e = eventFrame.narrowBudget(0, 0, nil); e != nil {
				return e
			}
		}
		ribbon, publications, ribbonIDs, ribbonDraw, e := plan.snapshot(objects, chunks, attachments, eventFrame.ribbonModels()...)
		if e != nil {
			return e
		}
		// 快照预留已变成实际Snapshot根，末次收窄只再计实际正文；不回扩PRE2当前额度。
		plan.reserveFrozen -= plan.snapshotReserve
		plan.snapshotReserve = 0
		for _, model := range derived {
			if d.assets[playbackAsset{model.Asset, model.SourceKey}].Ribbon != nil {
				ribbonDraw = append(ribbonDraw, render.RibbonModelIdentity{ModelInstanceID: model.ModelInstanceID, Generation: model.Generation})
			}
		}
		if len(premFrame.emitters) != 0 || eventFrame.born != 0 || eventFrame.attachments != nil && len(eventFrame.attachments.prepared) != 0 {
			if e = eventFrame.narrowBudget(0, 0, ribbon); e != nil {
				return e
			}
		}
		snapshot, e := candidate.SnapshotForRender(mdx.PRE2SnapshotInput{Stamp: stamp})
		if e != nil {
			return e
		}
		info := snapshot.Info()
		ribbonStatus := RibbonRuntimeSnapshot{}
		if ribbon != nil {
			ribbonInfo := ribbon.Info()
			ribbonStatus.Present = true
			ribbonStatus.Digest, ribbonStatus.ClockDigest = ribbonInfo.Digest, ribbonInfo.ClockDigest
			ribbonStatus.Owned, e = r.ownedRibbonRoots([]mdx.RibbonBudgetRoot{{Snapshot: ribbon}})
			if e != nil {
				return e
			}
			add := func(m effectModel) {
				if m.ribbon != nil {
					v := m.ribbon.Cost()
					ribbonStatus.Runtime.ModelCount += v.ModelCount
					ribbonStatus.Runtime.EmitterCount += v.EmitterCount
					ribbonStatus.Runtime.PointCapacity += v.PointCapacity
					ribbonStatus.Runtime.LivePairs += v.LivePairs
					ribbonStatus.Runtime.MetadataBytes += v.MetadataBytes
					ribbonStatus.Runtime.OwnedBytes += v.OwnedBytes
				}
			}
			for _, m := range objects {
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
		proposed := *d
		proposed.scalarObjects, proposed.chunks, proposed.lastBundle = scalarObjects, chunks, nil
		proposed.attachments, proposed.prem = attachments, premFrame.emitters
		proposed.events = eventFrame.proposed()
		// 每帧只记上界（不低估），精确去重留给维护/重送检查点。
		scalarBytes, e := proposed.scalarUpperBytes()
		if e != nil {
			return e
		}
		// 所有候选、目录和两个快照完整成功后才一次接纳。
		r.system = candidate
		r.poseSerial++
		d.objects, d.chunks, d.bindings, d.nativeAnchor = objects, chunks, bindings, anchor
		d.attachments = attachments
		d.prem, r.nextModel = premFrame.emitters, premFrame.nextModel
		eventFrame.commit()
		premFrame.commit()
		d.scalarObjects, d.reframe = scalarObjects, false
		d.scalarBytes = scalarBytes
		d.poseSuspended = false
		d.lastSnapshot, d.lastRibbonSnapshot, d.frozenBytes = snapshot, ribbon, pre2Quote
		clock.lastSerial = stamp.SampleSerial
		clock.ribbonPublished = ribbonPlaybackReadout(objects)
		clock.scalarPublished = scalarReadout
		input = render.ModelFrameInput{DocID: clock.docID, SimulationRevision: clock.revision, SampleSerial: stamp.SampleSerial, TimelineMS: clock.timelineMS(), GlobalElapsedMS: clock.globalMS(), Times: times, Water: clock.water.input(), PRE2: snapshot, PRE2Bindings: bindings, PRE2ObjectInstances: ids, DerivedModels: derived, PRE2DrawModels: drawModels, Ribbon: ribbon, RibbonBindings: bindings, RibbonObjectInstances: ribbonIDs, RibbonDrawModels: ribbonDraw, ModelPublications: publications}
		input.ScalarResults, input.NodePoses = freezeOrdinaryResults(scalarObjects, scalarReadout)
		input.Weather = freezeWeather(d, stamp)
		input.PosePublishSerial = stamp.PosePublishSerial
		input.LocalLights = localLights
		input.GroundSplats = eventFrame.splats
		status = EffectSnapshot{Present: true, SystemDigest: info.Digest, Revision: info.Revision, TerrainOrder: info.TerrainOrder, StepSerial: info.StepSerial, PosePublishSerial: info.PosePublishSerial, ModelCount: uint64(len(objects)), DrawnShoreInstances: uint64(shoreDrawn), Runtime: candidate.Cost(), MetadataBytes: metadata, FrozenBytes: pre2Quote, ColdRetainedBytes: cold, Ribbon: ribbonStatus}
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
	for _, index := range orderedShoreChunks(chunks) {
		for _, model := range chunks[index] {
			count++
			families[model.selection.Family]++
			for _, h := range []interface{ Write([]byte) (int, error) }{mask, instances} {
				for _, v := range []uint32{index, model.selection.CellX, model.selection.CellY, uint32(model.selection.Mask), uint32(model.selection.Family), math.Float32bits(model.selection.Rotation)} {
					h.Write(binary.LittleEndian.AppendUint32(nil, v))
				}
			}
			instances.Write(binary.LittleEndian.AppendUint64(nil, model.key.ModelInstanceID))
			instances.Write(binary.LittleEndian.AppendUint64(nil, model.key.Generation))
			instances.Write(model.asset.key[:])
			instances.Write(model.asset.source[:])
			instances.Write(binary.LittleEndian.AppendUint32(nil, uint32(model.sequence)))
		}
	}
	var a, b [32]byte
	copy(a[:], mask.Sum(nil))
	copy(b[:], instances.Sum(nil))
	return count, families, a, b
}

func publishEffectModel(system *mdx.PRE2System, model *effectModel, asset render.ModelAsset, modelTime mdx.ClassicTime, camera mdx.ClassicCamera, paused bool) error {
	if asset.PRE2 == nil {
		return nil
	}
	delta := mdx.PRE2PublishDelta(model.currentMS, model.previousMS, model.first, paused)
	model.previousMS, model.first = model.currentMS, false
	// NativeAnimationHandleRetained包含静态PRE2，不用SEQS有无省掉可信FX尾写。
	// 本版没有外部sequence终止回调；若以后接回调，应保原中止时不覆盖缓存的分支。
	deltas := append([]mdx.PRE2EmitterDelta(nil), model.deltas...)
	for n := range deltas {
		deltas[n].Seconds = delta
	}
	model.deltas = deltas
	if err := system.PublishParams(model.key, mdx.PRE2PublishInput{Time: modelTime, ModelWorld: model.world, Camera: camera, Deltas: deltas, NodeDomain: asset.NodeDomain, VisibilityDomain: asset.VisibilityDomain, VisibilityPreF: model.pre2VisibilityF, NodePose: model.nodeResult}); err != nil {
		return err
	}
	model.pre2VisibilityF = true
	return nil
}
