package editdoc

import (
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// 原5EDEA0以X外/Y内访问中心；5ED9E0以Y外/X内访问5×5邻点。
// 资格始终读取此前中心和邻点写入后的覆盖，不按最终净delta重排原消费。
func (d *Document) planBlight(s *brushSession, request BrushStamp, random *kkwerand.Transaction) ([]TerrainPointChange, error) {
	if d.pathing == nil || d.brushRules == nil || d.brushRules.Blight == nil {
		return nil, fmt.Errorf("%w：荒芜完整冷规则未就绪", ErrUnsupported)
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	cx, validX := brushPointIndex(request.World[0], d.terrain.CenterX, w)
	cy, validY := brushPointIndex(request.World[1], d.terrain.CenterY, h)
	if !validX || !validY {
		return nil, ErrInvalidEdit
	}
	size := int(s.begin.Size)
	p := pointPlan{d: d, values: make(map[int][7]byte)}
	k := newTerrainPathingKernel(&p, d.pathing)
	for x := max(0, cx-size+1); x <= min(w-1, cx+size-1); x++ {
		for y := max(0, cy-size+1); y <= min(h-1, cy+size-1); y++ {
			if s.begin.Shape == BrushCircle {
				distance := math.Hypot(float64(x-cx), float64(y-cy))
				if size > 1 {
					distance /= float64(size - 1)
				}
				if distance > 1 {
					continue
				}
			}
			index := y*w + x
			value := p.point(index)
			if (value[4]&0x20 != 0) != request.Shift || !k.canBlight(x, y) {
				continue
			}
			if request.Shift {
				value[4] &^= 0x20
				if err := p.setValue(index, value); err != nil {
					return nil, err
				}
				continue
			}
			value[4] = value[4]&0xd0 | 0x20 | d.blightGround&15
			if err := p.setValue(index, value); err != nil {
				return nil, err
			}
			for ny := max(0, y-2); ny <= min(h-1, y+2); ny++ {
				for nx := max(0, x-2); nx <= min(w-1, x+2); nx++ {
					neighbor := ny*w + nx
					value := p.point(neighbor)
					if value[4]&0x20 != 0 || !k.canBlight(nx, ny) {
						continue
					}
					roll, err := random.Range(1, 100)
					if err != nil {
						return nil, err
					}
					if roll <= d.brushRules.Blight.DCT[(ny-y+2)*5+nx-x+2] {
						value[4] = value[4]&0xf0 | d.blightGround&15
						old := TerrainCompositeDirect
						if c := d.compositeCapture; c != nil {
							old = c.role
							c.role = TerrainCompositeInternalMaterial
						}
						err := p.setValue(neighbor, value)
						if c := d.compositeCapture; c != nil {
							c.role = old
						}
						if err != nil {
							return nil, err
						}
					}
				}
			}
		}
	}
	return p.changes(), nil
}
