package observe

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestTerrainPaletteCommandShape(t *testing.T) {
	s, f := testServer(t)
	good := `{"ID":"tp-1","DocID":"doc-1","ExpectedRevision":2,"Action":"terrain.palette","TerrainPalette":{"Ground":{"Op":"replace","Index":1,"GroundID":[76,100,114,111]}}}`
	cmd, e := decodeRawCommand(json.RawMessage(good))
	if e != nil || cmd.TerrainPalette == nil || cmd.TerrainPalette.Ground == nil || *cmd.TerrainPalette.Ground.Index != 1 || *cmd.TerrainPalette.Ground.GroundID != [4]byte{'L', 'd', 'r', 'o'} {
		t.Fatal(cmd, e)
	}
	for _, ok := range []string{
		`{"ID":"tp-2","DocID":"doc-1","ExpectedRevision":2,"Action":"terrain.palette","TerrainPalette":{"Ground":{"Op":"remove","Index":1,"Replacement":0}}}`,
		`{"ID":"tp-3","DocID":"doc-1","ExpectedRevision":2,"Action":"terrain.palette","TerrainPalette":{"Cliff":{"Op":"add","CliffID":[67,76,103,114]}}}`,
	} {
		if _, e := decodeRawCommand(json.RawMessage(ok)); e != nil {
			t.Fatal(ok, e)
		}
	}
	if w := call(s, "POST", "/v1/commands", json.RawMessage(good)); w.Code != 202 || len(f.commands) != 1 || f.commands[0].Action != "terrain.palette" {
		t.Fatal(w.Code, w.Body)
	}
	bad := []string{
		strings.Replace(good, `[76,100,114,111]`, `[76,100,114]`, 1),
		strings.Replace(good, `[76,100,114,111]`, `[76,100,114,111,1]`, 1),
		strings.Replace(good, `"Index":1,`, `"Index":1,"Replacement":null,`, 1),
		strings.Replace(good, `"GroundID"`, `"CliffID"`, 1),
		strings.Replace(good, `"replace"`, `"swap"`, 1),
		strings.Replace(good, `"Index":1,`, `"Index":1,"Angle":0,`, 1),
		strings.Replace(good, `{"Ground":`, `{"Cliff":null,"Ground":`, 1),
		strings.Replace(good, `"TerrainPalette":{`, `"Edit":{},"TerrainPalette":{`, 1),
		strings.Replace(good, `"Action":"terrain.palette"`, `"Action":"undo"`, 1),
		strings.Replace(good, `"replace"`, `"add"`, 1),
		strings.Replace(good, `"Op":"replace","Index":1,`, `"Op":"remove","Index":1,"Replacement":0,`, 1),
		`{"ID":"tp-x","DocID":"doc-1","ExpectedRevision":2,"Action":"terrain.palette"}`,
	}
	for i, b := range bad {
		if _, e := decodeRawCommand(json.RawMessage(b)); e == nil {
			t.Fatal("严格字段反例被接纳", i, b)
		}
		if w := call(s, "POST", "/v1/commands", json.RawMessage(b)); w.Code == 202 {
			t.Fatal("HTTP接纳反例", i)
		}
	}
	if len(f.commands) != 1 {
		t.Fatal("反例进入队列")
	}
	if _, e := s.callMCPTool("v3_command", json.RawMessage(strings.Replace(good, "tp-1", "tp-mcp", 1))); e != nil || len(f.commands) != 2 || f.commands[1].Action != "terrain.palette" || f.commands[1].TerrainPalette.Ground.Op != "replace" {
		t.Fatal("MCP未进入同一命令队列", e)
	}
	for _, v := range mcpTools() {
		if v.Name != "v3_command" {
			continue
		}
		props := v.InputSchema["properties"].(map[string]any)
		if props["TerrainPalette"] == nil || !slices.Contains(props["Action"].(map[string]any)["enum"].([]string), "terrain.palette") {
			t.Fatal("MCP schema缺terrain.palette")
		}
	}
}
