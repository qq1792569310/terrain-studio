package app

import (
	"errors"
	"math"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// V3政策上限：每Doc活SPN子实例≤128、单帧新生成≤32，超出丢弃计数；贴地splat总数≤1000（原池容量），超出先逐最旧。
const (
	eventMaxSpawns         = 128
	eventMaxSpawnsPerFrame = 32
	eventMaxSplats         = 1000
)

// 游标身份含父真实实例ID／代；普通对象另带ObjectID，父换代即新游标（新锚点）。
type eventCursorKey struct {
	ordinary          bool
	object            render.ObjectID
	model, generation uint64
}

// lastTo为上次已接纳帧的展开相对时间；global按GLBS槽记上次展开帧；stale为父本帧未pose。
type eventCursor struct {
	anchor   playbackAnchor
	lastTo   int64
	globalMS uint32
	global   map[int32]int64
	stale    bool
}

type eventSpawn struct {
	model  effectModel
	anchor playbackAnchor
	time   mdx.ClassicTime
	drawn  bool
}

// birth为出生时的模型时间轴毫秒；暂停冻结时间轴即冻结寿命。
type eventSplat struct {
	layer   render.GroundSplatLayer
	texture render.AssetKey
	center  [2]float32
	axis    [2]float32
	half    float32
	birth   int64
	binding render.EventResourceBinding
	// R89：出生时落水（binding.Splat已换成Water别名行），z为当时水皮高。
	water bool
	z     float32
}

type EventCounters struct {
	Fired, Spawned, SpawnsDropped, SplatsCreated, SplatsEvicted, Unresolved uint64
}

type eventState struct {
	cursors  map[eventCursorKey]eventCursor
	spawns   []eventSpawn
	splats   []eventSplat
	counters EventCounters
}

// 一次pose事件的候选；接纳点与PREM同一处提交，随机事务共享premFrame。
type eventFrame struct {
	r                                                       *ProcessRuntime
	d                                                       *effectDocument
	plan                                                    *ribbonFrameContext
	prem                                                    *premFrame
	system                                                  *mdx.PRE2System
	state                                                   eventState
	derived                                                 []render.DerivedModelFrame
	drawModels                                              []render.PRE2ModelIdentity
	bindings                                                map[uint64]effectBinding
	splats                                                  []render.GroundSplat
	directory                                               map[render.LogicalSourceKey]effectPrototype
	nextPrototype                                           uint64
	born                                                    uint32
	absolute                                                uint32
	timeline                                                int64
	global                                                  uint32
	frozen                                                  bool
	stamp                                                   mdx.RibbonFrameStamp
	camera                                                  mdx.ClassicCamera
	globalRev                                               uint64
	clock                                                   map[playbackAsset]playbackDefinition
	attachments                                             *attachmentFrame
	workRemaining, pre2Reserve, pre2Overhead, birthMetadata uint64
	// 新生根在加入spawns之前也必须进入实际银行；仅本帧持有，不形成历史链。
	birthModels []effectModel
	// 旧活槽与旧附件已进原scalarFrameQuote；晚生／复生仅补本帧未预付的实际实例。
	poseQuoted map[mdx.PRE2ModelKey]bool
}

func (d *effectDocument) hasEvents() bool {
	if d.events != nil && (len(d.events.spawns) != 0 || len(d.events.splats) != 0) {
		return true
	}
	for _, asset := range d.assets {
		if asset.Events != nil && len(asset.EventResources) != 0 {
			return true
		}
	}
	return false
}

// 父的一次本帧观察：普通对象／岸浪／附件统一成锚点、姿态与可见性。
type eventSource struct {
	key      eventCursorKey
	asset    playbackAsset
	anchor   playbackAnchor
	timeline int64
	pose     *mdx.NodePoseResult
	world    [16]float32
	posed    bool
	visible  bool
}

// 共享kkwerand事务在首个PREM出生或首个SPN构造时开启。
func (f *premFrame) txn() error {
	if f.tx != nil {
		return nil
	}
	tx, err := f.random.Begin()
	if err == nil {
		f.tx = tx
	}
	return err
}

// 仅前移候选初始化给PREM共用；事件越键仍由prepareEvents在普通标量之后执行。
func (r *ProcessRuntime) newEventFrame(d *effectDocument, clock *playbackClock, system *mdx.PRE2System, plan *ribbonFrameContext, attachments *attachmentFrame, derived []render.DerivedModelFrame, workRemaining, pre2Overhead uint64, stamp mdx.RibbonFrameStamp, camera mdx.ClassicCamera, absolute uint32, frozen bool) (*eventFrame, error) {
	f := &eventFrame{r: r, d: d, plan: plan, system: system, derived: derived, nextPrototype: r.nextPrototype, absolute: absolute, timeline: clock.timelineMS(), global: clock.globalMS(), frozen: frozen, stamp: stamp, camera: camera, globalRev: clock.ribbonGlobalRevision, clock: clock.assets, bindings: map[uint64]effectBinding{}, attachments: attachments, workRemaining: workRemaining, pre2Overhead: pre2Overhead}
	if err := f.refreshFrozenReserve(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *eventFrame) prepareEvents(states map[render.ObjectID]scalarObjectState, chunks map[uint32][]effectModel, shoreDrawn int) error {
	d, clock, system, attachments := f.d, f.plan.clock, f.system, f.attachments
	if !d.hasEvents() {
		return nil
	}
	// 先冻结原普通/岸浪附件的callback名单，事件阶段新接的SPN树另按DFS续入。
	var initialAttachments []attachmentKey
	if attachments != nil {
		initialAttachments = orderedAttachmentKeys(attachments.instances)
	}
	f.state.cursors = make(map[eventCursorKey]eventCursor)
	if old := d.events; old != nil {
		f.state.counters = old.counters
		for _, s := range old.spawns {
			done, err := f.finished(s)
			if err != nil {
				return err
			}
			if done {
				// 原76C710播一次后精灵销毁；PRE2退休后旧粒子随原706330只养尾不画。
				if s.model.definition != nil {
					if err = system.RetireInstance(s.model.key); err != nil {
						return err
					}
				}
				continue
			}
			if err = f.prepareSpawn(&s, false); err != nil {
				return err
			}
			f.state.spawns = append(f.state.spawns, s)
		}
		f.state.splats = append([]eventSplat(nil), old.splats...)
	}
	// visit对无事件资源的实例直接返回、无副作用；先滤掉它们再排序，访问序与结果不变，
	// 大图上免去对全部放置的排序与逐个访问。
	ids := make([]render.ObjectID, 0, len(states))
	for id, state := range states {
		if asset := f.d.assets[state.asset]; asset.Events != nil && len(asset.EventResources) != 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		if ids[i].Slot != ids[j].Slot {
			return ids[i].Slot < ids[j].Slot
		}
		return ids[i].Generation < ids[j].Generation
	})
	// prepareOrdinaryScalars已把带RIBB对象的nodeResult换成本帧publication pose。
	for _, id := range ids {
		state := states[id]
		anchor := clock.objects[id]
		src := eventSource{key: eventCursorKey{ordinary: true, object: id}, asset: state.asset, anchor: anchor, timeline: f.timeline, pose: state.nodeResult, world: state.world, visible: state.opacity != 0}
		src.posed = f.published(src.pose)
		if err := f.visit(src); err != nil {
			return err
		}
	}
	drawnShore := make(map[uint64]bool, shoreDrawn)
	for _, m := range f.derived[:shoreDrawn] {
		drawnShore[m.ModelInstanceID] = true
	}
	// 岸浪自有sequenceElapsed钟：锚点timeline恒0，相对时间即该钟（与resolveAnchor同域）。
	for _, index := range orderedShoreChunks(chunks) {
		for _, m := range chunks[index] {
			src := eventSource{key: eventCursorKey{model: m.key.ModelInstanceID, generation: m.key.Generation}, asset: m.asset, anchor: playbackAnchor{asset: m.asset, sequence: m.sequence, frame: m.sequenceStart}, timeline: m.sequenceElapsed, pose: m.nodeResult, world: m.world, visible: drawnShore[m.key.ModelInstanceID]}
			src.posed = m.ribbon == nil && f.published(src.pose)
			if err := f.visit(src); err != nil {
				return err
			}
		}
	}
	// 原ATCH继承父callback userdata（V2注记）：附件子实例按自身锚点同样越键。
	for _, key := range initialAttachments {
		instance := attachments.instances[key]
		if instance.prem {
			continue
		}
		m := instance.model
		src := eventSource{key: eventCursorKey{model: m.key.ModelInstanceID, generation: m.key.Generation}, asset: m.asset, anchor: instance.anchor, timeline: f.timeline, pose: m.nodeResult, world: m.world, visible: instance.drawn}
		src.posed = m.ribbon == nil && instance.anchor.asset != (playbackAsset{}) && f.published(src.pose)
		if err := f.visit(src); err != nil {
			return err
		}
	}
	// SPN根先按出生序callback，再续实际pose的SPN附件DFS；同帧新增子孙继续入列，沿用32出生／128存活上限。
	spawnIndex, attachmentIndex := 0, 0
	for spawnIndex < len(f.state.spawns) || f.attachments != nil && attachmentIndex < len(f.attachments.prepared) {
		for spawnIndex < len(f.state.spawns) {
			s := f.state.spawns[spawnIndex]
			spawnIndex++
			m := s.model
			src := eventSource{key: eventCursorKey{model: m.key.ModelInstanceID, generation: m.key.Generation}, asset: m.asset, anchor: s.anchor, timeline: f.timeline, pose: m.nodeResult, world: m.world, visible: s.drawn}
			src.posed = m.ribbon == nil && s.drawn && f.published(src.pose)
			if err := f.visit(src); err != nil {
				return err
			}
		}
		for f.attachments != nil && attachmentIndex < len(f.attachments.prepared) {
			key := f.attachments.prepared[attachmentIndex]
			attachmentIndex++
			instance := f.attachments.instances[key]
			if instance.prem {
				continue
			}
			m := instance.model
			src := eventSource{key: eventCursorKey{model: m.key.ModelInstanceID, generation: m.key.Generation}, asset: m.asset, anchor: instance.anchor, timeline: f.timeline, pose: m.nodeResult, world: m.world, visible: instance.drawn}
			src.posed = m.ribbon == nil && instance.anchor.asset != (playbackAsset{}) && f.published(src.pose)
			if err := f.visit(src); err != nil {
				return err
			}
		}
	}
	if n := len(f.state.splats) - eventMaxSplats; n > 0 {
		f.state.splats = append([]eventSplat(nil), f.state.splats[n:]...)
		f.state.counters.SplatsEvicted += uint64(n)
	}
	f.splats = make([]render.GroundSplat, 0, len(f.state.splats))
	live := f.state.splats[:0]
	for _, s := range f.state.splats {
		splat, alive := f.splatVisual(s)
		if !alive {
			continue
		}
		live = append(live, s)
		f.splats = append(f.splats, splat)
	}
	f.state.splats = live
	return nil
}

func (f *eventFrame) published(pose *mdx.NodePoseResult) bool {
	info := pose.Info()
	return pose != nil && info.Published && info.SampleSerial == f.stamp.SampleSerial && info.PosePublishSerial == f.stamp.PosePublishSerial
}

// V3政策：SPN子实例沿自身默认序列播一次；展开时间超过序列跨度（含循环序列）即退休，无序列者只活一帧。
func (f *eventFrame) finished(s eventSpawn) (bool, error) {
	metadata, ok := f.clock[s.model.asset]
	if !ok {
		return false, errors.New("SPN子模型不属于当前时钟目录")
	}
	sequence, err := sequenceByID(metadata, s.anchor.sequence)
	if err != nil {
		return false, err
	}
	return f.timeline-s.anchor.timeline > int64(sequence.End)-int64(s.anchor.frame), nil
}

// 子实例世界=T(事件位置)·父实例朝向／缩放（原76C710取父sub_6F1859D0/185A40）；不随父隐藏或移除。
// 带RIBB者沿附件child：本帧ribbon发布出时基，主网格／PRE2借其pose（首发布seek到默认序列起点）。
func (f *eventFrame) prepareSpawn(s *eventSpawn, birth bool) error {
	m := &s.model
	appearance, err := attachmentAppearance(render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255}, war3ModelWorld(m.world), 1)
	if err != nil {
		return err
	}
	m.appearance = appearance
	modelTime, err := resolveAnchor(s.anchor, f.clock[m.asset], f.timeline, f.global)
	if err != nil {
		return err
	}
	if m.ribbon != nil {
		if err = f.plan.publish(m, f.camera, true); err != nil {
			return err
		}
		modelTime = m.publication.ClassicInput(appearance.Opacity).Time
	}
	asset := f.d.assets[m.asset]
	if err = f.d.prepareDerivedNodes(m, modelTime, f.stamp, f.camera, f.globalRev); err != nil {
		return err
	}
	m.currentMS = int32(f.absolute)
	// 带RIBB者的PRE2节点已由ribbon发布hook写入，不再另发一次参数。
	if m.ribbon == nil {
		if err = publishEffectModel(f.system, m, asset, modelTime, f.camera, f.frozen); err != nil {
			return err
		}
	}
	if err = f.d.prepareDerivedScalar(m, modelTime, f.stamp.PosePublishSerial, appearance.Opacity); err != nil {
		return err
	}
	s.time, s.drawn = modelTime, true
	f.derived = append(f.derived, render.DerivedModelFrame{ModelInstanceID: m.key.ModelInstanceID, Generation: m.key.Generation, Asset: m.asset.key, SourceKey: m.asset.source, World: war3ModelWorld(m.world), Appearance: appearance, Time: modelTime, DrawOrdinal: uint32(len(f.derived)), Publication: m.publication, ScalarResult: m.scalarResult, NodePose: m.nodeResult})
	if m.definition != nil {
		f.drawModels = append(f.drawModels, render.PRE2ModelIdentity{ModelInstanceID: m.key.ModelInstanceID, Generation: m.key.Generation})
	}
	// RIBB渲染同按ModelInstanceID取可信绑定；纯GEOS＋RIBB子实例也要登记。
	if m.definition != nil || m.ribbon != nil {
		f.bindings[m.key.ModelInstanceID] = effectBinding{m.asset, m.key.Generation, m.definition}
	}
	// SPN共同pose已就绪；沿同一PREM候选续旧池、分配ID与随机事务，派生目录就近接回。
	f.prem.derived = f.derived
	if err = f.prem.visit(f.d, false, render.ObjectID{}, *m, s.drawn, appearance); err != nil {
		return err
	}
	f.derived = f.prem.derived
	return f.prepareModelAttachments(*m, s.drawn, birth, false)
}

// SPN与PREM仍沿原附件DFS；PREM来源按实例标记，只补实际同帧姿态和下层PREM。
func (f *eventFrame) prepareModelAttachments(m effectModel, visible, birth, prem bool) error {
	if len(f.d.assets[m.asset].AttachmentModels) == 0 {
		return nil
	}
	frame := f.attachmentFrame()
	beforeBirth := frame.premBirth
	frame.premBirth = prem && birth
	defer func() { frame.premBirth = beforeBirth }()
	frame.derived = f.derived
	source := f.d.attachments
	if prem {
		frame.retainPREM(source, derivedAttachmentParent(m), m)
	}
	if prem || birth {
		source = frame.instances
	}
	start := len(frame.prepared)
	if err := frame.walk(source, derivedAttachmentParent(m), m, visible, true, birth); err != nil {
		return err
	}
	f.derived = frame.derived
	for _, key := range frame.prepared[start:] {
		instance := frame.instances[key]
		child := instance.model
		if child.definition != nil || child.ribbon != nil {
			f.bindings[child.key.ModelInstanceID] = effectBinding{child.asset, child.key.Generation, child.definition}
		}
		if instance.drawn && child.definition != nil {
			f.drawModels = append(f.drawModels, render.PRE2ModelIdentity{ModelInstanceID: child.key.ModelInstanceID, Generation: child.key.Generation})
		}
		f.prem.derived = f.derived
		if err := f.prem.visit(f.d, false, render.ObjectID{}, child, instance.drawn, instance.appearance, prem && birth); err != nil {
			return err
		}
		f.derived = f.prem.derived
	}
	return nil
}

// 惰性局部frame只在真实SPN附件出现时创建，空普通帧沿原nil快路。
func (f *eventFrame) attachmentFrame() *attachmentFrame {
	if f.attachments == nil {
		f.attachments = &attachmentFrame{d: f.d, system: f.system, plan: f.plan, clock: f.plan.clock, stamp: f.stamp, camera: f.camera, frozen: f.frozen, instances: make(map[attachmentKey]attachmentInstance), samples: make([]AttachmentObservation, 0, 8)}
	}
	f.attachments.effects = f
	f.attachments.late = true
	return f.attachments
}

// 实际候选根只汇集本帧已触及的目录；旧根和旧bundle由ribbonOwned按物理身份另行合并。
func (f *eventFrame) candidateModels() []effectModel {
	models := make([]effectModel, 0, len(f.plan.visited)+len(f.birthModels))
	if f.attachments != nil {
		for _, instance := range f.attachments.instances {
			models = append(models, instance.model)
		}
	}
	for _, spawn := range f.state.spawns {
		models = append(models, spawn.model)
	}
	models = append(models, f.birthModels...)
	if f.prem != nil {
		for _, emitter := range f.prem.emitters {
			for _, slot := range emitter.slots {
				if slot.model.key.ModelInstanceID != 0 {
					models = append(models, slot.model)
				}
			}
		}
	}
	for _, model := range f.plan.visited {
		models = append(models, model)
	}
	return models
}

// 构造增长的PRE2冻结目录以当前候选计；普通metadata组成沿本次原报价，不把birth前数冒实际。
func (f *eventFrame) refreshFrozenReserve(finalBindings ...frozenEffectBindings) error {
	bytes, err := effectFrozenQuote(f.system.Cost())
	if err != nil {
		return err
	}
	bindings := uint64(len(f.d.bindings))
	for id := range f.bindings {
		if _, old := f.d.bindings[id]; !old {
			bindings++
		}
	}
	if len(finalBindings) != 0 {
		bindings = uint64(len(finalBindings[0]))
	}
	f.pre2Reserve, err = terrainMemoryBytes(terrainMemoryPart{1, bytes}, terrainMemoryPart{1, f.pre2Overhead}, terrainMemoryPart{bindings, 128})
	return err
}

func (f *eventFrame) narrowBudget(runtimeReserve, frozenReserve uint64, snapshot *mdx.RibbonRenderSnapshot) error {
	models := f.candidateModels()
	roots := make([]*mdx.RibbonModelState, 0, len(models))
	for _, model := range models {
		if model.ribbon != nil {
			roots = append(roots, model.ribbon)
		}
	}
	owned, err := f.r.ribbonOwned(roots, f.directory, snapshot)
	if err != nil {
		return err
	}
	frozen, err := f.r.frozenOwned()
	if err != nil {
		return err
	}
	used, err := terrainMemoryBytes(terrainMemoryPart{1, owned.ModelBytes}, terrainMemoryPart{1, f.plan.reserveRuntime}, terrainMemoryPart{1, runtimeReserve})
	if err != nil || used >= modelRuntimeLimitBytes {
		return mdx.ErrRibbonBudget
	}
	frozen, err = terrainMemoryBytes(terrainMemoryPart{1, frozen}, terrainMemoryPart{1, owned.PublicationBytes}, terrainMemoryPart{1, owned.SnapshotBytes}, terrainMemoryPart{1, f.plan.reserveFrozen}, terrainMemoryPart{1, f.pre2Reserve}, terrainMemoryPart{1, frozenReserve})
	if err != nil || frozen >= effectFrozenLimit {
		return mdx.ErrRibbonBudget
	}
	counts, err := f.r.ribbonCounts(models...)
	if err != nil {
		return err
	}
	for key, prototype := range f.directory {
		if f.r.prototypes[key].Ribbon == nil && prototype.Ribbon != nil {
			c := prototype.Ribbon.Cost()
			counts.EmitterCount += c.EmitterCount
			counts.PointCapacity += c.PointCapacity
			if prototype.Definition == nil {
				counts.ModelCount++
			}
		}
	}
	pre2 := f.system.Cost()
	if counts.EmitterCount >= modelMaxEmitters || counts.PointCapacity > modelMaxPointCapacity || counts.ModelCount+pre2.ModelCount+pre2.PrototypeCount > modelMaxModels {
		return mdx.ErrRibbonBudget
	}
	stamp := mdx.PRE2ClockStamp{DocID: f.stamp.DocID, Revision: f.stamp.Revision, TerrainOrder: f.stamp.TerrainOrder, SimulationRevision: f.stamp.SimulationRevision, SampleSerial: f.stamp.SampleSerial, StepSerial: f.r.stepSerial, PosePublishSerial: f.stamp.PosePublishSerial, CameraRevision: f.stamp.CameraRevision}
	return f.system.NarrowStepBudget(stamp, mdx.PRE2Budget{MaxRuntimeBytes: modelRuntimeLimitBytes - used, MaxSnapshotBytes: effectFrozenLimit - frozen, MaxEmitters: modelMaxEmitters - counts.EmitterCount})
}

// 构造与late pose仍消费原工作/元数据域。这里只建立报价视图，不构造实例或采样结果。
func (f *eventFrame) quoteBirth(assets []render.ModelAsset, prem ...bool) error {
	directory := f.directory
	if directory == nil {
		directory = f.r.prototypes
	}
	runtime, frozen, work, err := f.r.quoteRibbonConstruction(assets, f.system, directory, f.candidateModels())
	if err != nil {
		return err
	}
	// 新PRE2的prototype/instance emitter都会进入同次Snapshot，先付冻结目录增长再构造。
	seenPRE2 := map[render.LogicalSourceKey]bool{}
	var emitters uint64
	for _, asset := range assets {
		if asset.PRE2 == nil {
			continue
		}
		copies := uint64(1)
		if directory[asset.RuntimeSourceKey].Definition == nil && !seenPRE2[asset.RuntimeSourceKey] {
			copies++
			seenPRE2[asset.RuntimeSourceKey] = true
		}
		emitters, err = terrainMemoryBytes(terrainMemoryPart{1, emitters}, terrainMemoryPart{copies, uint64(asset.PRE2.Info().EmitterCount)})
		if err != nil {
			return err
		}
	}
	frozen, err = terrainMemoryBytes(terrainMemoryPart{1, frozen}, terrainMemoryPart{emitters, 256})
	if err != nil {
		return err
	}
	parts := []terrainMemoryPart{{uint64(len(assets)), uint64(unsafe.Sizeof(eventSpawn{})) + uint64(unsafe.Sizeof(attachmentKey{})) + uint64(unsafe.Sizeof(attachmentInstance{})) + uint64(unsafe.Sizeof(render.DerivedModelFrame{})) + 512}}
	for _, asset := range assets {
		if asset.PRE2 != nil {
			parts = append(parts, terrainMemoryPart{uint64(asset.PRE2.Info().EmitterCount), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
		}
	}
	bytes, err := terrainMemoryBytes(parts...)
	if err != nil {
		return err
	}
	release, err := f.r.holdEffectWorkspace(bytes)
	if err != nil {
		return err
	}
	defer release()
	quote := effectDocument{assets: f.d.assets, events: &eventState{}}
	for _, asset := range assets {
		// RIBB未预报价的姿态及其后代不在出生帧执行；此处按全部非RIBB上界预付，绝不漏账。
		if asset.Ribbon == nil && len(prem) == 0 {
			quote.events.spawns = append(quote.events.spawns, eventSpawn{model: effectModel{asset: playbackAsset{asset.Key, asset.SourceKey}}})
			if asset.PRE2 != nil {
				n, e := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
				if e != nil {
					return e
				}
				work, e = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{1, n})
				if e != nil {
					return e
				}
			}
		}
	}
	publication, poseWork, err := quote.scalarFrameQuote()
	if err != nil {
		return err
	}
	work, err = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{1, poseWork})
	if err != nil || work > f.workRemaining {
		return mdx.ErrPRE2Budget
	}
	metadata, err := terrainMemoryBytes(terrainMemoryPart{1, f.birthMetadata}, terrainMemoryPart{1, bytes}, terrainMemoryPart{1, publication})
	if err != nil {
		return err
	}
	if _, err = f.r.metadataQuote(f.d, metadata); err != nil {
		return err
	}
	if err = f.narrowBudget(runtime, frozen, nil); err != nil {
		return err
	}
	f.workRemaining -= work
	f.birthMetadata = metadata
	return nil
}

// PREM本次实际pose前补付报价：RIBB节点已含在QuoteUpdate，标量／灯／附件仍沿原单根叶。
func (f *eventFrame) quotePREMPose(m effectModel) error {
	if f.poseQuoted == nil {
		f.poseQuoted = make(map[mdx.PRE2ModelKey]bool)
		_ = f.d.visitPREMModels(true, func(old effectModel) error { f.poseQuoted[old.key] = true; return nil })
		for _, instance := range f.d.attachments {
			f.poseQuoted[instance.model.key] = true
		}
	}
	var bytes, work uint64
	if !f.poseQuoted[m.key] {
		quote := effectDocument{assets: f.d.assets, events: &eventState{spawns: []eventSpawn{{model: m}}}}
		var err error
		bytes, work, err = quote.scalarFrameQuote()
		if err != nil {
			return err
		}
	}
	before := f.plan.work
	if err := f.plan.add(m, true); err != nil {
		return err
	}
	work, err := terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{1, f.plan.work - before})
	if err != nil || work > f.workRemaining {
		return mdx.ErrPRE2Budget
	}
	metadata, err := terrainMemoryBytes(terrainMemoryPart{1, f.birthMetadata}, terrainMemoryPart{1, bytes})
	if err != nil {
		return err
	}
	if _, err = f.r.metadataQuote(f.d, metadata); err != nil {
		return err
	}
	if err = f.refreshFrozenReserve(); err != nil {
		return err
	}
	if err = f.narrowBudget(0, 0, nil); err != nil {
		return err
	}
	f.workRemaining -= work
	f.birthMetadata, f.poseQuoted[m.key] = metadata, true
	return nil
}

// 本帧已发布pose的SPN RIBB状态，按出生次序并入ribbon快照。
func (f *eventFrame) ribbonModels() []effectModel {
	models := eventRibbonModels(&f.state)
	if f.prem != nil {
		models = append(models, premRibbonModels(f.prem.emitters)...)
	}
	return models
}

// 越键：新锚点（首见、换序列、seek、换代）从锚点帧含端起算且不补发；同锚点取(上次,本次]。
// V3政策：父隐藏（opacity0／未画）或上帧未pose时只推进游标不触发，恢复后也不补发。
func (f *eventFrame) visit(src eventSource) error {
	asset := f.d.assets[src.asset]
	if asset.Events == nil || len(asset.EventResources) == 0 {
		return nil
	}
	old, seen := f.state.cursors[src.key]
	if !seen {
		old, seen = f.d.eventCursor(src.key)
	}
	if !src.posed {
		if seen {
			old.stale = true
			f.state.cursors[src.key] = old
		}
		return nil
	}
	window, err := eventSequenceWindow(f.clock[src.asset], src.anchor, src.timeline)
	if err != nil {
		return err
	}
	fresh := !seen || old.anchor != src.anchor
	if !fresh {
		window.From = old.lastTo
	} else {
		window.Inclusive = true
	}
	fire := src.visible && !(seen && old.stale && !fresh)
	next := eventCursor{anchor: src.anchor, lastTo: window.To, globalMS: f.global, global: old.global}
	if fresh {
		next.global = nil
	}
	definition := asset.Events
	events, globals := definition.Events(), definition.GlobalSequences()
	for _, binding := range asset.EventResources {
		info := events[binding.SourceOrdinal]
		w := window
		if info.GlobalSequence >= 0 {
			duration := int64(globals[info.GlobalSequence])
			frame, err := src.pose.GlobalFrame(uint32(info.GlobalSequence))
			if err != nil {
				return err
			}
			w = mdx.EventWindow{Span: duration, Looping: true, From: int64(frame), To: int64(frame), Inclusive: true}
			if last, ok := next.global[info.GlobalSequence]; ok && !fresh && f.global >= old.globalMS {
				w = mdx.EventWindow{Span: duration, Looping: true, From: last, To: last + int64(f.global-old.globalMS)}
			}
			global := make(map[int32]int64, len(next.global)+1)
			for k, v := range next.global {
				global[k] = v
			}
			global[info.GlobalSequence] = w.To
			next.global = global
		}
		if !fire {
			continue
		}
		for n := definition.Crossed(binding.SourceOrdinal, w); n > 0; n-- {
			f.state.counters.Fired++
			if err = f.emit(src, definition, binding); err != nil {
				return err
			}
		}
	}
	f.state.cursors[src.key] = next
	return nil
}

func (d *effectDocument) eventCursor(key eventCursorKey) (eventCursor, bool) {
	if d.events == nil {
		return eventCursor{}, false
	}
	c, ok := d.events.cursors[key]
	return c, ok
}

// 序列域窗口：To=锚点帧相对Start＋锚点后经过时间；NonLooping钳在End，循环不取模（由越键核展开）。
func eventSequenceWindow(metadata playbackDefinition, anchor playbackAnchor, timeline int64) (mdx.EventWindow, error) {
	s, err := sequenceByID(metadata, anchor.sequence)
	if err != nil {
		return mdx.EventWindow{}, err
	}
	span := int64(s.End) - int64(s.Start)
	w := mdx.EventWindow{Start: s.Start, Span: span, Looping: s.Flags&1 == 0 && span != 0}
	w.From = int64(anchor.frame) - int64(s.Start)
	w.To = w.From + max(timeline-anchor.timeline, 0)
	if !w.Looping {
		w.To = min(w.To, span)
	}
	// 锁帧锚点（死亡外观）停在锁定帧：窗口不随时间展开，循环Death也不再逐圈越键。
	if anchor.hold {
		w.To = w.From
	}
	return w, nil
}

// 一次键触发：SPN建一次性子实例；SPL/FPT沿父朝向放splat；UBR轴对齐（原CTerrain记录无旋转）。
func (f *eventFrame) emit(src eventSource, definition *mdx.EventDefinition, binding render.EventResourceBinding) error {
	position, err := definition.Position(src.pose, binding.SourceOrdinal)
	if err != nil {
		return err
	}
	switch binding.Kind {
	case mdx.EventSpawn:
		if f.born >= eventMaxSpawnsPerFrame || len(f.state.spawns) >= eventMaxSpawns {
			f.state.counters.SpawnsDropped++
			return nil
		}
		asset, err := f.d.modelAsset(playbackAsset{binding.Asset, binding.SourceKey})
		if err != nil {
			return err
		}
		world := src.world
		world[12], world[13], world[14] = position[0], position[1], position[2]
		assets, release, err := f.r.attachmentConstructionAssets(f.d, []render.ModelAsset{asset})
		if err != nil {
			return err
		}
		defer release()
		if err = f.quoteBirth(assets); err != nil {
			return err
		}
		if f.directory == nil {
			f.directory = clonePrototypes(f.r.prototypes)
		}
		if err = f.prem.txn(); err != nil {
			return err
		}
		model, err := f.r.construct(f.system, f.directory, &f.nextPrototype, &f.prem.nextModel, f.d.docID, 1, asset, world, f.prem.tx)
		if err != nil {
			return err
		}
		f.birthModels = append(f.birthModels, model)
		if len(asset.AttachmentModels) != 0 {
			frame := f.attachmentFrame()
			if err = f.r.appendAttachmentTree(f.system, f.directory, &f.nextPrototype, &f.prem.nextModel, f.d, frame.instances, derivedAttachmentParent(model), model, f.prem.tx, false); err != nil {
				return err
			}
		}
		// 构造预留已转为真实root，联合银行不再同时扣同一预留；核心Narrow不会回扩旧额度。
		if err = f.refreshFrozenReserve(); err != nil {
			return err
		}
		if err = f.narrowBudget(0, 0, nil); err != nil {
			return err
		}
		metadata, _, err := modelPlaybackDefinition(asset)
		if err != nil {
			return err
		}
		// 原SPN按数组索引0播放；无有效SEQS仍沿V3原一帧静态政策。
		selected := int32(0)
		if metadata.defaultSequence < 0 {
			selected = -1
		}
		sequence, err := sequenceByID(metadata, selected)
		if err != nil {
			return err
		}
		model.sequence, model.sequenceStart = selected, sequence.Start
		s := eventSpawn{model: model, anchor: playbackAnchor{asset: model.asset, sequence: selected, frame: sequence.Start, timeline: f.timeline}}
		// 带RIBB的新生子实例本帧未在ribbon计划中预报价：出生帧只建实例不画，下一帧随存活spawn报价发布（迟一帧）。
		if model.ribbon == nil {
			if err = f.prepareSpawn(&s, true); err != nil {
				return err
			}
		}
		f.state.spawns = append(f.state.spawns, s)
		f.state.counters.Spawned++
		f.born++
	case mdx.EventSplat, mdx.EventFootprint:
		// R89：原7646D0先取事件XY水位，水皮高于事件Z即走水上分支：pos.z换水皮、不取父朝向（单位行）、
		// 换Water列别名行，别名缺失即不画；否则FPT先过76E7D0地表门，再按父朝向贴地。
		if level, wet := f.d.eventWaterLevel(position[0], position[1]); wet && level > position[2] {
			if !binding.HasWaterSplat {
				return nil
			}
			water := binding
			water.Splat = binding.WaterSplat
			f.state.splats = append(f.state.splats, eventSplat{layer: render.GroundSplatSplat, texture: binding.Texture, center: [2]float32{position[0], position[1]}, axis: [2]float32{1, 0}, half: water.Splat.Scale, birth: f.timeline, binding: water, water: true, z: level})
			f.state.counters.SplatsCreated++
			return nil
		}
		if binding.Kind == mdx.EventFootprint && !f.d.eventFootprintAllowed(position[0], position[1]) {
			return nil
		}
		axis := [2]float32{src.world[0], src.world[1]}
		length := float32(math.Hypot(float64(axis[0]), float64(axis[1])))
		if !(length > 1e-6) {
			axis = [2]float32{1, 0}
		} else {
			axis = [2]float32{axis[0] / length, axis[1] / length}
		}
		f.state.splats = append(f.state.splats, eventSplat{layer: render.GroundSplatSplat, texture: binding.Texture, center: [2]float32{position[0], position[1]}, axis: axis, half: binding.Splat.Scale, birth: f.timeline, binding: binding})
		f.state.counters.SplatsCreated++
	case mdx.EventUberSplat:
		f.state.splats = append(f.state.splats, eventSplat{layer: render.GroundSplatUber, texture: binding.Texture, center: [2]float32{position[0], position[1]}, axis: [2]float32{1, 0}, half: binding.Uber.Scale, birth: f.timeline, binding: binding})
		f.state.counters.SplatsCreated++
	}
	return nil
}

// SPL/FPT两段（原762EF0）：[0,Lifespan] Start→Middle、UV LifespanStart→End；其后Decay段Middle→End、UV DecayStart→End。
// UBR三段（原763420）：Birth Start→Middle、Pause保Middle、Decay Middle→End；整张贴图。
func (f *eventFrame) splatVisual(s eventSplat) (render.GroundSplat, bool) {
	age := float32(float64(f.timeline-s.birth) / 1000)
	out := render.GroundSplat{Layer: s.layer, Texture: s.texture, Center: s.center, Axis: s.axis, Half: s.half, Atlas: [4]float32{0, 0, 1, 1}, Water: s.water, Z: s.z}
	if s.layer == render.GroundSplatSplat {
		p := s.binding.Splat
		if age > p.Lifespan+p.Decay {
			return out, false
		}
		out.Additive = p.Additive
		if age <= p.Lifespan {
			t := eventPhase(age, p.Lifespan)
			out.Color = eventColor(p.Start, p.Middle, t)
			out.Atlas = eventAtlasRect(p.Rows, p.Columns, eventAtlasCell(p.UVLifespanStart, p.UVLifespanEnd, p.LifespanRepeat, t))
		} else {
			t := eventPhase(age-p.Lifespan, p.Decay)
			out.Color = eventColor(p.Middle, p.End, t)
			out.Atlas = eventAtlasRect(p.Rows, p.Columns, eventAtlasCell(p.UVDecayStart, p.UVDecayEnd, p.DecayRepeat, t))
		}
		return out, true
	}
	p := s.binding.Uber
	if age > p.Birth+p.Pause+p.Decay {
		return out, false
	}
	out.Additive = p.Additive
	switch {
	case age <= p.Birth:
		out.Color = eventColor(p.Start, p.Middle, eventPhase(age, p.Birth))
	case age <= p.Birth+p.Pause:
		out.Color = eventColor(p.Middle, p.Middle, 0)
	default:
		out.Color = eventColor(p.Middle, p.End, eventPhase(age-p.Birth-p.Pause, p.Decay))
	}
	return out, true
}

// 零长段直接取段尾值。
func eventPhase(age, length float32) float32 {
	if !(length > 0) {
		return 1
	}
	return min(max(age/length, 0), 1)
}

// V3政策：格序沿PRE2 stage核（first＋⌊(last−first+1)·frac(repeat·t)⌋），末端钳到last；倒序区间反向走格。
func eventAtlasCell(first, last, repeat uint32, t float32) uint32 {
	phase := t
	if repeat != 1 {
		phase = float32(math.Mod(float64(float32(repeat)*t), 1))
	}
	if first <= last {
		count := last - first + 1
		return first + min(uint32(float32(count)*phase), count-1)
	}
	count := first - last + 1
	return first - min(uint32(float32(count)*phase), count-1)
}

// 图集格行优先、首行在贴图顶部；返回(u0,v0,du,dv)。
func eventAtlasRect(rows, columns, cell uint32) [4]float32 {
	du, dv := 1/float32(columns), 1/float32(rows)
	return [4]float32{float32(cell%columns) * du, float32(cell/columns%rows) * dv, du, dv}
}

func eventColor(a, b [4]uint8, t float32) [4]float32 {
	var out [4]float32
	for k := range out {
		out[k] = min(max((float32(a[k])+(float32(b[k])-float32(a[k]))*t)/255, 0), 1)
	}
	return out
}

// 重送只换已接纳pose的帧头；不重判越键、不改游标与splat。带RIBB的已画SPN按附件child同式不pose重发布，
// 返回替换了ribbon状态的事件候选，由调用者在重送接纳点提交。
func (d *effectDocument) reframeEvents(plan *ribbonFrameContext, camera mdx.ClassicCamera, stamp mdx.RibbonFrameStamp, nodes map[uint64]*mdx.NodePoseResult, publications map[uint64]*mdx.ModelPublication) (*eventState, error) {
	if d.events == nil {
		return nil, nil
	}
	next := *d.events
	next.spawns = append([]eventSpawn(nil), d.events.spawns...)
	for i := range next.spawns {
		s := &next.spawns[i]
		if !s.drawn {
			continue
		}
		if s.model.ribbon != nil {
			if err := plan.publish(&s.model, camera, false); err != nil {
				return nil, err
			}
			s.model.nodeResult = s.model.publication.NodePose()
			nodes[s.model.key.ModelInstanceID] = s.model.nodeResult
			publications[s.model.key.ModelInstanceID] = s.model.publication
			continue
		}
		if s.model.nodeResult == nil {
			continue
		}
		result, err := s.model.nodeResult.Reframe(stamp)
		if err != nil {
			return nil, err
		}
		nodes[s.model.key.ModelInstanceID] = result
	}
	return &next, nil
}

// 已提交事件状态中全部带RIBB的SPN（含出生帧未画者），供报价、预算根与计数。
func (d *effectDocument) eventRibbonSpawns() []effectModel {
	if d == nil || d.events == nil {
		return nil
	}
	var out []effectModel
	for _, s := range d.events.spawns {
		if s.model.ribbon != nil {
			out = append(out, s.model)
		}
	}
	return out
}

// 已提交事件状态中已画的SPN RIBB模型；重送快照与计划共用。
func eventRibbonModels(events *eventState) []effectModel {
	if events == nil {
		return nil
	}
	var out []effectModel
	for _, s := range events.spawns {
		if s.drawn && s.model.ribbon != nil {
			out = append(out, s.model)
		}
	}
	return out
}

func (d *effectDocument) eventMetadataParts() []terrainMemoryPart {
	if d.events == nil {
		return nil
	}
	parts := []terrainMemoryPart{{1, uint64(unsafe.Sizeof(eventState{}))}, {uint64(len(d.events.cursors)), uint64(unsafe.Sizeof(eventCursorKey{})) + uint64(unsafe.Sizeof(eventCursor{})) + 64}, {uint64(cap(d.events.spawns)), uint64(unsafe.Sizeof(eventSpawn{}))}, {uint64(cap(d.events.splats)), uint64(unsafe.Sizeof(eventSplat{})) + uint64(unsafe.Sizeof(render.GroundSplat{}))}}
	for _, s := range d.events.spawns {
		parts = append(parts, terrainMemoryPart{uint64(cap(s.model.deltas)), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
	}
	return parts
}

// 访问PREM粒子子实例与SPN子实例（均为派生子实例）；liveOnly语义沿visitPREMModels。
func (d *effectDocument) visitDerivedChildren(liveOnly bool, visit func(effectModel) error) error {
	if err := d.visitPREMModels(liveOnly, visit); err != nil {
		return err
	}
	if d.events != nil {
		for _, s := range d.events.spawns {
			if err := visit(s.model); err != nil {
				return err
			}
		}
	}
	return nil
}

// Doc关闭／冷替换时退休仍活的SPN PRE2实例；其余随Doc目录一同释放。
func (d *effectDocument) retireEventSpawns(system *mdx.PRE2System) error {
	if d.events == nil {
		return nil
	}
	for _, s := range d.events.spawns {
		if s.model.definition != nil {
			if err := system.RetireInstance(s.model.key); err != nil {
				return err
			}
		}
	}
	return nil
}

// 无事件资产的Doc保持nil，旧帧零分配。
func (f *eventFrame) proposed() *eventState {
	if f.state.cursors == nil && f.state.spawns == nil && f.state.splats == nil {
		return nil
	}
	state := f.state
	return &state
}

func (f *eventFrame) commit() {
	r, d := f.r, f.d
	d.events = f.proposed()
	if f.directory != nil {
		r.prototypes, r.nextPrototype = f.directory, f.nextPrototype
	}
}

func eventSnapshot(status *EffectSnapshot, f *eventFrame) {
	status.EventSpawns, status.EventSplats = uint64(len(f.state.spawns)), uint64(len(f.splats))
	status.EventCounters = f.state.counters
}
