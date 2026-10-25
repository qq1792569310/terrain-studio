package sceneimport

import "fmt"

const (
	EditorProfileWaterLimitsOn  = "kkwe-water-limits-on"
	EditorProfileWaterLimitsOff = "kkwe-water-limits-off"
)

// EditorProfile只有登记器能构造有效值；公众只选择ID，不上传规则或布尔授权。
type EditorProfile struct {
	id      string
	enforce bool
}

type EditorProfileInfo struct {
	ID                 string
	EnforceWaterLimits bool
	Source             string
}

func EditorProfileIDs() []string {
	return []string{EditorProfileWaterLimitsOn, EditorProfileWaterLimitsOff}
}

func ResolveEditorProfile(id string) (EditorProfile, error) {
	if id == "" {
		id = EditorProfileWaterLimitsOn
	}
	switch id {
	case EditorProfileWaterLimitsOn:
		return EditorProfile{id: id, enforce: true}, nil
	case EditorProfileWaterLimitsOff:
		return EditorProfile{id: id}, nil
	default:
		return EditorProfile{}, fmt.Errorf("未登记的编辑器profile：%q", id)
	}
}

func (p EditorProfile) Info() EditorProfileInfo {
	if p.id == "" {
		p, _ = ResolveEditorProfile("")
	}
	return EditorProfileInfo{ID: p.id, EnforceWaterLimits: p.enforce, Source: "V3显式登记WorldEdit选项135；缺省on采用原fallback1，未读取原机设置"}
}

func (p EditorProfile) valid() bool {
	return p.id == EditorProfileWaterLimitsOn && p.enforce || p.id == EditorProfileWaterLimitsOff && !p.enforce
}

func (i *importer) profileInfo() EditorProfileInfo { return i.editorProfile.Info() }
