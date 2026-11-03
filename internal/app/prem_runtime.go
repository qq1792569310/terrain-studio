package app

import (
	"errors"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// V3政策上限：单发射器池取原容量式且≤1024；每Doc活粒子≤2048，超限只停新发射。
const (
	premMaxSlotsPerEmitter = 1024
	premMaxLiveParticles   = 2048
)

// 发射器身份含父真实实例ID／代：父换代即新池，移动保原池与相位。
type premKey struct {
	ordinary          bool
	object            render.ObjectID
	model, generation uint64
	ordinal           uint32
}

// 槽位对位原40B粒子；子实例出生时建一次，死后随槽复用。
type premSlot struct {
	particle mdx.PREMParticle
	model    effectModel
	anchor   playbackAnchor
	time     mdx.ClassicTime
	born     bool
}

type premEmitter struct {
	child       playbackAsset
	accumulator float32
	previousMS  int32
	started     bool
	capacity    uint64
	slots       []premSlot
	live, free  []uint32
	drawn       bool
}

// 一次pose事件的候选；接纳点统一提交池、实例ID与共享随机事务。
type premFrame struct {
	emitters   map[premKey]premEmitter
	derived    []render.DerivedModelFrame
	nextModel  uint64
	drawn      uint64
	live       uint64
	tx         *kkwerand.Transaction
	random     *kkwerand.Process
	committed  bool
	frameMS    int32
	timeline   int64
	global     uint32
	frozen     bool
	stamp      mdx.RibbonFrameStamp
	camera     mdx.ClassicCamera
	globalRev  uint64
	clock      map[playbackAsset]playbackDefinition
	poseSerial uint64
	effects    *eventFrame
}

func (f *premFrame) abort() {
	if f != nil && !f.committed {
		f.tx.Abort()
	}
}

func (f *premFrame) commit() {
	f.committed = true
	f.tx.Commit()
}

// 共享kkwerand事务只在首个出生时开启；每词Next15归[0,1)。
func (f *premFrame) unit() (float32, error) {
	if err := f.txn(); err != nil {
		return 0, err
	}
	v, err := f.tx.Next15()
	return float32(v) / 32768, err
}

// 原198CF0：rand01过rarity阈得合格集，再均匀挑一条；无合格取首有效序列，无SEQS为-1。
func (f *premFrame) sequence(d playbackDefinition) (int32, int32, error) {
	first := int32(-1)
	for _, s := range d.sequences {
		if s.Compiled {
			first = int32(s.Index)
			break
		}
	}
	if first < 0 {
		return -1, 0, nil
	}
	roll, err := f.unit()
	if err != nil {
		return 0, 0, err
	}
	accepted := 0
	for _, s := range d.sequences {
		if s.Compiled && roll-s.Rarity >= 0 {
			accepted++
		}
	}
	pick := first
	if accepted != 0 {
		u, err := f.unit()
		if err != nil {
			return 0, 0, err
		}
		target := int(float32(accepted) * u)
		for _, s := range d.sequences {
			if !s.Compiled || roll-s.Rarity < 0 {
				continue
			}
			if target == 0 {
				pick = int32(s.Index)
				break
			}
			target--
		}
	}
	selected, err := sequenceByID(d, pick)
	return pick, selected.Start, err
}

func (d *effectDocument) hasPREM() bool {
	if len(d.prem) != 0 {
		return true
	}
	for _, asset := range d.assets {
		if len(asset.PREMModels) != 0 {
			return true
		}
	}
	return false
}

// 只在旧普通／岸浪／附件发布之后追加；父本事件真实姿态逐槽采样，不改既有发布或RNG次序。
// 失败时自行Abort随机事务；成功返回的候选由调用者在唯一接纳点commit或abort。
func (r *ProcessRuntime) preparePREM(d *effectDocument, clock *playbackClock, objects map[render.ObjectID]effectModel, chunks map[uint32][]effectModel, attachments map[attachmentKey]attachmentInstance, effects *eventFrame, stamp mdx.RibbonFrameStamp, camera mdx.ClassicCamera, absolute uint32, frozen bool) (frame *premFrame, err error) {
	frame = &premFrame{derived: effects.derived, nextModel: r.nextModel, random: r.random, frameMS: int32(absolute), timeline: clock.timelineMS(), global: clock.globalMS(), frozen: frozen, stamp: stamp, camera: camera, globalRev: clock.ribbonGlobalRevision, clock: clock.assets, poseSerial: stamp.PosePublishSerial, effects: effects}
	effects.prem = frame
	if !d.hasPREM() {
		return frame, nil
	}
	defer func() {
		if err != nil {
			frame.abort()
		}
	}()
	frame.emitters = make(map[premKey]premEmitter, len(d.prem))
	for _, e := range d.prem {
		frame.live += uint64(len(e.live))
	}
	drawnRoots := make(map[uint64]bool, len(frame.derived))
	for _, m := range frame.derived {
		drawnRoots[m.ModelInstanceID] = true
	}
	for _, id := range orderedEffectObjects(objects) {
		m := objects[id]
		if err = frame.visit(d, true, id, m, m.appearance.Opacity != 0, m.appearance); err != nil {
			return frame, err
		}
	}
	for _, index := range orderedShoreChunks(chunks) {
		for _, m := range chunks[index] {
			if err = frame.visit(d, false, render.ObjectID{}, m, drawnRoots[m.key.ModelInstanceID], m.appearance); err != nil {
				return frame, err
			}
		}
	}
	for _, key := range orderedAttachmentKeys(attachments) {
		instance := attachments[key]
		if instance.prem {
			continue
		}
		if err = frame.visit(d, false, render.ObjectID{}, instance.model, instance.drawn, instance.appearance); err != nil {
			return frame, err
		}
	}
	return frame, nil
}

// 既有父先行，SPN在本帧pose完成后续入同候选；旧池只从已接纳d.prem按父身份取回。
func (f *premFrame) visit(d *effectDocument, ordinary bool, object render.ObjectID, parent effectModel, visible bool, appearance render.ModelAppearance, reborn ...bool) error {
	asset := d.assets[parent.asset]
	if asset.PREM == nil || len(asset.PREMModels) == 0 {
		return nil
	}
	pose := parent.nodeResult
	if parent.ribbon != nil && parent.publication != nil {
		pose = parent.publication.NodePose()
	}
	info := pose.Info()
	key := premKey{ordinary: ordinary, object: object, model: parent.key.ModelInstanceID, generation: parent.key.Generation}
	if pose == nil || !info.Published || info.SampleSerial != f.stamp.SampleSerial || info.PosePublishSerial != f.stamp.PosePublishSerial {
		// 未pose的父（如未调度岸浪块）保原池不推进，本帧不画。
		for _, binding := range asset.PREMModels {
			key.ordinal = binding.SourceOrdinal
			if old, ok := d.prem[key]; ok {
				old.drawn = false
				f.emitters[key] = old
				for _, slot := range old.slots {
					f.retainModel(d, slot.model)
				}
			}
		}
		return nil
	}
	samples, err := asset.PREM.Sample(pose)
	if err != nil {
		return err
	}
	for _, binding := range asset.PREMModels {
		key.ordinal = binding.SourceOrdinal
		if _, visited := f.emitters[key]; visited {
			continue
		}
		if int(binding.SourceOrdinal) >= len(samples) || samples[binding.SourceOrdinal].Ordinal != binding.SourceOrdinal {
			return errors.New("PREM源ordinal与采样目录不符")
		}
		child := playbackAsset{binding.Asset, binding.SourceKey}
		e, ok := d.prem[key]
		if ok && e.child == child {
			// 候选写时复制；失败事件不改已接纳池。
			e.slots = append([]premSlot(nil), e.slots...)
			e.live = append([]uint32(nil), e.live...)
			e.free = append([]uint32(nil), e.free...)
		} else {
			if ok {
				f.live -= uint64(len(e.live))
			}
			e = premEmitter{child: child}
		}
		if len(reborn) != 0 && reborn[0] {
			// 父槽复生只重基其已有树；旧池、剩余寿命与随机状态不重置。
			e.previousMS, e.started = f.frameMS, true
			for n := range e.slots {
				slot := &e.slots[n]
				slot.anchor.timeline, slot.born = f.timeline, true
				slot.model.first, slot.model.nodeF, slot.model.scalarF, slot.model.pre2VisibilityF, slot.model.ribbonAnchored = true, false, false, false, false
			}
		}
		e.drawn = visible && appearance.Opacity != 0
		if err = f.tick(d, &e, samples[binding.SourceOrdinal]); err != nil {
			return err
		}
		for _, slot := range e.slots {
			if slot.particle.Life <= 0 {
				f.retainModel(d, slot.model)
			}
		}
		f.emitters[key] = e
	}
	f.derived = f.effects.derived
	return nil
}

// 对位原1991A0：容量→发射门内累加与LIFO出生→活跃循环（寿命、物理、子实例）→swap-with-last。
// 槽位按需物化：未出生的容量不建子实例，复用顺序仍先取空闲栈顶。
func (f *premFrame) tick(d *effectDocument, e *premEmitter, s mdx.PREMSample) error {
	dt := mdx.PRE2PublishDelta(f.frameMS, e.previousMS, !e.started, f.frozen)
	e.previousMS, e.started = f.frameMS, true
	if !(dt > 0) {
		dt = 0
	}
	e.capacity = max(e.capacity, min(mdx.PREMCapacity(s.EmissionRate, s.LifeSpan), premMaxSlotsPerEmitter))
	if s.Visible {
		e.accumulator = float32(float32(s.EmissionRate*dt) + e.accumulator)
		want := uint64(0)
		if e.accumulator >= 1 {
			want = uint64(min(e.accumulator, float32(premMaxSlotsPerEmitter)))
		}
		born := uint64(0)
		for ; born < want; born++ {
			if f.live >= premMaxLiveParticles {
				// Doc上限不是原池满：丢弃被压住的整数出生，避免积压后突发。
				e.accumulator = float32(e.accumulator - float32(want-born))
				break
			}
			var index uint32
			if n := len(e.free); n != 0 {
				index = e.free[n-1]
				e.free = e.free[:n-1]
			} else if uint64(len(e.slots)) < e.capacity {
				index = uint32(len(e.slots))
			} else {
				// 原池满：累加器保留，待槽释放后再发。
				break
			}
			if err := f.spawn(d, e, index, s, dt); err != nil {
				return err
			}
			e.live = append(e.live, index)
			f.live++
		}
		e.accumulator = float32(e.accumulator - float32(born))
	}
	for j := 0; j < len(e.live); j++ {
		slot := &e.slots[e.live[j]]
		slot.particle.Life = float32(slot.particle.Life - dt)
		if slot.particle.Life > 0 {
			mdx.PREMStep(&slot.particle, s.Gravity, dt)
			if err := f.prepareChild(d, slot, e.drawn); err != nil {
				return err
			}
			continue
		}
		slot.particle.Life = 0
		e.free = append(e.free, e.live[j])
		e.live[j] = e.live[len(e.live)-1]
		e.live = e.live[:len(e.live)-1]
		f.live--
		j--
	}
	return nil
}

func (f *premFrame) spawn(d *effectDocument, e *premEmitter, index uint32, s mdx.PREMSample, dt float32) error {
	particle, err := mdx.PREMSpawn(s, dt, f.unit)
	if err != nil {
		return err
	}
	slot := premSlot{}
	if int(index) < len(e.slots) {
		slot = e.slots[index]
	}
	slot.particle = particle
	if slot.model.key.ModelInstanceID == 0 {
		asset, err := d.modelAsset(e.child)
		if err != nil {
			return err
		}
		assets, release, err := f.effects.r.attachmentConstructionAssets(d, []render.ModelAsset{asset})
		if err != nil {
			return err
		}
		defer release()
		if err = f.effects.quoteBirth(assets, true); err != nil {
			return err
		}
		if f.effects.directory == nil {
			f.effects.directory = clonePrototypes(f.effects.r.prototypes)
		}
		world := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, particle.Position[0], particle.Position[1], particle.Position[2], 1}
		slot.model, err = f.effects.r.construct(f.effects.system, f.effects.directory, &f.effects.nextPrototype, &f.nextModel, d.docID, 1, asset, world, f.tx)
		if err != nil {
			return err
		}
		f.effects.birthModels = append(f.effects.birthModels, slot.model)
		if slot.model.definition != nil || slot.model.ribbon != nil {
			f.effects.bindings[slot.model.key.ModelInstanceID] = effectBinding{slot.model.asset, slot.model.key.Generation, slot.model.definition}
		}
		if len(asset.AttachmentModels) != 0 {
			frame := f.effects.attachmentFrame()
			if err = f.effects.r.appendAttachmentTree(f.effects.system, f.effects.directory, &f.effects.nextPrototype, &f.nextModel, d, frame.instances, derivedAttachmentParent(slot.model), slot.model, f.tx, true); err != nil {
				return err
			}
		}
		if err = f.effects.refreshFrozenReserve(); err != nil {
			return err
		}
		if err = f.effects.narrowBudget(0, 0, nil); err != nil {
			return err
		}
	}
	metadata, ok := f.clock[e.child]
	if !ok {
		return errors.New("PREM粒子子模型不属于当前时钟目录")
	}
	sequence, start, err := f.sequence(metadata)
	if err != nil {
		return err
	}
	// 复用原实例只换序列与锚点；不重构、重抽seed或清FX池／ring。
	slot.model.sequence, slot.model.sequenceStart = sequence, start
	slot.model.first, slot.model.nodeF, slot.model.scalarF, slot.model.pre2VisibilityF, slot.model.ribbonAnchored = true, false, false, false, false
	slot.anchor = playbackAnchor{asset: e.child, sequence: sequence, frame: start, timeline: f.timeline}
	slot.born = true
	if int(index) == len(e.slots) {
		e.slots = append(e.slots, slot)
	} else {
		e.slots[index] = slot
	}
	return nil
}

// 死槽／未pose父保住完整物化树，但不推进其钟、池或callback。
func (f *premFrame) retainModel(d *effectDocument, root effectModel) {
	if root.key.ModelInstanceID == 0 {
		return
	}
	asset := d.assets[root.asset]
	for _, binding := range asset.PREMModels {
		key := premKey{model: root.key.ModelInstanceID, generation: root.key.Generation, ordinal: binding.SourceOrdinal}
		if _, visited := f.emitters[key]; visited {
			continue
		}
		if e, ok := d.prem[key]; ok {
			e.drawn = false
			f.emitters[key] = e
			for _, slot := range e.slots {
				f.retainModel(d, slot.model)
			}
		}
	}
	if len(asset.AttachmentModels) == 0 {
		return
	}
	frame := f.effects.attachmentFrame()
	for _, binding := range asset.AttachmentModels {
		key := attachmentKey{derivedAttachmentParent(root), binding.SourceOrdinal}
		instance, ok := frame.instances[key]
		if !ok {
			instance, ok = d.attachments[key]
		}
		if !ok {
			continue
		}
		instance.prem, instance.drawn = true, false
		frame.instances[key] = instance
		f.retainModel(d, instance.model)
	}
}

// 只有父池真正退出候选才退其物化模型；死活转换不退休，也不换代。
func (d *effectDocument) finishPREM(system *mdx.PRE2System, next map[premKey]premEmitter) error {
	if len(d.prem) == 0 {
		return nil
	}
	retained := make(map[mdx.PRE2ModelKey]bool)
	for _, e := range next {
		for _, slot := range e.slots {
			retained[slot.model.key] = true
		}
	}
	return d.visitPREMModels(false, func(m effectModel) error {
		if m.definition != nil && !retained[m.key] {
			return system.RetireInstance(m.key)
		}
		return nil
	})
}

func premRibbonModels(emitters map[premKey]premEmitter) []effectModel {
	var models []effectModel
	for _, key := range orderedPREMKeys(emitters) {
		e := emitters[key]
		if !e.drawn {
			continue
		}
		for _, index := range e.live {
			m := e.slots[index].model
			if m.ribbon != nil && m.publication != nil && m.publication.Info().PosePublished {
				models = append(models, m)
			}
		}
	}
	return models
}

// 子实例世界=T(粒子位置)·S(1)，无自身朝向；独立钟沿出生锚，节点／标量各Prepare一次。
func (f *premFrame) prepareChild(d *effectDocument, slot *premSlot, visible bool) error {
	m := &slot.model
	m.world = [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, slot.particle.Position[0], slot.particle.Position[1], slot.particle.Position[2], 1}
	appearance := render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}
	m.appearance = appearance
	if err := f.effects.quotePREMPose(*m); err != nil {
		return err
	}
	modelTime, err := resolveAnchor(slot.anchor, f.clock[m.asset], f.timeline, f.global)
	if err != nil {
		return err
	}
	if m.ribbon != nil {
		increment := f.effects.plan.waterIncrement
		if slot.born {
			increment = 0
		}
		if err = f.effects.plan.publish(m, f.camera, true, increment); err != nil {
			return err
		}
		modelTime = m.publication.ClassicInput(255).Time
	}
	if err = d.prepareDerivedNodes(m, modelTime, f.stamp, f.camera, f.globalRev); err != nil {
		return err
	}
	if err = d.prepareDerivedScalar(m, modelTime, f.poseSerial, appearance.Opacity); err != nil {
		return err
	}
	m.currentMS = int32(f.effects.absolute)
	if m.ribbon == nil {
		if err = publishEffectModel(f.effects.system, m, d.assets[m.asset], modelTime, f.camera, f.frozen); err != nil {
			return err
		}
	}
	slot.time = modelTime
	if visible {
		f.effects.derived = append(f.effects.derived, render.DerivedModelFrame{ModelInstanceID: m.key.ModelInstanceID, Generation: m.key.Generation, Asset: m.asset.key, SourceKey: m.asset.source, World: war3ModelWorld(m.world), Appearance: appearance, Time: modelTime, DrawOrdinal: uint32(len(f.effects.derived)), Publication: m.publication, ScalarResult: m.scalarResult, NodePose: m.nodeResult})
		f.drawn++
		if m.definition != nil {
			f.effects.drawModels = append(f.effects.drawModels, render.PRE2ModelIdentity{ModelInstanceID: m.key.ModelInstanceID, Generation: m.key.Generation})
		}
	}
	if m.definition != nil || m.ribbon != nil {
		f.effects.bindings[m.key.ModelInstanceID] = effectBinding{m.asset, m.key.Generation, m.definition}
	}
	f.derived = f.effects.derived
	if err = f.visit(d, false, render.ObjectID{}, *m, visible, appearance, slot.born); err != nil {
		return err
	}
	if err = f.effects.prepareModelAttachments(*m, visible, slot.born, true); err != nil {
		return err
	}
	slot.born = false
	f.derived = f.effects.derived
	return nil
}

func orderedPREMKeys(emitters map[premKey]premEmitter) []premKey {
	keys := make([]premKey, 0, len(emitters))
	for key := range emitters {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(a, b int) bool {
		if keys[a].model != keys[b].model {
			return keys[a].model < keys[b].model
		}
		return keys[a].ordinal < keys[b].ordinal
	})
	return keys
}

// 重送只COW活树的帧头；不重积分、不抽随机，死槽正文仍保原根。
func (d *effectDocument) reframePREM(plan *ribbonFrameContext, camera mdx.ClassicCamera, stamp mdx.RibbonFrameStamp, nodes map[uint64]*mdx.NodePoseResult, publications map[uint64]*mdx.ModelPublication) (map[premKey]premEmitter, error) {
	if len(d.prem) == 0 {
		return nil, nil
	}
	next := make(map[premKey]premEmitter, len(d.prem))
	for _, key := range orderedPREMKeys(d.prem) {
		e := d.prem[key]
		next[key] = e
		if !e.drawn {
			continue
		}
		e.slots = append([]premSlot(nil), e.slots...)
		for _, index := range e.live {
			m := &e.slots[index].model
			if m.ribbon != nil {
				if err := plan.publish(m, camera, false); err != nil {
					return nil, err
				}
				m.nodeResult = m.publication.NodePose()
			} else if m.nodeResult != nil {
				var err error
				m.nodeResult, err = m.nodeResult.Reframe(stamp)
				if err != nil {
					return nil, err
				}
			}
			nodes[m.key.ModelInstanceID] = m.nodeResult
			publications[m.key.ModelInstanceID] = m.publication
		}
		next[key] = e
	}
	return next, nil
}

func (d *effectDocument) premMetadataParts() []terrainMemoryPart {
	parts := []terrainMemoryPart{{uint64(len(d.prem)), uint64(unsafe.Sizeof(premKey{})) + uint64(unsafe.Sizeof(premEmitter{})) + 128}}
	for _, e := range d.prem {
		parts = append(parts, terrainMemoryPart{uint64(cap(e.slots)), uint64(unsafe.Sizeof(premSlot{}))}, terrainMemoryPart{uint64(cap(e.live) + cap(e.free)), 4})
		for _, slot := range e.slots {
			parts = append(parts, terrainMemoryPart{uint64(cap(slot.model.deltas)), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
		}
	}
	return parts
}

// liveOnly为本帧Prepare报价；否则访问全部已建子实例（含死槽复用保留的hint/carry）供拥有量。
func (d *effectDocument) visitPREMModels(liveOnly bool, visit func(effectModel) error) error {
	for _, e := range d.prem {
		if liveOnly {
			for _, index := range e.live {
				if err := visit(e.slots[index].model); err != nil {
					return err
				}
			}
			continue
		}
		for _, slot := range e.slots {
			if slot.model.key.ModelInstanceID != 0 {
				if err := visit(slot.model); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func premSnapshot(status *EffectSnapshot, emitters map[premKey]premEmitter, drawn uint64) {
	status.PREMEmitters, status.PREMLiveParticles, status.PREMDrawnParticles = uint64(len(emitters)), 0, drawn
	for _, e := range emitters {
		status.PREMLiveParticles += uint64(len(e.live))
	}
}
