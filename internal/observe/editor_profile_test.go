package observe

import (
	"encoding/json"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/app"
)

func TestR13EditorProfileOpenOnlyRESTAndMCP(t *testing.T) {
	for _, body := range []string{`{"ID":"open-profile","Action":"open","Path":"fixture.w3x"}`, `{"ID":"open-profile","Action":"open","Path":"fixture.w3x","EditorProfileID":"kkwe-water-limits-on"}`, `{"ID":"open-profile","Action":"open","Path":"fixture.w3x","EditorProfileID":"kkwe-water-limits-off"}`} {
		for _, transport := range []string{"rest", "mcp"} {
			s, f := testServer(t)
			if transport == "rest" {
				w := call(s, "POST", "/v1/commands", json.RawMessage(body))
				if w.Code != 202 {
					t.Fatal("合法省略/登记profile未接共同队列", transport, w.Code, w.Body)
				}
			} else {
				if _, err := s.callMCPTool("v3_command", json.RawMessage(body)); err != nil {
					t.Fatal("MCP原严格入口拒合法profile", err)
				}
			}
			if len(f.commands) != 1 {
				t.Fatal("profile重复入队")
			}
		}
	}
	for _, body := range []string{`{"ID":"bad-profile","Action":"open","Path":"fixture.w3x","EditorProfileID":""}`, `{"ID":"bad-profile","Action":"open","Path":"fixture.w3x","EditorProfileID":null}`, `{"ID":"bad-profile","Action":"open","Path":"fixture.w3x","EditorProfileID":"unknown"}`, `{"ID":"bad-profile","Action":"undo","DocID":"doc-1","ExpectedRevision":2,"EditorProfileID":"kkwe-water-limits-on"}`, `{"ID":"bad-profile","Action":"undo","DocID":"doc-1","ExpectedRevision":2,"EditorProfileID":null}`, `{"ID":"bad-profile","Action":"undo","DocID":"doc-1","ExpectedRevision":2,"EditorProfileID":""}`, `{"ID":"bad-profile","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":2,"EditorProfileID":"kkwe-water-limits-off"}`} {
		s, f := testServer(t)
		if w := call(s, "POST", "/v1/commands", json.RawMessage(body)); w.Code != 400 {
			t.Fatal("非法presence/profile通过REST", body, w.Code)
		}
		if _, err := s.callMCPTool("v3_command", json.RawMessage(body)); err == nil {
			t.Fatal("非法profile通过MCP", body)
		}
		if len(f.commands) != 0 {
			t.Fatal("拒绝profile仍入队")
		}
	}
}
func TestR13EditorProfileDiscoveryAndOmittedLegacyDTO(t *testing.T) {
	var schema map[string]any
	for _, tool := range mcpTools() {
		if tool.Name == "v3_command" {
			raw, _ := json.Marshal(tool.InputSchema)
			if err := json.Unmarshal(raw, &schema); err != nil {
				t.Fatal(err)
			}
		}
	}
	properties := schema["properties"].(map[string]any)
	profile := properties["EditorProfileID"].(map[string]any)
	raw, _ := json.Marshal(profile["enum"])
	var values []string
	json.Unmarshal(raw, &values)
	if !reflect.DeepEqual(values, app.EditorProfileIDs()) || schema["allOf"] == nil {
		t.Fatal("MCP发现枚举/Open-only限制缺失", schema)
	}
	data, _ := json.Marshal(app.Command{ID: "legacy", Action: "undo", DocID: "doc-1", ExpectedRevision: 2})
	var fields map[string]json.RawMessage
	json.Unmarshal(data, &fields)
	if _, ok := fields["EditorProfileID"]; ok {
		t.Fatal("新字段污染无选择旧DTO为显式空presence")
	}
	if _, err := decodeRawCommand(data); err != nil {
		t.Fatal("省略profile破坏旧命令", err)
	}
}
