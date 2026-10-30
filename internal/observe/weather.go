package observe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"terrainstudiokaijuv3/internal/app"
)

// 这里只核typed形状；种子／新建资源对应及运行CAS由同一个app消费者决定。
func validateWeatherCommand(cmd app.Command) error {
	if cmd.Action != "weather" {
		if cmd.Weather != nil {
			return fmt.Errorf("只有weather接受天气正文")
		}
		return nil
	}
	w := cmd.Weather
	if w == nil || w.ExpectedSimulationRevision == 0 {
		return fmt.Errorf("天气需要正文及非零ExpectedSimulationRevision")
	}
	n := 0
	if w.Add != nil {
		n++
	}
	if w.Enable != nil {
		n++
	}
	if w.Remove != nil {
		n++
	}
	if w.Host != nil {
		n++
	}
	if n != 1 {
		return fmt.Errorf("天气Add／Enable／Remove／Host须恰选一个")
	}
	if cmd.Path != "" || cmd.GameDir != "" || cmd.Special != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Height)+len(cmd.Edit.Update) != 0 {
		return fmt.Errorf("天气不接受其它作者、播放、笔刷或路径正文")
	}
	if w.Add != nil {
		if len(w.Add.EffectID) != 4 {
			return fmt.Errorf("天气EffectID需要四原字节")
		}
		for _, v := range w.Add.RectNative {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return fmt.Errorf("天气矩形不是有限数")
			}
		}
		if w.Add.RectNative[0] > w.Add.RectNative[2] || w.Add.RectNative[1] > w.Add.RectNative[3] {
			return fmt.Errorf("天气原四槽矩形倒置")
		}
	}
	if w.Host != nil {
		h := w.Host
		if h.UseOwnerStep && h.Step != nil {
			return fmt.Errorf("UseOwnerStep与显式Step互斥")
		}
		if h.EmissionQuality < 0 || math.IsNaN(float64(h.EmissionQuality)) || math.IsInf(float64(h.EmissionQuality), 0) || h.Step != nil && (math.IsNaN(float64(*h.Step)) || math.IsInf(float64(*h.Step), 0)) {
			return fmt.Errorf("天气宿主质量／秒差不是合法有限数")
		}
	}
	return nil
}

func decodeWeatherShape(raw json.RawMessage, w *app.WeatherControl) error {
	if w == nil {
		return fmt.Errorf("weather需要显式Weather对象")
	}
	var outer map[string]json.RawMessage
	if err := json.Unmarshal(raw, &outer); err != nil {
		return err
	}
	present := func(v json.RawMessage) bool { return len(v) != 0 && !bytes.Equal(bytes.TrimSpace(v), []byte("null")) }
	required := func(object map[string]json.RawMessage, names ...string) error {
		for _, name := range names {
			if !present(specialFind(object, name)) {
				return fmt.Errorf("天气字段%s必须显式非null", name)
			}
		}
		return nil
	}
	if err := required(outer, "ExpectedSimulationRevision"); err != nil {
		return err
	}
	for name, fields := range map[string][]string{"Initial": {"EmptyPoolSeed", "TextureRelativeQuality"}, "Add": {"RectNative", "EffectID", "NewEmitterSeeds"}, "Enable": {"Handle", "Enabled"}, "Remove": {"Handle"}, "Host": {"ManagerGate", "PresentedGridIDs", "EmissionQuality", "UseOwnerStep"}} {
		body := specialFind(outer, name)
		if !present(body) {
			continue
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(body, &object); err != nil {
			return err
		}
		if err := required(object, fields...); err != nil {
			return err
		}
		for _, arrayField := range []string{"RectNative", "NewEmitterSeeds", "PresentedGridIDs"} {
			arrayRaw := specialFind(object, arrayField)
			if len(arrayRaw) == 0 {
				continue
			}
			var elements []json.RawMessage
			if err := json.Unmarshal(arrayRaw, &elements); err != nil {
				return err
			}
			if arrayField == "RectNative" && len(elements) != 4 {
				return fmt.Errorf("RectNative必须恰为四个原槽")
			}
			for _, element := range elements {
				if !present(element) {
					return fmt.Errorf("天气数组不能含null")
				}
			}
		}
	}
	return nil
}

func weatherCommandSchema() map[string]any {
	u32 := map[string]any{"type": "integer", "minimum": 0, "maximum": uint64(math.MaxUint32)}
	u64 := map[string]any{"type": "integer", "minimum": 0}
	number := map[string]any{"type": "number"}
	flag := map[string]any{"type": "boolean"}
	array := func(item map[string]any) map[string]any { return map[string]any{"type": "array", "items": item} }
	rect := array(number)
	rect["minItems"], rect["maxItems"] = 4, 4
	props := map[string]any{
		"ExpectedSimulationRevision": map[string]any{"type": "integer", "minimum": 1},
		"Initial":                    mcpObject(map[string]any{"EmptyPoolSeed": u32, "TextureRelativeQuality": u32}, "EmptyPoolSeed", "TextureRelativeQuality"),
		"Add":                        mcpObject(map[string]any{"RectNative": rect, "EffectID": map[string]any{"type": "string", "minLength": 1, "maxLength": 4, "description": "UTF-8正文须恰为四原字节"}, "NewEmitterSeeds": array(u32)}, "RectNative", "EffectID", "NewEmitterSeeds"),
		"Enable":                     mcpObject(map[string]any{"Handle": u64, "Enabled": flag}, "Handle", "Enabled"),
		"Remove":                     mcpObject(map[string]any{"Handle": u64}, "Handle"),
		"Host":                       mcpObject(map[string]any{"ManagerGate": flag, "PresentedGridIDs": array(u32), "EmissionQuality": map[string]any{"type": "number", "minimum": 0}, "UseOwnerStep": flag, "Step": map[string]any{"type": []string{"number", "null"}}}, "ManagerGate", "PresentedGridIDs", "EmissionQuality", "UseOwnerStep"),
	}
	out := mcpObject(props, "ExpectedSimulationRevision")
	branches := []any{}
	for _, name := range []string{"Add", "Enable", "Remove", "Host"} {
		excluded := []any{}
		for _, other := range []string{"Add", "Enable", "Remove", "Host"} {
			if other != name {
				excluded = append(excluded, map[string]any{"required": []string{other}})
			}
		}
		branches = append(branches, map[string]any{"required": []string{name}, "not": map[string]any{"anyOf": excluded}})
	}
	out["oneOf"] = branches
	return out
}
