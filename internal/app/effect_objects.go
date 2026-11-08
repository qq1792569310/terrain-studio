package app

import (
	"sort"

	"terrainstudiokaijuv3/internal/render"
)

// 身份与附件根布局只在冷构造或作者目录变化时重建，不持有模型状态。
type effectObjectIndex struct {
	objects         map[render.ObjectID]int
	ids             []render.ObjectID
	models          map[uint64]struct{}
	attachmentRoots []int
}

// 每次同步候选独占值列，冻结索引可共享。长期读者只持另行冻结的结果。
type effectObjectTable struct {
	index  *effectObjectIndex
	values []effectModel
}

func freezeEffectObjects(values map[render.ObjectID]effectModel, index *effectObjectIndex, assets map[playbackAsset]render.ModelAsset) effectObjectTable {
	if index == nil {
		index = &effectObjectIndex{objects: make(map[render.ObjectID]int, len(values)), ids: make([]render.ObjectID, 0, len(values)), models: make(map[uint64]struct{}, len(values))}
		for id, model := range values {
			index.ids = append(index.ids, id)
			index.models[model.key.ModelInstanceID] = struct{}{}
		}
		sort.Slice(index.ids, func(i, j int) bool {
			if index.ids[i].Slot != index.ids[j].Slot {
				return index.ids[i].Slot < index.ids[j].Slot
			}
			return index.ids[i].Generation < index.ids[j].Generation
		})
		for at, id := range index.ids {
			index.objects[id] = at
			asset := assets[values[id].asset]
			if asset.Attachments != nil && len(asset.AttachmentModels) != 0 {
				index.attachmentRoots = append(index.attachmentRoots, at)
			}
		}
	}
	table := effectObjectTable{index: index, values: make([]effectModel, len(values))}
	for at, id := range index.ids {
		table.values[at] = values[id]
	}
	return table
}

func (t effectObjectTable) clone() effectObjectTable {
	return effectObjectTable{index: t.index, values: append([]effectModel(nil), t.values...)}
}

// 帧候选借出备用列，完整覆盖后才开始修改。调用者在本次宿主事件结束时归还退出使用的列。
func (d *effectDocument) borrowFrameObjects() effectObjectTable {
	live := d.objects
	values := d.objectSpare
	d.objectSpare = nil
	count := len(live.values)
	if cap(values) < count {
		values = make([]effectModel, count)
	} else {
		if count < len(values) {
			clear(values[count:])
		}
		values = values[:count]
	}
	copy(values, live.values)
	return effectObjectTable{index: live.index, values: values}
}

// 作者事务沿原事件顺序修改临时目录，全部成功后才封成新的连续值列。
func (t effectObjectTable) authorValues() map[render.ObjectID]effectModel {
	values := make(map[render.ObjectID]effectModel, len(t.values))
	for at, value := range t.values {
		values[t.index.ids[at]] = value
	}
	return values
}

func (t effectObjectTable) lookup(id render.ObjectID) (effectModel, bool) {
	if t.index != nil {
		if at, ok := t.index.objects[id]; ok {
			return t.values[at], true
		}
	}
	return effectModel{}, false
}

func (t effectObjectTable) get(id render.ObjectID) effectModel {
	value, _ := t.lookup(id)
	return value
}

// 普通实例随身份布局冻结；绑定退休只查询成员，不借用模型状态或绘制集合。
func (t effectObjectTable) hasModel(id uint64) bool {
	if t.index == nil {
		return false
	}
	_, ok := t.index.models[id]
	return ok
}
