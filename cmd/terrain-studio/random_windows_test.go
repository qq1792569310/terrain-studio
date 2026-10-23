package main

import (
	"errors"
	"flag"
	"io"
	"os"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type r8TickProcedure struct {
	value          uintptr
	findErr, stale error
	finds, calls   int
}

func (p *r8TickProcedure) Find() error { p.finds++; return p.findErr }
func (p *r8TickProcedure) Call(...uintptr) (uintptr, uintptr, error) {
	p.calls++
	return p.value, 0, p.stale
}

func TestR8ProcessBootstrapUsesOneClockBeforeWorkers(t *testing.T) {
	for _, value := range []uintptr{0, 0xffffffff, 1} {
		p := &r8TickProcedure{value: value, stale: errors.New("残留lastError")}
		got, err := tickCountDWORD(p)
		if err != nil || got != uint32(value) || p.finds != 1 || p.calls != 1 {
			t.Fatal("DWORD零／回绕被误当失败或重复采样", got, err)
		}
	}
	cause := errors.New("入口查找失败")
	bad := &r8TickProcedure{findErr: cause}
	if _, err := tickCountDWORD(bad); !errors.Is(err, cause) || bad.calls != 0 {
		t.Fatal("查找失败仍调用或吞错", err)
	}
	previous := editorSeedSource
	defer func() { editorSeedSource = previous }()
	calls := 0
	editorSeedSource = func() (uint32, error) { calls++; return 0, nil }
	p, err := newEditorProcessRandom()
	if err != nil || !p.Ready() || calls != 1 {
		t.Fatal("启动没有唯一初始化", err)
	}
	for n := 0; n < 2; n++ {
		tx, err := p.Begin()
		if err != nil {
			t.Fatal(err)
		}
		_, _ = tx.Next15()
		tx.Commit()
	}
	if calls != 1 {
		t.Fatal("使用流重新采样启动时钟")
	}
	editorSeedSource = func() (uint32, error) { return 0, cause }
	if _, err := newEditorProcessRandom(); !errors.Is(err, cause) || !errors.Is(err, kkwerand.ErrSeedSource) {
		t.Fatal("错误来源回退seed1", err)
	}
	// 真run版本分支不得碰随机来源、项目目录、worker或观察服务。
	oldFlags, oldArgs, oldOut := flag.CommandLine, os.Args, os.Stdout
	defer func() { flag.CommandLine, os.Args, os.Stdout = oldFlags, oldArgs, oldOut }()
	flag.CommandLine = flag.NewFlagSet("r8-version", flag.ContinueOnError)
	flag.CommandLine.SetOutput(io.Discard)
	os.Args = []string{"terrain-studio", "--version"}
	f, err := os.CreateTemp(t.TempDir(), "version-*")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	os.Stdout = f
	calls = 0
	editorSeedSource = func() (uint32, error) { calls++; return 0, cause }
	if err := run(); err != nil || calls != 0 {
		t.Fatal("版本路径启动了资源或随机", err, calls)
	}
}
