package app

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
)

func TestAuthorPreviewRuntimeSeparation(t *testing.T) {
	ctx := context.Background()
	author := r8AppProcess(t)
	owner, err := NewProcessRuntime(author)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.Close(); err != nil {
			t.Error(err)
		}
	})
	preview := owner.random
	if owner.authorRandom != author || preview == author || r8AppPeek(t, author) != 41 || r8AppPeek(t, preview) != 41 {
		t.Fatal("运行时未从作者已提交状态取得独立预览流")
	}

	fxPrepared := r13EffectPrepared(t, "doc", false, false)
	fx, err := owner.installEffects(ctx, fxPrepared, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if fx != nil {
			if err := owner.retireEffects(ctx, fx); err != nil {
				t.Error(err)
			}
		}
	})
	clock, view := r13EffectClock(t, fxPrepared), r13EffectView(t)
	frame, _, err := owner.publishEffects(ctx, fx, clock, view, time.Unix(100, 0))
	// R13单PRE2原型和实例各抽两词，seed 1的第五词为19169。
	if err != nil || frame.PRE2.EmitterCount() != 1 || r8AppPeek(t, preview) != 19169 || r8AppPeek(t, author) != 41 {
		t.Fatal("实际FX构造或发布跨写了作者流", err)
	}

	project := t.TempDir()
	options := Options{ProjectDir: project, WorkDir: filepath.Join(project, "tmp", "author-preview"), Random: author, Runtime: owner}
	wrong := options
	wrong.Random = preview
	if bad, err := New(ctx, wrong); err == nil || err.Error() != "逻辑owner与作者Process身份不同" {
		if bad != nil {
			_ = bad.Close()
		}
		t.Fatal("控制器接受了错误的作者Process绑定", err)
	}
	controller, err := New(ctx, options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := controller.Close(); err != nil {
			t.Error(err)
		}
	}()
	prepared := r8AppPrepared(t, 7)
	doc := r8AppOpen(t, controller, prepared, func(editdoc.TerrainIntent) error { return nil })
	controller.mu.Lock()
	controller.doc, controller.prepared, controller.generation = doc, prepared, 1
	controller.mu.Unlock()
	before := doc.State()

	held := r13EffectPrepared(t, "预览在途候选", false, false)
	rejected := errors.New("测试拒绝预览候选")
	entered, release, exited := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var heldErr error
	go func() {
		defer close(exited)
		// shore_runtime.go的冷安装回调在FX FIFO与真实随机事务结束前执行。
		_, heldErr = owner.installEffects(ctx, held, nil, func(*effectDocument, func()) error {
			close(entered)
			<-release
			return rejected
		})
	}()
	finishFX := sync.OnceFunc(func() { close(release); <-exited })
	defer finishFX()
	const guard = 5 * time.Second
	select {
	case <-entered:
	case <-exited:
		t.Fatal("合法FX候选未到真实随机事务", heldErr)
	case <-time.After(guard):
		t.Fatal("FX占用事件未进入")
	}

	begin := editdoc.BrushBegin{StrokeID: "分离随机", Tool: editdoc.BrushBlight, Size: 1, Shape: editdoc.BrushSquare, RulesID: prepared.Rules.ID}
	job, err := controller.Submit(Command{ID: "分流笔刷开始", DocID: before.DocID, ExpectedRevision: before.Revision, Action: "brush.begin", BrushBegin: &begin})
	if err != nil {
		t.Fatal(err)
	}
	if result := r8WaitJob(t, controller, job.ID, func(j Job) bool { return j.Status == "completed" || j.Status == "failed" }); result.Status != "completed" {
		t.Fatal("预览事务占用时作者无法开始笔刷", result)
	}
	stamp := editdoc.BrushStamp{StrokeID: begin.StrokeID, Sequence: 1, World: [2]float64{3 * 128, 3 * 128}}
	job, err = controller.Submit(Command{ID: "分流笔刷盖印", DocID: before.DocID, ExpectedRevision: before.Revision, Action: "brush.stamp", BrushStamp: &stamp})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case tail := <-controller.events:
		job, _ = controller.Job(job.ID)
		if tail.delta == nil || tail.delta.Revision != before.Revision+1 || len(tail.delta.Points) == 0 || doc.State().Revision != before.Revision+1 || job.Status != "author_committed" || job.AuthorCommittedUTC.IsZero() || job.Receipt != nil || !job.PresentedUTC.IsZero() || !job.CompletedUTC.IsZero() {
			t.Fatal("作者未提交完整地形尾或提前冒作已呈现", job)
		}
	case <-time.After(guard):
		t.Fatal("FX事务释放前未收到真实作者提交")
	}
	finishFX()
	authorWord := r8AppPeek(t, author)
	if !errors.Is(heldErr, rejected) || authorWord == 41 || r8AppPeek(t, preview) != 19169 {
		t.Fatal("作者随机提交与预览回滚未各自独立", heldErr)
	}

	again, err := NewProcessRuntime(author)
	if err != nil || again != owner || again.random != preview {
		t.Fatal("同作者Process复用时重建预览流", err)
	}
	warm, err := owner.installEffects(ctx, fxPrepared, fx, nil)
	if err != nil || warm != fx || r8AppPeek(t, preview) != 19169 || r8AppPeek(t, author) != authorWord {
		t.Fatal("暖恢复重置了作者或预览流", err)
	}
	if _, err := newProcessRuntimeWithTicks(author, &ribbonTickSource{read: func() (uint32, error) { return 1, nil }}); err == nil || err.Error() != "同Process不能更换受信时钟来源" {
		t.Fatal("复用接受了不同的可信时钟", err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	called := false
	apply := func() error { called = true; return nil }
	if err := owner.runAuthor(canceled, apply); !errors.Is(err, context.Canceled) || called {
		t.Fatal("取消后进入了作者闭包", err)
	}
	if err := controller.Close(); err != nil {
		t.Fatal(err)
	}
	if err := owner.retireEffects(ctx, fx); err != nil {
		t.Fatal(err)
	}
	fx = nil
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	if err := owner.runAuthor(nil, apply); err == nil || err.Error() != "进程逻辑owner已结束" || called {
		t.Fatal("关闭后进入了作者闭包", err)
	}
	if _, err := NewProcessRuntime(author); err == nil || err.Error() != "进程逻辑owner已结束，不能借旧Process重置aux" {
		t.Fatal("关闭后以旧作者Process重建了预览", err)
	}
}
