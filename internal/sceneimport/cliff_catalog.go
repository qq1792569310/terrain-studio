package sceneimport

import (
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
)

type CliffFieldSource struct {
	PaletteIndex                     uint32
	ID, Field, State, Raw, Effective string
	Cell                             slk.CellInfo
	Resource                         ResourceSource
}
type CliffFieldError struct {
	Field  CliffFieldSource
	Reason string
}

func (e *CliffFieldError) Error() string {
	return fmt.Sprintf("CliffTypes[%s/%d].%s（%s，K%s）：%s", e.Field.ID, e.Field.PaletteIndex, e.Field.Field, e.Field.State, e.Field.Cell.Token, e.Reason)
}

type cliffCatalog struct {
	table    *slk.Table
	resource ResourceSource
	fields   []CliffFieldSource
	// alias：表头行ID缺CliffTypes行时取行的替身ID（见cliffRowAlias）；字段来源仍记原表头ID。
	alias map[[4]byte]string
}

func (c *cliffCatalog) text(index uint32, id cliff.FourCC, key string) (string, error) {
	return c.textValue(index, id, key, false)
}

// 只允许tile getter消费已知空K字符串；缺行/列/单元及坏K仍独立报错。
func (c *cliffCatalog) textValue(index uint32, id cliff.FourCC, key string, empty bool) (string, error) {
	f := CliffFieldSource{PaletteIndex: index, ID: string(id[:]), Field: key, Resource: c.resource, State: "missing-row"}
	fail := func(reason string) (string, error) {
		c.fields = append(c.fields, f)
		return "", &CliffFieldError{f, reason}
	}
	row := f.ID
	if alias, ok := c.alias[[4]byte(id)]; ok {
		row = alias
	}
	if c.table == nil || c.table.Row(row) == nil {
		return fail("实际消费行缺失")
	}
	f.State = "missing-column"
	if !tableHasColumn(c.table, key) {
		return fail("实际消费列未声明")
	}
	f.State = "omitted"
	meta, ok := c.table.Cell(row, key)
	if !ok {
		return fail("实际消费单元省略")
	}
	f.Cell = meta
	f.Raw = c.table.Get(row, key)
	f.State = "invalid-type"
	if meta.MalformedQuote {
		f.State = "malformed-quote"
		return fail("原K引号损坏")
	}
	if meta.Kind != slk.CellString {
		return fail("目录/类型字段必须是原K字符串")
	}
	if f.Raw == "" {
		f.State = "empty"
		if !empty {
			return fail("实际消费字符串为空")
		}
	}
	if strings.HasPrefix(strings.ToUpper(f.Raw), "WESTRING_") {
		f.State = "unresolved-localization"
		return fail("WESTRING挂载尚未闭合，未伪造资源路径")
	}
	f.State = "value"
	f.Effective = f.Raw
	c.fields = append(c.fields, f)
	return f.Raw, nil
}
func cliffTile(raw string) (cliff.CliffTileField, error) {
	f := cliff.CliffTileField{Raw: raw}
	if raw == "NOTH" {
		f.Kind = cliff.CliffTileNothing
		return f, nil
	}
	if emptyCliffTile(raw) {
		f.Kind = cliff.CliffTileID
		return f, nil
	}
	if len(raw) != 4 {
		return f, fmt.Errorf("地表引用%s不是四字ID/Nothing", raw)
	}
	f.Kind = cliff.CliffTileID
	copy(f.ID[:], raw)
	return f, nil
}

func emptyCliffTile(raw string) bool { return raw == "" || raw[0] == 0 || raw[0] == '_' }

// 同50A3B0：Upper空/下划线递归Ground；Ground仍空时返回零FourCC，只有字面NOTH标记Nothing。
func (c *cliffCatalog) tile(index uint32, id cliff.FourCC, key string) (cliff.CliffTileField, error) {
	raw, err := c.textValue(index, id, key, true)
	if err != nil {
		return cliff.CliffTileField{}, err
	}
	field := len(c.fields) - 1
	if strings.EqualFold(key, "upperTile") && emptyCliffTile(raw) {
		resolved, err := c.tile(index, id, "groundTile")
		if err != nil {
			return cliff.CliffTileField{}, err
		}
		c.fields[field].State = "fallback-groundTile"
		c.fields[field].Effective = c.fields[len(c.fields)-1].Effective
		resolved.Raw = raw
		return resolved, nil
	}
	resolved, err := cliffTile(raw)
	if err != nil {
		return cliff.CliffTileField{}, &CliffFieldError{c.fields[field], err.Error()}
	}
	if emptyCliffTile(raw) {
		c.fields[field].State, c.fields[field].Effective = "zero-fourcc", "\x00\x00\x00\x00"
	}
	return resolved, nil
}

func (c *cliffCatalog) rows(requirements []cliff.CliffTypeRequirement) ([]cliff.CliffTypeRow, error) {
	rows := make([]cliff.CliffTypeRow, 0, len(requirements))
	for _, need := range requirements {
		r := cliff.CliffTypeRow{PaletteIndex: need.PaletteIndex, ID: need.ID}
		for _, f := range []struct {
			mask cliff.CliffFieldMask
			name string
			dst  *string
		}{{cliff.NeedModelStem, "cliffModelDir", &r.ModelStem}, {cliff.NeedRampStem, "rampModelDir", &r.RampStem}} {
			if need.Fields&f.mask == 0 {
				continue
			}
			v, e := c.text(need.PaletteIndex, need.ID, f.name)
			if e != nil {
				return nil, e
			}
			*f.dst = v + `\` + v
		}
		for _, f := range []struct {
			mask cliff.CliffFieldMask
			name string
			dst  *cliff.CliffTileField
		}{{cliff.NeedGroundTile, "groundTile", &r.GroundTile}, {cliff.NeedUpperTile, "upperTile", &r.UpperTile}} {
			if need.Fields&f.mask == 0 {
				continue
			}
			var e error
			*f.dst, e = c.tile(need.PaletteIndex, need.ID, f.name)
			if e != nil {
				return nil, e
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}
func (c *cliffCatalog) texture(index uint32, id cliff.FourCC) (string, error) {
	dir, e := c.text(index, id, "texDir")
	if e != nil {
		return "", e
	}
	file, e := c.text(index, id, "texFile")
	if e != nil {
		return "", e
	}
	return dir + `\` + file + ".blp", nil
}
