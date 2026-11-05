package observe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/w3c"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

type staticProtocolController struct{ *fakeController }

func (c *staticProtocolController) ReadRegions(id string, revision uint64, offset, limit int) (editdoc.RegionPage, error) {
	if id != "doc-1" || revision != 2 {
		return editdoc.RegionPage{}, editdoc.ErrRevisionConflict
	}
	if offset < 0 || offset > 1 || limit < 1 || limit > 256 {
		return editdoc.RegionPage{}, editdoc.ErrInvalidEdit
	}
	p := editdoc.RegionPage{DocID: id, Revision: revision, Offset: offset, Limit: limit, Total: 1, Items: []editdoc.Region{}}
	if offset == 0 {
		p.Items = append(p.Items, editdoc.Region{Handle: editdoc.Handle{Slot: 7, Generation: 2}, Region: w3r.Region{Name: "静态区域", Rect: [4]float32{1, 2, 3, 4}, CreationNumber: 19}})
	}
	return p, nil
}

func (c *staticProtocolController) ReadCameras(id string, revision uint64, offset, limit int) (editdoc.MapCameraPage, error) {
	if id != "doc-1" || revision != 2 {
		return editdoc.MapCameraPage{}, editdoc.ErrRevisionConflict
	}
	if offset < 0 || offset > 1 || limit < 1 || limit > 256 {
		return editdoc.MapCameraPage{}, editdoc.ErrInvalidEdit
	}
	p := editdoc.MapCameraPage{DocID: id, Revision: revision, Offset: offset, Limit: limit, Total: 1, Items: []editdoc.MapCamera{}}
	if offset == 0 {
		p.Items = append(p.Items, editdoc.MapCamera{Handle: editdoc.Handle{Slot: 9, Generation: 3}, Camera: w3c.Camera{Name: "静态镜头", Target: [2]float32{10, 20}}})
	}
	return p, nil
}

func TestStaticMapProtocol(t *testing.T) {
	controller := &staticProtocolController{newFakeController()}
	s, err := Start(controller, Options{ProjectDir: testProject(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	const camera = `"Target":[0,0],"ZOffset":0,"Rotation":0,"AngleOfAttack":0,"Distance":0,"Roll":0,"FOV":0,"FarZ":0,"NearZ":0`
	command := func(action, field, body string) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"ID":"static-input","Action":%q,"DocID":"doc-1","ExpectedRevision":2,%q:%s}`, action, field, body))
	}
	submit := func(raw json.RawMessage, accepted bool) {
		t.Helper()
		before := len(controller.commands)
		response := call(s, "POST", "/v1/commands", raw)
		want := 400
		if accepted {
			want = 202
		}
		if response.Code != want {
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
	t.Run("严格两域正文与零值", func(t *testing.T) {
		submit(command("region.edit", "Region", `{"Add":[{"Rect":[0,0,32,64]}]}`), true)
		region := controller.commands[len(controller.commands)-1].Region.Add[0]
		if region.Name != "" || region.WeatherID != ([4]byte{}) || region.AmbientSound != "" || region.ColorBGRA != nil {
			t.Fatal("区域省略意图被改写", region)
		}
		submit(command("region.edit", "Region", `{"Update":[{"Handle":{"Slot":0,"Generation":1},"Name":"","WeatherID":[0,0,0,0],"ColorBGRA":[0,0,0,0]}]}`), true)
		update := controller.commands[len(controller.commands)-1].Region.Update[0]
		if update.Name == nil || *update.Name != "" || update.WeatherID == nil || *update.WeatherID != ([4]byte{}) || update.ColorBGRA == nil {
			t.Fatal("区域显式零未保持指针存在性")
		}
		submit(command("camera.edit", "MapCamera", `{"Add":[{`+camera+`}]}`), true)
		submit(command("camera.edit", "MapCamera", `{"Update":[{"Handle":{"Slot":0,"Generation":1},"Rotation":0,"Target":[0,0]}]}`), true)
		cameraUpdate := controller.commands[len(controller.commands)-1].MapCamera.Update[0]
		if cameraUpdate.Rotation == nil || *cameraUpdate.Rotation != 0 || cameraUpdate.Target == nil || cameraUpdate.Name != nil {
			t.Fatal("地图镜头显式零或省略失真")
		}
		for _, body := range []string{`null`, `{"Add":null}`, `{"Add":[null]}`, `{"Add":[{"Rect":[0,0,1]}]}`, `{"Add":[{"Rect":[0,0,1,1,2]}]}`, `{"Add":[{"Rect":[0,null,1,1]}]}`, `{"Add":[{"Rect":[1,0,0,1]}]}`, `{"Add":[{"Rect":[0,0,1,1],"Name":"a\u0000b"}]}`, `{"Add":[{"Rect":[0,0,1,1],"WeatherID":[0,0,0]}]}`, `{"Add":[{"Rect":[0,0,1,1],"ColorBGRA":null}]}`, `{"Update":[{"Handle":{"Slot":0,"Generation":1},"Name":null}]}`, `{"Remove":[{"Slot":0,"Generation":0}]}`, `{"Add":[{"Rect":[0,0,1,1],"BlockCamera":1}]}`} {
			submit(command("region.edit", "Region", body), false)
		}
		for _, body := range []string{`{"Add":[{"Target":[0,0]}]}`, `{"Add":[{` + strings.Replace(camera, `"NearZ":0`, `"NearZ":null`, 1) + `}]}`, `{"Add":[{` + strings.Replace(camera, `[0,0]`, `[0,0,0]`, 1) + `}]}`, `{"Update":[{"Handle":{"Slot":0,"Generation":1},"FOV":null}]}`, `{"Update":[{"Handle":{"Slot":0},"Rotation":0}]}`} {
			submit(command("camera.edit", "MapCamera", body), false)
		}
		valid := string(command("region.edit", "Region", `{"Add":[{"Rect":[0,0,1,1]}]}`))
		for _, other := range []string{`"Edit":null`, `"MapCamera":null`, `"Weather":null`, `"Path":null`} {
			submit(json.RawMessage(strings.TrimSuffix(valid, "}")+","+other+"}"), false)
		}
		submit(command("undo", "Region", `null`), false)
	})
	t.Run("分页与发现", func(t *testing.T) {
		for _, kind := range []string{"regions", "cameras"} {
			response := call(s, "GET", "/v1/"+kind+"?docId=doc-1&revision=2&offset=0&limit=1", nil)
			page, err := s.callMCPTool("v3_"+kind, json.RawMessage(`{"docId":"doc-1","revision":2,"offset":0,"limit":1}`))
			body, _ := json.Marshal(page)
			if response.Code != 200 || err != nil || !bytes.Equal(bytes.TrimSpace(response.Body.Bytes()), body) {
				t.Fatal("HTTP/MCP静态页正文或身份不一致", response.Code, err)
			}
			if w := call(s, "GET", "/v1/"+kind+"?docId=doc-1&revision=1&offset=0&limit=1", nil); w.Code != 409 {
				t.Fatal("静态分页未守CAS", w.Code)
			}
			if _, err := s.callMCPTool("v3_"+kind, json.RawMessage(`{"docId":"doc-1","revision":2,"offset":0,"limit":null}`)); err == nil {
				t.Fatal("静态分页null冒省略")
			}
		}
		tools := mcpTools()
		if len(tools) != 12 {
			t.Fatal("静态工具目录数量错误", len(tools))
		}
		for _, tool := range tools {
			if tool.Name == "v3_command" {
				fields := tool.InputSchema["properties"].(map[string]any)
				if fields["Region"] == nil || fields["MapCamera"] == nil {
					t.Fatal("MCP未公开静态作者形状")
				}
			}
		}
	})
}
