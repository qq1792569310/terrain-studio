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
		omit, err := positionOmitZ(fields, "Add")
		if err != nil {
			return err
		}
		spec.OmitZ = omit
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
		omit, err := positionOmitZ(fields, "Update")
		if err != nil {
			return err
		}
		edit.Update[index].OmitZ = omit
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

// positionOmitZ 只接受两元[x,y]或三元[x,y,z]；定长数组解码会零填短数组、丢弃多余元素，长度在此校验。
func positionOmitZ(fields map[string]json.RawMessage, owner string) (bool, error) {
	value := specialFind(fields, "Position")
	if len(value) == 0 {
		return false, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(value, &items); err != nil || len(items) < 2 || len(items) > 3 {
		return false, fmt.Errorf("%s.Position必须为[x,y]或[x,y,z]", owner)
	}
	return len(items) == 2, nil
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
	position := func(description string) map[string]any {
		return map[string]any{"type": "array", "items": number, "minItems": 2, "maxItems": 3, "description": description}
	}
	addPosition := position("两元[x,y]或三元[x,y,z]。flags&4==0时Z取该XY地面高，第三元忽略；flags&4!=0时第三元为固定Z，省略则取地面高。图外XY无地面，按第三元（省略为0）。")
	updatePosition := position("两元[x,y]或三元[x,y,z]。只看更新后的flags：flags&4==0时Z取新XY地面高（值4位由1改0即贴地），第三元忽略；flags&4!=0时第三元为新Z（含由0改1，钉在指定高度），省略则保持当前Z。图外XY无地面，按第三元（省略保持当前Z）。")
	scale := vector(number, 3)
	handle := mcpObject(map[string]any{"Slot": map[string]any{"type": "integer", "minimum": 0, "maximum": uint64(4294967295)}, "Generation": map[string]any{"type": "integer", "minimum": 1, "maximum": uint64(4294967295)}}, "Slot", "Generation")
	add := mcpObject(map[string]any{
		"TypeID": vector(byteValue, 4), "Variation": variation, "Position": addPosition, "Angle": number, "Scale": scale,
		"Flags": map[string]any{"type": "integer", "minimum": 0, "maximum": 7, "description": "省略时取已准备profile的默认Flags；显式0保留。"},
		"Life":  map[string]any{"type": "integer", "minimum": 0, "maximum": 255, "description": "省略时取已准备profile的默认Life；显式值必须等于该profile默认值。"},
	}, "TypeID", "Variation", "Position", "Angle", "Scale")
	update := mcpObject(map[string]any{
		"Handle": handle, "Position": updatePosition, "Angle": number, "Scale": scale, "SetAngle": map[string]any{"type": "boolean"},
		"Variation": map[string]any{"type": "integer", "minimum": 0, "maximum": int64(2147483647), "description": "省略保原变体；指定变体必须已有可编辑profile。"},
		"Flags":     map[string]any{"type": "integer", "minimum": 0, "maximum": 7, "description": "省略保原值；显式值只替换低三位，保原高位。"},
	}, "Handle", "Position", "Angle", "Scale")
	height := mcpObject(map[string]any{"Rect": vector(map[string]any{"type": "integer", "minimum": 0}, 4), "DeltaRaw": map[string]any{"type": "integer", "minimum": int64(-2147483648), "maximum": int64(2147483647)}}, "Rect", "DeltaRaw")
	return mcpObject(map[string]any{"Add": list(add, limits.Add), "Remove": list(handle, limits.Remove), "Update": list(update, limits.Update), "Height": list(height, limits.HeightEdits)})
}
