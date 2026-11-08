package cliff

import (
	"crypto/sha256"
	"math/bits"
	"unsafe"
)

// 只有内部节点持有目录；存在位按子槽编号枚举实际子节点。
type pageBranch[T any] struct {
	children [256]*pageNode[T]
	present  [4]uint64
}

func pageBranchNodeBytes[T any]() uint64 {
	return uint64(unsafe.Sizeof(pageNode[T]{}) + unsafe.Sizeof(pageBranch[T]{}))
}

func clonePageBranch[T any](old *pageNode[T]) *pageNode[T] {
	n := &pageNode[T]{branches: new(pageBranch[T]), owned: pageBranchNodeBytes[T]()}
	if old != nil {
		*n.branches = *old.branches
		n.key, n.owned = old.key, old.owned
	}
	return n
}

func (n *pageNode[T]) setChild(slot byte, child *pageNode[T], prevOwned uint64) {
	n.branches.children[slot] = child
	n.branches.present[slot>>6] |= uint64(1) << (slot & 63)
	n.owned += child.owned - prevOwned
}

func (b *pageBranch[T]) visit(fn func(byte, *pageNode[T])) {
	for word, mask := range b.present {
		for mask != 0 {
			slot := byte(word*64 + bits.TrailingZeros64(mask))
			fn(slot, b.children[slot])
			mask &= mask - 1
		}
	}
}

func (n *pageNode[T]) hashBranch() {
	h := sha256.New()
	n.branches.visit(func(slot byte, child *pageNode[T]) {
		h.Write([]byte{slot})
		h.Write(child.key[:])
	})
	h.Sum(n.key[:0])
}
