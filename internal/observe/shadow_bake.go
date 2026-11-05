package observe

import (
	"encoding/json"
	"errors"

	"terrainstudiokaijuv3/internal/app"
)

var shadowBakeOthers = []string{"Edit", "Special", "Region", "MapCamera", "Unit", "TerrainPalette", "TerrainGlobal", "MapResize", "MapBounds", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID"}

// REST与MCP共用：shadow.bake只带DocID与ExpectedRevision，其它正文包括null一律拒绝。
func decodeShadowBakeCommand(outer map[string]json.RawMessage, cmd app.Command) error {
	if cmd.Action != "shadow.bake" {
		return nil
	}
	for _, name := range shadowBakeOthers {
		if len(specialFind(outer, name)) != 0 {
			return errors.New("shadow.bake不接受任何正文，包括null")
		}
	}
	return nil
}

// 追加shadow.bake形状；结果在Job.ShadowBake，SHD净变化随Undo/Redo回退与重做。
func addShadowBakeSchema(command map[string]any) {
	properties := command["properties"].(map[string]any)
	properties["Action"].(map[string]any)["enum"] = append(properties["Action"].(map[string]any)["enum"].([]string), "shadow.bake")
	var forbidden []any
	for _, name := range shadowBakeOthers {
		forbidden = append(forbidden, map[string]any{"required": []string{name}})
	}
	then := map[string]any{"required": []string{"DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}
	then["description"] = "shadow.bake按当前地形与全部dshd装饰物重算整张war3map.shd（同WE“计算阴影”），一条命令一条历史，可Undo/Redo，保存写war3map.shd；普通编辑不自动重算。回执Job.ShadowBake{Width,Height,Casters,Skipped,Shadowed,Terrain,Doodad,Changed}。"
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "shadow.bake"}}, "required": []string{"Action"}}, "then": then})
}
