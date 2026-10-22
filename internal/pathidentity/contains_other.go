//go:build !windows

package pathidentity

import "path/filepath"

func directoryContainsCanonical(root, target string) (bool, error) {
	relative, err := filepath.Rel(root, target)
	if err != nil {
		return false, err
	}
	return filepath.IsLocal(relative), nil
}
