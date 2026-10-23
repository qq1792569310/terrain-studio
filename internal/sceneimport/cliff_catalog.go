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
}

func (c *cliffCatalog) text(index uint32, id cliff.FourCC, key string) (string, error) {
	f := CliffFieldSource{PaletteIndex: index, ID: string(id[:]), Field: key, Resource: c.resource, State: "missing-row"}
	fail := func(reason string) (string, error) {
		c.fields = append(c.fields, f)
		return "", &CliffFieldError{f, reason}
	}
	if c.table == nil || c.table.Row(f.ID) == nil {
		return fail("实际消费行缺失")
	}
	f.State = "missing-column"
	if !tableHasColumn(c.table, key) {
		return fail("实际消费列未声明")
	}
	f.State = "omitted"
	meta, ok := c.table.Cell(f.ID, key)
	if !ok {
		return fail("实际消费单元省略")
	}
	f.Cell = meta
	f.Raw = c.table.Get(f.ID, key)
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
		return fail("实际消费字符串为空")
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
	if raw == "_" || raw == "NOTH" {
		f.Kind = cliff.CliffTileNothing
		return f, nil
	}
	if len(raw) != 4 {
		return f, fmt.Errorf("地表引用%s不是四字ID/Nothing", raw)
	}
	f.Kind = cliff.CliffTileID
	copy(f.ID[:], raw)
	return f, nil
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
			v, e := c.text(need.PaletteIndex, need.ID, f.name)
			if e != nil {
				return nil, e
			}
			*f.dst, e = cliffTile(v)
			if e != nil {
				return nil, &CliffFieldError{c.fields[len(c.fields)-1], e.Error()}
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
