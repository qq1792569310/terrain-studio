package observe

import (
	"encoding/json"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR8BlightBrushIngressAndBounds(t *testing.T) {
	s, f := testServer(t)
	version := call(s, "GET", "/v1/version", nil)
	var info versionResponse
	if version.Code != 200 || json.Unmarshal(version.Body.Bytes(), &info) != nil {
		t.Fatal("版本发现失败")
	}
	found := 0
	for _, capability := range info.Capabilities {
		if capability == "blight" {
			found++
		}
	}
	if found != 1 || len(f.commands) != 0 {
		t.Fatal("荒芜能力未唯一公布或发现误入作者队列")
	}
	begin := editdoc.BrushBegin{StrokeID: "blight", Tool: editdoc.BrushBlight, Size: 8, Shape: editdoc.BrushSquare, RulesID: "actual-rules"}
	command := app.Command{ID: "blight-begin", DocID: "doc-1", ExpectedRevision: 2, Action: "brush.begin", BrushBegin: &begin}
	if w := call(s, "POST", "/v1/commands", command); w.Code != 202 || len(f.commands) != 1 || f.commands[0].BrushBegin.Tool != editdoc.BrushBlight || f.commands[0].BrushBegin.Texture != nil {
		t.Fatal("真实荒芜Begin未沿共同入口接纳", w.Code, w.Body.String())
	}
	stamp := app.Command{ID: "clear", DocID: "doc-1", ExpectedRevision: 2, Action: "brush.stamp", BrushStamp: &editdoc.BrushStamp{StrokeID: "blight", Sequence: 1, World: [2]float64{384, 384}, Shift: true}}
	if w := call(s, "POST", "/v1/commands", stamp); w.Code != 202 || len(f.commands) != 2 || !f.commands[1].BrushStamp.Shift {
		t.Fatal("每事件Shift清除参数未完整透传")
	}
	for _, tc := range []struct {
		name   string
		change func(*app.Command)
		status int
	}{
		{"混纹理", func(c *app.Command) {
			c.BrushBegin.Texture = &editdoc.TextureBrush{GroundID: [4]byte{'T', '0', '0', '0'}}
		}, 400},
		{"混作者", func(c *app.Command) { c.Edit.Height = []editdoc.HeightEdit{{Rect: [4]int{0, 0, 0, 0}, DeltaRaw: 1}} }, 400},
		{"混stamp", func(c *app.Command) { c.BrushStamp = stamp.BrushStamp }, 400},
		{"大小0", func(c *app.Command) { c.BrushBegin.Size = 0 }, 400},
		{"大小9", func(c *app.Command) { c.BrushBegin.Size = 9 }, 400},
		{"形状", func(c *app.Command) { c.BrushBegin.Shape = "triangle" }, 400},
		{"缺规则", func(c *app.Command) { c.BrushBegin.RulesID = "" }, 400},
		{"错Doc", func(c *app.Command) { c.DocID = "old" }, 409},
		{"缺CAS", func(c *app.Command) { c.ExpectedRevision = 0 }, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := command
			copyBegin := begin
			bad.BrushBegin = &copyBegin
			tc.change(&bad)
			before := len(f.commands)
			if w := call(s, "POST", "/v1/commands", bad); w.Code != tc.status || len(f.commands) != before {
				t.Fatal("非法命令进入队列", w.Code, w.Body.String())
			}
		})
	}
	// 361是作者完整上限样本；Job只裁诊断副本，B实际消费的ChangeSet不经这里。
	points := make([]editdoc.TerrainPointChange, 361)
	for n := range points {
		points[n] = editdoc.TerrainPointChange{X: n % 19, Y: n / 19, After: [7]byte{0, 32, 86, 37, 1, 77, 2}}
	}
	delta := editdoc.ChangeSet{DocID: "doc-1", BaseRevision: 2, Revision: 3, Points: points}
	bounded := boundedJob(app.Job{Delta: &delta, Brush: &editdoc.BrushReceipt{Change: delta}})
	if !bounded.DeltaTruncated || len(bounded.Delta.Points) != 256 || len(bounded.Brush.Change.Points) != 256 || len(delta.Points) != 361 || delta.Points[360].X != 18 || delta.Points[360].Y != 18 {
		t.Fatal("诊断裁剪污染完整作者正文")
	}
}
