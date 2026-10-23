package editdoc

import (
	"fmt"
	"math"
)

// pixels 使用原567BA0的四种索引式；角度0是转置，不换成习惯上的零旋转。
// 原图内存为BGRA，公开冷输入归一为RGBA，因此按真实R/G/B分别映射31/2/4。
type footprintPlacement struct {
	x, y, w, h, turn int
	image            *FootprintImage
}

// 62B420→62BA10的旧文件角度兼容只在冷读应用；5640A9随后归一到一圈。
// 原初始化62C940与56C080都以pi_f32乘1/180_f32，结果bits为3C8EFA36。
// 角度异常留给已有的有界变换校验拒绝，不执行原程序可能无界的减圈循环。
func nativePlacementAngle(angle float32, cold bool) float32 {
	if !finite(angle) || math.Abs(float64(angle)) > 1e6 {
		return angle
	}
	if cold {
		if angle == -1 {
			angle = 135
		}
		if math.Floor(float64(angle)) == float64(angle) {
			angle = float32(float64(angle) * float64(math.Float32frombits(0x3c8efa36)))
		}
	}
	full := float64(float32(math.Float32frombits(0x40490fdb) * 2))
	x := float64(angle)
	for x > full {
		x -= full
	}
	for x < 0 {
		x += full
	}
	return float32(x)
}

func planFootprint(d *Document, v Placement, r PlacementPathingRule) (footprintPlacement, error) {
	image := r.Alive
	if r.Kind == "destructible" && v.Life == 0 {
		image = r.Dead
	}
	if image == nil || r.Kind == "unknown" {
		return footprintPlacement{}, nil
	}
	if !validSpec(PlacementSpec{TypeID: v.TypeID, Variation: v.Variation, Position: v.Position, Angle: v.Angle, Scale: v.Scale}) || !finite(v.RuntimeAngle) || math.Abs(float64(v.RuntimeAngle)) > 1e6 {
		return footprintPlacement{}, fmt.Errorf("%w：footprint变换超出可解释范围", ErrInvalidEdit)
	}
	angle := float64(v.RuntimeAngle)
	degree := float64(math.Float32frombits(0x3c8efa36))
	for angle < 0 {
		angle += degree * 360
	}
	turn := int(math.Trunc(angle/(degree*90)+0.5)) % 4
	w, h := image.Width, image.Height
	if turn%2 == 0 {
		w, h = h, w
	}
	x := float32(float64(v.Position[0]) - float64(w)*16)
	y := float32(float64(v.Position[1]) - float64(h)*16)
	if w%2 == 0 {
		x = float32(float64(x) + 16)
	}
	if h%2 == 0 {
		y = float32(float64(y) + 16)
	}
	px := math.Trunc((float64(x) - float64(d.terrain.CenterX)) / 32)
	py := math.Trunc((float64(y) - float64(d.terrain.CenterY)) / 32)
	if px < float64(math.MinInt32) || px > float64(math.MaxInt32) || py < float64(math.MinInt32) || py > float64(math.MaxInt32) {
		return footprintPlacement{}, fmt.Errorf("%w：footprint格坐标溢出", ErrInvalidEdit)
	}
	return footprintPlacement{int(px), int(py), w, h, turn, image}, nil
}
func (f footprintPlacement) flags(x, y int) byte {
	var i int
	switch f.turn {
	case 0:
		i = y + x*f.h
	case 1:
		i = f.w - 1 - x + y*f.w
	case 2:
		i = f.w*f.h - 1 - x*f.h - y
	case 3:
		i = x + f.w*(f.h-1-y)
	}
	p := f.image.RGBA[i*4:]
	var flags byte
	if p[0] != 0 {
		flags = 0x31
	}
	if p[1] != 0 {
		flags |= 2
	}
	if p[2] != 0 {
		flags |= 4
	}
	return flags
}
func (p *pathingPlan) footprint(d *Document, v Placement, add bool) error {
	r, ok := p.source.profiles[pathingProfileKey{v.TypeID, v.Variation}]
	if !ok {
		return fmt.Errorf("%w：缺对象%q/%d的完整寻路规则", ErrUnsupported, v.TypeID, v.Variation)
	}
	f, err := planFootprint(d, v, r)
	if err != nil {
		return err
	}
	if f.image == nil {
		return nil
	}
	p.touched = true
	layer := 1
	if r.Kind == "destructible" {
		layer = 2
	}
	for y := max(0, -f.y); y < min(f.h, p.source.height-f.y); y++ {
		for x := max(0, -f.x); x < min(f.w, p.source.width-f.x); x++ {
			mask := f.flags(x, y)
			if mask == 0 {
				continue
			}
			index := (y+f.y)*p.source.width + x + f.x
			if r.Walkable {
				if err := p.count(index, 1, 0x40, add); err != nil {
					return err
				}
			}
			if err := p.count(index, layer, mask, add); err != nil {
				return err
			}
		}
	}
	return nil
}
