package kkwerand

import (
	"errors"
	"testing"
	"time"
)

func TestProcessForkIsolation(t *testing.T) {
	for _, empty := range []*Process{nil, {}} {
		if fork, err := empty.Fork(); fork != nil || !errors.Is(err, ErrUninitialized) {
			t.Fatalf("未就绪的流可分叉：%v", err)
		}
	}

	calls := 0
	parent, err := NewProcess(func() (uint32, error) {
		calls++
		return 1, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	author, err := parent.Begin()
	if err != nil {
		t.Fatal(err)
	}

	started, done := make(chan struct{}), make(chan struct{})
	var child *Process
	var forkErr error
	go func() {
		close(started)
		child, forkErr = parent.Fork()
		close(done)
	}()
	defer func() {
		author.Abort()
		<-done
	}()
	<-started
	if got, err := author.Next15(); err != nil || got != 41 {
		t.Fatalf("作者首词=%d，期望41：%v", got, err)
	}
	select {
	case <-done:
		t.Fatal("Fork在作者事务结束前返回")
	case <-time.After(20 * time.Millisecond):
	}
	author.Commit()
	<-done
	if forkErr != nil || !child.Ready() || child == parent {
		t.Fatalf("Fork未返回独立的就绪流：%v", forkErr)
	}
	if got := peek(t, child); got != 18467 {
		t.Fatalf("预览首词=%d，期望作者提交后的18467", got)
	}

	preview, err := child.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer preview.Abort()
	if got, err := preview.Next15(); err != nil || got != 18467 {
		t.Fatalf("预览取消后首词=%d，期望18467：%v", got, err)
	}
	preview.Commit()
	if got := peek(t, child); got != 6334 {
		t.Fatalf("预览提交后下一词=%d，期望6334", got)
	}
	if got := peek(t, parent); got != 18467 {
		t.Fatalf("预览提交后作者下一词=%d，期望18467", got)
	}
	if calls != 1 {
		t.Fatalf("启动随机来源调用%d次，期望1次", calls)
	}
}
