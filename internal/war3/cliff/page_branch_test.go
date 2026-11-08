package cliff

import (
	"encoding/hex"
	"testing"
	"unsafe"
)

func TestPageBranchesSparseIdentity(t *testing.T) {
	encode := func(v uint8) []byte { return []byte{v} }
	entries := [...]struct {
		id    uint32
		value uint8
	}{{0xffffffff, 6}, {0x01000000, 5}, {65536, 4}, {256, 3}, {255, 2}, {0, 1}}
	var root *pageNode[uint8]
	if got := pageGet(root, 0xffffffff); got != 0 {
		t.Fatalf("空根最高槽 = %d，期望 0", got)
	}
	for _, entry := range entries {
		root = pageSet(root, entry.id, entry.value, encode)
	}
	// 合同预先按256B叶及升序子编号和子键计算，写入顺序与摘要顺序相反。
	const wantKey = "e6944564f2661429b5b62e4e81b865f7801640dc06dfd7e91d4ba1c01e3599ae"
	key := pageKey(root)
	if got := hex.EncodeToString(key[:]); got != wantKey {
		t.Fatalf("稀疏页键 = %s，期望 %s", got, wantKey)
	}
	for _, entry := range entries {
		if got := pageGet(root, entry.id); got != entry.value {
			t.Fatalf("槽 %#x = %d，期望 %d", entry.id, got, entry.value)
		}
	}
	for _, id := range [...]uint32{1, 0x200, 0x20000, 0x02000000, 0xfffffffe} {
		if got := pageGet(root, id); got != 0 {
			t.Fatalf("缺槽 %#x = %d，期望 0", id, got)
		}
	}

	nodeBytes := uint64(unsafe.Sizeof(pageNode[uint8]{}))
	branchBytes := uint64(unsafe.Sizeof(pageBranch[uint8]{}))
	leafBytes := uint64(unsafe.Sizeof([256]uint8{}))
	if got, want := pageOwned(root), 13*nodeBytes+8*branchBytes+5*leafBytes; got != want {
		t.Fatalf("稀疏页持有量 = %d，期望 %d", got, want)
	}
	next, copied := pageApply(root, map[uint32]uint8{0: 7, 255: 8}, encode)
	if want := 4*nodeBytes + 3*branchBytes + leafBytes; copied != want {
		t.Fatalf("同页两次更新复制量 = %d，期望 %d", copied, want)
	}
	if pageKey(root) != key || pageGet(root, 0) != 1 || pageGet(root, 255) != 2 ||
		pageKey(next) == key || pageGet(next, 0) != 7 || pageGet(next, 255) != 8 || pageOwned(next) != pageOwned(root) {
		t.Fatal("同页更新破坏旧根、正文或持有量")
	}
	oldBranch := root.branches.children[0].branches.children[0].branches
	newBranch := next.branches.children[0].branches.children[0].branches
	if oldBranch == newBranch || oldBranch.children[0].page == newBranch.children[0].page ||
		oldBranch.children[1] != newBranch.children[1] || root.branches.children[255] != next.branches.children[255] {
		t.Fatal("触达路径未复制或未触达子树失去共享")
	}
	for _, slot := range [...]uint32{64, 128, 192} {
		id := slot << 24
		prev := next
		next = pageSet(prev, id, uint8(slot), encode)
		if pageGet(next, id) != uint8(slot) || pageGet(prev, id) != 0 || pageKey(next) == pageKey(prev) {
			t.Fatalf("高字节槽 %d 的存在位、读值或旧根错误", slot)
		}
	}
}
