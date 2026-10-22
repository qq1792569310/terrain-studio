package mpq

import (
	"errors"
	"fmt"
	"os"
)

var ErrNameCoverage = errors.New("mpq: 无法证明归档真实名称覆盖完整")

// NameCoverage 在只读经典 MPQ 的完整哈希/块表上核对已知名称。
// 枚举可能只返回共享块的一个别名，不能用枚举长度或合成名称数代替证明。
// 共享块的所有名称均已明确时可完整；尚无名称覆盖的哈希和未寻址有效块计入未覆盖数。
// 不打开可写句柄，不改目录容量，也不将保存专用 SharedWrites 限制套到只读检查。
func NameCoverage(a Archive, names []string) (int, error) {
	if verifier, ok := a.(interface{ NameCoverage([]string) (int, error) }); ok {
		return verifier.NameCoverage(names)
	}
	s, ok := a.(*stormArchive)
	if !ok || s == nil {
		return 0, fmt.Errorf("%w：归档实现没有原生经典表证明", ErrNameCoverage)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0, fmt.Errorf("%w：%w", ErrNameCoverage, os.ErrClosed)
	}
	if !s.readOnly || s.directoryVersion != 0 {
		return 0, fmt.Errorf("%w：名称覆盖只能在未修改的只读归档上核实", ErrNameCoverage)
	}
	proof, err := s.lib.InspectNameCoverage(s.handle, names)
	if err != nil {
		return 0, fmt.Errorf("%w：%w", ErrNameCoverage, err)
	}
	unresolved := proof.UnknownHashes + proof.UnhashedBlocks
	if proof.AmbiguousHashes != 0 || proof.SpecialEntries != 0 {
		return unresolved, fmt.Errorf("%w：存在%d组重复名称哈希和%d个locale/platform或特殊成员；当前不能按这些变体逐项读取", ErrNameCoverage, proof.AmbiguousHashes, proof.SpecialEntries)
	}
	return unresolved, nil
}
