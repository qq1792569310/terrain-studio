package render

import "terrainstudiokaijuv3/internal/war3/mdx"

type modelSceneRow struct {
	id     ObjectID
	object *objectGPU
	source *modelSourceGPU
	culled bool
}

// 同一场景对象目录和视图的有序资格，只由renderer owner建立并发布。
// 行借实际对象与来源，不持每帧输入，也不进入帧正文或GPU flight。
type modelSceneWorkset struct {
	selection  *DoodadCullSelection
	collect    []modelSceneRow
	ribbons    []modelSceneRow
	visible    []*objectGPU
	hidden     []ObjectID
	hasPRE2    bool
	visibility []byte
}

func (r *Renderer) modelSceneWorkset() *modelSceneWorkset {
	scene := r.scene
	if work := scene.modelWorkset; work != nil && work.selection.viewRevision == r.view.Revision {
		return work
	}
	// 对外选择单独分配，外部持有旧选择时不会延长对象或GPU来源的寿命。
	work := &modelSceneWorkset{selection: &DoodadCullSelection{viewRevision: r.view.Revision}}
	for _, id := range scene.order {
		object := scene.objects[id]
		o := &object.object
		if o.ShadowOnly {
			continue
		}
		source := scene.modelSources[sourceID(*o)]
		row := modelSceneRow{id: id, object: object, source: source}
		if o.DoodadVisibility {
			if source != nil && source.asset.HasRootExtent {
				box := mdx.DoodadDeclaredCullBox(source.asset.RootExtent, [3]float32{o.World[12], o.World[14], o.World[13]}, o.Appearance.EffectiveScale)
				row.culled = !mdx.DoodadVisibleInView(box, r.doodadView)
			}
			if work.visibility == nil {
				work.visibility = make([]byte, 0, len(scene.order)*doodadVisibilityRecordBytes)
			}
			work.visibility = appendDoodadVisibility(work.visibility, id, !row.culled)
		}
		if row.culled {
			if work.selection.objects == nil {
				work.selection.objects = make(map[ObjectID]bool, len(scene.order))
				work.hidden = make([]ObjectID, 0, len(scene.order))
			}
			work.selection.objects[id] = true
			work.hidden = append(work.hidden, id)
		} else {
			work.visible = append(work.visible, object)
		}
		hasRibbon := source != nil && source.asset.Ribbon != nil
		if hasRibbon {
			work.ribbons = append(work.ribbons, row)
		}
		if source != nil && source.asset.PRE2 != nil {
			work.hasPRE2 = true
		}
		// 屏外RIBB仍完整收集。缺源行保留给原串行收集报错。
		if !row.culled || hasRibbon {
			work.collect = append(work.collect, row)
		}
	}
	scene.modelWorkset = work
	return work
}
