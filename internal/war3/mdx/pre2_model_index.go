package mdx

// 完整身份与反向键列一起冻结；共享位覆盖BeginStep的临时系统浅拷贝。
type pre2ModelIndex struct {
	slots  map[PRE2ModelKey]int
	keys   []PRE2ModelKey
	shared bool
}

func (s *PRE2System) getModel(key PRE2ModelKey) *pre2Model {
	slot, exists := s.modelIndex.slots[key]
	if !exists {
		return nil
	}
	return s.models[slot]
}

func (s *PRE2System) detachModelIndex() {
	if !s.modelIndex.shared {
		return
	}
	index := &pre2ModelIndex{slots: make(map[PRE2ModelKey]int, len(s.models)), keys: append([]PRE2ModelKey(nil), s.modelIndex.keys...)}
	for key, slot := range s.modelIndex.slots {
		index.slots[key] = slot
	}
	s.modelIndex = index
}

func (s *PRE2System) insertModel(key PRE2ModelKey, model *pre2Model) {
	s.detachModelIndex()
	s.modelIndex.slots[key] = len(s.models)
	s.modelIndex.keys = append(s.modelIndex.keys, key)
	s.models = append(s.models, model)
}

func (s *PRE2System) removeModel(slot int) {
	s.detachModelIndex()
	key := s.modelIndex.keys[slot]
	last := len(s.models) - 1
	if slot != last {
		// 仅移动指针，保留本次调用已经借用的模型正文地址。
		s.models[slot] = s.models[last]
		movedKey := s.modelIndex.keys[last]
		s.modelIndex.keys[slot] = movedKey
		s.modelIndex.slots[movedKey] = slot
	}
	s.models[last] = nil
	s.models = s.models[:last]
	s.modelIndex.keys[last] = PRE2ModelKey{}
	s.modelIndex.keys = s.modelIndex.keys[:last]
	delete(s.modelIndex.slots, key)
}
