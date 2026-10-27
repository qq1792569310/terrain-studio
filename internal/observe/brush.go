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
		if count != 1 || v == nil || !safeID(v.StrokeID) || v.RulesID == "" || len(v.RulesID) > 128 {
			return fmt.Errorf("笔刷开始参数无效")
		}
		if v.Tool == editdoc.BrushComposite {
			if v.Size < 1 || v.Size > 8 || v.Shape != editdoc.BrushCircle && v.Shape != editdoc.BrushSquare || v.Texture != nil || v.Cliff != nil || v.Water != nil || v.Ramp != nil {
				return fmt.Errorf("组合笔刷只接受Composite及公共尺寸/形状")
			}
			return editdoc.ValidateCompositeBrush(v.Composite)
		}
		if v.Composite != nil {
			return fmt.Errorf("旧工具不得携Composite")
		}
		if v.Tool == editdoc.BrushRamp {
			if v.Water != nil || v.Size != 0 || v.Shape != "" || v.Texture != nil || v.Cliff != nil || v.Ramp == nil {
				return fmt.Errorf("坡道只接受独立Ramp正文，不接受Size/Shape/Texture/Cliff")
			}
			r := v.Ramp
			if r.Entry == "native" {
				if r.Material != nil {
					return fmt.Errorf("原独立坡道入口不得携Material")
				}
				return nil
			}
			if r.Entry != "composite" || r.Material == nil {
				return fmt.Errorf("坡道必须显式选择native或composite入口")
			}
			m := r.Material
			switch m.Kind {
			case "ground":
				if m.GroundID == nil || m.Variation == nil || *m.GroundID == ([4]byte{}) || rampReservedGround(*m.GroundID) || *m.Variation < -1 || *m.Variation > 31 {
					return fmt.Errorf("坡道普通材质需要非保留四字ID及显式变体")
				}
			case "keep", "blight", "nothing", "unnothing":
				if m.GroundID != nil || m.Variation != nil {
					return fmt.Errorf("此坡道材质分支不接受GroundID/Variation")
				}
			default:
				return fmt.Errorf("坡道材质分支无效")
			}
			return nil
		}
		if v.Ramp != nil || v.Size < 1 || v.Size > 8 || (v.Shape != editdoc.BrushCircle && v.Shape != editdoc.BrushSquare) {
			return fmt.Errorf("普通笔刷形状/尺寸或混合Ramp正文无效")
		}
		if v.Water != nil && v.Tool != editdoc.BrushDeep && v.Tool != editdoc.BrushShallow {
			return fmt.Errorf("此工具不得携Water")
		}
		switch v.Tool {
		case editdoc.BrushRaise, editdoc.BrushLower, editdoc.BrushPlateau, editdoc.BrushNoise, editdoc.BrushSmooth:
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
		case editdoc.BrushDeep, editdoc.BrushShallow:
			if v.Water == nil || v.Water.CliffID == ([4]byte{}) || v.Texture != nil || v.Cliff != nil {
				return fmt.Errorf("深浅水需要唯一Water.CliffID，不接受自由水型/水位/随机规则")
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

// 原分派先于普通材质查表；四字ID按内存小端，不按显示字符串反转。
func rampReservedGround(id [4]byte) bool {
	v := uint32(id[0]) | uint32(id[1])<<8 | uint32(id[2])<<16 | uint32(id[3])<<24
	return v == 0x424c4947 || v == 0x4e4f5448 || v == 0x4e4f5452 || v == 0xdeadbeef
}

func (s *Server) terrainChoices(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "docId", "expectedRevision", "subject", "offset", "limit") {
		return
	}
	q := r.URL.Query()
	revision, e := strconv.ParseUint(q.Get("expectedRevision"), 10, 64)
	offset, eo := strconv.Atoi(q.Get("offset"))
	limit, el := strconv.Atoi(q.Get("limit"))
	doc, subject := q.Get("docId"), q.Get("subject")
	if e != nil || eo != nil || el != nil || doc == "" || len(doc) > 128 || revision == 0 || offset < 0 || limit < 1 || limit > limits.PageSize || subject != "ramp_entries" && subject != "ramp_materials" {
		s.fail(w, 400, "地形选择需要同Doc/版本及有效subject/offset/limit")
		return
	}
	reader, ok := s.controller.(terrainChoiceReader)
	if !ok {
		s.fail(w, 409, "控制器未提供完整地形选择")
		return
	}
	value, err := reader.ReadTerrainChoices(doc, revision, subject, offset, limit)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	s.writeJSON(w, 200, value)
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
