package editdoc

import (
	"encoding/binary"
	"math"
	"sort"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

var terrainCorners = [...][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}}

// 冷核覆盖原水/坡道/悬崖/特殊terrain区域；是否允许新编辑这些区域仍由显示政策决定。
// 原5E8540的六类许可分别反置到内部1/2/4/8/10/20位。
type terrainPathingKernel struct {
	// 只有维护核使用不可变来源；即时作者核仍使用原pointPlan。
	stage            cliff.SchedulePathingSource
	groundDefinition *water.GroundDefinition
	view             *pointPlan
	palette          [][4]byte
	s                *pathingState
	classes          map[int]byte
	ranks            map[int]int
	high             map[int]bool
	water            map[int]int
	physical         map[int]bool
	waterCorners     map[int]int
	special          map[int]int
	// 只在单个冻结维护阶段或冷开行带内复用实际点读及错误；作者核的可变pointPlan不启用。
	stagePoints map[int]terrainPathingPoint
}

type terrainPathingPoint struct {
	value [7]byte
	err   error
}

func newTerrainPathingKernel(view *pointPlan, s *pathingState) *terrainPathingKernel {
	if view.d.specialPending != nil {
		copyState := *s
		copyState.rules.SpecialRuntime = view.d.currentSpecial()
		if view.d.specialPending.planAfter != nil {
			copyState.rules.SpecialRuntime = view.d.specialPending.planAfter
		}
		s = &copyState
	}
	k := &terrainPathingKernel{view: view, s: s, classes: make(map[int]byte), ranks: make(map[int]int), high: make(map[int]bool), water: make(map[int]int), physical: make(map[int]bool), waterCorners: make(map[int]int), special: s.special, palette: view.d.terrain.GroundIDs}
	if view.d.brushRules != nil {
		g, e := water.CompileGround(water.GroundRules{MaxHeight: view.d.brushRules.MaxHeight})
		if e != nil {
			view.err = e
		} else {
			k.groundDefinition = g
		}
	}
	return k
}
func newTerrainPathingKernelPalette(view *pointPlan, s *pathingState, ids [][4]byte) *terrainPathingKernel {
	k := newTerrainPathingKernel(view, s)
	if ids != nil {
		k.palette = ids
	}
	return k
}
func (k *terrainPathingKernel) point(x, y int) [7]byte {
	index := y*int(k.view.d.terrain.Width) + x
	var inherited error
	if k.stagePoints != nil {
		if cached, ok := k.stagePoints[index]; ok {
			if cached.err != nil {
				k.view.err = cached.err
			}
			return cached.value
		}
		inherited, k.view.err = k.view.err, nil
	}
	q := k.project(index, [7]byte{255, 63, 0, 0, 255, 0, 15})
	if q[4]&0x40 != 0 && k.s != nil && k.s.rules.Water.Present {
		v := k.project(index, [7]byte{0, 0, 255, 63})
		q[2], q[3] = v[2], v[3]
	}
	if k.stagePoints != nil {
		k.stagePoints[index] = terrainPathingPoint{value: q, err: k.view.err}
		if k.view.err == nil {
			k.view.err = inherited
		}
	}
	return q
}

func (k *terrainPathingKernel) project(index int, mask [7]byte) [7]byte {
	if k.stage == nil {
		return k.view.project(index, mask)
	}
	q, e := k.stage.ProjectAuthorPoint(cliff.PointID(index), mask)
	if e != nil {
		k.view.err = e
	}
	return q
}

func (k *terrainPathingKernel) valid(x, y int) bool {
	return x >= 0 && y >= 0 && x < int(k.view.d.terrain.Width) && y < int(k.view.d.terrain.Height)
}
func (k *terrainPathingKernel) layer(x, y int) int { return int(k.point(x, y)[6] & 15) }
func (k *terrainPathingKernel) ramp(x, y int) bool { return k.point(x, y)[4]&0x10 != 0 }

func (k *terrainPathingKernel) highRampPoint(x, y int) bool {
	key := y*int(k.view.d.terrain.Width) + x
	if v, ok := k.high[key]; ok {
		return v
	}
	lo, hi := 15, 0
	if rules := k.view.d.brushRules; rules != nil {
		lo = int(math.Trunc((float64(rules.MaxHeight) + 256) / 128))
	}
	for _, adj := range terrainCorners {
		tx, ty := x-adj[0], y-adj[1]
		if tx < 0 || ty < 0 || tx >= int(k.view.d.terrain.Width)-1 || ty >= int(k.view.d.terrain.Height)-1 {
			continue
		}
		for _, corner := range terrainCorners {
			nx, ny := tx+corner[0], ty+corner[1]
			if k.ramp(nx, ny) {
				v := k.layer(nx, ny)
				lo = min(lo, v)
				hi = max(hi, v)
			}
		}
	}
	v := lo != hi && hi == k.layer(x, y)
	k.high[key] = v
	return v
}

// 5A7DD0：冻结3×3邻域中的原ramp位/层级；不套用常见坡道简化判据。
func (k *terrainPathingKernel) rampRank(x, y int) int {
	key := y*int(k.view.d.terrain.Width) + x
	if v, ok := k.ranks[key]; ok {
		return v
	}
	r := -1
	if k.ramp(x, y) {
		if k.highRampPoint(x, y) {
			r = 0
		} else {
			all := true
			lo, hi, rl, rh := k.layer(x, y), k.layer(x, y), k.layer(x, y), k.layer(x, y)
			for ny := y - 1; ny <= y+1; ny++ {
				for nx := x - 1; nx <= x+1; nx++ {
					if !k.valid(nx, ny) {
						all = false
						continue
					}
					v := k.layer(nx, ny)
					lo = min(lo, v)
					hi = max(hi, v)
					if k.ramp(nx, ny) {
						rl = min(rl, v)
						rh = max(rh, v)
					} else {
						all = false
					}
				}
			}
			if !(all && hi == lo) && rh-rl <= 1 {
				v := k.valid(x, y-1) && k.valid(x, y+1) && k.ramp(x, y-1) && k.ramp(x, y+1) && k.layer(x, y-1) != k.layer(x, y+1)
				h := k.valid(x-1, y) && k.valid(x+1, y) && k.ramp(x-1, y) && k.ramp(x+1, y) && k.layer(x-1, y) != k.layer(x+1, y)
				switch {
				case all && !v && !h:
					r = 2
				case v && h:
					if hi-lo <= 1 {
						r = 2
					}
				case v || h:
					if hi-lo <= 1 {
						r = 1
					}
				default:
					r = 0
				}
			}
		}
	}
	k.ranks[key] = r
	return r
}
func (k *terrainPathingKernel) rampClass(x, y int) byte {
	key := y*int(k.view.d.terrain.Width) + x
	if v, ok := k.classes[key]; ok {
		return v
	}
	var c byte
	if !k.ramp(x, y) {
		c = 'A'
		if k.highRampPoint(x, y) {
			c = 'B'
		}
	} else if k.highRampPoint(x, y) {
		c = 'H'
	} else {
		switch k.rampRank(x, y) {
		case 0:
			c = 'L'
		case 1:
			c = 'R'
		case 2:
			c = 'S'
		default:
			c = '!'
		}
	}
	k.classes[key] = c
	return c
}
func (k *terrainPathingKernel) rampOrientation(x, y int) int {
	if k.rampRank(x, y) != 2 {
		return -1
	}
	var grid [9]byte
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if !k.valid(x+c-1, y+r-1) {
				return -1
			}
			grid[r*3+c] = k.rampClass(x+c-1, y+r-1)
		}
	}
	low, high, li, hi := 0, 0, 0, 0
	for i, corner := range [...][2]int{{0, 0}, {0, 2}, {2, 0}, {2, 2}} {
		v := grid[corner[0]*3+corner[1]]
		if v == 'L' {
			low++
			li = i
		}
		if v == 'H' {
			high++
			hi = i
		}
	}
	coords := [...][2]int{{0, 0}, {0, 2}, {2, 0}, {2, 2}}
	if low == 1 && high == 3 {
		r, c := coords[li][0], coords[li][1]
		if grid[r*3+1] == 'R' && grid[3+c] == 'R' && grid[7-r*3] == 'H' && grid[5-c] == 'H' {
			return 1
		}
	}
	if low == 2 && high == 2 {
		r, c := coords[li][0], coords[li][1]
		if grid[8-r*3-c] == 'L' && grid[1] == 'R' && grid[7] == 'R' && grid[3] == 'R' && grid[5] == 'R' {
			return 2
		}
	}
	if low == 3 && high == 1 {
		r, c := coords[hi][0], coords[hi][1]
		if grid[r*3+1] == 'R' && grid[3+c] == 'R' && grid[7-r*3] == 'L' && grid[5-c] == 'L' {
			return 0
		}
	}
	return -1
}
func (k *terrainPathingKernel) rampOffset(x, y int) float64 {
	switch k.rampClass(x, y) {
	case 'R':
		return 64
	case 'S':
		switch k.rampOrientation(x, y) {
		case 0:
			return 32
		case 1:
			return 96
		case 2:
			return 64
		}
	}
	return 0
}
func (k *terrainPathingKernel) visualHeight(x, y int) float64 {
	if k.view.nativeBase() != nil {
		if k.groundDefinition == nil {
			k.view.err = ErrUnsupported
			return 0
		}
		z, e := k.groundDefinition.GroundHeightRecords(uint32(k.view.d.terrain.Width), uint32(k.view.d.terrain.Height), uint32(y*int(k.view.d.terrain.Width)+x), func(i uint32) (water.NativePointRecord, error) { return k.view.record(int(i)) })
		if e != nil {
			k.view.err = e
		}
		return float64(z)
	}
	return rawHeight(k.point(x, y)) + float64(k.layer(x, y))*128 - 256 + k.rampOffset(x, y)
}
func (k *terrainPathingKernel) waterClass(x, y int) int {
	key := y*int(k.view.d.terrain.Width) + x
	if v, ok := k.water[key]; ok {
		return v
	}
	v := 0
	p := k.point(x, y)
	if k.s.rules.Water.Present && p[4]&0x40 != 0 {
		water := float64(binary.LittleEndian.Uint16(p[2:])&0x3fff)/4 - 2048 + float64(k.s.rules.Water.Height)
		ground := k.visualHeight(x, y)
		if ground <= water {
			v = 1
			if ground <= water-float64(k.s.rules.Water.DeepLevelPathing) {
				v = 2
			}
		}
	}
	k.water[key] = v
	return v
}
func (k *terrainPathingKernel) waterAbove(x, y int) bool {
	p := k.point(x, y)
	return k.s.rules.Water.Present && p[4]&0x40 != 0 && float64(binary.LittleEndian.Uint16(p[2:])&0x3fff)/4-2048+float64(k.s.rules.Water.Height) > k.visualHeight(x, y)
}
func (k *terrainPathingKernel) isRampTile(x, y int) (bool, bool) {
	any, score := false, 0
	for _, c := range terrainCorners {
		cx, cy := x+c[0], y+c[1]
		// 未标记角只会分为A或B，两类都不计入R/S汇总。
		if !k.ramp(cx, cy) {
			continue
		}
		switch k.rampClass(cx, cy) {
		case 'R':
			any = true
			score++
		case 'S':
			any = true
			score += 2
		}
	}
	return any, score > 1
}
func (k *terrainPathingKernel) cliffTile(x, y int) bool {
	lo := k.layer(x, y)
	for _, c := range terrainCorners[1:] {
		if k.layer(x+c[0], y+c[1]) != lo {
			return true
		}
	}
	return false
}
func (k *terrainPathingKernel) physicalCliff(x, y int) bool {
	key := y*int(k.view.d.terrain.Width) + x
	if v, ok := k.physical[key]; ok {
		return v
	}
	ramp, good := k.isRampTile(x, y)
	v := k.cliffTile(x, y)
	if ramp {
		v = !good
	}
	k.physical[key] = v
	return v
}
func (k *terrainPathingKernel) floodedCorners(x, y int) int {
	key := y*int(k.view.d.terrain.Width) + x
	if v, ok := k.waterCorners[key]; ok {
		return v
	}
	v := 0
	for _, c := range terrainCorners {
		if k.waterAbove(x+c[0], y+c[1]) {
			v++
		}
	}
	k.waterCorners[key] = v
	return v
}
func (k *terrainPathingKernel) inBounds(x, y int) bool {
	b := k.s.rules.Bounds
	// 原5E7140把最终矩形clip到地图后以+0.5截断；高端为开区间。
	d := k.view.d
	x0 := int(math.Trunc((math.Max(float64(d.terrain.CenterX), math.Min(float64(d.terrain.CenterX)+float64(d.terrain.Width-1)*128, float64(b[0][0])))-float64(d.terrain.CenterX))/128 + 0.5))
	y0 := int(math.Trunc((math.Max(float64(d.terrain.CenterY), math.Min(float64(d.terrain.CenterY)+float64(d.terrain.Height-1)*128, float64(b[0][1])))-float64(d.terrain.CenterY))/128 + 0.5))
	x1 := int(math.Trunc((math.Max(float64(d.terrain.CenterX), math.Min(float64(d.terrain.CenterX)+float64(d.terrain.Width-1)*128, float64(b[3][0])))-float64(d.terrain.CenterX))/128 + 0.5))
	y1 := int(math.Trunc((math.Max(float64(d.terrain.CenterY), math.Min(float64(d.terrain.CenterY)+float64(d.terrain.Height-1)*128, float64(b[3][1])))-float64(d.terrain.CenterY))/128 + 0.5))
	if x < x0 || x >= x1 || y < y0 || y >= y1 {
		return false
	}
	for _, c := range terrainCorners {
		wx := float32(float64(d.terrain.CenterX) + float64(x+c[0])*128)
		wy := float32(float64(d.terrain.CenterY) + float64(y+c[1])*128)
		if wx < b[0][0] || wx > b[3][0] || wy < b[0][1] || wy > b[3][1] {
			return false
		}
	}
	return true
}

func (k *terrainPathingKernel) flags(px, py int) byte {
	x, y := px/4, py/4
	nx, ny := (px+2)/4, (py+2)/4
	insideBounds := k.inBounds(x, y)
	// 两槽只活到本次六类判断结束；笔刷仍可在下一次调用前改pointPlan。
	var points [2]struct {
		ready bool
		value [7]byte
		err   error
	}
	point := func(slot int) [7]byte {
		p := &points[slot]
		if !p.ready {
			oldErr := k.view.err
			k.view.err = nil
			if slot == 0 {
				p.value = k.point(x, y)
			} else {
				p.value = k.point(nx, ny)
			}
			p.err, p.ready = k.view.err, true
			// 点读取链不读继承错误；成功只恢复它，不把它记成本次读取错误。
			if p.err == nil {
				k.view.err = oldErr
			}
		}
		if p.err != nil {
			k.view.err = p.err
		}
		return p.value
	}
	var specialReady, specialFound bool
	var specialIndex int
	var pixel struct {
		ready, inside bool
		value         [4]byte
		err           error
	}
	allowed := func(category int) bool {
		if category == 3 {
			return point(1)[4]&0x20 == 0
		}
		if !insideBounds || point(0)[4]&0x80 != 0 {
			return false
		}
		w := k.waterClass(nx, ny)
		if k.s.rules.Water.Special != 0 {
			if category != 1 && w != 0 {
				return false
			}
		} else {
			if w == 2 && (category == 0 || category == 2) || w == 1 && category == 2 {
				return false
			}
		}
		if !specialReady {
			specialIndex, specialFound = k.s.terrainSpecial(x, y)
			specialReady = true
		}
		if specialFound {
			if specialIndex < 0 {
				return false
			}
			if !pixel.ready {
				if runtime := k.s.rules.SpecialRuntime; runtime != nil {
					pixel.value, pixel.inside, pixel.err = runtime.PathingPixel(uint32(specialIndex), int32(px), int32(py))
				} else {
					r := k.s.rules.TerrainDoodads[specialIndex]
					ix, iy := px-int(r.X)*4, int(r.Y)*4-py+r.Image.Height-1
					pixel.inside = ix >= 0 && iy >= 0 && ix < r.Image.Width && iy < r.Image.Height
					if pixel.inside {
						copy(pixel.value[:], r.Image.RGBA[(iy*r.Image.Width+ix)*4:])
					}
				}
				pixel.ready = true
			}
			if pixel.err != nil {
				if k.stage != nil {
					k.view.err = pixel.err
				}
				return false
			}
			if !pixel.inside {
				return true
			}
			switch category {
			case 0, 4, 5:
				return pixel.value[0] != 255
			case 1:
				return pixel.value[1] != 255
			case 2:
				return pixel.value[2] != 255
			default:
				return false
			}
		}
		if category != 1 {
			cliff := k.physicalCliff(x, y)
			if (category == 0 || category == 2) && cliff {
				return false
			}
			if (category == 4 || category == 5) && !(w == 2 || !cliff && category != 4 || k.floodedCorners(x, y) >= 4) {
				return false
			}
		}
		idx := int(point(1)[4] & 15)
		if idx >= len(k.palette) {
			return false
		}
		if len(k.palette) == 0 {
			return false
		}
		r := k.s.ground[k.palette[idx]]
		switch category {
		case 0:
			return r.Walkable != 0
		case 1:
			return r.Flyable != 0
		case 2:
			return r.Buildable != 0
		default:
			return true
		}
	}
	var out byte
	for i := 0; i < 6; i++ {
		if !allowed(i) {
			out |= 1 << i
		}
	}
	return out
}
func pointChunks(points []TerrainPointChange, w, h int) [][2]int {
	set := make(map[[2]int]struct{})
	for _, c := range points {
		for y := max(0, c.Y-1); y <= min(h-2, c.Y); y++ {
			for x := max(0, c.X-1); x <= min(w-2, c.X); x++ {
				set[[2]int{x / 4, y / 4}] = struct{}{}
			}
		}
	}
	out := make([][2]int, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] || out[i][0] == out[j][0] && out[i][1] < out[j][1] })
	return out
}
func (p *pathingPlan) rebuildTerrain(view *pointPlan, points []TerrainPointChange) error {
	k := newTerrainPathingKernelPalette(view, p.source, p.palette)
	for _, c := range pointChunks(points, int(view.d.terrain.Width), int(view.d.terrain.Height)) {
		for y := c[1] * 16; y < min(p.source.height, (c[1]+1)*16); y++ {
			for x := c[0] * 16; x < min(p.source.width, (c[0]+1)*16); x++ {
				if err := p.replaceLayer(y*p.source.width+x, 0, k.flags(x, y)); err != nil {
					return err
				}
			}
		}
	}
	return view.err
}

func (k *terrainPathingKernel) canBlight(x, y int) bool {
	idx := int(k.point(x, y)[4] & 15)
	if idx < len(k.palette) && k.s.ground[k.palette[idx]].Buildable == 0 {
		return false
	}
	if k.waterAbove(x, y) {
		return false
	}
	anyRamp, badRamp, cliffOrSpecial := false, false, false
	for _, c := range terrainCorners {
		tx, ty := x-c[0], y-c[1]
		if tx < 0 || ty < 0 || tx >= int(k.view.d.terrain.Width)-1 || ty >= int(k.view.d.terrain.Height)-1 {
			continue
		}
		r, good := k.isRampTile(tx, ty)
		anyRamp = anyRamp || r
		badRamp = badRamp || r && !good
		_, special := k.s.terrainSpecial(tx, ty)
		cliffOrSpecial = cliffOrSpecial || k.cliffTile(tx, ty) || special
	}
	if anyRamp {
		return !badRamp
	}
	return !cliffOrSpecial
}

func (p *pathingPlan) rebuildTerrainChunks(view *pointPlan, chunks []cliff.ChunkID) error {
	k := newTerrainPathingKernelPalette(view, p.source, p.palette)
	cw := (int(view.d.terrain.Width) + 2) / 4
	for _, id := range chunks {
		cx, cy := int(id)%cw, int(id)/cw
		for y := cy * 16; y < min(p.source.height, (cy+1)*16); y++ {
			for x := cx * 16; x < min(p.source.width, (cx+1)*16); x++ {
				if e := p.replaceLayer(y*p.source.width+x, 0, k.flags(x, y)); e != nil {
					return e
				}
			}
		}
	}
	return view.err
}

// 维护只改六许可位；控制位、其它三层与两个计数属于既有暖态。
func (p *pathingPlan) rebuildTerrainMaintenanceChunk(view *pointPlan, stage cliff.SchedulePathingSource, id cliff.ChunkID) (cliff.SchedulePathingResult, error) {
	var result maintenancePathingChunk
	if e := p.readTerrainMaintenanceChunk(view, stage, id, &result); e != nil {
		return result.feedback, e
	}
	return result.feedback, p.applyTerrainMaintenanceChunk(&result)
}

func (p *pathingPlan) readTerrainMaintenanceChunk(view *pointPlan, stage cliff.SchedulePathingSource, id cliff.ChunkID, out *maintenancePathingChunk) error {
	x0, y0, x1, y1, e := maintenanceChunkRect(stage, id, p.source.width, p.source.height)
	if e != nil {
		return e
	}
	if view == nil || view.d == nil {
		return ErrInvalidEdit
	}
	g := stage.Layout().Info()
	if g.Width != uint32(view.d.terrain.Width) || g.Height != uint32(view.d.terrain.Height) || g.AuthorOrigin != (cliff.Vec2{view.d.terrain.CenterX, view.d.terrain.CenterY}) {
		return ErrInvalidEdit
	}
	// 即使Native=nil也由Stage getter读作者页，不向live Doc借用另一个作者根。
	view.native = stage.NativePoints()
	if (view.native == nil) != (view.d.nativePoints == nil) {
		return ErrInvalidEdit
	}
	var palette [16][4]byte
	n := min(uint32(len(palette)), stage.RuntimeGroundCount())
	for i := uint32(0); i < n; i++ {
		r, err := stage.RuntimeGround(i)
		if err != nil {
			return err
		}
		palette[i] = [4]byte(r.ID)
	}
	state := *p.source
	state.rules.SpecialRuntime = stage.SpecialRuntime()
	k := newTerrainPathingKernelPalette(view, &state, palette[:n])
	k.s = &state
	k.stage = stage
	k.stagePoints = make(map[int]terrainPathingPoint)
	// 普通2×2细格共用tile和最近点，特殊地形仍按细格读取纹理。
	var quads [8][8]struct {
		flags byte
		ready bool
	}
	var specialTiles [4][4]struct {
		present bool
		checked bool
	}
	out.x0, out.y0, out.x1, out.y1 = x0, y0, x1, y1
	// 原矩形核第一坐标在外；反馈沿用selector1的折叠规则。
	for x := x0; x < x1; x++ {
		dx := x - x0
		for y := y0; y < y1; y++ {
			index := y*p.source.width + x
			before := p.cell(index)
			dy := y - y0
			quad := &quads[dx/2][dy/2]
			flags := quad.flags
			if !quad.ready {
				flags = k.flags(x, y)
				if view.err == nil {
					tile := &specialTiles[dx/4][dy/4]
					if !tile.checked {
						_, tile.present = state.terrainSpecial(x/4, y/4)
						tile.checked = true
					}
					if !tile.present {
						quad.flags, quad.ready = flags, true
					}
				}
			}
			if view.err != nil {
				return view.err
			}
			after := before
			after.layers = before.layers&^uint32(0x3f) | uint32(flags&0x3f)
			out.cells[out.feedback.VisitedCells] = after
			out.feedback.VisitedCells++
			out.feedback.Selector1Changed = out.feedback.Selector1Changed || pathingMerged(before.layers, 1) != pathingMerged(after.layers, 1)
		}
	}
	return view.err
}

func maintenanceChunkRect(stage cliff.SchedulePathingSource, id cliff.ChunkID, width, height int) (x0, y0, x1, y1 int, err error) {
	if stage == nil || stage.Layout() == nil || width < 0 || height < 0 {
		err = ErrInvalidEdit
		return
	}
	g := stage.Layout().Info()
	if g.ChunkWidth == 0 || uint64(id) >= uint64(g.ChunkWidth)*uint64(g.ChunkHeight) || uint64(width) != uint64(g.CellWidth)*4 || uint64(height) != uint64(g.CellHeight)*4 {
		err = ErrInvalidEdit
		return
	}
	x0, y0 = int(uint32(id)%g.ChunkWidth)*16, int(uint32(id)/g.ChunkWidth)*16
	x1, y1 = min(x0+16, width), min(y0+16, height)
	return
}
