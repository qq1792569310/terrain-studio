// Package pathidentity resolves file-system aliases for save destinations.
// It does not lock other processes or protect against an external path swap.
package pathidentity

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Canonical resolves the existing ancestor and appends any not-yet-created
// suffix. Windows resolves junctions through the final path of a file handle.
func Canonical(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("pathidentity: empty path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	var suffix []string
	for {
		resolved, err := resolveExisting(abs)
		if err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return normalize(resolved), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("pathidentity: resolve %s: %w", abs, err)
		}
		next := filepath.Dir(abs)
		if next == abs {
			return "", fmt.Errorf("pathidentity: no existing ancestor: %w", err)
		}
		suffix = append(suffix, filepath.Base(abs))
		abs = next
	}
}

// Same additionally checks file identity: distinct hard-link names cannot be
// used to overwrite a read-only input or immutable document base.
func Same(a, b string) (bool, error) {
	left, err := Canonical(a)
	if err != nil {
		return false, err
	}
	right, err := Canonical(b)
	if err != nil {
		return false, err
	}
	if left == right {
		return true, nil
	}
	leftInfo, leftErr := os.Stat(a)
	rightInfo, rightErr := os.Stat(b)
	if leftErr != nil && !errors.Is(leftErr, os.ErrNotExist) {
		return false, leftErr
	}
	if rightErr != nil && !errors.Is(rightErr, os.ErrNotExist) {
		return false, rightErr
	}
	return leftErr == nil && rightErr == nil && os.SameFile(leftInfo, rightInfo), nil
}
