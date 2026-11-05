package cliff

import (
	"math/rand"
	"testing"
)

// 批量写回与逐个pageSet的键、owned和读值逐项相同，含跨页、跨分支、重复id与在旧树上增量写。
func TestPageSetManyMatchesSequential(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	var base *pageNode[[]ChunkID]
	for i := 0; i < 300; i++ {
		base = pageSet(base, uint32(rng.Intn(1<<20)), []ChunkID{ChunkID(i)}, chunkIDsBytes)
	}
	for round := 0; round < 20; round++ {
		seq, batch := base, map[uint32][]ChunkID{}
		for i := 0; i < 400; i++ {
			id := uint32(rng.Intn(1 << 20))
			if i%3 == 0 {
				id = uint32(rng.Intn(600))
			}
			v := []ChunkID{ChunkID(rng.Intn(9)), ChunkID(round)}
			seq = pageSet(seq, id, v, chunkIDsBytes)
			batch[id] = v
		}
		got := pageSetMany(base, batch, 24, chunkIDsBytes)
		if got.key != seq.key || got.owned != seq.owned {
			t.Fatalf("第%d轮键或owned不同", round)
		}
		for id, v := range batch {
			if w := pageGet(got, id); len(w) != len(v) || w[0] != v[0] {
				t.Fatalf("id %d读值不同", id)
			}
		}
		base = got
	}
}
