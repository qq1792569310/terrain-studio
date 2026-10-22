package app

import (
	"errors"
	"math"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func FitCamera(t editdoc.TerrainSeed) Camera {
	span := float64(max(t.Width-1, t.Height-1)) * 128
	cx, cy := float64(t.CenterX)+float64(t.Width-1)*64, float64(t.CenterY)+float64(t.Height-1)*64
	distance := math.Max(512, span*1.05)
	return Camera{Revision: 1, Eye: [3]float64{cx, cy - distance*.7, distance * .8}, Target: [3]float64{cx, cy, 0}, FOV: math.Pi / 4, Near: math.Max(1, distance*.0001), Far: distance*6 + 10000}
}
func (c Camera) Validate() error {
	for _, v := range append(append([]float64{}, c.Eye[:]...), append(c.Target[:], c.FOV, c.Near, c.Far)...) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("相机包含非有限值")
		}
	}
	if c.FOV <= 0 || c.FOV >= math.Pi || c.Near <= 0 || c.Far <= c.Near || length(sub(c.Target, c.Eye)) < 1e-6 {
		return errors.New("相机投影或朝向无效")
	}
	f := normalize(sub(c.Target, c.Eye))
	if length(cross(f, [3]float64{0, 0, 1})) < 1e-6 {
		return errors.New("相机方向与上轴退化")
	}
	return nil
}
func (c Camera) View(width, height int) (render.ViewState, error) {
	if err := c.Validate(); err != nil {
		return render.ViewState{}, err
	}
	if width <= 0 || height <= 0 {
		return render.ViewState{}, errors.New("视口尺寸无效")
	}
	e := swap(c.Eye)
	f := normalize(sub(swap(c.Target), e))
	rhRight := normalize(cross(f, [3]float64{0, 1, 0}))
	// XZY是反射：只补回水平轴，保持真实上方，B以CW作为此视角的基准正面。
	s := [3]float64{-rhRight[0], -rhRight[1], -rhRight[2]}
	u := cross(rhRight, f)
	v := [16]float32{float32(s[0]), float32(u[0]), float32(-f[0]), 0, float32(s[1]), float32(u[1]), float32(-f[1]), 0, float32(s[2]), float32(u[2]), float32(-f[2]), 0, float32(-dot(s, e)), float32(-dot(u, e)), float32(dot(f, e)), 1}
	factor := 1 / math.Tan(c.FOV/2)
	p := [16]float32{float32(factor * float64(height) / float64(width)), 0, 0, 0, 0, float32(-factor), 0, 0, 0, 0, float32(c.Far / (c.Near - c.Far)), -1, 0, 0, float32(c.Near * c.Far / (c.Near - c.Far)), 0}
	return render.ViewState{Revision: c.Revision, Width: uint32(width), Height: uint32(height), View: v, Projection: p, Clear: [4]float32{.13, .16, .19, 1}}, nil
}

func swap(v [3]float64) [3]float64   { return [3]float64{v[0], v[2], v[1]} }
func sub(a, b [3]float64) [3]float64 { return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func dot(a, b [3]float64) float64    { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func length(a [3]float64) float64 { return math.Sqrt(dot(a, a)) }
func normalize(a [3]float64) [3]float64 {
	n := length(a)
	if n == 0 {
		return [3]float64{}
	}
	return [3]float64{a[0] / n, a[1] / n, a[2] / n}
}

func (c *Controller) Navigate(dx, dy, wheel float64, orbit bool) error {
	c.mu.RLock()
	camera, h := c.camera, c.height
	c.mu.RUnlock()
	if camera.Revision == 0 {
		return nil
	}
	offset := sub(camera.Eye, camera.Target)
	distance := length(offset)
	if wheel != 0 {
		scale := math.Exp(-wheel * .12)
		for n := range offset {
			offset[n] *= scale
		}
		distance = length(offset)
		if distance < 16 || distance > camera.Far*.9 {
			return nil
		}
		for n := range camera.Eye {
			camera.Eye[n] = camera.Target[n] + offset[n]
		}
	}
	if orbit {
		yaw := math.Atan2(offset[1], offset[0]) + dx*.006
		pitch := math.Asin(offset[2]/distance) + dy*.004
		pitch = math.Max(.08, math.Min(1.48, pitch))
		camera.Eye = [3]float64{camera.Target[0] + distance*math.Cos(pitch)*math.Cos(yaw), camera.Target[1] + distance*math.Cos(pitch)*math.Sin(yaw), camera.Target[2] + distance*math.Sin(pitch)}
	} else if dx != 0 || dy != 0 {
		flat := math.Hypot(offset[0], offset[1])
		if flat > 0 {
			scale := 2 * distance * math.Tan(camera.FOV/2) / float64(max(h, 1))
			sx := -dx*(-offset[1]/flat)*scale + dy*(-offset[0]/flat)*scale
			sy := -dx*(offset[0]/flat)*scale + dy*(-offset[1]/flat)*scale
			camera.Eye[0] += sx
			camera.Target[0] += sx
			camera.Eye[1] += sy
			camera.Target[1] += sy
		}
	}
	return c.SetCamera(camera)
}

func multiply(a, b [16]float32) (out [16]float64) {
	for col := 0; col < 4; col++ {
		for row := 0; row < 4; row++ {
			for k := 0; k < 4; k++ {
				out[col*4+row] += float64(a[k*4+row]) * float64(b[col*4+k])
			}
		}
	}
	return
}
func inverse(m [16]float64) ([16]float64, error) {
	var a [4][8]float64
	for r := 0; r < 4; r++ {
		for col := 0; col < 4; col++ {
			a[r][col] = m[col*4+r]
		}
		a[r][4+r] = 1
	}
	for col := 0; col < 4; col++ {
		pivot := col
		for r := col + 1; r < 4; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(a[pivot][col]) < 1e-15 {
			return [16]float64{}, errors.New("相机矩阵不可逆")
		}
		a[pivot], a[col] = a[col], a[pivot]
		v := a[col][col]
		for n := 0; n < 8; n++ {
			a[col][n] /= v
		}
		for r := 0; r < 4; r++ {
			if r == col {
				continue
			}
			f := a[r][col]
			for n := 0; n < 8; n++ {
				a[r][n] -= f * a[col][n]
			}
		}
	}
	var out [16]float64
	for r := 0; r < 4; r++ {
		for col := 0; col < 4; col++ {
			out[col*4+r] = a[r][col+4]
		}
	}
	return out, nil
}
func unproject(m [16]float64, x, y, z float64) [3]float64 {
	v := [4]float64{x, y, z, 1}
	var out [4]float64
	for r := 0; r < 4; r++ {
		for col := 0; col < 4; col++ {
			out[r] += m[col*4+r] * v[col]
		}
	}
	return [3]float64{out[0] / out[3], out[1] / out[3], out[2] / out[3]}
}

// Click使用与绘制完全相同的PV反解并沿实际普通地表求交，不用任意平面冒地表。
func (c *Controller) Click(x, y float64) (Job, error) {
	c.mu.RLock()
	camera, w, h, p, tool, selected := c.camera, c.width, c.height, c.prepared, c.tool, c.selected
	loading := c.loading
	c.mu.RUnlock()
	if loading {
		return Job{}, editdoc.ErrBusy
	}
	if p == nil {
		return Job{}, errors.New("尚未准备地图")
	}
	if tool == "browse" {
		return Job{}, nil
	}
	view, err := camera.View(w, h)
	if err != nil {
		return Job{}, err
	}
	inv, err := inverse(multiply(view.Projection, view.View))
	if err != nil {
		return Job{}, err
	}
	nx, ny := 2*x/float64(w)-1, 2*y/float64(h)-1
	near, far := swap(unproject(inv, nx, ny, 0)), swap(unproject(inv, nx, ny, 1))
	direction := normalize(sub(far, near))
	hit, ok := pickGround(p, near, direction, camera.Far)
	if !ok {
		return Job{}, errors.New("未命中首期普通地表")
	}
	state := c.State().Document
	cmd := Command{ID: NewID(), DocID: state.DocID, ExpectedRevision: state.Revision, Action: "edit"}
	if tool == "place" {
		if selected < 0 || selected >= len(p.Profiles) || !p.Profiles[selected].Ready {
			return Job{}, errors.New("请先选择已载模型")
		}
		profile := p.Profiles[selected]
		cmd.Edit.Add = []editdoc.PlacementSpec{{TypeID: profile.TypeID, Variation: profile.Variation, Position: [3]float32{float32(hit[0]), float32(hit[1]), float32(hit[2])}, Scale: [3]float32{1, 1, 1}, Flags: profile.Flags, Life: profile.Life}}
	} else {
		px := int(math.Round((hit[0] - float64(p.Terrain.CenterX)) / 128))
		py := int(math.Round((hit[1] - float64(p.Terrain.CenterY)) / 128))
		if px < 0 || py < 0 || px >= p.Terrain.Width || py >= p.Terrain.Height {
			return Job{}, errors.New("笔刷格点越界")
		}
		delta := int32(64)
		if tool == "lower" {
			delta = -delta
		}
		cmd.Edit.Height = []editdoc.HeightEdit{{Rect: heightBrushRect(px, py, p.Terrain.Width, p.Terrain.Height), DeltaRaw: delta}}
	}
	return c.Submit(cmd)
}

func heightBrushRect(x, y, width, height int) [4]int {
	return [4]int{x, y, min(x+1, width-1), min(y+1, height-1)}
}

func groundHeight(p *sceneimport.Prepared, x, y float64) (float64, bool) {
	t := p.Terrain
	u, v := (x-float64(t.CenterX))/128, (y-float64(t.CenterY))/128
	if u < 0 || v < 0 || u > float64(t.Width-1) || v > float64(t.Height-1) {
		return 0, false
	}
	ix, iy := min(int(u), t.Width-2), min(int(v), t.Height-2)
	fx, fy := u-float64(ix), v-float64(iy)
	at := func(x, y int) float64 {
		off := (y*t.Width + x) * 7
		b := p.GroundBytes[off : off+7]
		raw := int(b[0]) | int(b[1])<<8
		return float64((raw&0x3fff)-8192+(int(b[6]&15)-2)*512) / 4
	}
	a, b, d, e := at(ix, iy), at(ix+1, iy), at(ix, iy+1), at(ix+1, iy+1)
	if fx+fy <= 1 {
		return a + (b-a)*fx + (d-a)*fy, true
	}
	return e + (d-e)*(1-fx) + (b-e)*(1-fy), true
}
func pickGround(p *sceneimport.Prepared, origin, direction [3]float64, far float64) ([3]float64, bool) {
	enter, exit := 0.0, far
	for n := 0; n < 2; n++ {
		lo := float64(p.Terrain.CenterX)
		size := p.Terrain.Width
		if n == 1 {
			lo = float64(p.Terrain.CenterY)
			size = p.Terrain.Height
		}
		hi := lo + float64(size-1)*128
		if math.Abs(direction[n]) < 1e-12 {
			if origin[n] < lo || origin[n] > hi {
				return [3]float64{}, false
			}
			continue
		}
		a, b := (lo-origin[n])/direction[n], (hi-origin[n])/direction[n]
		if a > b {
			a, b = b, a
		}
		enter = math.Max(enter, a)
		exit = math.Min(exit, b)
	}
	if enter > exit {
		return [3]float64{}, false
	}
	point := func(t float64) [3]float64 {
		return [3]float64{origin[0] + direction[0]*t, origin[1] + direction[1]*t, origin[2] + direction[2]*t}
	}
	previous := enter
	start := point(previous)
	height, ok := groundHeight(p, start[0], start[1])
	if !ok {
		return [3]float64{}, false
	}
	diff := start[2] - height
	for distance := math.Min(exit, enter+32); distance <= exit; distance = math.Min(exit, distance+32) {
		current := point(distance)
		h, valid := groundHeight(p, current[0], current[1])
		if valid && diff >= 0 && current[2]-h <= 0 {
			lo, hi := previous, distance
			for n := 0; n < 24; n++ {
				mid := (lo + hi) / 2
				v := point(mid)
				z, _ := groundHeight(p, v[0], v[1])
				if v[2] > z {
					lo = mid
				} else {
					hi = mid
				}
			}
			return point((lo + hi) / 2), true
		}
		previous = distance
		diff = current[2] - h
		if distance == exit {
			break
		}
	}
	return [3]float64{}, false
}
