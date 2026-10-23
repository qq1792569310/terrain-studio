package render

import "math"

// 冻结来源：work18 ShadowGate3原561EB0完整指令oracle及同SHA实际runtime；
// 热事件外链来自R2的565C60/D60、60CFD0/D020叶。参考不调用生产stamp、稀疏闭包或key生成。
type r2ShadowReference struct {
	width, height int
	raw, combined []byte
}

func newR2ShadowReference(input InitialScene) *r2ShadowReference {
	w, h := (int(input.Terrain.Width)-1)*4, (int(input.Terrain.Height)-1)*4
	r := &r2ShadowReference{width: w, height: h, raw: make([]byte, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			at := y*w + x
			if input.Shade.SavedPresent && input.Shade.SavedSHD[at] != 0 {
				r.raw[at] = 97
			}
			// 反查最多九个作者cell，独立于产品按原点向外盖halo的实现。
			for cy := max(0, y/4-1); cy <= min(int(input.Terrain.Height)-2, y/4+1); cy++ {
				for cx := max(0, x/4-1); cx <= min(int(input.Terrain.Width)-2, x/4+1); cx++ {
					p := input.Terrain.Points[cy*int(input.Terrain.Width)+cx]
					if (p[3]&64 != 0 || p[4]&128 != 0) && x >= cx*4-1 && x < cx*4+5 && y >= cy*4-1 && y < cy*4+5 {
						r.raw[at] |= 16
					}
				}
			}
		}
	}
	for _, o := range input.Objects {
		r.stamp(input, o, true)
	}
	r.smooth()
	return r
}

func (r *r2ShadowReference) stamp(input InitialScene, o Object, add bool) {
	if o.ShadowMask == (AssetKey{}) {
		return
	}
	var mask FixedShadowMask
	for _, m := range input.ShadowMasks {
		if m.Key == o.ShadowMask {
			mask = m
			break
		}
	}
	// 原W3E每cell128，SHD每cell四texel；精确f32输入的差除32后向零截断。
	bx := int(math.Trunc((float64(o.World[12])-float64(input.Terrain.Center[0]))/32)) - int(mask.AnchorX)
	by := int(math.Trunc((float64(o.World[14])-float64(input.Terrain.Center[1]))/32)) - int(mask.AnchorY)
	// 每个目标texel反查源图；刻意不复用产品的clip矩形和源行遍历。
	for y := 0; y < r.height; y++ {
		for x := 0; x < r.width; x++ {
			sx, sy := x-bx, int(mask.Height)-1-(y-by)
			if sx < 0 || sy < 0 || sx >= int(mask.Width) || sy >= int(mask.Height) || mask.Mask[sy*int(mask.Width)+sx] == 0 {
				continue
			}
			at := y*r.width + x
			previous := r.raw[at]
			count := int(previous/2) % 8
			if add && count == 7 || !add && count == 0 {
				continue
			}
			if add {
				count++
			} else {
				count--
			}
			n := count + int(previous%2)
			level := 0
			if n != 0 {
				level = min(32*(n+2), 240)
			}
			r.raw[at] = previous&17 | byte(count*2) | byte(level/32*32)
		}
	}
}

func (r *r2ShadowReference) smooth() {
	r.combined = append(r.combined[:0], r.raw...)
	for y := 16; y < r.height; y += 16 {
		for x := 0; x < r.width; x++ {
			i, j := (y-1)*r.width+x, y*r.width+x
			a := byte((int(r.combined[i]) + int(r.combined[j])) >> 1)
			r.combined[i], r.combined[j] = a, a
		}
	}
	for x := 16; x < r.width; x += 16 {
		for y := 0; y < r.height; y++ {
			i, j := y*r.width+x-1, y*r.width+x
			a := byte((int(r.combined[i]) + int(r.combined[j])) >> 1)
			r.combined[i], r.combined[j] = a, a
		}
	}
}

func (r *r2ShadowReference) pixels(input InitialScene, chunk int) []byte {
	columns := (int(input.Terrain.Width)-2)/4 + 1
	p := make([]byte, 1024)
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			at := min(r.height-1, chunk/columns*16+y)*r.width + min(r.width-1, chunk%columns*16+x)
			row := 0
			if input.Shade.BoundaryEnabled && r.raw[at]&16 != 0 {
				row = 1
			}
			color := input.Shade.LUT[row][r.combined[at]]
			copy(p[(y*16+x)*4:], color[:])
		}
	}
	return p
}
