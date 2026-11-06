package app

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// 提交命令并在测试线程上逐个CPU接纳渲染尾，直到作业失败或作者已提交且渲染尾全部追上。
func strokeTestSubmit(t *testing.T, c *Controller, p *sceneimport.Prepared, cmd Command) Job {
	t.Helper()
	submitted, err := c.Submit(cmd)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		select {
		case e := <-c.events:
			r11AcceptCPUController(t, c, surface, e)
			continue
		case <-time.After(time.Millisecond):
		}
		j, _ := c.Job(submitted.ID)
		c.mu.RLock()
		idle := !c.strokeFeeding && c.renderReserved == 0 && len(c.renderTail) == 0 && !c.renderBlocked
		c.mu.RUnlock()
		if j.Status == "failed" || j.Status != "queued" && j.Status != "running" && idle && len(c.events) == 0 {
			return j
		}
	}
	t.Fatal("作业未在时限内结束", cmd.Action)
	return Job{}
}

func strokeTestRead(t *testing.T, d *editdoc.Document) ([][7]byte, []byte, int64) {
	t.Helper()
	s := d.State()
	terrain, err := d.ReadTerrain(s.Revision, [4]int{0, 0, 16, 16})
	if err != nil {
		t.Fatal(err)
	}
	pathing, err := d.ReadPathing(s.Revision, [4]int{0, 0, 63, 63})
	if err != nil {
		t.Fatal(err)
	}
	return terrain.Points, pathing.Cells, s.HistoryBytes
}

// 同一冷图、同一随机种子：brush.stroke与begin+N×stamp+end的作者点、派生寻路、HistoryBytes、Undo逐字节相同；
// 重放不重写；越界点使整笔取消，revision、历史与笔前Redo分支保持，Redo仍可用。
func TestBrushStrokeMatchesSeparateCallsAndRollsBack(t *testing.T) {
	worlds := [][2]float64{{-640, -640}, {-512, -640}, {-384, -640}, {-384, -512}, {-256, -512}, {-256, -384}}
	for _, tool := range []editdoc.BrushTool{editdoc.BrushRaise, editdoc.BrushNoise, editdoc.BrushCliff} {
		t.Run(string(tool), func(t *testing.T) {
			pa, da := r11Fixture(t)
			pb, db := r11Fixture(t)
			ca, startA := r12NoiseController(t, pa, da)
			cb, startB := r12NoiseController(t, pb, db)
			startA()
			startB()
			stroke := editdoc.BrushStroke{Tool: tool, Size: 2, Shape: editdoc.BrushCircle, RulesID: pb.Rules.ID}
			if tool == editdoc.BrushCliff {
				stroke.Cliff = &editdoc.CliffBrush{CliffID: pb.Terrain.CliffIDs[0], Operation: editdoc.CliffRaiseOne}
			}
			for n, w := range worlds {
				stroke.Points = append(stroke.Points, editdoc.BrushStrokePoint{World: w, Shift: n == 3})
			}
			initialPoints, initialPathing, _ := strokeTestRead(t, db)

			begin := stroke.Begin("sep")
			if j := strokeTestSubmit(t, ca, pa, Command{ID: "sep-b", DocID: "doc", ExpectedRevision: da.State().Revision, Action: "brush.begin", BrushBegin: &begin}); j.Status == "failed" {
				t.Fatal(j.Error)
			}
			for n, point := range stroke.Points {
				cmd := Command{ID: fmt.Sprintf("sep-s%d", n+1), DocID: "doc", ExpectedRevision: da.State().Revision, Action: "brush.stamp", BrushStamp: &editdoc.BrushStamp{StrokeID: "sep", Sequence: uint64(n + 1), World: point.World, Shift: point.Shift}}
				if j := strokeTestSubmit(t, ca, pa, cmd); j.Status == "failed" {
					t.Fatal(j.Error)
				}
			}
			if j := strokeTestSubmit(t, ca, pa, Command{ID: "sep-e", DocID: "doc", ExpectedRevision: da.State().Revision, Action: "brush.end", BrushEnd: &editdoc.BrushEnd{StrokeID: "sep", LastSequence: uint64(len(worlds))}}); j.Status == "failed" {
				t.Fatal(j.Error)
			}

			cmd := Command{ID: "stk", DocID: "doc", ExpectedRevision: 1, Action: "brush.stroke", BrushStroke: &stroke}
			job := strokeTestSubmit(t, cb, pb, cmd)
			if job.Status == "failed" {
				t.Fatal(job.Error)
			}
			a, b := da.State(), db.State()
			if a.Revision == 1 || a.Revision != b.Revision || !b.CanUndo || b.ActiveStrokeID != "" || job.Revision != b.Revision {
				t.Fatal("整笔revision/历史状态与分开调用不同", a, b, job)
			}
			if job.Brush == nil || job.Brush.StrokeID != "stk" || !job.Brush.Ended || job.Brush.Cancelled || job.Brush.NextSequence != uint64(len(worlds)+1) || job.Delta == nil && !job.DeltaTruncated || job.Delta != nil && (job.Delta.BaseRevision != 1 || job.Delta.Revision != b.Revision || len(job.Delta.Points) == 0) {
				t.Fatal("整笔回执不同brush.end形状", job.Brush, job.Delta, job.DeltaTruncated)
			}
			pointsA, pathingA, historyA := strokeTestRead(t, da)
			pointsB, pathingB, historyB := strokeTestRead(t, db)
			if !slices.Equal(pointsA, pointsB) || !bytes.Equal(pathingA, pathingB) || historyA != historyB || historyB == 0 || !bytes.Equal(pa.GroundBytes, pb.GroundBytes) || slices.Equal(pointsB, initialPoints) {
				t.Fatal("整笔作者点/寻路/HistoryBytes/渲染镜像与分开调用不同", historyA, historyB)
			}
			replay := strokeTestSubmit(t, cb, pb, cmd)
			if !replay.Replayed || replay.Status != "completed" || db.State() != b {
				t.Fatal("整笔重放重写作者", replay)
			}

			for _, side := range []struct {
				c *Controller
				p *sceneimport.Prepared
				d *editdoc.Document
			}{{ca, pa, da}, {cb, pb, db}} {
				if j := strokeTestSubmit(t, side.c, side.p, Command{ID: "undo", DocID: "doc", ExpectedRevision: side.d.State().Revision, Action: "undo"}); j.Status == "failed" {
					t.Fatal(j.Error)
				}
			}
			pointsA, pathingA, historyA = strokeTestRead(t, da)
			pointsB, pathingB, historyB = strokeTestRead(t, db)
			if !slices.Equal(pointsA, pointsB) || !bytes.Equal(pathingA, pathingB) || historyA != historyB || !db.State().CanRedo {
				t.Fatal("Undo后与分开调用不同", slices.Equal(pointsA, pointsB), bytes.Equal(pathingA, pathingB), historyA, historyB)
			}
			// 悬崖Undo的派生寻路沿用原历史回放（分开调用同样不回到打开时字节），这里只要求作者点回原。
			if !slices.Equal(pointsB, initialPoints) || tool != editdoc.BrushCliff && !bytes.Equal(pathingB, initialPathing) {
				t.Fatal("Undo未回到原字节")
			}

			before := db.State()
			beforePoints, beforePathing, _ := strokeTestRead(t, db)
			bad := stroke
			bad.Points = []editdoc.BrushStrokePoint{{World: worlds[0]}, {World: worlds[1]}, {World: [2]float64{99999, 0}}}
			failed := strokeTestSubmit(t, cb, pb, Command{ID: "bad", DocID: "doc", ExpectedRevision: before.Revision, Action: "brush.stroke", BrushStroke: &bad})
			pointsB, pathingB, _ = strokeTestRead(t, db)
			if failed.Status != "failed" || failed.Error == "" || db.State() != before || !slices.Equal(pointsB, beforePoints) || !bytes.Equal(pathingB, beforePathing) || len(cb.renderTail) != 0 || cb.renderReserved != 0 || cb.renderBlocked {
				t.Fatal("中途失败未整笔回到笔前", failed.Error, db.State(), before)
			}
			for _, side := range []struct {
				c *Controller
				p *sceneimport.Prepared
				d *editdoc.Document
			}{{ca, pa, da}, {cb, pb, db}} {
				if j := strokeTestSubmit(t, side.c, side.p, Command{ID: "redo", DocID: "doc", ExpectedRevision: side.d.State().Revision, Action: "redo"}); j.Status == "failed" {
					t.Fatal(j.Error)
				}
			}
			pointsA, pathingA, historyA = strokeTestRead(t, da)
			pointsB, pathingB, historyB = strokeTestRead(t, db)
			if !slices.Equal(pointsA, pointsB) || !bytes.Equal(pathingA, pathingB) || historyA != historyB || slices.Equal(pointsB, initialPoints) {
				t.Fatal("失败整笔后笔前Redo分支未保留")
			}
		})
	}
}

// 整笔已提交未入尾的stamp delta与渲染尾项同额计入地形实例预算；补交时同锁移入尾，总额不变、不两处重计。
func TestBrushStrokePendingCountsTerrainBudget(t *testing.T) {
	p, d := r11Fixture(t)
	c, start := r12NoiseController(t, p, d)
	start()
	begin := editdoc.BrushBegin{StrokeID: "s", Tool: editdoc.BrushRaise, Size: 2, Shape: editdoc.BrushCircle, RulesID: p.Rules.ID}
	job, err := c.Submit(Command{ID: "s-b", DocID: "doc", ExpectedRevision: d.State().Revision, Action: "brush.begin", BrushBegin: &begin})
	if err != nil {
		t.Fatal(err)
	}
	r12NoiseJob(t, c, job.ID)
	job, err = c.Submit(Command{ID: "s-1", DocID: "doc", ExpectedRevision: d.State().Revision, Action: "brush.stamp", BrushStamp: &editdoc.BrushStamp{StrokeID: "s", Sequence: 1, World: [2]float64{-640, -640}}})
	if err != nil {
		t.Fatal(err)
	}
	r12NoiseJob(t, c, job.ID)
	e := r12NoiseEvent(t, c)
	measure := func() uint64 {
		t.Helper()
		n, err := c.terrainInstanceBytesLocked(c.renderReserved, 0)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	c.mu.Lock()
	if len(c.renderTail) != 1 || c.renderTail[0].delta != e.delta {
		c.mu.Unlock()
		t.Fatal("stamp未进入唯一渲染尾")
	}
	inTail := measure()
	c.renderTail = nil
	empty := measure()
	c.strokePending = []*editdoc.ChangeSet{e.delta}
	pending := measure()
	c.renderReserved, c.strokeFeeding = 1, true
	c.mu.Unlock()
	if pending != inTail || pending <= empty {
		t.Fatal("待交delta未与渲染尾同额计入预算", empty, pending, inTail)
	}
	c.queueRenderDelta(e.job, e.generation, e.delta, true)
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.strokePending) != 0 || len(c.renderTail) != 1 || c.renderTail[0].delta != e.delta || c.renderBlocked || measure() != inTail {
		t.Fatal("待交delta移入渲染尾时重计或遗漏", len(c.strokePending), len(c.renderTail), c.renderBlocked)
	}
}
