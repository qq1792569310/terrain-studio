package editdoc

import (
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func validateBrushRules(r BrushRules) error {
	if r.ID == "" || len(r.ID) > 128 || !finite(r.MinHeight) || !finite(r.MaxHeight) || r.MinHeight > r.MaxHeight || !finite(r.MaxSlope) || r.MaxSlope < 0 {
		return fmt.Errorf("%w：笔刷高度/坡度配置无效", ErrInvalidEdit)
	}
	for _, weights := range [][2]float32{r.SmoothNormal, r.SmoothReverse} {
		for _, v := range weights {
			if !finite(v) {
				return fmt.Errorf("%w：平滑权重不是有限值", ErrInvalidEdit)
			}
		}
	}
	var sum int64
	for _, v := range r.TextureWeights {
		if v < 0 {
			return fmt.Errorf("%w：纹理权重为负", ErrInvalidEdit)
		}
		sum += int64(v)
	}
	if sum > math.MaxInt32 {
		return fmt.Errorf("%w：纹理权重总数溢出", ErrInvalidEdit)
	}
	return nil
}

func rawHeight(p [7]byte) float64 { return float64(w3e.GroundHeight(p[:]))/4 - 2048 }

// 原5724D0先把世界位置落float32，再经65536偏置的位提取取点；临界点不能用floor替代。
// 超出正常索引域的输入明确拒绝，避免极大坐标在原short/15位域中绕回地图。
func brushPointIndex(world float64, center float32, count int) (int, bool) {
	world32 := float32(world)
	if !finite(world32) || count <= 0 {
		return 0, false
	}
	v := float32((float64(world32)-float64(center))/128 + 0.5)
	if !finite(v) || v <= -1 || float64(v) >= float64(count) {
		return 0, false
	}
	sign := int(math.Float32bits(v) >> 31)
	biased := math.Float32bits(float32(math.Abs(float64(v)) + 65536))
	index := int(int16((sign ^ int((biased>>7)&0x7fff)) - sign))
	return index, index >= 0 && index < count
}

// 这是原5A54D0的普通高度分支；先冻结平滑输入，再按原X外/Y内顺序写覆盖页。
func (d *Document) planBrush(s *brushSession, req BrushStamp, random *kkwerand.Transaction) ([]TerrainPointChange, float64, error) {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	for _, v := range req.World {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, 0, ErrInvalidEdit
		}
	}
	cx, validX := brushPointIndex(req.World[0], d.terrain.CenterX, w)
	cy, validY := brushPointIndex(req.World[1], d.terrain.CenterY, h)
	if !validX || !validY {
		return nil, 0, fmt.Errorf("%w：笔刷落点超出地图", ErrInvalidEdit)
	}
	size := int(s.begin.Size)
	x0, x1 := max(0, cx-size+1), min(w-1, cx+size-1)
	y0, y1 := max(0, cy-size+1), min(h-1, cy+size-1)
	anchor := s.anchor
	if !s.hasAnchor {
		q, e := func() ([7]byte, error) {
			if d.pendingInputNative != nil {
				return d.pendingInputNative.AuthorPoint(uint32(cy*w + cx))
			}
			return d.pointKnown(cy*w + cx)
		}()
		if e != nil {
			return nil, 0, e
		}
		anchor = rawHeight(q)
	}
	p := pointPlan{d: d, values: make(map[int][7]byte)}
	selected := make([]int, 0, (x1-x0+1)*(y1-y0+1))
	scratch := make([]float32, 0, cap(selected))
	weights := d.brushRules.SmoothNormal
	if req.Shift {
		weights = d.brushRules.SmoothReverse
	}
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			dx, dy := float64(x-cx), float64(y-cy)
			distance := math.Sqrt(dx*dx + dy*dy)
			if size > 1 {
				distance /= float64(size - 1)
			}
			if (s.begin.Shape == BrushCircle || s.begin.Tool == BrushRaise || s.begin.Tool == BrushLower) && distance > 1 {
				continue
			}
			index := y*w + x
			selected = append(selected, index)
			if s.begin.Tool == BrushSmooth {
				v, err := p.smoothHeight(x, y, weights)
				if err != nil {
					return nil, 0, err
				}
				scratch = append(scratch, v)
			}
		}
	}
	chunks := make([][2]int, 0)
	seen := make(map[[2]int]bool)
	for i, index := range selected {
		x, y := index%w, index/w
		old := rawHeight(p.point(index))
		next := old
		switch s.begin.Tool {
		case BrushRaise, BrushLower:
			dx, dy := float64(x-cx), float64(y-cy)
			distance := math.Sqrt(dx*dx + dy*dy)
			if size > 1 {
				distance /= float64(size - 1)
			}
			step := math.Cos(float64(float32(3.1415927))*distance*0.5) * float64(size) * 6.400000095367432
			if (s.begin.Tool == BrushLower) != req.Shift {
				step = -step
			}
			next = old + step
		case BrushPlateau:
			next = anchor
		case BrushNoise:
			var err error
			next, err = noiseHeight(random, old)
			if err != nil {
				return nil, 0, err
			}
		case BrushSmooth:
			next = float64(scratch[i])
		}
		if _, err := p.setHeight(index, next); err != nil {
			return nil, 0, err
		}
		// 松弛入口使用a4=0，即点的四个±1世界单位探针；保持首次追加顺序。
		for _, dx := range []int{-1, 0} {
			for _, dy := range []int{-1, 0} {
				chunk := [2]int{min(max(0, (x+dx)/4), (w-2)/4), min(max(0, (y+dy)/4), (h-2)/4)}
				if w < 2 || h < 2 {
					continue
				}
				if !seen[chunk] {
					seen[chunk] = true
					chunks = append(chunks, chunk)
				}
			}
		}
	}
	if err := p.relax(chunks); err != nil {
		return nil, 0, err
	}
	changes := p.changes()
	if p.err != nil {
		return nil, 0, p.err
	}
	return changes, anchor, nil
}

// 平滑核读当前覆盖值；笔刷与全图工具共用，调用方先冻结一轮输入再统一写回。
func (p *pointPlan) smoothHeight(x, y int, weights [2]float32) (float32, error) {
	w, h := int(p.d.terrain.Width), int(p.d.terrain.Height)
	kernel := [9]float64{1, 2, 1, 2, 0, 2, 1, 2, 1}
	var sum, total float64
	nx0, ny0 := max(0, x-1), max(0, y-1)
	// 原边沿分支的核从裁后矩形左上开始，不能另行平移成中心对齐核。
	for ny := ny0; ny <= min(h-1, y+1); ny++ {
		for nx := nx0; nx <= min(w-1, x+1); nx++ {
			weight := kernel[(ny-ny0)*3+nx-nx0]
			sum += rawHeight(p.project(ny*w+nx, [7]byte{255, 63})) * weight
			total += weight
		}
	}
	if total == 0 {
		return 0, fmt.Errorf("%w：平滑邻域没有有效权重", ErrUnsupported)
	}
	return float32(sum/total*float64(weights[1]) + rawHeight(p.project(y*w+x, [7]byte{255, 63}))*float64(weights[0])), nil
}

// 原5A65A0/5A6710以深度优先访问八邻点；用显式栈保顺序，避免Go调用栈随地图扩大。
func (p *pointPlan) relax(chunks [][2]int) error {
	if c := p.d.compositeCapture; c != nil {
		old := c.role
		c.role = TerrainCompositeHeightLimitRepair
		defer func() { c.role = old }()
	}
	w, h := int(p.d.terrain.Width), int(p.d.terrain.Height)
	r := p.d.brushRules
	gradient := float32(0)
	if r.MaxSlope < 85 {
		// 原574B70用float32的pi与1/180相乘再落float32，初始化bits为3C8EFA36；
		// 直接把双精度pi/180转float32会少一个ULP。来源为本轮slope-initializer-constants-r1。
		gradient = float32(math.Tan(float64(r.MaxSlope) * float64(math.Float32frombits(0x3c8efa36))))
	}
	tags := make(map[int]uint8)
	type visit struct{ x, y, depth int }
	stack := make([]visit, 0, 32)
	for _, chunk := range chunks {
		for x := chunk[0] * 4; x <= min(w-1, chunk[0]*4+4); x++ {
			for y := chunk[1] * 4; y <= min(h-1, chunk[1]*4+4); y++ {
				stack = append(stack, visit{x, y, 1})
				for len(stack) != 0 {
					v := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					index := v.y*w + v.x
					if tag := tags[index]; tag != 0 && int(tag) <= v.depth {
						continue
					}
					point := p.point(index)
					layer := float64(point[6]&15)*128 - 256
					upper := float32(float64(r.MaxHeight) - layer)
					lower := float32(math.Min(float64(r.MinHeight)-layer, 0))
					if r.MaxSlope < 85 {
						for nx := max(0, v.x-1); nx <= min(w-1, v.x+1); nx++ {
							for ny := max(0, v.y-1); ny <= min(h-1, v.y+1); ny++ {
								if nx == v.x && ny == v.y {
									continue
								}
								distance := 128.0
								if nx != v.x && ny != v.y {
									distance *= 1.41421
								}
								limit := distance * float64(gradient)
								neighbor := rawHeight(p.project(ny*w+nx, [7]byte{255, 63}))
								up := float32(neighbor + limit)
								if up < upper {
									upper = up
								}
								if low := neighbor - limit; low > float64(lower) {
									lower = float32(low)
								}
							}
						}
					}
					if r.EnforceWaterLimits {
						// 原5A6020只按WaterFlag存在性限raw高度，不按水深或类型height反推。
						if floor, present := p.waterHeightFloor(v.x, v.y); present && floor > lower {
							lower = floor
						}
						// 原开启135时即使本点无水，也先处理相互冲突的坡度上下界。
						if lower > upper {
							upper = float32(float64(lower) + float64(math.Float32frombits(0x40cccccd)))
						}
					}
					if upper < lower {
						upper, lower = lower, upper
					}
					old := rawHeight(point)
					next := math.Max(float64(lower), math.Min(old, float64(upper)))
					changed, err := p.setHeight(index, next)
					if err != nil {
						return err
					}
					if !changed {
						continue
					}
					tags[index] = uint8(v.depth + 1)
					for nx := min(w-1, v.x+1); nx >= max(0, v.x-1); nx-- {
						for ny := min(h-1, v.y+1); ny >= max(0, v.y-1); ny-- {
							if nx != v.x || ny != v.y {
								stack = append(stack, visit{nx, ny, v.depth + 1})
							}
						}
					}
				}
			}
		}
	}
	return p.err
}

// 原5F08B0/5F0920：本点优先，否则按X外Y内3×3找首个有效WaterFlag。
func (p *pointPlan) waterHeightFloor(x, y int) (float32, bool) {
	w, h := int(p.d.terrain.Width), int(p.d.terrain.Height)
	if p.project(y*w+x, [7]byte{0, 0, 0, 0, 0x40})[4]&0x40 != 0 {
		return -64, true
	}
	for nx := max(0, x-1); nx <= min(w-1, x+1); nx++ {
		for ny := max(0, y-1); ny <= min(h-1, y+1); ny++ {
			if p.project(ny*w+nx, [7]byte{0, 0, 0, 0, 0x40})[4]&0x40 != 0 {
				return -math.Float32frombits(0x40cccccd) * 0.5, true
			}
		}
	}
	return 0, false
}
