//go:build windows

package pathidentity

import (
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-getfinalpathnamebyhandlew
// https://learn.microsoft.com/en-us/windows/win32/fileio/obtaining-a-handle-to-a-directory
func resolveExisting(path string) (string, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	handle, err := windows.CreateFile(name, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(handle)
	buffer := make([]uint16, 512)
	for {
		n, err := windows.GetFinalPathNameByHandle(handle, &buffer[0], uint32(len(buffer)), 0)
		if err != nil {
			return "", err
		}
		if n >= uint32(len(buffer)) {
			if n > 1<<20 {
				return "", fmt.Errorf("pathidentity: final path too long")
			}
			buffer = make([]uint16, int(n)+1)
			continue
		}
		resolved := windows.UTF16ToString(buffer[:n])
		if strings.HasPrefix(resolved, `\\?\UNC\`) {
			resolved = `\\` + resolved[len(`\\?\UNC\`):]
		} else if strings.HasPrefix(resolved, `\\?\`) && len(resolved) >= 6 && resolved[5] == ':' {
			resolved = resolved[len(`\\?\`):]
		}
		return filepath.Clean(resolved), nil
	}
}

func normalize(path string) string { return strings.ToLower(filepath.Clean(path)) }
