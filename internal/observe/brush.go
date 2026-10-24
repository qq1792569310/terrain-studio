package observe

import (
	"fmt"
	"math"
	"net/http"
	"strconv"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func validateBrushCommand(cmd app.Command) error {
	count := 0
	if cmd.BrushBegin != nil {
		count++
	}
	if cmd.BrushStamp != nil {
		count++
	}
	if cmd.BrushEnd != nil {
		count++
	}
	switch cmd.Action {
	case "brush.begin":
		v := cmd.BrushBegin
		if count != 1 || v == nil || !safeID(v.StrokeID) || v.Size < 1 || v.Size > 8 || (v.Shape != editdoc.BrushCircle && v.Shape != editdoc.BrushSquare) || v.RulesID == "" || len(v.RulesID) > 128 {
			return fmt.Errorf("笔刷开始参数无效")
		}
		switch v.Tool {
		case editdoc.BrushRaise, editdoc.BrushLower, editdoc.BrushPlateau, editdoc.BrushSmooth:
			if v.Texture != nil || v.Cliff != nil {
				return fmt.Errorf("高度笔刷不接受纹理参数")
			}
		case editdoc.BrushTexture:
			if v.Cliff != nil || v.Texture == nil || v.Texture.GroundID == ([4]byte{}) || v.Texture.Variation < -1 || v.Texture.Variation > 31 {
				return fmt.Errorf("纹理笔刷参数无效")
			}
		case editdoc.BrushBlight:
			if v.Texture != nil || v.Cliff != nil {
				return fmt.Errorf("荒芜笔刷不接受纹理参数")
			}
		case editdoc.BrushCliff:
			if v.Texture != nil || v.Cliff == nil || v.Cliff.CliffID == ([4]byte{}) || v.Cliff.Operation > editdoc.CliffRaiseTwo {
				return fmt.Errorf("悬崖笔刷需要原四字ID和操作0..4，不接受纹理/变体参数")
			}
		default:
			return fmt.Errorf("未开放该笔刷")
		}
	case "brush.stamp":
		v := cmd.BrushStamp
		if count != 1 || v == nil || !safeID(v.StrokeID) || v.Sequence == 0 || v.Sequence == math.MaxUint64 {
			return fmt.Errorf("笔刷事件参数无效")
		}
		for _, p := range v.World {
			if math.IsNaN(p) || math.IsInf(p, 0) {
				return fmt.Errorf("笔刷坐标不是有限值")
			}
		}
	case "brush.end":
		v := cmd.BrushEnd
		if count != 1 || v == nil || !safeID(v.StrokeID) || v.LastSequence == math.MaxUint64 {
			return fmt.Errorf("笔刷结束参数无效")
		}
	default:
		if count != 0 {
			return fmt.Errorf("该命令不接受笔刷参数")
		}
	}
	return nil
}

// 查询仅返回版本绑定的小矩形正文，不提供全图克隆端点。
func (s *Server) terrain(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "docId", "revision", "x0", "y0", "x1", "y1") {
		return
	}
	q := r.URL.Query()
	id := q.Get("docId")
	revision, err := strconv.ParseUint(q.Get("revision"), 10, 64)
	if id == "" || err != nil || revision == 0 {
		s.fail(w, 400, "需要文档和版本身份")
		return
	}
	var rect [4]int
	for i, key := range []string{"x0", "y0", "x1", "y1"} {
		v, e := strconv.Atoi(q.Get(key))
		if e != nil || v < 0 {
			s.fail(w, 400, "地形读取矩形无效")
			return
		}
		rect[i] = v
	}
	if rect[2] < rect[0] || rect[3] < rect[1] || rect[2]-rect[0] >= limits.HeightPoints || rect[3]-rect[1] >= limits.HeightPoints || int64(rect[2]-rect[0]+1)*int64(rect[3]-rect[1]+1) > int64(limits.HeightPoints) {
		s.fail(w, 400, "读取区域超过4096点")
		return
	}
	v, err := s.controller.ReadTerrain(id, revision, rect)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	if v.DocID != id || v.Revision != revision || v.Rect != rect || len(v.Points) != (rect[2]-rect[0]+1)*(rect[3]-rect[1]+1) {
		s.fail(w, 409, "上游读取身份或点数不匹配")
		return
	}
	s.writeJSON(w, 200, v)
}
