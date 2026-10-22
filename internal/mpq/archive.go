package mpq

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"

	"terrainstudiokaijuv3/internal/stormlib"
)

// ErrProtectedReadOnly 表示归档可读，但 StormLib 因结构异常或受保护而拒绝修改。
// 它不表示普通文件系统权限问题、路径缺失或主动请求的只读打开。
var ErrProtectedReadOnly = errors.New("mpq: 归档可读，但因异常或保护结构被 StormLib 强制设为只读")

// Archive 是 MPQ 归档的高层抽象（当前实现走 StormLib，后续可替换纯 Go 实现）。
type Archive interface {
	// Path 返回当前打开的磁盘路径（CAME 修复场景下为临时副本路径）。
	Path() string
	// Has 判断文件是否存在。
	Has(name string) bool
	// Read 全量读取一个文件。
	Read(name string) ([]byte, error)
	// Upsert 创建或覆盖文件（zlib 压缩；已存在时加 REPLACEEXISTING）。
	Upsert(name string, data []byte) error
	// Remove 删除文件。
	Remove(name string) error
	// Enumerate 枚举归档内全部文件名（含 (listfile)/(attributes) 等内部名与合成名）。
	Enumerate() ([]string, error)
	// Flush 把归档修改落盘。
	Flush() error
	// SetMaxFileCount 扩容哈希表槽位数。
	SetMaxFileCount(n uint32) error
	// Close 关闭归档（内部会先 Flush 失败不重试；CAME 临时副本一并清理）。
	Close() error
}

// SuggestMaxFileCount 按原工具公式预估哈希槽位数：
// (existing+added)*1.25+64，下限 4096（StormLib 内部会向上取整到 2 的幂）。
func SuggestMaxFileCount(existing, added int) uint32 {
	n := (existing+added)*5/4 + 64
	if n < 4096 {
		n = 4096
	}
	return uint32(n)
}

// stormArchive 是 Archive 的 StormLib 实现。
type stormArchive struct {
	lib      *stormlib.Lib
	handle   stormlib.Handle
	path     string
	tempPath string // CAME 修复产生的临时副本，Close 时删除
	readOnly bool

	mu               sync.Mutex
	names            []string // Enumerate 缓存
	enumerated       bool
	closed           bool
	directoryVersion uint64                      // 写操作尝试后递增，使之前取得的目录快照失效
	knownNames       map[string]struct{}         // 本句柄成功打开过的名称，补充缺失或不完整的清单
	anonymousIndices map[uint32]struct{}         // 当前目录缓存内尚未恢复真实名称的文件索引
	metadataDisabled bool                        // 特殊打开选项可能改变原生名称解析，不使用元数据快速枚举
	namedLookup      *stormlib.NamedMemberLookup // 按需建立的只读真实名称哈希快照
	namedLookupErr   error
}

// Open 只读打开归档；若检测到 CAME 深度保护头，先修复到临时副本再打开。
func Open(path string) (Archive, error) {
	return openWith(path, stormlib.StreamFlagReadOnly)
}

// OpenWithTemporaryDirectory 将CAME只读修复副本归入调用者拥有的临时目录。
// 目录为空保持独立底层调用的兼容行为，产品加载器始终传入自己的实例目录。
func OpenWithTemporaryDirectory(path, directory string) (Archive, error) {
	return openWithTemporaryDirectory(path, stormlib.StreamFlagReadOnly, directory)
}

// OpenRW 以可写模式打开归档。
func OpenRW(path string) (Archive, error) {
	return openWith(path, 0)
}

func openWith(path string, flags uint32) (Archive, error) {
	return openWithTemporaryDirectory(path, flags, "")
}

func openWithTemporaryDirectory(path string, flags uint32, directory string) (Archive, error) {
	lib, err := stormlib.Default()
	if err != nil {
		return nil, err
	}
	realPath := path
	var tempPath string
	off, ok, err := DetectCAME(path)
	if err != nil {
		return nil, err
	}
	if ok {
		if directory != "" {
			if err := os.MkdirAll(directory, 0o700); err != nil {
				return nil, fmt.Errorf("mpq: 创建实例CAME临时目录: %w", err)
			}
		}
		tmp, terr := os.CreateTemp(directory, "came-*.w3x")
		if terr != nil {
			return nil, fmt.Errorf("mpq: 创建 CAME 修复临时文件: %w", terr)
		}
		tmpName := tmp.Name()
		repairErr := repairCAMEToWriter(path, tmp, off)
		closeErr := tmp.Close()
		if repairErr != nil || closeErr != nil {
			return nil, errors.Join(repairErr, closeErr, removeTemporaryPath(tmpName))
		}
		realPath = tmpName
		tempPath = tmpName
	}
	h, err := lib.OpenArchive(realPath, flags)
	if err != nil {
		return nil, fmt.Errorf("mpq: 打开归档 %s: %w", path, errors.Join(err, removeTemporaryPath(tempPath)))
	}
	if flags&stormlib.StreamFlagReadOnly == 0 {
		if err := checkWritableArchive(lib, h); err != nil {
			closeErr := lib.CloseArchive(h)
			return nil, fmt.Errorf("mpq: 打开可写归档 %s: %w", path, errors.Join(err, closeErr, removeTemporaryPath(tempPath)))
		}
	}
	return &stormArchive{lib: lib, handle: h, path: realPath, tempPath: tempPath, readOnly: flags&stormlib.StreamFlagReadOnly != 0, metadataDisabled: flags & ^stormlib.StreamFlagReadOnly != 0}, nil
}

func checkWritableArchive(lib *stormlib.Lib, h stormlib.Handle) error {
	archiveFlags, err := lib.ArchiveFlags(h)
	if err != nil {
		return fmt.Errorf("查询归档标志: %w", err)
	}
	const protectedFlags = stormlib.MpqFlagReadOnly | stormlib.MpqFlagMalformed
	if archiveFlags&protectedFlags != protectedFlags {
		return nil
	}
	streamFlags, err := lib.StreamFlags(h)
	if err != nil {
		return fmt.Errorf("查询归档文件流标志: %w", err)
	}
	if streamFlags&stormlib.StreamFlagReadOnly == 0 {
		return fmt.Errorf("%w（归档标志 0x%X，文件流标志 0x%X）", ErrProtectedReadOnly, archiveFlags, streamFlags)
	}
	return nil
}

// Create 新建 MPQ 归档（带 (listfile)/(attributes)）。
func Create(path string, maxFileCount uint32) (Archive, error) {
	lib, err := stormlib.Default()
	if err != nil {
		return nil, err
	}
	h, err := lib.CreateArchive(path, stormlib.MpqCreateListfile|stormlib.MpqCreateAttributes, maxFileCount)
	if err != nil {
		return nil, fmt.Errorf("mpq: 创建归档 %s: %w", path, err)
	}
	return &stormArchive{lib: lib, handle: h, path: path}, nil
}

// Path 返回实际打开路径。
func (a *stormArchive) Path() string { return a.path }

// Has 判断文件是否存在。
func (a *stormArchive) Has(name string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || validateFileName(name) != nil {
		return false
	}
	return a.lib.HasFile(a.handle, name)
}

// Read 全量读取文件内容，每次返回独立缓冲。
func (a *stormArchive) Read(name string) ([]byte, error) {
	return a.ReadBuffer(name, nil)
}

// ReadBuffer 全量读取文件，容量足够时复用 buffer，否则分配新缓冲。
// 返回切片长度等于文件长度；后续复用同一缓冲会覆盖先前读取的内容。
// 失败时缓冲内容不作保证。此可选能力不改变 Archive.Read 的独立缓冲语义。
func (a *stormArchive) ReadBuffer(name string, buffer []byte) ([]byte, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return nil, os.ErrClosed
	}
	if err := validateFileName(name); err != nil {
		return nil, err
	}
	fh, err := a.lib.OpenFileEx(a.handle, name, stormlib.SFileOpenFromMpq)
	if err != nil {
		return nil, err
	}
	defer a.lib.CloseFile(fh) //nolint:errcheck
	a.rememberDirectoryName(name, fh)
	size, err := a.lib.GetFileSize(fh)
	if err != nil {
		return nil, err
	}
	if uint64(cap(buffer)) < uint64(size) {
		buffer = make([]byte, size)
	} else {
		buffer = buffer[:size]
	}
	read, err := a.lib.ReadFile(fh, buffer)
	if err != nil {
		return nil, fmt.Errorf("mpq: 读取 %s: %w", name, err)
	}
	if read != size {
		return nil, fmt.Errorf("mpq: 读取 %s: 预期 %d 字节，实际 %d: %w", name, size, read, io.ErrUnexpectedEOF)
	}
	return buffer, nil
}

// Size 只查询文件的未压缩字节数，不读取或解压文件内容。
// 作为可选能力提供给资源去重，不要求其他 Archive 实现支持元数据查询。
func (a *stormArchive) Size(name string) (uint32, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return 0, os.ErrClosed
	}
	if err := validateFileName(name); err != nil {
		return 0, err
	}
	fh, err := a.lib.OpenFileEx(a.handle, name, stormlib.SFileOpenFromMpq)
	if err != nil {
		return 0, err
	}
	a.rememberDirectoryName(name, fh)
	size, sizeErr := a.lib.GetFileSize(fh)
	closeErr := a.lib.CloseFile(fh)
	if err := errors.Join(sizeErr, closeErr); err != nil {
		return 0, fmt.Errorf("mpq: 查询 %s 大小: %w", name, err)
	}
	return size, nil
}

// Upsert 创建或覆盖文件。
// 不存在：CreateFile+WriteFile(ZLIB)+FinishFile；存在：额外加 REPLACEEXISTING。
func (a *stormArchive) Upsert(name string, data []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return os.ErrClosed
	}
	if err := validateFileName(name); err != nil {
		return err
	}
	if uint64(len(data)) > uint64(^uint32(0)) {
		return fmt.Errorf("mpq: 写入 %s: 文件超过支持的 4 GiB 上限", name)
	}
	a.enumerated = false
	a.directoryVersion++
	flags := stormlib.MpqFileCompress
	if a.lib.HasFile(a.handle, name) {
		flags |= stormlib.MpqFileReplaceExisting
	}
	fh, err := a.lib.CreateFile(a.handle, name, 0, uint32(len(data)), 0, flags)
	if err != nil {
		return fmt.Errorf("mpq: 写入 %s: %w", name, err)
	}
	if err := a.lib.WriteFile(fh, data, stormlib.MpqCompressionZlib); err != nil {
		a.lib.FinishFile(fh) //nolint:errcheck —— 失败也要收尾释放写句柄
		return fmt.Errorf("mpq: 写入 %s: %w", name, err)
	}
	if err := a.lib.FinishFile(fh); err != nil {
		return fmt.Errorf("mpq: 收尾 %s: %w", name, err)
	}
	return nil
}

// Remove 删除归档内文件。
func (a *stormArchive) Remove(name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return os.ErrClosed
	}
	if err := validateFileName(name); err != nil {
		return err
	}
	a.enumerated = false
	a.directoryVersion++
	return a.lib.RemoveFile(a.handle, name, 0)
}

// Enumerate 枚举全部文件名（结果缓存；写入、删除或恢复匿名成员名称后失效）。
func (a *stormArchive) Enumerate() ([]string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return nil, os.ErrClosed
	}
	if a.enumerated {
		return slices.Clone(a.names), nil
	}
	if a.directoryVersion == 0 && !a.metadataDisabled {
		known := make([]string, 0, len(a.knownNames))
		for name := range a.knownNames {
			known = append(known, name)
		}
		slices.Sort(known)
		if names, ok := a.lib.EnumerateMetadata(a.handle, known); ok {
			a.cacheDirectory(names)
			return slices.Clone(names), nil
		}
	}
	name, fh, err := a.lib.FindFirstFile(a.handle, "*")
	if err != nil {
		if errors.Is(err, syscall.ERROR_NO_MORE_FILES) {
			a.cacheDirectory([]string{})
			return []string{}, nil
		}
		return nil, fmt.Errorf("mpq: 枚举 %s: %w", a.path, err)
	}
	defer a.lib.FindClose(fh) //nolint:errcheck
	names := []string{}
	for {
		names = append(names, name)
		next, err := a.lib.FindNextFile(fh)
		if err != nil {
			if errors.Is(err, syscall.ERROR_NO_MORE_FILES) {
				break
			}
			return nil, fmt.Errorf("mpq: 枚举 %s: %w", a.path, err)
		}
		name = next
	}
	a.cacheDirectory(names)
	return slices.Clone(names), nil
}

// Flush 落盘归档修改。
func (a *stormArchive) Flush() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return os.ErrClosed
	}
	a.enumerated = false
	a.directoryVersion++
	if err := a.lib.FlushArchive(a.handle); err != nil {
		return fmt.Errorf("mpq: 刷新归档 %s: %w", a.path, err)
	}
	return nil
}

// SetMaxFileCount 扩容哈希表。
func (a *stormArchive) SetMaxFileCount(n uint32) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return os.ErrClosed
	}
	if n <= a.lib.GetMaxFileCount(a.handle) {
		return nil
	}
	a.enumerated = false
	a.directoryVersion++
	return a.lib.SetMaxFileCount(a.handle, n)
}

// Close 关闭归档并清理 CAME 临时副本。
func (a *stormArchive) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return a.removeTemporary()
	}
	a.closed = true
	err := a.lib.CloseArchive(a.handle)
	a.handle = stormlib.Invalid
	return errors.Join(err, a.removeTemporary())
}

// 删除失败保留路径供重复Close重试，进程中断时由受管实例槽在下次启动回收。
func (a *stormArchive) removeTemporary() error {
	if a.tempPath == "" {
		return nil
	}
	if err := removeTemporaryPath(a.tempPath); err != nil {
		return err
	}
	a.tempPath = ""
	return nil
}

func removeTemporaryPath(path string) error {
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("mpq: 清理自有CAME临时副本失败（保留路径%s）：%w", path, err)
	}
	return nil
}

func validateFileName(name string) error {
	if name == "" || strings.ContainsRune(name, 0) {
		return fmt.Errorf("mpq: 无效文件名 %q", name)
	}
	return nil
}
