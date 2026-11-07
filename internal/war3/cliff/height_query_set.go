package cliff

import "math/bits"

// 位集合只用于一次高度依赖查询，所有内部索引均来自已定尺寸的布局。
type heightQuerySet[T ~uint32] []uint64

func newHeightQuerySet[T ~uint32](count uint32) heightQuerySet[T] {
	return make(heightQuerySet[T], (uint64(count)+63)/64)
}

func (s heightQuerySet[T]) add(id T) bool {
	index := id / 64
	mask := uint64(1) << (id % 64)
	old := s[index]
	s[index] = old | mask
	return old&mask == 0
}

func (s heightQuerySet[T]) remove(id T) {
	s[id/64] &^= uint64(1) << (id % 64)
}

func (s heightQuerySet[T]) addRange(first, last T) {
	firstWord, lastWord := first/64, last/64
	firstMask := ^uint64(0) << (first % 64)
	lastMask := ^uint64(0) >> (63 - last%64)
	if firstWord == lastWord {
		s[firstWord] |= firstMask & lastMask
		return
	}
	s[firstWord] |= firstMask
	for i := firstWord + 1; i < lastWord; i++ {
		s[i] = ^uint64(0)
	}
	s[lastWord] |= lastMask
}

func (s heightQuerySet[T]) forEach(visit func(T)) {
	for i, word := range s {
		base := T(i) * 64
		for word != 0 {
			visit(base + T(bits.TrailingZeros64(word)))
			word &= word - 1
		}
	}
}

func (s heightQuerySet[T]) ids() []T {
	count := 0
	for _, word := range s {
		count += bits.OnesCount64(word)
	}
	if count == 0 {
		return nil
	}
	out := make([]T, 0, count)
	s.forEach(func(id T) { out = append(out, id) })
	return out
}
