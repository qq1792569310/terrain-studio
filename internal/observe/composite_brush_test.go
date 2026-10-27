package observe

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR25ObserveCompositeStrictBodiesAndCAS(t *testing.T) {
	base := `{"ID":"b","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":1,"BrushBegin":{"StrokeID":"x","Tool":"composite","RulesID":"mcp-real-rules","Size":1,"Shape":"square","Composite":%s}}`
	valid := `{"Structure":{"Kind":"none"},"Material":{"Kind":"nothing"}}`
	for _, body := range []string{
		`null`, `{}`, `{"Structure":null,"Material":{"Kind":"nothing"}}`, `{"Structure":{"Kind":"none"},"Material":null}`,
		`{"Structure":{"Kind":"none","CliffID":null},"Material":{"Kind":"nothing"}}`,
		`{"Structure":{"Kind":"deep","CliffID":[67,76,null,105]},"Material":{"Kind":"keep"}}`,
		`{"Structure":{"Kind":"cliff","CliffID":[67,76,100,105]},"Material":{"Kind":"keep"}}`,
		`{"Structure":{"Kind":"none"},"Material":{"Kind":"ground","GroundID":[76,100,114,116],"Variation":null}}`,
		`{"Structure":{"Kind":"none"},"Material":{"Kind":"keep"},"Height":null}`,
		`{"Structure":{"Kind":"none"},"Material":{"Kind":"nothing"},"Stage":0}`,
		`{"Structure":{"Kind":"none","kind":"ramp"},"Material":{"Kind":"nothing"}}`,
		`{"Structure":{"Kind":"none"},"Material":{"Kind":"keep"}}`,
	} {
		if _, e := decodeRawCommand(json.RawMessage(fmt.Sprintf(base, body))); e == nil {
			t.Fatal("坏组合raw正文通过", body)
		}
	}
	cmd, e := decodeRawCommand(json.RawMessage(fmt.Sprintf(base, valid)))
	if e != nil || validateBrushCommand(cmd) != nil {
		t.Fatal("合法组合未通过共同raw/typed门", e)
	}
	old := strings.Replace(fmt.Sprintf(base, valid), `"Tool":"composite"`, `"Tool":"raise"`, 1)
	if _, e = decodeRawCommand(json.RawMessage(old)); e == nil {
		t.Fatal("旧工具接纳Composite")
	}
	s, q := r10MCPServer(t, true, true)
	before := q.accepted
	// Doc身份由REST共同门立即拒绝；版本CAS沿R11合同交给真实Doc worker。
	wrongDoc := strings.Replace(fmt.Sprintf(base, valid), `"DocID":"doc-1"`, `"DocID":"old-doc"`, 1)
	if w := call(s, http.MethodPost, "/v1/commands", json.RawMessage(wrongDoc)); w.Code != http.StatusConflict || q.accepted != before {
		t.Fatal("REST错Doc身份未在入队前拒绝", w.Code, w.Body.String())
	}
	state := q.doc.State()
	raw := strings.Replace(fmt.Sprintf(base, valid), `"ExpectedRevision":1`, `"ExpectedRevision":2`, 1)
	r := httptest.NewRequest(http.MethodPost, s.URL()+"/v1/commands", strings.NewReader(raw))
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("Authorization", "Bearer "+s.token)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.serve(w, r)
	if w.Code != http.StatusAccepted || q.accepted != before+1 {
		t.Fatal("真实Doc测试队列未按既有边界接纳", w.Code, w.Body.String())
	}
	var job app.Job
	if json.Unmarshal(w.Body.Bytes(), &job) != nil || job.ID == "" {
		t.Fatal("CAS负例没有返回有界队列Job")
	}
	// mock Submit只表示接纳，不能凭它给产品增加另一套前端版本CAS。
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		value, ok := q.Job(job.ID)
		if ok && value.Status == "failed" {
			if !strings.Contains(value.Error, editdoc.ErrRevisionConflict.Error()) || q.doc.State() != state || value.Brush != nil || value.Delta != nil {
				t.Fatal("真实作者CAS未拒绝或污染作者状态", value)
			}
			return
		}
		if ok && value.Status != "queued" {
			t.Fatal("旧CAS被冒为作者成功", value)
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("真实Doc测试队列未完成CAS负例")
}
