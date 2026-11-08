package gamedata

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const mapClientSearchLimit = 8

// ResolveClientDir 优先使用显式目录或会话已选目录。仅在两者为空时查找经典客户端。
func ResolveClientDir(mapPath, explicit, session string) string {
	if explicit != "" {
		return explicit
	}
	if session != "" {
		return session
	}
	return findClientDir(mapPath, registeredClientDirs())
}

func findClientDir(mapPath string, candidates []string) string {
	// 地图所在目录计为第一级。只检查有限祖目录，不进入任何子目录。
	if abs, err := filepath.Abs(mapPath); mapPath != "" && err == nil {
		dir := filepath.Dir(abs)
		for range mapClientSearchLimit {
			candidates = append(candidates, dir)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	for _, variable := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if base := os.Getenv(variable); filepath.IsAbs(base) {
			candidates = append(candidates, filepath.Join(base, "Warcraft III"), filepath.Join(base, "Warcraft III Frozen Throne"))
		}
	}
	seen := make(map[string]struct{}, len(candidates))
	for _, dir := range candidates {
		if !filepath.IsAbs(dir) || strings.ContainsRune(dir, 0) {
			continue
		}
		dir = filepath.Clean(dir)
		key := dir
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		if info, err := os.Stat(filepath.Join(dir, baseArchiveName)); err == nil && info.Mode().IsRegular() {
			return dir
		}
	}
	return ""
}
