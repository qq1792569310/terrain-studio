package mpq

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"

	"terrainstudiokaijuv3/internal/memberbody"
	"terrainstudiokaijuv3/internal/stormlib"
)

const DefaultMemoryBaseBytes int64 = 256 << 20

const memoryBaseWarningDetails = 24

var (
	ErrMemoryBaseNotFrozen     = errors.New("mpq: 内存地图基底尚未冻结")
	ErrMemoryMemberUnavailable = errors.New("mpq: 成员未保存在内存地图基底中")
	ErrMemoryBaseReadOnly      = errors.New("mpq: 内存地图基底只读")
)

// MemoryBase 在加载期间捕获地图成员，冻结后彻底解除源归档引用。
// 它不关闭调用方的源归档；预算外、匿名和读取失败的成员不会伪装成缺失。
type MemoryBase struct {
	mu              sync.RWMutex
	path, sha256    string
	source          Archive
	maxBytes, bytes int64
	entries         map[string]*memoryMember
	names           []string
	enumerationErr  error
	named           NamedMemberSnapshot
	coverageNames   []string
	coverageCount   int
	coverageErr     error
	warnings        []string
	warningCount    int
	frozen          bool
}

type memoryMember struct {
	name                                     string
	data                                     memberbody.Body
	cached, has, hasKnown, named, namedKnown bool
	size                                     uint32
	sizeKnown                                bool
	err                                      error
}

// MemoryBaseStats 只统计持有的成员正文，目录和 Go 对象另有少量开销。
type MemoryBaseStats struct {
	Bytes, MaxBytes                             int64
	CachedMembers, KnownMembers, MissingMembers int
	WarningCount                                int
	Frozen                                      bool
}

// NewMemoryBase 返回基底及加载期间使用的捕获视图，不接管原归档的关闭责任。
func NewMemoryBase(archive Archive, sha256 string, maxBytes int64) (*MemoryBase, Archive) {
	if maxBytes <= 0 {
		maxBytes = DefaultMemoryBaseBytes
	}
	b := &MemoryBase{source: archive, sha256: sha256, maxBytes: maxBytes, entries: map[string]*memoryMember{}}
	if archive != nil {
		b.path = archive.Path()
	}
	return b, &memoryArchive{base: b}
}

func (b *MemoryBase) Path() string   { return b.path }
func (b *MemoryBase) SHA256() string { return b.sha256 }

// Verify 只核对冻结时保存的身份，不访问磁盘或重新计算源文件哈希。
func (b *MemoryBase) Verify(expected string) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.frozen {
		return ErrMemoryBaseNotFrozen
	}
	if b.sha256 == "" || !strings.EqualFold(b.sha256, expected) {
		return fmt.Errorf("mpq: 内存地图基底身份不匹配")
	}
	return nil
}

func (b *MemoryBase) Warnings() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := slices.Clone(b.warnings)
	if remaining := b.warningCount - len(out); remaining > 0 {
		out = append(out, fmt.Sprintf("另有 %d 条内存基底限制未逐项列出（总计 %d 条）", remaining, b.warningCount))
	}
	return out
}

func (b *MemoryBase) Stats() MemoryBaseStats {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := MemoryBaseStats{Bytes: b.bytes, MaxBytes: b.maxBytes, KnownMembers: len(b.entries), WarningCount: b.warningCount, Frozen: b.frozen}
	for _, m := range b.entries {
		if m.cached {
			out.CachedMembers++
		}
		if m.hasKnown && !m.has {
			out.MissingMembers++
		}
	}
	return out
}

// Freeze 优先保留预览实际读取的正文，再以剩余预算补齐可枚举的真实名称。
// 补齐失败作为可报告限制保留，不使已经成功的普通预览失败。
func (b *MemoryBase) Freeze() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.frozen {
		return nil
	}
	if b.source == nil {
		return fmt.Errorf("mpq: 内存地图基底没有源归档")
	}
	defer func() { b.source = nil; b.frozen = true }()
	var err error
	b.named, err = NamedMembersSnapshot(b.source)
	if err != nil {
		b.warn("真实名称快照不可用：%v", err)
	}
	names, err := b.source.Enumerate()
	b.enumerationErr = err
	if err != nil {
		b.warn("枚举地图成员失败：%v", err)
	}
	b.names = slices.Clone(names)
	for _, name := range names {
		m := b.member(name)
		if !m.namedKnown {
			m.named, err = b.namedMember(name)
			m.namedKnown = err == nil
			if err != nil {
				b.warn("无法核实成员 %q 的真实名称：%v", name, err)
				continue
			}
		}
		if !m.named {
			continue
		}
		m.has, m.hasKnown = true, true
		if m.cached {
			continue
		}
		if sized, ok := b.source.(interface{ Size(string) (uint32, error) }); ok {
			m.size, err = sized.Size(name)
			m.sizeKnown = err == nil
			if err != nil {
				b.warn("读取成员 %q 大小失败：%v", name, err)
				continue
			}
			if int64(m.size) > b.maxBytes-b.bytes {
				b.warn("成员 %q 超过剩余内存预算，未缓存正文", name)
				continue
			}
		}
		data, readErr := b.source.Read(name)
		if readErr != nil {
			m.err = readErr
			b.warn("缓存成员 %q 失败：%v", name, readErr)
			continue
		}
		if !b.capture(m, data) {
			b.warn("成员 %q 超过剩余内存预算，未缓存正文", name)
		}
	}
	// 已知的真实别名一并参与源表证明，不能以枚举长度假装覆盖完整。
	var known []string
	for _, m := range b.entries {
		if !m.namedKnown {
			m.named, err = b.namedMember(m.name)
			m.namedKnown = err == nil
		}
		if m.namedKnown && m.named {
			known = append(known, m.name)
		}
	}
	b.coverageNames = normalizedMemoryNames(known)
	b.coverageCount, b.coverageErr = NameCoverage(b.source, known)
	if b.coverageErr != nil {
		b.warn("地图名称覆盖证明不可用：%v", b.coverageErr)
	} else if b.coverageCount != 0 {
		b.warn("地图仍有 %d 项名称未覆盖，未缓存名称的读取不会回退源文件", b.coverageCount)
	}
	return nil
}

func (b *MemoryBase) Open() (Archive, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.frozen {
		return nil, ErrMemoryBaseNotFrozen
	}
	return &memoryArchive{base: b}, nil
}

func (b *MemoryBase) warn(format string, args ...any) {
	b.warningCount++
	// 大地图的预算外资源可能有数千项，只保留固定数量明细和总计。
	if len(b.warnings) < memoryBaseWarningDetails {
		b.warnings = append(b.warnings, fmt.Sprintf(format, args...))
	}
}

func (b *MemoryBase) member(name string) *memoryMember {
	key := memoryMemberKey(name)
	if m := b.entries[key]; m != nil {
		return m
	}
	m := &memoryMember{name: name}
	b.entries[key] = m
	return m
}

func (b *MemoryBase) capture(m *memoryMember, data []byte) bool {
	m.has, m.hasKnown, m.sizeKnown, m.size = true, true, true, uint32(len(data))
	if m.cached {
		return true
	}
	if int64(len(data)) > b.maxBytes-b.bytes {
		return false
	}
	m.data, m.cached, m.err = memberbody.New(data), true, nil
	b.bytes += int64(len(data))
	return true
}

func (b *MemoryBase) namedMember(name string) (bool, error) {
	if b.named != nil {
		return b.named.Has(name), nil
	}
	return HasNamedMember(b.source, name)
}

func (b *MemoryBase) frozenMissing(name string) bool {
	// 索引形状名称即使没有真实名称哈希，也可能仍是可读入口。
	return b.named != nil && !stormlib.IsSyntheticName(name) && !b.named.Has(name)
}

type memoryArchive struct {
	base   *MemoryBase
	mu     sync.Mutex
	closed bool
}

func (a *memoryArchive) Path() string { return a.base.path }
func (a *memoryArchive) lock() error {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return os.ErrClosed
	}
	return nil
}

func (a *memoryArchive) Read(name string) ([]byte, error) {
	if err := validateFileName(name); err != nil {
		return nil, err
	}
	if err := a.lock(); err != nil {
		return nil, err
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.frozen {
		m := b.entries[memoryMemberKey(name)]
		if m != nil && m.cached {
			return m.data.Copy(), nil
		}
		if (m != nil && m.hasKnown && !m.has) || b.frozenMissing(name) {
			return nil, fmt.Errorf("mpq: 成员 %q：%w", name, os.ErrNotExist)
		}
		return nil, fmt.Errorf("%w：%q", ErrMemoryMemberUnavailable, name)
	}
	if b.source == nil {
		return nil, os.ErrClosed
	}
	data, err := b.source.Read(name)
	m := b.member(name)
	if err == nil {
		if !b.capture(m, data) && m.err == nil {
			m.err = ErrMemoryMemberUnavailable
			b.warn("已读取成员 %q 超过剩余内存预算，后续编辑无法从基底重新读取", name)
		}
	} else {
		m.err = err
		missing := errors.Is(err, os.ErrNotExist)
		if !missing && !stormlib.IsSyntheticName(name) {
			// StormLib 缺失错误未必映射到 os.ErrNotExist，以真实名称哈希补证。
			if present, namedErr := HasNamedMember(b.source, name); namedErr == nil {
				m.named, m.namedKnown = present, true
				missing = !present
			}
		}
		if missing {
			m.has, m.hasKnown = false, true
		} else {
			b.warn("读取成员 %q 失败：%v", name, err)
		}
	}
	return data, err
}

func (a *memoryArchive) ReadBuffer(name string, buffer []byte) ([]byte, error) {
	data, err := a.Read(name)
	if err != nil {
		return nil, err
	}
	return append(buffer[:0], data...), nil
}

func (a *memoryArchive) Has(name string) bool {
	if validateFileName(name) != nil {
		return false
	}
	if a.lock() != nil {
		return false
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.Lock()
	defer b.mu.Unlock()
	if m := b.entries[memoryMemberKey(name)]; b.frozen {
		if m != nil && m.hasKnown {
			return m.has
		}
		return b.named != nil && b.named.Has(name)
	}
	if b.source == nil {
		return false
	}
	m := b.member(name)
	m.has, m.hasKnown = b.source.Has(name), true
	return m.has
}

func (a *memoryArchive) HasNamedMember(name string) (bool, error) {
	if err := validateFileName(name); err != nil {
		return false, err
	}
	if err := a.lock(); err != nil {
		return false, err
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.Lock()
	defer b.mu.Unlock()
	if m := b.entries[memoryMemberKey(name)]; m != nil && m.namedKnown {
		return m.named, nil
	}
	if b.frozen {
		if b.named != nil {
			return b.named.Has(name), nil
		}
		return false, fmt.Errorf("%w：无法核实真实名称 %q", ErrMemoryMemberUnavailable, name)
	}
	if b.source == nil {
		return false, os.ErrClosed
	}
	present, err := HasNamedMember(b.source, name)
	if err == nil {
		m := b.member(name)
		m.named, m.namedKnown = present, true
	}
	return present, err
}

func (a *memoryArchive) Size(name string) (uint32, error) {
	if err := validateFileName(name); err != nil {
		return 0, err
	}
	if err := a.lock(); err != nil {
		return 0, err
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.Lock()
	defer b.mu.Unlock()
	if m := b.entries[memoryMemberKey(name)]; m != nil && m.sizeKnown {
		return m.size, nil
	}
	if b.frozen {
		if m := b.entries[memoryMemberKey(name)]; (m != nil && m.hasKnown && !m.has) || b.frozenMissing(name) {
			return 0, fmt.Errorf("mpq: 成员 %q：%w", name, os.ErrNotExist)
		}
		return 0, fmt.Errorf("%w：%q 的大小未知", ErrMemoryMemberUnavailable, name)
	}
	if b.source == nil {
		return 0, os.ErrClosed
	}
	if sized, ok := b.source.(interface{ Size(string) (uint32, error) }); ok {
		size, err := sized.Size(name)
		if err == nil {
			m := b.member(name)
			m.size, m.sizeKnown, m.has, m.hasKnown = size, true, true, true
		}
		return size, err
	}
	return 0, fmt.Errorf("mpq: 源归档未提供成员大小查询")
}

func (a *memoryArchive) Enumerate() ([]string, error) {
	if err := a.lock(); err != nil {
		return nil, err
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.frozen {
		return slices.Clone(b.names), b.enumerationErr
	}
	if b.source == nil {
		return nil, os.ErrClosed
	}
	names, err := b.source.Enumerate()
	b.names, b.enumerationErr = slices.Clone(names), err
	return slices.Clone(names), err
}

func (a *memoryArchive) NameCoverage(names []string) (int, error) {
	if err := a.lock(); err != nil {
		return 0, err
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.frozen {
		if b.source == nil {
			return 0, os.ErrClosed
		}
		return NameCoverage(b.source, names)
	}
	if !slices.Equal(normalizedMemoryNames(names), b.coverageNames) {
		return 0, fmt.Errorf("%w：请求名称集合不同于冻结证明", ErrNameCoverage)
	}
	return b.coverageCount, b.coverageErr
}

func (a *memoryArchive) NamedMembersSnapshot() (NamedMemberSnapshot, error) {
	if err := a.lock(); err != nil {
		return nil, err
	}
	defer a.mu.Unlock()
	b := a.base
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.named != nil {
		return b.named, nil
	}
	if !b.frozen && b.source != nil {
		return NamedMembersSnapshot(b.source)
	}
	return nil, fmt.Errorf("mpq: 冻结基底没有完整真实名称快照")
}

func (a *memoryArchive) Upsert(string, []byte) error  { return a.readOnly() }
func (a *memoryArchive) Remove(string) error          { return a.readOnly() }
func (a *memoryArchive) Flush() error                 { return a.readOnly() }
func (a *memoryArchive) SetMaxFileCount(uint32) error { return a.readOnly() }
func (a *memoryArchive) readOnly() error {
	if err := a.lock(); err != nil {
		return err
	}
	defer a.mu.Unlock()
	return ErrMemoryBaseReadOnly
}
func (a *memoryArchive) Close() error { a.mu.Lock(); defer a.mu.Unlock(); a.closed = true; return nil }

// 归档成员是原始字节串，只折叠 ASCII 和斜杠，保持旧 ANSI/GBK 名称互异。
func memoryMemberKey(name string) string {
	data := []byte(name)
	for i, c := range data {
		if c >= 'A' && c <= 'Z' {
			data[i] = c + ('a' - 'A')
		} else if c == '/' {
			data[i] = '\\'
		}
	}
	return string(data)
}

func normalizedMemoryNames(names []string) []string {
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[memoryMemberKey(name)] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
