package observe

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestPlacementAttributeProtocol(t *testing.T) {
	const add = `"TypeID":[90,80,102,119],"Variation":0,"Position":[1,2,3],"Angle":0,"Scale":[1,1,1]`
	const update = `"Handle":{"Slot":0,"Generation":1},"Position":[1,2,3],"Angle":0,"Scale":[1,1,1]`
	command := func(edit string) json.RawMessage {
		return json.RawMessage(`{"ID":"attributes","Action":"edit","DocID":"doc-1","ExpectedRevision":2,"Edit":` + edit + `}`)
	}
	for _, transport := range []string{"HTTP", "MCP"} {
		t.Run(transport, func(t *testing.T) {
			s, f := testServer(t)
			submit := func(body json.RawMessage, accepted bool) {
				t.Helper()
				count := len(f.commands)
				if transport == "HTTP" {
					response := call(s, "POST", "/v1/commands", body)
					want := 400
					if accepted {
						want = 202
					}
					if response.Code != want {
						t.Fatalf("HTTP接纳结果%d，预期%d：%s", response.Code, want, response.Body)
					}
				} else if _, err := s.callMCPTool("v3_command", body); (err == nil) != accepted {
					t.Fatalf("MCP接纳结果不符：%v；正文%s", err, body)
				}
				if accepted && len(f.commands) != count+1 || !accepted && len(f.commands) != count {
					t.Fatal("共同队列接纳次数错误")
				}
			}
			for _, attributes := range []string{"", `,"Flags":0`, `,"Life":0`, `,"Flags":7,"Life":255`} {
				submit(command(`{"Add":[{`+add+attributes+`}]}`), true)
				got := f.commands[len(f.commands)-1].Edit.Add[0]
				if got.UseDefaultFlags != !strings.Contains(attributes, `"Flags"`) || got.UseDefaultLife != !strings.Contains(attributes, `"Life"`) {
					t.Fatal("省略字段与显式零未保持不同意图", attributes, got)
				}
				if attributes == `,"Flags":7,"Life":255` && (got.Flags != 7 || got.Life != 255) || attributes != `,"Flags":7,"Life":255` && (got.Flags != 0 || got.Life != 0) {
					t.Fatal("Add显式byte值失真", got)
				}
			}
			for _, attributes := range []string{"", `,"Variation":0,"Flags":0`, `,"Variation":2147483647,"Flags":7`} {
				submit(command(`{"Update":[{`+update+attributes+`}]}`), true)
				got := f.commands[len(f.commands)-1].Edit.Update[0]
				if attributes == "" {
					if got.Variation != nil || got.Flags != nil {
						t.Fatal("省略Update属性被写成显式零")
					}
				} else if got.Variation == nil || got.Flags == nil || attributes == `,"Variation":0,"Flags":0` && (*got.Variation != 0 || *got.Flags != 0) || attributes != `,"Variation":0,"Flags":0` && (*got.Variation != 2147483647 || *got.Flags != 7) {
					t.Fatal("Update显式属性值失真", got)
				}
			}
			for _, attributes := range []string{`,"Flags":null`, `,"Life":null`, `,"Flags":8`, `,"Flags":-1`, `,"Life":256`, `,"UseDefaultFlags":true`, `,"UseDefaultLife":true`} {
				submit(command(`{"Add":[{`+add+attributes+`}]}`), false)
			}
			for _, attributes := range []string{`,"Variation":null`, `,"Flags":null`, `,"Variation":-1`, `,"Variation":2147483648`, `,"Flags":8`, `,"Life":0`} {
				submit(command(`{"Update":[{`+update+attributes+`}]}`), false)
			}
			// Position两元省略Z、三元给出Z；其它长度与null拒绝，不被定长数组零填或截断。
			for _, position := range []string{`[1,2]`, `[1,2,3]`, `[1]`, `[1,2,3,4]`, `null`} {
				accepted, omit := position == `[1,2]` || position == `[1,2,3]`, position == `[1,2]`
				submit(command(`{"Add":[{`+strings.Replace(add, `[1,2,3]`, position, 1)+`}],"Update":[{`+strings.Replace(update, `[1,2,3]`, position, 1)+`}]}`), accepted)
				want := [3]float32{1, 2, 3}
				if omit {
					want[2] = 0
				}
				if got := f.commands[len(f.commands)-1].Edit; accepted && (got.Add[0].OmitZ != omit || got.Update[0].OmitZ != omit || got.Add[0].Position != want || got.Update[0].Position != want) {
					t.Fatal("两元/三元Position意图失真", position, got)
				}
			}
		})
	}

	t.Run("发现完整编辑形状与profile缺省", func(t *testing.T) {
		var schema map[string]any
		for _, tool := range mcpTools() {
			if tool.Name == "v3_command" {
				schema = tool.InputSchema["properties"].(map[string]any)["Edit"].(map[string]any)
			}
		}
		if schema == nil || schema["additionalProperties"] != false {
			t.Fatal("MCP未公开编辑正文形状")
		}
		fields := schema["properties"].(map[string]any)
		for _, name := range []string{"Add", "Remove", "Update", "Height"} {
			if shape, ok := fields[name].(map[string]any); !ok || shape["type"] != "array" || shape["items"] == nil {
				t.Fatal("MCP缺失真实编辑分项", name)
			}
		}
		addSchema := fields["Add"].(map[string]any)["items"].(map[string]any)
		if !reflect.DeepEqual(addSchema["required"], []string{"TypeID", "Variation", "Position", "Angle", "Scale"}) {
			t.Fatal("Add形状错误地要求缺省属性")
		}
		addFields := addSchema["properties"].(map[string]any)
		for _, name := range []string{"Flags", "Life"} {
			attribute := addFields[name].(map[string]any)
			if _, fixed := attribute["default"]; fixed || !strings.Contains(fmt.Sprint(attribute["description"]), "profile") {
				t.Fatal("Add默认值未声明来源于profile", name)
			}
		}
		updateSchema := fields["Update"].(map[string]any)["items"].(map[string]any)
		updateFields := updateSchema["properties"].(map[string]any)
		if !reflect.DeepEqual(updateSchema["required"], []string{"Handle", "Position", "Angle", "Scale"}) || updateFields["Variation"] == nil || updateFields["Flags"] == nil || updateFields["Life"] != nil {
			t.Fatal("Update未保完整变换合同或越域开放Life")
		}
		if updateFields["Flags"].(map[string]any)["maximum"] != 7 || addFields["Flags"].(map[string]any)["maximum"] != 7 {
			t.Fatal("Flags输入未限定低三位")
		}
		for _, position := range []map[string]any{addFields["Position"].(map[string]any), updateFields["Position"].(map[string]any)} {
			if position["minItems"] != 2 || position["maxItems"] != 3 || !strings.Contains(fmt.Sprint(position["description"]), "地面") {
				t.Fatal("Position未公开两元/三元及地面Z合同", position)
			}
		}
		encoded, err := json.Marshal(app.Command{Edit: editdoc.Edit{Add: []editdoc.PlacementSpec{{UseDefaultFlags: true, UseDefaultLife: true, OmitZ: true}}, Update: []editdoc.PlacementTransform{{OmitZ: true}}}})
		if err != nil || strings.Contains(string(encoded), "UseDefault") || strings.Contains(string(encoded), "OmitZ") || strings.Contains(string(encoded), `"Variation":null`) || strings.Contains(string(encoded), `"Flags":null`) {
			t.Fatal("内部缺省意图或空指针泄漏到传输字段", err)
		}
	})
}
