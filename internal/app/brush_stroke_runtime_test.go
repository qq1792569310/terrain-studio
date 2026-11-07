package app

import (
	"bytes"
	"context"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
)

type brushStrokePendingContext struct {
	context.Context
	controller      *Controller
	reached, resume chan struct{}
	paused          bool
}

func (ctx *brushStrokePendingContext) Err() error {
	if !ctx.paused {
		// strokePending由worker在有效stamp后同锁登记，用来定位下一步取消检查。
		ctx.controller.mu.RLock()
		hasPending := len(ctx.controller.strokePending) != 0
		ctx.controller.mu.RUnlock()
		if hasPending {
			ctx.paused = true
			close(ctx.reached)
			select {
			case <-ctx.resume:
			case <-ctx.Done():
			}
		}
	}
	return ctx.Context.Err()
}

func TestBrushStrokeRuntimeBatchAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cancel bool
	}{{"commit", false}, {"cancel", true}} {
		t.Run(tc.name, func(t *testing.T) {
			p, d := r11Fixture(t)
			c, start := r12NoiseController(t, p, d)
			fifo, err := NewProcessRuntime(r8AppProcess(t))
			if err != nil {
				t.Fatal(err)
			}
			c.runtime = fifo
			t.Cleanup(func() {
				if err := fifo.Close(); err != nil {
					t.Error(err)
				}
			})
			limit, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			ctx, cancel := context.WithCancel(limit)
			defer cancel()
			checkpoint := &brushStrokePendingContext{Context: ctx, controller: c, reached: make(chan struct{}), resume: make(chan struct{})}

			before := d.State()
			pointsBefore, pathingBefore, _ := strokeTestRead(t, d)
			stroke := editdoc.BrushStroke{Tool: editdoc.BrushNoise, Size: 2, Shape: editdoc.BrushSquare, RulesID: p.Rules.ID,
				Points: []editdoc.BrushStrokePoint{{World: [2]float64{-512, -512}}, {World: [2]float64{-256, -512}}}}
			job, err := c.Submit(Command{ID: "fifo-stroke", DocID: before.DocID, ExpectedRevision: before.Revision, Action: "brush.stroke", BrushStroke: &stroke})
			if err != nil {
				t.Fatal(err)
			}
			// worker启动前仅替换该作业的ctx，取消笔画时仍保留Controller与读方。
			item := <-c.queue
			item.ctx = checkpoint
			c.queue <- item
			start()
			select {
			case <-checkpoint.reached:
			case <-limit.Done():
				t.Fatal("笔画未到首个待交delta之后的取消检查")
			}
			c.mu.RLock()
			held := len(c.strokePending) == 1 && c.renderReserved == 1 && len(c.renderTail) == 0 && !c.strokeFeeding
			c.mu.RUnlock()
			if !held {
				t.Fatal("笔内未保留唯一待交delta和首个渲染槽")
			}
			// next与serving是run在同锁下维护的真实票号，用来确认作者占用及读方入队。
			fifo.mu.Lock()
			next, serving := fifo.next, fifo.serving
			fifo.mu.Unlock()
			if next != 1 || serving != 0 {
				t.Fatal("首点后作者未仍持唯一FIFO票号", next, serving)
			}
			wantRevision := before.Revision
			if !tc.cancel {
				wantRevision += uint64(len(stroke.Points))
			}
			observed := make(chan error, 1)
			go func() {
				observed <- fifo.run(limit, func() error {
					state := d.State()
					terrain, err := d.ReadTerrain(wantRevision, [4]int{0, 0, 16, 16})
					if err != nil {
						return fmt.Errorf("FIFO读方未读到目标revision %w", err)
					}
					if !tc.cancel {
						if state.Revision != wantRevision || !state.CanUndo || state.ActiveStrokeID != "" || slices.Equal(terrain.Points, pointsBefore) {
							return fmt.Errorf("FIFO读方未观察到完整提交 %+v", state)
						}
						return nil
					}
					pathing, err := d.ReadPathing(wantRevision, [4]int{0, 0, 63, 63})
					if err != nil {
						return err
					}
					if state != before || !slices.Equal(terrain.Points, pointsBefore) || !bytes.Equal(pathing.Cells, pathingBefore) {
						return fmt.Errorf("FIFO读方观察到取消后的作者残留 %+v", state)
					}
					return nil
				})
			}()
			for {
				fifo.mu.Lock()
				queued := fifo.next == 2 && fifo.serving == 0
				fifo.mu.Unlock()
				if queued {
					break
				}
				if limit.Err() != nil {
					t.Fatal("FIFO读方未在笔内取得后继票号")
				}
				runtime.Gosched()
			}
			if tc.cancel {
				cancel()
			}
			close(checkpoint.resume)
			select {
			case err := <-observed:
				if err != nil {
					t.Fatal(err)
				}
			case <-limit.Done():
				t.Fatal("FIFO读方未在作者结束后执行")
			}

			wantTail := 0
			if !tc.cancel {
				wantTail = len(stroke.Points)
				for range wantTail {
					r12NoiseEvent(t, c)
				}
			}
			c.cancel()
			select {
			case <-c.done:
			case <-limit.Done():
				t.Fatal("笔画作业未完成收尾")
			}
			job, _ = c.Job(job.ID)
			if tc.cancel {
				if job.Status != "failed" || job.Error != context.Canceled.Error() || !job.AuthorCommittedUTC.IsZero() {
					t.Fatal("中途取消未作为作者失败结束", job)
				}
			} else if job.Status != "author_committed" || job.Revision != wantRevision || job.Brush == nil || !job.Brush.Ended {
				t.Fatal("提交后未按原语义等待新帧", job)
			}
			// worker退出后核对同体尾和剩余占用，避免与尾交付并发读取。
			if len(c.strokePending) != 0 || c.renderReserved != 0 || len(c.renderTail) != wantTail || c.strokeFeeding || c.renderBlocked || len(c.events) != 0 {
				t.Fatal("笔画收尾遗留待交delta、渲染预留或额外事件")
			}
			fifo.mu.Lock()
			next, serving = fifo.next, fifo.serving
			fifo.mu.Unlock()
			if next != 2 || serving != next {
				t.Fatal("整笔作者和读方之外出现额外FIFO事件", next, serving)
			}
		})
	}
}
