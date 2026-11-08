package render

// 从槽号最高字节逐级定位，叶内以最低字节索引完整代次。
type doodadCullPage32 [256]*doodadCullPage24
type doodadCullPage24 [256]*doodadCullPage16
type doodadCullPage16 [256]*doodadCullLeaf
type doodadCullLeaf [256]uint32

// DoodadCullSelection只读拥有一次scene/View的剔除结果，不持有场景或GPU资源。
type DoodadCullSelection struct {
	pages        *doodadCullPage32
	count        int
	viewRevision uint64
}

func (s *DoodadCullSelection) Contains(id ObjectID) bool {
	if s == nil || s.pages == nil {
		return false
	}
	upper := s.pages[id.Slot>>24]
	if upper == nil {
		return false
	}
	middle := upper[uint8(id.Slot>>16)]
	if middle == nil {
		return false
	}
	leaf := middle[uint8(id.Slot>>8)]
	if leaf == nil {
		return false
	}
	generation := leaf[uint8(id.Slot)]
	return generation != 0 && generation == id.Generation
}

func (s *DoodadCullSelection) Count() int {
	if s == nil {
		return 0
	}
	return s.count
}

// 仅在建立工作集时写入已接纳的唯一有效槽号和代次。
func (s *DoodadCullSelection) add(id ObjectID) {
	if s.pages == nil {
		s.pages = new(doodadCullPage32)
	}
	upper := &s.pages[id.Slot>>24]
	if *upper == nil {
		*upper = new(doodadCullPage24)
	}
	middle := &(*upper)[uint8(id.Slot>>16)]
	if *middle == nil {
		*middle = new(doodadCullPage16)
	}
	leaf := &(*middle)[uint8(id.Slot>>8)]
	if *leaf == nil {
		*leaf = new(doodadCullLeaf)
	}
	(*leaf)[uint8(id.Slot)] = id.Generation
	s.count++
}
