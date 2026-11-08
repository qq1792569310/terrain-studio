package gamedata

import (
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestClientRegistryCandidateOrderAndExpansion(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TERRAIN_STUDIO_CLIENT_TEST_ROOT", root)
	values := []struct {
		hive        registry.Key
		view        uint32
		name, value string
		kind        uint32
	}{
		{registry.CURRENT_USER, registry.WOW64_32KEY, "Program", filepath.Join(root, "用户程序", "War3.EXE"), registry.SZ},
		{registry.LOCAL_MACHINE, registry.WOW64_64KEY, "InstallPath", filepath.Join(root, "机器目录"), registry.SZ},
		{registry.CURRENT_USER, registry.WOW64_64KEY, "InstallPathX", filepath.Join(root, "用户目录64"), registry.SZ},
		{registry.CURRENT_USER, registry.WOW64_32KEY, "InstallPath", ` "%TERRAIN_STUDIO_CLIENT_TEST_ROOT%\用户目录32" `, registry.EXPAND_SZ},
		{registry.CURRENT_USER, registry.WOW64_32KEY, "ProgramX", filepath.Join(root, "War3.exe") + " -参数", registry.SZ},
		{registry.LOCAL_MACHINE, registry.WOW64_32KEY, "InstallPath", `相对\目录`, registry.SZ},
		{registry.LOCAL_MACHINE, registry.WOW64_32KEY, "ProgramX", `"%TERRAIN_STUDIO_CLIENT_TEST_ROOT%\机器程序\Frozen Throne.exe"`, registry.EXPAND_SZ},
	}
	got := collectRegisteredClientDirs(func(hive registry.Key, view uint32, name string) (string, uint32, error) {
		for _, v := range values {
			if v.hive == hive && v.view == view && v.name == name {
				return v.value, v.kind, nil
			}
		}
		return "", 0, registry.ErrNotExist
	})
	want := []string{
		filepath.Join(root, "用户目录32"),
		filepath.Join(root, "用户目录64"),
		filepath.Join(root, "机器目录"),
		filepath.Join(root, "用户程序"),
		filepath.Join(root, "机器程序"),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("注册表候选=%q，期望=%q", got, want)
	}
}
