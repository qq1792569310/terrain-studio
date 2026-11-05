package observe

import (
	"encoding/json"
	"strings"
	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"testing"
)

func TestR15SpecialStrictProtocolAndDiscovery(t *testing.T) {
	s, f := testServer(t)
	good := `{"ID":"special-1","DocID":"doc-1","ExpectedRevision":2,"Action":"special.edit","Special":{"Steps":[{"Place":{"TypeID":[67,48,48,49],"World":[0,-128]}},{"Reset":{"Handle":{"Slot":0,"Generation":1},"TargetTypeID":[67,48,48,50],"World":[128,0]}}]}}`
	cmd, e := decodeRawCommand(json.RawMessage(good))
	if e != nil || len(cmd.Special.Steps) != 2 || cmd.Special.Steps[1].Reset.Handle.Slot != 0 {
		t.Fatal(cmd, e)
	}
	if w := call(s, "POST", "/v1/commands", json.RawMessage(good)); w.Code != 202 || len(f.commands) != 1 {
		t.Fatal(w.Code, w.Body)
	}
	bad := []string{strings.Replace(good, `[67,48,48,49]`, `[67,48,48]`, 1), strings.Replace(good, `[0,-128]`, `[0,-128,9]`, 1), strings.Replace(good, `"World":[0,-128]`, `"World":null`, 1), strings.Replace(good, `"World":[0,-128]`, `"World":[0,null]`, 1), strings.Replace(good, `"World":[0,-128]`, `"World":[1e100,0]`, 1), strings.Replace(good, `"World":[0,-128]`, `"World":[0,-128],"Angle":0`, 1), strings.Replace(good, `"Special":{`, `"Special":null,"special":{`, 1), strings.Replace(good, `"Action":"special.edit"`, `"Action":"undo"`, 1), strings.Replace(good, `"Special":{`, `"Edit":{},"Special":{`, 1), strings.Replace(good, `"Generation":1`, `"Generation":0`, 1), strings.Replace(good, `{"Place":`, `{"Remove":null,"Place":`, 1), strings.Replace(good, `"TypeID":[67,48,48,49],`, ``, 1)}
	for i, b := range bad {
		if _, e := decodeRawCommand(json.RawMessage(b)); e == nil {
			t.Fatal("严格字段反例被接纳", i, b)
		}
	}
	tools := mcpTools()
	found := map[string]bool{}
	for _, v := range tools {
		found[v.Name] = true
		if v.Name == "v3_command" {
			props := v.InputSchema["properties"].(map[string]any)
			if props["Special"] == nil {
				t.Fatal("MCP无Special schema")
			}
			// 各命令正文各追加一条if/then独占规则；这里只核special.edit那一条在且要求Special。
			exclusive := false
			for _, rule := range v.InputSchema["allOf"].([]any) {
				r := rule.(map[string]any)
				cond, _ := r["if"].(map[string]any)
				then, _ := r["then"].(map[string]any)
				if cond == nil || then == nil || then["not"] == nil {
					continue
				}
				props, _ := cond["properties"].(map[string]any)
				action, _ := props["Action"].(map[string]any)
				required, _ := then["required"].([]string)
				exclusive = exclusive || action != nil && action["const"] == "special.edit" && len(required) != 0 && required[0] == "Special"
			}
			if !exclusive {
				t.Fatal("MCP schema未限定Special/action独占")
			}
		}
	}
	if !found["v3_special_read"] || !found["v3_special_choices"] {
		t.Fatal("发现缺只读工具")
	}
	if len(f.commands) != 1 {
		t.Fatal("拒绝反例进入队列")
	}
	if _, e := s.callMCPTool("v3_command", json.RawMessage(strings.Replace(good, "special-1", "special-mcp", 1))); e != nil || len(f.commands) != 2 || f.commands[1].Action != "special.edit" || len(f.commands[1].Special.Steps) != 2 {
		t.Fatal("MCP未进入同一命令队列", e)
	}
}

type r15ReadController struct {
	*fakeController
	calls, bootstraps int
}

func (f *r15ReadController) StateForRead() app.Snapshot {
	f.bootstraps++
	return f.fakeController.State()
}

func (f *r15ReadController) ReadSpecial(q editdoc.SpecialQuery) (editdoc.SpecialView, error) {
	f.calls++
	s := f.State().Document
	if q.DocID != s.DocID || q.ExpectedRevision != s.Revision || q.ExpectedTerrainOrder != s.TerrainOrder {
		return editdoc.SpecialView{}, editdoc.ErrRevisionConflict
	}
	return editdoc.SpecialView{Info: editdoc.SpecialViewInfo{DocID: q.DocID, Revision: s.Revision, TerrainOrder: s.TerrainOrder, ReadFrozen: f.bootstraps > 0, Coverage: editdoc.SpecialCoverageInfo{PointCount: 300000, KnownFlagSlots: 262144}}, Offset: q.Offset, Total: 1, Rows: []editdoc.SpecialRow{}}, nil
}
func (f *r15ReadController) ReadSpecialChoices(q editdoc.SpecialChoiceQuery) (editdoc.SpecialChoicePage, error) {
	v, e := f.ReadSpecial(q)
	return editdoc.SpecialChoicePage{Info: v.Info, Offset: q.Offset, Total: 0, Choices: []editdoc.SpecialChoice{}}, e
}
func TestR15SpecialReadPagesOrderAndNativeKnown(t *testing.T) {
	s, f := testServer(t)
	r := &r15ReadController{fakeController: f}
	s.controller = r
	path := "/v1/special?docId=doc-1&expectedRevision=2&expectedTerrainOrder=0&offset=0&limit=256"
	w := call(s, "GET", path, nil)
	var v editdoc.SpecialView
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Info.Coverage.KnownFlagSlots != 262144 || v.Info.Coverage.PointCount != 300000 {
		t.Fatal(w.Code, w.Body)
	}
	for _, bad := range []string{strings.Replace(path, "&expectedTerrainOrder=0", "", 1), strings.Replace(path, "limit=256", "limit=257", 1), path + "&offset=0", strings.Replace(path, "expectedRevision=2", "expectedRevision=1", 1), path + "&Angle=0"} {
		if w := call(s, "GET", bad, nil); w.Code == 200 {
			t.Fatal(bad)
		}
	}
	out, e := s.callMCPTool("v3_special_choices", json.RawMessage(`{"docId":"doc-1","expectedRevision":2,"expectedTerrainOrder":0,"offset":1,"limit":1}`))
	if e != nil || out == nil {
		t.Fatal(e)
	}
	if _, e = s.callMCPTool("v3_special_read", json.RawMessage(`{"docId":"doc-1","expectedRevision":2,"offset":0,"limit":1}`)); e == nil {
		t.Fatal("MCP缺order仍读")
	}
	if len(f.commands) != 0 {
		t.Fatal("只读推进作者")
	}
	t.Run("only-public-state-captures-frozen-head", func(t *testing.T) {
		_ = s.controller.State()
		if r.bootstraps != 0 {
			t.Fatal("内部State占用读头")
		}
		if w := call(s, "GET", "/v1/state", nil); w.Code != 200 || r.bootstraps != 1 {
			t.Fatal("REST未走有限读bootstrap", w.Code, r.bootstraps)
		}
		if _, err := s.callMCPTool("v3_state", json.RawMessage(`{}`)); err != nil || r.bootstraps != 2 {
			t.Fatal("MCP未走同bootstrap", err, r.bootstraps)
		}
		w := call(s, "GET", path, nil)
		var view editdoc.SpecialView
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &view) != nil || !view.Info.ReadFrozen || r.bootstraps != 2 {
			t.Fatal("页未透传冻结身份或自行占头", w.Code, w.Body)
		}
		s.controller = f
		if w := call(s, "GET", "/v1/state", nil); w.Code != 200 {
			t.Fatal("旧controller未保State回退", w.Code)
		}
		s.controller = r
	})
}
