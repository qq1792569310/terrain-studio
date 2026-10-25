package observe

import (
	"encoding/json"
	"net/http"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func TestObserveKKWEBrushCommandsAndBounds(t *testing.T) {
	s, f := testServer(t)
	begin := editdoc.BrushBegin{StrokeID: "stroke", Tool: editdoc.BrushRaise, Size: 3, Shape: editdoc.BrushCircle, RulesID: "rules"}
	commands := []app.Command{{ID: "begin", DocID: "doc-1", ExpectedRevision: 2, Action: "brush.begin", BrushBegin: &begin}, {ID: "stamp", DocID: "doc-1", ExpectedRevision: 2, Action: "brush.stamp", BrushStamp: &editdoc.BrushStamp{StrokeID: "stroke", Sequence: 1, World: [2]float64{1, 2}}}, {ID: "end", DocID: "doc-1", ExpectedRevision: 3, Action: "brush.end", BrushEnd: &editdoc.BrushEnd{StrokeID: "stroke", LastSequence: 1, Cancelled: true}}}
	for _, cmd := range commands {
		if w := call(s, http.MethodPost, "/v1/commands", cmd); w.Code != 202 {
			t.Fatalf("合法手势未入共同队列：%d %s", w.Code, w.Body)
		}
	}
	if len(f.commands) != 3 {
		t.Fatal("笔刷未恰好进入共同入口")
	}
	bad := commands[0]
	bad.BrushStamp = commands[1].BrushStamp
	if w := call(s, "POST", "/v1/commands", bad); w.Code != 400 {
		t.Fatal("混合笔刷payload被接纳")
	}
	bad = commands[0]
	v := *bad.BrushBegin
	v.Tool = "unknown-height"
	bad.BrushBegin = &v
	if w := call(s, "POST", "/v1/commands", bad); w.Code != 400 {
		t.Fatal("未完成工具开放入口")
	}
	v.Tool = editdoc.BrushRaise
	v.Size = 9
	if w := call(s, "POST", "/v1/commands", bad); w.Code != 400 {
		t.Fatal("超尺寸笔刷被接纳")
	}
	bad = commands[2]
	bad.DocID = "old"
	if w := call(s, "POST", "/v1/commands", bad); w.Code != 409 {
		t.Fatal("旧图手势结束被转投新图")
	}
	large := make([]editdoc.TerrainPointChange, 300)
	updates := make([]editdoc.PlacementChange, 300)
	job := boundedJob(app.Job{Brush: &editdoc.BrushReceipt{Change: editdoc.ChangeSet{Points: large, Updated: updates}}, Delta: &editdoc.ChangeSet{Points: large, Updated: updates}})
	if !job.DeltaTruncated || len(job.Delta.Points) != 256 || len(job.Brush.Change.Points) != 256 || len(job.Brush.Change.Updated) != 256 || len(large) != 300 {
		t.Fatal("大诊断没有有界裁剪或污染源header")
	}
}

func TestObserveKKWERevisionBoundedReads(t *testing.T) {
	s, _ := testServer(t)
	path := "/v1/terrain?docId=doc-1&revision=2&x0=0&y0=0&x1=63&y1=63"
	w := call(s, "GET", path, nil)
	var v editdoc.TerrainView
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v.Points) != 4096 || v.DocID != "doc-1" {
		t.Fatal("版本绑定4096点读取失败")
	}
	for _, test := range []struct {
		path   string
		status int
	}{{"/v1/terrain?docId=old&revision=2&x0=0&y0=0&x1=0&y1=0", 409}, {"/v1/terrain?docId=doc-1&revision=1&x0=0&y0=0&x1=0&y1=0", 409}, {"/v1/terrain?docId=doc-1&revision=2&x0=0&y0=0&x1=64&y1=63", 400}, {"/v1/terrain?docId=doc-1&revision=2&x0=-1&y0=0&x1=1&y1=1", 400}} {
		if got := call(s, "GET", test.path, nil); got.Code != test.status {
			t.Fatalf("边界返回%d，期望%d", got.Code, test.status)
		}
	}
}

func TestObserveKKWEEnvironmentCaptureIdentity(t *testing.T) {
	s, f := testServer(t)
	for _, env := range []uint64{0, 4} {
		req := render.CaptureRequest{ID: "bad", DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: env, SimulationRevision: 6}
		w := call(s, "POST", "/v1/captures", req)
		if env == 0 && w.Code != 400 || env == 4 && w.Code != 409 {
			t.Fatal("缺失/过时环境截图被接纳")
		}
	}
	acceptCapture(t, s, f, "wrong-environment")
	f.mu.Lock()
	v := f.results["wrong-environment"]
	v.Receipt.Identity.EnvironmentRevision = 4
	f.results["wrong-environment"] = v
	f.mu.Unlock()
	w := call(s, "GET", "/v1/captures/wrong-environment", nil)
	var result captureResponse
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.State != render.CaptureFailed {
		t.Fatal("错环境回执冒成功")
	}
	acceptCapture(t, s, f, "png-environment")
	w = call(s, "GET", "/v1/captures/png-environment/png", nil)
	if w.Code != 200 || w.Header().Get("X-V3-Environment-Revision") != "5" {
		t.Fatal("PNG未绑定环境版本")
	}
}

func TestR2TextureIngressAndBoundedDeltas(t *testing.T) {
	s, f := testServer(t)
	begin := editdoc.BrushBegin{StrokeID: "texture", Tool: editdoc.BrushTexture, Size: 8, Shape: editdoc.BrushSquare, RulesID: "cold-rules", Texture: &editdoc.TextureBrush{GroundID: [4]byte{'L', 'd', 'r', 't'}, Variation: -1}}
	cmd := app.Command{ID: "texture-begin", DocID: "doc-1", ExpectedRevision: 2, Action: "brush.begin", BrushBegin: &begin}
	if got := call(s, "POST", "/v1/commands", cmd); got.Code != 202 || len(f.commands) != 1 || f.commands[0].BrushBegin.Texture.Variation != -1 {
		t.Fatal("纹理未入共同队列", got.Code)
	}
	for _, variation := range []int32{-2, 32} {
		badBegin := begin
		v := *begin.Texture
		v.Variation = variation
		badBegin.Texture = &v
		bad := cmd
		bad.BrushBegin = &badBegin
		if got := call(s, "POST", "/v1/commands", bad); got.Code != 400 {
			t.Fatal("越界variation通过", got.Code)
		}
	}
	badBegin := begin
	badBegin.Texture = nil
	bad := cmd
	bad.BrushBegin = &badBegin
	if got := call(s, "POST", "/v1/commands", bad); got.Code != 400 {
		t.Fatal("无纹理payload通过")
	}
	badBegin = begin
	badBegin.Tool = editdoc.BrushRaise
	if got := call(s, "POST", "/v1/commands", bad); got.Code != 400 {
		t.Fatal("高度混纹理payload通过")
	}
	cmd.DocID = "old"
	if got := call(s, "POST", "/v1/commands", cmd); got.Code != 409 {
		t.Fatal("纹理跨图重放通过")
	}
	points := make([]editdoc.PathingChange, 300)
	events := make([]editdoc.PlacementEvent, 300)
	delta := editdoc.ChangeSet{Pathing: points, PlacementEvents: events}
	bounded := boundedJob(app.Job{Delta: &delta, Brush: &editdoc.BrushReceipt{Change: delta}})
	if !bounded.DeltaTruncated || len(bounded.Delta.Pathing) != 256 || len(bounded.Delta.PlacementEvents) != 256 || len(bounded.Brush.Change.Pathing) != 256 || len(bounded.Brush.Change.PlacementEvents) != 256 {
		t.Fatal("新增诊断切片未共同限额")
	}
	if len(delta.Pathing) != 300 || len(delta.PlacementEvents) != 300 {
		t.Fatal("裁剪污染作者原header")
	}
}
