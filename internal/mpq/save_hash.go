package mpq

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"terrainstudiokaijuv3/internal/stormlib"
)

var ErrUnsafeArchiveWrite = errors.New("mpq: 无法安全保留归档未编辑成员")

func inspectSaveTableSafety(a Archive, names, writes []string) (stormlib.SaveTableSafety, error) {
	s, ok := a.(*stormArchive)
	if !ok {
		return stormlib.SaveTableSafety{}, fmt.Errorf("%w：归档实现不能核实完整哈希/块映射", ErrUnsafeArchiveWrite)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return stormlib.SaveTableSafety{}, os.ErrClosed
	}
	if s.directoryVersion != 0 {
		return stormlib.SaveTableSafety{}, fmt.Errorf("%w：必须在首次归档写入前核对共享数据块", ErrUnsafeArchiveWrite)
	}
	proof, err := s.lib.InspectSaveTableSafety(s.handle, names, writes)
	if err != nil {
		return proof, fmt.Errorf("%w：%w", ErrUnsafeArchiveWrite, err)
	}
	if len(proof.SharedWrites) > 0 {
		return proof, fmt.Errorf("%w：待更新成员 %s 与其他名称共享数据块；原生覆盖会连带改变未写成员，当前不拆分别名", ErrUnsafeArchiveWrite, strings.Join(proof.SharedWrites, ", "))
	}
	return proof, nil
}
