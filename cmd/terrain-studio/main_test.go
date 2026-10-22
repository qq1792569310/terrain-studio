package main

import (
	"path/filepath"
	"testing"
)

func TestProjectRootDevelopmentPortableAndExplicit(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "project")
	exe := filepath.Join(repo, "bin", "0.1.0", "studio.exe")
	got, err := chooseProjectRoot("", exe, root, func(p string) bool { return p == repo })
	if err != nil || got != repo {
		t.Fatalf("开发根：%s %v", got, err)
	}
	got, err = chooseProjectRoot("", exe, root, func(string) bool { return false })
	if err != nil || got != filepath.Dir(exe) {
		t.Fatalf("独立单EXE依赖源码：%s %v", got, err)
	}
	explicit := filepath.Join(root, "独立 工作根")
	got, err = chooseProjectRoot(explicit, exe, root, func(string) bool { return false })
	if err != nil || got != explicit {
		t.Fatalf("显式工作根：%s %v", got, err)
	}
	if _, err = chooseProjectRoot("relative", exe, root, func(string) bool { return true }); err == nil {
		t.Fatal("相对工作根未拒绝")
	}
}
