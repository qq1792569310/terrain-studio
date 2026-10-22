//go:build !windows

package pathidentity

import "path/filepath"

func resolveExisting(path string) (string, error) { return filepath.EvalSymlinks(path) }
func normalize(path string) string                { return filepath.Clean(path) }
