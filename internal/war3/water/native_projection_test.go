package water

import (
	"errors"
	"testing"
)

func TestNativeProjectionFieldReads(t *testing.T) {
	const slot uint32 = 4
	limits := NativePointLimits{MaxWorkSteps: 32}
	disk := [9][7]byte{slot: {0xd7, 0xe9, 0x9b, 0xfe, 0xf5, 0xa6, 0x5d}}
	fullMask := [7]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	fullWant := [7]byte{0xd7, 0x29, 0x9b, 0x7e, 0xf5, 0xa6, 0x5d}
	fullNeed := [7]uint32{0x3fff, 0xfffc0000, 0x00ffff0f, 0xd6}
	partialMask := [7]byte{0x53, 0xed, 0xa5, 0xd3, 0x5b, 0x65, 0xb3}
	partialWant := [7]byte{0x53, 0x29, 0x81, 0x52, 0x51, 0x24, 0x11}

	cold, err := CompileNativePoints(NativePointColdInput{
		SourceSHA: [32]byte{1}, Width: 3, Height: 3, GroundCount: 6,
		CenterX: -32768, CenterY: -32768, DiskPoints: disk[:], Limits: limits,
	})
	if err != nil {
		t.Fatal(err)
	}
	before, err := cold.Record(slot)
	if err != nil {
		t.Fatal(err)
	}
	// 按原生作者字位构造缺失字段，并给三项法线保留各自的已知掩码。
	incomplete := before
	incomplete.KnownMask = [7]uint32{0xffffff7f, 0xfff7ffff, 0xffffff0b, 0xfff3, 0x01234567, 0x89abcdef, 0}
	sparse, err := cold.Apply([]NativePointWrite{{SourceSlot: slot, TargetSlot: slot, Before: before, After: incomplete}}, limits)
	if err != nil {
		t.Fatal(err)
	}
	covered, err := sparse.Next.WithSpecialCoverage([]NativeSpecialRange{{X0: 1, Y0: 1, X1: 1, Y1: 1}}, limits)
	if err != nil {
		t.Fatal(err)
	}
	coveredRecord := incomplete
	coveredRecord.Words[3] |= 0x08
	coveredRecord.KnownMask[3] = 0xfffb

	// 同代邻槽写入只覆盖邻槽，目标槽仍应从实际覆盖取得已知位。
	neighbor, err := covered.Record(slot - 1)
	if err != nil {
		t.Fatal(err)
	}
	neighborAfter := neighbor
	neighborAfter.Words[3] |= 0x08
	neighborOverride, err := covered.Apply([]NativePointWrite{{SourceSlot: slot - 1, TargetSlot: slot - 1, Before: neighbor, After: neighborAfter}}, limits)
	if err != nil {
		t.Fatal(err)
	}
	override, err := neighborOverride.Next.Apply([]NativePointWrite{{SourceSlot: slot, TargetSlot: slot, Before: coveredRecord, After: incomplete}}, limits)
	if err != nil {
		t.Fatal(err)
	}
	nextGeneration, err := override.Next.WithSpecialCoverage(nil, limits)
	if err != nil {
		t.Fatal(err)
	}
	clearedRecord := incomplete
	clearedRecord.KnownMask[3] = 0xfffb

	for _, state := range []struct {
		name      string
		view      *NativePointView
		record    NativePointRecord
		fullKnown bool
	}{
		{"冷根", cold, before, true},
		{"缺位", sparse.Next, incomplete, false},
		{"实际覆盖", covered, coveredRecord, false},
		{"同页邻槽覆盖", neighborOverride.Next, coveredRecord, false},
		{"本槽覆盖", override.Next, incomplete, false},
		{"换代清除", nextGeneration, clearedRecord, false},
	} {
		t.Run(state.name, func(t *testing.T) {
			record, err := state.view.Record(slot)
			if err != nil || record != state.record {
				t.Fatal("记录内容或旧页快照不符", record, err)
			}
			for _, projection := range []struct {
				mask, want [7]byte
				known      bool
			}{
				{partialMask, partialWant, true},
				{[7]byte{0, 0xc0, 0, 0x80, 0x40}, [7]byte{0, 0, 0, 0, 0x40}, true},
				{fullMask, fullWant, state.fullKnown},
			} {
				fromView, viewErr := state.view.ProjectAuthor(slot, projection.mask)
				fromRecord, recordErr := ProjectNativeAuthor(record, projection.mask)
				if projection.known {
					if viewErr != nil || recordErr != nil || fromView != projection.want || fromRecord != projection.want {
						t.Fatalf("掩码 %x 投影不符，预期 %x，视图 %x/%v，记录 %x/%v", projection.mask, projection.want, fromView, viewErr, fromRecord, recordErr)
					}
					continue
				}
				want := NativePointUnknownError{Slot: slot, Required: fullNeed, KnownMask: state.record.KnownMask}
				var viewUnknown, recordUnknown *NativePointUnknownError
				if fromView != ([7]byte{}) || fromRecord != ([7]byte{}) ||
					!errors.As(viewErr, &viewUnknown) || !errors.As(recordErr, &recordUnknown) ||
					*viewUnknown != want || *recordUnknown != want {
					t.Fatal("未知投影未保留完整错误元数据", want, fromView, fromRecord, viewErr, recordErr)
				}
			}
			if after, err := state.view.Record(slot); err != nil || after != state.record {
				t.Fatal("投影改写了冻结页", after, err)
			}
		})
	}

	for _, invalid := range []struct {
		view *NativePointView
		slot uint32
	}{{nil, slot}, {cold, 9}} {
		got, err := invalid.view.ProjectAuthor(invalid.slot, fullMask)
		if got != ([7]byte{}) || !errors.Is(err, ErrInvalidInput) || err.Error() != "普通水数学输入无效：原生物理点越界" {
			t.Fatal("未保留原生物理点越界错误", invalid.slot, got, err)
		}
	}
}
