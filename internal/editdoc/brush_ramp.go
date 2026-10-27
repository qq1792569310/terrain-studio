package editdoc

import (
	"crypto/sha256"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type rampAuthor struct {
	core          *cliffAuthor
	palette       [][4]byte
	authorAppends uint32
	failed        bool
}

func ValidateRampBrush(b *RampBrush) error {
	if b == nil {
		return ErrInvalidEdit
	}
	if b.Entry == RampNative {
		if b.Material != nil {
			return ErrInvalidEdit
		}
		return nil
	}
	if b.Entry != RampComposite || b.Material == nil {
		return ErrInvalidEdit
	}
	m := b.Material
	if m.Kind == RampGround {
		if m.GroundID == nil || *m.GroundID == ([4]byte{}) || RampGroundReserved(*m.GroundID) || m.Variation == nil || *m.Variation < -1 || *m.Variation > 31 {
			return ErrInvalidEdit
		}
		return nil
	}
	if m.GroundID != nil || m.Variation != nil {
		return ErrInvalidEdit
	}
	switch m.Kind {
	case RampKeep, RampBlight, RampNothing, RampUnnothing:
		return nil
	}
	return ErrInvalidEdit
}

func cloneRamp(b *RampBrush) *RampBrush {
	if b == nil {
		return nil
	}
	v := *b
	if b.Material != nil {
		m := *b.Material
		if m.GroundID != nil {
			x := *m.GroundID
			m.GroundID = &x
		}
		if m.Variation != nil {
			x := *m.Variation
			m.Variation = &x
		}
		v.Material = &m
	}
	return &v
}

func (d *Document) validateRampGrant(b *RampBrush, g *TerrainMaterialGrant) error {
	if e := ValidateRampBrush(b); e != nil {
		return e
	}
	r := d.terrainRuntime
	if r == nil || r.materials == nil || !r.surface.Scheduled() || d.pathing == nil {
		return fmt.Errorf("%w：完整坡道资源和调度根未准备", ErrUnsupported)
	}
	if b.Entry != RampComposite || b.Material.Kind != RampGround {
		if g != nil {
			return ErrInvalidEdit
		}
		return nil
	}
	if g == nil || g.universe != r.materials || g.info.DocID != d.id || g.info.RulesID != d.brushRules.ID || g.info.UniverseKey != r.materials.info.Key || g.info.BeforePaletteKey != terrainPaletteKey(d.terrain.GroundIDs) || g.info.GroundID != *b.Material.GroundID {
		return fmt.Errorf("%w：普通坡道材质授信与当前前驱不同", ErrInvalidEdit)
	}
	row, ok := r.materials.Rule(g.info.GroundID)
	if !ok || row.SourceKey != g.info.SourceKey || row.ObjectKey != g.info.ObjectKey || row.TextureKey != g.info.TextureKey || row.ProfileKey != g.info.ProfileKey {
		return ErrInvalidEdit
	}
	return nil
}

var rampPrimaryKeys = [...]string{"HRAA", "RHAA", "AARH", "AAHR", "AHRA", "ARHA", "HAAR", "RAAH", "HRAB", "RHBA", "BARH", "ABHR", "BHRA", "ARHB", "HBAR", "RABH"}
var rampSecondaryKeys = [...]string{"RLAA", "LRAA", "AALR", "AARL", "ARLA", "ALRA", "RAAL", "LAAR"}

func rampValidKey(key string) bool {
	for _, v := range rampPrimaryKeys {
		if key == v {
			return true
		}
	}
	for _, v := range rampSecondaryKeys {
		if key == v {
			return true
		}
	}
	return false
}

func (r *rampAuthor) cell(x, y int) (string, int, bool) {
	a := r.core
	if x < 0 || y < 0 || !a.valid(x+1, y+1) {
		return "", 0, false
	}
	// 分类读取域是每角的3×3及四邻ramp层，全部纳入原资格轨迹。
	for nx := max(0, x-1); nx <= min(int(a.p.d.terrain.Width)-1, x+2); nx++ {
		for ny := max(0, y-1); ny <= min(int(a.p.d.terrain.Height)-1, y+2); ny++ {
			a.point(nx, ny)
		}
	}
	k := newTerrainPathingKernelPalette(&a.p, a.p.d.pathing, r.palette)
	var chars [4]byte
	score := 0
	for i, c := range [4][2]int{{0, 1}, {1, 1}, {1, 0}, {0, 0}} {
		chars[i] = k.rampClass(x+c[0], y+c[1])
		if chars[i] == 'R' {
			score++
		}
		if chars[i] == 'S' {
			score += 2
		}
	}
	return string(chars[:]), score, score > 0
}

func (r *rampAuthor) work() cliff.TopologyWork {
	w := r.core.work()
	w.Ramp, w.RampFailure = true, r.failed
	w.GroundIDs = make([]cliff.FourCC, len(r.palette))
	for i, id := range r.palette {
		w.GroundIDs[i] = cliff.FourCC(id)
	}
	w.AuthorAppendCount = r.authorAppends
	return w
}

func (d *Document) planRamp(s *brushSession, req BrushStamp, random *kkwerand.Transaction) ([]TerrainPointChange, *rampAuthor, error) {
	if !validRampWorld(req.World) {
		return nil, nil, ErrInvalidEdit
	}
	if e := d.validateRampGrant(s.begin.Ramp, s.begin.MaterialGrant); e != nil {
		return nil, nil, e
	}
	if uint64(len(d.terrain.GroundIDs)+1)*32 > d.terrainRuntime.limits.MaxTraceBytes/4 {
		return nil, nil, ErrHistoryBudget
	}
	a := &cliffAuthor{p: pointPlan{d: d, values: map[int][7]byte{}}, random: random, maxLayer: int(d.brushRules.Cliff.Height.Info().MaxLayer), primarySet: map[cliff.ChunkID]bool{}, dirty: map[cliff.ChunkID]bool{}, height: map[cliff.ChunkID]bool{}, reads: map[cliff.PointID]bool{}, pathing: map[cliff.PointID]bool{}, trace: sha256.New()}
	r := &rampAuthor{core: a, palette: append([][4]byte(nil), d.terrain.GroundIDs...)}
	a.trace.Write([]byte("R11/5A8FD0/1"))
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	var snapped [2]int
	var fraction [2]float32
	for axis, center := range [2]float32{d.terrain.CenterX, d.terrain.CenterY} {
		world := float32(req.World[axis])
		count := w
		if axis == 1 {
			count = h
		}
		q, ok := brushPointIndex(float64(float32(world-64)), center, count)
		if !ok || !finite(world) {
			return nil, nil, ErrInvalidEdit
		}
		snapped[axis] = q
		origin := float32(float64(center) + float64(q)*128)
		fraction[axis] = float32(float32(world-origin) / 128)
	}
	sx, sy := snapped[0], snapped[1]
	if sx >= w-1 || sy >= h-1 {
		a.invalidTarget = true
		return nil, r, nil
	}
	_, _, has := r.cell(sx, sy)
	baseLayer := a.point(sx, sy)[6] & 15
	physical := false
	for _, c := range terrainCorners {
		physical = physical || a.point(sx+c[0], sy+c[1])[6]&15 != baseLayer
	}
	if !physical && !has {
		a.invalidTarget = true
		return nil, r, a.err
	}
	cx, cy := 0, 0
	if fraction[0] < .5 {
		cx = 1
	}
	if fraction[1] < .5 {
		cy = 1
	}
	bx, by := sx+1-cx, sy+1-cy
	layer := int(a.point(bx, by)[6] & 15)
	dx := int(a.point(sx+cx, by)[6]&15) - layer
	dy := int(a.point(bx, sy+cy)[6]&15) - layer
	diag := int(a.point(sx+cx, sy+cy)[6]&15) - layer
	abs := func(n int) int {
		if n < 0 {
			return -n
		}
		return n
	}
	count := 0
	if abs(dx)+abs(dy) == 1 {
		count = 3
	} else if abs(dx) == 1 && abs(dy) == 1 && diag != 0 {
		count = 9
	}
	if count == 0 {
		a.invalidTarget = true
		return nil, r, a.err
	}
	ax, ay := dx, dy
	if cx != 0 {
		ax = -dx
	}
	if cy != 0 {
		ay = -dy
	}
	offset := func(dir, corner int) int {
		if dir == -1 {
			return 1
		}
		if dir == 0 {
			return 1 - corner
		}
		return 0
	}
	ox, oy := offset(ax, cx), offset(ay, cy)
	selected := make([][2]int, 0, count)
	for i := 0; i < 3; i++ {
		if count == 3 {
			selected = append(selected, [2]int{sx + ox + i*ax, sy + oy + i*ay})
		} else {
			for j := 0; j < 3; j++ {
				selected = append(selected, [2]int{sx + ox + i*ax, sy + oy + j*ay})
			}
		}
	}
	lo, hi := 15, 0
	for _, xy := range selected {
		if !a.valid(xy[0], xy[1]) {
			return nil, nil, ErrInvalidEdit
		}
		v := int(a.point(xy[0], xy[1])[6] & 15)
		lo = min(lo, v)
		hi = max(hi, v)
	}
	if hi-lo > 1 {
		a.invalidTarget = true
		return nil, r, a.err
	}
	changed := make([][2]int, 0, count)
	for _, xy := range selected {
		v := a.point(xy[0], xy[1])
		on := v[4]&16 != 0
		if on == !req.Shift {
			continue
		}
		if req.Shift {
			v[4] &^= 16
		} else {
			v[4] |= 16
		}
		a.write(xy[0], xy[1], v, true)
		a.primaryAt(xy[0], xy[1])
		changed = append(changed, xy)
	}
	valid := true
	cw := (w + 2) / 4
	for _, id := range a.primary {
		for x := int(id) % cw * 4; x < min(w-1, int(id)%cw*4+4) && valid; x++ {
			for y := int(id) / cw * 4; y < min(h-1, int(id)/cw*4+4); y++ {
				key, score, any := r.cell(x, y)
				if any && score <= 1 && !rampValidKey(key) {
					valid = false
					break
				}
			}
		}
		if !valid {
			break
		}
	}
	if !valid {
		for _, xy := range changed {
			old := d.pointValue(xy[1]*w + xy[0])
			if d.compositeCapture != nil && a.p.nativeBase() != nil {
				var e error
				old, e = a.p.nativeBase().AuthorPoint(uint32(xy[1]*w + xy[0]))
				if e != nil {
					return nil, nil, e
				}
			}
			a.write(xy[0], xy[1], old, true)
		}
		r.failed = true
		return a.p.changes(), r, a.err
	}
	b := s.begin.Ramp
	kind := RampGround
	var id [4]byte
	variation := int32(-1)
	if b.Entry == RampComposite {
		kind = b.Material.Kind
		if kind == RampGround {
			id = *b.Material.GroundID
			variation = *b.Material.Variation
		}
	}
	index := -1
	if kind == RampGround && id != ([4]byte{}) {
		for i, v := range r.palette {
			if v == id {
				index = i
				break
			}
		}
		if index < 0 {
			index = len(r.palette)
			r.palette = append(r.palette, id)
			r.authorAppends++
		}
	}
	for _, xy := range selected {
		v := a.point(xy[0], xy[1])
		switch kind {
		case RampGround:
			v[4] = v[4]&0xf0 | byte(index)&15
			value := variation
			if value == -1 {
				var e error
				value, e = textureVariation(d.brushRules.TextureWeights, random)
				if e != nil {
					return nil, nil, e
				}
			}
			v[5] = v[5]&0xe0 | byte(value)&31
		case RampBlight:
			k := newTerrainPathingKernelPalette(&a.p, d.pathing, r.palette)
			if k.canBlight(xy[0], xy[1]) {
				v[4] |= 0x20
			}
		case RampNothing:
			v[4] |= 0x80
		case RampUnnothing:
			v[4] &^= 0x80
		case RampKeep:
		}
		func() { defer a.compositeRole(TerrainCompositeInternalMaterial)(); a.write(xy[0], xy[1], v, true) }()
	}
	// 5A8D10先收全首次角点，再统一置位，不能边扫描边递归修形。
	var fill [][2]int
	seen := map[int]bool{}
	for _, chunk := range a.primary {
		for x := int(chunk) % cw * 4; x < min(w-1, int(chunk)%cw*4+4); x++ {
			for y := int(chunk) / cw * 4; y < min(h-1, int(chunk)/cw*4+4); y++ {
				key, _, any := r.cell(x, y)
				if !any || rampValidKey(key) {
					continue
				}
				for _, p := range terrainCorners {
					nx, ny := x+p[0], y+p[1]
					q := ny*w + nx
					if a.point(nx, ny)[4]&16 == 0 && !seen[q] {
						seen[q] = true
						fill = append(fill, [2]int{nx, ny})
					}
				}
			}
		}
	}
	for _, xy := range fill {
		v := a.point(xy[0], xy[1])
		v[4] |= 16
		func() { defer a.compositeRole(TerrainCompositeCliffRepair)(); a.write(xy[0], xy[1], v, true) }()
	}
	a.chunkPoints(a.primary, func(x, y int) {
		v := a.point(x, y)
		k := newTerrainPathingKernelPalette(&a.p, d.pathing, r.palette)
		if v[4]&0x20 != 0 && !k.canBlight(x, y) {
			defer a.compositeRole(TerrainCompositeBlightCleanup)()
			v[4] &^= 0x20
			a.write(x, y, v, false)
		}
		a.pathing[cliff.PointID(y*w+x)] = true
	})
	if a.err != nil {
		return nil, nil, a.err
	}
	if random != nil {
		a.draws = random.Draws()
	}
	return a.p.changes(), r, nil
}

func rampNeedsRandom(b *RampBrush) bool {
	if b == nil {
		return false
	}
	return b.Entry == RampNative || b.Entry == RampComposite && b.Material != nil && b.Material.Kind == RampGround && b.Material.Variation != nil && *b.Material.Variation == -1
}

// 保证float64协议值在进入原float32核之前仍然有限。
func validRampWorld(w [2]float64) bool {
	return !math.IsNaN(w[0]) && !math.IsInf(w[0], 0) && !math.IsNaN(w[1]) && !math.IsInf(w[1], 0)
}
