package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func r8AppStamp(t *testing.T, d *editdoc.Document, id string, sequence uint64, x, y int, shift bool) editdoc.BrushReceipt {
	t.Helper()
	r, err := d.StampBrush(editdoc.Meta{CommandID: fmt.Sprintf("%s-%d", id, sequence), ExpectedRevision: d.State().Revision}, editdoc.BrushStamp{StrokeID: id, Sequence: sequence, World: [2]float64{float64(x) * 128, float64(y) * 128}, Shift: shift})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestR8ControllerBlightCompleteDeltaAndAuthorGate(t *testing.T) {
	p := r8AppPrepared(t, 19)
	c := &Controller{opts: Options{Random: r8AppProcess(t)}}
	doc := r8AppOpen(t, c, p, func(editdoc.TerrainIntent) error { return nil })
	r8AppBegin(t, doc, p, "full", 8)
	receipt := r8AppStamp(t, doc, "full", 1, 9, 9, false)
	delta := receipt.Change
	// 原中心15×15加外侧两圈的完整19×19尾，不能沿Job摘要截为256。
	if len(delta.Points) != 361 || delta.Revision != 2 || deltaSize(delta) <= 256 {
		t.Fatal("真实作者完整尾不符", len(delta.Points), delta.Revision)
	}
	out, err := bridgeDelta(delta, p, 1)
	if err != nil || len(out.Terrain) != 361 || out.TerrainChanges != render.TerrainChangeGroundMaterial {
		t.Fatal("两桥没有接全真实中心／邻点", err, len(out.Terrain))
	}
	for n, point := range delta.Points {
		index := point.Y*19 + point.X
		if point.Before != ([7]byte{0, 32, 0, 0, 0, 0, 2}) || point.After[4]&15 != 1 || point.After[5] != 0 || out.Terrain[n].Before != point.Before || out.Terrain[n].After != point.After || out.Terrain[n].Index != uint32(index) {
			t.Fatal("完整7B／palette保位或顺序不符", n)
		}
	}
	pure := editdoc.TerrainPointChange{Before: [7]byte{0, 32, 9, 10, 0, 0x80, 2}, After: [7]byte{0, 32, 9, 10, 0x20, 0x80, 2}}
	if kinds, err := terrainChangeKinds([]editdoc.TerrainPointChange{pure}); err != nil || kinds != render.TerrainChangeGroundMaterial {
		t.Fatal("纯20未归material", kinds, err)
	}
	for _, bit := range []byte{0x10, 0x40, 0x80} {
		bad := pure
		bad.After = bad.Before
		bad.After[4] ^= bit
		if _, err = terrainChangeKinds([]editdoc.TerrainPointChange{bad}); err == nil {
			t.Fatal("d0保位门放宽", bit)
		}
	}
	cloned := cloneDelta(delta)
	delta.Points[0].After[0]++
	if cloned.Points[0].After[0] != 0 {
		t.Fatal("尾部借用调用方可写页")
	}
	for _, mode := range []string{"before", "palette", "opaque", "doc", "resource"} {
		t.Run(mode, func(t *testing.T) {
			bad := cloneDelta(cloned)
			prepared := *p
			switch mode {
			case "before":
				bad.Points[0].Before[2]++
			case "palette":
				bad.Points[0].After[4] = bad.Points[0].After[4]&0xf0 | 15
			case "opaque":
				bad.Points[0].After[4] ^= 0x40
			case "doc":
				bad.DocID = "other"
			case "resource":
				prepared.Blight = nil
			}
			if _, err := bridgeDelta(bad, &prepared, 1); err == nil {
				t.Fatal("作者门漏拒", mode)
			}
		})
	}
	q := &Controller{prepared: p, generation: 1}
	if err = q.reserveRenderSlot(context.Background(), "doc", 1); err != nil {
		t.Fatal(err)
	}
	q.queueRenderDelta("full", 1, &cloned, true)
	if len(q.renderTail) != 1 || len(q.renderTail[0].delta.Points) != 361 || q.renderReserved != 0 {
		t.Fatal("有界尾误复用摘要")
	}
	// 目录资源只证明冷准备；ShowOff不抹掉作者能力。
	if !p.BlightAuthorReady() || p.Scene.Environment.ShowBlight || !terrainToolAvailable("blight", true, true, 1, 0) || terrainToolAvailable("blight", true, false, 1, 100) {
		t.Fatal("显示和作者资源资格混同")
	}
}

func r8WaitJob(t *testing.T, c *Controller, id string, accept func(Job) bool) Job {
	t.Helper()
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		j, ok := c.Job(id)
		if ok && accept(j) {
			return j
		}
		select {
		case <-deadline.C:
			t.Fatal("宿主worker未到预期状态", id, j)
			return j
		case <-ticker.C:
		}
	}
}

func TestR8ControllerBlightBackpressureAndFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	p := r8AppPrepared(t, 19)
	process := r8AppProcess(t)
	c := &Controller{ctx: ctx, cancel: cancel, opts: Options{Random: process}, prepared: p, generation: 1, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}}
	cause := errors.New("受信作者政策拒绝")
	reject := false
	policy := func(v editdoc.TerrainIntent) error {
		if reject && len(v.Points) > 0 {
			return cause
		}
		return nil
	}
	doc := r8AppOpen(t, c, p, policy)
	c.doc = doc
	go c.worker()
	defer c.Close()
	// 历史预算政策须在任何笔画前绑定（同产品Open）；笔画经唯一队列开始，不在Doc上直接Begin。
	begin, err := c.Submit(Command{ID: "worker-begin", DocID: "doc", ExpectedRevision: 1, Action: "brush.begin", BrushBegin: &editdoc.BrushBegin{StrokeID: "worker", Tool: editdoc.BrushBlight, Size: 8, Shape: editdoc.BrushSquare, RulesID: p.Rules.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if j := r8WaitJob(t, c, begin.ID, func(j Job) bool { return j.Status == "completed" || j.Status == "failed" }); j.Status != "completed" {
		t.Fatal(j.Error)
	}
	for n := 0; n < maxRenderTail; n++ {
		if err := c.reserveRenderSlot(ctx, "doc", 1); err != nil {
			t.Fatal(err)
		}
		d := &editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2}
		c.queueRenderDelta(fmt.Sprint(n), 1, d, true)
	}
	phase := r8AppPeek(t, process)
	stamp := editdoc.BrushStamp{StrokeID: "worker", Sequence: 1, World: [2]float64{9 * 128, 9 * 128}}
	job, err := c.Submit(Command{ID: "waiting", DocID: "doc", ExpectedRevision: 1, Action: "brush.stamp", BrushStamp: &stamp})
	if err != nil {
		t.Fatal(err)
	}
	r8WaitJob(t, c, job.ID, func(j Job) bool { return j.Status == "running" })
	// reserve未取得时，可从另一受信调用取随机锁；作者版本仍为1。
	peek := make(chan uint32, 1)
	go func() {
		tx, e := process.Begin()
		if e != nil {
			peek <- 0
			return
		}
		v, _ := tx.Next15()
		tx.Abort()
		peek <- v
	}()
	select {
	case got := <-peek:
		if got != phase {
			t.Fatal("等待槽位已消费随机")
		}
	case <-time.After(time.Second):
		t.Fatal("worker在reserve前取得A随机事务")
	}
	if doc.State().Revision != 1 {
		t.Fatal("第五槽提前提交作者")
	}
	c.mu.Lock()
	head := c.renderTail[0]
	c.renderTail = c.renderTail[1:]
	c.wakeRenderLocked()
	c.mu.Unlock()
	_ = head
	j := r8WaitJob(t, c, job.ID, func(j Job) bool { return j.Status == "author_committed" || j.Status == "failed" })
	if j.Status != "author_committed" || !j.DeltaTruncated || j.Delta != nil || doc.State().Revision != 2 {
		t.Fatal("真实worker未保大delta诊断", j)
	}
	e := <-c.events
	c.mu.RLock()
	tail := c.renderTail[len(c.renderTail)-1]
	c.mu.RUnlock()
	if tail.delta != e.delta || len(e.delta.Points) != 361 {
		t.Fatal("worker事件／尾部正文不完整")
	}
	committedPhase := r8AppPeek(t, process)
	if committedPhase == phase {
		t.Fatal("成功作者未提交原消费")
	}
	// 无GPU的直接失败入口：只验证已提交作者和尾，不冒真实GPU接纳。
	c.mu.Lock()
	c.renderTail = []renderTailEntry{tail}
	c.mu.Unlock()
	if err = c.apply(e); err == nil || !c.renderBlocked || doc.State().Revision != 2 || len(c.renderTail[0].delta.Points) != 361 || r8AppPeek(t, process) != committedPhase {
		t.Fatal("Apply失败撤作者、截尾或倒回随机", err)
	}
	if err = c.reserveRenderSlot(ctx, "doc", 1); err == nil {
		t.Fatal("失败背压仍放新写")
	}
	end, err := c.Submit(Command{ID: "end-worker", DocID: "doc", ExpectedRevision: 2, Action: "brush.end", BrushEnd: &editdoc.BrushEnd{StrokeID: "worker", LastSequence: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if j := r8WaitJob(t, c, end.ID, func(j Job) bool { return j.Status == "completed" || j.Status == "failed" }); j.Status != "completed" {
		t.Fatal(j.Error)
	}
	// 失败候选在实际A policy后Abort，正文、版本和共享相位均不动；用未绑定宿主政策的同进程文档直接验证Doc事务。
	reject = true
	rejectDoc := r8AppOpen(t, c, p, policy)
	r8AppBegin(t, rejectDoc, p, "reject", 1)
	before, err := rejectDoc.InitialScene()
	if err != nil {
		t.Fatal(err)
	}
	_, err = rejectDoc.StampBrush(editdoc.Meta{CommandID: "reject-stamp", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "reject", Sequence: 1, World: [2]float64{128, 128}})
	after, readErr := rejectDoc.InitialScene()
	if !errors.Is(err, cause) || readErr != nil || rejectDoc.State().Revision != 1 || !bytes.Equal(before.Terrain.Points, after.Terrain.Points) || r8AppPeek(t, process) != committedPhase {
		t.Fatal("失败事务未Abort", err, readErr)
	}
}

func TestR8ControllerBlightPointerLifecycleAndShowIsolation(t *testing.T) {
	c := pointerController()
	c.tool = "blight"
	c.prepared.Scene.Environment = render.EnvironmentState{Revision: 12, ShowBlight: false}
	for n, shift := range []bool{false, true, false} {
		if err := c.Pointer(PointerSample{InputID: 9, DocID: "doc", CameraRevision: 9, Pressed: n == 0, Held: true, Shift: shift, hit: true, tool: "blight", world: [3]float64{128, 256, 0}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Pointer(PointerSample{InputID: 9, Cancelled: true}); err != nil {
		t.Fatal(err)
	}
	for n, action := range []string{"brush.begin", "brush.stamp", "brush.stamp", "brush.stamp", "brush.end"} {
		w := <-c.queue
		if w.command.Action != action {
			t.Fatal("连续顺序不符", n)
		}
		if n == 0 && (w.command.BrushBegin.Tool != editdoc.BrushBlight || w.command.BrushBegin.Texture != nil) {
			t.Fatal("荒芜挪用texture正文")
		}
		if n > 0 && n < 4 && (w.command.BrushStamp.Sequence != uint64(n) || w.command.BrushStamp.Shift != (n == 2)) {
			t.Fatal("逐stamp Shift或序号丢失")
		}
		if n == 4 && (!w.command.BrushEnd.Cancelled || w.command.BrushEnd.LastSequence != 3) {
			t.Fatal("取消丢已排stamp")
		}
	}
	if c.gesture != nil || c.prepared.Scene.Environment.ShowBlight || c.prepared.Scene.Environment.Revision != 12 {
		t.Fatal("作者输入改了显示状态")
	}
	if err := c.Pointer(PointerSample{InputID: 9, Released: true}); err != nil || len(c.queue) != 0 {
		t.Fatal("取消后迟到Up重复结束", err)
	}
	// 真作者同点重复成功Noop仍推进序号；同ID重放、结束和Undo不重抽。
	p := r8AppPrepared(t, 7)
	process := r8AppProcess(t)
	owner := &Controller{opts: Options{Random: process}}
	doc := r8AppOpen(t, owner, p, func(editdoc.TerrainIntent) error { return nil })
	r8AppBegin(t, doc, p, "noop", 1)
	_ = r8AppStamp(t, doc, "noop", 1, 3, 3, false)
	phase := r8AppPeek(t, process)
	noop := r8AppStamp(t, doc, "noop", 2, 3, 3, false)
	if !noop.Change.Noop || noop.NextSequence != 3 || r8AppPeek(t, process) != phase {
		t.Fatal("同blight跳过仍抽或不推进序号")
	}
	if _, err := doc.EndBrush(editdoc.Meta{CommandID: "noop-end", ExpectedRevision: 2}, editdoc.BrushEnd{StrokeID: "noop", LastSequence: 2, Cancelled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Undo(editdoc.Meta{CommandID: "noop-undo", ExpectedRevision: 2}); err != nil || r8AppPeek(t, process) != phase {
		t.Fatal("取消／Undo重抽", err)
	}
}
