package app

import (
	"context"
	"errors"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const modelRuntimeLimitBytes uint64 = 128 << 20
const modelMaxModels uint64 = 65536
const modelMaxEmitters uint64 = 65536
const modelMaxPointCapacity uint64 = 4194304

// R86：15198对象图单帧scalar工作量实测43887144，超过原1<<25；上限提到1<<27。
const modelPublishMaxWorkSteps uint64 = 1 << 27

type RibbonRuntimeSnapshot struct {
	Present             bool
	Digest, ClockDigest [32]byte
	Runtime             mdx.RibbonRuntimeCost
	Owned               mdx.RibbonOwnedCost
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
	return mdx.RibbonBudget{MaxModels: modelMaxModels, MaxEmitters: modelMaxEmitters, MaxPointCapacity: modelMaxPointCapacity, MaxWorkSteps: modelPublishMaxWorkSteps, MaxRuntimeBytes: modelRuntimeLimitBytes, MaxSnapshotBytes: effectFrozenLimit}
}

// 临时目录与实际根并集一起先扣信用；票据不保活正文，退出当前同步访问即归还。
func (r *ProcessRuntime) holdEffectWorkspace(n uint64) (func(), error) {
	if _, e := r.metadataQuote(nil, n); e != nil {
		return nil, e
	}
	next, e := terrainMemoryBytes(terrainMemoryPart{1, r.ownerWorkspace}, terrainMemoryPart{1, n})
	if e != nil {
		return nil, e
	}
	r.ownerWorkspace = next
	return func() { r.ownerWorkspace -= n }, nil
}
func ribbonRootReferences(root mdx.RibbonBudgetRoot) (uint64, error) {
	var n uint64
	parts := []terrainMemoryPart{}
	if root.Model != nil {
		parts = append(parts, terrainMemoryPart{1, 16}, terrainMemoryPart{root.Model.Cost().EmitterCount, 6})
	}
	if root.Publication != nil {
		parts = append(parts, terrainMemoryPart{1, 4})
	}
	if root.Snapshot != nil {
		parts = append(parts, terrainMemoryPart{1, 2}, terrainMemoryPart{uint64(root.Snapshot.ModelCount()), 16}, terrainMemoryPart{uint64(root.Snapshot.EmitterCount()), 6})
	}
	n, e := terrainMemoryBytes(parts...)
	return n, e
}
func (r *ProcessRuntime) visitRibbonRoots(extra []*mdx.RibbonModelState, directory map[render.LogicalSourceKey]effectPrototype, visit func(mdx.RibbonBudgetRoot) error) error {
	for _, p := range r.prototypes {
		if p.Ribbon != nil {
			if e := visit(mdx.RibbonBudgetRoot{Model: p.Ribbon}); e != nil {
				return e
			}
		}
	}
	for _, p := range directory {
		if p.Ribbon != nil {
			if e := visit(mdx.RibbonBudgetRoot{Model: p.Ribbon}); e != nil {
				return e
			}
		}
	}
	for _, d := range r.documents {
		if d.lastBundle != nil && d.lastBundle.input.Ribbon != nil {
			if e := visit(mdx.RibbonBudgetRoot{Snapshot: d.lastBundle.input.Ribbon}); e != nil {
				return e
			}
		}
		if d.lastRibbonSnapshot != nil {
			if e := visit(mdx.RibbonBudgetRoot{Snapshot: d.lastRibbonSnapshot}); e != nil {
				return e
			}
		}
		for _, m := range d.objects {
			if m.ribbon != nil {
				if e := visit(mdx.RibbonBudgetRoot{Model: m.ribbon, Publication: m.publication}); e != nil {
					return e
				}
			}
		}
		for _, items := range d.chunks {
			for _, m := range items {
				if m.ribbon != nil {
					if e := visit(mdx.RibbonBudgetRoot{Model: m.ribbon, Publication: m.publication}); e != nil {
						return e
					}
				}
			}
		}
		for _, instance := range d.attachments {
			m := instance.model
			if m.ribbon != nil {
				if e := visit(mdx.RibbonBudgetRoot{Model: m.ribbon, Publication: m.publication}); e != nil {
					return e
				}
			}
		}
		for _, m := range d.eventRibbonSpawns() {
			if e := visit(mdx.RibbonBudgetRoot{Model: m.ribbon, Publication: m.publication}); e != nil {
				return e
			}
		}
		if e := d.visitPREMModels(false, func(m effectModel) error {
			if m.ribbon != nil {
				return visit(mdx.RibbonBudgetRoot{Model: m.ribbon, Publication: m.publication})
			}
			return nil
		}); e != nil {
			return e
		}
	}
	for _, m := range extra {
		if m != nil {
			if e := visit(mdx.RibbonBudgetRoot{Model: m}); e != nil {
				return e
			}
		}
	}
	return nil
}
func (r *ProcessRuntime) ownedRibbonRoots(roots []mdx.RibbonBudgetRoot) (mdx.RibbonOwnedCost, error) {
	var refs uint64
	for _, v := range roots {
		n, e := ribbonRootReferences(v)
		if e != nil {
			return mdx.RibbonOwnedCost{}, e
		}
		refs, e = terrainMemoryBytes(terrainMemoryPart{1, refs}, terrainMemoryPart{1, n})
		if e != nil {
			return mdx.RibbonOwnedCost{}, e
		}
	}
	work, e := terrainMemoryBytes(terrainMemoryPart{refs, 128}, terrainMemoryPart{1, 4096})
	if e != nil {
		return mdx.RibbonOwnedCost{}, e
	}
	free, e := r.holdEffectWorkspace(work)
	if e != nil {
		return mdx.RibbonOwnedCost{}, e
	}
	defer free()
	return mdx.RibbonRootsOwnedBytes(roots)
}
func (r *ProcessRuntime) ribbonOwned(extra []*mdx.RibbonModelState, directory map[render.LogicalSourceKey]effectPrototype, snapshots ...*mdx.RibbonRenderSnapshot) (mdx.RibbonOwnedCost, error) {
	var count, refs uint64
	if e := r.visitRibbonRoots(extra, directory, func(v mdx.RibbonBudgetRoot) error {
		count++
		n, e := ribbonRootReferences(v)
		if e != nil {
			return e
		}
		refs, e = terrainMemoryBytes(terrainMemoryPart{1, refs}, terrainMemoryPart{1, n})
		return e
	}); e != nil {
		return mdx.RibbonOwnedCost{}, e
	}
	for _, snapshot := range snapshots {
		if snapshot == nil {
			continue
		}
		count++
		n, err := ribbonRootReferences(mdx.RibbonBudgetRoot{Snapshot: snapshot})
		if err != nil {
			return mdx.RibbonOwnedCost{}, err
		}
		refs, err = terrainMemoryBytes(terrainMemoryPart{1, refs}, terrainMemoryPart{1, n})
		if err != nil {
			return mdx.RibbonOwnedCost{}, err
		}
	}
	work, e := terrainMemoryBytes(terrainMemoryPart{count, uint64(unsafe.Sizeof(mdx.RibbonBudgetRoot{}))}, terrainMemoryPart{refs, 128}, terrainMemoryPart{1, 4096})
	if e != nil {
		return mdx.RibbonOwnedCost{}, e
	}
	free, e := r.holdEffectWorkspace(work)
	if e != nil {
		return mdx.RibbonOwnedCost{}, e
	}
	defer free()
	roots := make([]mdx.RibbonBudgetRoot, 0, int(count))
	if e = r.visitRibbonRoots(extra, directory, func(v mdx.RibbonBudgetRoot) error { roots = append(roots, v); return nil }); e != nil {
		return mdx.RibbonOwnedCost{}, e
	}
	for _, snapshot := range snapshots {
		if snapshot != nil {
			roots = append(roots, mdx.RibbonBudgetRoot{Snapshot: snapshot})
		}
	}
	return mdx.RibbonRootsOwnedBytes(roots)
}
func (r *ProcessRuntime) frozenOwned() (uint64, error) {
	var n uint64
	for _, d := range r.documents {
		if d.frozenBytes > effectFrozenLimit || n > effectFrozenLimit-d.frozenBytes {
			return 0, mdx.ErrRibbonBudget
		}
		n += d.frozenBytes
	}
	return n, nil
}

// 先从两个联合银行扣RIBB真实根和本次预报价，再让PRE2在首clone前收窄。
func (r *ProcessRuntime) beginEffects(stamp mdx.PRE2ClockStamp, reserveRuntime, reserveFrozen uint64) (*mdx.PRE2System, error) {
	owned, e := r.ribbonOwned(nil, nil)
	if e != nil {
		return nil, e
	}
	frozen, e := r.frozenOwned()
	if e != nil {
		return nil, e
	}
	used, e := terrainMemoryBytes(terrainMemoryPart{1, owned.ModelBytes}, terrainMemoryPart{1, reserveRuntime})
	if e != nil || used >= modelRuntimeLimitBytes {
		return nil, mdx.ErrRibbonBudget
	}
	frozen, e = terrainMemoryBytes(terrainMemoryPart{1, frozen}, terrainMemoryPart{1, owned.PublicationBytes}, terrainMemoryPart{1, owned.SnapshotBytes}, terrainMemoryPart{1, reserveFrozen})
	if e != nil || frozen >= effectFrozenLimit {
		return nil, mdx.ErrRibbonBudget
	}
	// 零在PRE2子口表示继承；剩额为零绝不能传进去。
	counts, e := r.ribbonCounts()
	if e != nil {
		return nil, e
	}
	if counts.EmitterCount >= modelMaxEmitters || counts.PointCapacity > modelMaxPointCapacity || counts.ModelCount+r.system.Cost().ModelCount+r.system.Cost().PrototypeCount > modelMaxModels {
		return nil, mdx.ErrRibbonBudget
	}
	return r.system.BeginStep(stamp, mdx.PRE2Budget{MaxRuntimeBytes: modelRuntimeLimitBytes - used, MaxSnapshotBytes: effectFrozenLimit - frozen, MaxEmitters: modelMaxEmitters - counts.EmitterCount})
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
		out.EmitterCount, e = terrainMemoryBytes(terrainMemoryPart{1, out.EmitterCount}, terrainMemoryPart{1, c.EmitterCount})
		if e != nil {
			return e
		}
		out.PointCapacity, e = terrainMemoryBytes(terrainMemoryPart{1, out.PointCapacity}, terrainMemoryPart{1, c.PointCapacity})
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
		for _, m := range d.objects {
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
func (r *ProcessRuntime) quoteRibbonConstruction(assets []render.ModelAsset, system *mdx.PRE2System, directory map[render.LogicalSourceKey]effectPrototype, extra []effectModel) (uint64, uint64, uint64, error) {
	var runtime, frozen, work uint64
	seen := map[render.LogicalSourceKey]bool{}
	counts, e := r.ribbonCounts(extra...)
	if e != nil {
		return 0, 0, 0, e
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
				return 0, 0, 0, e
			}
			emitters += copies * uint64(asset.Ribbon.Info().EmitterCount)
			points += copies * q.PointCapacity
		}
		if models > modelMaxModels || emitters > modelMaxEmitters || points > modelMaxPointCapacity {
			return 0, 0, 0, mdx.ErrRibbonBudget
		}
	}
	for _, asset := range assets {
		if asset.Ribbon == nil {
			continue
		}
		q, e := mdx.QuoteNewRibbonModel(asset.Ribbon)
		if e != nil {
			return 0, 0, 0, e
		}
		copies := uint64(1)
		if !seen[asset.RuntimeSourceKey] && directory[asset.RuntimeSourceKey].Ribbon == nil {
			copies++
			seen[asset.RuntimeSourceKey] = true
		}
		runtime, e = terrainMemoryBytes(terrainMemoryPart{1, runtime}, terrainMemoryPart{copies, q.RuntimePeakUpper})
		if e != nil {
			return 0, 0, 0, e
		}
		frozen, e = terrainMemoryBytes(terrainMemoryPart{1, frozen}, terrainMemoryPart{copies, q.FrozenPeakUpper})
		if e != nil {
			return 0, 0, 0, e
		}
		work, e = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{copies, q.WorkStepsUpper})
		if e != nil || work > modelPublishMaxWorkSteps {
			return 0, 0, 0, mdx.ErrRibbonBudget
		}
	}
	return runtime, frozen, work, nil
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
	assets                        map[playbackAsset]render.ModelAsset
	system                        *mdx.PRE2System
	waterIncrement                int32
	work                          uint64
	quote                         map[uint64]mdx.RibbonUpdateQuote
	visited                       map[uint64]effectModel
	pending                       map[uint64][2]uint64
	reserveRuntime, reserveFrozen uint64
	snapshotReserve               uint64
	models, emitters, points      uint64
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
		c.work, err = terrainMemoryBytes(terrainMemoryPart{1, c.work}, terrainMemoryPart{1, n})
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
		c.work, err = terrainMemoryBytes(terrainMemoryPart{1, c.work}, terrainMemoryPart{1, visibility}, terrainMemoryPart{1, scalar}, terrainMemoryPart{1, texture})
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
	own, err := c.owner.ownedRibbonRoots([]mdx.RibbonBudgetRoot{{Model: m.ribbon}})
	if err != nil {
		return err
	}
	dr, df := uint64(0), uint64(0)
	if q.RuntimePeakUpper > own.ModelBytes {
		dr = q.RuntimePeakUpper - own.ModelBytes
	}
	if q.FrozenPeakUpper > own.PublicationBytes {
		df = q.FrozenPeakUpper - own.PublicationBytes
	}
	cost := m.ribbon.Cost()
	// 首个模型付快照基项，其后只付实际新增模型／发射器目录。
	snapshot, err := terrainMemoryBytes(terrainMemoryPart{1, 4096}, terrainMemoryPart{cost.EmitterCount, 1024})
	if err != nil {
		return err
	}
	if c.models == 0 {
		snapshot += 16384
	}
	c.reserveRuntime, err = terrainMemoryBytes(terrainMemoryPart{1, c.reserveRuntime}, terrainMemoryPart{1, dr})
	if err != nil {
		return err
	}
	c.reserveFrozen, err = terrainMemoryBytes(terrainMemoryPart{1, c.reserveFrozen}, terrainMemoryPart{1, df}, terrainMemoryPart{1, snapshot})
	if err != nil {
		return err
	}
	c.snapshotReserve += snapshot
	c.work, err = terrainMemoryBytes(terrainMemoryPart{1, c.work}, terrainMemoryPart{1, q.WorkStepsUpper})
	if err != nil {
		return err
	}
	c.models++
	c.emitters += cost.EmitterCount
	c.points += cost.PointCapacity
	if c.models > modelMaxModels || c.emitters > modelMaxEmitters || c.points > modelMaxPointCapacity || c.work > modelPublishMaxWorkSteps {
		return mdx.ErrRibbonBudget
	}
	c.quote[m.key.ModelInstanceID], c.pending[m.key.ModelInstanceID] = q, [2]uint64{dr, df}
	return nil
}

func (r *ProcessRuntime) planRibbonFrame(d *effectDocument, clock *playbackClock, stamp mdx.RibbonFrameStamp, allowPose bool) (*ribbonFrameContext, uint64, uint64, error) {
	c := &ribbonFrameContext{owner: r, stamp: stamp, clock: clock, assets: d.assets, quote: map[uint64]mdx.RibbonUpdateQuote{}, visited: map[uint64]effectModel{}, pending: map[uint64][2]uint64{}}
	for _, m := range d.objects {
		if e := c.add(m, allowPose); e != nil {
			return nil, 0, 0, e
		}
	}
	for index, items := range d.chunks {
		pose := allowPose
		if d.schedule != nil && d.schedule.Scheduled() {
			s, e := d.schedule.ScheduleChunk(cliffChunk(index))
			if e != nil {
				return nil, 0, 0, e
			}
			pose = allowPose && s.Flags&1 != 0
		}
		for _, m := range items {
			if e := c.add(m, pose); e != nil {
				return nil, 0, 0, e
			}
		}
	}
	for _, instance := range d.attachments {
		if instance.prem && (allowPose || !instance.drawn) {
			continue
		}
		if e := c.add(instance.model, allowPose); e != nil {
			return nil, 0, 0, e
		}
	}
	// R88b：存活SPN的RIBB实例同按本帧报价；本帧新生者出生帧不发布，下一帧进入此表。
	for _, m := range d.eventRibbonSpawns() {
		if e := c.add(m, allowPose); e != nil {
			return nil, 0, 0, e
		}
	}
	if !allowPose {
		for _, m := range premRibbonModels(d.prem) {
			if e := c.add(m, false); e != nil {
				return nil, 0, 0, e
			}
		}
	}
	return c, c.reserveRuntime, c.reserveFrozen, nil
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
	reserve := c.pending[m.key.ModelInstanceID]
	c.reserveRuntime -= reserve[0]
	c.reserveFrozen -= reserve[1]
	return nil
}

// spawns为本帧已发布pose的SPN RIBB子实例，接在附件之后。
func (c *ribbonFrameContext) snapshot(objects map[render.ObjectID]effectModel, chunks map[uint32][]effectModel, attachments map[attachmentKey]attachmentInstance, spawns ...effectModel) (*mdx.RibbonRenderSnapshot, frozenModelPublications, map[render.ObjectID]uint64, []render.RibbonModelIdentity, error) {
	states := make([]*mdx.RibbonModelState, 0, len(c.quote))
	pubs := frozenModelPublications{}
	ids := map[render.ObjectID]uint64{}
	draw := make([]render.RibbonModelIdentity, 0)
	for _, id := range orderedEffectObjects(objects) {
		m := objects[id]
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
func ribbonPlaybackReadout(objects map[render.ObjectID]effectModel) map[render.ObjectID]mdx.ModelPublicationInfo {
	out := make(map[render.ObjectID]mdx.ModelPublicationInfo)
	for id, m := range objects {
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
	input                   render.ModelFrameInput
	status                  EffectSnapshot
	camera                  uint64
	revision, order         uint64
	clock                   *playbackClock
	pending                 bool
	reframeScalarBytes      uint64
	reframeScalarBytesKnown bool
}

func (r *ProcessRuntime) modelFrameResult(ctx context.Context, d *effectDocument, input render.ModelFrameInput, prepareErr error) error {
	return r.run(ctx, func() error {
		if b := d.lastBundle; b != nil && b.input.SampleSerial == input.SampleSerial && b.input.SimulationRevision == input.SimulationRevision {
			b.pending = prepareErr != nil
		}
		return nil
	})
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
	for _, m := range d.objects {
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
