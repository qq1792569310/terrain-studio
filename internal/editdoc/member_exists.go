package editdoc

import (
	"fmt"
	"terrainstudiokaijuv3/internal/mpq"
)

// has不扩originalReader必需合同；旧假读器仍可只提供read/close。
func (r archiveReader) has(name string) (bool, error) { return mpq.HasNamedMember(r.archive, name) }
func (r archiveReader) size(name string) (uint64, error) {
	found, e := r.has(name)
	if e != nil {
		return 0, e
	}
	if !found {
		return 0, ErrMemberNotFound
	}
	sized, ok := r.archive.(interface{ Size(string) (uint32, error) })
	if !ok {
		return 0, fmt.Errorf("%w：原归档没有独立成员大小查询", ErrUnsupported)
	}
	n, e := sized.Size(name)
	return uint64(n), e
}

// OriginalMemberSize在预冷分配前报价；无独立size能力绝不先read猜长度。
func (d *Document) OriginalMemberSize(name string) (uint64, error) {
	key, e := memberName(name)
	if e != nil {
		return 0, e
	}
	return d.originalMemberSizeKey(key)
}

func (d *Document) originalMemberSizeKey(key string) (uint64, error) {
	d.readMu.Lock()
	defer d.readMu.Unlock()
	if d.dead.Load() {
		return 0, ErrClosed
	}
	switch key {
	case "war3map.w3e":
		return uint64(len(d.rawTerrain)), nil
	case "war3map.doo":
		if !d.dooPresent {
			return 0, ErrMemberNotFound
		}
		return uint64(len(d.rawDoodads)), nil
	case "war3map.w3r":
		return staticOriginalSize(&d.regions)
	case "war3map.w3c":
		return staticOriginalSize(&d.cameras)
	case "war3mapunits.doo":
		return staticOriginalSize(&d.units.table)
	}
	if item := d.cache.items[key]; item != nil {
		return uint64(len(item.Value.(cacheEntry).data)), nil
	}
	r, ok := d.reader.(interface{ size(string) (uint64, error) })
	if !ok {
		return 0, fmt.Errorf("%w：原归档没有独立成员大小查询", ErrUnsupported)
	}
	return r.size(key)
}

// HasOriginalMember只查原始存在性，不读正文、改cache或授予作者写权限。
func (d *Document) HasOriginalMember(name string) (bool, error) {
	key, err := memberName(name)
	if err != nil {
		return false, err
	}
	return d.hasOriginalMemberKey(key)
}

func (d *Document) hasOriginalMemberKey(key string) (bool, error) {
	d.readMu.Lock()
	defer d.readMu.Unlock()
	if d.dead.Load() {
		return false, ErrClosed
	}
	switch key {
	case "war3map.w3e":
		return true, nil
	case "war3map.doo":
		return d.dooPresent, nil
	case "war3map.w3r":
		return d.regions.present, d.regions.readErr
	case "war3map.w3c":
		return d.cameras.present, d.cameras.readErr
	case "war3mapunits.doo":
		return d.units.table.present, d.units.table.readErr
	}
	r, ok := d.reader.(interface{ has(string) (bool, error) })
	if !ok {
		return false, fmt.Errorf("%w：原归档没有独立成员存在查询", ErrUnsupported)
	}
	return r.has(key)
}
