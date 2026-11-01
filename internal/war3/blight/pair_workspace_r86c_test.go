package blight

import (
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// R86c：编辑侧按PairWorkspaceBytes预扣荒芜前后对的去重工作区。它等于同布局一对四根全不共享时的
// OwnedUnionWorkspace，覆盖共享meta根的常见COW对；并随布局缩放，193×193超过原固定2MiB，17×17远小于它。
func TestR86cPairWorkspaceBytesFollowsLayout(t *testing.T) {
	for _, tc := range []struct {
		size, chunks uint32
		want         uint64
	}{{193, 48, 3040768}, {17, 4, 38400}} {
		layout := cliff.GridInfo{Width: tc.size, Height: tc.size, CellWidth: tc.size - 1, CellHeight: tc.size - 1, ChunkWidth: tc.chunks, ChunkHeight: tc.chunks}
		state := func() *State {
			return &State{layout: layout, meta: table[pointMeta]{root: &tableNode[pointMeta]{}}, chunks: table[*chunkData]{root: &tableNode[*chunkData]{}}}
		}
		before, after := state(), state()
		got := before.PairWorkspaceBytes()
		if got != tc.want || got != OwnedUnionWorkspace([]*State{before, after}) {
			t.Fatal("前后对工作区上界不是本布局四根全不共享之和", tc.size, got, tc.want)
		}
		shared := &State{layout: layout, meta: before.meta, chunks: after.chunks}
		if w := OwnedUnionWorkspace([]*State{before, shared}); w >= got {
			t.Fatal("共享meta根的COW对应小于上界", tc.size, w, got)
		}
	}
}
