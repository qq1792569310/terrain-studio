package editdoc

import (
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

func (d *Document) textureIndex(brush *TextureBrush) (int, error) {
	if brush == nil || brush.GroundID == ([4]byte{}) || brush.Variation < -1 || brush.Variation > 31 {
		return 0, ErrInvalidEdit
	}
	for i, id := range d.terrain.GroundIDs {
		if id == brush.GroundID {
			if i >= 16 {
				return 0, fmt.Errorf("%w：原palette该行不能由低4位寻址", ErrUnsupported)
			}
			return i, nil
		}
	}
	return 0, fmt.Errorf("%w：本批不热新增或重排地面palette", ErrUnsupported)
}

// 原4D7050以4D6150(1,sum)的半开区间抽权重，4D09B0用GetTickCount启动进程共享rand。
// 与荒芜共用进程候选；失败Abort，Undo/Redo重放已存点而不重抽。
// 尚未实现的FX消费者仍限制完整原进程绝对相位等效。
func textureVariation(weights [18]int32, random *kkwerand.Transaction) (int32, error) {
	var sum int64
	for _, v := range weights {
		if v < 0 {
			return 0, fmt.Errorf("%w：纹理权重不能为负", ErrInvalidEdit)
		}
		sum += int64(v)
	}
	if sum > math.MaxInt32 {
		return 0, fmt.Errorf("%w：纹理权重总数溢出", ErrInvalidEdit)
	}
	value := int64(1)
	if sum > 1 {
		roll, err := random.Range(1, int32(sum))
		if err != nil {
			return 0, err
		}
		value = int64(roll)
	}
	var cumulative int64
	for i, v := range weights {
		cumulative += int64(v)
		if value <= cumulative {
			return int32(i), nil
		}
	}
	// 原4D7050无命中时返回调用方传入的0。
	return 0, nil
}

func (d *Document) planTexture(s *brushSession, request BrushStamp, random *kkwerand.Transaction) ([]TerrainPointChange, error) {
	if d.pathing == nil {
		return nil, fmt.Errorf("%w：纹理需要完整冷寻路规则", ErrUnsupported)
	}
	idx, err := d.textureIndex(s.begin.Texture)
	if err != nil {
		return nil, err
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	cx, validX := brushPointIndex(request.World[0], d.terrain.CenterX, w)
	cy, validY := brushPointIndex(request.World[1], d.terrain.CenterY, h)
	if !validX || !validY {
		return nil, ErrInvalidEdit
	}
	size := int(s.begin.Size)
	p := pointPlan{d: d, values: make(map[int][7]byte)}
	selected := make([]TerrainPointChange, 0, (size*2-1)*(size*2-1))
	for x := max(0, cx-size+1); x <= min(w-1, cx+size-1); x++ {
		for y := max(0, cy-size+1); y <= min(h-1, cy+size-1); y++ {
			if s.begin.Shape == BrushCircle {
				distance := math.Sqrt(float64((x-cx)*(x-cx) + (y-cy)*(y-cy)))
				if size > 1 {
					distance /= float64(size - 1)
				}
				if distance > 1 {
					continue
				}
			}
			index := y*w + x
			before := p.point(index)
			after := before
			variation := s.begin.Texture.Variation
			if variation == -1 {
				variation, err = textureVariation(d.brushRules.TextureWeights, random)
				if err != nil {
					return nil, err
				}
			}
			after[4] = after[4]&0xf0 | byte(idx)
			after[5] = after[5]&0xe0 | byte(variation)
			after[4] &^= 0x20
			if err := p.setValue(index, after); err != nil {
				return nil, err
			}
			selected = append(selected, TerrainPointChange{X: x, Y: y, Before: before, After: after})
		}
	}
	// 原5EE2A0对所有被笔刷触及的chunk取完整5×5；不能只对净变化点清blight。
	k := newTerrainPathingKernel(&p, d.pathing)
	for _, chunk := range pointChunks(selected, w, h) {
		for x := chunk[0] * 4; x <= min(w-1, chunk[0]*4+4); x++ {
			for y := chunk[1] * 4; y <= min(h-1, chunk[1]*4+4); y++ {
				index := y*w + x
				value := p.point(index)
				if value[4]&0x20 != 0 && !k.canBlight(x, y) {
					value[4] &^= 0x20
					if err := p.setValue(index, value); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return p.changes(), nil
}
