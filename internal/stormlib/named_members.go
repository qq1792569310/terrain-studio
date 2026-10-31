package stormlib

import (
	"encoding/binary"
	"errors"
	"fmt"
	"syscall"
)

// HasNamedMemberByFileInfo 仅在经典归档的整表快照不可用时核实一个名字。
// StormLib 优先按真实名称打开，未命中才退回索引；公开的哈希信息属于实际
// 打开的成员。必须完整取得唯一哈希条目，否则保留错误，不能推断为匿名。
func (l *Lib) HasNamedMemberByFileInfo(h Handle, name string) (named bool, err error) {
	headerSize, err := l.fileInfoDWORD(h, sfileMpqHeaderSize)
	if err != nil || headerSize != 32 {
		return false, fmt.Errorf("stormlib: 单成员名称核实需要可读取的经典归档头：%w", errors.Join(err, ErrNamedMemberUnverifiable))
	}
	header, ok := l.directoryInfoBytes(h, sfileMpqHeader, 32)
	if !ok || string(header[:4]) != "MPQ\x1a" || binary.LittleEndian.Uint16(header[12:]) != 0 {
		return false, ErrNamedMemberUnverifiable
	}
	file, err := l.OpenFileEx(h, name, SFileOpenFromMpq)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		// 原生按名称散列查找未命中即本归档无此成员（与Storm归档链同语义），交由下一归档；
		// 保护图常见：(listfile)写了名字而哈希表根本没有该散列。
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("stormlib: 打开名称核实成员 %q：%w", name, err)
	}
	defer func() { err = errors.Join(err, l.CloseFile(file)) }()
	const hashIndexClass, nameHashAClass, nameHashBClass = 43, 44, 45
	index, err := l.fileInfoDWORD(file, hashIndexClass)
	if err != nil || index >= binary.LittleEndian.Uint32(header[24:]) {
		return false, fmt.Errorf("stormlib: 成员 %q 无法对应唯一有效哈希条目：%w", name, errors.Join(err, ErrNamedMemberUnverifiable))
	}
	one, err := l.fileInfoDWORD(file, nameHashAClass)
	if err != nil {
		return false, fmt.Errorf("stormlib: 读取成员 %q 的名称哈希A：%w", name, err)
	}
	two, err := l.fileInfoDWORD(file, nameHashBClass)
	if err != nil {
		return false, fmt.Errorf("stormlib: 读取成员 %q 的名称哈希B：%w", name, err)
	}
	return one == mpqNameHash(name, 0x100) && two == mpqNameHash(name, 0x200), nil
}

// ErrNamedMemberUnverifiable 表示公开信息不足以证明成员的真实名称。
var ErrNamedMemberUnverifiable = errors.New("无法可靠核实成员真实名称")

// NamedMemberLookup 只保存经典 MPQ 有效成员的名称哈希，不读取原生结构指针。
// 用于区分真实名称与 OpenFileEx 在名称不存在时提供的 File######## 索引入口。
type NamedMemberLookup struct{ hashes map[[2]uint32]struct{} }

func (l *Lib) ReadNamedMembers(h Handle) (*NamedMemberLookup, error) {
	fail := func() (*NamedMemberLookup, error) {
		return nil, fmt.Errorf("stormlib: 无法从有效经典 MPQ 元数据确认真实成员名称")
	}
	headerSize, err := l.fileInfoDWORD(h, sfileMpqHeaderSize)
	if err != nil || headerSize != 32 {
		return fail()
	}
	header, ok := l.directoryInfoBytes(h, sfileMpqHeader, 32)
	if !ok || string(header[:4]) != "MPQ\x1a" || binary.LittleEndian.Uint16(header[12:]) != 0 {
		return fail()
	}
	hashCount, err := l.fileInfoDWORD(h, sfileMpqHashTableSize)
	if err != nil || hashCount == 0 || hashCount > maxDirectoryEntries || hashCount&(hashCount-1) != 0 || hashCount != binary.LittleEndian.Uint32(header[24:]) {
		return fail()
	}
	blockCount, err := l.fileInfoDWORD(h, sfileMpqBlockTableSize)
	if err != nil || blockCount == 0 || blockCount > maxDirectoryEntries || blockCount != binary.LittleEndian.Uint32(header[28:]) {
		return fail()
	}
	hashes, ok := l.directoryInfoBytes(h, sfileMpqHashTable, hashCount*16)
	if !ok {
		return fail()
	}
	blocks, ok := l.directoryInfoBytes(h, sfileMpqBlockTable, blockCount*16)
	if !ok {
		return fail()
	}
	if _, ok := classicDirectoryIndices(hashes, blocks, binary.LittleEndian.Uint32(header[8:])); !ok {
		return fail()
	}
	lookup := &NamedMemberLookup{hashes: map[[2]uint32]struct{}{}}
	for offset := 0; offset < len(hashes); offset += 16 {
		entry := hashes[offset : offset+16]
		index := binary.LittleEndian.Uint32(entry[12:])
		if index == 0xffffffff || index == 0xfffffffe || binary.LittleEndian.Uint32(blocks[int(index)*16+12:])&mpqFileExists == 0 {
			continue
		}
		lookup.hashes[[2]uint32{binary.LittleEndian.Uint32(entry), binary.LittleEndian.Uint32(entry[4:])}] = struct{}{}
	}
	return lookup, nil
}

func (v *NamedMemberLookup) Has(name string) bool {
	_, exists := v.hashes[[2]uint32{mpqNameHash(name, 0x100), mpqNameHash(name, 0x200)}]
	return exists
}

// 经典 MPQ 名称散列：与 StormLib SBaseCommon.cpp 的 HashString 一致，
// 仅按字节折叠 ASCII 和斜杠，绝不转换旧 ANSI/GBK 名称的 Unicode 大小写。
// https://github.com/ladislav-zezula/StormLib/blob/master/src/SBaseCommon.cpp
var mpqNameHashTable = func() [0x500]uint32 {
	var table [0x500]uint32
	seed := uint32(0x100001)
	for low := 0; low < 256; low++ {
		for n := low; n < len(table); n += 256 {
			seed = (seed*125 + 3) % 0x2aaaab
			high := (seed & 0xffff) << 16
			seed = (seed*125 + 3) % 0x2aaaab
			table[n] = high | (seed & 0xffff)
		}
	}
	return table
}()

func mpqNameHash(name string, kind uint32) uint32 {
	one, two := uint32(0x7fed7fed), uint32(0xeeeeeeee)
	for i := 0; i < len(name); i++ {
		c := uint32(name[i])
		if c == 0 {
			break
		}
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		} else if c == '/' {
			c = '\\'
		}
		one = mpqNameHashTable[kind+c] ^ (one + two)
		two = c + one + two + (two << 5) + 3
	}
	return one
}
