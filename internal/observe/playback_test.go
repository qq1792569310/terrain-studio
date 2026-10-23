package observe

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r3PlaybackCommand() app.Command {
	paused, speed, global, sequence, frame := true, .5, uint32(700), int32(1), int32(-20)
	return app.Command{ID: "play-1", Action: "playback", DocID: "doc-1", ExpectedRevision: 2, Playback: &app.PlaybackControl{ExpectedSimulationRevision: 6, Paused: &paused, Speed: &speed, GlobalElapsedMS: &global, Objects: []app.ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: 9, Generation: 2}, Asset: render.AssetKey{1}, Sequence: &sequence, FrameMS: &frame}}}}
}

func TestR3ObservePlaybackTypedPatchAndBounds(t *testing.T) {
	s, f := testServer(t)
	command := r3PlaybackCommand()
	w := call(s, "POST", "/v1/commands", command)
	if w.Code != http.StatusAccepted {
		t.Fatal(w.Code, w.Body.String())
	}
	f.mu.Lock()
	got := f.commands[0]
	f.mu.Unlock()
	if got.Action != "playback" || got.DocID != "doc-1" || got.ExpectedRevision != 2 || got.Playback == nil || *got.Playback.Objects[0].FrameMS != -20 || *got.Playback.GlobalElapsedMS != 700 || *got.Playback.Speed != .5 {
		t.Fatal("丢失typed输入或混同local/global", got)
	}
	for _, tc := range []struct {
		name   string
		change func(*app.Command)
	}{
		{"missing", func(c *app.Command) { c.Playback = nil }},
		{"zero-simulation", func(c *app.Command) { c.Playback.ExpectedSimulationRevision = 0 }},
		{"wrong-action", func(c *app.Command) { c.Action = "undo" }},
		{"mixed-edit", func(c *app.Command) { c.Edit.Remove = []editdoc.Handle{{Slot: 1, Generation: 1}} }},
		{"mixed-brush", func(c *app.Command) { c.BrushEnd = &editdoc.BrushEnd{StrokeID: "stroke"} }},
		{"duplicate", func(c *app.Command) { c.Playback.Objects = append(c.Playback.Objects, c.Playback.Objects[0]) }},
		{"empty-generation", func(c *app.Command) { c.Playback.Objects[0].Handle.Generation = 0 }},
		{"empty-asset", func(c *app.Command) { c.Playback.Objects[0].Asset = render.AssetKey{} }},
		{"negative-sequence", func(c *app.Command) { v := int32(-2); c.Playback.Objects[0].Sequence = &v }},
		{"zero-speed", func(c *app.Command) { v := float64(0); c.Playback.Speed = &v }},
		{"over-speed", func(c *app.Command) { v := float64(8.01); c.Playback.Speed = &v }},
		{"over-objects", func(c *app.Command) { c.Playback.Objects = make([]app.ObjectPlaybackControl, 257) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := r3PlaybackCommand()
			tc.change(&c)
			if w := call(s, "POST", "/v1/commands", c); w.Code != 400 {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	for _, value := range []float64{math.NaN(), math.Inf(1)} {
		c := r3PlaybackCommand()
		c.Playback.Speed = &value
		if validatePlaybackCommand(c) == nil {
			t.Fatal("接受非有限速度")
		}
	}
	// JSON未知字段在同一个有界decoder拒绝，不能被兼容入口绕过。
	r := httptest.NewRequest("POST", s.URL()+"/v1/commands", bytes.NewBufferString(`{"ID":"bad","Action":"playback","DocID":"doc-1","ExpectedRevision":2,"Playback":{"ExpectedSimulationRevision":6,"AutoAuthorize":true}}`))
	r.RemoteAddr = "127.0.0.1:1"
	r.Header.Set("Authorization", "Bearer "+s.token)
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	s.serve(w, r)
	if w.Code != 400 {
		t.Fatal("接受未知播放字段", w.Code)
	}
	// 空patch/缺少局部seek都由worker作语义判定；观察层不暗造时间或序列。
	empty := r3PlaybackCommand()
	empty.Playback = &app.PlaybackControl{ExpectedSimulationRevision: 6}
	if w := call(s, "POST", "/v1/commands", empty); w.Code != 202 {
		t.Fatal(w.Code)
	}
	receipt := &app.PlaybackReceipt{SimulationRevision: 7}
	job := boundedJob(app.Job{Playback: receipt})
	receipt.SimulationRevision = 99
	if job.Playback.SimulationRevision != 7 {
		t.Fatal("job公开指针借上游可写正文")
	}
}

type r3BadPlaybackPages struct {
	app.Observation
	playback app.PlaybackPage
	sequence app.ModelSequencePage
}

func (p *r3BadPlaybackPages) ReadPlayback(string, uint64, uint64, int, int) (app.PlaybackPage, error) {
	return p.playback, nil
}
func (p *r3BadPlaybackPages) ReadModelSequences(string, render.AssetKey, render.LogicalSourceKey, int, int) (app.ModelSequencePage, error) {
	return p.sequence, nil
}

func TestR3ObservePlaybackAndSequencePages(t *testing.T) {
	s, f := testServer(t)
	asset, source := render.AssetKey{1}, render.LogicalSourceKey{2}
	f.mu.Lock()
	for i := 0; i < 140; i++ {
		f.playbackRows = append(f.playbackRows, app.PlaybackObject{Handle: editdoc.Handle{Slot: uint32(i), Generation: 1}, Asset: asset, SourceKey: source, Sequence: 1, FrameMS: 200})
		f.sequenceRows = append(f.sequenceRows, mdx.ClassicSequenceInfo{Index: uint32(i), Name: "Stand", Compiled: true})
	}
	f.mu.Unlock()
	playURL := "/v1/playback?docId=doc-1&revision=2&simulationRevision=6"
	w := call(s, "GET", playURL, nil)
	var page app.PlaybackPage
	if e := json.Unmarshal(w.Body.Bytes(), &page); e != nil || w.Code != 200 || len(page.Objects) != 128 || page.Total != 140 || page.State.SimulationRevision != 6 {
		t.Fatal(w.Code, e, page)
	}
	w = call(s, "GET", playURL+"&offset=128&limit=12", nil)
	if e := json.Unmarshal(w.Body.Bytes(), &page); e != nil || w.Code != 200 || len(page.Objects) != 12 || page.Offset != 128 {
		t.Fatal(w.Code, e, page)
	}
	sequenceURL := "/v1/model-sequences?docId=doc-1&asset=" + hex.EncodeToString(asset[:]) + "&source=" + hex.EncodeToString(source[:])
	w = call(s, "GET", sequenceURL+"&offset=128&limit=12", nil)
	var sequences app.ModelSequencePage
	if e := json.Unmarshal(w.Body.Bytes(), &sequences); e != nil || w.Code != 200 || len(sequences.Sequences) != 12 || sequences.SourceKey != source || sequences.Total != 140 {
		t.Fatal(w.Code, e, sequences)
	}
	for _, path := range []string{playURL + "&limit=129", playURL + "&offset=-1", playURL + "&offset=0&offset=0", playURL + "&unknown=1", "/v1/playback?docId=doc-1&revision=2&simulationRevision=0", sequenceURL + "&limit=129", "/v1/model-sequences?docId=doc-1&asset=00&source=00"} {
		if w := call(s, "GET", path, nil); w.Code != 400 {
			t.Fatal(path, w.Code)
		}
	}
	if w := call(s, "GET", "/v1/playback?docId=doc-1&revision=2&simulationRevision=5", nil); w.Code != 409 {
		t.Fatal("旧运行控制代未拒绝", w.Code)
	}
	if w := call(s, "GET", playURL+"&offset=140", nil); w.Code != 200 {
		t.Fatal("尾部空页应可有界返回", w.Code)
	}
	bad := &r3BadPlaybackPages{Observation: f, playback: app.PlaybackPage{State: app.PlaybackSnapshot{DocID: "doc-1", SimulationRevision: 6}, Revision: 2, Total: 1, Objects: make([]app.PlaybackObject, 2)}, sequence: app.ModelSequencePage{DocID: "doc-1", Asset: asset, SourceKey: source, Total: 1, Sequences: make([]mdx.ClassicSequenceInfo, 2)}}
	other, e := Start(bad, Options{ProjectDir: testProject(t)})
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	if w := call(other, "GET", playURL, nil); w.Code != 409 {
		t.Fatal("播放页总数小于正文未拒绝", w.Code)
	}
	if w := call(other, "GET", sequenceURL, nil); w.Code != 409 {
		t.Fatal("序列页总数小于正文未拒绝", w.Code)
	}
}

func TestR3ObserveCaptureSimulationAndFreshSample(t *testing.T) {
	for _, tc := range []struct {
		name               string
		simulation, serial uint64
		want               render.CaptureState
	}{
		{"old-simulation", 5, 11, render.CaptureFailed},
		{"old-sample", 6, 9, render.CaptureFailed},
		{"same-attempt", 6, 10, render.CaptureFailed},
		{"fresh", 6, 11, render.CaptureCompleted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := testServer(t)
			f.mu.Lock()
			f.state.Playback.LastSampleSerial = 10
			f.state.Render.ReadySampleSerial = 9
			f.mu.Unlock()
			req := render.CaptureRequest{ID: "bound", DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: 6}
			if w := call(s, "POST", "/v1/captures", req); w.Code != 202 {
				t.Fatal(w.Code)
			}
			result := completed(req)
			result.Receipt.Identity.SimulationRevision = tc.simulation
			result.Receipt.Identity.SampleSerial = tc.serial
			f.mu.Lock()
			f.results[req.ID] = result
			f.state.Playback.SimulationRevision = 7
			f.state.Playback.LastSampleSerial = 50
			f.mu.Unlock()
			w := call(s, "GET", "/v1/captures/bound", nil)
			var body captureResponse
			if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil || w.Code != 200 || body.State != tc.want {
				t.Fatal(e, w.Code, body)
			}
			if tc.want == render.CaptureCompleted {
				if body.Receipt.Identity.SampleSerial != 11 || body.Receipt.Identity.SimulationRevision != 6 {
					t.Fatal("已绑定结果被当前时钟重标", body)
				}
				png := call(s, "GET", "/v1/captures/bound/png", nil)
				if png.Code != 200 || png.Header().Get("X-V3-Simulation-Revision") != "6" || png.Header().Get("X-V3-Sample-Serial") != "11" {
					t.Fatal(png.Code, png.Header())
				}
				w = call(s, "GET", "/v1/captures/bound", nil)
				if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil || body.PNG == nil || body.PNG.SimulationRevision != 6 || body.PNG.SampleSerial != 11 {
					t.Fatal(e, body)
				}
			}
			f.mu.Lock()
			released := f.releases[req.ID]
			f.mu.Unlock()
			if released != 1 {
				t.Fatal("终态未准确释放上游像素", released)
			}
		})
	}
	s, _ := testServer(t)
	for _, simulation := range []uint64{0, 5} {
		req := render.CaptureRequest{ID: "bad", DocID: "doc-1", Revision: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: simulation}
		want := 400
		if simulation != 0 {
			want = 409
		}
		if w := call(s, "POST", "/v1/captures", req); w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
