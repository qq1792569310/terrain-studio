package observe

import (
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/render"
)

// 本主只证HTTP／MCP typed透传；数值接纳、GPU及呈现属于真实owner／renderer。
func TestR67TerrainViewFogTransport(t *testing.T) {
	s, f := testServer(t)
	fog := render.EnvironmentFog{Mode: render.FogExp, Evaluation: render.FogEvaluationTable, Color: [3]float32{1, 0, 0}, Start: 0, End: 1000, Density: 0.012}
	for _, transport := range []string{"http", "mcp"} {
		for _, combined := range []bool{false, true} {
			cmd := app.Command{ID: fmt.Sprintf("fog-%s-%t", transport, combined), DocID: "doc-1", ExpectedRevision: 2, Action: "terrain.view", TerrainView: &app.TerrainViewControl{ExpectedEnvironmentRevision: 5, Fog: &fog}}
			if combined {
				show := false
				cmd.TerrainView.ShowBlight = &show
			}
			f.mu.Lock()
			before := len(f.commands)
			f.mu.Unlock()
			if transport == "http" {
				if w := call(s, "POST", "/v1/commands", cmd); w.Code != 202 {
					t.Fatal("Fog显示输入未进原HTTP队列", w.Code, w.Body.String())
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
			if after != before+1 || got.TerrainView == nil || got.TerrainView.Fog == nil || *got.TerrainView.Fog != fog || got.TerrainView.ExpectedEnvironmentRevision != 5 || got.DocID != "doc-1" || got.ExpectedRevision != 2 {
				t.Fatal("Fog／CAS未保持typed透传", transport, got, after-before)
			}
			if combined && (got.TerrainView.ShowBlight == nil || *got.TerrainView.ShowBlight) || !combined && got.TerrainView.ShowBlight != nil {
				t.Fatal("Fog-only或组合显示的未提供字段被改写", transport, got.TerrainView)
			}
		}
	}
	zero := map[string]any{"ID": "fog-zero", "DocID": "doc-1", "ExpectedRevision": 2, "Action": "terrain.view", "TerrainView": map[string]any{"ExpectedEnvironmentRevision": 5, "Fog": map[string]any{}}}
	if w := call(s, "POST", "/v1/commands", zero); w.Code != 202 {
		t.Fatal("Fog子字段缺失未按Go零值接纳", w.Code, w.Body.String())
	}
	f.mu.Lock()
	gotZero := f.commands[len(f.commands)-1]
	f.mu.Unlock()
	if gotZero.TerrainView == nil || gotZero.TerrainView.Fog == nil || *gotZero.TerrainView.Fog != (render.EnvironmentFog{}) || gotZero.TerrainView.ShowBlight != nil {
		t.Fatal("空Fog对象丢失或被当成未提供", gotZero)
	}
	f.mu.Lock()
	before := len(f.commands)
	f.mu.Unlock()
	if w := call(s, "POST", "/v1/commands", app.Command{ID: "fog-empty", DocID: "doc-1", ExpectedRevision: 2, Action: "terrain.view", TerrainView: &app.TerrainViewControl{ExpectedEnvironmentRevision: 5}}); w.Code != 400 {
		t.Fatal("空显示正文未由原typed门拒绝", w.Code)
	}
	unknown := map[string]any{"ID": "fog-unknown", "DocID": "doc-1", "ExpectedRevision": 2, "Action": "terrain.view", "TerrainView": map[string]any{"ExpectedEnvironmentRevision": 5, "Fog": map[string]any{"Mode": 2, "Evaluation": 1, "Color": [3]float32{1, 0, 0}, "Start": 0, "End": 1000, "Density": 0.012, "Unknown": true}}}
	if w := call(s, "POST", "/v1/commands", unknown); w.Code != 400 {
		t.Fatal("Fog未知字段绕过strict JSON", w.Code)
	}
	f.mu.Lock()
	after := len(f.commands)
	f.mu.Unlock()
	if after != before {
		t.Fatal("坏显示正文仍被Submit", after-before)
	}
}
