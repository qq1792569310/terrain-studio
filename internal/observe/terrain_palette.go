package observe

import (
	"bytes"
	"encoding/json"
	"errors"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

var terrainPaletteForeign = []string{"Edit", "Special", "Region", "MapCamera", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID"}

// decodeTerrainPaletteCommand：TerrainPalette只属terrain.palette且独占正文；四字ID逐元素严格解码，显式null一律拒绝。
func decodeTerrainPaletteCommand(outer map[string]json.RawMessage, cmd *app.Command) error {
	raw := specialFind(outer, "TerrainPalette")
	if cmd.Action != "terrain.palette" {
		if len(raw) != 0 {
			return errors.New("只有terrain.palette接受TerrainPalette，包括null")
		}
		return nil
	}
	if len(raw) == 0 || cmd.TerrainPalette == nil {
		return errors.New("terrain.palette需要显式TerrainPalette")
	}
	for _, name := range terrainPaletteForeign {
		if len(specialFind(outer, name)) != 0 {
			return errors.New("terrain.palette不接受其它命令正文，包括null")
		}
	}
	var body map[string]json.RawMessage
	if err := mcpDecode(raw, &body); err != nil {
		return err
	}
	for _, branch := range []struct {
		name string
		op   *editdoc.TerrainPaletteOp
	}{{"Ground", cmd.TerrainPalette.Ground}, {"Cliff", cmd.TerrainPalette.Cliff}} {
		v := specialFind(body, branch.name)
		if len(v) == 0 {
			continue
		}
		if branch.op == nil {
			return errors.New("Ground/Cliff不得为null")
		}
		var fields map[string]json.RawMessage
		if err := mcpDecode(v, &fields); err != nil {
			return err
		}
		for _, name := range []string{"Op", "Index", "GroundID", "CliffID", "Replacement"} {
			if f := specialFind(fields, name); len(f) != 0 && bytes.Equal(bytes.TrimSpace(f), []byte("null")) {
				return errors.New("TerrainPalette字段不得为null，未用字段须省略")
			}
		}
		for _, id := range []struct {
			name   string
			target *[4]byte
		}{{"GroundID", branch.op.GroundID}, {"CliffID", branch.op.CliffID}} {
			if f := specialFind(fields, id.name); len(f) != 0 {
				value, err := decodeCommandFourCC(f)
				if err != nil {
					return err
				}
				*id.target = value
			}
		}
	}
	return editdoc.ValidateTerrainPaletteEdit(cmd.TerrainPalette)
}

func validateTerrainPaletteCommand(cmd app.Command) error {
	if (cmd.Action == "terrain.palette") != (cmd.TerrainPalette != nil) {
		return errors.New("terrain.palette需要独占TerrainPalette正文")
	}
	if cmd.TerrainPalette == nil {
		return nil
	}
	return editdoc.ValidateTerrainPaletteEdit(cmd.TerrainPalette)
}

// addTerrainPaletteSchema把terrain.palette及其正文分支并入v3_command的同一Command schema。
func addTerrainPaletteSchema(command map[string]any) {
	id := map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 0, "maximum": 255}, "minItems": 4, "maxItems": 4}
	index := map[string]any{"type": "integer", "minimum": 0, "maximum": 15}
	op := func(name string) map[string]any {
		return map[string]any{"oneOf": []any{
			mcpObject(map[string]any{"Op": map[string]any{"const": "replace"}, "Index": index, name: id}, "Op", "Index", name),
			mcpObject(map[string]any{"Op": map[string]any{"const": "add"}, name: id}, "Op", name),
			mcpObject(map[string]any{"Op": map[string]any{"const": "remove"}, "Index": index, "Replacement": index}, "Op", "Index", "Replacement"),
		}}
	}
	properties := command["properties"].(map[string]any)
	properties["TerrainPalette"] = map[string]any{"oneOf": []any{
		mcpObject(map[string]any{"Ground": op("GroundID")}, "Ground"),
		mcpObject(map[string]any{"Cliff": op("CliffID")}, "Cliff"),
	}}
	action := properties["Action"].(map[string]any)
	action["enum"] = append(action["enum"].([]string), "terrain.palette")
	var forbidden []any
	for _, name := range terrainPaletteForeign {
		forbidden = append(forbidden, map[string]any{"required": []string{name}})
	}
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "terrain.palette"}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{"TerrainPalette", "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}, "else": map[string]any{"not": map[string]any{"required": []string{"TerrainPalette"}}}})
}
