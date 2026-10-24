package observe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR11ObserveRampStrictBodiesAndCAS(t *testing.T) {
	s, f := testServer(t)
	native := editdoc.BrushBegin{StrokeID: "native", Tool: editdoc.BrushRamp, RulesID: "rules", Ramp: &editdoc.RampBrush{Entry: editdoc.RampNative}}
	if w := call(s, "POST", "/v1/commands", app.Command{ID: "native", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 2, BrushBegin: &native}); w.Code != 202 {
		t.Fatal("普通Go Marshal无法进入独立入口", w.Code, w.Body.String())
	}
	id := [4]byte{'B', 'L', 'I', 'G'}
	variation := int32(-1)
	composite := native
	composite.StrokeID = "ground"
	composite.Ramp = &editdoc.RampBrush{Entry: editdoc.RampComposite, Material: &editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &id, Variation: &variation}}
	if w := call(s, "POST", "/v1/commands", app.Command{ID: "ground", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 2, BrushBegin: &composite}); w.Code != 202 {
		t.Fatal("ASCII FourCC被错按小端原哨兵拒绝", w.Code, w.Body.String())
	}
	count := len(f.commands)
	wrap := func(body string) json.RawMessage {
		return json.RawMessage(`{"ID":"bad","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":2,"BrushBegin":` + body + `}`)
	}
	for _, body := range []string{
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":null}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{}}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"native","Material":null}}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"composite"}}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"native","entry":"native"}}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"native","resident":[1]}}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"composite","Material":{"Kind":"keep","GroundID":null}}}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"composite","Material":{"Kind":"nothing","Variation":null}}}`,
		`{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"composite","Material":{"Kind":"ground","GroundID":[1,2,3,4],"Variation":null}}}`,
		`{"StrokeID":"s","Tool":"raise","RulesID":"rules","Size":1,"Shape":"square","Ramp":null}`,
	} {
		if w := call(s, "POST", "/v1/commands", wrap(body)); w.Code != 400 {
			t.Fatal("混合/null/大小写重复/私有字段未拒", body, w.Code, w.Body.String())
		}
	}
	base := `{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"native"}%s}`
	for _, suffix := range []string{`,"Size":0`, `,"Size":null`, `,"Shape":""`, `,"Shape":null`, `,"Texture":null`, `,"Cliff":null`, `,"MaterialGrant":{}`, `,"Tick":1`} {
		if w := call(s, "POST", "/v1/commands", wrap(fmt.Sprintf(base, suffix))); w.Code != 400 {
			t.Fatal("原字段存在性被零值吞掉", suffix, w.Body.String())
		}
	}
	ground := `{"StrokeID":"s","Tool":"ramp","RulesID":"rules","Ramp":{"Entry":"composite","Material":{"Kind":"ground","GroundID":%s,"Variation":%s}}}`
	for _, array := range []string{`[1,2,3]`, `[1,2,3,4,5]`, `[1,2,null,4]`, `[1,2,3,256]`, `[0,0,0,0]`, `[71,73,76,66]`, `[72,84,79,78]`, `[82,84,79,78]`, `[239,190,173,222]`} {
		if w := call(s, "POST", "/v1/commands", wrap(fmt.Sprintf(ground, array, "0"))); w.Code != 400 {
			t.Fatal("四字/原四哨兵未拒", array, w.Body.String())
		}
	}
	for _, v := range []string{"-2", "32", "null"} {
		if w := call(s, "POST", "/v1/commands", wrap(fmt.Sprintf(ground, `[1,2,3,4]`, v))); w.Code != 400 {
			t.Fatal("变体域未拒", v)
		}
	}
	if len(f.commands) != count {
		t.Fatal("坏正文进入队列")
	}
	// 真实作者CAS错误由同一有界worker拒绝，HTTP接纳不是作者成功。
	real, q := r10MCPServer(t, true)
	before := q.doc.State()
	bad := app.Command{ID: "stale", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 99, BrushBegin: &native}
	bad.BrushBegin.RulesID = q.rules
	w := call(real, "POST", "/v1/commands", bad)
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	var job app.Job
	if json.Unmarshal(w.Body.Bytes(), &job) != nil {
		t.Fatal("无作业")
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		value, _ := q.Job(job.ID)
		if value.Status == "failed" {
			if !bytes.Contains([]byte(value.Error), []byte(editdoc.ErrRevisionConflict.Error())) {
				t.Fatal(value.Error)
			}
			if q.doc.State() != before {
				t.Fatal("旧CAS改作者")
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("真实CAS未拒绝")
}
