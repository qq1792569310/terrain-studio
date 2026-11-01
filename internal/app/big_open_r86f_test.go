package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R86f：冷对象首帧只多计冷构造的状态字节，不再多计一份Prepare的WorkStepsUpper；冷值与next并存的字节峰值保留。
// 夹具沿R36（scalar_cursor_r36_test.go）的普通R036对象，同时带Game标量与Game节点定义。
func TestR86fColdScalarNodeWorkCountsConstructionOnce(t *testing.T) {
	p, _ := r36HostPrepared(t, false, true)
	if len(p.Scene.Objects) != 1 {
		t.Fatal("R036夹具不是单个普通对象", len(p.Scene.Objects))
	}
	object := p.Scene.Objects[0]
	key := playbackAsset{object.Asset, object.ModelSourceKey}
	var asset render.ModelAsset
	for _, a := range p.Scene.Models {
		if a.Key == object.Asset && a.SourceKey == object.ModelSourceKey {
			asset = a
		}
	}
	scalar, node := gameScalarDefinition(asset), gameNodeDefinition(asset)
	if scalar == nil || node == nil {
		t.Fatal("R036夹具不再同时带Game标量与节点定义")
	}
	sq, err := scalar.QuoteScalar()
	if err != nil {
		t.Fatal(err)
	}
	nq, err := node.Quote()
	if err != nil {
		t.Fatal(err)
	}
	state, ok := scalarObjectFor(asset, object, scalarObjectState{})
	if !ok {
		t.Fatal("R036未进普通标量目录")
	}
	d := &effectDocument{assets: map[playbackAsset]render.ModelAsset{key: asset}, scalarObjects: map[render.ObjectID]scalarObjectState{object.ID: state}}
	coldBytes, coldWork, err := d.scalarFrameQuote()
	if err != nil {
		t.Fatal(err)
	}
	if state.state, err = scalar.NewScalarState(); err != nil {
		t.Fatal(err)
	}
	if state.nodeState, err = node.NewState(); err != nil {
		t.Fatal(err)
	}
	d.scalarObjects[object.ID] = state
	warmBytes, warmWork, err := d.scalarFrameQuote()
	if err != nil {
		t.Fatal(err)
	}
	_, lightWork, err := d.localLightSampleQuote()
	if err != nil {
		t.Fatal(err)
	}
	if warmWork != sq.WorkStepsUpper+nq.WorkStepsUpper+lightWork {
		t.Fatal("热帧工作量不是一份Prepare上界", warmWork, sq.WorkStepsUpper, nq.WorkStepsUpper, lightWork)
	}
	if coldWork != warmWork+sq.StateBytes+nq.StateBytes {
		t.Fatal("冷构造仍按第二份Prepare上界计步", coldWork, warmWork, sq.StateBytes, nq.StateBytes)
	}
	// 热根多一个标量根目录项（1024B），冷帧仍多计一份冷状态字节。
	if coldBytes+1024 != warmBytes+sq.StateBytes+nq.StateBytes {
		t.Fatal("冷值与next并存的字节峰值被改", coldBytes, warmBytes, sq.StateBytes, nq.StateBytes)
	}
}

// R86f：效果发布预算类失败让等帧作业失败；身份类失败仍保pending，都不伪造完成回执。
func TestR86fPublishEffectsBudgetFailsPendingFrameJobs(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		fail bool
	}{
		{"PRE2预算", fmt.Errorf("效果新发布工作量：scalar=144260704 limit=134217728：%w", mdx.ErrPRE2Budget), true},
		{"RIBB预算", mdx.ErrRibbonBudget, true},
		{"零View身份", errors.New("效果发布Doc/相机身份无效"), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := &Controller{renderWake: make(chan struct{}), jobs: map[string]Job{
				"open":  {ID: "open", Status: "author_committed"},
				"edit":  {ID: "edit", Status: "state_accepted"},
				"done":  {ID: "done", Status: "completed"},
				"plain": {ID: "plain", Status: "state_accepted"},
			}, goals: map[string]frameGoal{"open": {}, "edit": {}, "done": {}}}
			err := c.publishEffectsFailed(test.err)
			if !errors.Is(err, test.err) || !strings.Contains(err.Error(), "效果发布 publishEffects 阶段") || !c.renderBlocked {
				t.Fatal("失败未保原错误链或未阻塞渲染", err)
			}
			for _, id := range []string{"open", "edit"} {
				j := c.jobs[id]
				if j.Receipt != nil || !j.CompletedUTC.IsZero() {
					t.Fatal("失败伪造了完成回执", id)
				}
				if test.fail != (j.Status == "failed") || test.fail && !strings.Contains(j.Error, "状态已保留") {
					t.Fatal("等帧作业失败与错误类别不符", id, j.Status, j.Error)
				}
			}
			if c.jobs["done"].Status != "completed" || c.jobs["plain"].Status != "state_accepted" {
				t.Fatal("已完成或不等帧的作业被改")
			}
		})
	}
}
