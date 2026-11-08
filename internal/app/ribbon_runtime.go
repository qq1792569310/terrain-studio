package app

import (
	"context"
	"errors"
	"math"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const modelMaxModels uint64 = 65536
const modelMaxEmitters uint64 = 65536
const modelMaxPointCapacity uint64 = 4194304

// R86：15198对象图单帧scalar工作量实测43887144，超过原1<<25；上限提到1<<27。
const modelPublishMaxWorkSteps uint64 = 1 << 27

type RibbonRuntimeSnapshot struct {
	Present             bool
	Digest, ClockDigest [32]byte
	Runtime             mdx.RibbonRuntimeCost
}
type modelPublicationBinding struct {
	asset       render.AssetKey
	publication *mdx.ModelPublication
}
type frozenModelPublications map[render.ObjectID]modelPublicationBinding

func (v frozenModelPublications) ResolveModelPublication(id render.ObjectID, asset render.AssetKey) (*mdx.ModelPublication, error) {
	b, ok := v[id]
	if !ok || b.asset != asset || b.publication == nil {
		return nil, errors.New("模型publication身份/代/资源不符")
	}
	return b.publication, nil
}
func (b frozenEffectBindings) ResolveRibbonBinding(id uint64) (render.AssetKey, render.LogicalSourceKey, error) {
	v, ok := b[id]
	if !ok {
		return render.AssetKey{}, render.LogicalSourceKey{}, errors.New("RIBB实例可信绑定过期")
	}
	return v.asset.key, v.asset.source, nil
}
func ribbonBudget() mdx.RibbonBudget {
	return mdx.RibbonBudget{MaxModels: modelMaxModels, MaxEmitters: modelMaxEmitters, MaxPointCapacity: modelMaxPointCapacity, MaxWorkSteps: modelPublishMaxWorkSteps}
}

// 事件候选保留模型、发射器及环容量策略；冻结结果由原引用链保活。
func (r *ProcessRuntime) beginEffects(stamp mdx.PRE2ClockStamp) (*mdx.PRE2System, error) {
	counts, err := r.ribbonCounts()
	if err != nil {
		return nil, err
	}
	if counts.EmitterCount >= modelMaxEmitters || counts.PointCapacity > modelMaxPointCapacity || counts.ModelCount+r.system.Cost().ModelCount+r.system.Cost().PrototypeCount > modelMaxModels {
		return nil, mdx.ErrRibbonBudget
	}
	return r.system.BeginStep(stamp, mdx.PRE2Budget{MaxEmitters: modelMaxEmitters - counts.EmitterCount})
}

// 混合模型只占一个model名额；两种emitter都实际占联合目录，零strip不减免。
func (r *ProcessRuntime) ribbonCounts(extra ...effectModel) (mdx.RibbonRuntimeCost, error) {
	var out mdx.RibbonRuntimeCost
	add := func(state *mdx.RibbonModelState, pre2 bool) error {
		if state == nil {
			return nil
		}
		c := state.Cost()
		var e error
		out.EmitterCount, e = modelWork(modelWorkPart{1, out.EmitterCount}, modelWorkPart{1, c.EmitterCount})
		if e != nil {
			return e
		}
		out.PointCapacity, e = modelWork(modelWorkPart{1, out.PointCapacity}, modelWorkPart{1, c.PointCapacity})
		if !pre2 {
			out.ModelCount++
		}
		return e
	}
	for _, p := range r.prototypes {
		if e := add(p.Ribbon, p.Definition != nil); e != nil {
			return out, e
		}
	}
	var seen map[mdx.PRE2ModelKey]bool
	if len(extra) != 0 {
		seen = make(map[mdx.PRE2ModelKey]bool)
	}
	addModel := func(m effectModel) error {
		if m.ribbon == nil {
			return nil
		}
		if seen != nil {
			if seen[m.key] {
				return nil
			}
			seen[m.key] = true
		}
		return add(m.ribbon, m.definition != nil)
	}
	for _, m := range extra {
		if e := addModel(m); e != nil {
			return out, e
		}
	}
	for _, d := range r.documents {
		for _, m := range d.objects.values {
			if e := addModel(m); e != nil {
				return out, e
			}
		}
		for _, list := range d.chunks {
			for _, m := range list {
				if e := addModel(m); e != nil {
					return out, e
				}
			}
		}
		for _, instance := range d.attachments {
			m := instance.model
			if e := addModel(m); e != nil {
				return out, e
			}
		}
		for _, m := range d.eventRibbonSpawns() {
			if e := addModel(m); e != nil {
				return out, e
			}
		}
		if e := d.visitPREMModels(false, addModel); e != nil {
			return out, e
		}
	}
	return out, nil
}

// 构造前按所有真实候选族的最大值预留；不为报价先选择variant或抽CRT。
func (r *ProcessRuntime) ribbonConstructionWork(assets []render.ModelAsset, system *mdx.PRE2System, directory map[render.LogicalSourceKey]effectPrototype, extra []effectModel) (uint64, error) {
	var work uint64
	seen := map[render.LogicalSourceKey]bool{}
	counts, e := r.ribbonCounts(extra...)
	if e != nil {
		return 0, e
	}
	for key, prototype := range directory {
		if r.prototypes[key].Ribbon == nil && prototype.Ribbon != nil {
			cost := prototype.Ribbon.Cost()
			counts.EmitterCount += cost.EmitterCount
			counts.PointCapacity += cost.PointCapacity
			if prototype.Definition == nil {
				counts.ModelCount++
			}
		}
	}
	pre2 := system.Cost()
	models, emitters, points := counts.ModelCount+pre2.ModelCount+pre2.PrototypeCount, counts.EmitterCount+pre2.EmitterCount, counts.PointCapacity
	seenPRE2 := map[render.LogicalSourceKey]bool{}
	for _, asset := range assets {
		if asset.PRE2 == nil && asset.Ribbon == nil {
			models++
			continue
		}
		copies := uint64(1)
		if !seenPRE2[asset.RuntimeSourceKey] && directory[asset.RuntimeSourceKey].Definition == nil && directory[asset.RuntimeSourceKey].Ribbon == nil {
			copies++
			seenPRE2[asset.RuntimeSourceKey] = true
		}
		models += copies
		if asset.PRE2 != nil {
			emitters += copies * uint64(asset.PRE2.Info().EmitterCount)
		}
		if asset.Ribbon != nil {
			q, e := mdx.QuoteNewRibbonModel(asset.Ribbon)
			if e != nil {
				return 0, e
			}
			emitters += copies * uint64(asset.Ribbon.Info().EmitterCount)
			points += copies * q.PointCapacity
		}
		if models > modelMaxModels || emitters > modelMaxEmitters || points > modelMaxPointCapacity {
			return 0, mdx.ErrRibbonBudget
		}
	}
	for _, asset := range assets {
		if asset.Ribbon == nil {
			continue
		}
		q, e := mdx.QuoteNewRibbonModel(asset.Ribbon)
		if e != nil {
			return 0, e
		}
		copies := uint64(1)
		if !seen[asset.RuntimeSourceKey] && directory[asset.RuntimeSourceKey].Ribbon == nil {
			copies++
			seen[asset.RuntimeSourceKey] = true
		}
		work, e = modelWork(modelWorkPart{1, work}, modelWorkPart{copies, q.WorkStepsUpper})
		if e != nil || work > modelPublishMaxWorkSteps {
			return 0, mdx.ErrRibbonBudget
		}
	}
	return work, nil
}
func (r *ProcessRuntime) constructRibbon(directory map[render.LogicalSourceKey]effectPrototype, nextPrototype *uint64, model *effectModel, asset render.ModelAsset) error {
	if asset.Ribbon == nil {
		return nil
	}
	old := directory[asset.RuntimeSourceKey]
	if old.Ribbon != nil {
		if old.RibbonDefinition == nil || old.RibbonDefinition.Info().Key != asset.Ribbon.Info().Key {
			return errors.New("同RuntimeSourceKey的Ribbon定义改变")
		}
	} else {
		if *nextPrototype == math.MaxUint64 {
			return errors.New("Ribbon原型ID用尽")
		}
		*nextPrototype++
		state, e := mdx.NewRibbonModel(asset.Ribbon, mdx.RibbonModelCreateInput{Key: mdx.RibbonModelKey{ModelInstanceID: *nextPrototype, Generation: 1}, Budget: ribbonBudget()})
		if e != nil {
			return e
		}
		old.Ribbon, old.RibbonDefinition = state, asset.Ribbon
		directory[asset.RuntimeSourceKey] = old
	}
	cached, e := r.animationMS()
	if e != nil {
		return e
	}
	state, e := old.Ribbon.CloneNative(mdx.RibbonModelKey{DocID: model.key.DocID, ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation}, cached, ribbonBudget())
	if e != nil {
		return e
	}
	model.ribbon = state
	return nil
}

type ribbonFrameContext struct {
	owner *ProcessRuntime
	stamp mdx.RibbonFrameStamp
	clock *playbackClock
	// 仅本次同步Publish借读，hook结束即失活；publication与实例不保存该目录。
	assets                   map[playbackAsset]render.ModelAsset
	system                   *mdx.PRE2System
	waterIncrement           int32
	work                     uint64
	quote                    map[uint64]mdx.RibbonUpdateQuote
	visited                  map[uint64]effectModel
	models, emitters, points uint64
}

// 晚生PREM实例沿原报价叶接入；同实例只登记一次，实际发表后才消费pending。
func (c *ribbonFrameContext) add(m effectModel, pose bool) error {
	if _, ok := c.quote[m.key.ModelInstanceID]; ok {
		return nil
	}
	asset := c.assets[m.asset]
	if pose && m.definition != nil {
		if asset.PRE2 == nil {
			return errors.New("PRE2报价缺少同逻辑来源定义")
		}
		n, err := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
		if err != nil {
			return err
		}
		c.work, err = modelWork(modelWorkPart{1, c.work}, modelWorkPart{1, n})
		if err != nil {
			return err
		}
	}
	if m.ribbon == nil {
		return nil
	}
	if asset.Ribbon == nil {
		return errors.New("Ribbon报价缺少同逻辑来源定义")
	}
	if pose {
		visibility, err := asset.Ribbon.QuoteVisibilityWork(asset.RibbonVisibilityDomain)
		if err != nil {
			return err
		}
		scalar, err := asset.Ribbon.QuoteScalarWork(asset.RibbonScalarDomain)
		if err != nil {
			return err
		}
		texture, err := asset.Ribbon.QuoteTextureSlotWork(asset.RibbonTextureSlotDomain)
		if err != nil {
			return err
		}
		c.work, err = modelWork(modelWorkPart{1, c.work}, modelWorkPart{1, visibility}, modelWorkPart{1, scalar}, modelWorkPart{1, texture})
		if err != nil {
			return err
		}
	}
	calls := uint32(0)
	if pose {
		calls = 1
	}
	q, err := m.ribbon.QuoteUpdate(calls)
	if err != nil {
		return err
	}
	cost := m.ribbon.Cost()
	c.work, err = modelWork(modelWorkPart{1, c.work}, modelWorkPart{1, q.WorkStepsUpper})
	if err != nil {
		return err
	}
	c.models++
	c.emitters += cost.EmitterCount
	c.points += cost.PointCapacity
	if c.models > modelMaxModels || c.emitters > modelMaxEmitters || c.points > modelMaxPointCapacity || c.work > modelPublishMaxWorkSteps {
		return mdx.ErrRibbonBudget
	}
	c.quote[m.key.ModelInstanceID] = q
	return nil
}

func (r *ProcessRuntime) planRibbonFrame(d *effectDocument, clock *playbackClock, stamp mdx.RibbonFrameStamp, allowPose bool) (*ribbonFrameContext, error) {
	c := &ribbonFrameContext{owner: r, stamp: stamp, clock: clock, assets: d.assets, quote: map[uint64]mdx.RibbonUpdateQuote{}, visited: map[uint64]effectModel{}}
	for _, m := range d.objects.values {
		if e := c.add(m, allowPose); e != nil {
			return nil, e
		}
	}
	for index, items := range d.chunks {
		pose := allowPose
		if d.schedule != nil && d.schedule.Scheduled() {
			s, e := d.schedule.ScheduleChunk(cliffChunk(index))
			if e != nil {
				return nil, e
			}
			pose = allowPose && s.Flags&1 != 0
		}
		for _, m := range items {
			if e := c.add(m, pose); e != nil {
				return nil, e
			}
		}
	}
	for _, instance := range d.attachments {
		if instance.prem && (allowPose || !instance.drawn) {
			continue
		}
		if e := c.add(instance.model, allowPose); e != nil {
			return nil, e
		}
	}
	// R88b：存活SPN的RIBB实例同按本帧报价；本帧新生者出生帧不发布，下一帧进入此表。
	for _, m := range d.eventRibbonSpawns() {
		if e := c.add(m, allowPose); e != nil {
			return nil, e
		}
	}
	if !allowPose {
		for _, m := range premRibbonModels(d.prem) {
			if e := c.add(m, false); e != nil {
				return nil, e
			}
		}
	}
	return c, nil
}
func (c *ribbonFrameContext) publish(m *effectModel, camera mdx.ClassicCamera, pose bool, childIncrement ...int32) error {
	if m.ribbon == nil {
		return nil
	}
	q, ok := c.quote[m.key.ModelInstanceID]
	_, visited := c.visited[m.key.ModelInstanceID]
	if !ok || visited {
		return errors.New("Ribbon模型重复发布或未预报价")
	}
	candidate, e := m.ribbon.BeginUpdate(c.stamp, q, ribbonBudget())
	if e != nil {
		return e
	}
	defer candidate.Abort()
	speed := float32(c.clock.speed)
	paused := c.clock.paused
	control := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
	if m.ordinary {
		anchor, ok := c.clock.objects[m.objectID]
		if !ok {
			return errors.New("Ribbon普通对象没有同代播放锚")
		}
		// 死亡外观锚点锁帧：RIBB控制器也停在末帧，循环标志的Death不回绕。
		hold := anchor.hold
		control.Hold = &hold
		if !m.ribbonAnchored || m.ribbonAnchor != anchor {
			sequence, frame := anchor.sequence, anchor.frame
			control.Sequence = &sequence
			// 无SEQS没有局部帧；默认锚不能伪造一次FrameMS seek。
			if sequence >= 0 {
				control.FrameMS = &frame
			}
			m.ribbonAnchor = anchor
		}
	} else if !m.ribbonAnchored {
		sequence, frame := m.sequence, m.sequenceStart
		control.Sequence = &sequence
		if sequence >= 0 {
			control.FrameMS = &frame
		}
	}
	if c.clock.ribbonGlobalRevision != m.ribbonGlobalRevision {
		value := c.clock.ribbonGlobalValue
		control.GlobalElapsedMS = &value
		m.ribbonGlobalRevision = c.clock.ribbonGlobalRevision
	}
	if e = candidate.SetPlayback(control); e != nil {
		return e
	}
	if pose {
		asset, present := c.assets[m.asset]
		if !present {
			return errors.New("Ribbon发布缺少同逻辑来源的节点策略")
		}
		if m.ordinary {
			now, e := c.owner.animationMS()
			if e != nil {
				return e
			}
			e = candidate.AdvanceAnimation(mdx.ModelAnimationInput{AnimationCurrentMS: &now})
			if e != nil {
				return e
			}
		} else {
			increment := c.waterIncrement
			if len(childIncrement) != 0 {
				increment = childIncrement[0]
			}
			if e = candidate.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); e != nil {
				return e
			}
		}
		hooks := mdx.ModelPublishHooks{ReadRibbonTick: c.owner.readRibbonTick}
		if m.definition != nil {
			hooks.PublishPRE2Node = func(node *mdx.ModelNodePublication) error { return c.system.PublishModelNode(m.key, node) }
		}
		if e = candidate.Publish(mdx.ModelPoseInput{InstanceWorld: m.world, Camera: camera, NodeDomain: asset.NodeDomain, VisibilityDomain: asset.VisibilityDomain, RibbonVisibilityDomain: asset.RibbonVisibilityDomain, RibbonScalarDomain: asset.RibbonScalarDomain, RibbonTextureSlotDomain: asset.RibbonTextureSlotDomain}, hooks); e != nil {
			return e
		}
	}
	next, pub, e := candidate.Freeze()
	if e != nil {
		return e
	}
	m.ribbon, m.publication = next, pub
	m.ribbonAnchored = true
	c.visited[m.key.ModelInstanceID] = *m
	return nil
}

// spawns为本帧已发布pose的SPN RIBB子实例，接在附件之后。
func (c *ribbonFrameContext) snapshot(objects effectObjectTable, chunks map[uint32][]effectModel, attachments map[attachmentKey]attachmentInstance, spawns ...effectModel) (*mdx.RibbonRenderSnapshot, frozenModelPublications, map[render.ObjectID]uint64, []render.RibbonModelIdentity, error) {
	states := make([]*mdx.RibbonModelState, 0, len(c.quote))
	pubs := frozenModelPublications{}
	ids := map[render.ObjectID]uint64{}
	draw := make([]render.RibbonModelIdentity, 0)
	for at, m := range objects.values {
		id := objects.index.ids[at]
		if m.ribbon == nil {
			continue
		}
		states = append(states, m.ribbon)
		pubs[id] = modelPublicationBinding{m.asset.key, m.publication}
		ids[id] = m.key.ModelInstanceID
		draw = append(draw, render.RibbonModelIdentity{ModelInstanceID: m.key.ModelInstanceID, Generation: m.key.Generation})
	}
	for _, index := range orderedShoreChunks(chunks) {
		for _, m := range chunks[index] {
			if m.ribbon != nil {
				// 宿主只提交成功候选；未pose的派生冻结体尚未绑定，实际pose必置此位。
				if m.publication != nil && !m.publication.Info().PosePublished {
					continue
				}
				states = append(states, m.ribbon)
			}
		}
	}
	for _, key := range orderedAttachmentKeys(attachments) {
		instance := attachments[key]
		m := instance.model
		if instance.prem && !instance.drawn {
			continue
		}
		if m.ribbon != nil && m.publication != nil && m.publication.Info().PosePublished {
			states = append(states, m.ribbon)
		}
	}
	for _, m := range spawns {
		if m.ribbon != nil && m.publication != nil && m.publication.Info().PosePublished {
			states = append(states, m.ribbon)
		}
	}
	if len(states) == 0 {
		return nil, pubs, ids, draw, nil
	}
	input := mdx.RibbonSnapshotInput{Stamp: c.stamp}
	q, e := mdx.QuoteRibbonSnapshot(input, states)
	if e != nil {
		return nil, nil, nil, nil, e
	}
	snapshot, e := mdx.SnapshotRibbon(input, states, q, ribbonBudget())
	if e != nil {
		return nil, nil, nil, nil, e
	}
	return snapshot, pubs, ids, draw, nil
}

// 类型别名的转换只在C内部，真实Schedule仍归cliff原有目录。
func cliffChunk(v uint32) cliff.ChunkID { return cliff.ChunkID(v) }

// 只读副本在C短锁内发布；HTTP不碰FIFO正在替换的模型目录。
func ribbonPlaybackReadout(objects effectObjectTable) map[render.ObjectID]mdx.ModelPublicationInfo {
	out := make(map[render.ObjectID]mdx.ModelPublicationInfo)
	for at, m := range objects.values {
		id := objects.index.ids[at]
		if m.publication != nil {
			out[id] = m.publication.Info()
		}
	}
	return out
}
func ribbonStamp(s mdx.PRE2ClockStamp) mdx.RibbonFrameStamp {
	return mdx.RibbonFrameStamp{DocID: s.DocID, Revision: s.Revision, TerrainOrder: s.TerrainOrder, SimulationRevision: s.SimulationRevision, SampleSerial: s.SampleSerial, PosePublishSerial: s.PosePublishSerial, CameraRevision: s.CameraRevision}
}

// 同一输入失败重试保原readonly根，重进Prepare不再读真实时钟。
type effectFrameBundle struct {
	pending         bool
	input           render.ModelFrameInput
	status          EffectSnapshot
	camera          uint64
	revision, order uint64
	clock           *playbackClock
}

// 后台候选只在owner决定后写lastBundle；宿主必须join后才读写pending，后台不能调用此确认。
func (r *ProcessRuntime) modelFrameResult(ctx context.Context, d *effectDocument, input render.ModelFrameInput, prepareErr error) error {
	if r != nil {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if r.closed.Load() {
			return errors.New("进程逻辑owner已结束")
		}
	}
	if b := d.lastBundle; b != nil && b.input.SampleSerial == input.SampleSerial && b.input.SimulationRevision == input.SimulationRevision {
		b.pending = prepareErr != nil
	}
	return nil
}
func (d *effectDocument) hasRibbon() bool {
	if d == nil {
		return false
	}
	for _, instance := range d.attachments {
		if instance.model.ribbon != nil {
			return true
		}
	}
	if len(d.eventRibbonSpawns()) != 0 {
		return true
	}
	for _, e := range d.prem {
		for _, slot := range e.slots {
			if slot.model.ribbon != nil {
				return true
			}
		}
	}
	for _, m := range d.objects.values {
		if m.ribbon != nil {
			return true
		}
	}
	for _, v := range d.chunks {
		for _, m := range v {
			if m.ribbon != nil {
				return true
			}
		}
	}
	return false
}

// 工作步数及条数使用整数溢出检查，与内存字节无关。
type modelWorkPart struct{ count, steps uint64 }

func modelWork(parts ...modelWorkPart) (uint64, error) {
	var total uint64
	for _, part := range parts {
		if part.count != 0 && part.steps > (math.MaxUint64-total)/part.count {
			return 0, mdx.ErrRibbonBudget
		}
		total += part.count * part.steps
	}
	return total, nil
}
