package observe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

type unitProtocolController struct{ *fakeController }

func (c *unitProtocolController) ReadUnits(id string, revision uint64, offset, limit int) (app.UnitPage, error) {
	if id != "doc-1" || revision != 2 {
		return app.UnitPage{}, editdoc.ErrRevisionConflict
	}
	p := app.UnitPage{DocID: id, Revision: revision, Offset: offset, Limit: limit, Total: 1, Items: []app.UnitView{}}
	if offset == 0 {
		p.Items = append(p.Items, app.UnitView{Handle: editdoc.Handle{Slot: 3, Generation: 1}, TypeID: [4]byte{'h', 'f', 'o', 'o'}, Kind: "unit", Owner: 1, Position: [3]float32{1, 2, 3}, Facing: .5, Ready: true})
	}
	return p, nil
}

func TestUnitProtocol(t *testing.T) {
	controller := &unitProtocolController{newFakeController()}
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
		return json.RawMessage(fmt.Sprintf(`{"ID":"unit-input","Action":%q,"DocID":"doc-1","ExpectedRevision":2,%q:%s}`, action, field, body))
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
	submit(command("unit.edit", "Unit", `{"Add":[{"TypeID":[104,102,111,111],"Owner":0,"Position":[-128.5,64]}],"Update":[{"Handle":{"Slot":3,"Generation":1},"Facing":0}],"Remove":[{"Slot":4,"Generation":2}]}`), true)
	got := controller.commands[len(controller.commands)-1].Unit
	if got == nil || got.Add[0].TypeID != [4]byte{'h', 'f', 'o', 'o'} || got.Add[0].Position != [2]float32{-128.5, 64} || got.Add[0].Facing != 0 || got.Update[0].Facing == nil || got.Update[0].Position != nil || got.Update[0].Owner != nil || got.Remove[0] != (editdoc.Handle{Slot: 4, Generation: 2}) {
		t.Fatal("单位typed正文或显式/省略存在性失真", got)
	}
	for _, body := range []string{`null`, `{}`, `{"Add":null}`, `{"Add":[null]}`, `{"Add":[{"TypeID":[104,102,111,111],"Owner":0}]}`, `{"Add":[{"TypeID":[104,102,111],"Owner":0,"Position":[0,0]}]}`, `{"Add":[{"TypeID":[104,102,111,111],"Owner":0,"Position":[0,0,0]}]}`, `{"Add":[{"TypeID":[104,102,111,111],"Owner":0,"Position":[0,null]}]}`, `{"Add":[{"TypeID":[104,102,111,111],"Owner":16,"Position":[0,0]}]}`, `{"Add":[{"TypeID":[104,102,111,111],"Owner":0,"Position":[0,0],"HitPoints":50}]}`, `{"Update":[{"Handle":{"Slot":3,"Generation":1},"Facing":null}]}`, `{"Update":[{"Handle":{"Slot":3},"Facing":1}]}`, `{"Remove":[{"Slot":4,"Generation":0}]}`} {
		submit(command("unit.edit", "Unit", body), false)
	}
	valid := string(command("unit.edit", "Unit", `{"Remove":[{"Slot":4,"Generation":2}]}`))
	for _, other := range []string{`"Edit":null`, `"Region":null`, `"ProfilePrepare":null`, `"Path":null`} {
		submit(json.RawMessage(strings.TrimSuffix(valid, "}")+","+other+"}"), false)
	}
	submit(command("undo", "Unit", `null`), false)
	submit(command("profile.prepare", "ProfilePrepare", `{"TypeID":[104,102,111,111],"Variation":0,"Owner":3}`), true)
	if owner := controller.commands[len(controller.commands)-1].ProfilePrepare.Owner; owner == nil || *owner != 3 {
		t.Fatal("单位类型准备未保留Owner")
	}
	submit(command("profile.prepare", "ProfilePrepare", `{"TypeID":[104,102,111,111],"Variation":0,"Owner":null}`), false)
	response := call(s, "GET", "/v1/units?docId=doc-1&revision=2&offset=0&limit=1", nil)
	page, err := s.callMCPTool("v3_units", json.RawMessage(`{"docId":"doc-1","revision":2,"offset":0,"limit":1}`))
	body, _ := json.Marshal(page)
	if response.Code != 200 || err != nil || !bytes.Equal(bytes.TrimSpace(response.Body.Bytes()), body) || !bytes.Contains(body, []byte(`"Kind":"unit"`)) {
		t.Fatal("HTTP/MCP单位页正文或身份不一致", response.Code, err, string(body))
	}
	if w := call(s, "GET", "/v1/units?docId=doc-1&revision=1&offset=0&limit=1", nil); w.Code != 409 {
		t.Fatal("单位分页未守CAS", w.Code)
	}
	for _, tool := range mcpTools() {
		if tool.Name == "v3_command" && tool.InputSchema["properties"].(map[string]any)["Unit"] == nil {
			t.Fatal("MCP未公开单位作者形状")
		}
	}
}
