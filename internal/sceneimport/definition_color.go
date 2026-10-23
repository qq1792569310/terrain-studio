package sceneimport

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/war3/obj"
)

// 字段路由来自54ABF0/502AE0/515730与实际metadata；稀疏白色和父链
// 参考V2 doodad_color.go。坏非空/坏typed覆盖不能退回白色冒完整支持。
func definitionColor(row map[string]string, table *obj.Table, id [4]byte, kind string, variation int32) ([3]byte, string, error) {
	rgb := [3]byte{255, 255, 255}
	sources := [3]string{}
	if kind == "doodad" && (variation < 0 || variation >= 10) {
		return rgb, "", fmt.Errorf("%s颜色variation %d不在原10项定义域", id, variation)
	}
	for c, channel := range []string{"r", "g", "b"} {
		column := "color" + channel
		if kind == "doodad" {
			column = fmt.Sprintf("vert%s%02d", channel, variation+1)
		}
		value, present := row[column]
		if !present && kind == "doodad" {
			// 原表是01；仅显式存在非补零列时接V2旧表拼写，不合并客户端表。
			alias := "vert" + channel + strconv.Itoa(int(variation+1))
			if v, ok := row[alias]; ok {
				column, value = alias, v
			}
		}
		value = strings.TrimSpace(value)
		if value == "" || value == "_" || value == "-" {
			sources[c] = column + "=V2稀疏白色"
			continue
		}
		n, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 255 || math.Trunc(n) != n {
			return rgb, "", fmt.Errorf("%s.%s=%q不是0..255整数颜色", id, column, value)
		}
		rgb[c], sources[c] = byte(n), column
	}
	var chain []*obj.Entry
	seen := map[[4]byte]bool{}
	for current := id; table != nil; {
		if seen[current] {
			return rgb, "", fmt.Errorf("%s颜色继承成环", id)
		}
		seen[current] = true
		entry, ok := table.Find(current)
		if !ok {
			break
		}
		chain = append(chain, entry)
		if entry.OldID == current || entry.OldID == ([4]byte{}) {
			break
		}
		current = entry.OldID
	}
	fields := [3]string{"bvcr", "bvcg", "bvcb"}
	if kind == "doodad" {
		fields = [3]string{"dvr1", "dvg1", "dvb1"}
	}
	for n := len(chain) - 1; n >= 0; n-- {
		for _, mod := range chain[n].Mods {
			for c, field := range fields {
				if mod.FieldString() != field {
					continue
				}
				if kind == "doodad" {
					if mod.Level < 1 || mod.Level > 10 {
						return rgb, "", fmt.Errorf("%s.%s颜色Level %d不在1..10", id, field, mod.Level)
					}
					if mod.Level != variation+1 {
						continue
					}
				}
				if mod.Type != obj.ValueInt || mod.Value < 0 || mod.Value > 255 {
					return rgb, "", fmt.Errorf("%s.%s覆盖不是0..255 typed整数", id, field)
				}
				rgb[c], sources[c] = byte(mod.Value), field+"覆盖"
			}
		}
	}
	return rgb, strings.Join(sources[:], ";"), nil
}
