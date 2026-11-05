package observe

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

// MCP补齐HTTP已有的放置、资源目录、寻路、视口与截图读面；各工具沿同一controller入口，不另建状态。

// mcpContent按MCP内容块类型只出该类型字段：text块只有text，image块只有data/mimeType。
type mcpContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// 截图工具自带完整CallToolResult，tools/call不再套“见structuredContent”文本。
type mcpImageResult struct {
	Content           []mcpContent `json:"content"`
	StructuredContent any          `json:"structuredContent"`
}

func (s *Server) callParityTool(name string, raw json.RawMessage) (any, error) {
	switch name {
	case "v3_placements":
		return s.mcpPlacements(raw)
	case "v3_profiles":
		return s.mcpProfiles(raw)
	case "v3_pathing":
		return s.mcpPathing(raw)
	case "v3_camera":
		return s.mcpCamera(raw)
	case "v3_capture":
		return s.mcpCapture(raw)
	}
	return nil, errors.New("未知MCP工具")
}

// 显式字段不接受null，固定长度数组须恰好n项；与静态／单位读面同严，避免encoding/json零补或截断。
func parityArgs(raw json.RawMessage, out any, required []string, vectors map[string]int) error {
	var fields map[string]json.RawMessage
	if err := mcpDecode(raw, &fields); err != nil {
		return err
	}
	for key, value := range fields {
		if string(value) == "null" {
			return fmt.Errorf("参数%s不接受null", key)
		}
	}
	for name, n := range vectors {
		if value := specialFind(fields, name); len(value) != 0 {
			if err := exactVector(value, name, n); err != nil {
				return err
			}
		}
	}
	for _, name := range required {
		if len(specialFind(fields, name)) == 0 {
			return fmt.Errorf("缺少参数%s", name)
		}
	}
	return mcpDecode(raw, out)
}

// 与GET /v1/placements、/v1/profiles同页形状。
type mcpPage[T any] struct {
	DocID    string `json:"docId"`
	Revision uint64 `json:"revision"`
	Offset   int    `json:"offset"`
	Limit    int    `json:"limit"`
	Total    int    `json:"total"`
	Items    []T    `json:"items"`
	HasMore  bool   `json:"hasMore"`
}

func newMCPPage[T any](doc editdoc.State, offset, size int, rows []T) mcpPage[T] {
	total := len(rows)
	start := min(offset, total)
	end := start + min(size, total-start)
	return mcpPage[T]{doc.DocID, doc.Revision, offset, size, total, rows[start:end], end < total}
}

// 同GET /v1/placements：DOO装饰物／可破坏物作者全值（含Handle），世界矩形闭区间，前后同Doc/revision。
func (s *Server) mcpPlacements(raw json.RawMessage) (any, error) {
	var p struct {
		DocID    string  `json:"docId"`
		Revision uint64  `json:"revision"`
		MinX     float64 `json:"minX"`
		MinY     float64 `json:"minY"`
		MaxX     float64 `json:"maxX"`
		MaxY     float64 `json:"maxY"`
		Offset   int     `json:"offset"`
		Limit    *int    `json:"limit"`
	}
	if err := parityArgs(raw, &p, []string{"docId", "revision", "minX", "minY", "maxX", "maxY"}, nil); err != nil {
		return nil, err
	}
	size := 64
	if p.Limit != nil {
		size = *p.Limit
	}
	bounds := [4]float32{float32(p.MinX), float32(p.MinY), float32(p.MaxX), float32(p.MaxY)}
	for _, v := range bounds {
		if math.IsInf(float64(v), 0) {
			return nil, errors.New("空间边界无效")
		}
	}
	if p.DocID == "" || len(p.DocID) > 128 || p.Revision == 0 || bounds[0] > bounds[2] || bounds[1] > bounds[3] || p.Offset < 0 || size < 1 || size > limits.PageSize {
		return nil, errors.New("放置查询需要docId/revision、正序有限边界及有效offset/limit")
	}
	before := s.controller.State().Document
	if before.DocID != p.DocID || before.Revision != p.Revision {
		return nil, fmt.Errorf("%w：空间查询目标文档或版本已变化", editdoc.ErrRevisionConflict)
	}
	rows := s.controller.Placements(bounds)
	after := s.controller.State().Document
	if before.DocID != after.DocID || before.Revision != after.Revision {
		return nil, fmt.Errorf("%w：查询期间文档已变化", editdoc.ErrRevisionConflict)
	}
	return newMCPPage(after, p.Offset, size, rows), nil
}

// 同GET /v1/profiles：docId可省；给出时须为当前文档。
func (s *Server) mcpProfiles(raw json.RawMessage) (any, error) {
	var p struct {
		DocID  string `json:"docId"`
		Offset int    `json:"offset"`
		Limit  *int   `json:"limit"`
	}
	if err := parityArgs(raw, &p, nil, nil); err != nil {
		return nil, err
	}
	size := 64
	if p.Limit != nil {
		size = *p.Limit
	}
	if len(p.DocID) > 128 || p.Offset < 0 || size < 1 || size > limits.PageSize {
		return nil, errors.New("资源目录分页参数无效")
	}
	before := s.controller.State().Document
	if p.DocID != "" && p.DocID != before.DocID {
		return nil, fmt.Errorf("%w：资源目录目标文档已变化", editdoc.ErrRevisionConflict)
	}
	profiles := s.controller.Profiles()
	after := s.controller.State().Document
	if before.DocID != after.DocID || before.Revision != after.Revision {
		return nil, fmt.Errorf("%w：查询期间文档已变化", editdoc.ErrRevisionConflict)
	}
	return newMCPPage(after, p.Offset, size, profiles), nil
}

// 同GET /v1/pathing：按Doc/CAS读Save3磁盘编码寻路格，rect为[x0,y0,x1,y1]闭区间，最多4096格。
func (s *Server) mcpPathing(raw json.RawMessage) (any, error) {
	var p struct {
		DocID    string `json:"docId"`
		Revision uint64 `json:"expectedRevision"`
		Rect     [4]int `json:"rect"`
	}
	if err := parityArgs(raw, &p, []string{"docId", "expectedRevision", "rect"}, map[string]int{"rect": 4}); err != nil {
		return nil, err
	}
	r := p.Rect
	if !safeID(p.DocID) || p.Revision == 0 || r[0] < 0 || r[1] < 0 || r[2] < r[0] || r[3] < r[1] || r[2]-r[0] >= limits.PathingCells || r[3]-r[1] >= limits.PathingCells || int64(r[2]-r[0]+1)*int64(r[3]-r[1]+1) > int64(limits.PathingCells) {
		return nil, errors.New("寻路读取需要docId/expectedRevision及不超过4096格的rect")
	}
	return s.controller.ReadPathing(p.DocID, p.Revision, r)
}

// 同POST /v1/camera：只改编辑视口，不碰W3C地图镜头；姿态或投影真实变化才由宿主递增相机版本。
func (s *Server) mcpCamera(raw json.RawMessage) (any, error) {
	var p struct {
		Eye    [3]float64
		Target [3]float64
		FOV    float64
		Near   float64
		Far    float64
	}
	if err := parityArgs(raw, &p, []string{"Eye", "Target", "FOV", "Near", "Far"}, map[string]int{"Eye": 3, "Target": 3}); err != nil {
		return nil, err
	}
	if err := s.controller.SetCamera(app.Camera{Eye: p.Eye, Target: p.Target, FOV: p.FOV, Near: p.Near, Far: p.Far}); err != nil {
		return nil, err
	}
	state := s.controller.State()
	return struct {
		DocID  string     `json:"docId"`
		Camera app.Camera `json:"camera"`
	}{state.Document.DocID, state.Camera}, nil
}

// Width/Height为返回PNG尺寸；SourceWidth/SourceHeight为实际呈现帧（视图）尺寸。
type mcpCaptureReceipt struct {
	PNGReceipt
	SourceWidth  uint32 `json:"sourceWidth"`
	SourceHeight uint32 `json:"sourceHeight"`
}

const (
	mcpCaptureWait = 20 * time.Second
	mcpCaptureBox  = 1024
)

// 按调用时的当前作者／相机／环境／运行态登记截图并等其后的新帧；复用/v1/captures的登记、限额与像素预算，取完即释放。
// 刚改视口或作者时渲染器尚未应用新版本，登记冲突／忙在等待期内重读状态重试，不由调用方轮询settled。
func (s *Server) mcpCapture(raw json.RawMessage) (any, error) {
	var p struct {
		DocID     string `json:"docId"`
		Revision  uint64 `json:"expectedRevision"`
		MaxWidth  *int   `json:"maxWidth"`
		MaxHeight *int   `json:"maxHeight"`
	}
	if err := parityArgs(raw, &p, nil, nil); err != nil {
		return nil, err
	}
	box := [2]int{mcpCaptureBox, mcpCaptureBox}
	for i, v := range []*int{p.MaxWidth, p.MaxHeight} {
		if v != nil {
			box[i] = *v
		}
	}
	if len(p.DocID) > 128 || box[0] < 16 || box[0] > 4096 || box[1] < 16 || box[1] > 4096 {
		return nil, errors.New("截图参数无效：maxWidth/maxHeight需在16..4096")
	}
	id := "mcp-" + rand.Text()
	deadline := time.Now().Add(mcpCaptureWait)
	var entry *captureEntry
	for entry == nil {
		state := s.controller.State()
		if p.DocID != "" && p.DocID != state.Document.DocID || p.Revision != 0 && p.Revision != state.Document.Revision {
			return nil, fmt.Errorf("%w：截图目标文档或版本已变化", editdoc.ErrRevisionConflict)
		}
		request := render.CaptureRequest{ID: id, DocID: state.Document.DocID, Revision: state.Document.Revision, CameraRevision: state.Camera.Revision, EnvironmentRevision: state.Render.EnvironmentRevision, SimulationRevision: state.Playback.SimulationRevision}
		s.captureMu.Lock()
		if len(s.captures) >= limits.CaptureRequests || len(s.usedCaptures) >= limits.CaptureIDs {
			s.captureMu.Unlock()
			return nil, errors.New("截图请求或标识保留达到上限")
		}
		err := s.controller.RequestCapture(request)
		if err == nil {
			entry = &captureEntry{request: request, result: render.CaptureResult{ID: id, State: render.CapturePending}, afterSampleSerial: max(state.Playback.LastSampleSerial, state.Render.ReadySampleSerial)}
			s.captures[id] = entry
			s.usedCaptures[id] = struct{}{}
		}
		s.captureMu.Unlock()
		if err != nil {
			if !errors.Is(err, render.ErrConflict) && !errors.Is(err, editdoc.ErrBusy) || time.Now().After(deadline) {
				return nil, err
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	borrowed := false
	defer func() {
		s.captureMu.Lock()
		if borrowed {
			entry.borrowed--
		}
		s.discardCaptureLocked(id, entry)
		s.captureMu.Unlock()
	}()
	var result render.CaptureResult
	for !borrowed {
		s.captureMu.Lock()
		s.refreshCaptureLocked(entry)
		done, failure := entry.terminal, entry.result.Error
		if done && entry.result.State == render.CaptureCompleted {
			entry.borrowed++
			borrowed, result = true, entry.result
		}
		s.captureMu.Unlock()
		switch {
		case borrowed:
		case done:
			return nil, fmt.Errorf("截图失败（%s）：%s", failure.Stage, failure.Message)
		case time.Now().After(deadline):
			return nil, errors.New("等待新帧截图超时")
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	s.pngSlots <- struct{}{}
	defer func() { <-s.pngSlots }()
	w, h := fitBox(result.Width, result.Height, uint32(box[0]), uint32(box[1]))
	// tools/call回复共用2MiB JSON上限：base64放大4/3，留64KiB给回执与包络；超出按面积比再缩。
	budget := (limits.JSONBytes - 64<<10) / 4 * 3
	var data []byte
	for {
		var err error
		data, err = encodePNG(render.CaptureResult{Width: w, Height: h, RGBA: scaleOpaque(result.RGBA, result.Width, result.Height, w, h)})
		if err != nil {
			return nil, err
		}
		if len(data) <= budget {
			break
		}
		f := math.Sqrt(float64(budget)/float64(len(data))) * 0.95
		w, h = max(1, uint32(float64(w)*f)), max(1, uint32(float64(h)*f))
	}
	receipt := mcpCaptureReceipt{pngReceipt(entry, result, data), result.Width, result.Height}
	receipt.Width, receipt.Height = w, h
	text := fmt.Sprintf("当前视口截图%dx%d（源帧%dx%d）；docId=%s revision=%d cameraRevision=%d sampleSerial=%d", w, h, result.Width, result.Height, receipt.DocID, receipt.Revision, receipt.Camera, receipt.SampleSerial)
	return mcpImageResult{Content: []mcpContent{{Type: "image", Data: base64.StdEncoding.EncodeToString(data), MimeType: "image/png"}, {Type: "text", Text: text}}, StructuredContent: receipt}, nil
}

// 等比缩入w×h框，不放大。
func fitBox(sw, sh, w, h uint32) (uint32, uint32) {
	f := min(1, float64(w)/float64(sw), float64(h)/float64(sh))
	return max(1, uint32(math.Round(float64(sw)*f))), max(1, uint32(math.Round(float64(sh)*f)))
}

// 面积平均缩放并置alpha为255：窗口按不透明合成（Vulkan CompositeAlphaOpaque），读回alpha不代表所见画面。
func scaleOpaque(src []byte, sw, sh, dw, dh uint32) []byte {
	out := make([]byte, int(dw)*int(dh)*4)
	for y := range int(dh) {
		y0, y1 := y*int(sh)/int(dh), (y+1)*int(sh)/int(dh)
		for x := range int(dw) {
			x0, x1 := x*int(sw)/int(dw), (x+1)*int(sw)/int(dw)
			var sum [3]int
			for yy := y0; yy < y1; yy++ {
				row := src[(yy*int(sw)+x0)*4 : (yy*int(sw)+x1)*4]
				for i := 0; i < len(row); i += 4 {
					sum[0] += int(row[i])
					sum[1] += int(row[i+1])
					sum[2] += int(row[i+2])
				}
			}
			n := (y1 - y0) * (x1 - x0)
			o := (y*int(dw) + x) * 4
			out[o], out[o+1], out[o+2], out[o+3] = byte((sum[0]+n/2)/n), byte((sum[1]+n/2)/n), byte((sum[2]+n/2)/n), 255
		}
	}
	return out
}

// 与既有读工具同严：additionalProperties=false，数值/数组形状显式；null由parityArgs拒绝。
func parityTools() []mcpTool {
	str := map[string]any{"type": "string", "minLength": 1, "maxLength": 128}
	u64 := map[string]any{"type": "integer", "minimum": 1}
	offset := map[string]any{"type": "integer", "minimum": 0}
	limit := map[string]any{"type": "integer", "minimum": 1, "maximum": 256}
	number := map[string]any{"type": "number"}
	vec3 := map[string]any{"type": "array", "items": number, "minItems": 3, "maxItems": 3}
	side := map[string]any{"type": "integer", "minimum": 16, "maximum": 4096}
	return []mcpTool{
		{"v3_placements", "同GET /v1/placements：按同Doc/revision读世界矩形[minX,maxX]×[minY,maxY]内DOO装饰物／可破坏物作者全值（Handle用于edit的Update/Remove），offset默认0、limit默认64",
			mcpObject(map[string]any{"docId": str, "revision": u64, "minX": number, "minY": number, "maxX": number, "maxY": number, "offset": offset, "limit": limit}, "docId", "revision", "minX", "minY", "maxX", "maxY")},
		{"v3_profiles", "同GET /v1/profiles：分页读已载资源目录（TypeID/Variation、Ready、Editable、EditReason、寻路/阴影准备）；docId可省，给出须为当前文档；profile.prepare后据此确认可编辑",
			mcpObject(map[string]any{"docId": str, "offset": offset, "limit": limit})},
		{"v3_pathing", "同GET /v1/pathing：按Doc/CAS读Save3磁盘编码寻路格（每格32世界单位，原点为地图CenterX/CenterY），rect为[x0,y0,x1,y1]闭区间、最多4096格；Cells行优先，JSON为base64",
			mcpObject(map[string]any{"docId": str, "expectedRevision": u64, "rect": map[string]any{"type": "array", "items": offset, "minItems": 4, "maxItems": 4}}, "docId", "expectedRevision", "rect")},
		{"v3_camera", "同POST /v1/camera：设编辑视口。War3世界坐标Z向上，Eye/Target为[x,y,z]，FOV为竖直视场弧度(0,π)，Near>0且Far>Near；只改视口不改W3C地图镜头，返回docId与新相机（姿态未变则版本不变）",
			mcpObject(map[string]any{"Eye": vec3, "Target": vec3, "FOV": map[string]any{"type": "number", "exclusiveMinimum": 0, "exclusiveMaximum": math.Pi}, "Near": map[string]any{"type": "number", "exclusiveMinimum": 0}, "Far": number}, "Eye", "Target", "FOV", "Near", "Far")},
		{"v3_capture", "对当前视口截图：等当前作者／相机／环境／运行态之后的新帧，返回image/png（base64，alpha按窗口不透明合成置255）；等比缩入maxWidth×maxHeight（各默认1024、不放大，超单次回复预算再自动缩小），structuredContent给帧身份、PNG摘要与源帧尺寸；docId/expectedRevision给出时须为当前；与/v1/captures共用限额，取完即释放",
			mcpObject(map[string]any{"docId": str, "expectedRevision": u64, "maxWidth": side, "maxHeight": side})},
	}
}
