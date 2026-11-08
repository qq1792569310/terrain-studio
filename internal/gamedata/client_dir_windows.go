package gamedata

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func registeredClientDirs() []string {
	return collectRegisteredClientDirs(readClientRegistryValue)
}

func collectRegisteredClientDirs(read func(registry.Key, uint32, string) (string, uint32, error)) []string {
	var dirs []string
	for _, names := range [][]string{{"InstallPath", "InstallPathX"}, {"Program", "ProgramX"}} {
		for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
			for _, view := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
				for _, name := range names {
					value, kind, err := read(hive, view, name)
					if err != nil {
						continue
					}
					if kind == registry.EXPAND_SZ {
						value, err = registry.ExpandString(value)
						if err != nil {
							continue
						}
					}
					value = strings.Trim(strings.TrimSpace(value), `"`)
					if !filepath.IsAbs(value) || strings.ContainsAny(value, "\"\x00") {
						continue
					}
					if name == "Program" || name == "ProgramX" {
						if !strings.EqualFold(filepath.Ext(value), ".exe") {
							continue
						}
						value = filepath.Dir(value)
					}
					dirs = append(dirs, value)
				}
			}
		}
	}
	return dirs
}

func readClientRegistryValue(hive registry.Key, view uint32, name string) (string, uint32, error) {
	// 两个注册表视图各自只读打开，不拼接 WOW6432Node。
	key, err := registry.OpenKey(hive, `Software\Blizzard Entertainment\Warcraft III`, registry.QUERY_VALUE|view)
	if err != nil {
		return "", 0, err
	}
	defer key.Close()
	return key.GetStringValue(name)
}
