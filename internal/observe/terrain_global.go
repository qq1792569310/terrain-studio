package observe

import (
	"encoding/json"
	"errors"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

var terrainGlobalOthers = []string{"Edit", "Special", "Region", "MapCamera", "Unit", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID"}

// REST与MCP共用：TerrainGlobal只属terrain.global，独占且非null；Rect须恰好四个整数，省略为整图。
func decodeTerrainGlobalCommand(outer map[string]json.RawMessage, cmd app.Command) error {
	raw := specialFind(outer, "TerrainGlobal")
	if cmd.Action != "terrain.global" {
		if len(raw) != 0 {
			return errors.New("只有terrain.global接受TerrainGlobal，包括null")
		}
		return nil
	}
	if len(raw) == 0 {
		return errors.New("terrain.global需要显式TerrainGlobal")
	}
	for _, name := range terrainGlobalOthers {
		if len(specialFind(outer, name)) != 0 {
			return errors.New("terrain.global不接受其它正文，包括null")
		}
	}
	body, err := staticObject(raw, "Op")
	if err != nil {
		return err
	}
	if rect := specialFind(body, "Rect"); len(rect) != 0 {
		return exactVector(rect, "Rect", 4)
	}
	return nil
}

func validateTerrainGlobalCommand(cmd app.Command) error {
	if cmd.Action != "terrain.global" {
		if cmd.TerrainGlobal != nil {
			return errors.New("此命令不接受TerrainGlobal正文")
		}
		return nil
	}
	if cmd.TerrainGlobal == nil || cmd.Unit != nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || len(cmd.Edit.Add)+len(cmd.Edit.Update)+len(cmd.Edit.Remove)+len(cmd.Edit.Height) != 0 {
		return errors.New("terrain.global须为独占TerrainGlobal正文")
	}
	switch cmd.TerrainGlobal.Op {
	case editdoc.TerrainGlobalSmooth, editdoc.TerrainGlobalRandomize, editdoc.TerrainGlobalOffset:
		return nil
	}
	return errors.New("TerrainGlobal.Op只接受smooth、randomize、offset")
}

// 追加terrain.global形状；数值范围由文档作者门裁决并以作业失败返回。
func addTerrainGlobalSchema(command map[string]any) {
	properties := command["properties"].(map[string]any)
	point := map[string]any{"type": "integer", "minimum": 0}
	body := mcpObject(map[string]any{
		"Op":        map[string]any{"type": "string", "enum": []string{"smooth", "randomize", "offset"}},
		"Rect":      map[string]any{"type": "array", "items": point, "minItems": 4, "maxItems": 4},
		"Passes":    map[string]any{"type": "integer", "minimum": 0, "maximum": 64},
		"Amplitude": map[string]any{"type": "number", "minimum": 0, "maximum": 1024},
		"Offset":    map[string]any{"type": "number", "minimum": -4096, "maximum": 4096},
		"Shift":     map[string]any{"type": "boolean"},
	}, "Op")
	body["description"] = "全图或点坐标闭矩形Rect[x0,y0,x1,y1]的高度工具，一条命令一条历史。smooth：Passes次笔刷平滑核（省略为1），Shift用反向权；randomize：每点原Noise档位按Amplitude/64缩放（省略为64）；offset：整体抬降Offset世界高度。只改高度低14位，按笔刷同一坡度/高度/水限松弛；笔刷不放行的点保持原值并在Job.TerrainGlobal.Skipped计数。"
	properties["TerrainGlobal"] = body
	properties["Action"].(map[string]any)["enum"] = append(properties["Action"].(map[string]any)["enum"].([]string), "terrain.global")
	var forbidden []any
	for _, name := range terrainGlobalOthers {
		forbidden = append(forbidden, map[string]any{"required": []string{name}})
	}
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "terrain.global"}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{"TerrainGlobal", "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}, "else": map[string]any{"not": map[string]any{"required": []string{"TerrainGlobal"}}}})
}
