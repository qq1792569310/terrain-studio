package water

import (
	"testing"
)

func TestR15NativeSpecialCoverageAndWorkRecordHistory(t *testing.T) {
	v := r14Native(t, 9, 9)
	old := v.Info().Key
	limits := NativePointLimits{512 << 20, 1 << 24}
	next, e := v.WithSpecialCoverage([]NativeSpecialRange{{2, 3, 3, 4}}, limits)
	if e != nil {
		t.Fatal(e)
	}
	for i := uint32(0); i < 81; i++ {
		r, _ := next.Record(i)
		want := i%9 >= 2 && i%9 <= 3 && i/9 >= 3 && i/9 <= 4
		if (r.Words[3]&8 != 0) != want || r.KnownMask[3]&8 == 0 {
			t.Fatal(i, r)
		}
	}
	before, _ := next.Record(30)
	after := before
	after.Words[2] |= 1 << 24
	p, e := next.Apply([]NativePointWrite{{SourceSlot: 30, TargetSlot: 30, Before: before, After: after}}, limits)
	if e != nil {
		t.Fatal(e)
	}
	r, _ := p.Next.Record(30)
	if r.Words[2]>>24 != 1 || r.Words[3]&8 == 0 || v.Info().Key != old {
		t.Fatal("直接+B或coverage COW丢失")
	}
	again, e := p.Next.WithSpecialCoverage(nil, limits)
	if e != nil {
		t.Fatal(e)
	}
	r, _ = again.Record(30)
	if r.Words[3]&8 != 0 || r.Words[2]>>24 != 1 || again.AuthorKey() != next.AuthorKey() {
		t.Fatal("clear越权改作者或+B")
	}
	if _, e = v.WithSpecialCoverage(nil, NativePointLimits{v.Info().OwnedBytes, 1 << 24}); e == nil {
		t.Fatal("覆盖旧新瞬时峰值漏扣")
	}
	large := r14Native(t, 513, 513)
	if large.SpecialCoverageInfo().KnownFlagSlots != 1<<18 {
		t.Fatal("未知高槽coverage被当冷known0")
	}
	known, e := large.WithSpecialCoverage(nil, NativePointLimits{512 << 20, 1 << 24})
	if e != nil || known.SpecialCoverageInfo().KnownFlagSlots != 513*513 {
		t.Fatal("真实clear未提升coverage已知域", e)
	}
	if _, e = known.AuthorPoint(262144); e == nil {
		t.Fatal("只知coverage却伪造完整7B")
	}
}
