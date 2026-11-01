package blight

import (
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// R86b：193×193布局（2304块）前后一对共享meta、块表COW出新根时，去重工作区约2.9MB，
// 超过固定2MiB；NewOwnedBytes仍须给出真实新增字节，不能返回哨兵。
func TestR86bNewOwnedBytesLargeLayoutPair(t *testing.T) {
	layout := cliff.GridInfo{Width: 193, Height: 193, CellWidth: 192, CellHeight: 192, ChunkWidth: 48, ChunkHeight: 48}
	meta := &tableNode[pointMeta]{page: new([256]pointMeta)}
	before := &State{layout: layout, meta: table[pointMeta]{root: meta}, chunks: table[*chunkData]{root: &tableNode[*chunkData]{page: new([256]*chunkData)}}}
	c := &chunkData{geometry: ChunkGeometry{Records: make([]CellRecord, 3), Indices: make([]uint16, 6)}}
	page := new([256]*chunkData)
	page[0] = c
	after := &State{layout: layout, meta: before.meta, chunks: table[*chunkData]{root: &tableNode[*chunkData]{page: page}}}
	if w := ownershipWorkspace([]*State{before, after}); w <= OwnedUnionWorkspaceBytes {
		t.Fatal("夹具未越过原固定工作区", w)
	}
	got := NewOwnedBytes(before, after)
	want := uint64(unsafe.Sizeof(*after)) + uint64(unsafe.Sizeof(tableNode[*chunkData]{})) + uint64(unsafe.Sizeof(*page)) + uint64(unsafe.Sizeof(*c)) + 3*uint64(unsafe.Sizeof(CellRecord{})) + 6*2
	if got != want {
		t.Fatal("大布局前后对的新增字节不同", got, want)
	}
	if NewOwnedBytes(before, before) != 0 {
		t.Fatal("同根前后对不应计新增")
	}
}
