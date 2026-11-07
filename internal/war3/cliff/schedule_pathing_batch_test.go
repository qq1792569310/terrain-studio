package cliff

import (
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/war3/water"
)

func TestSchedulePathingReadBatchParity(t *testing.T) {
	rect := [4]float32{-4096, -4096, 8192, 8192}
	s, snapshot, catalog, _, _ := r15Cliff(t)
	s = r11ScheduleMaintain(t, s, snapshot, rect).Next
	// 首个resident Build重算块5中的法线，使第二个非延期回调见到不同Native根。
	native, err := s.NativePoints().WithNormals([]water.NativePointNormal{{Slot: 5*17 + 5, Normal: [3]float32{1, 0, 0}}}, water.NativePointLimits{MaxWorkSteps: 1 << 24})
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Stamp, snapshot.View.Native = s.Info().GroundStamp, native
	_, pending, err := PrepareAuthor(s, TopologyInput{
		UpdateInput: UpdateInput{Before: snapshot, Next: snapshot.Stamp, Limits: rlimits()},
		Catalog:     catalog,
		Layers:      s.LayerState(),
		Work:        TopologyWork{TraceKey: Key{1}, DirtyRebuildChunks: []ChunkID{5, 6}, HeightChunks: []ChunkID{7}},
	}, s.ScheduleInfo().Order+1)
	if err != nil {
		t.Fatal(err)
	}
	s = pending.Next
	input := r11ScheduleInput(s, rect)
	beforeInfo, beforeChunks := s.Info(), s.ScheduleChunks()
	var serial []ScheduleExecution
	var feedback []SchedulePathingResult
	consume := func(ScheduleExecution) error { return nil }
	want, err := PrepareScheduleMarkerConsumed(s, input, snapshot, rlimits(), consume, func(step ScheduleExecution) (SchedulePathingResult, error) {
		result, err := r21SchedulePathingReference(step)
		result.Selector1Changed = step.Deferrable && step.Chunk != 6
		serial = append(serial, step)
		feedback = append(feedback, result)
		return result, err
	}, nil)
	early := []ChunkID{5, 6, 7}
	if err != nil || len(serial) != 5 || !slices.Equal(want.PathingChunks, []ChunkID{5, 6, 7, 5, 6}) {
		t.Fatal("原串行入口未到达三块0100及两次Build前寻路", err, want.PathingChunks)
	}

	var held SchedulePathingSource
	index := 0
	got, err := PrepareScheduleMarkerReadBatchConsumed(s, input, snapshot, rlimits(), consume, func(step SchedulePathingReadExecution) (SchedulePathingResult, error) {
		if index < len(early) || index >= len(serial) || step.Deferrable || step.Chunk != serial[index].Chunk {
			t.Fatal("非延期寻路没有沿原序单独调用", index, step.Chunk)
		}
		compareSchedulePathingSources(t, step.Source, serial[index].Surface)
		if index == len(serial)-1 && step.Source.NativePoints().Info().Key == held.NativePoints().Info().Key {
			t.Fatal("第二次非延期寻路未读前一Build的Native根")
		}
		index++
		return feedback[index-1], nil
	}, func(source SchedulePathingSource, ids []ChunkID) ([]SchedulePathingResult, error) {
		if held != nil || index != 0 || !slices.Equal(ids, early) {
			t.Fatal("0100未按原块序一次批处理", ids)
		}
		held = source
		for _, step := range serial[:len(early)] {
			compareSchedulePathingSources(t, source, step.Surface)
		}
		index = len(ids)
		return feedback[:index], nil
	})
	if err != nil || index != len(serial) {
		t.Fatal("批处理未完成全部实际回调", err, index)
	}
	if !slices.Equal(got.Actions, want.Actions) || !slices.Equal(got.PathingChunks, want.PathingChunks) || !slices.Equal(got.Next.ScheduleChunks(), want.Next.ScheduleChunks()) || got.After != want.After {
		t.Fatal("批处理改变反馈、动作顺序或调度目录", got.Actions, want.Actions)
	}
	compareSchedulePathingSources(t, held, serial[0].Surface)

	for _, invalid := range [][]SchedulePathingResult{feedback[:2], {{Deferred: true}, {}, {}}} {
		out, e := PrepareScheduleMarkerReadBatchConsumed(s, input, snapshot, rlimits(), consume, nil, func(SchedulePathingSource, []ChunkID) ([]SchedulePathingResult, error) {
			return invalid, nil
		})
		if fault, ok := e.(*Error); !ok || fault.Stage != "schedule-pathing-feedback" || out.Next != nil {
			t.Fatal("拒绝非法批反馈失败", e)
		}
	}
	snapshot.Stamp, snapshot.View.Native = got.Next.Info().GroundStamp, got.Next.NativePoints()
	if _, err := PrepareScheduleMarkerReadBatchConsumed(got.Next, r11ScheduleInput(got.Next, rect), snapshot, rlimits(), consume, nil, func(SchedulePathingSource, []ChunkID) ([]SchedulePathingResult, error) {
		t.Fatal("空批调用了消费者")
		return nil, nil
	}); err != nil || s.Info() != beforeInfo || !slices.Equal(s.ScheduleChunks(), beforeChunks) {
		t.Fatal("空批失败或旧调度根被写入", err)
	}
}
