package observe

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	raw := strings.Replace(fmt.Sprintf(base, valid), `"ExpectedRevision":1`, `"ExpectedRevision":2`, 1)
	r := httptest.NewRequest(http.MethodPost, s.URL()+"/v1/commands", strings.NewReader(raw))
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("Authorization", "Bearer "+s.token)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.serve(w, r)
	if w.Code != http.StatusConflict || q.accepted != before {
		t.Fatal("REST CAS未在入队前拒绝", w.Code, w.Body.String())
	}
}
