package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R86i：带地形调度的open作业首次维护前不在goals；效果发布预算或模型完整准备失败同样让它失败，
// 结束loading、清bootstrapJob；零View身份与ScopePending仍保pending与loading，都不伪造完成回执。
func TestR86iBootstrapOpenFailsBeforeFirstMaintenance(t *testing.T) {
	budget := fmt.Errorf("效果新发布工作量：%w", mdx.ErrPRE2Budget)
	peak := fmt.Errorf("%w：PRE2候选与旧flight同时峰值", render.ErrUnsupported)
	for _, test := range []struct {
		name  string
		armed bool
		fail  bool
		run   func(*Controller) error
	}{
		{"未绑PRE2预算", false, true, func(c *Controller) error { return c.publishEffectsFailed(budget) }},
		{"已绑PRE2预算", true, true, func(c *Controller) error { return c.publishEffectsFailed(budget) }},
		{"未绑模型准备", false, true, func(c *Controller) error { return c.finishModelFrame(nil, render.ModelFrameInput{}, peak) }},
		{"零View身份", false, false, func(c *Controller) error {
			return c.publishEffectsFailed(errors.New("效果发布Doc/相机身份无效"))
		}},
		{"ScopePending", false, false, func(c *Controller) error {
			return c.finishModelFrame(nil, render.ModelFrameInput{}, render.ErrTerrainScopePending)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := &Controller{renderWake: make(chan struct{}), loading: true, bootstrapJob: "open", jobs: map[string]Job{
				"open":  {ID: "open", Action: "open", Status: "author_committed"},
				"done":  {ID: "done", Status: "completed"},
				"plain": {ID: "plain", Status: "state_accepted"},
			}, goals: map[string]frameGoal{"done": {}}}
			if test.armed {
				c.goals["open"] = frameGoal{}
			}
			err := test.run(c)
			j := c.jobs["open"]
			if j.Receipt != nil || !j.CompletedUTC.IsZero() {
				t.Fatal("失败伪造了完成回执")
			}
			if test.fail {
				if err == nil || j.Status != "failed" || !strings.Contains(j.Error, "状态已保留") || c.loading || c.bootstrapJob != "" {
					t.Fatal("首维护前失败未让open失败或未结束loading", err, j.Status, j.Error, c.loading, c.bootstrapJob)
				}
			} else if j.Status != "author_committed" || !c.loading || c.bootstrapJob != "open" {
				t.Fatal("零View身份或ScopePending改了open或loading", j.Status, c.loading, c.bootstrapJob)
			}
			if c.jobs["done"].Status != "completed" || c.jobs["plain"].Status != "state_accepted" {
				t.Fatal("已完成或不等帧的作业被改")
			}
		})
	}
}
