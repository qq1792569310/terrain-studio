package observe

import (
	"encoding/json"
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/app"
)

var mapEdgeFields = []string{"Left", "Right", "Bottom", "Top"}

// 四边必须显式给出整数，null与缺项不冒零值；Playable可省略，省略即随边平移。
func decodeMapEdges(raw json.RawMessage, name string, minimum int32) error {
	body, err := staticObject(raw, mapEdgeFields...)
	if err != nil {
		return fmt.Errorf("%s：%w", name, err)
	}
	for _, field := range mapEdgeFields {
		var v int32
		if err = json.Unmarshal(specialFind(body, field), &v); err != nil || v < minimum || v > 480 {
			return fmt.Errorf("%s.%s必须为%d..480整数", name, field, minimum)
		}
	}
	return nil
}

func decodeMapResizeCommand(outer map[string]json.RawMessage, cmd app.Command) error {
	resize, bounds := specialFind(outer, "MapResize"), specialFind(outer, "MapBounds")
	if cmd.Action != "map.resize" && len(resize) != 0 || cmd.Action != "map.bounds" && len(bounds) != 0 {
		return errors.New("只有map.resize接受MapResize、map.bounds接受MapBounds，包括null")
	}
	if cmd.Action != "map.resize" && cmd.Action != "map.bounds" {
		return nil
	}
	for _, name := range []string{"Edit", "Special", "Region", "MapCamera", "Unit", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID"} {
		if len(specialFind(outer, name)) != 0 {
			return errors.New("地图尺寸命令不接受其它正文，包括null")
		}
	}
	if cmd.Action == "map.bounds" {
		if len(bounds) == 0 {
			return errors.New("map.bounds需要显式MapBounds")
		}
		return decodeMapEdges(bounds, "MapBounds", 0)
	}
	if len(resize) == 0 {
		return errors.New("map.resize需要显式MapResize")
	}
	body, err := staticObject(resize, "Edges")
	if err != nil {
		return err
	}
	if err = decodeMapEdges(specialFind(body, "Edges"), "Edges", -480); err != nil {
		return err
	}
	if playable := specialFind(body, "Playable"); len(playable) != 0 {
		return decodeMapEdges(playable, "Playable", 0)
	}
	return nil
}

func validateMapResizeCommand(cmd app.Command) error {
	switch cmd.Action {
	case "map.resize":
		if cmd.MapResize == nil || cmd.MapBounds != nil {
			return errors.New("map.resize需要独占MapResize正文")
		}
	case "map.bounds":
		if cmd.MapBounds == nil || cmd.MapResize != nil {
			return errors.New("map.bounds需要独占MapBounds正文")
		}
	default:
		if cmd.MapResize != nil || cmd.MapBounds != nil {
			return errors.New("此命令不接受地图尺寸正文")
		}
		return nil
	}
	if cmd.Region != nil || cmd.MapCamera != nil || cmd.Unit != nil || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || len(cmd.Edit.Add)+len(cmd.Edit.Update)+len(cmd.Edit.Remove)+len(cmd.Edit.Height) != 0 {
		return errors.New("地图尺寸命令须为独占正文")
	}
	return nil
}

// 追加map.resize/map.bounds形状；新尺寸、补边与镜头四点由v3_state的Document.Map读回。
func addMapResizeSchema(command map[string]any) {
	properties := command["properties"].(map[string]any)
	edges := func(minimum int) map[string]any {
		field := map[string]any{"type": "integer", "minimum": minimum, "maximum": 480}
		return mcpObject(map[string]any{"Left": field, "Right": field, "Bottom": field, "Top": field}, mapEdgeFields...)
	}
	resize := mcpObject(map[string]any{"Edges": edges(-480), "Playable": edges(0)}, "Edges")
	resize["description"] = "四边各扩（正）缩（负）若干格；Playable省略时四边不可玩宽度随边平移（可玩区世界范围不变），给出时按绝对格数设置。整场景冷重建，新DocID、清空Undo/Redo；越界对象/单位/镜头删除，区域裁剪。"
	bounds := edges(0)
	bounds["description"] = "四边不可玩宽度（W3I补边，格数）；不改尺寸，同样整场景冷重建并清空Undo/Redo。"
	properties["MapResize"], properties["MapBounds"] = resize, bounds
	properties["Action"].(map[string]any)["enum"] = append(properties["Action"].(map[string]any)["enum"].([]string), "map.resize", "map.bounds")
	for _, branch := range []struct{ action, field, other string }{{"map.resize", "MapResize", "MapBounds"}, {"map.bounds", "MapBounds", "MapResize"}} {
		var forbidden []any
		for _, name := range []string{"Edit", "Special", "Region", "MapCamera", "Unit", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID", branch.other} {
			forbidden = append(forbidden, map[string]any{"required": []string{name}})
		}
		command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": branch.action}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{branch.field, "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}, "else": map[string]any{"not": map[string]any{"required": []string{branch.field}}}})
	}
}
