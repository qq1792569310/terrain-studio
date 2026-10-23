package observe

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func r7ViewCommand(show bool) app.Command {
	return app.Command{ID: "view-1", DocID: "doc-1", ExpectedRevision: 2, Action: "terrain.view", TerrainView: &app.TerrainViewControl{ExpectedEnvironmentRevision: 5, ShowBlight: &show}}
}

// 此stub只检HTTP传输；真实env执行/Noop/呈现属于C/B合同。
type r7ViewObservation struct {
	app.Observation
	job   app.Job
	err   error
	calls int
}

func (o *r7ViewObservation) Submit(app.Command) (app.Job, error) { o.calls++; return o.job, o.err }

func TestR7TerrainViewCommandValidation(t *testing.T) {
	s, f := testServer(t)
	t.Run("命令能力发现", func(t *testing.T) {
		w := call(s, "GET", "/v1/version", nil)
		var version versionResponse
		if e := json.Unmarshal(w.Body.Bytes(), &version); e != nil || w.Code != 200 || version.Version != app.Version {
			t.Fatal("版本能力响应无效", w.Code, e)
		}
		found := 0
		for _, capability := range version.Capabilities {
			if capability == "terrain.view" {
				found++
			}
		}
		f.mu.Lock()
		submitted := len(f.commands)
		f.mu.Unlock()
		if found != 1 || submitted != 0 {
			t.Fatal("已支持terrain.view未唯一公布或发现请求被提交为命令", found, submitted)
		}
	})
	for _, show := range []bool{false, true} {
		cmd := r7ViewCommand(show)
		if w := call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
			t.Fatal("明确false/true未接纳", w.Code, w.Body.String())
		}
		f.mu.Lock()
		got := f.commands[len(f.commands)-1]
		f.mu.Unlock()
		if got.TerrainView == nil || got.TerrainView.ShowBlight == nil || *got.TerrainView.ShowBlight != show || got.TerrainView.ExpectedEnvironmentRevision != 5 || got.DocID != "doc-1" || got.ExpectedRevision != 2 {
			t.Fatal("typed bool/CAS正文未透传", got)
		}
	}
	for _, tc := range []struct {
		name   string
		mutate func(*app.Command)
		status int
	}{
		{"缺正文", func(c *app.Command) { c.TerrainView = nil }, 400},
		{"缺bool", func(c *app.Command) { c.TerrainView.ShowBlight = nil }, 400},
		{"零环境代", func(c *app.Command) { c.TerrainView.ExpectedEnvironmentRevision = 0 }, 400},
		{"错action", func(c *app.Command) { c.Action = "undo" }, 400},
		{"混作者", func(c *app.Command) { c.Edit.Remove = []editdoc.Handle{{Slot: 1, Generation: 1}} }, 400},
		{"混笔刷开始", func(c *app.Command) { c.BrushBegin = &editdoc.BrushBegin{} }, 400},
		{"混笔刷盖章", func(c *app.Command) { c.BrushStamp = &editdoc.BrushStamp{} }, 400},
		{"混笔刷结束", func(c *app.Command) { c.BrushEnd = &editdoc.BrushEnd{} }, 400},
		{"混播放", func(c *app.Command) { c.Playback = &app.PlaybackControl{} }, 400},
		{"混路径", func(c *app.Command) { c.Path = "x" }, 400},
		{"混游戏目录", func(c *app.Command) { c.GameDir = "x" }, 400},
		{"缺作者代", func(c *app.Command) { c.ExpectedRevision = 0 }, 400},
		{"错Doc", func(c *app.Command) { c.DocID = "old-doc" }, 409},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := r7ViewCommand(false)
			tc.mutate(&cmd)
			f.mu.Lock()
			before := len(f.commands)
			f.mu.Unlock()
			w := call(s, "POST", "/v1/commands", cmd)
			f.mu.Lock()
			after := len(f.commands)
			f.mu.Unlock()
			if w.Code != tc.status || after != before {
				t.Fatal("坏view命令被Submit", w.Code, w.Body.String(), after-before)
			}
		})
	}
	for _, body := range []string{
		`{"ID":"v","Action":"terrain.view","DocID":"doc-1","ExpectedRevision":2,"TerrainView":{"ExpectedEnvironmentRevision":5,"ShowBlight":false,"AutoAuthorize":true}}`,
		`{"ID":"v","Action":"terrain.view","DocID":"doc-1","ExpectedRevision":2,"TerrainView":{"ExpectedEnvironmentRevision":5,"ShowBlight":null}}`,
		`{"ID":"v","Action":"terrain.view","DocID":"doc-1","ExpectedRevision":2,"TerrainView":{"ExpectedEnvironmentRevision":5,"ShowBlight":"false"}}`,
		`{"ID":"v","Action":"terrain.view","DocID":"doc-1","ExpectedRevision":2,"TerrainView":{"ExpectedEnvironmentRevision":5,"ShowBlight":0}}`,
		`{"ID":"v","Action":"terrain.view","DocID":"doc-1","ExpectedRevision":2,"TerrainView":{"ExpectedEnvironmentRevision":5,"ShowBlight":false},"gui":true}`,
	} {
		f.mu.Lock()
		before := len(f.commands)
		f.mu.Unlock()
		r := httptest.NewRequest("POST", s.URL()+"/v1/commands", bytes.NewBufferString(body))
		r.RemoteAddr = "127.0.0.1:1"
		r.Header.Set("Authorization", "Bearer "+s.token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.serve(w, r)
		f.mu.Lock()
		after := len(f.commands)
		f.mu.Unlock()
		if w.Code != 400 || after != before {
			t.Fatal("strict typed JSON失败仍Submit", w.Code, w.Body.String())
		}
	}
	// 观察层不读latest猜环境CAS，也不为同值请求自造新env或sample。
	stale := r7ViewCommand(false)
	stale.TerrainView.ExpectedEnvironmentRevision = 4
	if w := call(s, "POST", "/v1/commands", stale); w.Code != 202 {
		t.Fatal("观察层代替worker猜当前env", w.Code)
	}
	transport := &r7ViewObservation{Observation: f, job: app.Job{ID: "same-job", CommandID: "view-1", Action: "terrain.view", DocID: "doc-1", Revision: 2, Status: "completed", Noop: true, Receipt: &render.Receipt{Identity: render.FrameIdentity{DocID: "doc-1", Revision: 2, EnvironmentRevision: 5, SampleSerial: 7}, BlightSampleHash: render.AssetKey{0x71}}}}
	other, e := Start(transport, Options{ProjectDir: testProject(t)})
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	w := call(other, "POST", "/v1/commands", r7ViewCommand(false))
	var job app.Job
	if e = json.Unmarshal(w.Body.Bytes(), &job); e != nil || w.Code != 202 || job.ID != "same-job" || !job.Noop || job.Revision != 2 || job.Receipt == nil || job.Receipt.Identity.EnvironmentRevision != 5 || job.Receipt.Identity.SampleSerial != 7 || job.Receipt.BlightSampleHash != (render.AssetKey{0x71}) {
		t.Fatal("Noop原回执被观察层重写", e, job)
	}
	transport.err = editdoc.ErrRevisionConflict
	before := transport.calls
	w = call(other, "POST", "/v1/commands", r7ViewCommand(true))
	if w.Code != 409 || transport.calls != before+1 {
		t.Fatal("worker实际CAS失败未保留", w.Code, w.Body.String())
	}
}
