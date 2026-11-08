package sceneimport

import (
	"sort"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
)

// ObjectCatalogEntry仅声明类型元数据，不能据目录条目授予模型或编辑资格。
type ObjectCatalogEntry struct {
	TypeID     [4]byte
	Name, Kind string
	Variations int32
}

// 与普通profile共用原doodad优先、物编父链及destructible回退，不按tileset过滤。
func objectDefinitionRow(id [4]byte, d, b *slk.Table, dm, bm *obj.Table) (map[string]string, *obj.Table, string) {
	if d != nil {
		base := id
		if dm != nil {
			base = dm.BaseID(id)
		}
		if row := d.Row(string(base[:])); row != nil {
			return row, dm, "doodad"
		}
		if row := d.Row(string(id[:])); row != nil {
			return row, dm, "doodad"
		}
	}
	base := id
	if bm != nil {
		base = bm.BaseID(id)
	}
	if b != nil {
		return b.Row(string(base[:])), bm, "destructible"
	}
	return nil, bm, "destructible"
}

func buildObjectCatalog(d, b *slk.Table, dm, bm *obj.Table) []ObjectCatalogEntry {
	ids := map[[4]byte]bool{}
	for _, table := range []*slk.Table{d, b} {
		if table != nil {
			for name := range table.ByID {
				if len(name) == 4 {
					ids[[4]byte([]byte(name))] = true
				}
			}
		}
	}
	for _, table := range []*obj.Table{dm, bm} {
		if table != nil {
			for _, entry := range table.Entries {
				id := entry.NewID
				if id == ([4]byte{}) {
					id = entry.OldID
				}
				ids[id] = true
			}
		}
	}
	out := make([]ObjectCatalogEntry, 0, len(ids))
	for id := range ids {
		row, mods, kind := objectDefinitionRow(id, d, b, dm, bm)
		if row == nil {
			continue
		}
		entry := ObjectCatalogEntry{TypeID: id, Name: row["name"], Kind: kind, Variations: 1}
		prefix := "d"
		if kind == "destructible" {
			prefix = "b"
		}
		raw := strings.TrimSpace(row["numvar"])
		if raw != "" {
			n, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || n < 0 {
				entry.Variations = 0
			} else {
				entry.Variations = max(1, int32(n))
			}
		}
		if mods != nil {
			if name, ok := mods.ResolveString(id, prefix+"nam"); ok {
				entry.Name = name
			}
			if value, ok := findModification(mods, id, prefix+"var"); ok {
				entry.Variations = 0
				if value.Type == obj.ValueInt && value.Value >= 0 {
					entry.Variations = max(1, value.Value)
				}
			}
		}
		// 目录只拥有名称本身，不借子串间接保留整张临时定义表的文本。
		entry.Name = strings.Clone(entry.Name)
		out = append(out, entry)
	}
	sortObjectCatalog(out)
	return out
}

func sortObjectCatalog(catalog []ObjectCatalogEntry) {
	sort.Slice(catalog, func(a, b int) bool { return string(catalog[a].TypeID[:]) < string(catalog[b].TypeID[:]) })
}
