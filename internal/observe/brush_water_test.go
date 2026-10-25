package observe

import (
	"encoding/json"
	"strings"
	"terrainstudiokaijuv3/internal/editdoc"
	"testing"
)

func TestR14ObserveWaterStrictRESTAndMCP(t *testing.T) {
	base := `{"ID":"water","DocID":"doc","ExpectedRevision":1,"Action":"brush.begin","BrushBegin":{"StrokeID":"s","Tool":"shallow","Size":2,"Shape":"square","RulesID":"r","Water":{"CliffID":[67,76,100,105]}}}`
	for _, tool := range []string{"shallow", "deep"} {
		cmd, e := decodeRawCommand(json.RawMessage(strings.Replace(base, "shallow", tool, 1)))
		if e != nil || validateBrushCommand(cmd) != nil || cmd.BrushBegin.Water == nil || cmd.BrushBegin.Water.CliffID != ([4]byte{'C', 'L', 'd', 'i'}) {
			t.Fatal("合法深浅水未入共同严格入口", e)
		}
	}
	bad := []string{strings.Replace(base, `[67,76,100,105]`, `[67,76,100,105,1]`, 1), strings.Replace(base, `[67,76,100,105]`, `[67,76,100]`, 1), strings.Replace(base, `[67,76,100,105]`, `[67,null,100,105]`, 1), strings.Replace(base, `"Water":{"CliffID":[67,76,100,105]}`, `"Water":null`, 1), strings.Replace(base, `"CliffID":[67,76,100,105]`, `"CliffID":[67,76,100,105],"WaterID":"LSha"`, 1), strings.Replace(base, `"Tool":"shallow"`, `"Tool":"raise"`, 1), strings.Replace(base, `"Water":`, `"Cliff":null,"Water":`, 1), strings.Replace(base, `"Water":`, `"CliffPrefix":{},"Water":`, 1)}
	for _, raw := range bad {
		cmd, e := decodeRawCommand(json.RawMessage(raw))
		if e == nil && validateBrushCommand(cmd) == nil {
			t.Fatal("非法water参数被接纳", raw)
		}
	}
	data, e := json.Marshal(mcpTools())
	if e != nil || !strings.Contains(string(data), `"deep"`) || !strings.Contains(string(data), `"shallow"`) || !strings.Contains(string(data), `"Water"`) {
		t.Fatal("MCP未发现完整深浅水正文", e)
	}
	_ = editdoc.BrushDeep
}
