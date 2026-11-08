package mdx

// 每个系统只使用自己的空闲尾段，已分配槽留给仍持有正文的分支。
func takePRE2WriteSlot[T any](free *[]T, count int) *T {
	if len(*free) == 0 {
		*free = make([]T, min(128, count))
	}
	slot := &(*free)[0]
	if len(*free) == 1 {
		*free = nil
	} else {
		*free = (*free)[1:]
	}
	return slot
}

func (s *PRE2System) writableModel(key PRE2ModelKey, m *pre2Model) *pre2Model {
	if !m.headShared {
		return m
	}
	head := takePRE2WriteSlot(&s.freeModelHeads, len(s.models))
	*head = *m
	head.headShared = false
	s.models[s.modelIndex.slots[key]] = head
	return head
}

func (s *PRE2System) writableEmitter(id uint64) *pre2Emitter {
	slot, exists := s.emitterIndex.slots[id]
	if !exists {
		return nil
	}
	e := s.emitters[slot]
	if !e.headShared {
		return e
	}
	head := takePRE2WriteSlot(&s.freeEmitterHeads, len(s.emitters))
	*head = *e
	head.headShared = false
	s.emitters[slot] = head
	return head
}
