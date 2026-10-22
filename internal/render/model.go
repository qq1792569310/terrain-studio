package render

import (
	"fmt"

	"kaijuengine.com/rendering"
)

type modelGPU struct {
	geometry rendering.SceneResourceRef
	parts    []ModelPart
	box      bounds
}
type objectGPU struct {
	object Object
	box    bounds
	shade  [3]float32
}

func validateModel(m ModelAsset, textures map[AssetKey]rendering.SceneResourceRef) (bounds, error) {
	var b bounds
	if m.Key == (AssetKey{}) || len(m.Vertices) == 0 || len(m.Indices) == 0 || len(m.Parts) == 0 {
		return b, fmt.Errorf("%w：模型没有有效主网格", ErrInvalidInput)
	}
	for _, v := range m.Vertices {
		for _, n := range []float32{v.Position[0], v.Position[1], v.Position[2], v.Normal[0], v.Normal[1], v.Normal[2], v.UV0[0], v.UV0[1], v.Color[0], v.Color[1], v.Color[2], v.Color[3]} {
			if !finite(n) {
				return b, fmt.Errorf("%w：模型顶点非有限", ErrInvalidInput)
			}
		}
		b.add([3]float32(v.Position))
	}
	for _, p := range m.Parts {
		if p.IndexCount == 0 || p.IndexCount%3 != 0 || uint64(p.FirstIndex)+uint64(p.IndexCount) > uint64(len(m.Indices)) || p.Blend > BlendAdditive || !finite(p.Alpha) || p.Alpha < 0 || p.Alpha > 1 || !finite(p.AlphaCutoff) || p.AlphaCutoff < 0 || p.AlphaCutoff > 1 {
			return b, fmt.Errorf("%w：模型part范围或材质", ErrInvalidInput)
		}
		if _, ok := textures[p.Texture]; !ok {
			return b, fmt.Errorf("%w：模型纹理未登记", ErrInvalidInput)
		}
		for _, i := range m.Indices[p.FirstIndex : p.FirstIndex+p.IndexCount] {
			n := int64(i) + int64(p.VertexOffset)
			if n < 0 || n >= int64(len(m.Vertices)) {
				return b, fmt.Errorf("%w：模型part顶点索引", ErrInvalidInput)
			}
		}
	}
	for _, index := range m.Indices {
		if uint64(index) >= uint64(len(m.Vertices)) {
			return b, fmt.Errorf("%w：几何源索引越界", ErrInvalidInput)
		}
	}
	return b, nil
}

func validateObject(o Object, models map[AssetKey]*modelGPU) (*objectGPU, error) {
	if o.ID.Generation == 0 {
		return nil, fmt.Errorf("%w：对象代为零", ErrInvalidInput)
	}
	m, ok := models[o.Asset]
	if !ok {
		return nil, fmt.Errorf("%w：对象引用未驻留模型", ErrUnsupported)
	}
	for _, v := range o.World {
		if !finite(v) {
			return nil, fmt.Errorf("%w：对象矩阵非有限", ErrInvalidInput)
		}
	}
	if o.World[3] != 0 || o.World[7] != 0 || o.World[11] != 0 || o.World[15] != 1 {
		return nil, fmt.Errorf("%w：对象矩阵必须仿射", ErrInvalidInput)
	}
	for _, v := range o.Tint {
		if !finite(v) || v < 0 || v > 1 {
			return nil, fmt.Errorf("%w：对象颜色", ErrInvalidInput)
		}
	}
	b := m.box.world(o.World)
	for i := 0; i < 3; i++ {
		if !finite(b.min[i]) || !finite(b.max[i]) {
			return nil, fmt.Errorf("%w：对象包围越界", ErrInvalidInput)
		}
	}
	return &objectGPU{object: o, box: b}, nil
}

func planObjects(delta ChangeSet, current map[ObjectID]*objectGPU, slots map[uint32]ObjectID, models map[AssetKey]*modelGPU) (map[ObjectID]*objectGPU, error) {
	changes := make(map[ObjectID]*objectGPU, len(delta.Upsert)+len(delta.Remove))
	for _, id := range delta.Remove {
		if _, ok := changes[id]; ok {
			return nil, fmt.Errorf("%w：重复移除ID", ErrInvalidInput)
		}
		if _, ok := current[id]; !ok {
			return nil, fmt.Errorf("%w：移除对象不存在或代已改变", ErrConflict)
		}
		changes[id] = nil
	}
	newSlots := make(map[uint32]bool, len(delta.Upsert))
	for _, o := range delta.Upsert {
		if _, ok := changes[o.ID]; ok || newSlots[o.ID.Slot] {
			return nil, fmt.Errorf("%w：重复或交叉对象ID", ErrInvalidInput)
		}
		newSlots[o.ID.Slot] = true
		if id, ok := slots[o.ID.Slot]; ok && id != o.ID {
			if v, removed := changes[id]; !removed || v != nil {
				return nil, fmt.Errorf("%w：对象slot仍被另一代占用", ErrConflict)
			}
		}
		v, err := validateObject(o, models)
		if err != nil {
			return nil, err
		}
		changes[o.ID] = v
	}
	for _, u := range delta.Updated {
		if u.Before.ID != u.After.ID || u.Before.Asset != u.After.Asset {
			return nil, fmt.Errorf("%w：Updated不能改变稳定身份或模型", ErrUnsupported)
		}
		if _, ok := changes[u.Before.ID]; ok || newSlots[u.Before.ID.Slot] {
			return nil, fmt.Errorf("%w：Updated与增删冲突或重复", ErrInvalidInput)
		}
		old, ok := current[u.Before.ID]
		if !ok || old.object != u.Before {
			return nil, fmt.Errorf("%w：Updated旧正文或代不匹配", ErrConflict)
		}
		v, err := validateObject(u.After, models)
		if err != nil {
			return nil, err
		}
		changes[u.After.ID] = v
		newSlots[u.After.ID.Slot] = true
	}
	return changes, nil
}
