package app

import (
	"context"
	"fmt"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
	"testing"
	"time"
)

func r24HistoryController(t *testing.T, full bool, ordinary ...bool) (*Controller, *editdoc.Document, *sceneimport.Prepared, context.CancelFunc) {
	t.Helper()
	var p *sceneimport.Prepared
	var d *editdoc.Document
	if full {
		p, d = r10AppFixtureKind(t, false, true)
	} else {
		p, d = r10AppFixture(t)
	}
	if p.RampReady() != full {
		t.Fatal("夹具保证域不符合明示选择", full)
	}
	if len(ordinary) != 0 && ordinary[0] {
		// 旧夹具已完成一次冷绑定；新Doc必须在首次Bind前给齐R240明确none资格。
		original := d
		profile := r24OrdinaryProfile(p)
		var err error
		d, err = editdoc.Open(original.State().SourcePath, editdoc.OpenOptions{DocumentID: p.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &p.Rules, Random: r8AppProcess(t), TerrainPolicy: func(editdoc.TerrainIntent) error { return nil }, PlacementPolicy: r24OrdinaryPlacementPolicy(profile)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = d.Close() })
		rules := p.PathingRules
		rules.ID = "r24-history-doo-pathing"
		rules.Placements = append([]editdoc.PlacementPathingRule(nil), rules.Placements...)
		rules.Placements = append(rules.Placements, editdoc.PlacementPathingRule{TypeID: [4]byte{'R', '2', '4', '0'}, Variation: 0, Kind: "doodad", Alive: nil})
		if err = d.BindPathingRules(rules); err != nil {
			t.Fatal("R240完整寻路资格未通过真实冷绑定", err)
		}
		p.PathingRules = rules
		if full {
			if err = bindPreparedTerrain(d, p); err != nil {
				t.Fatal(err)
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &Controller{ctx: ctx, cancel: cancel, doc: d, prepared: p, generation: 1, mirrorRevision: d.State().Revision, lifecycle: HostActive, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}, renderWake: make(chan struct{})}
	if p.Cliffs != nil && p.Cliffs.State != nil {
		c.terrainQueuedOrder = p.Cliffs.State.ScheduleInfo().Order
		c.terrainAcceptedOrder = c.terrainQueuedOrder
	}
	t.Cleanup(cancel)
	return c, d, p, cancel
}

func r24StartHistoryWorker(t *testing.T, c *Controller) {
	t.Helper()
	go c.worker()
	t.Cleanup(func() {
		c.cancel()
		select {
		case <-c.done:
		case <-time.After(5 * time.Second):
			t.Error("真实worker没有在取消后退出")
		}
	})
}

func r24AwaitJob(t *testing.T, c *Controller, id string) Job {
	t.Helper()
	// 等待真实worker完成作者阶段。
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		job, ok := c.Job(id)
		if ok && job.Status != "queued" && job.Status != "running" {
			return job
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("真实worker没有完成预声明的作者阶段", id)
	return Job{}
}

func r24Submit(t *testing.T, c *Controller, cmd Command) Job {
	t.Helper()
	job, err := c.Submit(cmd)
	if err != nil {
		t.Fatal(err)
	}
	return r24AwaitJob(t, c, job.ID)
}

func r24EnqueueContext(c *Controller, cmd Command, ctx context.Context) Job {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextJob++
	j := Job{ID: NewID(), CommandID: cmd.ID, Action: cmd.Action, Status: "queued", order: c.nextJob, generation: c.generation}
	c.jobs[j.ID] = j
	c.jobOrder = append(c.jobOrder, j.ID)
	c.queue <- work{job: j.ID, command: cmd, generation: c.generation, ctx: ctx}
	return j
}

func r24DOOAdd(d *editdoc.Document, id string) Command {
	return Command{ID: id, Action: "edit", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, Edit: editdoc.Edit{Add: []editdoc.PlacementSpec{{TypeID: [4]byte{'R', '2', '4', '0'}, Scale: [3]float32{1, 1, 1}, Flags: 2, Life: 100}}}}
}

func r24OrdinaryProfile(p *sceneimport.Prepared) sceneimport.Profile {
	// 受信CPU作者资格；不声称此夹具已做模型GPU准备。
	profile := sceneimport.Profile{TypeID: [4]byte{'R', '2', '4', '0'}, Kind: "doodad", Ready: true, Editable: true, Flags: 2, Life: 100, PathingKnown: true, PathingPrepared: true, ShadowKnown: true, ShadowPrepared: true, WalkableKnown: true}
	p.Profiles = append(p.Profiles, profile)
	return profile
}

func r24OrdinaryPlacementPolicy(profile sceneimport.Profile) editdoc.PlacementPolicy {
	// 冻结明确none的CPU能力；沿真实CheckPlacement的前后态、键、Editable和Life规则裁决。
	return func(intent editdoc.PlacementIntent) error {
		if !profile.Ready || !profile.Editable || !profile.PathingKnown || !profile.ShadowKnown || profile.Pathing != "" || profile.Shadow != "" || profile.ConsumerReason != "" || !intent.BeforePresent && !intent.AfterPresent {
			return fmt.Errorf("%w：R240受信CPU资格或对象意图无效", editdoc.ErrUnsupported)
		}
		for _, candidate := range []struct {
			present bool
			value   editdoc.Placement
		}{{intent.BeforePresent, intent.Before}, {intent.AfterPresent, intent.After}} {
			if candidate.present && (candidate.value.TypeID != profile.TypeID || candidate.value.Variation != profile.Variation || candidate.value.Life == 0) {
				return fmt.Errorf("%w：R240能力策略拒绝未知键或死亡对象", editdoc.ErrUnsupported)
			}
		}
		return nil
	}
}

func r24HeightBegin(d *editdoc.Document, p *sceneimport.Prepared, id, stroke string) Command {
	return Command{ID: id, Action: "brush.begin", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushBegin: &editdoc.BrushBegin{StrokeID: stroke, RulesID: p.Rules.ID, Tool: "raise", Shape: editdoc.BrushCircle, Size: 1}}
}
func r24Snapshot(t *testing.T, d *editdoc.Document) editdoc.State { t.Helper(); return d.State() }

func TestAuthorConcurrentReadsAndRuntimeFIFO(t *testing.T) {
	c, d, p, cancel := r24HistoryController(t, true)
	runtime, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	c.runtime = runtime
	t.Cleanup(func() { _ = runtime.Close() })
	r24StartHistoryWorker(t, c)
	readDone, frameDone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(readDone)
		for c.ctx.Err() == nil {
			s := d.State()
			_, _ = c.ReadCliffChoices(s.DocID, s.Revision, 0, 1)
		}
	}()
	go func() {
		defer close(frameDone)
		for c.ctx.Err() == nil {
			// 预览仍走真实FX FIFO，在作者worker执行期间读取宿主状态。
			if err := runtime.run(c.ctx, func() error { c.mu.RLock(); _ = c.generation; c.mu.RUnlock(); return nil }); err != nil {
				return
			}
		}
	}()
	if j := r24Submit(t, c, r24HeightBegin(d, p, "parallel-begin", "parallel")); j.Status != "completed" {
		t.Fatal(j)
	}
	r25CompositeEvent(t, c, Command{ID: "parallel-stamp", Action: "brush.stamp", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushStamp: &editdoc.BrushStamp{StrokeID: "parallel", Sequence: 1, World: [2]float64{0, 0}}})
	if j := r24Submit(t, c, Command{ID: "parallel-end", Action: "brush.end", DocID: d.State().DocID, ExpectedRevision: d.State().Revision, BrushEnd: &editdoc.BrushEnd{StrokeID: "parallel", LastSequence: 1}}); j.Status != "completed" {
		t.Fatal(j)
	}
	for _, action := range []string{"undo", "redo"} {
		r25CompositeEvent(t, c, Command{ID: "parallel-" + action, Action: action, DocID: d.State().DocID, ExpectedRevision: d.State().Revision})
	}
	cancel()
	for _, done := range []chan struct{}{readDone, frameDone} {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("作者并发读或进程FIFO未退出")
		}
	}
}
