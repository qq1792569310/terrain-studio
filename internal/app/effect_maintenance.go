package app

import (
	"math"
	"slices"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 只有新旧均无岸浪实例，且普通对象的效果生命周期稳定时才接纳轻量维护。
func (d *effectDocument) maintainStableEffects(change render.ChangeSet, operations []shoreOperation, plans map[uint32][]plannedShore, scheduled *cliff.State, order uint64) (bool, error) {
	for _, operation := range operations {
		if len(d.chunks[operation.index]) != 0 || len(plans[operation.index]) != 0 {
			return false, nil
		}
	}
	objects, stable := d.stableEffectObjects(change)
	if !stable {
		return false, nil
	}
	scalarObjects := d.scalarChanges(change)
	if err := rebaseWeather(d, change); err != nil {
		return false, err
	}
	if len(operations) != 0 {
		trace := make([]ShoreMaintenanceEvent, 0, maxShoreMaintenance)
		trace = append(trace, d.shoreMaintenance...)
		truncated := d.shoreMaintenanceTruncated
		created := d.shore != nil && d.shore.Rules.TypeCreated
		for _, operation := range operations {
			delete(d.chunks, operation.index)
			trace, truncated = appendShoreMaintenance(trace, truncated, ShoreMaintenanceEvent{Order: order, ActionOrdinal: operation.ordinal, Chunk: operation.index, Kind: operation.kind, Created: !operation.destroy && created})
		}
		d.shoreMaintenance, d.shoreMaintenanceTruncated = trace, truncated
	}
	d.objects, d.scalarObjects = objects, scalarObjects
	d.revision, d.terrainOrder = change.Revision, order
	if scheduled != nil {
		d.schedule = scheduled
	}
	return true, nil
}

func (d *effectDocument) stableEffectObjects(change render.ChangeSet) (effectObjectTable, bool) {
	if len(change.Upsert) != 0 || len(change.Remove) != 0 {
		return effectObjectTable{}, false
	}
	for _, event := range change.ObjectEvents {
		if event.Kind != render.ObjectEventUpdate {
			return effectObjectTable{}, false
		}
	}
	updated := make(map[render.ObjectID]render.Object, len(change.Updated))
	for _, update := range change.Updated {
		before, after := update.Before, update.After
		if before.ID != after.ID || before.Asset != after.Asset || before.ModelSourceKey != after.ModelSourceKey || before.ShadowOnly != after.ShadowOnly {
			return effectObjectTable{}, false
		}
		updated[after.ID] = after
	}
	objects := d.objects
	cloned := false
	equalBits := func(a, b float32) bool { return math.Float32bits(a) == math.Float32bits(b) }
	count := len(change.Updated)
	if len(change.ObjectEvents) != 0 {
		count = len(change.ObjectEvents)
	}
	for i := 0; i < count; i++ {
		var id render.ObjectID
		if len(change.ObjectEvents) != 0 {
			id = change.ObjectEvents[i].ID
		} else {
			id = change.Updated[i].After.ID
		}
		object, present := updated[id]
		if !present {
			return effectObjectTable{}, false
		}
		at, exists := objects.index.objects[id]
		if object.ShadowOnly {
			if exists {
				return effectObjectTable{}, false
			}
			continue
		}
		key := playbackAsset{object.Asset, object.ModelSourceKey}
		asset, known := d.assets[key]
		if !known {
			// 交原冷路径报告未知来源，不能当作无效果对象跳过。
			return effectObjectTable{}, false
		}
		needsEffect := asset.PRE2 != nil || asset.Ribbon != nil || asset.Attachments != nil || asset.PREM != nil
		if needsEffect != exists {
			return effectObjectTable{}, false
		}
		if !exists {
			continue
		}
		model := &objects.values[at]
		if model.asset != key || (model.definition != nil) != (asset.PRE2 != nil) || (model.ribbon != nil) != (asset.Ribbon != nil) {
			return effectObjectTable{}, false
		}
		world, appearance := war3ModelWorld(object.World), object.Appearance
		if slices.EqualFunc(model.world[:], world[:], equalBits) && model.appearance.DefinitionRGB == appearance.DefinitionRGB && model.appearance.Opacity == appearance.Opacity && slices.EqualFunc(model.appearance.EffectiveScale[:], appearance.EffectiveScale[:], equalBits) {
			continue
		}
		if !cloned {
			objects = objects.clone()
			cloned = true
		}
		objects.values[at].world, objects.values[at].appearance = world, appearance
	}
	return objects, true
}
