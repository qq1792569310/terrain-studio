package observe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

type unitReader interface {
	ReadUnits(string, uint64, int, int) (app.UnitPage, error)
}

func exactVector(raw json.RawMessage, name string, length int) error {
	var elements []json.RawMessage
	if err := json.Unmarshal(raw, &elements); err != nil || len(elements) != length {
		return fmt.Errorf("%s必须恰好%d项", name, length)
	}
	for _, element := range elements {
		if bytes.Equal(bytes.TrimSpace(element), []byte("null")) {
			return fmt.Errorf("%s元素不接受null", name)
		}
	}
	return nil
}

// REST与MCP共用：数组不截断零补，null不冒省略；Add必填TypeID/Owner/Position，Facing省略为0。
func decodeUnitCommand(outer map[string]json.RawMessage, cmd app.Command) error {
	raw := specialFind(outer, "Unit")
	if cmd.Action != "unit.edit" {
		if len(raw) != 0 {
			return errors.New("只有unit.edit接受Unit，包括null")
		}
		return nil
	}
	if len(raw) == 0 {
		return errors.New("unit.edit需要显式Unit")
	}
	for _, name := range []string{"Edit", "Special", "Region", "MapCamera", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID"} {
		if len(specialFind(outer, name)) != 0 {
			return errors.New("unit.edit不接受其它正文，包括null")
		}
	}
	body, err := staticObject(raw)
	if err != nil {
		return err
	}
	for _, operation := range []string{"Add", "Update", "Remove"} {
		value := specialFind(body, operation)
		if len(value) == 0 {
			continue
		}
		var rows []json.RawMessage
		if err = mcpDecode(value, &rows); err != nil {
			return err
		}
		for _, row := range rows {
			required := map[string][]string{"Add": {"TypeID", "Owner", "Position"}, "Update": {"Handle"}, "Remove": {"Slot", "Generation"}}[operation]
			fields, err := staticObject(row, required...)
			if err != nil {
				return err
			}
			handle := row
			if operation == "Update" {
				handle = specialFind(fields, "Handle")
				if _, err = staticObject(handle, "Slot", "Generation"); err != nil {
					return err
				}
			}
			if operation != "Add" {
				var h editdoc.Handle
				if err = mcpDecode(handle, &h); err != nil || h.Generation == 0 {
					return errors.New("单位Handle.Generation必须为正整数")
				}
			}
			for _, vector := range []struct {
				name   string
				length int
			}{{"TypeID", 4}, {"Position", 2}} {
				if value := specialFind(fields, vector.name); len(value) != 0 {
					if err = exactVector(value, vector.name, vector.length); err != nil {
						return err
					}
				}
			}
			if value := specialFind(fields, "Owner"); len(value) != 0 {
				var owner int32
				if err = json.Unmarshal(value, &owner); err != nil || owner < 0 || owner > 15 {
					return errors.New("Owner必须为0..15")
				}
			}
		}
	}
	return nil
}

func validateUnitCommand(cmd app.Command) error {
	if cmd.Action != "unit.edit" {
		if cmd.Unit != nil {
			return errors.New("此命令不接受单位正文")
		}
		return nil
	}
	if cmd.Unit == nil {
		return errors.New("unit.edit需要Unit正文")
	}
	add, update, remove := len(cmd.Unit.Add), len(cmd.Unit.Update), len(cmd.Unit.Remove)
	if add+update+remove == 0 || add > limits.Add || update > limits.Update || remove > limits.Remove || cmd.Region != nil || cmd.MapCamera != nil || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || len(cmd.Edit.Add)+len(cmd.Edit.Update)+len(cmd.Edit.Remove)+len(cmd.Edit.Height) != 0 {
		return errors.New("unit.edit须为非空有界独占正文")
	}
	return nil
}

func (s *Server) readUnits(query staticMapQuery) (any, error) {
	reader, ok := s.controller.(unitReader)
	if !ok {
		return nil, editdoc.ErrUnsupported
	}
	return reader.ReadUnits(query.DocID, query.Revision, query.Offset, query.Limit)
}

func (s *Server) unitsRoute(w http.ResponseWriter, r *http.Request) {
	if !s.method(w, r, http.MethodGet) || !s.query(w, r, "docId", "revision", "offset", "limit") {
		return
	}
	values := r.URL.Query()
	query := map[string]any{"docId": values.Get("docId")}
	for _, name := range []string{"revision", "offset", "limit"} {
		value, err := strconv.ParseUint(values.Get(name), 10, 64)
		if err != nil {
			s.fail(w, 400, "单位分页需要显式整数参数")
			return
		}
		query[name] = value
	}
	raw, _ := json.Marshal(query)
	q, err := decodeStaticQuery(raw)
	if err != nil {
		s.fail(w, 400, err.Error())
		return
	}
	page, err := s.readUnits(q)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	s.writeJSON(w, 200, page)
}

// 追加单位工具与unit.edit形状；与region.edit同样要求独占正文。
func addUnitSchema(command map[string]any) mcpTool {
	properties := command["properties"].(map[string]any)
	number := map[string]any{"type": "number"}
	vector := func(item any, length int) map[string]any {
		return map[string]any{"type": "array", "items": item, "minItems": length, "maxItems": length}
	}
	byteValue := map[string]any{"type": "integer", "minimum": 0, "maximum": 255}
	owner := map[string]any{"type": "integer", "minimum": 0, "maximum": 15}
	handle := mcpObject(map[string]any{"Slot": map[string]any{"type": "integer", "minimum": 0, "maximum": uint64(4294967295)}, "Generation": map[string]any{"type": "integer", "minimum": 1, "maximum": uint64(4294967295)}}, "Slot", "Generation")
	add := mcpObject(map[string]any{"TypeID": vector(byteValue, 4), "Owner": owner, "Position": vector(number, 2), "Facing": number}, "TypeID", "Owner", "Position")
	add["description"] = "War3世界XY；Facing为弧度，省略为0；Z由地形派生。其余实例字段按本图同类型模板或经典空默认，不提供物编属性。新类型先profile.prepare(TypeID,Owner)。"
	update := mcpObject(map[string]any{"Handle": handle, "Position": vector(number, 2), "Facing": number, "Owner": owner}, "Handle")
	update["description"] = "只更新显式字段，省略保原值，null无效；起始位置sloc只能改Position（须在可玩区内），同一事务改W3I该玩家起点与脚本DefineStartLocation，sloc不能增删。"
	list := func(item any) map[string]any {
		return map[string]any{"type": "array", "maxItems": limits.Add, "items": item}
	}
	properties["Unit"] = mcpObject(map[string]any{"Add": list(add), "Update": list(update), "Remove": list(handle)})
	properties["Action"].(map[string]any)["enum"] = append(properties["Action"].(map[string]any)["enum"].([]string), "unit.edit")
	properties["ProfilePrepare"].(map[string]any)["properties"].(map[string]any)["Owner"] = owner
	var forbidden []any
	for _, name := range []string{"Edit", "Special", "Region", "MapCamera", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID"} {
		forbidden = append(forbidden, map[string]any{"required": []string{name}})
	}
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "unit.edit"}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{"Unit", "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}, "else": map[string]any{"not": map[string]any{"required": []string{"Unit"}}}})
	return mcpTool{"v3_units", "按同Doc/revision分页读取当前单位／物品放置作者条目（Handle、类型、类别、玩家、位置、朝向、是否已准备）", mcpObject(map[string]any{"docId": properties["DocID"], "revision": properties["ExpectedRevision"], "offset": map[string]any{"type": "integer", "minimum": 0}, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}}, "docId", "revision", "offset", "limit")}
}
