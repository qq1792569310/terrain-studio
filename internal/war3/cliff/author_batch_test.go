package cliff

import "testing"

func TestR25CompositeFiveLeafIdentityAndBounds(t *testing.T) {
	for _, limit := range []int{3, 5} {
		s, snap, cat := r11ScheduledFixture(t)
		next := s.stamp
		next.Revision++
		var b *AuthorBatch
		var e error
		if limit == 3 {
			b, e = BeginAuthorBatch(s, next)
		} else {
			b, e = BeginCompositeAuthorBatch(s, next)
		}
		if e != nil {
			t.Fatal(e)
		}
		for n := 0; n < limit; n++ {
			in := TopologyInput{UpdateInput: UpdateInput{Before: snap, Next: next, Limits: rlimits()}, Catalog: cat, Layers: b.Current().layerState, Work: TopologyWork{TraceKey: Key{25, 1}, PrimaryDisplayChunks: []ChunkID{0}}}
			in.Before.Stamp = b.Current().stamp
			p, _, e := b.Prepare(in, uint64(n+1))
			if e != nil || p.After().stamp != next {
				t.Fatal("共同Next或真实顺序错误", n, e)
			}
			snap.Stamp = next
		}
		in := TopologyInput{UpdateInput: UpdateInput{Before: snap, Next: next, Limits: rlimits()}, Catalog: cat, Layers: b.Current().layerState}
		if _, _, e = b.Prepare(in, uint64(limit+1)); e == nil {
			t.Fatal("越过具名叶数上限", limit)
		}
	}
	s, _, _ := r11ScheduledFixture(t)
	wrong := s.stamp
	wrong.DocumentID = "另Doc"
	if _, e := BeginCompositeAuthorBatch(s, wrong); e == nil {
		t.Fatal("错误Doc可构造许可")
	}
}
