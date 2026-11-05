package observe

import (
	"bytes"
	"encoding/json"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
)

// 公共Command已完成类型与重复字段校验；此处只补字段存在性及属性取值合同。
func decodePlacementEdit(raw json.RawMessage, edit *editdoc.Edit) error {
	var body struct {
		Add    []map[string]json.RawMessage
		Update []map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return err
	}
	for index, fields := range body.Add {
		if fields == nil {
			return fmt.Errorf("Add第%d项必须为对象", index)
		}
		for _, name := range []string{"Flags", "Life"} {
			if value := specialFind(fields, name); bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return fmt.Errorf("Add.%s不接受null", name)
			}
		}
		spec := &edit.Add[index]
		spec.UseDefaultFlags = len(specialFind(fields, "Flags")) == 0
		spec.UseDefaultLife = len(specialFind(fields, "Life")) == 0
		if !spec.UseDefaultFlags && spec.Flags > 7 {
			return fmt.Errorf("Add.Flags必须为0..7")
		}
	}
	for index, fields := range body.Update {
		if fields == nil {
			return fmt.Errorf("Update第%d项必须为对象", index)
		}
		for _, name := range []string{"Variation", "Flags"} {
			if value := specialFind(fields, name); bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return fmt.Errorf("Update.%s不接受null", name)
			}
		}
		update := edit.Update[index]
		if update.Variation != nil && *update.Variation < 0 {
			return fmt.Errorf("Update.Variation必须非负")
		}
		if update.Flags != nil && *update.Flags > 7 {
			return fmt.Errorf("Update.Flags必须为0..7")
		}
	}
	return nil
}

func placementEditSchema() map[string]any {
	byteValue := map[string]any{"type": "integer", "minimum": 0, "maximum": 255}
	variation := map[string]any{"type": "integer", "minimum": 0, "maximum": int64(2147483647)}
	vector := func(item any, size int) map[string]any {
		return map[string]any{"type": "array", "items": item, "minItems": size, "maxItems": size}
	}
	list := func(item any, size int) map[string]any {
		return map[string]any{"type": "array", "items": item, "maxItems": size}
	}
	number := map[string]any{"type": "number"}
	position, scale := vector(number, 3), vector(number, 3)
	handle := mcpObject(map[string]any{"Slot": map[string]any{"type": "integer", "minimum": 0, "maximum": uint64(4294967295)}, "Generation": map[string]any{"type": "integer", "minimum": 1, "maximum": uint64(4294967295)}}, "Slot", "Generation")
	add := mcpObject(map[string]any{
		"TypeID": vector(byteValue, 4), "Variation": variation, "Position": position, "Angle": number, "Scale": scale,
		"Flags": map[string]any{"type": "integer", "minimum": 0, "maximum": 7, "description": "省略时取已准备profile的默认Flags；显式0保留。"},
		"Life":  map[string]any{"type": "integer", "minimum": 0, "maximum": 255, "description": "省略时取已准备profile的默认Life；显式值必须等于该profile默认值。"},
	}, "TypeID", "Variation", "Position", "Angle", "Scale")
	update := mcpObject(map[string]any{
		"Handle": handle, "Position": position, "Angle": number, "Scale": scale, "SetAngle": map[string]any{"type": "boolean"},
		"Variation": map[string]any{"type": "integer", "minimum": 0, "maximum": int64(2147483647), "description": "省略保原变体；指定变体必须已有可编辑profile。"},
		"Flags":     map[string]any{"type": "integer", "minimum": 0, "maximum": 7, "description": "省略保原值；显式值只替换低三位，保原高位。"},
	}, "Handle", "Position", "Angle", "Scale")
	height := mcpObject(map[string]any{"Rect": vector(map[string]any{"type": "integer", "minimum": 0}, 4), "DeltaRaw": map[string]any{"type": "integer", "minimum": int64(-2147483648), "maximum": int64(2147483647)}}, "Rect", "DeltaRaw")
	return mcpObject(map[string]any{"Add": list(add, limits.Add), "Remove": list(handle, limits.Remove), "Update": list(update, limits.Update), "Height": list(height, limits.HeightEdits)})
}
