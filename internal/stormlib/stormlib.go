// stormlib 包释放内嵌运行库，并通过 Windows 原生调用绑定 StormLib_x64.dll，
// 签名严格对齐 formats/mpq-w3x.md §3.2 的导出函数清单（无 cgo，仅 Windows）。
package stormlib

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 打开/创建归档与文件时使用的旗标常量（原工具 _StormLib 包装层）。
const (
	StreamFlagReadOnly     uint32 = 0x100      // 只读打开归档
	MpqFlagReadOnly        uint32 = 0x1        // 已打开归档的内部只读标志
	MpqFlagMalformed       uint32 = 0x4        // 异常/保护结构使 StormLib 禁止修改
	MpqOpenForceMpqV1      uint32 = 0x80000    // 强制按 MPQ v1 解析（加密图提取用）
	SFileOpenFromMpq       uint32 = 0          // SFileOpenFileEx: 从归档内打开
	MpqCreateListfile      uint32 = 0x100000   // SFileCreateArchive: 生成 (listfile)
	MpqCreateAttributes    uint32 = 0x200000   // SFileCreateArchive: 生成 (attributes)
	MpqFileCompress        uint32 = 0x200      // SFileCreateFile: 压缩写入
	MpqFileReplaceExisting uint32 = 0x80000000 // SFileCreateFile: 覆盖同名文件
	MpqCompressionZlib     uint32 = 2          // SFileWriteFile: zlib 压缩
)

// SFileGetFileSize 的失败返回值（SFILE_INVALID_SIZE）。
const sfileInvalidSize = 0xFFFFFFFF

// 以下 SFileInfoClass 取值来自 StormLib.h，均返回占 4 字节的 DWORD。
// https://github.com/ladislav-zezula/StormLib/blob/master/src/StormLib.h
const (
	sfileMpqStreamFlags uint32 = 38
	sfileMpqFlags       uint32 = 39
)

// findDataSize 为 SFILE_FIND_DATA 缓冲大小（原工具 FIND_DATA_SIZE=1064；
// 实际结构体首字段 cFileName[MAX_PATH] NUL 结尾，文件名取缓冲前 1024 字节到 NUL）。
const findDataSize = 1024 + 40

// Handle 是 StormLib 返回的不透明句柄（HMAC 归档句柄 / 文件句柄 / 查找句柄）。
type Handle uintptr

// Invalid 表示空句柄。
const Invalid Handle = 0

// Lib 持有一个已加载的 StormLib DLL 及其全部导出过程。
type Lib struct {
	dllPath string
	dll     *syscall.DLL

	openArchive     *syscall.Proc
	closeArchive    *syscall.Proc
	openFileEx      *syscall.Proc
	getFileSize     *syscall.Proc
	getFileInfo     *syscall.Proc
	readFile        *syscall.Proc
	closeFile       *syscall.Proc
	hasFile         *syscall.Proc
	createArchive   *syscall.Proc
	createFile      *syscall.Proc
	writeFile       *syscall.Proc
	finishFile      *syscall.Proc
	flushArchive    *syscall.Proc
	getMaxFileCount *syscall.Proc
	setMaxFileCount *syscall.Proc
	removeFile      *syscall.Proc
	findFirstFile   *syscall.Proc
	findNextFile    *syscall.Proc
	findClose       *syscall.Proc
	addListFile     *syscall.Proc
	compactArchive  *syscall.Proc

	hasRemoveFile bool
}

var (
	defaultLib  *Lib
	defaultErr  error
	defaultOnce sync.Once
)

// Default 返回进程级共享的 StormLib 实例（首次调用时加载）。
func Default() (*Lib, error) {
	defaultOnce.Do(func() {
		defaultLib, defaultErr = Load()
	})
	return defaultLib, defaultErr
}

// Load 按需释放并加载内嵌 StormLib，校验全部必需导出存在。
// WC3_STORMLIB_DLL 仅用于显式调试覆盖，设置后失败会直接报告，不静默改用其他版本。
// SFileRemoveFile 为可选导出：缺失时置 hasRemoveFile=false 而不报错。
func Load() (*Lib, error) {
	path, err := runtimeDLLPath()
	if err != nil {
		return nil, err
	}
	return loadDLL(path)
}

func runtimeDLLPath() (string, error) {
	if override := os.Getenv("WC3_STORMLIB_DLL"); override != "" {
		path, err := filepath.Abs(override)
		if err != nil {
			return "", fmt.Errorf("stormlib: 无法解析 WC3_STORMLIB_DLL 指定的路径: %w", err)
		}
		return path, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("stormlib: 无法确定程序所在目录: %w", err)
	}
	return bundledDLLPath(executable)
}

func loadDLL(path string) (*Lib, error) {
	// 依赖从所选 DLL 同目录及 Windows 系统目录加载，不搜索当前工作目录。
	handle, err := windows.LoadLibraryEx(path, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil, fmt.Errorf("stormlib: 加载运行库 %s 失败: %w", path, err)
	}
	dll := &syscall.DLL{Name: path, Handle: syscall.Handle(handle)}
	lib := &Lib{dllPath: path, dll: dll}
	for _, binding := range []struct {
		name string
		proc **syscall.Proc
	}{
		{"SFileOpenArchive", &lib.openArchive}, {"SFileCloseArchive", &lib.closeArchive},
		{"SFileOpenFileEx", &lib.openFileEx}, {"SFileGetFileSize", &lib.getFileSize},
		{"SFileGetFileInfo", &lib.getFileInfo}, {"SFileReadFile", &lib.readFile},
		{"SFileCloseFile", &lib.closeFile}, {"SFileHasFile", &lib.hasFile},
		{"SFileCreateArchive", &lib.createArchive}, {"SFileCreateFile", &lib.createFile},
		{"SFileWriteFile", &lib.writeFile}, {"SFileFinishFile", &lib.finishFile},
		{"SFileFlushArchive", &lib.flushArchive}, {"SFileGetMaxFileCount", &lib.getMaxFileCount},
		{"SFileSetMaxFileCount", &lib.setMaxFileCount}, {"SFileFindFirstFile", &lib.findFirstFile},
		{"SFileFindNextFile", &lib.findNextFile}, {"SFileFindClose", &lib.findClose},
		{"SFileAddListFile", &lib.addListFile}, {"SFileCompactArchive", &lib.compactArchive},
	} {
		proc, err := dll.FindProc(binding.name)
		if err != nil {
			dll.Release()
			return nil, fmt.Errorf("stormlib: 运行库 %s 缺少必需接口 %s: %w", path, binding.name, err)
		}
		*binding.proc = proc
	}
	// SFileRemoveFile 可选导出（原工具 try/except AttributeError 的等价处理）。
	lib.removeFile, err = dll.FindProc("SFileRemoveFile")
	lib.hasRemoveFile = err == nil
	return lib, nil
}

// DLLPath 返回实际加载的 DLL 路径。
func (l *Lib) DLLPath() string { return l.dllPath }

// HasRemoveFile 报告 DLL 是否导出了 SFileRemoveFile。
func (l *Lib) HasRemoveFile() bool { return l.hasRemoveFile }

// ---- 内部小工具 ----

// pAnsi 把 Go 字符串编码为 NUL 结尾的 UTF-8 字节缓冲（StormLib ANSI 参数）。
// 返回缓冲本身而非 uintptr：uintptr 不延长对象生存期，GC 可能在原生调用读取前
// 回收缓冲。调用方须把转换 uintptr(unsafe.Pointer(&b[0])) 内联写在 Call 参数里，
// 并在 Call 之后 runtime.KeepAlive(b)。
func pAnsi(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

// pUTF16 把 Go 字符串编码为 NUL 结尾的 UTF-16 指针（StormLib 宽字符参数）。
// 生存期约定与 pAnsi 相同：转换内联在 Call 参数里，Call 后 runtime.KeepAlive(p)。
func pUTF16(s string) (*uint16, error) {
	return syscall.UTF16PtrFromString(s)
}

// boolErr 把 StormLib 的 C++ bool 返回值转换为 error。
// x64 ABI 仅保证 AL 有效，RAX 的高位可能保留调用中的临时值。
func boolErr(what string, r1 uintptr, lastErr error) error {
	if byte(r1) != 0 {
		return nil
	}
	if errno, ok := lastErr.(syscall.Errno); ok && errno != 0 {
		return fmt.Errorf("stormlib: %s: %w", what, errno)
	}
	return fmt.Errorf("stormlib: %s: 调用失败", what)
}

// ---- 归档级操作 ----

// OpenArchive 打开 MPQ 归档（路径按宽字符传递）。
func (l *Lib) OpenArchive(path string, flags uint32) (Handle, error) {
	p, err := pUTF16(path)
	if err != nil {
		return Invalid, fmt.Errorf("stormlib: OpenArchive(%q): %w", path, err)
	}
	var h Handle
	r1, _, callErr := l.openArchive.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(flags), uintptr(unsafe.Pointer(&h)))
	runtime.KeepAlive(p)
	if err := boolErr("SFileOpenArchive", r1, callErr); err != nil {
		return Invalid, err
	}
	return h, nil
}

// CreateArchive 新建 MPQ 归档。
func (l *Lib) CreateArchive(path string, flags, maxFileCount uint32) (Handle, error) {
	p, err := pUTF16(path)
	if err != nil {
		return Invalid, fmt.Errorf("stormlib: CreateArchive(%q): %w", path, err)
	}
	var h Handle
	r1, _, callErr := l.createArchive.Call(uintptr(unsafe.Pointer(p)), uintptr(flags), uintptr(maxFileCount), uintptr(unsafe.Pointer(&h)))
	runtime.KeepAlive(p)
	if err := boolErr("SFileCreateArchive", r1, callErr); err != nil {
		return Invalid, err
	}
	return h, nil
}

// CloseArchive 关闭归档句柄。
func (l *Lib) CloseArchive(h Handle) error {
	r1, _, callErr := l.closeArchive.Call(uintptr(h))
	return boolErr("SFileCloseArchive", r1, callErr)
}

// FlushArchive 把归档的修改落盘。
func (l *Lib) FlushArchive(h Handle) error {
	r1, _, callErr := l.flushArchive.Call(uintptr(h))
	return boolErr("SFileFlushArchive", r1, callErr)
}

// SetMaxFileCount 扩容哈希表（W3 图常仅 ~1024 槽，槽满后 CreateFile 报 err=112）。
func (l *Lib) SetMaxFileCount(h Handle, count uint32) error {
	r1, _, callErr := l.setMaxFileCount.Call(uintptr(h), uintptr(count))
	return boolErr("SFileSetMaxFileCount", r1, callErr)
}

// GetMaxFileCount 返回当前哈希表容量，调用方必须传入仍然打开的归档。
func (l *Lib) GetMaxFileCount(h Handle) uint32 {
	r1, _, _ := l.getMaxFileCount.Call(uintptr(h))
	return uint32(r1)
}

// ArchiveFlags 读取 StormLib 内部归档标志，不修改归档。
// MPQ_FLAG_READ_ONLY 与请求打开文件流时使用的标志相互独立。
func (l *Lib) ArchiveFlags(h Handle) (uint32, error) {
	return l.fileInfoDWORD(h, sfileMpqFlags)
}

// StreamFlags 读取底层文件流标志，不修改文件流。
func (l *Lib) StreamFlags(h Handle) (uint32, error) {
	return l.fileInfoDWORD(h, sfileMpqStreamFlags)
}

func (l *Lib) fileInfoDWORD(h Handle, class uint32) (uint32, error) {
	var value, needed uint32
	r1, _, callErr := l.getFileInfo.Call(
		uintptr(h), uintptr(class), uintptr(unsafe.Pointer(&value)),
		unsafe.Sizeof(value), uintptr(unsafe.Pointer(&needed)),
	)
	runtime.KeepAlive(&value)
	runtime.KeepAlive(&needed)
	if err := boolErr("SFileGetFileInfo", r1, callErr); err != nil {
		return 0, err
	}
	if needed != uint32(unsafe.Sizeof(value)) {
		return 0, fmt.Errorf("stormlib: SFileGetFileInfo(%d): 预期 4 字节，实际 %d", class, needed)
	}
	return value, nil
}

// RemoveFile 从归档删除文件（flags=0）。DLL 未导出时返回错误。
func (l *Lib) RemoveFile(h Handle, name string, flags uint32) error {
	if !l.hasRemoveFile {
		return fmt.Errorf("stormlib: SFileRemoveFile 未导出")
	}
	nb := pAnsi(name)
	r1, _, callErr := l.removeFile.Call(uintptr(h), uintptr(unsafe.Pointer(&nb[0])), uintptr(flags))
	runtime.KeepAlive(nb)
	return boolErr("SFileRemoveFile", r1, callErr)
}

// CompactArchive 压缩归档。注意：对加密/SLK 优化 W3X 可能"假成功"（见 mpq-w3x.md §3.7），
// 本项目仅绑定备用，正常写回路径不依赖它。
func (l *Lib) CompactArchive(h Handle) error {
	r1, _, callErr := l.compactArchive.Call(uintptr(h), 0, 0)
	return boolErr("SFileCompactArchive", r1, callErr)
}

// AddListFile 向归档追加 listfile 文件（参数为磁盘上 listfile 的路径，宽字符）。
// 返回 StormLib 的 int 返回值（0 = 成功）。
func (l *Lib) AddListFile(h Handle, listfilePath string) (int, error) {
	p, err := pUTF16(listfilePath)
	if err != nil {
		return -1, fmt.Errorf("stormlib: AddListFile(%q): %w", listfilePath, err)
	}
	r1, _, _ := l.addListFile.Call(uintptr(h), uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
	code := uint32(r1)
	if code != 0 {
		return int(int32(code)), fmt.Errorf("stormlib: SFileAddListFile: %w", syscall.Errno(code))
	}
	return 0, nil
}

// ---- 文件级操作 ----

// OpenFileEx 打开归档内文件（searchScope 一般传 SFileOpenFromMpq）。
func (l *Lib) OpenFileEx(h Handle, name string, searchScope uint32) (Handle, error) {
	nb := pAnsi(name)
	var fh Handle
	r1, _, callErr := l.openFileEx.Call(uintptr(h), uintptr(unsafe.Pointer(&nb[0])), uintptr(searchScope), uintptr(unsafe.Pointer(&fh)))
	runtime.KeepAlive(nb)
	if err := boolErr("SFileOpenFileEx("+name+")", r1, callErr); err != nil {
		return Invalid, err
	}
	return fh, nil
}

// CloseFile 关闭文件句柄。
func (l *Lib) CloseFile(h Handle) error {
	r1, _, callErr := l.closeFile.Call(uintptr(h))
	return boolErr("SFileCloseFile", r1, callErr)
}

// HasFile 判断归档内是否存在指定文件。
func (l *Lib) HasFile(h Handle, name string) bool {
	nb := pAnsi(name)
	r1, _, _ := l.hasFile.Call(uintptr(h), uintptr(unsafe.Pointer(&nb[0])))
	runtime.KeepAlive(nb)
	return byte(r1) != 0
}

// GetFileSize 返回文件大小；SFILE_INVALID_SIZE(0xFFFFFFFF) 视为失败。
func (l *Lib) GetFileSize(h Handle) (uint32, error) {
	var high uint32
	r1, _, callErr := l.getFileSize.Call(uintptr(h), uintptr(unsafe.Pointer(&high)))
	runtime.KeepAlive(&high)
	if uint32(r1) == sfileInvalidSize {
		if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
			return 0, fmt.Errorf("stormlib: SFileGetFileSize: %w", errno)
		}
		return 0, fmt.Errorf("stormlib: SFileGetFileSize: SFILE_INVALID_SIZE")
	}
	if high != 0 {
		return 0, fmt.Errorf("stormlib: SFileGetFileSize: 文件超过支持的 4 GiB 上限")
	}
	return uint32(r1), nil
}

// ReadFile 从文件句柄读取 buf 长度的数据，返回实际读取字节数。
func (l *Lib) ReadFile(h Handle, buf []byte) (uint32, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	var read uint32
	r1, _, callErr := l.readFile.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&read)), 0)
	runtime.KeepAlive(buf)
	if err := boolErr("SFileReadFile", r1, callErr); err != nil {
		return read, err
	}
	return read, nil
}

// CreateFile 在归档内创建/覆盖文件。fileTime=0、locale=0 为常规用法。
func (l *Lib) CreateFile(h Handle, name string, fileTime uint64, fileSize, locale, flags uint32) (Handle, error) {
	nb := pAnsi(name)
	var fh Handle
	r1, _, callErr := l.createFile.Call(
		uintptr(h), uintptr(unsafe.Pointer(&nb[0])),
		uintptr(fileTime), uintptr(fileSize), uintptr(locale), uintptr(flags),
		uintptr(unsafe.Pointer(&fh)),
	)
	runtime.KeepAlive(nb)
	if err := boolErr("SFileCreateFile("+name+")", r1, callErr); err != nil {
		return Invalid, err
	}
	return fh, nil
}

// WriteFile 向写句柄写入数据（compression 传 MpqCompressionZlib）。
func (l *Lib) WriteFile(h Handle, data []byte, compression uint32) error {
	if len(data) == 0 {
		return nil
	}
	r1, _, callErr := l.writeFile.Call(uintptr(h), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(compression))
	runtime.KeepAlive(data)
	return boolErr("SFileWriteFile", r1, callErr)
}

// FinishFile 结束写操作并关闭写句柄（StormLib 语义：句柄随即失效）。
func (l *Lib) FinishFile(h Handle) error {
	r1, _, callErr := l.finishFile.Call(uintptr(h))
	return boolErr("SFileFinishFile", r1, callErr)
}

// ---- 文件枚举 ----

// FindFirstFile 按 mask 查找第一个文件，返回 (文件名, 查找句柄)。
// 内部使用 1064 字节 SFILE_FIND_DATA 缓冲，文件名取缓冲前 1024 字节到 NUL。
func (l *Lib) FindFirstFile(h Handle, mask string) (string, Handle, error) {
	buf := make([]byte, findDataSize)
	mb := pAnsi(mask)
	r1, _, callErr := l.findFirstFile.Call(uintptr(h), uintptr(unsafe.Pointer(&mb[0])), uintptr(unsafe.Pointer(&buf[0])), 0)
	runtime.KeepAlive(mb)
	if r1 == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
			return "", Invalid, fmt.Errorf("stormlib: SFileFindFirstFile: %w", errno)
		}
		return "", Invalid, fmt.Errorf("stormlib: SFileFindFirstFile: 无匹配")
	}
	return cString(buf), Handle(r1), nil
}

// FindNextFile 迭代下一个文件名。
func (l *Lib) FindNextFile(fh Handle) (string, error) {
	buf := make([]byte, findDataSize)
	r1, _, callErr := l.findNextFile.Call(uintptr(fh), uintptr(unsafe.Pointer(&buf[0])))
	if err := boolErr("SFileFindNextFile", r1, callErr); err != nil {
		return "", err
	}
	return cString(buf), nil
}

// FindClose 结束查找。
func (l *Lib) FindClose(fh Handle) error {
	r1, _, callErr := l.findClose.Call(uintptr(fh))
	return boolErr("SFileFindClose", r1, callErr)
}

// cString 从缓冲首部读取 NUL 结尾字符串（上限 1024 字节，与原工具一致）。
func cString(buf []byte) string {
	end := len(buf)
	if end > 1024 {
		end = 1024
	}
	for i := 0; i < end; i++ {
		if buf[i] == 0 {
			return string(buf[:i])
		}
	}
	return string(buf[:end])
}
