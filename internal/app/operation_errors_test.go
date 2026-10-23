package app

import (
	"errors"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
)

func TestControllerOperationFailureBecomesHistoryAfterNewSuccess(t *testing.T) {
	c := &Controller{generation: 1, jobs: map[string]Job{
		"old": {ID: "old", order: 1, generation: 1}, "bad": {ID: "bad", order: 2, generation: 1}, "good": {ID: "good", order: 3, generation: 1},
	}}
	c.fail("bad", errors.New("profile不符"))
	c.updateJob("old", func(j *Job) { j.Status = "completed" })
	if c.lastError != "profile不符" {
		t.Fatal("旧作业完成清掉了更新的失败")
	}
	c.updateJob("good", func(j *Job) { j.Status = "completed" })
	if c.lastError != "" || c.jobs["bad"].Status != "failed" || c.jobs["bad"].Error != "profile不符" {
		t.Fatal("新成功未清当前失败，或销毁了原失败Job")
	}
	c.fail("old", errors.New("延后到达的旧失败"))
	if c.lastError != "" || c.jobs["old"].Error == "" {
		t.Fatal("晚到的旧失败覆盖了新成功，或历史原件丢失")
	}
}

func TestControllerCommittedFailureNeedsActualPresentation(t *testing.T) {
	now := time.Now().UTC()
	c := &Controller{generation: 2, scene: 4, jobs: map[string]Job{
		"bad":  {ID: "bad", order: 3, generation: 2, AuthorCommittedUTC: now},
		"noop": {ID: "noop", order: 4, generation: 2}, "frame": {ID: "frame", order: 5, generation: 2, DocID: "doc", Revision: 7},
	}}
	c.fail("bad", errors.New("作者已提交，桥接失败"))
	c.updateJob("noop", func(j *Job) { j.Status = "completed"; j.Noop = true })
	if c.lastError == "" {
		t.Fatal("Begin/Noop冒充修复了已提交但未呈现的修改")
	}
	c.updateJob("frame", func(j *Job) { j.Status = "completed"; j.Receipt = &render.Receipt{} })
	if c.lastError == "" {
		t.Fatal("空票据把失败改成成功")
	}
	r := render.Receipt{Identity: render.FrameIdentity{DocID: "doc", Scene: 4, Token: 9, Revision: 7, View: 1, ViewEpoch: 1, CameraRevision: 2, EnvironmentRevision: 1, SimulationRevision: 1, SampleSerial: 4}, Submission: 8, DeviceEpoch: 1, FlightCount: 3, Width: 800, Height: 600, CompletedUTC: now, PresentedUTC: now}
	if !goalMatches(frameGoal{Scene: 4, AfterToken: 7, Camera: 2, Environment: 1, Simulation: 1, AfterSample: 3}, c.jobs["frame"], &r, 800, 600) {
		t.Fatal("夹具不是真实双门身份")
	}
	c.updateJob("frame", func(j *Job) { j.Receipt = &r })
	if c.lastError != "" || c.jobs["bad"].Error == "" {
		t.Fatal("真实新画面完成未降为历史，或抹掉原作业失败")
	}
}

func TestControllerStaleGenerationFailureCannotReplaceCurrent(t *testing.T) {
	logs := 0
	c := &Controller{generation: 2, jobs: map[string]Job{"old": {ID: "old", generation: 1, order: 10}, "current": {ID: "current", generation: 2, order: 9}}, opts: Options{Logf: func(string, ...any) { logs++ }}}
	c.fail("current", errors.New("当前错误"))
	c.fail("old", errors.New("旧图错误"))
	c.fail("old", errors.New("旧图错误"))
	if c.lastError != "当前错误" || logs != 2 || c.jobs["old"].Error != "旧图错误" {
		t.Fatal("跨代失败污染当前显示或同Job重复刷日志")
	}
}
