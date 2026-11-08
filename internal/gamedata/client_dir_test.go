package gamedata

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClientDirPrecedenceAndAncestorLimit(t *testing.T) {
	programFiles := t.TempDir()
	t.Setenv("ProgramFiles", programFiles)
	t.Setenv("ProgramFiles(x86)", "")
	t.Setenv("ProgramW6432", "")
	common := filepath.Join(programFiles, "Warcraft III Frozen Throne")
	root := t.TempDir()
	ancestor := filepath.Join(root, "a")
	mapPath := filepath.Join(ancestor, "b", "c", "d", "e", "f", "g", "h", "test.w3x")
	registered := t.TempDir()

	writeBase := func(dir string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, baseArchiveName), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeBase(common)
	writeBase(root)
	writeBase(registered)
	// 根在第九级；探测只要求基础归档存在，真正开图仍会验证归档。
	if got := findClientDir(mapPath, nil); got != common {
		t.Fatalf("常规目录=%q，期望=%q", got, common)
	}
	writeBase(ancestor)
	if got := findClientDir(mapPath, nil); got != ancestor {
		t.Fatalf("地图祖目录=%q，期望=%q", got, ancestor)
	}
	if got := findClientDir(mapPath, []string{filepath.Join(root, "不存在"), registered}); got != registered {
		t.Fatalf("注册表目录=%q，期望=%q", got, registered)
	}
	if got := ResolveClientDir(mapPath, "显式目录", registered); got != "显式目录" {
		t.Fatalf("显式目录被替换为 %q", got)
	}
	if got := ResolveClientDir(mapPath, "", "会话目录"); got != "会话目录" {
		t.Fatalf("会话目录被替换为 %q", got)
	}
}
