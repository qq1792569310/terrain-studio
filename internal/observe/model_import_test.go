package observe

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestModelImportProtocol(t *testing.T) {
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
	command := func(body string) string {
		return `{"ID":"model-import","Action":"model.import","DocID":"doc-1","ExpectedRevision":2,"ModelImport":` + body + `}`
	}
	submit := func(raw string, accepted bool) {
		t.Helper()
		before := len(controller.commands)
		want := 400
		if accepted {
			want = 202
		}
		if response := call(s, "POST", "/v1/commands", json.RawMessage(raw)); response.Code != want {
			t.Fatalf("HTTP状态%d，预期%d：%s；%s", response.Code, want, response.Body, raw)
		}
		if _, err := s.callMCPTool("v3_command", json.RawMessage(raw)); (err == nil) != accepted {
			t.Fatalf("MCP状态不符：%v；%s", err, raw)
		}
		if accepted {
			if len(controller.commands) != before+2 || !reflect.DeepEqual(controller.commands[before], controller.commands[before+1]) {
				t.Fatal("HTTP/MCP未进入同一形状与队列")
			}
		} else if len(controller.commands) != before {
			t.Fatal("拒绝正文仍进入作者队列")
		}
	}
	submit(command(`{"SourcePath":"F:/模型/外部.mdx","DependencyRoot":"F:/模型"}`), true)
	submit(command(`{"ModelPath":"Doodads/Example.mdx","Kind":"destructible","BaseTypeID":[66,48,48,48],"Name":"导入树"}`), true)
	submit(command(`{"ModelPath":"Doodads/Example.mdx","DependencyRoot":"F:/模型"}`), false)
	got := controller.commands[len(controller.commands)-1].ModelImport
	if got == nil || got.Kind != "destructible" || got.BaseTypeID != ([4]byte{'B', '0', '0', '0'}) || got.Name != "导入树" {
		t.Fatal("导入typed正文失真", got)
	}
	for _, body := range []string{`null`, `{}`, `{"SourcePath":null}`, `{"SourcePath":""}`, `{"SourcePath":"x.mdx","ModelPath":"a.mdx"}`, `{"ModelPath":"x.mdx","Kind":"unit"}`, `{"ModelPath":"x.mdx","Kind":"item"}`, `{"ModelPath":"x.mdx","Kind":null}`, `{"ModelPath":"x.mdx","Name":null}`, `{"ModelPath":"x.mdx","DependencyRoot":null}`, `{"ModelPath":"x.mdx","BaseTypeID":null}`, `{"ModelPath":"x.mdx","BaseTypeID":[1,2,3]}`, `{"ModelPath":"x.mdx","BaseTypeID":[1,2,3,4,5]}`, `{"ModelPath":"x.mdx","BaseTypeID":[1,2,null,4]}`, `{"ModelPath":"x.mdx","BaseTypeID":[0,0,0,0]}`, `{"ModelPath":"x.mdx","BaseTypeID":[1,2,256,4]}`, `{"ModelPath":"x.mdx","Owner":0}`, `{"ModelPath":"x.mdx","modelpath":"y.mdx"}`} {
		submit(command(body), false)
	}
	valid := command(`{"ModelPath":"x.mdx"}`)
	for _, field := range []string{"Edit", "Unit", "Region", "MapCamera", "BrushStroke", "ProfilePrepare", "Path", "EditorProfileID"} {
		submit(strings.TrimSuffix(valid, "}")+`,"`+field+`":null}`, false)
	}
	submit(`{"ID":"wrong-arm","Action":"undo","DocID":"doc-1","ExpectedRevision":2,"ModelImport":null}`, false)
	for _, tool := range mcpTools() {
		if tool.Name != "v3_command" {
			continue
		}
		properties := tool.InputSchema["properties"].(map[string]any)
		body, ok := properties["ModelImport"].(map[string]any)
		if !ok || len(body["oneOf"].([]any)) != 2 {
			t.Fatal("MCP未公开导入互斥路径形状")
		}
		kinds := body["properties"].(map[string]any)["Kind"].(map[string]any)["enum"].([]string)
		if !reflect.DeepEqual(kinds, []string{"doodad", "destructible"}) {
			t.Fatal("MCP错误开放单位物编", kinds)
		}
	}
	job := app.Job{ModelImport: &sceneimport.ModelImportResult{TypeID: [4]byte{'D', '0', '0', '0'}, Kind: "doodad", ModelPath: "model.mdx", Members: []string{"war3map.w3d"}}, Delta: &editdoc.ChangeSet{ResourcesChanged: true, ResourceMembers: []string{"war3map.w3d"}}}
	copy := boundedJob(job)
	copy.ModelImport.Members[0], copy.Delta.ResourceMembers[0] = "changed", "changed"
	if job.ModelImport.Members[0] != "war3map.w3d" || job.Delta.ResourceMembers[0] != "war3map.w3d" {
		t.Fatal("导入读面借用了作者切片")
	}
}
