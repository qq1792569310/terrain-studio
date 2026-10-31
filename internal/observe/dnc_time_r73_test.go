package observe

import (
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/render"
)

// 仅核两传输同typed正文；日时数值接纳和事务原子性归真实owner。
func TestR73DNCTimeTransport(t *testing.T) {
	s, f := testServer(t)
	for _, transport := range []string{"http", "mcp"} {
		for _, combined := range []bool{false, true} {
			hour := float32(0)
			cmd := app.Command{ID: fmt.Sprintf("dnc-%s-%t", transport, combined), DocID: "doc-1", ExpectedRevision: 2, Action: "terrain.view", TerrainView: &app.TerrainViewControl{ExpectedEnvironmentRevision: 5, TimeOfDayHours: &hour}}
			if combined {
				show := false
				cmd.TerrainView.ShowBlight = &show
				cmd.TerrainView.Fog = &render.EnvironmentFog{Mode: render.FogNone}
			}
			f.mu.Lock()
			before := len(f.commands)
			f.mu.Unlock()
			if transport == "http" {
				if w := call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
					t.Fatal("hour-only/组合未入HTTP", w.Code, w.Body.String())
				}
			} else {
				r10Tool(t, s, "v3_command", cmd)
			}
			f.mu.Lock()
			after := len(f.commands)
			var got app.Command
			if after == before+1 {
				got = f.commands[after-1]
			}
			f.mu.Unlock()
			if after != before+1 || got.TerrainView == nil || got.TerrainView.TimeOfDayHours == nil || *got.TerrainView.TimeOfDayHours != 0 || got.TerrainView.ExpectedEnvironmentRevision != 5 || got.DocID != "doc-1" || got.ExpectedRevision != 2 {
				t.Fatal("typed零小时／CAS未保留", transport, got, after-before)
			}
			if combined && (got.TerrainView.ShowBlight == nil || *got.TerrainView.ShowBlight || got.TerrainView.Fog == nil) || !combined && (got.TerrainView.ShowBlight != nil || got.TerrainView.Fog != nil) {
				t.Fatal("日时与Fog/Blight未保原子正文", got.TerrainView)
			}
		}
	}
	for _, body := range []map[string]any{
		{}, {"TimeOfDayHours": nil}, {"TimeOfDayHours": "0"}, {"TimeOfDayHours": false}, {"TimeOfDayHours": 0, "RawLight": true},
	} {
		body["ExpectedEnvironmentRevision"] = 5
		cmd := map[string]any{"ID": "dnc-bad", "DocID": "doc-1", "ExpectedRevision": 2, "Action": "terrain.view", "TerrainView": body}
		f.mu.Lock()
		before := len(f.commands)
		f.mu.Unlock()
		w := call(s, "POST", "/v1/commands", cmd)
		f.mu.Lock()
		after := len(f.commands)
		f.mu.Unlock()
		if w.Code != 400 || after != before {
			t.Fatal("坏typed/空日时正文仍Submit", body, w.Code, w.Body.String(), after-before)
		}
	}
}
