package observe

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

// REST与MCP共用：brush.stroke只带BrushStroke；笔刷参数按brush.begin同一严格解码复核，点列逐点验两数World。
func decodeBrushStrokeCommand(outer map[string]json.RawMessage, cmd *app.Command) error {
	raw := specialFind(outer, "BrushStroke")
	if cmd.Action != "brush.stroke" {
		if len(raw) != 0 {
			return errors.New("非brush.stroke不得出现BrushStroke，包括null")
		}
		return nil
	}
	for _, name := range shadowBakeOthers {
		if len(specialFind(outer, name)) != 0 {
			return errors.New("brush.stroke不接受其它命令正文，包括null")
		}
	}
	var body map[string]json.RawMessage
	if err := mcpDecode(raw, &body); err != nil || body == nil || cmd.BrushStroke == nil {
		return errors.New("brush.stroke需要显式BrushStroke对象")
	}
	var points []json.RawMessage
	if err := mcpDecode(specialFind(body, "Points"), &points); err != nil || len(points) == 0 || len(points) > editdoc.BrushStrokeMaxPoints || len(points) != len(cmd.BrushStroke.Points) {
		return errors.New("Points需要1..256个点")
	}
	for n, rawPoint := range points {
		var point map[string]json.RawMessage
		if err := mcpDecode(rawPoint, &point); err != nil || point == nil {
			return errors.New("Points元素必须为对象")
		}
		var elements []json.RawMessage
		if err := json.Unmarshal(specialFind(point, "World"), &elements); err != nil || len(elements) != 2 {
			return errors.New("World必须恰好两个数")
		}
		for k, element := range elements {
			if err := mcpDecode(element, &cmd.BrushStroke.Points[n].World[k]); err != nil {
				return errors.New("World元素必须为非null数值")
			}
		}
	}
	params := map[string]json.RawMessage{}
	for k, v := range body {
		if !strings.EqualFold(k, "Points") {
			params[k] = v
		}
	}
	begin, err := json.Marshal(params)
	if err != nil {
		return err
	}
	probe, err := decodeRawCommand(json.RawMessage(fmt.Sprintf(`{"Action":"brush.begin","BrushBegin":%s}`, begin)))
	if err != nil {
		return err
	}
	b, s := probe.BrushBegin, cmd.BrushStroke
	s.Composite, s.Water, s.Texture, s.Cliff, s.Ramp = b.Composite, b.Water, b.Texture, b.Cliff, b.Ramp
	s.Tool, s.Size, s.Shape, s.RulesID = b.Tool, b.Size, b.Shape, b.RulesID
	return nil
}

// 笔刷参数与brush.begin同规则；手势身份即命令ID。
func validateBrushStrokeCommand(cmd app.Command) error {
	if cmd.Action != "brush.stroke" {
		return nil
	}
	v := cmd.BrushStroke
	if v == nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || len(v.Points) == 0 || len(v.Points) > editdoc.BrushStrokeMaxPoints {
		return fmt.Errorf("笔画参数无效")
	}
	begin := v.Begin(cmd.ID)
	return validateBrushCommand(app.Command{Action: "brush.begin", BrushBegin: &begin})
}

// 追加brush.stroke形状：BrushStroke = brush.begin四类分支去StrokeID加Points。
func addBrushStrokeSchema(command map[string]any) {
	properties := command["properties"].(map[string]any)
	properties["Action"].(map[string]any)["enum"] = append(properties["Action"].(map[string]any)["enum"].([]string), "brush.stroke")
	point := mcpObject(map[string]any{"World": map[string]any{"type": "array", "items": map[string]any{"type": "number"}, "minItems": 2, "maxItems": 2}, "Shift": map[string]any{"type": "boolean"}}, "World")
	var branches []any
	for _, branch := range properties["BrushBegin"].(map[string]any)["oneOf"].([]any) {
		source := branch.(map[string]any)
		props := map[string]any{"Points": map[string]any{"type": "array", "items": point, "minItems": 1, "maxItems": editdoc.BrushStrokeMaxPoints}}
		for k, v := range source["properties"].(map[string]any) {
			if k != "StrokeID" {
				props[k] = v
			}
		}
		required := []string{"Points"}
		for _, k := range source["required"].([]string) {
			if k != "StrokeID" {
				required = append(required, k)
			}
		}
		branches = append(branches, mcpObject(props, required...))
	}
	properties["BrushStroke"] = map[string]any{"oneOf": branches}
	var forbidden []any
	for _, name := range shadowBakeOthers {
		forbidden = append(forbidden, map[string]any{"required": []string{name}})
	}
	then := map[string]any{"required": []string{"BrushStroke", "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}
	then["description"] = "brush.stroke一次完成begin+按序Points次stamp+end：一条历史，结果与分开调用相同；任一点失败整笔取消、revision回到笔前并返回该点错误。手势身份即命令ID。作业到最终revision新帧呈现才completed；回执同brush.end（Job.Brush加整笔净Delta，超过256项截断）。"
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "brush.stroke"}}, "required": []string{"Action"}}, "then": then, "else": map[string]any{"not": map[string]any{"required": []string{"BrushStroke"}}}})
}
