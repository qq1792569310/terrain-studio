package observe

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// HTTP与MCP读面同正文：放置／资源目录／寻路逐字节一致，视口同形状；严格拒null、缺字段、短数组与CAS旧值。
func TestMCPParityReadsMatchHTTP(t *testing.T) {
	s, f := testServer(t)
	f.mu.Lock()
	for i := 0; i < 300; i++ {
		f.placements = append(f.placements, editdoc.Placement{Handle: editdoc.Handle{Slot: uint32(i), Generation: 1}, TypeID: [4]byte{'L', 'T', 'l', 't'}, Position: [3]float32{float32(i), 2, 3}})
		f.profiles = append(f.profiles, sceneimport.Profile{Name: fmt.Sprint(i), Ready: true, Editable: i%2 == 0})
	}
	f.mu.Unlock()
	same := func(path, tool, args string) {
		t.Helper()
		w := call(s, "GET", path, nil)
		v, err := s.callMCPTool(tool, json.RawMessage(args))
		body, _ := json.Marshal(v)
		if w.Code != 200 || err != nil || !bytes.Equal(bytes.TrimSpace(w.Body.Bytes()), body) {
			t.Fatal("HTTP/MCP正文不一致", tool, w.Code, err)
		}
	}
	same("/v1/placements?docId=doc-1&revision=2&minX=-1&minY=-1&maxX=1&maxY=1&offset=256&limit=256", "v3_placements", `{"docId":"doc-1","revision":2,"minX":-1,"minY":-1,"maxX":1,"maxY":1,"offset":256,"limit":256}`)
	same("/v1/placements?docId=doc-1&revision=2&minX=-1&minY=-1&maxX=1&maxY=1", "v3_placements", `{"docId":"doc-1","revision":2,"minX":-1,"minY":-1,"maxX":1,"maxY":1}`)
	same("/v1/profiles?offset=250&limit=64", "v3_profiles", `{"offset":250,"limit":64}`)
	same("/v1/profiles?docId=doc-1", "v3_profiles", `{"docId":"doc-1"}`)
	same("/v1/pathing?docId=doc-1&revision=2&x0=3&y0=4&x1=66&y1=67", "v3_pathing", `{"docId":"doc-1","expectedRevision":2,"rect":[3,4,66,67]}`)
	for _, c := range []struct{ tool, args string }{
		{"v3_placements", `{"docId":"doc-1","revision":2,"minX":-1,"minY":-1,"maxX":1}`},
		{"v3_placements", `{"docId":"doc-1","revision":2,"minX":-1,"minY":-1,"maxX":1,"maxY":null}`},
		{"v3_placements", `{"docId":"doc-1","revision":2,"minX":2,"minY":-1,"maxX":1,"maxY":1}`},
		{"v3_placements", `{"docId":"doc-1","revision":2,"minX":-1e39,"minY":-1,"maxX":1,"maxY":1}`},
		{"v3_placements", `{"docId":"doc-1","revision":2,"minX":-1,"minY":-1,"maxX":1,"maxY":1,"limit":257}`},
		{"v3_placements", `{"docId":"doc-1","revision":2,"minX":-1,"minY":-1,"maxX":1,"maxY":1,"extra":1}`},
		{"v3_profiles", `{"limit":null}`},
		{"v3_profiles", `{"limit":0}`},
		{"v3_pathing", `{"docId":"doc-1","expectedRevision":2,"rect":[0,0,1]}`},
		{"v3_pathing", `{"docId":"doc-1","expectedRevision":2,"rect":[0,0,1,null]}`},
		{"v3_pathing", `{"docId":"doc-1","expectedRevision":2,"rect":[0,0,64,64]}`},
		{"v3_camera", `{"Eye":[0,-100,100],"Target":[0,0],"FOV":1,"Near":16,"Far":30000}`},
		{"v3_camera", `{"Eye":[0,-100,100],"Target":[0,0,0],"FOV":null,"Near":16,"Far":30000}`},
		{"v3_camera", `{"Eye":[0,-100,100],"Target":[0,0,0],"FOV":1,"Near":16}`},
		{"v3_camera", `{"Eye":[0,-100,100],"Target":[0,0,0],"FOV":1,"Near":16,"Far":30000,"Revision":9}`},
	} {
		if _, err := s.callMCPTool(c.tool, json.RawMessage(c.args)); err == nil {
			t.Fatal("非法参数被接纳", c.tool, c.args)
		}
	}
	for _, c := range []struct{ tool, args string }{
		{"v3_placements", `{"docId":"doc-1","revision":1,"minX":-1,"minY":-1,"maxX":1,"maxY":1}`},
		{"v3_profiles", `{"docId":"old"}`},
		{"v3_pathing", `{"docId":"doc-1","expectedRevision":1,"rect":[0,0,1,1]}`},
	} {
		if _, err := s.callMCPTool(c.tool, json.RawMessage(c.args)); !errors.Is(err, editdoc.ErrRevisionConflict) {
			t.Fatal("旧Doc/revision未按CAS拒绝", c.tool, err)
		}
	}
	v, err := s.callMCPTool("v3_camera", json.RawMessage(`{"Eye":[100,-900,1200],"Target":[100,0,0],"FOV":0.9,"Near":16,"Far":30000}`))
	camera, _ := json.Marshal(v)
	w := call(s, "POST", "/v1/camera", map[string]any{"Eye": []float64{100, -900, 1200}, "Target": []float64{100, 0, 0}, "FOV": 0.9, "Near": 16, "Far": 30000})
	if err != nil || w.Code != 200 || !bytes.Equal(bytes.Replace(camera, []byte(`"Revision":4`), []byte(`"Revision":5`), 1), bytes.TrimSpace(w.Body.Bytes())) || f.State().Camera.Revision != 5 {
		t.Fatal("v3_camera与POST /v1/camera形状或视口不一致", err, string(camera), w.Body.String())
	}
	list := r10MCPCall(s, `{"jsonrpc":"2.0","id":"list","method":"tools/list","params":{}}`)
	for _, name := range []string{"v3_placements", "v3_profiles", "v3_pathing", "v3_camera", "v3_capture"} {
		if !bytes.Contains(list.Body.Bytes(), []byte(`"name":"`+name+`"`)) {
			t.Fatal("tools/list缺新工具", name)
		}
	}
	var page mcpPage[editdoc.Placement]
	if json.Unmarshal(r10Tool(t, s, "v3_placements", map[string]any{"docId": "doc-1", "revision": 2, "minX": 0, "minY": 0, "maxX": 1, "maxY": 1, "offset": 2, "limit": 3}), &page) != nil || page.Total != 300 || len(page.Items) != 3 || page.Items[0].Handle.Slot != 2 || !page.HasMore {
		t.Fatal("tools/call未经新工具返回同页", page)
	}
}

// 首次登记冲突（视口版本未应用）后重试，像素异步送达；返回的PNG可解码且与回执、源帧一致，取完释放。
type captureParityController struct {
	*fakeController
	width, height uint32
	rgba          []byte
	conflicts     int
}

func (c *captureParityController) RequestCapture(req render.CaptureRequest) error {
	c.mu.Lock()
	if c.conflicts > 0 {
		c.conflicts--
		c.mu.Unlock()
		return fmt.Errorf("%w：视口版本尚未应用", render.ErrConflict)
	}
	width, height, rgba := c.width, c.height, c.rgba
	c.mu.Unlock()
	if err := c.fakeController.RequestCapture(req); err != nil {
		return err
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		result := completed(req)
		result.Width, result.Height, result.RGBA = width, height, rgba
		result.Receipt.Width, result.Receipt.Height = width, height
		c.mu.Lock()
		c.results[req.ID] = result
		c.mu.Unlock()
	}()
	return nil
}

func TestMCPCaptureReturnsDecodablePNG(t *testing.T) {
	c := &captureParityController{fakeController: newFakeController(), width: 40, height: 20, conflicts: 2}
	for i := 0; i < 40*20; i++ {
		c.rgba = append(c.rgba, byte(i), byte(i*7), byte(i*13), 0)
	}
	s, err := Start(c, Options{ProjectDir: testProject(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	shot := func(args map[string]any) (mcpCaptureReceipt, image.Image) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "v3_capture", "arguments": args}})
		w := r10MCPCall(s, string(body))
		var reply struct {
			Result struct {
				Content    []mcpContent      `json:"content"`
				Structured mcpCaptureReceipt `json:"structuredContent"`
				IsError    bool              `json:"isError"`
			} `json:"result"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply.Result.IsError || len(reply.Result.Content) != 2 || reply.Result.Content[0].Type != "image" || reply.Result.Content[0].MimeType != "image/png" || reply.Result.Content[1].Type != "text" {
			t.Fatal("截图工具未返回image内容", w.Code, w.Body.Len())
		}
		data, err := base64.StdEncoding.DecodeString(reply.Result.Content[0].Data)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		r := reply.Result.Structured
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != r.SHA256 || r.Bytes != len(data) || img.Bounds() != image.Rect(0, 0, int(r.Width), int(r.Height)) || r.SourceWidth != c.width || r.SourceHeight != c.height || r.DocID != "doc-1" || r.Revision != 2 || r.Camera != 3 {
			t.Fatal("PNG不能解码或与回执不符", err, r)
		}
		return r, img
	}
	r, img := shot(map[string]any{})
	if r.Width != 40 || r.Height != 20 || c.conflicts != 0 {
		t.Fatal("未在登记冲突后重试或默认框缩放了小视图", r.Width, r.Height, c.conflicts)
	}
	for i := 0; i < 40*20; i++ {
		got := color.NRGBAModel.Convert(img.At(i%40, i/40)).(color.NRGBA)
		if got != (color.NRGBA{c.rgba[i*4], c.rgba[i*4+1], c.rgba[i*4+2], 255}) {
			t.Fatal("1:1截图像素失真或alpha未置不透明", i, got)
		}
	}
	if r, _ = shot(map[string]any{"maxWidth": 16, "maxHeight": 16, "docId": "doc-1", "expectedRevision": 2}); r.Width != 16 || r.Height != 8 {
		t.Fatal("未等比缩入框", r.Width, r.Height)
	}
	// 噪声帧PNG超单次回复预算时按面积比再缩，回复仍在2MiB JSON门内。
	c.mu.Lock()
	c.width, c.height, c.rgba = 1024, 1024, make([]byte, 1024*1024*4)
	for i, seed := 0, uint32(1); i < len(c.rgba); i++ {
		seed = seed*1664525 + 1013904223
		c.rgba[i] = byte(seed >> 24)
	}
	c.mu.Unlock()
	if r, _ = shot(map[string]any{"maxWidth": 4096, "maxHeight": 4096}); r.Width >= 1024 || r.Width != r.Height || r.Bytes > (limits.JSONBytes-64<<10)/4*3 {
		t.Fatal("超预算未自动缩小", r.Width, r.Height, r.Bytes)
	}
	for _, args := range []string{`{"maxWidth":8}`, `{"maxHeight":null}`, `{"docId":"old"}`, `{"expectedRevision":1}`, `{"scale":1}`} {
		if _, err := s.callMCPTool("v3_capture", json.RawMessage(args)); err == nil {
			t.Fatal("非法截图参数或旧CAS被接纳", args)
		}
	}
	s.captureMu.Lock()
	open, pixels, used := len(s.captures), s.pixelBytes, len(s.usedCaptures)
	s.captureMu.Unlock()
	c.mu.Lock()
	released := len(c.releases)
	c.mu.Unlock()
	if open != 0 || pixels != 0 || used != 3 || released != 3 {
		t.Fatal("截图未释放或拒绝仍登记", open, pixels, used, released)
	}
}
