package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

type effectModel struct {
	appearance            render.ModelAppearance
	key                   mdx.PRE2ModelKey
	asset                 playbackAsset
	world                 [16]float32
	selection             water.ShoreCellSelection
	sequence              int32
	sequenceStart         int32
	sequenceElapsed       int64
	currentMS, previousMS int32
	first                 bool
	pre2VisibilityF       bool
	deltas                []mdx.PRE2EmitterDelta
	definition            *mdx.PRE2Definition
	ribbon                *mdx.RibbonModelState
	publication           *mdx.ModelPublication
	ordinary              bool
	objectID              render.ObjectID
	ribbonAnchor          playbackAnchor
	ribbonAnchored        bool
	ribbonGlobalRevision  uint64
	scalarState           *mdx.ClassicScalarState
	scalarResult          *mdx.ClassicScalarResult
	scalarF               bool
	scalarPoseSerial      uint64
	nodeState             *mdx.NodeHintState
	nodeResult            *mdx.NodePoseResult
	nodeF                 bool
	nodeGlobalRevision    uint64
}

// 正文仅进程FIFO可写；快照、resolver和DerivedModels均在成功事件末尾另行冻结。
type effectDocument struct {
	docID                     string
	profileID                 string
	revision, terrainOrder    uint64
	width, height             uint32
	points                    [][7]byte
	native                    *water.NativePointView
	assets                    map[playbackAsset]render.ModelAsset
	textures                  map[render.AssetKey]render.TextureAsset
	shore                     *sceneimport.PreparedShore
	schedule                  *cliff.State
	weather                   *weatherDocument
	objects                   map[render.ObjectID]effectModel
	attachments               map[attachmentKey]attachmentInstance
	prem                      map[premKey]premEmitter
	events                    *eventState
	eventGround               *eventGround // R89：SPL/FPT出生时的水位与地表footprints查询；暖恢复随新Prepared替换
	scalarObjects             map[render.ObjectID]scalarObjectState
	scalarBytes               uint64
	chunks                    map[uint32][]effectModel
	bindings                  map[uint64]effectBinding
	nativeAnchor              time.Time
	poseSuspended             bool
	reframe                   bool
	lastSnapshot              *mdx.PRE2RenderSnapshot
	lastRibbonSnapshot        *mdx.RibbonRenderSnapshot
	lastBundle                *effectFrameBundle
	frozenBytes               uint64
	shoreMaintenance          []ShoreMaintenanceEvent
	shoreMaintenanceTruncated bool
}

type effectBinding struct {
	asset      playbackAsset
	generation uint64
	definition *mdx.PRE2Definition
}
type frozenEffectBindings map[uint64]effectBinding

func (b frozenEffectBindings) ResolvePRE2Binding(id uint64) (render.AssetKey, render.LogicalSourceKey, error) {
	v, ok := b[id]
	if !ok {
		return render.AssetKey{}, render.LogicalSourceKey{}, errors.New("PRE2实例可信绑定已过期")
	}
	return v.asset.key, v.asset.source, nil
}

type plannedShore struct {
	selection water.ShoreCellSelection
	family    []sceneimport.ShoreSlot
}
type shoreOperation struct {
	index   uint32
	destroy bool
	kind    cliff.ScheduleActionKind
	ordinal uint32
}

func (d *effectDocument) groundView() water.GroundView {
	return water.GroundView{Width: d.width, Height: d.height, Points: d.points, Native: d.native, Deformation: water.GroundDeformationInactive}
}

func (d *effectDocument) planChunk(index uint32) ([]plannedShore, error) {
	if d.shore == nil || !d.shore.Rules.TypeCreated || !d.shore.Rules.Enabled || !d.shore.Rules.CliffShore && !d.shore.Rules.RollingShore {
		return nil, nil
	}
	if !d.shore.BaseReady() {
		return nil, errors.New("已创建水类型缺少岸浪基础定义")
	}
	columns := (d.width-2)/4 + 1
	x0, y0 := (index%columns)*4, (index/columns)*4
	if x0 >= d.width-1 || y0 >= d.height-1 {
		return nil, errors.New("岸浪dirty chunk越界")
	}
	view := d.groundView()
	var out []plannedShore
	for y := y0; y < min(y0+4, d.height-1); y++ {
		for x := x0; x < min(x0+4, d.width-1); x++ {
			selection, err := d.shore.Ground.ShoreCell(view, x, y, d.shore.Rules)
			if err != nil {
				return nil, err
			}
			if !selection.Present {
				continue
			}
			family := int(selection.Family)
			if family < 0 || family >= len(d.shore.Families) || !d.shore.Families[family].Complete() {
				return nil, fmt.Errorf("岸浪所需族%d未准备", family)
			}
			if len(d.shore.Families[family].Slots) == 0 {
				continue
			}
			out = append(out, plannedShore{selection, d.shore.Families[family].Slots})
		}
	}
	return out, nil
}

func (d *effectDocument) modelAsset(id playbackAsset) (render.ModelAsset, error) {
	m, ok := d.assets[id]
	if !ok {
		return m, errors.New("FX引用不属于当前冷模型目录")
	}
	return m, nil
}

func (r *ProcessRuntime) construct(system *mdx.PRE2System, directory map[render.LogicalSourceKey]effectPrototype, nextPrototype, nextModel *uint64, docID string, generation uint64, asset render.ModelAsset, world [16]float32, random *kkwerand.Transaction) (effectModel, error) {
	if *nextModel == math.MaxUint64 {
		return effectModel{}, errors.New("模型运行ID已用尽")
	}
	*nextModel++
	m := effectModel{key: mdx.PRE2ModelKey{DocID: docID, ModelInstanceID: *nextModel, Generation: generation}, asset: playbackAsset{asset.Key, asset.SourceKey}, world: world, first: true, sequence: -1, appearance: render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}}
	if asset.PRE2 != nil {
		prototype, err := r.prototype(system, directory, asset, random, nextPrototype)
		if err != nil {
			return m, err
		}
		if err = system.CloneInstance(m.key, prototype, random); err != nil {
			return m, err
		}
		m.definition = directory[asset.RuntimeSourceKey].Definition
		m.deltas = make([]mdx.PRE2EmitterDelta, asset.PRE2.Info().EmitterCount)
		for n := range m.deltas {
			m.deltas[n].SourceOrdinal = uint32(n)
		}
	}
	if err := r.constructRibbon(directory, nextPrototype, &m, asset); err != nil {
		return m, err
	}
	return m, nil
}

func (r *ProcessRuntime) installEffects(ctx context.Context, p *sceneimport.Prepared, old *effectDocument, accept func(*effectDocument, func()) error) (*effectDocument, error) {
	var result *effectDocument
	err := r.run(ctx, func() error {
		if old != nil && old.docID == p.Scene.DocID {
			if !sameEffectCatalog(old, p) {
				return errors.New("同Doc恢复岸浪/PRE2冷目录改变")
			}
			if _, err := r.coldQuote(p); err != nil {
				return err
			}
			owned, err := old.metadataBytes()
			if err != nil {
				return err
			}
			if _, err = r.metadataQuote(old, owned); err != nil {
				return err
			}
			assets, textures := preparedEffectCatalog(p)
			ground := newEventGround(p)
			commit := func() {
				old.assets, old.textures, old.shore = assets, textures, p.Shore
				old.eventGround = ground
				old.reframe = old.lastBundle != nil && old.hasPreparedModels()
				result = old
			}
			if accept != nil {
				return accept(old, commit)
			}
			commit()
			return nil
		}
		coldBytes, err := terrainMemoryBytes(terrainMemoryPart{uint64(len(p.Scene.Terrain.Points)), 7}, terrainMemoryPart{uint64(len(p.Scene.Models)), uint64(unsafe.Sizeof(render.ModelAsset{})) + 128}, terrainMemoryPart{uint64(len(p.Scene.Objects)), uint64(unsafe.Sizeof(effectModel{})) + 512})
		if err != nil || coldBytes > effectMetadataLimit {
			return mdx.ErrPRE2Budget
		}
		if _, err = r.metadataQuote(nil, coldBytes); err != nil {
			return err
		}
		if _, err = r.coldQuote(p); err != nil {
			return err
		}
		d := &effectDocument{docID: p.Scene.DocID, profileID: p.EditorProfile.Info().ID, revision: p.Scene.Revision, width: p.Scene.Terrain.Width, height: p.Scene.Terrain.Height, points: append([][7]byte(nil), p.Scene.Terrain.Points...), native: p.Scene.NativePoints, shore: p.Shore, objects: map[render.ObjectID]effectModel{}, chunks: map[uint32][]effectModel{}, bindings: map[uint64]effectBinding{}}
		d.assets, d.textures = preparedEffectCatalog(p)
		d.eventGround = newEventGround(p)
		d.scalarObjects = make(map[render.ObjectID]scalarObjectState)
		for _, object := range p.Scene.Objects {
			if value, ok := scalarObjectFor(d.assets[playbackAsset{object.Asset, object.ModelSourceKey}], object, scalarObjectState{}); ok {
				d.scalarObjects[object.ID] = value
			}
		}
		if p.Cliffs != nil {
			d.schedule = p.Cliffs.State
			if d.schedule != nil && d.schedule.Scheduled() {
				d.terrainOrder = d.schedule.ScheduleInfo().Order
			}
		}
		// 先完成所有资源/坐标选择，尚不构造模型、不消费CRT。
		plans := map[uint32][]plannedShore{}
		if p.Scene.Water != nil {
			columns, rows := (d.width-2)/4+1, (d.height-2)/4+1
			for index := uint32(0); index < columns*rows; index++ {
				if d.schedule != nil && d.schedule.Scheduled() {
					state, e := d.schedule.ScheduleChunk(cliff.ChunkID(index))
					if e != nil {
						return e
					}
					if state.Flags&2 == 0 {
						continue
					}
				}
				plan, err := d.planChunk(index)
				if err != nil {
					return err
				}
				if len(plan) > 0 {
					plans[index] = plan
				}
			}
		}
		plannedCount := uint64(0)
		for _, plan := range plans {
			plannedCount += uint64(len(plan))
		}
		plannedBytes, err := terrainMemoryBytes(terrainMemoryPart{plannedCount, uint64(unsafe.Sizeof(effectModel{})) + 512})
		if err != nil {
			return err
		}
		if _, err = r.metadataQuote(d, plannedBytes); err != nil {
			return err
		}
		assetsForQuote := make([]render.ModelAsset, 0, len(p.Scene.Objects)+int(plannedCount)*2)
		for _, o := range p.Scene.Objects {
			if !o.ShadowOnly {
				assetsForQuote = append(assetsForQuote, d.assets[playbackAsset{o.Asset, o.ModelSourceKey}])
			}
		}
		for _, plan := range plans {
			for _, cell := range plan {
				for _, slot := range cell.family {
					if slot.State == sceneimport.ShoreSlotReady {
						assetsForQuote = append(assetsForQuote, slot.Asset)
					}
				}
			}
		}
		assetsForQuote, releaseAttachments, err := r.attachmentConstructionAssets(d, assetsForQuote)
		if err != nil {
			return err
		}
		defer releaseAttachments()
		reserveRuntime, reserveFrozen, _, err := r.quoteRibbonConstruction(assetsForQuote, r.system, r.prototypes, nil)
		if err != nil {
			return err
		}
		stamp := mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, StepSerial: r.stepSerial, PosePublishSerial: r.poseSerial}
		candidate, err := r.beginEffects(stamp, reserveRuntime, reserveFrozen)
		if err != nil {
			return err
		}
		directory := clonePrototypes(r.prototypes)
		nextPrototype, nextModel := r.nextPrototype, r.nextModel
		tx, err := r.random.Begin()
		if err != nil {
			return err
		}
		defer tx.Abort()
		if old != nil {
			for _, key := range orderedAttachmentKeys(old.attachments) {
				model := old.attachments[key].model
				if model.definition != nil {
					if err = candidate.RetireInstance(model.key); err != nil {
						return err
					}
				}
			}
			if err = old.retireEventSpawns(candidate); err != nil {
				return err
			}
			for _, id := range orderedEffectObjects(old.objects) {
				m := old.objects[id]
				if asset := old.assets[m.asset]; asset.PRE2 != nil {
					if err = candidate.RetireInstance(m.key); err != nil {
						return err
					}
				}
			}
			for _, index := range orderedShoreChunks(old.chunks) {
				for _, m := range old.chunks[index] {
					if asset := old.assets[m.asset]; asset.PRE2 != nil {
						if err = candidate.RetireInstance(m.key); err != nil {
							return err
						}
					}
				}
			}
		}
		for _, object := range p.Scene.Objects {
			if object.ShadowOnly {
				continue
			}
			asset, err := d.modelAsset(playbackAsset{object.Asset, object.ModelSourceKey})
			if err != nil {
				return err
			}
			if asset.PRE2 == nil && asset.Ribbon == nil && asset.Attachments == nil && asset.PREM == nil {
				continue
			}
			m, err := r.construct(candidate, directory, &nextPrototype, &nextModel, d.docID, uint64(object.ID.Generation), asset, war3ModelWorld(object.World), tx)
			if err != nil {
				return err
			}
			m.ordinary, m.objectID = true, object.ID
			m.appearance = object.Appearance
			d.objects[object.ID] = m
			d.bindings[m.key.ModelInstanceID] = effectBinding{m.asset, m.key.Generation, m.definition}
		}
		for _, index := range orderedShorePlans(plans) {
			models, err := r.constructShore(candidate, directory, &nextPrototype, &nextModel, d, plans[index], tx)
			if err != nil {
				return err
			}
			d.chunks[index] = models
			for _, m := range models {
				d.bindings[m.key.ModelInstanceID] = effectBinding{m.asset, m.key.Generation, m.definition}
			}
		}
		d.attachments, err = r.syncAttachments(candidate, directory, &nextPrototype, &nextModel, d, d.objects, d.chunks, tx)
		if err != nil {
			return err
		}
		for _, instance := range d.attachments {
			m := instance.model
			d.bindings[m.key.ModelInstanceID] = effectBinding{m.asset, m.key.Generation, m.definition}
		}
		if err = r.releaseUnusedPrototypes(candidate, directory, d, old); err != nil {
			return err
		}
		commit := func() {
			tx.Commit()
			r.system, r.prototypes, r.nextPrototype, r.nextModel = candidate, directory, nextPrototype, nextModel
			if old != nil {
				r.retainClosing(candidate, old)
				delete(r.documents, old.docID)
			}
			r.documents[d.docID] = d
			result = d
		}
		if accept != nil {
			return accept(d, commit)
		}
		commit()
		return nil
	})
	return result, err
}

func (r *ProcessRuntime) constructShore(system *mdx.PRE2System, directory map[render.LogicalSourceKey]effectPrototype, nextPrototype, nextModel *uint64, d *effectDocument, plans []plannedShore, tx *kkwerand.Transaction) ([]effectModel, error) {
	var models []effectModel
	for _, plan := range plans {
		variant, err := tx.Range(0, int32(len(plan.family)))
		if err != nil {
			return nil, err
		}
		slot := plan.family[variant]
		if slot.State == sceneimport.ShoreSlotNativeRejected {
			continue
		}
		if slot.State != sceneimport.ShoreSlotReady {
			return nil, errors.New("岸浪抽中无效声明槽")
		}
		asset := slot.Asset
		world, err := mdx.ShoreModelWorld(plan.selection.Position, plan.selection.Rotation)
		if err != nil {
			return nil, err
		}
		m, err := r.construct(system, directory, nextPrototype, nextModel, d.docID, 1, asset, world, tx)
		if err != nil {
			return nil, err
		}
		// 原load/clone先完成全部slot构造，ready回调随后才选择Stand。
		sequences := modelSequences(asset)
		var sequence int32
		if d.shore.UsesGameStand() {
			sequence, err = mdx.SelectClassicStandGame(sequences, tx)
		} else {
			sequence, err = mdx.SelectClassicStand(sequences, tx)
		}
		if err != nil {
			return nil, err
		}
		metadata, _, err := modelPlaybackDefinition(asset)
		if err != nil {
			return nil, err
		}
		if metadata.defaultSequence == -1 {
			sequence = -1
		}
		selected, err := sequenceByID(metadata, sequence)
		if err != nil {
			return nil, err
		}
		m.selection, m.sequence, m.sequenceStart = plan.selection, sequence, selected.Start
		models = append(models, m)
	}
	return models, nil
}

// 作者已提交后的逻辑维护先于GPU Apply。GPU失败不倒写作者、CRT或本次实例生命周期。
func (r *ProcessRuntime) maintainEffects(ctx context.Context, d *effectDocument, change render.ChangeSet) error {
	if d == nil {
		return nil
	}
	return r.run(ctx, func() error {
		if change.DocID != d.docID {
			return errors.New("FX维护跨Doc")
		}
		order := d.terrainOrder
		if change.TerrainPlan != nil {
			order = change.TerrainPlan.Info().AfterOrder
		}
		if change.Revision < d.revision || change.Revision == d.revision && order <= d.terrainOrder {
			return nil
		}
		if change.BaseRevision != d.revision || order < d.terrainOrder {
			return errors.New("FX维护作者/Order前态不符")
		}
		for _, point := range change.Terrain {
			if uint64(point.Index) >= uint64(len(d.points)) {
				return errors.New("FX维护完整7B点越界")
			}
			before := d.points[point.Index]
			if d.native != nil {
				var err error
				before, err = d.native.AuthorPoint(point.Index)
				if err != nil {
					return err
				}
			}
			if before != point.Before {
				return errors.New("FX维护完整7B前态不符")
			}
		}
		oldNative, oldShore := d.native, d.shore
		if change.NativePoints != nil {
			if change.NativePoints.Before() != d.native {
				return errors.New("FX维护Native前驱不符")
			}
			d.native = change.NativePoints.After()
		} else if change.TerrainPlan != nil && change.TerrainPlan.NativeAfter() != nil {
			if change.TerrainPlan.NativeBefore() != d.native {
				return errors.New("FX维护Plan Native前驱不符")
			}
			d.native = change.TerrainPlan.NativeAfter()
		}
		if change.TerrainPlan != nil && d.shore != nil {
			if wi, ok := change.TerrainPlan.WaterInfo(); ok {
				copy := *d.shore
				copy.Rules.TypeCreated = wi.AfterCreated
				d.shore = &copy
			}
		}
		for _, point := range change.Terrain {
			d.points[point.Index] = point.After
		}
		committed := false
		defer func() {
			if !committed {
				d.native, d.shore = oldNative, oldShore
				for _, point := range change.Terrain {
					d.points[point.Index] = point.Before
				}
			}
		}()
		plans := map[uint32][]plannedShore{}
		columns := (d.width-2)/4 + 1
		var operations []shoreOperation
		var scheduled *cliff.State
		if change.TerrainPlan != nil {
			scheduled = change.TerrainPlan.AfterSurface()
		}
		if scheduled != nil && scheduled.Scheduled() {
			for ordinal, action := range change.TerrainPlan.SchedulePatch().Actions {
				switch action.Kind {
				case cliff.ScheduleBuild, cliff.ScheduleWater, cliff.ScheduleShore:
					operations = append(operations, shoreOperation{index: uint32(action.Chunk), kind: action.Kind, ordinal: uint32(ordinal)})
				case cliff.ScheduleDestroy:
					operations = append(operations, shoreOperation{index: uint32(action.Chunk), destroy: true, kind: action.Kind, ordinal: uint32(ordinal)})
				}
			}
		} else {
			seen := map[uint32]bool{}
			for _, dirty := range change.Dirty {
				if dirty.Mask&render.DirtyShoreline == 0 {
					continue
				}
				index := dirty.Y*columns + dirty.X
				if !seen[index] {
					seen[index] = true
					operations = append(operations, shoreOperation{index: index})
				}
			}
		}
		for _, operation := range operations {
			if operation.destroy {
				continue
			}
			if _, seen := plans[operation.index]; seen {
				continue
			}
			plan, err := d.planChunk(operation.index)
			if err != nil {
				return err
			}
			plans[operation.index] = plan
		}
		coldObjects := append([]render.Object(nil), change.Upsert...)
		for _, update := range change.Updated {
			coldObjects = append(coldObjects, update.After)
		}
		if err := r.checkPlannedCold(d, plans, coldObjects); err != nil {
			return err
		}
		owned, err := d.metadataBytes()
		if err != nil {
			return err
		}
		traceRows := uint64(0)
		if len(operations) != 0 {
			traceRows = maxShoreMaintenance
		}
		additional, err := terrainMemoryBytes(terrainMemoryPart{1, owned}, terrainMemoryPart{uint64(len(operations))*16 + uint64(len(change.Upsert)), uint64(unsafe.Sizeof(effectModel{})) + 512}, terrainMemoryPart{traceRows, uint64(unsafe.Sizeof(ShoreMaintenanceEvent{}))})
		if err != nil {
			return err
		}
		if _, err = r.metadataQuote(d, additional); err != nil {
			return err
		}
		var assetsForQuote []render.ModelAsset
		for _, o := range coldObjects {
			assetsForQuote = append(assetsForQuote, d.assets[playbackAsset{o.Asset, o.ModelSourceKey}])
		}
		for _, operation := range operations {
			if !operation.destroy {
				for _, cell := range plans[operation.index] {
					for _, slot := range cell.family {
						if slot.State == sceneimport.ShoreSlotReady {
							assetsForQuote = append(assetsForQuote, slot.Asset)
						}
					}
				}
			}
		}
		assetsForQuote, releaseAttachments, err := r.attachmentConstructionAssets(d, assetsForQuote)
		if err != nil {
			return err
		}
		defer releaseAttachments()
		reserveRuntime, reserveFrozen, _, err := r.quoteRibbonConstruction(assetsForQuote, r.system, r.prototypes, nil)
		if err != nil {
			return err
		}
		stamp := mdx.PRE2ClockStamp{DocID: d.docID, Revision: change.Revision, TerrainOrder: order, StepSerial: r.stepSerial, PosePublishSerial: r.poseSerial}
		candidate, err := r.beginEffects(stamp, reserveRuntime, reserveFrozen)
		if err != nil {
			return err
		}
		directory := clonePrototypes(r.prototypes)
		nextPrototype, nextModel := r.nextPrototype, r.nextModel
		tx, err := r.random.Begin()
		if err != nil {
			return err
		}
		defer tx.Abort()
		objects := cloneEffectObjects(d.objects)
		scalarObjects := d.scalarChanges(change)
		added := map[render.ObjectID]render.Object{}
		updated := map[render.ObjectID]render.Object{}
		for _, object := range change.Upsert {
			added[object.ID] = object
		}
		for _, object := range change.Updated {
			updated[object.After.ID] = object.After
		}
		events := change.ObjectEvents
		if len(events) == 0 {
			for _, id := range change.Remove {
				events = append(events, render.ObjectEvent{Kind: render.ObjectEventRemove, ID: id})
			}
			for _, object := range change.Upsert {
				events = append(events, render.ObjectEvent{Kind: render.ObjectEventAdd, ID: object.ID})
			}
			for _, object := range change.Updated {
				events = append(events, render.ObjectEvent{Kind: render.ObjectEventUpdate, ID: object.After.ID})
			}
		}
		for _, event := range events {
			previous, exists := objects[event.ID]
			var object render.Object
			if event.Kind == render.ObjectEventAdd {
				object = added[event.ID]
			} else if event.Kind == render.ObjectEventUpdate {
				object = updated[event.ID]
			}
			if event.Kind == render.ObjectEventRemove || exists && (object.ShadowOnly || previous.asset != (playbackAsset{object.Asset, object.ModelSourceKey})) {
				if exists {
					if previous.definition != nil {
						if err = candidate.RetireInstance(previous.key); err != nil {
							return err
						}
					}
					delete(objects, event.ID)
				}
				if event.Kind == render.ObjectEventRemove {
					continue
				}
				exists = false
			}
			if object.ShadowOnly {
				continue
			}
			asset, err := d.modelAsset(playbackAsset{object.Asset, object.ModelSourceKey})
			if err != nil {
				return err
			}
			if asset.PRE2 == nil && asset.Ribbon == nil && asset.Attachments == nil && asset.PREM == nil {
				continue
			}
			if exists {
				previous.world = war3ModelWorld(object.World)
				previous.appearance = object.Appearance
				objects[event.ID] = previous
				continue
			}
			m, err := r.construct(candidate, directory, &nextPrototype, &nextModel, d.docID, uint64(object.ID.Generation), asset, war3ModelWorld(object.World), tx)
			if err != nil {
				return err
			}
			m.ordinary, m.objectID = true, object.ID
			m.appearance = object.Appearance
			objects[event.ID] = m
		}
		chunks := map[uint32][]effectModel{}
		trace := d.shoreMaintenance
		truncated := d.shoreMaintenanceTruncated
		if len(operations) != 0 {
			trace = make([]ShoreMaintenanceEvent, 0, maxShoreMaintenance)
			trace = append(trace, d.shoreMaintenance...)
		}
		for _, operation := range operations {
			index := operation.index
			previous, seen := chunks[index]
			if !seen {
				previous = d.chunks[index]
			}
			for _, model := range previous {
				if asset := d.assets[model.asset]; asset.PRE2 != nil {
					if err = candidate.RetireInstance(model.key); err != nil {
						return err
					}
				}
			}
			if operation.destroy {
				chunks[index] = nil
				trace, truncated = appendShoreMaintenance(trace, truncated, ShoreMaintenanceEvent{Order: order, ActionOrdinal: operation.ordinal, Kind: operation.kind, Chunk: index})
				continue
			}
			models, err := r.constructShore(candidate, directory, &nextPrototype, &nextModel, d, plans[index], tx)
			if err != nil {
				return err
			}
			chunks[index] = models
			trace, truncated = appendShoreMaintenance(trace, truncated, ShoreMaintenanceEvent{Order: order, ActionOrdinal: operation.ordinal, Kind: operation.kind, Chunk: index, Created: d.shore != nil && d.shore.Rules.TypeCreated, Cells: uint32(len(plans[index]))})
		}
		proposed := *d
		proposed.scalarObjects = scalarObjects
		proposed.chunks = make(map[uint32][]effectModel, len(d.chunks)+len(chunks))
		for index, models := range d.chunks {
			proposed.chunks[index] = models
		}
		for index, models := range chunks {
			proposed.chunks[index] = models
		}
		proposed.objects = objects
		attachments, err := r.syncAttachments(candidate, directory, &nextPrototype, &nextModel, &proposed, objects, proposed.chunks, tx)
		if err != nil {
			return err
		}
		proposed.attachments = attachments
		scalarBytes, err := r.measureScalarBytes(&proposed)
		if err != nil {
			return err
		}
		if err = rebaseWeather(d, change); err != nil {
			return err
		}
		tx.Commit()
		r.system, r.prototypes, r.nextPrototype, r.nextModel = candidate, directory, nextPrototype, nextModel
		d.objects, d.scalarObjects, d.scalarBytes = objects, scalarObjects, scalarBytes
		d.attachments = attachments
		d.shoreMaintenance, d.shoreMaintenanceTruncated = trace, truncated
		bindings := make(map[uint64]effectBinding, len(d.bindings)+len(objects))
		for id, binding := range d.bindings {
			bindings[id] = binding
		}
		d.bindings = bindings
		for _, instance := range attachments {
			model := instance.model
			d.bindings[model.key.ModelInstanceID] = effectBinding{model.asset, model.key.Generation, model.definition}
		}
		for _, model := range objects {
			d.bindings[model.key.ModelInstanceID] = effectBinding{model.asset, model.key.Generation, model.definition}
		}
		for index, models := range chunks {
			if len(models) == 0 {
				delete(d.chunks, index)
			} else {
				d.chunks[index] = models
			}
			for _, model := range models {
				d.bindings[model.key.ModelInstanceID] = effectBinding{model.asset, model.key.Generation, model.definition}
			}
		}
		d.revision, d.terrainOrder = change.Revision, order
		if scheduled != nil {
			d.schedule = scheduled
		}
		committed = true
		return nil
	})
}

func appendShoreMaintenance(trace []ShoreMaintenanceEvent, truncated bool, event ShoreMaintenanceEvent) ([]ShoreMaintenanceEvent, bool) {
	if len(trace) == maxShoreMaintenance {
		copy(trace, trace[1:])
		trace = trace[:maxShoreMaintenance-1]
		truncated = true
	}
	return append(trace, event), truncated
}

func orderedEffectObjects(models map[render.ObjectID]effectModel) []render.ObjectID {
	ids := make([]render.ObjectID, 0, len(models))
	for id := range models {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if ids[i].Slot != ids[j].Slot {
			return ids[i].Slot < ids[j].Slot
		}
		return ids[i].Generation < ids[j].Generation
	})
	return ids
}
func orderedShoreChunks(chunks map[uint32][]effectModel) []uint32 {
	ids := make([]uint32, 0, len(chunks))
	for id := range chunks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
func orderedShorePlans(chunks map[uint32][]plannedShore) []uint32 {
	ids := make([]uint32, 0, len(chunks))
	for id := range chunks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
func cloneEffectObjects(source map[render.ObjectID]effectModel) map[render.ObjectID]effectModel {
	out := make(map[render.ObjectID]effectModel, len(source))
	for k, v := range source {
		out[k] = v
	}
	return out
}

// P为自身的逆；普通Object输入和岸浪输出都恰好换轴一次。
func war3ModelWorld(source [16]float32) (out [16]float32) {
	order := [4]int{0, 2, 1, 3}
	for column := range 4 {
		for row := range 4 {
			out[column*4+row] = source[order[column]*4+order[row]]
		}
	}
	return out
}

func sameEffectCatalog(old *effectDocument, fresh *sceneimport.Prepared) bool {
	if old == nil || fresh == nil || old.docID != fresh.Scene.DocID || old.profileID != fresh.EditorProfile.Info().ID || len(old.assets) != len(fresh.Scene.Models) {
		return false
	}
	if old.shore == nil != (fresh.Shore == nil) {
		return false
	}
	if old.shore != nil && old.shore.Key != fresh.Shore.Key {
		return false
	}
	for _, asset := range fresh.Scene.Models {
		previous, ok := old.assets[playbackAsset{asset.Key, asset.SourceKey}]
		if !ok || previous.NodeDomain != asset.NodeDomain || previous.VisibilityDomain != asset.VisibilityDomain || previous.RibbonVisibilityDomain != asset.RibbonVisibilityDomain || previous.RibbonScalarDomain != asset.RibbonScalarDomain || previous.RibbonTextureSlotDomain != asset.RibbonTextureSlotDomain || previous.RuntimeSourceKey != asset.RuntimeSourceKey || previous.PRE2 == nil != (asset.PRE2 == nil) || previous.Ribbon == nil != (asset.Ribbon == nil) {
			return false
		}
		if asset.PRE2 != nil && asset.PRE2.Info() != previous.PRE2.Info() {
			return false
		}
		if previous.Definition == nil != (asset.Definition == nil) {
			return false
		}
		if asset.Definition != nil && asset.Definition.Info() != previous.Definition.Info() {
			return false
		}
		if asset.Ribbon != nil && asset.Ribbon.Info() != previous.Ribbon.Info() {
			return false
		}
		if previous.Attachments == nil != (asset.Attachments == nil) || asset.Attachments != nil && asset.Attachments.Info() != previous.Attachments.Info() || len(previous.AttachmentModels) != len(asset.AttachmentModels) {
			return false
		}
		for n, binding := range asset.AttachmentModels {
			if binding != previous.AttachmentModels[n] {
				return false
			}
		}
		if previous.PREM == nil != (asset.PREM == nil) || asset.PREM != nil && asset.PREM.Info() != previous.PREM.Info() || !slices.Equal(previous.PREMModels, asset.PREMModels) {
			return false
		}
		if previous.Events == nil != (asset.Events == nil) || asset.Events != nil && asset.Events.Info().Key != previous.Events.Info().Key || !slices.Equal(previous.EventResources, asset.EventResources) {
			return false
		}
		if previous.NodePose == nil != (asset.NodePose == nil) || asset.NodePose != nil && asset.NodePose.Info() != previous.NodePose.Info() {
			return false
		}
	}
	return true
}
