package mpq

import (
	"fmt"
	"os"
)

// NamedMemberSnapshot 是脱离归档句柄后仍可只读查询的真实名称哈希快照。
// 实现不得保留查询时访问源归档或磁盘的能力，也不得向调用方暴露可变目录。
type NamedMemberSnapshot interface {
	Has(string) bool
}

// NamedMembersSnapshot 取得独立的名称事实；不支持时明确返回限制。
func NamedMembersSnapshot(a Archive) (NamedMemberSnapshot, error) {
	if source, ok := a.(interface {
		NamedMembersSnapshot() (NamedMemberSnapshot, error)
	}); ok {
		return source.NamedMembersSnapshot()
	}
	return nil, fmt.Errorf("归档实现未提供独立真实名称快照")
}

func (a *stormArchive) NamedMembersSnapshot() (NamedMemberSnapshot, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return nil, os.ErrClosed
	}
	if !a.readOnly || a.directoryVersion != 0 {
		return nil, fmt.Errorf("mpq: 真实名称快照只用于未修改的只读归档")
	}
	if a.namedLookup == nil && a.namedLookupErr == nil {
		a.namedLookup, a.namedLookupErr = a.lib.ReadNamedMembers(a.handle)
	}
	if a.namedLookupErr != nil {
		return nil, a.namedLookupErr
	}
	return a.namedLookup, nil
}

// HasNamedMember 检查实际名称哈希，不能将 StormLib 的索引入口当作真实名称。
// 其他归档实现若未提供此可选能力，返回明确限制而不是猜测。
func HasNamedMember(a Archive, name string) (bool, error) {
	if verifier, ok := a.(interface{ HasNamedMember(string) (bool, error) }); ok {
		return verifier.HasNamedMember(name)
	}
	return false, fmt.Errorf("归档实现未提供真实成员名称验证")
}

func (a *stormArchive) HasNamedMember(name string) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return false, os.ErrClosed
	}
	if err := validateFileName(name); err != nil {
		return false, err
	}
	if !a.readOnly || a.directoryVersion != 0 {
		return false, fmt.Errorf("mpq: 真实名称快照只用于未修改的只读归档")
	}
	if a.namedLookup == nil && a.namedLookupErr == nil {
		a.namedLookup, a.namedLookupErr = a.lib.ReadNamedMembers(a.handle)
	}
	if a.namedLookupErr != nil {
		// 整表可能含重复名称指向不同块；不放宽目录验证，改由原生查找
		// 决定实际成员，再核实其公开哈希。无法取得唯一信息时仍返回错误。
		return a.lib.HasNamedMemberByFileInfo(a.handle, name)
	}
	return a.namedLookup.Has(name), nil
}
