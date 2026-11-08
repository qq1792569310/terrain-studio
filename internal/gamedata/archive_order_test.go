package gamedata

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestClientArchiveOrderAndExtraFallback(t *testing.T) {
	dir := t.TempDir()
	order := []string{"War3Patch.MPQ", "war3xlocal.mpq", "War3x.mpq", "war3.mpq", "alpha.mpq", "Zeta.MPQ"}
	members := []string{"patch.txt", "local.txt", "expansion.txt", "base.txt", "extra.txt", "last.txt"}
	// 每个成员由对应归档首次提供，其后的同名数据用于检验选源优先序。
	paths := make([]string, len(order))
	for i, archive := range order {
		paths[i] = filepath.Join(dir, archive)
		files := make(map[string][]byte)
		for _, member := range members[:i+1] {
			files[member] = []byte(archive)
		}
		writeClientMPQ(t, paths[i], files)
	}
	nested := filepath.Join(dir, "嵌套.MPQ")
	if err := os.Mkdir(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "bad.mpq"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	client, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	if got := client.Paths(); !slices.Equal(got, paths) || client.Dir != dir || client.Files() != len(paths) {
		t.Fatalf("实际客户端目录=%q，归档=%q，期望=%q", client.Dir, got, paths)
	}
	for i, member := range members {
		data, source, err := client.ReadSource(member)
		if err != nil || string(data) != order[i] || source != paths[i] {
			t.Fatalf("读取 %q 的数据=%q、来源=%q、错误=%v，期望来源=%q", member, data, source, err, paths[i])
		}
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := client.HasSource(members[len(members)-1]); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("关闭后仍可查询额外归档，错误=%v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.mpq"), []byte("invalid archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	invalid, err := Open(dir)
	if invalid != nil {
		invalid.Close()
	}
	if invalid != nil || err == nil || !strings.Contains(err.Error(), "broken.mpq") {
		t.Fatalf("坏补充归档应报告来源，错误=%v", err)
	}
}
