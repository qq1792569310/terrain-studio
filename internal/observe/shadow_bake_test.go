package observe

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestShadowBakeProtocol(t *testing.T) {
	controller := newFakeController()
	s, err := Start(controller, Options{ProjectDir: testProject(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	valid := `{"ID":"bake-input","Action":"shadow.bake","DocID":"doc-1","ExpectedRevision":2}`
	submit := func(raw string, accepted bool) {
		t.Helper()
		before := len(controller.commands)
		want := 400
		if accepted {
			want = 202
		}
		if response := call(s, "POST", "/v1/commands", json.RawMessage(raw)); response.Code != want {
			t.Fatalf("HTTP结果%d，预期%d：%s；%s", response.Code, want, response.Body, raw)
		}
		if _, err := s.callMCPTool("v3_command", json.RawMessage(raw)); (err == nil) != accepted {
			t.Fatalf("MCP结果不符：%v；%s", err, raw)
		}
		delta := 0
		if accepted {
			delta = 2
		}
		if len(controller.commands) != before+delta {
			t.Fatal("HTTP/MCP未进入同一队列或拒绝仍提交")
		}
	}
	submit(valid, true)
	if got := controller.commands[len(controller.commands)-1]; got.Action != "shadow.bake" || got.DocID != "doc-1" || got.ExpectedRevision != 2 {
		t.Fatal("shadow.bake命令失真", got)
	}
	for _, other := range []string{`"Edit":null`, `"Edit":{"Height":[]}`, `"TerrainGlobal":{"Op":"smooth"}`, `"Path":"x.w3x"`, `"Weather":null`} {
		submit(strings.TrimSuffix(valid, "}")+","+other+"}", false)
	}
	submit(`{"ID":"bake-input","Action":"shadow.bake","DocID":"doc-1"}`, false)
	for _, tool := range mcpTools() {
		if tool.Name == "v3_command" && !slices.Contains(tool.InputSchema["properties"].(map[string]any)["Action"].(map[string]any)["enum"].([]string), "shadow.bake") {
			t.Fatal("MCP未公开shadow.bake动作")
		}
	}
}
