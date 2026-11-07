package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
)

func TestModelFrameResultOwnerAcknowledgement(t *testing.T) {
	ctx := context.Background()
	owner, tick := r36HostOwner(t)
	p := r13EffectPrepared(t, "宿主模型结果确认", false, false)
	doc, clock, older := r36HostInstall(t, owner, tick, p)
	retired := false
	t.Cleanup(func() {
		if !retired {
			if err := owner.retireEffects(ctx, doc); err != nil {
				t.Error(err)
			}
		}
	})
	paused := true
	if !r36HostControl(t, clock, PlaybackControl{Paused: &paused}) {
		t.Fatal("夹具没有产生新播放控制版本")
	}
	input := r36HostStep(t, owner, tick, doc, clock, 1)
	// ribbon_runtime.go的bundle是宿主重送状态，冻结快照仍由实际发布提供。
	bundle := doc.lastBundle
	if bundle == nil || bundle.pending || input.PRE2 == nil || input.SampleSerial <= older.SampleSerial || input.SimulationRevision <= older.SimulationRevision {
		t.Fatal("夹具没有形成可确认的新版发布")
	}
	frozen := input.PRE2.Info()

	entered, release, exited := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var workerErr error
	go func() {
		defer close(exited)
		workerErr = owner.run(ctx, func() error {
			close(entered)
			<-release
			return nil
		})
	}()
	releaseFIFO := sync.OnceFunc(func() { close(release) })
	finishWorker := func() {
		releaseFIFO()
		<-exited
	}
	defer finishWorker()
	const guard = 5 * time.Second
	select {
	case <-entered:
	case <-exited:
		t.Fatal("后台事件未取得实际FIFO票", workerErr)
	case <-time.After(guard):
		t.Fatal("后台事件未进入FIFO")
	}

	// 主测试只在本次确认返回后读pending，后台事件只占FIFO。
	confirm := func(callCtx context.Context, frame render.ModelFrameInput, prepareErr, wantErr error, pending bool) {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- owner.modelFrameResult(callCtx, doc, frame, prepareErr) }()
		select {
		case err := <-done:
			if !errors.Is(err, wantErr) || bundle.pending != pending {
				t.Fatal("宿主确认结果或重送标记不符", err, bundle.pending)
			}
		case <-time.After(guard):
			// 仅防止回退到FIFO排队时死等，退出前让双方都收口。
			finishWorker()
			<-done
			t.Fatal("宿主确认未在释放FIFO前返回")
		}
	}
	confirm(ctx, input, render.ErrConflict, nil, true)
	stale := input
	stale.SampleSerial = older.SampleSerial
	confirm(ctx, stale, nil, nil, true)
	stale = input
	stale.SimulationRevision = older.SimulationRevision
	confirm(ctx, stale, nil, nil, true)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	confirm(canceled, input, nil, context.Canceled, true)
	confirm(nil, input, nil, nil, false)
	if doc.lastBundle != bundle || bundle.input.PRE2 != input.PRE2 || bundle.input.PRE2.Info() != frozen {
		t.Fatal("确认替换了已发布bundle或改写冻结快照")
	}

	finishWorker()
	if workerErr != nil {
		t.Fatal(workerErr)
	}
	if err := owner.retireEffects(ctx, doc); err != nil {
		t.Fatal(err)
	}
	retired = true
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	if err := owner.modelFrameResult(ctx, doc, input, render.ErrConflict); err == nil || err.Error() != "进程逻辑owner已结束" || bundle.pending {
		t.Fatal("关闭后未保留原错误或改写重送标记", err)
	}
	if err := owner.modelFrameResult(canceled, doc, input, render.ErrConflict); !errors.Is(err, context.Canceled) || bundle.pending {
		t.Fatal("取消与关闭同时发生时未保留原检查顺序", err)
	}
	var absent *ProcessRuntime
	if err := absent.modelFrameResult(canceled, doc, input, render.ErrConflict); err != nil || !bundle.pending {
		t.Fatal("nil runtime未沿原语义直接确认", err)
	}
}
