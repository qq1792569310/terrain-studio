package observe

import (
	"net/http"
	"strconv"
)

// 只读Save3结果，不开放规则、原始层或引用计数写入口。
func (s *Server) pathing(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "docId", "revision", "x0", "y0", "x1", "y1") {
		return
	}
	q := r.URL.Query()
	id := q.Get("docId")
	revision, err := strconv.ParseUint(q.Get("revision"), 10, 64)
	if !safeID(id) || err != nil || revision == 0 {
		s.fail(w, 400, "需要文档和版本身份")
		return
	}
	var rect [4]int
	for i, key := range []string{"x0", "y0", "x1", "y1"} {
		value, e := strconv.Atoi(q.Get(key))
		if e != nil || value < 0 {
			s.fail(w, 400, "寻路读取矩形无效")
			return
		}
		rect[i] = value
	}
	if rect[2] < rect[0] || rect[3] < rect[1] || rect[2]-rect[0] >= limits.PathingCells || rect[3]-rect[1] >= limits.PathingCells || int64(rect[2]-rect[0]+1)*int64(rect[3]-rect[1]+1) > int64(limits.PathingCells) {
		s.fail(w, 400, "读取区域超过4096格")
		return
	}
	v, err := s.controller.ReadPathing(id, revision, rect)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	if v.DocID != id || v.Revision != revision || v.Rect != rect || v.Width <= rect[2] || v.Height <= rect[3] || len(v.Cells) != (rect[2]-rect[0]+1)*(rect[3]-rect[1]+1) {
		s.fail(w, 409, "上游寻路读取身份或尺寸不匹配")
		return
	}
	for _, cell := range v.Cells {
		if cell&^byte(0xee) != 0 {
			s.fail(w, 409, "上游寻路值不是Save3磁盘编码")
			return
		}
	}
	s.writeJSON(w, 200, v)
}
