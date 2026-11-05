package observe

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

func TestTerrainGlobalProtocol(t *testing.T) {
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
	command := func(action, body string) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"ID":"global-input","Action":%q,"DocID":"doc-1","ExpectedRevision":2,"TerrainGlobal":%s}`, action, body))
	}
	submit := func(raw json.RawMessage, accepted bool) {
		t.Helper()
		before := len(controller.commands)
		want := 400
		if accepted {
			want = 202
		}
		if response := call(s, "POST", "/v1/commands", raw); response.Code != want {
			t.Fatalf("HTTP结果%d，预期%d：%s；%s", response.Code, want, response.Body, raw)
		}
		if _, err := s.callMCPTool("v3_command", raw); (err == nil) != accepted {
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
	submit(command("terrain.global", `{"Op":"smooth","Rect":[1,2,30,40],"Passes":3,"Shift":true}`), true)
	got := controller.commands[len(controller.commands)-1].TerrainGlobal
	if got == nil || got.Op != editdoc.TerrainGlobalSmooth || got.Rect == nil || *got.Rect != [4]int{1, 2, 30, 40} || got.Passes != 3 || !got.Shift {
		t.Fatal("TerrainGlobal正文失真", got)
	}
	submit(command("terrain.global", `{"Op":"offset","Offset":-64}`), true)
	if got = controller.commands[len(controller.commands)-1].TerrainGlobal; got.Rect != nil || got.Offset != -64 {
		t.Fatal("省略Rect未保持整图语义", got)
	}
	for _, body := range []string{`null`, `{}`, `{"Op":"flatten"}`, `{"Op":"smooth","Rect":[1,2,3]}`, `{"Op":"smooth","Rect":[1,2,3,4,5]}`, `{"Op":"smooth","Rect":[1,2,null,4]}`, `{"Op":"smooth","Rect":null}`, `{"Op":"smooth","Radius":2}`} {
		submit(command("terrain.global", body), false)
	}
	valid := string(command("terrain.global", `{"Op":"randomize"}`))
	for _, other := range []string{`"Edit":null`, `"Unit":null`, `"BrushStamp":null`, `"Path":null`} {
		submit(json.RawMessage(strings.TrimSuffix(valid, "}")+","+other+"}"), false)
	}
	submit(command("undo", `null`), false)
	submit(command("undo", `{"Op":"smooth"}`), false)
	for _, tool := range mcpTools() {
		if tool.Name == "v3_command" && tool.InputSchema["properties"].(map[string]any)["TerrainGlobal"] == nil {
			t.Fatal("MCP未公开TerrainGlobal形状")
		}
	}
}
