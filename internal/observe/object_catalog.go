package observe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

type objectCatalogReader interface {
	ObjectCatalog() []sceneimport.ObjectCatalogEntry
}

type objectCatalogResponse struct {
	DocID    string                           `json:"docId"`
	Revision uint64                           `json:"revision"`
	Offset   int                              `json:"offset"`
	Limit    int                              `json:"limit"`
	Total    int                              `json:"total"`
	Items    []sceneimport.ObjectCatalogEntry `json:"items"`
	HasMore  bool                             `json:"hasMore"`
}

func (s *Server) readObjectCatalog(docID string, offset, size int) (objectCatalogResponse, error) {
	if len(docID) > 128 || offset < 0 || size < 1 || size > limits.PageSize {
		return objectCatalogResponse{}, errors.New("对象目录分页参数无效")
	}
	before := s.controller.State().Document
	if docID != "" && docID != before.DocID {
		return objectCatalogResponse{}, fmt.Errorf("%w：对象目录目标文档已变化", editdoc.ErrRevisionConflict)
	}
	reader, ok := s.controller.(objectCatalogReader)
	if !ok {
		return objectCatalogResponse{}, fmt.Errorf("%w：控制器无对象类型目录", editdoc.ErrUnsupported)
	}
	rows := reader.ObjectCatalog()
	after := s.controller.State().Document
	if before.DocID != after.DocID || before.Revision != after.Revision {
		return objectCatalogResponse{}, fmt.Errorf("%w：查询期间文档已变化", editdoc.ErrRevisionConflict)
	}
	total := len(rows)
	start := min(offset, total)
	end := start + min(size, total-start)
	return objectCatalogResponse{after.DocID, after.Revision, offset, size, total, rows[start:end], end < total}, nil
}

func (s *Server) objectCatalog(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "offset", "limit", "docId") {
		return
	}
	query := r.URL.Query()
	offset, size, err := page(query)
	if err != nil {
		s.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	result, err := s.readObjectCatalog(query.Get("docId"), offset, size)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, result)
}

func validateProfilePrepareCommand(cmd app.Command) error {
	if cmd.Action != "profile.prepare" {
		if cmd.ProfilePrepare != nil {
			return errors.New("只有profile.prepare接受对象准备正文")
		}
		return nil
	}
	v := cmd.ProfilePrepare
	if v == nil || v.TypeID == ([4]byte{}) || v.Variation < 0 || cmd.Special != nil || cmd.Playback != nil || cmd.Weather != nil || cmd.TerrainView != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("profile.prepare需要唯一typed正文、四原字节类型和非负变体")
	}
	return nil
}

// REST与MCP共用显式形状，拒绝固定数组截断、零补齐及null缺省。
func decodeProfilePrepare(raw json.RawMessage, control *app.ProfilePrepareControl) error {
	if control == nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return errors.New("profile.prepare需要显式ProfilePrepare对象")
	}
	var fields map[string]json.RawMessage
	if err := mcpDecode(raw, &fields); err != nil || fields == nil {
		return errors.New("ProfilePrepare需要对象")
	}
	var elements []json.RawMessage
	if err := mcpDecode(specialFind(fields, "TypeID"), &elements); err != nil || len(elements) != 4 {
		return errors.New("ProfilePrepare.TypeID必须恰好四原字节")
	}
	for index, element := range elements {
		if err := mcpDecode(element, &control.TypeID[index]); err != nil {
			return errors.New("ProfilePrepare.TypeID元素必须为非null字节")
		}
	}
	if err := mcpDecode(specialFind(fields, "Variation"), &control.Variation); err != nil || control.Variation < 0 {
		return errors.New("ProfilePrepare.Variation必须显式为非负int32")
	}
	if raw := specialFind(fields, "Owner"); len(raw) != 0 {
		var owner int32
		if err := mcpDecode(raw, &owner); err != nil || owner < 0 || owner > 15 {
			return errors.New("ProfilePrepare.Owner必须为0..15，不接受null")
		}
		control.Owner = &owner
	}
	return nil
}
