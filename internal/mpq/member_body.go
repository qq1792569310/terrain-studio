package mpq

import (
	"fmt"
	"os"

	"terrainstudiokaijuv3/internal/memberbody"
)

// ReadMemberBody 仅向支持者借用不可变句柄；普通归档读口仍先隔离输入。
// 缺失、尚未冻结和预算外正文保留原错误，不由空句柄代替未知事实。
func ReadMemberBody(archive Archive, name string) (memberbody.Body, error) {
	if reader, ok := archive.(interface {
		ReadMemberBody(string) (memberbody.Body, error)
	}); ok {
		return reader.ReadMemberBody(name)
	}
	data, err := archive.Read(name)
	if err != nil {
		return memberbody.Body{}, err
	}
	return memberbody.New(data), nil
}

func (a *memoryArchive) ReadMemberBody(name string) (memberbody.Body, error) {
	if err := validateFileName(name); err != nil {
		return memberbody.Body{}, err
	}
	if err := a.lock(); err != nil {
		return memberbody.Body{}, err
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.frozen {
		return memberbody.Body{}, ErrMemoryBaseNotFrozen
	}
	m := b.entries[memoryMemberKey(name)]
	if m != nil && m.cached {
		return m.data, nil
	}
	if (m != nil && m.hasKnown && !m.has) || b.frozenMissing(name) {
		return memberbody.Body{}, fmt.Errorf("mpq: 成员 %q：%w", name, os.ErrNotExist)
	}
	return memberbody.Body{}, fmt.Errorf("%w：%q", ErrMemoryMemberUnavailable, name)
}

// FrozenBodySet 仅供显式冷诊断核对存储身份；返回独立集合，不返回名称或可写正文。
func (b *MemoryBase) FrozenBodySet() (map[memberbody.Body]struct{}, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.frozen {
		return nil, ErrMemoryBaseNotFrozen
	}
	bodies := make(map[memberbody.Body]struct{}, len(b.entries))
	for _, member := range b.entries {
		if member.cached {
			bodies[member.data] = struct{}{}
		}
	}
	return bodies, nil
}
