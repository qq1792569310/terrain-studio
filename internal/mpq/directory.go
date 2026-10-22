package mpq

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"terrainstudiokaijuv3/internal/stormlib"
)

// DirectorySnapshot 保存一次只读归档的完整枚举，用于同次操作的保存阶段。
// 内容不向调用方暴露；源文件身份、大小、修改时间或归档状态变化后自动回退重新枚举。
type DirectorySnapshot struct {
	path    string
	info    os.FileInfo
	names   []string
	owner   *stormArchive
	version uint64
}

// 调用方已持有归档锁；只记录实际打开成功的名称。
// 用公开文件索引确认名称恢复到了缓存中的匿名成员，普通读取不会使目录失效。
func (a *stormArchive) rememberDirectoryName(name string, file stormlib.Handle) {
	if stormlib.IsSyntheticName(name) {
		return
	}
	if a.knownNames == nil {
		a.knownNames = make(map[string]struct{})
	}
	if _, exists := a.knownNames[name]; exists {
		return
	}
	a.knownNames[name] = struct{}{}
	if !a.enumerated || len(a.anonymousIndices) == 0 {
		return
	}
	index, err := a.lib.FileIndex(file)
	if err == nil {
		if _, anonymous := a.anonymousIndices[index]; anonymous {
			a.enumerated = false
		}
	}
}

// 匿名名称包含 StormLib 的文件表索引；只在枚举完成时建立索引集合。
// 之后每次读取最多进行一次定长元数据查询，避免扫描整个名称数组。
func (a *stormArchive) cacheDirectory(names []string) {
	a.names, a.enumerated, a.anonymousIndices = names, true, nil
	for _, name := range names {
		if !stormlib.IsSyntheticName(name) {
			continue
		}
		index, err := strconv.ParseUint(name[4:12], 10, 32)
		if err != nil {
			continue
		}
		if a.anonymousIndices == nil {
			a.anonymousIndices = make(map[uint32]struct{})
		}
		a.anonymousIndices[uint32(index)] = struct{}{}
	}
}

// CaptureDirectory 从只读 StormLib 归档取得完整目录快照，包括内部文件和匿名文件。
// 可写归档或其他实现没有可靠的磁盘状态保证，因此不生成可复用快照。
// 枚举期间文件变化时返回空快照，让保存阶段重新枚举；读取错误仍正常报告。
func CaptureDirectory(a Archive) (*DirectorySnapshot, error) {
	owner, ok := a.(*stormArchive)
	if !ok || owner == nil {
		return nil, nil
	}
	owner.mu.Lock()
	readOnly, closed, version := owner.readOnly, owner.closed, owner.directoryVersion
	owner.mu.Unlock()
	if closed {
		return nil, os.ErrClosed
	}
	if !readOnly {
		return nil, nil
	}
	path, err := filepath.Abs(a.Path())
	if err != nil {
		return nil, fmt.Errorf("mpq: 取得目录快照路径: %w", err)
	}
	before, err := directoryFileInfo(path)
	if err != nil {
		return nil, fmt.Errorf("mpq: 取得目录快照文件信息: %w", err)
	}
	names, err := a.Enumerate()
	if err != nil {
		return nil, err
	}
	after, err := directoryFileInfo(path)
	if err != nil {
		return nil, fmt.Errorf("mpq: 验证目录快照文件信息: %w", err)
	}
	directory := &DirectorySnapshot{
		path: path, info: before, names: slices.Clone(names), owner: owner, version: version,
	}
	if !sameDirectoryFile(before, after) || !directory.ownerUnchanged() {
		return nil, nil
	}
	return directory, nil
}

// 使用打开的文件句柄取得身份，避免 Windows 的 os.Stat 延迟查询身份时误认已替换文件。
func directoryFileInfo(path string) (os.FileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.Stat()
}

func sameDirectoryFile(a, b os.FileInfo) bool {
	return a != nil && b != nil && a.Mode().IsRegular() && b.Mode().IsRegular() &&
		os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func (d *DirectorySnapshot) ownerUnchanged() bool {
	if d == nil || d.owner == nil {
		return false
	}
	d.owner.mu.Lock()
	defer d.owner.mu.Unlock()
	// 只读句柄关闭后快照仍可用于同次保存；CAME 临时副本删除后由路径校验拒绝。
	return d.owner.readOnly && d.owner.directoryVersion == d.version
}

func (d *DirectorySnapshot) matches(path string) bool {
	if !d.ownerUnchanged() {
		return false
	}
	absolute, err := filepath.Abs(path)
	if err != nil || absolute != d.path {
		return false
	}
	current, err := directoryFileInfo(absolute)
	return err == nil && sameDirectoryFile(d.info, current)
}

func directoryForSave(a Archive, source string, d *DirectorySnapshot, matchedBeforeCopy bool) ([]string, error) {
	if matchedBeforeCopy && d.matches(source) {
		return slices.Clone(d.names), nil
	}
	return a.Enumerate()
}
