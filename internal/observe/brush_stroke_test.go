package observe

import (
	"encoding/json"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

// HTTP与MCP v3_command同一严格解码：参数按brush.begin规则复核，点列逐点两数World，其它正文与StrokeID拒绝。
func TestBrushStrokeProtocol(t *testing.T) {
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
	submit := func(body string, accepted bool) {
		t.Helper()
		raw := `{"ID":"stroke-1","Action":"brush.stroke","DocID":"doc-1","ExpectedRevision":2` + body + `}`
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
	points := `"Points":[{"World":[0,0]},{"World":[128,0],"Shift":true}]`
	submit(`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r",`+points+`}`, true)
	got := controller.commands[len(controller.commands)-1].BrushStroke
	if got == nil || got.Tool != editdoc.BrushRaise || got.Size != 8 || len(got.Points) != 2 || got.Points[1].World != [2]float64{128, 0} || !got.Points[1].Shift {
		t.Fatal("brush.stroke正文失真", got)
	}
	submit(`,"BrushStroke":{"Tool":"cliff","Size":2,"Shape":"square","RulesID":"r","Cliff":{"CliffID":[67,76,100,105],"Operation":3},`+points+`}`, true)
	if c := controller.commands[len(controller.commands)-1].BrushStroke.Cliff; c == nil || c.CliffID != [4]byte{'C', 'L', 'd', 'i'} || c.Operation != 3 {
		t.Fatal("cliff参数未按begin同规则解码", c)
	}
	for _, bad := range []string{
		`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r","Points":[]}`,
		`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r","Points":[{"World":[0,0,0]}]}`,
		`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r","Points":[{"World":[0,null]}]}`,
		`,"BrushStroke":{"StrokeID":"x","Tool":"raise","Size":8,"Shape":"circle","RulesID":"r",` + points + `}`,
		`,"BrushStroke":{"Tool":"raise","Size":9,"Shape":"circle","RulesID":"r",` + points + `}`,
		`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r","Texture":{"GroundID":[1,2,3,4],"Variation":0},` + points + `}`,
		`,"BrushStroke":{"Tool":"cliff","Size":2,"Shape":"square","RulesID":"r","Cliff":{"CliffID":[67,76,100,105,1],"Operation":3},` + points + `}`,
		`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r",` + points + `},"BrushStamp":null`,
		`,"BrushStroke":null`,
		``,
	} {
		submit(bad, false)
	}
	many := make([]string, editdoc.BrushStrokeMaxPoints+1)
	for n := range many {
		many[n] = `{"World":[0,0]}`
	}
	submit(`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r","Points":[`+strings.Join(many[1:], ",")+`]}`, true)
	submit(`,"BrushStroke":{"Tool":"raise","Size":8,"Shape":"circle","RulesID":"r","Points":[`+strings.Join(many, ",")+`]}`, false)
	if response := call(s, "POST", "/v1/commands", json.RawMessage(`{"ID":"stamp-1","Action":"brush.stamp","DocID":"doc-1","ExpectedRevision":2,"BrushStamp":{"StrokeID":"a","Sequence":1,"World":[0,0]},"BrushStroke":null}`)); response.Code != 400 {
		t.Fatal("非brush.stroke携BrushStroke未拒绝", response.Code)
	}
	for _, tool := range mcpTools() {
		if tool.Name != "v3_command" {
			continue
		}
		branches := tool.InputSchema["properties"].(map[string]any)["BrushStroke"].(map[string]any)["oneOf"].([]any)
		if len(branches) != 4 || branches[0].(map[string]any)["properties"].(map[string]any)["StrokeID"] != nil {
			t.Fatal("MCP brush.stroke分支不符")
		}
	}
}
