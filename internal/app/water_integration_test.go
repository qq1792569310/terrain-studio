package app

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func TestR5ControllerWaterPauseSpeedSeekAndSuspendKeepIndependentPhase(t *testing.T) {
	clock := r3ClockFixture()
	clock.water = r5AppWaterClock(t)
	start := time.Unix(600, 0)
	if err := clock.advance(start, false); err != nil {
		t.Fatal(err)
	}
	if err := clock.advance(start.Add(time.Second), false); err != nil {
		t.Fatal(err)
	}
	speed := 2.0
	patch, err := planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Speed: &speed})
	if err != nil {
		t.Fatal(err)
	}
	phase := clock.water.states[0]
	anchor, tick := clock.water.anchor, clock.water.previousMS
	applyPlaybackClockPatch(clock, patch, clock.revision+1)
	r5WaterEqual(t, clock.water.states[0], phase)
	if clock.water.anchor != anchor || clock.water.previousMS != tick {
		t.Fatal("模型倍率改变水计时基点")
	}
	if err = clock.advance(start.Add(2*time.Second), false); err != nil {
		t.Fatal(err)
	}
	if clock.timelineMS() != 3000 || clock.water.states[0].TextureTime != 2 {
		t.Fatal("模型倍率被套到水raw dt", clock.timelineMS(), clock.water.states[0])
	}
	sequence, frame, global := int32(1), int32(2500), uint32(12345)
	patch, err = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, GlobalElapsedMS: &global, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: 5, Generation: 2}, Asset: render.AssetKey{1}, Sequence: &sequence, FrameMS: &frame}}})
	if err != nil {
		t.Fatal(err)
	}
	phase = clock.water.states[0]
	anchor, tick = clock.water.anchor, clock.water.previousMS
	applyPlaybackClockPatch(clock, patch, clock.revision+1)
	if clock.globalMS() != global || clock.objects[render.ObjectID{Slot: 5, Generation: 2}].frame != frame {
		t.Fatal("控制未实际接纳")
	}
	r5WaterEqual(t, clock.water.states[0], phase)
	if clock.water.anchor != anchor || clock.water.previousMS != tick {
		t.Fatal("模型seek/global offset重置水锚点")
	}
	pause := true
	patch, err = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Paused: &pause})
	if err != nil {
		t.Fatal(err)
	}
	applyPlaybackClockPatch(clock, patch, clock.revision+1)
	timeline := clock.timelineUS
	if err = clock.advance(start.Add(time.Hour), false); err != nil {
		t.Fatal(err)
	}
	r5WaterEqual(t, clock.water.states[0], phase)
	if clock.timelineUS != timeline {
		t.Fatal("场景暂停没有冻结模型")
	}
	pause = false
	patch, err = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Paused: &pause})
	if err != nil {
		t.Fatal(err)
	}
	applyPlaybackClockPatch(clock, patch, clock.revision+1)
	if err = clock.advance(start.Add(time.Hour+time.Second), false); err != nil {
		t.Fatal(err)
	}
	if clock.water.states[0].TextureTime != 3 || clock.timelineUS != timeline+2000000 {
		t.Fatal("继续追补隐藏dt或丢正常水秒")
	}
	phase = clock.water.states[0]
	timeline = clock.timelineUS
	if err = clock.advance(start.Add(2*time.Hour), true); err != nil {
		t.Fatal(err)
	}
	if err = clock.advance(start.Add(3*time.Hour), false); err != nil {
		t.Fatal(err)
	}
	r5WaterEqual(t, clock.water.states[0], phase)
	if clock.timelineUS != timeline {
		t.Fatal("挂起恢复补算隐藏时间")
	}
	if err = clock.advance(start.Add(3*time.Hour+time.Second), false); err != nil {
		t.Fatal(err)
	}
	if clock.water.states[0].TextureTime != 4 {
		t.Fatal("恢复下一实际tick没有继续原水状态", clock.water.states[0])
	}
}

func TestR5ControllerWaterJointFailureRetainsAcceptedPhaseWithoutReceipt(t *testing.T) {
	clock := r3ClockFixture()
	clock.water = r5AppWaterClock(t)
	start := time.Unix(700, 0)
	if err := clock.advance(start, false); err != nil {
		t.Fatal(err)
	}
	clock.lastSerial, clock.readySerial, clock.readyRevision = 7, 7, clock.revision
	clock.water.markPrepared(7)
	if err := clock.advance(start.Add(time.Second), false); err != nil {
		t.Fatal(err)
	}
	phase := clock.water.states[0]
	timeline := clock.timelineUS
	old := render.Receipt{Identity: render.FrameIdentity{DocID: "doc", SampleSerial: 7}, WaterSampleHash: render.AssetKey{12}}
	c := &Controller{lifecycle: HostActive, renderer: &render.Renderer{}, playback: clock,
		jobs:  map[string]Job{"pending": {ID: "pending", DocID: "doc", Revision: 4, Status: "state_accepted", StateAcceptedUTC: start}, "old": {ID: "old", Status: "completed", Receipt: &old}},
		goals: map[string]frameGoal{"pending": {Simulation: clock.revision, AfterSample: 7}},
	}
	// 零renderer走真实入口的未Open拒绝；没有假GPU成功或绕过B整帧资格。
	if err := c.prepareModelFrame(); err == nil {
		t.Fatal("缺实际scene却完整Prepare成功")
	}
	if !c.renderBlocked || !c.OwnerFramePending() || clock.readySerial != 7 || clock.water.readySerial != 7 || clock.lastSerial != 8 {
		t.Fatal("准备失败发布了半新sample", clock.snapshot(false), clock.water.snapshot())
	}
	r5WaterEqual(t, clock.water.states[0], phase)
	if c.jobs["pending"].Status != "failed" || c.jobs["pending"].Receipt != nil || !c.jobs["pending"].CompletedUTC.IsZero() || !strings.Contains(c.jobs["pending"].Error, "状态已保留") {
		t.Fatal("失败控制被假回执完成", c.jobs["pending"])
	}
	if c.jobs["old"].Receipt != &old || old.WaterSampleHash != (render.AssetKey{12}) || old.Identity.SampleSerial != 7 {
		t.Fatal("新失败改写旧actual receipt")
	}
	if err := c.advanceModels(start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	r5WaterEqual(t, clock.water.states[0], phase)
	if clock.timelineUS != timeline {
		t.Fatal("失败等待期持续消耗模型时间")
	}
	before := clock.water.clone()
	for n := 0; n < 3; n++ {
		s := c.State()
		if !s.Water.Present || s.Water.Types[0].Accepted.UpdateSerial != phase.UpdateSerial {
			t.Fatal(s.Water)
		}
		s.Water.Types[0].Accepted.TextureTime = 99
	}
	if !reflect.DeepEqual(before, clock.water) {
		t.Fatal("State观察驱动或修改水clock")
	}
}

func TestR5ControllerWaterColdInstallAndRecoveryTimeAreNotAnimationDelta(t *testing.T) {
	start := time.Unix(800, 0)
	cold := r3ClockFixture()
	cold.water = r5AppWaterClock(t)
	cold.installed(start)
	if err := cold.advance(start.Add(20*time.Second), false); err != nil {
		t.Fatal(err)
	}
	if cold.timelineUS != 0 || cold.water.states[0].UpdateSerial != 1 || cold.water.states[0].TextureTime != 0 || cold.water.states[0].TextureIndex != 2 {
		t.Fatal("冷GPU登记耗时被算为首个dt", cold.snapshot(false), cold.water.states[0])
	}
	if err := cold.advance(start.Add(21*time.Second), false); err != nil {
		t.Fatal(err)
	}
	phase, timeline := cold.water.states[0], cold.timelineUS
	cold.installed(start.Add(21 * time.Second))
	if err := cold.advance(start.Add(90*time.Second), false); err != nil {
		t.Fatal(err)
	}
	r5WaterEqual(t, cold.water.states[0], phase)
	if cold.timelineUS != timeline {
		t.Fatal("同Doc恢复耗时追补模型dt")
	}
	if err := cold.advance(start.Add(90250*time.Millisecond), false); err != nil {
		t.Fatal(err)
	}
	if cold.water.states[0].TextureTime != 1.25 || cold.timelineUS != timeline+250000 {
		t.Fatal("换基点后没有继续真实250ms")
	}
	// A数学失败必须连模型积分也不提交；失败相位可诊断且不能被下一帧抹除。
	cold.water.states[0].UpdateSerial = math.MaxUint64
	before := cold.clone()
	if err := cold.advance(start.Add(91*time.Second), false); err == nil {
		t.Fatal("相位饱和被接纳")
	}
	if cold.timelineUS != before.timelineUS || cold.lastNow != before.lastNow || cold.water.rejected == nil {
		t.Fatal("水失败留下半次模型时间")
	}
	r5WaterEqual(t, cold.water.states[0], before.water.states[0])
}
