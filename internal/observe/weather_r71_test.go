package observe

import (
	"encoding/json"
	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"testing"
)

func TestR71ObserveWeatherCommand(t *testing.T) {
	t.Run("typed_weather_clone_and_same_queue", func(t *testing.T) {
		s, f := testServer(t)
		step := float32(0)
		cmd := app.Command{ID: "weather-zero", DocID: "doc-1", ExpectedRevision: 2, Action: "weather", Weather: &app.WeatherControl{ExpectedSimulationRevision: 6, Host: &app.WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0, 1}, EmissionQuality: 1, Step: &step}}}
		if w := call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
			t.Fatal(w.Code, w.Body.String())
		}
		var job app.Job
		raw := r10Tool(t, s, "v3_command", cmd)
		if err := json.Unmarshal(raw, &job); err != nil {
			t.Fatal(err)
		}
		f.mu.Lock()
		commands := append([]app.Command(nil), f.commands...)
		f.mu.Unlock()
		if len(commands) != 2 {
			t.Fatal("HTTP/MCP未共用Submit")
		}
		for _, c := range commands {
			if c.Weather == nil || c.Weather.Host.Step == nil || *c.Weather.Host.Step != 0 || c.Weather.Host.UseOwnerStep || len(c.Weather.Host.PresentedGridIDs) != 2 || c.Weather.ExpectedSimulationRevision != 6 {
				t.Fatal("typed原0步／资格丢失")
			}
		}
		*cmd.Weather.Host.Step = 99
		cmd.Weather.Host.PresentedGridIDs[0] = 99
		for _, c := range commands {
			if *c.Weather.Host.Step != 0 || c.Weather.Host.PresentedGridIDs[0] != 0 {
				t.Fatal("解码正文借调用方可写值")
			}
		}
		nilStep := `{"ID":"weather-nil","Action":"weather","DocID":"doc-1","ExpectedRevision":2,"Weather":{"ExpectedSimulationRevision":6,"Host":{"ManagerGate":false,"PresentedGridIDs":[],"EmissionQuality":1,"UseOwnerStep":false,"Step":null}}}`
		decoded, err := decodeRawCommand(json.RawMessage(nilStep))
		if err != nil || decoded.Weather.Host.Step != nil {
			t.Fatal("nil与0未分开", err)
		}
		for _, body := range []string{
			`{"ExpectedSimulationRevision":6,"Add":{"RectNative":[1,2,3,4,5],"EffectID":"RA71","NewEmitterSeeds":[0]}}`,
			`{"ExpectedSimulationRevision":6,"Add":{"RectNative":[1,2,3,null],"EffectID":"RA71","NewEmitterSeeds":[0]}}`,
			`{"ExpectedSimulationRevision":6,"Add":{"RectNative":[1,2,3,4],"EffectID":"RA71","NewEmitterSeeds":[null]}}`,
			`{"ExpectedSimulationRevision":6,"Enable":{"Handle":1,"Enabled":null}}`,
		} {
			_, err := decodeRawCommand(json.RawMessage(`{"ID":"bad","Action":"weather","Weather":` + body + `}`))
			if err == nil {
				t.Fatal("坏typed形状未拒绝", body)
			}
		}
		receipt := &app.WeatherReceipt{DocID: "doc-1", Diagnostics: []string{"native"}}
		bounded := boundedJob(app.Job{Weather: receipt})
		receipt.Diagnostics[0] = "mutated"
		receipt.DocID = "changed"
		if bounded.Weather.DocID != "doc-1" || bounded.Weather.Diagnostics[0] != "native" {
			t.Fatal("回执泄漏可写正文")
		}
	})
	t.Run("doc_simulation_cas_and_frame_identity", func(t *testing.T) {
		s, f := testServer(t)
		cmd := app.Command{ID: "weather-native", DocID: "doc-1", ExpectedRevision: 2, Action: "weather", Weather: &app.WeatherControl{ExpectedSimulationRevision: 5, Remove: &app.WeatherRemove{Handle: 1}}}
		// 观察层不拿latest拒旧simulation；同队列owner才是实际CAS裁定者。
		if w := call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
			t.Fatal("观察层猜Simulation", w.Code, w.Body.String())
		}
		cmd.DocID = "old-doc"
		if w := call(s, "POST", "/v1/commands", cmd); w.Code != 409 {
			t.Fatal("旧Doc未拒绝", w.Code)
		}
		cmd.DocID = "doc-1"
		cmd.Weather.ExpectedSimulationRevision = 0
		if w := call(s, "POST", "/v1/commands", cmd); w.Code != 400 {
			t.Fatal("零Simulation形状未拒绝", w.Code)
		}
		cmd.Weather.ExpectedSimulationRevision = 6
		for _, change := range []func(*app.Command){func(c *app.Command) { c.Weather.Host = &app.WeatherHostControl{} }, func(c *app.Command) { c.Action = "undo" }, func(c *app.Command) { c.Edit.Remove = []editdoc.Handle{{Slot: 1, Generation: 1}} }} {
			c := cmd
			w := *cmd.Weather
			c.Weather = &w
			change(&c)
			if response := call(s, "POST", "/v1/commands", c); response.Code != 400 {
				t.Fatal("混合正文被接纳", response.Code)
			}
		}
		transport := &r7ViewObservation{Observation: f, job: app.Job{ID: "native-job", CommandID: cmd.ID, DocID: "doc-1", Status: "completed", Weather: &app.WeatherReceipt{DocID: "doc-1", SimulationRevision: 7, SampleSerial: 12, InputOrder: 19}, Receipt: &render.Receipt{Identity: render.FrameIdentity{DocID: "doc-1", Revision: 2, SimulationRevision: 7, SampleSerial: 12}}}}
		other, err := Start(transport, Options{ProjectDir: testProject(t)})
		if err != nil {
			t.Fatal(err)
		}
		defer other.Close()
		response := call(other, "POST", "/v1/commands", cmd)
		var job app.Job
		if err = json.Unmarshal(response.Body.Bytes(), &job); err != nil || response.Code != 202 || job.Weather == nil || job.Weather.InputOrder != 19 || job.Weather.SampleSerial != 12 || job.Receipt.Identity.SampleSerial != 12 {
			t.Fatal("真实消费者帧身份被改写", err, job)
		}
		transport.err = editdoc.ErrRevisionConflict
		if response = call(other, "POST", "/v1/commands", cmd); response.Code != 409 {
			t.Fatal("owner CAS错误未透传", response.Code)
		}
	})
}
