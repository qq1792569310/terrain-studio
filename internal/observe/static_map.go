package observe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

type staticMapReader interface {
	ReadRegions(string, uint64, int, int) (editdoc.RegionPage, error)
	ReadCameras(string, uint64, int, int) (editdoc.MapCameraPage, error)
}

func staticObject(raw json.RawMessage, required ...string) (map[string]json.RawMessage, error) {
	var body map[string]json.RawMessage
	if err := mcpDecode(raw, &body); err != nil || body == nil {
		return nil, errors.New("静态作者正文必须为非null对象")
	}
	for key, value := range body {
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return nil, fmt.Errorf("静态作者字段%s不接受null", key)
		}
	}
	for _, name := range required {
		if len(specialFind(body, name)) == 0 {
			return nil, fmt.Errorf("静态作者缺少字段%s", name)
		}
	}
	return body, nil
}

var cameraNumberFields = []string{"Target", "ZOffset", "Rotation", "AngleOfAttack", "Distance", "Roll", "FOV", "FarZ", "NearZ"}

func decodeStaticBody(raw json.RawMessage, camera bool) error {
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
			required := []string{}
			switch operation {
			case "Remove":
				required = []string{"Slot", "Generation"}
			case "Update":
				required = []string{"Handle"}
			case "Add":
				if camera {
					required = cameraNumberFields
				} else {
					required = []string{"Rect"}
				}
			}
			fields, err := staticObject(row, required...)
			if err != nil {
				return err
			}
			if operation == "Remove" {
				var handle editdoc.Handle
				if err := mcpDecode(row, &handle); err != nil || handle.Generation == 0 {
					return errors.New("静态作者Handle.Generation必须为正整数")
				}
			}
			if handle := specialFind(fields, "Handle"); len(handle) != 0 {
				if _, err = staticObject(handle, "Slot", "Generation"); err != nil {
					return err
				}
				var value editdoc.Handle
				if err := mcpDecode(handle, &value); err != nil || value.Generation == 0 {
					return errors.New("静态作者Handle.Generation必须为正整数")
				}
			}
			for _, vector := range []struct {
				name   string
				length int
			}{{"Rect", 4}, {"WeatherID", 4}, {"ColorBGRA", 4}, {"Target", 2}} {
				value := specialFind(fields, vector.name)
				if len(value) == 0 {
					continue
				}
				var elements []json.RawMessage
				if err = json.Unmarshal(value, &elements); err != nil || len(elements) != vector.length {
					return fmt.Errorf("%s必须恰好%d项", vector.name, vector.length)
				}
				for _, element := range elements {
					if bytes.Equal(bytes.TrimSpace(element), []byte("null")) {
						return fmt.Errorf("%s元素不接受null", vector.name)
					}
				}
			}
			if value := specialFind(fields, "Rect"); len(value) != 0 {
				var rect [4]float32
				if err = json.Unmarshal(value, &rect); err != nil || rect[0] > rect[2] || rect[1] > rect[3] {
					return errors.New("Rect需为正序有限世界矩形")
				}
			}
			for _, name := range []string{"Name", "AmbientSound"} {
				if value := specialFind(fields, name); len(value) != 0 {
					var text string
					if err = json.Unmarshal(value, &text); err != nil || strings.ContainsRune(text, 0) {
						return fmt.Errorf("%s不接受NUL", name)
					}
				}
			}
		}
	}
	return nil
}

func decodeStaticCommand(outer map[string]json.RawMessage, cmd app.Command) error {
	for _, branch := range []struct {
		field, action string
		camera        bool
	}{{"Region", "region.edit", false}, {"MapCamera", "camera.edit", true}} {
		raw := specialFind(outer, branch.field)
		if cmd.Action != branch.action {
			if len(raw) != 0 {
				return fmt.Errorf("只有%s接受%s，包括null", branch.action, branch.field)
			}
			continue
		}
		if len(raw) == 0 {
			return fmt.Errorf("%s需要显式%s", branch.action, branch.field)
		}
		if err := decodeStaticBody(raw, branch.camera); err != nil {
			return err
		}
		for _, name := range []string{"Edit", "Special", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID"} {
			if len(specialFind(outer, name)) != 0 {
				return errors.New("静态作者命令不接受其它正文，包括null")
			}
		}
	}
	return nil
}

func validateStaticCommand(cmd app.Command) error {
	add, update, remove := 0, 0, 0
	switch cmd.Action {
	case "region.edit":
		if cmd.Region == nil || cmd.MapCamera != nil {
			return errors.New("region.edit需要独占Region正文")
		}
		add, update, remove = len(cmd.Region.Add), len(cmd.Region.Update), len(cmd.Region.Remove)
	case "camera.edit":
		if cmd.MapCamera == nil || cmd.Region != nil {
			return errors.New("camera.edit需要独占MapCamera正文")
		}
		add, update, remove = len(cmd.MapCamera.Add), len(cmd.MapCamera.Update), len(cmd.MapCamera.Remove)
	default:
		if cmd.Region != nil || cmd.MapCamera != nil {
			return errors.New("此命令不接受静态作者正文")
		}
		return nil
	}
	if add+update+remove == 0 || add > limits.Add || update > limits.Update || remove > limits.Remove || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || len(cmd.Edit.Add)+len(cmd.Edit.Update)+len(cmd.Edit.Remove)+len(cmd.Edit.Height) != 0 {
		return errors.New("静态作者须为非空有界独占正文")
	}
	return nil
}

type staticMapQuery struct {
	DocID    string `json:"docId"`
	Revision uint64 `json:"revision"`
	Offset   int    `json:"offset"`
	Limit    int    `json:"limit"`
}

func decodeStaticQuery(raw json.RawMessage) (staticMapQuery, error) {
	var query staticMapQuery
	if _, err := staticObject(raw, "docId", "revision", "offset", "limit"); err != nil {
		return query, err
	}
	if err := mcpDecode(raw, &query); err != nil {
		return query, err
	}
	if query.DocID == "" || len(query.DocID) > 128 || query.Revision == 0 || query.Offset < 0 || query.Limit < 1 || query.Limit > limits.PageSize {
		return query, errors.New("静态分页需要有效docId/revision/offset/limit")
	}
	return query, nil
}

func (s *Server) readStaticMap(query staticMapQuery, camera bool) (any, error) {
	reader, ok := s.controller.(staticMapReader)
	if !ok {
		return nil, editdoc.ErrUnsupported
	}
	if camera {
		return reader.ReadCameras(query.DocID, query.Revision, query.Offset, query.Limit)
	}
	return reader.ReadRegions(query.DocID, query.Revision, query.Offset, query.Limit)
}

func (s *Server) staticMapRoute(w http.ResponseWriter, r *http.Request, camera bool) {
	if !s.query(w, r, "docId", "revision", "offset", "limit") {
		return
	}
	values := r.URL.Query()
	query := map[string]any{"docId": values.Get("docId")}
	for _, name := range []string{"revision", "offset", "limit"} {
		value, err := strconv.ParseUint(values.Get(name), 10, 64)
		if err != nil {
			s.fail(w, 400, "静态分页需要显式整数参数")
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
	page, err := s.readStaticMap(q, camera)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	s.writeJSON(w, 200, page)
}

func staticCommandSchema(camera bool) map[string]any {
	number := map[string]any{"type": "number"}
	text := map[string]any{"type": "string"}
	vector := func(item any, length int) map[string]any {
		return map[string]any{"type": "array", "items": item, "minItems": length, "maxItems": length}
	}
	byteValue := map[string]any{"type": "integer", "minimum": 0, "maximum": 255}
	handle := mcpObject(map[string]any{"Slot": map[string]any{"type": "integer", "minimum": 0, "maximum": uint64(4294967295)}, "Generation": map[string]any{"type": "integer", "minimum": 1, "maximum": uint64(4294967295)}}, "Slot", "Generation")
	fields := map[string]any{"Rect": vector(number, 4), "Name": text, "WeatherID": vector(byteValue, 4), "AmbientSound": text, "ColorBGRA": vector(byteValue, 4)}
	required := []string{"Rect"}
	if camera {
		fields = map[string]any{"Target": vector(number, 2), "Name": text}
		for _, name := range cameraNumberFields[1:] {
			fields[name] = number
		}
		required = cameraNumberFields
	}
	add := mcpObject(fields, required...)
	if camera {
		add["description"] = "全部十个数值必须显式提供；空Name自动命名，不采用视口参数。"
	} else {
		add["description"] = "Rect必填；空Name自动命名，省略WeatherID/AmbientSound为无天气/无环境音，省略ColorBGRA为盘序红色[0,0,255,255]。AmbientSound（Add与Update）只能为空串或图中war3map.w3s已定义的声音名（如gg_snd_xxx），否则提交前拒绝。"
	}
	updateFields := map[string]any{"Handle": handle}
	for key, value := range fields {
		updateFields[key] = value
	}
	update := mcpObject(updateFields, "Handle")
	update["description"] = "只更新显式字段，省略保原值，null无效。"
	list := func(item any, maximum int) map[string]any {
		return map[string]any{"type": "array", "maxItems": maximum, "items": item}
	}
	return mcpObject(map[string]any{"Add": list(add, limits.Add), "Update": list(update, limits.Update), "Remove": list(handle, limits.Remove)})
}
