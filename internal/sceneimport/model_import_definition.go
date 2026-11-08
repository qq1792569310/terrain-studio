package sceneimport

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/obj"
)

func selectImportTemplate(previous *Prepared, definitions ordinaryDefinitions, kind string, requested [4]byte) ([4]byte, error) {
	usable := func(id [4]byte) (Profile, bool) {
		p := resolveProfile(id, 0, definitions.doodads, definitions.destructs, definitions.dmods, definitions.bmods)
		return p, p.Kind == kind && p.Error == "" && p.PathingKnown && p.ShadowKnown && p.WalkableKnown
	}
	if requested != ([4]byte{}) {
		if _, ok := usable(requested); !ok {
			return [4]byte{}, fmt.Errorf("%w：模板%s不是有效的%s类型", editdoc.ErrInvalidEdit, requested, kind)
		}
		return requested, nil
	}
	var fallback [4]byte
	for _, entry := range previous.ObjectCatalog {
		if entry.Kind != kind || entry.Variations == 0 {
			continue
		}
		_, mods, _ := objectDefinitionRow(entry.TypeID, definitions.doodads, definitions.destructs, definitions.dmods, definitions.bmods)
		if mods != nil && mods.BaseID(entry.TypeID) != entry.TypeID {
			continue
		}
		p, ok := usable(entry.TypeID)
		if !ok {
			continue
		}
		if nonePath(p.PathingAlive) && nonePath(p.PathingDead) && nonePath(p.Shadow) && !p.ModelShadow && !p.Walkable {
			return entry.TypeID, nil
		}
		if fallback == ([4]byte{}) {
			fallback = entry.TypeID
		}
	}
	if fallback == ([4]byte{}) {
		return fallback, fmt.Errorf("%w：当前对象定义中缺少有效的%s基础模板", editdoc.ErrUnsupported, kind)
	}
	return fallback, nil
}

func allocateImportedType(previous *Prepared, definitions ordinaryDefinitions, kind string) ([4]byte, error) {
	reserved := make(map[[4]byte]bool, len(previous.ObjectCatalog)+len(previous.imported))
	for _, e := range previous.ObjectCatalog {
		reserved[e.TypeID] = true
	}
	for id := range previous.imported {
		reserved[id] = true
	}
	for _, p := range previous.Placements {
		reserved[p.TypeID] = true
	}
	for _, p := range previous.Profiles {
		reserved[p.TypeID] = true
	}
	if previous.UnitItems != nil && previous.UnitItems.File != nil {
		for _, p := range previous.UnitItems.File.Placements {
			reserved[p.TypeID] = true
		}
	}
	for _, table := range []*obj.Table{definitions.dmods, definitions.bmods} {
		if table != nil {
			for _, e := range table.Entries {
				reserved[e.OldID], reserved[e.NewID] = true, true
			}
		}
	}
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const n = len(digits)
	prefix := byte('D')
	if kind == "destructible" {
		prefix = 'B'
	}
	for index := 0; index < n*n*n; index++ {
		id := [4]byte{prefix, digits[index/(n*n)], digits[index/n%n], digits[index%n]}
		if !reserved[id] {
			return id, nil
		}
	}
	return [4]byte{}, fmt.Errorf("%w：没有可用的%s四字节物编ID", editdoc.ErrUnsupported, kind)
}

func importedDefinition(table *obj.Table, template, id [4]byte, kind, name, model string, explicit bool) obj.Entry {
	prefix, scaleField, colorLevel := "d", "ddes", int32(1)
	colorFields := []string{"dvr1", "dvg1", "dvb1"}
	if kind == "destructible" {
		prefix, scaleField, colorLevel = "b", "bsca", 0
		colorFields = []string{"bvcr", "bvcg", "bvcb"}
	}
	var overrides []obj.Modification
	replaced := map[[4]byte]bool{}
	add := func(field string, value obj.Modification) {
		value.FieldID, value.EndMarker = [4]byte([]byte(field)), id
		replaced[value.FieldID] = true
		overrides = append(overrides, value)
	}
	add(prefix+"nam", obj.Modification{Type: obj.ValueString, String: name})
	add(prefix+"fil", obj.Modification{Type: obj.ValueString, String: model})
	add(prefix+"var", obj.Modification{Type: obj.ValueInt, Value: 1})
	add(scaleField, obj.Modification{Type: obj.ValueReal, Real: 1})
	add(prefix+"map", obj.Modification{Type: obj.ValueUnreal})
	add(prefix+"mar", obj.Modification{Type: obj.ValueUnreal})
	for _, field := range colorFields {
		add(field, obj.Modification{Type: obj.ValueInt, Value: 255, Level: colorLevel})
	}
	if !explicit {
		add(prefix+"ptx", obj.Modification{Type: obj.ValueString})
		if kind == "doodad" {
			add("dshd", obj.Modification{Type: obj.ValueInt})
		} else {
			add("bptd", obj.Modification{Type: obj.ValueString})
			add("bshd", obj.Modification{Type: obj.ValueString})
			add("bwal", obj.Modification{Type: obj.ValueInt})
			add("btxf", obj.Modification{Type: obj.ValueString})
		}
	}
	base := table.BaseID(template)
	entry := obj.Entry{OldID: base, NewID: id, Block: obj.CustomBlock}
	// 原版行仍为游戏可识别的父ID；自定义父链的有效字段按原级数／数据指针保留。
	type fieldKey struct {
		id         [4]byte
		level, ptr int32
	}
	covered := map[fieldKey]bool{}
	for current := template; current != base; {
		parent, ok := table.Find(current)
		if !ok {
			break
		}
		for _, mod := range parent.Mods {
			key := fieldKey{mod.FieldID, mod.Level, mod.DataPtr}
			if !replaced[mod.FieldID] && !covered[key] {
				mod.EndMarker = id
				entry.Mods = append(entry.Mods, mod)
			}
		}
		for _, mod := range parent.Mods {
			covered[fieldKey{mod.FieldID, mod.Level, mod.DataPtr}] = true
		}
		current = parent.OldID
	}
	entry.Mods = append(entry.Mods, overrides...)
	return entry
}
