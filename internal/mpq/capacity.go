package mpq

import (
	"errors"
	"fmt"
	"os"

	"terrainstudiokaijuv3/internal/stormlib"
)

var ErrArchiveCapacity = errors.New("mpq: 需保留原哈希表的归档目录容量不足，无法安全扩容")

// ArchiveCapacityError 仅在同一归档的公开元数据证明不足时返回；不由系统错误112或文字推断。
type ArchiveCapacityError struct {
	Path   string                 `json:"path"`
	Demand stormlib.WriteCapacity `json:"demand"`
}

func (e *ArchiveCapacityError) Error() string {
	d := e.Demand
	return fmt.Sprintf("%v：本次新增%d个成员、覆盖%d个成员，另需%d个内部成员；哈希表可用%d/%d槽（含%d个可复用删除槽），文件表最多可用%d/%d槽。原哈希表不能安全重建，已在写入前拒绝：%s", ErrArchiveCapacity, d.NewFiles, d.Replaced, d.InternalAdditional, d.HashFree+d.HashDeleted, d.HashSlots, d.HashDeleted, d.FileSlots-d.FileCount, d.FileSlots, e.Path)
}
func (e *ArchiveCapacityError) Unwrap() error { return ErrArchiveCapacity }

// InspectWriteCapacity 只读查询，不承诺写入必然成功；无法证明时保留后续原始I/O错误。
func InspectWriteCapacity(a Archive, names []string) (stormlib.WriteCapacity, error) {
	if reader, ok := a.(interface {
		WriteCapacity([]string) (stormlib.WriteCapacity, error)
	}); ok {
		return reader.WriteCapacity(names)
	}
	return stormlib.WriteCapacity{}, fmt.Errorf("mpq: 归档实现不支持只读容量核对")
}

func (a *stormArchive) WriteCapacity(names []string) (stormlib.WriteCapacity, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return stormlib.WriteCapacity{}, os.ErrClosed
	}
	if a.directoryVersion != 0 {
		return stormlib.WriteCapacity{}, fmt.Errorf("mpq: 容量核对仅用于尚未修改的归档句柄")
	}
	for _, name := range names {
		if err := validateFileName(name); err != nil {
			return stormlib.WriteCapacity{}, err
		}
	}
	return a.lib.WriteCapacity(a.handle, names)
}

func archiveCapacityRejection(path string, d stormlib.WriteCapacity) error {
	if d.FileSlots == 0 || d.FileCount > d.FileSlots || d.HashSlots == 0 || uint64(d.HashFree)+uint64(d.HashDeleted) > uint64(d.HashSlots) {
		return fmt.Errorf("mpq: 容量元数据无效，不能据此判断目录容量不足")
	}
	// 使用可用上界：即使忽略补丁占位仍不够时，才确定为目录容量不足。
	if uint64(d.NewFiles)+uint64(d.InternalAdditional) > uint64(d.FileSlots-d.FileCount) || uint64(d.NewHashes)+uint64(d.InternalAdditional) > uint64(d.HashFree)+uint64(d.HashDeleted) {
		return &ArchiveCapacityError{Path: path, Demand: d}
	}
	return nil
}
