package observe

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestMapResizeProtocol(t *testing.T) {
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
	command := func(action, field, body string) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"ID":"resize-input","Action":%q,"DocID":"doc-1","ExpectedRevision":1,%q:%s}`, action, field, body))
	}
	for _, c := range []struct {
		raw      json.RawMessage
		accepted bool
	}{
		{command("map.resize", "MapResize", `{"Edges":{"Left":32,"Right":32,"Bottom":32,"Top":32}}`), true},
		{command("map.resize", "MapResize", `{"Edges":{"Left":-4,"Right":0,"Bottom":0,"Top":0},"Playable":{"Left":4,"Right":4,"Bottom":2,"Top":6}}`), true},
		{command("map.bounds", "MapBounds", `{"Left":20,"Right":20,"Bottom":18,"Top":18}`), true},
		{command("map.resize", "MapResize", `{"Edges":{"Left":1,"Right":0,"Bottom":0}}`), false},
		{command("map.resize", "MapResize", `{"Edges":{"Left":1,"Right":0,"Bottom":0,"Top":null}}`), false},
		{command("map.bounds", "MapBounds", `{"Left":-1,"Right":0,"Bottom":0,"Top":0}`), false},
		{command("map.bounds", "MapResize", `{"Edges":{"Left":0,"Right":0,"Bottom":0,"Top":0}}`), false},
		{command("undo", "MapBounds", `{"Left":0,"Right":0,"Bottom":0,"Top":0}`), false},
		{json.RawMessage(`{"ID":"resize-input","Action":"map.bounds","DocID":"doc-1","ExpectedRevision":1}`), false},
	} {
		before := len(controller.commands)
		want := 400
		if c.accepted {
			want = 202
		}
		if response := call(s, "POST", "/v1/commands", c.raw); response.Code != want {
			t.Fatalf("HTTP结果%d，预期%d：%s", response.Code, want, c.raw)
		}
		if _, err := s.callMCPTool("v3_command", c.raw); (err == nil) != c.accepted {
			t.Fatalf("MCP结果不符：%v；%s", err, c.raw)
		}
		if delta := len(controller.commands) - before; delta != map[bool]int{true: 2, false: 0}[c.accepted] {
			t.Fatalf("HTTP/MCP未进入同一队列：%d；%s", delta, c.raw)
		}
	}
	if last := controller.commands[len(controller.commands)-1]; last.Action != "map.bounds" || last.MapBounds == nil || last.MapBounds.Right != 20 || last.MapResize != nil {
		t.Fatalf("map.bounds正文未解出：%+v", last)
	}
	schema, _ := json.Marshal(mcpTools())
	if !strings.Contains(string(schema), `"map.resize"`) || !strings.Contains(string(schema), `"MapBounds"`) {
		t.Fatal("MCP schema缺地图尺寸命令")
	}
}
