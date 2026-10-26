package observe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

type specialReader interface {
	ReadSpecial(editdoc.SpecialQuery) (editdoc.SpecialView, error)
	ReadSpecialChoices(editdoc.SpecialChoiceQuery) (editdoc.SpecialChoicePage, error)
}

// 只有对外状态bootstrap占读头；旧独立controller保留纯State回退。
func (s *Server) stateForRead() app.Snapshot {
	if r, ok := s.controller.(interface{ StateForRead() app.Snapshot }); ok {
		return r.StateForRead()
	}
	return s.controller.State()
}

func specialFind(v map[string]json.RawMessage, name string) json.RawMessage {
	for k, r := range v {
		if strings.EqualFold(k, name) {
			return r
		}
	}
	return nil
}
func specialObject(raw json.RawMessage, fields ...string) (map[string]json.RawMessage, error) {
	var out map[string]json.RawMessage
	if e := mcpDecode(raw, &out); e != nil || out == nil {
		return nil, errors.New("特殊正文需要显式对象")
	}
	for k := range out {
		found := false
		for _, f := range fields {
			found = found || strings.EqualFold(k, f)
		}
		if !found {
			return nil, errors.New("特殊正文含未知字段")
		}
	}
	for _, f := range fields {
		r := specialFind(out, f)
		if len(r) == 0 || bytes.Equal(bytes.TrimSpace(r), []byte("null")) {
			return nil, fmt.Errorf("特殊字段%s必须显式非null", f)
		}
	}
	return out, nil
}
func specialWorld(raw json.RawMessage) ([2]float32, error) {
	var w [2]float32
	var a []json.RawMessage
	if e := mcpDecode(raw, &a); e != nil || len(a) != 2 {
		return w, errors.New("World必须显式恰2数")
	}
	for i, r := range a {
		var n float64
		if e := mcpDecode(r, &n); e != nil || math.IsNaN(n) || math.IsInf(n, 0) || math.IsInf(float64(float32(n)), 0) {
			return w, errors.New("World需要有限float32数")
		}
		w[i] = float32(n)
	}
	return w, nil
}
func specialHandle(raw json.RawMessage) (editdoc.SpecialHandle, error) {
	var h editdoc.SpecialHandle
	m, e := specialObject(raw, "Slot", "Generation")
	if e != nil {
		return h, e
	}
	if e = mcpDecode(specialFind(m, "Slot"), &h.Slot); e != nil {
		return h, e
	}
	if e = mcpDecode(specialFind(m, "Generation"), &h.Generation); e != nil || h.Generation == 0 {
		return h, errors.New("Handle.Generation必须为正uint32")
	}
	return h, nil
}
func decodeSpecialEdit(raw json.RawMessage) (*editdoc.SpecialEdit, error) {
	m, e := specialObject(raw, "Steps")
	if e != nil {
		return nil, e
	}
	var steps []json.RawMessage
	if e = mcpDecode(specialFind(m, "Steps"), &steps); e != nil || len(steps) == 0 || len(steps) > editdoc.MaxSpecialSteps {
		return nil, errors.New("Steps需要1..256条")
	}
	out := &editdoc.SpecialEdit{Steps: make([]editdoc.SpecialStep, len(steps))}
	for i, r := range steps {
		var branch map[string]json.RawMessage
		if e = mcpDecode(r, &branch); e != nil || len(branch) != 1 {
			return nil, errors.New("每Step恰一个Place/Remove/Reset")
		}
		for name, raw := range branch {
			switch {
			case strings.EqualFold(name, "Place"):
				body, e := specialObject(raw, "TypeID", "World")
				if e != nil {
					return nil, e
				}
				id, e := decodeCommandFourCC(specialFind(body, "TypeID"))
				if e != nil || id == ([4]byte{}) {
					return nil, errors.New("TypeID必须显式非零4byte")
				}
				w, e := specialWorld(specialFind(body, "World"))
				if e != nil {
					return nil, e
				}
				out.Steps[i].Place = &editdoc.SpecialPlace{TypeID: id, World: w}
			case strings.EqualFold(name, "Remove"):
				body, e := specialObject(raw, "Handle")
				if e != nil {
					return nil, e
				}
				h, e := specialHandle(specialFind(body, "Handle"))
				if e != nil {
					return nil, e
				}
				out.Steps[i].Remove = &editdoc.SpecialRemove{Handle: h}
			case strings.EqualFold(name, "Reset"):
				body, e := specialObject(raw, "Handle", "TargetTypeID", "World")
				if e != nil {
					return nil, e
				}
				h, e := specialHandle(specialFind(body, "Handle"))
				if e != nil {
					return nil, e
				}
				id, e := decodeCommandFourCC(specialFind(body, "TargetTypeID"))
				if e != nil || id == ([4]byte{}) {
					return nil, errors.New("TargetTypeID必须显式非零4byte")
				}
				w, e := specialWorld(specialFind(body, "World"))
				if e != nil {
					return nil, e
				}
				out.Steps[i].Reset = &editdoc.SpecialReset{Handle: h, TargetTypeID: id, World: w}
			default:
				return nil, errors.New("未知special Step")
			}
		}
	}
	return out, nil
}
func validateSpecialCommand(c app.Command) error {
	if c.Action != "special.edit" {
		if c.Special != nil {
			return errors.New("只有special.edit接受Special")
		}
		return nil
	}
	if c.Special == nil || len(c.Special.Steps) == 0 || len(c.Special.Steps) > editdoc.MaxSpecialSteps || c.BrushBegin != nil || c.BrushStamp != nil || c.BrushEnd != nil || c.Playback != nil || c.TerrainView != nil || len(c.Edit.Add)+len(c.Edit.Remove)+len(c.Edit.Update)+len(c.Edit.Height) > 0 {
		return errors.New("special.edit须独占Special正文")
	}
	return nil
}
func specialQueryRaw(raw json.RawMessage) (editdoc.SpecialQuery, error) {
	var p struct {
		DocID         *string `json:"docId"`
		Revision      *uint64 `json:"expectedRevision"`
		Order         *uint64 `json:"expectedTerrainOrder"`
		Offset, Limit *uint32
	}
	if e := mcpDecode(raw, &p); e != nil || p.DocID == nil || *p.DocID == "" || len(*p.DocID) > 128 || p.Revision == nil || *p.Revision == 0 || p.Order == nil || p.Offset == nil || p.Limit == nil || *p.Limit < 1 || *p.Limit > 256 {
		return editdoc.SpecialQuery{}, errors.New("special读取需要显式Doc/revision/order/offset/limit")
	}
	return editdoc.SpecialQuery{DocID: *p.DocID, ExpectedRevision: *p.Revision, ExpectedTerrainOrder: *p.Order, Offset: *p.Offset, Limit: *p.Limit}, nil
}
func (s *Server) specialRead(q editdoc.SpecialQuery, choices bool) (any, error) {
	r, ok := s.controller.(specialReader)
	if !ok {
		return nil, editdoc.ErrUnsupported
	}
	if choices {
		return r.ReadSpecialChoices(q)
	}
	return r.ReadSpecial(q)
}
func (s *Server) specialRoute(w http.ResponseWriter, r *http.Request, choices bool) {
	if !s.query(w, r, "docId", "expectedRevision", "expectedTerrainOrder", "offset", "limit") {
		return
	}
	v := r.URL.Query()
	m := map[string]any{"docId": v.Get("docId")}
	for _, k := range []string{"expectedRevision", "expectedTerrainOrder", "offset", "limit"} {
		raw, ok := v[k]
		if !ok || len(raw) != 1 || raw[0] == "" {
			s.fail(w, 400, "special分页需要显式完整查询")
			return
		}
		n, e := strconv.ParseUint(raw[0], 10, 64)
		if e != nil {
			s.fail(w, 400, "special查询数值无效")
			return
		}
		m[k] = n
	}
	raw, _ := json.Marshal(m)
	q, e := specialQueryRaw(raw)
	if e != nil {
		s.fail(w, 400, e.Error())
		return
	}
	out, e := s.specialRead(q, choices)
	if e != nil {
		s.controllerError(w, e)
		return
	}
	s.writeJSON(w, 200, out)
}
func specialCommandSchema() map[string]any {
	u := map[string]any{"type": "integer", "minimum": 0, "maximum": 4294967295}
	handle := mcpObject(map[string]any{"Slot": u, "Generation": map[string]any{"type": "integer", "minimum": 1, "maximum": 4294967295}}, "Slot", "Generation")
	id := map[string]any{"type": "array", "minItems": 4, "maxItems": 4, "items": map[string]any{"type": "integer", "minimum": 0, "maximum": 255}}
	world := map[string]any{"type": "array", "minItems": 2, "maxItems": 2, "items": map[string]any{"type": "number"}}
	return mcpObject(map[string]any{"Steps": map[string]any{"type": "array", "minItems": 1, "maxItems": 256, "items": map[string]any{"oneOf": []any{mcpObject(map[string]any{"Place": mcpObject(map[string]any{"TypeID": id, "World": world}, "TypeID", "World")}, "Place"), mcpObject(map[string]any{"Remove": mcpObject(map[string]any{"Handle": handle}, "Handle")}, "Remove"), mcpObject(map[string]any{"Reset": mcpObject(map[string]any{"Handle": handle, "TargetTypeID": id, "World": world}, "Handle", "TargetTypeID", "World")}, "Reset")}}}}, "Steps")
}
