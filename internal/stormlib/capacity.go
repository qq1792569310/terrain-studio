package stormlib

import (
	"encoding/binary"
	"fmt"
)

// ArchiveCapacity 是公开元数据 API 返回的表槽位快照，不读取 StormLib 私有结构指针。
// FileCount 不包括补丁文件，因此 FileSlots-FileCount 只可作为可用文件槽位的上界。
type ArchiveCapacity struct {
	HashSlots    uint32 `json:"hash_slots"`
	HashFree     uint32 `json:"hash_free"`
	HashDeleted  uint32 `json:"hash_deleted"`
	FileSlots    uint32 `json:"file_slots"`
	FileCount    uint32 `json:"file_count"`
	BlockCount   uint32 `json:"block_count"`
	MaxFileCount uint32 `json:"max_file_count"`
	Flags        uint32 `json:"flags"`
	names        map[[2]uint32]bool
}

// WriteCapacity 记录同一句柄的实际目录占用和本次完整写入集合。
// 新增需求按名称哈希去重；存在任何同名哈希时，不断言它还需要一个新哈希槽。
type WriteCapacity struct {
	ArchiveCapacity
	Requested          uint32 `json:"requested"`
	NewFiles           uint32 `json:"new_files"`
	NewHashes          uint32 `json:"new_hashes"`
	Replaced           uint32 `json:"replaced"`
	InternalExisting   uint32 `json:"internal_existing"`
	InternalAdditional uint32 `json:"internal_additional"`
}

func (l *Lib) WriteCapacity(h Handle, names []string) (WriteCapacity, error) {
	info, err := l.ArchiveCapacity(h)
	if err != nil {
		return WriteCapacity{}, err
	}
	return capacityDemand(info, names, func(name string) bool { return l.HasFile(h, name) }), nil
}

func capacityDemand(info ArchiveCapacity, names []string, exists func(string) bool) WriteCapacity {
	out := WriteCapacity{ArchiveCapacity: info, Requested: uint32(len(names))}
	seen := map[[2]uint32]bool{}
	for _, name := range names {
		key := [2]uint32{mpqNameHash(name, 0x100), mpqNameHash(name, 0x200)}
		if seen[key] {
			continue
		}
		seen[key] = true
		if exists(name) {
			out.Replaced++
			continue
		}
		out.NewFiles++
		if !info.names[key] {
			out.NewHashes++
		}
	}
	for _, name := range []string{"(listfile)", "(attributes)", "(signature)"} {
		if exists(name) {
			out.InternalExisting++
		}
	}
	// 已有内部成员始终保留占位：InvalidateInternalFiles暂时删除后会同时保留槽位。
	// Fresh OpenRW句柄只可能由LISTFILE_FORCE要求新增内部文件；其它NEW状态已经被元数据核对拒绝。
	const listfileForce, listfileNone = uint32(0x2000), uint32(0x800)
	listKey := [2]uint32{mpqNameHash("(listfile)", 0x100), mpqNameHash("(listfile)", 0x200)}
	if info.Flags&listfileForce != 0 && info.Flags&listfileNone == 0 && !exists("(listfile)") && !seen[listKey] {
		out.InternalAdditional = 1
	}
	// 需求计算完成后仅保留计数，避免报告或错误长期持有整张哈希索引。
	out.names = nil
	return out
}

// ArchiveCapacity 仅接受经典 MPQ，查询的是当前打开句柄实际使用的哈希表和文件表。
// 元数据不一致时返回错误，不能据此把系统磁盘满或其它写入失败改判为容量限制。
func (l *Lib) ArchiveCapacity(h Handle) (ArchiveCapacity, error) {
	var info ArchiveCapacity
	headerSize, err := l.fileInfoDWORD(h, sfileMpqHeaderSize)
	if err != nil || headerSize != 32 {
		return info, fmt.Errorf("stormlib: 容量核对需要有效的经典 MPQ 头：%v", err)
	}
	header, ok := l.directoryInfoBytes(h, sfileMpqHeader, 32)
	if !ok || string(header[:4]) != "MPQ\x1a" || binary.LittleEndian.Uint16(header[12:]) != 0 {
		return info, fmt.Errorf("stormlib: 容量核对无法确认经典 MPQ 版本")
	}
	// 33/36 分别为 SFileMpqMaxFileCount / SFileMpqNumberOfFiles。
	for _, query := range []struct {
		class uint32
		out   *uint32
	}{
		{sfileMpqHashTableSize, &info.HashSlots}, {sfileMpqFileTableSize, &info.FileSlots},
		{sfileMpqBlockTableSize, &info.BlockCount}, {33, &info.MaxFileCount}, {36, &info.FileCount}, {sfileMpqFlags, &info.Flags},
	} {
		*query.out, err = l.fileInfoDWORD(h, query.class)
		if err != nil {
			return info, err
		}
	}
	if info.HashSlots == 0 || info.HashSlots > maxDirectoryEntries || info.HashSlots&(info.HashSlots-1) != 0 || info.FileSlots == 0 || info.FileSlots > maxDirectoryEntries || info.FileCount > info.FileSlots || info.BlockCount > info.FileSlots || info.MaxFileCount > info.FileSlots {
		return info, fmt.Errorf("stormlib: 容量元数据不一致，不能确认剩余槽位")
	}
	// 修改、保存中、补丁或其它游戏变体不用于证明容量；避免内部预留或名称散列规则不同。
	const unsupported = uint32(0x2 | 0x40 | 0x80 | 0x100 | 0x200 | 0x1000 | 0x8000 | 0x20000)
	if info.Flags&unsupported != 0 {
		return info, fmt.Errorf("stormlib: 当前归档状态不适合只读容量证明（标志0x%X）", info.Flags)
	}
	hashes, ok := l.directoryInfoBytes(h, sfileMpqHashTable, info.HashSlots*16)
	if !ok {
		return info, fmt.Errorf("stormlib: 无法完整读取哈希表进行容量核对")
	}
	info.names = map[[2]uint32]bool{}
	for offset := 0; offset < len(hashes); offset += 16 {
		switch binary.LittleEndian.Uint32(hashes[offset+12:]) {
		case 0xffffffff:
			info.HashFree++
		case 0xfffffffe:
			info.HashDeleted++
		default:
			info.names[[2]uint32{binary.LittleEndian.Uint32(hashes[offset:]), binary.LittleEndian.Uint32(hashes[offset+4:])}] = true
		}
	}
	return info, nil
}
