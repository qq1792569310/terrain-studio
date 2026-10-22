package stormlib

import (
	"encoding/binary"
	"fmt"
	"slices"
)

// SaveTableSafety proves preservation constraints from copies of the public
// classic MPQ hash/block tables. Enumeration alone is insufficient: multiple
// names can address one block even when the enumerator supplies only one name.
type SaveTableSafety struct {
	CanRehash       bool
	UnknownHashes   int
	SharedBlocks    int
	UnhashedBlocks  int
	AmbiguousHashes int
	SpecialEntries  int
	SharedWrites    []string
}

func (l *Lib) InspectSaveTableSafety(h Handle, names, writes []string) (SaveTableSafety, error) {
	return l.inspectSaveTableSafety(h, names, writes, nil)
}

// InspectNameCoverage 仅作只读覆盖核实。形似 File########.xxx 的候选
// 必须先具有真实名称哈希，才能计入覆盖；索引方式可读本身不是名称证明。
// 保存入口不调用此路径，仍保留其原有的合成入口过滤规则。
func (l *Lib) InspectNameCoverage(h Handle, names []string) (SaveTableSafety, error) {
	var lookup *NamedMemberLookup
	var verified []string
	for _, name := range names {
		if !IsSyntheticName(name) {
			continue
		}
		if lookup == nil {
			var err error
			lookup, err = l.ReadNamedMembers(h)
			if err != nil {
				return SaveTableSafety{}, fmt.Errorf("stormlib: 无法核实索引形状候选的真实名称：%w", err)
			}
		}
		if lookup.Has(name) {
			verified = append(verified, name)
		}
	}
	return l.inspectSaveTableSafety(h, names, nil, verified)
}

func (l *Lib) inspectSaveTableSafety(h Handle, names, writes, verifiedSynthetic []string) (SaveTableSafety, error) {
	bad := func() (SaveTableSafety, error) {
		return SaveTableSafety{}, fmt.Errorf("stormlib: 无法取得完整有效的经典 MPQ 哈希/块映射，不能证明保存时保留未编辑成员")
	}
	size, err := l.fileInfoDWORD(h, sfileMpqHeaderSize)
	if err != nil || size != 32 {
		return bad()
	}
	header, ok := l.directoryInfoBytes(h, sfileMpqHeader, 32)
	if !ok || string(header[:4]) != "MPQ\x1a" || binary.LittleEndian.Uint16(header[12:]) != 0 {
		return bad()
	}
	nh, err := l.fileInfoDWORD(h, sfileMpqHashTableSize)
	if err != nil || nh == 0 || nh > maxDirectoryEntries || nh&(nh-1) != 0 || nh != binary.LittleEndian.Uint32(header[24:]) {
		return bad()
	}
	nb, err := l.fileInfoDWORD(h, sfileMpqBlockTableSize)
	if err != nil || nb == 0 || nb > maxDirectoryEntries || nb != binary.LittleEndian.Uint32(header[28:]) {
		return bad()
	}
	hashes, ok := l.directoryInfoBytes(h, sfileMpqHashTable, nh*16)
	if !ok {
		return bad()
	}
	blocks, ok := l.directoryInfoBytes(h, sfileMpqBlockTable, nb*16)
	if !ok {
		return bad()
	}
	return inspectSaveTablesWithVerifiedNames(hashes, blocks, names, writes, verifiedSynthetic)
}

func inspectSaveTables(hashes, blocks []byte, names, writes []string) (SaveTableSafety, error) {
	return inspectSaveTablesWithVerifiedNames(hashes, blocks, names, writes, nil)
}
func inspectSaveTablesWithVerifiedNames(hashes, blocks []byte, names, writes, verifiedSynthetic []string) (SaveTableSafety, error) {
	out := SaveTableSafety{CanRehash: true}
	if len(hashes)%16 != 0 || len(blocks)%16 != 0 {
		return out, fmt.Errorf("stormlib: 保存表结构截断")
	}
	nameHash := func(name string) [2]uint32 { return [2]uint32{mpqNameHash(name, 0x100), mpqNameHash(name, 0x200)} }
	known := map[[2]uint32]bool{}
	for _, name := range names {
		if !IsSyntheticName(name) {
			known[nameHash(name)] = true
		}
	}
	for _, name := range verifiedSynthetic {
		known[nameHash(name)] = true
	}
	refs := map[uint32]int{}
	byHash := map[[2]uint32][]uint32{}
	for at := 0; at < len(hashes); at += 16 {
		h := hashes[at : at+16]
		block := binary.LittleEndian.Uint32(h[12:])
		if block == 0xffffffff || block == 0xfffffffe {
			continue
		}
		if uint64(block) >= uint64(len(blocks)/16) {
			return out, fmt.Errorf("stormlib: 保存表的块索引%d越界", block)
		}
		flags := binary.LittleEndian.Uint32(blocks[int(block)*16+12:])
		if flags&mpqFileExists == 0 {
			return out, fmt.Errorf("stormlib: 有效名称指向非有效块%d，不能证明写入保留", block)
		}
		key := [2]uint32{binary.LittleEndian.Uint32(h), binary.LittleEndian.Uint32(h[4:])}
		refs[block]++
		byHash[key] = append(byHash[key], block)
		if !known[key] {
			out.UnknownHashes++
		}
		if binary.LittleEndian.Uint16(h[8:]) != 0 || h[10] != 0 || flags&(0x00100000|0x02000000) != 0 {
			out.SpecialEntries++
		}
	}
	for _, n := range refs {
		if n > 1 {
			out.SharedBlocks++
		}
	}
	for at := 0; at < len(blocks); at += 16 {
		if binary.LittleEndian.Uint32(blocks[at+12:])&mpqFileExists != 0 && refs[uint32(at/16)] == 0 {
			out.UnhashedBlocks++
		}
	}
	for _, entries := range byHash {
		if len(entries) > 1 {
			out.AmbiguousHashes++
		}
	}
	out.CanRehash = out.UnknownHashes == 0 && out.SharedBlocks == 0 && out.UnhashedBlocks == 0 && out.AmbiguousHashes == 0 && out.SpecialEntries == 0
	// StormLib invalidates/regenerates its internal members during Flush. Their
	// aliases require the same protection even when absent from caller writes.
	targets := append(slices.Clone(writes), "(listfile)", "(attributes)", "(signature)")
	seen := map[[2]uint32]bool{}
	for _, name := range targets {
		key := nameHash(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		for _, block := range byHash[key] {
			if refs[block] > 1 {
				out.SharedWrites = append(out.SharedWrites, name)
				break
			}
		}
	}
	slices.Sort(out.SharedWrites)
	return out, nil
}
