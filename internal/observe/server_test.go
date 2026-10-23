package observe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type fakeController struct {
	mu           sync.Mutex
	state        app.Snapshot
	profiles     []sceneimport.Profile
	placements   []editdoc.Placement
	playbackRows []app.PlaybackObject
	sequenceRows []mdx.ClassicSequenceInfo
	commands     []app.Command
	results      map[string]render.CaptureResult
	requests     map[string]render.CaptureRequest
	releases     map[string]int
}

func newFakeController() *fakeController {
	return &fakeController{state: app.Snapshot{Version: app.Version, Document: editdoc.State{DocID: "doc-1", Revision: 2}, Camera: app.Camera{Revision: 3}, Render: render.Status{EnvironmentRevision: 5}, Playback: app.PlaybackSnapshot{DocID: "doc-1", SimulationRevision: 6, Speed: 1}}, results: make(map[string]render.CaptureResult), requests: make(map[string]render.CaptureRequest), releases: make(map[string]int)}
}

func (f *fakeController) State() app.Snapshot { f.mu.Lock(); defer f.mu.Unlock(); return f.state }
func (f *fakeController) Submit(c app.Command) (app.Job, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commands = append(f.commands, c)
	return app.Job{ID: "job-1", CommandID: c.ID, Status: "queued", DocID: c.DocID}, nil
}
func (f *fakeController) Job(id string) (app.Job, bool) {
	return app.Job{ID: id, Status: "completed", DocID: "doc-1", Revision: 2}, id == "job-1"
}
func (f *fakeController) Profiles() []sceneimport.Profile {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sceneimport.Profile(nil), f.profiles...)
}
func (f *fakeController) Placements([4]float32) []editdoc.Placement {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]editdoc.Placement(nil), f.placements...)
}
func (f *fakeController) ReadTerrain(id string, revision uint64, rect [4]int) (editdoc.TerrainView, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id != f.state.Document.DocID || revision != f.state.Document.Revision {
		return editdoc.TerrainView{}, editdoc.ErrRevisionConflict
	}
	v := editdoc.TerrainView{DocID: id, Revision: revision, Width: 128, Height: 128, Rect: rect, Points: make([][7]byte, (rect[2]-rect[0]+1)*(rect[3]-rect[1]+1))}
	return v, nil
}
func (f *fakeController) ReadPathing(id string, revision uint64, rect [4]int) (editdoc.PathingView, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id != f.state.Document.DocID || revision != f.state.Document.Revision {
		return editdoc.PathingView{}, editdoc.ErrRevisionConflict
	}
	return editdoc.PathingView{DocID: id, Revision: revision, Width: 512, Height: 512, Rect: rect, Cells: make([]byte, (rect[2]-rect[0]+1)*(rect[3]-rect[1]+1))}, nil
}

func (f *fakeController) ReadPlayback(id string, revision, simulation uint64, offset, limit int) (app.PlaybackPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id != f.state.Document.DocID || revision != f.state.Document.Revision || simulation != f.state.Playback.SimulationRevision {
		return app.PlaybackPage{}, editdoc.ErrRevisionConflict
	}
	if offset > len(f.playbackRows) {
		return app.PlaybackPage{}, fmt.Errorf("分页offset越界")
	}
	start := min(offset, len(f.playbackRows))
	end := start + min(limit, len(f.playbackRows)-start)
	return app.PlaybackPage{State: f.state.Playback, Revision: revision, Offset: offset, Total: len(f.playbackRows), Objects: append([]app.PlaybackObject(nil), f.playbackRows[start:end]...)}, nil
}

func (f *fakeController) ReadModelSequences(id string, asset render.AssetKey, source render.LogicalSourceKey, offset, limit int) (app.ModelSequencePage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id != f.state.Document.DocID {
		return app.ModelSequencePage{}, editdoc.ErrRevisionConflict
	}
	if len(f.playbackRows) == 0 || f.playbackRows[0].Asset != asset || f.playbackRows[0].SourceKey != source {
		return app.ModelSequencePage{}, fmt.Errorf("模型源身份不匹配")
	}
	if offset > len(f.sequenceRows) {
		return app.ModelSequencePage{}, fmt.Errorf("分页offset越界")
	}
	start := min(offset, len(f.sequenceRows))
	end := start + min(limit, len(f.sequenceRows)-start)
	return app.ModelSequencePage{DocID: id, Asset: asset, SourceKey: source, DefaultSequence: 0, Offset: offset, Total: len(f.sequenceRows), Sequences: append([]mdx.ClassicSequenceInfo(nil), f.sequenceRows[start:end]...)}, nil
}
func (f *fakeController) SetCamera(camera app.Camera) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	camera.Revision = f.state.Camera.Revision + 1
	f.state.Camera = camera
	return nil
}
func (f *fakeController) RequestCapture(req render.CaptureRequest) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests[req.ID] = req
	f.results[req.ID] = render.CaptureResult{ID: req.ID, State: render.CapturePending}
	return nil
}
func (f *fakeController) CaptureResult(id string) (render.CaptureResult, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	result, ok := f.results[id]
	result.RGBA = bytes.Clone(result.RGBA)
	return result, ok
}
func (f *fakeController) ReleaseCapture(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releases[id]++
	delete(f.results, id)
}

func testProject(t testing.TB) string {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("找不到项目根目录")
		}
		root = parent
	}
	parent := filepath.Join(root, "tmp")
	if err := os.MkdirAll(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	project, err := os.MkdirTemp(parent, "observe-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		rel, err := filepath.Rel(parent, project)
		if err != nil || filepath.Dir(rel) != "." || !strings.HasPrefix(rel, "observe-test-") {
			t.Error("拒绝清理非测试目录")
			return
		}
		if err := os.RemoveAll(project); err != nil {
			t.Error(err)
		}
	})
	return project
}

func testServer(t testing.TB) (*Server, *fakeController) {
	t.Helper()
	fake := newFakeController()
	s, err := Start(fake, Options{ProjectDir: testProject(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error("关闭观察服务失败")
		}
	})
	return s, fake
}

func call(s *Server, method, path string, value any) *httptest.ResponseRecorder {
	var body io.Reader
	if value != nil {
		data, _ := json.Marshal(value)
		body = bytes.NewReader(data)
	}
	r := httptest.NewRequest(method, s.URL()+path, body)
	r.RemoteAddr = "127.0.0.1:12345"
	r.Header.Set("Authorization", "Bearer "+s.token)
	if value != nil {
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	w := httptest.NewRecorder()
	s.serve(w, r)
	return w
}

func completed(request render.CaptureRequest) render.CaptureResult {
	now := time.Now().UTC()
	return render.CaptureResult{ID: request.ID, State: render.CaptureCompleted, Width: 2, Height: 2,
		RGBA:    []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255},
		Receipt: &render.Receipt{Identity: render.FrameIdentity{DocID: request.DocID, Revision: request.Revision, CameraRevision: request.CameraRevision, EnvironmentRevision: request.EnvironmentRevision, SimulationRevision: request.SimulationRevision, SampleSerial: 1, Scene: 1, Token: 2, View: 1, ViewEpoch: 1}, Submission: 3, DeviceEpoch: 1, Width: 2, Height: 2, CompletedUTC: now, PresentedUTC: now}}
}

func acceptCapture(t testing.TB, s *Server, f *fakeController, id string) {
	t.Helper()
	req := render.CaptureRequest{ID: id, DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: 6}
	if w := call(s, "POST", "/v1/captures", req); w.Code != http.StatusAccepted {
		t.Fatalf("接纳截图失败：%d", w.Code)
	}
	f.mu.Lock()
	f.results[id] = completed(req)
	f.mu.Unlock()
}

func TestObserveLoopbackAndSessionIdentity(t *testing.T) {
	var logsMu sync.Mutex
	var logs []string
	fake := newFakeController()
	s, err := Start(fake, Options{ProjectDir: testProject(t), Logf: func(format string, args ...any) {
		logsMu.Lock()
		logs = append(logs, fmt.Sprintf(format, args...))
		logsMu.Unlock()
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	data, err := os.ReadFile(s.ConnectionPath())
	if err != nil {
		t.Fatal(err)
	}
	var file connection
	if err := json.Unmarshal(data, &file); err != nil || file.Token != s.token || file.PID != os.Getpid() || file.ProcessCreatedFileTime == "" || file.ProcessCreatedUTC.IsZero() || file.URL != s.URL() {
		t.Fatal("连接文件缺少真实会话身份")
	}
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}}
	req, _ := http.NewRequest(http.MethodGet, s.URL()+"/v1/version", nil)
	req.Header.Set("Authorization", "Bearer "+file.Token)
	response, err := client.Do(req)
	if err != nil {
		t.Fatal("真实回环请求失败")
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || bytes.Contains(body, []byte(s.token)) {
		t.Fatal("版本接口失败或泄露凭据")
	}
	for _, test := range []struct {
		name   string
		change func(*http.Request)
		status int
	}{
		{"unauthorized", func(r *http.Request) { r.Header.Del("Authorization") }, 401},
		{"host", func(r *http.Request) { r.Host = "localhost:1" }, 403},
		{"remote", func(r *http.Request) { r.RemoteAddr = "192.0.2.1:3" }, 403},
		{"origin", func(r *http.Request) { r.Header.Set("Origin", "null") }, 403},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", s.URL()+"/v1/state", nil)
			r.RemoteAddr = "127.0.0.1:1"
			r.Header.Set("Authorization", "Bearer "+s.token)
			test.change(r)
			w := httptest.NewRecorder()
			s.serve(w, r)
			if w.Code != test.status || bytes.Contains(w.Body.Bytes(), []byte(s.token)) {
				t.Fatal("本地边界未拒绝或泄露凭据")
			}
		})
	}
	fake.mu.Lock()
	fake.state.LastError = s.token
	fake.mu.Unlock()
	if w := call(s, "GET", "/v1/state", nil); w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte(s.token)) {
		t.Fatal("状态未隐藏上游意外凭据")
	}
	logsMu.Lock()
	defer logsMu.Unlock()
	for _, line := range logs {
		if strings.Contains(line, s.token) {
			t.Fatal("日志包含凭据")
		}
	}
}

func TestObserveCommandsPagesAndRequestLimits(t *testing.T) {
	s, f := testServer(t)
	f.mu.Lock()
	for index := 0; index < 300; index++ {
		f.profiles = append(f.profiles, sceneimport.Profile{Name: fmt.Sprint(index), Ready: true})
		f.placements = append(f.placements, editdoc.Placement{Handle: editdoc.Handle{Slot: uint32(index), Generation: 1}})
	}
	f.mu.Unlock()
	w := call(s, "GET", "/v1/profiles?docId=doc-1&offset=250&limit=64", nil)
	var page struct {
		Total   int                   `json:"total"`
		Items   []sceneimport.Profile `json:"items"`
		HasMore bool                  `json:"hasMore"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || w.Code != 200 || page.Total != 300 || len(page.Items) != 50 || page.HasMore {
		t.Fatal("资源分页失败")
	}
	w = call(s, "GET", "/v1/placements?docId=doc-1&revision=2&minX=-1&minY=-1&maxX=1&maxY=1&limit=10", nil)
	if w.Code != 200 {
		t.Fatal("对象分页失败")
	}
	if w := call(s, "GET", "/v1/placements?docId=old&revision=2&minX=0&minY=0&maxX=1&maxY=1", nil); w.Code != 409 {
		t.Fatal("跨图查询未拒绝")
	}
	cmd := app.Command{ID: "cmd-1", DocID: "doc-1", ExpectedRevision: 1, Action: "edit", Edit: editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{0, 0, 0, 0}, DeltaRaw: 512}}}}
	if w := call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
		t.Fatal("合法命令未送共同入口；旧CAS应由A重试规则裁决")
	}
	f.mu.Lock()
	count := len(f.commands)
	f.mu.Unlock()
	if count != 1 {
		t.Fatal("命令没有恰好投递一次")
	}
	cmd.DocID = "old"
	if w := call(s, "POST", "/v1/commands", cmd); w.Code != 409 {
		t.Fatal("跨图命令未拒绝")
	}
	cmd.DocID = "doc-1"
	cmd.Edit.Height[0].Rect = [4]int{0, 0, 4096, 4096}
	if w := call(s, "POST", "/v1/commands", cmd); w.Code != 400 {
		t.Fatal("超大编辑未拒绝")
	}
	if w := call(s, "GET", "/v1/profiles?limit=257", nil); w.Code != 400 {
		t.Fatal("分页预算未拒绝")
	}
	r := httptest.NewRequest("POST", s.URL()+"/v1/commands", strings.NewReader(`{"ID":"`+strings.Repeat("x", limits.RequestBytes)+`"}`))
	r.RemoteAddr = "127.0.0.1:1"
	r.Header.Set("Authorization", "Bearer "+s.token)
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	s.serve(w, r)
	if w.Code != 413 {
		t.Fatalf("超大正文未拒绝：%d", w.Code)
	}
	if w := call(s, "GET", "/v1/jobs/job-1", nil); w.Code != 200 {
		t.Fatal("作业查询失败")
	}
	if w := call(s, "POST", "/v1/camera", app.Camera{Eye: [3]float64{1, 2, 3}, Target: [3]float64{}, FOV: 1, Near: 1, Far: 100}); w.Code != 200 || f.State().Camera.Revision != 4 {
		t.Fatal("相机未走宿主分配版本")
	}
}

func TestObserveCaptureIdentityAndRelease(t *testing.T) {
	s, f := testServer(t)
	acceptCapture(t, s, f, "wrong")
	f.mu.Lock()
	value := f.results["wrong"]
	value.Receipt.Identity.DocID = "old"
	f.results["wrong"] = value
	f.mu.Unlock()
	w := call(s, "GET", "/v1/captures/wrong", nil)
	var result captureResponse
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.State != render.CaptureFailed {
		t.Fatal("错图截图被标成功")
	}
	acceptCapture(t, s, f, "right")
	w = call(s, "GET", "/v1/captures/right", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.State != render.CaptureCompleted || bytes.Contains(w.Body.Bytes(), []byte(`"RGBA"`)) {
		t.Fatal("截图元数据无效或包含像素")
	}
	if w := call(s, "GET", "/v1/captures/right", nil); w.Code != 200 {
		t.Fatal("终态不能重复观察")
	}
	if w := call(s, "DELETE", "/v1/captures/right", nil); w.Code != 204 {
		t.Fatal("截图释放失败")
	}
	f.mu.Lock()
	right, wrong := f.releases["right"], f.releases["wrong"]
	f.mu.Unlock()
	if right != 1 || wrong != 1 || s.pixelBytes != 0 {
		t.Fatal("终态没有恰好释放上游一次")
	}
	if w := call(s, "POST", "/v1/captures", render.CaptureRequest{ID: "right", DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: 6}); w.Code != 409 {
		t.Fatal("截图标识被重复使用")
	}
}

func TestObserveCloseOwnFileAndPendingCaptures(t *testing.T) {
	s, f := testServer(t)
	other, err := Start(f, Options{ProjectDir: s.projectDir})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if s.ConnectionPath() == other.ConnectionPath() {
		t.Fatal("两个观察会话共用连接文件")
	}
	if w := call(s, "POST", "/v1/captures", render.CaptureRequest{ID: "pending", DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: 6}); w.Code != 202 {
		t.Fatal("待完成截图未接纳")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.ConnectionPath()); !os.IsNotExist(err) {
		t.Fatal("自身连接文件未移除")
	}
	if _, err := os.Stat(other.ConnectionPath()); err != nil {
		t.Fatal("误删另一会话文件")
	}
	f.mu.Lock()
	released := f.releases["pending"]
	f.mu.Unlock()
	if released != 1 {
		t.Fatal("关闭没有释放待完成截图")
	}
	replaced, err := Start(f, Options{ProjectDir: s.projectDir})
	if err != nil {
		t.Fatal(err)
	}
	defer replaced.Close()
	if err := os.WriteFile(replaced.ConnectionPath(), []byte("外部替换正文"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := replaced.Close(); err == nil {
		t.Fatal("替换连接文件未被保留并报告")
	}
	data, err := os.ReadFile(replaced.ConnectionPath())
	if err != nil || string(data) != "外部替换正文" {
		t.Fatal("外部替换文件被删除")
	}
}

func TestObserveConcurrencyAndCaptureBudget(t *testing.T) {
	s, f := testServer(t)
	for index := 0; index < limits.ConcurrentRequests; index++ {
		s.requests <- struct{}{}
	}
	if w := call(s, "GET", "/v1/state", nil); w.Code != 429 {
		t.Fatal("并发上限无效")
	}
	for index := 0; index < limits.ConcurrentRequests; index++ {
		<-s.requests
	}
	for index := 0; index < limits.ConcurrentPNG; index++ {
		s.pngSlots <- struct{}{}
	}
	if w := call(s, "GET", "/v1/captures/none/png", nil); w.Code != 429 {
		t.Fatal("PNG并发上限无效")
	}
	for index := 0; index < limits.ConcurrentPNG; index++ {
		<-s.pngSlots
	}
	acceptCapture(t, s, f, "oversized")
	f.mu.Lock()
	value := f.results["oversized"]
	value.Width, value.Height = 1<<31, 1<<31
	value.Receipt.Width, value.Receipt.Height = value.Width, value.Height
	value.RGBA = nil
	f.results["oversized"] = value
	f.mu.Unlock()
	w := call(s, "GET", "/v1/captures/oversized", nil)
	var result captureResponse
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.State != render.CaptureFailed {
		t.Fatal("尺寸乘法溢出未被拒绝")
	}
	acceptCapture(t, s, f, "budget")
	// 只预置账目边界，不为合同分配128MiB像素。
	s.captureMu.Lock()
	s.pixelBytes = limits.CaptureMemory
	s.captureMu.Unlock()
	w = call(s, "GET", "/v1/captures/budget", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.State != render.CaptureFailed {
		t.Fatal("像素总预算未拒绝")
	}
	s.captureMu.Lock()
	s.pixelBytes = 0
	s.captureMu.Unlock()
	for index := 0; index < limits.CaptureRequests-2; index++ {
		if w := call(s, "POST", "/v1/captures", render.CaptureRequest{ID: fmt.Sprintf("pending-%d", index), DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: 6}); w.Code != 202 {
			t.Fatal("预算内待完成截图未接纳")
		}
	}
	if w := call(s, "POST", "/v1/captures", render.CaptureRequest{ID: "overflow", DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: 6}); w.Code != 429 {
		t.Fatal("截图条目上限未拒绝")
	}
}
