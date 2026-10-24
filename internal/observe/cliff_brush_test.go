package observe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR10ObserveTopologyBrushIngressAndDiscovery(t *testing.T) {
	s, f := testServer(t)
	w := call(s, "GET", "/v1/version", nil)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"cliff"`)) || !bytes.Contains(w.Body.Bytes(), []byte(`"mcp/2025-11-25"`)) {
		t.Fatal("发现性未声明真实入口", w.Body.String())
	}
	for op := editdoc.CliffLowerTwo; op <= editdoc.CliffRaiseTwo; op++ {
		cmd := app.Command{ID: fmt.Sprintf("begin-%d", op), Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 2, BrushBegin: &editdoc.BrushBegin{StrokeID: fmt.Sprintf("stroke-%d", op), RulesID: "rules", Tool: editdoc.BrushCliff, Size: 1, Shape: editdoc.BrushSquare, Cliff: &editdoc.CliffBrush{CliffID: [4]byte{'C', 'L', 'd', 'i'}, Operation: op}}}
		if w = call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
			t.Fatal("合法原0..4未进既有入口", w.Code, w.Body.String())
		}
	}
	if len(f.commands) != 5 {
		t.Fatal("适配器未恰好透传五个命令")
	}
	for n, cmd := range f.commands {
		if cmd.BrushBegin.Cliff.Operation != editdoc.CliffOperation(n) || cmd.BrushBegin.Texture != nil {
			t.Fatal("参数/权限被适配器改造")
		}
	}
	for _, tool := range []editdoc.BrushTool{editdoc.BrushRaise, editdoc.BrushTexture, editdoc.BrushBlight} {
		begin := &editdoc.BrushBegin{StrokeID: "typed-" + string(tool), RulesID: "rules", Tool: tool, Size: 1, Shape: editdoc.BrushSquare}
		if tool == editdoc.BrushTexture {
			begin.Texture = &editdoc.TextureBrush{GroundID: [4]byte{'L', 'd', 'r', 't'}, Variation: 0}
		}
		cmd := app.Command{ID: "typed-" + string(tool), Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 2, BrushBegin: begin}
		if w := call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
			t.Fatal("正常Go Marshal旧工具未入同一入口", tool, w.Code, w.Body.String())
		}
	}
	if len(f.commands) != 8 {
		t.Fatal("typed新旧工具未各一次真实透传")
	}
	ramp := app.Command{ID: "separate-ramp", DocID: "doc-1", ExpectedRevision: 2, Action: "brush.begin", BrushBegin: &editdoc.BrushBegin{StrokeID: "separate-ramp", RulesID: "rules", Tool: editdoc.BrushRamp, Ramp: &editdoc.RampBrush{Entry: editdoc.RampNative}}}
	if w := call(s, "POST", "/v1/commands", ramp); w.Code != 202 || len(f.commands) != 9 || f.commands[8].BrushBegin.Cliff != nil {
		t.Fatal("独立Ramp被塞入旧Cliff五算子")
	}
	// MCP真实作者文档＋受信队列另核；本主只证REST严格薄接线。
}

func TestR10ObserveTopologyStrictBodiesAndPublicDeltaOwnership(t *testing.T) {
	s, f := testServer(t)
	base := `{"ID":"bad","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":2,"BrushBegin":{"StrokeID":"x","Tool":"cliff","RulesID":"rules","Size":1,"Shape":"square","Cliff":%s%s}}`
	for _, tail := range []string{`{"CliffID":[67,76,100],"Operation":3}`, `{"CliffID":[67,76,100,105,1],"Operation":3}`, `{"CliffID":[67,76,100,105],"Operation":5}`, `{"CliffID":[67,76,100,105],"Operation":-1}`, `{"CliffID":[67,76,100,105]}`, `{"CliffID":[67,76,100,105],"Operation":null}`, `{"CliffID":[67,76,null,105],"Operation":3}`, `{"CliffID":[67,76,100,105],"cliffid":[1,2,3,4,5],"Operation":3}`, `{"CliffID":[67,76,100,105],"CliffID":[1,2,3,4],"Operation":3}`, `{"CliffID":[67,76,100,105],"Operation":3,"Variation":1}`, `{"CliffID":[67,76,100,105],"Operation":3,"seed":1}`, `null`} {
		raw := json.RawMessage(fmt.Sprintf(base, tail, ""))
		if w := call(s, "POST", "/v1/commands", raw); w.Code != 400 {
			t.Fatal("非法cliff正文未拒", string(raw), w.Code)
		}
	}
	for _, suffix := range []string{`,"Texture":null`, `,"Texture":{"GroundID":[1,2,3,4],"Variation":0}`, `,"TerrainPlan":{}`} {
		if w := call(s, "POST", "/v1/commands", json.RawMessage(fmt.Sprintf(base, `{"CliffID":[67,76,100,105],"Operation":3}`, suffix))); w.Code != 400 {
			t.Fatal("混合/私有正文未拒", suffix)
		}
	}
	for _, world := range []string{`[null,32]`, `[32,null]`, `[null,null]`, `[1,2],"World":[3,4]`, `[1,2],"world":[3,4,5]`} {
		raw := json.RawMessage(`{"ID":"bad-world","Action":"brush.stamp","DocID":"doc-1","ExpectedRevision":2,"BrushStamp":{"StrokeID":"x","Sequence":1,"World":` + world + `}}`)
		if w := call(s, "POST", "/v1/commands", raw); w.Code != 400 {
			t.Fatal("元素null/重复World未拒", string(raw), w.Code)
		}
	}
	if len(f.commands) != 0 {
		t.Fatal("坏正文已入作者队列")
	}
	_, q := r10MCPServer(t)
	_, e := q.doc.BeginBrush(editdoc.Meta{CommandID: "own-b", ExpectedRevision: 1}, editdoc.BrushBegin{StrokeID: "own", Tool: editdoc.BrushCliff, RulesID: q.rules, Size: 1, Shape: editdoc.BrushSquare, Cliff: &editdoc.CliffBrush{CliffID: q.cliff, Operation: editdoc.CliffRaiseOne}})
	if e != nil {
		t.Fatal(e)
	}
	r, e := q.doc.StampBrush(editdoc.Meta{CommandID: "own-s", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "own", Sequence: 1, World: [2]float64{32, 32}})
	if e != nil || r.Change.Terrain == nil {
		t.Fatal(e)
	}
	original := r.Change.Terrain
	out := boundedJob(app.Job{Delta: &r.Change, Brush: &r})
	if out.Delta.Terrain != nil || out.Brush.Change.Terrain != nil || r.Change.Terrain != original || len(out.Delta.Points) != 9 {
		t.Fatal("公开保Plan或改源")
	}
	out.Delta.Points[0].After[0] ^= 1
	if r.Change.Points[0].After[0] != 0 {
		t.Fatal("公开小页与原作者列表共享")
	}
}
