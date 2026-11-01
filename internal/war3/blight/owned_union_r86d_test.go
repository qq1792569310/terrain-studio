package blight

import (
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// R86d：多根并集的去重工作区按布局与不同根数报价，OwnedUnionBytes不再按固定2MiB拒绝。
// 193×193（2304块）共享meta、两个不同块根即超2MiB；257×257（4096块）单状态单根就超2MiB。
func TestR86dOwnedUnionWorkspaceFollowsLayoutAndRoots(t *testing.T) {
	layout := cliff.GridInfo{Width: 193, Height: 193, CellWidth: 192, CellHeight: 192, ChunkWidth: 48, ChunkHeight: 48}
	metaPage := new([256]pointMeta)
	meta := table[pointMeta]{root: &tableNode[pointMeta]{page: metaPage}}
	emptyPage := new([256]*chunkData)
	before := &State{layout: layout, meta: meta, chunks: table[*chunkData]{root: &tableNode[*chunkData]{page: emptyPage}}}
	after := func() (*State, *chunkData) {
		c := &chunkData{geometry: ChunkGeometry{Records: make([]CellRecord, 3), Indices: make([]uint16, 6)}}
		page := new([256]*chunkData)
		page[0] = c
		return &State{layout: layout, meta: meta, chunks: table[*chunkData]{root: &tableNode[*chunkData]{page: page}}}, c
	}
	a1, c1 := after()
	a2, c2 := after()
	// 四个状态头（a1重复也计头）、共享meta目录一份、三个不同块根各一份：4×256+(146×4+64)×64+3×(2304×10+64)×64。
	states := []*State{before, a1, a2, a1}
	if quote := OwnedUnionWorkspace(states); quote != 4*256+41472+3*1478656 {
		t.Fatal("多根报价不按本布局与不同根数计", quote)
	}
	if two := OwnedUnionWorkspace([]*State{before, a1}); two != 2*256+41472+2*1478656 || two <= 2<<20 {
		t.Fatal("两个不同块根的报价不符或未越过原固定2MiB", two)
	}
	got, e := OwnedUnionBytes(states)
	stateBytes := uint64(unsafe.Sizeof(State{}))
	metaBytes := uint64(unsafe.Sizeof(tableNode[pointMeta]{})) + uint64(unsafe.Sizeof(*metaPage))
	chunkRoot := uint64(unsafe.Sizeof(tableNode[*chunkData]{})) + uint64(unsafe.Sizeof(*emptyPage))
	body := func(c *chunkData) uint64 {
		return uint64(unsafe.Sizeof(*c)) + uint64(cap(c.geometry.Records))*uint64(unsafe.Sizeof(CellRecord{})) + uint64(cap(c.geometry.Indices))*2
	}
	// 共享meta与重复的a1只计一次；三个块根各计目录头与页，两份块正文各计一次。
	if want := 3*stateBytes + metaBytes + 3*chunkRoot + body(c1) + body(c2); e != nil || got != want {
		t.Fatal("多根并集被拒绝或共享正文未只计一次", e, got, want)
	}

	big := cliff.GridInfo{Width: 257, Height: 257, CellWidth: 256, CellHeight: 256, ChunkWidth: 64, ChunkHeight: 64}
	single := &State{layout: big, meta: table[pointMeta]{root: &tableNode[pointMeta]{page: new([256]pointMeta)}}, chunks: table[*chunkData]{root: &tableNode[*chunkData]{page: new([256]*chunkData)}}}
	if w := OwnedUnionWorkspace([]*State{single}); w != 2696192 || w <= 2<<20 {
		t.Fatal("257×257单根报价不符或未越过原固定2MiB", w)
	}
	if n, e := OwnedUnionBytes([]*State{single}); e != nil || n != stateBytes+metaBytes+chunkRoot {
		t.Fatal("257×257单根被固定门拒绝", e, n)
	}

	var many [17]*State
	for i := range many {
		many[i] = before
	}
	_, e = OwnedUnionBytes(many[:])
	r7Error(t, e, CapacityExceeded)
}
