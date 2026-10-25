package observe

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR12ObserveNoiseStrictBodiesAndMCP(t *testing.T) {
	t.Run("REST发现与严格正文", func(t *testing.T) {
		s, f := testServer(t)
		version := call(s, "GET", "/v1/version", nil)
		if version.Code != 200 || !bytes.Contains(version.Body.Bytes(), []byte(`"noise"`)) {
			t.Fatal("能力发现遗漏Noise", version.Body.String())
		}
		begin := editdoc.BrushBegin{StrokeID: "noise", Tool: editdoc.BrushNoise, RulesID: "rules", Size: 2, Shape: editdoc.BrushSquare}
		if w := call(s, "POST", "/v1/commands", app.Command{ID: "noise-begin", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 2, BrushBegin: &begin}); w.Code != 202 || len(f.commands) != 1 || f.commands[0].BrushBegin.Tool != editdoc.BrushNoise {
			t.Fatal("Noise未进入唯一命令入口", w.Code, w.Body.String())
		}
		wrap := func(body string) json.RawMessage {
			return json.RawMessage(`{"ID":"bad-noise","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":2,"BrushBegin":` + body + `}`)
		}
		for _, suffix := range []string{`,"Texture":null`, `,"Cliff":null`, `,"Ramp":null`, `,"MaterialGrant":{}`, `,"Intensity":100`, `,"Seed":1`, `,"Tool":"noise"`, `,"tool":"noise"`} {
			body := `{"StrokeID":"s","Tool":"noise","Size":1,"Shape":"square","RulesID":"rules"` + suffix + `}`
			if w := call(s, "POST", "/v1/commands", wrap(body)); w.Code != 400 {
				t.Fatal("混合/null/额外强度/seed/重复字段未拒", suffix, w.Code, w.Body.String())
			}
		}
		for _, body := range []string{
			`{"StrokeID":"s","Tool":"noise","Size":0,"Shape":"square","RulesID":"rules"}`,
			`{"StrokeID":"s","Tool":"noise","Size":9,"Shape":"square","RulesID":"rules"}`,
			`{"StrokeID":"s","Tool":"noise","Size":null,"Shape":"square","RulesID":"rules"}`,
			`{"StrokeID":"s","Tool":"noise","Size":1.5,"Shape":"square","RulesID":"rules"}`,
			`{"StrokeID":"s","Tool":"noise","Size":1,"Shape":null,"RulesID":"rules"}`,
			`{"StrokeID":"s","Tool":"noise","Size":1,"Shape":"triangle","RulesID":"rules"}`,
			`{"StrokeID":"s","Tool":"noise","Size":1,"Shape":"square","RulesID":null}`,
		} {
			if w := call(s, "POST", "/v1/commands", wrap(body)); w.Code != 400 {
				t.Fatal("Noise沿用高度有效域失败", body, w.Code, w.Body.String())
			}
		}
		if len(f.commands) != 1 {
			t.Fatal("坏正文进入作者队列")
		}
	})
	t.Run("MCP发现真实队列与原生Shift无效", func(t *testing.T) {
		s, q := r10MCPServer(t)
		if w := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"noise-test","version":"1"}}}`); w.Code != 200 {
			t.Fatal(w.Body.String())
		}
		if w := r10MCPCall(s, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); w.Code != 202 {
			t.Fatal(w.Body.String())
		}
		w := r10MCPCall(s, `{"jsonrpc":"2.0","id":"list","method":"tools/list","params":{}}`)
		if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"noise"`)) {
			t.Fatal("MCP schema遗漏Noise", w.Body.String())
		}
		before, err := q.doc.ReadTerrain(1, [4]int{0, 0, 16, 16})
		if err != nil {
			t.Fatal(err)
		}
		begin := editdoc.BrushBegin{StrokeID: "mcp-noise", Tool: editdoc.BrushNoise, RulesID: q.rules, Size: 1, Shape: editdoc.BrushSquare}
		r10QueueJob(t, s, q, app.Command{ID: "b-noise", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 1, BrushBegin: &begin})
		job := r10QueueJob(t, s, q, app.Command{ID: "s-noise", Action: "brush.stamp", DocID: "doc-1", ExpectedRevision: 1, BrushStamp: &editdoc.BrushStamp{StrokeID: "mcp-noise", Sequence: 1, World: [2]float64{0, 0}, Shift: true}})
		if job.Status != "author_committed" || job.Receipt != nil || job.Delta == nil || len(job.Delta.Points) != 1 || job.Revision != 2 {
			t.Fatal("MCP接纳冒呈现或真实Noise未提交", job)
		}
		after, err := q.doc.ReadTerrain(2, [4]int{0, 0, 16, 16})
		if err != nil {
			t.Fatal(err)
		}
		for n, point := range before.Points {
			want := point
			if n == 144 {
				// seed1首raw41余1，原_ftol得到7961；Shift不能反成升高。
				binary.LittleEndian.PutUint16(want[:], binary.LittleEndian.Uint16(point[:])&0xc000|7961)
			}
			if after.Points[n] != want {
				t.Fatal("MCP完整7B、限定单点或Shift语义不符", n)
			}
		}
		r10QueueJob(t, s, q, app.Command{ID: "e-noise", Action: "brush.end", DocID: "doc-1", ExpectedRevision: 2, BrushEnd: &editdoc.BrushEnd{StrokeID: "mcp-noise", LastSequence: 1}})
		count := q.accepted
		for n, body := range []string{
			`{"StrokeID":"s","Tool":"noise","Size":1,"Shape":"square","RulesID":"` + q.rules + `","Seed":1}`,
			`{"StrokeID":"s","Tool":"noise","Size":1,"Shape":"square","RulesID":"` + q.rules + `","Texture":null}`,
		} {
			args := fmt.Sprintf(`{"ID":"bad-%d","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":2,"BrushBegin":%s}`, n, body)
			response := r10MCPCall(s, `{"jsonrpc":"2.0","id":"bad","method":"tools/call","params":{"name":"v3_command","arguments":`+args+`}}`)
			if response.Code != 200 || !bytes.Contains(response.Body.Bytes(), []byte(`"isError":true`)) || q.accepted != count {
				t.Fatal("MCP坏Noise正文入队", response.Code, response.Body.String())
			}
		}
	})
}
