//go:build windows

package pathidentity

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type directoryID struct {
	volume uint64
	file   [16]byte
}

type directoryRecord struct {
	id                 directoryID
	directory, reparse bool
}

type directoryEntry struct {
	name               string
	directory, reparse bool
}

type directoryIdentityFS struct {
	probe func(string) (directoryRecord, error)
	list  func(string, string, directoryID, directoryID, int) ([]directoryEntry, error)
}

type directoryIdentityLimits struct {
	ancestors, directories, entries, depth int
}

var directoryGuardLimits = directoryIdentityLimits{ancestors: 256, directories: 256, entries: 4096, depth: 64}

// DirectoryIdentityBudget 由同次用户路径核查独占，限制多个已登记槽的总身份读取量。
type DirectoryIdentityBudget struct {
	probes, entries int
}

func NewDirectoryIdentityBudget() *DirectoryIdentityBudget {
	return &DirectoryIdentityBudget{probes: 512, entries: 4096}
}

func DirectoryContainsWithBudget(root, target string, budget *DirectoryIdentityBudget) (bool, error) {
	canonicalRoot, err := Canonical(root)
	if err != nil {
		return false, err
	}
	canonicalTarget, err := Canonical(target)
	if err != nil {
		return false, err
	}
	return directoryContainsCanonicalWithBudget(canonicalRoot, canonicalTarget, budget)
}

func directoryContainsCanonical(root, target string) (bool, error) {
	return directoryContainsCanonicalWithBudget(root, target, NewDirectoryIdentityBudget())
}

func directoryContainsCanonicalWithBudget(root, target string, budget *DirectoryIdentityBudget) (bool, error) {
	rootVolume, targetVolume := filepath.VolumeName(root), filepath.VolumeName(target)
	localRoot := len(rootVolume) == 2 && rootVolume[1] == ':'
	localTarget := len(targetVolume) == 2 && targetVolume[1] == ':'
	if localRoot && localTarget && !strings.EqualFold(rootVolume, targetVolume) {
		return false, nil
	}
	relative, relativeErr := filepath.Rel(root, target)
	if relativeErr == nil && filepath.IsLocal(relative) {
		return true, nil
	}
	if localRoot && localTarget {
		return false, relativeErr
	}
	fs := directoryIdentityFS{probe: probeDirectoryIdentity, list: listOwnedDirectory}
	fs = budgetDirectoryIdentityFS(fs, budget)
	contained, err := directoryContainsByIdentity(root, target, fs, directoryGuardLimits)
	if err != nil {
		return false, fmt.Errorf("无法核实用户路径与临时缓存的目录身份，保留文件：%w", err)
	}
	return contained, nil
}

func budgetDirectoryIdentityFS(fs directoryIdentityFS, budget *DirectoryIdentityBudget) directoryIdentityFS {
	return directoryIdentityFS{
		probe: func(path string) (directoryRecord, error) {
			if budget == nil || budget.probes <= 0 {
				return directoryRecord{}, fmt.Errorf("本次用户路径的目录身份读取超过总上限")
			}
			budget.probes--
			return fs.probe(path)
		},
		list: func(root, relative string, rootID, expectedID directoryID, remaining int) ([]directoryEntry, error) {
			if budget == nil {
				return nil, fmt.Errorf("缺少用户路径核查总预算")
			}
			entries, err := fs.list(root, relative, rootID, expectedID, min(remaining, budget.entries))
			if len(entries) > budget.entries {
				return nil, fmt.Errorf("本次用户路径的自有缓存项目超过总上限")
			}
			budget.entries -= len(entries)
			return entries, err
		},
	}
}

func validDirectoryRecord(record directoryRecord, path string) error {
	if record.reparse || !record.directory || record.id.volume == 0 || record.id.file == [16]byte{} {
		return fmt.Errorf("目录身份不完整或发生重定向：%s", path)
	}
	return nil
}

func closestDirectory(path string, fileAllowed bool, probe func(string) (directoryRecord, error), limit int) (string, []string, directoryRecord, error) {
	var suffix []string
	for count := 0; count < limit; count++ {
		record, err := probe(path)
		if err == nil {
			if record.reparse {
				return "", nil, directoryRecord{}, fmt.Errorf("目录祖先发生重定向：%s", path)
			}
			if record.directory {
				if err := validDirectoryRecord(record, path); err != nil {
					return "", nil, directoryRecord{}, err
				}
				return path, suffix, record, nil
			}
			if !fileAllowed || len(suffix) != 0 {
				return "", nil, directoryRecord{}, fmt.Errorf("路径祖先不是目录：%s", path)
			}
		} else if !os.IsNotExist(err) {
			return "", nil, directoryRecord{}, err
		}
		parent := filepath.Dir(path)
		if parent == path {
			return "", nil, directoryRecord{}, fmt.Errorf("找不到可核实的目录祖先：%s", path)
		}
		suffix = append([]string{filepath.Base(path)}, suffix...)
		path = parent
	}
	return "", nil, directoryRecord{}, fmt.Errorf("目录祖先超过核实上限")
}

func suffixContains(root, target []string) bool {
	if len(root) > len(target) {
		return false
	}
	for index := range root {
		if !strings.EqualFold(root[index], target[index]) {
			return false
		}
	}
	return true
}

func directoryContainsByIdentity(root, target string, fs directoryIdentityFS, limits directoryIdentityLimits) (bool, error) {
	rootAnchor, rootSuffix, rootRecord, err := closestDirectory(root, false, fs.probe, limits.ancestors)
	if err != nil {
		return false, err
	}
	targetAnchor, targetSuffix, targetRecord, err := closestDirectory(target, true, fs.probe, limits.ancestors)
	if err != nil {
		return false, err
	}
	targetIDs := make(map[directoryID]struct{})
	for count := 0; ; count++ {
		if count >= limits.ancestors {
			return false, fmt.Errorf("目标目录祖先超过核实上限")
		}
		if targetRecord.id == rootRecord.id {
			return suffixContains(rootSuffix, targetSuffix), nil
		}
		targetIDs[targetRecord.id] = struct{}{}
		parent := filepath.Dir(targetAnchor)
		if parent == targetAnchor {
			break
		}
		targetSuffix = append([]string{filepath.Base(targetAnchor)}, targetSuffix...)
		targetAnchor = parent
		targetRecord, err = fs.probe(targetAnchor)
		if err != nil {
			return false, err
		}
		if err := validDirectoryRecord(targetRecord, targetAnchor); err != nil {
			return false, err
		}
	}
	// 缺失的scratch不可能已有共享子目录；只有相同现存祖先和后缀才可能命中。
	if len(rootSuffix) != 0 {
		return false, nil
	}
	if rootAnchor != root {
		return false, fmt.Errorf("临时目录祖先状态改变")
	}
	return scanOwnedDirectoryIdentities(root, rootRecord.id, targetIDs, fs, limits)
}

func scanOwnedDirectoryIdentities(root string, rootID directoryID, targets map[directoryID]struct{}, fs directoryIdentityFS, limits directoryIdentityLimits) (bool, error) {
	type pendingDirectory struct {
		relative string
		depth    int
	}
	pending := []pendingDirectory{{relative: "."}}
	seenDirectories, seenEntries := 0, 0
	for len(pending) != 0 {
		current := pending[0]
		pending = pending[1:]
		seenDirectories++
		if seenDirectories > limits.directories || current.depth > limits.depth {
			return false, fmt.Errorf("自有缓存目录超过身份核实上限")
		}
		path := filepath.Join(root, current.relative)
		record, err := fs.probe(path)
		if err != nil {
			return false, err
		}
		if err := validDirectoryRecord(record, path); err != nil {
			return false, err
		}
		if current.relative == "." && record.id != rootID {
			return false, fmt.Errorf("自有缓存根的目录身份已改变")
		}
		if _, ok := targets[record.id]; ok {
			return true, nil
		}
		entries, err := fs.list(root, current.relative, rootID, record.id, limits.entries-seenEntries)
		if err != nil {
			return false, err
		}
		seenEntries += len(entries)
		if seenEntries > limits.entries {
			return false, fmt.Errorf("自有缓存项目超过身份核实上限")
		}
		for _, entry := range entries {
			if entry.reparse || entry.name == "." || entry.name == ".." || filepath.Base(entry.name) != entry.name {
				return false, fmt.Errorf("自有缓存含重定向或未知目录项：%s", entry.name)
			}
			if entry.directory {
				if seenDirectories+len(pending)+1 > limits.directories {
					return false, fmt.Errorf("自有缓存目录超过身份核实上限")
				}
				pending = append(pending, pendingDirectory{relative: filepath.Join(current.relative, entry.name), depth: current.depth + 1})
			}
		}
	}
	return false, nil
}

// 使用128位FileIdInfo，避免64位文件ID在ReFS等文件系统中的截断或静默失败。
func directoryRecordFromHandle(handle windows.Handle) (directoryRecord, error) {
	var basic windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &basic); err != nil {
		return directoryRecord{}, err
	}
	record := directoryRecord{directory: basic.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0, reparse: basic.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0}
	if !record.directory || record.reparse {
		return record, nil
	}
	var identity struct {
		Volume uint64
		File   [16]byte
	}
	if err := windows.GetFileInformationByHandleEx(handle, windows.FileIdInfo, (*byte)(unsafe.Pointer(&identity)), uint32(unsafe.Sizeof(identity))); err != nil {
		return directoryRecord{}, err
	}
	record.id = directoryID{volume: identity.Volume, file: identity.File}
	return record, nil
}

func probeDirectoryIdentity(path string) (directoryRecord, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return directoryRecord{}, err
	}
	handle, err := windows.CreateFile(name, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return directoryRecord{}, &os.PathError{Op: "核实目录身份", Path: path, Err: err}
	}
	defer windows.CloseHandle(handle)
	record, err := directoryRecordFromHandle(handle)
	if err != nil {
		return directoryRecord{}, &os.PathError{Op: "读取目录身份", Path: path, Err: err}
	}
	return record, nil
}

func listOwnedDirectory(root, relative string, rootID, expectedID directoryID, remaining int) ([]directoryEntry, error) {
	if remaining < 0 {
		return nil, fmt.Errorf("自有缓存项目超过身份核实上限")
	}
	boundary, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer boundary.Close()
	anchor, err := boundary.Open(".")
	if err != nil {
		return nil, err
	}
	anchorRecord, identityErr := directoryRecordFromHandle(windows.Handle(anchor.Fd()))
	closeErr := anchor.Close()
	if identityErr != nil {
		return nil, identityErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if err := validDirectoryRecord(anchorRecord, root); err != nil || anchorRecord.id != rootID {
		return nil, fmt.Errorf("自有缓存根身份不能核实：%s (%v)", root, err)
	}
	file, err := boundary.Open(relative)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	actual, err := directoryRecordFromHandle(windows.Handle(file.Fd()))
	if err != nil {
		return nil, err
	}
	if err := validDirectoryRecord(actual, relative); err != nil || actual.id != expectedID {
		return nil, fmt.Errorf("自有缓存子目录身份不能核实：%s (%v)", relative, err)
	}
	var result []directoryEntry
	for {
		entries, err := file.ReadDir(min(64, remaining-len(result)+1))
		if err != nil && err != io.EOF {
			return nil, err
		}
		if len(result)+len(entries) > remaining {
			return nil, fmt.Errorf("自有缓存项目超过身份核实上限")
		}
		for _, entry := range entries {
			info, err := boundary.Lstat(filepath.Join(relative, entry.Name()))
			if err != nil {
				return nil, err
			}
			redirected := info.Mode()&os.ModeSymlink != 0
			if attributes, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
				redirected = redirected || attributes.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
			}
			result = append(result, directoryEntry{name: entry.Name(), directory: info.IsDir(), reparse: redirected})
		}
		if err == io.EOF {
			return result, nil
		}
		if len(entries) == 0 {
			return nil, fmt.Errorf("自有缓存目录枚举没有推进")
		}
	}
}
