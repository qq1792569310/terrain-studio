package observe

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"terrainstudiokaijuv3/internal/app"
)

func decodeModelImportCommand(outer map[string]json.RawMessage, cmd *app.Command) error {
	raw := specialFind(outer, "ModelImport")
	if cmd.Action != "model.import" {
		if len(raw) != 0 {
			return errors.New("只有model.import接受ModelImport，包括null")
		}
		return nil
	}
	if cmd.ModelImport == nil {
		return errors.New("model.import需要显式ModelImport对象")
	}
	for name := range outer {
		switch strings.ToLower(name) {
		case "id", "action", "docid", "expectedrevision", "modelimport":
		default:
			return errors.New("model.import不接受其它命令正文，包括null")
		}
	}
	var fields map[string]json.RawMessage
	if err := mcpDecode(raw, &fields); err != nil || fields == nil {
		return errors.New("ModelImport需要对象")
	}
	v := cmd.ModelImport
	for name, destination := range map[string]*string{"SourcePath": &v.SourcePath, "ModelPath": &v.ModelPath, "DependencyRoot": &v.DependencyRoot, "Kind": &v.Kind, "Name": &v.Name} {
		if raw := specialFind(fields, name); len(raw) != 0 {
			if err := mcpDecode(raw, destination); err != nil || strings.TrimSpace(*destination) == "" {
				return errors.New("ModelImport." + name + "必须为非空字符串，不接受null")
			}
		}
	}
	if raw := specialFind(fields, "BaseTypeID"); len(raw) != 0 {
		var elements []json.RawMessage
		if err := mcpDecode(raw, &elements); err != nil || len(elements) != 4 {
			return errors.New("ModelImport.BaseTypeID必须恰好四原字节")
		}
		for index, element := range elements {
			if err := mcpDecode(element, &v.BaseTypeID[index]); err != nil {
				return errors.New("ModelImport.BaseTypeID元素必须为非null字节")
			}
		}
		if v.BaseTypeID == ([4]byte{}) {
			return errors.New("ModelImport.BaseTypeID不能为全零")
		}
	}
	return validateModelImportCommand(*cmd)
}

func validateModelImportCommand(cmd app.Command) error {
	if cmd.Action != "model.import" {
		if cmd.ModelImport != nil {
			return errors.New("只有model.import接受ModelImport正文")
		}
		return nil
	}
	v := cmd.ModelImport
	if v == nil || (strings.TrimSpace(v.SourcePath) == "") == (strings.TrimSpace(v.ModelPath) == "") {
		return errors.New("模型导入需要SourcePath与ModelPath二选一")
	}
	if v.ModelPath != "" && v.DependencyRoot != "" {
		return errors.New("DependencyRoot只用于外部SourcePath模型")
	}
	if v.Kind != "" && v.Kind != "doodad" && v.Kind != "destructible" {
		return errors.New("模型导入仅支持doodad/destructible，不接受unit/item")
	}
	for _, value := range []string{v.SourcePath, v.ModelPath, v.DependencyRoot, v.Name} {
		if len(value) > 4096 || strings.ContainsRune(value, 0) {
			return errors.New("模型导入字符串超过4096字节或含NUL")
		}
	}
	return nil
}

func addModelImportSchema(command map[string]any) {
	properties := command["properties"].(map[string]any)
	path := map[string]any{"type": "string", "minLength": 1, "maxLength": 4096}
	body := mcpObject(map[string]any{
		"SourcePath": path, "ModelPath": path, "DependencyRoot": path, "Name": path,
		"Kind":       map[string]any{"type": "string", "enum": []string{"doodad", "destructible"}, "default": "doodad"},
		"BaseTypeID": map[string]any{"type": "array", "minItems": 4, "maxItems": 4, "items": map[string]any{"type": "integer", "minimum": 0, "maximum": 255}},
	})
	body["oneOf"] = []any{map[string]any{"required": []string{"SourcePath"}, "not": map[string]any{"required": []string{"ModelPath"}}}, map[string]any{"required": []string{"ModelPath"}, "not": map[string]any{"anyOf": []any{map[string]any{"required": []string{"SourcePath"}}, map[string]any{"required": []string{"DependencyRoot"}}}}}}
	body["description"] = "创建普通非单位物编类型及资源，默认doodad；用Job.ModelImport.TypeID另行edit.Add放置。外部MDX/MDL或当前地图/客户端模型二选一。"
	properties["ModelImport"] = body
	action := properties["Action"].(map[string]any)
	action["enum"] = append(action["enum"].([]string), "model.import")
	var forbidden []any
	fields := make([]string, 0, len(properties))
	for name := range properties {
		fields = append(fields, name)
	}
	sort.Strings(fields)
	for _, name := range fields {
		switch name {
		case "ID", "Action", "DocID", "ExpectedRevision", "ModelImport":
			continue
		}
		forbidden = append(forbidden, map[string]any{"required": []string{name}})
	}
	command["allOf"] = append(command["allOf"].([]any), map[string]any{"if": map[string]any{"properties": map[string]any{"Action": map[string]any{"const": "model.import"}}, "required": []string{"Action"}}, "then": map[string]any{"required": []string{"ModelImport", "DocID", "ExpectedRevision"}, "not": map[string]any{"anyOf": forbidden}}, "else": map[string]any{"not": map[string]any{"required": []string{"ModelImport"}}}})
}
