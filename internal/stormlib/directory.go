package stormlib

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"strings"
	"unsafe"
)

// 以下类别仅使用公开 API 复制出的定长整数和经典 MPQ 表，不读取原生结构指针。
// 依据：StormLib 的 SFileGetFileInfo.cpp、SFileFindFile.cpp 和 StormLib.h。
// https://github.com/ladislav-zezula/StormLib/tree/master/src
const (
	sfileMpqHeaderSize     = 6
	sfileMpqHeader         = 7
	sfileMpqHashTableSize  = 18
	sfileMpqHashTable      = 19
	sfileMpqBlockTableSize = 22
	sfileMpqBlockTable     = 23
	sfileMpqFileTableSize  = 34
	sfileInfoFileIndex     = 48
	mpqFileExists          = 0x80000000
	maxDirectoryEntries    = 1 << 20
)

// FileIndex 通过公开元数据 API 取得已打开成员的文件表索引。
// 可用于确认匿名目录条目与实际打开路径指向同一成员，无须读取原生结构指针。
func (l *Lib) FileIndex(file Handle) (uint32, error) {
	return l.fileInfoDWORD(file, sfileInfoFileIndex)
}

// EnumerateMetadata 尝试直接复制经典 MPQ 的完整哈希表与块表进行枚举。
// 清单只提供真实名称，不决定文件全集；没有名称的有效项保留为 FileXXXXXXXX.xxx。
// 匿名项不需要逐个打开、扫描哈希表和解压猜测扩展名。
// 不支持的布局、异常结构、未落盘改动或元数据查询失败均返回 false，由调用方回退原生枚举。
// 调用方不得将匿名占位名写入游戏资源引用，也不得据此重建归档哈希表。
func (l *Lib) EnumerateMetadata(h Handle, knownNames []string) ([]string, bool) {
	flags, err := l.ArchiveFlags(h)
	// 只接受普通经典归档；补丁、修复、截断、改动和未知标志均走原生流程。
	const allowedFlags = MpqFlagReadOnly | 0x20 | 0x400 | 0x800 | 0x4000 | 0x10000
	if err != nil || flags & ^uint32(allowedFlags) != 0 {
		return nil, false
	}
	headerSize, err := l.fileInfoDWORD(h, sfileMpqHeaderSize)
	if err != nil || headerSize != 32 {
		return nil, false
	}
	header, ok := l.directoryInfoBytes(h, sfileMpqHeader, 32)
	if !ok || string(header[:4]) != "MPQ\x1a" || binary.LittleEndian.Uint16(header[12:]) != 0 {
		return nil, false
	}
	hashCount, err := l.fileInfoDWORD(h, sfileMpqHashTableSize)
	if err != nil || hashCount == 0 || hashCount > maxDirectoryEntries || hashCount&(hashCount-1) != 0 || hashCount != binary.LittleEndian.Uint32(header[24:]) {
		return nil, false
	}
	blockCount, err := l.fileInfoDWORD(h, sfileMpqBlockTableSize)
	if err != nil || blockCount == 0 || blockCount > maxDirectoryEntries || blockCount != binary.LittleEndian.Uint32(header[28:]) {
		return nil, false
	}
	fileCount, err := l.fileInfoDWORD(h, sfileMpqFileTableSize)
	// 部分 StormLib 版本报告文件表的已分配容量；磁盘块表只需完整落在其中。
	if err != nil || fileCount < blockCount || fileCount > maxDirectoryEntries {
		return nil, false
	}
	hashes, ok := l.directoryInfoBytes(h, sfileMpqHashTable, hashCount*16)
	if !ok {
		return nil, false
	}
	blocks, ok := l.directoryInfoBytes(h, sfileMpqBlockTable, blockCount*16)
	if !ok {
		return nil, false
	}
	indices, ok := classicDirectoryIndices(hashes, blocks, binary.LittleEndian.Uint32(header[8:]))
	if !ok {
		return nil, false
	}
	// 已知名称按块索引绑定；打开名称沿用 StormLib 自身的 ANSI/大小写查找。
	// 不实现另一套文件名编码或散列规则。
	namesByBlock := make(map[uint32]string)
	addName := func(name string) bool {
		if len(name) > 259 {
			return false
		}
		if name == "" || strings.ContainsRune(name, 0) || IsSyntheticName(name) {
			return true
		}
		fh, err := l.OpenFileEx(h, name, SFileOpenFromMpq)
		if err != nil {
			// 过期清单中的名字不属于目录；与原生清单加载一致地忽略。
			return true
		}
		index, infoErr := l.fileInfoDWORD(fh, sfileInfoFileIndex)
		closeErr := l.CloseFile(fh)
		if infoErr != nil || closeErr != nil || index >= blockCount {
			return false
		}
		if _, exists := namesByBlock[index]; !exists {
			namesByBlock[index] = name
		}
		return true
	}
	if l.HasFile(h, "(listfile)") {
		data, ok := l.directoryListfile(h)
		if !ok {
			return nil, false
		}
		for _, name := range strings.FieldsFunc(string(data), func(r rune) bool { return r == '\r' || r == '\n' }) {
			if !addName(name) {
				return nil, false
			}
		}
	}
	for _, name := range []string{"(listfile)", "(attributes)", "(signature)"} {
		if !addName(name) {
			return nil, false
		}
	}
	for _, name := range knownNames {
		if !addName(name) {
			return nil, false
		}
	}
	names := make([]string, 0, len(indices))
	for _, index := range indices {
		name := namesByBlock[index]
		if name == "" {
			name = fmt.Sprintf("File%08d.xxx", index)
		}
		names = append(names, name)
	}
	return names, true
}

// classicDirectoryIndices 保留哈希表顺序及多个哈希指向同一块的条目。
// 非中性语言、特殊平台和超范围索引可能需要 StormLib 的兼容处理，整表回退。
func classicDirectoryIndices(hashes, blocks []byte, archiveSize uint32) ([]uint32, bool) {
	if len(hashes)%16 != 0 || len(blocks)%16 != 0 {
		return nil, false
	}
	indices := make([]uint32, 0, len(blocks)/16)
	nameBlocks := make(map[uint64]uint32, len(blocks)/16)
	for offset := 0; offset < len(hashes); offset += 16 {
		hash := hashes[offset : offset+16]
		index := binary.LittleEndian.Uint32(hash[12:])
		if index == 0xffffffff || index == 0xfffffffe {
			continue
		}
		// 最后一字节是未参与寻址的 Flags，现有经典地图通常填 0 或 0xFF。
		if binary.LittleEndian.Uint16(hash[8:]) != 0 || hash[10] != 0 || uint64(index) >= uint64(len(blocks)/16) {
			return nil, false
		}
		// 同一名称散列指向不同块时，原生查找可能有特殊择优规则，交由原流程处理。
		pair := binary.LittleEndian.Uint64(hash)
		if previous, exists := nameBlocks[pair]; exists && previous != index {
			return nil, false
		}
		nameBlocks[pair] = index
		block := blocks[index*16 : index*16+16]
		flags := binary.LittleEndian.Uint32(block[12:])
		if flags&mpqFileExists == 0 {
			continue
		}
		// 补丁/删除标记及异常未压缩大小走原生枚举，避免改变其筛选语义。
		if flags&(0x00100000|0x02000000) != 0 || (flags&0x0000ff00 == 0 && binary.LittleEndian.Uint32(block[8:]) > archiveSize) {
			return nil, false
		}
		indices = append(indices, index)
	}
	return indices, true
}

func (l *Lib) directoryInfoBytes(h Handle, class uint32, size uint32) ([]byte, bool) {
	if size == 0 || size > maxDirectoryEntries*16 {
		return nil, false
	}
	buffer := make([]byte, size)
	var needed uint32
	r1, _, callErr := l.getFileInfo.Call(uintptr(h), uintptr(class), uintptr(unsafe.Pointer(&buffer[0])), uintptr(size), uintptr(unsafe.Pointer(&needed)))
	runtime.KeepAlive(buffer)
	runtime.KeepAlive(&needed)
	return buffer, boolErr("SFileGetFileInfo", r1, callErr) == nil && needed == size
}

func (l *Lib) directoryListfile(h Handle) ([]byte, bool) {
	fh, err := l.OpenFileEx(h, "(listfile)", SFileOpenFromMpq)
	if err != nil {
		return nil, false
	}
	defer l.CloseFile(fh)
	size, err := l.GetFileSize(fh)
	// 大型或损坏清单使用原生流程，避免快速路径额外放大内存需求。
	if err != nil || size > 16<<20 {
		return nil, false
	}
	data := make([]byte, size)
	read, err := l.ReadFile(fh, data)
	return data, err == nil && read == size
}

// IsSyntheticName 判断 StormLib 保留的按块索引寻址名称；这类名称不能作为游戏资源引用。
func IsSyntheticName(name string) bool {
	if len(name) < 13 || !strings.EqualFold(name[:4], "File") || name[12] != '.' {
		return false
	}
	for _, c := range []byte(name[4:12]) {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
