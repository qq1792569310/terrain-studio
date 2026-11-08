package observe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

const mcpProtocolVersion = "2025-11-25"

type mcpEnvelope struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}
type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}
type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}
type mcpToolResult struct {
	Content           []mcpText `json:"content"`
	StructuredContent any       `json:"structuredContent,omitempty"`
	IsError           bool      `json:"isError,omitempty"`
}
type mcpText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}
type cliffChoiceReader interface {
	ReadCliffChoices(string, uint64, int, int) (app.CliffChoicesSnapshot, error)
}
type terrainChoiceReader interface {
	ReadTerrainChoices(string, uint64, string, int, int) (app.TerrainChoicesSnapshot, error)
}

// 与Go结构体字段的Unicode大小写折叠等价；先拒重复，避免两次解码看到不同正文。
func mcpFieldIdentity(name string) string {
	var out strings.Builder
	for _, r := range name {
		first := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			first = min(first, next)
		}
		out.WriteRune(first)
	}
	return out.String()
}

const commandJSONMaxDepth = 64

// 唯一性只约束实际Command，capabilities/_meta等RawMessage对象保持各自协议语义。
func commandUniqueFields(raw json.RawMessage) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value func(int) error
	value = func(depth int) error {
		token, err := d.Token()
		if err != nil {
			return err
		}
		if delimiter, ok := token.(json.Delim); ok && (delimiter == '{' || delimiter == '[') && depth >= commandJSONMaxDepth {
			return fmt.Errorf("Command JSON嵌套超过%d层", commandJSONMaxDepth)
		}
		switch token {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				key, err := d.Token()
				if err != nil {
					return err
				}
				name, ok := key.(string)
				if !ok {
					return errors.New("JSON对象字段名无效")
				}
				folded := mcpFieldIdentity(name)
				if seen[folded] {
					return errors.New("JSON对象含同名或大小写重复字段")
				}
				seen[folded] = true
				if err := value(depth + 1); err != nil {
					return err
				}
			}
			_, err = d.Token()
			return err
		case json.Delim('['):
			for d.More() {
				if err := value(depth + 1); err != nil {
					return err
				}
			}
			_, err = d.Token()
			return err
		}
		return nil
	}
	if err := value(0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("只接受单个JSON值")
	}
	return nil
}

func mcpDecode(raw json.RawMessage, out any) error {
	if !utf8.Valid(raw) {
		return errors.New("JSON必须为UTF-8")
	}
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return errors.New("需要参数对象")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("只接受单个JSON对象")
	}
	return nil
}
func mcpRequestID(raw json.RawMessage) bool {
	if len(raw) == 0 || len(raw) > 160 {
		return false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return len(s) > 0 && len(s) <= 128
	}
	v := string(raw)
	if len(v) > 20 {
		return false
	}
	if strings.HasPrefix(v, "-") {
		v = v[1:]
	}
	if v == "" {
		return false
	}
	for _, b := range []byte(v) {
		if b < '0' || b > '9' {
			return false
		}
	}
	return json.Valid(raw)
}
func (s *Server) mcpReply(w http.ResponseWriter, id json.RawMessage, result any, code int, message string) {
	r := mcpResponse{JSONRPC: "2.0", ID: id, Result: result}
	if len(r.ID) == 0 {
		r.ID = json.RawMessage("null")
	}
	if code != 0 {
		if len(message) > 2048 {
			message = message[:2048]
		}
		r.Result, r.Error = nil, &mcpError{code, message}
	}
	s.writeJSON(w, http.StatusOK, r)
}

// 现serve先核本会话Host/Bearer/Origin及并发；不另外建立客户端初始化状态表。
func (s *Server) mcp(w http.ResponseWriter, r *http.Request) {
	if !s.method(w, r, http.MethodPost) || !s.query(w, r) {
		return
	}
	accept := strings.ToLower(r.Header.Get("Accept"))
	if !strings.Contains(accept, "application/json") || !strings.Contains(accept, "text/event-stream") {
		s.fail(w, http.StatusNotAcceptable, "MCP需要Accept同时包含JSON与event-stream")
		return
	}
	media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" || params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8") {
		s.fail(w, http.StatusUnsupportedMediaType, "MCP需要UTF-8 application/json")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, int64(limits.RequestBytes))
	defer r.Body.Close()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		s.fail(w, http.StatusRequestEntityTooLarge, "MCP正文超过上限或读取失败")
		return
	}
	var e mcpEnvelope
	if err = mcpDecode(raw, &e); err != nil {
		code := -32600
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) || !json.Valid(raw) {
			code = -32700
		}
		s.mcpReply(w, nil, nil, code, "MCP包络无效；不接受batch或未知字段")
		return
	}
	if e.JSONRPC != "2.0" || e.Method == "" || len(e.Method) > 128 || len(e.ID) != 0 && !mcpRequestID(e.ID) {
		s.mcpReply(w, nil, nil, -32600, "MCP版本、方法或请求ID无效")
		return
	}
	if e.Method != "initialize" && r.Header.Get("MCP-Protocol-Version") != mcpProtocolVersion {
		s.mcpReply(w, e.ID, nil, -32602, "需要已协商的MCP-Protocol-Version 2025-11-25")
		return
	}
	if len(e.ID) == 0 {
		if e.Method != "notifications/initialized" {
			s.fail(w, http.StatusBadRequest, "不以通知执行工具或作者命令")
			return
		}
		if len(e.Params) > 0 {
			var p struct {
				Meta json.RawMessage `json:"_meta,omitempty"`
			}
			if err := mcpDecode(e.Params, &p); err != nil {
				s.fail(w, http.StatusBadRequest, "initialized参数无效")
				return
			}
		}
		w.WriteHeader(http.StatusAccepted)
		return
	}
	var value any
	switch e.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string          `json:"protocolVersion"`
			Capabilities    json.RawMessage `json:"capabilities"`
			ClientInfo      json.RawMessage `json:"clientInfo"`
			Meta            json.RawMessage `json:"_meta,omitempty"`
		}
		if err = mcpDecode(e.Params, &p); err != nil || p.ProtocolVersion == "" || len(p.ProtocolVersion) > 64 || !mcpJSONObject(p.Capabilities) || !mcpJSONObject(p.ClientInfo) {
			s.mcpReply(w, e.ID, nil, -32602, "initialize需要版本、capabilities和clientInfo对象")
			return
		}
		value = map[string]any{"protocolVersion": mcpProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]string{"name": "terrain-studio-kaiju-v3", "version": app.Version}}
	case "ping":
		if len(e.Params) > 0 {
			var p struct {
				Meta json.RawMessage `json:"_meta,omitempty"`
			}
			if err = mcpDecode(e.Params, &p); err != nil {
				s.mcpReply(w, e.ID, nil, -32602, "ping参数无效")
				return
			}
		}
		value = map[string]any{}
	case "tools/list":
		var p struct {
			Cursor string          `json:"cursor,omitempty"`
			Meta   json.RawMessage `json:"_meta,omitempty"`
		}
		if len(e.Params) != 0 && mcpDecode(e.Params, &p) != nil || p.Cursor != "" {
			s.mcpReply(w, e.ID, nil, -32602, "固定工具目录不接受非空cursor或未知参数")
			return
		}
		value = struct {
			Tools []mcpTool `json:"tools"`
		}{mcpTools()}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			Meta      json.RawMessage `json:"_meta,omitempty"`
		}
		if err = mcpDecode(e.Params, &p); err != nil || p.Name == "" || len(p.Name) > 128 || !mcpJSONObject(p.Arguments) {
			s.mcpReply(w, e.ID, nil, -32602, "tools/call参数或arguments对象无效")
			return
		}
		var known bool
		for _, tool := range mcpTools() {
			known = known || tool.Name == p.Name
		}
		if !known {
			s.mcpReply(w, e.ID, nil, -32602, "未知MCP工具")
			return
		}
		value, err = s.callMCPTool(p.Name, p.Arguments)
		if err != nil {
			value = mcpToolResult{Content: []mcpText{{"text", mcpBoundedError(err)}}, IsError: true}
		} else if _, image := value.(mcpImageResult); !image {
			value = mcpToolResult{Content: []mcpText{{"text", "结果见structuredContent；作业接纳不代表已完成或呈现"}}, StructuredContent: value}
		}
	default:
		s.mcpReply(w, e.ID, nil, -32601, "未实现的MCP方法")
		return
	}
	s.mcpReply(w, e.ID, value, 0, "")
}
func mcpJSONObject(raw json.RawMessage) bool {
	v := bytes.TrimSpace(raw)
	return len(v) >= 2 && v[0] == '{' && json.Valid(v)
}
func mcpBoundedError(err error) string {
	v := err.Error()
	if len(v) > 2048 {
		v = v[:2048]
	}
	return v
}
func boundedState(v app.Snapshot) stateResponse {
	out := stateResponse{State: v, UnsupportedTotal: len(v.Unsupported), RenderUnsupportedTotal: len(v.Render.Unsupported)}
	if len(v.Unsupported) > limits.PageSize {
		out.State.Unsupported = v.Unsupported[:limits.PageSize]
		out.UnsupportedTruncated = true
	}
	if len(v.Render.Unsupported) > limits.PageSize {
		out.State.Render.Unsupported = v.Render.Unsupported[:limits.PageSize]
		out.RenderUnsupportedTruncated = true
	}
	return out
}
func (s *Server) callMCPTool(name string, raw json.RawMessage) (any, error) {
	switch name {
	case "v3_regions", "v3_cameras":
		query, err := decodeStaticQuery(raw)
		if err != nil {
			return nil, err
		}
		return s.readStaticMap(query, name == "v3_cameras")
	case "v3_units":
		query, err := decodeStaticQuery(raw)
		if err != nil {
			return nil, err
		}
		return s.readUnits(query)
	case "v3_object_catalog":
		var p struct {
			DocID  string `json:"docId"`
			Offset int    `json:"offset"`
			Limit  *int   `json:"limit"`
		}
		if err := mcpDecode(raw, &p); err != nil {
			return nil, err
		}
		size := 64
		if p.Limit != nil {
			size = *p.Limit
		}
		return s.readObjectCatalog(p.DocID, p.Offset, size)
	case "v3_special_read", "v3_special_choices":
		q, e := specialQueryRaw(raw)
		if e != nil {
			return nil, e
		}
		return s.specialRead(q, name == "v3_special_choices")
	case "v3_state":
		if err := mcpDecode(raw, new(struct{})); err != nil {
			return nil, err
		}
		return boundedState(s.stateForRead()), nil
	case "v3_command":
		cmd, err := decodeRawCommand(raw)
		if err != nil {
			return nil, err
		}
		if err = s.validateCommand(cmd); err != nil {
			return nil, err
		}
		job, err := s.controller.Submit(cmd)
		if err != nil {
			return nil, err
		}
		return boundedJob(job), nil
	case "v3_job":
		var p struct {
			ID string `json:"id"`
		}
		if err := mcpDecode(raw, &p); err != nil || !safeID(p.ID) {
			return nil, errors.New("Job ID无效")
		}
		v, ok := s.controller.Job(p.ID)
		if !ok {
			return nil, errors.New("未找到本会话Job")
		}
		return boundedJob(v), nil
	case "v3_cliff_choices":
		var p struct {
			DocID    string `json:"docId"`
			Revision uint64 `json:"expectedRevision"`
			Offset   int    `json:"offset"`
			Limit    int    `json:"limit"`
		}
		if err := mcpDecode(raw, &p); err != nil || p.DocID == "" || len(p.DocID) > 128 || p.Revision == 0 || p.Offset < 0 || p.Limit < 1 || p.Limit > limits.PageSize {
			return nil, errors.New("悬崖分页需要同Doc/版本和有效offset/limit")
		}
		reader, ok := s.controller.(cliffChoiceReader)
		if !ok {
			return nil, fmt.Errorf("%w：控制器无只读悬崖分页", editdoc.ErrUnsupported)
		}
		return reader.ReadCliffChoices(p.DocID, p.Revision, p.Offset, p.Limit)
	case "v3_terrain_choices":
		var p struct {
			DocID    string `json:"docId"`
			Revision uint64 `json:"expectedRevision"`
			Subject  string `json:"subject"`
			Offset   *int   `json:"offset"`
			Limit    *int   `json:"limit"`
		}
		if err := mcpDecode(raw, &p); err != nil || p.DocID == "" || len(p.DocID) > 128 || p.Revision == 0 || p.Offset == nil || p.Limit == nil || *p.Offset < 0 || *p.Limit < 1 || *p.Limit > limits.PageSize || p.Subject != "ramp_entries" && p.Subject != "ramp_materials" {
			return nil, errors.New("地形选择需要同Doc/版本及有效subject/offset/limit")
		}
		reader, ok := s.controller.(terrainChoiceReader)
		if !ok {
			return nil, fmt.Errorf("%w：控制器无完整地形选择", editdoc.ErrUnsupported)
		}
		return reader.ReadTerrainChoices(p.DocID, p.Revision, p.Subject, *p.Offset, *p.Limit)
	case "v3_terrain_read":
		var p struct {
			DocID    string `json:"docId"`
			Revision uint64 `json:"expectedRevision"`
			Rect     []int  `json:"rect"`
		}
		if err := mcpDecode(raw, &p); err != nil || p.DocID == "" || len(p.DocID) > 128 || p.Revision == 0 || len(p.Rect) != 4 {
			return nil, errors.New("地形读取需要Doc、版本及四整数rect")
		}
		r := [4]int{p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]}
		if r[0] < 0 || r[1] < 0 || r[2] < r[0] || r[3] < r[1] || r[2]-r[0] >= limits.HeightPoints || r[3]-r[1] >= limits.HeightPoints || int64(r[2]-r[0]+1)*int64(r[3]-r[1]+1) > int64(limits.HeightPoints) {
			return nil, errors.New("地形矩形超过4096点或无效")
		}
		v, err := s.controller.ReadTerrain(p.DocID, p.Revision, r)
		if err != nil {
			return nil, err
		}
		if v.DocID != p.DocID || v.Revision != p.Revision || v.Rect != r || len(v.Points) != (r[2]-r[0]+1)*(r[3]-r[1]+1) {
			return nil, errors.New("读取返回的真实身份/点数不匹配")
		}
		return v, nil
	}
	return s.callParityTool(name, raw)
}

func mcpObject(properties map[string]any, required ...string) map[string]any {
	if required == nil {
		required = []string{}
	}
	return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
}
func mcpTools() []mcpTool {
	str := map[string]any{"type": "string", "minLength": 1, "maxLength": 128}
	u64 := map[string]any{"type": "integer", "minimum": 1}
	integer := map[string]any{"type": "integer", "minimum": 0}
	boolType := map[string]any{"type": "boolean"}
	array := func(value any, n int) map[string]any {
		return map[string]any{"type": "array", "items": value, "minItems": n, "maxItems": n}
	}
	cliff := mcpObject(map[string]any{"CliffID": array(map[string]any{"type": "integer", "minimum": 0, "maximum": 255}, 4), "Operation": map[string]any{"type": "integer", "enum": []int{0, 1, 2, 3, 4}}}, "CliffID", "Operation")
	begin := mcpObject(map[string]any{"StrokeID": str, "Tool": map[string]any{"type": "string", "enum": []string{"raise", "lower", "plateau", "noise", "smooth", "texture", "blight", "cliff"}}, "Size": map[string]any{"type": "integer", "minimum": 1, "maximum": 8}, "Shape": map[string]any{"type": "string", "enum": []string{"circle", "square"}}, "RulesID": str, "Texture": mcpObject(map[string]any{"GroundID": array(integer, 4), "Variation": map[string]any{"type": "integer", "minimum": -1, "maximum": 31}}, "GroundID", "Variation"), "Cliff": cliff}, "StrokeID", "Tool", "Size", "Shape", "RulesID")
	materialBranches := []any{}
	for _, kind := range []string{"keep", "blight", "nothing", "unnothing"} {
		materialBranches = append(materialBranches, mcpObject(map[string]any{"Kind": map[string]any{"const": kind}}, "Kind"))
	}
	materialBranches = append(materialBranches, mcpObject(map[string]any{"Kind": map[string]any{"const": "ground"}, "GroundID": array(map[string]any{"type": "integer", "minimum": 0, "maximum": 255}, 4), "Variation": map[string]any{"type": "integer", "minimum": -1, "maximum": 31}}, "Kind", "GroundID", "Variation"))
	rampBody := map[string]any{"oneOf": []any{mcpObject(map[string]any{"Entry": map[string]any{"const": "native"}}, "Entry"), mcpObject(map[string]any{"Entry": map[string]any{"const": "composite"}, "Material": map[string]any{"oneOf": materialBranches}}, "Entry", "Material")}}
	rampBegin := mcpObject(map[string]any{"StrokeID": str, "Tool": map[string]any{"const": "ramp"}, "RulesID": str, "Ramp": rampBody}, "StrokeID", "Tool", "RulesID", "Ramp")
	waterBegin := mcpObject(map[string]any{"StrokeID": str, "Tool": map[string]any{"type": "string", "enum": []string{"deep", "shallow"}}, "Size": map[string]any{"type": "integer", "minimum": 1, "maximum": 8}, "Shape": map[string]any{"type": "string", "enum": []string{"circle", "square"}}, "RulesID": str, "Water": mcpObject(map[string]any{"CliffID": array(map[string]any{"type": "integer", "minimum": 0, "maximum": 255}, 4)}, "CliffID")}, "StrokeID", "Tool", "Size", "Shape", "RulesID", "Water")
	structureBranches := []any{}
	for _, kind := range []string{"none", "ramp"} {
		structureBranches = append(structureBranches, mcpObject(map[string]any{"Kind": map[string]any{"const": kind}}, "Kind"))
	}
	for _, kind := range []string{"deep", "shallow"} {
		structureBranches = append(structureBranches, mcpObject(map[string]any{"Kind": map[string]any{"const": kind}, "CliffID": array(map[string]any{"type": "integer", "minimum": 0, "maximum": 255}, 4)}, "Kind", "CliffID"))
	}
	structureBranches = append(structureBranches, mcpObject(map[string]any{"Kind": map[string]any{"const": "cliff"}, "CliffID": array(map[string]any{"type": "integer", "minimum": 0, "maximum": 255}, 4), "Operation": map[string]any{"type": "integer", "enum": []int{0, 1, 2, 3, 4}}}, "Kind", "CliffID", "Operation"))
	compositeBody := mcpObject(map[string]any{"Structure": map[string]any{"oneOf": structureBranches}, "Material": map[string]any{"oneOf": materialBranches}, "Height": mcpObject(map[string]any{"Tool": map[string]any{"type": "string", "enum": []string{"raise", "lower", "plateau", "noise", "smooth"}}}, "Tool")}, "Structure", "Material")
	compositeBegin := mcpObject(map[string]any{"StrokeID": str, "Tool": map[string]any{"const": "composite"}, "RulesID": str, "Size": map[string]any{"type": "integer", "minimum": 1, "maximum": 8}, "Shape": map[string]any{"type": "string", "enum": []string{"circle", "square"}}, "Composite": compositeBody}, "StrokeID", "Tool", "RulesID", "Size", "Shape", "Composite")
	begin = map[string]any{"oneOf": []any{begin, rampBegin, waterBegin, compositeBegin}}
	command := mcpObject(map[string]any{"ID": str, "DocID": str, "ExpectedRevision": u64, "Action": map[string]any{"type": "string", "enum": []string{"open", "edit", "undo", "redo", "save", "recover", "brush.begin", "brush.stamp", "brush.end", "playback", "terrain.view"}}, "Path": map[string]any{"type": "string", "maxLength": 4096}, "GameDir": map[string]any{"type": "string", "maxLength": 4096}, "Edit": placementEditSchema(), "BrushBegin": begin, "BrushStamp": mcpObject(map[string]any{"StrokeID": str, "Sequence": u64, "World": array(map[string]any{"type": "number"}, 2), "Shift": boolType}, "StrokeID", "Sequence", "World"), "BrushEnd": mcpObject(map[string]any{"StrokeID": str, "LastSequence": integer, "Cancelled": boolType}, "StrokeID", "LastSequence"), "Playback": map[string]any{"type": "object"}, "TerrainView": map[string]any{"type": "object"}}, "ID", "Action")
	command["properties"].(map[string]any)["EditorProfileID"] = map[string]any{"type": "string", "enum": app.EditorProfileIDs()}
	command["properties"].(map[string]any)["Action"].(map[string]any)["enum"] = []string{"open", "edit", "special.edit", "undo", "redo", "save", "recover", "brush.begin", "brush.stamp", "brush.end", "playback", "terrain.view", "weather", "profile.prepare"}
	command["properties"].(map[string]any)["ProfilePrepare"] = mcpObject(map[string]any{"TypeID": array(map[string]any{"type": "integer", "minimum": 0, "maximum": 255}, 4), "Variation": map[string]any{"type": "integer", "minimum": 0, "maximum": int64(2147483647)}}, "TypeID", "Variation")
	command["properties"].(map[string]any)["Special"] = specialCommandSchema()
	command["properties"].(map[string]any)["Weather"] = weatherCommandSchema()
	command["properties"].(map[string]any)["Region"] = staticCommandSchema(false)
	command["properties"].(map[string]any)["MapCamera"] = staticCommandSchema(true)
	command["properties"].(map[string]any)["Action"].(map[string]any)["enum"] = append(command["properties"].(map[string]any)["Action"].(map[string]any)["enum"].([]string), "region.edit", "camera.edit")
	command["allOf"] = []any{
		map[string]any{"if": map[string]any{"required": []string{"EditorProfileID"}}, "then": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "open"}}}},
		map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "special.edit"}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{"Special"}, "not": map[string]any{"anyOf": []any{map[string]any{"required": []string{"Edit"}}, map[string]any{"required": []string{"BrushBegin"}}, map[string]any{"required": []string{"BrushStamp"}}, map[string]any{"required": []string{"BrushEnd"}}, map[string]any{"required": []string{"Playback"}}, map[string]any{"required": []string{"TerrainView"}}}}}, "else": map[string]any{"not": map[string]any{"required": []string{"Special"}}}},
	}
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "weather"}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{"Weather"}}})
	var otherPrepareFields []any
	for _, field := range []string{"Edit", "Special", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "Path", "GameDir", "EditorProfileID"} {
		otherPrepareFields = append(otherPrepareFields, map[string]any{"required": []string{field}})
	}
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "profile.prepare"}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{"ProfilePrepare", "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": otherPrepareFields}}, "else": map[string]any{"not": map[string]any{"required": []string{"ProfilePrepare"}}}})
	for _, branch := range []struct{ action, field, other string }{{"region.edit", "Region", "MapCamera"}, {"camera.edit", "MapCamera", "Region"}} {
		var forbidden []any
		for _, name := range []string{"Edit", "Special", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "ProfilePrepare", "Path", "GameDir", "EditorProfileID", branch.other} {
			forbidden = append(forbidden, map[string]any{"required": []string{name}})
		}
		command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": branch.action}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{branch.field, "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}, "else": map[string]any{"not": map[string]any{"required": []string{branch.field}}}})
	}
	unitTool := addUnitSchema(command)
	addMapResizeSchema(command)
	addTerrainPaletteSchema(command)
	addTerrainGlobalSchema(command)
	addShadowBakeSchema(command)
	addBrushStrokeSchema(command)
	addModelImportSchema(command)
	return append([]mcpTool{
		{"v3_regions", "按同Doc/revision分页读取当前静态区域作者记录", mcpObject(map[string]any{"docId": str, "revision": u64, "offset": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}}, "docId", "revision", "offset", "limit")},
		{"v3_cameras", "按同Doc/revision分页读取当前地图镜头作者记录；不改变视口", mcpObject(map[string]any{"docId": str, "revision": u64, "offset": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}}, "docId", "revision", "offset", "limit")},
		{"v3_special_read", "读取同Doc/revision/order的当前特殊地形与真实Native已知摘要", mcpObject(map[string]any{"docId": str, "expectedRevision": u64, "expectedTerrainOrder": integer, "offset": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}}, "docId", "expectedRevision", "expectedTerrainOrder", "offset", "limit")},
		{"v3_special_choices", "读取受信热C候选及明确不可用原因", mcpObject(map[string]any{"docId": str, "expectedRevision": u64, "expectedTerrainOrder": integer, "offset": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}}, "docId", "expectedRevision", "expectedTerrainOrder", "offset", "limit")},
		{"v3_state", "读取当前文档、真实BrushRulesID与有界准备/作业/渲染状态", mcpObject(map[string]any{})},
		{"v3_cliff_choices", "读取完整原CliffIDs的小页；不选择GUI工具或上传规则", mcpObject(map[string]any{"docId": str, "expectedRevision": u64, "offset": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}}, "docId", "expectedRevision", "offset", "limit")},
		{"v3_terrain_read", "按实际Doc/CAS读取最多4096点完整7B；不执行作者", mcpObject(map[string]any{"docId": str, "expectedRevision": u64, "rect": array(integer, 4)}, "docId", "expectedRevision", "rect")},
		{"v3_command", "严格原Command进入唯一队列；只接纳Job，需查询真实完成/呈现", command},
		{"v3_job", "读取原Job；不重放命令、不重抽随机", mcpObject(map[string]any{"id": str}, "id")},
		{"v3_terrain_choices", "按当前完整作者表读取坡道入口/材质小页；保重复、首匹配与真实可达来源，不加载资源或改作者", mcpObject(map[string]any{"docId": str, "expectedRevision": u64, "subject": map[string]any{"type": "string", "enum": []string{"ramp_entries", "ramp_materials"}}, "offset": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}}, "docId", "expectedRevision", "subject", "offset", "limit")},
		{"v3_object_catalog", "按当前文档分页读取类型目录；列出类型不代表资源已准备或可编辑", mcpObject(map[string]any{"docId": str, "offset": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 256}})},
		unitTool,
	}, parityTools()...)
}

// REST和MCP共同解码命令；固定数组不能由encoding/json静默丢弃多余CliffID元素。
func decodeRawCommand(raw json.RawMessage) (app.Command, error) {
	var cmd app.Command
	if err := commandUniqueFields(raw); err != nil {
		return cmd, err
	}
	if err := mcpDecode(raw, &cmd); err != nil {
		return cmd, err
	}
	var outer map[string]json.RawMessage
	if err := json.Unmarshal(raw, &outer); err != nil {
		return cmd, err
	}
	if err := decodeModelImportCommand(outer, &cmd); err != nil {
		return cmd, err
	}
	if err := decodeStaticCommand(outer, cmd); err != nil {
		return cmd, err
	}
	if err := decodeUnitCommand(outer, cmd); err != nil {
		return cmd, err
	}
	if err := decodeTerrainPaletteCommand(outer, &cmd); err != nil {
		return cmd, err
	}
	if err := decodeTerrainGlobalCommand(outer, cmd); err != nil {
		return cmd, err
	}
	if err := decodeMapResizeCommand(outer, cmd); err != nil {
		return cmd, err
	}
	if err := decodeShadowBakeCommand(outer, cmd); err != nil {
		return cmd, err
	}
	if err := decodeBrushStrokeCommand(outer, &cmd); err != nil {
		return cmd, err
	}
	find := func(v map[string]json.RawMessage, name string) json.RawMessage {
		for k, value := range v {
			if strings.EqualFold(k, name) {
				return value
			}
		}
		return nil
	}
	if rawEdit := find(outer, "Edit"); len(rawEdit) != 0 {
		if err := decodePlacementEdit(rawEdit, &cmd.Edit); err != nil {
			return cmd, err
		}
	}
	if rawPrepare := find(outer, "ProfilePrepare"); len(rawPrepare) != 0 {
		if cmd.Action != "profile.prepare" {
			return cmd, errors.New("只有profile.prepare接受ProfilePrepare，包括null")
		}
		if err := decodeProfilePrepare(rawPrepare, cmd.ProfilePrepare); err != nil {
			return cmd, err
		}
	} else if cmd.Action == "profile.prepare" {
		return cmd, errors.New("profile.prepare需要显式ProfilePrepare")
	}
	if cmd.Action == "profile.prepare" {
		for _, name := range []string{"Edit", "Special", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView", "Weather", "Path", "GameDir", "EditorProfileID"} {
			if len(find(outer, name)) != 0 {
				return cmd, errors.New("profile.prepare不接受其它命令正文，包括null")
			}
		}
	}
	if cmd.Action == "weather" {
		if err := decodeWeatherShape(find(outer, "Weather"), cmd.Weather); err != nil {
			return cmd, err
		}
	}
	if r := find(outer, "Special"); len(r) > 0 {
		if cmd.Action != "special.edit" {
			return cmd, errors.New("非special.edit不得出现Special，包括null")
		}
		v, e := decodeSpecialEdit(r)
		if e != nil {
			return cmd, e
		}
		cmd.Special = v
	} else if cmd.Action == "special.edit" {
		return cmd, errors.New("special.edit需要显式Special")
	}
	if cmd.Action == "special.edit" {
		for _, name := range []string{"Edit", "BrushBegin", "BrushStamp", "BrushEnd", "Playback", "TerrainView"} {
			if len(find(outer, name)) > 0 {
				return cmd, errors.New("special.edit不接受其它作者正文，包括null")
			}
		}
	}
	if value := find(outer, "EditorProfileID"); len(value) != 0 {
		if cmd.Action != "open" || bytes.Equal(bytes.TrimSpace(value), []byte("null")) || !app.ValidEditorProfileID(cmd.EditorProfileID) {
			return cmd, errors.New("EditorProfileID只允许open显式登记值，不接受空或null")
		}
	}
	if cmd.BrushStamp != nil {
		var stamp map[string]json.RawMessage
		if e := json.Unmarshal(find(outer, "BrushStamp"), &stamp); e != nil {
			return cmd, e
		}
		var elements []json.RawMessage
		if e := json.Unmarshal(find(stamp, "World"), &elements); e != nil || len(elements) != 2 {
			return cmd, errors.New("World必须恰好两个数")
		}
		var world [2]float64
		for n, element := range elements {
			if err := mcpDecode(element, &world[n]); err != nil {
				return cmd, errors.New("World元素必须为非null数值")
			}
		}
		cmd.BrushStamp.World = world
	}
	if cmd.BrushBegin == nil {
		return cmd, nil
	}
	var begin, cliff map[string]json.RawMessage
	if err := json.Unmarshal(find(outer, "BrushBegin"), &begin); err != nil {
		return cmd, err
	}
	if cmd.BrushBegin.Tool == editdoc.BrushComposite {
		for _, name := range []string{"Texture", "Cliff", "Water", "Ramp"} {
			if len(find(begin, name)) > 0 {
				return cmd, errors.New("Composite不得携旧工具正文，包括null")
			}
		}
		if err := decodeCompositeBegin(find(begin, "Composite"), cmd.BrushBegin.Composite); err != nil {
			return cmd, err
		}
		return cmd, nil
	}
	if len(find(begin, "Composite")) > 0 {
		return cmd, errors.New("旧工具不得携Composite，包括null")
	}
	isWater := cmd.BrushBegin.Tool == editdoc.BrushDeep || cmd.BrushBegin.Tool == editdoc.BrushShallow
	if raw := find(begin, "Water"); len(raw) > 0 && !isWater {
		return cmd, errors.New("非深浅水工具不得出现Water，包括null")
	}
	if isWater {
		if len(find(begin, "Cliff")) > 0 || len(find(begin, "Texture")) > 0 || len(find(begin, "Ramp")) > 0 || cmd.BrushBegin.Water == nil {
			return cmd, errors.New("深浅水需要唯一Water正文")
		}
		var body map[string]json.RawMessage
		if e := mcpDecode(find(begin, "Water"), &body); e != nil {
			return cmd, e
		}
		id, e := decodeCommandFourCC(find(body, "CliffID"))
		if e != nil || id == ([4]byte{}) {
			return cmd, errors.New("Water.CliffID需要非零四字ID")
		}
		cmd.BrushBegin.Water.CliffID = id
		return cmd, nil
	}
	if raw := find(begin, "Ramp"); len(raw) > 0 && cmd.BrushBegin.Tool != editdoc.BrushRamp {
		return cmd, errors.New("非ramp工具不得携Ramp字段")
	}
	if raw := find(begin, "Texture"); len(raw) > 0 && cmd.BrushBegin.Tool != editdoc.BrushTexture {
		return cmd, errors.New("非texture工具不得携Texture字段")
	}
	if cmd.BrushBegin.Tool == editdoc.BrushRamp {
		if len(find(begin, "Size")) > 0 || len(find(begin, "Shape")) > 0 || len(find(begin, "Texture")) > 0 || len(find(begin, "Cliff")) > 0 || cmd.BrushBegin.Ramp == nil {
			return cmd, errors.New("ramp必须唯一Ramp正文且不得出现Size/Shape/Texture/Cliff")
		}
		var ramp, material map[string]json.RawMessage
		if err := mcpDecode(find(begin, "Ramp"), &ramp); err != nil {
			return cmd, err
		}
		r := cmd.BrushBegin.Ramp
		if r.Entry == "native" {
			if len(find(ramp, "Material")) > 0 {
				return cmd, errors.New("native不得出现Material，包括null")
			}
		} else if r.Entry == "composite" {
			if r.Material == nil {
				return cmd, errors.New("composite需要明确Material")
			}
			if err := mcpDecode(find(ramp, "Material"), &material); err != nil {
				return cmd, err
			}
			if r.Material.Kind == "ground" {
				id, err := decodeCommandFourCC(find(material, "GroundID"))
				if err != nil {
					return cmd, err
				}
				if r.Material.GroundID == nil || r.Material.Variation == nil || len(find(material, "Variation")) == 0 || rampReservedGround(id) || id == ([4]byte{}) {
					return cmd, errors.New("ground需要明确非零非保留四字ID及变体")
				}
				*r.Material.GroundID = id
			} else if len(find(material, "GroundID")) > 0 || len(find(material, "Variation")) > 0 {
				return cmd, errors.New("非ground材质不得出现GroundID/Variation，包括null")
			}
		} else {
			return cmd, errors.New("Ramp.Entry必须显式为native/composite")
		}
		return cmd, nil
	}
	if cmd.BrushBegin.Tool == editdoc.BrushTexture {
		var texture map[string]json.RawMessage
		if err := mcpDecode(find(begin, "Texture"), &texture); err != nil {
			return cmd, err
		}
		id, err := decodeCommandFourCC(find(texture, "GroundID"))
		if err != nil {
			return cmd, err
		}
		if v := find(texture, "Variation"); bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return cmd, errors.New("Variation不得为null")
		}
		cmd.BrushBegin.Texture.GroundID = id
	}
	if raw := find(begin, "Cliff"); len(raw) > 0 && cmd.BrushBegin.Tool != editdoc.BrushCliff {
		return cmd, errors.New("非cliff工具不得携Cliff字段")
	}
	if cmd.BrushBegin.Tool != editdoc.BrushCliff {
		return cmd, nil
	}
	if raw := find(begin, "Texture"); len(raw) > 0 {
		return cmd, errors.New("cliff不得携Texture字段")
	}
	if cmd.BrushBegin.Cliff == nil {
		return cmd, errors.New("cliff需要唯一Cliff正文")
	}
	if err := json.Unmarshal(find(begin, "Cliff"), &cliff); err != nil {
		return cmd, err
	}
	var elements []json.RawMessage
	if err := json.Unmarshal(find(cliff, "CliffID"), &elements); err != nil || len(elements) != 4 {
		return cmd, errors.New("CliffID必须恰好四个byte")
	}
	var id [4]byte
	for n, element := range elements {
		if err := mcpDecode(element, &id[n]); err != nil {
			return cmd, errors.New("CliffID元素必须为非null byte")
		}
	}
	var operation uint8
	op := find(cliff, "Operation")
	if len(op) == 0 || bytes.Equal(bytes.TrimSpace(op), []byte("null")) {
		return cmd, errors.New("Operation必须显式为0..4")
	}
	if err := json.Unmarshal(op, &operation); err != nil || operation > 4 {
		return cmd, errors.New("Operation必须显式为0..4")
	}
	cmd.BrushBegin.Cliff.CliffID = id
	cmd.BrushBegin.Cliff.Operation = editdoc.CliffOperation(operation)
	return cmd, nil
}

func decodeCompositeBegin(raw json.RawMessage, b *editdoc.CompositeBrush) error {
	if b == nil {
		return errors.New("Composite必须显式为对象")
	}
	var body, structure, material map[string]json.RawMessage
	if e := mcpDecode(raw, &body); e != nil {
		return e
	}
	find := func(m map[string]json.RawMessage, name string) json.RawMessage {
		for k, v := range m {
			if strings.EqualFold(k, name) {
				return v
			}
		}
		return nil
	}
	if e := mcpDecode(find(body, "Structure"), &structure); e != nil || structure == nil {
		return errors.New("Structure必须显式为对象")
	}
	if e := mcpDecode(find(body, "Material"), &material); e != nil || material == nil {
		return errors.New("Material必须显式为对象")
	}
	for _, v := range []json.RawMessage{find(structure, "Kind"), find(material, "Kind")} {
		if len(v) == 0 || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return errors.New("Kind必须显式为非null字符串")
		}
	}
	s := &b.Structure
	switch s.Kind {
	case editdoc.CompositeNone, editdoc.CompositeRamp:
		if len(find(structure, "CliffID")) > 0 || len(find(structure, "Operation")) > 0 {
			return errors.New("此结构不得出现CliffID/Operation，包括null")
		}
	case editdoc.CompositeCliff, editdoc.CompositeDeep, editdoc.CompositeShallow:
		id, e := decodeCommandFourCC(find(structure, "CliffID"))
		if e != nil || id == ([4]byte{}) || s.CliffID == nil {
			return errors.New("结构需要非零四字CliffID")
		}
		*s.CliffID = id
		if s.Kind == editdoc.CompositeCliff {
			if len(find(structure, "Operation")) == 0 || bytes.Equal(bytes.TrimSpace(find(structure, "Operation")), []byte("null")) || s.Operation == nil {
				return errors.New("cliff需要显式Operation0..4")
			}
		} else if len(find(structure, "Operation")) > 0 {
			return errors.New("deep/shallow不得携Operation，包括null")
		}
	default:
		return errors.New("结构Kind无效")
	}
	if b.Material.Kind == editdoc.RampGround {
		id, e := decodeCommandFourCC(find(material, "GroundID"))
		if e != nil || b.Material.GroundID == nil || b.Material.Variation == nil || len(find(material, "Variation")) == 0 || bytes.Equal(bytes.TrimSpace(find(material, "Variation")), []byte("null")) {
			return errors.New("ground需要显式四字ID及Variation")
		}
		*b.Material.GroundID = id
	} else if len(find(material, "GroundID")) > 0 || len(find(material, "Variation")) > 0 {
		return errors.New("此材质不得携GroundID/Variation，包括null")
	}
	if v := find(body, "Height"); len(v) > 0 {
		if b.Height == nil || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return errors.New("Height只有省略才跳过，不接受null")
		}
		var height map[string]json.RawMessage
		if e := mcpDecode(v, &height); e != nil {
			return e
		}
		if len(find(height, "Tool")) == 0 {
			return errors.New("Height需要Tool")
		}
	}
	return editdoc.ValidateCompositeBrush(b)
}

func decodeCommandFourCC(raw json.RawMessage) ([4]byte, error) {
	var id [4]byte
	var elements []json.RawMessage
	if err := json.Unmarshal(raw, &elements); err != nil || len(elements) != 4 {
		return id, errors.New("GroundID必须恰好四个非null byte")
	}
	for n, element := range elements {
		if err := mcpDecode(element, &id[n]); err != nil {
			return id, errors.New("GroundID元素必须为非null byte")
		}
	}
	return id, nil
}
func (s *Server) decodeCommand(w http.ResponseWriter, r *http.Request) (app.Command, bool) {
	var raw json.RawMessage
	if !s.decode(w, r, &raw) {
		return app.Command{}, false
	}
	cmd, err := decodeRawCommand(raw)
	if err != nil {
		s.fail(w, http.StatusBadRequest, "命令JSON无效或含未知/错误长度参数")
		return app.Command{}, false
	}
	return cmd, true
}
