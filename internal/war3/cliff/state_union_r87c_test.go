package cliff

import (
	"errors"
	"reflect"
	"runtime"
	"testing"
)

func TestScheduleWithoutCandidateBudgetPreservesSnapshots(t *testing.T) {
	// 来源：schedule_reference_test.go既有17×17真实冷调度夹具及独立map封口断言。
	before, snapshot, _ := r11ScheduledFixture(t)
	in := r11ScheduleInput(before, [4]float32{-4096, -4096, 8192, 8192})
	in.CandidateBytes = 1
	oldInfo := before.Info()
	oldChunks := before.ScheduleChunks()
	assertBefore := func() {
		t.Helper()
		if before.Info() != oldInfo || !reflect.DeepEqual(before.ScheduleChunks(), oldChunks) {
			t.Fatal("终态计量或拒绝路径改写冻结前驱")
		}
	}
	var pinned *State
	var pinnedInfo StateInfo
	var pinnedChunks []ChunkSchedule
	var stageInfos []StateInfo
	var stageSchedules []ScheduleSummary
	streaming, e := PrepareScheduleConsumed(before, in, snapshot, rlimits(), func(step ScheduleExecution) error {
		if pinned != nil && (pinned.Info() != pinnedInfo || !reflect.DeepEqual(pinned.ScheduleChunks(), pinnedChunks)) {
			t.Fatal("终态流式路径写穿上一冻结Stage")
		}
		pinned = step.Surface
		pinnedInfo, pinnedChunks = pinned.Info(), pinned.ScheduleChunks()
		stageInfos = append(stageInfos, pinnedInfo)
		stageSchedules = append(stageSchedules, pinned.ScheduleInfo())
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if pinned == nil || len(stageInfos) != 16 || len(streaming.Executions) != 0 || pinned.Info() != pinnedInfo || !reflect.DeepEqual(pinned.ScheduleChunks(), pinnedChunks) {
		t.Fatal("流式终态丢Stage、保Execution或改写最后pin")
	}
	assertBefore()
	collector, e := PrepareSchedule(before, in, snapshot, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	if len(collector.Executions) != len(stageInfos) || collector.After != streaming.After || collector.Next.Info().Key != streaming.Next.Info().Key {
		t.Fatal("collect与streaming的终态身份或实际保留域不同")
	}
	for i, step := range collector.Executions {
		if step.Surface.Info() != stageInfos[i] || step.Surface.ScheduleInfo() != stageSchedules[i] {
			t.Fatal("collect与streaming的实际Stage身份不同", i)
		}
	}
	assertBefore()
	stop := errors.New("受控终态同步消费失败")
	calls := 0
	failed, e := PrepareScheduleConsumed(before, in, snapshot, rlimits(), func(ScheduleExecution) error {
		calls++
		if calls == 2 {
			return stop
		}
		return nil
	})
	if !errors.Is(e, stop) || failed.Next != nil || calls != 2 {
		t.Fatal("同步消费失败仍返回半笔终态", e, calls)
	}
	assertBefore()
	runtime.KeepAlive(pinned)
}
