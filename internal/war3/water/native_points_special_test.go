package water

import (
	"errors"
	"testing"
)

func TestR15NativeSpecialCoverageAndWorkRecordHistory(t *testing.T) {
	v := r14Native(t, 9, 9)
	old := v.Info().Key
	limits := NativePointLimits{MaxWorkSteps: 1 << 24}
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
	cleared, e := v.WithSpecialCoverage(nil, limits)
	if e != nil {
		t.Fatal("无字节额度时真实clear应成功", e)
	}
	if info := cleared.SpecialCoverageInfo(); info.KnownFlagSlots != 81 || info.KnownCoveredSlots != 0 {
		t.Fatal("clear未建立全部coverage已知0", info)
	}

	// 历史须携带完整工作记录，撤销重做保留coverage和非作者+B字节。
	history, e := p.Next.Changes(next, limits)
	write := NativePointWrite{SourceSlot: 30, TargetSlot: 30, Before: before, After: after}
	if e != nil || len(history) != 1 || history[0] != write {
		t.Fatal("工作记录历史丢失", history, e)
	}
	undoWrite := NativePointWrite{SourceSlot: 30, TargetSlot: 30, Before: after, After: before}
	undo, e := p.Next.Apply([]NativePointWrite{undoWrite}, limits)
	if e != nil {
		t.Fatal("工作记录撤销失败", e)
	}
	redo, e := undo.Next.Apply(history, limits)
	if e != nil {
		t.Fatal("工作记录重做失败", e)
	}
	coverageHistory, e := again.Changes(p.Next, limits)
	if e != nil || len(coverageHistory) != 4 {
		t.Fatal("coverage清除历史丢失", coverageHistory, e)
	}
	for i, slot := range []uint32{29, 30, 38, 39} {
		previous, e := p.Next.Record(slot)
		if e != nil {
			t.Fatal(e)
		}
		clearedRecord := previous
		clearedRecord.Words[3] &^= 8
		want := NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: previous, After: clearedRecord}
		if coverageHistory[i] != want {
			t.Fatal("coverage清除历史改动其他记录字段", coverageHistory[i], want)
		}
	}

	// 保留真实范围和工作量失败，并检查部分记录已写入候选后的失败不污染旧根。
	if rejected, e := p.Next.WithSpecialCoverage([]NativeSpecialRange{{0, 0, 1, 1}, {0, 0, 8, 0}}, limits); !errors.Is(e, ErrInvalidInput) || rejected != nil {
		t.Fatal("无效coverage范围未原子拒绝", e)
	}
	if rejected, e := p.Next.WithSpecialCoverage([]NativeSpecialRange{{0, 0, 1, 1}}, NativePointLimits{MaxWorkSteps: 84}); !errors.Is(e, ErrUnsupported) || rejected != nil {
		t.Fatal("真实clear/set工作超限未原子拒绝", e)
	}
	if rejected, e := p.Next.Apply([]NativePointWrite{undoWrite, undoWrite}, limits); !errors.Is(e, ErrInvalidInput) || rejected.Next != nil || len(rejected.Writes) != 0 {
		t.Fatal("中途Before不符未原子拒绝", e)
	}
	original := before
	original.Words[3] &^= 8
	clearedAfter := after
	clearedAfter.Words[3] &^= 8
	for _, check := range []struct {
		name string
		view *NativePointView
		want NativePointRecord
	}{
		{"原Native", v, original},
		{"覆盖后旧Native", next, before},
		{"工作记录后旧Native", p.Next, after},
		{"清除覆盖", again, clearedAfter},
		{"原Native清除覆盖", cleared, original},
		{"撤销", undo.Next, before},
		{"重做", redo.Next, after},
	} {
		got, e := check.view.Record(30)
		if e != nil || got != check.want || check.view.AuthorKey() != v.AuthorKey() {
			t.Fatal(check.name, "完整记录或作者身份被污染", got, e)
		}
	}
	if v.Info().Key != old {
		t.Fatal("旧Native身份被污染")
	}
	large := r14Native(t, 513, 513)
	if large.SpecialCoverageInfo().KnownFlagSlots != 1<<18 {
		t.Fatal("未知高槽coverage被当冷known0")
	}
	known, e := large.WithSpecialCoverage(nil, NativePointLimits{MaxWorkSteps: 1 << 24})
	if e != nil || known.SpecialCoverageInfo().KnownFlagSlots != 513*513 {
		t.Fatal("真实clear未提升coverage已知域", e)
	}
	if _, e = known.AuthorPoint(262144); e == nil {
		t.Fatal("只知coverage却伪造完整7B")
	}
}
